package meter_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func usageMotionSegments() []meterui.UsageSegment {
	return []meterui.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4, Color: meterui.UsageColor(nil, 0)},
		{ID: "cache", Label: "Cache", Value: 2, Color: meterui.UsageColor(nil, 1)},
	}
}

func usageMotionOptions() meterui.UsageMeterOptions {
	segs := usageMotionSegments()
	return meterui.UsageMeterOptions{
		Label:    prop.Str("Storage"),
		Unit:     prop.Str("GB"),
		Segments: func() []meterui.UsageSegment { return segs },
	}
}

func TestUsageMeterGuttersHoverAndPaintOnlyMotion(t *testing.T) {
	for _, width := range []int{210, 460} {
		for _, dark := range []bool{false, true} {
			mode := theme.AppearanceLight
			if dark {
				mode = theme.AppearanceDark
			}
			options := usageMotionOptions()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(float32(width)), s.Padding(12)).Children(func() { meterui.UsageMeter(6.0, 10.0, options) })
			}, testkit.WithSize(700, 600), testkit.WithMode(mode))
			tt := h.Tester
			tt.Advance(time.Second)
			mNode, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
			if !ok {
				t.Fatal("missing total meter metadata")
			}
			b := mNode.Bounds
			boundary := b.X + b.W*.4
			y := b.Y + b.H/2
			before := tt.Image()
			if testkit.UsagePixel(before, boundary-1, y) == testkit.UsagePixel(before, boundary-4, y) {
				t.Fatal("two-pixel gutter is missing at the measured boundary")
			}
			legend, ok := tt.Find("Documents, 4.0 GB")
			if !ok {
				t.Fatal("missing native category inspection control")
			}
			tt.MoveTo(ui.Point{X: legend.X + legend.W/2, Y: legend.Y + legend.H/2})
			if !tt.HasText("Documents · 占额度 40.0%") || !tt.HasText("4.0 GB") {
				t.Fatal("legend hover did not switch the headline to its category")
			}
			beforeStats := tt.Stats()
			tt.Advance(60 * time.Millisecond)
			middle := tt.Image()
			afterStats := tt.Stats()
			if afterStats.Made != beforeStats.Made || afterStats.Measured != beforeStats.Measured {
				t.Fatalf("paint-only inspection mutated elements or layout: Made=%d Measured=%d", afterStats.Made-beforeStats.Made, afterStats.Measured-beforeStats.Measured)
			}
			tt.Advance(time.Second)
			after := tt.Image()
			if testkit.UsagePixel(before, b.X+b.W*.5, y) == testkit.UsagePixel(after, b.X+b.W*.5, y) {
				t.Fatal("unrelated category did not dim")
			}
			if testkit.UsagePixel(before, b.X+b.W*.2, y) != testkit.UsagePixel(after, b.X+b.W*.2, y) {
				t.Fatal("active category lost its actual color")
			}
			if bytes.Equal(testkit.UsageImageBytes(t, middle), testkit.UsageImageBytes(t, after)) {
				t.Fatal("hover has no intermediate animation frame")
			}
			if width == 460 && !dark {
				testkit.UsageEvidence(t, "idle", before)
				testkit.UsageEvidence(t, "hover-middle", middle)
				testkit.UsageEvidence(t, "hover-settled", after)
			}
			tt.MoveTo(ui.Point{X: b.X + b.W*.5, Y: y})
			if !tt.HasText("Cache · 占额度 20.0%") {
				t.Fatal("track hover did not inspect its original category")
			}
			tt.MoveTo(ui.Point{X: 699, Y: 599})
			tt.Advance(time.Second)
			if !tt.HasText("60.0% 已使用") {
				t.Fatal("leaving the unpinned meter did not restore total usage")
			}
			settledStats := tt.Stats()
			tt.Advance(time.Second)
			postStats := tt.Stats()
			if postStats.Made != settledStats.Made || testkit.HasPendingWork(tt) {
				t.Fatal("settled meter keeps scheduling frames")
			}
		}
	}
}

