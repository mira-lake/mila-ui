package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultWindowCaptionIconSize float32 = 13

// WindowControlsOptions configures standard desktop window caption controls
// (Minimize, Maximize/Restore, Close) for frameless ShellLayout headers.
// Leaving a callback nil disables its corresponding button cleanly.
type WindowControlsOptions struct {
	// ButtonWidth overrides each caption button width in DIPs. Zero uses 46 DIP.
	ButtonWidth float32
	// Maximized switches the middle button between Maximize and Restore.
	Maximized prop.Bool
	// MinimizeLabel optionally overrides the localized accessible name and tooltip for Minimize.
	MinimizeLabel prop.Text
	// MaximizeLabel optionally overrides the localized accessible name and tooltip for Maximize.
	MaximizeLabel prop.Text
	// RestoreLabel optionally overrides the localized accessible name and tooltip for Restore.
	RestoreLabel prop.Text
	// CloseLabel optionally overrides the localized accessible name and tooltip for Close.
	CloseLabel prop.Text
	// OnMinimize runs when the Minimize caption button is activated; nil disables it.
	OnMinimize func()
	// OnToggleMaximize runs when the Maximize/Restore caption button is activated; nil disables it.
	OnToggleMaximize func()
	// OnClose runs when the Close caption button is activated; nil disables it.
	OnClose func()
	// MinimizeDisabled optionally disables the Minimize button even when OnMinimize is set.
	MinimizeDisabled prop.Bool
	// MaximizeDisabled optionally disables the Maximize/Restore button even when OnToggleMaximize is set.
	MaximizeDisabled prop.Bool
	// CloseDisabled optionally disables the Close button even when OnClose is set.
	CloseDisabled prop.Bool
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
	width := splitcore.WindowCaptionWidth(o.ButtonWidth)

	readMaximized := func() bool {
		return prop.ReadBool(o.Maximized)
	}
	minLabelMemo := ui.NewMemo(func() string {
		if l := prop.ReadText(o.MinimizeLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlMinimize", nil)
	})
	maxLabelMemo := ui.NewMemo(func() string {
		if readMaximized() {
			if l := prop.ReadText(o.RestoreLabel); l != "" {
				return l
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlRestore", nil)
		}
		if l := prop.ReadText(o.MaximizeLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlMaximize", nil)
	})
	closeLabelMemo := ui.NewMemo(func() string {
		if l := prop.ReadText(o.CloseLabel); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "windowControlClose", nil)
	})

	return row.Children(func() {
		renderWindowCaptionButton(c, "win-min", tokens, width, minLabelMemo, func() *ui.SVG { return icons.Minus() }, false, o.MinimizeDisabled, o.OnMinimize)
		renderWindowCaptionButton(c, "win-max", tokens, width, maxLabelMemo, func() *ui.SVG {
			if readMaximized() {
				return icons.Copy()
			}
			return icons.Square()
		}, false, o.MaximizeDisabled, o.OnToggleMaximize)
		renderWindowCaptionButton(c, "win-close", tokens, width, closeLabelMemo, func() *ui.SVG { return icons.X() }, true, o.CloseDisabled, o.OnClose)
	})
}

func renderWindowCaptionButton(
	c *ui.Context,
	key string,
	tokens ui.Reader[*theme.Tokens],
	width float32,
	label ui.Reader[string],
	iconFn func() *ui.SVG,
	danger bool,
	disabledProp prop.Bool,
	onClick func(),
) {
	if tokens == nil {
		tokens = theme.TokensOf()
	}
	hidePress := ui.NewSignal(false).OwnedWrite()
	btn := ui.ButtonBase().
		Key(key).
		Style(
			s.Width(width),
			s.Height(s.Fill),
			s.Shrink(0),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				hoverBG := tok.Action.GhostHover
				pressBG := tok.Action.GhostPressed
				activeIcon := tok.Text.Primary
				if danger {
					hoverBG = tok.Status.Danger.Fill
					pressBG = tok.Status.Danger.FillPressed
					activeIcon = tok.Status.Danger.OnFill
				}
				return s.Of(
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
		DimDisabled(false)

	if onClick == nil {
		btn.Disabled(true)
	} else if disabledProp != nil {
		btn.Disabled(disabledProp)
	}

	paintutil.BindFocusRing(btn, tokens, nil)

	if onClick != nil {
		bindCaptionInput(c, btn, hidePress, disabledProp, onClick)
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

func bindCaptionInput(c *ui.Context, btn ui.Element, hidePress *ui.Signal[bool], disabledProp prop.Bool, onClick func()) {
	probe := paintutil.DisabledProbe(btn)
	effDis := paintutil.EffectiveDisabled(btn)
	var alive = true
	var pointerActive, pointerCanceled, pointerReleased bool
	var spaceActive, spaceCanceled bool
	var blockClick bool

	ui.OnCleanup(func() { alive = false })

	isDisabledNow := func() bool {
		if !alive || !btn.Valid() {
			return true
		}
		if disabledProp != nil && ui.Untrack(disabledProp) {
			return true
		}
		return paintutil.DisabledNow(btn, probe)
	}

	cancelPointer := func() {
		if pointerActive {
			pointerCanceled = true
			hidePress.Set(true)
		}
	}

	ui.Watch(effDis.Get, func(dis, _ bool) {
		if dis {
			cancelPointer()
			if spaceActive {
				spaceCanceled = true
			}
		}
	})

	btn.OnPressOutside(cancelPointer).OnFocus(func(focused bool) {
		if !focused {
			cancelPointer()
			if spaceActive {
				spaceCanceled = true
			}
		}
	})
	btn.OnPress(func(down bool) {
		if down {
			hidePress.Set(false)
		}
	})

	btn.ObserveInput(func(ev ui.InputEvent) {
		if !alive || !btn.Valid() {
			return
		}
		switch ev.Kind {
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				pointerReleased = true
			}
		case ui.InputKeyDown:
			blockClick = false
			if ev.Key == ui.KeySpace && !ev.Repeat && ui.Untrack(btn.Focused) {
				spaceActive = true
				spaceCanceled = isDisabledNow()
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace {
				blockClick = false
				if spaceActive && (spaceCanceled || isDisabledNow()) {
					blockClick = true
					c.Post(func() { blockClick = false })
				}
				spaceActive = false
				spaceCanceled = false
			}
		}
	})

	btn.OnPointer(func(ev ui.PointerEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			blockClick = false
			pointerActive = false
			pointerCanceled = false
			pointerReleased = false
			if ev.Button == 0 {
				hidePress.Set(false)
				pointerActive = true
				pointerCanceled = isDisabledNow()
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				ui.Flush()
				if !pointerActive || pointerCanceled || !pointerReleased || isDisabledNow() {
					blockClick = true
					c.Post(func() { blockClick = false })
				}
			}
			pointerActive = false
			pointerCanceled = false
			pointerReleased = false
		case ui.PointerCancel:
			cancelPointer()
			pointerActive = false
			pointerReleased = false
			blockClick = false
		}
	})

	btn.OnClick(func() {
		if !alive {
			return
		}
		ui.Flush()
		blocked := blockClick
		blockClick = false
		if blocked || isDisabledNow() {
			return
		}
		onClick()
	})
}
