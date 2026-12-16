package foundationexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TypeRamp demonstrates applying standard typographic role styles.
//
//mila:example DesignFoundation-03#type-ramp
func TypeRamp() {
	ui.Text("Page title").Style(theme.TextRoleStyle(theme.TextTitle))
	ui.Text("Subsection heading").Style(theme.TextRoleStyle(theme.TextHeading))
	ui.Text("Section heading").Style(theme.TextRoleStyle(theme.TextSection))
	ui.Text("Explanatory copy with 1.6 line height.").Style(theme.TextRoleStyle(theme.TextBody))
	ui.Text("tok.Surface.Canvas").Style(theme.TextRoleStyle(theme.TextMono))
}

// SpaceRadius demonstrates spacing, concentric nested radii, and pill radii.
//
//mila:example DesignFoundation-03#space-radius
func SpaceRadius() {
	ui.Column().Style(style.Gap(theme.SpaceTight), style.Padding(theme.SpaceHairline),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Base), style.Radius(tok.Radius.Panel))
		})).Children(func() {
		ui.Box().Style(style.Height(theme.ControlHeightSmall), theme.Style(func(tok *theme.Tokens) style.Attr {
			inner := theme.NestedRadius(tok.Radius.Panel, theme.SpaceHairline+theme.BorderWidthBase)
			return style.Radius(inner)
		}))
		ui.Box().Style(style.Height(theme.ControlHeightCompact), style.Radius(theme.RadiusPill))
	})
}

// ElevationShadows demonstrates applying card and modal shadow tokens with paired surfaces and borders.
//
//mila:example DesignFoundation-03#elevation-shadows
func ElevationShadows() {
	ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		return style.Of(tok.Shadow.Card.Attr(), style.Background(tok.Surface.Raised),
			style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Base), style.Radius(tok.Radius.Card))
	}))
	ui.Box().Style(theme.Style(func(tok *theme.Tokens) style.Attr {
		return style.Of(tok.Shadow.Modal.Attr(), style.Background(tok.Surface.Overlay),
			style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Floating), style.Radius(tok.Radius.Panel))
	}))
}

// ControlAlignment demonstrates aligning buttons, inputs, and segmented controls on the shared height scale.
//
//mila:example DesignFoundation-03#control-alignment
func ControlAlignment() {
	// Buttons, inputs and segmented items share the control height scale.
	query, mode := ui.NewSignal(""), ui.NewSignal("light")
	options := []segmented.SegmentOption{{ID: "light", Label: "Light"}, {ID: "dark", Label: "Dark"}}
	ui.Row().Style(style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
		button.Button("Apply", button.Options{Style: button.Style{Variant: button.Primary, Size: button.Medium}})
		input.Input(query, input.Options{Label: prop.Str("Filter"), Size: button.Medium})
		segmented.Segmented(mode, options, segmented.Options{Label: prop.Str("Mode"), Size: button.Medium})
	})
}

// MotionScale demonstrates reacting to the reduced-motion preference with duration tokens.
//
//mila:example DesignFoundation-03#motion-scale
func MotionScale() {
	// Follow the window policy and the system setting for reduced motion.
	reduced := motion.Reduced()
	duration := ui.NewMemo(func() time.Duration {
		if reduced.Get() {
			return theme.DurationInstant
		}
		return theme.DurationNormal
	})
	ui.Text(func() string { return duration.Get().String() }).Style(theme.TextRoleStyle(theme.TextMono))
}
