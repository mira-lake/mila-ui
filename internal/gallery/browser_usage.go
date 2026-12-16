package gallery

import "sync"

// Document pages build their own examples from the active demo. For a topic
// without an active page, reuse the first example with its initial settings.
// Only the resulting strings survive the temporary gallery.
var topicUsage struct {
	once     sync.Once
	examples map[string]string
}

func browserUsage() map[string]string {
	topicUsage.once.Do(func() {
		// Reading pages, package-only topics and code-free forms still have
		// a small usage reference. Keep these out of the page's code panel.
		examples := map[string]string{
			"foundation": `theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))`,
			"settings": `settings.Section(settings.SectionOptions{Title: prop.Str("General")}, func(s *settings.Scope) {
	s.Row(settings.RowOptions{Title: prop.Str("Auto save")}, func() {
		toggle.Switch(autoSave, toggle.SwitchOptions{Label: prop.Str("Auto save")})
	})
})`,
			"tool-call": `card.ToolCall(row.Open, card.ToolCallOptions{
	Name: prop.Str(call.Name), Summary: prop.Str(call.Summary), Status: prop.Str(call.Status),
	Detail: func() {
		codeblock.CodeBlock(&row.Input, call.Command, codeblock.Options{
			Title: prop.Str("Input"), Language: prop.Str("sh"), Controls: true, Copy: true, MaxHeight: 300,
		})
		codeblock.CodeBlock(&row.Output, call.Result, codeblock.Options{
			Title: prop.Str("Output"), Language: prop.Str(call.ResultLanguage), Controls: true, Copy: true, MaxHeight: 300,
		})
	},
}).Key(call.ID)`,
			"surface": `surface.Surface(open, surface.Options{Label: prop.Str("Notes"), Drawer: true}, func() {
	surface.PanelHeader(surface.PanelHeaderOptions{Title: prop.Str("Notes"), OnClose: func() { open.Set(false) }})
}, func() {
	input.Input(draft, input.Options{Label: prop.Str("Note")})
}, nil, scroll)`,
		}
		s := New()
		defer s.Close()
		s.ComponentsOnly = true
		s.locale = "en"
		for _, entry := range Catalog() {
			if entry.sections == nil || examples[entry.Topic] != "" {
				continue
			}
			s.Page = entry.Index
			if detail := entry.sections(s); detail.hasCode() {
				examples[entry.Topic] = detail.resolveCode()
			}
		}
		topicUsage.examples = examples
	})
	return topicUsage.examples
}
