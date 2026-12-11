//go:build darwin && !ios

package macos

import (
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Tray icons are status items in the menu bar. Their button reports
// primary and secondary clicks (a Control-click is secondary) to the
// surface that added them; an icon that draws itself holds its view's
// surface in the button, which lets the clicks through.

// tray is a status item.
type tray struct {
	cfg   driver.TrayConfig
	item  objc.ID
	owner *surface // the surface that added it, which hears its clicks
	view  *surface // the surface it draws itself with
	// blurred is when a panel shown from it hid as it lost the focus: the
	// click on the icon that made it hide does not show it again.
	blurred time.Time
	// visible is whether the user can see the icon, as last reported: true until found otherwise, as the core starts.
	visible       bool
	stopOcclusion func()
}

// trays are the status items by ID; trayButtons by their button. Only
// the main thread uses them.
var (
	trays       = map[uint32]*tray{}
	trayButtons = map[objc.ID]*tray{}
	classTray   objc.Class
	trayTarget  objc.ID
	selTray     = sel("nsgoTrayClicked:")
	// trayClickButton overrides NSApp.currentEvent during a scripted ClickTray
	// performClick: on the main thread: 1 for primary, 2 for secondary.
	trayClickButton int
)

// applyTray adds, changes or removes the tray icon cfg describes.
func (s *surface) applyTray(cfg driver.TrayConfig) {
	tr := trays[cfg.ID]
	if cfg.Removed {
		if tr != nil {
			tr.remove()
		}
		return
	}
	if tr == nil {
		tr = &tray{owner: s}
		tr.item = statusBar().Send(sel("statusItemWithLength:"), float64(-1)).Send(sel("retain"))
		if trayTarget == 0 {
			classTray = register("NsgoTrayTarget", apple.Class("NSObject"), nil, []objc.MethodDef{
				{Cmd: selTray, Fn: trayClicked},
			})
			trayTarget = objc.ID(classTray).Send(selNew)
		}
		button := tr.item.Send(sel("button"))
		button.Send(selSetTarget, trayTarget)
		button.Send(selSetAction, selTray)
		const leftUp, rightUp = 1 << 2, 1 << 4
		button.Send(sel("sendActionOn:"), uint64(leftUp|rightUp))
		trays[cfg.ID] = tr
		trayButtons[button] = tr
		// The menu bar hides an item it has no room for, behind a notch or past the other items, by leaving its button's window occluded, and says so only through that window's occlusion.
		tr.visible = true
		center := objc.ID(apple.Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		tr.stopOcclusion = apple.Observe(center, apple.Global(appKitPath, "NSWindowDidChangeOcclusionStateNotification"), func(note objc.ID) {
			if tr.item != 0 && note.Send(sel("object")) == tr.item.Send(sel("button")).Send(selWindow) {
				tr.reportVisible()
			}
		})
		// The status bar places the new item after this call returns.
		apple.OnMain(func() {
			if tr.item != 0 {
				tr.reportVisible()
			}
		})
	}
	tr.cfg = cfg
	button := tr.item.Send(sel("button"))
	var image objc.ID
	if len(cfg.Icon) > 0 && cfg.View == 0 {
		data := objc.ID(apple.Class("NSData")).Send(sel("dataWithBytes:length:"),
			unsafe.Pointer(&cfg.Icon[0]), uint(len(cfg.Icon)))
		image = objc.ID(apple.Class("NSImage")).Send(selAlloc).Send(sel("initWithData:"), data)
		if image != 0 {
			// As tall as the menu bar's icons, keeping its proportions.
			size := objc.Send[apple.CGSize](image, sel("size"))
			if size.Height > 0 {
				const height = 18
				image.Send(sel("setSize:"), apple.CGSize{Width: size.Width * height / size.Height, Height: height})
			}
			image.Send(sel("setTemplate:"), cfg.Template)
			defer image.Send(selRelease)
		}
	}
	button.Send(sel("setImage:"), image)
	button.Send(sel("setTitle:"), apple.NSString(cfg.Title))
	const imageLeft = 2
	button.Send(sel("setImagePosition:"), imageLeft)
	if cfg.Tooltip != "" {
		button.Send(sel("setToolTip:"), apple.NSString(cfg.Tooltip))
	} else {
		button.Send(sel("setToolTip:"), objc.ID(0))
	}
	if tr.view != nil {
		tr.show(tr.view)
	}
}

// show puts the surface the icon draws itself with in its button.
func (tr *tray) show(view *surface) {
	tr.view = view
	button := tr.item.Send(sel("button"))
	size := objc.Send[apple.CGRect](view.native, selBounds).Size
	// Reserve the drawn view's width as an empty image, so AppKit lays out
	// the title beside it with the menu bar's own spacing and font. A fixed
	// status-item length clips the title and puts it underneath the view.
	image := objc.ID(apple.Class("NSImage")).Send(selAlloc).Send(sel("initWithSize:"),
		apple.CGSize{Width: size.Width, Height: 18})
	button.Send(sel("setImage:"), image)
	image.Send(selRelease)
	tr.item.Send(sel("setLength:"), float64(-1))
	if view.native.Send(selSuperview) != button {
		button.Send(selAddSubview, view.native)
	}
	bounds := objc.Send[apple.CGRect](button, selBounds)
	icon := objc.Send[apple.CGRect](button.Send(sel("cell")), sel("imageRectForBounds:"), bounds)
	view.native.Send(selSetFrame, apple.Rect(icon.Origin.X, (bounds.Size.Height-size.Height)/2, size.Width, size.Height))
}

// reportVisible tells the engine whether the user can see the icon, when that changed.
func (tr *tray) reportVisible() {
	if tr.owner.engine == nil || tr.owner.closed {
		return
	}
	visible := tr.shown()
	if visible == tr.visible {
		return
	}
	tr.visible = visible
	tr.owner.engine.Dispatch(driver.Event{Kind: driver.EventTrayVisible, Count: tr.cfg.ID, Finished: visible})
}

// shown reports whether the user can see the icon now: the item and its button's window show, and the window is not occluded, as it is behind a notch or below the screen where the menu bar puts an item it has no room for.
func (tr *tray) shown() bool {
	const occlusionVisible = 1 << 1
	window := tr.item.Send(sel("button")).Send(selWindow)
	return objc.Send[bool](tr.item, sel("isVisible")) && window != 0 && objc.Send[bool](window, sel("isVisible")) &&
		objc.Send[uint](window, sel("occlusionState"))&occlusionVisible != 0
}

// remove takes the icon out of the menu bar.
func (tr *tray) remove() {
	if tr.stopOcclusion != nil {
		tr.stopOcclusion()
	}
	delete(trays, tr.cfg.ID)
	delete(trayButtons, tr.item.Send(sel("button")))
	statusBar().Send(sel("removeStatusItem:"), tr.item)
	tr.item.Send(selRelease)
	tr.item = 0
}

// removeTrays takes every icon away as the app ends.
func removeTrays() {
	for _, tr := range trays {
		tr.remove()
	}
}

func statusBar() objc.ID {
	return objc.ID(apple.Class("NSStatusBar")).Send(sel("systemStatusBar"))
}

// trayBlurClick is how long after a panel hid on blur the icon's next click is the one that hid it.
const trayBlurClick = 300 * time.Millisecond

// suppressClick reports whether a click of button index on the icon ends the press that just hid a panel shown from it, spending the mark either way so a right-click does not swallow the primary click after it.
func (tr *tray) suppressClick(index int) bool {
	if tr.blurred.IsZero() {
		return false
	}
	blurred := time.Since(tr.blurred) < trayBlurClick
	tr.blurred = time.Time{}
	return blurred && index == 0
}

// trayClicked reports a click on an icon's button: a right click or a
// Control-click is secondary.
func trayClicked(_ objc.ID, _ objc.SEL, button objc.ID) {
	tr := trayButtons[button]
	if tr == nil || tr.owner.engine == nil || tr.owner.closed {
		return
	}
	index := 0
	if trayClickButton != 0 {
		if trayClickButton == 2 {
			index = 1
		}
	} else {
		event := nsApp().Send(sel("currentEvent"))
		const rightUp, control = 4, 1 << 18
		if event != 0 && (objc.Send[uint](event, sel("type")) == rightUp ||
			objc.Send[uint](event, sel("modifierFlags"))&control != 0) {
			index = 1
		}
	}
	if trayClickButton == 0 && tr.suppressClick(index) {
		return
	}
	var bounds any
	if f := screenWindowFrame(button.Send(selWindow)); f.Width > 0 && f.Height > 0 {
		bounds = driver.Bounds{Origin: driver.Point{X: f.X, Y: f.Y}, Size: driver.Size{Width: f.Width, Height: f.Height}}
	}
	tr.owner.engine.Dispatch(driver.Event{Kind: driver.EventTray, Count: tr.cfg.ID, Index: index, Data: bounds})
}

// trayMenu shows entries as icon id's menu, and reports it closed as a
// context menu.
func (s *surface) trayMenu(id uint32, entries []driver.MenuEntry, popup uint32) {
	tr := trays[id]
	if tr == nil {
		s.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: popup})
		return
	}
	s.ensureMenuTarget()
	menu := s.submenu("", entries)
	s.directMenu(menu)
	s.closePopup()
	s.popup = menu
	schedulePopup(func() { s.showTrayMenu(tr, menu, popup) })
}

func (s *surface) showTrayMenu(tr *tray, menu objc.ID, popup uint32) {
	if s.tracking {
		s.nextPopups = append(s.nextPopups, func() { s.showTrayMenu(tr, menu, popup) })
		return
	}
	// The status item tracks its own menu, under its button, which
	// returns once it closed.
	if s.popup == menu && tr.item != 0 && !finished {
		s.tracking = true
		tr.item.Send(sel("setMenu:"), menu)
		tr.item.Send(sel("button")).Send(sel("performClick:"), objc.ID(0))
		tr.item.Send(sel("setMenu:"), objc.ID(0))
		s.tracking = false
	}
	if s.popup == menu {
		s.popup = 0
	}
	menu.Send(selRelease)
	s.engine.Dispatch(driver.Event{Kind: driver.EventMenuClosed, Count: popup})
	s.drainNextPopups()
}
