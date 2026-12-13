package gallery

import (
	"fmt"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/enveditor"
)

type envEditorDemo struct {
	Values                     *ui.Signal[*[]enveditor.Variable]
	Seeded                     bool
	Narrow, ReadOnly, Disabled *ui.Signal[bool]
}
type envEditorFamily struct{ Form, Module, Preview envEditorDemo }

func envCopy(language, key string) string { return galleryText(language, "envEditor"+key) }

func (d *envEditorDemo) seed() {
	if d.Seeded {
		return
	}
	d.Seeded = true
	d.Narrow, d.ReadOnly, d.Disabled = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	d.Values = ui.NewSignalFunc(&[]enveditor.Variable{
		{ID: "app", Key: "APP_URL", Value: "https://app.example.com"},
		{ID: "region", Key: "REGION", Value: "eu-west"},
		{ID: "level", Key: "LOG_LEVEL", Value: "info"},
	}, func(a, b *[]enveditor.Variable) bool { return slices.Equal(*a, *b) })
}

func (d *envEditorDemo) values() []enveditor.Variable { return *d.Values.Get() }

func renderEnvEditor(d *envEditorDemo) {
	c := ui.Current()
	d.seed()
	width := func() float32 {
		if d.Narrow.Get() {
			return 340
		}
		return 680
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width)).Children(func() {
		// A replacement mount can start before its predecessor retires.
		// Only the host's values survive it. Each editor owns its own row drafts.
		var state enveditor.State
		enveditor.Editor(&state, readers.Func[[]enveditor.Variable](d.values), enveditor.Options{
			TitleFunc:       func() string { return envCopy(c.Locale(), "Heading") },
			DescriptionFunc: func() string { return envCopy(c.Locale(), "Description") },
			Environment:     true,
			ReadOnlyFunc:    d.ReadOnly.Get,
			DisabledFunc:    d.Disabled.Get,
			OnChange:        func(v []enveditor.Variable) { d.Values.Set(new(v)) },
		})
	})
}

func (s *State) envEditorSections() documentDetail {
	d := &s.EnvEditors.Form
	if s.Browser.ModuleStageOnly {
		d = &s.EnvEditors.Module
	}
	d.seed()
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   envCopy(s.locale, "Title"),
			Preview: func(_ float32) { renderEnvEditor(d) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Narrow, checkbox.Options{LabelFunc: func() string { return envCopy(c.Locale(), "Narrow") }})
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{LabelFunc: func() string { return envCopy(c.Locale(), "ReadOnly") }})
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: func() string { return envCopy(c.Locale(), "Disabled") }})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
					for _, action := range []string{"External", "Long"} {
						button.Button(func() string { return envCopy(c.Locale(), action) }, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}).OnClick(func() {
							next := slices.Clone(*d.Values.Peek())
							for i := range next {
								if action == "External" && next[i].ID == "region" {
									next[i].Value = "ap-southeast"
								}
								if action == "Long" && next[i].ID == "app" {
									next[i].Value = "https://app.example.com/projects/observability?region=eu-west&level=info#overview\nSecond line: \"release\""
								}
							}
							d.Values.Set(new(next))
						})
					}
				})
			},
		}},
		BuildCode: func() string { return envEditorSource(d, s.locale) },
	}
}

func envEditorSource(d *envEditorDemo, language string) string {
	d.seed()
	width := 680
	if d.Narrow.Get() {
		width = 340
	}
	return fmt.Sprintf(`// Retain values on the window model so IDs survive renames.
type Example struct {
    Values *ui.Signal[[]enveditor.Variable]
}

func (m *Example) View() {
    if m.Values == nil {
        m.Values = ui.NewSignalFunc([]enveditor.Variable{
            {ID: "app", Key: "APP_URL", Value: "https://app.example.com"},
            {ID: "region", Key: "REGION", Value: "eu-west"},
            {ID: "level", Key: "LOG_LEVEL", Value: "info"},
        }, nil)
    }
    ui.Column().Style(style.Width(style.Fill), style.MaxWidth(%d)).Children(func() {
        var state enveditor.State
        enveditor.Editor(&state, m.Values, enveditor.Options{
            Title: %q, Description: %q, Environment: true,
            ReadOnly: %t, Disabled: %t, OnChange: m.Values.Set,
        })
    })
}`, width, envCopy(language, "Heading"), envCopy(language, "Description"), d.ReadOnly.Get(), d.Disabled.Get())
}

func envEditorCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 742, ID: "env-editor", Name: envCopy("zh-Hans", "Title"), ShortName: envCopy("zh-Hans", "Title"), Purpose: envCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "env-editor", Guide: "env-editor", sourceFile: "env_editor.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.envEditorSections() }, render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.envEditorSections(), d.ContentWidth)
		}}
}
