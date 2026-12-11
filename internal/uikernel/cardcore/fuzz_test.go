package cardcore

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"
)

func decodeFuzzFloat32(b byte) float32 {
	switch b {
	case 0:
		return 0
	case 1:
		return -0.0
	case 2:
		return -1
	case 3:
		return -500
	case 4:
		return float32(math.NaN())
	case 5:
		return float32(math.Inf(1))
	case 6:
		return float32(math.Inf(-1))
	case 7:
		return math.MaxFloat32
	case 8:
		return math.MaxFloat32 / 2
	case 9:
		return 1e9
	case 10:
		return 0.125
	case 11:
		return 0.5
	case 12:
		return 1.0
	case 13:
		return 1.5
	default:
		return float32(int(b)-13) * 3.5
	}
}

func isFinite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

// FuzzRowLayoutPlannerAndCache verifies RowPlanCache and PlanRowLayout against
// an independent invariant oracle under extreme, negative, non-finite, and
// MaxFloat32 widths, counts, and measurer outputs.
func FuzzRowLayoutPlannerAndCache(f *testing.F) {
	f.Add(uint8(80), uint8(40), uint8(20), uint8(0xFF), "Permission", "Approval needed", "Approve", "0.7 s", "1 failed", int16(12), int16(4), uint8(16))
	f.Add(uint8(4), uint8(4), uint8(5), uint8(0x55), "", "Waiting", "", "", "", int16(-3), int16(0), uint8(7))
	f.Add(uint8(7), uint8(7), uint8(8), uint8(0xAA), "Command", "Running", "Run", "12.8 s", "err", int16(32000), int16(32000), uint8(8))
	f.Add(uint8(30), uint8(0), uint8(0), uint8(0x0F), "Read", "Done", "OK", "", "", int16(0), int16(0), uint8(12))

	f.Fuzz(func(t *testing.T, availB, nameWB, metaWB, flags uint8, name, status, compactStatus, elapsed, failText string, added, deleted int16, scaleB uint8) {
		availW := decodeFuzzFloat32(availB)
		nameW := decodeFuzzFloat32(nameWB)
		metaW := decodeFuzzFloat32(metaWB)
		measScale := decodeFuzzFloat32(scaleB)

		key := RowPlanKey{
			AvailW:            availW,
			Font:              "ui",
			MonoFont:          "mono",
			LabelSize:         13,
			CaptionSize:       12,
			MicroSize:         11,
			Locale:            "en",
			Name:              name,
			NameWidth:         nameW,
			HasIcon:           flags&1 != 0,
			HasSummary:        flags&2 != 0,
			Status:            status,
			CompactStatus:     compactStatus,
			Elapsed:           elapsed,
			ShowStatusPill:    flags&4 != 0,
			HasHeaderMetadata: flags&8 != 0,
			MetadataWidth:     metaW,
			HasDiffStats:      flags&16 != 0,
			DiffAdded:         int(added),
			DiffDeleted:       int(deleted),
			ShowFailure:       flags&32 != 0,
			FailureText:       failText,
		}

		measureCalls := 0
		measure := func(span TextSpan) float32 {
			measureCalls++
			if !isFinite32(measScale) {
				return measScale
			}
			return float32(len([]rune(span.Text))) * measScale
		}

		cold := PlanRowLayout(key, measure)

		// Cache hit must match cold plan byte-for-byte without invoking measure again.
		var cache RowPlanCache
		cache.Store(key, cold)
		callsBefore := measureCalls
		cached, ok := cache.Lookup(key)
		if !ok {
			t.Fatalf("cache missed immediately after Store (even with NaN/Inf inputs)")
		}
		if cached != cold {
			t.Fatalf("cached plan %+v != cold plan %+v", cached, cold)
		}
		if measureCalls != callsBefore {
			t.Fatalf("cache hit unexpectedly measured text")
		}

		// Independent structural and numeric invariants.
		for label, v := range map[string]float32{
			"PadTop":          cold.PadTop,
			"PadEnd":          cold.PadEnd,
			"PadStart":        cold.PadStart,
			"Gap":             cold.Gap,
			"PillPadX":        cold.PillPadX,
			"NameWidth":       cold.NameWidth,
			"NameMaxWidth":    cold.NameMaxWidth,
			"StatusMaxWidth":  cold.StatusMaxWidth,
			"ElapsedMinWidth": cold.ElapsedMinWidth,
		} {
			if !isFinite32(v) || v < 0 {
				t.Fatalf("%s = %v is non-finite or negative (plan=%+v)", label, v, cold)
			}
		}

		// Independent padding/compact oracle.
		validAvail := isFinite32(availW) && availW > 0
		wantCompact := validAvail && availW < 380
		if wantCompact {
			if cold.PadStart != 8 || cold.PadEnd != 6 || cold.Gap != 5 || cold.PillPadX != 5 || cold.ElapsedMinWidth != 0 {
				t.Fatalf("compact padding/gap mismatch: %+v", cold)
			}
		} else {
			if cold.PadStart != 10 || cold.PadEnd != 8 || cold.Gap != 6 || cold.PillPadX != 6 || cold.ElapsedMinWidth != 42 {
				t.Fatalf("default padding/gap mismatch: %+v", cold)
			}
		}

		// Mutually exclusive name states.
		if cold.HideName && (cold.NameWidth != 0 || cold.NameShrink || cold.NameMaxWidth != 0) {
			t.Fatalf("HideName must zero name sizing: %+v", cold)
		}
		if cold.NameShrink && (cold.NameWidth != 0 || cold.NameMaxWidth < 40) {
			t.Fatalf("NameShrink invariant violated: %+v", cold)
		}
		if cold.StatusMaxWidth != 0 && cold.StatusMaxWidth < 40 {
			t.Fatalf("StatusMaxWidth below 40 safety floor: %+v", cold)
		}

		// Independent diff stats formatting oracle.
		wantAdd, wantDel := "", ""
		if key.HasDiffStats && (int(added) > 0 || int(deleted) > 0) {
			if int(added) > 0 {
				wantAdd = "+" + strconv.Itoa(int(added))
			}
			if int(deleted) > 0 {
				wantDel = "−" + strconv.Itoa(int(deleted))
			}
		}
		if cold.DiffAddedText != wantAdd || cold.DiffDeletedText != wantDel {
			t.Fatalf("diff stats = (%q, %q), want (%q, %q)", cold.DiffAddedText, cold.DiffDeletedText, wantAdd, wantDel)
		}

		// Status display must be either canonical Status or CompactStatus.
		if key.ShowStatusPill {
			if cold.DisplayStatus != status && cold.DisplayStatus != compactStatus {
				t.Fatalf("DisplayStatus = %q not in {%q, %q}", cold.DisplayStatus, status, compactStatus)
			}
		} else if cold.DisplayStatus != "" {
			t.Fatalf("DisplayStatus = %q when ShowStatusPill is false", cold.DisplayStatus)
		}

		// HideSummary cannot be set if inline diff stats or failure text is active.
		hasActiveDiff := key.HasDiffStats && (int(added) > 0 || int(deleted) > 0)
		hasActiveFail := key.ShowFailure && failText != ""
		if cold.HideSummary && (hasActiveDiff || hasActiveFail) {
			t.Fatalf("HideSummary dropped active diff/failure metadata: %+v", cold)
		}
	})
}

