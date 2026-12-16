package quotapool_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestDuplicateAndFallbackIDsNeverCollideOrPanic(t *testing.T) {
	pools := []quotapool.Pool{
		{
			ID:      "",
			Label:   "Anonymous First",
			Icon:    icons.Sun(),
			Primary: 70,
			Groups: []quotapool.Group{
				{ID: "", Title: "Anon Group", Windows: []quotapool.Window{
					{ID: "", Label: "Anon Win", Remaining: 70},
					{ID: "win-0-0", Label: "Explicit Win", Remaining: 40},
					{ID: "win-0-0", Label: "Dup Win", Remaining: 20},
				}},
				{ID: "group-0", Title: "Explicit Group", Windows: []quotapool.Window{
					{ID: "w1", Label: "G2 Win", Remaining: 55},
				}},
				{ID: "group-0", Title: "Dup Group", Windows: []quotapool.Window{
					{ID: "w1", Label: "G3 Win", Remaining: 35},
				}},
			},
		},
		{ID: "pool-0", Label: "Explicit PoolZero", Icon: icons.Globe(), Primary: 50},
		{ID: "pool-0", Label: "Duplicate PoolZero", Icon: icons.Star(), Primary: 30},
	}
	var state quotapool.RailState
	defer state.Reset()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.Frame()

	// Explicit state.Open("pool-0") must select pools[1] ("Explicit PoolZero"), not pools[0] (empty ID).
	state.Open("pool-0")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Explicit PoolZero"); !ok {
		t.Fatal("state.Open(\"pool-0\") should open explicit pool-0, not empty-ID item at index 0")
	}

	// Clicking pools[0] ("Anonymous First") opens its multi-group card without duplicate-key panics.
	if err := tt.Click("Anonymous First"); err != nil {
		t.Fatalf("click Anonymous First: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Explicit Win") || !tt.HasText("Dup Group") {
		t.Fatal("Anonymous First detail card missing expected colliding/duplicate group/window entries")
	}

	// Clicking duplicate pools[2] opens it independently without colliding with pools[1].
	if err := tt.Click("Duplicate PoolZero"); err != nil {
		t.Fatalf("click Duplicate PoolZero: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Duplicate PoolZero"); !ok {
		t.Fatal("clicking duplicate explicit ID pool should open its own detail card")
	}
}

func TestRailSwitchPoolResetsCardScrollPosition(t *testing.T) {
	makeTallPool := func(id, label, prefix string) quotapool.Pool {
		wins := make([]quotapool.Window, 0, 8)
		for i := range 8 {
			wins = append(wins, quotapool.Window{
				ID:        id + "-" + string(rune('0'+i)),
				Label:     prefix + " Window " + string(rune('1'+i)),
				Remaining: float64(80 - i*7),
			})
		}
		return quotapool.Pool{
			ID:      id,
			Label:   label,
			Icon:    icons.Globe(),
			Primary: 70,
			Groups:  []quotapool.Group{{ID: id + "-g", Windows: wins}},
		}
	}
	pools := []quotapool.Pool{
		makeTallPool("pool-a", "Pool A", "Alpha"),
		makeTallPool("pool-b", "Pool B", "Beta"),
	}
	data := ui.NewSignalFunc(pools, nil)
	var state quotapool.RailState
	defer state.Reset()

	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, data, quotapool.RailOptions{
				CardMaxHeight: 200,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(520, 320), testkit.WithoutTheme())
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Open Pool A and record its first row Y, then scroll down inside Pool A's card.
	tt.Click("Pool A")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	aFirst, ok := tt.AccessByRole(ui.RoleText, "Alpha Window 1")
	if !ok {
		t.Fatal("missing Alpha Window 1")
	}
	dlgA, _ := tt.AccessByRole(ui.RoleDialog, "Pool A")
	aInitialOffset := aFirst.Bounds.Y - dlgA.Bounds.Y
	x, y := dlgA.Bounds.X+dlgA.Bounds.W/2, dlgA.Bounds.Y+dlgA.Bounds.H/2
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Scroll(ui.Point{X: x, Y: y}, 0, 240)
	tt.Advance(350 * time.Millisecond)
	if state.OpenID() != "pool-a" {
		t.Fatal("the card closed while scrolling inside it")
	}
	aScrolled, _ := tt.AccessByRole(ui.RoleText, "Alpha Window 1")
	if aScrolled.Bounds.Y-dlgA.Bounds.Y >= aInitialOffset-10 {
		t.Fatalf("expected Pool A card to scroll down: initialOffset=%v afterWheelOffset=%v", aInitialOffset, aScrolled.Bounds.Y-dlgA.Bounds.Y)
	}

	visible := tt.MustAccessByRole(ui.RoleText, "Alpha Window 7")
	if visible.Offscreen {
		t.Fatal("scroll did not expose the later rows")
	}
	zero := 0
	for _, change := range []bool{false, true} {
		next := []quotapool.Pool{makeTallPool("pool-a", "Pool A", "Alpha"), makeTallPool("pool-b", "Pool B", "Beta")}
		if change {
			next[0].Groups[0].Windows[6].Remaining = 3
		}
		tt.AssertBudget("same pool reading", testkit.Budget{Made: &zero}, func() { data.Set(next); tt.Frame() })
		row := tt.MustAccessByRole(ui.RoleText, "Alpha Window 7")
		if row.Offscreen || row.Bounds.Y != visible.Bounds.Y {
			t.Fatalf("same pool update reset scroll, changed=%t before=%v after=%v", change, visible.Bounds, row.Bounds)
		}
		if change && !tt.HasText("97%") {
			t.Fatal("live reading did not update in place")
		}
	}

	// Switch to Pool B -> Pool B must start fresh at scroll Y=0 (first row at top of Pool B's dialog, not scrolled out).
	hoverButton(t, tt, "Pool B")
	tt.Advance(220 * time.Millisecond)
	dlgB, ok := tt.AccessByRole(ui.RoleDialog, "Pool B")
	if !ok {
		t.Fatal("missing Pool B dialog")
	}
	bFirst, ok := tt.AccessByRole(ui.RoleText, "Beta Window 1")
	if !ok {
		t.Fatal("missing Beta Window 1")
	}
	bOffset := bFirst.Bounds.Y - dlgB.Bounds.Y
	if bFirst.Offscreen || math.Abs(float64(bOffset-aInitialOffset)) > 4 {
		t.Fatalf("Pool B inherited Pool A's scrolled offset: aInitialOffset=%v bOffset=%v offscreen=%v", aInitialOffset, bOffset, bFirst.Offscreen)
	}
}

func TestRailAlignBottomStartsAtEndAndFollowsUntilUserScrollsUp(t *testing.T) {
	pools := makeTwelvePools()
	data := ui.NewSignalFunc(pools, nil)
	var state quotapool.RailState
	defer state.Reset()

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(52), s.Height(165), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, data, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
		})
	}, testkit.WithSize(260, 180), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 6 {
		tt.Advance(16 * time.Millisecond)
	}

	if state.Scroll().MaxY() <= 0 {
		t.Fatalf("expected overflow for 12 pools in 165 DIP rail, got MaxY=%v", state.Scroll().MaxY())
	}
	if math.Abs(float64(state.Scroll().Y()-state.Scroll().MaxY())) > 2 {
		t.Fatalf("AlignBottom overflowing rail should start scrolled to bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}
	volc, ok := tt.AccessByRole(ui.RoleButton, "Summit")
	if !ok || volc.Offscreen {
		t.Fatalf("bottommost pool Summit should be visible at initial bottom scroll: ok=%v node=%+v", ok, volc)
	}

	// Adding a 13th pool while at bottom keeps rail anchored to the new bottom.
	prevMaxY := state.Scroll().MaxY()
	pools = append(pools, quotapool.Pool{ID: "p-m", Label: "Extra 13", Icon: icons.Sun(), Primary: 55})
	data.Set(pools)
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.Scroll().MaxY() <= prevMaxY {
		t.Fatalf("expected MaxY to grow after appending 13th pool: prev=%v now=%v", prevMaxY, state.Scroll().MaxY())
	}
	if math.Abs(float64(state.Scroll().Y()-state.Scroll().MaxY())) > 2 {
		t.Fatalf("AlignBottom should follow bottom on append when already at bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}

	// User scrolls up -> reading position must be preserved when another pool is appended.
	tt.Scroll(ui.Point{X: 26, Y: 80}, 0, -180)
	tt.Advance(600 * time.Millisecond)
	if state.Scroll().Y() >= state.Scroll().MaxY()-20 {
		t.Fatalf("wheel up should move scroll away from bottom: Y=%v MaxY=%v", state.Scroll().Y(), state.Scroll().MaxY())
	}
	savedY := state.Scroll().Y()
	pools = append(pools, quotapool.Pool{ID: "p-n", Label: "Extra 14", Icon: icons.Globe(), Primary: 45})
	data.Set(pools)
	tt.Frame()
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}
	if math.Abs(float64(state.Scroll().Y()-savedY)) > 2 {
		t.Fatalf("AlignBottom should preserve user scroll position after scrolling up: savedY=%v nowY=%v MaxY=%v", savedY, state.Scroll().Y(), state.Scroll().MaxY())
	}
}

func TestRailScrollsManyPoolsAndThemesRenderCleanly(t *testing.T) {
	pools := make([]quotapool.Pool, 0, 14)
	icons := []*ui.SVG{icons.Sun(), icons.Globe(), icons.Flower(), icons.Star(), icons.Layers(), icons.Moon()}
	for i := range 14 {
		pools = append(pools, quotapool.Pool{
			ID:           "p-" + string(rune('a'+i)),
			Label:        "Provider " + string(rune('A'+i)),
			Icon:         icons[i%len(icons)],
			Primary:      float64((i * 17) % 101),
			HasSecondary: i%2 == 0,
			Secondary:    float64((i * 29) % 101),
		})
	}

	for _, dark := range []bool{false, true} {
		var state quotapool.RailState
		tt := testkit.New(t, func() {
			if dark {
				ui.Current().SetTheme(theme.Theme(true))
			} else {
				ui.Current().SetTheme(theme.Theme(false))
			}
			ui.Box().Style(s.Width(52), s.Height(240), s.Background(s.Palette.Background)).Children(func() {
				quotapool.Rail(&state, pools, quotapool.RailOptions{
					Variant:     quotapool.VariantSubmergedLogo,
					AlignBottom: true,
				})
			})
		}, testkit.WithSize(400, 320), testkit.WithoutTheme())
		for range 5 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll().MaxY() <= 0 {
			t.Fatalf("dark=%v: expected 14 pools inside 240 DIP height to overflow and scroll (MaxY=%v)", dark, state.Scroll().MaxY())
		}
		if strings.TrimSpace(state.OpenID()) != "" {
			t.Fatalf("unexpected open state: %q", state.OpenID())
		}
		// Real wheel scroll upward reveals earlier items and settles with zero idle frames.
		beforeY := state.Scroll().Y()
		tt.Scroll(ui.Point{X: 26, Y: 120}, 0, -200)
		for range 4 {
			tt.Advance(16 * time.Millisecond)
		}
		if state.Scroll().Y() >= beforeY {
			t.Fatalf("dark=%v: expected wheel input to scroll rail upward: before=%v after=%v", dark, beforeY, state.Scroll().Y())
		}
		tt.Advance(1 * time.Second)
		if pending(tt) {
			t.Fatalf("dark=%v: idle quota rail should not schedule continuous frames", dark)
		}
		state.Reset()
	}
}

func TestRailAlignBottomAnchorsPoolsToLowerEdge(t *testing.T) {
	pools := samplePools()[:3]
	var state quotapool.RailState
	defer state.Reset()

	tt := testkit.New(t, func() {
		ui.Box().Style(s.Width(52), s.Height(480), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
			})
		})
	}, testkit.WithSize(400, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	rail, ok := tt.AccessByRole(ui.RoleGroup, "Subscription quota pools")
	if !ok {
		t.Fatal("missing quota rail group")
	}
	lastBtn, ok := tt.AccessByRole(ui.RoleButton, "Canyon")
	if !ok {
		t.Fatal("missing bottommost pool button")
	}
	gapToBottom := (rail.Bounds.Y + rail.Bounds.H) - (lastBtn.Bounds.Y + lastBtn.Bounds.H)
	if gapToBottom < 6 || gapToBottom > 14 {
		t.Fatalf("expected AlignBottom to anchor pools near rail bottom (gap ~10 DIP): rail=%+v lastBtn=%+v gap=%v",
			rail.Bounds, lastBtn.Bounds, gapToBottom)
	}
	if pending(tt) {
		t.Fatal("AlignBottom rail should settle with zero idle frames")
	}
}

func TestRailClickDismissAndReHoverNeverLocks(t *testing.T) {
	pools := samplePools()
	var state quotapool.RailState
	defer state.Reset()
	refreshCalls := 0
	var lastRefreshID string
	refreshingID := ui.NewSignal("")

	tt := testkit.New(t, func() {
		viewPools := func() []quotapool.Pool {
			viewPools := make([]quotapool.Pool, len(pools))
			copy(viewPools, pools)
			for i := range viewPools {
				if viewPools[i].ID == refreshingID.Get() {
					viewPools[i].Refreshing = true
				}
			}
			return viewPools
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, viewPools, quotapool.RailOptions{
				Variant:     quotapool.VariantCornerBadge,
				AlignBottom: true,
				OnRefresh: func(p quotapool.Pool) {
					refreshCalls++
					lastRefreshID = p.ID
					refreshingID.Set(p.ID)
				},
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace canvas")
		})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 1: Click Beacon -> opens and immediately triggers refresh.
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	tt.Advance(16 * time.Millisecond)
	if state.OpenID() != "beacon" || refreshCalls != 1 || lastRefreshID != "beacon" {
		t.Fatalf("click should open Beacon and fire OnRefresh once: open=%q calls=%d last=%q", state.OpenID(), refreshCalls, lastRefreshID)
	}
	if !tt.HasText("Refreshing…") {
		t.Fatal("opened card should display Refreshing indicator while pool.Refreshing is true")
	}
	// Clear refreshing state and verify card settles.
	refreshingID.Set("")
	for range 30 {
		tt.Advance(16 * time.Millisecond)
	}

	// Step 2: Move outside and click canvas to dismiss.
	outsidePt := ui.Point{X: beacon.Bounds.X + beacon.Bounds.W + 420, Y: beacon.Bounds.Center().Y}
	tt.MoveTo(outsidePt)
	tt.Advance(16 * time.Millisecond)
	tt.ClickAt(outsidePt)
	if state.OpenID() != "" || state.Pinned() {
		t.Fatalf("outside click should dismiss without waiting for the leave timer: state=%+v", state)
	}
	for range 40 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconRest, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconRest.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon should return to resting 36 DIP size after outside dismiss, got %+v", beaconRest.Bounds)
	}

	// Step 3: Hover Beacon again -> magnifies cleanly -> move away -> returns cleanly to 36 DIP (no lockup!).
	tt.MoveTo(beaconRest.Bounds.Center())
	for range 20 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconHovered, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if beaconHovered.Bounds.W <= quotapool.DefaultSize+2 {
		t.Fatalf("expected Beacon to magnify on hover after dismiss, got %+v", beaconHovered.Bounds)
	}
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconAfterLeave, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconAfterLeave.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon locked magnified after leaving hover: got %+v", beaconAfterLeave.Bounds)
	}
	if pending(tt) {
		t.Fatal("rail should settle with zero idle frames after leaving hover")
	}

	// Step 4: Click Beacon again, dismiss via X close button, move away -> must NOT stay stuck zoomed!
	tt.ClickAt(beaconAfterLeave.Bounds.Center())
	for range 15 {
		tt.Advance(16 * time.Millisecond)
	}
	if state.OpenID() != "beacon" || refreshCalls != 2 {
		t.Fatalf("re-clicking Beacon after dismiss should re-open and refresh again: open=%q calls=%d", state.OpenID(), refreshCalls)
	}
	refreshingID.Set("")
	if err := tt.Click("Close quota details"); err != nil {
		t.Fatalf("click X close button: %v", err)
	}
	tt.MoveTo(ui.Point{X: 480, Y: 240})
	for range 45 {
		tt.Advance(16 * time.Millisecond)
	}
	beaconAfterX, _ := tt.AccessByRole(ui.RoleButton, "Beacon")
	if math.Abs(float64(beaconAfterX.Bounds.W-quotapool.DefaultSize)) > 0.5 {
		t.Fatalf("Beacon stayed stuck zoomed after X close: got %+v", beaconAfterX.Bounds)
	}
	if pending(tt) {
		t.Fatal("rail should settle with zero idle frames after X close")
	}
}

func TestRailPopoverTracksClickedPoolInTallTwelvePoolRail(t *testing.T) {
	pools := makeTwelvePools()
	var state quotapool.RailState
	defer state.Reset()

	// Tall 720 DIP window where all 12 pools fit without scrolling (MaxY == 0).
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{
				Variant:     quotapool.VariantSubmergedLogo,
				AlignBottom: true,
			})
			ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Label("Workspace")
		})
	}, testkit.WithSize(640, 720), testkit.WithoutTheme())
	tt.SetLocale("en")
	for range 4 {
		tt.Advance(16 * time.Millisecond)
	}

	// 1. Click bottommost pool (Summit) -> popover bottom aligns near bottom.
	volc, ok := tt.AccessByRole(ui.RoleButton, "Summit")
	if !ok {
		t.Fatal("missing Summit button")
	}
	tt.ClickAt(volc.Bounds.Center())
	for range 10 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgVolc, ok := tt.AccessByRole(ui.RoleDialog, "Summit")
	if !ok {
		t.Fatal("missing Summit dialog")
	}
	volcBottomDiff := math.Abs(float64((dlgVolc.Bounds.Y + dlgVolc.Bounds.H) - (volc.Bounds.Y + volc.Bounds.H)))
	if volcBottomDiff > 24 {
		t.Fatalf("Summit popover should align near bottom trigger: trigger=%+v dlg=%+v", volc.Bounds, dlgVolc.Bounds)
	}

	// 2. Switch to topmost pool (Aurora), then 2nd pool (Beacon) ->
	// popover must stay right beside Beacon at the top, never stuck at rail bottom.
	aurora, _ := tt.AccessByRole(ui.RoleButton, "Aurora")
	tt.ClickAt(aurora.Bounds.Center())
	for range 8 {
		tt.Advance(16 * time.Millisecond)
	}
	beacon, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
	if !ok {
		t.Fatal("missing Beacon button")
	}
	tt.ClickAt(beacon.Bounds.Center())
	for range 12 {
		tt.Advance(16 * time.Millisecond)
	}
	dlgBeacon, ok := tt.AccessByRole(ui.RoleDialog, "Beacon")
	if !ok {
		t.Fatal("missing Beacon dialog")
	}
	if math.Abs(float64(dlgBeacon.Bounds.Y-beacon.Bounds.Y)) > 36 {
		t.Fatalf("Beacon popover drifted away from 2nd icon: beacon=%+v dlg=%+v", beacon.Bounds, dlgBeacon.Bounds)
	}
}

