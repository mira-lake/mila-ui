package composer_test

import (
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestShortInlineReferencesDisambiguationShrinkAndLiveToggle(t *testing.T) {
	items := []composer.CompletionItem{
		{ID: "alpha-cfg", Trigger: composer.TriggerMention, Category: "file", Label: "config.go", ShortToken: "pkg/alpha/config.go", Keywords: []string{"alpha"}},
		{ID: "beta-cfg", Trigger: composer.TriggerMention, Category: "file", Label: "config.go", ShortToken: "pkg/beta/config.go", Keywords: []string{"beta"}},
		{ID: "two-seg-a", Trigger: composer.TriggerMention, Category: "file", Label: "retry.go", ShortToken: "alpha/retry.go", Keywords: []string{"ra"}},
		{ID: "two-seg-b", Trigger: composer.TriggerMention, Category: "file", Label: "retry.go", ShortToken: "beta/retry.go", Keywords: []string{"rb"}},
		{ID: "skill-path", Trigger: composer.TriggerSkill, Category: "skill", Label: "go-engineering", ShortToken: "skills/go-engineering", Keywords: []string{"go"}},
		{ID: "folder-res", Trigger: composer.TriggerMention, Category: "folder", Label: "research/", ShortToken: "docs/research/", Keywords: []string{"research"}},
	}

	f, tt := setupCompletion(t, func(f *completionFixture) {
		f.items = items
	})
	click(t, tt, "Message composer")

	// Single file + path-prefixed skill + folder insert as shortest leaf tokens.
	tt.Type("@alpha")
	tt.Key(0, ui.KeyEnter)
	tt.Type("$go")
	tt.Key(0, ui.KeyEnter)
	tt.Type("@research")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@config.go $go-engineering @research/ " {
		t.Fatalf("default short refs text = %q", f.state.Text)
	}
	refs := f.state.References()
	if len(refs) != 3 ||
		refs[0].Token != "@config.go" || refs[0].FullToken != "@pkg/alpha/config.go" ||
		refs[1].Token != "$go-engineering" || refs[1].FullToken != "$skills/go-engineering" ||
		refs[2].Token != "@research/" || refs[2].FullToken != "@docs/research/" {
		t.Fatalf("short refs lost full tokens: %+v", refs)
	}

	// Duplicate reference to the exact same canonical path does not trigger collision expansion.
	tt.Type("@alpha")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@config.go $go-engineering @research/ @config.go " {
		t.Fatalf("same-path duplicate unexpectedly expanded: %q", f.state.Text)
	}

	// Adding a distinct path with the same basename disambiguates all colliding mentions.
	tt.Type("@beta")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@alpha/config.go $go-engineering @research/ @alpha/config.go @beta/config.go " {
		t.Fatalf("colliding mentions did not disambiguate: %q", f.state.Text)
	}

	// Atomic 2-step Backspace deletes @beta/config.go and shrinks both survivors back to @config.go.
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if f.state.Text != "@config.go $go-engineering @research/ @config.go " {
		t.Fatalf("deleting colliding mention did not shrink survivors: %q", f.state.Text)
	}

	// Live toggle DisableShortRefs expands all tracked refs immediately, then re-shortens cleanly.
	f.disableShortRefs = true
	f.update()
	tt.Frame()
	if f.state.Text != "@pkg/alpha/config.go $skills/go-engineering @docs/research/ @pkg/alpha/config.go " {
		t.Fatalf("disabling short refs did not expand draft: %q", f.state.Text)
	}
	f.disableShortRefs = false
	f.update()
	tt.Frame()
	if f.state.Text != "@config.go $go-engineering @research/ @config.go " {
		t.Fatalf("re-enabling short refs did not collapse draft: %q", f.state.Text)
	}

	// Submitting preserves full tokens and metadata losslessly.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.submits[0].References) != 4 || f.submits[0].References[0].FullToken != "@pkg/alpha/config.go" {
		t.Fatalf("submit did not preserve full tokens: %+v", f.submits)
	}

	// Two-segment path collision (alpha/retry.go vs beta/retry.go) shrinks back when one is deleted.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("@ra")
	tt.Key(0, ui.KeyEnter)
	tt.Type("@rb")
	tt.Key(0, ui.KeyEnter)
	if f.state.Text != "@alpha/retry.go @beta/retry.go " {
		t.Fatalf("two-segment collision text = %q", f.state.Text)
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if f.state.Text != "@retry.go " {
		t.Fatalf("two-segment survivor did not shrink back to basename: %q", f.state.Text)
	}
}

