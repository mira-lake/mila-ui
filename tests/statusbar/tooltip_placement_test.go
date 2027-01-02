package statusbar_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBarTooltipAlignedInsideTranslatedContainer(t *testing.T) {
	segments := []statusbar.Segment{
		{ID: "s0", Label: "10:00", Status: statusbar.Operational, Description: "All checks green"},
		{ID: "s1", Label: "10:10", Status: statusbar.Degraded, Description: "Elevated latency"},
		{ID: "s2", Label: "10:20", Status: statusbar.Operational, Description: "Recovered"},
	}
	offsetY := ui.NewSignal[float32](140)

	tt := testkit.New(t, func() {
		ui.Box().Style(
			s.Width(400),
			s.Dynamic(func() s.Attr { return s.Translate(0, offsetY.Get()) }),
		).Children(func() {
			statusbar.Bar(segments, statusbar.Options{
				Label: prop.Str("TranslatedBar"),
			})
		})
	}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.SettleFrames(3)

	findBar := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "TranslatedBar") {
				return node
			}
		}
		t.Fatal("missing TranslatedBar plot")
		return ui.AccessInfo{}
	}

	bar := findBar()
	if bar.Bounds.Y < 139 {
		t.Fatalf("translated bar bounds = %+v, want Y >= 140", bar.Bounds)
	}

	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.5, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)

	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected tooltip when hovering bar inside translated container")
	}
	wantTop := bar.Bounds.Y + bar.Bounds.H + theme.SpaceInline
	if dy := math.Abs(float64(tip.Bounds.Y - wantTop)); dy > 2 {
		t.Fatalf("tooltip misaligned inside s.Translate(0, 140): bar=%+v tooltip=%+v wantTop=%.1f (|dy|=%.1f)",
			bar.Bounds, tip.Bounds, wantTop, dy)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled tooltip inside translated container left pending work: frameRequested=%t timers=%d",
			tt.FrameRequested(), tt.Timers())
	}

	// Moving the translated container dynamically keeps the tooltip aligned and settles cleanly.
	offsetY.Set(200)
	tt.SettleFrames(3)
	bar = findBar()
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.5, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)
	tip, ok = tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected tooltip after updating container translation")
	}
	wantTop = bar.Bounds.Y + bar.Bounds.H + theme.SpaceInline
	if dy := math.Abs(float64(tip.Bounds.Y - wantTop)); dy > 2 {
		t.Fatalf("tooltip misaligned after dynamic translate update: bar=%+v tooltip=%+v wantTop=%.1f (|dy|=%.1f)",
			bar.Bounds, tip.Bounds, wantTop, dy)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled tooltip after dynamic translate left pending work: frameRequested=%t timers=%d",
			tt.FrameRequested(), tt.Timers())
	}
}

func TestBarTooltipClearsMeasuredSizeOnClose(t *testing.T) {
	segments := []statusbar.Segment{
		{
			ID:          "tall",
			Label:       "10:00",
			Status:      statusbar.Outage,
			Description: "Primary gateway experienced elevated error rates across three availability zones during failover recovery and traffic rebalancing.",
		},
		{
			ID:     "short",
			Label:  "10:10",
			Status: statusbar.Operational,
		},
	}

	// Window height 164 with plot at Y=74, H=28 leaves 48 DIP below (enough for
	// the single-line short tooltip, too tight for the 3-line tall tooltip) and
	// 60 DIP above.
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(74, 16, 0, 16)).Children(func() {
			statusbar.Bar(segments, statusbar.Options{
				Label: prop.Str("SizeResetBar"),
			})
		})
	}, testkit.WithSize(420, 164), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.SettleFrames(3)

	findBar := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "SizeResetBar") {
				return node
			}
		}
		t.Fatal("missing SizeResetBar plot")
		return ui.AccessInfo{}
	}
	bar := findBar()

	// 1. Open the tall card first so its measured height flips the tooltip above the bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.25, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)
	tallTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected tall tooltip")
	}
	if tallTip.Bounds.Y >= bar.Bounds.Y {
		t.Fatalf("tall tooltip should flip above bar when below room is tight: bar=%+v tip=%+v", bar.Bounds, tallTip.Bounds)
	}

	// 2. Dismiss the tooltip completely so the overlay unmounts.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Key(0, ui.KeyEscape)
	tt.SettleFrames(3)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("tooltip should be unmounted after leaving and dismissing")
	}

	// 3. Reopen directly on the short segment and verify the very first frame places
	// it below the bar rather than flipping above with the stale tall height.
	// MoveTo renders Frame 1 of the reopened tooltip.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.75, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	shortTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("expected short tooltip on first frame after reopen")
	}
	if shortTip.Bounds.Y < bar.Bounds.Y+bar.Bounds.H {
		t.Fatalf("short tooltip flipped above bar on first frame using stale tall height: bar=%+v tip=%+v",
			bar.Bounds, shortTip.Bounds)
	}
}

