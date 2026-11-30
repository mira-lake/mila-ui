package annotation

import (
	"strings"

	"github.com/egoist/mygo/ui"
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
		ui.Text(c, i18n.Text(c, "annotationShortcut", nil)).FontSize(tok.Typography.Micro).TextColor(c.Theme().TextMuted)
	})
	input := textarea.TextArea(c.Key("draft"), &s.Draft, textarea.Options{Label: i18n.Text(c, "annotationComment", nil), Placeholder: i18n.Text(c, "annotationPlaceholder", nil), MinLines: 2, MaxLines: 4}).Bind(&s.editor)
	if s.focusInput {
		s.editor.Focus(c)
		s.focusInput = false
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

type commentKey struct {
	mods   ui.Modifiers
	marked *bool
}

type commentInput struct {
	keys, deferred []commentKey
	nativeMark     *bool
	press, click   *bool
}

// take matches a routed shortcut to its keydown. The SDK can consume an
// observed Escape to cancel a drag. Only routed batches can defer more keys.
func (in *commentInput) take(keys []commentKey, mods ui.Modifiers) bool {
	if len(in.deferred) > 0 {
		keys = append(in.deferred, keys...)
	}
	in.deferred = nil
	for i, press := range keys {
		if press.mods == mods {
			if i+1 < len(keys) {
				in.deferred = keys[i+1:]
			}
			return !*press.marked
		}
	}
	return false
}

func commentActions(input, button ui.Element, confirm, cancel func()) {
	in := ui.Local(input, "comment-input", func() commentInput { return commentInput{} })
	keys, click := in.keys, in.click
	in.keys, in.click = nil, nil
	if !input.Focused() {
		in.deferred = nil
	}

	// A direct text client updates the native mark without a surface event.
	// Resolve its sample on the first rebuild. Surface events instead start
	// a new sample, so later composition cannot change an earlier press.
	current := input.Composing()
	if in.nativeMark != nil {
		*in.nativeMark = current
	}
	mark := &current
	in.nativeMark = mark
	input.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			in.nativeMark = nil
			if next := ev.Kind == ui.InputCompose && ev.Text != ""; next != *mark {
				mark = &next
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEscape && ev.Mods == 0 || ev.Key == ui.KeyEnter && (ev.Mods == ui.Ctrl || ev.Mods == ui.Super) {
				in.keys = append(in.keys, commentKey{mods: ev.Mods, marked: mark})
			}
		}
	})
	input.OnTextKey(func(k ui.TextKey) bool {
		return (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) && overlay.TextKeyComposing(k, *mark)
	})
	// These three scoped chords precede OnTextKey and enclosing shortcuts.
	// Their actions run after text binding, at most one per editor per frame.
	bind := func(mods ui.Modifiers, key ui.Key, action func()) {
		input.OnShortcut(mods, key, func() {
			if in.take(keys, mods) {
				action()
			}
		})
	}
	bind(ui.Ctrl, ui.KeyEnter, confirm)
	bind(ui.Super, ui.KeyEnter, confirm)
	bind(0, ui.KeyEscape, cancel)

	// The SDK may deliver the release in a later frame. Keep the mark from
	// the press for that click; keyboard and accessibility activations use
	// the editor's current mark.
	button.KeepFocus().ObserveInput(func(ev ui.InputEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			in.press = mark
		case ui.InputPointerUp:
			if !ev.Canceled && (in.click == nil || *in.click) {
				in.click = in.press
			}
			in.press = nil
		}
	}).OnClick(func() {
		composing := input.Composing()
		if click != nil {
			composing = *click
		}
		if !composing {
			confirm()
		}
	})
}
