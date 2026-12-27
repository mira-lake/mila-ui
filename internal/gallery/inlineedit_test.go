package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

func TestInlineEditFormsOwnersAndStreaming(t *testing.T) {
	s := New()
	defer s.Close()
	for i, id := range inlineEditIDs {
		entry, ok := LookupCatalogID(id)
		if !ok || entry.Index != 442+i || entry.NavigationModule != "AI 行内编辑" || entry.Code == "" {
			t.Fatalf("missing identity: %s", id)
		}
		form := s.InlineEdits.owner(i, false, false, "en")
		preview := s.InlineEdits.owner(i, true, false, "en")
		module := s.InlineEdits.owner(i, false, true, "en")
		if form == preview || form == module || module == preview {
			t.Fatal("inline edit owners shared")
		}
		form.Text.Set("Changed source")
		if preview.Text.Get() == form.Text.Get() || module.Text.Get() == form.Text.Get() {
			t.Fatal("draft escaped original owner")
		}
		tt := newGalleryTester(t, func() {
			renderInlineEdit(module, false)
		}, 820, 760)
		tt.SetLocale("en")
		if i == 2 {
			tt.Advance(4 * time.Second)
			if module.Edit.Phase() != inlineedit.Review || module.Pending.Get() != nil {
				t.Fatal("finite sample stream did not finish")
			}
		}
		shot(t, tt, id)
	}
}

func TestInlineEditStopDiscardsPendingAndResetKeepsOwner(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.InlineEdits.owner(2, false, false, "en")
	tt := newGalleryTester(t, func() {
		renderInlineEdit(d, false)
	}, 820, 760)
	tt.SetLocale("en")
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Stop"); err != nil {
		t.Fatal(err)
	}
	if d.Pending.Get() != nil || d.Edit.Phase() != inlineedit.Prompt {
		t.Fatal("stop did not cancel sample provider")
	}
	tt.Advance(2 * time.Second)
	if d.Edit.Phase() != inlineedit.Prompt {
		t.Fatal("stopped sample published late")
	}
	d.reset()
	tt.Frame()
	tt.Advance(4 * time.Second)
	if d.Edit.Phase() != inlineedit.Review {
		t.Fatal("reset lost the original editor owner")
	}
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	if d.Edit.Phase() != inlineedit.Idle || d.Text.Get() == galleryText("en", "inlineEditDocument") {
		t.Fatal("gallery accept did not apply to its document")
	}
}

func TestInlineEditUsageMatchesPresentationAndReview(t *testing.T) {
	s := New()
	defer s.Close()
	for i := range inlineEditIDs {
		codeID := fmt.Sprintf("AIInlineEdit-%02d", i+1)
		want := compiledExample(codeID)
		detail := s.inlineEditSections(i)
		example := s.InlineEdits.Forms[i]
		if example.prepared || example.Pending.Get() != nil {
			t.Fatal("code export started an editor")
		}
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s: expected static compiled example, dynamic=%v", codeID, detail.BuildCode != nil)
		}
		example.prepare("en")
		if got := s.inlineEditSections(i).resolveCode(); got != want {
			t.Fatalf("form %d changed its compiled snippet on mount", i)
		}
	}
	d := s.InlineEdits.Forms[3]
	if !strings.Contains(s.inlineEditSections(3).resolveCode(), "Resolve(request, comparison)") {
		t.Fatal("review source omitted its prepared result")
	}
	if !strings.Contains(s.inlineEditSections(1).resolveCode(), "Embedded:  true") {
		t.Fatal("embedded source omitted Embedded: true")
	}
	d.Edit.EditInstruction()
	d.Edit.SetInstruction("New current instruction")
	if d.Edit.Phase() != inlineedit.Prompt || d.Edit.Instruction() != "New current instruction" {
		t.Fatal("editor did not follow instruction editing")
	}
	r, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	d.Edit.Fail(r, "A current failure")
	if d.Edit.Phase() != inlineedit.Failed {
		t.Fatal("editor did not transition to Failed")
	}
	if got, want := s.inlineEditSections(3).resolveCode(), compiledExample("AIInlineEdit-04"); got != want {
		t.Fatal("compiled source drifted during live editor state transitions")
	}
	if n := testing.AllocsPerRun(100, func() { _ = compiledExample("AIInlineEdit-04") }); n != 0 {
		t.Fatalf("compiled example lookup allocated %g times", n)
	}
}

func TestInlineEditUsageDoesNotReparseForTyping(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.InlineEdits.owner(1, false, false, "en")
	d.prepare(d.Language)
	source := s.inlineEditSections(1).resolveCode()
	want := compiledExample("AIInlineEdit-02")
	if source != want {
		t.Fatalf("AIInlineEdit-02 code drifted from compiled example")
	}
	for _, instruction := range []string{"Make this concise", "Make this concise.", "中文要求"} {
		d.Edit.SetInstruction(instruction)
		d.Text.Set(instruction)
		if got := s.inlineEditSections(1).resolveCode(); got != want {
			t.Fatal("live typing altered compiled usage")
		}
	}
	if n := testing.AllocsPerRun(100, func() {
		d.Edit.SetInstruction("Another current instruction")
		_ = compiledExample("AIInlineEdit-02")
	}); n != 0 {
		t.Fatalf("instruction edits allocated %g times for usage source", n)
	}
}

