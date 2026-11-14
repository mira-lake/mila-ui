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
		tt := ui.NewTester(func(c *ui.Context) { renderInlineEdit(c, module, false) }, 820, 760)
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
	tt := ui.NewTester(func(c *ui.Context) { renderInlineEdit(c, d, false) }, 820, 760)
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
