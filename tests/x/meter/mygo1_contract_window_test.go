package meter_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestMeterDynamicThemedAndSymbolicColors(t *testing.T) {
	redAccent := s.RGB(220, 38, 38)
	greenAccent := s.RGB(22, 163, 74)
	blueAccent := s.RGB(37, 99, 235)

	lightTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	lightTheme.Accent = redAccent
	darkTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	darkTheme.Accent = greenAccent
	oledTheme := *theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}).Theme
	oledTheme.Accent = blueAccent
	subTheme := ui.NewSignal(&lightTheme)

	snapTrack := meter.ContextSnapshot{
		Used:                 meter.ContextAmount{Known: true, Amount: 100},
		Window:               meter.ContextAmount{Known: true, Amount: 100},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "sym", Name: "Sym", Value: meter.ContextAmount{Known: true, Amount: 100}, Color: s.Palette.Accent},
		},
	}
	snapRing := meter.ContextSnapshot{
		Used:   meter.ContextAmount{Known: true, Amount: 50},
		Window: meter.ContextAmount{Known: true, Amount: 100},
	}
	symSegs := []meter.UsageSegment{{ID: "a", Label: "A", Value: 10, Color: s.Palette.Accent}}

	var trackHost, ringHost ui.Element
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(320), s.Gap(8), s.Padding(8)).Children(func() {
				meter.CapacityBar(100.0, 100.0, meter.CapacityBarOptions{
					Label: prop.Str("SymbolicBar"),
					Color: func() s.Color { return s.Palette.Accent },
				})
				meter.UsageMeter(10.0, 10.0, meter.UsageMeterOptions{
					Label:    prop.Str("SymbolicUsage"),
					Compact:  true,
					Segments: func() []meter.UsageSegment { return symSegs },
				})
				trackHost = ui.Box().Style(s.Width(s.Fill)).Children(func() {
					meter.ContextCapacityTrack(snapConst(snapTrack))
				})
				ringHost = ui.Box().Children(func() {
					meter.ContextRing(snapConst(snapRing))
				})
			})
		})
	}, testkit.WithSize(360, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	checkPixel := func(stage, what string, x, y int, want s.Color) {
		t.Helper()
		px := tt.Image().RGBAAt(x, y)
		if px.R == 0 && px.G == 0 && px.B == 0 {
			t.Fatalf("%s %s: symbolic s.Palette.Accent quantized to black", stage, what)
		}
		if px.R != want.R || px.G != want.G || px.B != want.B {
			t.Fatalf("%s %s: pixel(%d,%d) = %v, want %v", stage, what, x, y, px, want)
		}
	}

	checkRingHue := func(stage string, r ui.Rect, want s.Color) {
		t.Helper()
		img := tt.Image()
		b := img.Bounds()
		x0 := max(b.Min.X, int(r.X))
		y0 := max(b.Min.Y, int(r.Y))
		x1 := min(b.Max.X, int(r.X+r.W))
		y1 := min(b.Max.Y, int(r.Y+r.H))
		bestDiff := 1 << 30
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				dr := int(px.R) - int(want.R)
				dg := int(px.G) - int(want.G)
				db := int(px.B) - int(want.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if d := dr + dg + db; d < bestDiff {
					bestDiff = d
				}
			}
		}
		// Antialiased 2px ring stroke pixels must match the active live Accent closely.
		if bestDiff > 40 {
			t.Fatalf("%s ContextRing: no ring arc pixel matched live Accent %v (best L1 diff=%d) in %+v", stage, want, bestDiff, r)
		}
	}

	checkAll := func(stage string, active *ui.Theme, want s.Color) {
		t.Helper()
		bar, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicBar · 100.0%")
		if !ok {
			t.Fatalf("%s: missing SymbolicBar", stage)
		}
		checkPixel(stage, "CapacityBar", int(bar.Bounds.X+bar.Bounds.W/2), int(bar.Bounds.Y+bar.Bounds.H/2), want)

		usage, ok := tt.AccessByRole(ui.RoleMeter, "SymbolicUsage · 100.0% · Approaching the limit")
		if !ok {
			t.Fatalf("%s: missing SymbolicUsage", stage)
		}
		checkPixel(stage, "UsageMeter", int(usage.Bounds.X+usage.Bounds.W/2), int(usage.Bounds.Y+usage.Bounds.H/2), want)

		if trackHost.Valid() {
			tr := trackHost.Bounds()
			checkPixel(stage, "ContextCapacityTrack", int(tr.X+tr.W/2), int(tr.Y+tr.H/2), want)
		}
		if ringHost.Valid() {
			rr := ringHost.Bounds()
			if rr.W <= 0 || rr.H <= 0 {
				t.Fatalf("%s: ContextRing has zero bounds %+v", stage, rr)
			}
			ringWant := active.Resolve(theme.TokensPtrFor(active).Status.Success.Mark)
			checkRingHue(stage, rr, ringWant)
		}
	}

	// Initial light red Accent.
	checkAll("light-initial", &lightTheme, redAccent)

	// Switch to dark green Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&darkTheme)
	tt.Frame()
	checkAll("dark-frame-1", &darkTheme, greenAccent)
	tt.Frame()
	checkAll("dark-frame-2", &darkTheme, greenAccent)

	// Switch to OLED blue Accent: assert exact Accent on Frame 1, then Frame 2 stability.
	subTheme.Set(&oledTheme)
	tt.Frame()
	checkAll("oled-frame-1", &oledTheme, blueAccent)
	tt.Frame()
	checkAll("oled-frame-2", &oledTheme, blueAccent)

	// Round-trip A -> B -> A back to light red Accent on Frame 1.
	subTheme.Set(&lightTheme)
	tt.Frame()
	checkAll("light-return-frame-1", &lightTheme, redAccent)
}

