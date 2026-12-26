package composer_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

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
			tt := testkit.NewToolbar(t, 760, 620, false, func() {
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

	tt := testkit.NewDeferred(t, func() {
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

	tt := testkit.NewDeferred(t, func() {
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
	tt := testkit.NewDeferred(t, func() {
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

	tt := testkit.NewDeferred(t, func() {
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

			tt := testkit.NewDeferred(t, func() {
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