func TestBarTooltipAlignedInsideScaledContainer(t *testing.T) {
	segments := []statusbar.Segment{
		{ID: "s0", Label: "10:00", Status: statusbar.Operational, Description: "First"},
		{ID: "s1", Label: "10:10", Status: statusbar.Degraded, Description: "Middle"},
		{ID: "s2", Label: "10:20", Status: statusbar.Outage, Description: "Last"},
	}

	t.Run("static-scale-and-endpoints", func(t *testing.T) {
		tt := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(400),
				s.Scale(.5),
				s.Origin(0, 0),
				s.Translate(0, 140),
			).Children(func() {
				statusbar.Bar(segments, statusbar.Options{
					Label: prop.Str("ScaledBar"),
				})
			})
		}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.SettleFrames(3)

		findBar := func() ui.AccessInfo {
			t.Helper()
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "ScaledBar") {
					return node
				}
			}
			t.Fatal("missing ScaledBar plot")
			return ui.AccessInfo{}
		}

		bar := findBar()
		if math.Abs(float64(bar.Bounds.W-200)) > 1 || math.Abs(float64(bar.Bounds.H-14)) > 1 || math.Abs(float64(bar.Bounds.Y-140)) > 1 {
			t.Fatalf("unexpected scaled bar bounds: %+v", bar.Bounds)
		}

		// Middle segment: centered near X=100 and placed directly below visual bottom (Y~160).
		tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.5, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
		tt.SettleFrames(3)
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || !strings.Contains(tip.Name, "Middle") {
			t.Fatalf("expected Middle tooltip: ok=%v name=%q", ok, tip.Name)
		}
		wantTop := bar.Bounds.Y + bar.Bounds.H + theme.SpaceInline
		if dy := math.Abs(float64(tip.Bounds.Y - wantTop)); dy > 2 {
			t.Fatalf("scaled middle tooltip Y misaligned: bar=%+v tip=%+v wantTop=%.1f", bar.Bounds, tip.Bounds, wantTop)
		}
		tipCenterX := tip.Bounds.X + tip.Bounds.W/2
		wantCenterX := bar.Bounds.X + bar.Bounds.W/2
		if dx := math.Abs(float64(tipCenterX - wantCenterX)); dx > 2 {
			t.Fatalf("scaled middle tooltip X misaligned: center=%.1f want=%.1f bar=%+v tip=%+v",
				tipCenterX, wantCenterX, bar.Bounds, tip.Bounds)
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("settled scaled tooltip left pending work: frameRequested=%t timers=%d",
				tt.FrameRequested(), tt.Timers())
		}

		// First and last segments stay clamped inside the visual [0, 200] bounds.
		for _, tc := range []struct {
			relX float32
			want string
		}{{0.15, "First"}, {0.85, "Last"}} {
			tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*tc.relX, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
			tt.SettleFrames(3)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || !strings.Contains(tip.Name, tc.want) {
				t.Fatalf("expected %s tooltip: ok=%v name=%q", tc.want, ok, tip.Name)
			}
			if tip.Bounds.X < bar.Bounds.X-1 || tip.Bounds.X+tip.Bounds.W > bar.Bounds.X+bar.Bounds.W+1 {
				t.Fatalf("scaled %s tooltip escaped visual bounds: bar=%+v tip=%+v", tc.want, bar.Bounds, tip.Bounds)
			}
			if dy := math.Abs(float64(tip.Bounds.Y - wantTop)); dy > 2 {
				t.Fatalf("scaled %s tooltip Y misaligned: bar=%+v tip=%+v wantTop=%.1f", tc.want, bar.Bounds, tip.Bounds, wantTop)
			}
		}
	})

	t.Run("dynamic-scale-fixed-origin", func(t *testing.T) {
		scaleSig := ui.NewSignal[float32](1)
		tt := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(400),
				s.Origin(0, 0),
				s.Translate(0, 140),
				s.Dynamic(func() s.Attr { return s.Scale(scaleSig.Get()) }),
			).Children(func() {
				statusbar.Bar(segments, statusbar.Options{
					Label: prop.Str("DynamicScaledBar"),
				})
			})
		}, testkit.WithSize(460, 360), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.SettleFrames(3)

		findBar := func() ui.AccessInfo {
			t.Helper()
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "DynamicScaledBar") {
					return node
				}
			}
			t.Fatal("missing DynamicScaledBar plot")
			return ui.AccessInfo{}
		}

		// Scale down 1.0 -> 0.5 with fixed origin (0, 0): top-left LocalToWindow(0,0) does not move.
		bar := findBar()
		tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.5, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
		tt.SettleFrames(3)

		scaleSig.Set(0.5)
		tt.SettleFrames(3)
		bar = findBar()
		tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.5, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
		tt.SettleFrames(3)

		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || !strings.Contains(tip.Name, "Middle") {
			t.Fatalf("expected Middle tooltip after dynamic scale: ok=%v name=%q", ok, tip.Name)
		}
		wantTop := bar.Bounds.Y + bar.Bounds.H + theme.SpaceInline
		tipCenterX := tip.Bounds.X + tip.Bounds.W/2
		wantCenterX := bar.Bounds.X + bar.Bounds.W/2
		if math.Abs(float64(tip.Bounds.Y-wantTop)) > 2 || math.Abs(float64(tipCenterX-wantCenterX)) > 2 {
			t.Fatalf("tooltip did not realign after fixed-origin scale change: bar=%+v tip=%+v wantTop=%.1f wantCenterX=%.1f",
				bar.Bounds, tip.Bounds, wantTop, wantCenterX)
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("settled dynamic-scaled tooltip left pending work: frameRequested=%t timers=%d",
				tt.FrameRequested(), tt.Timers())
		}
	})
}

