// Package editabletextexamples contains canonical, compilable Mila UI editable text usage examples.
package editabletextexamples

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for editable text examples.
type Model struct {
	Fields  [2]editabletext.State
	Sources [2]*ui.Signal[editabletext.Source]
}

// EditableText01 demonstrates single-line inline editable names with host revision checks.
//
//mila:example EditableText-01
func EditableText01(model *Model) {
	// Retain model.Fields and model.Sources on the owning model with stable object IDs.
	labels := [2]string{"Thread name", "Project name"}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(540), style.Gap(theme.SpaceSection)).Children(func() {
		for i, label := range labels {
			field := model.Sources[i]
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(label).Style(
					style.PaddingStart(theme.SpaceTight),
					theme.TextRoleStyle(theme.TextCaption),
					style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Muted })),
				)
				editabletext.Text(&model.Fields[i], field.Get, editabletext.Options{
					Label:       prop.Str(label),
					Placeholder: prop.Str("Add text"),
					FontSize:    20,
					FontWeight:  600,
					OnConfirm: func(q editabletext.Change) error {
						if strings.TrimSpace(q.Value) == "" {
							return errors.New("Enter a name.")
						}
						if utf8.RuneCountInString(q.Value) > 160 {
							return errors.New("Use 160 characters or fewer.")
						}
						current := field.Peek()
						if current.ID != q.ID || current.Revision != q.Revision {
							return errors.New("This value changed. Review the latest text.")
						}
						current.Value = q.Value
						current.Revision++
						field.Set(current)
						return nil
					},
				})
			})
		}
	})
}

// EditableText02 demonstrates a multiline inline editable description with host revision checks.
//
//mila:example EditableText-02
func EditableText02(model *Model) {
	// Retain model.Fields[0] and model.Sources[0] on the owning model with a stable object ID.
	field := model.Sources[0]
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(540), style.Gap(theme.SpaceMicro)).Children(func() {
		ui.Text("Description").Style(
			style.PaddingStart(theme.SpaceTight),
			theme.TextRoleStyle(theme.TextCaption),
			style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Text.Muted })),
		)
		editabletext.Text(&model.Fields[0], field.Get, editabletext.Options{
			Label:       prop.Str("Description"),
			Placeholder: prop.Str("Add text"),
			Multiline:   true,
			OnConfirm: func(q editabletext.Change) error {
				if utf8.RuneCountInString(q.Value) > 160 {
					return errors.New("Use 160 characters or fewer.")
				}
				current := field.Peek()
				if current.ID != q.ID || current.Revision != q.Revision {
					return errors.New("This value changed. Review the latest text.")
				}
				current.Value = q.Value
				current.Revision++
				field.Set(current)
				return nil
			},
		})
	})
}
