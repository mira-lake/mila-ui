package inlineedit_test

import (
	"bytes"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/inlineedit"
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
	s.SetInstruction("Rewrite clearly")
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
	if !ok || canceled.ID != r.ID || s.Phase() != inlineedit.Prompt || s.Instruction() != "Rewrite clearly" {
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
	if s.Instruction() != "Rewrite clearly" || s.Proposal() != nil || s.Error() != "" {
		t.Fatal("new selection retained an old proposal or error")
	}
}

func TestProposalPreservesDocumentCapacity(t *testing.T) {
	var s inlineedit.State
	document := strings.Repeat("x", 256<<10)
	selectText(t, &s, document, len(document)-1, len(document))
	r := begin(t, &s)
	if err := s.Resolve(r, comparison(t, r.Text, "xx")); err == nil || s.Phase() != inlineedit.Failed || s.Proposal() != nil || s.Error() != "" {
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
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		var s inlineedit.State
		text := "我们明天发布新版。"
		source := ui.NewSignal(text)
		selectText(t, &s, text, 2, 4)
		var requests, canceled []inlineedit.Request
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(340)).Style(st.Padding(12)).Children(func() {
				inlineedit.View(&s, source, inlineedit.Options{Embedded: true,
					OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
					OnCancel:  func(r inlineedit.Request) { canceled = append(canceled, r) },
					OnAccept:  func(change inlineedit.Change) { text = change.After; source.Set(text) },
				})
			})
		}, testkit.WithSize(390, 600), testkit.WithMode(mode)).Tester
		tt.SetLocale("en")
		if !tt.HasText(text) {
			t.Fatal("document lost continuous native text flow")
		}
		if err := tt.Click("Make shorter"); err != nil {
			t.Fatal(err)
		}
		if len(requests) != 1 || s.Phase() != inlineedit.Generating || s.Instruction() == "Rewrite clearly" {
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
		add, inserted := tt.AccessByRole(ui.RoleInsertion, "下周")
		del, deleted := tt.AccessByRole(ui.RoleDeletion, "明天")
		if !inserted || !deleted || del.Bounds.W <= 0 || add.Bounds.W <= 0 || del.Bounds.X+del.Bounds.W > add.Bounds.X+.5 {
			t.Fatalf("incorrect inline change ranges: %v %v", del, add)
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
	source := ui.NewSignal(text)
	selectText(t, &s, text, 5, 9)
	r := begin(t, &s)
	cancels := 0
	tt := testkit.New(t, func() {
		inlineedit.View(&s, source, inlineedit.Options{Embedded: true, OnCancel: func(got inlineedit.Request) {
			if got.ID != r.ID {
				t.Fatal("canceled unrelated request")
			}
			cancels++
		}})
	}, testkit.WithSize(390, 500)).Tester
	text = "new authoritative source"
	source.Set(text)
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
		tt := testkit.New(t, func() {
			builds++
			ui.Column().Style(st.Width(340)).Children(func() {
				inlineedit.View(&s, document, inlineedit.Options{Embedded: true})
				ui.Text("Following content")
			})
		}, testkit.WithSize(390, 620), testkit.WithReduceMotion(!systemReduced)).Tester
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
		if builds != count || (tt.FrameRequested() || tt.Animating()) {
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

func TestBarPlacementBelowAboveAndAuto(t *testing.T) {
	if inlineedit.PlacementBelow != 0 || inlineedit.PlacementAbove != 1 || inlineedit.PlacementAuto != 2 {
		t.Fatalf("BarPlacement enum values changed: Below=%d Above=%d Auto=%d",
			inlineedit.PlacementBelow, inlineedit.PlacementAbove, inlineedit.PlacementAuto)
	}
	const doc = "Selected phrase in a short paragraph."
	for _, tc := range []struct {
		name      string
		placement inlineedit.BarPlacement
		topPad    float32
		wantAbove bool
	}{
		{"zero default prefers below near top", 0, 20, false},
		{"zero default stays below when both sides fit even if above is taller", 0, 290, false},
		{"zero default flips above when space below cannot fit", 0, 440, true},
		{"explicit below", inlineedit.PlacementBelow, 240, false},
		{"explicit above", inlineedit.PlacementAbove, 240, true},
		{"auto stays below near top", inlineedit.PlacementAuto, 20, false},
		{"auto stays below when both sides fit even if above is taller", inlineedit.PlacementAuto, 290, false},
		{"auto flips above when space below cannot fit", inlineedit.PlacementAuto, 440, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s inlineedit.State
			selectText(t, &s, doc, 0, 8)
			tt := testkit.New(t, func() {
				ui.Column().Style(st.Width(420)).Style(st.Padding(tc.topPad, 16, 16, 16)).Children(func() {
					inlineedit.View(&s, doc, inlineedit.Options{
						Placement: tc.placement,
						OnRequest: func(inlineedit.Request) {},
					})
				})
			}, testkit.WithSize(480, 560), testkit.WithReduceMotion(true)).Tester
			tt.SetLocale("en")
			tt.Frame()
			anchor, ok := tt.Find(doc)
			if !ok {
				t.Fatal("missing selected prose")
			}
			popup, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				// Fallback to a bar control when popup has no explicit name.
				heading, ok2 := tt.Find("Ask AI")
				if !ok2 {
					t.Fatal("missing floating bar")
				}
				popup.Bounds = heading
			}
			if tc.wantAbove && popup.Bounds.Y >= anchor.Y {
				t.Fatalf("expected bar above anchor: bar=%+v anchor=%+v", popup.Bounds, anchor)
			}
			if !tc.wantAbove && popup.Bounds.Y < anchor.Y {
				t.Fatalf("expected bar below anchor: bar=%+v anchor=%+v", popup.Bounds, anchor)
			}
		})
	}
}

func TestMultilineSelectionAnchorFixedToFirstLineStart(t *testing.T) {
	const doc = "We are really excited to announce that the new reports will gradually become available to all teams next week."
	start := strings.Index(doc, "the new reports")
	singleEnd := start + len("the new reports")
	multiEnd := start + len("the new reports will gradually become available to all teams")

	openPopupX := func(sel inlineedit.Selection, resolveLonger bool) float32 {
		t.Helper()
		var s inlineedit.State
		selectText(t, &s, doc, sel.Start, sel.End)
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(520), st.Padding(20)).Children(func() {
				inlineedit.View(&s, doc, inlineedit.Options{
					Placement: inlineedit.PlacementBelow,
					OnRequest: func(inlineedit.Request) {},
				})
			})
		}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		if resolveLonger {
			s.SetInstruction("Expand")
			req, err := s.Begin()
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Resolve(req, comparison(t, doc[sel.Start:sel.End], "the updated quarterly reports that wrap onto a second line")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Frame()
		}
		popup, ok := tt.AccessByRole(ui.RolePopup, "")
		if !ok {
			t.Fatal("missing floating bar popup")
		}
		return popup.Bounds.X
	}

	singleX := openPopupX(inlineedit.Selection{Start: start, End: singleEnd}, false)
	multiX := openPopupX(inlineedit.Selection{Start: start, End: multiEnd}, false)
	diffWrapX := openPopupX(inlineedit.Selection{Start: start, End: singleEnd}, true)

	if singleX <= 40 {
		t.Fatalf("expected mid-line selection anchor well right of left margin, got x=%.1f", singleX)
	}
	if diff := multiX - singleX; diff < -2 || diff > 2 {
		t.Fatalf("multiline selection anchor jumped horizontally from first-line start: singleX=%.1f multiX=%.1f", singleX, multiX)
	}
	if diff := diffWrapX - singleX; diff < -2 || diff > 2 {
		t.Fatalf("wrapped review diff anchor jumped horizontally from first-line start: singleX=%.1f diffWrapX=%.1f", singleX, diffWrapX)
	}
}

