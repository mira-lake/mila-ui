package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultWindowCaptionIconSize float32 = 13

// WindowControlsOptions configures standard desktop window caption controls
// (Minimize, Maximize/Restore, Close) for frameless ShellLayout headers.
// Leaving a callback nil disables its corresponding button cleanly.
type WindowControlsOptions struct {
	// ButtonWidth overrides each caption button width in DIPs. Zero uses 46 DIP.
	ButtonWidth float32
	// ButtonWidthFunc optionally supplies a reactive caption button width.
	ButtonWidthFunc func() float32
	// Maximized switches the middle button between Maximize and Restore.
	Maximized bool
	// MaximizedFunc optionally supplies a reactive maximized state override.
	MaximizedFunc func() bool
	// MinimizeLabel, MaximizeLabel, RestoreLabel, and CloseLabel optionally
	// override the localized default accessible names and tooltips.
	MinimizeLabel string
	MaximizeLabel string
	RestoreLabel  string
	CloseLabel    string
	// OnMinimize, OnToggleMaximize, and OnClose run when their caption buttons
	// are activated.
	OnMinimize       func()
	OnToggleMaximize func()
	OnClose          func()
	// MinimizeDisabled, MaximizeDisabled, and CloseDisabled optionally disable
	// individual caption buttons even when a callback is provided.
	MinimizeDisabled     bool
	MinimizeDisabledFunc func() bool
	MaximizeDisabled     bool
	MaximizeDisabledFunc func() bool
	CloseDisabled        bool
	CloseDisabledFunc    func() bool
}

// WindowControls renders desktop Minimize, Maximize/Restore, and Close caption
// buttons stretched to fill the enclosing shell titlebar height.
func WindowControls(o WindowControlsOptions) ui.Element {
	c := ui.Current()
	row := ui.Row().Style(
		s.Shrink(0),
		s.Height(s.Fill),
		s.Align(s.Stretch),
	)
	tokens := paintutil.ObserveTheme(row)

	widthMemo := ui.NewMemo(func() float32 {
		return splitcore.WindowCaptionWidth(readers.Resolve(o.ButtonWidth, o.ButtonWidthFunc))
	})
	maxMemo := ui.NewMemo(func() bool {
		return readers.Resolve(o.Maximized, o.MaximizedFunc)
	})

	minLabelMemo := ui.NewMemo(func() string {
		if o.MinimizeLabel != "" {
			return o.MinimizeLabel
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlMinimize", nil)
	})
	maxLabelMemo := ui.NewMemo(func() string {
		if maxMemo.Get() {
			if o.RestoreLabel != "" {
				return o.RestoreLabel
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlRestore", nil)
		}
		if o.MaximizeLabel != "" {
			return o.MaximizeLabel
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlMaximize", nil)
	})
	closeLabelMemo := ui.NewMemo(func() string {
		if o.CloseLabel != "" {
			return o.CloseLabel
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlClose", nil)
	})

	minDisabled := ui.NewMemo(func() bool {
		return readers.Resolve(o.MinimizeDisabled, o.MinimizeDisabledFunc) || o.OnMinimize == nil
	})
	maxDisabled := ui.NewMemo(func() bool {
		return readers.Resolve(o.MaximizeDisabled, o.MaximizeDisabledFunc) || o.OnToggleMaximize == nil
	})
	closeDisabled := ui.NewMemo(func() bool {
		return readers.Resolve(o.CloseDisabled, o.CloseDisabledFunc) || o.OnClose == nil
	})

	return row.Children(func() {
		renderWindowCaptionButton("win-min", tokens, widthMemo, minLabelMemo, func() *ui.SVG { return icons.Minus() }, false, minDisabled, o.OnMinimize)
		renderWindowCaptionButton("win-max", tokens, widthMemo, maxLabelMemo, func() *ui.SVG {
			if maxMemo.Get() {
				return icons.Copy()
			}
			return icons.Square()
		}, false, maxDisabled, o.OnToggleMaximize)
		renderWindowCaptionButton("win-close", tokens, widthMemo, closeLabelMemo, func() *ui.SVG { return icons.X() }, true, closeDisabled, o.OnClose)
	})
}

func renderWindowCaptionButton(
	key string,
	tokens ui.Reader[*theme.Tokens],
	width ui.Reader[float32],
	label ui.Reader[string],
	iconFn func() *ui.SVG,
	danger bool,
	disabled ui.Reader[bool],
	onClick func(),
) {
	hidePress := ui.NewSignal(false)
	btn := ui.ButtonBase().
		Key(key).
		Style(
			s.Height(s.Fill),
			s.Shrink(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if tok == nil {
					tok = theme.TokensPtrFor(nil)
				}
				hoverBG := tok.Action.GhostHover
				pressBG := tok.Action.GhostPressed
				activeIcon := tok.Text.Primary
				if danger {
					hoverBG = tok.Status.Danger.Fill
					pressBG = tok.Status.Danger.FillPressed
					activeIcon = tok.Status.Danger.OnFill
				}
				return s.Of(
					s.Width(width.Get()),
					s.Cursor(s.CursorPointer),
					s.Background(s.Transparent),
					s.TextColor(tok.Text.Secondary),
					s.Hover(s.Background(hoverBG), s.TextColor(activeIcon)),
					s.When(!hidePress.Get(), s.Pressed(s.Background(pressBG), s.TextColor(activeIcon))),
					s.Disabled(
						s.Cursor(s.CursorDefault),
						s.Background(s.Transparent),
						s.TextColor(tok.Disabled.Icon),
					),
				)
			}),
		).
		Label(label.Get).
		Tooltip(label.Get).
		Disabled(disabled.Get).
		DimDisabled(false)

	ui.Effect(func() {
		tok := tokens.Get()
		if tok == nil {
			tok = theme.TokensPtrFor(nil)
		}
		tok.ConfigureFocusRing(btn, false)
	})

	if onClick != nil {
		bindCaptionInput(btn, hidePress, disabled, onClick)
	}

	btn.Children(func() {
		ui.Icon(iconFn).
			Style(
				s.Width(defaultWindowCaptionIconSize),
				s.Height(defaultWindowCaptionIconSize),
			).
			AccessHidden(true)
	})
}

func bindCaptionInput(btn ui.Element, hidePress *ui.Signal[bool], disabled ui.Reader[bool], onClick func()) {
	// Capture can move to another button without resetting the native pressed style.
	var held bool
	var generation uint64
	cancel := func() {
		if held {
			held = false
			generation++
			hidePress.Set(true)
		}
	}
	btn.OnPressOutside(cancel).OnFocus(func(focused bool) {
		if !focused {
			cancel()
		}
	})
	btn.OnPress(func(down bool) {
		held = down
		if down {
			hidePress.Set(false)
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 {
			held = true
			hidePress.Set(false)
		}
	})
	guard := mount.GuardPress(btn, paintutil.ObserveHost(btn), func() uint64 { return generation }, disabled.Peek)
	btn.OnClick(func() {
		if guard.AllowClick() {
			onClick()
		}
	})
}
