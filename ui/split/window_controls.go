package split

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/splitcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	probe := attachDisabledProbe(row, false, nil)
	tokens := probe.tokens()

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
	tokens paintutil.ScopedTokens,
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
	// A release can change hover and disable an ancestor after ObserveInput.
	// A singular disabled pose lets the click see that change before paint.
	var probe ui.Element
	btn.Children(func() {
		probe = ui.Box().
			Style(paintutil.AnchorStyle, s.Disabled(s.Skew(45, 45))).
			PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})

	var primary, matched, reject bool
	// Capture can move without a cancel or a change in native pressed state.
	cancel := func() {
		if primary {
			hidePress.Set(true)
		}
		primary, matched = false, false
	}
	btn.OnPressOutside(cancel).OnFocus(func(focused bool) {
		if !focused {
			cancel()
		}
	})
	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp:
			// Only an enabled button under the pointer observes the release.
			matched = primary && ev.Button == 0 && !ev.Canceled
		case ui.InputKeyDown, ui.InputKeyUp:
			reject = false
			if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				hidePress.Set(false)
			}
		}
	})
	btn.OnPress(func(down bool) {
		// Disabling the button ends its press even in a keep-focus host.
		// A normal release has already been matched in the capture phase.
		if !down {
			primary = false
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			cancel()
			reject = false
			if ev.Button == 0 {
				primary = true
				hidePress.Set(false)
			}
		case ui.PointerCancel:
			primary, matched, reject = false, false, false
		case ui.PointerRelease:
			reject = ev.Button == 0 && !matched
			primary, matched = false, false
			if reject {
				// A release outside produces no click to consume the rejection.
				ui.Current().Post(func() { reject = false })
			}
		}
	})
	btn.OnClick(func() {
		if reject {
			reject = false
			return
		}
		if !probe.Valid() || disabled.Peek() {
			return
		}
		if _, _, enabled := probe.WindowToLocal(0, 0); enabled {
			onClick()
		}
	})
}
