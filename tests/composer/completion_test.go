package composer_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type completionFixture struct {
	update                 func()
	state                  *composer.State
	shortcut               composer.SubmitShortcut
	loading                bool
	emptyText              string
	items                  []composer.CompletionItem
	categories             []composer.CompletionCategory
	queryFn                func(composer.TriggerKind, string) []composer.CompletionItem
	variantCycleKey        composer.VariantCycleKey
	disableFolderDrillDown bool
	disableShortRefs       bool
	showDockRefs           bool
	maxVisible             int
	width                  int
	height                 int
	voiceEnabled           bool
	voicePhase             recorder.Phase
	dark                   bool

	submits      []composer.SubmitEvent
	selectedRefs []composer.Reference
	planChanges  []bool
	commands     []struct {
		item composer.CompletionItem
		args string
	}
	voiceCancels int
}

func defaultCompletionItems() []composer.CompletionItem {
	return []composer.CompletionItem{
		{
			ID:             "model-row-54",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "row-5.4",
			ShortToken:     "row-5.4",
			Subtitle:       "group-pro",
			Badge:          "84%",
			Keywords:       []string{"group", "team01"},
			Variants:       []string{"medium", "high", "xhigh"},
			DefaultVariant: "high",
			RecentRank:     30,
			Meta: map[string]string{
				"provider": "group",
				"account":  "group-pro",
				"model":    "row-5.4",
				"quota":    "84%",
			},
		},
		{
			ID:             "model-second-full",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "second-full-4.6",
			ShortToken:     "second-full-4.6",
			Subtitle:       "second-max",
			Badge:          "62%",
			Keywords:       []string{"providerb", "second"},
			Variants:       []string{"medium", "high"},
			DefaultVariant: "high",
			Pinned:         true,
			RecentRank:     20,
			Meta: map[string]string{
				"provider": "providerb",
				"account":  "second-max",
				"model":    "second-full-4.6",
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

func setupCompletion(t *testing.T, configure func(*completionFixture)) (*completionFixture, *testkit.Harness) {
	t.Helper()
	f := &completionFixture{
		state:      composer.NewState(),
		shortcut:   composer.SubmitModEnter,
		items:      defaultCompletionItems(),
		categories: defaultCompletionCategories(),
		width:      720,
		height:     620,
	}
	if configure != nil {
		configure(f)
	}
	tt := newTester(t, func() {
		c := ui.Current()
		rev := ui.NewSignal(0)
		f.update = func() { rev.Set(rev.Peek() + 1) }
		ui.Watch(rev.Get, func(_, _ int) { c.SetTheme(theme.Theme(f.dark)) })
		// Place composer near the bottom so upward popovers have ample headroom.
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			ui.DynamicOn(func() *composer.State { rev.Get(); return f.state }, func(st *composer.State) {
				composer.Composer(st, composer.Options{
					SubmitShortcut: f.shortcut,
					OnPlanModeChange: func(active bool) {
						f.planChanges = append(f.planChanges, active)
					},
					Voice: composer.VoiceOptions{
						Enabled: f.voiceEnabled,
						Phase:   func() recorder.Phase { rev.Get(); return f.voicePhase },
						OnCancel: func() {
							f.voiceCancels++
							f.voicePhase = recorder.Idle
							f.update()
						},
					},
					Completion: composer.CompletionOptions{
						Items:                  func() []composer.CompletionItem { rev.Get(); return f.items },
						Query:                  f.queryFn,
						Categories:             func() []composer.CompletionCategory { rev.Get(); return f.categories },
						Loading:                func() bool { rev.Get(); return f.loading },
						EmptyText:              func() string { rev.Get(); return f.emptyText },
						MaxVisible:             f.maxVisible,
						VariantCycleKey:        f.variantCycleKey,
						DisableFolderDrillDown: f.disableFolderDrillDown,
						DisableShortRefs:       func() bool { rev.Get(); return f.disableShortRefs },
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
					Dock: composer.DockOptions{
						ShowReferences: prop.Flag(f.showDockRefs),
					},
					OnSubmit: func(ev composer.SubmitEvent) {
						f.submits = append(f.submits, ev)
					},
				})
			})
		})
	}, float32(f.width), float32(f.height))
	tt.SetLocale("en")
	tt.Frame()
	return f, tt
}

func TestMentionTriggerFilterAcceptAndSubmitReferences(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("inspect @tool")

	if _, ok := tt.AccessNamed("All"); ok {
		t.Fatal("legacy file-only completion should not show category tabs")
	}
	if _, ok := tt.AccessNamed("toolbar.go"); !ok {
		t.Fatal("@tool did not open completion popup with toolbar.go")
	}
	if _, ok := tt.AccessNamed("composer.go"); ok {
		t.Fatal("@tool should filter out non-matching composer.go")
	}

	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "inspect @toolbar.go " {
		t.Fatalf("state.Text = %q, want %q", f.state.Text, "inspect @toolbar.go ")
	}
	if len(f.selectedRefs) != 1 || f.selectedRefs[0].ID != "file-toolbar" || f.selectedRefs[0].FullToken != "@ui/composer/toolbar.go" {
		t.Fatalf("OnSelect refs = %+v", f.selectedRefs)
	}
	refs := f.state.References()
	if len(refs) != 1 || refs[0].Trigger != composer.TriggerMention || refs[0].Token != "@toolbar.go" || refs[0].FullToken != "@ui/composer/toolbar.go" {
		t.Fatalf("State.References() = %+v", refs)
	}

	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 1 || f.submits[0].References[0].ID != "file-toolbar" || f.submits[0].References[0].FullToken != "@ui/composer/toolbar.go" {
		t.Fatalf("SubmitEvent.References = %+v", f.submits)
	}
}

func TestMentionCategoryTabsGroupingAndAtomicFolderDeletion(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = []composer.CompletionItem{
			{ID: "file", Trigger: composer.TriggerMention, Category: "file", Label: "src.go", ShortToken: "ui/pkg_src/src.go", RecentRank: 100},
			{ID: "folder", Trigger: composer.TriggerMention, Category: "folder", Label: "pkg_src/", ShortToken: "ui/pkg_src/"},
		}
	})
	click(t, tt, "Message composer")
	tt.Type("@")
	file, fileOK := tt.AccessNamed("src.go")
	folder, folderOK := tt.AccessNamed("pkg_src/")
	if !fileOK || !folderOK || folder.Bounds.Y >= file.Bounds.Y {
		t.Fatalf("All should group folders before files: file=%+v, folder=%+v", file, folder)
	}
	if _, ok := tt.AccessNamed("Models"); ok {
		t.Fatal("entity tabs leaked into mention completion")
	}

	tt.Type("src")
	file, fileOK = tt.AccessNamed("src.go")
	folder, folderOK = tt.AccessNamed("pkg_src/")
	if !fileOK || !folderOK || file.Bounds.Y >= folder.Bounds.Y {
		t.Fatalf("search should rank the prefix-matched file ahead of the folder: file=%+v, folder=%+v", file, folder)
	}

	click(t, tt, "Files")
	if _, ok := tt.AccessNamed("pkg_src/"); ok {
		t.Fatal("Files tab still shows the folder")
	}
	click(t, tt, "Folders")
	if _, ok := tt.AccessNamed("src.go"); ok {
		t.Fatal("Folders tab still shows the file")
	}
	tt.Key(0, ui.KeyEnter)
	if refs := f.state.References(); f.state.Text != "@pkg_src/ " || len(refs) != 1 || refs[0].FullToken != "@ui/pkg_src/" {
		t.Fatalf("accepted folder: %q, refs = %+v", f.state.Text, refs)
	}
	tt.Key(0, ui.KeyBackspace)
	if f.state.Text != "@pkg_src/ " || len(f.state.References()) != 1 {
		t.Fatalf("first Backspace changed folder: %q, refs = %+v", f.state.Text, f.state.References())
	}
	tt.Key(0, ui.KeyBackspace)
	if f.state.Text != "" || len(f.state.References()) != 0 {
		t.Fatalf("second Backspace left folder: %q, refs = %+v", f.state.Text, f.state.References())
	}
}

func TestMentionExplicitCategoriesAndPrefixTabSwitch(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = append(f.items, composer.CompletionItem{
			ID: "directory", Trigger: composer.TriggerMention, Category: "folder", Label: "ui/composer/", ShortToken: "ui/composer/",
		})
		f.categories = append(f.categories,
			composer.CompletionCategory{Trigger: composer.TriggerMention, ID: "folder", Label: "Directories"},
			composer.CompletionCategory{Trigger: composer.TriggerMention, ID: "file", Label: "Source files"},
		)
	})
	click(t, tt, "Message composer")
	tt.Type("@d:comp")
	if _, ok := tt.AccessNamed("composer.go"); ok {
		t.Fatal("folder prefix still shows file rows")
	}
	click(t, tt, "Source files")
	if f.state.Text != "@comp" {
		t.Fatalf("switching tabs should remove the prefix: %q", f.state.Text)
	}
	if _, ok := tt.AccessNamed("ui/composer/"); ok {
		t.Fatal("Source files tab still shows the folder")
	}
	tt.Key(0, ui.KeyEnter)
	if refs := f.state.References(); len(refs) != 1 || refs[0].Category != "file" {
		t.Fatalf("expected file reference after switching tabs: %+v", refs)
	}
}