func TestDockHidesCompletionReferencesByDefaultAndSupportsInlineCollapse(t *testing.T) {
	state := composer.NewState()
	files := dropzone.NewState()
	t.Cleanup(func() {
		state.Close()
		files.Close()
	})

	showRefs := ui.NewSignal(false)
	disableCollapse := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	hiddenRoute := ui.NewSignal(false)
	var collapsedEvents []bool

	items := []composer.CompletionItem{
		{ID: "alpha-cfg", Trigger: composer.TriggerMention, Category: "file", Label: "config.go", ShortToken: "pkg/alpha/config.go", Keywords: []string{"alpha"}},
		{ID: "beta-cfg", Trigger: composer.TriggerMention, Category: "file", Label: "config.go", ShortToken: "pkg/beta/config.go", Keywords: []string{"beta"}},
	}

	tt := testkit.NewDeferred(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(false))
		ui.Show(hiddenRoute.Get, func() {
			ui.Text("Other screen")
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
				ui.DynamicOn(func() [2]bool { return [2]bool{showRefs.Get(), disableCollapse.Get()} }, func(cfg [2]bool) {
					composer.Composer(state, composer.Options{
						Toolbar: composer.ToolbarOptions{
							Actions: actionsVal([]composer.ToolbarAction{
								{ID: "attach", Label: "Attach files"},
							}),
						},
						Attachments: composer.AttachmentOptions{
							Enabled: prop.True,
							Files:   files,
						},
						Completion: composer.CompletionOptions{
							Items: itemsVal(items),
						},
						Dock: composer.DockOptions{
							ShowReferences:  prop.Flag(cfg[0]),
							DisableCollapse: cfg[1],
							OnCollapsedChange: func(collapsed bool) {
								collapsedEvents = append(collapsedEvents, collapsed)
							},
						},
					}).Disabled(disabled)
				})
			})
		})
	}, 760, 480)
	tt.SetLocale("en")
	tt.Frame()

	// Insert two inline mentions; by default the bottom dock hides completion ref chips and the collapse toggle.
	click(t, tt, "Message composer")
	tt.Type("@alpha")
	tt.Key(0, ui.KeyEnter)
	tt.Type("@beta")
	tt.Key(0, ui.KeyEnter)
	if state.Text != "@alpha/config.go @beta/config.go " {
		t.Fatalf("unexpected draft text = %q", state.Text)
	}
	if _, ok := tt.Find("Remove alpha/config.go"); ok {
		t.Fatal("completion ref chip should be hidden from the dock by default")
	}
	if _, ok := tt.Find("Collapse dock"); ok {
		t.Fatal("collapse toggle should stay hidden when dock has zero visible items")
	}

	// Add real attachments: dock appears with leading collapse toggle between '+' and first chip; Send stays pinned.
	sendBefore, ok := tt.Find("Send")
	if !ok {
		t.Fatal("missing Send control")
	}
	files.AddPNGBytes("shot.png", makeTestPNG(t, 24, 16, color.RGBA{B: 220, A: 255}))
	files.AddCandidates([]dropzone.Candidate{{Name: "notes.txt", Size: 64}})
	state.AddPastedSnippet("line 1\nline 2\nline 3")
	tt.Frame()

	plusRect, ok := tt.Find("More actions")
	if !ok {
		t.Fatal("missing '+' menu button")
	}
	collapseRect, ok := tt.Find("Collapse dock")
	if !ok {
		t.Fatal("missing leading Collapse dock button")
	}
	firstChip, ok := tt.Find("Remove shot.png")
	if !ok {
		t.Fatal("missing attachment chip in expanded dock")
	}
	if collapseRect.X <= plusRect.X+plusRect.W-1 || collapseRect.X+collapseRect.W >= firstChip.X+1 {
		t.Fatalf("collapse toggle must sit between '+' and first chip: plus=%+v toggle=%+v chip=%+v", plusRect, collapseRect, firstChip)
	}

	// Collapse inline: switches in-place to compact icon+count button, keeps '+' and Send steady, hides chips.
	click(t, tt, "Collapse dock")
	if !state.DockCollapsed || len(collapsedEvents) != 1 || !collapsedEvents[0] {
		t.Fatalf("collapsing dock did not update state/callback: collapsed=%v events=%+v", state.DockCollapsed, collapsedEvents)
	}
	expandNode, ok := tt.AccessByRole(ui.RoleButton, "Expand dock (3)")
	if !ok {
		t.Fatalf("collapsed dock did not render 'Expand dock (3)'; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("Remove shot.png"); ok {
		t.Fatal("collapsed dock still rendered attachment chip")
	}
	sendCollapsed, _ := tt.Find("Send")
	if sendCollapsed != sendBefore {
		t.Fatalf("collapsing dock shifted Send: before=%+v collapsed=%+v", sendBefore, sendCollapsed)
	}
	if expandNode.Bounds.X <= plusRect.X+plusRect.W-1 {
		t.Fatalf("collapsed toggle moved left of '+': plus=%+v expand=%+v", plusRect, expandNode.Bounds)
	}

	// Enabling ShowReferences increases the collapsed count from 3 to 5.
	showRefs.Set(true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Expand dock (5)"); !ok {
		t.Fatalf("ShowReferences=true did not update collapsed count to 5; texts=%q", tt.Texts())
	}

	// Expand in-place and remove a colliding ref chip from the dock -> surviving ref shrinks back to @config.go.
	click(t, tt, "Expand dock (5)")
	if state.DockCollapsed || len(collapsedEvents) != 2 || collapsedEvents[1] {
		t.Fatalf("expanding dock did not update state/callback: collapsed=%v events=%+v", state.DockCollapsed, collapsedEvents)
	}
	click(t, tt, "Remove beta/config.go")
	if state.Text != "@config.go " {
		t.Fatalf("removing colliding ref chip from dock did not shrink survivor: %q", state.Text)
	}

	// SetDockCollapsed syncs live; DisableCollapse hides toggle and forces chips visible.
	state.SetDockCollapsed(true)
	tt.Frame()
	if !state.DockCollapsed {
		t.Fatal("SetDockCollapsed(true) did not collapse dock live")
	}
	disableCollapse.Set(true)
	tt.Frame()
	if _, ok := tt.Find("Expand dock (4)"); ok {
		t.Fatal("DisableCollapse should hide the collapse toggle")
	}
	if _, ok := tt.Find("Remove shot.png"); !ok {
		t.Fatal("DisableCollapse should show chips even when DockCollapsed is true")
	}

	// Disabled composer must not toggle collapse on click; hidden route must not panic.
	disableCollapse.Set(false)
	state.SetDockCollapsed(false)
	tt.Frame()
	disabled.Set(true)
	tt.Frame()
	if rect, ok := tt.Find("Collapse dock"); ok {
		tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
		tt.Frame()
	}
	if state.DockCollapsed {
		t.Fatal("disabled composer unexpectedly collapsed dock")
	}
	disabled.Set(false)
	hiddenRoute.Set(true)
	tt.Frame()
	if !tt.HasText("Other screen") {
		t.Fatal("hidden route failed to unmount composer cleanly")
	}
}

