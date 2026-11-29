package status_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleBarSegments() []status.BarSegment {
	return []status.BarSegment{
		{ID: "p1", Label: "10:00", Status: status.BarOperational},
		{ID: "p2", Label: "10:10", Status: status.BarDegraded, Description: "Elevated tail latency"},
		{ID: "p3", Label: "10:20", Status: status.BarOutage, Description: "Upstream timeout"},
		{ID: "p4", Label: "10:30", Status: status.BarMaintenance, Description: "Scheduled reload"},
		{ID: "p5", Label: "10:40", Status: status.BarUnknown, Description: "Telemetry gap"},
	}
}

func TestBarDefaultStatusesAndCounts(t *testing.T) {
	var zhList, enList []status.BarStatus
	tt := ui.NewTester(func(c *ui.Context) {
		zhList = status.DefaultBarStatuses(c)
	}, 400, 120)
	tt.SetLocale("zh-Hans")
	tt.Frame()

	ttEn := ui.NewTester(func(c *ui.Context) {
		enList = status.DefaultBarStatuses(c)
	}, 400, 120)
	ttEn.SetLocale("en")
	ttEn.Frame()

	if len(zhList) != 5 || len(enList) != 5 {
		t.Fatalf("expected 5 built-in statuses, got zh=%d en=%d", len(zhList), len(enList))
	}
	sev := map[status.BarStatusID]int{}
	for _, st := range enList {
		if st.Label == "" {
			t.Fatalf("empty label for status %q", st.ID)
		}
		sev[st.ID] = st.Severity
	}
	if !(sev[status.BarOutage] > sev[status.BarDegraded] &&
		sev[status.BarDegraded] > sev[status.BarMaintenance] &&
		sev[status.BarMaintenance] > sev[status.BarUnknown] &&
		sev[status.BarUnknown] > sev[status.BarOperational]) {
		t.Fatalf("unexpected severity order: %+v", sev)
	}

	segs := append(sampleBarSegments(), status.BarSegment{ID: "p6", Label: "10:50", Status: "unrecognized"})
	counts := status.CountBarSegments(segs, nil)
	if counts[status.BarOperational] != 1 || counts[status.BarDegraded] != 1 ||
		counts[status.BarOutage] != 1 || counts[status.BarMaintenance] != 1 || counts[status.BarUnknown] != 2 {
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
		app := theme.NewAppearance(mode)
		for _, h := range heights {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(app.Theme)
				ui.Column(c).FillWidth().Padding(12).Gap(8).Children(func() {
					c.Key("empty")
					status.Bar(c, status.BarOptions{
						Height:     h,
						ShowLegend: true,
						Appearance: app,
					})
					c.Key("filled")
					status.Bar(c, status.BarOptions{
						Label:      "Gateway",
						Segments:   sampleBarSegments(),
						StartLabel: "50m ago",
						EndLabel:   "Now",
						Height:     h,
						ShowLegend: true,
						ShowCounts: true,
						Appearance: app,
					})
				})
			}, 480, 240)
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(24).Children(func() {
			c.Key("svc")
			status.Bar(c, status.BarOptions{
				Label:      "API Gateway",
				Segments:   segs,
				StartLabel: "10:00",
				EndLabel:   "10:40",
			})
		})
	}, 520, 220)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	// First settled mount with pointer outside plot must neither show a
	// phantom segment-0 tooltip nor schedule leave-grace wakeups.
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("unexpected tooltip on initial mount with pointer outside plot; texts=%v", tt.Texts())
	}
	if tt.FramePending() {
		t.Fatal("initial mount with pointer outside plot should not schedule delayed frames")
	}

	plot, ok := tt.AccessByRole(ui.RoleGroup, "API Gateway")
	if !ok {
		t.Fatalf("status bar plot not found; texts=%v", tt.Texts())
	}
	b := plot.Bounds
	// Hover over the third segment ("10:20", Outage, "Upstream timeout").
	midX := b.X + b.W*0.5
	midY := b.Y + b.H*0.5
	tt.Move(midX, midY)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatalf("expected RoleTooltip while hovering segment; texts=%v", tt.Texts())
	}
	if !tt.HasText("Upstream timeout") || !tt.HasText("10:20") {
		t.Fatalf("tooltip missing hovered segment details; texts=%v", tt.Texts())
	}

	// Move pointer away and advance past leave-grace + exit duration.
	tt.Move(2, 2)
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
	// Segment p5 has a unique description ("Telemetry gap") that does not
	// appear in the permanent endpoint labels.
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
	var insp1, insp2 status.BarInspection
	barInsp := &insp1
	segs := sampleBarSegments()
	showBar := true
	counts := status.CountBarSegments(segs, nil)

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Gap(100).Children(func() {
			c.Key("shared-legend")
			status.BarLegend(c, status.BarLegendOptions{
				Counts:       counts,
				ShowCounts:   true,
				Inspection:   &insp1,
				ReduceMotion: true,
			})
			if showBar {
				c.Key("bar-1")
				status.Bar(c, status.BarOptions{
					Label:        "Worker",
					Segments:     segs,
					Inspection:   barInsp,
					ReduceMotion: true,
				})
			}
		})
	}, 560, 320)
	tt.SetLocale("en")
	tt.Move(2, 2)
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

	if err := tt.Click("Outage 1"); err != nil {
		t.Fatalf("click Outage 1 legend pill: %v", err)
	}
	tt.Frame()
	if insp1.Pinned() != status.BarOutage || insp1.ActiveStatus() != status.BarOutage {
		t.Fatalf("expected pinned Outage, got pinned=%q active=%q", insp1.Pinned(), insp1.ActiveStatus())
	}

	// Clicking again unpins.
	if err := tt.Click("Outage 1"); err != nil {
		t.Fatalf("second click Outage 1: %v", err)
	}
	tt.Frame()
	if insp1.Pinned() != "" {
		t.Fatalf("expected second click to clear pin, got %q", insp1.Pinned())
	}

	// Re-pin then clear with Escape.
	if err := tt.Click("Outage 1"); err != nil {
		t.Fatalf("re-pin Outage 1: %v", err)
	}
	tt.Frame()
	if insp1.Pinned() != status.BarOutage {
		t.Fatal("expected re-pin to succeed")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if insp1.Pinned() != "" {
		t.Fatalf("expected Escape to clear pin, got %q", insp1.Pinned())
	}

	// Capture idle Outage pill pixels while pointer is outside both controls.
	tt.Move(2, 2)
	tt.Frame()
	tt.Frame()
	idlePillPix := captureRegion(legendPill.Bounds)

	// Hover Outage segment on bar: connected legend pill must visibly highlight.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Worker")
	if !ok {
		t.Fatal("expected Worker plot")
	}
	b := plot.Bounds
	tt.Move(b.X+b.W*0.5, b.Y+b.H*0.5)
	tt.Frame()
	tt.Frame()
	hoveredPillPix := captureRegion(legendPill.Bounds)
	if bytes.Equal(idlePillPix, hoveredPillPix) {
		t.Fatal("expected hovering Outage bar segment to visibly highlight the Outage legend pill")
	}

	// Swap the bar's Inspection pointer while hovered: old inspection must release owner
	// and restore the legend pill to its idle appearance.
	barInsp = &insp2
	tt.Frame()
	tt.Frame()
	afterSwapPix := captureRegion(legendPill.Bounds)
	if !bytes.Equal(idlePillPix, afterSwapPix) {
		t.Fatal("expected swapping bar Inspection to release old hover highlight on original legend")
	}

	// Switch back to insp1, re-hover, then unmount bar: legend highlight must clear.
	barInsp = &insp1
	tt.Frame()
	tt.Frame()
	if bytes.Equal(idlePillPix, captureRegion(legendPill.Bounds)) {
		t.Fatal("expected bar hover to re-highlight legend after reconnecting insp1")
	}
	showBar = false
	tt.Frame()
	tt.Frame()
	afterUnmountPix := captureRegion(legendPill.Bounds)
	if !bytes.Equal(idlePillPix, afterUnmountPix) {
		t.Fatal("expected unmounting hovered bar to release legend highlight")
	}
}

