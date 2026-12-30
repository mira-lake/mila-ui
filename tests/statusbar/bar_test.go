package statusbar_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleBarSegments() []statusbar.Segment {
	return []statusbar.Segment{
		{ID: "p1", Label: "10:00", Status: statusbar.Operational},
		{ID: "p2", Label: "10:10", Status: statusbar.Degraded, Description: "Elevated tail latency"},
		{ID: "p3", Label: "10:20", Status: statusbar.Outage, Description: "Upstream timeout"},
		{ID: "p4", Label: "10:30", Status: statusbar.Maintenance, Description: "Scheduled reload"},
		{ID: "p5", Label: "10:40", Status: statusbar.Unknown, Description: "Telemetry gap"},
	}
}

func TestBarDefaultStatusesAndCounts(t *testing.T) {
	var zhList, enList []statusbar.Status
	tt := testkit.New(t, func() {
		ui.Effect(func() {
			zhList = statusbar.DefaultStatuses()
		})
	}, testkit.WithSize(400, 120))
	tt.SetLocale("zh-Hans")
	tt.Frame()

	ttEn := testkit.New(t, func() {
		ui.Effect(func() {
			enList = statusbar.DefaultStatuses()
		})
	}, testkit.WithSize(400, 120))
	ttEn.SetLocale("en")
	ttEn.Frame()

	if len(zhList) != 5 || len(enList) != 5 {
		t.Fatalf("expected 5 built-in statuses, got zh=%d en=%d", len(zhList), len(enList))
	}
	sev := map[statusbar.StatusID]int{}
	for _, st := range enList {
		if st.Label == "" {
			t.Fatalf("empty label for status %q", st.ID)
		}
		sev[st.ID] = st.Severity
	}
	if !(sev[statusbar.Outage] > sev[statusbar.Degraded] &&
		sev[statusbar.Degraded] > sev[statusbar.Maintenance] &&
		sev[statusbar.Maintenance] > sev[statusbar.Unknown] &&
		sev[statusbar.Unknown] > sev[statusbar.Operational]) {
		t.Fatalf("unexpected severity order: %+v", sev)
	}

	segs := append(sampleBarSegments(), statusbar.Segment{ID: "p6", Label: "10:50", Status: "unrecognized"})
	counts := statusbar.CountSegments(segs, nil)
	if counts[statusbar.Operational] != 1 || counts[statusbar.Degraded] != 1 ||
		counts[statusbar.Outage] != 1 || counts[statusbar.Maintenance] != 1 || counts[statusbar.Unknown] != 2 {
		t.Fatalf("unexpected counts: %+v", counts)
	}
}

func TestBarEmptyInvalidHeightAndAppearances(t *testing.T) {
	modes := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}
	heights := []float32{0, -10, float32(math.NaN()), float32(math.Inf(1)), 4, 180}

	for _, mode := range modes {
		for _, h := range heights {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					statusbar.Bar([]statusbar.Segment(nil), statusbar.Options{
						Height:     h,
						ShowLegend: true,
					}).Key("empty")
					statusbar.Bar(sampleBarSegments(), statusbar.Options{
						Label:      prop.Str("Gateway"),
						StartLabel: prop.Str("50m ago"),
						EndLabel:   prop.Str("Now"),
						Height:     h,
						ShowLegend: true,
						ShowCounts: true,
					}).Key("filled")
				})
			}, testkit.WithSize(480, 240), testkit.WithAppearanceOptions(mode))
			tt.SetLocale("en")
			tt.Frame()
			if !tt.HasText("No status history") {
				t.Fatalf("mode %v height %v: missing empty fallback", mode, h)
			}
			if !tt.HasText("50m ago") || !tt.HasText("Now") {
				t.Fatalf("mode %v height %v: missing endpoint labels", mode, h)
			}
		}
	}
}

