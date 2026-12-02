package base

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/nsgo-dev/nsgo/core"
)

// AvatarStatus is where an Avatar's image is.
type AvatarStatus uint8

const (
	// AvatarIdle has no image.
	AvatarIdle AvatarStatus = iota
	AvatarLoading
	AvatarLoaded
	AvatarError
)

// Avatar is a person's picture, or a fallback while it loads, when it
// fails and when there is none. Its parts are the fallback and the image
// over it, both as large as the avatar, then its children, what shows over
// the picture. The image is transparent until it has loaded, then the
// fallback goes, so loading lays nothing out again. With Parts the app
// places them itself, as AvatarImage and AvatarFallback among its
// children. It is one image for assistive technology, labelled with the
// person's name, and sizes, shapes and colors are the app's.
type Avatar struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Src is the picture; an empty source is none. An AvatarImage with a
	// source of its own takes its place.
	Src     core.ImageSource
	SrcFunc func() core.ImageSource
	// Name is what assistive technology says, unless Label does, and the
	// fallback's initials when Fallback is nil.
	Name string
	// Label is what assistive technology says, over Name; LabelFunc is
	// one that follows what it reads, over both.
	Label     string
	LabelFunc func() string
	// Decorative hides it from assistive technology, a picture beside the
	// name it shows, as HTML's alt="".
	Decorative bool
	// FallbackDelay is how long the fallback waits while the image loads,
	// so one that loads within it shows without the fallback flashing
	// first; math.Inf(1) is no fallback while it loads. In milliseconds,
	// as TSX's fallbackDelay.
	FallbackDelay float64
	// KeepPrevious keeps the picture that showed while a new source
	// loads, rather than the fallback; the new one replaces it once it has
	// loaded, and the fallback shows if it fails.
	KeepPrevious bool
	// OnStatusChange hears the image's status change.
	OnStatusChange func(status AvatarStatus)
	// Parts leaves the image and the fallback out: the app places an
	// AvatarImage and an AvatarFallback among Children.
	Parts      bool
	Fallback   core.Node
	Class      string
	Style      core.Style
	StyleFunc  func() core.Style
	ImageClass string
	ImageStyle core.Style
	// ImageResizeMode is how the image fills the avatar.
	ImageResizeMode core.ResizeMode
	FallbackClass   string
	FallbackStyle   core.Style
	Children        []core.Node
	TestID          string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// avatarCtl is what an Avatar's parts find of it.
type avatarCtl struct {
	name   string
	src    func() core.ImageSource
	source *core.Memo[core.ImageSource]
	// own is the source an AvatarImage brings, over the avatar's.
	own    *core.Signal[func() core.ImageSource]
	status *core.Signal[AvatarStatus]
	set    func(AvatarStatus)
	// waited is the fallback's delay over; previous is the picture kept
	// while a new one loads, none when it is empty.
	waited   *core.Signal[bool]
	previous *core.Signal[core.ImageSource]
}

func (c *avatarCtl) loaded() bool { return c.status.Get() == AvatarLoaded }

// keeping says the previous picture shows in place of the current one.
func (c *avatarCtl) keeping() bool { return !c.loaded() && !c.previous.Get().Empty() }

var avatarKey = core.NewKey[*avatarCtl]("base.avatar", nil)

