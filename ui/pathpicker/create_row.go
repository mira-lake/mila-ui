package pathpicker

import (
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const createRowPadding = 6

func (h *binding) canCreate() bool {
	return h.state.canActivate() && h.state.dir.Status == pathcore.LoadReady && h.opts.OnCreateDirectory != nil && h.opts.CreatePolicy != CreateForbidden
}

// A partial match can seed New Folder, but Enter still selects the match.
func (h *binding) folderDraftName(sess *pickerSession) string {
	// Windows path lookup trims trailing spaces, but creation rejects them.
	if sess.style == pathcore.StyleWindows && strings.HasSuffix(sess.buildText, " ") {
		return ""
	}
	if h.opts.CreatePolicy != CreateExplicit || h.opts.OnCreateDirectory == nil ||
		h.state.dir.Status != pathcore.LoadReady || sess.parts.Query == "" ||
		h.state.validateCreateName(sess.parts.Query, sess.style) != pathcore.NameOK {
		return ""
	}
	return creationName(sess.parts.Query, sess.style)
}

func renderInlineCreateRow(h *binding) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	draft := ui.NewSignal(state.create.Draft)
	errText := ui.NewMemo(func() string {
		v := h.view.Get()
		if state.create.Error != "" {
			return state.create.Error
		}
		d := draft.Get()
		if p := state.validateCreateName(d, v.sess.style); p != pathcore.NameOK && (state.createProblem != pathcore.NameOK || strings.TrimSpace(d) != "") {
			return nameProblemMessage(c, p)
		}
		return ""
	})
	pending := func() bool { h.view.Get(); return state.create.Pending }
	var submitted bool
	submit := func() {
		v := h.view.Peek()
		if !h.canCreate() || !state.create.Open {
			return
		}
		if p := state.validateCreateName(draft.Peek(), v.sess.style); p != pathcore.NameOK {
			state.create.Error = ""
			state.createProblem = p
		} else {
			state.createProblem = pathcore.NameOK
			h.focus()
			submitted = true
			state.submitCreate(state.currentDir, draft.Peek(), "", v.sess.style, h.opts.OnCreateDirectory)
		}
		state.changed()
	}
	cancel := func() { state.CancelCreateFolder(); h.focus() }
	ui.Column().Style(s.Width(s.Fill), s.Shrink(0), s.MinWidth(0), s.Padding(createRowPadding, 8), s.Gap(4), s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		edge := tok.Selection.Border
		if errText.Get() != "" {
			edge = tok.Status.Danger.Border
		}
		return s.Of(s.Radius(tok.Radius.Control), s.Background(tok.RestingSurface(tok.Surface.Base)), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(edge))
	})).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Show(pending, func() {
				h.loadingIndicator()
			}, func() {
				ui.Icon(icons.FolderPlus()).Style(s.Size(15), s.TextColor(func() s.Color { return tokens.Get().Selection.Mark }), s.Shrink(0)).AccessHidden(true)
			})
			ed := input.Input(draft, input.Options{
				Size:        button.Small,
				Label:       i18n.Live(c, "pathPickerNewFolder"),
				Placeholder: i18n.Live(c, "pathPickerNewFolderPlaceholder"),
				Invalid:     func() bool { return errText.Get() != "" },
			})
			ed.Disabled(pending)
			ed.AutoFocus()
			if h.opts.CreatePolicy == CreateExplicit && state.create.Draft != "" {
				ed.SetTextSelection(0, utf8.RuneCountInString(state.create.Draft))
			}
			ui.Watch(h.view.Get, func(*view, *view) {
				if submitted && !state.create.Pending {
					submitted = false
					if state.create.Error != "" && h.editor != nil && h.editor.Focused() {
						ed.Focus()
					}
				}
			})
			h.keys(ed, func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					if h.open != nil || state.helpOpen {
						return false
					}
					cancel()
					return true
				}
				return false
			}, submit, func(bool) {
				state.create.Draft = draft.Peek()
				state.create.Error = ""
				state.createProblem = pathcore.NameOK
				state.changed()
			}, func() { draft.Set(state.create.Draft) })
			canSubmit := ui.NewMemo(func() bool {
				v := h.view.Get()
				return h.canCreate() && state.validateCreateName(draft.Get(), v.sess.style) == pathcore.NameOK
			})
			createButton := button.Button(i18n.Live(c, "pathPickerCreateConfirm"), button.Options{
				Style: button.Style{
					Variant: button.Primary,
					Size:    button.Small,
					Busy:    pending,
				},
			}).Disabled(func() bool { return !canSubmit.Get() })
			h.click(createButton, submit)

			cancelButton := button.IconButton(i18n.Live(c, "pathPickerCancel"), icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Disabled(pending)
			h.click(cancelButton, cancel)
		})
		ui.Show(func() bool { return errText.Get() != "" }, func() {
			ui.Text(errText).Role(ui.RoleAlert).Style(paintutil.DangerText(tokens), s.PaddingStart(23))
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
