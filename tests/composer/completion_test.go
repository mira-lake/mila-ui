package composer_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type completionFixture struct {
	state           *composer.State
	shortcut        composer.SubmitShortcut
	loading         bool
	emptyText       string
	items           []composer.CompletionItem
	categories      []composer.CompletionCategory
	queryFn         func(composer.TriggerKind, string) []composer.CompletionItem
	variantCycleKey composer.VariantCycleKey
	voiceEnabled    bool
	voicePhase      recorder.Phase
	dark            bool

	submits      []composer.SubmitEvent
	selectedRefs []composer.Reference
	commands     []struct {
		item composer.CompletionItem
		args string
	}
	voiceCancels int
}

func defaultCompletionItems() []composer.CompletionItem {
	return []composer.CompletionItem{
		{
			ID:             "model-gpt-54",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "gpt-5.4",
			ShortToken:     "gpt-5.4",
			Subtitle:       "codex-pro",
			Badge:          "84%",
			Keywords:       []string{"codex", "openai"},
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "high",
			RecentRank:     30,
			Meta: map[string]string{
				"provider": "codex",
				"account":  "codex-pro",
				"model":    "gpt-5.4",
				"quota":    "84%",
			},
		},
		{
			ID:             "model-claude-opus",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "claude-opus-4.6",
			ShortToken:     "claude-opus-4.6",
			Subtitle:       "claude-max",
			Badge:          "62%",
			Keywords:       []string{"anthropic", "claude"},
			Variants:       []string{"medium", "high"},
			DefaultVariant: "high",
			Pinned:         true,
			RecentRank:     20,
			Meta: map[string]string{
				"provider": "anthropic",
				"account":  "claude-max",
				"model":    "claude-opus-4.6",
			},
		},
		{
			ID:         "sess-router-retry",
			Trigger:    composer.TriggerEntity,
			Category:   "session",
			Label:      "修复路由器重试逻辑",
			ShortToken: "修复路由器重试逻辑",
			Subtitle:   "gateway · 2h",
			Keywords:   []string{"router", "retry"},
			RecentRank: 15,
			Meta: map[string]string{
				"session_id": "sess-router-retry",
				"project":    "gateway",
			},
		},
		{
			ID:         "file-toolbar",
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      "toolbar.go",
			ShortToken: "ui/composer/toolbar.go",
			Subtitle:   "ui/composer/",
			Keywords:   []string{"ui/composer/toolbar.go"},
			RecentRank: 20,
		},
		{
			ID:         "file-composer",
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      "composer.go",
			ShortToken: "ui/composer/composer.go",
			Subtitle:   "ui/composer/",
			Keywords:   []string{"ui/composer/composer.go"},
			RecentRank: 10,
		},
		{
			ID:          "skill-go",
			Trigger:     composer.TriggerSkill,
			Category:    "skill",
			Label:       "go-engineering",
			ShortToken:  "go-engineering",
			Badge:       "Skill",
			Description: "Go engineering practices",
			RecentRank:  15,
		},
		{
			ID:          "cmd-compact",
			Trigger:     composer.TriggerCommand,
			Category:    "command",
			Label:       "/compact",
			ShortToken:  "compact",
			ArgHint:     "[focus]",
			Description: "Compact active conversation context",
			RecentRank:  20,
		},
		{
			ID:              "cmd-plan",
			Trigger:         composer.TriggerCommand,
			Category:        "command",
			Label:           "/plan",
			ShortToken:      "plan",
			Description:     "Toggle Plan mode",
			ExecuteOnSelect: true,
			RecentRank:      15,
		},
		{
			ID:             "cmd-mention",
			Trigger:        composer.TriggerCommand,
			Category:       "command",
			Label:          "/mention",
			ShortToken:     "mention",
			Description:    "Mention a workspace file",
			ReplaceTrigger: '@',
			RecentRank:     10,
		},
	}
}

func defaultCompletionCategories() []composer.CompletionCategory {
	return []composer.CompletionCategory{
		{ID: "model", Label: "Models"},
		{ID: "session", Label: "Sessions"},
	}
}

