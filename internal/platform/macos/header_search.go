//go:build darwin && !ios

package macos

import (
	"slices"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

const (
	toolbarIdentifier      = "nsgo.window.toolbar"
	toolbarSearchItemID    = "nsgo.header.search"
	toolbarScopesItemID    = "nsgo.header.search.scopes"
	toolbarFlexSpaceItemID = "NSToolbarFlexibleSpaceItem"
)

type windowToolbarSearch struct {
	toolbar      objc.ID // NSToolbar
	delegate     objc.ID // NsgoToolbarSearchDelegate
	searchItem   objc.ID // NSSearchToolbarItem
	searchField  objc.ID // NSSearchField
	scopeItem    objc.ID // NSToolbarItem
	scopeControl objc.ID // NSSegmentedControl
	hasScopeItem bool
	activeID     driver.NodeID
	applied      *driver.ScreenSearchConfig
	syncing      bool
}

var (
	toolbarSearchOnce        sync.Once
	classToolbarSearchDeleg  objc.Class
	toolbarSearchByDelegate  = map[objc.ID]*surface{}
	toolbarSearchByField     = map[objc.ID]*surface{}
	selToolbarScopeChanged   = sel("nsgoHeaderScopeChanged:")
	selToolbarInsertNewline  = sel("insertNewline:")
	selToolbarCancelOp       = sel("cancelOperation:")
	selToolbarSetStringValue = sel("setStringValue:")
)

func ensureToolbarSearchClass() {
	toolbarSearchOnce.Do(func() {
		classToolbarSearchDeleg = register("NsgoToolbarSearchDelegate", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("toolbarDefaultItemIdentifiers:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
				return toolbarIdentifiers(toolbarSearchByDelegate[self])
			}},
			{Cmd: sel("toolbarAllowedItemIdentifiers:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
				return toolbarIdentifiers(toolbarSearchByDelegate[self])
			}},
			{Cmd: sel("toolbar:itemForItemIdentifier:willBeInsertedIntoToolbar:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, ident objc.ID, _ bool) objc.ID {
				s := toolbarSearchByDelegate[self]
				if s == nil || s.toolbarSearch == nil {
					return 0
				}
				switch apple.GoString(ident) {
				case toolbarSearchItemID:
					return s.toolbarSearch.searchItem
				case toolbarScopesItemID:
					return s.toolbarSearch.scopeItem
				default:
					return 0
				}
			}},
			{Cmd: sel("controlTextDidChange:"), Fn: func(_ objc.ID, _ objc.SEL, notif objc.ID) {
				field := notif.Send(sel("object"))
				s := toolbarSearchByField[field]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				text := apple.GoString(field.Send(sel("stringValue")))
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchChange,
					Text:  text,
				})
			}},
			{Cmd: sel("searchFieldDidEndSearching:"), Fn: func(_ objc.ID, _ objc.SEL, field objc.ID) {
				s := toolbarSearchByField[field]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchCancel,
				})
			}},
			{Cmd: sel("control:textView:doCommandBySelector:"), Fn: func(_ objc.ID, _ objc.SEL, control, _ objc.ID, command objc.SEL) bool {
				s := toolbarSearchByField[control]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.activeID == 0 {
					return false
				}
				switch command {
				case selToolbarInsertNewline:
					text := apple.GoString(control.Send(sel("stringValue")))
					s.engine.Dispatch(driver.Event{
						Kind:  driver.EventScreenSearch,
						ID:    s.toolbarSearch.activeID,
						Index: driver.ScreenSearchSubmit,
						Text:  text,
					})
					return true
				case selToolbarCancelOp:
					ts := s.toolbarSearch
					ts.syncing = true
					control.Send(selToolbarSetStringValue, apple.NSString(""))
					ts.syncing = false
					if s.window != 0 {
						s.window.Send(sel("makeFirstResponder:"), objc.ID(0))
					}
					s.engine.Dispatch(driver.Event{
						Kind:  driver.EventScreenSearch,
						ID:    ts.activeID,
						Index: driver.ScreenSearchCancel,
					})
					return true
				}
				return false
			}},
			{Cmd: selToolbarScopeChanged, Fn: func(self objc.ID, _ objc.SEL, sender objc.ID) {
				s := toolbarSearchByDelegate[self]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				idx := objc.Send[int](sender, sel("selectedSegment"))
				if idx < 0 {
					return
				}
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchScope,
					Count: uint32(idx),
				})
			}},
		})
	})
}

