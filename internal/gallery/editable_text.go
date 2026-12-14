package gallery

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var editableTextIDs = [...]string{"editable-text-name", "editable-text-description"}

type editableTextDemo struct {
	Fields                     [2]editabletext.State
	Sources                    [2]*ui.Signal[*editabletext.Source]
	ReadOnly, Disabled, Narrow *ui.Signal[bool]
	Other                      bool
}

func editableCopy(language, key string) string { return galleryText(language, "editableText"+key) }

func (d *editableTextDemo) ensure(index int, language string) {
	if d.Sources[0] != nil {
		return
	}
	d.ReadOnly, d.Disabled, d.Narrow = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	first := editabletext.Source{ID: "thread-17/title", Revision: 1, Value: editableCopy(language, "NameValue")}
	if index == 1 {
		first = editabletext.Source{ID: "project-8/description", Revision: 1, Value: editableCopy(language, "DescriptionValue")}
	}
	d.Sources[0] = ui.NewSignalFunc(new(first), func(a, b *editabletext.Source) bool { return *a == *b })
	d.Sources[1] = ui.NewSignalFunc(&editabletext.Source{ID: "project-8/title", Revision: 1, Value: editableCopy(language, "ProjectValue")}, func(a, b *editabletext.Source) bool { return *a == *b })
}

func (d *editableTextDemo) confirm(index int, language string, q editabletext.Change) error {
	if strings.TrimSpace(q.Value) == "" && index == 0 {
		return errors.New(editableCopy(language, "Required"))
	}
	if utf8.RuneCountInString(q.Value) > 160 {
		return errors.New(editableCopy(language, "TooLong"))
	}
	for _, field := range d.Sources {
		current := *field.Peek()
		if current.ID == q.ID && current.Revision == q.Revision {
			current.Value = q.Value
			current.Revision++
			field.Set(new(current))
			return nil
		}
	}
	return errors.New(editableCopy(language, "Changed"))
}

func renderEditableText(index int, d *editableTextDemo) {
	c := ui.Current()
	d.ensure(index, ui.Untrack(c.Locale))
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(func() float32 {
		if d.Narrow.Get() {
			return 260
		}
		return 540
	}), style.Gap(22))
	stage.Children(func() {
		count := 2
		if index == 1 {
			count = 1
		}
		for i := range count {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
				label := func() string { return editableFieldLabel(index, i, c.Locale()) }
				ui.Text(label).Style(style.PaddingStart(6), paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted))
				o := editabletext.Options{
					Label:       label,
					Placeholder: func() string { return editableCopy(c.Locale(), "Placeholder") },
					Multiline:   index == 1,
					ReadOnly:    d.ReadOnly.Get,
					OnConfirm:   func(q editabletext.Change) error { return d.confirm(index, c.Locale(), q) },
				}
				if index == 0 {
					o.FontSize, o.FontWeight = 20, 600
				}
				editabletext.Text(&d.Fields[i], func() editabletext.Source { return *d.Sources[i].Get() }, o).Disabled(d.Disabled.Get)
			})
		}
	})
}

