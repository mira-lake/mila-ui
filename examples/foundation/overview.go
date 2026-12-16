// Package foundationexamples contains canonical, compilable Mila UI design foundation usage examples.
package foundationexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Surfaces demonstrates adopting a single appearance at the window root and
// building a floating surface with semantic text roles.
//
//mila:example DesignFoundation-01#surfaces
func Surfaces() {
	// Adopt a single appearance at the window root.
	appearance := theme.NewAppearance(theme.AppearanceOptions{
		Mode:         theme.AppearanceBlack,
		HighContrast: false,
	})
	tokens := theme.AdoptAppearance(appearance)
	ui.Column().Style(style.Padding(theme.SpaceControl),
		theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Floating })).
		MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() }).
		Children(func() {
			ui.Text("OLED panel").Style(style.TextColor(style.Palette.Text))
			ui.Text("Space and strokes separate black surfaces.").Style(
				style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Secondary })))
		})
}

// Colors demonstrates semantic brand, accent, and status color swatches.
//
//mila:example DesignFoundation-01#colors
func Colors() {
	for _, color := range []func(*theme.Tokens) style.Color{
		func(p *theme.Tokens) style.Color { return p.Brand.Primary },
		func(p *theme.Tokens) style.Color { return p.Native.Accent },
		func(p *theme.Tokens) style.Color { return p.Native.Danger },
		func(p *theme.Tokens) style.Color { return p.Action.DangerFill },
		func(p *theme.Tokens) style.Color { return p.Native.Success },
		func(p *theme.Tokens) style.Color { return p.Native.Warning },
	} {
		ui.Box().Style(style.Width(44), style.Height(24), theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Radius(tok.Radius.Control), style.Background(color(tok)))
		}))
	}
	// Canvas text roles include Text.Primary, Text.Secondary, Text.Tertiary and Text.Muted.
}

// Emphasis demonstrates button emphasis hierarchy across variants.
//
//mila:example DesignFoundation-01#emphasis
func Emphasis() {
	for _, action := range []struct {
		label   string
		variant button.Variant
	}{
		{"Apply", button.Primary},
		{"Save draft", button.Neutral},
		{"More", button.Quiet},
		{"Delete", button.Danger},
	} {
		button.Button(action.label, button.Options{
			Style: button.Style{Variant: action.variant},
		})
	}
}

// States demonstrates ready, busy, unavailable, and toggled button states.
//
//mila:example DesignFoundation-01#states
func States() {
	button.Button("Ready", button.Options{
		Style: button.Style{Variant: button.Primary},
	})
	theme.WithReducedMotion(ui.NewSignal(true), func() {
		button.LoadingButton("Processing", button.Options{
			Style: button.Style{Variant: button.Primary, Busy: prop.True},
		})
	})
	button.Button("Unavailable", button.Options{
		Style: button.Style{Variant: button.Primary},
	}).Disabled(true)
	selected := ui.NewSignal(true)
	button.ToggleButton(selected, "Fast mode", button.Options{Icon: icons.Zap})
}

// Composition demonstrates combining mode, toggle, and primary actions in one bar.
//
//mila:example DesignFoundation-01#composition
func Composition() {
	fast, edit, applied := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	button.ActionGroup().Style(style.Gap(12)).Children(func() {
		button.ModeButton(edit, [2]button.ButtonMode{
			{Label: prop.Str("Review"), Icon: icons.Eye},
			{Label: prop.Str("Edit"), Icon: icons.Pencil},
		}, button.Style{})
		button.ToggleButton(fast, "Fast", button.Options{Icon: icons.Zap})
		button.Button("Apply changes", button.Options{
			Style: button.Style{Variant: button.Primary}, Icon: icons.Check,
		}).OnClick(func() { applied.Set(true) })
	})
	ui.Show(applied.Get, func() { ui.Text("Applied") })
}

// Typography demonstrates semantic UI text roles grouped by hierarchy.
//
//mila:example DesignFoundation-01#type
func Typography(role, title, section, body, help, metadata string) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(role).Style(theme.TextRoleStyle(theme.TextCaption))
			ui.Text(title).Style(theme.TextRoleStyle(theme.TextTitle))
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			ui.Text(section).Style(theme.TextRoleStyle(theme.TextSection))
			ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				ui.Text(body).Style(theme.TextRoleStyle(theme.TextBody))
				ui.Text(help).Style(theme.TextRoleStyle(theme.TextBody))
			})
		})
		ui.Text(metadata).Style(theme.TextRoleStyle(theme.TextCaption))
	})
}

// ReadingTypography demonstrates configuring a Markdown reader with the reading type scale.
//
//mila:example DesignFoundation-01#reading-type
func ReadingTypography(reader *markdown.State, source string) {
	// Keep one reader per document and window. The host limits the column
	// to 760 DIP and supplies 20 DIP of inner padding.
	tokens := theme.TokensOf()
	markdown.Reader(reader, source, markdown.MarkdownReaderOptions{
		BodySize:   tokens.Peek().Typography.ReadingSize,
		HideHeader: true,
	})
	// Body 16 / line height 1.7. Heading and spacing ratios scale together.
	// Omit BodySize for the compact 14 DIP reader baseline.
}

// Geometry demonstrates spacing, radius, icon, and capacity track geometry tokens.
//
//mila:example DesignFoundation-01#geometry
func Geometry() {
	ui.Column().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceSection),
		theme.Style(func(tok *theme.Tokens) style.Attr { return style.Radius(tok.Radius.Panel) })).
		Children(func() {
			ui.Icon(icons.Sparkles()).Style(style.Width(theme.IconDefault), style.Height(theme.IconDefault))
			ui.Box().Style(style.Height(theme.CapacityTrackHeight), style.Radius(theme.CapacityTrackRadius))
		})
}

// Sizes demonstrates the standard button size scale.
//
//mila:example DesignFoundation-01#sizes
func Sizes(label string) {
	for _, size := range []button.Size{button.Small, button.Medium, button.Large} {
		button.Button(label, button.Options{Style: button.Style{Size: size}})
	}
}
