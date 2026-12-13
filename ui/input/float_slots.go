package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatLeading(icon func() *ui.SVG, size theme.ControlSize, state fieldState, focus *ui.Animated) {
	if icon == nil {
		return
	}
	side := size.IconSize()
	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Padding(s.Pad(0, inputcore.FloatIconGap, 0, inputcore.FloatHorizontalPad).Logical()),
		).Children(func() {
			ui.Icon(icon).AccessHidden(true).Style(
				s.Width(side),
				s.Height(side),
				s.Dynamic(func() s.Attr {
					tok := state.tokens.Get()
					return state.accent(tok, tok.Text.Muted, tok.Disabled.Icon, focus.Get())
				}),
			)
		})
	})
}

func floatTrailingIcon(icon func() *ui.SVG, size theme.ControlSize, state fieldState) {
	if icon == nil {
		return
	}
	side := size.IconSize()
	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Icon(icon).AccessHidden(true).Style(
			s.Width(side),
			s.Height(side),
			s.TextColor(func() s.Color {
				tok := state.tokens.Get()
				if state.disabled.Get() {
					return tok.Disabled.Icon
				}
				if state.invalid.Get() {
					return tok.Status.Danger.Text
				}
				return tok.Text.Muted
			}),
		)
	})
}

func floatTrailing(end func() *ui.SVG, reveal *ui.Signal[bool], hasReveal bool, size theme.ControlSize, readMetrics func() *floatMetrics, state fieldState) {
	build := func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				trail := readMetrics().trail
				return s.Of(
					s.Padding(s.Pad(0, trail.RowPadEnd, 0, trail.RowPadStart).Logical()),
					s.Gap(trail.Gap),
				)
			}),
		).Children(func() {
			floatTrailingIcon(end, size, state)
			if hasReveal {
				side := ui.Untrack(readMetrics).trail.RevealSide
				bindReveal(reveal, size, state.disabled).Style(
					s.Width(side),
					s.Height(side),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
					s.Radius(func() float32 {
						return theme.NestedRadius(state.tokens.Get().Radius.Control, 2)
					}),
				)
			}
		})
	}
	if hasReveal {
		build()
		return
	}
	if end != nil {
		ui.Show(func() bool { return end() != nil }, build)
	}
}
