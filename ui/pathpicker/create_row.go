package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	createInputHeight = 26
	createRowPadding  = 6
)

func renderInlineCreateRow(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	style pathcore.Style,
	reduced bool,
	focusReturn func(),
) ui.Element {
	c.Key("inline-create-folder")
	problem := state.validateCreateName(state.createDraft, style)
	liveError := state.createError
	if liveError == "" && strings.TrimSpace(state.createDraft) != "" && problem != pathcore.NameOK {
		liveError = nameProblemMessage(c, problem)
	}
	hasErr := liveError != ""
	canSubmit := !state.createPending && problem == pathcore.NameOK && o.OnCreateDirectory != nil

	submit := func() {
		if state.createPending {
			return
		}
		p := state.validateCreateName(state.createDraft, style)
		if p != pathcore.NameOK {
			state.createError = nameProblemMessage(c, p)
			return
		}
		if o.OnCreateDirectory == nil {
			return
		}
		state.submitCreate(state.currentDir, state.createDraft, "", style, o.OnCreateDirectory)
	}
	cancel := func() {
		state.CancelCreateFolder()
		if focusReturn != nil {
			focusReturn()
		}
	}

	edge := tok.Selection.Border
	if hasErr {
		edge = tok.Status.Danger.Border
	}
	cardBg := neutralFace(tok, tok.Surface.Base)
	return ui.Column(c).FillWidth().MinWidth(0).Padding(createRowPadding, 8).Gap(4).
		Radius(tok.Radius.Control).Background(cardBg).Border(theme.BorderWidthBase, edge).
		Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(8).Children(func() {
				if state.createPending {
					spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: reduced}).AccessHidden(true)
				} else {
					ui.Icon(c, icons.FolderPlus()).Size(15, 15).TextColor(tok.Selection.Mark).Shrink(0).AccessHidden(true)
				}

				c.Key("create-input")
				placeholder := i18n.Text(c, "pathPickerNewFolderPlaceholder", nil)
				ed := ui.TextInputBase(c, &state.createDraft).
					Bind(&state.createHandle).
					Grow(1).MinWidth(0).Height(createInputHeight).
					FontSize(tok.Typography.Label).TextColor(tok.Text.Primary).
					Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).
					SelectionColor(tok.Selection.TextSurface).
					Padding(0, 6).Radius(tok.Radius.Small).
					Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Control).
					Disabled(state.createPending).
					Invalid(hasErr).
					Label(i18n.Text(c, "pathPickerNewFolder", nil)).
					OnChange(func() { state.createError = "" })
				if state.createAutoFocus {
					ed.AutoFocus()
					state.createAutoFocus = false
				}
				bindEditorKeys(ed, &state.createCompEnter, nil, func(k ui.TextKey) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						cancel()
						return true
					}
					return false
				}, submit, nil)

				c.Key("create-submit")
				createButton := button.Button(c, i18n.Text(c, "pathPickerCreateConfirm", nil), button.Options{
					Style: button.Style{
						Variant:      button.Primary,
						Size:         button.Small,
						Disabled:     !canSubmit,
						Busy:         state.createPending,
						ReduceMotion: reduced,
					},
				})
				onVisibleClick(createButton, submit)

				c.Key("create-cancel")
				cancelButton := button.IconButton(c, i18n.Text(c, "pathPickerCancel", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     state.createPending,
					ReduceMotion: reduced,
				})
				onVisibleClick(cancelButton, cancel)
			})

			if liveError != "" {
				ui.Text(c, liveError).Role(ui.RoleAlert).
					FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).
					PaddingStart(23).LineHeight(theme.LineHeightCompact)
			}
		})
}

func nameProblemMessage(c *ui.Context, p pathcore.NameProblem) string {
	switch p {
	case pathcore.NameEmpty:
		return i18n.Text(c, "pathPickerNameEmpty", nil)
	case pathcore.NameDotSegment:
		return i18n.Text(c, "pathPickerNameDot", nil)
	case pathcore.NameInvalidChars:
		return i18n.Text(c, "pathPickerNameInvalid", nil)
	case pathcore.NameReserved:
		return i18n.Text(c, "pathPickerNameReserved", nil)
	case pathcore.NameDuplicate:
		return i18n.Text(c, "pathPickerNameDuplicate", nil)
	default:
		return ""
	}
}