func TestMeterExternalSliceCloningConstantFuncsRTLAndLiveLocale(t *testing.T) {
	segs := []meter.UsageSegment{{ID: "docs", Label: "Documents", Value: 6}}
	snap := contextPanelSnapshot()
	targets := []meter.ContextCompactionTarget{{CategoryID: "tools", Amount: 10}}
	snap.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionRunning, Targets: targets}
	winSt := meter.NewContextCapacityState(snap)
	st := meter.NewContextCapacityState(contextTestSnapshot())

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
			meter.ReadingRow(func() float64 { return 60 }, func() float64 { return 100 }, meter.ReadingRowOptions{
				Label:     func() string { return "Quota" },
				ValueText: func() string { return "60%" },
			})
			meter.UsageMeter(func() float64 { return 6 }, func() float64 { return 10 }, meter.UsageMeterOptions{
				Label:    func() string { return "Storage" },
				Segments: func() []meter.UsageSegment { return segs },
			})
			meter.ContextWindow(winSt, meter.ContextWindowOptions{})
			meter.ContextCapacity(st, meter.ContextCapacityOptions{})
		})
	}, testkit.WithSize(420, 760), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester

	// Mutating caller slices after mount must not corrupt cloned snapshots.
	segs[0].Label = "MutatedSegment"
	snap.Categories[0].Name = "MutatedCategory"
	targets[0].CategoryID = "mutated"
	tt.Frame()
	if tt.HasText("MutatedSegment") || tt.HasText("MutatedCategory") {
		t.Fatal("mutating caller-owned slices corrupted rendered meter state")
	}

	// RTL mirroring flips leading label and trailing value order.
	lblLTR, ok1 := tt.Find("Quota")
	valLTR, ok2 := tt.Find("60%")
	if !ok1 || !ok2 || lblLTR.X >= valLTR.X {
		t.Fatalf("LTR ReadingRow layout invalid: lbl=%+v val=%+v", lblLTR, valLTR)
	}
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	lblRTL, _ := tt.Find("Quota")
	valRTL, _ := tt.Find("60%")
	if lblRTL.X <= valRTL.X {
		t.Fatalf("RTL ReadingRow did not mirror leading/trailing order: lbl=%+v val=%+v", lblRTL, valRTL)
	}

	// Live locale switching updates built-in copy dynamically.
	if !tt.HasText("上下文") {
		t.Fatal("missing initial zh-Hans copy")
	}
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Context") || !slices.Contains(tt.Texts(), "Context") {
		t.Fatalf("live locale switch to en did not update copy: %v", tt.Texts())
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !tt.HasText("上下文") {
		t.Fatalf("live locale switch back to zh-Hans did not update copy: %v", tt.Texts())
	}
}