func TestInlineEditSampleFramesRespectWordsAndBoundMemory(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(2, false, false, "en")
	d.prepare(d.Language)
	if len(d.Pending.Get().Frames) <= 4 || len(d.Pending.Get().Frames) > 21 {
		t.Fatalf("unexpected sample cadence: %d steps", len(d.Pending.Get().Frames))
	}
	for i, frame := range d.Pending.Get().Frames {
		if i+1 < len(d.Pending.Get().Frames) && !strings.HasSuffix(frame.Replacement(), " ") && !strings.HasSuffix(frame.Replacement(), ",") && !strings.HasSuffix(frame.Replacement(), ".") {
			t.Fatalf("sample split an English word: %q", frame.Replacement())
		}
	}
	d.Edit.Discard()
	d.Text.Set(strings.Repeat("long document ", 1000))
	if err := d.Edit.Select(d.Text.Get(), inlineedit.Selection{End: len(d.Text.Get())}); err != nil {
		t.Fatal(err)
	}
	d.Edit.SetInstruction("Make concise")
	r, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	d.request(r)
	if len(d.Pending.Get().Frames) != 1 || d.Pending.Get().Frames[0].Replacement() != r.Text {
		t.Fatal("large edited sample retained per-word comparisons")
	}
}

func BenchmarkInlineEditUsageWhileTyping(b *testing.B) {
	var family inlineEditFamily
	d := family.owner(1, false, false, "en")
	d.prepare(d.Language)
	instructions := []string{"Make this clear", "Make this clearer"}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		d.Edit.SetInstruction(instructions[i%len(instructions)])
		_ = compiledExample("AIInlineEdit-02")
		i++
	}
}

func TestInlineEditDetailStreamKeepsUsageAndAdoptionInSync(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/inline-edit-stream")
	tt := newGalleryTester(t, s.View, 1440, 1000)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	d := s.InlineEdits.Forms[2]
	usage := s.inlineEditSections(2)
	want := compiledExample("AIInlineEdit-03")
	if d == nil || d.Edit.Phase() != inlineedit.Generating || usage.BuildCode != nil || usage.resolveCode() != want || !strings.Contains(want, "requestRewrite(request)") {
		t.Fatal("stream detail did not mount its live form and static compiled usage")
	}
	// The floating bar dismisses on the press. The same press must still
	// let the host's document setting receive typing.
	sourceLabel := galleryText("zh-Hans", "inlineEditSource")
	sourceInput, ok := tt.AccessByRole(ui.RoleTextField, sourceLabel)
	if !ok {
		t.Fatal("stream detail did not mount the host's source field")
	}
	tt.ClickAt(ui.Point{X: sourceInput.Bounds.X + sourceInput.Bounds.W/2, Y: sourceInput.Bounds.Y + sourceInput.Bounds.H/2})
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Host document edit")
	if d.Edit.Phase() != inlineedit.Idle || d.Pending.Get() != nil || d.Text.Get() != "Host document edit" {
		t.Fatalf("outside press did not cancel and hand focus to the host: phase=%v, text=%q", d.Edit.Phase(), d.Text.Get())
	}
	mustClick(t, tt, galleryText("zh-Hans", "inlineEditReset"))
	before := d.Text.Get()
	pending := d.Pending.Get()
	if pending == nil || d.Edit.Phase() != inlineedit.Generating {
		t.Fatal("reset did not start a new attempt")
	}
	s.RestoreBrowserLocation("#components/inline-edit-selection")
	tt.Frame()
	step := pending.Step
	tt.Advance(time.Second)
	if pending.Step != step || d.Pending.Get() != pending {
		t.Fatal("detached detail ran the retained stream")
	}
	s.RestoreBrowserLocation("#components/inline-edit-stream")
	tt.Frame()
	if s.InlineEdits.Forms[2] != d {
		t.Fatal("remount replaced the stream's original owner")
	}
	tt.Advance(4 * time.Second)
	if d.Edit.Phase() != inlineedit.Review || d.Pending.Get() != nil {
		t.Fatal("detail stream did not resolve")
	}
	if usage.resolveCode() != want {
		t.Fatal("completed detail altered static compiled usage")
	}
	if d.Text.Get() != before {
		t.Fatal("stream applied before host acceptance")
	}
	mustClick(t, tt, "接受")
	_, rest, _ := strings.Cut(before, "\n")
	if d.Text.Get() != galleryText("zh-Hans", "inlineEditResult")+"\n"+rest || d.Edit.Phase() != inlineedit.Idle {
		t.Fatalf("detail acceptance changed the wrong source: %q", d.Text.Get())
	}
}