func TestBarHoverAndKeyboardInspection(t *testing.T) {
	segs := sampleBarSegments()
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			statusbar.Bar(segs, statusbar.Options{
				Label:      prop.Str("API Gateway"),
				StartLabel: prop.Str("10:00"),
				EndLabel:   prop.Str("10:40"),
			}).Key("svc")
		})
	}, testkit.WithSize(520, 220))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	// First settled mount with pointer outside plot must neither show a
	// phantom segment-0 tooltip nor schedule leave-grace wakeups.
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("unexpected tooltip on initial mount with pointer outside plot; texts=%v", tt.Texts())
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("initial mount with pointer outside plot should not schedule delayed frames (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
	}

	plot, ok := tt.AccessByRole(ui.RoleGroup, "API Gateway")
	if !ok {
		t.Fatalf("status bar plot not found; texts=%v", tt.Texts())
	}
	b := plot.Bounds
	midX := b.X + b.W*0.5
	midY := b.Y + b.H*0.5
	tt.MoveTo(ui.Point{X: midX, Y: midY})
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected RoleTooltip while hovering segment; texts=%v", tt.Texts())
	}
	if !tt.HasText("Upstream timeout") || !tt.HasText("10:20") {
		t.Fatalf("tooltip missing hovered segment details; texts=%v", tt.Texts())
	}

	// Move pointer away and advance past leave-grace + exit duration.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tt.HasText("Upstream timeout") {
		t.Fatalf("tooltip should dismiss after pointer leaves past grace window; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("expected RoleTooltip to close after leave-grace elapsed")
	}

	// Tab to focus plot and inspect with keyboard navigation.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected RoleTooltip on initial keyboard focus; texts=%v", tt.Texts())
	}
	if !tt.HasText("Telemetry gap") {
		t.Fatalf("expected initial keyboard focus on latest segment (Telemetry gap); texts=%v", tt.Texts())
	}

	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.HasText("Operational") {
		t.Fatalf("expected Home to jump to first segment Operational; texts=%v", tt.Texts())
	}

	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("Elevated tail latency") {
		t.Fatalf("expected Right arrow to move to second segment 10:10; texts=%v", tt.Texts())
	}

	// Escape dismisses tooltip and keeps it hidden while plot retains focus.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Elevated tail latency") {
		t.Fatalf("Escape should dismiss keyboard tooltip and stay dismissed while focused; texts=%v", tt.Texts())
	}

	// Subsequent arrow key re-opens keyboard inspection cleanly.
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if !tt.HasText("Upstream timeout") {
		t.Fatalf("arrow key after Escape should resume keyboard inspection; texts=%v", tt.Texts())
	}
}

func TestBarLegendPinningAndSharedInspection(t *testing.T) {
	var insp1, insp2 statusbar.Inspection
	barInspSig := ui.NewSignal(&insp1)
	showBarSig := ui.NewSignal(true)
	segs := sampleBarSegments()
	counts := statusbar.CountSegments(segs, nil)
	reduced := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(100)).Children(func() {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Counts:     func() map[statusbar.StatusID]int { return counts },
					ShowCounts: true,
					Inspection: &insp1,
				}).Key("shared-legend")
				ui.Show(showBarSig, func() {
					ui.DynamicOn(barInspSig.Get, func(insp *statusbar.Inspection) {
						statusbar.Bar(segs, statusbar.Options{
							Label:      prop.Str("Worker"),
							Inspection: insp,
						}).Key("bar-1")
					})
				})
			})
		})
	}, testkit.WithSize(560, 320))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	legendPill, ok := tt.AccessByRole(ui.RoleToggleButton, "Outage 1")
	if !ok {
		t.Fatalf("expected Outage 1 legend toggle; texts=%v", tt.Texts())
	}
	captureRegion := func(r ui.Rect) []byte {
		img := tt.Image()
		x0 := max(0, int(r.X))
		y0 := max(0, int(r.Y))
		x1 := min(img.Bounds().Dx(), int(r.X+r.W))
		y1 := min(img.Bounds().Dy(), int(r.Y+r.H))
		var out []byte
		for y := y0; y < y1; y++ {
			off := y*img.Stride + x0*4
			out = append(out, img.Pix[off:off+(x1-x0)*4]...)
		}
		return out
	}

	tt.MustClick("Outage 1")
	tt.Frame()
	if insp1.Pinned() != statusbar.Outage || insp1.ActiveStatus() != statusbar.Outage {
		t.Fatalf("expected pinned Outage, got pinned=%q active=%q", insp1.Pinned(), insp1.ActiveStatus())
	}

	// Clicking again unpins.
	tt.MustClick("Outage 1")
	tt.Frame()
	if insp1.Pinned() != "" {
		t.Fatalf("expected second click to clear pin, got %q", insp1.Pinned())
	}

	// Re-pin then clear with Escape.
	tt.MustClick("Outage 1")
	tt.Frame()
	if insp1.Pinned() != statusbar.Outage {
		t.Fatal("expected re-pin to succeed")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if insp1.Pinned() != "" {
		t.Fatalf("expected Escape to clear pin, got %q", insp1.Pinned())
	}

	// Capture idle Outage pill pixels while pointer is outside both controls.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Frame()
	idlePillPix := captureRegion(legendPill.Bounds)

	// Hover Outage segment on bar: connected legend pill must visibly highlight.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Worker")
	if !ok {
		t.Fatal("expected Worker plot")
	}
	b := plot.Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W*0.5, Y: b.Y + b.H*0.5})
	tt.Frame()
	tt.Frame()
	hoveredPillPix := captureRegion(legendPill.Bounds)
	if bytes.Equal(idlePillPix, hoveredPillPix) {
		t.Fatal("expected hovering Outage bar segment to visibly highlight the Outage legend pill")
	}

	// Swap the bar's Inspection pointer via outer DynamicOn while hovered: old inspection must release owner.
	barInspSig.Set(&insp2)
	tt.Frame()
	tt.Frame()
	afterSwapPix := captureRegion(legendPill.Bounds)
	if !bytes.Equal(idlePillPix, afterSwapPix) {
		t.Fatal("expected swapping bar Inspection to release old hover highlight on original legend")
	}

	// Switch back to insp1, re-hover, then unmount bar: legend highlight must clear.
	barInspSig.Set(&insp1)
	tt.Frame()
	tt.MoveTo(ui.Point{X: b.X + b.W*0.5, Y: b.Y + b.H*0.5})
	tt.Frame()
	tt.Frame()
	if bytes.Equal(idlePillPix, captureRegion(legendPill.Bounds)) {
		t.Fatal("expected bar hover to re-highlight legend after reconnecting insp1")
	}
	showBarSig.Set(false)
	tt.Frame()
	tt.Frame()
	afterUnmountPix := captureRegion(legendPill.Bounds)
	if !bytes.Equal(idlePillPix, afterUnmountPix) {
		t.Fatal("expected unmounting hovered bar to release legend highlight")
	}
}