func TestUsageMeterPinNativeKeysAndStableID(t *testing.T) {
	base := usageMotionOptions()
	segs := ui.NewSignalFunc(usageMotionSegments(), nil)
	base.Segments = segs.Get
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(460)).Children(func() { meterui.UsageMeter(6.0, 10.0, base); ui.Button("Outside") })
	}, testkit.WithSize(700, 600), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Documents, 4.0 GB") {
		t.Fatal("legend is not the native group's first Tab stop")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Cache, 2.0 GB") || !tt.HasText("Cache · 占额度 20.0%") {
		t.Fatal("native focus does not preview its category")
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeySpace)
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 699, Y: 599})
	if !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pinned category was lost after mouse and focus left")
	}
	swapped := slices.Clone(segs.Peek())
	swapped[0], swapped[1] = swapped[1], swapped[0]
	segs.Set(swapped)
	tt.Frame()
	if !tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("pin followed row index instead of original ID")
	}
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	tt.MoveTo(ui.Point{X: 699, Y: 599})
	tt.Key(0, ui.KeyEscape)
	if !tt.HasText("60.0% 已使用") {
		t.Fatal("Escape did not clear inspection while preserving native focus")
	}
	if err := tt.Click("Documents, 4.0 GB"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	segs.Set(slices.Clone(segs.Peek()[:1]))
	tt.MoveTo(ui.Point{X: 699, Y: 599})
	tt.Frame()
	if !tt.HasText("60.0% 已使用") || tt.HasText("Documents · 占额度 40.0%") {
		t.Fatal("removed category retained a stale pin")
	}
}

func TestUsageMeterReducedMotionReflow(t *testing.T) {
	base := usageMotionOptions()
	used := ui.NewSignal(6.0)
	segs := ui.NewSignalFunc(usageMotionSegments(), nil)
	base.Segments = segs.Get
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() { meterui.UsageMeter(used, 10.0, base) })
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Advance(time.Second)
	used.Set(8)
	nextSegs := slices.Clone(segs.Peek())
	nextSegs[1].Value = 4
	segs.Set(nextSegs)
	tt.Frame()
	mNode, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 80.0% · 剩余 2.0 GB")
	if !ok {
		t.Fatal("updated observed total is missing")
	}
	b := mNode.Bounds
	r, g, bl, _ := tt.Image().At(int(b.X+b.W*.7), int(b.Y+b.H/2)).RGBA()
	want := meterui.UsageColor(nil, 1)
	if uint8(r>>8) != want.R || uint8(g>>8) != want.G || uint8(bl>>8) != want.B {
		t.Fatal("reduced-motion widths did not settle directly")
	}
	tt.Advance(time.Second)
	if testkit.HasPendingWork(tt) {
		t.Fatal("reduced-motion meter did not settle")
	}
}

func TestUsageMeterAmountReflowHasIntermediateGeometry(t *testing.T) {
	base := usageMotionOptions()
	used := ui.NewSignal(6.0)
	segs := ui.NewSignalFunc(usageMotionSegments(), nil)
	base.Segments = segs.Get
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() { meterui.UsageMeter(used, 10.0, base) })
	}, testkit.WithSize(500, 400), testkit.WithMode(theme.AppearanceLight))
	tt := h.Tester
	tt.Advance(time.Second)
	node, ok := tt.AccessByRole(ui.RoleMeter, "Storage · 60.0% · 剩余 4.0 GB")
	if !ok {
		t.Fatal("missing original meter")
	}
	b := node.Bounds
	x, y := b.X+b.W*.7, b.Y+b.H/2
	before := testkit.UsagePixel(tt.Image(), x, y)
	used.Set(8)
	nextSegs := slices.Clone(segs.Peek())
	nextSegs[1].Value = 4
	segs.Set(nextSegs)
	tt.Frame()
	tt.Advance(25 * time.Millisecond)
	if testkit.UsagePixel(tt.Image(), x, y) != before {
		t.Fatal("category width jumped to the final value without a transition")
	}
	tt.Advance(time.Second)
	if testkit.UsagePixel(tt.Image(), x, y) == before {
		t.Fatal("category width never reached the new value")
	}
	if testkit.HasPendingWork(tt) {
		t.Fatal("width spring never settled")
	}
}

// BenchmarkUsageMeterWarmFrame measures steady-state warm frames for UsageMeter
// with settled segments.
func BenchmarkUsageMeterWarmFrame(b *testing.B) {
	segs := []meterui.UsageSegment{
		{ID: "docs", Label: "Documents", Value: 4.2},
		{ID: "media", Label: "Media", Value: 6.1},
		{ID: "backup", Label: "Backups", Value: 2.1},
	}
	o := meterui.UsageMeterOptions{
		Label:    prop.Str("Storage"),
		Unit:     prop.Str("GB"),
		Segments: func() []meterui.UsageSegment { return segs },
	}
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(460)).Children(func() { meterui.UsageMeter(12.4, 20.0, o) })
	}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	h.Frame()
	b.ReportAllocs()
	for b.Loop() {
		h.Frame()
	}
}