func TestInlineEditFallbackRewriteAndPlacement(t *testing.T) {
	for _, tc := range []struct {
		lang, text, want string
	}{
		{"zh-Hans", "如有建议，请联系产品团队。", "AI 精简"},
		{"en", "Please send your suggestions to the product team.", "AI shortened"},
	} {
		var family inlineEditFamily
		d := family.owner(0, false, false, tc.lang)
		d.Text.Set(tc.text)
		if err := d.Edit.Select(d.Text.Get(), inlineedit.Selection{Start: 0, End: len([]rune(d.Text.Get()))}); err != nil {
			t.Fatal(err)
		}
		d.Edit.SetInstruction("Shorter")
		r, err := d.Edit.Begin()
		if err != nil {
			t.Fatal(err)
		}
		d.request(r)
		if d.Pending.Get() == nil || len(d.Pending.Get().Frames) == 0 {
			t.Fatalf("%s fallback produced no frames", tc.lang)
		}
		got := d.Pending.Get().Frames[len(d.Pending.Get().Frames)-1].Replacement()
		if !strings.Contains(got, tc.want) || got == tc.text {
			t.Fatalf("%s fallback replacement = %q, want substring %q", tc.lang, got, tc.want)
		}
	}
	var family inlineEditFamily
	d := family.owner(0, false, false, "en")
	d.prepare(d.Language)
	d.PlacementChoice.Set("above")
	if d.placement() != inlineedit.PlacementAbove {
		t.Fatal("above placement did not propagate to options")
	}
	d.PlacementChoice.Set("auto")
	if d.placement() != inlineedit.PlacementAuto {
		t.Fatal("auto placement did not propagate to options")
	}
}

func TestInlineEditDemoUndoAndCompareOriginal(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.InlineEdits.owner(3, false, false, "en")
	original := d.Text.Get()
	tt := newGalleryTester(t, func() {
		renderInlineEdit(d, false)
	}, 820, 760)
	tt.SetLocale("en")
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	if d.Text.Get() == original || len(*d.History.Get()) != 1 {
		t.Fatalf("accept did not record undo history: len=%d", len(*d.History.Get()))
	}
	if err := tt.Click("Compare original"); err != nil {
		t.Fatal(err)
	}
	if !d.ShowDiff.Get() {
		t.Fatal("compare original toggle did not enable diff view")
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if d.Text.Get() != original || len(*d.History.Get()) != 0 || d.ShowDiff.Get() {
		t.Fatalf("undo did not restore original document: history=%d showDiff=%t", len(*d.History.Get()), d.ShowDiff.Get())
	}

	// Manual edit after an accepted rewrite must invalidate stale undo history.
	d.reset()
	tt.Frame()
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	d.Text.Set("Manual user edit")
	tt.Frame()
	if len(*d.History.Get()) != 0 {
		t.Fatalf("manual edit retained stale undo history: %d", len(*d.History.Get()))
	}
}

func TestInlineEditLocaleSwitchPreservesEditAndResetsInCurrentLocale(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "zh-Hans")
	d.prepare(d.Language)
	d.Text.Set("已修改的中文正文")
	d.History.Set(&[]inlineEditStep{{before: d.Original.Get(), after: d.Text.Get()}})
	d.Feedback.Set(inlineEditFeedback{key: "inlineEditAccepted"})

	// Switching to English preserves edited content while updating Language.
	d = family.owner(3, false, false, "en")
	d.prepare("en")
	if d.Language != "en" {
		t.Fatalf("owner language = %q, want en", d.Language)
	}
	if d.Text.Get() != "已修改的中文正文" {
		t.Fatalf("locale switch discarded edited text: %q", d.Text.Get())
	}

	// Explicit reset reloads the English document instead of stale Chinese.
	d.reset()
	if want := galleryText("en", "inlineEditDocument"); d.Text.Get() != want {
		t.Fatalf("reset after locale switch loaded %q, want %q", d.Text.Get(), want)
	}
	if want := galleryText("en", "inlineEditInstruction"); d.Edit.Instruction() != want {
		t.Fatalf("reset instruction = %q, want %q", d.Edit.Instruction(), want)
	}
}

func TestInlineEditHiddenClockAndSourceReplacement(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(2, false, false, "en")
	tt := newGalleryTester(t, func() { renderInlineEdit(d, false) }, 820, 760)
	tt.SetLocale("en")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(400 * time.Millisecond)
	p := d.Pending.Get()
	if p == nil || p.Step == 0 {
		t.Fatal("sample did not start streaming")
	}
	tt.SetWindowHidden(true)
	before := p.Step
	tt.Advance(3 * time.Second)
	if d.Pending.Get() != p || p.Step != before || tt.Timers() != 0 {
		t.Fatalf("hidden stream advanced from %d to %d with %d timers", before, p.Step, tt.Timers())
	}
	tt.SetWindowHidden(false)
	tt.Advance(120 * time.Millisecond)
	if p.Step <= before || d.Pending.Get() != p {
		t.Fatal("resume replaced the request or failed to advance it")
	}
	d.Text.Set("An externally replaced document")
	tt.Frame()
	stopped := p.Step
	tt.Advance(3 * time.Second)
	if d.Pending.Get() != nil || p.Step != stopped || d.Edit.Phase() != inlineedit.Idle || d.Edit.Proposal() != nil || d.Text.Get() != "An externally replaced document" || tt.Timers() != 0 {
		t.Fatalf("retired stream reached new document: step=%d phase=%v timers=%d", p.Step, d.Edit.Phase(), tt.Timers())
	}
}