func setupCompletion(t *testing.T, configure func(*completionFixture)) (*completionFixture, *ui.Tester) {
	t.Helper()
	f := &completionFixture{
		state:      composer.NewState(),
		shortcut:   composer.SubmitModEnter,
		items:      defaultCompletionItems(),
		categories: defaultCompletionCategories(),
	}
	if configure != nil {
		configure(f)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(f.dark))
		// Place composer near the bottom so upward popovers have ample headroom.
		ui.Column(c).FillWidth().FillHeight().Justify(ui.End).Padding(16).Children(func() {
			c.Key("composer-completion-root")
			composer.Composer(c, f.state, composer.Options{
				SubmitShortcut: f.shortcut,
				Voice: composer.VoiceOptions{
					Enabled: f.voiceEnabled,
					Phase:   f.voicePhase,
					OnCancel: func() {
						f.voiceCancels++
						f.voicePhase = recorder.Idle
					},
				},
				Completion: composer.CompletionOptions{
					Items:           f.items,
					Query:           f.queryFn,
					Categories:      f.categories,
					Loading:         f.loading,
					EmptyText:       f.emptyText,
					VariantCycleKey: f.variantCycleKey,
					OnSelect: func(ref composer.Reference) {
						f.selectedRefs = append(f.selectedRefs, ref)
					},
					OnCommand: func(item composer.CompletionItem, args string) {
						f.commands = append(f.commands, struct {
							item composer.CompletionItem
							args string
						}{item: item, args: args})
						if item.ID == "cmd-plan" {
							f.state.PlanMode = !f.state.PlanMode
						}
					},
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					f.submits = append(f.submits, ev)
				},
			})
		})
	}, 720, 620)
	tt.SetLocale("en")
	tt.Frame()
	return f, tt
}

func TestMentionTriggerFilterAcceptAndSubmitReferences(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("inspect @tool")

	if _, ok := tt.Access("toolbar.go"); !ok {
		t.Fatal("@tool did not open completion popup with toolbar.go")
	}
	if _, ok := tt.Access("composer.go"); ok {
		t.Fatal("@tool should filter out non-matching composer.go")
	}

	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "inspect @ui/composer/toolbar.go " {
		t.Fatalf("state.Text = %q, want %q", f.state.Text, "inspect @ui/composer/toolbar.go ")
	}
	if len(f.selectedRefs) != 1 || f.selectedRefs[0].ID != "file-toolbar" {
		t.Fatalf("OnSelect refs = %+v", f.selectedRefs)
	}
	refs := f.state.References()
	if len(refs) != 1 || refs[0].Trigger != composer.TriggerMention || refs[0].Token != "@ui/composer/toolbar.go" {
		t.Fatalf("State.References() = %+v", refs)
	}

	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 1 || f.submits[0].References[0].ID != "file-toolbar" {
		t.Fatalf("SubmitEvent.References = %+v", f.submits)
	}
}

func TestEntityMarkdownGuardsTabVariantCycleAndStructuredSubmit(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.shortcut = composer.SubmitEnter
	})
	click(t, tt, "Message composer")

	// Markdown headings and mid-word '#' must not open the popup.
	tt.Type("# Heading")
	if _, ok := tt.Access("Completion suggestions"); ok {
		t.Fatal("Markdown '# Heading' unexpectedly opened completion popup")
	}
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("## Subheading")
	if _, ok := tt.Access("Completion suggestions"); ok {
		t.Fatal("Markdown '## Subheading' unexpectedly opened completion popup")
	}
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("url#anchor")
	if _, ok := tt.Access("Completion suggestions"); ok {
		t.Fatal("mid-word 'url#anchor' unexpectedly opened completion popup")
	}

	// '#codex' opens flattened model row; Tab cycles default high -> xhigh; Enter inserts without submitting.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("delegate to #codex")
	if _, ok := tt.Access("gpt-5.4"); !ok {
		t.Fatal("#codex did not show flattened gpt-5.4 row")
	}

	// Default variant is high; pressing Tab cycles to xhigh without enabling PlanMode.
	tt.Key(0, ui.KeyTab)
	if f.state.PlanMode {
		t.Fatal("plain Tab on variant row unexpectedly toggled PlanMode")
	}
	tt.Key(0, ui.KeyEnter)
	if len(f.submits) != 0 {
		t.Fatalf("Enter while popup open submitted draft in SubmitEnter mode: %+v", f.submits)
	}
	wantText := "delegate to #gpt-5.4(xhigh) "
	if f.state.Text != wantText {
		t.Fatalf("state.Text = %q, want %q", f.state.Text, wantText)
	}

	// Now plain Enter submits in SubmitEnter mode with structured metadata intact.
	tt.Key(0, ui.KeyEnter)
	if len(f.submits) != 1 {
		t.Fatalf("expected 1 submit, got %d", len(f.submits))
	}
	if len(f.submits[0].References) != 1 {
		t.Fatalf("SubmitEvent.References = %+v, want 1", f.submits[0].References)
	}
	ref := f.submits[0].References[0]
	if ref.ID != "model-gpt-54" || ref.Variant != "xhigh" || ref.Meta["account"] != "codex-pro" || ref.Meta["provider"] != "codex" {
		t.Fatalf("unexpected structured model reference: %+v", ref)
	}
}