func TestUsageLegendSwitchesRowsAndUnitsDuringFade(t *testing.T) {
	segs := usageMotionSegments()
	segs[0].Value, segs[1].Value = 3.75, 2.25
	unit := ui.NewSignal("GB")
	reduced := ui.NewSignal(false)
	visible := ui.NewSignal(true)
	o := meterui.UsageMeterOptions{
		Label:    prop.Str("Storage"),
		Unit:     unit.Get,
		Segments: func() []meterui.UsageSegment { return segs },
	}
	h := testkit.New(t, func() {
		ui.Show(visible, func() {
			theme.WithReducedMotion(reduced, func() {
				meterui.UsageMeter(6.0, 10.0, o)
			})
		})
	}, testkit.WithSize(480, 400))
	tt := h.Tester
	tt.Advance(time.Second)
	hover := func(name string) {
		t.Helper()
		if err := tt.Hover(name); err != nil {
			t.Fatal(err)
		}
	}
	hover("Documents, 3.8 GB")
	tt.Advance(60 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("expected an intermediate hover frame")
	}
	hover("Cache, 2.2 GB")
	unit.Set("GiB")
	reduced.Set(true)
	tt.Frame()
	if !tt.HasText("Cache, 2.2 GiB") || !tt.HasText("Cache · 占额度 22.5%") || tt.HasText("2.2 GB") || testkit.HasPendingWork(tt) {
		t.Fatalf("interrupted hover failed to settle with current units: %v pending=%v", tt.Texts(), testkit.HasPendingWork(tt))
	}
	reduced.Set(false)
	tt.Frame()
	hover("Documents, 3.8 GiB")
	tt.Advance(40 * time.Millisecond)
	visible.Set(false)
	tt.Frame()
	if testkit.HasPendingWork(tt) {
		t.Fatal("removing the legend left hover animation running")
	}
}

func TestUsageMeterTrackAnimationRefreshZeroAllocs(t *testing.T) {
	segA := ui.NewSignal(4.0)
	o := meterui.UsageMeterOptions{
		Label: prop.Str("Storage"),
		Unit:  prop.Str("GB"),
		Segments: func() []meterui.UsageSegment {
			a := segA.Get()
			return []meterui.UsageSegment{
				{ID: "docs", Label: "Documents", Value: a},
				{ID: "media", Label: "Media", Value: 12.0 - a},
				{ID: "backup", Label: "Backups", Value: 2.0},
			}
		},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(460)).Children(func() { meterui.UsageMeter(14.0, 20.0, o) })
	}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceLight))
	h.Advance(time.Second)
	h.Frame()
	segA.Set(8.0)
	h.Frame()
	if !h.Animating() {
		t.Fatal("segment change did not start track transition animation")
	}
	beforeFrames := h.Stats().Frames
	var steps int
	allocs := testing.AllocsPerRun(12, func() {
		h.Advance(8 * time.Millisecond)
		steps++
	})
	if got := h.Stats().Frames - beforeFrames; got < steps {
		t.Fatalf("expected at least %d animated track frames, got %d", steps, got)
	}
	if allocs != 0 {
		t.Fatalf("UsageMeter track animation refresh allocated %.1f times per frame, want 0", allocs)
	}
}

func TestUsageHeadlineRollsOnDataUpdates(t *testing.T) {
	used := ui.NewSignal(12.4)
	h := testkit.New(t, func() { meterui.UsageMeter(used, 20.0, meterui.UsageMeterOptions{Label: prop.Str("Storage")}) }, testkit.WithSize(460, 220))
	h.Advance(time.Second)
	used.Set(22.6)
	h.Frame()
	r, ok := h.Find("22.6")
	if !ok {
		t.Fatal(h.Texts())
	}
	digits := func() []byte { return testkit.CropRGBA(h.Image(), r).Pix }
	first := digits()
	h.Advance(60 * time.Millisecond)
	middle := digits()
	h.Advance(time.Second)
	if bytes.Equal(first, middle) || bytes.Equal(middle, digits()) {
		t.Fatal("updated total did not roll through an intermediate frame")
	}
}

func TestUsageHeadlineSwitchesImmediatelyDuringInspection(t *testing.T) {
	h := testkit.New(t, func() { meterui.UsageMeter(6.0, 10.0, usageMotionOptions()) }, testkit.WithSize(460, 220))
	h.Advance(time.Second)
	check := func(text string) {
		t.Helper()
		r, ok := h.Find(text)
		if !ok {
			t.Fatal(h.Texts())
		}
		first := testkit.CropRGBA(h.Image(), r)
		h.Advance(time.Second)
		if !testkit.ImagesEqual(first, testkit.CropRGBA(h.Image(), r)) {
			t.Errorf("headline still rolling after switching to %s", text)
		}
	}
	legend, ok := h.Find("Documents, 4.0 GB")
	if !ok {
		t.Fatal(h.Texts())
	}
	h.MoveTo(legend.Center())
	check("4.0")
	h.MoveTo(ui.Point{X: 459, Y: 219})
	check("6.0")
	h.Key(0, ui.KeyTab)
	check("4.0")
	h.Key(0, ui.KeyRight)
	check("2.0")
	h.Key(0, ui.KeyEscape)
	check("6.0")
}
