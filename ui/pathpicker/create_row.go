package pathpicker

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	createInputHeight = 26
	createRowPadding  = 6
)

func renderInlineCreateRow(h *binding) {
	c, state := h.c, h.state
	draft := ui.NewSignal(state.create.Draft)
	errText := ui.NewMemo(func() string {
		v := h.view.Get()
		if state.create.Error != "" {
			return state.create.Error
		}
		if p := state.validateCreateName(draft.Get(), v.sess.style); p != pathcore.NameOK && strings.TrimSpace(draft.Get()) != "" {
			return nameProblemMessage(c, p)
		}
		return ""
	})
	pending := func() bool { h.view.Get(); return state.create.Pending }
	submit := func() {
		v := h.view.Peek()
		if state.create.Pending || !state.create.Open || v.OnCreateDirectory == nil {
			return
		}
		if p := state.validateCreateName(draft.Peek(), v.sess.style); p != pathcore.NameOK {
			state.create.Error = nameProblemMessage(c, p)
		} else {
			state.submitCreate(state.currentDir, draft.Peek(), "", v.sess.style, v.OnCreateDirectory)
		}
		state.changed()
	}
	cancel := func() { state.CancelCreateFolder(); h.focus() }
	ui.Column().Style(s.Width(s.Fill), s.Shrink(0), s.MinWidth(0), s.Padding(createRowPadding, 8), s.Gap(4), s.Dynamic(func() s.Attr {
		tok := h.view.Get().tok
		edge := tok.Selection.Border
		if errText.Get() != "" {
			edge = tok.Status.Danger.Border
		}
		return s.Of(s.Radius(tok.Radius.Control), s.Background(neutralFace(*tok, tok.Surface.Base)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge))
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Show(pending, func() {
				h.loadingIndicator()
			}, func() {
				ui.Icon(icons.FolderPlus()).Style(s.Size(15), s.TextColor(func() s.Color { return h.view.Get().tok.Selection.Mark }), s.Shrink(0)).AccessHidden(true)
			})
			label := func(key string) func() string {
				return func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil) }
			}
			ed := input.Input(draft, input.Options{Size: button.Small, LabelFunc: label("pathPickerNewFolder"), PlaceholderFunc: label("pathPickerNewFolderPlaceholder"), DisabledFunc: pending, InvalidFunc: func() bool { return errText.Get() != "" }})
			ed.AutoFocus()
			h.keys(ed, func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					cancel()
					return true
				}
				return false
			}, submit, func(bool) { state.create.Draft = draft.Peek(); state.create.Error = ""; state.changed() })
			ui.DynamicOn(h.view.Get, func(v *view) {
				o, reduced := v.Options, v.reduced
				canSubmit := !state.create.Pending && state.validateCreateName(state.create.Draft, v.sess.style) == pathcore.NameOK && o.OnCreateDirectory != nil
				createButton := button.Button(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCreateConfirm", nil), button.Options{
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Small,
						Disabled:     !canSubmit,
						Busy:         state.create.Pending,
						ReduceMotion: reduced,
					},
				})
				o.host.click(createButton, submit)

				cancelButton := button.IconButton(i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerCancel", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     state.create.Pending,
					ReduceMotion: reduced,
				})
				o.host.click(cancelButton, cancel)
			})
		})
		ui.Show(func() bool { return errText.Get() != "" }, func() {
			ui.Text(errText).Role(ui.RoleAlert).Style(s.TextColor(func() s.Color { return h.view.Get().tok.Status.Danger.Text }), s.PaddingStart(23))
		})
	})
}

func nameProblemMessage(c *ui.Context, p pathcore.NameProblem) string {
	switch p {
	case pathcore.NameEmpty:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNameEmpty", nil)
	case pathcore.NameDotSegment:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNameDot", nil)
	case pathcore.NameInvalidChars:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNameInvalid", nil)
	case pathcore.NameReserved:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNameReserved", nil)
	case pathcore.NameDuplicate:
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerNameDuplicate", nil)
	default:
		return ""
	}
}
