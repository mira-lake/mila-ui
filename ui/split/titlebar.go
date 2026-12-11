package split

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ChromeStyle selects which platform window chrome TitleBar renders.
type ChromeStyle uint8

const (
	// ChromeAuto resolves to ChromeMac on darwin, ChromeWeb on js and wasip1,
	// and ChromeWindows on all other desktop targets.
	ChromeAuto ChromeStyle = iota
	// ChromeWindows aligns Leading over RailWidth and renders optional
	// right-edge WindowControls.
	ChromeWindows
	// ChromeMac clears Context.TitleBar().Left for macOS traffic lights and
	// omits Windows caption controls.
	ChromeMac
	// ChromeWeb represents a browser host with no native window title bar chrome.
	ChromeWeb
)

func toCoreChromeStyle(style ChromeStyle) splitcore.ChromeStyle {
	switch style {
	case ChromeWindows:
		return splitcore.ChromeWindows
	case ChromeMac:
		return splitcore.ChromeMac
	case ChromeWeb:
		return splitcore.ChromeWeb
	default:
		return splitcore.ChromeAuto
	}
}

func fromCoreChromeStyle(style splitcore.ChromeStyle) ChromeStyle {
	switch style {
	case splitcore.ChromeWindows:
		return ChromeWindows
	case splitcore.ChromeMac:
		return ChromeMac
	case splitcore.ChromeWeb:
		return ChromeWeb
	default:
		return ChromeAuto
	}
}

// ResolveChromeStyle resolves ChromeAuto for the current runtime.GOOS target:
// darwin maps to ChromeMac, js and wasip1 map to ChromeWeb, and all other
// targets map to ChromeWindows. Explicit ChromeStyle values are returned
// unchanged.
func ResolveChromeStyle(style ChromeStyle) ChromeStyle {
	return fromCoreChromeStyle(splitcore.ResolveChromeStyle(toCoreChromeStyle(style), runtime.GOOS))
}

// TitleBarOptions configures a cross-platform desktop window title bar for
// frameless windows and ShellLayout headers. The zero value is valid and
// resolves platform chrome automatically with a 34-DIP bar height and a 44-DIP
// leading rail alignment width.
type TitleBarOptions struct {
	// Chrome selects the target platform chrome style. Zero (ChromeAuto)
	// resolves via ResolveChromeStyle.
	Chrome ChromeStyle
	// Height overrides the bar height in DIPs. Non-positive or non-finite values
	// default to 34 DIP, matching ShellLayout's default TitleBarHeight.
	Height float32
	// RailWidth sets the leading alignment width in DIPs when macOS traffic-light
	// clearance is not active. Non-positive or non-finite values default to
	// 44 DIP so Leading centers directly above a 44-DIP navigation rail.
	RailWidth float32
	// Background overrides the title bar surface fill. When its alpha channel is
	// zero, TitleBar uses the theme surface token for the active appearance.
	Background ui.Color
	// Leading renders optional leading controls (for example a sidebar toggle).
	Leading func()
	// Center renders optional centered content inside the open draggable bar.
	Center func()
	// Trailing renders optional controls before right-edge Windows caption controls.
	Trailing func()
	// WindowControls optionally renders standard Minimize, Maximize/Restore, and
	// Close caption buttons on the right edge when resolved chrome is ChromeWindows.
	WindowControls *WindowControlsOptions
	// Label optionally sets an accessible landmark label on the title bar.
	Label string
}

// ChromeSurface returns the shared desktop shell chrome fill token used by
// TitleBar, navigation rails, and left navigation sidebars across Light, Dark,
// and Pure Black appearances.
func ChromeSurface(tok theme.Tokens) ui.Color {
	fill := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceDark {
		fill = tok.Surface.Inset
	}
	return tok.RestingSurface(fill)
}

func defaultTitleBarBackground(tok theme.Tokens) ui.Color {
	return ChromeSurface(tok)
}

// TitleBar renders a full-width draggable desktop window title bar adapted to
// the resolved platform ChromeStyle.
//
// Open bar regions act as native window drag handles (DragWindow) without
// blocking interactive controls placed in Leading, Center, Trailing, or
// WindowControls. On ChromeMac, TitleBar clears Context.TitleBar().Left before
// Leading and omits Windows caption controls. When resolved chrome is
// ChromeWeb, TitleBar returns a hidden zero-footprint element without invoking
// slot callbacks or rendering caption controls.
func TitleBar(c *ui.Context, o TitleBarOptions) ui.Element {
	bar := c.TitleBar()
	plan := splitcore.PlanTitleBar(splitcore.TitleBarInput{
		Chrome:            toCoreChromeStyle(o.Chrome),
		GOOS:              runtime.GOOS,
		Height:            o.Height,
		RailWidth:         o.RailWidth,
		SystemLeftInset:   bar.Left,
		SystemRightInset:  bar.Right,
		HasLeading:        o.Leading != nil,
		HasWindowControls: o.WindowControls != nil,
	})
	if !plan.Visible {
		return ui.Box(c).Size(0, 0).Shrink(0).Hidden(true).AccessHidden(true)
	}

	tok := theme.TokensOf(c)
	bg := o.Background
	if bg.A == 0 {
		bg = defaultTitleBarBackground(tok)
	}

	row := ui.Row(c).
		FillWidth().
		Height(plan.Height).
		MaxHeightPercent(100).
		Shrink(0).
		MinWidth(0).
		Direction(ui.LeftToRight).
		AlignItems(ui.Center).
		Background(bg).
		DragWindow()
	if o.Label != "" {
		row.Role(ui.RoleRegion).Label(o.Label)
	}

	return row.Children(func() {
		if plan.MacLeftInset > 0 {
			c.Key("titlebar-mac-left")
			ui.Box(c).Width(plan.MacLeftInset).FillHeight().Shrink(0)
			if plan.ShowLeading {
				c.Key("titlebar-leading")
				ui.Row(c).Padding(0, theme.SpaceTight, 0, theme.SpaceTight).
					FillHeight().Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					o.Leading()
				})
			}
		} else if plan.LeadingAlignsToRail {
			c.Key("titlebar-leading")
			ui.Row(c).Width(plan.RailWidth).FillHeight().Shrink(0).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				o.Leading()
			})
		}

		c.Key("titlebar-center")
		center := ui.Row(c).Grow(1).MinWidth(0).FillHeight().
			AlignItems(ui.Center).Justify(ui.Center)
		if o.Center != nil {
			center.Padding(0, theme.SpaceTight, 0, theme.SpaceTight).Clip().Children(func() {
				o.Center()
			})
		}

		if o.Trailing != nil {
			c.Key("titlebar-trailing")
			ui.Row(c).Shrink(0).FillHeight().
				Padding(0, theme.SpaceTight, 0, theme.SpaceTight).
				AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				o.Trailing()
			})
		}

		if plan.ShowWindowControls {
			c.Key("titlebar-window-controls")
			WindowControls(c, *o.WindowControls)
		} else if plan.ShowMacRightSpacer {
			c.Key("titlebar-mac-right")
			ui.Box(c).Width(plan.MacRightInset).FillHeight().Shrink(0)
		}
	})
}