func TestBarInPlaceUpdatesIdleZeroFramesHiddenAndDisabledSafety(t *testing.T) {
	segs := sampleBarSegments()
	disabled := false
	hidden := false
	reduce := false

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Disabled(disabled).Hidden(hidden).Children(func() {
			c.Key("live")
			status.Bar(c, status.BarOptions{
				Label:        "Scheduler",
				Segments:     segs,
				ReduceMotion: reduce,
			})
		})
	}, 480, 180)
	tt.SetLocale("en")
	tt.Frame()

	// Settled initial render must schedule zero idle animation frames.
	if tt.FramePending() {
		t.Fatal("settled initial bar should not schedule idle frames")
	}
	idlePix := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if tt.FramePending() || !bytes.Equal(idlePix, tt.Image().Pix) {
		t.Fatal("idle bar changed pixels or scheduled frames without input")
	}

	// Hover to open tooltip, then disable ancestor: tooltip must close.
	plot, ok := tt.AccessByRole(ui.RoleGroup, "Scheduler")
	if !ok {
		t.Fatal("expected Scheduler plot")
	}
	b := plot.Bounds
	tt.Move(b.X+b.W*0.5, b.Y+b.H*0.5)
	tt.Frame()
	if !tt.HasText("Upstream timeout") {
		t.Fatal("expected tooltip before disabling ancestor")
	}

	disabled = true
	tt.Frame()
	if tt.HasText("Upstream timeout") {
		t.Fatal("tooltip must close when ancestor is disabled")
	}

	disabled = false
	hidden = true
	tt.Frame()
	if tt.HasText("Upstream timeout") {
		t.Fatal("tooltip must remain closed while hidden")
	}

	// Live update status of stable ID p1 and verify smooth in-place settlement to idle.
	hidden = false
	tt.Move(2, 2)
	segs = append([]status.BarSegment(nil), segs...)
	segs[0].Status = status.BarOutage
	segs[0].Description = "Recovered check failed"
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("live color transition should settle to zero idle frames")
	}

	// Focus first segment via keyboard and verify updated description.
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.HasText("Recovered check failed") {
		t.Fatalf("expected updated description after live status change; texts=%v", tt.Texts())
	}

	// Custom status seed color and foreign appearance must fall back cleanly.
	reduce = true
	foreignApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	customTT := ui.NewTester(func(c *ui.Context) {
		status.Bar(c, status.BarOptions{
			Label: "Canary",
			Statuses: []status.BarStatus{
				{ID: "canary", Label: "Canary", Color: ui.Hex("#7c3aed"), Severity: 15},
			},
			Segments: []status.BarSegment{
				{ID: "c1", Label: "Now", Status: "canary"},
				{ID: "c2", Label: "Prev", Status: "missing-status"},
			},
			ShowLegend:   true,
			ShowCounts:   true,
			Appearance:   foreignApp,
			ReduceMotion: reduce,
		})
	}, 420, 180)
	customTT.SetLocale("en")
	customTT.Frame()
	if !strings.Contains(strings.Join(customTT.Texts(), " "), "Canary") {
		t.Fatalf("expected custom status label in legend; texts=%v", customTT.Texts())
	}
}

