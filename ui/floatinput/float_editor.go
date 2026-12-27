package floatinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatConfigureEditor(ed *ui.TextInputElement, o *Options, readOnly, invalid ui.Reader[bool]) {
	inputframe.BindTextLabel(ed.Element, o.Label)
	if o.ReadOnly != nil {
		inputframe.CancelCompositionOn(readOnly.Get, ed.Composing, func(on bool) { ed.InputMethod(on) })
		ed.ReadOnly(readOnly.Get)
	}
	if o.Invalid != nil || o.Error != nil {
		ed.Element.Invalid(invalid.Get)
	}
	if o.Password {
		if o.Reveal != nil {
			ed.Password(func() bool { return !o.Reveal.Get() })
		} else {
			ed.Password(true)
		}
	}
	if o.MaxLength > 0 {
		ed.MaxLength(o.MaxLength)
	}
}

func floatStyleEditor(ed *ui.TextInputElement, readMetrics func() *floatMetrics, state inputframe.FieldState, lift *ui.Animated, hasLabel ui.Reader[bool], placeholder prop.Text) {
	if placeholder != nil {
		visible := ui.NewMemo(func() bool {
			if !hasLabel.Get() {
				return true
			}
			show, _ := inputcore.FloatPlaceholderAlpha(lift.Get(), true)
			return show
		})
		ed.Placeholder(func() string {
			if !visible.Get() {
				return ""
			}
			return placeholder()
		})
	}
	ed.Element.FocusRing(false).DimDisabled(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(ui.Untrack(readMetrics).innerH),
		paintutil.BodySize(state.Tokens),
		paintutil.EditorInk(state.Tokens),
		s.Dynamic(func() s.Attr {
			m := readMetrics()
			var top, bottom float32
			if hasLabel.Get() {
				top, bottom = m.editorPadTop, m.editorPadBot
			}
			return s.Padding(s.Pad(top, m.trail.EditorPadEnd, bottom, m.padStart).Logical())
		}),
		// Only the placeholder color follows each animation frame.
		s.Dynamic(func() s.Attr {
			tok := state.Tokens.Get()
			hint := tok.Text.Muted
			if state.Disabled.Get() {
				hint = tok.Disabled.Text
			}
			hint = inputframe.ResolveTokensColor(tok, hint)
			show, alpha := inputcore.FloatPlaceholderAlpha(lift.Get(), hasLabel.Get())
			if !show {
				hint = s.Transparent
			} else if alpha < 1 {
				hint = hint.Alpha(alpha)
			}
			return s.Of(
				s.PlaceholderColor(hint),
				s.Disabled(s.PlaceholderColor(tok.Disabled.Text)),
			)
		}),
	)
}

func bindFloatCaption(t prop.Text, attr s.Attr, link func(ui.Element) ui.Element) {
	if t == nil {
		return
	}
	// The editor retains linked elements. Keep one link per caption and
	// hide empty text from both layout and the accessibility description.
	text := ui.Text(t).Hidden(func() bool { return t() == "" }).Style(
		s.Padding(theme.SpaceMicro, 0, 0, 0),
		s.LineHeight(theme.LineHeightCaption),
		attr,
	)
	link(text)
}

func floatCaptions(editor ui.Element, state inputframe.FieldState, message, help prop.Text) {
	bindFloatCaption(message, paintutil.DangerCaption(state.Tokens), editor.ErrorMessage)
	bindFloatCaption(help, s.Of(
		paintutil.CaptionSize(state.Tokens),
		s.TextColor(func() s.Color {
			tok := state.Tokens.Get()
			if state.Disabled.Get() {
				return tok.Disabled.Text
			}
			return tok.Text.Muted
		}),
	), editor.DescribedBy)
}