func TestBarInPlaceUpdatesIdleZeroFramesHiddenAndDisabledSafety(t *testing.T) {
	segsSig := ui.NewSignalFunc(sampleBarSegments(), nil)
	disabledSig := ui.NewSignal(false)
	hiddenSig := ui.NewSignal(false)
	reduceSig := ui.NewSignal(false)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Disabled(disabledSig).Hidden(hiddenSig).Children(func() {
			theme.WithReducedMotion(reduceSig, func() {
				statusbar.Bar(segsSig, statusbar.Options{
					Label: prop.Str("Scheduler"),
				}).Key("live")
			})
		})
	}, testkit.WithSize(480, 180))
	tt.SetLocale("en")
	tt.Frame()

	// Settled initial render must schedule zero idle animation frames.
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("settled initial bar should not schedule idle frames")
	}
	idlePix := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(idlePix, tt.Image().Pix) {
		t.Fatal("idle bar changed pixels or scheduled frames without input")
	}

	// Hover to open tooltip, then disable ancestor: tooltip must close.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Scheduler")
	if !ok {
		t.Fatal("expected Scheduler plot")
	}
	b := plot.Bounds
	tt.MoveTo(ui.Point{X: b.X + b.W*0.5, Y: b.Y + b.H*0.5})
	tt.Frame()
	if !tt.HasText("Upstream timeout") {
		t.Fatal("expected tooltip before disabling ancestor")
	}

	disabledSig.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Upstream timeout") {
		t.Fatal("tooltip must close when ancestor is disabled")
	}

	disabledSig.Set(false)
	hiddenSig.Set(true)
	tt.Frame()
	if tt.HasText("Upstream timeout") {
		t.Fatal("tooltip must remain closed while hidden")
	}

	// Live update status of stable ID p1 and verify smooth in-place settlement to idle.
	hiddenSig.Set(false)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	nextSegs := append([]statusbar.Segment(nil), segsSig.Peek()...)
	nextSegs[0].Status = statusbar.Outage
	nextSegs[0].Description = "Recovered check failed"
	segsSig.Set(nextSegs)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("live color transition should settle to zero idle frames (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
	}

	// Focus first segment via keyboard and verify updated description.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.HasText("Recovered check failed") {
		t.Fatalf("expected updated description after live status change; texts=%v", tt.Texts())
	}

	// Custom status seed color and unrecognized fallback must render cleanly.
	reduced := ui.NewSignal(true)
	customTT := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			statusbar.Bar([]statusbar.Segment{
				{ID: "c1", Label: "Now", Status: "canary"},
				{ID: "c2", Label: "Prev", Status: "missing-status"},
			}, statusbar.Options{
				Label: prop.Str("Canary"),
				Statuses: func() []statusbar.Status {
					return []statusbar.Status{
						{ID: "canary", Label: "Canary", Color: s.Hex("#7c3aed"), Severity: 15},
					}
				},
				ShowLegend: true,
				ShowCounts: true,
			})
		})
	}, testkit.WithSize(420, 180))
	customTT.SetLocale("en")
	customTT.Frame()
	if !strings.Contains(strings.Join(customTT.Texts(), " "), "Canary") {
		t.Fatalf("expected custom status label in legend; texts=%v", customTT.Texts())
	}
}