func TestMeterWideClippedReserveHatchAndRowThresholdBounded(t *testing.T) {
	// Verify full-track reserved buffer and full-row threshold render cleanly
	// without hanging even inside a wide non-shrinking subtree under a 320px viewport.
	buf := meter.ContextAmount{Known: true, Amount: 100, Text: "100"}
	reserveSnap := meter.ContextSnapshot{
		Used:      meter.ContextAmount{Known: true, Amount: 0, Text: "0"},
		Window:    meter.ContextAmount{Known: true, Amount: 100, Text: "100"},
		Remaining: meter.ContextAmount{Known: true, Amount: 0, Text: "0"},
		Buffer:    &buf,
	}
	winSnap := contextPanelSnapshot()
	winSnap.Threshold = 0.5
	winSt := meter.NewContextCapacityState(winSnap)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(320), s.Height(360)).Children(func() {
			ui.Column().Style(s.Width(float32(1<<20)), s.NoShrink(true), s.Gap(8)).Children(func() {
				meter.ContextUsage(snapConst(reserveSnap), nil)
				meter.ContextWindow(winSt, meter.ContextWindowOptions{})
			})
		})
	}, testkit.WithSize(320, 360), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.Tester.Frame()
}

func TestMeterCompactionEntriesLockContextRefAcrossUpdatesAndSwaps(t *testing.T) {
	t.Run("window_ref_update_roundtrip_and_disable", func(t *testing.T) {
		snapA := contextPanelSnapshot()
		snapA.Ref = meter.ContextRef{Program: "app", Session: "sessA", Window: "w1", Snapshot: "s1", Request: "r1"}
		snapB := contextPanelSnapshot()
		snapB.Ref = meter.ContextRef{Program: "app", Session: "sessA", Window: "w1", Snapshot: "s2", Request: "r2"}
		st := meter.NewContextCapacityState(snapA)
		calls := 0
		compDis := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
				meter.ContextWindow(st, meter.ContextWindowOptions{
					OnCompact:       func() { calls++ },
					CompactDisabled: compDis.Get,
				})
			})
		}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
		if !ok {
			t.Fatal("missing ContextWindow Compact button")
		}
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		// 1. Hold on snapA, Update(snapA -> snapB): zero calls.
		tt.Press(pt, 0)
		if !st.Update(snapA.Ref, snapB) {
			t.Fatal("Update snapA -> snapB failed")
		}
		tt.Release(pt)
		if calls != 0 {
			t.Fatalf("ContextWindow Compact fired across Ref update: calls=%d", calls)
		}
		tt.Frame()

		// 2. Ref round-trip snapB -> snapA -> snapB inside one press: zero calls.
		tt.Press(pt, 0)
		if !st.Update(snapB.Ref, snapA) || !st.Update(snapA.Ref, snapB) {
			t.Fatal("Ref round-trip Update failed")
		}
		tt.Release(pt)
		if calls != 0 {
			t.Fatalf("ContextWindow Compact fired across Ref round-trip: calls=%d", calls)
		}
		tt.Frame()

		// 3. CompactDisabled mid-press: zero calls.
		tt.Press(pt, 0)
		compDis.Set(true)
		tt.Release(pt)
		if calls != 0 {
			t.Fatalf("ContextWindow Compact fired after disabled mid-press: calls=%d", calls)
		}
		compDis.Set(false)
		tt.Frame()

		// 4. Fresh press on current snapshot B succeeds cleanly.
		btn, _ = tt.AccessByRole(ui.RoleButton, "Compact context")
		pt = ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		tt.ClickAt(pt)
		if calls != 1 {
			t.Fatalf("ContextWindow Compact fresh press failed: calls=%d, want 1", calls)
		}
	})

	t.Run("capacity_same_host_update_ref_roundtrip_and_disable", func(t *testing.T) {
		snapA := contextTestSnapshot()
		snapA.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapA", Request: "reqA"}
		snapB := contextTestSnapshot()
		snapB.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapB", Request: "reqB"}
		st := meter.NewContextCapacityState(snapA)
		st.SetOpen(true)
		calls := 0
		compDis := ui.NewSignal(false)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				meter.ContextCapacity(st, meter.ContextCapacityOptions{
					OnCompact:       func() { calls++ },
					CompactDisabled: compDis.Get,
				})
			})
		}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
		if !ok {
			t.Fatal("missing Capacity Compact button")
		}
		pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

		// 1. Hold Compact on snapA, same host Update(snapA -> snapB): neither calls callback nor closes popover!
		tt.Press(pt, 0)
		if !st.Update(snapA.Ref, snapB) {
			t.Fatal("Update snapA -> snapB failed")
		}
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed across same-host Ref Update: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 2. Same-host Ref round-trip snapB -> snapA -> snapB while held: neither calls nor closes.
		tt.Press(pt, 0)
		if !st.Update(snapB.Ref, snapA) || !st.Update(snapA.Ref, snapB) {
			t.Fatal("Ref round-trip Update failed")
		}
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed across Ref round-trip: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 3. CompactDisabled mid-press: neither calls nor closes.
		tt.Press(pt, 0)
		compDis.Set(true)
		tt.Release(pt)
		if calls != 0 || !st.Open() {
			t.Fatalf("Capacity Compact committed after disabled mid-press: calls=%d open=%t", calls, st.Open())
		}
		compDis.Set(false)
		tt.Frame()

		// 4. Fresh press on current snapB commits and closes popover.
		btn, _ = tt.AccessByRole(ui.RoleButton, "Compact context")
		pt = ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
		tt.ClickAt(pt)
		tt.Frame()
		if calls != 1 || st.Open() {
			t.Fatalf("Capacity Compact fresh press failed: calls=%d open=%t", calls, st.Open())
		}
	})
}