func TestInlinePillHoverTooltipAppearancesAndScroll(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	tints := []theme.Tint{
		theme.TintAmount(0),
		theme.TintPercent(40),
		theme.TintPercent(100),
	}

	for _, mode := range modes {
		for _, tint := range tints {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			state := composer.NewState()
			items := []composer.CompletionItem{
				{ID: "cmd-review", Trigger: composer.TriggerCommand, Label: "/review", ShortToken: "/review"},
				{ID: "file-toolbar", Trigger: composer.TriggerMention, Category: "file", Label: "toolbar.go", ShortToken: "ui/composer/toolbar.go"},
				{ID: "model-row", Trigger: composer.TriggerEntity, Category: "model", Label: "row-5.4", ShortToken: "row-5.4", DefaultVariant: "high", Subtitle: "group-pro"},
				{ID: "skill-go", Trigger: composer.TriggerSkill, Category: "skill", Label: "go-engineering", ShortToken: "skills/go-engineering"},
			}
			tt := testkit.NewDeferred(t, func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
					composer.Composer(state, composer.Options{
						TagTint:  tint,
						MaxLines: 3,
						Completion: composer.CompletionOptions{
							Items: itemsVal(items),
						},
					})
				})
			}, 720, 480)
			tt.SetLocale("en")
			tt.Frame()

			state.ReplaceDraftWithReferences("/review check @toolbar.go #row-5.4(high) $go-engineering", []composer.Reference{
				{ID: "file-toolbar", Trigger: composer.TriggerMention, Category: "file", Label: "toolbar.go", Token: "@toolbar.go", FullToken: "@ui/composer/toolbar.go", RuneStart: 14, RuneEnd: 25},
				{ID: "model-row", Trigger: composer.TriggerEntity, Category: "model", Label: "row-5.4", Subtitle: "group-pro", Variant: "high", Token: "#row-5.4(high)", RuneStart: 26, RuneEnd: 40},
				{ID: "skill-go", Trigger: composer.TriggerSkill, Category: "skill", Label: "go-engineering", Token: "$go-engineering", FullToken: "$skills/go-engineering", RuneStart: 41, RuneEnd: 56},
			})
			tt.Frame()

			// Verify hover over the shortened @toolbar.go pill surfaces the full-path tooltip,
			// and leaving the editor dismisses it cleanly.
			if tint == theme.TintPercent(40) {
				edRect, ok := tt.Find("Message composer")
				if !ok {
					t.Fatal("missing editor")
				}
				foundTooltip := false
				for x := edRect.X + 60; x < edRect.X+220; x += 8 {
					tt.MoveTo(ui.Point{X: x, Y: edRect.Y + 10})
					tt.Frame()
					if node, ok := tt.AccessByRole(ui.RoleTooltip, "ui/composer/toolbar.go"); ok && !node.Offscreen {
						foundTooltip = true
						break
					}
				}
				if !foundTooltip {
					t.Fatalf("hovering shortened @toolbar.go in mode %v did not show full-path tooltip; texts=%q", mode, tt.Texts())
				}

				// Moving away dismisses the tooltip.
				tt.MoveTo(ui.Point{X: 2, Y: 2})
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleTooltip, "ui/composer/toolbar.go"); ok {
					t.Fatalf("tooltip remained visible after pointer left editor in mode %v", mode)
				}

				// Multi-line scrolling updates EditorScroll and renders without panic.
				longLines := strings.Repeat("line\n", 8) + "@toolbar.go"
				start := len(strings.Repeat("line\n", 8))
				state.ReplaceDraftWithReferences(longLines, []composer.Reference{
					{ID: "file-toolbar", Trigger: composer.TriggerMention, Category: "file", Label: "toolbar.go", Token: "@toolbar.go", FullToken: "@ui/composer/toolbar.go", RuneStart: start, RuneEnd: start + len("@toolbar.go")},
				})
				tt.Frame()
				tt.Scroll(ui.Point{X: edRect.X + edRect.W/2, Y: edRect.Y + edRect.H/2}, 0, 240)
				tt.Frame()
				if state.EditorScroll().Y <= 0 {
					t.Fatalf("expected non-zero EditorScroll().Y after scrolling multi-line draft in mode %v", mode)
				}
			}
			state.Close()
		}
	}
}

