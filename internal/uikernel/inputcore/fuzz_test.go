package inputcore

import (
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// oracleParseDecimal is an independent big.Rat oracle that validates decimal
// syntax and computes the exact rational value without calling inputcore's
// production decimal parser.
func oracleParseDecimal(raw string, scale int) (*big.Rat, NumberFault) {
	if scale < 0 {
		return nil, FaultInvalid
	}
	s := strings.TrimSpace(raw)
	if len(s) == 0 {
		return nil, FaultInvalid
	}
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if len(s) == 0 {
		return nil, FaultInvalid
	}
	dot := strings.IndexByte(s, '.')
	whole, frac := s, ""
	if dot >= 0 {
		whole, frac = s[:dot], s[dot+1:]
	}
	if whole == "" && frac == "" {
		return nil, FaultInvalid
	}
	if strings.Contains(whole, ",") {
		parts := strings.Split(whole, ",")
		for i, p := range parts {
			if p == "" || len(p) > 3 || (i > 0 && len(p) != 3) {
				return nil, FaultInvalid
			}
		}
		whole = strings.Join(parts, "")
	}
	for i := 0; i < len(whole); i++ {
		if whole[i] < '0' || whole[i] > '9' {
			return nil, FaultInvalid
		}
	}
	for i := 0; i < len(frac); i++ {
		if frac[i] < '0' || frac[i] > '9' {
			return nil, FaultInvalid
		}
	}
	if len(frac) > scale && strings.TrimRight(frac[scale:], "0") != "" {
		return nil, FaultTooExact
	}
	var ratStr strings.Builder
	if neg {
		ratStr.WriteByte('-')
	}
	if whole == "" {
		ratStr.WriteByte('0')
	} else {
		ratStr.WriteString(whole)
	}
	if frac != "" {
		ratStr.WriteByte('.')
		ratStr.WriteString(frac)
	}
	r, ok := new(big.Rat).SetString(ratStr.String())
	if !ok {
		return nil, FaultInvalid
	}
	return r, FaultNone
}

func ratToScaledBigInt(r *big.Rat, scale int) *big.Int {
	pow10 := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(pow10))
	if !scaled.IsInt() {
		panic("oracle rational not integer at scale")
	}
	return new(big.Int).Set(scaled.Num())
}

func oracleFormatScaledInt(v *big.Int, scale int) string {
	s := v.Text(10)
	sign := ""
	if v.Sign() < 0 {
		sign, s = "-", s[1:]
	}
	if scale == 0 {
		return sign + s
	}
	if len(s) <= scale {
		s = strings.Repeat("0", scale-len(s)+1) + s
	}
	return sign + s[:len(s)-scale] + "." + s[len(s)-scale:]
}

// FuzzDecimalParseFormatStepClamp verifies exact-decimal parsing, formatting,
// stepping, and clamping against an independent math/big.Rat oracle.
func FuzzDecimalParseFormatStepClamp(f *testing.F) {
	f.Add("001,234.560", "", "1234.55", "0.01", int8(-1), uint8(2))
	f.Add("-0.51", "-0.5", "", "0.01", int8(1), uint8(2))
	f.Add(" ", "0", "10", "1", int8(1), uint8(0))
	f.Add("12.50", "0.00", "20.00", "0.25", int8(1), uint8(2))
	f.Add("-0.00", "-10.00", "10.00", "0.05", int8(-1), uint8(2))
	f.Add("9,007,199,254,740,993.10", "-1.00", "9007199254740993.20", "0.05", int8(1), uint8(2))
	f.Add("1e999999", "0", "10", "1", int8(1), uint8(0))
	f.Add("1.23abc", "0.00", "5.00", "0.01", int8(1), uint8(2))
	f.Add("1"+strings.Repeat("0", 350), "0", "", "1", int8(1), uint8(0))
	f.Add("0.123", "0.00", "1.00", "0.05", int8(1), uint8(2))
	f.Add("1,23", "", "", "1", int8(-1), uint8(0))

	f.Fuzz(func(t *testing.T, raw, minRaw, maxRaw, stepRaw string, stepSign int8, rawScale uint8) {
		// Guard fuzz corpus strings only against pathological multi-megabyte allocations in fuzz harness.
		if len(raw) > 2048 || len(minRaw) > 512 || len(maxRaw) > 512 || len(stepRaw) > 512 {
			return
		}
		scale := int(rawScale % 12)

		// 1. Verify parser and formatter directly against the independent big.Rat oracle.
		wantRat, wantFault := oracleParseDecimal(raw, scale)
		gotInt, _, gotFault := parseExactDecimalInto(nil, nil, raw, scale)
		if gotFault != wantFault {
			t.Fatalf("parseExactDecimalInto(%q, %d) fault=%v, oracle=%v", raw, scale, gotFault, wantFault)
		}
		if wantFault == FaultNone {
			wantInt := ratToScaledBigInt(wantRat, scale)
			if gotInt == nil || gotInt.Cmp(wantInt) != 0 {
				t.Fatalf("parseExactDecimalInto(%q, %d) = %v, oracle = %v", raw, scale, gotInt, wantInt)
			}
			formatted, _ := formatExactDecimalCached(nil, gotInt, scale, "")
			d, _ := scanDecimal(raw, scale)
			if text := d.canonical(raw, scale); text != formatted {
				t.Fatalf("canonical(%q, %d) = %q, want %q", raw, scale, text, formatted)
			}
			if strings.HasPrefix(formatted, "-0") && (formatted == "-0" || strings.Trim(formatted[2:], ".0") == "") {
				t.Fatalf("negative zero formatted as %q", formatted)
			}
			rtRat, rtFault := oracleParseDecimal(formatted, scale)
			if rtFault != FaultNone || rtRat.Cmp(wantRat) != 0 {
				t.Fatalf("format roundtrip(%q, scale=%d) -> %q rat=%v fault=%v, want %v", raw, scale, formatted, rtRat, rtFault, wantRat)
			}
			fv, finite := exactDecimalFloat(gotInt, scale, formatted)
			if finite && (math.IsNaN(fv) || math.IsInf(fv, 0) || (fv == 0 && math.Signbit(fv))) {
				t.Fatalf("exactDecimalFloat returned bad finite value %v (signbit=%v)", fv, math.Signbit(fv))
			}
		}

		// 2. Verify SyncLimits + StepButton + Range against independent big.Rat arithmetic.
		var st NumberState
		_, err := st.SyncLimits(minRaw, maxRaw, stepRaw)
		if err != nil {
			return
		}
		effStep := stepRaw
		if effStep == "" {
			effStep = "1"
		}
		_, frac, _ := strings.Cut(strings.TrimSpace(effStep), ".")
		stepScale := len(frac)
		stepRat, sf := oracleParseDecimal(effStep, stepScale)
		if sf != FaultNone || stepRat.Sign() <= 0 {
			t.Fatalf("SyncLimits accepted invalid step %q", stepRaw)
		}
		var minRat, maxRat *big.Rat
		if strings.TrimSpace(minRaw) != "" {
			var mf NumberFault
			minRat, mf = oracleParseDecimal(minRaw, stepScale)
			if mf != FaultNone {
				t.Fatalf("SyncLimits accepted invalid min %q", minRaw)
			}
		}
		if strings.TrimSpace(maxRaw) != "" {
			var xf NumberFault
			maxRat, xf = oracleParseDecimal(maxRaw, stepScale)
			if xf != FaultNone {
				t.Fatalf("SyncLimits accepted invalid max %q", maxRaw)
			}
		}
		if minRat != nil && maxRat != nil && minRat.Cmp(maxRat) > 0 {
			minRat, maxRat = maxRat, minRat
		}

		st.AdoptHost(raw)
		startRat, startFault := oracleParseDecimal(raw, stepScale)
		wantHostFault := startFault
		switch {
		case strings.TrimSpace(raw) == "":
			wantHostFault = FaultNone
		case startFault == FaultNone && minRat != nil && startRat.Cmp(minRat) < 0:
			wantHostFault = FaultBelow
		case startFault == FaultNone && maxRat != nil && startRat.Cmp(maxRat) > 0:
			wantHostFault = FaultAbove
		}
		if st.Fault() != wantHostFault {
			t.Fatalf("AdoptHost(%q) fault=%v, oracle=%v, limits=(%q,%q) step=%q", raw, st.Fault(), wantHostFault, minRaw, maxRaw, stepRaw)
		}
		if lo, hi, now, ok := st.Range(); ok {
			if math.IsNaN(lo) || math.IsNaN(hi) || math.IsNaN(now) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || math.IsInf(now, 0) {
				t.Fatalf("Range exposed NaN/Inf: (%v, %v, %v)", lo, hi, now)
			}
		}

		dir := int64(1)
		if stepSign < 0 {
			dir = -1
		}
		nextStr, changed := st.StepButton(raw, dir)
		if startFault == FaultNone {
			atLim := (dir < 0 && minRat != nil && startRat.Cmp(minRat) <= 0) ||
				(dir > 0 && maxRat != nil && startRat.Cmp(maxRat) >= 0)
			if atLim {
				if changed || nextStr != raw {
					t.Fatalf("StepButton at limit changed %q -> %q", raw, nextStr)
				}
				return
			}
		} else {
			startRat = new(big.Rat)
		}
		wantNext := new(big.Rat).Add(startRat, new(big.Rat).Mul(stepRat, big.NewRat(dir, 1)))
		if minRat != nil && wantNext.Cmp(minRat) < 0 {
			wantNext.Set(minRat)
		}
		if maxRat != nil && wantNext.Cmp(maxRat) > 0 {
			wantNext.Set(maxRat)
		}
		gotNextRat, gotNextFault := oracleParseDecimal(nextStr, stepScale)
		if gotNextFault != FaultNone || gotNextRat.Cmp(wantNext) != 0 {
			t.Fatalf("StepButton(%q, %d) = %q (rat=%v fault=%v), oracle=%v", raw, dir, nextStr, gotNextRat, gotNextFault, wantNext)
		}
	})
}

