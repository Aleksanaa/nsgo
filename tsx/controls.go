package tsx

import (
	"reflect"
	"slices"

	"github.com/nsgo-dev/nsgo/tsx/internal/js"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// The controls of nsgo/base that NSH 0.4.0 added, as Go components, a
// Register per set of events, as each names what its OnChange gives.

var controlEnums = []Option{
	Enum(map[string]base.Axis{"horizontal": base.Horizontal, "vertical": base.Vertical}),
	Enum(map[string]base.LinkOpenWith{"system": base.LinkOpenSystem, "app": base.LinkOpenApp}),
	Enum(map[string]base.SliderScale{"linear": base.SliderLinear, "logarithmic": base.SliderLogarithmic}),
	Enum(map[string]base.AvatarStatus{"idle": base.AvatarIdle, "loading": base.AvatarLoading, "loaded": base.AvatarLoaded,
		"error": base.AvatarError}),
	Enum(map[string]base.PaginationItemKind{"previous": base.PaginationPrevious, "page": base.PaginationPage,
		"ellipsis": base.PaginationEllipsis, "next": base.PaginationNext}),
	Enum(map[string]base.ScrollbarMode{"scrolling": base.ScrollbarScrolling, "hover": base.ScrollbarHover,
		"always": base.ScrollbarAlways}),
	Enum(map[string]base.ScrollbarEntrance{"fade": base.ScrollbarFade, "slideAndFade": base.ScrollbarSlideAndFade}),
	Rename("PreviousLabel", "previousAccessibilityLabel"),
	Rename("NextLabel", "nextAccessibilityLabel"), Rename("OverflowLabel", "overflowAccessibilityLabel"),
}

func init() {
	Optional[base.TreeItem]("Children", "Disabled")
	Fields[base.TreeItem](map[string]string{"ID": "id"})
	Fields[base.TreeEntry](map[string]string{"ID": "id"})
	Optional[base.ScrollbarMotion]("Idle", "Enter", "Exit", "Entrance", "ThumbHoverEntrance")
	Optional[base.ScrollbarLook]("Class", "Style", "ThumbClass", "ThumbStyle", "Label")
	Fields[base.ScrollbarLook](map[string]string{"Label": "accessibilityLabel"})
	Optional[base.ScrollbarTheme]("Mode", "Motion", "MinThumbLength", "Vertical", "Horizontal")
	Fields[base.PaginationItem](map[string]string{})
	Fields[base.SliderThumb](map[string]string{"Label": "accessibilityLabel"})
	options := func(extra ...Option) []Option {
		return slices.Concat([]Option{SandboxSafe()}, controlEnums, rovingEnums, extra)
	}
	Register("nsgo/base", map[string]core.Node{"Toggle": base.Toggle{}}, options(Event("OnChange", "pressed"), Event("OnChangeEvent", "pressed", "press", "reason"))...)
	Register("nsgo/base", map[string]core.Node{
		"ToggleGroup":        base.ToggleGroup{},
		"Toolbar":            base.Toolbar{},
		"ToolbarGroup":       base.ToolbarGroup{},
		"ToolbarSeparator":   base.ToolbarSeparator{},
		"Link":               base.Link{},
		"AccordionItem":      base.AccordionItem{},
		"AccordionHeader":    base.AccordionHeader{},
		"AccordionTrigger":   base.AccordionTrigger{},
		"AccordionPanel":     base.AccordionPanel{},
		"CollapsibleTrigger": base.CollapsibleTrigger{},
		"CollapsiblePanel":   base.CollapsiblePanel{},
	}, options(Event("OnOpen", "href"))...)
	Register("nsgo/base", map[string]core.Node{"Accordion": base.Accordion{}}, options(Event("OnChange", "value", "press"))...)
	Register("nsgo/base", map[string]core.Node{"Avatar": base.Avatar{}}, options(Event("OnStatusChange", "status"),
		custom("SrcFunc", func(p *props, v reflect.Value) {
			if p.has("src") {
				v.Set(reflect.ValueOf(func() core.ImageSource { return p.r.imageSource(p.get("src")) }))
			}
		}, "src?: ImageSource"),
		custom("Decorative", func(p *props, v reflect.Value) {
			v.SetBool(p.has("accessibilityLabel") && p.str("accessibilityLabel") == "")
		}))...)
	Register("nsgo/base", map[string]core.Node{"AvatarGroup": base.AvatarGroup{}}, options(
		custom("Children", func(p *props, v reflect.Value) {
			var nodes []core.Node
			for _, item := range p.r.arrayItems(p.get("children")) {
				nodes = append(nodes, lazy{p.r, p.n, func() js.Value { return item }})
			}
			v.Set(reflect.ValueOf(nodes))
		}, "children?: JSX.Element | readonly JSX.Element[]"))...)
	Register("nsgo/base", map[string]core.Node{"Pagination": base.Pagination{}}, options(Event("OnChange", "page"))...)
	Register("nsgo/base", map[string]core.Node{"Slider": base.Slider{}}, options(
		Default("Max", float64(100)), Default("Step", float64(1)),
		typed("Value", custom("Value", func(p *props, v reflect.Value) {
			if p.has("value") {
				v.Set(reflect.ValueOf(func() base.SliderValue { return sliderValue(p.r, p.get("value")) }))
			}
		}, "value?: SliderValue"), reflect.TypeFor[base.SliderValue]()),
		custom("DefaultValue", func(p *props, v reflect.Value) {
			v.Set(reflect.ValueOf(sliderValue(p.r, p.get("defaultValue"))))
		}, "defaultValue?: SliderValue"),
		custom("OnChange", sliderEvent("onChange"), "onChange?: (e: { value: SliderValue }) => void"),
		custom("OnChangeEnd", sliderEvent("onChangeEnd"), "onChangeEnd?: (e: { value: SliderValue }) => void"),
		custom("Thumbs", sliderThumbs, "thumbs?: readonly { ref?: ViewRef | null; accessibilityLabel?: string; testID?: string }[]"),
		custom("TrackRef", refProp("trackRef"), "trackRef?: ViewRef | null"),
		custom("IndicatorRef", refProp("indicatorRef"), "indicatorRef?: ViewRef | null"),
		custom("RangeRef", refProp("rangeRef"), "rangeRef?: ViewRef | null"),
		Omit("TrackHooks", "IndicatorHooks", "RangeHooks"))...)
	Register("nsgo/base", map[string]core.Node{"Rating": base.Rating{}}, options(Event("OnChange", "value"),
		custom("Star", ratingStar, "star?: (index: number, fill: () => number) => JSX.Element"))...)
	Register("nsgo/base", map[string]core.Node{"NumberInput": base.NumberInput{}}, options(Event("OnChange", "value"), Event("OnSubmit", "value"))...)
	Register("nsgo/base", map[string]core.Node{"OtpInput": base.OtpInput{}}, options(Event("OnChange", "value"), Event("OnComplete", "value"))...)
	Register("nsgo/base", map[string]core.Node{"Tree": base.Tree{}}, options(Event("OnExpandedChange", "expanded"),
		Event("OnSelectedChange", "selected"), Event("OnExpand", "id"), Event("OnCollapse", "id"), Event("OnAction", "id"))...)
	Register("nsgo/base", map[string]core.Node{
		"Carousel":               base.Carousel{},
		"CarouselContent":        base.CarouselContent{},
		"CarouselItem":           base.CarouselItem{},
		"CarouselPrevious":       base.CarouselPrevious{},
		"CarouselNext":           base.CarouselNext{},
		"CarouselPagination":     base.CarouselPagination{},
		"CarouselPaginationItem": base.CarouselPaginationItem{},
	}, options(Event("OnChange", "index"))...)
	Register("nsgo/base", map[string]core.Node{"Scrollbar": base.Scrollbar{}}, options(
		Flag("Horizontal", "axis", "horizontal", `"horizontal" | "vertical"`),
		custom("Scroll", func(p *props, v reflect.Value) {
			v.Set(reflect.ValueOf(func() *core.Ref {
				if n := p.r.nodeOf(p.get("scroll")); n != nil {
					return n.ref
				}
				return nil
			}))
		}, "scroll?: ViewRef | null"))...)
	// A theme restyles the whole window's scroll bars, not a sandbox's alone.
	RegisterStatics("nsgo/base", "Scrollbar", map[string]any{"setTheme": base.SetScrollbarTheme})
	Shape("SliderValue", `export type SliderValue = number | readonly number[];`, func(base.SliderValue) map[string]any { return nil }, nil)
}

// sliderValue reads a number or an array of them, a thumb each.
func sliderValue(r *runtime, v js.Value) base.SliderValue {
	if !defined(v) {
		return nil
	}
	if items := r.arrayItems(v); items != nil {
		out := make(base.SliderValue, len(items))
		for i, x := range items {
			out[i] = x.ToFloat()
		}
		return out
	}
	return base.SliderValue{v.ToFloat()}
}

// sliderEvent gives prop's handler { value }, a number for one thumb, else
// an array of them.
func sliderEvent(prop string) func(p *props, v reflect.Value) {
	return func(p *props, v reflect.Value) {
		h := p.handler(prop)
		if h == nil {
			return
		}
		r := p.r
		v.Set(reflect.ValueOf(func(value base.SliderValue) {
			o := r.vm.NewObject()
			if len(value) == 1 {
				_ = o.Set("value", value[0])
			} else {
				items := make([]any, len(value))
				for i, x := range value {
					items[i] = x
				}
				_ = o.Set("value", r.vm.NewArray(items...))
			}
			h(o)
		}))
	}
}

// ratingStar draws each star with the star prop, which reads its fill
// through an accessor that follows the score.
func ratingStar(p *props, v reflect.Value) {
	if !p.has("star") {
		return
	}
	r := p.r
	v.Set(reflect.ValueOf(func(i int, fill func() float64) core.Node {
		render := p.peek("star")
		f := r.accessor(func() js.Value { return r.vm.ToValue(fill()) })
		return r.region(func() js.Value { return r.call(render, r.vm.ToValue(i), f) })
	}))
}

// refProp reads prop's ref alone, for a part's ref beside the one the
// node's ref reaches.
func refProp(prop string) func(p *props, v reflect.Value) {
	return func(p *props, v reflect.Value) {
		if x := p.get(prop); defined(x) {
			v.Set(p.r.decode(x, v.Type()))
		}
	}
}

// sliderThumbs reads thumbs, each's ref, label and test ID; the node's ref
// reaches the first thumb unless it has its own.
func sliderThumbs(p *props, v reflect.Value) {
	var thumbs []base.SliderThumb
	if x := p.get("thumbs"); defined(x) {
		thumbs = p.r.decode(x, v.Type()).Interface().([]base.SliderThumb)
	}
	if len(thumbs) == 0 {
		thumbs = []base.SliderThumb{{}}
	}
	if thumbs[0].Ref == nil {
		thumbs[0].Ref = p.n.ref
	}
	v.Set(reflect.ValueOf(thumbs))
}

// scrollbarTheme is the ScrollbarTheme a view's scrollbar prop gives, nil
// for true, false and none.
func (r *runtime) scrollbarTheme(v js.Value) core.ScrollbarMaker {
	o, ok := v.(*js.Object)
	if !ok || !defined(v) {
		return nil
	}
	theme := new(base.ScrollbarTheme)
	reflect.ValueOf(theme).Elem().Set(r.decode(o, reflect.TypeFor[base.ScrollbarTheme]()))
	return theme
}
