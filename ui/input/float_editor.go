package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func floatMountEditor(readValue func() *ui.Signal[string], source *ui.Memo[*editorSource], ownerGen *ui.Signal[uint64], alive *bool) *ui.TextInputElement {
	var ed *ui.TextInputElement
	if source == nil {
		ed = ui.TextInputBase(ui.Untrack(readValue))
	} else {
		ownerBox := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
		ownerBox.Children(func() {
			ed = bindSwappableEditor(source, ownerBox, ownerGen, alive)
		})
	}
	stopCaretOnCleanup(ed)
	return ed
}

func floatConfigureEditor(ed *ui.TextInputElement, o *FloatOptions, label floatText, password floatPassword, state floatState) {
	if label.dynamic {
		ed.Element.Label(label.read)
	} else if o.Label != "" {
		ed.Element.Label(o.Label)
	}
	if o.ReadOnlyFunc != nil {
		ed.ReadOnly(state.readOnly)
	} else if o.ReadOnly {
		ed.ReadOnly(true)
	}
	ed.Element.Invalid(state.invalid)
	if password.dynamic || o.Reveal != nil {
		ed.Password(password.masked)
	} else if o.Password {
		ed.Password(true)
	}
	if o.MaxLengthFunc != nil {
		readMaxLen, _ := readers.Option(o.MaxLength, o.MaxLengthFunc)
		hidden := ui.Current().WindowHidden()
		ui.Watch(func() int {
			_ = hidden.Get()
			return readMaxLen()
		}, func(n, _ int) {
			if ed.Valid() {
				ed.MaxLength(n)
			}
		})
	} else if o.MaxLength > 0 {
		ed.MaxLength(o.MaxLength)
	}
}

func floatStyleEditor(ed *ui.TextInputElement, metrics *ui.Memo[floatMetrics], state floatState, lift *ui.Animated, hasLabel *ui.Memo[bool], placeholder func() string) {
	ed.Placeholder(func() string {
		ph := placeholder()
		if ph == "" {
			return ""
		}
		if show, _ := inputcore.FloatPlaceholderAlpha(lift.Get(), hasLabel.Get()); !show {
			return ""
		}
		return ph
	})
	ed.Element.FocusRing(false).DimDisabled(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			tok := state.tokens.Get()
			m := metrics.Get()
			var top, bottom float32
			if hasLabel.Get() {
				top, bottom = m.editorPadTop, m.editorPadBot
			}
			ink := tok.Text.Primary
			if state.disabled.Get() {
				ink = tok.Disabled.Text
			}
			return s.Of(
				s.Height(m.innerH),
				s.Padding(s.Pad(top, m.trail.EditorPadEnd, bottom, m.padStart).Logical()),
				s.FontSize(tok.Typography.Body),
				s.TextColor(ink),
				s.CaretColor(ink),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		}),
		// Only the placeholder color follows each animation frame.
		s.Dynamic(func() s.Attr {
			tok := state.tokens.Get()
			hint := tok.Text.Muted
			if state.disabled.Get() {
				hint = tok.Disabled.Text
			}
			hint = resolveTokensColor(tok, hint)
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

type floatText struct {
	read    func() string
	dynamic bool
}

func floatTextFor(value string, fn func() string) floatText {
	read, dynamic := readers.Option(value, fn)
	return floatText{read: read, dynamic: dynamic}
}

func (t floatText) element() ui.Element {
	if t.dynamic {
		return ui.Text(t.read)
	}
	return ui.Text(t.read())
}

func (t floatText) caption(color func() s.Attr, link func(ui.Element) ui.Element) {
	if !t.dynamic && t.read() == "" {
		return
	}
	// The editor retains linked elements. Keep one link per caption and
	// hide empty text from both layout and the accessibility description.
	text := t.element().Style(
		s.Padding(theme.SpaceMicro, 0, 0, 0),
		s.LineHeight(theme.LineHeightCaption),
		s.Dynamic(color),
	)
	if t.dynamic {
		text.Hidden(func() bool { return t.read() == "" })
	}
	link(text)
}

func floatCaptions(editor ui.Element, state floatState, message, help floatText) {
	message.caption(func() s.Attr {
		tok := state.tokens.Get()
		return s.Of(
			s.FontSize(tok.Typography.Caption),
			s.TextColor(tok.Status.Danger.Text),
		)
	}, editor.ErrorMessage)
	help.caption(func() s.Attr {
		tok := state.tokens.Get()
		col := tok.Text.Muted
		if state.disabled.Get() {
			col = tok.Disabled.Text
		}
		return s.Of(
			s.FontSize(tok.Typography.Caption),
			s.TextColor(col),
			s.Disabled(s.TextColor(tok.Disabled.Text)),
		)
	}, editor.DescribedBy)
}