func TestInlineEditDescriptionFollowsLocaleWithoutReplacingDraft(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(0, false, false, "zh-Hans")
	const draft = "Edited release note"
	d.Text.Set(draft)
	builds := 0
	tt := newGalleryTester(t, func() { builds++; renderInlineEdit(d, false) }, 820, 760)
	before := builds
	for _, language := range []string{"zh-Hans", "en", "zh-Hans"} {
		tt.SetLocale(language)
		body, ok := tt.AccessNamed(draft)
		if !ok || body.Description != galleryText(language, "inlineEditBody") || d.Text.Get() != draft || builds != before {
			t.Fatalf("%s body: found=%t description=%q draft=%q builds=%d", language, ok, body.Description, d.Text.Get(), builds)
		}
	}
}

func TestInlineEditResetUpdatesCompareForUnchangedDraft(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/inline-edit-selection")
	tt := newGalleryTester(t, s.View, 1440, 1200)
	tt.SetLocale("zh-Hans")
	d := s.InlineEdits.Forms[0]
	source, ok := tt.AccessByRole(ui.RoleTextField, galleryText("zh-Hans", "inlineEditSource"))
	if !ok || source.Offscreen {
		t.Fatal("missing document editor")
	}
	tt.ClickAt(source.Bounds.Center())
	tt.Key(ui.Ctrl, ui.KeyA)
	document := galleryText("en", "inlineEditDocument")
	tt.SetClipboard(document)
	tt.Command("paste")
	if d.Text.Get() != document {
		t.Fatalf("paste did not replace the document: got %q", d.Text.Get())
	}
	tt.SetLocale("en")
	compare := galleryText("en", "inlineEditCompareOriginal")
	if node, ok := tt.AccessByRole(ui.RoleButton, compare); !ok || node.Disabled || d.Text.Get() != document || d.Original.Get() == document || d.ShowDiff.Get() {
		t.Fatalf("comparison after language switch: found=%t disabled=%t active=%t text=%q", ok, node.Disabled, d.ShowDiff.Get(), d.Text.Get())
	}
	mustClick(t, tt, galleryText("en", "inlineEditReset"))
	if node, ok := tt.AccessByRole(ui.RoleButton, compare); !ok || !node.Disabled || d.Text.Get() != document || d.Original.Get() != document || d.ShowDiff.Get() {
		t.Fatalf("comparison after reset: found=%t disabled=%t active=%t text=%q", ok, node.Disabled, d.ShowDiff.Get(), d.Text.Get())
	}
}

func TestInlineEditUndoReleasesAcceptedVersions(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "en")
	tt := newGalleryTester(t, func() { renderInlineEdit(d, false) }, 820, 760)
	tt.SetLocale("en")
	original := d.Text.Get()
	mustClick(t, tt, "Accept")
	first := d.Text.Get()
	if err := d.Edit.Select(first, inlineedit.Selection{End: 1}); err != nil {
		t.Fatal(err)
	}
	d.Edit.SetInstruction("Revise the opening")
	request, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	comparison, err := textdiff.Compare(request.Text, "Today, ", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Edit.Resolve(request, comparison); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustClick(t, tt, "Accept")
	steps := *d.History.Get()
	if len(steps) != 2 {
		t.Fatalf("expected two accepted edits, got %d", len(steps))
	}
	mustClick(t, tt, "Compare original")
	mustClick(t, tt, "Undo")
	if len(*d.History.Get()) != 1 || d.Text.Get() != first || steps[1] != (inlineEditStep{}) {
		t.Error("undo did not restore the previous edit and release the popped version")
	}
	if !d.ShowDiff.Peek() || !tt.HasText(galleryText("en", "inlineEditUndone")) {
		t.Error("comparison hid the first undo receipt")
	}
	mustClick(t, tt, galleryText("en", "inlineEditReturn"))
	if tt.HasText(galleryText("en", "inlineEditUndone")) {
		t.Error("undo receipt resurfaced on return")
	}
	mustClick(t, tt, "Undo")
	if *d.History.Get() != nil || d.Text.Get() != original || steps[0] != (inlineEditStep{}) {
		t.Error("final undo retained the history storage or lost the original document")
	}
}

