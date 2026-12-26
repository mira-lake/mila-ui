package composer_test

import (
	"testing"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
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
	tt := testkit.NewDeferred(t, func() {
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
