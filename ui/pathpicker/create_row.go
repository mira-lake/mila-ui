package pathpicker

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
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
	problem := state.validateCreateName(state.create.Draft, style)
	liveError := state.create.Error
	if liveError == "" && strings.TrimSpace(state.create.Draft) != "" && problem != pathcore.NameOK {
		liveError = nameProblemMessage(c, problem)
	}
	hasErr := liveError != ""
	canSubmit := !state.create.Pending && problem == pathcore.NameOK && o.OnCreateDirectory != nil

	submit := func() {
		if state.create.Pending {
			return
		}
		p := state.validateCreateName(state.create.Draft, style)
		if p != pathcore.NameOK {
			state.create.Error = nameProblemMessage(c, p)
			return
		}
		if o.OnCreateDirectory == nil {
			return
		}
		state.submitCreate(state.currentDir, state.create.Draft, "", style, o.OnCreateDirectory)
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
				if state.create.Pending {
					spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: reduced}).AccessHidden(true)
				} else {
					ui.Icon(c, icons.FolderPlus()).Size(15, 15).TextColor(tok.Selection.Mark).Shrink(0).AccessHidden(true)
				}

				c.Key("create-input")
				placeholder := i18n.Text(c, "pathPickerNewFolderPlaceholder", nil)
				ed := input.Input(c, &state.create.Draft, input.Options{
					Size: button.Small, Label: i18n.Text(c, "pathPickerNewFolder", nil), Placeholder: placeholder,
					Disabled: state.create.Pending, Invalid: hasErr,
				}).Bind(&state.createHandle).FontSize(tok.Typography.Label).SelectionColor(tok.Selection.TextSurface).
					OnChange(func() { state.create.Error = "" })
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
						Busy:         state.create.Pending,
						ReduceMotion: reduced,
					},
				})
				onVisibleClick(createButton, submit)

				c.Key("create-cancel")
				cancelButton := button.IconButton(c, i18n.Text(c, "pathPickerCancel", nil), icons.X(), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					Disabled:     state.create.Pending,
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
