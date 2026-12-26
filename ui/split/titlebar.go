package split

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// frameless windows and application shell headers. The zero value is valid and
// resolves platform chrome automatically with a 34-DIP bar height and a 44-DIP
// leading rail alignment width.
type TitleBarOptions struct {
	// Chrome selects the target platform chrome style. Zero (ChromeAuto)
	// resolves via ResolveChromeStyle.
	Chrome ChromeStyle
	// Height overrides the bar height in DIPs. Non-positive or non-finite values
	// default to 34 DIP, matching the default desktop shell title bar height.
	Height float32
	// RailWidth sets the leading alignment width in DIPs when macOS traffic-light
	// clearance is not active. Non-positive or non-finite values default to
	// 44 DIP so Leading centers directly above a 44-DIP navigation rail.
	RailWidth float32
	// Background overrides the title bar surface fill. When unset or transparent,
	// TitleBar uses ChromeSurface for the active theme tokens.
	Background s.Color
	// Leading renders optional leading controls (for example a sidebar toggle).
	Leading func()
	// HideLeading optionally hides Leading reactively when Leading is non-nil.
	// Nil defaults to false, showing Leading whenever Leading != nil.
	HideLeading prop.Bool
	// Center renders optional centered content inside the open draggable bar.
	Center func()
	// Trailing renders optional controls before right-edge Windows caption controls.
	Trailing func()
	// WindowControls optionally renders standard Minimize, Maximize/Restore, and
	// Close caption buttons on the right edge when resolved chrome is ChromeWindows.
	WindowControls *WindowControlsOptions
	// Label optionally sets an accessible landmark label on the title bar.
	Label prop.Text
}

// ChromeSurface returns the shared desktop shell chrome fill token used by
// TitleBar, navigation rails, and left navigation sidebars across Light, Dark,
// and Pure Black appearances. When tok is nil, it falls back to the active
// window's scoped tokens (or default Light tokens outside a window).
func ChromeSurface(tok *theme.Tokens) s.Color {
	if tok == nil {
		if mount.CurrentOrNil() != nil {
			tok = theme.TokensOf().Peek()
		} else {
			tok = theme.TokensPtrFor(nil)
		}
	}
	fill := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceDark {
		fill = tok.Surface.Inset
	}
	return tok.RestingSurface(fill)
}

func effectiveTitleBarBackground(bg s.Color, tok *theme.Tokens) s.Color {
	if !bg.IsSet() || (!bg.Themed() && bg.A == 0) {
		return ChromeSurface(tok)
	}
	return bg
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
func TitleBar(o TitleBarOptions) ui.Element {
	if ResolveChromeStyle(o.Chrome) == ChromeWeb {
		return ui.Box().Style(s.Width(0), s.Height(0), s.Shrink(0)).Hidden(true).AccessHidden(true)
	}

	c := ui.Current()
	barReader := c.TitleBar()
	coreChrome := toCoreChromeStyle(o.Chrome)

	planMemo := ui.NewMemoFunc(func() *splitcore.TitleBarPlan {
		bar := barReader.Get()
		value := splitcore.PlanTitleBar(splitcore.TitleBarInput{
			Chrome:            coreChrome,
			GOOS:              runtime.GOOS,
			Height:            o.Height,
			RailWidth:         o.RailWidth,
			SystemLeftInset:   bar.Left,
			SystemRightInset:  bar.Right,
			HasLeading:        o.Leading != nil && !prop.ReadBool(o.HideLeading),
			HasWindowControls: o.WindowControls != nil,
		})
		return &value
	}, func(a, b *splitcore.TitleBarPlan) bool { return *a == *b })

	visibleMemo := ui.NewMemo(func() bool { return planMemo.Get().Visible })

	row := ui.Row().Direction(ui.LeftToRight).DragWindow()
	tokens := paintutil.ObserveTheme(row)

	row.Style(
		s.Align(s.Center),
		s.MinWidth(0),
		s.Shrink(0),
		s.Dynamic(func() s.Attr {
			p := planMemo.Get()
			if !p.Visible {
				return s.Of(s.Width(0), s.Height(0))
			}
			bg := effectiveTitleBarBackground(o.Background, tokens.Get())
			return s.Of(
				s.Width(s.Fill),
				s.Height(p.Height),
				s.MaxHeight(s.Percent(100)),
				s.Background(bg),
			)
		}),
	).Hidden(func() bool {
		return !visibleMemo.Get()
	}).AccessHidden(func() bool {
		return !visibleMemo.Get()
	})

	if o.Label != nil {
		row.Role(ui.RoleRegion).Label(func() string {
			return prop.ReadText(o.Label)
		})
	}

	return row.Children(func() {
		ui.Show(visibleMemo, func() {
			ui.Show(func() bool { return planMemo.Get().MacLeftInset > 0 }, func() {
				ui.Box().Key("titlebar-mac-left").Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Dynamic(func() s.Attr {
						return s.Width(planMemo.Get().MacLeftInset)
					}),
				)
			})
			ui.Show(func() bool {
				p := planMemo.Get()
				return p.MacLeftInset > 0 && p.ShowLeading
			}, func() {
				ui.Row().Key("titlebar-mac-leading").Style(
					s.Padding(0, theme.SpaceTight, 0, theme.SpaceTight),
					s.Height(s.Fill),
					s.Shrink(0),
					s.Align(s.Center),
					s.Justify(s.Center),
				).Children(func() {
					if o.Leading != nil {
						o.Leading()
					}
				})
			})
			ui.Show(func() bool {
				p := planMemo.Get()
				return p.MacLeftInset <= 0 && p.LeadingAlignsToRail
			}, func() {
				ui.Row().Key("titlebar-rail-leading").Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Dynamic(func() s.Attr {
						return s.Width(planMemo.Get().RailWidth)
					}),
				).Children(func() {
					if o.Leading != nil {
						o.Leading()
					}
				})
			})

			center := ui.Row().Key("titlebar-center").Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Height(s.Fill),
				s.Align(s.Center),
				s.Justify(s.Center),
			)
			if o.Center != nil {
				center.Style(
					s.Padding(0, theme.SpaceTight, 0, theme.SpaceTight),
					s.Overflow(s.Clip),
				).Children(func() {
					o.Center()
				})
			}

			if o.Trailing != nil {
				ui.Row().Key("titlebar-trailing").Style(
					s.Shrink(0),
					s.Height(s.Fill),
					s.Padding(0, theme.SpaceTight, 0, theme.SpaceTight),
					s.Align(s.Center),
					s.Gap(theme.SpaceMicro),
				).Children(func() {
					o.Trailing()
				})
			}

			ui.Show(func() bool { return planMemo.Get().ShowWindowControls }, func() {
				if o.WindowControls != nil {
					WindowControls(*o.WindowControls).Key("titlebar-window-controls")
				}
			})
			ui.Show(func() bool {
				p := planMemo.Get()
				return !p.ShowWindowControls && p.ShowMacRightSpacer
			}, func() {
				ui.Box().Key("titlebar-mac-right").Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Dynamic(func() s.Attr {
						return s.Width(planMemo.Get().MacRightInset)
					}),
				)
			})
		})
	})
}