func folderCompletionItems() []composer.CompletionItem {
	return []composer.CompletionItem{
		{ID: "ux", Trigger: composer.TriggerMention, Category: "file", Label: "composer-ux.md", ShortToken: "docs/research/composer-ux.md", RecentRank: 100},
		{ID: "docs", Trigger: composer.TriggerMention, Category: "folder", Label: "docs/", ShortToken: "docs"},
		{ID: "readme", Trigger: composer.TriggerMention, Category: "file", Label: "README.md", ShortToken: "docs/README.md"},
		{ID: "research", Trigger: composer.TriggerMention, Category: "folder", Label: "docs/research/", ShortToken: "@docs/research/"},
		{ID: "relative", Trigger: composer.TriggerMention, Category: "file", Label: "../mila-ui/docs/research/findings.md"},
		{ID: "home", Trigger: composer.TriggerMention, Category: "folder", Label: "~/notes/"},
		{ID: "home-index", Trigger: composer.TriggerMention, Category: "file", Label: "index.md", ShortToken: "~/notes/index.md"},
	}
}

func setupFolderCompletion(t *testing.T) (*completionFixture, *testkit.Harness) {
	t.Helper()
	f, tt := setupCompletion(t, func(f *completionFixture) { f.items = folderCompletionItems() })
	click(t, tt, "Message composer")
	return f, tt
}

func assertFolderBrowsing(t *testing.T, f *completionFixture, tt *testkit.Harness, wantText string) {
	t.Helper()
	tt.Frame()
	if f.state.Text != wantText || len(f.state.References()) != 0 || len(f.selectedRefs) != 0 {
		t.Fatalf("browsing state = %q, refs = %+v, selected = %+v", f.state.Text, f.state.References(), f.selectedRefs)
	}
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok || !tt.Focused("Message composer") {
		t.Fatal("browsing should keep the popup open and editor focused")
	}
}

func TestMentionFolderDrillDownAndSelect(t *testing.T) {
	f, tt := setupFolderCompletion(t)
	tt.Type("@")
	if _, ok := tt.AccessNamed("Tab open · Enter select"); !ok {
		t.Fatal("missing keyboard hint on the active folder")
	}
	tt.Type("d:docs")
	tt.Key(0, ui.KeyTab)
	assertFolderBrowsing(t, f, tt, "@docs/")

	folder, folderOK := tt.AccessNamed("docs/research/")
	file, fileOK := tt.AccessNamed("README.md")
	if !folderOK || !fileOK || folder.Bounds.Y >= file.Bounds.Y {
		t.Fatalf("expected direct folder before direct file: folder=%+v, file=%+v", folder, file)
	}
	for _, label := range []string{"docs/", "composer-ux.md", "~/notes/"} {
		if _, ok := tt.AccessNamed(label); ok {
			t.Errorf("unexpected %q while browsing docs/", label)
		}
	}

	tt.Key(0, ui.KeyTab)
	assertFolderBrowsing(t, f, tt, "@docs/research/")
	if _, ok := tt.AccessNamed("composer-ux.md"); !ok {
		t.Fatal("nested directory should show its direct file")
	}
	tt.Key(0, ui.KeyBackspace)
	assertFolderBrowsing(t, f, tt, "@docs/")
	if _, ok := tt.AccessNamed("docs/research/"); !ok {
		t.Fatal("stepping up should show the exited directory")
	}
	// Enter selects the highlighted exited directory after backing out.
	tt.Key(0, ui.KeyEnter)
	refs := f.state.References()
	if f.state.Text != "@research/ " || len(refs) != 1 || refs[0].ID != "research" ||
		refs[0].Category != "folder" || refs[0].Token != "@research/" || refs[0].FullToken != "@docs/research/" ||
		len(f.selectedRefs) != 1 || f.selectedRefs[0].ID != "research" {
		t.Fatalf("nested folder commit = %q, refs = %+v, selected = %+v", f.state.Text, refs, f.selectedRefs)
	}
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("committing a folder should close the popup")
	}
}

func TestMentionFolderMouseDrillAndFileTabCommit(t *testing.T) {
	f, tt := setupFolderCompletion(t)
	tt.Type("@docs/Res")
	click(t, tt, "Folders")
	click(t, tt, "Open folder")
	assertFolderBrowsing(t, f, tt, "@docs/research/")

	tt.Key(0, ui.KeyTab)
	refs := f.state.References()
	if f.state.Text != "@composer-ux.md " || len(refs) != 1 || refs[0].ID != "ux" || refs[0].FullToken != "@docs/research/composer-ux.md" || len(f.selectedRefs) != 1 {
		t.Fatalf("file Tab commit = %q, refs = %+v, selected = %+v", f.state.Text, refs, f.selectedRefs)
	}
}

func TestMentionFolderBackspaceAndRowClick(t *testing.T) {
	f, tt := setupFolderCompletion(t)
	tt.Type("@docs")
	tt.Key(0, ui.KeyTab)
	assertFolderBrowsing(t, f, tt, "@docs/")
	tt.Key(0, ui.KeyBackspace)
	assertFolderBrowsing(t, f, tt, "@")
	click(t, tt, "docs/")
	if refs := f.state.References(); f.state.Text != "@docs/ " || len(refs) != 1 || refs[0].ID != "docs" {
		t.Fatalf("clicking the folder name selected %q, refs = %+v", f.state.Text, refs)
	}
}

func TestMentionFolderDrillPreservesAdjacentReferences(t *testing.T) {
	f, tt := setupFolderCompletion(t)
	const before = "看 @same "
	const original = before + "@doczzz @same "
	firstStart := utf8.RuneCountInString("看 ")
	secondStart := utf8.RuneCountInString(before + "@doczzz ")
	f.state.ReplaceDraftWithReferences(original, []composer.Reference{
		{ID: "first", Trigger: composer.TriggerMention, Token: "@same", RuneStart: firstStart, RuneEnd: firstStart + 5},
		{ID: "second", Trigger: composer.TriggerMention, Token: "@same", RuneStart: secondStart, RuneEnd: secondStart + 5},
	})
	tt.Frame()
	for range len("zzz @same ") {
		tt.Key(0, ui.KeyLeft)
	}
	tt.Key(0, ui.KeyTab)
	wantStart := utf8.RuneCountInString(before + "@docs/ ")
	refs := f.state.References()
	if f.state.Text != before+"@docs/ @same " || len(f.selectedRefs) != 0 || len(refs) != 2 ||
		refs[0].ID != "first" || refs[0].RuneStart != firstStart ||
		refs[1].ID != "second" || refs[1].RuneStart != wantStart {
		t.Fatalf("mid-token drill = %q, refs = %+v, selected = %+v", f.state.Text, refs, f.selectedRefs)
	}
	tt.Key(0, ui.KeyEnter)
	refs = f.state.References()
	if f.state.Text != before+"@research/ @same " || len(refs) != 3 ||
		refs[1].ID != "research" || refs[1].Token != "@research/" || refs[1].FullToken != "@docs/research/" {
		t.Fatalf("Enter on child folder = %q, refs = %+v", f.state.Text, refs)
	}
}

func TestMentionFolderDrillDisabled(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = []composer.CompletionItem{
			{ID: "dir", Trigger: composer.TriggerMention, Category: "DiR", Label: "Directory", ShortToken: " @docs "},
		}
		f.disableFolderDrillDown = true
		f.variantCycleKey = composer.VariantCycleKey{Key: ui.KeyTab, Mods: ui.Shift}
	})
	click(t, tt, "Message composer")
	tt.Type("@")
	for _, label := range []string{"Open folder", "Tab open · Enter select"} {
		if _, ok := tt.AccessNamed(label); ok {
			t.Errorf("disabled folder browsing still shows %q", label)
		}
	}
	tt.Key(0, ui.KeyTab)
	if refs := f.state.References(); f.state.Text != "@docs/ " || len(refs) != 1 || refs[0].ID != "dir" {
		t.Fatalf("disabled folder Tab commit = %q, refs = %+v", f.state.Text, refs)
	}
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("disabled folder Tab should close the popup")
	}
}