func TestInlinePillPaddingNavigationCopyAndForcedGap(t *testing.T) {
	f, tt := setupCompletion(t, nil)
	click(t, tt, "Message composer")

	// Insert three consecutive pills followed by CJK prose.
	tt.Type("#second")
	tt.Key(0, ui.KeyEnter)
	tt.Type("@tool")
	tt.Key(0, ui.KeyEnter)
	tt.Type("$go")
	tt.Key(0, ui.KeyEnter)
	tt.Type("你打")

	wantCanon := "#second-full-4.6(high) @toolbar.go $go-engineering 你打"
	if f.state.Text != wantCanon {
		t.Fatalf("canonical state.Text polluted by pill padding: got %q, want %q", f.state.Text, wantCanon)
	}
	if strings.ContainsRune(f.state.Text, '\u00A0') {
		t.Fatalf("canonical state.Text leaked NBSP: %q", f.state.Text)
	}

	// Select all and Cmd+C: clipboard receives pure canonical text without NBSP.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != wantCanon {
		t.Fatalf("Cmd+C copied %q, want clean canonical %q", got, wantCanon)
	}

	// Arrow navigation steps 1:1 through canonical coordinates across padded pills.
	tt.Key(0, ui.KeyEnd)
	endPos, _ := f.state.TextSelection()
	wantEnd := len([]rune(wantCanon))
	if endPos != wantEnd {
		t.Fatalf("End caret = %d, want %d", endPos, wantEnd)
	}
	// Step left 3 runes ("你", "打", " ") -> lands at canonical end of $go-engineering.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	pos, _ := f.state.TextSelection()
	if pos != wantEnd-3 {
		t.Fatalf("after 3 Left keys caret = %d, want %d", pos, wantEnd-3)
	}
	// One more Left steps inside $go-engineering (between 'n' and 'g'), Backspace deletes 'n' and breaks the skill token cleanly.
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyBackspace)
	if len(f.state.References()) != 2 || !strings.Contains(f.state.Text, "$go-engineerig ") {
		t.Fatalf("editing inside padded pill failed: text=%q refs=%+v", f.state.Text, f.state.References())
	}

	// Submitting emits pure canonical text and remaining structured references.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 1 || strings.ContainsRune(f.submits[0].Text, '\u00A0') || len(f.submits[0].References) != 2 {
		t.Fatalf("submit after padded pill edit = %+v", f.submits)
	}

	// Cmd+X cuts clean canonical text without NBSP and clears tracked references.
	f.state.ClearDraft()
	tt.Frame()
	click(t, tt, "Message composer")
	tt.Type("@tool")
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyX)
	if got := tt.Clipboard(); got != "@toolbar.go " {
		t.Fatalf("Cmd+X copied %q, want %q", got, "@toolbar.go ")
	}
	if f.state.Text != "" || len(f.state.References()) != 0 {
		t.Fatalf("Cmd+X did not clear draft cleanly: text=%q refs=%+v", f.state.Text, f.state.References())
	}
}