func TestBarTooltipDirectSwitchTallToShortAndSameSize(t *testing.T) {
	segments := []statusbar.Segment{
		{
			ID:          "tall",
			Label:       "10:00",
			Status:      statusbar.Outage,
			Description: "Primary gateway experienced elevated error rates across three availability zones during failover recovery and traffic rebalancing.",
		},
		{
			ID:     "short-a",
			Label:  "10:10",
			Status: statusbar.Operational,
		},
		{
			ID:     "short-b",
			Label:  "10:20",
			Status: statusbar.Operational,
		},
	}

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(74, 16, 0, 16)).Children(func() {
			statusbar.Bar(segments, statusbar.Options{
				Label: prop.Str("DirectSwitchBar"),
			})
		})
	}, testkit.WithSize(420, 164), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.SettleFrames(3)

	findBar := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "DirectSwitchBar") {
				return node
			}
		}
		t.Fatal("missing DirectSwitchBar plot")
		return ui.AccessInfo{}
	}
	bar := findBar()

	// 1. Settle on tall segment (left third) so tooltip flips above the bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.16, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)
	tallTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tallTip.Bounds.Y >= bar.Bounds.Y {
		t.Fatalf("precondition: tall tooltip should flip above bar: ok=%v bar=%+v tip=%+v", ok, bar.Bounds, tallTip.Bounds)
	}

	// 2. Move directly to short segment without leaving or closing: Frame 1 must place below bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.50, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	shortTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(shortTip.Name, "10:10") {
		t.Fatalf("expected short-a tooltip on direct switch: ok=%v name=%q", ok, shortTip.Name)
	}
	if shortTip.Bounds.Y < bar.Bounds.Y+bar.Bounds.H {
		t.Fatalf("direct tall->short switch flipped above bar on first frame using stale tall height: bar=%+v tip=%+v",
			bar.Bounds, shortTip.Bounds)
	}
	tt.SettleFrames(3)
	settledA, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("missing settled short-a tooltip")
	}

	// 3. Move directly to another same-sized short segment: must settle to exact measured width and anchor right of A.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.84, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)
	settledB, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(settledB.Name, "10:20") {
		t.Fatalf("expected short-b tooltip: ok=%v name=%q", ok, settledB.Name)
	}
	if math.Abs(float64(settledB.Bounds.W-settledA.Bounds.W)) > 1 || settledB.Bounds.X <= settledA.Bounds.X {
		t.Fatalf("same-size switch lost exact measured width or anchor: A=%+v B=%+v", settledA.Bounds, settledB.Bounds)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled tooltip after same-size switch left pending work: frameRequested=%t timers=%d",
			tt.FrameRequested(), tt.Timers())
	}
}