func TestMentionDirectoryQueries(t *testing.T) {
	for _, test := range []struct {
		query, shown, hidden string
	}{
		{"@DOCS/", "README.md", "composer-ux.md"},
		{"@../mila-ui/docs/", "../mila-ui/docs/research/findings.md", "README.md"},
		{"@~/notes/", "index.md", "~/notes/"},
		{"@f:docs/", "README.md", "docs/research/"},
	} {
		t.Run(test.query, func(t *testing.T) {
			_, tt := setupFolderCompletion(t)
			tt.Type(test.query)
			if _, ok := tt.AccessNamed(test.shown); !ok {
				t.Errorf("missing %q", test.shown)
			}
			if _, ok := tt.AccessNamed(test.hidden); ok {
				t.Errorf("unexpected %q", test.hidden)
			}
		})
	}
}

func TestMentionFolderDrillWithDynamicQuery(t *testing.T) {
	var lastQuery string
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.queryFn = func(kind composer.TriggerKind, query string) []composer.CompletionItem {
			if kind != composer.TriggerMention {
				return nil
			}
			lastQuery = query
			if query == "" {
				return []composer.CompletionItem{
					{ID: "notes", Trigger: kind, Label: "~/notes/"},
				}
			}
			return []composer.CompletionItem{
				{ID: "index", Trigger: kind, Label: "Index", ShortToken: "~/notes/index.md"},
				{ID: "archive", Trigger: kind, Label: "Archive", ShortToken: "~/notes/archive/"},
			}
		}
	})
	click(t, tt, "Message composer")
	tt.Type("@")
	tt.Key(0, ui.KeyTab)
	assertFolderBrowsing(t, f, tt, "@~/notes/")
	if lastQuery != "~/notes/" {
		t.Fatalf("Query received %q instead of the drilled path", lastQuery)
	}
	tt.Key(0, ui.KeyTab)
	if refs := f.state.References(); f.state.Text != "@index.md " || len(refs) != 1 || refs[0].ID != "index" || refs[0].FullToken != "@~/notes/index.md" {
		t.Fatalf("provider-order file Tab commit = %q, refs = %+v", f.state.Text, refs)
	}
}

func TestEntityMarkdownGuardsTabVariantCycleAndStructuredSubmit(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.shortcut = composer.SubmitEnter
	})
	click(t, tt, "Message composer")

	// Markdown headings and mid-word '#' must not open the popup.
	tt.Type("# Heading")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("Markdown '# Heading' unexpectedly opened completion popup")
	}
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("## Subheading")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("Markdown '## Subheading' unexpectedly opened completion popup")
	}
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("url#anchor")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("mid-word 'url#anchor' unexpectedly opened completion popup")
	}

	// '#group' opens flattened model row; Tab cycles default high -> xhigh; Enter inserts without submitting.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("delegate to #group")
	if _, ok := tt.AccessNamed("row-5.4"); !ok {
		t.Fatal("#group did not show flattened row-5.4 row")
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
	wantText := "delegate to #row-5.4(xhigh) "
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
	if ref.ID != "model-row-54" || ref.Variant != "xhigh" || ref.Meta["account"] != "group-pro" || ref.Meta["provider"] != "group" {
		t.Fatalf("unexpected structured model reference: %+v", ref)
	}
}

func TestVariantCapsuleDirectClickAndLastUsedMemory(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#group")

	// Active row exposes inline variant capsules; clicking "medium" inserts immediately.
	click(t, tt, "medium")
	if f.state.Text != "#row-5.4(medium) " {
		t.Fatalf("capsule click inserted %q, want %q", f.state.Text, "#row-5.4(medium) ")
	}
	if refs := f.state.References(); len(refs) != 1 || refs[0].Variant != "medium" {
		t.Fatalf("capsule click refs = %+v", refs)
	}

	// Next time '#group' is opened, "medium" is remembered as last-used variant.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#row-5.4(medium) " {
		t.Fatalf("remembered variant inserted %q, want %q", f.state.Text, "#row-5.4(medium) ")
	}
}

func TestEntityCategoryTabsAndShorthandPrefix(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#")

	// Category filter tabs appear in '#' header.
	if _, ok := tt.AccessNamed("Models"); !ok {
		t.Fatal("missing Models category tab")
	}
	if _, ok := tt.AccessNamed("Sessions"); !ok {
		t.Fatal("missing Sessions category tab")
	}

	// Clicking Sessions hides model rows and shows session rows.
	click(t, tt, "Sessions")
	if _, ok := tt.AccessNamed("row-5.4"); ok {
		t.Fatal("Models row should be filtered out under Sessions tab")
	}
	if _, ok := tt.AccessNamed("修复路由器重试逻辑"); !ok {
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
	if _, ok := tt.AccessNamed("row-5.4"); ok {
		t.Fatal("#s:router should exclude model candidates")
	}
	if _, ok := tt.AccessNamed("修复路由器重试逻辑"); !ok {
		t.Fatal("#s:router did not match session candidate")
	}
}

func TestSkillAndSlashCommandsTransformExecuteAndArgHint(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")

	// '$' skill trigger.
	tt.Type("apply $go")
	if _, ok := tt.AccessNamed("go-engineering"); !ok {
		t.Fatal("$go did not open skill completion")
	}
	tt.Key(0, ui.KeyTab)
	if f.state.Text != "apply $go-engineering " {
		t.Fatalf("skill insert text = %q", f.state.Text)
	}

	// '/mention' transforms into '@' and immediately opens the file completion popup.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("/men")
	if _, ok := tt.AccessNamed("/mention"); !ok {
		t.Fatal("/men did not list /mention command")
	}
	tt.Key(0, ui.KeyTab)
	if f.state.Text != "@" {
		t.Fatalf("/mention text = %q, want %q", f.state.Text, "@")
	}
	if _, ok := tt.AccessNamed("toolbar.go"); !ok {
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
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("popup should close after space following /compact")
	}
	if _, ok := tt.AccessNamed("[focus]"); !ok {
		t.Fatal("missing inline ArgHint '[focus]' for leading '/compact '")
	}
}

func TestCompletionEscapeIMEGuardAndArrowPrecedence(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.voiceEnabled = true
		f.voicePhase = recorder.Recording
		f.state.SelectDraftSlot(1)
		f.state.ReplaceDraft("slot two draft")
		f.state.SelectDraftSlot(0)
	})
	click(t, tt, "Message composer")
	tt.Type("#")

	// ArrowDown navigates completion rows rather than mutating the draft.
	tt.Key(0, ui.KeyDown)
	if f.state.Text != "#" {
		t.Fatalf("ArrowDown with open popup altered draft: %q", f.state.Text)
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
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("# did not reopen completion popup after composition ended")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("Escape did not dismiss completion popup")
	}
	if f.voiceCancels != 0 {
		t.Fatalf("Escape dismissing popup unexpectedly cancelled voice recording: %d", f.voiceCancels)
	}

	// Typing another character updates the query and reopens popup.
	tt.Type("group")
	if _, ok := tt.AccessNamed("row-5.4"); !ok {
		t.Fatal("typing after Escape dismissal did not reopen completion popup")
	}

	// ArrowLeft / ArrowRight are never intercepted by the completion popup.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Type(":med")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#row-5.4(medium) " {
		t.Fatalf("inline colon variant hint after ArrowLeft/Right gave %q, want %q", f.state.Text, "#row-5.4(medium) ")
	}
}

func TestCustomVariantCycleKey(t *testing.T) {
	for _, key := range []ui.Key{ui.KeySpace, ui.KeyTab} {
		f, tt := setupCompletion(t, func(f *completionFixture) {
			f.variantCycleKey = composer.VariantCycleKey{Key: key, Mods: ui.Ctrl}
		})
		click(t, tt, "Message composer")
		tt.Type("#group")
		tt.Key(ui.Ctrl, key)
		tt.Key(0, ui.KeyEnter)
		if f.state.Text != "#row-5.4(xhigh) " {
			t.Fatalf("custom VariantCycleKey %v gave %q, want xhigh", key, f.state.Text)
		}
	}
}