func TestIndicatorDefaultVariantAndHidePercentOption(t *testing.T) {
	// Zero-value Variant defaults to VariantSubmergedLogo (no center numeral).
	ttDefault := testkit.New(t, func() {
		quotapool.Indicator(staticPool(quotapool.Pool{
			ID: "aurora", Label: "Aurora", Icon: icons.Sun(), Primary: 75,
		}), quotapool.IndicatorOptions{Size: 36})
	}, testkit.WithSize(120, 120), testkit.WithoutTheme())
	if ttDefault.HasText("75%") {
		t.Fatal("default Variant should be VariantSubmergedLogo without center percentage")
	}

	// VariantCornerBadge with HidePercent: true suppresses the center percentage.
	ttHidden := testkit.New(t, func() {
		quotapool.Indicator(staticPool(quotapool.Pool{
			ID: "beacon", Label: "Beacon", Icon: icons.Globe(), Primary: 75,
		}), quotapool.IndicatorOptions{
			Variant:     quotapool.VariantCornerBadge,
			HidePercent: true,
			Size:        36,
		})
	}, testkit.WithSize(120, 120), testkit.WithoutTheme())
	if ttHidden.HasText("75%") {
		t.Fatal("VariantCornerBadge with HidePercent=true should omit center percentage")
	}
}