func TestInlineEditFailureAndDeletionInitialStateAndReentry(t *testing.T) {
	modes := []struct {
		name         string
		mode         theme.AppearanceMode
		switchTarget theme.AppearanceMode
		switchKey    string
	}{
		{"light", theme.AppearanceLight, theme.AppearanceBlack, "shellBlack"},
		{"dark", theme.AppearanceDark, theme.AppearanceBlack, "shellBlack"},
		{"black", theme.AppearanceBlack, theme.AppearanceDark, "shellDark"},
	}
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
			s.RestoreBrowserLocation("#components/inline-edit-error")
			tt := newGalleryTester(t, s.View, 1440, 1000)
			tt.SetLocale("en")
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})

			assertPage := func(wantCode string, wantIndex int, wantOwner *inlineEditDemo) {
				t.Helper()
				if got := s.BrowserLocation(); got != "#components/"+wantCode {
					t.Fatalf("BrowserLocation = %q, want %q", got, "#components/"+wantCode)
				}
				entry := catalogEntry(s.Page)
				if entry.Code != wantCode {
					t.Fatalf("active catalog code = %q, want %q", entry.Code, wantCode)
				}
				if s.InlineEdits.Forms[wantIndex] == nil || (wantOwner != nil && s.InlineEdits.Forms[wantIndex] != wantOwner) {
					t.Fatalf("mounted owner mismatch for %s", wantCode)
				}
				if !tt.HasText(wantCode) {
					t.Fatalf("mounted page missing code breadcrumb %q", wantCode)
				}
			}
			clickSibling := func(key string) {
				t.Helper()
				btn, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", key))
				if !ok || btn.Disabled {
					t.Fatalf("sibling button %q unavailable: ok=%t disabled=%t", key, ok, btn.Disabled)
				}
				tt.ClickAt(btn.Bounds.Center())
			}

			d5 := s.InlineEdits.Forms[4]
			assertPage("AIInlineEdit-05", 4, d5)
			if d5.Edit.Phase() != inlineedit.Failed || !tt.HasText(galleryText("en", "inlineEditDemoError")) {
				t.Fatalf("AIInlineEdit-05 direct entry phase = %v, want Failed with alert", d5.Edit.Phase())
			}

			// Clicking Next performs a pointer press outside the floating bar
			// (dismissing form 05 to Idle per product contract) while navigating to 06.
			clickSibling("siblingNext")
			d6 := s.InlineEdits.Forms[5]
			assertPage("AIInlineEdit-06", 5, d6)
			if d6.Edit.Phase() != inlineedit.Review || d6.Edit.Proposal() == nil || d6.Edit.Proposal().Replacement() != "" {
				t.Fatalf("AIInlineEdit-06 first entry phase=%v proposal=%v, want deletion Review", d6.Edit.Phase(), d6.Edit.Proposal())
			}
			if d5.Edit.Phase() != inlineedit.Idle {
				t.Fatalf("departed AIInlineEdit-05 phase = %v, want Idle after outside click", d5.Edit.Phase())
			}

			// Clicking Previous returns to untouched AIInlineEdit-05 and restores Failed.
			clickSibling("siblingPrev")
			assertPage("AIInlineEdit-05", 4, d5)
			if d5.Edit.Phase() != inlineedit.Failed || !tt.HasText(galleryText("en", "inlineEditDemoError")) {
				t.Fatalf("AIInlineEdit-05 revisit phase = %v, want restored Failed state", d5.Edit.Phase())
			}

			// Clicking Next returns to untouched AIInlineEdit-06 and restores Deletion Review.
			clickSibling("siblingNext")
			assertPage("AIInlineEdit-06", 5, d6)
			if d6.Edit.Phase() != inlineedit.Review || d6.Edit.Proposal() == nil || d6.Edit.Proposal().Replacement() != "" {
				t.Fatalf("AIInlineEdit-06 revisit phase=%v proposal=%v, want restored deletion Review", d6.Edit.Phase(), d6.Edit.Proposal())
			}

			// Programmatic appearance switch preserves the active phase without remounting.
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.switchTarget}))
			tt.Frame()
			assertPage("AIInlineEdit-06", 5, d6)
			if d6.Edit.Phase() != inlineedit.Review {
				t.Fatalf("programmatic theme switch altered phase to %v, want Review", d6.Edit.Phase())
			}
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
			tt.Frame()

			// Clicking a toolbar theme button outside the floating bar keeps the
			// outside-press dismissal product contract, and clicking Reset restores Review.
			themeBtn, ok := tt.AccessNamed(galleryText("en", m.switchKey))
			if !ok {
				t.Fatalf("missing toolbar theme button %q", galleryText("en", m.switchKey))
			}
			tt.ClickAt(themeBtn.Bounds.Center())
			assertPage("AIInlineEdit-06", 5, d6)
			if got := s.currentAppearanceOptions().Mode; got != m.switchTarget {
				t.Fatalf("toolbar theme mode = %v, want %v", got, m.switchTarget)
			}
			if d6.Edit.Phase() != inlineedit.Idle {
				t.Fatalf("toolbar outside click left phase = %v, want Idle per product contract", d6.Edit.Phase())
			}
			mustClick(t, tt, galleryText("en", "inlineEditReset"))
			if d6.Edit.Phase() != inlineedit.Review || d6.Edit.Proposal() == nil || d6.Edit.Proposal().Replacement() != "" {
				t.Fatalf("real Reset click after theme switch failed: phase=%v proposal=%v", d6.Edit.Phase(), d6.Edit.Proposal())
			}

			// Accepting edits the document; navigating away to 05 and returning to 06
			// must preserve the user's edit, and clicking Reset restores deletion Review.
			mustClick(t, tt, "Delete selection")
			edited := d6.Text.Get()
			if edited == d6.Original.Get() || d6.Edit.Phase() != inlineedit.Idle {
				t.Fatalf("accepting deletion failed: phase=%v", d6.Edit.Phase())
			}
			clickSibling("siblingPrev")
			assertPage("AIInlineEdit-05", 4, d5)
			if d5.Edit.Phase() != inlineedit.Failed || !tt.HasText(galleryText("en", "inlineEditDemoError")) {
				t.Fatalf("navigating from edited 06 to 05 did not mount Failed 05: phase=%v", d5.Edit.Phase())
			}
			clickSibling("siblingNext")
			assertPage("AIInlineEdit-06", 5, d6)
			if d6.Text.Get() != edited || d6.Edit.Phase() != inlineedit.Idle {
				t.Fatalf("revisiting edited AIInlineEdit-06 clobbered user edit: phase=%v", d6.Edit.Phase())
			}
			mustClick(t, tt, galleryText("en", "inlineEditReset"))
			if d6.Text.Get() != d6.Original.Get() || d6.Edit.Phase() != inlineedit.Review || d6.Edit.Proposal() == nil || d6.Edit.Proposal().Replacement() != "" {
				t.Fatalf("real Reset click did not restore deletion Review: phase=%v", d6.Edit.Phase())
			}
		})
	}
}