func TestBarDenseGeometryLTRAndRTL(t *testing.T) {
	segs := make([]statusbar.Segment, 200)
	for i := range segs {
		segs[i] = statusbar.Segment{
			ID:     "s-" + string(rune('a'+i%26)) + "-" + string(rune('0'+i/26)),
			Label:  "slot",
			Status: statusbar.Operational,
		}
	}
	segs[0].Label = "first-slot"
	segs[0].Description = "First dense segment"
	segs[199].Label = "last-slot"
	segs[199].Status = statusbar.Outage
	segs[199].Description = "Last dense segment"

	for _, dir := range []struct {
		name string
		val  ui.Direction
	}{
		{"LTR", ui.LeftToRight},
		{"RTL", ui.RightToLeft},
	} {
		t.Run(dir.name, func(t *testing.T) {
			reduced := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(24)).Children(func() {
					ui.Box().Style(s.Width(100)).Children(func() {
						theme.WithReducedMotion(reduced, func() {
							statusbar.Bar(segs, statusbar.Options{
								Label: prop.Str("Dense"),
							})
						})
					})
				})
			}, testkit.WithSize(360, 200))
			tt.SetLocale("en")
			tt.SetDirection(dir.val)
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()

			plot, ok := tt.AccessByRole(ui.RoleGroup, "Dense")
			if !ok {
				t.Fatal("expected Dense plot")
			}
			b := plot.Bounds
			if b.W > 101 {
				t.Fatalf("expected ~100 DIP dense plot width, got %.1f", b.W)
			}

			// Hover left edge inside plot bounds (each of 200 slots is 0.5 DIP wide).
			tt.MoveTo(ui.Point{X: b.X + 0.1, Y: b.Y + b.H*0.5})
			tt.Frame()
			wantLeft := "First dense segment"
			wantRight := "Last dense segment"
			if dir.val == ui.RightToLeft {
				wantLeft, wantRight = wantRight, wantLeft
			}
			if !tt.HasText(wantLeft) {
				t.Fatalf("%s left edge expected %q; texts=%v", dir.name, wantLeft, tt.Texts())
			}

			// Hover right edge inside plot bounds.
			tt.MoveTo(ui.Point{X: b.X + b.W - 0.1, Y: b.Y + b.H*0.5})
			tt.Frame()
			if !tt.HasText(wantRight) {
				t.Fatalf("%s right edge expected %q; texts=%v", dir.name, wantRight, tt.Texts())
			}

			// Keyboard End key must inspect the final segment with tooltip inside viewport.
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			tt.Advance(150 * time.Millisecond)
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Key(0, ui.KeyEnd)
			tt.Frame()
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || !tt.HasText("Last dense segment") {
				t.Fatalf("%s End key missing last segment tooltip; ok=%v texts=%v", dir.name, ok, tt.Texts())
			}
			if tip.Bounds.X < 0 || tip.Bounds.X+tip.Bounds.W > 361 {
				t.Fatalf("%s End key tooltip escaped viewport: %+v", dir.name, tip.Bounds)
			}
		})
	}
}

