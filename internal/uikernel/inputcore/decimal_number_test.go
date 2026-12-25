package inputcore

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// Concrete package-level sinks prevent the compiler from eliding pure work
// inside AllocsPerRun closures without introducing interface boxing.
var (
	sinkNumBool  bool
	sinkNumErr   error
	sinkNumStr   string
	sinkNumF64A  float64
	sinkNumF64B  float64
	sinkNumF64C  float64
	sinkNumFault NumberFault
)

func TestSecretIntent(t *testing.T) {
	for _, tc := range []struct {
		val   string
		clear bool
		want  SecretIntent
	}{
		{"", false, SecretKeep},
		{"secret-draft", false, SecretReplace},
		{"", true, SecretRemove},
		{"secret-draft", true, SecretRemove},
	} {
		if got := ClassifySecretEdit(tc.val, tc.clear); got != tc.want {
			t.Fatalf("ClassifySecretEdit(%q, %v) = %v, want %v", tc.val, tc.clear, got, tc.want)
		}
	}
}

func TestDecimalParseAndFormatEdgeCases(t *testing.T) {
	t.Run("negative zero and canonical formatting", func(t *testing.T) {
		for _, raw := range []string{"-0", "-0.0", "-0.00", "+0.00", "  -0.000  ", "0,000.00"} {
			v, _, f := parseExactDecimalInto(nil, nil, raw, 2)
			if f != FaultNone || v == nil || v.Sign() != 0 {
				t.Fatalf("raw=%q: got v=%v fault=%v", raw, v, f)
			}
			formatted, _ := formatExactDecimalCached(nil, v, 2, "")
			if formatted != "0.00" {
				t.Fatalf("raw=%q: formatted=%q, want 0.00", raw, formatted)
			}
			fv, ok := exactDecimalFloat(v, 2, formatted)
			if !ok || fv != 0 || math.Signbit(fv) {
				t.Fatalf("raw=%q: float=(%v, %v, signbit=%v), want +0", raw, fv, ok, math.Signbit(fv))
			}
		}
	})

	t.Run("comma validation, huge decimals, 1025-digit scale, and syntax faults", func(t *testing.T) {
		nines4096 := strings.Repeat("9", 4096)
		carry4097 := "1" + strings.Repeat("0", 4096)
		step1025 := "0." + strings.Repeat("0", 1024) + "1"
		longLeadingZeros := strings.Repeat("0", 5000) + "42"

		valid := []struct {
			raw   string
			scale int
			want  string
		}{
			{"1,000", 0, "1000"},
			{"1,000.5", 2, "1000.50"},
			{"-12,345,678.90", 2, "-12345678.90"},
			{"9,007,199,254,740,993.10", 2, "9007199254740993.10"},
			{".5", 2, "0.50"},
			{"-.05", 2, "-0.05"},
			{"5.", 2, "5.00"},
			{"00000012.3000", 2, "12.30"},
			{"999999999999999999", 0, "999999999999999999"},
			{"-999999999999999999", 0, "-999999999999999999"},
			{"1000000000000000000", 0, "1000000000000000000"},
			{"-1000000000000000000.05", 2, "-1000000000000000000.05"},
			{"000,000,000,000,000,000,001,234,567,890,123,456,789.05", 4, "1234567890123456789.0500"},
			{"0.0000000000000000000123", 22, "0.0000000000000000000123"},
			{"1" + strings.Repeat("0", 350), 0, "1" + strings.Repeat("0", 350)},
			{nines4096, 0, nines4096},
			{carry4097, 0, carry4097},
			{step1025, 1025, step1025},
			{longLeadingZeros, 0, "42"},
			{strings.Repeat("0", 5000), 2, "0.00"},
		}
		for _, tc := range valid {
			v, _, f := parseExactDecimalInto(nil, nil, tc.raw, tc.scale)
			if f != FaultNone || v == nil {
				t.Fatalf("valid raw(len=%d) scale=%d failed: fault=%v", len(tc.raw), tc.scale, f)
			}
			got, _ := formatExactDecimalCached(nil, v, tc.scale, "")
			if got != tc.want {
				t.Fatalf("raw(len=%d) scale=%d: got len=%d want len=%d", len(tc.raw), tc.scale, len(got), len(tc.want))
			}
		}

		// Carry 4096 -> 4097 digits, re-adopt on fresh NumberState, and step again.
		var st NumberState
		if _, err := st.SyncLimits("", "", "1"); err != nil {
			t.Fatal(err)
		}
		st.AdoptHost(nines4096)
		if st.Fault() != FaultNone {
			t.Fatalf("4096-digit host marked invalid: %v", st.Fault())
		}
		next, ch := st.StepButton(nines4096, 1)
		if !ch || next != carry4097 {
			t.Fatalf("4096->4097 carry failed: changed=%v len=%d", ch, len(next))
		}
		// Remount on fresh state must accept the 4097-digit value cleanly.
		var remounted NumberState
		if _, err := remounted.SyncLimits("", "", "1"); err != nil {
			t.Fatal(err)
		}
		remounted.AdoptHost(next)
		if remounted.Fault() != FaultNone || remounted.Canonical() != carry4097 {
			t.Fatalf("remounted 4097-digit value fault=%v", remounted.Fault())
		}
		next2, ch2 := remounted.StepButton(next, 1)
		want2 := "1" + strings.Repeat("0", 4095) + "1"
		if !ch2 || next2 != want2 {
			t.Fatalf("second step after 4097 remount failed: changed=%v tail=%q", ch2, next2[len(next2)-4:])
		}

		// 1025-digit fractional step works without error.
		var fine NumberState
		if _, err := fine.SyncLimits("", "", step1025); err != nil {
			t.Fatalf("1025-digit step failed: %v", err)
		}
		if fine.Scale() != 1025 {
			t.Fatalf("fine scale = %d, want 1025", fine.Scale())
		}
		fine.AdoptHost(step1025)
		if fine.Fault() != FaultNone {
			t.Fatalf("1025-digit host fault = %v", fine.Fault())
		}
		fineNext, fineCh := fine.StepButton(step1025, 1)
		wantFine := "0." + strings.Repeat("0", 1024) + "2"
		if !fineCh || fineNext != wantFine {
			t.Fatalf("1025-digit step = (%v, len=%d tail=%q)", fineCh, len(fineNext), fineNext[len(fineNext)-4:])
		}

		invalid := []struct {
			raw   string
			scale int
			want  NumberFault
		}{
			{"", 0, FaultInvalid},
			{"   ", 2, FaultInvalid},
			{"+", 0, FaultInvalid},
			{"-", 0, FaultInvalid},
			{".", 2, FaultInvalid},
			{"-.", 2, FaultInvalid},
			{"+.", 2, FaultInvalid},
			{"1.2.3", 2, FaultInvalid},
			{",000", 0, FaultInvalid},
			{"1,00,", 0, FaultInvalid},
			{"1234,567", 0, FaultInvalid},
			{"1,23", 0, FaultInvalid},
			{"1,,000", 0, FaultInvalid},
			{"1,00a", 0, FaultInvalid},
			{"1e999999", 2, FaultInvalid},
			{"1E5", 2, FaultInvalid},
			{"1.23abc", 2, FaultInvalid}, // invalid syntax beats FaultTooExact
			{"1.234", 2, FaultTooExact},
			{"0.1", 0, FaultTooExact},
			{"1", -1, FaultInvalid},
			{"١٢٣", 0, FaultInvalid}, // non-ASCII digits
		}
		for _, tc := range invalid {
			v, _, f := parseExactDecimalInto(nil, nil, tc.raw, tc.scale)
			if f != tc.want || v != nil {
				t.Fatalf("raw=%q scale=%d: got (v=%v, fault=%v), want (nil, %v)", tc.raw, tc.scale, v, f, tc.want)
			}
		}
	})

	t.Run("format defensive guards and scratch shrink across fast path", func(t *testing.T) {
		if got := formatExactDecimalBytes(nil, nil, 2); len(got) != 0 {
			t.Fatalf("nil big.Int formatted as %q", got)
		}
		v := big.NewInt(-42)
		if got := string(formatExactDecimalBytes(nil, v, -5)); got != "-42" {
			t.Fatalf("negative scale formatted as %q", got)
		}
		if f, ok := exactDecimalFloat(nil, 0, ""); ok || !math.IsNaN(f) {
			t.Fatalf("nil float = (%v, %v), want (NaN, false)", f, ok)
		}
		// Oversized parse scratch must shrink even when subsequent parse hits the <=18 fast path or zero path.
		bigBuf := make([]byte, 0, maxDecimalScratchCap+512)
		_, buf1, f1 := parseExactDecimalInto(nil, bigBuf, "42", 0)
		if f1 != FaultNone || cap(buf1) > maxDecimalScratchCap {
			t.Fatalf("fast-path parse retained oversized scratch: cap=%d fault=%v", cap(buf1), f1)
		}
		_, buf2, f2 := parseExactDecimalInto(nil, bigBuf, "0", 0)
		if f2 != FaultNone || cap(buf2) > maxDecimalScratchCap {
			t.Fatalf("zero-path parse retained oversized scratch: cap=%d fault=%v", cap(buf2), f2)
		}
		_, buf3, f3 := parseExactDecimalInto(nil, bigBuf, "invalid", 0)
		if f3 != FaultInvalid || cap(buf3) > maxDecimalScratchCap {
			t.Fatalf("invalid-path parse retained oversized scratch: cap=%d fault=%v", cap(buf3), f3)
		}
		smallScratch := make([]byte, 0, 32)
		if kept := shrinkByteScratch(smallScratch); cap(kept) != 32 {
			t.Fatalf("small scratch unexpectedly dropped: cap=%d", cap(kept))
		}
	})
}