func TestInlineEdit01InstructionsAndAboveFoldReceipt(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			var family inlineEditFamily
			d := family.owner(0, false, false, lang)
			d.prepare(lang)
			first := strings.SplitN(d.Original.Get(), "\n", 2)[0]
			runInstruction := func(text, instruction string) string {
				t.Helper()
				d.Edit.Discard()
				d.Text.Set(text)
				if err := d.Edit.Select(text, inlineedit.Selection{Start: 0, End: len([]rune(text))}); err != nil {
					t.Fatal(err)
				}
				d.Edit.SetInstruction(instruction)
				req, err := d.Edit.Begin()
				if err != nil {
					t.Fatal(err)
				}
				d.request(req)
				p := d.Pending.Get()
				if p == nil || len(p.Frames) == 0 {
					t.Fatalf("%s instruction %q produced no frames", lang, instruction)
				}
				return p.Frames[len(p.Frames)-1].Replacement()
			}
			shorterPrompt := "Make this text shorter while preserving its meaning."
			grammarPrompt := "Correct spelling and grammar while preserving the meaning."
			formalPrompt := "Rewrite this text in a more formal, clear tone."
			if lang == "zh-Hans" {
				shorterPrompt = "精简这段文字，保留原意。"
				grammarPrompt = "纠正这段文字的错别字与语法，保留原意。"
				formalPrompt = "用更正式、清晰的语气改写这段文字。"
			}
			shorterOut := runInstruction(first, shorterPrompt)
			grammarOut := runInstruction(first, grammarPrompt)
			formalOut := runInstruction(first, formalPrompt)
			if grammarOut == shorterOut || formalOut == shorterOut || grammarOut == formalOut {
				t.Fatalf("%s presets returned identical results:\n shorter=%q\n grammar=%q\n formal=%q", lang, shorterOut, grammarOut, formalOut)
			}
			partial := "t the new reports will gradually become available"
			if lang == "zh-Hans" {
				partial = "新的报表功能将在下周逐步向所有团队开放"
			}
			partialGrammar := runInstruction(partial, grammarPrompt)
			partialFormal := runInstruction(partial, formalPrompt)
			if strings.Contains(partialGrammar, "shortened") || strings.Contains(partialGrammar, "精简") {
				t.Fatalf("%s Fix grammar on partial selection fell back to shortened suffix: %q", lang, partialGrammar)
			}
			if strings.Contains(partialFormal, "shortened") || strings.Contains(partialFormal, "精简") {
				t.Fatalf("%s More formal on partial selection fell back to shortened suffix: %q", lang, partialFormal)
			}
			if partialGrammar == partialFormal {
				t.Fatalf("%s Fix grammar and More formal produced identical partial outputs: %q", lang, partialGrammar)
			}
		})
	}

	// Accept receipt must be visible inside the first viewport (1440x900) without scrolling past Settings.
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/AIInlineEdit-01")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.SetLocale("en")
	tt.Frame()
	d := s.InlineEdits.Forms[0]
	if err := d.Edit.Select(d.Text.Get(), inlineedit.Selection{Start: 0, End: 10}); err != nil {
		t.Fatal(err)
	}
	d.Edit.SetInstruction("Make shorter")
	req, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := textdiff.Compare(req.Text, "We are", textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Edit.Resolve(req, cmp); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	mustClick(t, tt, "Accept")
	tt.Frame()
	receipt, ok := tt.AccessByRole(ui.RoleStatus, galleryText("en", "inlineEditAccepted"))
	if !ok || receipt.Offscreen || receipt.Bounds.Y+receipt.Bounds.H > 900 {
		t.Fatalf("AIInlineEdit-01 accept receipt not visible above the fold at 1440x900: ok=%v node=%+v", ok, receipt)
	}
}