func TestInlinePillBatchCopyUndoSlotSyncAndContextMenu(t *testing.T) {
	// 1. Same-batch Cmd+A + Cmd+C, same-batch Left + Type, and two-ended batch edit
	// around a surviving pill never leak synthetic NBSPs.
	bf := newCompletionInputTest(t)
	bf.items = []composer.CompletionItem{
		{ID: "file-a", Trigger: composer.TriggerMention, Category: "file", Label: "alpha.go", ShortToken: "pkg/alpha.go"},
	}
	bf.settings.Set(bf.settings.Peek() + 1)
	bf.Frame()
	click(t, bf.Harness, "Message composer")
	bf.Type("甲 ")
	bf.Type("@alpha")
	bf.Key(0, ui.KeyEnter)
	bf.Type("乙")
	wantBase := "甲 @alpha.go 乙"
	if bf.state.Text != wantBase {
		t.Fatalf("setup text = %q, want %q", bf.state.Text, wantBase)
	}

	// Same-batch Cmd+A followed immediately by Cmd+C (no intervening frame).
	bf.batch(
		func() { bf.Key(ui.Cmd, ui.KeyA) },
		func() { bf.Key(ui.Cmd, ui.KeyC) },
	)
	if got := bf.Clipboard(); got != wantBase {
		t.Fatalf("same-batch Cmd+A+Cmd+C copied %q, want %q", got, wantBase)
	}

	// Same-batch Left + Type inserts before '乙' immediately without lag.
	bf.Key(0, ui.KeyEnd)
	bf.batch(
		func() { bf.Key(0, ui.KeyLeft) },
		func() { bf.Type("中") },
	)
	if bf.state.Text != "甲 @alpha.go 中乙" {
		t.Fatalf("same-batch Left+Type produced %q, want %q", bf.state.Text, "甲 @alpha.go 中乙")
	}

	// Two-ended batch edit (prepend at Home + append at End in one batch) + literal NBSP.
	bf.batch(
		func() { bf.Key(0, ui.KeyHome) },
		func() { bf.Type("前\u00A0") },
		func() { bf.Key(0, ui.KeyEnd) },
		func() { bf.Type("后") },
	)
	wantBatched := "前\u00A0甲 @alpha.go 中乙后"
	if bf.state.Text != wantBatched {
		t.Fatalf("two-ended batch edit produced %q, want %q", bf.state.Text, wantBatched)
	}
	if strings.Count(bf.state.Text, "\u00A0") != 1 {
		t.Fatalf("two-ended batch edit leaked synthetic NBSP: %q", bf.state.Text)
	}

	// 2. Reverse selection (Shift+Left) + Cmd+C copies clean canonical text.
	bf.state.ReplaceDraftWithReferences("@alpha.go 乙", []composer.Reference{
		{ID: "file-a", Trigger: composer.TriggerMention, Category: "file", Label: "alpha.go", Token: "@alpha.go", FullToken: "@pkg/alpha.go", RuneStart: 0, RuneEnd: len("@alpha.go")},
	})
	bf.Frame()
	click(t, bf.Harness, "Message composer")
	bf.Key(0, ui.KeyEnd)
	for range 11 {
		bf.Key(ui.Shift, ui.KeyLeft)
	}
	bf.Key(ui.Cmd, ui.KeyC)
	if strings.ContainsRune(bf.Clipboard(), '\u00A0') || !strings.Contains(bf.Clipboard(), "@alpha.go") {
		t.Fatalf("reverse Shift+Left Cmd+C copied %q", bf.Clipboard())
	}

	// 3. ReplaceDraftWithReferences -> Cmd+A -> Cmd+X -> Cmd+Z restores BOTH text
	// and structured references (even when undo stack started empty).
	f, tt := setupCompletion(t, nil)
	f.state.ReplaceDraftWithReferences("@ui/composer/toolbar.go ", []composer.Reference{
		{ID: "file-toolbar", Trigger: composer.TriggerMention, Category: "file", Label: "toolbar.go", Token: "@ui/composer/toolbar.go", FullToken: "@ui/composer/toolbar.go", RuneStart: 0, RuneEnd: len("@ui/composer/toolbar.go")},
	})
	tt.Frame()
	// Restored ref with FullToken automatically honors active short-ref mode.
	if f.state.Text != "@toolbar.go " {
		t.Fatalf("restored draft with FullToken did not apply short-ref mode: %q", f.state.Text)
	}
	click(t, tt, "Message composer")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyX)
	if tt.Clipboard() != "@toolbar.go " || f.state.Text != "" || len(f.state.References()) != 0 {
		t.Fatalf("Cmd+X on fresh restored draft failed: clip=%q text=%q refs=%+v", tt.Clipboard(), f.state.Text, f.state.References())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if f.state.Text != "@toolbar.go " || len(f.state.References()) != 1 || f.state.References()[0].FullToken != "@ui/composer/toolbar.go" {
		t.Fatalf("Cmd+Z after Cmd+X did not restore text and structured ref: text=%q refs=%+v", f.state.Text, f.state.References())
	}

	// 4. Switching draft slots after toggling DisableShortRefs syncs the returning slot cleanly.
	f.state.SelectDraftSlot(1)
	tt.Frame()
	f.disableShortRefs = true
	f.update()
	tt.Frame()
	f.state.SelectDraftSlot(0)
	tt.Frame()
	if f.state.Text != "@ui/composer/toolbar.go " {
		t.Fatalf("returning to slot 0 after disabling short refs left %q, want full path", f.state.Text)
	}

	// 5. Close() preserves canonical State.Text while releasing internal buffers cleanly.
	f.state.Close()
	if f.state.Text != "@ui/composer/toolbar.go " {
		t.Fatalf("Close() altered canonical State.Text: %q", f.state.Text)
	}
}