func TestBarDenseGeometryLTRAndRTL(t *testing.T) {
	segs := make([]status.BarSegment, 200)
	for i := range segs {
		segs[i] = status.BarSegment{
			ID:     "s-" + string(rune('a'+i%26)) + "-" + string(rune('0'+i/26)),
			Label:  "slot",
			Status: status.BarOperational,
		}
	}
	segs[0].Label = "first-slot"
	segs[0].Description = "First dense segment"
	segs[199].Label = "last-slot"
	segs[199].Status = status.BarOutage
	segs[199].Description = "Last dense segment"

	for _, dir := range []struct {
		name string
		val  ui.Direction
	}{
		{"LTR", ui.LeftToRight},
		{"RTL", ui.RightToLeft},
	} {
		t.Run(dir.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(24).Children(func() {
					ui.Box(c).Width(100).Children(func() {
						status.Bar(c, status.BarOptions{
							Label:        "Dense",
							Segments:     segs,
							ReduceMotion: true,
						})
					})
				})
			}, 360, 200)
			tt.SetLocale("en")
			tt.SetDirection(dir.val)
			tt.Move(2, 2)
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
			tt.Move(b.X+0.1, b.Y+b.H*0.5)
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
			tt.Move(b.X+b.W-0.1, b.Y+b.H*0.5)
			tt.Frame()
			if !tt.HasText(wantRight) {
				t.Fatalf("%s right edge expected %q; texts=%v", dir.name, wantRight, tt.Texts())
			}

			// Keyboard End key must inspect the final segment with tooltip inside viewport.
			tt.Move(2, 2)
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
	var insp status.BarInspection
	segs := sampleBarSegments()
	counts := status.CountBarSegments(segs, nil)
	hostEscapes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
			c.OnShortcut(0, ui.KeyEscape, func() {
				hostEscapes++
			})
			c.Key("legend")
			status.BarLegend(c, status.BarLegendOptions{
				Counts:       counts,
				ShowCounts:   true,
				Inspection:   &insp,
				ReduceMotion: true,
			})
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "Layered",
				Segments:     segs,
				Inspection:   &insp,
				ReduceMotion: true,
			})
		})
	}, 520, 220)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	// Pin Outage, then move focus to the bar plot (opening its period tooltip).
	if err := tt.Click("Outage 1"); err != nil {
		t.Fatalf("click Outage 1: %v", err)
	}
	tt.Frame()
	if insp.Pinned() != status.BarOutage {
		t.Fatalf("expected pinned Outage, got %q", insp.Pinned())
	}
	// Tab forward until the bar plot itself is focused and shows its tooltip.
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
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("1st Escape should close bar tooltip")
	}
	if insp.Pinned() != status.BarOutage || hostEscapes != 0 {
		t.Fatalf("1st Escape should preserve pin and not reach host; pinned=%q hostEscapes=%d", insp.Pinned(), hostEscapes)
	}

	// 2nd Escape: clears shared pin, does not hit host.
	tt.Key(0, ui.KeyEscape)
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
	var inspA, inspB status.BarInspection
	sibTT := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
			c.Key("group-a")
			status.BarLegend(c, status.BarLegendOptions{
				Statuses:     []status.BarStatus{{ID: "a-err", Label: "Alpha Err", Tone: status.BarToneDanger}},
				Inspection:   &inspA,
				ReduceMotion: true,
			})
			c.Key("group-b")
			status.BarLegend(c, status.BarLegendOptions{
				Statuses:     []status.BarStatus{{ID: "b-err", Label: "Beta Err", Tone: status.BarToneDanger}},
				Inspection:   &inspB,
				ReduceMotion: true,
			})
		})
	}, 420, 160)
	sibTT.SetLocale("en")
	sibTT.Frame()
	if err := sibTT.Click("Beta Err"); err != nil {
		t.Fatalf("click Beta Err: %v", err)
	}
	if err := sibTT.Click("Alpha Err"); err != nil {
		t.Fatalf("click Alpha Err: %v", err)
	}
	sibTT.Frame()
	sibTT.Key(0, ui.KeyEscape)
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
	var insp status.BarInspection
	segs := sampleBarSegments()
	counts := status.CountBarSegments(segs, nil)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Gap(10).Children(func() {
			c.Key("legend")
			status.BarLegend(c, status.BarLegendOptions{
				Counts:       counts,
				ShowCounts:   true,
				Inspection:   &insp,
				ReduceMotion: true,
			})
			c.Key("bar")
			status.Bar(c, status.BarOptions{
				Label:        "ActiveCheck",
				Segments:     segs,
				Inspection:   &insp,
				ReduceMotion: true,
			})
		})
	}, 520, 220)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	if err := tt.Click("Outage 1"); err != nil {
		t.Fatalf("click Outage 1: %v", err)
	}
	tt.Frame()
	plot, ok := tt.AccessByRole(ui.RoleGroup, "ActiveCheck")
	if !ok {
		t.Fatal("expected ActiveCheck plot")
	}
	tt.Move(plot.Bounds.X+plot.Bounds.W*0.5, plot.Bounds.Y+plot.Bounds.H*0.5)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected tooltip while window is active")
	}

	tt.SetWindowActive(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip must dismiss when window becomes inactive")
	}
	if insp.Pinned() != status.BarOutage {
		t.Fatalf("explicit pin should survive window deactivation, got %q", insp.Pinned())
	}
	tt.SetWindowActive(true)
	tt.Frame()

	// 2. Mixed dictionaries: a subscribing Bar with default statuses must never wipe a custom
	// status pinned on a shared BarLegend, in either build order.
	customStatuses := []status.BarStatus{
		{ID: status.BarOperational, Label: "Operational", Tone: status.BarToneSuccess, Severity: 0},
		{ID: "canary", Label: "Canary", Color: ui.Hex("#7c3aed"), Severity: 25},
	}
	for _, legendFirst := range []bool{true, false} {
		var shared status.BarInspection
		mixTT := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Padding(16).Gap(8).Children(func() {
				renderLegend := func() {
					c.Key("mix-legend")
					status.BarLegend(c, status.BarLegendOptions{
						Statuses:     customStatuses,
						Inspection:   &shared,
						ReduceMotion: true,
					})
				}
				renderBar := func() {
					c.Key("mix-bar")
					status.Bar(c, status.BarOptions{
						Label:        "DefaultDictBar",
						Segments:     segs,
						Inspection:   &shared,
						ReduceMotion: true,
					})
				}
				if legendFirst {
					renderLegend()
					renderBar()
				} else {
					renderBar()
					renderLegend()
				}
			})
		}, 480, 200)
		mixTT.SetLocale("en")
		mixTT.Frame()
		if err := mixTT.Click("Canary"); err != nil {
			t.Fatalf("legendFirst=%v click Canary: %v", legendFirst, err)
		}
		mixTT.Frame()
		mixTT.Frame()
		if shared.Pinned() != "canary" {
			t.Fatalf("legendFirst=%v: subscribing default bar wiped custom pin; got %q", legendFirst, shared.Pinned())
		}
	}

	// 3. Late-disabled ancestor + simultaneous clear to empty segments + re-enable
	// must recover the built-in legend to enabled state.
	var recoveryInsp status.BarInspection
	ancDisabled := true
	curSegs := segs
	recTT := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Disabled(ancDisabled).Children(func() {
			c.Key("rec-bar")
			status.Bar(c, status.BarOptions{
				Label:        "Recoverable",
				Segments:     curSegs,
				ShowLegend:   true,
				Inspection:   &recoveryInsp,
				ReduceMotion: true,
			})
		})
	}, 520, 200)
	recTT.SetLocale("en")
	recTT.Frame()
	recTT.Frame()

	ancDisabled = false
	curSegs = nil
	recTT.Frame()
	recTT.Frame()
	if err := recTT.Click("Outage"); err != nil {
		t.Fatalf("expected built-in legend on empty bar to recover after ancestor re-enabled: %v", err)
	}
	recTT.Frame()
	if recoveryInsp.Pinned() != status.BarOutage {
		t.Fatalf("expected recovered empty-bar legend to accept pin, got %q", recoveryInsp.Pinned())
	}

	// 4. ReduceMotion keeps tooltips inspectable while scheduling zero animation frames.
	rmTT := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(16).Children(func() {
			status.Bar(c, status.BarOptions{
				Label:        "ReducedBar",
				Segments:     segs,
				ReduceMotion: true,
			})
		})
	}, 480, 180)
	rmTT.SetLocale("en")
	rmTT.Move(2, 2)
	rmTT.Frame()
	rmPlot, ok := rmTT.AccessByRole(ui.RoleGroup, "ReducedBar")
	if !ok {
		t.Fatal("expected ReducedBar plot")
	}
	rmTT.Move(rmPlot.Bounds.X+rmPlot.Bounds.W*0.5, rmPlot.Bounds.Y+rmPlot.Bounds.H*0.5)
	rmTT.Frame()
	if _, ok := rmTT.AccessByRole(ui.RoleTooltip, ""); !ok || !rmTT.HasText("Upstream timeout") {
		t.Fatalf("ReduceMotion must still display period tooltip; ok=%v texts=%v", ok, rmTT.Texts())
	}
	if rmTT.FramePending() {
		t.Fatal("ReduceMotion tooltip must not schedule animation frames")
	}
}