func TestVariantCapsuleDirectClickAndLastUsedMemory(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#codex")

	// Active row exposes inline variant capsules; clicking "medium" inserts immediately.
	click(t, tt, "medium")
	if f.state.Text != "#gpt-5.4(medium) " {
		t.Fatalf("capsule click inserted %q, want %q", f.state.Text, "#gpt-5.4(medium) ")
	}
	if refs := f.state.References(); len(refs) != 1 || refs[0].Variant != "medium" {
		t.Fatalf("capsule click refs = %+v", refs)
	}

	// Next time '#codex' is opened, "medium" is remembered as last-used variant.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("#codex")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#gpt-5.4(medium) " {
		t.Fatalf("remembered variant inserted %q, want %q", f.state.Text, "#gpt-5.4(medium) ")
	}
}

func TestEntityCategoryTabsAndShorthandPrefix(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#")

	// Category filter tabs appear in '#' header.
	if _, ok := tt.Access("Models"); !ok {
		t.Fatal("missing Models category tab")
	}
	if _, ok := tt.Access("Sessions"); !ok {
		t.Fatal("missing Sessions category tab")
	}

	// Clicking Sessions hides model rows and shows session rows.
	click(t, tt, "Sessions")
	if _, ok := tt.Access("gpt-5.4"); ok {
		t.Fatal("Models row should be filtered out under Sessions tab")
	}
	if _, ok := tt.Access("修复路由器重试逻辑"); !ok {
		t.Fatal("Session row missing under Sessions tab")
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#修复路由器重试逻辑 " {
		t.Fatalf("accepted session text = %q", f.state.Text)
	}

	// '#s:' shorthand prefix filters directly to sessions.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("#s:router")
	if _, ok := tt.Access("gpt-5.4"); ok {
		t.Fatal("#s:router should exclude model candidates")
	}
	if _, ok := tt.Access("修复路由器重试逻辑"); !ok {
		t.Fatal("#s:router did not match session candidate")
	}
}

func TestSkillAndSlashCommandsTransformExecuteAndArgHint(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")

	// '$' skill trigger.
	tt.Type("apply $go")
	if _, ok := tt.Access("go-engineering"); !ok {
		t.Fatal("$go did not open skill completion")
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "apply $go-engineering " {
		t.Fatalf("skill insert text = %q", f.state.Text)
	}

	// '/mention' transforms into '@' and immediately opens the file completion popup.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("/men")
	if _, ok := tt.Access("/mention"); !ok {
		t.Fatal("/men did not list /mention command")
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@" {
		t.Fatalf("/mention text = %q, want %q", f.state.Text, "@")
	}
	if _, ok := tt.Access("toolbar.go"); !ok {
		t.Fatal("/mention did not immediately transition into '@' file completion popup")
	}

	// '/plan' with ExecuteOnSelect invokes OnCommand and clears the command token.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("/pl")
	tt.Key(0, ui.KeyEnter)
	if len(f.commands) != 1 || f.commands[0].item.ID != "cmd-plan" {
		t.Fatalf("OnCommand calls = %+v, want cmd-plan", f.commands)
	}
	if !f.state.PlanMode {
		t.Fatal("/plan command did not toggle PlanMode")
	}
	if f.state.Text != "" {
		t.Fatalf("state.Text after ExecuteOnSelect = %q, want empty", f.state.Text)
	}

	// '/compact ' displays inline parameter hint strip once popup closes.
	click(t, tt, "Message composer")
	tt.Type("/compact ")
	if _, ok := tt.Access("Completion suggestions"); ok {
		t.Fatal("popup should close after space following /compact")
	}
	if _, ok := tt.Access("[focus]"); !ok {
		t.Fatal("missing inline ArgHint '[focus]' for leading '/compact '")
	}
}

func TestCompletionEscapeIMEGuardAndArrowPrecedence(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.voiceEnabled = true
		f.voicePhase = recorder.Recording
		f.state.History = []string{"previous history entry"}
	})
	click(t, tt, "Message composer")
	tt.Type("#")

	// ArrowDown navigates completion rows rather than prompt history.
	tt.Key(0, ui.KeyDown)
	if f.state.Text != "#" {
		t.Fatalf("ArrowDown with open popup altered draft via history: %q", f.state.Text)
	}

	// IME composition bypasses popup keys (Tab, Enter, Escape).
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyTab)
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyEnter)
	tt.Compose("zhong", 5)
	tt.Key(0, ui.KeyEscape)
	if len(f.selectedRefs) != 0 || len(f.state.References()) != 0 {
		t.Fatalf("IME preedit accepted completion: text=%q selected=%+v", f.state.Text, f.selectedRefs)
	}
	if f.voiceCancels != 0 {
		t.Fatalf("IME Escape cancelled voice recording: %d", f.voiceCancels)
	}

	// End composition, re-trigger '#', and verify Escape dismisses popup without cancelling voice.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Compose("", 0)
	tt.Type("#")
	if _, ok := tt.Access("Completion suggestions"); !ok {
		t.Fatal("# did not reopen completion popup after composition ended")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.Access("Completion suggestions"); ok {
		t.Fatal("Escape did not dismiss completion popup")
	}
	if f.voiceCancels != 0 {
		t.Fatalf("Escape dismissing popup unexpectedly cancelled voice recording: %d", f.voiceCancels)
	}

	// Typing another character updates the query and reopens popup.
	tt.Type("codex")
	if _, ok := tt.Access("gpt-5.4"); !ok {
		t.Fatal("typing after Escape dismissal did not reopen completion popup")
	}

	// ArrowLeft / ArrowRight are never intercepted by the completion popup.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Type(":med")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#gpt-5.4(medium) " {
		t.Fatalf("inline colon variant hint after ArrowLeft/Right gave %q, want %q", f.state.Text, "#gpt-5.4(medium) ")
	}
}

