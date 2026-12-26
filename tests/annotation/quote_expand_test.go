package annotation_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

func TestReviewExpandQuoteButtonFollowsActualTruncationWithoutJitter(t *testing.T) {
	const shortQuote = "Keep the existing workflow and notify teams early."
	const longQuote = "Start by documenting every rollout milestone, compatibility constraint, and rollback verification step so downstream teams can schedule their migration window without unexpected regressions across shared release channels."

	d, err := annotation.NewDocument("quote-truncation", "v1", []annotation.Paragraph{
		{ID: "short", Spans: []ui.Span{{Text: shortQuote}}},
		{ID: "long", Spans: []ui.Span{{Text: longQuote}}},
	})
	if err != nil {
		t.Fatal(err)
	}

	var st annotation.State
	st.Reset(d)
	if _, err := st.Add(selected("short", 0, len([]rune(shortQuote))), "Short note"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Add(selected("long", 0, len([]rune(longQuote))), "Long note"); err != nil {
		t.Fatal(err)
	}

	colW := ui.NewSignal[float32](960)
	readOnly := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(colW.Get), s.Padding(12)).Children(func() {
			annotation.Review(&st, d, annotation.ReviewOptions{
				ReadOnly: readOnly.Get,
			})
		})
	}, testkit.WithSize(1020, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	countButtons := func(label string) int {
		count := 0
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && n.Name == label && !n.Offscreen {
				count++
			}
		}
		return count
	}

	// At wide width neither quote overflows two lines, so no expand button should be shown.
	if got := countButtons("Show full quote"); got != 0 {
		t.Fatalf("wide review showed %d expand buttons when no quote is truncated", got)
	}
	tt.AssertZeroIdleRepaints(6)

	// Narrow the column so the long quote overflows two lines while the short quote still fits.
	colW.Set(320)
	tt.Frame()
	tt.Frame()
	if got := countButtons("Show full quote"); got != 1 {
		t.Fatalf("narrow review should show expand button only for the truncated quote: got %d", got)
	}
	tt.AssertZeroIdleRepaints(6)

	// Expanding toggles to "Collapse quote" and widening past truncation hides the button cleanly.
	if err := tt.Click("Show full quote"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if countButtons("Collapse quote") != 1 || countButtons("Show full quote") != 0 {
		t.Fatalf("clicking expand did not switch to Collapse quote: expand=%d collapse=%d",
			countButtons("Show full quote"), countButtons("Collapse quote"))
	}
	colW.Set(960)
	tt.Frame()
	tt.Frame()
	if countButtons("Collapse quote") != 0 || countButtons("Show full quote") != 0 {
		t.Fatalf("widening expanded quote did not hide expand/collapse control: expand=%d collapse=%d",
			countButtons("Show full quote"), countButtons("Collapse quote"))
	}
	tt.AssertZeroIdleRepaints(6)

	// Reset to collapsed at narrow width and sweep width across the exact 2-line boundary in both directions.
	colW.Set(320)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Collapse quote"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// Find the boundary width where the long quote transitions between truncated and untruncated.
	var lastTruncated, firstUntruncated float32
	for w := float32(320); w <= 960; w += 20 {
		colW.Set(w)
		tt.Frame()
		tt.Frame()
		if countButtons("Show full quote") == 1 {
			lastTruncated = w
		} else {
			firstUntruncated = w
			break
		}
	}
	if lastTruncated == 0 || firstUntruncated == 0 {
		t.Fatalf("failed to bracket truncation boundary: lastTruncated=%.0f firstUntruncated=%.0f", lastTruncated, firstUntruncated)
	}

	// Sweep finely across [lastTruncated-40, firstUntruncated+40] (wider than the 36 DIP button+gap slot)
	// in both shrinking and growing directions, checking monotonic single transition and zero oscillation.
	lo := max(float32(220), lastTruncated-40)
	hi := min(float32(960), firstUntruncated+40)

	sweep := func(dir string, start, end, step float32) {
		t.Helper()
		transitions := 0
		prev := -1
		for w := start; (step > 0 && w <= end) || (step < 0 && w >= end); w += step {
			colW.Set(w)
			tt.Frame()
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("%s width=%.1f: layout did not settle (oscillation)", dir, w)
			}
			tt.AssertZeroIdleRepaints(4)
			got := countButtons("Show full quote")
			if got != 0 && got != 1 {
				t.Fatalf("%s width=%.1f: unexpected expand button count %d", dir, w, got)
			}
			if prev >= 0 && got != prev {
				transitions++
			}
			prev = got
		}
		if transitions != 1 {
			t.Fatalf("%s sweep [%.0f..%.0f] had %d expand-button transitions, want exactly 1", dir, lo, hi, transitions)
		}
	}

	sweep("grow", lo, hi, 2)
	sweep("shrink", hi, lo, -2)

	// ReadOnly removes the delete button, freeing width; verify clean settling at the boundary.
	colW.Set(lastTruncated)
	tt.Frame()
	tt.Frame()
	readOnly.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("ReadOnly transition did not settle")
	}
	tt.AssertZeroIdleRepaints(4)
}

func TestHistoricalShortQuoteOmitsExpandButton(t *testing.T) {
	d1 := document(t, "v1")
	d2 := document(t, "v2")
	var st annotation.State
	st.Reset(d1)
	if _, err := st.Add(selected("first", 0, 10), "Short historical note"); err != nil {
		t.Fatal(err)
	}
	tt := testkit.New(t, func() {
		annotation.Review(&st, d2, annotation.ReviewOptions{})
	}, testkit.WithSize(390, 900), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessNamed("Original quote"); !ok {
		t.Fatal("missing historical quote group")
	}
	if _, ok := tt.Find("Show full quote"); ok {
		t.Fatal("untruncated historical quote must not show expand button")
	}
}
