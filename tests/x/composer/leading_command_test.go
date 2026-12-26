package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestLeadingCommandHintReadsCurrentCatalog(t *testing.T) {
	items := []composer.CompletionItem{
		{Label: "/alias", ArgHint: "unscoped"},
		{Trigger: composer.TriggerMention, Label: "/alias", ArgHint: "mention"},
		{Trigger: composer.TriggerCommand, ID: "id", Label: "/label", ShortToken: " /Alias ", ArgHint: "first"},
		{Trigger: composer.TriggerCommand, Label: "/alias", ArgHint: "second", Pinned: true},
	}
	f, tt := setupCompletion(t, func(f *completionFixture) { f.items = items })
	click(t, tt, "Message composer")
	tt.Type(" \t/ALIAS　参数")
	requireHint := func(text string) {
		t.Helper()
		if _, ok := tt.AccessNamed(text); !ok {
			t.Fatalf("draft %q missing hint %q", f.state.Text, text)
		}
	}
	requireHint("first")
	items[2].ShortToken = "/else"
	f.update()
	tt.Frame()
	requireHint("second")
	items[3].ShortToken = " / "
	items[3].Label = " / "
	items[3].ID = " /alias "
	items[3].ArgHint = "by ID"
	f.update()
	tt.Frame()
	requireHint("by ID")
	items[3].Trigger = ""
	f.update()
	tt.Frame()
	for _, hint := range []string{"unscoped", "mention", "by ID", "first", "second"} {
		if _, ok := tt.AccessNamed(hint); ok {
			t.Fatalf("unexpected hint %q", hint)
		}
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || f.submits[0].Text != " \t/ALIAS　参数" || len(f.submits[0].References) != 0 || len(f.commands) != 0 {
		t.Fatalf("handwritten command submitted %+v, command callbacks %v", f.submits, f.commands)
	}
}

func TestLeadingCommandQueryBoundaries(t *testing.T) {
	var queries []string
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = []composer.CompletionItem{{Trigger: composer.TriggerCommand, Label: "/local"}}
		f.queryFn = func(kind composer.TriggerKind, query string) []composer.CompletionItem {
			queries = append(queries, string(kind)+" "+query)
			return []composer.CompletionItem{
				{Trigger: composer.TriggerSkill, ShortToken: query, ArgHint: "skill"},
				{Label: " /remote ", ArgHint: "remote arguments"},
			}
		}
	})
	for _, text := range []string{"prose @doc and $skill", "/remote", "/local argument", "//remote argument", "line\n/remote arg"} {
		f.state.ReplaceDraft(text)
		tt.Frame()
		if len(queries) != 0 {
			t.Fatalf("draft %q queried %v", text, queries)
		}
	}
	f.state.ReplaceDraft("/ReMoTe argument")
	tt.Frame()
	if _, ok := tt.AccessNamed("remote arguments"); !ok || len(queries) != 1 {
		t.Fatalf("remote hint visible %v, queries %v", ok, queries)
	}
	for _, query := range queries {
		if query != "command ReMoTe" {
			t.Fatalf("unexpected query %q", query)
		}
	}
	click(t, tt, "Message composer")
	queries = nil
	f.state.ReplaceDraft("/remote @doc")
	tt.Frame()
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok || len(queries) == 0 {
		t.Fatalf("mention menu visible %v, queries %v", ok, queries)
	}
	for _, query := range queries {
		if query != "mention doc" {
			t.Fatalf("open mention menu queried %q", query)
		}
	}
}

func TestLeadingCommandHighlightAndHintSources(t *testing.T) {
	items := []composer.CompletionItem{{ArgHint: "static arguments"}}
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = items
		f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem {
			return []composer.CompletionItem{{Label: "/report", ArgHint: "provider arguments"}}
		}
	})
	f.state.ReplaceDraft("/REPORT data")
	tok := theme.TokensFor(theme.Theme(false))
	commandInk := tok.TintTone(tok.Accent.Teal, theme.Tint{}).Text
	editorHasCommandInk := func() bool {
		t.Helper()
		r, ok := tt.Find("Message composer")
		if !ok {
			t.Fatal("missing editor")
		}
		img := tt.Image()
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if testkit.ColorNear(img.RGBAAt(x, y), commandInk) {
					return true
				}
			}
		}
		return false
	}
	for _, tc := range []struct {
		label   string
		trigger composer.TriggerKind
		ink     bool
		hint    string
	}{
		{"/report", composer.TriggerCommand, true, "static arguments"},
		{"//report", composer.TriggerCommand, true, "provider arguments"},
		{"/report", "", false, "provider arguments"},
		{"/report", composer.TriggerSkill, false, "provider arguments"},
	} {
		items[0].Label, items[0].Trigger = tc.label, tc.trigger
		f.update()
		tt.Frame()
		_, hint := tt.AccessNamed(tc.hint)
		if ink := editorHasCommandInk(); ink != tc.ink || !hint {
			t.Fatalf("label %q trigger %q: command ink %v, hint %q visible %v", tc.label, tc.trigger, ink, tc.hint, hint)
		}
	}
}

func TestSelectedCommandHintUntilDraftLeavesCommand(t *testing.T) {
	item := composer.CompletionItem{ID: "action", Label: "/act", ArgHint: "selected", Meta: map[string]string{"scope": "document"}}
	var queries int
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = nil
		f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem {
			queries++
			return []composer.CompletionItem{item}
		}
	})
	click(t, tt, "Message composer")
	tt.Type("/act")
	tt.Key(0, ui.KeyEnter)
	if len(f.selectedRefs) != 1 || f.selectedRefs[0].ID != item.ID || f.selectedRefs[0].Meta["scope"] != "document" {
		t.Fatalf("selection = %+v", f.selectedRefs)
	}
	item.ArgHint = "current catalog"
	before := queries
	tt.Type("argument")
	if _, ok := tt.AccessNamed("selected"); !ok || queries != before || !tt.Focused("Message composer") {
		t.Fatalf("selected hint visible %v, extra queries %d, draft %q", ok, queries-before, f.state.Text)
	}
	f.state.Text = "plain text"
	f.state.Refresh()
	tt.Frame()
	f.state.Text = "/act argument"
	f.state.Refresh()
	tt.Frame()
	if _, ok := tt.AccessNamed("current catalog"); !ok {
		t.Fatal("retyped command retained the previous selection")
	}
}