func TestBarLayeredEscapeAndSiblingIsolation(t *testing.T) {
	var insp statusbar.Inspection
	segs := sampleBarSegments()
	counts := statusbar.CountSegments(segs, nil)
	hostEscapes := 0
	reduced := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		col := ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8))
		col.OnShortcut(0, ui.KeyEscape, func() {
			hostEscapes++
		})
		col.Children(func() {
			theme.WithReducedMotion(reduced, func() {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Counts:     func() map[statusbar.StatusID]int { return counts },
					ShowCounts: true,
					Inspection: &insp,
				}).Key("legend")
				statusbar.Bar(segs, statusbar.Options{
					Label:      prop.Str("Layered"),
					Inspection: &insp,
				}).Key("bar")
			})
		})
	}, testkit.WithSize(520, 220))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	// Pin Outage, then move focus to the bar plot (opening its period tooltip).
	tt.MustClick("Outage 1")
	tt.Frame()
	if insp.Pinned() != statusbar.Outage {
		t.Fatalf("expected pinned Outage, got %q", insp.Pinned())
	}
	for i := 0; i < 8; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
			break
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected keyboard tooltip on focused bar; texts=%v", tt.Texts())
	}

	// 1st Escape: dismisses tooltip only, preserves pin, does not hit host.
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("1st Escape should close bar tooltip")
	}
	if insp.Pinned() != statusbar.Outage || hostEscapes != 0 {
		t.Fatalf("1st Escape should preserve pin and not reach host; pinned=%q hostEscapes=%d", insp.Pinned(), hostEscapes)
	}

	// 2nd Escape: clears shared pin, does not hit host.
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	tt.Frame()
	if insp.Pinned() != "" || hostEscapes != 0 {
		t.Fatalf("2nd Escape should clear pin without hitting host; pinned=%q hostEscapes=%d", insp.Pinned(), hostEscapes)
	}

	// 3rd Escape: nothing left to dismiss, propagates cleanly to host container.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if hostEscapes != 1 {
		t.Fatalf("3rd Escape should propagate to host, got hostEscapes=%d", hostEscapes)
	}

	// Sibling legends must not steal each other's Escape.
	var inspA, inspB statusbar.Inspection
	sibTT := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().OnShortcut(0, ui.KeyEscape, func() { hostEscapes++ }).Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				statusbar.Legend([]statusbar.Status{{ID: "a-err", Label: "Alpha Err", Tone: statusbar.ToneDanger}}, statusbar.LegendOptions{
					Inspection: &inspA,
				}).Key("group-a")
				statusbar.Legend([]statusbar.Status{{ID: "b-err", Label: "Beta Err", Tone: statusbar.ToneDanger}}, statusbar.LegendOptions{
					Inspection: &inspB,
				}).Key("group-b")
			})
		})
	}, testkit.WithSize(420, 160))
	sibTT.SetLocale("en")
	sibTT.Frame()
	sibTT.MustClick("Beta Err")
	sibTT.MustClick("Alpha Err")
	sibTT.Frame()
	sibTT.KeyPress(0, ui.KeyEscape)
	sibTT.KeyRepeat(0, ui.KeyEscape)
	sibTT.KeyRelease(0, ui.KeyEscape)
	if hostEscapes != 1 {
		t.Error("held Escape reached the legend host")
	}
	sibTT.Key(0, ui.KeyEscape)
	if hostEscapes != 2 {
		t.Error("fresh Escape did not reach host")
	}
	sibTT.Frame()
	if inspA.Pinned() != "" {
		t.Fatalf("Escape while focused in group A should clear inspA, got %q", inspA.Pinned())
	}
	if inspB.Pinned() != "b-err" {
		t.Fatalf("Escape in group A must not steal sibling group B pin, got %q", inspB.Pinned())
	}
}