func toolbarIdentifiers(s *surface) objc.ID {
	arr := objc.ID(apple.Class("NSMutableArray")).Send(selNew)
	arr.Send(sel("addObject:"), apple.NSString(toolbarFlexSpaceItemID))
	if s != nil && s.toolbarSearch != nil && s.toolbarSearch.hasScopeItem {
		arr.Send(sel("addObject:"), apple.NSString(toolbarScopesItemID))
	}
	arr.Send(sel("addObject:"), apple.NSString(toolbarSearchItemID))
	arr.Send(sel("autorelease"))
	return arr
}

func cloneScreenSearch(c *driver.ScreenSearchConfig) *driver.ScreenSearchConfig {
	if c == nil {
		return nil
	}
	cp := *c
	cp.Scopes = slices.Clone(c.Scopes)
	return &cp
}

// activeScreenSearch returns the topmost visible screen carrying a native
// ScreenSearchConfig, or (0, nil) when none is visible.
func activeScreenSearch(views []*view) (driver.NodeID, *driver.ScreenSearchConfig) {
	var activeID driver.NodeID
	var active *driver.ScreenSearchConfig
	for _, v := range views {
		if v == nil || !v.hasScreen || v.screenSearch == nil || v.screenHeaderHidden {
			continue
		}
		if viewTreeHidden(v) {
			continue
		}
		activeID = v.id
		active = v.screenSearch
	}
	return activeID, active
}

func viewTreeHidden(v *view) bool {
	for p := v; p != nil; p = p.up {
		if p.viewStyle().Hidden {
			return true
		}
	}
	return false
}

// clampMacSearchScope clamps idx to a valid segment index for scopes, or -1 if empty.
func clampMacSearchScope(idx int, scopes []string) int {
	if len(scopes) == 0 {
		return -1
	}
	if idx < 0 {
		return 0
	}
	if idx >= len(scopes) {
		return len(scopes) - 1
	}
	return idx
}

func (s *surface) canHostToolbarSearch() bool {
	return s.window != 0 && !s.embedded && !s.transparent && s.kind == driver.SurfaceWindow
}

// syncWindowSearch attaches, updates, or detaches the window's NSToolbar
// hosting NSSearchToolbarItem for the currently active visible screen.
func (s *surface) syncWindowSearch() {
	if !s.canHostToolbarSearch() {
		return
	}
	id, cfg := activeScreenSearch(s.views)
	if id == 0 || cfg == nil {
		s.clearWindowSearch()
		return
	}
	ts := s.toolbarSearch
	if ts == nil {
		ts = s.createWindowToolbarSearch(len(cfg.Scopes) > 0)
		if ts == nil {
			return
		}
		s.toolbarSearch = ts
	}
	ts.activeID = id
	wantScopes := len(cfg.Scopes) > 0
	if wantScopes != ts.hasScopeItem {
		ts.hasScopeItem = wantScopes
		if wantScopes {
			// Insert scope control right before the search item (index 1, after flexible space).
			ts.toolbar.Send(sel("insertItemWithItemIdentifier:atIndex:"), apple.NSString(toolbarScopesItemID), 1)
		} else {
			ts.toolbar.Send(sel("removeItemAtIndex:"), 1)
		}
	}
	field := ts.searchField
	if ts.applied == nil || ts.applied.Placeholder != cfg.Placeholder {
		field.Send(sel("setPlaceholderString:"), apple.NSString(cfg.Placeholder))
	}
	if ts.applied == nil || ts.applied.TestID != cfg.TestID {
		field.Send(sel("setAccessibilityIdentifier:"), apple.NSString(cfg.TestID))
	}
	if apple.GoString(field.Send(sel("stringValue"))) != cfg.Text {
		ts.syncing = true
		field.Send(selToolbarSetStringValue, apple.NSString(cfg.Text))
		ts.syncing = false
	}
	if wantScopes {
		seg := ts.scopeControl
		if ts.applied == nil || !slices.Equal(ts.applied.Scopes, cfg.Scopes) {
			seg.Send(sel("setSegmentCount:"), len(cfg.Scopes))
			for i, title := range cfg.Scopes {
				seg.Send(sel("setLabel:forSegment:"), apple.NSString(title), i)
			}
			seg.Send(sel("sizeToFit"))
		}
		if idx := clampMacSearchScope(cfg.SelectedScope, cfg.Scopes); idx >= 0 {
			if objc.Send[int](seg, sel("selectedSegment")) != idx {
				ts.syncing = true
				seg.Send(sel("setSelectedSegment:"), idx)
				ts.syncing = false
			}
		}
	}
	ts.applied = cloneScreenSearch(cfg)
}

