package composer_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/x/composer"
)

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

	tt.Type("group")
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("typing after Escape reopened completion popup")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("#group")
	if _, ok := tt.AccessNamed("row-5.4"); !ok {
		t.Fatal("fresh trigger did not reopen completion popup")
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

func TestCompletionDismissedTriggerPosition(t *testing.T) {
	f, tt := setupCompletion(t, func(f *completionFixture) { f.shortcut = composer.SubmitEnter })
	click(t, tt, "Message composer")
	tt.Type("标签 #")
	tt.Key(0, ui.KeyEscape)
	tt.Type("groupx")
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyEnd)
	if _, ok := tt.AccessNamed("Completion suggestions"); ok {
		t.Fatal("caret movement reopened dismissed trigger")
	}
	tt.Key(0, ui.KeyEnter)
	if len(f.submits) != 1 || len(f.selectedRefs) != 0 {
		t.Fatal("Enter did not submit plain text")
	}
	f.state.ClearDraft()
	tt.Frame()
	tt.Type("#")
	tt.Key(0, ui.KeyEscape)
	if !f.state.SelectDraftSlot(1) {
		t.Fatal("cannot switch drafts")
	}
	tt.Frame()
	tt.Type("#group")
	if _, ok := tt.AccessNamed("row-5.4"); !ok {
		t.Fatal("dismissal leaked to next draft")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Type("test #group")
	if _, ok := tt.AccessNamed("row-5.4"); !ok {
		t.Fatal("new trigger was suppressed")
	}
}

func TestEscapedTriggerEdits(t *testing.T) {
	for _, edit := range []string{"replace", "paste", "prefix", "composition", "backspace", "history", "host"} {
		t.Run(edit, func(t *testing.T) {
			f, h := setupCompletion(t, nil)
			click(t, h, "Message composer")
			h.Type("#foo")
			h.Key(0, ui.KeyEscape)
			check := func(want bool) {
				t.Helper()
				if _, open := h.AccessNamed("Completion suggestions"); open != want {
					t.Fatalf("popup open=%t for %q", open, f.state.Text)
				}
			}
			check(false)
			switch edit {
			case "replace":
				h.Key(ui.Cmd, ui.KeyA)
				h.Type("#")
				check(true)
			case "paste":
				h.Key(ui.Cmd, ui.KeyA)
				h.SetClipboard("#group")
				h.Key(ui.Cmd, ui.KeyV)
				check(true)
			case "prefix":
				h.Key(0, ui.KeyHome)
				h.Type("早上好 ")
				h.Key(0, ui.KeyEnd)
				h.Type("x")
				check(false)
			case "composition":
				h.Compose("houxuan", 7)
				h.Type("候选")
				if f.state.Text != "#foo候选" {
					t.Fatalf("commit = %q", f.state.Text)
				}
				check(false)
			case "backspace":
				for range 3 {
					h.Key(0, ui.KeyBackspace)
					check(false)
				}
				if f.state.Text != "#" {
					t.Fatalf("after backspace = %q", f.state.Text)
				}
			case "history":
				h.Key(ui.Cmd, ui.KeyA)
				h.Type("#group")
				h.Command("undo")
				if f.state.Text != "#foo" {
					t.Fatalf("undo = %q", f.state.Text)
				}
				h.Key(0, ui.KeyEnd)
				check(true)
				h.Command("redo")
				if f.state.Text != "#group" {
					t.Fatalf("redo = %q", f.state.Text)
				}
				h.Key(0, ui.KeyEnd)
				check(true)
			case "host":
				f.state.Text = "#group"
				f.state.Refresh()
				h.Frame()
				h.Key(0, ui.KeyEnd)
				check(true)
			}
		})
	}
}