func TestInlineEdit06WholeParagraphDeletionLeavesNoLeadingBlankLine(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		t.Run(lang, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/AIInlineEdit-06")
			tt := newGalleryTester(t, s.View, 1280, 900, reducedMotionTesterOptions)
			tt.SetLocale(lang)
			tt.Frame()

			d := s.InlineEdits.Forms[5]
			orig := d.Text.Get()
			firstLine := strings.SplitN(orig, "\n", 2)[0]
			wantAfterSeeded := strings.TrimLeft(orig[len(firstLine):], "\n")
			wantAfterManual := orig[len(firstLine):]
			if wantAfterSeeded == "" || !strings.HasPrefix(wantAfterManual, "\n\n") {
				t.Fatalf("%s unexpected fixture document layout: %q", lang, orig)
			}
			deleteBtn := "Delete selection"
			if lang == "zh-Hans" {
				deleteBtn = "删除所选内容"
			}
			mustClick(t, tt, deleteBtn)
			tt.Frame()
			got := d.Text.Get()
			if got != wantAfterSeeded {
				t.Fatalf("%s AIInlineEdit-06 deleting pre-seeded opening paragraph:\n got: %q\nwant: %q", lang, got, wantAfterSeeded)
			}
			// Control invariant: a manual selection excluding trailing newlines must still preserve those newlines.
			d.reset()
			tt.Frame()
			d.Edit.Discard()
			if err := d.Edit.Select(orig, inlineedit.Selection{Start: 0, End: len([]rune(firstLine))}); err != nil {
				t.Fatal(err)
			}
			d.Edit.SetInstruction("Delete")
			req, err := d.Edit.Begin()
			if err != nil {
				t.Fatal(err)
			}
			cmp, err := textdiff.Compare(req.Text, "", textdiff.Words)
			if err != nil {
				t.Fatal(err)
			}
			if err := d.Edit.Resolve(req, cmp); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			mustClick(t, tt, deleteBtn)
			tt.Frame()
			if got := d.Text.Get(); got != wantAfterManual {
				t.Fatalf("%s manual selection excluding paragraph break:\n got: %q\nwant: %q", lang, got, wantAfterManual)
			}
		})
	}
}

func TestInlineEditDeletionScopeAndLongKnownReplacement(t *testing.T) {
	run := func(t *testing.T, lang, text, instruction string) (string, int) {
		t.Helper()
		var family inlineEditFamily
		d := family.owner(0, false, false, lang)
		d.prepare(lang)
		d.Edit.Discard()
		d.Text.Set(text)
		if err := d.Edit.Select(text, inlineedit.Selection{Start: 0, End: len([]rune(text))}); err != nil {
			t.Fatal(err)
		}
		d.Edit.SetInstruction(instruction)
		req, err := d.Edit.Begin()
		if err != nil {
			t.Fatal(err)
		}
		d.request(req)
		p := d.Pending.Get()
		if p == nil || len(p.Frames) == 0 {
			t.Fatalf("%s instruction %q produced no frames", lang, instruction)
		}
		return p.Frames[len(p.Frames)-1].Replacement(), len(p.Frames)
	}

	enFirst := strings.SplitN(galleryText("en", "inlineEditDocument"), "\n", 2)[0]
	zhFirst := strings.SplitN(galleryText("zh-Hans", "inlineEditDocument"), "\n", 2)[0]

	// Exact bilingual presets and standalone whole-selection delete commands yield empty deletion proposals.
	t.Run("WholeDeletion", func(t *testing.T) {
		for _, tc := range []struct {
			lang, text, instruction string
		}{
			{"en", enFirst, galleryText("en", "inlineEditDeleteInstruction")},
			{"zh-Hans", zhFirst, galleryText("zh-Hans", "inlineEditDeleteInstruction")},
			{"en", enFirst, "Delete"},
			{"en", enFirst, "Delete selection."},
			{"zh-Hans", zhFirst, "删除"},
			{"zh-Hans", zhFirst, "删除所选内容。"},
		} {
			got, _ := run(t, tc.lang, tc.text, tc.instruction)
			if got != "" {
				t.Fatalf("%s whole-deletion instruction %q got %q, want empty string", tc.lang, tc.instruction, got)
			}
		}
	})

	// Negated and partial deletion instructions must never delete the entire selection.
	t.Run("NegatedAndPartialDeletion", func(t *testing.T) {
		for _, tc := range []struct {
			lang, text, instruction, wantExact string
		}{
			{"zh-Hans", zhFirst, "不要删除，纠正语法", galleryText("zh-Hans", "inlineEditResultGrammar")},
			{"en", enFirst, "Do not delete, fix grammar", galleryText("en", "inlineEditResultGrammar")},
			{"en", enFirst, "remove typos", galleryText("en", "inlineEditResultGrammar")},
			{"zh-Hans", zhFirst, "去掉错别字", galleryText("zh-Hans", "inlineEditResultGrammar")},
			{"en", enFirst, "Don't delete this paragraph", ""},
			{"zh-Hans", zhFirst, "不要删除这段文字", ""},
			{"en", enFirst, "remove filler words", ""},
			{"zh-Hans", zhFirst, "去掉多余的词", ""},
		} {
			got, _ := run(t, tc.lang, tc.text, tc.instruction)
			if got == "" {
				t.Fatalf("%s non-whole-deletion instruction %q deleted the entire selection", tc.lang, tc.instruction)
			}
			if tc.wantExact != "" && got != tc.wantExact {
				t.Fatalf("%s instruction %q:\n got: %q\nwant: %q", tc.lang, tc.instruction, got, tc.wantExact)
			}
		}
	})

	// Long selections (>4000 bytes) still apply known phrase replacements while capping fallback and frame count at 1.
	t.Run("LongKnownReplacement", func(t *testing.T) {
		longText := "We are really excited to announce " + strings.Repeat("details ", 600)
		for _, tc := range []struct {
			name, instruction, wantPrefix string
		}{
			{"shorter", "Make shorter", "We are announcing "},
			{"grammar", "Fix grammar", "We are excited to announce "},
			{"formal", "More formal", "We are pleased to announce "},
		} {
			gotLong, frames := run(t, "en", longText, tc.instruction)
			if !strings.HasPrefix(gotLong, tc.wantPrefix) {
				t.Fatalf("%s: long text (>4000B) skipped known replacement: prefix=%q", tc.name, gotLong[:min(48, len(gotLong))])
			}
			if frames != 1 {
				t.Fatalf("%s: long text (>4000B) kept %d per-word frames, want 1", tc.name, frames)
			}
		}
	})
}