func TestAnchorSelectionByKeyboard(t *testing.T) {
	f := newCompletionInputTest(t)
	insertFileAndPaste(t, f)
	f.remount()
	click(t, f.Harness, "Message composer")
	f.Key(ui.Cmd, ui.KeyHome)
	f.Key(ui.Shift, ui.KeyRight)
	f.Frame()
	if a, b := f.state.TextSelection(); a != 0 || b != len("[File]") {
		t.Fatalf("selected %d..%d", a, b)
	}
}

func TestSelectionEdges(t *testing.T) {
	for _, op := range []string{"cross", "reverse", "vertical", "page down", "page up"} {
		t.Run(op, func(t *testing.T) {
			f := newCompletionInputTest(t)
			text := "abcdefgh\nx\nabcdefgh\nabc @x word"
			if strings.HasPrefix(op, "page") {
				text = "12345\n12345\n12345\n12345\n12345\n12345\n12345\n12345\n@x end"
				if op == "page up" {
					text = "@x end\n" + strings.Repeat("12345\n", 8) + "12345"
				}
			}
			i := strings.Index(text, "@x")
			f.state.ReplaceDraftWithReferences(text, []composer.Reference{sessionRef("X", i)})
			f.Frame()
			f.MustFocus("Message composer")
			check := func(lo, hi int) {
				t.Helper()
				if a, b := f.state.TextSelection(); a != lo || b != hi {
					t.Fatalf("selection %d..%d want %d..%d", a, b, lo, hi)
				}
			}
			switch op {
			case "cross":
				f.editor.SetTextSelection(2, 2)
				f.Key(ui.Shift, ui.KeyRight)
				f.Key(ui.Shift, ui.KeyHome)
				f.Key(ui.Shift, ui.KeyRight)
				check(1, 2)
			case "reverse":
				f.editor.SetTextSelection(i+9, i+4)
				f.Frame()
				f.Key(ui.Shift, ui.KeyLeft)
				check(i, i+7)
				f.Key(ui.Shift, ui.KeyRight)
				check(i+2, i+7)
			case "vertical":
				f.editor.SetTextSelection(5, 5)
				f.Key(ui.Shift, ui.KeyDown)
				f.Key(ui.Shift, ui.KeyDown)
				check(5, 16)
			default:
				at, key := 2, ui.KeyPageDown
				if op == "page up" {
					at, key = len(text)-1, ui.KeyPageUp
				}
				f.editor.SetTextSelection(at, at)
				for range 10 {
					f.Key(ui.Shift, key)
					a, b := f.state.TextSelection()
					if a == i+1 || b == i+1 {
						t.Fatalf("split %d..%d", a, b)
					}
				}
			}
		})
	}
}