func TestNumberScrubFloat32DeadzoneParity(t *testing.T) {
	t.Run("start 2^-24 to 4 crosses deadzone in float32 and does not enter edit on release", func(t *testing.T) {
		var st NumberState
		if _, err := st.SyncLimits("", "", "1"); err != nil {
			t.Fatal(err)
		}
		host := "10"
		st.AdoptHost(host)
		startX := float32(math.Ldexp(1, -24))
		endX := float32(4)

		host, chDown := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerDown, X: startX}, true)
		if chDown {
			t.Fatal("PointerDown should not mutate host")
		}
		host, chMove := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerMove, X: endX}, true)
		if !chMove || host != "11" {
			t.Fatalf("float32 deadzone move (%g -> %g) = (%q, %v), want (11, true)", startX, endX, host, chMove)
		}
		host, chUp := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerUp, X: endX}, true)
		if chUp || host != "11" || st.Editing() {
			t.Fatalf("PointerUp after float32 deadzone scrub = (%q, %v, editing=%v), want (11, false, false)", host, chUp, st.Editing())
		}
	})

	t.Run("opposite-sign MaxFloat32 overflows float32 diff and is ignored", func(t *testing.T) {
		var st NumberState
		if _, err := st.SyncLimits("", "", "1"); err != nil {
			t.Fatal(err)
		}
		host := "10"
		st.AdoptHost(host)
		startX := float32(-math.MaxFloat32)
		endX := float32(math.MaxFloat32)

		host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerDown, X: startX}, true)
		host, chMove := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerMove, X: endX}, true)
		if chMove || host != "10" {
			t.Fatalf("opposite-sign MaxFloat32 move = (%q, %v), want (10, false)", host, chMove)
		}
		// Because the overflow move was ignored, PointerUp treats the gesture as unmoved and enters edit.
		host, chUp := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerUp, X: endX}, true)
		if chUp || host != "10" || !st.Editing() {
			t.Fatalf("PointerUp after ignored overflow move = (%q, %v, editing=%v), want (10, false, true)", host, chUp, st.Editing())
		}
	})
}