func TestBrokenReferenceDroppedAndChipRemoveAndDynamicQuery(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.showDockRefs = true
	})
	click(t, tt, "Message composer")
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	if len(f.state.References()) != 1 {
		t.Fatalf("expected 1 tracked ref, got %+v", f.state.References())
	}

	// Editing inside the inserted token invalidates and drops the stale reference.
	tt.Key(0, ui.KeyLeft) // before trailing space
	tt.Key(0, ui.KeyLeft) // before ')'
	tt.Key(0, ui.KeyBackspace)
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
	click(t, tt, "Remove toolbar.go")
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
	if _, ok := tt2.AccessNamed("Loading suggestions\u2026"); !ok {
		t.Fatal("Loading state did not render loading text")
	}
	f2.loading = false
	f2.update()
	tt2.Frame()
	if _, ok := tt2.AccessNamed("No dynamic results"); !ok {
		t.Fatal("custom EmptyText did not render")
	}
	tt2.Type("go")
	if _, ok := tt2.AccessNamed("go.mod"); !ok {
		t.Fatal("dynamic Query result 'go.mod' did not render")
	}
	tt2.Key(0, ui.KeyEnter)
	if f2.state.Text != "@go.mod " {
		t.Fatalf("dynamic query accept text = %q, want %q", f2.state.Text, "@go.mod ")
	}
}

func TestDuplicateShortTokenReconciliationAndChipRemoval(t *testing.T) {
	items := []composer.CompletionItem{
		{
			ID:         "acct-a",
			Trigger:    composer.TriggerEntity,
			Category:   "model",
			Label:      "same (Account A)",
			ShortToken: "same",
			Keywords:   []string{"alpha"},
			Meta:       map[string]string{"account": "A"},
		},
		{
			ID:         "acct-b",
			Trigger:    composer.TriggerEntity,
			Category:   "model",
			Label:      "same (Account B)",
			ShortToken: "same",
			Keywords:   []string{"beta"},
			Meta:       map[string]string{"account": "B"},
		},
	}

	// Case 1: Delete first "#same" via editor typing; Account B must survive (#1).
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = items
	})
	click(t, tt, "Message composer")
	tt.Type("#alpha")
	tt.Key(0, ui.KeyEnter)
	tt.Type("#beta")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#same #same " {
		t.Fatalf("inserted duplicate tokens = %q, want %q", f.state.Text, "#same #same ")
	}
	if refs := f.state.References(); len(refs) != 2 || refs[0].ID != "acct-a" || refs[1].ID != "acct-b" {
		t.Fatalf("initial duplicate refs = %+v", refs)
	}
	// Move caret to start and atomically delete first "#same " (select + delete).
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDelete)
	if f.state.Text != "#same #same " || len(f.state.References()) != 2 {
		t.Fatalf("first Delete should highlight without deleting: text=%q refs=%+v", f.state.Text, f.state.References())
	}
	tt.Key(0, ui.KeyDelete)
	if f.state.Text != "#same " {
		t.Fatalf("after deleting first token: text=%q", f.state.Text)
	}
	if refs := f.state.References(); len(refs) != 1 || refs[0].ID != "acct-b" || refs[0].Meta["account"] != "B" {
		t.Fatalf("deleting first duplicate token misbound ref: %+v", refs)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 1 || f.submits[0].References[0].ID != "acct-b" {
		t.Fatalf("submit after deleting first duplicate = %+v", f.submits)
	}

	// Case 2: Atomically delete second "#same" via two Backspaces; Account A must survive (#1).
	f2, tt2 := setupCompletion(t, func(f *completionFixture) {
		f.items = items
	})
	click(t, tt2, "Message composer")
	tt2.Type("#alpha")
	tt2.Key(0, ui.KeyEnter)
	tt2.Type("#beta")
	tt2.Key(0, ui.KeyEnter)
	tt2.Key(0, ui.KeyBackspace)
	if f2.state.Text != "#same #same " || len(f2.state.References()) != 2 {
		t.Fatalf("first Backspace should highlight second token without deleting: text=%q refs=%+v", f2.state.Text, f2.state.References())
	}
	tt2.Key(0, ui.KeyBackspace)
	if f2.state.Text != "#same " {
		t.Fatalf("after deleting second token: text=%q", f2.state.Text)
	}
	if refs := f2.state.References(); len(refs) != 1 || refs[0].ID != "acct-a" || refs[0].Meta["account"] != "A" {
		t.Fatalf("deleting second duplicate token misbound ref: %+v", refs)
	}

	// Case 3: Chip-removing first "#same" removes Account A and preserves Account B (#1).
	f3, tt3 := setupCompletion(t, func(f *completionFixture) {
		f.items = items
		f.showDockRefs = true
	})
	click(t, tt3, "Message composer")
	tt3.Type("#alpha")
	tt3.Key(0, ui.KeyEnter)
	tt3.Type("#beta")
	tt3.Key(0, ui.KeyEnter)
	click(t, tt3, "Remove same")
	if refs := f3.state.References(); len(refs) != 1 || refs[0].ID != "acct-b" || refs[0].Meta["account"] != "B" {
		t.Fatalf("chip-removing first duplicate token misbound ref: %+v", refs)
	}
}

func TestStaleCompletionSessionDoesNotCorruptMultiByteTextOrExecuteStaleCommand(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("/pl")
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("expected completion popup open for /pl")
	}

	// Mutate draft to a 4-byte emoji without rebuilding first, then immediately
	// dispatch Enter against the previous frame's session (#2).
	f.state.ReplaceDraft("😀")
	tt.Key(0, ui.KeyEnter)
	if len(f.commands) != 0 {
		t.Fatalf("stale /plan command unexpectedly executed: %+v", f.commands)
	}
	if !utf8.ValidString(f.state.Text) {
		t.Fatalf("draft text became invalid UTF-8: %q", f.state.Text)
	}
}

func TestDraftSlotSwitchIsolatesStructuredReferences(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.state.SelectDraftSlot(1)
		f.state.ReplaceDraft("#row-5.4(xhigh) plain text in slot two")
		f.state.SelectDraftSlot(0)
	})
	click(t, tt, "Message composer")
	tt.Type("#group:xhigh")
	tt.Key(0, ui.KeyEnter)
	tt.Type("current slot one")

	if refs := f.state.References(); len(refs) != 1 || refs[0].ID != "model-row-54" || refs[0].Variant != "xhigh" {
		t.Fatalf("slot 0 ref setup failed: %+v", refs)
	}

	// Switch to slot 1 which happens to contain identical "#row-5.4(xhigh)" plain text:
	// it must NOT inherit slot 0's structured metadata.
	tt.Key(ui.Alt, ui.KeyDown)
	if f.state.Text != "#row-5.4(xhigh) plain text in slot two" {
		t.Fatalf("slot 1 text = %q", f.state.Text)
	}
	if refs := f.state.References(); len(refs) != 0 {
		t.Fatalf("plain slot 1 inherited slot 0 references: %+v", refs)
	}

	// Alt+Up returns to slot 0 and restores its structured references intact.
	tt.Key(ui.Alt, ui.KeyUp)
	if !strings.HasPrefix(f.state.Text, "#row-5.4(xhigh) ") {
		t.Fatalf("slot 0 text not restored: %q", f.state.Text)
	}
	refs := f.state.References()
	if len(refs) != 1 || refs[0].ID != "model-row-54" || refs[0].Variant != "xhigh" || refs[0].Meta["account"] != "group-pro" {
		t.Fatalf("slot 0 references not restored on Alt+Up: %+v", refs)
	}

	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 1 || f.submits[0].References[0].ID != "model-row-54" {
		t.Fatalf("submit after slot round-trip lost ref: %+v", f.submits)
	}
}

func TestUnsupportedExplicitVariantRejectsStaticAndDynamic(t *testing.T) {
	// Static catalog: #second:xhigh must show empty state and NOT insert second(high) (#4).
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("#second:xhigh")
	if _, ok := tt.AccessNamed("No matching items"); !ok {
		t.Fatal("expected empty state for unsupported explicit variant #second:xhigh")
	}
	tt.Key(0, ui.KeyEnter)
	if strings.Contains(f.state.Text, "#second-full-4.6") {
		t.Fatalf("unsupported variant unexpectedly inserted fallback: %q", f.state.Text)
	}

	// Dynamic Query returning second regardless of variant: composer must still reject #second:xhigh (#4).
	f2, tt2 := setupCompletion(t, func(f *completionFixture) {
		f.items = nil
		f.queryFn = func(kind composer.TriggerKind, query string) []composer.CompletionItem {
			if kind == composer.TriggerEntity {
				return []composer.CompletionItem{{
					ID:             "dyn-second",
					Trigger:        composer.TriggerEntity,
					Category:       "model",
					Label:          "second-full-4.6",
					ShortToken:     "second-full-4.6",
					Variants:       []string{"medium", "high"},
					DefaultVariant: "high",
				}}
			}
			return nil
		}
	})
	click(t, tt2, "Message composer")
	tt2.Type("#second:xhigh")
	if _, ok := tt2.AccessNamed("No matching items"); !ok {
		t.Fatal("dynamic Query did not reject unsupported explicit variant #second:xhigh")
	}
	tt2.Key(0, ui.KeyEnter)
	if strings.Contains(f2.state.Text, "#second-full-4.6") {
		t.Fatalf("dynamic Query unexpectedly inserted unsupported variant: %q", f2.state.Text)
	}
}