// Render implements core.Node.
func (a Avatar) Render(cx *core.Scope) core.Node {
	own := core.NewSignalFunc[func() core.ImageSource](cx, nil, func(a, b func() core.ImageSource) bool { return a == nil && b == nil })
	src := func() core.ImageSource {
		if f := own.Get(); f != nil {
			return f()
		}
		if a.SrcFunc != nil {
			return a.SrcFunc()
		}
		return a.Src
	}
	source := core.NewMemoFunc(cx, src, core.ImageSource.Same)
	statusOf := func(s core.ImageSource) AvatarStatus {
		switch {
		case s.Empty():
			return AvatarIdle
		case s.Pixels != nil || s.Offscreen != nil:
			// Pixels and drawings load nothing and fire no events.
			return AvatarLoaded
		}
		return AvatarLoading
	}
	status := core.NewSignal(cx, statusOf(source.GetUntracked()))
	previous := core.NewSignalFunc(cx, core.ImageSource{}, func(a, b core.ImageSource) bool { return a.Same(b) })
	shown := core.ImageSource{}
	reported := AvatarIdle
	set := func(next AvatarStatus) {
		status.Set(next)
		switch next {
		case AvatarLoaded:
			shown = core.Untracked(cx, src)
			previous.Set(core.ImageSource{})
		case AvatarError, AvatarIdle:
			shown = core.ImageSource{}
			previous.Set(core.ImageSource{})
		}
		if reported != next {
			reported = next
			if a.OnStatusChange != nil {
				a.OnStatusChange(next)
			}
		}
	}
	cx.Effect(func() {
		next := statusOf(source.Get())
		cx.Untrack(func() {
			if a.KeepPrevious && next == AvatarLoading && !shown.Empty() {
				previous.Set(shown)
			}
			set(next)
		})
	})
	delay, forever := fallbackDelay(a.FallbackDelay)
	waits := func(s AvatarStatus) bool { return s == AvatarLoading && (forever || delay > 0) }
	waited := core.NewSignal(cx, !waits(status.GetUntracked()))
	var stop func() bool
	cx.Effect(func() {
		waiting := waits(status.Get())
		cx.Untrack(func() {
			if stop != nil {
				stop()
				stop = nil
			}
			waited.Set(!waiting)
			if waiting && !forever {
				stop = cx.AfterFunc(delay, func() { waited.Set(true) })
			}
		})
	})
	avatarKey.Provide(cx, &avatarCtl{name: a.Name, src: src, source: source, own: own, status: status, set: set, waited: waited, previous: previous})
	label := a.Label
	if label == "" {
		label = a.Name
	}
	children := a.Children
	if !a.Parts {
		children = append([]core.Node{AvatarFallback{Class: a.FallbackClass, Style: a.FallbackStyle, Children: nodes(a.Fallback)},
			AvatarImage{Class: a.ImageClass, Style: a.ImageStyle, ResizeMode: a.ImageResizeMode}}, a.Children...)
	}
	if a.LabelFunc != nil {
		label = ""
	}
	named := label != "" || a.LabelFunc != nil
	important := core.ImportantAuto
	if a.Decorative || !named {
		important = core.ImportantNoHideDescendants
	}
	return a.apply(a.Ref, core.View{Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, Role: core.RoleImage, Label: label, LabelFunc: a.LabelFunc, TestID: a.TestID, OnLayout: a.OnLayout, Tooltip: a.Tooltip,
		Accessible: !a.Decorative && named, ImportantForAccessibility: important,
		Children: children})
}

// nodes is n alone, or none when it is nil.
func nodes(n core.Node) []core.Node {
	if n == nil {
		return nil
	}
	return []core.Node{n}
}

// avatarFull is a part as large as its avatar.
var avatarFull = core.Style{Width: core.Pct(100), Height: core.Pct(100)}

// AvatarFallback is what the Avatar around it shows while it has no
// picture: before its image loads, once FallbackDelay has passed, when it
// fails and when there is none. Its children are what it shows, the
// name's initials when it has none. It is as large as the avatar unless
// its style says otherwise.
type AvatarFallback struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (f AvatarFallback) Render(cx *core.Scope) core.Node {
	c := avatarKey.Use(cx)
	when := func() bool { return true }
	if c != nil {
		when = func() bool { return !c.loaded() && c.waited.Get() && !c.keeping() }
	}
	return core.Show{When: when, Then: func(*core.Scope) core.Node {
		content := f.Children
		if len(content) == 0 && c != nil {
			content = []core.Node{core.Text{Content: initials(c.name)}}
		}
		return f.apply(f.Ref, core.View{Class: f.Class, Style: avatarFull.Merge(f.Style), StyleFunc: f.StyleFunc, TestID: f.TestID,
			AccessibilityElementsHidden: func() bool { return true }, Children: content})
	}}
}

// AvatarImage is the picture of the Avatar around it, laid over the
// avatar and transparent until it has loaded, so loading lays nothing out
// again; while KeepPrevious keeps a picture, that one shows in its place.
// Its loading is the avatar's status.
type AvatarImage struct {
	// Ref is its image's, as a core.Image's.
	Ref *core.Ref
	// Src is a source of its own, any a core.Image takes, over the
	// avatar's Src, which then drives the avatar's status; SrcFunc is one
	// that follows what it reads. Pixels and offscreen drawings load
	// nothing, so they are loaded as soon as they are set.
	Src     core.ImageSource
	SrcFunc func() core.ImageSource
	// OnLoadStart, OnProgress, OnLoad, OnError and OnLoadEnd hear its
	// loading, as a core.Image's, the previous picture's excepted.
	OnLoadStart func()
	OnProgress  func(loaded, total int64)
	OnLoad      func(pixels core.Size)
	OnError     func(err error)
	OnLoadEnd   func()
	// PartStates styles the image in the states it returns, as a
	// core.Image's.
	PartStates func() core.PartStates
	Class      string
	Style      core.Style
	StyleFunc  func() core.Style
	// ResizeMode is how the image fills the avatar.
	ResizeMode core.ResizeMode
	TestID     string
}

