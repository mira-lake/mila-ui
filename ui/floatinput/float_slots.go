package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Each slot starts empty so a pending icon cannot suspend the other
// slot or the field's layout and paint bindings.
func resolvedFloatIcon(read func() *ui.SVG) func() *ui.SVG {
	if read == nil {
		return nil
	}
	icon := ui.NewSignal[*ui.SVG](nil).OwnedWrite()
	ui.Watch(ui.NewMemo(read).Get, func(next, _ *ui.SVG) { icon.Set(next) })
	return icon.Get
}

func floatLeading(icon func() *ui.SVG, size theme.ControlSize, state inputframe.FieldState, focus *ui.Animated) {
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
					tok := state.Tokens.Get()
					return floatAccent(state, tok, tok.Text.Muted, tok.Disabled.Icon, focus.Get())
				}),
			)
		})
	})
}

func floatTrailingIcon(icon func() *ui.SVG, size theme.ControlSize, state inputframe.FieldState) {
	side := size.IconSize()
	ui.Icon(icon).AccessHidden(true).Style(
		s.Width(side),
		s.Height(side),
		s.TextColor(func() s.Color {
			tok := state.Tokens.Get()
			if state.Disabled.Get() {
				return tok.Disabled.Icon
			}
			if state.Invalid.Get() {
				return tok.Status.Danger.Text
			}
			return tok.Text.Muted
		}),
	)
}

func floatTrailing(end func() *ui.SVG, reveal *ui.Signal[bool], hasReveal bool, size theme.ControlSize, m *floatMetrics, state inputframe.FieldState) {
	build := func() {
		ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				trail := m.insets().trail
				return s.Of(
					s.Padding(s.Pad(0, trail.RowPadEnd, 0, trail.RowPadStart).Logical()),
					s.Gap(trail.Gap),
				)
			}),
		).Children(func() {
			if !hasReveal {
				floatTrailingIcon(end, size, state)
				return
			}
			if end != nil {
				ui.Show(func() bool { return end() != nil }, func() { floatTrailingIcon(end, size, state) })
			}

			inputframe.BindReveal(reveal, state.Disabled, func(label func() string, icon func() *ui.SVG) ui.Element {
				return button.Button(label, button.Options{
					Icon: icon,
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     size,
						IconOnly: true,
					},
				})
			}).Style(
				s.Width(m.revealSide),
				s.Height(m.revealSide),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(func() float32 {
					return theme.NestedRadius(state.Tokens.Get().Radius.Control, 2)
				}),
			)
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