func TestEntitySpaceQueryAndProseRejection(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")

	// Multi-word entity query "#row group" matches row-5.4 and inserts cleanly (#5).
	tt.Type("#row group")
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("expected completion popup open for #row group")
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#row-5.4(high) " {
		t.Fatalf("multi-word entity completion text = %q, want %q", f.state.Text, "#row-5.4(high) ")
	}

	// Typing normal prose after an accepted entity token must NOT reopen popup (#5).
	tt.Type("review this file")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("typing prose after accepted entity token unexpectedly reopened completion popup")
	}

	// Markdown headings must NOT open popup (#5).
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("# Heading")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("Markdown '# Heading' unexpectedly opened completion popup")
	}

	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("## Heading")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("Markdown '## Heading' unexpectedly opened completion popup")
	}
}

func TestMidTokenCompletionOverwritesTrailingSuffix(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("@toolzz")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@toolbar.go " {
		t.Fatalf("mid-token completion left suffix behind: got %q, want %q", f.state.Text, "@toolbar.go ")
	}
	if refs := f.state.References(); len(refs) != 1 || refs[0].FullToken != "@ui/composer/toolbar.go" {
		t.Fatalf("mid-token completion lost full token: refs=%+v", refs)
	}
}

func TestCompletionKeyboardNavigationScrollsActiveRowIntoView(t *testing.T) {
	items := make([]composer.CompletionItem, 0, 14)
	for i := 0; i < 14; i++ {
		name := fmt.Sprintf("file-%02d.go", i)
		items = append(items, composer.CompletionItem{
			ID:         fmt.Sprintf("f-%02d", i),
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      name,
			ShortToken: name,
		})
	}
	_, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = items
		f.maxVisible = 4
	})
	click(t, tt, "Message composer")
	tt.Type("@")
	popupBounds, ok := tt.Find("Completion suggestions")
	if !ok {
		t.Fatal("expected completion popup open")
	}

	// Navigate past the initial 4 visible rows to item 11 (#7).
	for i := 0; i < 11; i++ {
		tt.Key(0, ui.KeyDown)
	}
	tt.Frame()

	rowBounds, ok := tt.Find("file-11.go")
	if !ok {
		t.Fatal("could not find active row file-11.go")
	}
	if rowBounds.Y < popupBounds.Y-1 || rowBounds.Y+rowBounds.H > popupBounds.Y+popupBounds.H+1 {
		t.Fatalf("active row file-11.go bounds %+v fell outside popup viewport %+v", rowBounds, popupBounds)
	}
}

func TestCompletionPopupDismissesOnFocusLossAndWindowInactive(t *testing.T) {
	_, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")
	tt.Type("@")
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("expected completion popup open")
	}

	// Losing window/editor focus dismisses popup (#8).
	tt.SetFocused(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("completion popup remained open after SetFocused(false)")
	}

	// Restoring focus reopens popup; deactivating window dismisses popup (#8).
	tt.SetFocused(true)
	tt.Frame()
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("expected completion popup open after restoring focus")
	}
	tt.SetWindowActive(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("completion popup remained open after SetWindowActive(false)")
	}
}

func TestNarrowViewportStacksManyVariantCapsulesCleanly(t *testing.T) {
	longLabel := "enterprise-reasoning-row-5.4-preview"
	_, tt := setupCompletion(t, func(f *completionFixture) {
		f.width = 360
		f.height = 560
		f.items = []composer.CompletionItem{{
			ID:             "model-5var",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          longLabel,
			ShortToken:     "row-5.4-preview",
			Subtitle:       "group-enterprise-pool",
			Variants:       []string{"minimal", "low", "medium", "high", "xhigh"},
			DefaultVariant: "high",
		}}
	})
	click(t, tt, "Message composer")
	tt.Type("#")

	mainBounds, ok := tt.Find(longLabel)
	if !ok {
		t.Fatal("could not find active model row button")
	}
	if mainBounds.W <= 50 {
		t.Fatalf("narrow viewport squeezed main label button to width %.1f", mainBounds.W)
	}
	capBounds, ok := tt.Find("xhigh")
	if !ok {
		t.Fatal("could not find stacked variant capsule xhigh")
	}
	if capBounds.Y < mainBounds.Y+mainBounds.H-1 {
		t.Fatalf("expected stacked variant capsule (%+v) below main row (%+v)", capBounds, mainBounds)
	}
}

func TestNarrowCompletionRowsKeepTheirHeightOnSelection(t *testing.T) {
	for _, width := range []int{360, 430} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			items := []composer.CompletionItem{
				{ID: "a", Label: "Alpha model", ShortToken: "alpha", Variants: []string{
					"minimal effort", "low effort", "medium effort", "high effort", "maximum effort",
				}},
				{ID: "b", Label: "Beta model", ShortToken: "beta", Variants: []string{"quick", "deep"}},
				{ID: "c", Label: "Gamma model", ShortToken: "gamma"},
			}
			for i := range items {
				items[i].Trigger = composer.TriggerEntity
				items[i].Category = "model"
			}
			_, tt := setupCompletion(t, func(f *completionFixture) {
				f.width = width
				f.items = items
			})
			click(t, tt, "Message composer")
			tt.Type("#")
			variants := items[0].Variants
			firstVariant, firstOK := tt.AccessByRole(ui.RoleButton, variants[0])
			lastVariant, lastOK := tt.AccessByRole(ui.RoleButton, variants[len(variants)-1])
			if !firstOK || !lastOK || lastVariant.Bounds.Y <= firstVariant.Bounds.Y {
				t.Fatalf("first candidate's variants did not wrap: first=%+v last=%+v", firstVariant.Bounds, lastVariant.Bounds)
			}
			rows := func(active int) [3]ui.Rect {
				t.Helper()
				var bounds [3]ui.Rect
				for i, item := range items {
					node, ok := tt.AccessByRole(ui.RoleButton, item.Label)
					if !ok || node.Selected != (i == active) {
						t.Fatalf("candidate %q at selection %d: %+v", item.Label, active, node)
					}
					bounds[i] = node.Bounds
				}
				return bounds
			}
			before := rows(0)
			// The vertical stride between candidate buttons includes the wrapping
			// metadata underneath each one.
			assertRows := func(active int) {
				t.Helper()
				after := rows(active)
				for i := range before {
					if before[i].Y != after[i].Y || before[i].H != after[i].H {
						t.Errorf("row %q moved at selection %d: %v -> %v", items[i].Label, active, before[i], after[i])
					}
				}
			}
			tt.Key(0, ui.KeyDown)
			assertRows(1)
			tt.Key(0, ui.KeyDown)
			assertRows(2)
			tt.Key(0, ui.KeyUp)
			assertRows(1)
		})
	}
}

func TestCompletionPreservesHostIDsAndMetadata(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		for _, input := range []string{"pointer", "keyboard"} {
			t.Run(source+"/"+input, func(t *testing.T) {
				var items []composer.CompletionItem
				for i, id := range []string{"x", "x", "x#1", "", "anon#0", ""} {
					label := fmt.Sprintf("Entry %d", i)
					items = append(items, composer.CompletionItem{
						ID: id, Label: label, ShortToken: fmt.Sprintf("entry%d", i),
						Meta: map[string]string{"source": label},
					})
				}
				f, tt := setupCompletion(t, func(f *completionFixture) {
					f.items, f.categories = items, nil
					if source == "query" {
						f.items = nil
						f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return items }
					}
				})
				for i, item := range items {
					f.state.ReplaceDraft("")
					tt.Frame()
					click(t, tt, "Message composer")
					tt.Type("#")
					if input == "pointer" {
						click(t, tt, item.Label)
					} else {
						for range i {
							tt.Key(0, ui.KeyDown)
						}
						tt.Key(0, ui.KeyEnter)
					}
					if f.state.Text != "#"+item.ShortToken+" " || !tt.Focused("Message composer") {
						t.Fatalf("select %q: draft %q, editor focused %v", item.Label, f.state.Text, tt.Focused("Message composer"))
					}
					refs := f.state.References()
					if len(refs) != 1 || len(f.selectedRefs) != i+1 {
						t.Fatalf("select %q: refs %+v, callbacks %+v", item.Label, refs, f.selectedRefs)
					}
					for _, ref := range []composer.Reference{refs[0], f.selectedRefs[i]} {
						if ref.ID != item.ID || ref.Label != item.Label || ref.Meta["source"] != item.Label {
							t.Fatalf("select %q: received %+v", item.Label, ref)
						}
					}
				}
			})
		}
	}
}