func TestBarPointerClickNoStickyFocusSingleTooltipAndStyles(t *testing.T) {
	row1Segs := []status.BarSegment{
		{ID: "r1-0", Label: "10:00", Status: status.BarOperational, Description: "Row1 Slot0"},
		{ID: "r1-1", Label: "10:10", Status: status.BarDegraded, Description: "Row1 Slot1"},
		{ID: "r1-2", Label: "10:20", Status: status.BarOutage, Description: "Row1 Slot2"},
		{ID: "r1-3", Label: "10:30", Status: status.BarOperational, Description: "Row1 EndSlot"},
	}
	row2Segs := []status.BarSegment{
		{ID: "r2-0", Label: "10:00", Status: status.BarOperational, Description: "Row2 Slot0"},
		{ID: "r2-1", Label: "10:10", Status: status.BarMaintenance, Description: "Row2 Slot1"},
		{ID: "r2-2", Label: "10:20", Status: status.BarOperational, Description: "Row2 Slot2"},
		{ID: "r2-3", Label: "10:30", Status: status.BarOperational, Description: "Row2 EndSlot"},
	}
	showRow2 := true

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(24).Gap(20).Children(func() {
			c.Key("row-1")
			status.Bar(c, status.BarOptions{
				Label:        "Row One",
				Segments:     row1Segs,
				ReduceMotion: true,
			})
			if showRow2 {
				c.Key("row-2")
				status.Bar(c, status.BarOptions{
					Label:        "Row Two",
					Segments:     row2Segs,
					ReduceMotion: true,
				})
			}
		})
	}, 520, 260)
	tt.SetLocale("en")
	tt.Move(2, 2)
	tt.Frame()

	plot1, ok := tt.AccessByRole(ui.RoleGroup, "Row One")
	if !ok {
		t.Fatal("expected Row One plot")
	}
	plot2, ok := tt.AccessByRole(ui.RoleGroup, "Row Two")
	if !ok {
		t.Fatal("expected Row Two plot")
	}

	tooltips := func(tester *ui.Tester) []string {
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
	tt.ClickAt(slot1X, slot1Y)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot1") || strings.Contains(tips[0], "Row1 EndSlot") {
		t.Fatalf("pointer click on slot 1 must show only slot 1 tooltip; tips=%v", tips)
	}

	// 2. Single-frame handoff A -> B (within leave-grace window, single Frame):
	// Row One's tooltip must yield on the very first handoff frame with zero overlap.
	row2Slot1X := plot2.Bounds.X + plot2.Bounds.W*0.375
	row2Slot1Y := plot2.Bounds.Y + plot2.Bounds.H*0.5
	tt.Move(row2Slot1X, row2Slot1Y)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("A->B first handoff frame must mount only Row Two tooltip; tips=%v", tips)
	}

	// Single-frame reverse handoff B -> A (single Frame): Row Two yields immediately.
	tt.Move(slot1X, slot1Y)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot1") {
		t.Fatalf("B->A first handoff frame must mount only Row One tooltip; tips=%v", tips)
	}

	// Moving pointer to empty area after a click leaves zero tooltips once grace elapses.
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 0 {
		t.Fatalf("expected no sticky tooltip after pointer click and exit; tips=%v", tips)
	}

	// 3. Pressing Right arrow after clicking Row One slot 1 continues smoothly to slot 2.
	tt.ClickAt(slot1X, slot1Y)
	tt.Frame()
	tt.Move(2, 2)
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if tips := tooltips(tt); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("expected Right arrow after clicking slot 1 to inspect slot 2; tips=%v", tips)
	}

	// 4. Tab focus on Row One -> move pointer onto a different slot on the SAME bar:
	// pointer hover must override keyboard tooltip, then arrow key resumes keyboard mode.
	tt.Move(2, 2)
	tt.Frame()
	tabTT := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).FillWidth().Padding(24).Gap(20).Children(func() {
			c.Key("tab-row-1")
			status.Bar(c, status.BarOptions{
				Label:        "Tab Row One",
				Segments:     row1Segs,
				ReduceMotion: true,
			})
			if showRow2 {
				c.Key("tab-row-2")
				status.Bar(c, status.BarOptions{
					Label:        "Tab Row Two",
					Segments:     row2Segs,
					ReduceMotion: true,
				})
			}
		})
	}, 520, 260)
	tabTT.SetLocale("en")
	tabTT.Move(2, 2)
	tabTT.Frame()
	tPlot1, _ := tabTT.AccessByRole(ui.RoleGroup, "Tab Row One")
	tPlot2, _ := tabTT.AccessByRole(ui.RoleGroup, "Tab Row Two")

	tabTT.Key(0, ui.KeyTab)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 EndSlot") {
		t.Fatalf("expected Tab to inspect Row1 EndSlot; tips=%v", tips)
	}
	// Sweep mouse onto slot 0 of the same focused bar.
	tabTT.Move(tPlot1.Bounds.X+tPlot1.Bounds.W*0.125, tPlot1.Bounds.Y+tPlot1.Bounds.H*0.5)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot0") {
		t.Fatalf("hovering another slot on a Tab-focused bar must switch tooltip to hovered slot; tips=%v", tips)
	}
	// Pressing Left arrow resumes keyboard navigation from keyboard cursor (3 -> 2).
	tabTT.Key(0, ui.KeyLeft)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("expected Left arrow to resume keyboard inspection at Row1 Slot2; tips=%v", tips)
	}

	// 5. Hovering Row Two while Row One holds keyboard focus suppresses Row One on the
	// first frame; exiting Row Two past leave-grace recovers Row One under ReduceMotion.
	tabTT.Move(tPlot2.Bounds.X+tPlot2.Bounds.W*0.375, tPlot2.Bounds.Y+tPlot2.Bounds.H*0.5)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("first frame hovering Row Two should show only Row Two tooltip; tips=%v", tips)
	}
	tabTT.Move(2, 2)
	tabTT.Advance(250 * time.Millisecond)
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("after Row Two leave-grace elapses under ReduceMotion, Row One keyboard tooltip must recover; tips=%v", tips)
	}

	// Re-hover Row Two and unmount it: Row One keyboard tooltip must recover cleanly.
	tabTT.Move(tPlot2.Bounds.X+tPlot2.Bounds.W*0.375, tPlot2.Bounds.Y+tPlot2.Bounds.H*0.5)
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row2 Slot1") {
		t.Fatalf("expected Row Two tooltip before unmount; tips=%v", tips)
	}
	showRow2 = false
	tabTT.Frame()
	if tips := tooltips(tabTT); len(tips) != 1 || !strings.Contains(tips[0], "Row1 Slot2") {
		t.Fatalf("unmounting hovered Row Two must restore Row One keyboard tooltip; tips=%v", tips)
	}

	// 6. BarStyleStrip vs BarStyleBlock with ShowLegend=false must render distinct plot heights and pixels.
	segs := sampleBarSegments()
	measurePlot := func(st status.BarStyle) (float32, []byte) {
		stTT := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).FillWidth().Padding(16).Children(func() {
				status.Bar(c, status.BarOptions{
					Label:        "Styled",
					Segments:     segs,
					Style:        st,
					ShowLegend:   false,
					ReduceMotion: true,
				})
			})
		}, 480, 120)
		stTT.SetLocale("en")
		stTT.Move(2, 2)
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
	stripH, stripPix := measurePlot(status.BarStyleStrip)
	blockH, blockPix := measurePlot(status.BarStyleBlock)
	if stripH <= blockH {
		t.Fatalf("expected BarStyleStrip plot height (%.1f) > BarStyleBlock plot height (%.1f)", stripH, blockH)
	}
	if bytes.Equal(stripPix, blockPix) {
		t.Fatal("expected BarStyleStrip and BarStyleBlock plots to render distinct pixels without legend")
	}
}