func TestMultilineSelectionAnchorRTLAndMixedBidi(t *testing.T) {
	for _, tc := range []struct {
		name      string
		doc       string
		needle    string
		multiNeed string
	}{
		{
			name:      "RTL Arabic multiline",
			doc:       "مرحبا بكم جميعا في إطلاق تقارير الأداء الجديدة التي ستصبح متاحة تدريجيا لكل الفرق خلال الأسبوع القادم بإذن الله.",
			needle:    "تقارير الأداء",
			multiNeed: "تقارير الأداء الجديدة التي ستصبح متاحة تدريجيا لكل الفرق خلال الأسبوع",
		},
		{
			name:      "Mixed RTL and LTR bidi multiline",
			doc:       "مرحبا بكم في Mila UI تقارير الأداء الجديدة version 2.0 التي ستصبح متاحة لكل الفرق خلال الأسبوع القادم.",
			needle:    "تقارير الأداء",
			multiNeed: "تقارير الأداء الجديدة version 2.0 التي ستصبح متاحة لكل الفرق خلال",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			startByte := strings.Index(tc.doc, tc.needle)
			if startByte < 0 {
				t.Fatal("missing needle in doc")
			}
			start := utf8.RuneCountInString(tc.doc[:startByte])
			singleEnd := start + utf8.RuneCountInString(tc.needle)
			multiEnd := start + utf8.RuneCountInString(tc.multiNeed)

			openPopupRight := func(sel inlineedit.Selection) float32 {
				t.Helper()
				var s inlineedit.State
				selectText(t, &s, tc.doc, sel.Start, sel.End)
				tt := testkit.New(t, func() {
					ui.Column().Style(st.Width(520), st.Padding(20)).Children(func() {
						inlineedit.View(&s, tc.doc, inlineedit.Options{
							Placement: inlineedit.PlacementBelow,
							OnRequest: func(inlineedit.Request) {},
						})
					})
				}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true)).Tester
				tt.SetDirection(ui.RightToLeft)
				tt.SetLocale("en")
				tt.Frame()
				tt.Frame()
				popup, ok := tt.AccessByRole(ui.RolePopup, "")
				if !ok {
					t.Fatal("missing floating bar popup")
				}
				return popup.Bounds.X + popup.Bounds.W
			}

			singleRight := openPopupRight(inlineedit.Selection{Start: start, End: singleEnd})
			multiRight := openPopupRight(inlineedit.Selection{Start: start, End: multiEnd})
			// In a 520-DIP RTL column at padding 20, the right edge of the column is ~540.
			// A mid-first-line RTL selection starts well past x=460; mis-anchoring to the left
			// edge clamps the 420-DIP popup at x=8 (right=428).
			if singleRight < 455 {
				t.Fatalf("expected RTL first-line selection anchor on right side (>455), got right=%.1f (mis-anchored to left)", singleRight)
			}
			if diff := multiRight - singleRight; diff < -2 || diff > 2 {
				t.Fatalf("RTL multiline selection anchor jumped horizontally: singleRight=%.1f multiRight=%.1f", singleRight, multiRight)
			}
		})
	}
}