// handoffContractState encodes the public event-contract automaton for
// StatusHandoff using five explicit lifecycle phases rather than mirroring the
// production boolean flag branches.
type handoffLifecycle uint8

const (
	lifecycleUnmounted handoffLifecycle = iota
	lifecycleRunning
	lifecycleAwaitingReceipt
	lifecycleHandoff
	lifecycleSettled
)

type handoffContractOracle struct {
	phase         handoffLifecycle
	runningHasArc bool
	handoffOut    Outcome
	handoffCheck  bool
	handoffArc    bool
	maxNow        time.Time
	hasMaxNow     bool
	lastFrozen    time.Time
	hasFrozen     bool
}

func (o *handoffContractOracle) verifyStep(in HandoffStepInput, got HandoffStepResult, gotCheck, gotArc bool, gotFrozen time.Time) error {
	// Monotonic clock bound across all steps.
	if !o.hasMaxNow || !in.Now.Before(o.maxNow) {
		o.maxNow = in.Now
		o.hasMaxNow = true
	}
	if o.hasFrozen && gotFrozen.Before(o.lastFrozen) {
		return fmt.Errorf("FrozenAt moved backwards: %v < %v", gotFrozen, o.lastFrozen)
	}

	// Contract axiom 1: initial mount snaps settled, saves busy ink, never completes/reclassifies.
	if o.phase == lifecycleUnmounted {
		if got.Action != HandoffJumpSettled || !got.SaveBusyInk || got.Started || got.CompletedNow || got.Reclassified || gotCheck || gotArc {
			return fmt.Errorf("mount contract violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
		}
		if in.ActuallyBusy {
			o.phase = lifecycleRunning
			o.runningHasArc = in.VisualBusy
		} else {
			o.phase = lifecycleSettled
		}
		return nil
	}

	// Contract axiom 2: busy always resets any handoff, snaps settled, arms completion once.
	if in.ActuallyBusy {
		if got.Action != HandoffJumpSettled || !got.SaveBusyInk || got.Started || got.CompletedNow || got.Reclassified || gotCheck || gotArc {
			return fmt.Errorf("busy contract violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
		}
		o.phase = lifecycleRunning
		o.runningHasArc = in.VisualBusy
		return nil
	}

	// Non-busy steps never overwrite saved busy ink.
	if got.SaveBusyInk {
		return fmt.Errorf("non-busy step saved busy ink: %+v", got)
	}

	// Contract axiom 3: non-terminal outcome (OutcomeNone) preserves split-receipt
	// completion latch while forgetting visual arc, and cancels an active handoff.
	if in.Outcome == OutcomeNone {
		switch o.phase {
		case lifecycleRunning:
			// Split receipt: stay armed without visual arc.
			if got.Action != HandoffNone || got.Started || got.CompletedNow || got.Reclassified || gotCheck || gotArc {
				return fmt.Errorf("split-receipt transition violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
			}
			o.phase = lifecycleAwaitingReceipt
			o.runningHasArc = false
		case lifecycleHandoff:
			// Active handoff interrupted by non-terminal state must reclassify immediately.
			if got.Action != HandoffJumpSettled || !got.Reclassified || got.Started || got.CompletedNow || gotCheck || gotArc {
				return fmt.Errorf("handoff-to-none reclassify violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
			}
			o.phase = lifecycleSettled
		default:
			if got.Action != HandoffNone || got.Started || got.CompletedNow || got.Reclassified || gotCheck || gotArc {
				return fmt.Errorf("idle-none contract violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
			}
		}
		return nil
	}

	// Contract axiom 4: instant mode consumes armed completion at most once without animating.
	armed := o.phase == lifecycleRunning || o.phase == lifecycleAwaitingReceipt
	if in.Instant {
		if got.Action != HandoffJumpSettled || got.Started || got.Reclassified || got.CompletedNow != armed || gotCheck || gotArc {
			return fmt.Errorf("instant contract violated (armed=%v): res=%+v check=%v arc=%v", armed, got, gotCheck, gotArc)
		}
		o.phase = lifecycleSettled
		return nil
	}

	// Contract axiom 5: terminal receipt transitions by lifecycle phase.
	switch o.phase {
	case lifecycleRunning, lifecycleAwaitingReceipt:
		wantCheck := in.Outcome == OutcomeSuccess && !in.HasResultMark
		wantArc := o.phase == lifecycleRunning && o.runningHasArc
		if got.Action != HandoffAnimate || !got.Started || !got.CompletedNow || got.Reclassified ||
			got.WithCheck != wantCheck || gotCheck != wantCheck || gotArc != wantArc {
			return fmt.Errorf("completion start contract violated (phase=%v wantCheck=%v wantArc=%v): res=%+v check=%v arc=%v",
				o.phase, wantCheck, wantArc, got, gotCheck, gotArc)
		}
		if !gotFrozen.Equal(o.maxNow) {
			return fmt.Errorf("FrozenAt = %v, want monotonic %v", gotFrozen, o.maxNow)
		}
		o.lastFrozen = gotFrozen
		o.hasFrozen = true
		o.phase = lifecycleHandoff
		o.handoffOut = in.Outcome
		o.handoffCheck = wantCheck
		o.handoffArc = wantArc
	case lifecycleHandoff:
		reclassified := in.Outcome != o.handoffOut || (o.handoffCheck && in.HasResultMark)
		if reclassified {
			if got.Action != HandoffJumpSettled || !got.Reclassified || got.Started || got.CompletedNow || gotCheck || gotArc {
				return fmt.Errorf("mid-handoff reclassify contract violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
			}
			o.phase = lifecycleSettled
		} else {
			if got.Action != HandoffAnimate || got.Started || got.CompletedNow || got.Reclassified ||
				got.WithCheck != o.handoffCheck || gotCheck != o.handoffCheck || gotArc != o.handoffArc {
				return fmt.Errorf("in-flight handoff continuation violated: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
			}
		}
	case lifecycleSettled:
		if got.Action != HandoffNone || got.Started || got.CompletedNow || got.Reclassified || gotCheck || gotArc {
			return fmt.Errorf("settled terminal repeat must not re-fire: res=%+v check=%v arc=%v", got, gotCheck, gotArc)
		}
	}
	return nil
}

func (o *handoffContractOracle) verifyFinish(rawProg float32, settled, gotActive bool, gotProg float32) error {
	if !isFinite32(gotProg) || gotProg < 0 || gotProg > 1 {
		return fmt.Errorf("Finish progress out of [0,1]: %v", gotProg)
	}
	if o.phase != lifecycleHandoff {
		if gotActive || gotProg != 1 {
			return fmt.Errorf("non-handoff Finish = (%v, %v), want (false, 1)", gotActive, gotProg)
		}
		return nil
	}
	shouldSettle := settled && (math.IsNaN(float64(rawProg)) || rawProg >= 1)
	if shouldSettle {
		if gotActive || gotProg != 1 {
			return fmt.Errorf("Finish failed to settle on rawProg=%v settled=%v: got (%v,%v)", rawProg, settled, gotActive, gotProg)
		}
		o.phase = lifecycleSettled
		return nil
	}
	if !gotActive {
		return fmt.Errorf("Finish settled prematurely on rawProg=%v settled=%v", rawProg, settled)
	}
	return nil
}

func verifyHandoffSlotContract(active, withCheck, fromArc bool, prog float32, slot HandoffSlotFrame) error {
	for name, v := range map[string]float32{
		"ArcAlpha":     slot.ArcAlpha,
		"ArcScale":     slot.ArcScale,
		"CheckAlpha":   slot.CheckAlpha,
		"CheckScale":   slot.CheckScale,
		"SettledAlpha": slot.SettledAlpha,
		"SettledScale": slot.SettledScale,
	} {
		if !isFinite32(v) || v < 0 || v > 1.0001 {
			return fmt.Errorf("slot %s=%v out of bounds: %+v", name, v, slot)
		}
	}
	if !active {
		if slot.ApplySettled || slot.ShowFrozenArc || slot.ShowCheck || slot.SettledAlpha != 1 || slot.SettledScale != 1 {
			return fmt.Errorf("inactive slot must leave settled mark full opacity/scale: %+v", slot)
		}
		return nil
	}
	if !slot.ApplySettled {
		return fmt.Errorf("active slot must apply settled transform: %+v", slot)
	}
	if slot.ShowFrozenArc && (!fromArc || slot.ArcAlpha <= .01) {
		return fmt.Errorf("invalid ShowFrozenArc: %+v", slot)
	}
	if withCheck {
		const enterEnd = float32(180.0 / 680.0)
		const settleBeg = float32(460.0 / 680.0)
		switch {
		case prog < enterEnd:
			if !slot.ShowCheck || slot.SettledAlpha != 0 || slot.CheckScale < .72 || slot.CheckScale > 1.0001 {
				return fmt.Errorf("check-enter contract violated at p=%v: %+v", prog, slot)
			}
		case prog < settleBeg:
			if !slot.ShowCheck || slot.ShowFrozenArc || slot.CheckAlpha != 1 || slot.CheckScale != 1 || slot.SettledAlpha != 0 {
				return fmt.Errorf("check-hold contract violated at p=%v: %+v", prog, slot)
			}
		default:
			if slot.ShowFrozenArc || slot.SettledScale < .78 || slot.SettledScale > 1.0001 {
				return fmt.Errorf("check-exit contract violated at p=%v: %+v", prog, slot)
			}
		}
	} else if slot.ShowCheck || slot.SettledScale < .78 || slot.SettledScale > 1.0001 {
		return fmt.Errorf("direct handoff contract violated at p=%v: %+v", prog, slot)
	}
	return nil
}

// FuzzStatusHandoffStateMachine validates StatusHandoff against an independent
// 5-state lifecycle contract oracle across arbitrary event streams,
// non-monotonic clocks, split receipts, reclassifications, and slot sampling.
func FuzzStatusHandoffStateMachine(f *testing.F) {
	f.Add([]byte{0x03, 10, 0x20, 0x04, 250, 0x08, 0x10, 200, 0x0c, 0x08, 5, 0x33})
	f.Add([]byte{0x00, 0, 0, 0x01, 20, 12, 0x02, 5, 4, 0x04, 1, 5})
	f.Add([]byte{0x03, 100, 12, 0x44, 50, 12, 0x08, 10, 4})

	f.Fuzz(func(t *testing.T, ops []byte) {
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		var st StatusHandoff
		var oracle handoffContractOracle

		for i := 0; i+2 < len(ops) && i < 180; i += 3 {
			b0, b1, b2 := ops[i], ops[i+1], ops[i+2]
			in := HandoffStepInput{
				ActuallyBusy:  b0&1 != 0,
				VisualBusy:    b0&2 != 0,
				Outcome:       Outcome((b0 >> 2) & 3),
				HasResultMark: b0&16 != 0,
				Instant:       b0&32 != 0,
				Now:           base.Add(time.Duration(int8(b1)) * 15 * time.Millisecond),
			}
			settled := b0&64 != 0
			rawProg := decodeFuzzFloat32(b2)

			got := st.Step(in)
			if err := oracle.verifyStep(in, got, st.WithCheck(), st.FromArc(), st.FrozenAt()); err != nil {
				t.Fatalf("step %d: %v", i/3, err)
			}
			if got.Action == HandoffAnimate {
				active, prog := st.Finish(rawProg, settled)
				if err := oracle.verifyFinish(rawProg, settled, active, prog); err != nil {
					t.Fatalf("step %d finish: %v", i/3, err)
				}
				slot := SampleHandoffSlot(active, st.WithCheck(), st.FromArc(), prog)
				if err := verifyHandoffSlotContract(active, st.WithCheck(), st.FromArc(), prog, slot); err != nil {
					t.Fatalf("step %d slot: %v", i/3, err)
				}
			}
		}
	})
}

func independentOrderFiltersRef(filters []GroupFilter, selected string) []OrderedFilter {
	type indexed struct {
		idx int
		f   GroupFilter
	}
	eligible := make([]indexed, 0, len(filters))
	for i, fl := range filters {
		if fl.ID != "" && fl.Count >= 1 {
			eligible = append(eligible, indexed{idx: i, f: fl})
		}
	}
	rank := func(p FilterPriority) int {
		if p > FilterPending {
			return int(FilterPending)
		}
		return int(p)
	}
	slices.SortStableFunc(eligible, func(a, b indexed) int {
		ra, rb := rank(a.f.Priority), rank(b.f.Priority)
		if ra != rb {
			return rb - ra // descending urgency
		}
		return a.idx - b.idx
	})
	out := make([]OrderedFilter, len(eligible))
	for i, item := range eligible {
		checked := item.f.ID == selected
		out[i] = OrderedFilter{
			ID:      item.f.ID,
			Label:   item.f.Label,
			Count:   item.f.Count,
			Checked: checked,
			Pinned:  checked || item.f.Priority > FilterCompleted,
		}
	}
	return out
}

// groupContractOracle tracks observable ToolGroup contracts independently of
// GroupState's internal slice/map representation and fast-path optimizations.
type groupContractOracle struct {
	mounted        bool
	open           bool
	userManualOpen bool
	lastFollow     bool
	lastReveal     bool
	activeFilter   string
	prevRevealSet  map[string]bool
	tempAllowed    map[string]bool
	livePopulated  map[string]bool
	unavailable    bool
}

func newGroupContractOracle() *groupContractOracle {
	return &groupContractOracle{
		prevRevealSet: map[string]bool{},
		tempAllowed:   map[string]bool{},
		livePopulated: map[string]bool{},
	}
}

func (o *groupContractOracle) verifySync(userToggled bool, in GroupSyncInput, gotOpen bool, gotRes GroupSyncResult, gotFilter string, includes func(id, cat string) bool, probeIDs []string) error {
	o.unavailable = in.Unavailable
	expectClose := false
	if o.mounted && userToggled {
		o.open = !o.open
		o.userManualOpen = o.open
		if !o.open {
			expectClose = true
		}
	}

	// Independent set-difference arrival check: reordering/duplicating/empty IDs
	// must NEVER trigger arrival.
	newIDs := map[string]bool{}
	nextRevealSet := map[string]bool{}
	for _, id := range in.RevealIDs {
		if id == "" {
			continue
		}
		nextRevealSet[id] = true
		if !o.prevRevealSet[id] {
			newIDs[id] = true
		}
	}
	hasNewArrival := len(newIDs) > 0
	if hasNewArrival && o.activeFilter != "" {
		for id := range newIDs {
			o.tempAllowed[id] = true
		}
	}
	o.prevRevealSet = nextRevealSet

	hasAttention := in.Reveal || len(in.RevealIDs) > 0
	if !o.mounted {
		o.open = !in.FollowingText || in.Reading || hasAttention
	} else if hasNewArrival || (in.Reveal && !o.lastReveal) {
		o.open = true
		expectClose = true
	} else if in.FollowingText && !o.lastFollow {
		protected := o.userManualOpen || in.Reading || hasAttention || in.MoreOpen
		if !protected {
			o.open = false
		}
	}
	o.mounted = true
	o.lastFollow = in.FollowingText
	o.lastReveal = in.Reveal

	// Stale filter contract: active filter disappears if removed or Count <= 0.
	clear(o.livePopulated)
	for _, fl := range in.Filters {
		if fl.ID != "" && fl.Count > 0 {
			o.livePopulated[fl.ID] = true
		}
	}
	if o.activeFilter != "" && !o.livePopulated[o.activeFilter] {
		o.activeFilter = ""
		clear(o.tempAllowed)
	}

	if gotOpen != o.open {
		return fmt.Errorf("Open=%v, contract requires %v (newArrival=%v follow=%v reading=%v reveal=%v manual=%v)",
			gotOpen, o.open, hasNewArrival, in.FollowingText, in.Reading, in.Reveal, o.userManualOpen)
	}
	if gotRes.CloseOverflow != expectClose {
		return fmt.Errorf("CloseOverflow=%v, contract requires %v", gotRes.CloseOverflow, expectClose)
	}
	if gotFilter != o.activeFilter {
		return fmt.Errorf("Filter()=%q, contract requires %q", gotFilter, o.activeFilter)
	}
	for _, id := range probeIDs {
		for _, cat := range []string{"", "a", "b", "__other__"} {
			want := o.activeFilter == "" || o.activeFilter == cat || o.tempAllowed[id]
			if got := includes(id, cat); got != want {
				return fmt.Errorf("Includes(%q,%q)=%v, contract requires %v (filter=%q temp=%v)",
					id, cat, got, want, o.activeFilter, o.tempAllowed[id])
			}
		}
	}
	return nil
}

func (o *groupContractOracle) verifySettleFold(progress float32, gotFilter string, includes func(id, cat string) bool, probeIDs []string) error {
	if !o.open && progress == 0 {
		o.activeFilter = ""
		clear(o.tempAllowed)
	}
	if gotFilter != o.activeFilter {
		return fmt.Errorf("SettleFold(%v) filter=%q, contract requires %q (open=%v)", progress, gotFilter, o.activeFilter, o.open)
	}
	if !o.open && progress == 0 {
		for _, id := range probeIDs {
			if !includes(id, "__other__") {
				return fmt.Errorf("SettleFold(0) did not clear filter/exceptions for %q", id)
			}
		}
	}
	return nil
}

func (o *groupContractOracle) verifyApplyFilter(id string, gotApplied, gotOpen bool, gotFilter string) error {
	wantApplied := !o.unavailable && id != "" && o.livePopulated[id]
	if wantApplied {
		clear(o.tempAllowed)
		if o.activeFilter == id {
			o.activeFilter = ""
		} else {
			o.activeFilter = id
		}
		o.open = true
		o.userManualOpen = true
	}
	if gotApplied != wantApplied || gotOpen != o.open || gotFilter != o.activeFilter {
		return fmt.Errorf("ApplyFilterAction(%q) = (applied=%v open=%v filter=%q), want (%v %v %q)",
			id, gotApplied, gotOpen, gotFilter, wantApplied, o.open, o.activeFilter)
	}
	return nil
}

// FuzzToolGroupSyncAndFilters validates GroupState behavioral contracts,
// independent sort-based OrderFilters priority stability, FilterStripHitTest,
// and GroupRailRect bounds.
func FuzzToolGroupSyncAndFilters(f *testing.F) {
	f.Add([]byte{0x01, 0x02, 0x03, 0x14, 0x25, 0x36, 0x47, 0x58, 0x69})
	f.Add([]byte{0xFF, 0x00, 0x80, 0x40, 0x20, 0x10, 0x08, 0x04})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		poolIDs := []string{"", "a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
		var st GroupState
		var scratch []OrderedFilter
		oracle := newGroupContractOracle()

		pos := 0
		for step := 0; step < 30 && pos+3 < len(data); step++ {
			ctrl := data[pos]
			fCount := int(data[pos+1] % 6)
			rCount := int(data[pos+2] % 12)
			actionIdx := int(data[pos+3])
			pos += 4

			userToggled := ctrl&1 != 0
			if userToggled {
				st.Open = !st.Open
			}
			in := GroupSyncInput{
				FollowingText: ctrl&2 != 0,
				Reading:       ctrl&4 != 0,
				Reveal:        ctrl&8 != 0,
				MoreOpen:      ctrl&16 != 0,
				Unavailable:   ctrl&32 != 0,
			}
			doAction := ctrl&64 != 0
			foldCheck := ctrl&128 != 0

			filters := make([]GroupFilter, 0, fCount)
			for i := 0; i < fCount && pos+2 < len(data); i++ {
				id := poolIDs[int(data[pos])%len(poolIDs)]
				cnt := int(int8(data[pos+1])) % 5
				prio := FilterPriority(data[pos+2] % 6)
				pos += 3
				filters = append(filters, GroupFilter{ID: id, Label: "L-" + id, Count: cnt, Priority: prio})
			}
			reveals := make([]string, 0, rCount)
			for i := 0; i < rCount && pos < len(data); i++ {
				reveals = append(reveals, poolIDs[int(data[pos])%len(poolIDs)])
				pos++
			}
			in.Filters = filters
			in.RevealIDs = reveals

			gotRes := st.Sync(in)
			if err := oracle.verifySync(userToggled, in, st.Open, gotRes, st.Filter(), st.Includes, poolIDs); err != nil {
				t.Fatalf("step %d: %v", step, err)
			}

			// Verify mid-fold retains subset while finished fold (0) clears it.
			if foldCheck {
				st.SettleFold(0.5)
				if err := oracle.verifySettleFold(0.5, st.Filter(), st.Includes, poolIDs); err != nil {
					t.Fatalf("step %d mid-fold: %v", step, err)
				}
				st.SettleFold(0)
				if err := oracle.verifySettleFold(0, st.Filter(), st.Includes, poolIDs); err != nil {
					t.Fatalf("step %d finish-fold: %v", step, err)
				}
			}

			// Verify OrderFilters against independent slices.SortStableFunc reference.
			scratch = OrderFilters(scratch, filters, st.Filter())
			ref := independentOrderFiltersRef(filters, st.Filter())
			if !slices.Equal(scratch, ref) {
				t.Fatalf("step %d OrderFilters = %+v, independent ref = %+v", step, scratch, ref)
			}

			if doAction {
				id := poolIDs[actionIdx%len(poolIDs)]
				applied := st.ApplyFilterAction(id)
				if err := oracle.verifyApplyFilter(id, applied, st.Open, st.Filter()); err != nil {
					t.Fatalf("step %d: %v", step, err)
				}
			}

			// FilterStripHitTest and GroupRailRect invariants.
			rx, ry, rw, rh, vis := GroupRailRect(decodeFuzzFloat32(ctrl), 0, decodeFuzzFloat32(byte(actionIdx)), decodeFuzzFloat32(byte(fCount*17)), ctrl&1 != 0, ctrl&2 != 0, ctrl&4 != 0)
			if FilterStripHitTest(rx, ry, rx, ry, rw, rh) {
				t.Fatal("FilterStripHitTest must always return false")
			}
			if vis && (!isFinite32(rx) || !isFinite32(ry) || rw != 1 || !isFinite32(rh) || rh <= 0) {
				t.Fatalf("invalid visible GroupRailRect: (%v,%v,%v,%v)", rx, ry, rw, rh)
			}
		}
	})
}

// iconContractOracle independently verifies exact IconPhase transitions,
// frame request kinds, and expected phase/progress math across arbitrary
// timestamps, durations, icon swaps, and Pause events.
type iconContractOracle struct {
	mounted     bool
	prevHovered bool
	phase       IconPhase
	startedAt   time.Time
	settleFrom  float32
	settleDur   time.Duration
}

func expectedUnitLoop(now, start time.Time, period time.Duration) float32 {
	if period <= 0 {
		return 0
	}
	d := now.Sub(start)
	if d <= 0 {
		return 0
	}
	v := float32(float64(d%period) / float64(period))
	if v < 0 || v >= 1 || !isFinite32(v) {
		return 0
	}
	return v
}

func (o *iconContractOracle) verifyStepAndSample(
	hasIcon, hasMotion, instant, iconChanged, running, hovered bool,
	now time.Time, loopP, hoverD, settleD time.Duration,
	gotPrepPhase float32, gotNeedSettle bool, gotPhase IconPhase,
	doPause bool, paintNow time.Time, gotSample IconSample,
) error {
	// 1. Contract for PrepareSettle: only true when leaving IconRunning into settle.
	wantNeedSettle := hasIcon && hasMotion && !instant && !running && !(o.mounted && iconChanged) && o.phase == IconRunning
	if gotNeedSettle != wantNeedSettle {
		return fmt.Errorf("PrepareSettle need=%v, want %v (prevPhase=%v)", gotNeedSettle, wantNeedSettle, o.phase)
	}
	if wantNeedSettle {
		wantP := expectedUnitLoop(now, o.startedAt, loopP)
		if gotPrepPhase != wantP {
			return fmt.Errorf("PrepareSettle phase=%v, want %v", gotPrepPhase, wantP)
		}
	}

	// 2. Contract for Step phase transitions.
	if o.mounted && iconChanged {
		o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
	}
	if !hasIcon || !hasMotion || instant {
		o.mounted = true
		o.prevHovered = hovered
		o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
	} else {
		// Transient expiry before evaluating next state.
		if o.phase == IconSettling && (o.settleDur <= 0 || now.Sub(o.startedAt) >= o.settleDur) {
			o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
		}
		if o.phase == IconHovering && (hoverD <= 0 || now.Sub(o.startedAt) >= hoverD) {
			o.phase = IconIdle
		}
		if running {
			if o.phase != IconRunning {
				o.phase = IconRunning
				o.startedAt = now
			}
		} else if o.phase == IconRunning {
			if settleD > 0 {
				o.settleFrom = expectedUnitLoop(now, o.startedAt, loopP)
				o.settleDur = settleD
				o.startedAt = now
				o.phase = IconSettling
			} else {
				o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
			}
		} else if o.mounted && !o.prevHovered && hovered && o.phase == IconIdle && hoverD > 0 {
			o.phase = IconHovering
			o.startedAt = now
		}
		o.mounted = true
		o.prevHovered = hovered
	}
	if gotPhase != o.phase {
		return fmt.Errorf("Step phase=%v, contract requires %v", gotPhase, o.phase)
	}

	// 3. Contract for Pause: retires transient hover/settle, keeps running.
	if doPause && (o.phase == IconHovering || o.phase == IconSettling) {
		o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
	}

	// 4. Contract for Sample: exact phase, exact frame cadence, exact progress/phase value.
	switch o.phase {
	case IconRunning:
		wantVal := expectedUnitLoop(paintNow, o.startedAt, loopP)
		if gotSample.Phase != IconRunning || !gotSample.RequestAmbient || gotSample.RequestInteractive || gotSample.PhaseVal != wantVal {
			return fmt.Errorf("Running Sample=%+v, want ambient phaseVal=%v", gotSample, wantVal)
		}
	case IconSettling:
		elapsed := paintNow.Sub(o.startedAt)
		if o.settleDur <= 0 || elapsed >= o.settleDur {
			o.phase, o.settleFrom, o.settleDur = IconIdle, 0, 0
			if gotSample.Phase != IconIdle || gotSample.RequestAmbient || gotSample.RequestInteractive {
				return fmt.Errorf("expired Settling Sample=%+v, want IconIdle with no frame", gotSample)
			}
		} else {
			if elapsed < 0 {
				elapsed = 0
			}
			wantProg := float32(elapsed) / float32(o.settleDur)
			if wantProg > 1 {
				wantProg = 1
			}
			if gotSample.Phase != IconSettling || !gotSample.RequestInteractive || gotSample.RequestAmbient ||
				gotSample.SettleFrom != o.settleFrom || gotSample.Progress != wantProg {
				return fmt.Errorf("Settling Sample=%+v, want interactive from=%v prog=%v", gotSample, o.settleFrom, wantProg)
			}
		}
	case IconHovering:
		elapsed := paintNow.Sub(o.startedAt)
		if hoverD <= 0 || elapsed >= hoverD {
			o.phase = IconIdle
			if gotSample.Phase != IconIdle || gotSample.RequestAmbient || gotSample.RequestInteractive {
				return fmt.Errorf("expired Hovering Sample=%+v, want IconIdle with no frame", gotSample)
			}
		} else {
			if elapsed < 0 {
				elapsed = 0
			}
			wantVal := float32(elapsed) / float32(hoverD)
			if wantVal > 1 {
				wantVal = 1
			}
			if gotSample.Phase != IconHovering || !gotSample.RequestInteractive || gotSample.RequestAmbient || gotSample.PhaseVal != wantVal {
				return fmt.Errorf("Hovering Sample=%+v, want interactive phaseVal=%v", gotSample, wantVal)
			}
		}
	default:
		if gotSample.Phase != IconIdle || gotSample.RequestAmbient || gotSample.RequestInteractive {
			return fmt.Errorf("Idle Sample=%+v, want IconIdle with no frame", gotSample)
		}
	}
	return nil
}

// FuzzIconMotionAndActivityGeometry verifies exact IconMotion phase, frame
// cadence, and progress contracts under arbitrary non-monotonic clocks,
// zero/negative durations, pauses, and icon swaps, plus SampleActivityOutline
// and SampleRecapBeam bounds and seam invariants.
func FuzzIconMotionAndActivityGeometry(f *testing.F) {
	f.Add([]byte{0x07, 10, 50, 20, 0x03, 25, 50, 20, 0x05, 5, 50, 20, 0x13, 250, 50, 20})
	f.Add([]byte{0x03, 0, 0, 0, 0x0f, 128, 1, 1, 0x23, 200, 10, 5})
	// Explicit idle -> hover -> idle -> running -> settling -> idle seed.
	f.Add([]byte{0x03, 0, 50, 20, 0x23, 1, 50, 20, 0x03, 25, 50, 20, 0x13, 30, 50, 20, 0x03, 40, 50, 20, 0x03, 60, 50, 20})

	f.Fuzz(func(t *testing.T, data []byte) {
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		var im IconMotion
		var oracle iconContractOracle

		for i := 0; i+3 < len(data) && i < 160; i += 4 {
			flags := data[i]
			dt := time.Duration(int8(data[i+1])) * 25 * time.Millisecond
			loopP := time.Duration(int8(data[i+2])) * 20 * time.Millisecond
			hoverD := time.Duration(int8(data[i+3])) * 20 * time.Millisecond
			settleD := time.Duration(int(data[i+3]%6)-1) * 40 * time.Millisecond

			hasIcon := flags&1 != 0
			hasMotion := flags&2 != 0
			instant := flags&4 != 0
			iconChanged := flags&8 != 0
			running := flags&16 != 0
			hovered := flags&32 != 0
			doPause := flags&64 != 0

			now := base.Add(dt)
			prepPhase, needSettle := im.PrepareSettle(hasIcon, hasMotion, instant, iconChanged, running, now, loopP)
			ph := im.Step(hasIcon, hasMotion, instant, iconChanged, running, hovered, now, loopP, hoverD, settleD)
			if doPause {
				im.Pause()
			}
			paintNow := now.Add(time.Duration(int8(flags)) * 10 * time.Millisecond)
			sample := im.Sample(paintNow, loopP, hoverD)

			if err := oracle.verifyStepAndSample(
				hasIcon, hasMotion, instant, iconChanged, running, hovered,
				now, loopP, hoverD, settleD,
				prepPhase, needSettle, ph, doPause, paintNow, sample,
			); err != nil {
				t.Fatalf("step %d: %v", i/4, err)
			}

			// Exercise activity outline & recap beam with fuzz floats.
			x := decodeFuzzFloat32(data[i])
			y := decodeFuzzFloat32(data[i+1])
			w := decodeFuzzFloat32(data[i+2])
			h := decodeFuzzFloat32(data[i+3])
			outline := SampleActivityOutline(x, y, w, h, flags&1 != 0, decodeFuzzFloat32(flags), decodeFuzzFloat32(data[i+1]))
			if outline.Valid {
				if !isFinite32(outline.X) || !isFinite32(outline.Y) || !isFinite32(outline.Right) || !isFinite32(outline.Bottom) ||
					!isFinite32(outline.Radius) || outline.Radius < 0 || !isFinite32(outline.BaseAlpha) || outline.BaseAlpha < .07 || outline.BaseAlpha > .1801 {
					t.Fatalf("invalid outline metrics: %+v", outline)
				}
				for idx, seg := range outline.Segments {
					if !isFinite32(seg.A1) || !isFinite32(seg.B1) || seg.A1 < 0 || seg.A1 > 1 || seg.B1 < 0 || seg.B1 > 1 {
						t.Fatalf("seg %d A1/B1 out of [0,1]: %+v", idx, seg)
					}
					if seg.Split && (!isFinite32(seg.A2) || !isFinite32(seg.B2) || seg.A2 < 0 || seg.A2 > 1 || seg.B2 < 0 || seg.B2 > 1) {
						t.Fatalf("seg %d A2/B2 out of [0,1]: %+v", idx, seg)
					}
					if (idx == 9) != seg.IsTip {
						t.Fatalf("seg %d IsTip=%v, want %v", idx, seg.IsTip, idx == 9)
					}
				}
			}

			beam := SampleRecapBeam(x, w, h, decodeFuzzFloat32(flags))
			if beam.Valid {
				if !isFinite32(beam.X) || !isFinite32(beam.W) || beam.W <= 0 || beam.W > 156.001 ||
					!isFinite32(beam.Envelope) || beam.Envelope < .349 || beam.Envelope > 1.001 {
					t.Fatalf("invalid recap beam: %+v", beam)
				}
			}
		}
	})
}

// FuzzExpandableAndDiffStatsMath checks ExpandableCard geometry/width/detail/
// chevron math, CeilNonNegWidth, HasDiffStats, and DisclosureActions against
// independent mathematical bounds under NaN/±Inf/negative/extreme inputs.
func FuzzExpandableAndDiffStatsMath(f *testing.F) {
	f.Add(uint8(0xFF), uint8(20), uint8(35), uint8(11), uint8(25), int32(14), int32(3))
	f.Add(uint8(0x00), uint8(4), uint8(5), uint8(6), uint8(4), int32(-1), int32(0))
	f.Add(uint8(0x55), uint8(7), uint8(8), uint8(12), uint8(7), int32(1<<30), int32(1<<30))

	f.Fuzz(func(t *testing.T, flags, widthB, expWidthB, progB, innerHB uint8, added, deleted int32) {
		w := decodeFuzzFloat32(widthB)
		ew := decodeFuzzFloat32(expWidthB)
		prog := decodeFuzzFloat32(progB)
		innerH := decodeFuzzFloat32(innerHB)

		// Independent finite-positive oracle.
		validW := !math.IsNaN(float64(w)) && !math.IsInf(float64(w), 0) && w > 0
		validEW := !math.IsNaN(float64(ew)) && !math.IsInf(float64(ew), 0) && ew > 0
		if IsValidWidth(w) != validW {
			t.Fatalf("IsValidWidth(%v) = %v, want %v", w, IsValidWidth(w), validW)
		}
		ceiled := CeilNonNegWidth(w)
		if !validW {
			if ceiled != 0 {
				t.Fatalf("CeilNonNegWidth(%v) = %v, want 0", w, ceiled)
			}
		} else if !isFinite32(ceiled) || ceiled < w {
			t.Fatalf("CeilNonNegWidth(%v) = %v invalid", w, ceiled)
		}

		flat := flags&1 != 0
		hasExp := flags&2 != 0
		expanded := flags&4 != 0
		hasContent := flags&8 != 0
		hasDesc := flags&16 != 0
		leadDisc := flags&32 != 0
		rtl := flags&64 != 0

		plan := PlanExpandable(ExpandableInput{
			Flat:              flat,
			HasExpanded:       hasExp,
			Expanded:          expanded,
			HasContent:        hasContent,
			HasDescription:    hasDesc,
			LeadingDisclosure: leadDisc,
			Width:             w,
			ExpandedWidth:     ew,
		})

		// Independent ExpandablePlan oracle.
		wantTarget := w
		if !flat && hasExp && expanded && validEW {
			wantTarget = ew
		}
		wantApply := !math.IsNaN(float64(wantTarget)) && !math.IsInf(float64(wantTarget), 0) && wantTarget > 0
		if !wantApply {
			wantTarget = 0
		}
		if plan.ApplyWidth != wantApply || plan.TargetWidth != wantTarget {
			t.Fatalf("PlanExpandable width = (%v, %v), want (%v, %v)", plan.ApplyWidth, plan.TargetWidth, wantApply, wantTarget)
		}
		wantAnim := !flat && validW && validEW && ew != w
		if plan.AnimateWidth != wantAnim {
			t.Fatalf("AnimateWidth = %v, want %v", plan.AnimateWidth, wantAnim)
		}
		if plan.LeadingArrow == plan.TrailingArrow {
			t.Fatalf("exactly one arrow slot must be active: %+v", plan)
		}
		wantMinH := float32(40)
		if flat {
			wantMinH = 32
		}
		if hasDesc {
			wantMinH += 20
		}
		if plan.HeaderMinHeight != wantMinH {
			t.Fatalf("HeaderMinHeight = %v, want %v", plan.HeaderMinHeight, wantMinH)
		}

		// Independent detail frame oracle.
		detail := ResolveExpandableDetail(hasContent, plan.Closed, prog, innerH)
		if !isFinite32(detail.ClipHeight) || detail.ClipHeight < 0 {
			t.Fatalf("ClipHeight invalid: %+v", detail)
		}
		if !isFinite32(detail.InnerOpacity) || detail.InnerOpacity < 0 || detail.InnerOpacity > 1 {
			t.Fatalf("InnerOpacity out of [0,1]: %+v", detail)
		}
		if !hasContent && !detail.HideDetails {
			t.Fatalf("missing content must hide details: %+v", detail)
		}

		// Independent chevron oracle.
		useLeft, rot := ExpandableChevron(flat, rtl, prog)
		if useLeft != (flat && rtl) || !isFinite32(rot) || rot < -90 || rot > 90 {
			t.Fatalf("ExpandableChevron(%v,%v,%v) = (%v,%v)", flat, rtl, prog, useLeft, rot)
		}

		// Independent HasDiffStats oracle.
		if HasDiffStats(int(added), int(deleted)) != (int(added) > 0 || int(deleted) > 0) {
			t.Fatalf("HasDiffStats(%d,%d) mismatch", added, deleted)
		}

		// DisclosureActions live toggle/escape invariants.
		val := expanded
		var acts DisclosureActions
		var ptr *bool
		if hasExp {
			ptr = &val
		}
		unavail := flags&128 != 0
		acts.Refresh(ptr, plan.Disclosable, unavail)
		eligible := plan.Disclosable && !unavail && ptr != nil
		toggled := acts.Toggle()
		if toggled != eligible {
			t.Fatalf("Toggle = %v, want %v", toggled, eligible)
		}
		if toggled && val != !expanded {
			t.Fatalf("Toggle did not flip value")
		}
	})
}

// TestFuzzOraclesRejectMutatedBehavior verifies via negative controls that the
// three state-machine contract oracles reject known defective transitions
// rather than passing silently.
func TestFuzzOraclesRejectMutatedBehavior(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)

	t.Run("handoff-oracle-rejects-missed-reclassify", func(t *testing.T) {
		var o handoffContractOracle
		// Mount busy -> complete success -> reclassify to Failed.
		if err := o.verifyStep(HandoffStepInput{ActuallyBusy: true, VisualBusy: true, Now: t0}, HandoffStepResult{Action: HandoffJumpSettled, SaveBusyInk: true}, false, false, time.Time{}); err != nil {
			t.Fatal(err)
		}
		if err := o.verifyStep(HandoffStepInput{Outcome: OutcomeSuccess, Now: t0.Add(100 * time.Millisecond)}, HandoffStepResult{Action: HandoffAnimate, Started: true, WithCheck: true, CompletedNow: true}, true, true, t0.Add(100*time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		// Mutated buggy response: fails to reclassify when Outcome changes to Failed.
		if err := o.verifyStep(HandoffStepInput{Outcome: OutcomeFailed, Now: t0.Add(150 * time.Millisecond)}, HandoffStepResult{Action: HandoffAnimate, WithCheck: true}, true, true, t0.Add(100*time.Millisecond)); err == nil {
			t.Fatal("handoff oracle accepted missed reclassification")
		}
	})

	t.Run("toolgroup-oracle-rejects-reorder-arrival", func(t *testing.T) {
		o := newGroupContractOracle()
		filters := []GroupFilter{{ID: "read", Label: "Read", Count: 2}}
		incAll := func(string, string) bool { return true }
		if err := o.verifySync(false, GroupSyncInput{Filters: filters, RevealIDs: []string{"a", "b"}}, true, GroupSyncResult{}, "", incAll, []string{"a", "b"}); err != nil {
			t.Fatal(err)
		}
		// User manually folds group.
		if err := o.verifySync(true, GroupSyncInput{Filters: filters, RevealIDs: []string{"a", "b"}}, false, GroupSyncResult{CloseOverflow: true}, "", incAll, []string{"a", "b"}); err != nil {
			t.Fatal(err)
		}
		// Mutated buggy response: reordered RevealIDs erroneously reopens closed group.
		if err := o.verifySync(false, GroupSyncInput{Filters: filters, RevealIDs: []string{"b", "a"}}, true, GroupSyncResult{CloseOverflow: true}, "", incAll, []string{"a", "b"}); err == nil {
			t.Fatal("toolgroup oracle accepted spurious arrival on reordered RevealIDs")
		}
	})

	t.Run("icon-oracle-rejects-hover-entering-running", func(t *testing.T) {
		var o iconContractOracle
		if err := o.verifyStepAndSample(true, true, false, false, false, false, t0, time.Second, 400*time.Millisecond, 200*time.Millisecond, 0, false, IconIdle, false, t0, IconSample{Phase: IconIdle}); err != nil {
			t.Fatal(err)
		}
		// Mutated buggy response: hover rising edge wrongly enters IconRunning with ambient cadence.
		if err := o.verifyStepAndSample(true, true, false, false, false, true, t0.Add(20*time.Millisecond), time.Second, 400*time.Millisecond, 200*time.Millisecond, 0, false, IconRunning, false, t0.Add(40*time.Millisecond), IconSample{Phase: IconRunning, PhaseVal: 0.02, RequestAmbient: true}); err == nil {
			t.Fatal("icon oracle accepted IconRunning on hover rising edge")
		}
	})
}
