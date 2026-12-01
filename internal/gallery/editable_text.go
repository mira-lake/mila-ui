package gallery

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var editableTextIDs = [...]string{"editable-text-name", "editable-text-description"}

type editableTextDemo struct {
	Fields                            [2]editabletext.State
	Sources                           [2]editabletext.Source
	ReadOnly, Disabled, Narrow, Other bool
}

func editableCopy(language, key string) string { return galleryText(language, "editableText"+key) }

func (d *editableTextDemo) ensure(index int, language string) {
	if d.Sources[0].ID != "" {
		return
	}
	d.Sources[0] = editabletext.Source{ID: "thread-17/title", Revision: 1, Value: editableCopy(language, "NameValue")}
	d.Sources[1] = editabletext.Source{ID: "project-8/title", Revision: 1, Value: editableCopy(language, "ProjectValue")}
	if index == 1 {
		d.Sources[0] = editabletext.Source{ID: "project-8/description", Revision: 1, Value: editableCopy(language, "DescriptionValue")}
	}
}

func (d *editableTextDemo) confirm(index int, language string, q editabletext.Change) error {
	if strings.TrimSpace(q.Value) == "" && index == 0 {
		return errors.New(editableCopy(language, "Required"))
	}
	if utf8.RuneCountInString(q.Value) > 160 {
		return errors.New(editableCopy(language, "TooLong"))
	}
	for i := range d.Sources {
		if d.Sources[i].ID == q.ID && d.Sources[i].Revision == q.Revision {
			d.Sources[i].Value = q.Value
			d.Sources[i].Revision++
			return nil
		}
	}
	return errors.New(editableCopy(language, "Changed"))
}

func renderEditableText(c *ui.Context, index int, d *editableTextDemo) {
	language := c.Locale()
	d.ensure(index, language)
	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(540).Gap(22)
	if d.Narrow {
		stage.MaxWidth(260)
	}
	stage.Children(func() {
		count := 2
		if index == 1 {
			count = 1
		}
		for i := range count {
			c.Key(i)
			ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
				label := editableCopy(c.Locale(), "NameLabel")
				if i == 1 {
					label = editableCopy(c.Locale(), "ProjectLabel")
				}
				if index == 1 {
					label = editableCopy(c.Locale(), "DescriptionLabel")
				}
				ui.Text(c, label).PaddingStart(6).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				o := editabletext.Options{Label: label, Placeholder: editableCopy(c.Locale(), "Placeholder"), Multiline: index == 1,
					ReadOnly: d.ReadOnly, Disabled: d.Disabled, OnConfirm: func(q editabletext.Change) error { return d.confirm(index, language, q) }}
				if index == 0 {
					o.FontSize, o.FontWeight = 20, 600
				}
				editabletext.Text(c, &d.Fields[i], d.Sources[i], o)
			})
		}
	})
}

func (s *State) editableTextSections(index int) []documentSection {
	d := &s.EditableTexts[index]
	if s.Browser.ModuleStageOnly {
		d = &s.EditableModules[index]
	}
	d.ensure(index, s.locale)
	return []documentSection{{ID: "usage", Title: editableCopy(s.locale, fmt.Sprintf("Title%d", index)), Body: func(c *ui.Context, width float32) {
		language := c.Locale()
		s.documentExample(c, documentExampleOptions{ID: editableTextIDs[index], Label: editableCopy(language, fmt.Sprintf("Title%d", index)), Code: editableTextSource(index, language, d),
			Preview: func() { renderEditableText(c, index, d) }, Settings: func() {
				ui.Row(c).Wrap().Gap(12).Children(func() {
					checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: editableCopy(language, "ReadOnly")})
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: editableCopy(language, "Disabled")})
					checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: editableCopy(language, "Narrow")})
				})
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for _, action := range []string{"Replace", "Clear", "External", "Switch"} {
						c.Key(action)
						button.Button(c, editableCopy(language, action), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
							switch action {
							case "Replace":
								d.Fields[0].ReplaceDraft(d.Sources[0].ID, editableCopy(language, "Replacement"))
							case "Clear":
								d.Fields[0].ReplaceDraft(d.Sources[0].ID, "")
							case "External":
								d.Sources[0].Revision++
								d.Sources[0].Value = editableCopy(language, "ExternalValue")
							case "Switch":
								d.Other = !d.Other
								id, value := "thread-17/title", editableCopy(language, "NameValue")
								if index == 1 {
									id, value = "project-8/description", editableCopy(language, "DescriptionValue")
								}
								if d.Other {
									id, value = "thread-29/title", editableCopy(language, "OtherValue")
								}
								d.Sources[0] = editabletext.Source{ID: id, Revision: d.Sources[0].Revision + 1, Value: value}
							}
						})
					}
				})
			}})
	}}, {ID: "contract", Title: editableCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
		ui.Text(c, editableCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
	}}}
}

func editableTextCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 590 + index, ID: editableTextIDs[index], Name: editableCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: editableCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: editableCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "editable-text", sourceFile: "editable_text.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.editableTextSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.editableTextSections(index) }}
}

func editableTextSource(index int, language string, d *editableTextDemo) string {
	count := 2
	if index == 1 {
		count = 1
	}
	var b strings.Builder
	b.WriteString("// Imports: errors, strings, unicode/utf8; MyGo ui; Mila ui/editabletext.\ntype Example struct {\n    Fields [2]editabletext.State\n    Sources [2]editabletext.Source\n}\nfunc (m *Example) View(c *ui.Context) {\n    if m.Sources[0].ID == \"\" {\n        m.Sources = [2]editabletext.Source{\n")
	for _, source := range d.Sources {
		fmt.Fprintf(&b, "            {ID: %q, Revision: %d, Value: %q},\n", source.ID, source.Revision, source.Value)
	}
	width := 540
	if d.Narrow {
		width = 260
	}
	fmt.Fprintf(&b, "        }\n    }\n    ui.Column(c).FillWidth().MinWidth(0).MaxWidth(%d).Gap(22).Children(func() {\n", width)
	for i := range count {
		label := editableCopy(language, "NameLabel")
		if i == 1 {
			label = editableCopy(language, "ProjectLabel")
		}
		if index == 1 {
			label = editableCopy(language, "DescriptionLabel")
		}
		fmt.Fprintf(&b, "        c.Key(%d)\n        ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {\n            ui.Text(c, %q).PaddingStart(6).FontSize(12).TextColor(c.Theme().TextMuted)\n            editabletext.Text(c, &m.Fields[%d], m.Sources[%d], editabletext.Options{\n                Label: %q, Placeholder: %q, Multiline: %t, ReadOnly: %t, Disabled: %t,\n", i, label, i, i, label, editableCopy(language, "Placeholder"), index == 1, d.ReadOnly, d.Disabled)
		if index == 0 {
			b.WriteString("                FontSize: 20, FontWeight: 600,\n")
		}
		fmt.Fprintf(&b, `                OnConfirm: func(q editabletext.Change) error {
                    if %t && strings.TrimSpace(q.Value) == "" { return errors.New(%q) }
                    if utf8.RuneCountInString(q.Value) > 160 { return errors.New(%q) }
                    if m.Sources[%d].ID != q.ID || m.Sources[%d].Revision != q.Revision { return errors.New(%q) }
                    m.Sources[%d].Value = q.Value
                    m.Sources[%d].Revision++
                    return nil
                },
            })
        })
`, index == 0, editableCopy(language, "Required"), editableCopy(language, "TooLong"), i, i, editableCopy(language, "Changed"), i, i)
	}
	b.WriteString("    })\n}\n")
	return b.String()
}