func TestCompletionHighlightFollowsSourceThroughFiltering(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		t.Run(source, func(t *testing.T) {
			f, tt := setupCompletion(t, func(f *completionFixture) {
				f.items = []composer.CompletionItem{
					{ID: "x", Label: "Alpha"},
					{ID: "x", Label: "Beta", Keywords: []string{"keep"}},
					{ID: "x", Label: "Gamma", Keywords: []string{"keep"}},
				}
				if source == "query" {
					f.queryFn = func(_ composer.TriggerKind, query string) []composer.CompletionItem {
						if query == "keep" {
							return f.items[1:]
						}
						return f.items
					}
				}
			})
			click(t, tt, "Message composer")
			tt.Type("#")
			tt.Key(0, ui.KeyDown)
			before, ok := tt.AccessByRole(ui.RoleButton, "Beta")
			if !ok || !before.Selected {
				t.Fatalf("Beta row found %t: %+v", ok, before)
			}
			tt.Type("keep")
			tt.Frame()
			after, ok := tt.AccessByRole(ui.RoleButton, "Beta")
			if !ok || !after.Selected {
				t.Fatalf("filter moved Beta's highlight: before %+v, after %+v", before, after)
			}
			tt.Key(0, ui.KeyEnter)
			if len(f.selectedRefs) != 1 || f.selectedRefs[0].Label != "Beta" {
				t.Fatalf("selected refs after filtering = %+v", f.selectedRefs)
			}
		})
	}
}

func TestCompletionVariantBelongsToItsSourceOccurrence(t *testing.T) {
	for _, source := range []string{"items", "query"} {
		t.Run(source, func(t *testing.T) {
			f, tt := setupCompletion(t, func(f *completionFixture) {
				f.items = []composer.CompletionItem{
					{ID: "x", Label: "First", Variants: []string{"base", "pro"}},
					{ID: "x", Label: "Second", Variants: []string{"base", "pro"}},
				}
				if source == "query" {
					f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return f.items }
				}
			})
			click(t, tt, "Message composer")
			tt.Type("#")
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Type("#")
			tt.Key(0, ui.KeyEnter)
			if len(f.selectedRefs) != 2 || f.selectedRefs[0].Variant != "pro" || f.selectedRefs[1].Variant != "base" {
				t.Fatalf("variant selection crossed occurrences: %+v", f.selectedRefs)
			}
			tt.Type("#")
			tt.Key(0, ui.KeyTab)
			f.items[0].Variants = []string{"current"}
			f.update()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(f.selectedRefs) != 3 || f.selectedRefs[2].Variant != "current" {
				t.Fatalf("cycled variant survived catalog replacement: %+v", f.selectedRefs)
			}
		})
	}
}

func TestCompletionRemembersAnonymousVariantAcrossProviderSubsets(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		items := []composer.CompletionItem{
			{Label: "First", Variants: []string{"base", "pro"}},
			{Label: "Second", Variants: []string{"base", "pro"}},
		}
		f.queryFn = func(_ composer.TriggerKind, query string) []composer.CompletionItem {
			if query == "second" {
				return items[1:]
			}
			return items
		}
	})
	click(t, tt, "Message composer")
	tt.Type("#")
	tt.Key(0, ui.KeyDown)
	tt.Type("second")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Type("#")
	tt.Key(0, ui.KeyEnter)
	tt.Type("#second")
	tt.Key(0, ui.KeyEnter)
	if len(f.selectedRefs) != 3 {
		t.Fatalf("selected refs = %+v", f.selectedRefs)
	}
	for i, want := range []string{"pro", "base", "pro"} {
		if got := f.selectedRefs[i]; got.ID != "" || got.Variant != want {
			t.Fatalf("selection %d: %+v, want anonymous variant %q", i, got, want)
		}
	}
}

func TestQueryRefreshDropsCycledVariantOfMissingRow(t *testing.T) {
	items := []composer.CompletionItem{
		{ID: "x", Label: "Alpha", Variants: []string{"base", "pro"}},
		{ID: "x", Label: "Beta", Variants: []string{"base", "pro"}},
	}
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.queryFn = func(composer.TriggerKind, string) []composer.CompletionItem { return items }
	})
	click(t, tt, "Message composer")
	tt.Type("#")
	tt.Key(0, ui.KeyTab)
	items = nil
	f.update()
	tt.Frame()
	items = []composer.CompletionItem{{ID: "x", Label: "Gamma", Variants: []string{"base", "pro"}}}
	f.update()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if len(f.selectedRefs) != 1 || f.selectedRefs[0].Label != "Gamma" || f.selectedRefs[0].Variant != "base" {
		t.Fatalf("replacement received %+v", f.selectedRefs)
	}
}

func TestCompletionPressDoesNotFollowReplacementOwner(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = []composer.CompletionItem{{ID: "x", Label: "Entry", ShortToken: "entry"}}
	})
	click(t, tt, "Message composer")
	tt.Type("#")
	row, ok := tt.AccessByRole(ui.RoleButton, "Entry")
	if !ok {
		t.Fatal("missing first owner's completion")
	}
	x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	first := f.state
	f.state = composer.NewState()
	f.update()
	f.state.ReplaceDraft("#")
	f.items[0].Meta = map[string]string{"owner": "replacement"}
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	if len(f.selectedRefs) != 0 || first.Text != "#" || f.state.Text != "#" {
		t.Fatalf("old press crossed owner swap: drafts %q / %q, callbacks %+v", first.Text, f.state.Text, f.selectedRefs)
	}
	click(t, tt, "Entry")
	if len(f.selectedRefs) != 1 || f.selectedRefs[0].Meta["owner"] != "replacement" || len(first.References()) != 0 {
		t.Fatalf("fresh selection after swap: callbacks %+v, original refs %+v", f.selectedRefs, first.References())
	}
}

func TestPopoverActionsCheckComposerOnRelease(t *testing.T) {
	for _, tc := range []struct{ trigger, action string }{
		{"Message composer", "Choice"},
		{"More actions", "Run"},
		{"Select attachments and references for next send", "Toggle all"},
		{"Preview pasted text (2 lines)", "Restore to editor"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			state := composer.NewState()
			state.AddDraftAttachment(composer.QueuedAttachment{ID: "file", Kind: "file", Name: "notes.txt"})
			state.AddPastedSnippet("first line\nsecond line")
			disabled, calls := ui.NewSignal(false), 0
			tt := newComposerTester(t, 760, 620, false, func() {
				parent := ui.Column().Style(s.Width(s.Fill))
				parent.Children(func() {
					composer.Composer(state, composer.Options{
						Toolbar: composer.ToolbarOptions{
							Actions:  actionsVal([]composer.ToolbarAction{{ID: "run", Label: "Run"}}),
							OnAction: func(string) { calls++ },
						},
						Completion: composer.CompletionOptions{
							Items:    itemsVal([]composer.CompletionItem{{ID: "choice", Label: "Choice"}}),
							OnSelect: func(composer.Reference) { calls++ },
						},
					})
				})
				parent.Disabled(disabled)
			})
			click(t, tt, tc.trigger)
			if tc.trigger == "Message composer" {
				tt.Type("#")
			}
			draft := state.Text
			target, ok := tt.Find(tc.action)
			if !ok {
				t.Fatalf("missing action %q", tc.action)
			}
			x, y := target.X+target.W/2, target.Y+target.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			disabled.Set(true)
			tt.Release(ui.Point{X: x, Y: y})
			if calls != 0 || state.Text != draft || len(state.PastedSnippets()) != 1 || !state.IsDraftAttachmentIncluded("file") {
				t.Fatalf("disabled release: callbacks %d, draft %q, snippets %d, included %t", calls, state.Text, len(state.PastedSnippets()), state.IsDraftAttachmentIncluded("file"))
			}
		})
	}
}

func TestDynamicQueryCommandRetainsInlineArgHint(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = nil
		f.queryFn = func(kind composer.TriggerKind, query string) []composer.CompletionItem {
			if kind == composer.TriggerCommand && strings.HasPrefix("compact", strings.ToLower(query)) {
				return []composer.CompletionItem{{
					ID:          "dyn-compact",
					Trigger:     composer.TriggerCommand,
					Category:    "command",
					Label:       "/compact",
					ShortToken:  "compact",
					ArgHint:     "[focus]",
					Description: "Compact active conversation context",
				}}
			}
			return nil
		}
	})
	click(t, tt, "Message composer")
	tt.Type("/comp")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "/compact " {
		t.Fatalf("accepted dynamic command text = %q, want %q", f.state.Text, "/compact ")
	}
	if _, ok := tt.AccessNamed("[focus]"); !ok {
		t.Fatal("dynamic Query-only /compact lost inline ArgHint '[focus]' after acceptance")
	}
}