func TestNumberStateLimitsLifecycleScrubAndDecimal(t *testing.T) {
	var st NumberState

	// Reject bad steps and bounds without poisoning prior valid limits.
	if _, err := st.SyncLimits("", "", "0"); err == nil {
		t.Fatal("expected error for zero step")
	}
	if _, err := st.SyncLimits("", "", "-0.5"); err == nil {
		t.Fatal("expected error for negative step")
	}
	if _, err := st.SyncLimits("0.5", "", "1"); err == nil {
		t.Fatal("expected error for overprecise min bound")
	}
	if _, err := st.SyncLimits("", "abc", "1"); err == nil {
		t.Fatal("expected error for non-numeric max bound")
	}

	// Inverted min/max swap automatically; trailing zeros in bounds remain valid.
	changed, err := st.SyncLimits("10.000", "0.000", "0.25")
	if err != nil || !changed {
		t.Fatalf("SyncLimits valid = (%v, %v)", changed, err)
	}
	if st.Scale() != 2 || st.MinText() != "0.00" || st.MaxText() != "10.00" {
		t.Fatalf("limits = scale:%d min:%q max:%q", st.Scale(), st.MinText(), st.MaxText())
	}
	// Cached repeat returns false, nil.
	if changed, err := st.SyncLimits("10.000", "0.000", "0.25"); err != nil || changed {
		t.Fatalf("repeat SyncLimits = (%v, %v)", changed, err)
	}

	// AdoptHost, Canonical, Range, RollSeq.
	st.AdoptHost("5")
	if st.Fault() != FaultNone || st.Canonical() != "5.00" || st.Draft != "5.00" {
		t.Fatalf("after AdoptHost(5): fault=%v canonical=%q draft=%q", st.Fault(), st.Canonical(), st.Draft)
	}
	if lo, hi, now, ok := st.Range(); !ok || lo != 0 || hi != 10 || now != 5 {
		t.Fatalf("Range = (%v, %v, %v, %v)", lo, hi, now, ok)
	}
	if r0 := st.SyncRollSeq(); r0 != 0 {
		t.Fatalf("initial rollSeq = %v, want 0", r0)
	}

	// StepButton upward and downward + limit clamping.
	host := "5"
	if next, ch := st.StepButton(host, 1); !ch || next != "5.25" {
		t.Fatalf("StepButton(+1) = (%q, %v)", next, ch)
	} else {
		host = next
	}
	if r1 := st.SyncRollSeq(); r1 != 1 {
		t.Fatalf("rollSeq after +1 = %v, want 1", r1)
	}
	if next, ch := st.StepButton(host, -1); !ch || next != "5.00" {
		t.Fatalf("StepButton(-1) = (%q, %v)", next, ch)
	} else {
		host = next
	}
	if r2 := st.SyncRollSeq(); r2 != 0 {
		t.Fatalf("rollSeq after -1 = %v, want 0", r2)
	}

	// Clamp at max and verify AtLimit blocks further increase.
	host = "10.00"
	st.RefreshHost(host)
	if !st.AtLimit(1) || st.AtLimit(-1) {
		t.Fatalf("AtLimit at max: up=%v down=%v", st.AtLimit(1), st.AtLimit(-1))
	}
	if next, ch := st.StepButton(host, 1); ch || next != "10.00" {
		t.Fatalf("StepButton at max should be no-op: (%q, %v)", next, ch)
	}

	// Empty host & invalid host roll sequence returns NaN.
	st.AdoptHost("")
	if !math.IsNaN(st.SyncRollSeq()) || st.AtLimit(1) || st.AtLimit(-1) {
		t.Fatal("empty state should have NaN rollSeq and false AtLimit")
	}
	if _, _, _, ok := st.Range(); ok {
		t.Fatal("empty state should not expose Range")
	}

	// BeginEditFromInvalid, ValidateDraft, CommitValidDraftForStep + StepAfterDraft, CancelEdit.
	host = "broken"
	st.AdoptHost(host)
	if st.Fault() != FaultInvalid || st.Canonical() != "broken" {
		t.Fatalf("invalid adopt: fault=%v canonical=%q", st.Fault(), st.Canonical())
	}
	st.BeginEditFromInvalid(host)
	st.BeginEditFromInvalid("ignored") // idempotent while editing
	if !st.Editing() {
		t.Fatal("expected editing active")
	}
	st.Draft = "   "
	st.ValidateDraft()
	if st.Fault() != FaultNone {
		t.Fatalf("empty draft should temporarily clear fault, got %v", st.Fault())
	}
	st.Draft = "12.00"
	st.ValidateDraft()
	if st.Fault() != FaultAbove {
		t.Fatalf("12.00 fault = %v, want FaultAbove", st.Fault())
	}
	st.Draft = "-1.00"
	st.ValidateDraft()
	if st.Fault() != FaultBelow {
		t.Fatalf("-1.00 fault = %v, want FaultBelow", st.Fault())
	}
	st.Draft = "4.00"
	st.ValidateDraft()
	if st.Fault() != FaultNone {
		t.Fatalf("4.00 fault = %v, want FaultNone", st.Fault())
	}
	if next, ch := st.CommitValidDraftForStep(host, true); !ch || next != "4.00" {
		t.Fatalf("CommitValidDraftForStep = (%q, %v)", next, ch)
	} else {
		host = next
	}
	// Simulate host callback overriding host before StepAfterDraft.
	host = "6.00"
	if next, ch := st.StepAfterDraft(host, 2, true); !ch || next != "6.50" {
		t.Fatalf("StepAfterDraft = (%q, %v)", next, ch)
	} else {
		host = next
	}
	// FinishEdit with ClampOnBlur=false rejects out-of-range, ClampOnBlur=true clamps.
	st.Draft = "25.00"
	if next, ch := st.FinishEdit(host, true, false); ch || next != host || st.Fault() != FaultAbove {
		t.Fatalf("FinishEdit unclamped = (%q, %v, fault=%v)", next, ch, st.Fault())
	}
	if next, ch := st.FinishEdit(host, true, true); !ch || next != "10.00" || !st.TakePendingFocusDisplay() {
		t.Fatalf("FinishEdit clamped = (%q, %v)", next, ch)
	} else {
		host = next
	}

	// Empty FinishEdit restores invalid host value and keeps editor focus.
	host = "30.00"
	st.AdoptHost(host)
	st.BeginEditFromInvalid(host)
	st.Draft = ""
	if next, ch := st.FinishEdit(host, true, false); ch || next != "30.00" || st.Fault() != FaultAbove || !st.TakePendingFocusEditor() {
		t.Fatalf("empty FinishEdit on invalid host = (%q, %v, fault=%v)", next, ch, st.Fault())
	}

	// Display events, scrubbing, NaN/Inf coordinates, keyboard shortcuts.
	host = "5.00"
	st.AdoptHost(host)
	if !st.AcceptDisplayEvent(DisplayEvent{Kind: DisplayPointerDown, X: 100}) {
		t.Fatal("PointerDown should be accepted")
	}
	if st.AcceptDisplayEvent(DisplayEvent{Kind: DisplayKeyPageUp, Shift: true}) {
		t.Fatal("Shift+PageUp should be rejected")
	}
	if st.AcceptDisplayEvent(DisplayEvent{Kind: DisplayKeyHome, Shift: true}) {
		t.Fatal("Shift+Home should be rejected")
	}
	if st.AcceptDisplayEvent(DisplayEvent{Kind: DisplayEventKind(99)}) {
		t.Fatal("unknown event kind should be rejected")
	}
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerDown, X: 100}, true)
	// Move within deadzone (3px) does not scrub.
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerMove, X: 103}, true); ch || next != host {
		t.Fatalf("deadzone move mutated: (%q, %v)", next, ch)
	}
	// NaN scrub coordinate is ignored cleanly.
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerMove, X: float32(math.NaN())}, true); ch || next != host {
		t.Fatalf("NaN move mutated: (%q, %v)", next, ch)
	}
	// Move past deadzone (+16px => +2 steps = +0.50, Shift => +20 steps = +5.00 -> 10.00).
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerMove, X: 116, Shift: true}, true); !ch || next != "10.00" {
		t.Fatalf("Shift scrub = (%q, %v), want (10.00, true)", next, ch)
	} else {
		host = next
	}
	// PointerUp after scrubbing does NOT enter edit mode.
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerUp, X: 116}, true)
	if st.Editing() {
		t.Fatal("PointerUp after scrub entered edit mode")
	}
	// Unmoved canceled PointerUp does NOT enter edit mode.
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerDown, X: 10}, true)
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerUp, X: 10, Canceled: true}, true)
	if st.Editing() {
		t.Fatal("canceled PointerUp entered edit mode")
	}
	// Unmoved normal PointerUp enters edit mode and CancelEdit restores origin.
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerDown, X: 10}, true)
	host, _ = st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayPointerUp, X: 10}, true)
	if !st.Editing() || !st.TakePendingFocusEditor() {
		t.Fatal("unmoved PointerUp did not enter edit mode")
	}
	if next, ch := st.CancelEdit(host); ch || next != "10.00" || !st.TakePendingFocusDisplay() || st.Editing() {
		t.Fatalf("CancelEdit = (%q, %v, editing=%v)", next, ch, st.Editing())
	}

	// Display keyboard keys: Home, End, PageDown, PageUp, Up, Down, Enter.
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayKeyHome}, false); !ch || next != "0.00" {
		t.Fatalf("Home = (%q, %v)", next, ch)
	} else {
		host = next
	}
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayKeyPageUp}, false); !ch || next != "2.50" {
		t.Fatalf("PageUp = (%q, %v)", next, ch)
	} else {
		host = next
	}
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayKeyDown}, false); !ch || next != "2.25" {
		t.Fatalf("Down = (%q, %v)", next, ch)
	} else {
		host = next
	}
	if next, ch := st.ApplyDisplayEvent(host, DisplayEvent{Kind: DisplayKeyEnd}, false); !ch || next != "10.00" {
		t.Fatalf("End = (%q, %v)", next, ch)
	} else {
		host = next
	}

	// DecimalInput helpers: ApplyDecimalDraft, NormalizeDecimalOnBlur, StepDecimal.
	var dec NumberState
	if _, err := dec.SyncLimits("0.00", "1.00", "0.05"); err != nil {
		t.Fatal(err)
	}
	dHost := "0.10"
	dec.AdoptHost(dHost)
	dec.Draft = "0.2"
	if next, ch := dec.ApplyDecimalDraft(dHost); !ch || next != "0.20" || dec.Draft != "0.2" {
		t.Fatalf("ApplyDecimalDraft = (%q, %v, draft=%q)", next, ch, dec.Draft)
	} else {
		dHost = next
	}
	if !dec.NormalizeDecimalOnBlur() || dec.Draft != "0.20" {
		t.Fatalf("NormalizeDecimalOnBlur failed: draft=%q", dec.Draft)
	}
	if dec.NormalizeDecimalOnBlur() {
		t.Fatal("second NormalizeDecimalOnBlur should be false")
	}
	dec.Draft = "abc"
	if next, ch := dec.ApplyDecimalDraft(dHost); ch || next != "0.20" || dec.Fault() != FaultInvalid {
		t.Fatalf("invalid ApplyDecimalDraft = (%q, %v, fault=%v)", next, ch, dec.Fault())
	}
	if dec.NormalizeDecimalOnBlur() {
		t.Fatal("NormalizeDecimalOnBlur must not run while invalid")
	}
	if next, ch := dec.StepDecimal(dHost, 1); !ch || next != "0.25" || dec.Draft != "0.25" {
		t.Fatalf("StepDecimal = (%q, %v, draft=%q)", next, ch, dec.Draft)
	}
	dec.Draft = "   "
	if next, ch := dec.ApplyDecimalDraft("0.25"); ch || next != "0.25" || dec.Fault() != FaultNone {
		t.Fatalf("empty ApplyDecimalDraft = (%q, %v, fault=%v)", next, ch, dec.Fault())
	}
	if next, ch := dec.StepDecimal("0.25", -100); !ch || next != "0.00" {
		t.Fatalf("StepDecimal clamp to min = (%q, %v)", next, ch)
	}

	// Default step, accessor coverage, superseded CancelEdit/FinishEdit, empty valid FinishEdit,
	// DisplayKeyEnd/Enter/Space, PointerDown on empty state, and burst drain release.
	var defSt NumberState
	if ch, err := defSt.SyncLimits("", "", ""); err != nil || !ch || defSt.Scale() != 0 {
		t.Fatalf("default step SyncLimits = (%v, %v, scale=%d)", ch, err, defSt.Scale())
	}
	if defSt.EditorGeneration() != 0 || defSt.wasEditorFocused || defSt.TakePendingFocusEditor() || defSt.TakePendingFocusDisplay() {
		t.Fatal("fresh default state had unexpected flags")
	}
	defSt.SetWasEditorFocused(true)
	if !defSt.wasEditorFocused {
		t.Fatal("SetWasEditorFocused(true) did not stick")
	}
	if defSt.AcceptDisplayEvent(DisplayEvent{Kind: DisplayKeyEnd}) {
		t.Fatal("DisplayKeyEnd without max should be rejected")
	}
	defSt.AdoptHost("")
	defSt.ApplyDisplayEvent("", DisplayEvent{Kind: DisplayPointerDown, X: 0}, true)
	if next, ch := defSt.ApplyDisplayEvent("", DisplayEvent{Kind: DisplayPointerMove, X: 16}, true); !ch || next != "2" {
		t.Fatalf("scrub from empty host = (%q, %v), want (2, true)", next, ch)
	}
	defSt.AdoptHost("2")
	defSt.ApplyDisplayEvent("2", DisplayEvent{Kind: DisplayKeyEnter}, false)
	if !defSt.Editing() || !defSt.TakePendingFocusEditor() {
		t.Fatal("DisplayKeyEnter did not enter edit mode")
	}
	defSt.Draft = "invalid"
	if next, ch := defSt.CommitValidDraftForStep("2", true); ch || next != "2" {
		t.Fatalf("invalid draft CommitValidDraftForStep = (%q, %v)", next, ch)
	}
	defSt.Draft = ""
	if next, ch := defSt.FinishEdit("2", true, false); ch || next != "2" || !defSt.TakePendingFocusDisplay() {
		t.Fatalf("empty valid FinishEdit = (%q, %v)", next, ch)
	}
	defSt.ApplyDisplayEvent("2", DisplayEvent{Kind: DisplayKeySpace}, false)
	if next, ch := defSt.FinishEdit("99", true, false); ch || next != "99" || defSt.Editing() {
		t.Fatalf("superseded FinishEdit = (%q, %v, editing=%v)", next, ch, defSt.Editing())
	}
	defSt.ApplyDisplayEvent("99", DisplayEvent{Kind: DisplayKeyEnter}, false)
	if next, ch := defSt.CancelEdit("100"); ch || next != "100" || defSt.Editing() {
		t.Fatalf("superseded CancelEdit = (%q, %v, editing=%v)", next, ch, defSt.Editing())
	}
}