func TestInlineEditReviewStatusAboveSelection(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "en")
	d.PlacementChoice.Set("above")
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.PaddingTop(240)).Children(func() { renderInlineEdit(d, false) })
	}, 820, 760)
	tt.SetLocale("en")
	tt.Frame()
	status, ok := tt.AccessByRole(ui.RoleStatus, galleryText("en", "inlineEditReviewing"))
	panel, shown := tt.AccessByRole(ui.RolePopup, "")
	if !ok || !shown || !panel.Bounds.Intersect(status.Bounds).Empty() {
		t.Fatalf("review status %v obscured by panel %v", status.Bounds, panel.Bounds)
	}
}

func TestInlineEditReviewAndComparisonFeedback(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "en")
	tt := newGalleryTester(t, func() { renderInlineEdit(d, false) }, 820, 760)
	tt.SetLocale("en")
	checkStatus := func(key string) {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleStatus, galleryText("en", key)); !ok {
			t.Fatalf("missing status %s", key)
		}
	}
	checkStatus("inlineEditReviewing")
	original := d.Text.Peek()
	checkLocale := func(key string) {
		t.Helper()
		text, history := d.Text.Peek(), d.History.Peek()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, galleryText("zh-Hans", key)); !ok || tt.HasText(galleryText("en", key)) {
			t.Errorf("receipt %s did not follow the new language", key)
		}
		tt.SetLocale("en")
		tt.Frame()
		checkStatus(key)
		if d.Text.Peek() != text || d.History.Peek() != history {
			t.Fatal("switching receipt language reset the document or history")
		}
	}
	mustClick(t, tt, "Read revision")
	if d.Text.Peek() != original || len(*d.History.Peek()) != 0 || d.ShowDiff.Peek() {
		t.Fatal("revision preview changed the document or opened the original comparison")
	}
	mustClick(t, tt, "Accept")
	checkStatus("inlineEditAccepted")
	checkLocale("inlineEditAccepted")
	mustClick(t, tt, "Compare original")
	checkStatus("inlineEditComparing")
	mustClick(t, tt, galleryText("en", "inlineEditReturn"))
	if d.ShowDiff.Peek() || d.Edit.Phase() != inlineedit.Idle || d.Text.Peek() == original {
		t.Fatal("leaving comparison lost the accepted text")
	}
	if tt.HasText(galleryText("en", "inlineEditAccepted")) {
		t.Error("acceptance receipt resurfaced on return")
	}
	mustClick(t, tt, "Undo")
	checkStatus("inlineEditUndone")
	checkLocale("inlineEditUndone")
	if err := d.Edit.Select(original, inlineedit.Selection{End: 3}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if d.Feedback.Peek() != (inlineEditFeedback{}) || tt.HasText(galleryText("en", "inlineEditUndone")) {
		t.Fatal("old undo receipt returned after another interaction")
	}
}