func TestCustomVariantCycleKeyFallsThroughOnNonVariantRows(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.variantCycleKey = composer.VariantCycleKey{Key: ui.KeyTab, Mods: ui.Shift}
	})
	click(t, tt, "Message composer")

	// On a multi-variant model row, Shift+Tab cycles variant without toggling PlanMode (#14).
	tt.Type("#group")
	tt.Key(ui.Shift, ui.KeyTab)
	if f.state.PlanMode || len(f.planChanges) != 0 {
		t.Fatalf("Shift+Tab on multi-variant row unexpectedly toggled PlanMode: %v %+v", f.state.PlanMode, f.planChanges)
	}
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "#row-5.4(xhigh) " {
		t.Fatalf("Shift+Tab did not cycle variant to xhigh: got %q", f.state.Text)
	}

	// On a non-variant row (@tool), Shift+Tab is not consumed as variant cycling and
	// falls through to toggle PlanMode (#14).
	tt.Type("@tool")
	if _, ok := tt.AccessNamed("Completion suggestions"); !ok {
		t.Fatal("expected @tool completion popup open")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !f.state.PlanMode || len(f.planChanges) != 1 || !f.planChanges[0] {
		t.Fatalf("Shift+Tab on non-variant row did not fall through to PlanMode: active=%v changes=%+v", f.state.PlanMode, f.planChanges)
	}
}

func TestAtomicReferenceTwoStepDeletion(t *testing.T) {
	state := &composer.State{}
	items := defaultCompletionItems()
	var native *ui.TextAreaElement

	tt := newTester(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(true))
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			composer.Composer(state, composer.Options{
				Label: prop.Str("Message composer"),
				Completion: composer.CompletionOptions{
					Items: itemsVal(items),
				},
				OnEditor: func(ed *ui.TextAreaElement) {
					native = ed
				},
			})
		})
	}, 760, 420)
	tt.Frame()

	// 1. Insert "#row-5.4(high) " via completion: first Backspace highlights the
	// entire token (0..14 canonical, plus visual pill padding in editor) without
	// deleting; Escape cancels selection back to end.
	click(t, tt, "Message composer")
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	if state.Text != "#row-5.4(high) " || len(state.References()) != 1 {
		t.Fatalf("unexpected initial insertion: text=%q refs=%+v", state.Text, state.References())
	}

	tt.Key(0, ui.KeyBackspace)
	if state.Text != "#row-5.4(high) " || len(state.References()) != 1 {
		t.Fatalf("first Backspace mutated draft: text=%q refs=%+v", state.Text, state.References())
	}
	selStart, selEnd := state.TextSelection()
	dispSelStart, dispSelEnd := native.TextSelection()
	if selStart != 0 || selEnd != len("#row-5.4(high)") || dispSelStart != 0 || dispSelEnd != len("#row-5.4(high)")+2 {
		t.Fatalf("first Backspace selection = canon(%d,%d) disp(%d,%d)", selStart, selEnd, dispSelStart, dispSelEnd)
	}

	tt.Key(0, ui.KeyEscape)
	if state.Text != "#row-5.4(high) " || len(state.References()) != 1 {
		t.Fatalf("Escape after pre-select mutated draft: text=%q refs=%+v", state.Text, state.References())
	}
	selStart, selEnd = state.TextSelection()
	if selStart != len(state.Text) || selEnd != len(state.Text) {
		t.Fatalf("Escape caret = (%d,%d), want (%d,%d)", selStart, selEnd, len(state.Text), len(state.Text))
	}

	// 2. Two consecutive Backspaces cleanly select then delete "#row-5.4(high) ".
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if state.Text != "" || len(state.References()) != 0 {
		t.Fatalf("second Backspace left residue: text=%q refs=%+v", state.Text, state.References())
	}

	// 3. Typing while the token is highlighted replaces the token cleanly while
	// preserving the trailing space.
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("hello")
	if state.Text != "hello " || len(state.References()) != 0 {
		t.Fatalf("typing over highlighted ref gave text=%q refs=%+v, want %q / 0", state.Text, state.References(), "hello ")
	}

	// 4. Two adjacent refs delete cleanly in 2+2 Backspaces without extra space presses.
	state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	tt.Type("@tool")
	tt.Key(0, ui.KeyEnter)
	if state.Text != "#row-5.4(high) @toolbar.go " || len(state.References()) != 2 {
		t.Fatalf("unexpected adjacent refs: text=%q refs=%+v", state.Text, state.References())
	}
	tt.Key(0, ui.KeyBackspace) // select @toolbar.go
	tt.Key(0, ui.KeyBackspace) // delete @toolbar.go + trailing space
	if state.Text != "#row-5.4(high) " || len(state.References()) != 1 {
		t.Fatalf("after deleting second adjacent ref: text=%q refs=%+v", state.Text, state.References())
	}
	tt.Key(0, ui.KeyBackspace) // select #row-5.4(high)
	tt.Key(0, ui.KeyBackspace) // delete #row-5.4(high) + trailing space
	if state.Text != "" || len(state.References()) != 0 {
		t.Fatalf("after deleting first adjacent ref: text=%q refs=%+v", state.Text, state.References())
	}

	// 5. Extra trailing space: first Backspace deletes only the 2nd space, then
	// next two Backspaces highlight and remove the reference.
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	tt.Type(" ")
	if state.Text != "#row-5.4(high)  " {
		t.Fatalf("expected double trailing space, got %q", state.Text)
	}
	tt.Key(0, ui.KeyBackspace)
	selStart, selEnd = state.TextSelection()
	if state.Text != "#row-5.4(high) " || selStart != selEnd {
		t.Fatalf("Backspace on 2nd space should delete space without selecting ref: text=%q sel=(%d,%d)", state.Text, selStart, selEnd)
	}
	tt.Key(0, ui.KeyBackspace)
	selStart, selEnd = state.TextSelection()
	if selStart != 0 || selEnd != len("#row-5.4(high)") {
		t.Fatalf("next Backspace should highlight ref: sel=(%d,%d)", selStart, selEnd)
	}
	tt.Key(0, ui.KeyBackspace)
	if state.Text != "" || len(state.References()) != 0 {
		t.Fatalf("confirm Backspace should remove ref: text=%q refs=%+v", state.Text, state.References())
	}

	// 6. Forward Delete at reference start highlights first, then deletes cleanly.
	tt.Type("#group")
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDelete)
	selStart, selEnd = state.TextSelection()
	if state.Text != "#row-5.4(high) " || selStart != 0 || selEnd != len("#row-5.4(high)") {
		t.Fatalf("first Delete at ref start = text=%q sel=(%d,%d)", state.Text, selStart, selEnd)
	}
	tt.Key(0, ui.KeyDelete)
	if state.Text != "" || len(state.References()) != 0 {
		t.Fatalf("second Delete should remove ref: text=%q refs=%+v", state.Text, state.References())
	}
}

