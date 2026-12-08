package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const sidebarChromeDefaultHeight float32 = 36

func sidebarSeamColor(tok theme.Tokens) ui.Color {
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
	Background ui.Color
	// Label optionally names the header group for assistive technology.
	Label string
	// Leading renders optional reading-start content (such as a brand control).
	Leading func(*ui.Context)
	// Trailing renders optional reading-end action controls.
	Trailing func(*ui.Context)
}

// Header renders a fixed-height skyline-aligned sidebar top chrome row with an
// optional bottom seam border, leading slot, flexible draggable middle spacer,
// and trailing actions slot.
func Header(c *ui.Context, o HeaderOptions) ui.Element {
	tok := theme.TokensOf(c)
	height := o.Height
	if height <= 0 {
		height = sidebarChromeDefaultHeight
	}
	padX := o.Padding
	if padX <= 0 {
		padX = theme.SpaceTight
	}

	row := ui.Row(c).FillWidth().MinWidth(0).Height(height).Shrink(0).
		Padding(0, padX).AlignItems(ui.Center).Gap(theme.SpaceMicro)
	if !o.HideBottomBorder {
		row.BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(sidebarSeamColor(tok))
	}
	if o.Background.A > 0 {
		row.Background(o.Background)
	}
	if o.Label != "" {
		row.Label(o.Label)
	}

	row.Children(func() {
		if o.Leading != nil {
			c.Key("leading")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				o.Leading(c)
			})
		}

		spacer := ui.Box(c.Key("spacer")).Grow(1).MinWidth(0).FillHeight()
		if !o.NoDrag {
			spacer.DragWindow()
		}

		if o.Trailing != nil {
			c.Key("trailing")
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				o.Trailing(c)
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
	Background ui.Color
	// Label optionally names the footer container for assistive technology.
	Label string
	// Content renders children inside the vertically centered footer band.
	Content func(*ui.Context)
}

// Footer renders a theme-aware top divider above a fixed-height sidebar footer
// band aligned horizontally with [NavRail]'s bottom band.
func Footer(c *ui.Context, o FooterOptions) ui.Element {
	tok := theme.TokensOf(c)
	height := o.Height
	if height <= 0 {
		height = sidebarChromeDefaultHeight
	}
	padX := o.Padding
	if padX <= 0 {
		padX = theme.SpaceTight
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Shrink(0)
	if o.Background.A > 0 {
		root.Background(o.Background)
	}
	if o.Label != "" {
		root.Label(o.Label)
	}
	root.Children(func() {
		if !o.HideTopDivider {
			c.Key("divider")
			divider.Divider(c, divider.Options{
				Hairline: tok.Mode != theme.AppearanceLight,
			})
		}
		c.Key("band")
		band := ui.Row(c).FillWidth().MinWidth(0).Height(height).Shrink(0).
			Padding(0, padX).AlignItems(ui.Center)
		if o.Content != nil {
			band.Children(func() {
				o.Content(c)
			})
		}
	})
	return root
}