func TestBarWindowInactiveAndMixedDictionariesAndEmptyRecovery(t *testing.T) {
	// 1. Window inactive must close tooltips and release transient hover while keeping explicit pin.
	var insp statusbar.Inspection
	segs := sampleBarSegments()
	counts := statusbar.CountSegments(segs, nil)
	reduced := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
				statusbar.Legend([]statusbar.Status(nil), statusbar.LegendOptions{
					Counts:     func() map[statusbar.StatusID]int { return counts },
					ShowCounts: true,
					Inspection: &insp,
				}).Key("legend")
				statusbar.Bar(segs, statusbar.Options{
					Label:      prop.Str("ActiveCheck"),
					Inspection: &insp,
				}).Key("bar")
			})
		})
	}, testkit.WithSize(520, 220))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	tt.MustClick("Outage 1")
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "ActiveCheck")
	if !ok {
		t.Fatal("expected ActiveCheck plot")
	}
	tt.MoveTo(ui.Point{X: plot.Bounds.X + plot.Bounds.W*0.5, Y: plot.Bounds.Y + plot.Bounds.H*0.5})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip while window is active")
	}

	tt.SetWindowActive(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip must dismiss when window becomes inactive")
	}
	if insp.Pinned() != statusbar.Outage {
		t.Fatalf("explicit pin should survive window deactivation, got %q", insp.Pinned())
	}
	tt.SetWindowActive(true)
	tt.Frame()

	// 2. Mixed dictionaries: a subscribing Bar with default statuses must never wipe a custom
	// status pinned on a shared Legend, in either build order.
	customStatuses := []statusbar.Status{
		{ID: statusbar.Operational, Label: "Operational", Tone: statusbar.ToneSuccess, Severity: 0},
		{ID: "canary", Label: "Canary", Color: s.Hex("#7c3aed"), Severity: 25},
	}
	for _, legendFirst := range []bool{true, false} {
		var shared statusbar.Inspection
		mixTT := testkit.New(t, func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
					renderLegend := func() {
						statusbar.Legend(customStatuses, statusbar.LegendOptions{
							Inspection: &shared,
						}).Key("mix-legend")
					}
					renderBar := func() {
						statusbar.Bar(segs, statusbar.Options{
							Label:      prop.Str("DefaultDictBar"),
							Inspection: &shared,
						}).Key("mix-bar")
					}
					if legendFirst {
						renderLegend()
						renderBar()
					} else {
						renderBar()
						renderLegend()
					}
				})
			})
		}, testkit.WithSize(480, 200))
		mixTT.SetLocale("en")
		mixTT.Frame()
		mixTT.MustClick("Canary")
		mixTT.Frame()
		mixTT.Frame()
		if shared.Pinned() != "canary" {
			t.Fatalf("legendFirst=%v: subscribing default bar wiped custom pin; got %q", legendFirst, shared.Pinned())
		}
	}

	// 3. Late-disabled ancestor + simultaneous clear to empty segments + re-enable
	// must recover the built-in legend to enabled state.
	var recoveryInsp statusbar.Inspection
	ancDisabledSig := ui.NewSignal(true)
	curSegsSig := ui.NewSignalFunc(segs, nil)
	recTT := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Disabled(ancDisabledSig).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				statusbar.Bar(curSegsSig, statusbar.Options{
					Label:      prop.Str("Recoverable"),
					ShowLegend: true,
					Inspection: &recoveryInsp,
				}).Key("rec-bar")
			})
		})
	}, testkit.WithSize(520, 200))
	recTT.SetLocale("en")
	recTT.Frame()
	recTT.Frame()

	ancDisabledSig.Set(false)
	curSegsSig.Set(nil)
	recTT.Frame()
	recTT.Frame()
	recTT.MustClick("Outage")
	recTT.Frame()
	if recoveryInsp.Pinned() != statusbar.Outage {
		t.Fatalf("expected recovered empty-bar legend to accept pin, got %q", recoveryInsp.Pinned())
	}

	// 4. ReduceMotion keeps tooltips inspectable while scheduling zero animation frames.
	rmTT := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				statusbar.Bar(segs, statusbar.Options{
					Label: prop.Str("ReducedBar"),
				})
			})
		})
	}, testkit.WithSize(480, 180))
	rmTT.SetLocale("en")
	rmTT.MoveTo(ui.Point{X: 2, Y: 2})
	rmTT.Frame()
	rmPlot, ok := rmTT.AccessByRole(ui.RoleGroup, "ReducedBar")
	if !ok {
		t.Fatal("expected ReducedBar plot")
	}
	rmTT.MoveTo(ui.Point{X: rmPlot.Bounds.X + rmPlot.Bounds.W*0.5, Y: rmPlot.Bounds.Y + rmPlot.Bounds.H*0.5})
	rmTT.Frame()
	if _, ok := rmTT.AccessByRole(ui.RoleTooltip, ""); !ok || !rmTT.HasText("Upstream timeout") {
		t.Fatalf("ReduceMotion must still display period tooltip; ok=%v texts=%v", ok, rmTT.Texts())
	}
	if rmTT.FrameRequested() || rmTT.Timers() != 0 {
		t.Fatal("ReduceMotion tooltip must not schedule animation frames")
	}
}

