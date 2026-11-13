package gallery

import (
	"strconv"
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
		if !ok || entry.Index != 398+i || entry.NavigationModule != "AI 行内编辑" || entry.Code == "" {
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
			for range 5 {
				tt.Advance(400 * time.Millisecond)
			}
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
	for range 5 {
		tt.Advance(400 * time.Millisecond)
	}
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
	if got := inlineEditUsage(d); !strings.Contains(got, "edit.EditInstruction()") || !strings.Contains(got, strconv.Quote(d.Edit.Instruction)) {
		t.Fatal("source did not follow edited instruction")
	}
	r, err := d.Edit.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if got := inlineEditUsage(d); strings.Count(got, "edit.Begin()") != 2 {
		t.Fatal("retry source did not preserve prior completed result")
	}
	d.Edit.Fail(r, "A current failure")
	if got := inlineEditUsage(d); !strings.Contains(got, `edit.Fail(request, "A current failure")`) {
		t.Fatal("source did not follow current failure")
	}
	if n := testing.AllocsPerRun(100, func() { inlineEditUsage(d) }); n != 0 {
		t.Fatalf("unchanged source allocated %g times", n)
	}
}