func TestDeletionLabelsSelectedRange(t *testing.T) {
	const doc = "Keep this sentence."
	for _, tc := range []struct{ locale, override, label string }{
		{"en", "", "Delete selection"},
		{"zh-Hans", "", "删除所选内容"},
		{"en", "Apply change", "Apply change"},
	} {
		var state inlineedit.State
		var accepted inlineedit.Change
		tt := testkit.New(t, func() {
			inlineedit.View(&state, doc, inlineedit.Options{
				Embedded: true,
				Labels:   inlineedit.Labels{Accept: tc.override},
				OnAccept: func(c inlineedit.Change) { accepted = c },
			})
		}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
		tt.SetLocale(tc.locale)
		selectText(t, &state, doc, 5, 10)
		req := begin(t, &state)
		if err := state.Resolve(req, comparison(t, req.Text, "")); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click(tc.label); err != nil {
			t.Fatal(err)
		}
		if accepted.Before != doc || accepted.After != "Keep sentence." {
			t.Fatalf("%s changed the wrong range: %+v", tc.label, accepted)
		}
	}
}

func TestUnchangedReviewPromotesRetryAndKeepsSelectionHighlight(t *testing.T) {
	const doc = "Keep this exact sentence."
	var s inlineedit.State
	var requests []inlineedit.Request
	tt := testkit.New(t, func() {
		ui.Column().Style(st.Width(360)).Style(st.Padding(12)).Children(func() {
			inlineedit.View(&s, doc, inlineedit.Options{
				Embedded:  true,
				OnRequest: func(r inlineedit.Request) { requests = append(requests, r) },
				OnAccept:  func(inlineedit.Change) {},
			})
		})
	}, testkit.WithSize(400, 520), testkit.WithReduceMotion(true)).Tester
	tt.SetLocale("en")
	idlePix := bytes.Clone(tt.Image().Pix)

	selectText(t, &s, doc, 5, 15)
	r := begin(t, &s)
	tt.Frame()
	if err := s.Resolve(r, comparison(t, r.Text, r.Text)); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("The result matches the original") {
		t.Fatal("unchanged review status missing")
	}
	if !tt.Focused("Try again") || tt.Focused("Accept") {
		t.Fatal("unchanged review should focus Retry rather than Accept")
	}
	// Prose top band must retain the selection surface highlight.
	prose, ok := tt.Find(doc)
	if !ok {
		t.Fatal("missing prose in unchanged review")
	}
	reviewPix := tt.Image().Pix
	rowStride := tt.Image().Stride
	y0, y1 := max(0, int(prose.Y)), min(tt.Image().Bounds().Dy(), int(prose.Y+prose.H))
	if bytes.Equal(idlePix[y0*rowStride:y1*rowStride], reviewPix[y0*rowStride:y1*rowStride]) {
		t.Fatal("unchanged review lost the selection highlight anchor in prose")
	}
	tt.Key(0, ui.KeyEnter)
	if len(requests) != 1 || s.Phase() != inlineedit.Generating {
		t.Fatalf("focused Retry did not start a new attempt: requests=%d phase=%v", len(requests), s.Phase())
	}
}

func TestRangeLayoutCachesAnchorAndSkipsEmbedded(t *testing.T) {
	// Build a ~48 KiB prose document so repeated uncached rich-text shaping
	// would allocate megabytes across repeated relayout passes.
	const sentence = "We are gradually rolling out the updated quarterly performance reports to every regional team next week. "
	doc := strings.Repeat(sentence, 450)
	start := strings.Index(doc, "the updated quarterly")
	end := start + len("the updated quarterly performance reports")

	measureRelayoutAlloc := func(embedded bool) uint64 {
		t.Helper()
		var s inlineedit.State
		selectText(t, &s, doc, start, end)
		nudge := ui.NewSignal(float32(0))
		tt := testkit.New(t, func() {
			ui.Column().Style(st.Width(520), st.Padding(16)).Children(func() {
				ui.Box().Style(st.Height(nudge.Get))
				inlineedit.View(&s, doc, inlineedit.Options{
					Embedded:  embedded,
					Placement: inlineedit.PlacementBelow,
					OnRequest: func(inlineedit.Request) {},
				})
			})
		}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true)).Tester
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		for i := range 30 {
			nudge.Set(float32(i % 2))
			tt.Frame()
		}
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}

	embeddedBytes := measureRelayoutAlloc(true)
	floatingBytes := measureRelayoutAlloc(false)
	// Uncached shaping on a 48 KiB document over 30 relayouts allocates tens of MiB.
	const limit = 8 << 20
	if embeddedBytes > limit {
		t.Fatalf("Embedded mode allocated %d bytes over 30 relayouts (limit %d); expected anchor shaping skipped", embeddedBytes, limit)
	}
	if floatingBytes > limit {
		t.Fatalf("Floating mode allocated %d bytes over 30 relayouts (limit %d); expected rangeLayout anchor cache hit", floatingBytes, limit)
	}
}

func BenchmarkFloatingReviewResize(b *testing.B) {
	ui.TakeTurn(b)
	const original = "old phrase"
	doc := original + strings.Repeat(" Text after the selection.", 120)
	var state inlineedit.State
	if err := state.Select(doc, inlineedit.Selection{End: len(original)}); err != nil {
		b.Fatal(err)
	}
	state.SetInstruction("Rewrite")
	request, err := state.Begin()
	if err != nil {
		b.Fatal(err)
	}
	cmp, err := textdiff.Compare(original, "new phrase", textdiff.Words)
	if err != nil {
		b.Fatal(err)
	}
	if err := state.Resolve(request, cmp); err != nil {
		b.Fatal(err)
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(st.Width(st.Fill)).Children(func() {
			inlineedit.View(&state, doc, inlineedit.Options{OnRequest: func(inlineedit.Request) {}})
		})
	}, 640, 480)
	defer tt.Close()
	tt.SetReduceMotion(true)
	tt.Frame()
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		tt.Resize(641+float32(i%64), 480)
		i++
	}
}
