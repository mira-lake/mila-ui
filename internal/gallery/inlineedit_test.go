package gallery

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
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
		form.Text = "Changed source"
		if preview.Text == form.Text || module.Text == form.Text {
			t.Fatal("draft escaped original owner")
		}
		tt := ui.NewTester(func(c *ui.Context) {
			module.advance(c, true)
			renderInlineEdit(c, module, false)
		}, 820, 760)
		tt.SetLocale("en")
		if i == 2 {
			tt.Advance(4 * time.Second)
			if module.Edit.Phase() != inlineedit.Review || module.Pending != nil {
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
	tt := ui.NewTester(func(c *ui.Context) {
		d.advance(c, true)
		renderInlineEdit(c, d, false)
	}, 820, 760)
	tt.SetLocale("en")
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("Stop"); err != nil {
		t.Fatal(err)
	}
	if d.Pending != nil || d.Edit.Phase() != inlineedit.Prompt {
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
	if d.Edit.Phase() != inlineedit.Idle || d.Text == galleryText("en", "inlineEditDocument") {
		t.Fatal("gallery accept did not apply to its document")
	}
}

func TestInlineEditUsageMatchesPresentationAndReview(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "en")
	first := inlineEditUsage(d)
	if !strings.Contains(first, "Embedded: false") || !strings.Contains(first, "edit.Resolve(request, comparison)") {
		t.Fatal("review source omitted its prepared result")
	}
	module := family.owner(3, false, true, "en")
	if !strings.Contains(inlineEditUsage(module), "Embedded: true") {
		t.Fatal("module source does not match embedded presentation")
	}
	d.Edit.EditInstruction()
	d.Edit.Instruction = "New current instruction"
	if got := inlineEditUsage(d); !strings.Contains(got, "edit.EditInstruction()") || !strings.Contains(got, "edit.Instruction = instruction") {
		t.Fatal("source did not follow instruction editing with the host-owned value")
	}
	r, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if got := inlineEditUsage(d); strings.Count(got, "edit.Begin()") != 2 {
		t.Fatal("retry source did not preserve prior completed result")
	}
	d.Edit.Fail(r, "A current failure")
	if got := inlineEditUsage(d); !strings.Contains(got, `edit.Fail(request, providerError)`) {
		t.Fatal("source did not follow current failure")
	}
	if n := testing.AllocsPerRun(100, func() { inlineEditUsage(d) }); n != 0 {
		t.Fatalf("unchanged source allocated %g times", n)
	}
}

func TestInlineEditUsageDoesNotReparseForTyping(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(1, false, false, "en")
	source := inlineEditUsage(d)
	for _, instruction := range []string{"Make this concise", "Make this concise.", "中文要求"} {
		d.Edit.Instruction = instruction
		d.Text = instruction
		if got := inlineEditUsage(d); got != source {
			t.Fatal("live typing regenerated the usage syntax")
		}
	}
	if n := testing.AllocsPerRun(100, func() {
		d.Edit.Instruction = "Another current instruction"
		inlineEditUsage(d)
	}); n != 0 {
		t.Fatalf("instruction edits allocated %g times for usage source", n)
	}
}

func TestInlineEditSampleFramesRespectWordsAndBoundMemory(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(2, false, false, "en")
	if len(d.Pending.Frames) <= 4 || len(d.Pending.Frames) > 21 {
		t.Fatalf("unexpected sample cadence: %d steps", len(d.Pending.Frames))
	}
	for i, frame := range d.Pending.Frames {
		if i+1 < len(d.Pending.Frames) && !strings.HasSuffix(frame.Replacement(), " ") && !strings.HasSuffix(frame.Replacement(), ",") && !strings.HasSuffix(frame.Replacement(), ".") {
			t.Fatalf("sample split an English word: %q", frame.Replacement())
		}
	}
	d.Edit.Discard()
	d.Text = strings.Repeat("long document ", 1000)
	if err := d.Edit.Select(d.Text, inlineedit.Selection{End: len(d.Text)}); err != nil {
		t.Fatal(err)
	}
	d.Edit.Instruction = "Make concise"
	r, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	d.request(r)
	if len(d.Pending.Frames) != 1 || d.Pending.Frames[0].Replacement() != r.Text {
		t.Fatal("large edited sample retained per-word comparisons")
	}
}

func BenchmarkInlineEditUsageWhileTyping(b *testing.B) {
	var family inlineEditFamily
	d := family.owner(1, false, false, "en")
	inlineEditUsage(d)
	instructions := []string{"Make this clear", "Make this clearer"}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		d.Edit.Instruction = instructions[i%len(instructions)]
		inlineEditUsage(d)
		i++
	}
}