func TestNumberHotPathsZeroAllocs(t *testing.T) {
	var st NumberState
	if _, err := st.SyncLimits("0.00", "100.00", "0.05"); err != nil {
		t.Fatal(err)
	}
	host := "12.50"
	st.AdoptHost(host)
	st.SyncRollSeq()

	checkZero := func(name string, fn func()) {
		t.Helper()
		allocs := testing.AllocsPerRun(100, fn)
		if allocs != 0 {
			t.Errorf("%s allocated %.1f allocs/op, want 0", name, allocs)
		}
	}

	checkZero("SyncLimits(cached)", func() {
		sinkNumBool, sinkNumErr = st.SyncLimits("0.00", "100.00", "0.05")
	})
	if sinkNumBool || sinkNumErr != nil {
		t.Fatalf("SyncLimits sink = (%v, %v)", sinkNumBool, sinkNumErr)
	}

	checkZero("RefreshHost(unchanged)", func() {
		sinkNumBool = st.RefreshHost(host)
	})
	if sinkNumBool {
		t.Fatal("RefreshHost unchanged should be false")
	}

	checkZero("Canonical", func() {
		sinkNumStr = st.Canonical()
	})
	if sinkNumStr != "12.50" {
		t.Fatalf("Canonical sink = %q, want 12.50", sinkNumStr)
	}

	checkZero("SyncRollSeq(unchanged)", func() {
		sinkNumF64A = st.SyncRollSeq()
	})
	if sinkNumF64A != 0 {
		t.Fatalf("SyncRollSeq sink = %v, want 0", sinkNumF64A)
	}

	checkZero("AtLimit+Range", func() {
		sinkNumBool = st.AtLimit(1) || st.AtLimit(-1)
		sinkNumF64A, sinkNumF64B, sinkNumF64C, sinkNumBool = st.Range()
	})
	if !sinkNumBool || sinkNumF64A != 0 || sinkNumF64B != 100 || sinkNumF64C != 12.5 {
		t.Fatalf("Range sink = (%v, %v, %v, %v)", sinkNumF64A, sinkNumF64B, sinkNumF64C, sinkNumBool)
	}

	st.Draft = "42.25"
	checkZero("ValidateDraft(<=18 digits)", func() {
		st.ValidateDraft()
		sinkNumFault = st.Fault()
	})
	if sinkNumFault != FaultNone {
		t.Fatalf("ValidateDraft valid sink = %v", sinkNumFault)
	}
	st.Draft = "142.25"
	checkZero("ValidateDraft(above)", func() {
		st.ValidateDraft()
		sinkNumFault = st.Fault()
	})
	if sinkNumFault != FaultAbove {
		t.Fatalf("ValidateDraft above sink = %v, want FaultAbove", sinkNumFault)
	}

	checkZero("AcceptDisplayEvent", func() {
		sinkNumBool = st.AcceptDisplayEvent(DisplayEvent{Kind: DisplayPointerMove, X: 12})
	})
	if !sinkNumBool {
		t.Fatalf("display event sink = %v", sinkNumBool)
	}

	// Stepping at max bound is a 0-alloc steady-state operation, and sink tracks the returned host.
	atMax := "100.00"
	st.AdoptHost(atMax)
	checkZero("StepButton(at max)", func() {
		sinkNumStr, sinkNumBool = st.StepButton(atMax, 1)
	})
	if sinkNumStr != "100.00" || sinkNumBool {
		t.Fatalf("StepButton at max sink = (%q, %v)", sinkNumStr, sinkNumBool)
	}
	// Confirm Canonical sink updates when state changes.
	checkZero("Canonical(at max)", func() {
		sinkNumStr = st.Canonical()
	})
	if sinkNumStr != "100.00" {
		t.Fatalf("Canonical updated sink = %q, want 100.00", sinkNumStr)
	}
}

