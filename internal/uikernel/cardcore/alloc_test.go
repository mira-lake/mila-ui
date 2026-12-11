package cardcore

import (
	"testing"
	"time"
)

var (
	allocSinkPlan    RowPlan
	allocSinkBool    bool
	allocSinkFloat32 float32
	allocSinkInt     int
	allocSinkHandoff HandoffStepResult
	allocSinkSlot    HandoffSlotFrame
	allocSinkIcon    IconSample
	allocSinkOutline ActivityOutlineFrame
	allocSinkBeam    RecapBeamFrame
	allocSinkExp     ExpandablePlan
	allocSinkDetail  ExpandableDetailFrame
	allocSinkFrame   CallFramePlan
	allocSinkHeader  HeaderState
	allocSinkPres    HeaderPresentation
	allocSinkSync    GroupSyncResult
	allocSinkOrdered []OrderedFilter
)

func benchMeasure(span TextSpan) float32 {
	return float32(len(span.Text)) * 7
}

func TestSteadyStateZeroAllocations(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 9, 30, 0, 0, time.UTC)

	t.Run("RowPlanCacheHitAndColdPlanWithoutDiff", func(t *testing.T) {
		var cache RowPlanCache
		key := RowPlanKey{
			AvailW:            360,
			Font:              "Inter",
			MonoFont:          "JetBrains Mono",
			LabelSize:         13,
			CaptionSize:       12,
			MicroSize:         11,
			Locale:            "en",
			Name:              "Edit",
			NameWidth:         84,
			HasIcon:           true,
			HasSummary:        true,
			Status:            "Running",
			CompactStatus:     "Run",
			Elapsed:           "1.2 s",
			ShowStatusPill:    true,
			HasHeaderMetadata: true,
			MetadataWidth:     28,
			HasDiffStats:      true,
			DiffAdded:         24,
			DiffDeleted:       3,
			ShowFailure:       true,
			FailureText:       "1 failed",
		}
		plan := PlanRowLayout(key, benchMeasure)
		cache.Store(key, plan)

		hitAllocs := testing.AllocsPerRun(100, func() {
			got, ok := cache.Lookup(key)
			if !ok {
				t.Fatal("expected cache hit")
			}
			allocSinkPlan = got
		})
		if hitAllocs != 0 {
			t.Fatalf("RowPlanCache.Lookup steady-state allocs = %v, want 0", hitAllocs)
		}

		coldKey := key
		coldKey.HasDiffStats = false
		coldKey.DiffAdded = 0
		coldKey.DiffDeleted = 0
		coldAllocs := testing.AllocsPerRun(100, func() {
			allocSinkPlan = PlanRowLayout(coldKey, benchMeasure)
		})
		if coldAllocs != 0 {
			t.Fatalf("PlanRowLayout cold path allocs = %v, want 0", coldAllocs)
		}
	})

	t.Run("StatusHandoffAndSlotSampling", func(t *testing.T) {
		var st StatusHandoff
		_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0})
		_ = st.Step(HandoffStepInput{Outcome: OutcomeSuccess, Now: t0.Add(100 * time.Millisecond)})
		step := 0
		allocs := testing.AllocsPerRun(100, func() {
			step++
			in := HandoffStepInput{
				Outcome: OutcomeSuccess,
				Now:     t0.Add(time.Duration(100+step*16) * time.Millisecond),
			}
			res := st.Step(in)
			active, p := st.Finish(0.45, false)
			slot := SampleHandoffSlot(active, st.WithCheck(), st.FromArc(), p)
			allocSinkHandoff = res
			allocSinkSlot = slot
			allocSinkBool = active
		})
		if allocs != 0 {
			t.Fatalf("StatusHandoff hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("IconMotionAndActivityGeometry", func(t *testing.T) {
		var im IconMotion
		_ = im.Step(true, true, false, false, true, false, t0, time.Second, 400*time.Millisecond, 0)
		step := 0
		allocs := testing.AllocsPerRun(100, func() {
			step++
			now := t0.Add(time.Duration(step*16) * time.Millisecond)
			_, _ = im.PrepareSettle(true, true, false, false, true, now, time.Second)
			ph := im.Step(true, true, false, false, true, false, now, time.Second, 400*time.Millisecond, 0)
			sample := im.Sample(now, time.Second, 400*time.Millisecond)
			outline := SampleActivityOutline(12, 12, 340, 32, false, 0.5, 0.12)
			beam := SampleRecapBeam(12, 340, 32, 0.42)
			allocSinkInt = int(ph)
			allocSinkIcon = sample
			allocSinkOutline = outline
			allocSinkBeam = beam
		})
		if allocs != 0 {
			t.Fatalf("IconMotion/Activity hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("GroupSyncFilterOrderHitTestAndRail", func(t *testing.T) {
		var gs GroupState
		filters := []GroupFilter{
			{ID: "thought", Label: "Thinking", Count: 2, Priority: FilterCompleted},
			{ID: "read", Label: "Read", Count: 5, Priority: FilterRunning},
			{ID: "approval", Label: "Approvals", Count: 1, Priority: FilterPending},
			{ID: "cmd", Label: "Command", Count: 1, Priority: FilterFailed},
		}
		reveals := []string{"req-1", "req-2"}
		in := GroupSyncInput{
			RevealIDs: reveals,
			Filters:   filters,
		}
		_ = gs.Sync(in)
		buf := OrderFilters(nil, filters, "read")

		allocs := testing.AllocsPerRun(100, func() {
			res := gs.Sync(in)
			buf = OrderFilters(buf, filters, gs.Filter())
			hit := FilterStripHitTest(24, 12, 0, 0, 320, 30)
			inc := gs.Includes("req-1", "approval")
			rx, ry, rw, rh, ok := GroupRailRect(0, 0, 340, 120, true, false, false)
			allocSinkSync = res
			allocSinkOrdered = buf
			allocSinkBool = hit || inc || ok
			allocSinkFloat32 = rx + ry + rw + rh
		})
		if allocs != 0 {
			t.Fatalf("ToolGroup hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("ExpandableHeaderFrameAndActionSlots", func(t *testing.T) {
		open := true
		var disc DisclosureActions
		var slots HeaderActionSlots
		noop := func() {}
		disc.Refresh(&open, true, false)
		slots.Refresh(HeaderActionAvailability{InteractiveSummary: true, HasTrailing: true}, noop, noop)

		allocs := testing.AllocsPerRun(100, func() {
			ep := PlanExpandable(ExpandableInput{
				HasExpanded:    true,
				Expanded:       true,
				HasContent:     true,
				HasDescription: true,
				Width:          260,
				ExpandedWidth:  420,
			})
			df := ResolveExpandableDetail(true, false, 0.75, 120)
			left, rot := ExpandableChevron(true, true, 0.5)
			cf := ResolveCallFrame(CallFrameInput{
				Style:           CallOutlined,
				HasDetail:       true,
				ShowingDetail:   true,
				StrokeElevation: true,
			})
			hs := ResolveHeaderState(HeaderStateInput{
				Mode:             HeadCall,
				HasExpanded:      true,
				Expanded:         true,
				HasDetail:        true,
				HasStateOwner:    true,
				HasOnOpenSummary: true,
				HasTrailing:      true,
				Openness:         -1,
				Summary:          "a.go",
				Status:           "Done",
				Succeeded:        true,
			})
			pr := ResolveHeaderPresentation(HeaderPresentationInput{
				HasIconColor:  true,
				ShowingDetail: true,
			})
			disc.Refresh(&open, true, false)
			slots.Refresh(HeaderActionAvailability{InteractiveSummary: true, HasTrailing: true}, noop, noop)
			allocSinkExp = ep
			allocSinkDetail = df
			allocSinkFrame = cf
			allocSinkHeader = hs
			allocSinkPres = pr
			allocSinkBool = left
			allocSinkFloat32 = rot
		})
		if allocs != 0 {
			t.Fatalf("Expandable/Header hot path allocs = %v, want 0", allocs)
		}
	})
}

func BenchmarkRowPlanCacheLookup(b *testing.B) {
	var cache RowPlanCache
	key := RowPlanKey{
		AvailW:         360,
		Font:           "Inter",
		MonoFont:       "JetBrains Mono",
		LabelSize:      13,
		CaptionSize:    12,
		MicroSize:      11,
		Locale:         "en",
		Name:           "Permission",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		CompactStatus:  "Approve",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
		HasDiffStats:   true,
		DiffAdded:      12,
		DiffDeleted:    4,
	}
	cache.Store(key, PlanRowLayout(key, benchMeasure))
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		allocSinkPlan, allocSinkBool = cache.Lookup(key)
	}
}

func BenchmarkPlanRowLayoutNarrow(b *testing.B) {
	key := RowPlanKey{
		AvailW:         260,
		Font:           "Inter",
		MonoFont:       "JetBrains Mono",
		LabelSize:      13,
		CaptionSize:    12,
		MicroSize:      11,
		Locale:         "en",
		Name:           "Permission",
		NameWidth:      96,
		HasIcon:        true,
		HasSummary:     true,
		Status:         "Approval needed",
		CompactStatus:  "Approve",
		Elapsed:        "0.7 s",
		ShowStatusPill: true,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		allocSinkPlan = PlanRowLayout(key, benchMeasure)
	}
}

func BenchmarkStatusHandoffStepAndSample(b *testing.B) {
	t0 := time.Date(2026, 6, 1, 9, 30, 0, 0, time.UTC)
	var st StatusHandoff
	_ = st.Step(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0})
	_ = st.Step(HandoffStepInput{Outcome: OutcomeSuccess, Now: t0.Add(100 * time.Millisecond)})
	in := HandoffStepInput{Outcome: OutcomeSuccess, Now: t0.Add(200 * time.Millisecond)}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		allocSinkHandoff = st.Step(in)
		active, p := st.Finish(0.45, false)
		allocSinkSlot = SampleHandoffSlot(active, st.WithCheck(), st.FromArc(), p)
	}
}

func BenchmarkOrderFiltersSteadyState(b *testing.B) {
	filters := []GroupFilter{
		{ID: "thought", Label: "Thinking", Count: 2, Priority: FilterCompleted},
		{ID: "read", Label: "Read", Count: 5, Priority: FilterRunning},
		{ID: "approval", Label: "Approvals", Count: 1, Priority: FilterPending},
		{ID: "cmd", Label: "Command", Count: 1, Priority: FilterFailed},
	}
	buf := OrderFilters(nil, filters, "read")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		buf = OrderFilters(buf, filters, "read")
		allocSinkOrdered = buf
	}
}