func TestInlineEditDetailStreamKeepsUsageAndAdoptionInSync(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/inline-edit-stream")
	tt := ui.NewTester(s.View, 1440, 1000)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	d := s.InlineEdits.Forms[2]
	if d == nil || d.Edit.Phase() != inlineedit.Generating || !d.code.ready {
		t.Fatal("stream detail did not mount its live form and usage")
	}
	// The floating bar dismisses on the press. The same press must still
	// let the host's document setting receive typing.
	sourceLabel := galleryText("zh-Hans", "inlineEditSource")
	sourceInput, ok := tt.AccessByRole(ui.RoleTextField, sourceLabel)
	if !ok {
		t.Fatal("stream detail did not mount the host's source field")
	}
	tt.ClickAt(sourceInput.Bounds.X+sourceInput.Bounds.W/2, sourceInput.Bounds.Y+sourceInput.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("Host document edit")
	if d.Edit.Phase() != inlineedit.Idle || d.Pending != nil || d.Text != "Host document edit" {
		t.Fatalf("outside press did not cancel and hand focus to the host: phase=%v, text=%q", d.Edit.Phase(), d.Text)
	}
	mustClick(t, tt, galleryText("zh-Hans", "inlineEditReset"))
	before := d.Text
	pending := d.Pending
	if pending == nil || d.Edit.Phase() != inlineedit.Generating {
		t.Fatal("reset did not start a new attempt")
	}
	s.RestoreBrowserLocation("#components/inline-edit-selection")
	tt.Frame()
	step := pending.Step
	tt.Advance(time.Second)
	if pending.Step != step || d.Pending != pending {
		t.Fatal("detached detail ran the retained stream")
	}
	s.RestoreBrowserLocation("#components/inline-edit-stream")
	tt.Frame()
	if s.InlineEdits.Forms[2] != d {
		t.Fatal("remount replaced the stream's original owner")
	}
	tt.Advance(4 * time.Second)
	if d.Edit.Phase() != inlineedit.Review || d.Pending != nil {
		t.Fatal("detail stream did not resolve")
	}
	if !strings.Contains(d.code.text, "edit.Resolve(request, comparison)") {
		t.Fatal("completed detail still shows the generating usage")
	}
	if d.Text != before {
		t.Fatal("stream applied before host acceptance")
	}
	mustClick(t, tt, "接受")
	_, rest, _ := strings.Cut(before, "\n")
	if d.Text != galleryText("zh-Hans", "inlineEditResult")+"\n"+rest || d.Edit.Phase() != inlineedit.Idle {
		t.Fatalf("detail acceptance changed the wrong source: %q", d.Text)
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
		d.Text = tc.text
		if err := d.Edit.Select(d.Text, inlineedit.Selection{Start: 0, End: len([]rune(d.Text))}); err != nil {
			t.Fatal(err)
		}
		d.Edit.Instruction = "Shorter"
		r, err := d.Edit.Begin()
		if err != nil {
			t.Fatal(err)
		}
		d.request(r)
		if d.Pending == nil || len(d.Pending.Frames) == 0 {
			t.Fatalf("%s fallback produced no frames", tc.lang)
		}
		got := d.Pending.Frames[len(d.Pending.Frames)-1].Replacement()
		if !strings.Contains(got, tc.want) || got == tc.text {
			t.Fatalf("%s fallback replacement = %q, want substring %q", tc.lang, got, tc.want)
		}
	}
	var family inlineEditFamily
	d := family.owner(0, false, false, "en")
	d.PlacementChoice = "above"
	if d.placement() != inlineedit.PlacementAbove || !strings.Contains(inlineEditUsage(d), "Placement: inlineedit.PlacementAbove") {
		t.Fatal("above placement did not propagate to options or usage")
	}
	d.PlacementChoice = "auto"
	if d.placement() != inlineedit.PlacementAuto || !strings.Contains(inlineEditUsage(d), "Placement: inlineedit.PlacementAuto") {
		t.Fatal("auto placement did not propagate to options or usage")
	}
}

func TestInlineEditDemoUndoAndCompareOriginal(t *testing.T) {
	s := New()
	defer s.Close()
	d := s.InlineEdits.owner(3, false, false, "en")
	original := d.Text
	tt := ui.NewTester(func(c *ui.Context) {
		renderInlineEdit(c, d, false)
	}, 820, 760)
	tt.SetLocale("en")
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	if d.Text == original || len(d.History) != 1 {
		t.Fatalf("accept did not record undo history: len=%d", len(d.History))
	}
	if err := tt.Click("Compare original"); err != nil {
		t.Fatal(err)
	}
	if !d.ShowDiff {
		t.Fatal("compare original toggle did not enable diff view")
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if d.Text != original || len(d.History) != 0 || d.ShowDiff {
		t.Fatalf("undo did not restore original document: history=%d showDiff=%t", len(d.History), d.ShowDiff)
	}

	// Manual edit after an accepted rewrite must invalidate stale undo history.
	d.reset()
	tt.Frame()
	if err := tt.Click("Accept"); err != nil {
		t.Fatal(err)
	}
	d.Text = "Manual user edit"
	tt.Frame()
	if len(d.History) != 0 {
		t.Fatalf("manual edit retained stale undo history: %d", len(d.History))
	}
}

func TestInlineEditLocaleSwitchPreservesEditAndResetsInCurrentLocale(t *testing.T) {
	var family inlineEditFamily
	d := family.owner(3, false, false, "zh-Hans")
	d.Text = "已修改的中文正文"
	d.History = []inlineEditStep{{before: d.Original, after: d.Text}}
	d.Feedback = galleryText("zh-Hans", "inlineEditAccepted")

	// Switching to English preserves edited content while updating Language.
	d = family.owner(3, false, false, "en")
	if d.Language != "en" {
		t.Fatalf("owner language = %q, want en", d.Language)
	}
	if d.Text != "已修改的中文正文" {
		t.Fatalf("locale switch discarded edited text: %q", d.Text)
	}

	// Explicit reset reloads the English document instead of stale Chinese.
	d.reset()
	if want := galleryText("en", "inlineEditDocument"); d.Text != want {
		t.Fatalf("reset after locale switch loaded %q, want %q", d.Text, want)
	}
	if want := galleryText("en", "inlineEditInstruction"); d.Edit.Instruction != want {
		t.Fatalf("reset instruction = %q, want %q", d.Edit.Instruction, want)
	}
}
