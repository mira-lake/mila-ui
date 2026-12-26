package inputcore

import (
	"strconv"
	"strings"
	"testing"
)

func TestDecimalBlurRestoresHostFault(t *testing.T) {
	for _, tc := range []struct {
		host, want string
		fault      NumberFault
	}{
		{"abc", "abc", FaultInvalid},
		{"15", "15.0", FaultAbove},
		{"-1", "-1.0", FaultBelow},
		{"5.11", "5.11", FaultTooExact},
		{"5", "5.0", FaultNone},
	} {
		var s NumberState
		s.SyncLimits("0", "10", "0.1")
		s.AdoptHost(tc.host)
		s.Draft = " "
		if _, changed := s.ApplyDecimalDraft(tc.host); changed || s.Fault() != FaultNone {
			t.Fatal("blank draft changed host or retained fault")
		}
		if !s.NormalizeDecimalOnBlur() || s.Draft != tc.want || s.Fault() != tc.fault || s.RefreshHost(tc.host) {
			t.Errorf("%q restored %q fault %v, want %q fault %v", tc.host, s.Draft, s.Fault(), tc.want, tc.fault)
		}
		s.Draft = "broken"
		s.ApplyDecimalDraft(tc.host)
		if s.NormalizeDecimalOnBlur() || s.Draft != "broken" || s.Fault() != FaultInvalid {
			t.Fatal("invalid draft lost on blur")
		}
	}
}

func TestNumberOneSidedRange(t *testing.T) {
	for _, bounds := range [][2]string{{"5", ""}, {"", "5"}} {
		var s NumberState
		s.SyncLimits(bounds[0], bounds[1], "1")
		s.AdoptHost("5")
		if lo, hi, _, ok := s.Range(); ok {
			t.Errorf("incomplete range (%v,%v)", lo, hi)
		}
		if s.AtLimit(-1) != (bounds[0] != "") || s.AtLimit(1) != (bounds[1] != "") {
			t.Fatal("one-sided limit ignored")
		}
	}
}

func TestNumberLimitChangeRebasesHost(t *testing.T) {
	var s NumberState
	s.SyncLimits("0", "10", "1")
	s.AdoptHost("5")
	seq := s.SyncRollSeq()
	s.ApplyDisplayEvent("5", DisplayEvent{Kind: DisplayPointerDown}, true)
	s.SyncLimits("0", "10", "0.1")
	if s.scrubbing || s.Canonical() != "5.0" || s.SyncRollSeq() != seq {
		t.Errorf("stale state after scale change, canonical=%q scrubbing=%v", s.Canonical(), s.scrubbing)
	}
	if v, _ := s.StepButton("5", 1); v != "5.1" {
		t.Errorf("step=%q", v)
	}
	s.AdoptHost("5")
	s.SyncLimits("0", "4", "0.1")
	if s.Fault() != FaultAbove {
		t.Error("new upper bound ignored")
	}
	s.BeginEditFromInvalid("5")
	s.Draft = "3.5"
	gen := s.EditorGeneration()
	for _, step := range []string{"0.1", "bad"} {
		if changed, err := s.SyncLimits("0", "4", step); changed || (err != nil) != (step == "bad") || !s.Editing() || s.EditorGeneration() != gen || s.Draft != "3.5" {
			t.Fatal("unchanged or rejected settings disturbed edit")
		}
	}
	s.SyncLimits("0", "10", "1")
	if s.Editing() || s.Canonical() != "5" || s.Fault() != FaultNone {
		t.Fatal("failed to rebase after decreasing scale")
	}
}

func TestNumberLargeDraftValidation(t *testing.T) {
	var s NumberState
	s.SyncLimits("-1234.01", "1234.01", "0.01")
	for raw, want := range map[string]NumberFault{
		strings.Repeat("9", 10000):       FaultAbove,
		"-" + strings.Repeat("9", 10000): FaultBelow,
		"+001,234.010":                   FaultNone,
		"-001,234.020":                   FaultBelow,
		"-.01":                           FaultNone,
		"-0.000":                         FaultNone,
		"1234.011x":                      FaultInvalid,
	} {
		s.Draft = raw
		if n := testing.AllocsPerRun(3, s.ValidateDraft); n != 0 || s.Fault() != want {
			t.Errorf("%d bytes: allocs=%v fault=%v want %v", len(raw), n, s.Fault(), want)
		}
	}
}

func TestNumberLargeValueRelease(t *testing.T) {
	for _, small := range []string{"1", "", "invalid"} {
		var s NumberState
		s.SyncLimits("", "", "1")
		huge := strings.Repeat("9", 50000)
		s.AdoptHost(huge)
		s.SyncRollSeq()
		huge, _ = s.StepButton(huge, 1)
		s.ApplyDisplayEvent(huge, DisplayEvent{Kind: DisplayPointerDown}, true)
		s.ApplyDisplayEvent(huge, DisplayEvent{Kind: DisplayPointerMove, X: 8}, true)
		s.AdoptHost(small)
		s.SyncRollSeq()
		if cap(s.parseBuf) > maxDecimalScratchCap || cap(s.fmtScratch) > maxDecimalScratchCap || len(s.lastRollText) > 1 || s.scrubOrigin != "" {
			t.Errorf("after %q retained oversized text", small)
		}
		if n := cap(s.parseTmp.Bits()) + cap(s.scrubBaseVal.Bits()) + cap(s.calcTmp.Bits()); n > maxDecimalScratchCap {
			t.Errorf("after %q retained %d words", small, n)
		}
	}
}

func BenchmarkNumberLongDraft(b *testing.B) {
	for _, n := range []int{10000, 50000, 100000, 250000, 500000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var s NumberState
			s.SyncLimits("0", "", "1")
			s.Draft = strings.Repeat("9", n)
			b.ReportAllocs()
			for b.Loop() {
				s.ValidateDraft()
			}
		})
	}
}

func TestCodeLongPaste(t *testing.T) {
	digits := strings.Repeat("123456", 10000)
	cells := make([]string, 6)
	for _, text := range []string{digits, digits + "!"} {
		clear(cells)
		n := testing.AllocsPerRun(3, func() { PasteCode(cells, text, 2, 2, CodeOptions{}) })
		if n > 1 {
			t.Errorf("paste allocated %.0f times", n)
		}
		if text == digits && strings.Join(cells, "") != "123456" || text != digits && strings.Join(cells, "") != "" {
			t.Fatal("incorrect paste")
		}
	}
}

func BenchmarkCodeLongPaste(b *testing.B) {
	digits := strings.Repeat("9", 8000000)
	for name, text := range map[string]string{"valid": digits, "invalid": digits + "!"} {
		b.Run(name, func(b *testing.B) {
			cells := make([]string, 6)
			b.ReportAllocs()
			for b.Loop() {
				PasteCode(cells, text, 2, 2, CodeOptions{})
			}
		})
	}
}