func (s *surface) createWindowToolbarSearch(withScopes bool) *windowToolbarSearch {
	searchClass := apple.Class("NSSearchToolbarItem")
	if searchClass == 0 {
		return nil
	}
	ensureToolbarSearchClass()
	deleg := objc.ID(classToolbarSearchDeleg).Send(selNew)
	searchItem := objc.ID(searchClass).Send(selAlloc).Send(sel("initWithItemIdentifier:"), apple.NSString(toolbarSearchItemID))
	field := searchItem.Send(sel("searchField"))
	field.Send(sel("setDelegate:"), deleg)
	field.Send(sel("setSendsSearchStringImmediately:"), true)
	field.Send(sel("setSendsWholeSearchString:"), false)

	seg := objc.ID(apple.Class("NSSegmentedControl")).Send(selAlloc).Send(sel("initWithFrame:"), apple.Rect(0, 0, 120, 24))
	const selectOne = 0
	seg.Send(sel("setTrackingMode:"), selectOne)
	seg.Send(sel("setTarget:"), deleg)
	seg.Send(sel("setAction:"), selToolbarScopeChanged)
	scopeItem := objc.ID(apple.Class("NSToolbarItem")).Send(selAlloc).Send(sel("initWithItemIdentifier:"), apple.NSString(toolbarScopesItemID))
	scopeItem.Send(sel("setView:"), seg)

	ts := &windowToolbarSearch{
		delegate:     deleg,
		searchItem:   searchItem,
		searchField:  field,
		scopeItem:    scopeItem,
		scopeControl: seg,
		hasScopeItem: withScopes,
	}
	s.toolbarSearch = ts
	toolbarSearchByDelegate[deleg] = s
	toolbarSearchByField[field] = s

	tb := objc.ID(apple.Class("NSToolbar")).Send(selAlloc).Send(sel("initWithIdentifier:"), apple.NSString(toolbarIdentifier))
	const displayModeIconOnly = 2
	tb.Send(sel("setDisplayMode:"), displayModeIconOnly)
	tb.Send(sel("setAllowsUserCustomization:"), false)
	tb.Send(sel("setAutosavesConfiguration:"), false)
	tb.Send(sel("setDelegate:"), deleg)
	ts.toolbar = tb

	s.window.Send(sel("setToolbar:"), tb)
	if apple.MsgBool(s.window, sel("respondsToSelector:"), uintptr(sel("setToolbarStyle:"))) {
		const toolbarStyleUnified = 3
		s.window.Send(sel("setToolbarStyle:"), toolbarStyleUnified)
	}
	return ts
}

// clearWindowSearch detaches and releases the window's NSToolbar search state.
func (s *surface) clearWindowSearch() {
	ts := s.toolbarSearch
	if ts == nil {
		return
	}
	s.toolbarSearch = nil
	if s.window != 0 {
		s.window.Send(sel("setToolbar:"), objc.ID(0))
	}
	if ts.searchField != 0 {
		delete(toolbarSearchByField, ts.searchField)
		ts.searchField.Send(sel("setDelegate:"), objc.ID(0))
	}
	if ts.scopeControl != 0 {
		ts.scopeControl.Send(sel("setTarget:"), objc.ID(0))
		ts.scopeControl.Send(selRelease)
	}
	if ts.scopeItem != 0 {
		ts.scopeItem.Send(selRelease)
	}
	if ts.searchItem != 0 {
		ts.searchItem.Send(selRelease)
	}
	if ts.toolbar != 0 {
		ts.toolbar.Send(sel("setDelegate:"), objc.ID(0))
		ts.toolbar.Send(selRelease)
	}
	if ts.delegate != 0 {
		delete(toolbarSearchByDelegate, ts.delegate)
		ts.delegate.Send(selRelease)
	}
}
