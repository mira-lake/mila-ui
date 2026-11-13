package inlineedit_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/inlineedit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func comparison(t *testing.T, original, replacement string) *textdiff.Comparison {
	t.Helper()
	cmp, err := textdiff.Compare(original, replacement, textdiff.Words)
	if err != nil {
		t.Fatal(err)
	}
	return cmp
}

func selectText(t *testing.T, s *inlineedit.State, document string, start, end int) {
	t.Helper()
	if err := s.Select(document, inlineedit.Selection{Start: start, End: end}); err != nil {
		t.Fatal(err)
	}
	s.Instruction = "Rewrite clearly"
}

func begin(t *testing.T, s *inlineedit.State) inlineedit.Request {
	t.Helper()
	r, err := s.Begin()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestExactRangeAndRequestOwnership(t *testing.T) {
	const document = "明天\r\n明天 👩‍💻  "
	var s, other inlineedit.State
	selectText(t, &s, document, 4, 6)
	r := begin(t, &s)
	if r.Text != "明天" || r.Attempt != 0 || r.Selection.Start != 4 || r.Selection.End != 6 {
		t.Fatalf("wrong source target: %+v", r)
	}
	selectText(t, &other, document, 4, 6)
	begin(t, &other)
	if err := other.Resolve(r, comparison(t, r.Text, "下周")); !errors.Is(err, inlineedit.ErrStaleRequest) {
		t.Fatal("reply crossed document owners")
	}
	if err := s.Resolve(r, comparison(t, r.Text, "下周")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Accept("changed"); !errors.Is(err, inlineedit.ErrDocumentChanged) {
		t.Fatal("stale document was overwritten")
	}
	change, err := s.Accept(document)
	if err != nil || change.After != "明天\r\n下周 👩‍💻  " || change.Before != document || s.Phase() != inlineedit.Idle {
		t.Fatalf("wrong exact replacement: %+v, %v", change, err)
	}
}

func TestPartialStopRetryFailureAndDeletion(t *testing.T) {
	var s inlineedit.State
	selectText(t, &s, "前 正文 后", 2, 4)
	r := begin(t, &s)
	if err := s.Preview(r, comparison(t, r.Text, "部分")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Accept("前 正文 后"); err == nil {
		t.Fatal("partial result was accepted")
	}
	canceled, ok := s.Stop()
	if !ok || canceled.ID != r.ID || s.Phase() != inlineedit.Prompt || s.Instruction != "Rewrite clearly" {
		t.Fatal("stop lost current instruction")
	}
	if err := s.Resolve(r, comparison(t, r.Text, "late")); !errors.Is(err, inlineedit.ErrStaleRequest) || s.Fail(r, "late error") {
		t.Fatal("stopped request published late")
	}
	r = begin(t, &s)
	if r.Attempt != 1 || !s.Fail(r, "Provider unavailable") || s.Error() != "Provider unavailable" {
		t.Fatal("failure/retry identity lost")
	}
	r = begin(t, &s)
	if err := s.Resolve(r, comparison(t, r.Text, "")); err != nil {
		t.Fatal(err)
	}
	previous := s.Proposal()
	if !s.EditInstruction() {
		t.Fatal("could not return to the current instruction")
	}
	if _, err := s.Accept("前 正文 后"); err == nil {
		t.Fatal("instruction editing bypassed explicit review")
	}
	r = begin(t, &s)
	s.Preview(r, comparison(t, r.Text, "new partial"))
	s.Stop()
	if s.Phase() != inlineedit.Review || s.Proposal() != previous {
		t.Fatal("stop did not restore completed result")
	}
	change, err := s.Accept("前 正文 后")
	if err != nil || change.After != "前  后" {
		t.Fatal("empty replacement was not an accepted deletion")
	}
}

func TestInvalidSelectionAndMismatchedProposal(t *testing.T) {
	var s inlineedit.State
	for _, input := range []struct {
		text       string
		start, end int
	}{{"\xff", 0, 1}, {"abc", -1, 1}, {"abc", 1, 1}, {"abc", 0, 4}, {strings.Repeat("x", (256<<10)+1), 0, 1}} {
		if s.Select(input.text, inlineedit.Selection{Start: input.start, End: input.end}) == nil {
			t.Fatal("invalid source selection accepted")
		}
	}
	selectText(t, &s, "abc", 0, 1)
	r := begin(t, &s)
	if err := s.Resolve(r, comparison(t, "different source", "new")); err == nil || s.Phase() != inlineedit.Failed {
		t.Fatal("unrelated comparison was accepted")
	}
	selectText(t, &s, "abc", 1, 2)
	if s.Instruction != "Rewrite clearly" || s.Proposal() != nil || s.Error() != "" {
		t.Fatal("new selection retained an old proposal or error")
	}
}

func TestProposalPreservesDocumentCapacity(t *testing.T) {
	var s inlineedit.State
	document := strings.Repeat("x", 256<<10)
	selectText(t, &s, document, len(document)-1, len(document))
	r := begin(t, &s)
	if err := s.Resolve(r, comparison(t, r.Text, "xx")); err == nil || s.Phase() != inlineedit.Failed || s.Proposal() != nil {
		t.Fatal("proposal escaped the supported document capacity")
	}
	r = begin(t, &s)
	if err := s.Resolve(r, comparison(t, r.Text, "")); err != nil {
		t.Fatal(err)
	}
	change, err := s.Accept(document)
	if err != nil || len(change.After) != len(document)-1 {
		t.Fatal("capacity failure did not retain the original source for retry")
	}
}

func TestNativePromptPreviewStopAndAccept(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var s inlineedit.State
		text := "我们明天发布新版。"
		selectText(t, &s, text, 2, 4)
		var requests, canceled []inlineedit.Request
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(340).Padding(12).Children(func() {
				inlineedit.View(c.Key("edit"), &s, inlineedit.Options{Text: text, Embedded: true,
					OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
					OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
					OnAccept:  func(change inlineedit.Change) { text = change.After },
				})
			})
		}, 390, 600)
		tt.SetLocale("en")
		if !tt.HasText(text) {
			t.Fatal("document lost continuous native text flow")
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		if len(requests) != 1 || s.Phase() != inlineedit.Generating || s.Instruction == "Rewrite clearly" {
			t.Fatal("preset did not replace instruction and start work")
		}
		r := requests[0]
		if err := s.Preview(r, comparison(t, r.Text, "下")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText(text) || !tt.HasText("下") || tt.HasText("我们明天下发布新版。") || tt.HasText("Accept") {
			t.Fatal("partial review flow is wrong")
		}
		if err := tt.Click("Stop"); err != nil {
			t.Fatal(err)
		}
		if len(canceled) != 1 || s.Phase() != inlineedit.Prompt || !tt.HasText(text) {
			t.Fatal("stop did not restore original flow")
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		r = requests[1]
		if err := s.Resolve(r, comparison(t, r.Text, "下周")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.HasText("我们明天下周发布新版。") {
			t.Fatal("proposal is not inline with its document")
		}
		if _, ok := tt.AccessByRole(ui.RoleInsertion, "下周"); !ok {
			t.Fatal("proposal lost native insertion semantics")
		}
		if err := tt.Click("Accept"); err != nil {
			t.Fatal(err)
		}
		if text != "我们下周发布新版。" || s.Phase() != inlineedit.Idle || !tt.HasText(text) {
			t.Fatal("accept did not update original document")
		}
	}
}

func TestExternalDocumentChangeCancelsOnlyOriginalRequest(t *testing.T) {
	var s inlineedit.State
	text := "same same"
	selectText(t, &s, text, 5, 9)
	r := begin(t, &s)
	cancels := 0
	tt := ui.NewTester(func(c *ui.Context) {
		inlineedit.View(c, &s, inlineedit.Options{Text: text, Embedded: true, OnCancel: func(got inlineedit.Request) {
			if got.ID != r.ID {
				t.Fatal("canceled unrelated request")
			}
			cancels++
		}})
	}, 390, 500)
	text = "new authoritative source"
	tt.Frame()
	tt.Frame()
	if cancels != 1 || s.Phase() != inlineedit.Idle || !tt.HasText(text) {
		t.Fatal("source replacement retained stale interaction")
	}
	if err := s.Resolve(r, comparison(t, r.Text, "late")); !errors.Is(err, inlineedit.ErrStaleRequest) {
		t.Fatal("replaced document received an old reply")
	}
}

func TestStreamKeepsReferenceAndLayoutStable(t *testing.T) {
	for _, systemReduced := range []bool{false, true} {
		var s inlineedit.State
		const document = "A complete sentence that stays in place."
		selectText(t, &s, document, 0, len(document))
		request := begin(t, &s)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			ui.Column(c).Width(340).Children(func() {
				inlineedit.View(c.Key("edit"), &s, inlineedit.Options{Text: document, Embedded: true, ReduceMotion: !systemReduced})
				ui.Text(c, "Following content")
			})
		}, 390, 620)
		tt.SetLocale("en")
		if systemReduced {
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		}
		before, _ := tt.Find("Following content")
		for _, partial := range []string{"New", strings.Repeat("New streamed words. ", 80)} {
			if err := s.Preview(request, comparison(t, document, partial)); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			after, _ := tt.Find("Following content")
			if !tt.HasText(document) || before.Y != after.Y || tt.HasText("Accept") {
				t.Fatalf("partial result moved or replaced the stable reference: %v -> %v", before, after)
			}
		}
		count := builds
		tt.Advance(time.Second)
		if builds != count || tt.FramePending() {
			t.Fatal("reduced-motion generation kept scheduling frames")
		}
		s.Stop()
		request = begin(t, &s)
		proposal := comparison(t, document, "A clear final sentence.")
		if err := s.Resolve(request, proposal); err != nil {
			t.Fatal(err)
		}
		var combined strings.Builder
		for _, segment := range proposal.Segments() {
			combined.WriteString(segment.Text)
		}
		tt.Frame()
		begin(t, &s)
		tt.Frame()
		if !tt.HasText(combined.String()) {
			t.Fatal("retry removed the previous completed proposal")
		}
	}
}