func TestBarTooltipDirectSwitchBetweenMultiLineAndSingleLineDescriptions(t *testing.T) {
	segments := []statusbar.Segment{
		{
			ID:          "tall",
			Label:       "10:00",
			Status:      statusbar.Outage,
			Description: "Primary gateway experienced elevated error rates across three availability zones during failover recovery and traffic rebalancing.",
		},
		{
			ID:          "short-desc",
			Label:       "10:10",
			Status:      statusbar.Operational,
			Description: "Recovered",
		},
	}

	// Window 420x174 with plot at Y=74, H=28 leaves 58 DIP below (fits 1-line
	// description, too tight for 3-line description) and 60 DIP above.
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(74, 16, 0, 16)).Children(func() {
			statusbar.Bar(segments, statusbar.Options{
				Label: prop.Str("DescSwitchBar"),
			})
		})
	}, testkit.WithSize(420, 174), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.SettleFrames(3)

	findBar := func() ui.AccessInfo {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "DescSwitchBar") {
				return node
			}
		}
		t.Fatal("missing DescSwitchBar plot")
		return ui.AccessInfo{}
	}
	bar := findBar()

	// 1. Settle on the 3-line description segment -> must flip above the bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.25, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tt.SettleFrames(3)
	tallTip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || tallTip.Bounds.Y >= bar.Bounds.Y {
		t.Fatalf("precondition: 3-line tooltip should flip above bar: ok=%v bar=%+v tip=%+v", ok, bar.Bounds, tallTip.Bounds)
	}

	// 2. Move directly to the 1-line description segment -> Frame 1 must place below bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.75, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	shortFrame1, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(shortFrame1.Name, "Recovered") {
		t.Fatalf("expected 1-line Recovered tooltip on direct switch: ok=%v name=%q", ok, shortFrame1.Name)
	}
	if shortFrame1.Bounds.Y < bar.Bounds.Y+bar.Bounds.H {
		t.Fatalf("3-line -> 1-line direct switch flipped above bar on Frame 1 using stale height: bar=%+v tip=%+v",
			bar.Bounds, shortFrame1.Bounds)
	}
	tt.SettleFrames(3)
	shortSettled, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || shortSettled.Bounds.Y < bar.Bounds.Y+bar.Bounds.H {
		t.Fatalf("settled 1-line tooltip should stay below bar: ok=%v bar=%+v tip=%+v", ok, bar.Bounds, shortSettled.Bounds)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled 1-line tooltip left pending work: frameRequested=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// 3. Move directly back to the 3-line description segment -> Frame 1 must flip above bar.
	tt.MoveTo(ui.Point{X: bar.Bounds.X + bar.Bounds.W*0.25, Y: bar.Bounds.Y + bar.Bounds.H*0.5})
	tallFrame1, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tallFrame1.Name, "Primary gateway") {
		t.Fatalf("expected 3-line tooltip on direct return switch: ok=%v name=%q", ok, tallFrame1.Name)
	}
	if tallFrame1.Bounds.Y >= bar.Bounds.Y {
		t.Fatalf("1-line -> 3-line direct switch stayed below bar on Frame 1 using stale height: bar=%+v tip=%+v",
			bar.Bounds, tallFrame1.Bounds)
	}
	tt.SettleFrames(3)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled 3-line tooltip after return switch left pending work: frameRequested=%t timers=%d", tt.FrameRequested(), tt.Timers())
	}

	// 4. Pure tone change without copy change keeps measured placement without shifting.
	toneSig := ui.NewSignal(statusbar.ToneSuccess)
	ttTone := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(74, 16, 0, 16)).Children(func() {
			statusbar.Bar(
				[]statusbar.Segment{{ID: "only", Label: "10:10", Status: statusbar.StatusID("custom"), Description: "Recovered"}},
				statusbar.Options{
					Label: prop.Str("ToneStableBar"),
					Statuses: func() []statusbar.Status {
						return []statusbar.Status{{ID: statusbar.StatusID("custom"), Label: "Custom", Tone: toneSig.Get()}}
					},
				},
			)
		})
	}, testkit.WithSize(420, 174), testkit.WithReduceMotion(true))
	ttTone.SetLocale("en")
	ttTone.MoveTo(ui.Point{X: 2, Y: 2})
	ttTone.SettleFrames(3)
	var toneBar ui.AccessInfo
	for _, node := range ttTone.AccessAll() {
		if node.Role == ui.RoleGroup && strings.HasPrefix(node.Name, "ToneStableBar") {
			toneBar = node
			break
		}
	}
	ttTone.MoveTo(ui.Point{X: toneBar.Bounds.X + toneBar.Bounds.W*0.5, Y: toneBar.Bounds.Y + toneBar.Bounds.H*0.5})
	ttTone.SettleFrames(3)
	beforeTone, ok := ttTone.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("missing ToneStableBar tooltip")
	}
	toneSig.Set(statusbar.ToneDanger)
	ttTone.Frame()
	afterTone, ok := ttTone.AccessByRole(ui.RoleTooltip, "")
	if !ok || afterTone.Bounds != beforeTone.Bounds {
		t.Fatalf("pure tone change shifted tooltip bounds: before=%+v after=%+v", beforeTone.Bounds, afterTone.Bounds)
	}
}