func TestMeterCompactionSpaceRotationAndPhaseTransition(t *testing.T) {
	runCase := func(t *testing.T, isCapacity bool) {
		snapA := contextPanelSnapshot()
		if isCapacity {
			snapA = contextTestSnapshot()
		}
		snapA.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapA", Request: "reqA"}
		snapB := snapA
		snapB.Ref = meter.ContextRef{Program: "p", Session: "s1", Window: "w1", Snapshot: "snapB", Request: "reqB"}
		st := meter.NewContextCapacityState(snapA)
		if isCapacity {
			st.SetOpen(true)
		}
		calls := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				if isCapacity {
					meter.ContextCapacity(st, meter.ContextCapacityOptions{
						OnCompact: func() { calls++ },
					})
				} else {
					meter.ContextWindow(st, meter.ContextWindowOptions{
						OnCompact: func() { calls++ },
					})
				}
			})
		}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		focusCompact := func() {
			t.Helper()
			if err := tt.Focus("Compact context"); err != nil {
				t.Fatalf("focus Compact context: %v", err)
			}
			tt.Frame()
		}

		// 1. Space held across Ref A -> B must not fire.
		focusCompact()
		tt.KeyPress(0, ui.KeySpace)
		if !st.Update(snapA.Ref, snapB) {
			t.Fatal("Update A -> B failed")
		}
		tt.KeyRelease(0, ui.KeySpace)
		if calls != 0 || (isCapacity && !st.Open()) {
			t.Fatalf("Space fired across Ref A->B: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 2. Space held across Ref B -> A -> B round-trip must not fire.
		focusCompact()
		tt.KeyPress(0, ui.KeySpace)
		if !st.Update(snapB.Ref, snapA) || !st.Update(snapA.Ref, snapB) {
			t.Fatal("Update B -> A -> B failed")
		}
		tt.KeyRelease(0, ui.KeySpace)
		if calls != 0 || (isCapacity && !st.Open()) {
			t.Fatalf("Space fired across Ref round-trip: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 3. Space held across same-ID Compaction.Phase transitions (Idle -> Running -> Done and Running -> Done) must not fire.
		runningSnap := snapB
		runningSnap.Compaction = meter.ContextCompaction{ID: "req-same", Phase: meter.ContextCompactionRunning}
		doneSnap := snapB
		doneSnap.Compaction = meter.ContextCompaction{
			ID:       "req-same",
			Phase:    meter.ContextCompactionDone,
			Released: meter.ContextAmount{Known: true, Amount: 12000, Text: "12k"},
		}
		focusCompact()
		tt.KeyPress(0, ui.KeySpace)
		if !st.Update(snapB.Ref, runningSnap) || !st.Update(snapB.Ref, doneSnap) {
			t.Fatal("same-ID phase Update Idle->Running->Done failed")
		}
		tt.KeyRelease(0, ui.KeySpace)
		if calls != 0 || (isCapacity && !st.Open()) {
			t.Fatalf("Space fired across same-ID Idle->Running->Done: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 4. Space pressed while already Running (before frame blur) then transitioning same-ID Running -> Done must not fire.
		focusCompact()
		if !st.Update(snapB.Ref, runningSnap) {
			t.Fatal("Update to Running failed")
		}
		tt.KeyPress(0, ui.KeySpace)
		if !st.Update(snapB.Ref, doneSnap) {
			t.Fatal("Update Running->Done failed")
		}
		tt.KeyRelease(0, ui.KeySpace)
		if calls != 0 || (isCapacity && !st.Open()) {
			t.Fatalf("Space fired across same-ID Running->Done: calls=%d open=%t", calls, st.Open())
		}
		tt.Frame()

		// 5. Fresh Space press/release on settled snapshot succeeds cleanly.
		focusCompact()
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if calls != 1 || (isCapacity && st.Open()) {
			t.Fatalf("fresh Space press failed: calls=%d open=%t", calls, st.Open())
		}
	}

	t.Run("ContextWindow", func(t *testing.T) { runCase(t, false) })
	t.Run("ContextCapacity", func(t *testing.T) { runCase(t, true) })
}

func TestMeterCapacitySwitchBetweenTwoAlreadyOpenStates(t *testing.T) {
	snapA := contextTestSnapshot()
	snapA.Ref = meter.ContextRef{Program: "p", Session: "sessA", Window: "w1", Snapshot: "sA"}
	snapA.Categories = []meter.ContextCategory{
		{ID: "catA", Name: "AlphaOnly", Percent: "20%", Value: meter.ContextAmount{Known: true, Amount: 20, Text: "20k"}, Readable: true},
	}
	snapB := contextTestSnapshot()
	snapB.Ref = meter.ContextRef{Program: "p", Session: "sessB", Window: "w1", Snapshot: "sB"}
	snapB.Categories = []meter.ContextCategory{
		{ID: "catB", Name: "BetaOnly", Percent: "30%", Value: meter.ContextAmount{Known: true, Amount: 30, Text: "30k"}, Readable: true},
	}

	stA := meter.NewContextCapacityState(snapA)
	stA.SetOpen(true)
	stA.SetExpanded(true)

	stB := meter.NewContextCapacityState(snapB)
	stB.SetOpen(true)
	stB.SetExpanded(true)

	activeSt := ui.NewSignal(stA)
	var reads []meter.ContextRead
	compacts := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ui.DynamicOn(activeSt.Get, func(st *meter.ContextCapacityState) {
				meter.ContextCapacity(st, meter.ContextCapacityOptions{
					Read:      func(r meter.ContextRead) { reads = append(reads, r) },
					OnCompact: func() { compacts++ },
				})
			})
		})
	}, testkit.WithSize(480, 560), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("AlphaOnly") {
		t.Fatal("initial open state A missing AlphaOnly")
	}

	// Switch outer DynamicOn A -> B while BOTH A and B are already Open(true)!
	activeSt.Set(stB)
	tt.Frame()
	if tt.HasText("AlphaOnly") || !tt.HasText("BetaOnly") {
		t.Fatalf("after A->B open swap, popover mixed stale A content: texts=%v", tt.Texts())
	}

	// Category read must deliver B's ref, not fail or touch A.
	if err := tt.Click("BetaOnly, 30k, 30%"); err != nil {
		t.Fatal(err)
	}
	// Full read must deliver B's ref.
	if err := tt.Click("View full context"); err != nil {
		t.Fatal(err)
	}
	if len(reads) != 2 || reads[0].Ref != snapB.Ref || reads[0].Category != "catB" || reads[1].Ref != snapB.Ref || reads[1].Category != "" {
		t.Fatalf("reads after A->B open swap did not target B cleanly: %+v", reads)
	}

	// Escape must close ONLY B, leaving A.Open() untouched!
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if stB.Open() || !stA.Open() {
		t.Fatalf("Escape after A->B swap corrupted open state: A=%v B=%v", stA.Open(), stB.Open())
	}

	// Reopen B and test Compact closes ONLY B and fires once.
	stB.SetOpen(true)
	tt.Frame()
	if err := tt.Click("Compact context"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if compacts != 1 || stB.Open() || !stA.Open() {
		t.Fatalf("Compact after A->B swap failed: compacts=%d A=%v B=%v", compacts, stA.Open(), stB.Open())
	}
}

func TestMeterSameEventRoundTripRefInvalidation(t *testing.T) {
	for _, mode := range []string{"same_event_zero_frame", "zero_flush_in_release", "update_to_B", "stable_ref"} {
		t.Run(mode, func(t *testing.T) {
			snapA := contextTestSnapshot()
			snapA.Ref.Snapshot = "A"
			snapB := contextTestSnapshot()
			snapB.Ref.Snapshot = "B"
			st := meter.NewContextCapacityState(snapA)
			st.SetOpen(true)
			compacts := 0
			armedZeroFlush := false

			h := testkit.New(t, func() {
				root := ui.Column().Style(s.Width(420), s.Padding(8), s.Gap(8))
				root.ObserveInput(func(in ui.InputEvent) {
					if mode == "zero_flush_in_release" && armedZeroFlush && in.Kind == ui.InputPointerUp && in.Button == 0 {
						armedZeroFlush = false
						st.Update(snapA.Ref, snapB)
						st.Update(snapB.Ref, snapA)
					}
					if in.Kind == ui.InputKeyDown && in.Key == ui.KeyF2 {
						switch mode {
						case "same_event_zero_frame":
							st.Update(snapA.Ref, snapB)
							st.Update(snapB.Ref, snapA)
						case "update_to_B":
							st.Update(snapA.Ref, snapB)
						}
					}
				})
				root.Children(func() {
					meter.ContextWindow(st, meter.ContextWindowOptions{
						OnCompact: func() { compacts++ },
					})
				})
			}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()

			btn, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok {
				t.Fatal("missing Compact button")
			}
			pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.Press(pt, 0)
			if mode == "zero_flush_in_release" {
				armedZeroFlush = true
			} else if mode != "stable_ref" {
				tt.KeyPress(0, ui.KeyF2)
			}
			tt.Release(pt)
			want := 0
			if mode == "stable_ref" {
				want = 1
			}
			if compacts != want {
				t.Fatalf("%s: compacts=%d, want %d", mode, compacts, want)
			}
		})
	}
}

func TestMeterDoneReceiptTimerLifecycleAndPreservation(t *testing.T) {
	t.Run("capacity_closed_and_no_button_schedule_zero_timers", func(t *testing.T) {
		for _, withBtn := range []bool{false, true} {
			st := meter.NewContextCapacityState(contextTestSnapshot())
			var onComp func()
			if withBtn {
				onComp = func() {}
			}
			h := testkit.New(t, func() {
				meter.ContextCapacity(st, meter.ContextCapacityOptions{
					OnCompact: onComp,
				})
			}, testkit.WithSize(420, 360), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()
			updateState(t, st, func(s *meter.ContextSnapshot) {
				s.Compaction = meter.ContextCompaction{Phase: meter.ContextCompactionDone, Detail: "Done"}
			})
			tt.Frame()
			if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
				t.Fatalf("withBtn=%v closed popover scheduled Done timer: timers=%d anim=%v req=%v",
					withBtn, tt.Timers(), tt.Animating(), tt.FrameRequested())
			}
		}
	})

	t.Run("window_done_midflight_stops_immediately_and_keeps_receipt", func(t *testing.T) {
		for _, stopKind := range []string{"no_button", "disable", "reduce_motion", "hide", "unmount"} {
			t.Run(stopKind, func(t *testing.T) {
				st := meter.NewContextCapacityState(contextPanelSnapshot())
				dis := ui.NewSignal(false)
				red := ui.NewSignal(false)
				mounted := ui.NewSignal(true)
				var onComp func()
				if stopKind != "no_button" {
					onComp = func() {}
				}
				h := testkit.New(t, func() {
					ui.Show(mounted.Get, func() {
						ui.Column().Style(s.Width(420)).Disabled(dis).Children(func() {
							theme.WithReducedMotion(red, func() {
								meter.ContextWindow(st, meter.ContextWindowOptions{
									OnCompact: onComp,
								})
							})
						})
					})
				}, testkit.WithSize(460, 620), testkit.WithMode(theme.AppearanceLight))
				tt := h.Tester
				tt.SetLocale("en")
				tt.Frame()

				updateState(t, st, func(s *meter.ContextSnapshot) {
					s.Compaction = meter.ContextCompaction{
						Phase:    meter.ContextCompactionDone,
						Released: meter.ContextAmount{Known: true, Amount: 12000, Text: "12k"},
					}
				})
				tt.Frame()

				switch stopKind {
				case "no_button":
					// Must already be zero timers without a mounted compact button.
				case "disable":
					dis.Set(true)
					tt.Frame()
					// Passive layout disabled probe cancels Done timer on Frame 1 and presents settled icon on Frame 2.
					if tt.Timers() != 0 || tt.Animating() {
						t.Fatalf("%s: expected zero timers on disable frame 1, got timers=%d anim=%v", stopKind, tt.Timers(), tt.Animating())
					}
					tt.Frame()
				case "reduce_motion":
					red.Set(true)
					tt.Frame()
				case "hide":
					tt.SetWindowHidden(true)
					tt.Frame()
				case "unmount":
					mounted.Set(false)
					tt.Frame()
				}

				if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s: expected idle after Done stop, got timers=%d anim=%v req=%v",
						stopKind, tt.Timers(), tt.Animating(), tt.FrameRequested())
				}
				tt.Advance(time.Second)
				if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
					t.Fatalf("%s: timer renewed after +1s: timers=%d anim=%v req=%v",
						stopKind, tt.Timers(), tt.Animating(), tt.FrameRequested())
				}
				if stopKind != "unmount" && stopKind != "hide" {
					if _, ok := tt.AccessByRole(ui.RoleStatus, "Freed 12k"); !ok {
						t.Fatalf("%s: receipt status lost after Done timer stop", stopKind)
					}
				}
			})
		}
	})
}

