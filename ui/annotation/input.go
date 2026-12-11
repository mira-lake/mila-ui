package annotation

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/annotationcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func selectionInput(c *ui.Context, s *State, o ReaderOptions, available func() bool) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, i18n.Text(c, "annotationSelection", nil)).FontSize(tok.Typography.Label).FontWeight(600).Grow(1)
		ui.Text(c, i18n.Text(c, "annotationShortcut", nil)).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted)
	})
	input := textarea.TextArea(c.Key("draft"), &s.Draft, textarea.Options{Label: i18n.Text(c, "annotationComment", nil), Placeholder: i18n.Text(c, "annotationPlaceholder", nil), MinLines: 2, MaxLines: 4}).Bind(&s.editor)
	if s.core.ConsumeFocusInput() {
		s.editor.Focus(c)
	}
	collect := func() {
		if !available() {
			return
		}
		if _, err := s.Collect(); err == nil {
			s.reader.Focus(c)
		}
	}
	cancel := func() {
		if available() {
			s.Cancel()
			s.reader.Focus(c)
		}
	}
	ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Children(func() {
		button.Button(c.Key("cancel"), i18n.Text(c, "annotationCancel", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet, ReduceMotion: o.ReduceMotion}, Icon: icons.X()}).OnClick(cancel)
		add := button.Button(c.Key("collect"), i18n.Text(c, "annotationAdd", nil), button.Options{Style: button.Style{Size: button.Small, Variant: button.Primary, Disabled: strings.TrimSpace(s.Draft) == "", ReduceMotion: o.ReduceMotion}, Icon: icons.Plus()})
		commentActions(input, add, collect, cancel)
	})
}

func commentActions(input, confirmButton ui.Element, confirm, cancel func()) {
	in := ui.Local(input, "comment-input", func() annotationcore.CommentInput { return annotationcore.CommentInput{} })
	frame := in.BeginFrame(input.Focused(), input.Composing())

	input.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose:
			frame.RecordCompose(ev.Text)
		case ui.InputText:
			frame.RecordText()
		case ui.InputKeyDown:
			switch {
			case ev.Key == ui.KeyEscape && ev.Mods == 0:
				frame.RecordKeyDown(annotationcore.ChordEscape)
			case ev.Key == ui.KeyEnter && ev.Mods == ui.Ctrl:
				frame.RecordKeyDown(annotationcore.ChordCtrlEnter)
			case ev.Key == ui.KeyEnter && ev.Mods == ui.Super:
				frame.RecordKeyDown(annotationcore.ChordSuperEnter)
			}
		}
	})
	input.OnTextKey(func(k ui.TextKey) bool {
		return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && overlay.TextKeyComposing(k, frame.Composing())
	})
	// These three scoped chords precede OnTextKey and enclosing shortcuts.
	// Their actions run after text binding, at most one per editor per frame.
	bind := func(mods ui.Modifiers, key ui.Key, chord annotationcore.CommentChord, action func()) {
		input.OnShortcut(mods, key, func() {
			if frame.TakeShortcut(chord) {
				action()
			}
		})
	}
	bind(ui.Ctrl, ui.KeyEnter, annotationcore.ChordCtrlEnter, confirm)
	bind(ui.Super, ui.KeyEnter, annotationcore.ChordSuperEnter, confirm)
	bind(0, ui.KeyEscape, annotationcore.ChordEscape, cancel)

	// The SDK may deliver the release in a later frame. Keep the mark from
	// the press for that click; keyboard and accessibility activations use
	// the editor's current mark.
	confirmButton.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			frame.PointerDown()
		case ui.InputPointerUp:
			frame.PointerUp(ev.Canceled)
		}
	}).OnClick(func() {
		if frame.AllowClick(input.Composing()) {
			confirm()
		}
	})
}