// Render implements core.Node.
func (i AvatarImage) Render(cx *core.Scope) core.Node {
	c := avatarKey.Use(cx)
	if c == nil {
		return nil
	}
	if own := i.source(); own != nil {
		c.own.Set(own)
		cx.Cleanup(func() { c.own.Set(nil) })
	}
	inset := core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}
	image := func(source func() core.ImageSource, opacity func() float32, events bool) core.Image {
		img := core.Image{Ref: i.Ref, Class: i.Class, Source: core.Untracked(cx, source), ResizeMode: i.ResizeMode, Style: inset.Merge(i.Style), TestID: i.TestID,
			PartStates: i.PartStates, ElementsHidden: true,
			StyleFunc: func() core.Style {
				var s core.Style
				if i.StyleFunc != nil {
					s = i.StyleFunc()
				}
				return s.Merge(core.Style{Opacity: core.Alpha(opacity())})
			}}
		if events {
			img.OnProgress, img.OnLoadEnd = i.OnProgress, i.OnLoadEnd
			img.OnLoadStart = func() {
				c.set(AvatarLoading)
				if i.OnLoadStart != nil {
					i.OnLoadStart()
				}
			}
			img.OnLoad = func(pixels core.Size) {
				c.set(AvatarLoaded)
				if i.OnLoad != nil {
					i.OnLoad(pixels)
				}
			}
			img.OnError = func(err error) {
				c.set(AvatarError)
				if i.OnError != nil {
					i.OnError(err)
				}
			}
		} else {
			img.Ref, img.TestID = nil, ""
		}
		return img
	}
	kept := core.Dynamic(func(*core.Scope) core.Node {
		// The previous picture, under the new one until it has loaded.
		p := c.previous.Get()
		if p.Empty() {
			return nil
		}
		return image(func() core.ImageSource { return p }, func() float32 { return 1 }, false)
	})
	current := core.Dynamic(func(*core.Scope) core.Node {
		// An image of its own for each source, so a late event of the old
		// one is not heard as the new one's.
		if c.source.Get().Empty() {
			return nil
		}
		return image(c.src, func() float32 {
			if c.loaded() {
				return 1
			}
			return 0
		}, true)
	})
	return core.Group([]core.Node{kept, current})
}

// source is the image's own source, nil when it takes the avatar's.
func (i AvatarImage) source() func() core.ImageSource {
	switch {
	case i.SrcFunc != nil:
		return i.SrcFunc
	case !i.Src.Empty():
		return func() core.ImageSource { return i.Src }
	}
	return nil
}

// fallbackDelay is FallbackDelay's milliseconds as a delay, and whether it
// never ends, past what a timer waits (2^31 - 1 ms, as the web's).
func fallbackDelay(ms float64) (time.Duration, bool) {
	switch {
	case math.IsNaN(ms) || ms <= 0:
		return 0, false
	case ms > math.MaxInt32:
		return 0, true
	}
	return time.Duration(ms * float64(time.Millisecond)), false
}

// initials are name's as gpui-component's avatar takes them: the first
// characters of its first two words, upper case; a single word gives its
// first two letters, or in a script without letter case its first
// character, which stands for a name there.
func initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}
	first := []rune(words[0])
	var picked []rune
	switch {
	case len(words) > 1:
		picked = []rune{first[0], []rune(words[1])[0]}
	case unicode.IsUpper(first[0]) || unicode.IsLower(first[0]):
		picked = first[:min(2, len(first))]
	default:
		picked = first[:1]
	}
	return strings.ToUpper(string(picked))
}

// AvatarGroup is a row of avatars that shows the first few and stands for
// the rest with Overflow, after them while more people are in it. Its
// overlap, rings and the overflow's shape are the app's, and assistive
// technology hears a group.
type AvatarGroup struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Limit is how many of its avatars show, 3 when 0 and none when
	// negative; the others make no views.
	Limit int
	// Total is how many people it stands for when the app passes only the
	// first; 0 is its children's number.
	Total int
	// Overflow stands for the people not shown; the app writes the count.
	Overflow core.Node
	// OverflowLabel is what assistive technology says of it; without it,
	// its content.
	OverflowLabel string
	OverflowClass string
	OverflowStyle core.Style
	Class         string
	Style         core.Style
	StyleFunc     func() core.Style
	Children      []core.Node
	Label         string
	TestID        string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (g AvatarGroup) Render(*core.Scope) core.Node {
	limit := g.Limit
	if limit == 0 {
		limit = 3
	}
	children := g.Children[:max(min(limit, len(g.Children)), 0)]
	total := g.Total
	if total <= 0 {
		total = len(g.Children)
	}
	children = slices.Clip(children)
	if total > len(children) && g.Overflow != nil {
		children = append(children, core.View{Accessible: g.OverflowLabel != "", Label: g.OverflowLabel,
			Class: g.OverflowClass, Style: g.OverflowStyle, Children: []core.Node{g.Overflow}})
	}
	return g.apply(g.Ref, core.View{Class: g.Class, Style: g.Style, StyleFunc: g.StyleFunc, Role: core.RoleGroup, Label: g.Label, TestID: g.TestID, OnLayout: g.OnLayout, Tooltip: g.Tooltip,
		Children: children})
}
