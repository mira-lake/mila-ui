package tableofcontents_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

func TestKeyboardRevealPreservedAcrossReadingActiveChange(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Chapter")
	readingSig := ui.NewSignal(tableofcontents.Reading{Y: 0, Max: 1900, Height: 100, ActiveID: items[0].ID})

	h := testkit.New(t, func() {
		tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{
			Height: 112,
		})
	}, testkit.WithSize(280, 250))
	h.SettleFrames(2)

	if err := h.Focus(items[0].Label); err != nil {
		t.Fatal(err)
	}
	// Trigger smooth keyboard glide down to the last chapter.
	h.Key(0, ui.KeyEnd)
	h.Advance(24 * time.Millisecond)

	// While keyboard glide is in flight, reading progress switches to another heading near the top.
	readingSig.Set(tableofcontents.Reading{Y: 200, Max: 1900, Height: 100, ActiveID: items[2].ID})
	h.Frame()
	h.Advance(2 * time.Second)

	lastRow := directoryButton(t, h, items[19].Label)
	if !h.Focused(items[19].Label) {
		t.Fatal("keyboard focus left the target heading")
	}
	if !directoryRowVisible(h, lastRow) {
		t.Fatalf("reading update hijacked in-flight keyboard reveal; target row %q left viewport: %+v", items[19].Label, lastRow.Bounds)
	}
}

func TestOverlappingMountCleanupDoesNotClearNewMountScrollCallback(t *testing.T) {
	var state tableofcontents.State
	items := chapters("Section")
	showFirst := ui.NewSignal(true)
	showSecond := ui.NewSignal(false)
	readingSig := ui.NewSignal(tableofcontents.Reading{Y: 0, Max: 1900, Height: 100})

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Show(showFirst.Get, func() {
				ui.Box().Style(s.Width(180)).Children(func() {
					tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{Height: 112})
				})
			})
			ui.Show(showSecond.Get, func() {
				ui.Box().Style(s.Width(180)).Children(func() {
					tableofcontents.Navigation(&state, items, readingSig.Get, tableofcontents.Options{Height: 112})
				})
			})
		})
	}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	// Mount second instance while first is still mounted, then unmount first.
	showSecond.Set(true)
	h.Frame()
	showFirst.Set(false)
	h.Frame()

	// Second instance must still reveal headings cleanly without panicking or losing scroll callback.
	readingSig.Set(tableofcontents.Reading{Y: 1900, Max: 1900, Height: 100, ActiveID: items[19].ID})
	h.SettleFrames(3)
	row := directoryButton(t, h, items[19].Label)
	if !directoryRowVisible(h, row) {
		t.Fatalf("second mount failed to reveal active heading after first mount cleaned up: %+v", row.Bounds)
	}
}

func TestProgressNormalizesInvalidReadingMetrics(t *testing.T) {
	items := []tableofcontents.Item{
		{ID: "a", Position: 0},
		{ID: "b", Position: 150},
		{ID: "c", Position: 450},
	}

	// Negative Max must not produce blend > 1 or overshoot past Height.
	idx, frac := tableofcontents.Progress(items, tableofcontents.Reading{Y: 0, Max: -100, Height: 400, Offset: 0})
	if idx == 2 {
		t.Fatalf("negative Max overshot into heading c at Position=450: got idx=%d frac=%v", idx, frac)
	}
	if math.IsNaN(float64(frac)) || frac < 0 || frac > 1 {
		t.Fatalf("negative Max produced invalid frac=%v", frac)
	}

	// Offset > Height must not project reading position past viewport height at Y=0.
	idx, frac = tableofcontents.Progress(items, tableofcontents.Reading{Y: 0, Max: 500, Height: 100, Offset: 300})
	if idx != 0 {
		t.Fatalf("Offset > Height at Y=0 jumped past heading a: got idx=%d frac=%v", idx, frac)
	}
	if math.IsNaN(float64(frac)) || frac < 0 || frac > 1 {
		t.Fatalf("Offset > Height produced invalid frac=%v", frac)
	}

	// Non-finite metrics must remain safe and return finite fraction in [0, 1].
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	for _, r := range []tableofcontents.Reading{
		{Y: nan, Max: 500, Height: 200, Offset: 20},
		{Y: 100, Max: nan, Height: 200, Offset: 20},
		{Y: 100, Max: 500, Height: nan, Offset: 20},
		{Y: 100, Max: 500, Height: 200, Offset: nan},
		{Y: posInf, Max: posInf, Height: posInf, Offset: posInf},
		{Y: negInf, Max: negInf, Height: negInf, Offset: negInf},
	} {
		idx, frac = tableofcontents.Progress(items, r)
		if idx < -1 || idx >= len(items) || math.IsNaN(float64(frac)) || math.IsInf(float64(frac), 0) || frac < 0 || frac > 1 {
			t.Fatalf("non-finite reading %+v produced invalid (%d, %v)", r, idx, frac)
		}
	}
}

func longChapters(n int) []tableofcontents.Item {
	items := make([]tableofcontents.Item, n)
	for i := range items {
		label := fmt.Sprintf("Chapter %02d", i)
		items[i] = tableofcontents.Item{
			ID:       label,
			Label:    label,
			Level:    1 + i%3,
			Position: float32(i * 100),
		}
	}
	return items
}

func BenchmarkTableOfContentsReadingUpdate(b *testing.B) {
	ui.TakeTurn(b)
	var state tableofcontents.State
	items := longChapters(60)
	reading := ui.NewSignal(tableofcontents.Reading{Y: 200, Max: 5900, Height: 300})
	tt := ui.NewTester(func() {
		tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{Height: 240})
	}, 260, 300)
	b.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		// Oscillate within section 2 (Positions 200..300) as continuous scrolling does.
		y := float32(210 + (i % 70))
		reading.Set(tableofcontents.Reading{Y: y, Max: 5900, Height: 300})
		tt.Frame()
	}
}

func BenchmarkTableOfContentsGlideFrame(b *testing.B) {
	ui.TakeTurn(b)
	var state tableofcontents.State
	items := longChapters(60)
	reading := ui.NewSignal(tableofcontents.Reading{Y: 0, Max: 5900, Height: 300})
	tt := ui.NewTester(func() {
		tableofcontents.Navigation(&state, items, reading.Get, tableofcontents.Options{Height: 240})
	}, 260, 300)
	b.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%20 == 0 {
			if (i/20)%2 == 0 {
				reading.Set(tableofcontents.Reading{Y: 5800, Max: 5900, Height: 300})
			} else {
				reading.Set(tableofcontents.Reading{Y: 0, Max: 5900, Height: 300})
			}
		}
		tt.Advance(16 * time.Millisecond)
	}
}
