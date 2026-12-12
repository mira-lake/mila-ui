package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type floatIcon struct {
	read    func() *ui.SVG
	dynamic bool
}

func floatIconFor(icon *ui.SVG, fn func() *ui.SVG) floatIcon {
	read, dynamic := readers.Option(icon, fn)
	return floatIcon{read: read, dynamic: dynamic}
}

func (icon floatIcon) element() ui.Element {
	if icon.dynamic {
		return ui.Icon(icon.read).AccessHidden(true)
	}
	return ui.Icon(icon.read()).AccessHidden(true)
}

func floatLeading(icon floatIcon, size func() theme.ControlSize, state floatState, focus *ui.Animated) {
	floatShow(icon.dynamic, func() bool { return icon.read() != nil }, func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Padding(s.Pad(0, inputcore.FloatIconGap, 0, inputcore.FloatHorizontalPad).Logical()),
		).Children(func() {
			icon.element().Style(
				s.Dynamic(func() s.Attr {
					side := size().IconSize()
					return s.Of(s.Width(side), s.Height(side))
				}),
				s.Dynamic(func() s.Attr {
					tok := state.tokens.Get()
					return state.accent(tok, tok.Text.Muted, tok.Disabled.Icon, focus.Get())
				}),
			)
		})
	})
}

func (icon floatIcon) trailing(size func() theme.ControlSize, state floatState) {
	floatShow(icon.dynamic, func() bool { return icon.read() != nil }, func() {
		icon.element().Style(s.Dynamic(func() s.Attr {
			tok := state.tokens.Get()
			side := size().IconSize()
			col := tok.Text.Muted
			if state.invalid.Get() {
				col = tok.Status.Danger.Text
			}
			if state.disabled.Get() {
				col = tok.Disabled.Icon
			}
			return s.Of(
				s.Width(side), s.Height(side),
				s.TextColor(col),
				s.Disabled(s.TextColor(tok.Disabled.Icon)),
			)
		}))
	})
}

func floatTrailing(end floatIcon, password floatPassword, size func() theme.ControlSize, metrics *ui.Memo[floatMetrics], state floatState, probe *disabledProbe, ownDisabled func() bool) {
	floatShow(end.dynamic || password.dynamic, func() bool {
		return end.read() != nil || password.hasReveal()
	}, func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				trail := metrics.Get().trail
				return s.Of(
					s.Padding(s.Pad(0, trail.RowPadEnd, 0, trail.RowPadStart).Logical()),
					s.Gap(trail.Gap),
				)
			}),
		).Children(func() {
			end.trailing(size, state)
			floatShow(password.dynamic, password.hasReveal, func() {
				password.button(size, metrics, state.tokens, probe, ownDisabled)
			})
		})
	})
}

type floatPassword struct {
	enabled    func() bool
	reveal     func() *ui.Signal[bool]
	dynamic    bool
	generation *ui.Signal[uint64]
}

func floatPasswordFor(o *FloatOptions, ownerGen *ui.Signal[uint64], alive *bool) floatPassword {
	enabled, dynamic := readers.Option(o.Password, o.PasswordFunc)
	reveal := o.Reveal
	p := floatPassword{
		enabled:    enabled,
		reveal:     func() *ui.Signal[bool] { return reveal },
		dynamic:    dynamic || o.RevealFunc != nil,
		generation: ui.NewSignal(uint64(1)).OwnedWrite(),
	}
	if o.RevealFunc != nil {
		p.reveal = ui.NewMemo(o.RevealFunc).Get
	}
	if o.ValueFunc != nil || o.RevealFunc != nil {
		// Either owner changing retires a press, even when the button
		// stays mounted and the new value looks identical.
		type owners struct {
			text   uint64
			reveal *ui.Signal[bool]
		}
		readers.WatchSnapshot(func() owners {
			return owners{text: ownerGen.Get(), reveal: p.reveal()}
		}, func(_, prev owners) {
			if *alive && prev.text != 0 {
				p.generation.Set(p.generation.Peek() + 1)
			}
		})
	}
	return p
}

func (p floatPassword) hasReveal() bool {
	return p.enabled() && p.reveal() != nil
}

func (p floatPassword) visible() bool {
	rev := p.reveal()
	return rev != nil && rev.Get()
}

func (p floatPassword) masked() bool {
	return p.enabled() && !p.visible()
}

func (p floatPassword) button(size func() theme.ControlSize, metrics *ui.Memo[floatMetrics], tokens ui.Reader[*theme.Tokens], probe *disabledProbe, ownDisabled func() bool) {
	c := ui.Current()
	label := func() string {
		loc := i18n.ResolveLocaleIn(c)
		if p.visible() {
			return i18n.TextFor(loc, "passwordHide", nil)
		}
		return i18n.TextFor(loc, "passwordShow", nil)
	}
	btn := button.Button(label, button.Options{
		Content: func() {
			ui.Icon(func() *ui.SVG {
				if p.visible() {
					return icons.EyeOff()
				}
				return icons.Eye()
			}).AccessHidden(true).Style(s.NoShrink(true), s.Size(func() float32 { return size().IconSize() }))
		},
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         ui.Untrack(size),
			IconOnly:     true,
			DisabledFunc: ownDisabled,
			ReduceMotion: true,
		},
	}).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		side := metrics.Get().trail.RevealSide
		return s.Of(
			s.Width(side), s.Height(side),
			s.Radius(theme.NestedRadius(tok.Radius.Control, 2)),
			s.BorderWidth(0),
			s.BorderColor(s.Transparent),
		)
	}))
	guard := attachPressReleaseGuard(btn, p.generation.Peek, probe, func() bool {
		return ui.Untrack(ownDisabled) || ui.Untrack(p.reveal) == nil
	})
	ui.Watch(p.generation.Get, func(_, _ uint64) { guard.Invalidate() })
	btn.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		if rev := ui.Untrack(p.reveal); rev != nil {
			rev.Set(!rev.Peek())
		}
	})
}