func TestCompletionChooserLiveFilterAndCtrlTabCategorySwitch(t *testing.T) {
	state := composer.NewState()
	items := []composer.CompletionItem{
		{ID: "m1", Trigger: composer.TriggerEntity, Category: "model", Label: "second-full-4.6", ShortToken: "second-full-4.6", Subtitle: "second-max", Badge: "62%", Variants: []string{"medium", "high"}, DefaultVariant: "high"},
		{ID: "s1", Trigger: composer.TriggerEntity, Category: "session", Label: "Fix retry logic", ShortToken: "sess-retry"},
		{ID: "f1", Trigger: composer.TriggerMention, Category: "file", Label: "router_retry.go", ShortToken: "router_retry.go"},
		{ID: "f2", Trigger: composer.TriggerMention, Category: "file", Label: "README.md", ShortToken: "README.md"},
	}
	cats := []composer.CompletionCategory{
		{ID: "model", Label: "Models", Trigger: composer.TriggerEntity},
		{ID: "session", Label: "Sessions", Trigger: composer.TriggerEntity},
	}

	tt := newTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {

			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{
					Items:      itemsVal(items),
					Categories: catsVal(cats),
				},
				Toolbar: composer.ToolbarOptions{
					Actions: actionsVal([]composer.ToolbarAction{
						{ID: "mentions", Label: "References", Shortcut: "@", Completion: composer.TriggerMention},
					}),
				},
				OnSubmit: func(composer.SubmitEvent) {},
			})
		})
	}, 360, 560)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Narrow 2-variant model row stacks variants below main label so label isn't crushed.
	click(t, tt, "Message composer")
	tt.Type("#")
	mainBounds, ok := tt.Find("second-full-4.6")
	if !ok {
		t.Fatal("missing second-full-4.6 row")
	}
	varBounds, ok := tt.Find("high")
	if !ok {
		t.Fatal("missing stacked variant capsule high")
	}
	if varBounds.Y < mainBounds.Y+mainBounds.H-1 {
		t.Fatalf("expected 2-variant narrow row to stack variant below main row: main=%+v var=%+v", mainBounds, varBounds)
	}

	// 2. Ctrl+Tab cycles categories: All -> Models -> Sessions.
	tt.Key(ui.Ctrl, ui.KeyTab)
	if tt.HasText("Fix retry logic") {
		t.Fatal("Ctrl+Tab to Models should filter out session items")
	}
	tt.Key(ui.Ctrl, ui.KeyTab)
	if !tt.HasText("Fix retry logic") || tt.HasText("second-full-4.6") {
		t.Fatal("second Ctrl+Tab to Sessions should show only session items")
	}
	tt.Key(0, ui.KeyEscape)

	// 3. Opening References from + menu preserves draft and supports live typing to filter.
	state.ReplaceDraft("check this")
	tt.Frame()
	click(t, tt, "More actions")
	click(t, tt, "References")
	if state.Text != "check this" {
		t.Fatalf("opening chooser mutated draft: %q", state.Text)
	}
	tt.Type("router")
	if state.Text != "check this" {
		t.Fatalf("typing into chooser filter mutated draft: %q", state.Text)
	}
	if !tt.HasText("router_retry.go") || tt.HasText("README.md") {
		t.Fatal("chooser live filter did not narrow results to router_retry.go")
	}
	tt.Key(0, ui.KeyEnter)
	if state.Text != "check this @router_retry.go " {
		t.Fatalf("selecting filtered chooser item produced %q", state.Text)
	}
}

func TestExplicitFolderDrillKeepsTypingInFilter(t *testing.T) {
	state := composer.NewState()
	state.ReplaceDraft("draft")
	tt := newTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).Children(func() {
			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{Items: itemsVal(folderCompletionItems())},
				Toolbar: composer.ToolbarOptions{
					Actions: actionsVal([]composer.ToolbarAction{{ID: "mentions", Label: "References", Completion: composer.TriggerMention}}),
				},
			})
		})
	}, 640, 540)
	tt.SetLocale("en")
	tt.Frame()
	click(t, tt, "More actions")
	click(t, tt, "References")
	tt.Type("docs")
	click(t, tt, "Open folder")
	tt.Type("re")
	if state.Text != "draft" || !tt.Focused("Filter…") {
		t.Fatalf("typing after folder drill altered draft: %q, filter focused %v", state.Text, tt.Focused("Filter…"))
	}
}

func TestCompletionVariantStackingUsesMeasuredWidth(t *testing.T) {
	state := composer.NewState()
	// Both items have 4 variants of exactly 4 runes each. Proportional narrow
	// Latin glyphs fit comfortably inline at 460 DIP, while 4-rune CJK variants
	// require nearly 2x the pixel width and must stack below the main label.
	items := []composer.CompletionItem{
		{
			ID:             "narrow-latin",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "latin-model",
			ShortToken:     "latin-model",
			Variants:       []string{"iiii", "llll", "1111", "tttt"},
			DefaultVariant: "iiii",
		},
		{
			ID:             "wide-cjk",
			Trigger:        composer.TriggerEntity,
			Category:       "model",
			Label:          "cjk-model",
			ShortToken:     "cjk-model",
			Variants:       []string{"快速模式", "深度思考", "代码审查", "架构分析"},
			DefaultVariant: "快速模式",
		},
	}

	tt := newTester(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{Items: itemsVal(items)},
			})
		})
	}, 460, 520)
	tt.SetLocale("en")
	tt.Frame()

	click(t, tt, "Message composer")
	tt.Type("#")

	latinLabel, ok := tt.Find("latin-model")
	if !ok {
		t.Fatal("missing latin-model row")
	}
	latinVar, ok := tt.Find("iiii")
	if !ok {
		t.Fatal("missing inline latin variant capsule")
	}
	if latinVar.Y >= latinLabel.Y+latinLabel.H {
		t.Fatalf("expected narrow Latin variants to stay inline beside label: label=%+v var=%+v", latinLabel, latinVar)
	}

	// Move selection to the CJK item so all of its variant capsules become active.
	tt.Key(0, ui.KeyDown)
	cjkLabel, ok := tt.Find("cjk-model")
	if !ok {
		t.Fatal("missing cjk-model row")
	}
	cjkVar, ok := tt.Find("深度思考")
	if !ok {
		t.Fatal("missing stacked CJK variant capsule")
	}
	if cjkVar.Y < cjkLabel.Y+cjkLabel.H-1 {
		t.Fatalf("expected wide 4-rune CJK variants to stack below label using MeasureText: label=%+v var=%+v", cjkLabel, cjkVar)
	}
}

func TestCompletionArgHintDoesNotOverlapVariants(t *testing.T) {
	rectsOverlap := func(a, b ui.Rect) bool {
		return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
	}

	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{"LTR", ui.LeftToRight},
		{"RTL", ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			longHint := "<workspace/path/to/target-module.go:120-185>"
			extraLongHint := "<extremely/long/workspace/path/for/stacked/main-row/truncation/check.go:100-999>"
			items := []composer.CompletionItem{
				{
					ID:             "narrow-with-hint",
					Trigger:        composer.TriggerEntity,
					Category:       "model",
					Label:          "model-with-hint",
					ShortToken:     "model-with-hint",
					ArgHint:        longHint,
					Variants:       []string{"iiii", "llll", "1111", "tttt"},
					DefaultVariant: "iiii",
				},
				{
					ID:             "stacked-overflow-hint",
					Trigger:        composer.TriggerEntity,
					Category:       "model",
					Label:          "stacked-model",
					ShortToken:     "stacked-model",
					ArgHint:        extraLongHint,
					Variants:       []string{"快速模式", "深度思考", "代码审查", "架构分析"},
					DefaultVariant: "快速模式",
				},
			}

			tt := newTester(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Justify(s.End)).Children(func() {
					composer.Composer(state, composer.Options{
						Completion: composer.CompletionOptions{Items: itemsVal(items)},
					})
				})
			}, 460, 520)
			tt.SetDirection(tc.dir)
			tt.SetLocale("en")
			tt.Frame()

			click(t, tt, "Message composer")
			tt.Type("#")

			// 1. Narrow variants + long ArgHint must stack instead of overlapping ArgHint.
			rowBtn, ok := tt.AccessByRole(ui.RoleButton, "model-with-hint")
			if !ok {
				t.Fatal("missing model-with-hint row button")
			}
			hintRect, ok := tt.Find(longHint)
			if !ok {
				t.Fatal("missing long ArgHint text")
			}
			for _, v := range []string{"iiii", "llll", "1111", "tttt"} {
				varRect, ok := tt.Find(v)
				if !ok {
					t.Fatalf("missing variant capsule %q", v)
				}
				if rectsOverlap(hintRect, varRect) {
					t.Fatalf("%s: ArgHint %+v overlaps variant %q %+v", tc.name, hintRect, v, varRect)
				}
				if varRect.Y < rowBtn.Bounds.Y+rowBtn.Bounds.H-1 {
					t.Fatalf("%s: expected variant %q to stack below main row when long ArgHint consumes inline budget: main=%+v var=%+v", tc.name, v, rowBtn.Bounds, varRect)
				}
			}
			if hintRect.X < rowBtn.Bounds.X-1 || hintRect.X+hintRect.W > rowBtn.Bounds.X+rowBtn.Bounds.W+1 {
				t.Fatalf("%s: ArgHint %+v overflows main button %+v", tc.name, hintRect, rowBtn.Bounds)
			}

			// 2. Extra-long ArgHint in the stacked path must shrink/ellipsize within main button bounds.
			tt.Key(0, ui.KeyDown)
			stackedBtn, ok := tt.AccessByRole(ui.RoleButton, "stacked-model")
			if !ok {
				t.Fatal("missing stacked-model row button")
			}
			stackedHint, ok := tt.Find(extraLongHint)
			if !ok {
				t.Fatal("missing extra-long stacked ArgHint")
			}
			if stackedHint.X < stackedBtn.Bounds.X-1 || stackedHint.X+stackedHint.W > stackedBtn.Bounds.X+stackedBtn.Bounds.W+1 {
				t.Fatalf("%s: stacked ArgHint %+v overflows main button %+v", tc.name, stackedHint, stackedBtn.Bounds)
			}
		})
	}
}