// oracleNormalizeUnbounded is an independent unbounded reference normalizer
// for OTP/verification code inputs.
func oracleNormalizeUnbounded(text string, alpha, upper bool) (string, bool) {
	var out []byte
	for _, r := range text {
		if unicode.IsSpace(r) || r == '-' {
			continue
		}
		if r >= '0' && r <= '9' {
			out = append(out, byte(r))
			continue
		}
		if (alpha || upper) && ((r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')) {
			if upper && r >= 'a' && r <= 'z' {
				r = r - 'a' + 'A'
			}
			out = append(out, byte(r))
			continue
		}
		return "", false
	}
	return string(out), true
}

// FuzzCodeStateMachine checks OTP normalization, dynamic slot resize between
// paste and dispatch, slot distribution, backspace/arrow navigation, and cell
// edits against an independent unbounded shadow model.
func FuzzCodeStateMachine(f *testing.F) {
	f.Add(uint8(4), uint8(6), true, true, []byte{0, 1, 2, 3, 4, 5}, "ab-cd ef", "765")
	f.Add(uint8(6), uint8(3), false, false, []byte{1, 2, 0, 3}, "12!4", "99999999")
	f.Add(uint8(1), uint8(4), true, false, []byte{2, 1, 0}, "a\u0301", "z")
	f.Add(uint8(3), uint8(3), false, true, []byte{0, 3, 2, 1}, " -- \t", "12")

	f.Fuzz(func(t *testing.T, rawLenA, rawLenB uint8, alpha, upper bool, ops []byte, pasteA, editText string) {
		n := int(rawLenA%8) + 1
		altN := int(rawLenB%8) + 1
		opts := CodeOptions{Alphanumeric: alpha, Uppercase: upper}
		cells := make([]string, n)
		shadow := make([]string, n)
		var queue CodePasteQueue

		shadowDistribute := func(text string, at, focused int) (int, bool) {
			if len(shadow) == 0 || text == "" {
				return -1, false
			}
			start := min(max(0, at), len(shadow)-1)
			if len(text) >= len(shadow) {
				start = 0
			}
			cnt := min(len(text), len(shadow)-start)
			for j := 0; j < cnt; j++ {
				shadow[start+j] = text[j : j+1]
			}
			tgt := min(start+cnt, len(shadow)-1)
			return tgt, tgt == focused
		}

		for idx, op := range ops {
			slot := idx % len(cells)
			switch op % 4 {
			case 0: // Queue paste, optionally resize cells before dispatch, then distribute
				queued := queue.Queue(pasteA, slot, opts)
				norm, ok := oracleNormalizeUnbounded(pasteA, alpha, upper)
				wantQueued := ok && norm != ""
				if queued != wantQueued {
					t.Fatalf("Queue(%q) = %v, oracle=%v", pasteA, queued, wantQueued)
				}
				if queued {
					if op&16 != 0 {
						// Resize live slots between Queue and DistributeCode (expansion or shrink).
						nextCells := make([]string, altN)
						copy(nextCells, cells)
						cells = nextCells
						nextShadow := make([]string, altN)
						copy(nextShadow, shadow)
						shadow = nextShadow
					}
					gotTxt, gotAt, took := queue.Take()
					if !took || gotAt != slot || gotTxt != norm {
						t.Fatalf("Take = (%q, %d, %v), want (%q, %d, true)", gotTxt, gotAt, took, norm, slot)
					}
					tgt, resel := DistributeCode(cells, gotTxt, gotAt, slot)
					wTgt, wResel := shadowDistribute(norm, slot, slot)
					if tgt != wTgt || resel != wResel || !slices.Equal(cells, shadow) {
						t.Fatalf("Distribute mismatch (len=%d): got (%q, %d, %v) want (%q, %d, %v)", len(cells), cells, tgt, resel, shadow, wTgt, wResel)
					}
				}
			case 1: // Cell edit
				prev := cells[slot]
				cells[slot] = editText
				shadow[slot] = editText
				res := ApplyCodeCellChange(cells, slot, prev, opts, op&8 != 0, 0)

				norm, ok := oracleNormalizeUnbounded(editText, alpha, upper)
				var wRes CodeChangeResult
				wRes.FocusTarget = -1
				curLen := len(shadow)
				if !ok {
					if prev != "" && len(editText) > len(prev) {
						shadow[slot] = prev
					} else {
						shadow[slot] = ""
					}
				} else if len(norm) > 1 {
					inc := norm
					if slot == curLen-1 && prev != "" {
						if strings.HasPrefix(inc, prev) {
							inc = inc[len(prev):]
						} else if strings.HasSuffix(inc, prev) {
							inc = inc[:len(inc)-len(prev)]
						}
						if inc == "" {
							inc = prev
						}
					}
					shadow[slot] = ""
					tgt, resel := shadowDistribute(inc, slot, slot)
					wRes = CodeChangeResult{FocusTarget: tgt, Reselect: resel, Distributed: true}
				} else {
					shadow[slot] = norm
					if len(norm) == 1 && slot+1 < curLen && op&8 != 0 {
						wRes.FocusTarget = slot + 1
					}
				}
				if res != wRes || !slices.Equal(cells, shadow) {
					t.Fatalf("ApplyCodeCellChange(slot=%d prev=%q raw=%q) got=(%q, %+v) want=(%q, %+v)",
						slot, prev, editText, cells, res, shadow, wRes)
				}
			case 2: // Key navigation / backspace
				keyKind := CodeKeyKind(op >> 4 % 4)
				hasMods := op&4 != 0
				composing := op&8 != 0
				emptyText := cells[slot] == ""
				res := EvaluateCodeTextKey(cells, slot, keyKind, hasMods, composing, emptyText)

				var wRes CodeKeyResult
				wRes.FocusTarget = -1
				if composing {
					wRes.Consumed = keyKind == CodeKeyBackspace || keyKind == CodeKeyPrevious || keyKind == CodeKeyNext
				} else if !hasMods {
					switch {
					case keyKind == CodeKeyBackspace && emptyText && slot > 0:
						shadow[slot-1] = ""
						wRes = CodeKeyResult{Consumed: true, FocusTarget: slot - 1}
					case keyKind == CodeKeyPrevious && slot > 0:
						wRes = CodeKeyResult{Consumed: true, FocusTarget: slot - 1}
					case keyKind == CodeKeyNext && slot+1 < len(shadow):
						wRes = CodeKeyResult{Consumed: true, FocusTarget: slot + 1}
					}
				}
				if res != wRes || !slices.Equal(cells, shadow) {
					t.Fatalf("EvaluateCodeTextKey mismatch: got=(%q, %+v) want=(%q, %+v)", cells, res, shadow, wRes)
				}
			case 3: // Complete check
				wantComplete := true
				for _, c := range shadow {
					if len(c) != 1 {
						wantComplete = false
						break
					}
				}
				if CodeComplete(cells) != wantComplete {
					t.Fatalf("CodeComplete(%q) = %v, want %v", cells, CodeComplete(cells), wantComplete)
				}
			}
		}
	})
}

// FuzzAutoValueTransitions checks the AutoValueState lifecycle against an
// independent shadow state machine.
func FuzzAutoValueTransitions(f *testing.F) {
	f.Add("sa-", "sa-fix", "external", []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add("  seed  ", "seed", "", []byte{1, 2, 4, 1, 5, 6})
	f.Add("", "custom", "other", []byte{1, 3, 7, 4, 0})

	f.Fuzz(func(t *testing.T, seed, typed, external string, ops []byte) {
		var st AutoValueState
		host := ""
		sInit := false
		sLast := ""
		sDraft := ""
		sEditing := false
		sOrigin := ""
		sSeed := ""
		var sGen uint64

		oracleEffective := func(draft, entrySeed string) string {
			tr := strings.TrimSpace(draft)
			if tr == "" {
				return ""
			}
			st := strings.TrimSpace(entrySeed)
			if st != "" && tr == st {
				return ""
			}
			return draft
		}
		shadowAdopt := func(v string) {
			sEditing = false
			sOrigin = ""
			sSeed = ""
			sGen++
			sInit = true
			sLast = v
			sDraft = v
		}

		st.SyncHost(host, false)
		shadowAdopt(host)

		for _, op := range ops {
			switch op % 8 {
			case 0: // SyncHost (maybe unavailable)
				unavail := op&8 != 0
				st.SyncHost(host, unavail)
				if !sInit || host != sLast {
					shadowAdopt(host)
				}
				if unavail && sEditing {
					sEditing = false
					sOrigin = ""
					sSeed = ""
					sDraft = host
				}
			case 1: // EnterEdit
				unavail := op&8 != 0
				got := st.EnterEdit(host, seed, unavail)
				want := false
				if !unavail && !sEditing {
					if !sInit || host != sLast {
						shadowAdopt(host)
					}
					sOrigin = host
					sSeed = seed
					if host == "" {
						sDraft = seed
					} else {
						sDraft = host
					}
					sEditing = true
					sGen++
					want = true
				}
				if got != want {
					t.Fatalf("EnterEdit got=%v want=%v", got, want)
				}
			case 2: // Live draft edit
				useStale := op&8 != 0
				gen := st.EditorGen()
				if useStale {
					gen--
				}
				st.Draft = typed
				sDraft = typed
				next, ch, valid := st.ApplyDraftChange(host, gen)
				var wNext string
				var wCh, wValid bool
				if !sEditing || sGen != gen {
					wNext = host
				} else if host != sLast {
					shadowAdopt(host)
					wNext = host
				} else {
					wNext = oracleEffective(sDraft, sSeed)
					wCh = wNext != host
					sLast = wNext
					wValid = true
				}
				if next != wNext || ch != wCh || valid != wValid {
					t.Fatalf("ApplyDraftChange got=(%q,%v,%v) want=(%q,%v,%v)", next, ch, valid, wNext, wCh, wValid)
				}
				if valid {
					host = next
				}
			case 3: // FinishEdit
				useStale := op&8 != 0
				restore := op&16 != 0
				gen := st.EditorGen()
				if useStale {
					gen--
				}
				final, ch, committed := st.FinishEdit(host, gen, restore)
				var wFinal string
				var wCh, wCommit bool
				if !sEditing || sGen != gen {
					wFinal = host
				} else if host != sLast {
					shadowAdopt(host)
					wFinal = host
				} else {
					wFinal = oracleEffective(sDraft, sSeed)
					wCh = wFinal != host
					sLast = wFinal
					sDraft = wFinal
					sEditing = false
					sOrigin = ""
					sSeed = ""
					sGen++
					wCommit = true
				}
				if final != wFinal || ch != wCh || committed != wCommit {
					t.Fatalf("FinishEdit got=(%q,%v,%v) want=(%q,%v,%v)", final, ch, committed, wFinal, wCh, wCommit)
				}
				if committed {
					host = final
				}
			case 4: // CancelEdit
				gen := st.EditorGen()
				orig, ch, ok := st.CancelEdit(host, gen)
				var wOrig string
				var wCh, wOk bool
				if !sEditing || sGen != gen {
					wOrig = host
				} else if host != sLast {
					shadowAdopt(host)
					wOrig = host
				} else {
					wOrig = sOrigin
					wCh = wOrig != host
					sLast = wOrig
					sDraft = wOrig
					sEditing = false
					sOrigin = ""
					sSeed = ""
					sGen++
					wOk = true
				}
				if orig != wOrig || ch != wCh || ok != wOk {
					t.Fatalf("CancelEdit got=(%q,%v,%v) want=(%q,%v,%v)", orig, ch, ok, wOrig, wCh, wOk)
				}
				if ok {
					host = orig
				}
			case 5: // ResetToAuto
				ch := st.ResetToAuto(host)
				wCh := host != ""
				sLast = ""
				sDraft = ""
				sEditing = false
				sOrigin = ""
				sSeed = ""
				if ch != wCh {
					t.Fatalf("ResetToAuto got=%v want=%v", ch, wCh)
				}
				host = ""
			case 6: // External host override (without SyncHost yet)
				host = external
			case 7: // Draft reset to seed whitespace
				st.Draft = " " + seed + " "
				sDraft = st.Draft
			}

			if st.Editing() != sEditing || st.Draft != sDraft || st.EditorGen() != sGen {
				t.Fatalf("state drift after op %d: got(editing=%v draft=%q gen=%d) want(editing=%v draft=%q gen=%d)",
					op, st.Editing(), st.Draft, st.EditorGen(), sEditing, sDraft, sGen)
			}
		}
	})
}

func ulp32(v float32) float64 {
	a := float32(math.Abs(float64(v)))
	if a == 0 {
		return float64(math.SmallestNonzeroFloat32)
	}
	return float64(math.Nextafter32(a, float32(math.Inf(1))) - a)
}

// FuzzFloatGeometryAndNotchPath verifies finiteness, monotonicity, ULP-aware
// float32 bounds containment, LTR/RTL mirror symmetry, and exact corner/cubic
// path shape across all floating-label layout and notch path helpers.
func FuzzFloatGeometryAndNotchPath(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	f.Add(float32(10), float32(20), float32(220), float32(36), float32(8), float32(1), float32(2), float32(1), float32(64), float32(13), float32(13), false)
	f.Add(float32(0), float32(0), float32(180), float32(28), float32(0), float32(1), float32(1), float32(0.5), float32(40), float32(12), float32(12), true)
	f.Add(float32(999999), float32(20), float32(200), float32(36), float32(0.02), float32(1), float32(2), float32(1), float32(64), float32(0), float32(0), false)
	f.Add(float32(0), float32(0), float32(200), float32(36), float32(0), float32(1), float32(2), float32(0.7), float32(7), float32(13), float32(13), false)
	f.Add(float32(1), float32(20), float32(220), float32(36), float32(1.3333334), float32(1), float32(2), float32(1), float32(64), float32(1.3), float32(13), false)
	f.Add(float32(16777216), float32(20), float32(200), float32(36), float32(1.49), float32(1), float32(2), float32(1), float32(64), float32(12), float32(12), false)
	f.Add(nan, posInf, negInf, nan, posInf, negInf, nan, posInf, negInf, nan, posInf, false)
	f.Add(float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(100), float32(2), float32(2), float32(1), float32(100), float32(10), float32(10), false)

	f.Fuzz(func(t *testing.T, x, y, w, h, radius, width, offset, progress, labelW, raisedStart, raisedEnd float32, rtl bool) {
		// 1. Trailing layout, offset Y, placeholder alpha, label transforms, notch open.
		tr := ComputeFloatTrailingLayout(h, radius, width, rtl, !rtl)
		for _, v := range []float32{tr.EditorPadEnd, tr.RowPadStart, tr.RowPadEnd, tr.Gap, tr.RevealSide, tr.TotalEndInset} {
			if !kernelbase.IsFinite32(v) || v < 0 {
				t.Fatalf("invalid trailing layout value %v in %+v", v, tr)
			}
		}
		ny := FloatNotchOffsetY(h, width, rtl, !rtl)
		if !kernelbase.IsFinite32(ny) {
			t.Fatalf("non-finite FloatNotchOffsetY: %v", ny)
		}
		_, alpha := FloatPlaceholderAlpha(progress, true)
		open := FloatNotchOpen(progress)
		if !kernelbase.IsFinite32(alpha) || alpha < 0 || alpha > 1 || !kernelbase.IsFinite32(open) || open < 0 || open > 1 {
			t.Fatalf("alpha=%v open=%v out of [0,1]", alpha, open)
		}
		if kernelbase.IsFinite32(progress) && progress >= 0 && progress <= 0.9 {
			if nextOpen := FloatNotchOpen(progress + 0.1); nextOpen < open {
				t.Fatalf("FloatNotchOpen non-monotonic: open(%v)=%v > open(%v)=%v", progress, open, progress+0.1, nextOpen)
			}
			_, nextAlpha := FloatPlaceholderAlpha(progress+0.1, true)
			if nextAlpha < alpha {
				t.Fatalf("FloatPlaceholderAlpha non-monotonic: alpha(%v)=%v > alpha(%v)=%v", progress, alpha, progress+0.1, nextAlpha)
			}
		}
		inTr := ComputeFloatInsideLabelTransform(progress, ny, rtl)
		ntTr := ComputeFloatNotchLabelTransform(progress, ny, raisedStart, raisedEnd, raisedStart+20, raisedEnd+20, rtl)
		for _, v := range []float32{inTr.Scale, inTr.OffsetY, inTr.OriginX, ntTr.Scale, ntTr.OffsetY, ntTr.OriginX, ntTr.TranslateX, ntTr.CurrentEnd} {
			if !kernelbase.IsFinite32(v) {
				t.Fatalf("non-finite label transform value: in=%+v notch=%+v", inTr, ntTr)
			}
		}

		// 2. GapBounds finiteness, float32-ULP-aware containment, and LTR/RTL symmetry.
		r := Rect{X: x, Y: y, W: w, H: h}
		spec := FloatNotchSpec{RaisedStart: raisedStart, RaisedEnd: raisedEnd, Radius: radius, Open: open, RTL: rtl}
		gs, ge, ok := spec.GapBounds(r, labelW)
		if ok {
			if !kernelbase.IsFinite32(gs) || !kernelbase.IsFinite32(ge) || ge <= gs {
				t.Fatalf("invalid GapBounds (%v, %v)", gs, ge)
			}
			rad := max(float32(0), radius)
			minX32 := r.X + rad + 1
			maxX32 := r.X + r.W - rad - 1
			if kernelbase.IsFinite32(minX32) && kernelbase.IsFinite32(maxX32) {
				scale := max(float32(math.Abs(float64(gs))), float32(math.Abs(float64(ge))))
				tol := 4 * ulp32(scale)
				if float64(gs) < float64(minX32)-tol || float64(ge) > float64(maxX32)+tol {
					t.Fatalf("GapBounds [%v,%v] escaped float32 inner bounds [%v,%v] (tol=%g) for r=%+v rad=%v",
						gs, ge, minX32, maxX32, tol, r, radius)
				}
			}
		}
		// Mirror symmetry on bounded integer coordinates.
		if kernelbase.IsFinite32(w) && kernelbase.IsFinite32(labelW) && kernelbase.IsFinite32(radius) && kernelbase.IsFinite32(raisedStart) && kernelbase.IsFinite32(raisedEnd) && open > 0 {
			iw := float32(math.Round(math.Max(20, math.Min(1000, float64(w)))))
			irad := float32(math.Round(math.Max(0, math.Min(40, float64(radius)))))
			irs := float32(math.Round(math.Max(0, math.Min(40, float64(raisedStart)))))
			ire := float32(math.Round(math.Max(0, math.Min(40, float64(raisedEnd)))))
			ilw := float32(math.Round(math.Max(1, math.Min(500, float64(labelW)))))
			symRect := Rect{X: 10, Y: 20, W: iw, H: 36}
			ls, le, okL := (FloatNotchSpec{RaisedStart: irs, RaisedEnd: ire, Radius: irad, Open: open, RTL: false}).GapBounds(symRect, ilw)
			rs, re, okR := (FloatNotchSpec{RaisedStart: irs, RaisedEnd: ire, Radius: irad, Open: open, RTL: true}).GapBounds(symRect, ilw)
			if okL != okR {
				t.Fatalf("LTR/RTL ok mismatch: okL=%v okR=%v", okL, okR)
			}
			if okL {
				wantRS := 2*symRect.X + symRect.W - le
				wantRE := 2*symRect.X + symRect.W - ls
				if math.Abs(float64(rs-wantRS)) > 1e-2 || math.Abs(float64(re-wantRE)) > 1e-2 {
					t.Fatalf("LTR/RTL gap symmetry failed: LTR=[%v,%v] RTL=[%v,%v]", ls, le, rs, re)
				}
			}
		}

		// 3. Focus ring geometry finiteness.
		fg := ComputeFloatFocusRingGeometry(r, radius, offset, width)
		for _, v := range []float32{
			fg.OuterRect.X, fg.OuterRect.Y, fg.OuterRect.W, fg.OuterRect.H,
			fg.HaloRect.X, fg.HaloRect.Y, fg.HaloRect.W, fg.HaloRect.H,
			fg.RingRadius, fg.HaloRadius, fg.HaloWidth, fg.HaloCapInset, fg.RingCapInset,
		} {
			if !kernelbase.IsFinite32(v) {
				t.Fatalf("non-finite focus ring geom %+v", fg)
			}
		}

		// 4. BuildNotchedRectPath finiteness, op count, and independent geometric corner/control-point verification.
		built, painted := BuildNotchedRectPath(r, radius, width, gs, ge)
		if painted && !built.UseFallback {
			if built.Count < 6 || built.Count > len(built.Ops) {
				t.Fatalf("unexpected path op count %d", built.Count)
			}
			if built.Ops[0].Kind != PathMoveTo {
				t.Fatalf("first op must be MoveTo, got %v", built.Ops[0].Kind)
			}
			halfW := width * float32(0.5)
			x0, y0 := r.X+halfW, r.Y+halfW
			x1, y1 := r.X+r.W-halfW, r.Y+r.H-halfW
			cr := min(max(float32(0), radius-halfW), min((x1-x0)*float32(0.5), (y1-y0)*float32(0.5)))

			tolX := 2 * ulp32(max(float32(math.Abs(float64(x0))), float32(math.Abs(float64(x1)))))
			tolY := 2 * ulp32(max(float32(math.Abs(float64(y0))), float32(math.Abs(float64(y1)))))
			cubes := 0
			for i := range built.Count {
				op := built.Ops[i]
				if !kernelbase.IsFinite32(op.X) || !kernelbase.IsFinite32(op.Y) {
					t.Fatalf("non-finite endpoint in op %d: %+v", i, op)
				}
				if op.X < x0 || op.X > x1 || op.Y < y0 || op.Y > y1 {
					t.Fatalf("op[%d] endpoint (%v,%v) outside inset box [%v,%v]x[%v,%v]", i, op.X, op.Y, x0, x1, y0, y1)
				}
				if op.Kind == PathCubeTo {
					cubes++
					if !kernelbase.IsFinite32(op.X1) || !kernelbase.IsFinite32(op.Y1) || !kernelbase.IsFinite32(op.X2) || !kernelbase.IsFinite32(op.Y2) {
						t.Fatalf("non-finite cubic controls in op %d: %+v", i, op)
					}
					if float64(op.X1) < float64(x0)-tolX || float64(op.X1) > float64(x1)+tolX ||
						float64(op.Y1) < float64(y0)-tolY || float64(op.Y1) > float64(y1)+tolY ||
						float64(op.X2) < float64(x0)-tolX || float64(op.X2) > float64(x1)+tolX ||
						float64(op.Y2) < float64(y0)-tolY || float64(op.Y2) > float64(y1)+tolY {
						t.Fatalf("op[%d] cubic controls (%v,%v)/(%v,%v) escaped inset box [%v,%v]x[%v,%v] (tol=%g/%g)",
							i, op.X1, op.Y1, op.X2, op.Y2, x0, x1, y0, y1, tolX, tolY)
					}
				}
			}
			if cr <= 0 {
				if built.Count != 6 || cubes != 0 {
					t.Fatalf("sharp-corner path count=%d cubes=%d, want 6/0", built.Count, cubes)
				}
			} else {
				if cubes != 4 || built.Count < 8 || built.Count > 10 {
					t.Fatalf("rounded-corner path count=%d cubes=%d, want 8..10 with 4 cubics", built.Count, cubes)
				}
			}
			// Start and end points both lie on the top inset edge y0, with end.X < start.X.
			first := built.Ops[0]
			last := built.Ops[built.Count-1]
			if first.Y != y0 || last.Y != y0 || !(last.X < first.X) {
				t.Fatalf("notched path top opening invalid: start=(%v,%v) end=(%v,%v) y0=%v", first.X, first.Y, last.X, last.Y, y0)
			}
		}
	})
}

// numberShadow is a fully independent reference model for NumberState with
// scale=2, step=0.25 (unit=25), min=-50.00 (-5000), max=50.00 (5000).
// It never copies values returned by NumberState; every transition is computed
// independently and asserted against NumberState.
type numberShadow struct {
	host          string
	shown         string
	hasVal        bool
	val           *big.Int
	fault         NumberFault
	editing       bool
	hasEditOrigin bool
	editOrigin    string
	draft         string
	scrubbing     bool
	scrubMoved    bool
	scrubStartX   float32
	scrubBase     *big.Int
	hasRoll       bool
	lastRoll      *big.Int
	rollSeq       float64
}

const (
	shadowScale = 2
	shadowUnit  = 25
	shadowMin   = -5000
	shadowMax   = 5000
)

func newNumberShadow(initial string) *numberShadow {
	s := &numberShadow{host: initial}
	s.adoptHost(initial)
	return s
}

func (s *numberShadow) resetScrub() {
	s.scrubbing = false
	s.scrubMoved = false
	s.scrubStartX = 0
	s.scrubBase = nil
}

func (s *numberShadow) retireSession() {
	s.editing = false
	s.hasEditOrigin = false
	s.editOrigin = ""
	s.resetScrub()
}

func (s *numberShadow) rangeFault(v *big.Int) NumberFault {
	if v.Cmp(big.NewInt(shadowMin)) < 0 {
		return FaultBelow
	}
	if v.Cmp(big.NewInt(shadowMax)) > 0 {
		return FaultAbove
	}
	return FaultNone
}

func (s *numberShadow) adoptHost(raw string) {
	s.retireSession()
	s.shown = raw
	s.draft = raw
	s.hasVal = false
	s.val = nil
	s.fault = FaultNone
	if strings.TrimSpace(raw) == "" {
		return
	}
	r, f := oracleParseDecimal(raw, shadowScale)
	if f != FaultNone {
		s.fault = f
		return
	}
	iv := ratToScaledBigInt(r, shadowScale)
	s.val = iv
	s.hasVal = true
	s.draft = oracleFormatScaledInt(iv, shadowScale)
	s.fault = s.rangeFault(iv)
}

func (s *numberShadow) refreshHost() bool {
	if s.host == s.shown {
		return false
	}
	s.adoptHost(s.host)
	return true
}

func (s *numberShadow) canonical() string {
	if s.hasVal {
		return oracleFormatScaledInt(s.val, shadowScale)
	}
	return s.shown
}

func (s *numberShadow) atLimit(dir int64) bool {
	if !s.hasVal {
		return false
	}
	if dir < 0 {
		return s.val.Cmp(big.NewInt(shadowMin)) <= 0
	}
	return s.val.Cmp(big.NewInt(shadowMax)) >= 0
}

func (s *numberShadow) commit(v *big.Int, keepEditing bool) (string, bool) {
	clamped := new(big.Int).Set(v)
	if clamped.Cmp(big.NewInt(shadowMin)) < 0 {
		clamped.SetInt64(shadowMin)
	}
	if clamped.Cmp(big.NewInt(shadowMax)) > 0 {
		clamped.SetInt64(shadowMax)
	}
	formatted := oracleFormatScaledInt(clamped, shadowScale)
	changed := formatted != s.host
	s.host = formatted
	s.shown = formatted
	s.draft = formatted
	s.val = clamped
	s.hasVal = true
	s.fault = FaultNone
	if !keepEditing {
		s.editing = false
		s.hasEditOrigin = false
		s.editOrigin = ""
	}
	return formatted, changed
}

func (s *numberShadow) addSteps(mult int64, keepEditing bool) (string, bool) {
	next := new(big.Int).Mul(big.NewInt(shadowUnit), big.NewInt(mult))
	if s.hasVal {
		next.Add(next, s.val)
	}
	return s.commit(next, keepEditing)
}

func (s *numberShadow) stepButton(dir int64) (string, bool) {
	s.refreshHost()
	if s.atLimit(dir) {
		return s.host, false
	}
	return s.addSteps(dir, false)
}

func (s *numberShadow) enterEdit() {
	s.resetScrub()
	s.editing = true
	s.hasEditOrigin = true
	s.editOrigin = s.host
	s.draft = s.canonical()
}

func (s *numberShadow) applyDisplay(ev DisplayEvent, scrub bool) (string, bool) {
	s.refreshHost()
	switch ev.Kind {
	case DisplayPointerDown:
		s.scrubbing = true
		s.scrubMoved = false
		s.scrubStartX = ev.X
		s.scrubBase = new(big.Int)
		if s.hasVal {
			s.scrubBase.Set(s.val)
		}
	case DisplayPointerMove:
		if s.scrubbing && s.scrubBase != nil && scrub {
			dx := float64(ev.X - s.scrubStartX)
			if math.IsNaN(dx) || math.IsInf(dx, 0) || (!s.scrubMoved && math.Abs(dx) < 4) {
				return s.host, false
			}
			s.scrubMoved = true
			steps := int64(min(1e9, max(-1e9, math.Round(dx/8))))
			if ev.Shift {
				steps *= 10
			}
			next := new(big.Int).Mul(big.NewInt(shadowUnit), big.NewInt(steps))
			next.Add(s.scrubBase, next)
			return s.commit(next, false)
		}
	case DisplayPointerUp:
		edit := s.scrubbing && !s.scrubMoved && !ev.Canceled
		s.resetScrub()
		if edit {
			s.enterEdit()
		}
	case DisplayKeyUp, DisplayKeyDown, DisplayKeyPageUp, DisplayKeyPageDown:
		mult := int64(1)
		if ev.Kind == DisplayKeyPageUp || ev.Kind == DisplayKeyPageDown || ev.Shift {
			mult = 10
		}
		if ev.Kind == DisplayKeyDown || ev.Kind == DisplayKeyPageDown {
			mult = -mult
		}
		return s.addSteps(mult, false)
	case DisplayKeyHome:
		return s.commit(big.NewInt(shadowMin), false)
	case DisplayKeyEnd:
		return s.commit(big.NewInt(shadowMax), false)
	case DisplayKeyEnter, DisplayKeySpace:
		s.enterEdit()
	}
	return s.host, false
}

func (s *numberShadow) validateDraft() {
	tr := strings.TrimSpace(s.draft)
	if tr == "" {
		s.fault = FaultNone
		return
	}
	r, f := oracleParseDecimal(tr, shadowScale)
	if f == FaultNone {
		f = s.rangeFault(ratToScaledBigInt(r, shadowScale))
	}
	s.fault = f
}

func (s *numberShadow) finishEdit(clamp bool) (string, bool) {
	if s.refreshHost() {
		return s.host, false
	}
	tr := strings.TrimSpace(s.draft)
	if tr == "" {
		s.adoptHost(s.host)
		return s.host, false
	}
	r, f := oracleParseDecimal(tr, shadowScale)
	var iv *big.Int
	if f == FaultNone {
		iv = ratToScaledBigInt(r, shadowScale)
		if !clamp {
			f = s.rangeFault(iv)
		}
	}
	if f != FaultNone {
		s.fault = f
		return s.host, false
	}
	return s.commit(iv, false)
}

func (s *numberShadow) cancelEdit() (string, bool) {
	if s.refreshHost() {
		return s.host, false
	}
	orig := s.canonical()
	if s.hasEditOrigin {
		orig = s.editOrigin
	}
	ch := s.host != orig
	s.host = orig
	s.adoptHost(orig)
	return orig, ch
}

func (s *numberShadow) commitDraftForStep(useDraft bool) (string, bool) {
	if s.refreshHost() || !useDraft {
		return s.host, false
	}
	r, f := oracleParseDecimal(s.draft, shadowScale)
	if f == FaultNone {
		iv := ratToScaledBigInt(r, shadowScale)
		if s.rangeFault(iv) == FaultNone {
			return s.commit(iv, true)
		}
	}
	return s.host, false
}

func (s *numberShadow) stepAfterDraft(mult int64, keepEditing bool) (string, bool) {
	s.refreshHost()
	return s.addSteps(mult, keepEditing)
}

func (s *numberShadow) syncRollSeq() float64 {
	if !s.hasVal {
		s.hasRoll = false
		s.lastRoll = nil
		return math.NaN()
	}
	if !s.hasRoll || s.lastRoll == nil {
		s.lastRoll = new(big.Int).Set(s.val)
		s.hasRoll = true
		return s.rollSeq
	}
	switch s.val.Cmp(s.lastRoll) {
	case 1:
		s.rollSeq++
		s.lastRoll.Set(s.val)
	case -1:
		s.rollSeq--
		s.lastRoll.Set(s.val)
	}
	return s.rollSeq
}

func runNumberShadowSequence(t *testing.T, ops []byte, x0, x1 float32, draftText string) (scrubChanges, editCommits, cancels int, rollDelta float64) {
	t.Helper()
	var st NumberState
	if _, err := st.SyncLimits("-50.00", "50.00", "0.25"); err != nil {
		t.Fatal(err)
	}
	prodHost := "10.00"
	st.AdoptHost(prodHost)
	sh := newNumberShadow("10.00")

	initRoll := st.SyncRollSeq()
	if initRoll != sh.syncRollSeq() {
		t.Fatalf("initial roll mismatch: got %v", initRoll)
	}

	assertSync := func(step string, gotNext string, gotCh bool, wantNext string, wantCh bool) {
		t.Helper()
		if gotCh {
			prodHost = gotNext
		}
		if gotNext != wantNext || gotCh != wantCh || prodHost != sh.host {
			t.Fatalf("%s: got=(%q,%v host=%q) want=(%q,%v host=%q)", step, gotNext, gotCh, prodHost, wantNext, wantCh, sh.host)
		}
		if st.Editing() != sh.editing || st.Fault() != sh.fault || st.Canonical() != sh.canonical() || st.Draft != sh.draft {
			t.Fatalf("%s state drift: got(edit=%v fault=%v canon=%q draft=%q) want(edit=%v fault=%v canon=%q draft=%q)",
				step, st.Editing(), st.Fault(), st.Canonical(), st.Draft, sh.editing, sh.fault, sh.canonical(), sh.draft)
		}
		gotRoll := st.SyncRollSeq()
		wantRoll := sh.syncRollSeq()
		if math.IsNaN(wantRoll) {
			if !math.IsNaN(gotRoll) {
				t.Fatalf("%s roll = %v, want NaN", step, gotRoll)
			}
		} else if gotRoll != wantRoll {
			t.Fatalf("%s roll = %v, want %v", step, gotRoll, wantRoll)
		}
	}

	for i, op := range ops {
		switch op % 10 {
		case 0: // StepButton
			dir := int64(1)
			if op&16 != 0 {
				dir = -1
			}
			gn, gc := st.StepButton(prodHost, dir)
			wn, wc := sh.stepButton(dir)
			assertSync("StepButton", gn, gc, wn, wc)
		case 1: // PointerDown
			ev := DisplayEvent{Kind: DisplayPointerDown, X: x0}
			gn, gc := st.ApplyDisplayEvent(prodHost, ev, true)
			wn, wc := sh.applyDisplay(ev, true)
			assertSync("PointerDown", gn, gc, wn, wc)
		case 2: // PointerMove (scrub)
			x := x1
			if i%2 == 0 {
				x = x0 + float32(int8(op))
			}
			ev := DisplayEvent{Kind: DisplayPointerMove, X: x, Shift: op&16 != 0}
			gn, gc := st.ApplyDisplayEvent(prodHost, ev, true)
			wn, wc := sh.applyDisplay(ev, true)
			if wc {
				scrubChanges++
			}
			assertSync("PointerMove", gn, gc, wn, wc)
		case 3: // PointerUp
			ev := DisplayEvent{Kind: DisplayPointerUp, X: x1, Canceled: op&16 != 0}
			gn, gc := st.ApplyDisplayEvent(prodHost, ev, true)
			wn, wc := sh.applyDisplay(ev, true)
			assertSync("PointerUp", gn, gc, wn, wc)
		case 4: // Display keyboard event
			kinds := []DisplayEventKind{DisplayKeyUp, DisplayKeyDown, DisplayKeyPageUp, DisplayKeyPageDown, DisplayKeyHome, DisplayKeyEnd, DisplayKeyEnter, DisplayKeySpace}
			k := kinds[int(op>>4)%len(kinds)]
			ev := DisplayEvent{Kind: k, Shift: op&8 != 0 && (k == DisplayKeyUp || k == DisplayKeyDown)}
			gn, gc := st.ApplyDisplayEvent(prodHost, ev, true)
			wn, wc := sh.applyDisplay(ev, true)
			assertSync("DisplayKey", gn, gc, wn, wc)
		case 5: // Draft mutation + ValidateDraft
			st.Draft = draftText
			sh.draft = draftText
			st.ValidateDraft()
			sh.validateDraft()
			assertSync("ValidateDraft", prodHost, false, sh.host, false)
		case 6: // FinishEdit
			clamp := op&16 != 0
			gn, gc := st.FinishEdit(prodHost, true, clamp)
			wn, wc := sh.finishEdit(clamp)
			if wc {
				editCommits++
			}
			assertSync("FinishEdit", gn, gc, wn, wc)
		case 7: // CancelEdit
			gn, gc := st.CancelEdit(prodHost)
			wn, wc := sh.cancelEdit()
			if wc {
				cancels++
			}
			assertSync("CancelEdit", gn, gc, wn, wc)
		case 8: // CommitValidDraftForStep + StepAfterDraft
			useDraft := st.Editing()
			gn1, gc1 := st.CommitValidDraftForStep(prodHost, useDraft)
			wn1, wc1 := sh.commitDraftForStep(useDraft)
			assertSync("CommitValidDraftForStep", gn1, gc1, wn1, wc1)
			mult := int64(1)
			if op&16 != 0 {
				mult = -10
			}
			gn2, gc2 := st.StepAfterDraft(prodHost, mult, useDraft)
			wn2, wc2 := sh.stepAfterDraft(mult, useDraft)
			assertSync("StepAfterDraft", gn2, gc2, wn2, wc2)
		case 9: // External host replacement
			var ext string
			switch op >> 4 % 4 {
			case 0:
				ext = "25.00"
			case 1:
				ext = "-50.00"
			case 2:
				ext = ""
			case 3:
				ext = "invalid"
			}
			prodHost = ext
			sh.host = ext
			st.RefreshHost(prodHost)
			sh.refreshHost()
			assertSync("RefreshHost", prodHost, false, sh.host, false)
		}

		if lo, hi, now, ok := st.Range(); ok {
			if math.IsNaN(lo) || math.IsNaN(hi) || math.IsNaN(now) || math.IsInf(lo, 0) || math.IsInf(hi, 0) || math.IsInf(now, 0) || lo > hi {
				t.Fatalf("corrupted Range (%v, %v, %v)", lo, hi, now)
			}
		}
	}
	return scrubChanges, editCommits, cancels, sh.rollSeq
}

// FuzzNumberScrubEditCommitCancel drives arbitrary interactive sequences of
// scrubbing, keyboard stepping, editing, committing, canceling, and rolling
// against an independent big.Int shadow model that derives every host, changed,
// editing, fault, canonical, draft, and roll output independently.
func FuzzNumberScrubEditCommitCancel(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, float32(100), float32(124), "12.50")
	f.Add([]byte{1, 2, 2, 3, 5, 6, 7}, float32(0), float32(math.NaN()), "99.99")
	f.Add([]byte{1, 3, 6, 8, 9, 4}, float32(-3e38), float32(3e38), "bad")
	f.Add([]byte{1, 2, 3, 1, 3, 5, 8, 7, 1, 3, 5, 22}, float32(10), float32(42), "99.00")

	f.Fuzz(func(t *testing.T, ops []byte, x0, x1 float32, draftText string) {
		if len(draftText) > 256 {
			return
		}
		runNumberShadowSequence(t, ops, x0, x1, draftText)
	})
}

func TestNumberShadowOracleDeterministicNonNoOpSequence(t *testing.T) {
	// Deterministic sequence that exercises:
	// 1) PointerDown(10) -> PointerMove(42, scrub +4 steps -> 11.00) -> PointerUp
	// 2) PointerDown(10) -> PointerUp (enterEdit) -> Draft("20.00") -> StepFromEditor (commits 20.00 -> 20.25) -> CancelEdit (restores 11.00)
	// 3) PointerDown(10) -> PointerUp (enterEdit) -> Draft("99.00") -> FinishEdit(clamp=true -> 50.00)
	ops := []byte{
		1,  // PointerDown (i=0)
		2,  // PointerMove x1=42 (i=1, odd -> uses x1=42 -> +4 steps -> 11.00)
		3,  // PointerUp after scrub (does not enter edit)
		1,  // PointerDown (i=3)
		3,  // PointerUp unmoved -> enters edit with origin 11.00
		5,  // Draft = "20.00" -> ValidateDraft
		8,  // CommitValidDraftForStep + StepAfterDraft (+1 -> 20.25)
		7,  // CancelEdit -> restores 11.00 (cancel changed=true!)
		1,  // PointerDown
		3,  // PointerUp -> enters edit
		5,  // Draft = "20.00"
		26, // 26%10==6 (FinishEdit), 26&16!=0 (clamp=true) -> commits 20.00 (editCommit changed=true!)
	}
	scrubs, commits, cancels, roll := runNumberShadowSequence(t, ops, 10, 42, "20.00")
	if scrubs == 0 || commits == 0 || cancels == 0 || roll == 0 {
		t.Fatalf("deterministic shadow sequence did not exercise all non-noop transitions: scrubs=%d commits=%d cancels=%d roll=%v",
			scrubs, commits, cancels, roll)
	}
}
