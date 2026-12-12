package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sidebarChromeDefaultHeight float32 = 36

func sidebarSeamColor(tok theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Border.Base
	}
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

// HeaderOptions configures [Header], a skyline-aligned sidebar top bar with a
// theme-aware bottom seam border, optional leading and trailing slots, and an
// optional native window-drag spacer between them.
type HeaderOptions struct {
	// Height sets the header height in DIPs. Values <= 0 default to 36 DIP.
	Height float32
	// Padding sets horizontal padding in DIPs. Values <= 0 default to theme.SpaceTight.
	Padding float32
	// HideBottomBorder omits the 1-DIP theme-aware bottom seam border.
	HideBottomBorder bool
	// NoDrag disables native DragWindow behavior on the flexible middle spacer.
	// The zero value keeps open header space draggable for desktop windows.
	NoDrag bool
	// Background optionally fills the header background. Zero alpha leaves it
	// transparent so the enclosing sidebar surface shows through.
	Background s.Color
	// Label optionally names the header group for assistive technology.
	Label string
	// Leading renders optional reading-start content (such as a brand control).
	Leading func()
	// Trailing renders optional reading-end action controls.
	Trailing func()
}

// Header renders a fixed-height skyline-aligned sidebar top chrome row with an
// optional bottom seam border, leading slot, flexible draggable middle spacer,
// and trailing actions slot.
func Header(o HeaderOptions) ui.Element {

	tok := theme.TokensOf()
	height := o.Height
	if height <= 0 {
		height = sidebarChromeDefaultHeight
	}
	padX := o.Padding
	if padX <= 0 {
		padX = theme.SpaceTight
	}

	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height), s.NoShrink(true), s.Padding(0, padX), s.Align(s.Center), s.Gap(theme.SpaceMicro))
	if !o.HideBottomBorder {
		row.Style(s.BorderWidth(0, 0, theme.BorderWidthBase, 0), s.BorderColor(func() s.Color { return sidebarSeamColor(*tok.Get()) }))
	}
	if o.Background.IsSet() {
		row.Style(s.Background(o.Background))
	}
	if o.Label != "" {
		row.Label(o.Label)
	}

	row.Children(func() {
		if o.Leading != nil {

			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				o.Leading()
			})
		}

		spacer := ui.Box().Key("spacer").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
		if !o.NoDrag {
			spacer.DragWindow()
		}

		if o.Trailing != nil {

			ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
				o.Trailing()
			})
		}
	})
	return row
}

// FooterOptions configures [Footer], a skyline-aligned sidebar bottom band
// paired with a theme-aware top divider so its baseline aligns with [NavRail].
type FooterOptions struct {
	// Height sets the footer content band height in DIPs (excluding the 1-DIP
	// top divider). Values <= 0 default to 36 DIP.
	Height float32
	// Padding sets horizontal padding in DIPs. Values <= 0 default to theme.SpaceTight.
	Padding float32
	// HideTopDivider omits the theme-aware top divider above the footer band.
	HideTopDivider bool
	// Background optionally fills the footer container background. Zero alpha
	// leaves it transparent so the enclosing sidebar surface shows through.
	Background s.Color
	// Label optionally names the footer container for assistive technology.
	Label string
	// Content renders children inside the vertically centered footer band.
	Content func()
}

// Footer renders a theme-aware top divider above a fixed-height sidebar footer
// band aligned horizontally with [NavRail]'s bottom band.
func Footer(o FooterOptions) ui.Element {

	tok := theme.TokensOf()
	height := o.Height
	if height <= 0 {
		height = sidebarChromeDefaultHeight
	}
	padX := o.Padding
	if padX <= 0 {
		padX = theme.SpaceTight
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true))
	if o.Background.IsSet() {
		root.Style(s.Background(o.Background))
	}
	if o.Label != "" {
		root.Label(o.Label)
	}
	root.Children(func() {
		if !o.HideTopDivider {

			railDivider(tok, false)
		}

		band := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height), s.NoShrink(true), s.Padding(0, padX), s.Align(s.Center))
		if o.Content != nil {
			band.Children(func() {
				o.Content()
			})
		}
	})
	return root
}

func railDivider(tok ui.Reader[*theme.Tokens], decorative bool) {
	ui.DynamicOn(func() bool { return tok.Get().Mode != theme.AppearanceLight }, func(hairline bool) {
		divider.Divider(divider.Options{Hairline: hairline, Decorative: decorative})
	})
}