func TestNumberStateApplyAndStepAvoidDoubleParse(t *testing.T) {
	var st NumberState
	const maxBig = "12345678901234567890.25"
	if _, err := st.SyncLimits("0.00", maxBig, "0.25"); err != nil {
		t.Fatalf("SyncLimits failed: %v", err)
	}
	st.AdoptHost("12345678901234567890.00")

	// ApplyDecimalDraft with unformatted user draft commits canonical value,
	// preserves typed draft, advances EditorGeneration, and updates Range/Fault.
	gen0 := st.EditorGeneration()
	st.Draft = "12,345,678,901,234,567,890.25"
	got, changed := st.ApplyDecimalDraft("12345678901234567890.00")
	if !changed || got != maxBig || st.Canonical() != maxBig {
		t.Fatalf("ApplyDecimalDraft = (%q, %v), canonical=%q", got, changed, st.Canonical())
	}
	if st.Draft != "12,345,678,901,234,567,890.25" {
		t.Fatalf("ApplyDecimalDraft overwrote typed Draft: %q", st.Draft)
	}
	if st.EditorGeneration() != gen0+1 || st.Fault() != FaultNone {
		t.Fatalf("gen=%d (want %d) fault=%v", st.EditorGeneration(), gen0+1, st.Fault())
	}
	if !st.NormalizeDecimalOnBlur() || st.Draft != maxBig {
		t.Fatalf("NormalizeDecimalOnBlur draft = %q, want %q", st.Draft, maxBig)
	}

	// StepDecimal must not re-parse through parseExactDecimalInto (which would
	// overwrite parseTmp). Verify with a sentinel in parseTmp.
	const sentinel int64 = 987654321
	st.parseTmp.SetInt64(sentinel)
	gen1 := st.EditorGeneration()
	gotStep, stepChanged := st.StepDecimal(maxBig, 1)
	if gotStep != maxBig || stepChanged {
		t.Fatalf("clamped StepDecimal = (%q, %v), want (%q, false)", gotStep, stepChanged, maxBig)
	}
	if st.EditorGeneration() != gen1+1 {
		t.Fatalf("EditorGeneration = %d, want %d", st.EditorGeneration(), gen1+1)
	}
	if !st.parseTmp.IsInt64() || st.parseTmp.Int64() != sentinel {
		t.Fatalf("StepDecimal unexpectedly re-parsed formatted string (parseTmp=%s)", st.parseTmp.String())
	}

	// Stepping down from maxBig moves by exactly one 0.25 step without precision loss.
	down, changed := st.StepDecimal(maxBig, -1)
	if !changed || down != "12345678901234567890.00" || st.Canonical() != "12345678901234567890.00" || st.Draft != "12345678901234567890.00" {
		t.Fatalf("StepDecimal(-1) = (%q, %v), canonical=%q draft=%q", down, changed, st.Canonical(), st.Draft)
	}
	if !st.parseTmp.IsInt64() || st.parseTmp.Int64() != sentinel {
		t.Fatalf("StepDecimal(-1) unexpectedly re-parsed formatted string (parseTmp=%s)", st.parseTmp.String())
	}

	// Steady-state StepDecimal and ApplyDecimalDraft on int64-range decimals
	// stay strictly zero-allocation.
	var small NumberState
	if _, err := small.SyncLimits("0.00", "100.00", "0.25"); err != nil {
		t.Fatalf("SyncLimits failed: %v", err)
	}
	small.AdoptHost("100.00")
	allocsStep := testing.AllocsPerRun(100, func() {
		sinkNumStr, sinkNumBool = small.StepDecimal("100.00", 1)
	})
	if allocsStep != 0 {
		t.Fatalf("StepDecimal steady-state allocs = %v, want 0", allocsStep)
	}
	small.Draft = "100.00"
	allocsApply := testing.AllocsPerRun(100, func() {
		sinkNumStr, sinkNumBool = small.ApplyDecimalDraft("100.00")
	})
	if allocsApply != 0 {
		t.Fatalf("ApplyDecimalDraft steady-state allocs = %v, want 0", allocsApply)
	}
}