func TestMeterUsageEscapeBubblesToOuterExpandableCardBothLayouts(t *testing.T) {
	for _, customLayout := range []bool{false, true} {
		name := "default_layout"
		if customLayout {
			name = "custom_layout"
		}
		t.Run(name, func(t *testing.T) {
			cardOpen := ui.NewSignal(true)
			o := usageMotionOptions()
			if customLayout {
				o.Layout = func(overview, breakdown func()) {
					overview()
					breakdown()
				}
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(420), s.Padding(8)).Children(func() {
					card.ExpandableCard(cardOpen, card.ExpandableCardOptions{
						Title: prop.Str("OuterStorageCard"),
					}, func() {
						meter.UsageMeter(6.0, 10.0, o)
					})
				})
			}, testkit.WithSize(460, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			// Pin Documents legend item.
			if err := tt.Click("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !doc.Checked {
				t.Fatal("Documents did not pin on click")
			}

			// First Escape clears pinned inspection; outer card stays open.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if doc, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); doc.Checked {
				t.Fatal("first Escape did not clear pinned segment")
			}
			if !cardOpen.Peek() {
				t.Fatal("first Escape collapsed outer ExpandableCard before clearing pin")
			}

			// Second Escape bubbles cleanly to outer ExpandableCard, folding it and focusing its header.
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if cardOpen.Peek() {
				t.Fatal("second Escape did not bubble to collapse outer ExpandableCard")
			}
			if !tt.Focused("OuterStorageCard") {
				t.Fatal("second Escape did not restore focus to OuterStorageCard header")
			}
		})
	}
}