func TestBarPointerClickNoStickyFocusSingleTooltipAndStyles(t *testing.T) {
	row1Segs := []statusbar.Segment{
		{ID: "r1-0", Label: "10:00", Status: statusbar.Operational, Description: "Row1 Slot0"},
		{ID: "r1-1", Label: "10:10", Status: statusbar.Degraded, Description: "Row1 Slot1"},
		{ID: "r1-2", Label: "10:20", Status: statusbar.Outage, Description: "Row1 Slot2"},
		{ID: "r1-3", Label: "10:30", Status: statusbar.Operational, Description: "Row1 EndSlot"},
	}
	row2Segs := []statusbar.Segment{
		{ID: "r2-0", Label: "10:00", Status: statusbar.Operational, Description: "Row2 Slot0"},
		{ID: "r2-1", Label: "10:10", Status: statusbar.Maintenance, Description: "Row2 Slot1"},
		{ID: "r2-2", Label: "10:20", Status: statusbar.Operational, Description: "Row2 Slot2"},
		{ID: "r2-3", Label: "10:30", Status: statusbar.Operational, Description: "Row2 EndSlot"},
	}
	showRow2Sig := ui.NewSignal(true)
	reduced := ui.NewSignal(true)

	tt := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(20)).Children(func() {
				statusbar.Bar(row1Segs, statusbar.Options{
					Label: prop.Str("Row One"),
				}).Key("row-1")
				ui.Show(showRow2Sig, func() {
					statusbar.Bar(row2Segs, statusbar.Options{
						Label: prop.Str("Row Two"),
					}).Key("row-2")
				})
			})
		})
	}, testkit.WithSize(520, 260))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()

	plot1, ok := tt.AccessByRole(ui.RoleGroup, "Row One")
	if !ok {
		t.Fatal("expected Row One plot")
	}
	plot2, ok := tt.AccessByRole(ui.RoleGroup, "Row Two")
	if !ok {
		t.Fatal("expected Row Two plot")
	}

	tooltips := func(tester *testkit.Harness) []string {
		var out []string
		for _, node := range tester.AccessAll() {
			if node.Role == ui.RoleTooltip {
				out = append(out, node.Name)
			}
		}
		return out
	}

	// 1. Click slot 1 on Row One: must NOT snap a focus ring/tooltip to the end slot,
	// and moving the pointer off Row One must not leave a sticky tooltip behind.
	slot1X := plot1.Bounds.X + plot1.Bounds.W*0.375
	slot1Y := plot1.Bounds.Y + plot1.Bounds.H*0.5
	tt.ClickAt(ui.Point{X: slot1X, Y: slot1Y})
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot1") || strings.Contains(tips[0], "Row1 EndSlot") {
		t.Fatalf("pointer click on slot 1 must show only slot 1 tooltip; tips=%v", tips)
	}

	// 2. Single-frame handoff A -> B (within leave-grace window, single Frame).
	row2Slot1X := plot2.Bounds.X + plot2.Bounds.W*0.375
	row2Slot1Y := plot2.Bounds.Y + plot2.Bounds.H*0.5
	tt.MoveTo(ui.Point{X: row2Slot1X, Y: row2Slot1Y})
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("A->B first handoff frame must mount only Row Two tooltip; tips=%v", tips)
	}

	// Single-frame reverse handoff B -> A (single Frame).
	tt.MoveTo(ui.Point{X: slot1X, Y: slot1Y})
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot1") {
		t.Fatalf("B->A first handoff frame must mount only Row One tooltip; tips=%v", tips)
	}

	// Moving pointer to empty area after a click leaves zero tooltips once grace elapses.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 0 {
		t.Fatalf("expected no sticky tooltip after pointer click and exit; tips=%v", tips)
	}

	// 3. Pressing Right arrow after clicking Row One slot 1 continues smoothly to slot 2.
	tt.ClickAt(ui.Point{X: slot1X, Y: slot1Y})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("expected Right arrow after clicking slot 1 to inspect slot 2; tips=%v", tips)
	}

	// 4. Tab focus on Row One -> move pointer onto a different slot on the SAME bar.
	showTabRow2Sig := ui.NewSignal(true)
	tabTT := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(20)).Children(func() {
				statusbar.Bar(row1Segs, statusbar.Options{
					Label: prop.Str("Tab Row One"),
				}).Key("tab-row-1")
				ui.Show(showTabRow2Sig, func() {
					statusbar.Bar(row2Segs, statusbar.Options{
						Label: prop.Str("Tab Row Two"),
					}).Key("tab-row-2")
				})
			})
		})
	}, testkit.WithSize(520, 260))
	tabTT.SetLocale("en")
	tabTT.MoveTo(ui.Point{X: 2, Y: 2})
	tabTT.Frame()
	tPlot1, _ := tabTT.AccessByRole(ui.RoleGroup, "Tab Row One")
	tPlot2, _ := tabTT.AccessByRole(ui.RoleGroup, "Tab Row Two")

	tabTT.Key(0, ui.KeyTab)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 EndSlot") {
		t.Fatalf("expected Tab to inspect Row1 EndSlot; tips=%v", tips)
	}
	tabTT.MoveTo(ui.Point{X: tPlot1.Bounds.X + tPlot1.Bounds.W*0.125, Y: tPlot1.Bounds.Y + tPlot1.Bounds.H*0.5})
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot0") {
		t.Fatalf("hovering another slot on a Tab-focused bar must switch tooltip to hovered slot; tips=%v", tips)
	}
	tabTT.Key(0, ui.KeyLeft)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("expected Left arrow to resume keyboard inspection at Row1 Slot2; tips=%v", tips)
	}

	// 5. Hovering Row Two while Row One holds keyboard focus suppresses Row One on the first frame.
	tabTT.MoveTo(ui.Point{X: tPlot2.Bounds.X + tPlot2.Bounds.W*0.375, Y: tPlot2.Bounds.Y + tPlot2.Bounds.H*0.5})
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("first frame hovering Row Two should show only Row Two tooltip; tips=%v", tips)
	}
	tabTT.MoveTo(ui.Point{X: 2, Y: 2})
	tabTT.Advance(250 * time.Millisecond)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("after Row Two leave-grace elapses under ReduceMotion, Row One keyboard tooltip must recover; tips=%v", tips)
	}

	// Re-hover Row Two and unmount it: Row One keyboard tooltip must recover cleanly.
	tabTT.MoveTo(ui.Point{X: tPlot2.Bounds.X + tPlot2.Bounds.W*0.375, Y: tPlot2.Bounds.Y + tPlot2.Bounds.H*0.5})
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("expected Row Two tooltip before unmount; tips=%v", tips)
	}
	showTabRow2Sig.Set(false)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("unmounting hovered Row Two must restore Row One keyboard tooltip; tips=%v", tips)
	}

	// 6. StyleStrip vs StyleBlock with ShowLegend=false must render distinct plot heights and pixels.
	segs := sampleBarSegments()
	measurePlot := func(st statusbar.Style) (float32, []byte) {
		stTT := testkit.New(t, func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
					statusbar.Bar(segs, statusbar.Options{
						Label:      prop.Str("Styled"),
						Style:      st,
						ShowLegend: false,
					})
				})
			})
		}, testkit.WithSize(480, 120))
		stTT.SetLocale("en")
		stTT.MoveTo(ui.Point{X: 2, Y: 2})
		stTT.Frame()
		node, ok := stTT.AccessByRole(ui.RoleGroup, "Styled")
		if !ok {
			t.Fatalf("missing Styled plot for style %v", st)
		}
		img := stTT.Image()
		r := node.Bounds
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(img.Bounds().Dx(), int(r.X+r.W)), min(img.Bounds().Dy(), int(r.Y+r.H))
		var out []byte
		for y := y0; y < y1; y++ {
			off := y*img.Stride + x0*4
			out = append(out, img.Pix[off:off+(x1-x0)*4]...)
		}
		return r.H, out
	}
	stripH, stripPix := measurePlot(statusbar.StyleStrip)
	blockH, blockPix := measurePlot(statusbar.StyleBlock)
	if stripH <= blockH {
		t.Fatalf("expected StyleStrip plot height (%.1f) > StyleBlock plot height (%.1f)", stripH, blockH)
	}
	if bytes.Equal(stripPix, blockPix) {
		t.Fatal("expected StyleStrip and StyleBlock plots to render distinct pixels without legend")
	}
}