func TestNumberStateStepDecimalRefreshesHost(t *testing.T) {
	var st NumberState
	if _, err := st.SyncLimits("0.00", "100.00", "0.25"); err != nil {
		t.Fatal(err)
	}
	st.AdoptHost("10.00")

	got, changed := st.StepDecimal("50.00", 1)
	if !changed || got != "50.25" || st.Canonical() != "50.25" || st.Draft != "50.25" {
		t.Fatalf("StepDecimal after host update = (%q, %v) canonical=%q draft=%q, want (\"50.25\", true)",
			got, changed, st.Canonical(), st.Draft)
	}

	gotMax, changedMax := st.StepDecimal("100.00", 1)
	if changedMax || gotMax != "100.00" || st.Canonical() != "100.00" {
		t.Fatalf("StepDecimal at new host max = (%q, %v) canonical=%q, want (\"100.00\", false)",
			gotMax, changedMax, st.Canonical())
	}
}

func TestNumberStateAcceptDisplayEventPureValidation(t *testing.T) {
	var unbounded NumberState
	if _, err := unbounded.SyncLimits("", "", "1"); err != nil {
		t.Fatal(err)
	}
	// Home/End without bounds and Shift on non-shift keys must be rejected.
	for _, ev := range []DisplayEvent{
		{Kind: DisplayKeyHome},
		{Kind: DisplayKeyEnd},
		{Kind: DisplayKeyPageUp, Shift: true},
		{Kind: DisplayKeyPageDown, Shift: true},
		{Kind: DisplayKeyEnter, Shift: true},
		{Kind: DisplayKeySpace, Shift: true},
		{Kind: DisplayEventKind(99)},
	} {
		if unbounded.AcceptDisplayEvent(ev) {
			t.Fatalf("unbounded AcceptDisplayEvent(%+v) = true, want false", ev)
		}
	}

	var bounded NumberState
	if _, err := bounded.SyncLimits("0", "10", "1"); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []DisplayEvent{
		{Kind: DisplayKeyHome, Shift: true},
		{Kind: DisplayKeyEnd, Shift: true},
		{Kind: DisplayKeyPageUp, Shift: true},
		{Kind: DisplayKeyPageDown, Shift: true},
		{Kind: DisplayKeyEnter, Shift: true},
		{Kind: DisplayKeySpace, Shift: true},
	} {
		if bounded.AcceptDisplayEvent(ev) {
			t.Fatalf("bounded Shift AcceptDisplayEvent(%+v) = true, want false", ev)
		}
	}
	for _, ev := range []DisplayEvent{
		{Kind: DisplayPointerDown, X: 10},
		{Kind: DisplayPointerMove, X: 12, Shift: true},
		{Kind: DisplayPointerUp, X: 12},
		{Kind: DisplayKeyHome},
		{Kind: DisplayKeyEnd},
		{Kind: DisplayKeyUp},
		{Kind: DisplayKeyUp, Shift: true},
		{Kind: DisplayKeyDown},
		{Kind: DisplayKeyDown, Shift: true},
		{Kind: DisplayKeyPageUp},
		{Kind: DisplayKeyPageDown},
		{Kind: DisplayKeyEnter},
		{Kind: DisplayKeySpace},
	} {
		if !bounded.AcceptDisplayEvent(ev) {
			t.Fatalf("bounded AcceptDisplayEvent(%+v) = false, want true", ev)
		}
	}

	// Pure validation must never allocate or enqueue events on a fresh state.
	allocs := testing.AllocsPerRun(50, func() {
		var fresh NumberState
		sinkNumBool = fresh.AcceptDisplayEvent(DisplayEvent{Kind: DisplayKeyUp})
	})
	if allocs != 0 {
		t.Fatalf("AcceptDisplayEvent allocated %.1f times/op on fresh state (want 0 pure validation)", allocs)
	}
}

func BenchmarkNumberCoreHotPaths(b *testing.B) {
	b.Run("SyncRefreshCanonical", func(b *testing.B) {
		var st NumberState
		_, _ = st.SyncLimits("0.00", "100.00", "0.05")
		host := "12.50"
		st.AdoptHost(host)
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			sinkNumBool, sinkNumErr = st.SyncLimits("0.00", "100.00", "0.05")
			sinkNumBool = st.RefreshHost(host)
			sinkNumStr = st.Canonical()
			sinkNumF64A = st.SyncRollSeq()
			sinkNumF64A, sinkNumF64B, sinkNumF64C, sinkNumBool = st.Range()
		}
	})
	b.Run("ValidateDraft", func(b *testing.B) {
		var st NumberState
		_, _ = st.SyncLimits("0.00", "1000000.00", "0.05")
		st.AdoptHost("12.50")
		st.Draft = "123,456.75"
		b.ReportAllocs()
		b.ResetTimer()
		for range b.N {
			st.ValidateDraft()
			sinkNumFault = st.Fault()
		}
	})
}
