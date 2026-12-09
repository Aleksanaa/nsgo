package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// interactionLook computes pre-resolved visual-only patches for hover and
// active states so platforms can paint pointer feedback on the main thread
// immediately without waiting for an engine round trip. It returns nil when
// the node has no eligible hover/active visual overrides.
func (n *node) interactionLook(current driver.ViewStyle) *driver.InteractionLook {
	s := n.style
	hasHover := s.Hover != nil
	hasActive := s.Active != nil && n.takesPresses()
	if (!hasHover && !hasActive) || s.GroupStyle != nil || current.Effects != nil || current.Transition != (driver.Transition{}) {
		return nil
	}
	p := n.labelProps()
	if p.Disabled || n.part.Disabled {
		return nil
	}
	restStyle := *s
	if n.states&(stateHovered|statePressed) != 0 {
		restStyle = n.resolveWithoutHoverActive(&p)
	}
	restVS := restStyle.viewStyle(n.frame.Size, n.color, n.rtl)
	restVS.Clip = restVS.Clip || n.confines
	if restVS.Material == 0 {
		restVS.Material = n.material
	}
	restVS.Elevation = n.elevation
	restVS.Hidden = current.Hidden
	if restVS.Effects != nil || restVS.Transition != (driver.Transition{}) {
		return nil
	}

	var hoverPatch, activePatch *driver.VisualPatch
	if hasHover {
		hoverPatch = diffVisualPatch(restStyle, s.Hover, restVS, n.frame.Size, n.color, n.rtl)
	}
	if hasActive {
		activePatch = diffVisualPatch(restStyle, s.Active, restVS, n.frame.Size, n.color, n.rtl)
	}
	if hoverPatch == nil && activePatch == nil {
		return nil
	}
	return &driver.InteractionLook{
		Rest:   restPatchFor(restVS, hoverPatch, activePatch),
		Hover:  hoverPatch,
		Active: activePatch,
	}
}

// resolveWithoutHoverActive resolves n's style with hovered and pressed cleared
// so InteractionLook.Rest stays accurate even while the node is currently hovered
// or pressed on the engine side.
func (n *node) resolveWithoutHoverActive(p *driver.ViewProps) Style {
	own := *n.base
	if n.dyn != nil {
		own = own.Merge(*n.dyn)
	}
	merged := n.withClasses(own)
	st := n.states &^ (stateHovered | statePressed)
	if n.part.Focused {
		st |= stateFocused
	}
	out := merged.withStates(statesOf(st, p, n.part.Data), shownStates{})
	if n.cls != nil && n.cls.related && n.cls.important != &zeroStyle {
		out = mergeStyles(out, *n.cls.important)
	}
	if out.hasZeroSentinel() {
		out = out.unzeroed()
	}
	n.applyEnvStyle(&out)
	return out
}

// diffVisualPatch returns a VisualPatch when stateStyle only sets main-thread-safe
// visual properties (background, border color, opacity, transform) with no layout,
// text, backdrop, cursor or effect changes.
func diffVisualPatch(restStyle Style, stateStyle *Style, restVS driver.ViewStyle, size Size, color Color, rtl bool) *driver.VisualPatch {
	if stateStyle == nil {
		return nil
	}
	visual := Style{
		Background:   stateStyle.Background,
		BorderColor:  stateStyle.BorderColor,
		BorderColors: stateStyle.BorderColors,
		Opacity:      stateStyle.Opacity,
		Transform:    stateStyle.Transform,
		Transforms:   stateStyle.Transforms,
	}
	if !sameStyle(stateStyle, &visual) {
		return nil
	}
	merged := mergeStyles(restStyle, *stateStyle)
	if merged.hasZeroSentinel() {
		merged = merged.unzeroed()
	}
	targetVS := merged.viewStyle(size, color, rtl)
	targetVS.Clip = restVS.Clip
	targetVS.Material, targetVS.Elevation = restVS.Material, restVS.Elevation
	targetVS.Hidden = restVS.Hidden
	if targetVS.Effects != nil {
		return nil
	}

	var patch driver.VisualPatch
	changed := false
	if targetVS.Background != restVS.Background {
		patch.Background = targetVS.Background
		patch.HasBackground = true
		changed = true
	}
	if targetVS.BorderColor != restVS.BorderColor {
		patch.BorderColor = targetVS.BorderColor
		patch.HasBorderColor = true
		changed = true
	}
	if targetVS.BorderColors != restVS.BorderColors {
		patch.BorderColors = targetVS.BorderColors
		patch.HasBorderColors = true
		changed = true
	}
	if targetVS.Opacity != restVS.Opacity {
		patch.Opacity = targetVS.Opacity
		patch.HasOpacity = true
		changed = true
	}
	if targetVS.Transform != restVS.Transform {
		patch.Transform = targetVS.Transform
		patch.HasTransform = true
		changed = true
	}
	if !changed {
		return nil
	}
	if patch.Apply(restVS) != targetVS {
		return nil
	}
	return &patch
}

// restPatchFor captures the rest values of every visual field touched by hover
// or active patches so leaving hover/active restores rest immediately on the
// main thread even before the engine commit arrives.
func restPatchFor(restVS driver.ViewStyle, hover, active *driver.VisualPatch) *driver.VisualPatch {
	var p driver.VisualPatch
	for _, src := range []*driver.VisualPatch{hover, active} {
		if src == nil {
			continue
		}
		if src.HasBackground {
			p.Background = restVS.Background
			p.HasBackground = true
		}
		if src.HasBorderColor {
			p.BorderColor = restVS.BorderColor
			p.HasBorderColor = true
		}
		if src.HasBorderColors {
			p.BorderColors = restVS.BorderColors
			p.HasBorderColors = true
		}
		if src.HasOpacity {
			p.Opacity = restVS.Opacity
			p.HasOpacity = true
		}
		if src.HasTransform {
			p.Transform = restVS.Transform
			p.HasTransform = true
		}
	}
	return &p
}