func (s *State) editableTextSections(index int) documentDetail {
	d := &s.EditableTexts[index]
	if s.Browser.ModuleStageOnly {
		d = &s.EditableModules[index]
	}
	d.ensure(index, s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: editableCopy(s.locale, fmt.Sprintf("Title%d", index)),
			Preview: func(_ float32) {
				renderEditableText(index, d)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{Label: func() string { return editableCopy(c.Locale(), "ReadOnly") }})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return editableCopy(c.Locale(), "Disabled") }})
					checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string { return editableCopy(c.Locale(), "Narrow") }})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					for _, action := range []string{"Replace", "Clear", "External", "Switch"} {
						button.Button(func() string { return editableCopy(c.Locale(), action) }, button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}}).OnClick(func() {
							language := c.Locale()
							current := *d.Sources[0].Peek()
							switch action {
							case "Replace":
								d.Fields[0].ReplaceDraft(current.ID, editableCopy(language, "Replacement"))
							case "Clear":
								d.Fields[0].ReplaceDraft(current.ID, "")
							case "External":
								current.Revision++
								current.Value = editableCopy(language, "ExternalValue")
								d.Sources[0].Set(new(current))
							case "Switch":
								d.Other = !d.Other
								id, value := "thread-17/title", editableCopy(language, "NameValue")
								if index == 1 {
									id, value = "project-8/description", editableCopy(language, "DescriptionValue")
								}
								if d.Other {
									id, value = "thread-29/title", editableCopy(language, "OtherValue")
								}
								d.Sources[0].Set(&editabletext.Source{ID: id, Revision: current.Revision + 1, Value: value})
							}
						})
					}
				})
			},
		}},
		BuildCode: func() string { return editableTextSource(index, s.locale, d) },
	}
}

func editableTextCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 590 + index, ID: editableTextIDs[index], Name: editableCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: editableCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: editableCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "editable-text", Guide: "editable-text", sourceFile: "editable_text.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.editableTextSections(index), size.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.editableTextSections(index) }}
}

func editableFieldLabel(index, field int, language string) string {
	if index == 1 {
		return editableCopy(language, "DescriptionLabel")
	}
	if field == 1 {
		return editableCopy(language, "ProjectLabel")
	}
	return editableCopy(language, "NameLabel")
}

func editableTextSource(index int, language string, d *editableTextDemo) string {
	d.ensure(index, language)
	count := 2
	if index == 1 {
		count = 1
	}
	width := 540
	if d.Narrow.Get() {
		width = 260
	}
	var b strings.Builder
	fmt.Fprintf(&b, `// Imports: errors, strings, unicode/utf8, MyGo style and ui, Mila editabletext.
type Example struct {
    Fields [%d]editabletext.State
    Sources [%d]*ui.Signal[editabletext.Source]
}

func (m *Example) View() {
    ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(%d), style.Gap(22)).Children(func() {
`, count, count, width)
	for i := range count {
		src := *d.Sources[i].Get()
		readOnlyExpr := "prop.False"
		if d.ReadOnly.Get() {
			readOnlyExpr = "prop.True"
		}
		fmt.Fprintf(&b, `        ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(5)).Children(func() {
            if m.Sources[%d] == nil {
                m.Sources[%d] = ui.NewSignal(editabletext.Source{ID: %q, Revision: %d, Value: %q})
            }
            field := m.Sources[%d]
            label := %q
            ui.Text(label).Style(style.PaddingStart(6), style.FontSize(12), style.TextColor(style.Palette.TextMuted))
            editabletext.Text(&m.Fields[%d], field.Get, editabletext.Options{
                Label: prop.Str(label), Placeholder: prop.Str(%q),
                Multiline: %t, ReadOnly: %s,
`, i, i, src.ID, src.Revision, src.Value, i, editableFieldLabel(index, i, language), i, editableCopy(language, "Placeholder"), index == 1, readOnlyExpr)
		if index == 0 {
			b.WriteString("                FontSize: 20, FontWeight: 600,\n")
		}
		fmt.Fprintf(&b, `                OnConfirm: func(q editabletext.Change) error {
                    if %t && strings.TrimSpace(q.Value) == "" { return errors.New(%q) }
                    if utf8.RuneCountInString(q.Value) > 160 { return errors.New(%q) }
                    current := field.Peek()
                    if current.ID != q.ID || current.Revision != q.Revision { return errors.New(%q) }
                    current.Value = q.Value
                    current.Revision++
                    field.Set(current)
                    return nil
                },
            }).Disabled(%t)
        })
`, index == 0, editableCopy(language, "Required"), editableCopy(language, "TooLong"), editableCopy(language, "Changed"), d.Disabled.Get())
	}
	b.WriteString("    })\n}\n")
	return b.String()
}