func TestCustomVariantCycleKey(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.variantCycleKey = composer.VariantCycleKey{Key: ui.KeySpace, Mods: ui.Ctrl}
	})
	click(t, tt, "Message composer")
	tt.Type("#codex")
	tt.Key(ui.Ctrl, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#gpt-5.4(xhigh) " {
		t.Fatalf("custom VariantCycleKey gave %q, want %q", f.state.Text, "#gpt-5.4(xhigh) ")
	}
}

func TestBrokenReferenceDroppedAndChipRemoveAndDynamicQuery(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#codex")
	tt.Key(0, ui.KeyEnter)
	if len(f.state.References()) != 1 {
		t.Fatalf("expected 1 tracked ref, got %+v", f.state.References())
	}

	// Deleting into the inserted token invalidates and drops the stale reference.
	tt.Key(0, ui.KeyBackspace) // deletes trailing space
	tt.Key(0, ui.KeyBackspace) // deletes ')'
	if len(f.state.References()) != 0 {
		t.Fatalf("broken token still retained stale reference: %+v", f.state.References())
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 0 {
		t.Fatalf("SubmitEvent leaked stale reference after token edit: %+v", f.submits)
	}

	// Re-insert and remove via micro-chip remove button.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("@tool")
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "Remove ui/composer/toolbar.go")
	if strings.Contains(f.state.Text, "toolbar.go") || len(f.state.References()) != 0 {
		t.Fatalf("chip remove left token or ref: text=%q refs=%+v", f.state.Text, f.state.References())
	}

	// Dynamic Query + Loading + custom EmptyText.
	queryCalls := 0
	f2, tt2 := setupCompletion(t, func(f *completionFixture) {
		f.items = nil
		f.loading = true
		f.emptyText = "No dynamic results"
		f.queryFn = func(kind composer.TriggerKind, query string) []composer.CompletionItem {
			queryCalls++
			if kind == composer.TriggerMention && query == "go" {
				return []composer.CompletionItem{{
					ID:         "dyn-go",
					Trigger:    composer.TriggerMention,
					Category:   "file",
					Label:      "go.mod",
					ShortToken: "go.mod",
				}}
			}
			return nil
		}
	})
	click(t, tt2, "Message composer")
	tt2.Type("@")
	if queryCalls == 0 {
		t.Fatal("dynamic Query callback was not invoked")
	}
	if _, ok := tt2.Access("Loading suggestions\u2026"); !ok {
		t.Fatal("Loading state did not render loading text")
	}
	f2.loading = false
	tt2.Frame()
	if _, ok := tt2.Access("No dynamic results"); !ok {
		t.Fatal("custom EmptyText did not render")
	}
	tt2.Type("go")
	if _, ok := tt2.Access("go.mod"); !ok {
		t.Fatal("dynamic Query result 'go.mod' did not render")
	}
	tt2.Key(0, ui.KeyEnter)
	if f2.state.Text != "@go.mod " {
		t.Fatalf("dynamic query accept text = %q, want %q", f2.state.Text, "@go.mod ")
	}
}