func TestMeterFullReadButtonStealResetsPressedVisualState(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run("button-"+string(rune('0'+btn)), func(t *testing.T) {
			st := meter.NewContextCapacityState(contextTestSnapshot())
			st.SetOpen(true)
			reads := 0
			compacts := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Children(func() {
					meter.ContextCapacity(st, meter.ContextCapacityOptions{
						Read:      func(meter.ContextRead) { reads++ },
						OnCompact: func() { compacts++ },
					})
				})
			}, testkit.WithSize(460, 520), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.SetLocale("en")
			tt.Frame()

			blankPt := ui.Point{X: 450, Y: 510}
			tt.MoveTo(blankPt)
			tt.Frame()
			restingPix := bytes.Clone(tt.Image().Pix)

			fullNode, ok1 := tt.AccessByRole(ui.RoleButton, "View full context")
			compNode, ok2 := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok1 || !ok2 {
				t.Fatalf("missing full/compact buttons: %v %v", ok1, ok2)
			}
			ptA := ui.Point{X: fullNode.Bounds.X + fullNode.Bounds.W/2, Y: fullNode.Bounds.Y + fullNode.Bounds.H/2}
			ptB := ui.Point{X: compNode.Bounds.X + compNode.Bounds.W/2, Y: compNode.Bounds.Y + compNode.Bounds.H/2}

			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, btn, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, btn)
			tt.MoveTo(blankPt)
			tt.Advance(250 * time.Millisecond)

			if reads != 0 || compacts != 0 {
				t.Fatalf("button=%d steal fired actions: reads=%d compacts=%d", btn, reads, compacts)
			}

			// Even before shifting focus away from fullNode, its corner background
			// must already have cleared any pressed fill.
			bgX, bgY := int(fullNode.Bounds.X)+2, int(fullNode.Bounds.Y)+2
			imgBeforeBlur := tt.Image()
			bgOff := (bgY*imgBeforeBlur.Bounds().Dx() + bgX) * 4
			if !bytes.Equal(restingPix[bgOff:bgOff+4], imgBeforeBlur.Pix[bgOff:bgOff+4]) {
				t.Fatalf("button=%d (before-blur): full-read icon button pressed background stuck at (%d,%d): got=%v want=%v",
					btn, bgX, bgY, imgBeforeBlur.Pix[bgOff:bgOff+4], restingPix[bgOff:bgOff+4])
			}

			// Move focus away from fullNode (the primary press focused it); the
			// entire bounding rect (background + icon ink) must match restingPixels.
			if err := tt.Focus("Compact context"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)

			checkResting := func(phase string) {
				t.Helper()
				img := tt.Image()
				b := img.Bounds()
				x0 := max(b.Min.X, int(fullNode.Bounds.X))
				y0 := max(b.Min.Y, int(fullNode.Bounds.Y))
				x1 := min(b.Max.X, int(fullNode.Bounds.X+fullNode.Bounds.W))
				y1 := min(b.Max.Y, int(fullNode.Bounds.Y+fullNode.Bounds.H))
				for y := y0; y < y1; y++ {
					for x := x0; x < x1; x++ {
						off := (y*b.Dx() + x) * 4
						if !bytes.Equal(restingPix[off:off+4], img.Pix[off:off+4]) {
							t.Fatalf("button=%d (%s): full-read icon button visual remained stuck after capture steal at (%d,%d): got=%v want=%v",
								btn, phase, x, y, img.Pix[off:off+4], restingPix[off:off+4])
						}
					}
				}
			}
			checkResting("after-steal-move-off-and-blur")

			// Repeat when fullNode starts focused and focus then shifts to compNode.
			if err := tt.Focus("View full context"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, btn, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, btn)
			tt.MoveTo(blankPt)
			if err := tt.Focus("Compact context"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(250 * time.Millisecond)
			if reads != 0 || compacts != 0 {
				t.Fatalf("button=%d focused steal fired actions: reads=%d compacts=%d", btn, reads, compacts)
			}
			checkResting("after-focused-steal-blur")

			// Subsequent keyboard activation on full-read still works.
			if err := tt.Focus("View full context"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			if reads != 1 {
				t.Fatalf("button=%d: keyboard read failed after steal: reads=%d", btn, reads)
			}
		})
	}
}
