package split

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	// ChromeFunc optionally supplies a reactive ChromeStyle override; when
	// non-nil it takes precedence over Chrome.
	ChromeFunc func() ChromeStyle
	// Height overrides the bar height in DIPs. Non-positive or non-finite values
	// default to 34 DIP, matching ShellLayout's default TitleBarHeight.
	Height float32
	// HeightFunc optionally supplies a reactive bar height override.
	HeightFunc func() float32
	// RailWidth sets the leading alignment width in DIPs when macOS traffic-light
	// clearance is not active. Non-positive or non-finite values default to
	// 44 DIP so Leading centers directly above a 44-DIP navigation rail.
	RailWidth float32
	// RailWidthFunc optionally supplies a reactive rail alignment width override.
	RailWidthFunc func() float32
	// Background overrides the title bar surface fill. When unset or transparent,
	// TitleBar uses ChromeSurface for the active theme tokens.
	Background s.Color
	// BackgroundFunc optionally supplies a reactive background color override.
	BackgroundFunc func() s.Color
	// Leading renders optional leading controls (for example a sidebar toggle).
	Leading func()
	// ShowLeadingFunc optionally controls whether Leading mounts when Leading
	// is non-nil. When nil, Leading is shown whenever Leading != nil.
	ShowLeadingFunc func() bool
	// Center renders optional centered content inside the open draggable bar.
	Center func()
	// Trailing renders optional controls before right-edge Windows caption controls.
	Trailing func()
	// WindowControls optionally renders standard Minimize, Maximize/Restore, and
	// Close caption buttons on the right edge when resolved chrome is ChromeWindows.
	WindowControls *WindowControlsOptions
	// Label optionally sets an accessible landmark label on the title bar.
	Label string
	// LabelFunc optionally supplies a reactive accessible landmark label.
	LabelFunc func() string
}

// ChromeSurface returns the shared desktop shell chrome fill token used by
// TitleBar, navigation rails, and left navigation sidebars across Light, Dark,
// and Pure Black appearances.
func ChromeSurface(tok theme.Tokens) s.Color {
	fill := tok.Surface.Subtle
	if tok.Mode == theme.AppearanceDark {
		fill = tok.Surface.Inset
	}
	return tok.RestingSurface(fill)
}

func defaultTitleBarBackground(tok theme.Tokens) s.Color {
	return ChromeSurface(tok)
}

func effectiveTitleBarBackground(bg s.Color, tok *theme.Tokens) s.Color {
	if !bg.IsSet() || (!bg.Themed() && bg.A == 0) {
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		return defaultTitleBarBackground(*tok)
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
	c := ui.Current()
	barReader := c.TitleBar()

	readChrome := func() ChromeStyle {
		if o.ChromeFunc != nil {
			return o.ChromeFunc()
		}
		return o.Chrome
	}
	readShowLeading := func() bool {
		if o.Leading == nil {
			return false
		}
		if o.ShowLeadingFunc != nil {
			return o.ShowLeadingFunc()
		}
		return true
	}

	// Fast-path static ChromeWeb: return a zero-footprint hidden element without
	// invoking any slot callbacks or mounting caption controls.
	if o.ChromeFunc == nil && ResolveChromeStyle(o.Chrome) == ChromeWeb {
		return ui.Box().Style(s.Width(0), s.Height(0), s.Shrink(0)).Hidden(true).AccessHidden(true)
	}

	planMemo := ui.NewMemo(func() splitcore.TitleBarPlan {
		bar := barReader.Get()
		return splitcore.PlanTitleBar(splitcore.TitleBarInput{
			Chrome:            toCoreChromeStyle(readChrome()),
			GOOS:              runtime.GOOS,
			Height:            readers.Resolve(o.Height, o.HeightFunc),
			RailWidth:         readers.Resolve(o.RailWidth, o.RailWidthFunc),
			SystemLeftInset:   bar.Left,
			SystemRightInset:  bar.Right,
			HasLeading:        readShowLeading(),
			HasWindowControls: o.WindowControls != nil,
		})
	})

	visibleMemo := ui.NewMemo(func() bool { return planMemo.Get().Visible })
	macLeftMemo := ui.NewMemo(func() bool { return planMemo.Get().MacLeftInset > 0 })
	macLeadingMemo := ui.NewMemo(func() bool {
		p := planMemo.Get()
		return p.MacLeftInset > 0 && p.ShowLeading
	})
	railLeadingMemo := ui.NewMemo(func() bool {
		p := planMemo.Get()
		return p.MacLeftInset <= 0 && p.LeadingAlignsToRail
	})
	showWinControlsMemo := ui.NewMemo(func() bool { return planMemo.Get().ShowWindowControls })
	showMacRightMemo := ui.NewMemo(func() bool {
		p := planMemo.Get()
		return !p.ShowWindowControls && p.ShowMacRightSpacer
	})

	row := ui.Row().Direction(ui.LeftToRight).DragWindow()
	probe := attachDisabledProbe(row, false, nil)
	tokens := probe.tokens()

	readBG := func() s.Color {
		if o.BackgroundFunc != nil {
			return o.BackgroundFunc()
		}
		return o.Background
	}

	row.Style(
		s.Align(s.Center),
		s.MinWidth(0),
		s.Shrink(0),
		s.Dynamic(func() s.Attr {
			p := planMemo.Get()
			if !p.Visible {
				return s.Of(s.Width(0), s.Height(0))
			}
			bg := effectiveTitleBarBackground(readBG(), tokens.Get())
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

	if o.Label != "" || o.LabelFunc != nil {
		row.Role(ui.RoleRegion).Label(func() string {
			return readers.Resolve(o.Label, o.LabelFunc)
		})
	}

	return row.Children(func() {
		ui.Show(visibleMemo, func() {
			ui.Show(macLeftMemo, func() {
				ui.Box().Key("titlebar-mac-left").Style(
					s.Height(s.Fill),
					s.Shrink(0),
					s.Dynamic(func() s.Attr {
						return s.Width(planMemo.Get().MacLeftInset)
					}),
				)
			})
			ui.Show(macLeadingMemo, func() {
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
			ui.Show(railLeadingMemo, func() {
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

			ui.Show(showWinControlsMemo, func() {
				if o.WindowControls != nil {
					WindowControls(*o.WindowControls).Key("titlebar-window-controls")
				}
			})
			ui.Show(showMacRightMemo, func() {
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