func TestIndicatorDisabledAccessibleAndBlocksInteraction(t *testing.T) {
	t.Run("non-interactive-meter", func(t *testing.T) {
		tt := testkit.New(t, func() {
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "estuary", Label: "Estuary", Primary: 64,
			}), quotapool.IndicatorOptions{Size: 36}).Disabled(true)
		}, testkit.WithSize(120, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.Frame()
		meter, ok := tt.AccessByRole(ui.RoleMeter, "Estuary")
		if !ok {
			t.Fatal("missing non-interactive RoleMeter node")
		}
		if !meter.Disabled {
			t.Fatal("expected non-interactive RoleMeter to expose Disabled=true")
		}
	})

	t.Run("interactive-blocks-pointer-and-keyboard", func(t *testing.T) {
		clicks := 0
		tt := testkit.New(t, func() {
			quotapool.Indicator(staticPool(quotapool.Pool{
				ID: "beacon", Label: "Beacon", Primary: 52,
			}), quotapool.IndicatorOptions{
				Size:        36,
				Interactive: true,
				OnClick:     func() { clicks++ },
			}).Disabled(true)
		}, testkit.WithSize(120, 120), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Beacon")
		if !ok {
			t.Fatal("missing interactive RoleButton node")
		}
		if !btn.Disabled {
			t.Fatal("expected interactive RoleButton to expose Disabled=true")
		}
		tt.ClickAt(btn.Bounds.Center())
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if clicks != 0 {
			t.Fatalf("disabled interactive Indicator invoked OnClick %d times", clicks)
		}
	})
}
