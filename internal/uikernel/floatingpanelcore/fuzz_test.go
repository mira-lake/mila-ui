package floatingpanelcore

import (
	"errors"
	"math"
	"testing"
	"time"
	"unicode/utf8"
)

func FuzzResolveLayoutAndViewportClamping(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	f.Add(float32(840), float32(560), float32(360), float32(196), float32(24), float32(40), float32(120), float32(32), uint8(PlacementAuto), false)
	f.Add(float32(640), float32(480), float32(220), float32(160), float32(360), float32(80), float32(40.000004), float32(32), uint8(PlacementEnd), false)
	f.Add(float32(860), float32(400), float32(220), float32(120), float32(360), float32(28), float32(100), float32(34), uint8(PlacementEnd), true)
	f.Add(float32(20), float32(200), float32(360), float32(196), float32(0), float32(0), float32(0), float32(0), uint8(PlacementAbove), false)
	f.Add(nan, negInf, posInf, nan, nan, posInf, negInf, nan, uint8(PlacementBelow), true)
	f.Add(float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), uint8(PlacementEnd), false)
	f.Add(float32(1e-30), float32(1e-30), float32(300), float32(100), float32(0), float32(0), float32(1), float32(1), uint8(PlacementEnd), false)

	f.Fuzz(func(t *testing.T, winW, winH, reqW, measH, ax, ay, aw, ah float32, rawPlacement uint8, rtl bool) {
		p := Placement(rawPlacement % 4)
		in := LayoutInput{
			WindowW:        winW,
			WindowH:        winH,
			RequestedWidth: reqW,
			MeasuredHeight: measH,
			Anchor:         Rect{X: ax, Y: ay, W: aw, H: ah},
			Placement:      p,
			RTL:            rtl,
		}
		got := ResolveLayout(in)

		// Independent finiteness and contract range oracle (using explicit contract numbers).
		for _, v := range []float32{
			got.PanelW, got.MaxAvailH, got.EdgeMarginY, got.PanelX,
			got.TopGap, got.BottomGap, got.MorphDX, got.MorphDY,
		} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("non-finite output %+v for input %+v", got, in)
			}
		}
		if got.PanelW <= 0 || got.MaxAvailH <= 0 || got.EdgeMarginY < 0 || got.TopGap < 0 || got.BottomGap < 0 {
			t.Fatalf("non-positive dimensions or negative gaps: %+v for %+v", got, in)
		}
		if got.TopGap > 0 && got.BottomGap > 0 {
			t.Fatalf("both TopGap and BottomGap positive: %+v", got)
		}
		if math.Abs(float64(got.MorphDX)) > 18+1e-4 || math.Abs(float64(got.MorphDY)) > 12+1e-4 {
			t.Fatalf("morph offset out of clamp bounds: (%v, %v)", got.MorphDX, got.MorphDY)
		}
		ex, ey := exitMorphOffset(got.MorphDX, got.MorphDY)
		if math.IsNaN(float64(ex)) || math.IsInf(float64(ex), 0) || math.IsNaN(float64(ey)) || math.IsInf(float64(ey), 0) ||
			math.Abs(float64(ex)) > math.Abs(float64(got.MorphDX))+1e-4 || math.Abs(float64(ey)) > math.Abs(float64(got.MorphDY))+1e-4 {
			t.Fatalf("invalid exit morph (%v, %v) from (%v, %v)", ex, ey, got.MorphDX, got.MorphDY)
		}

		// Independent viewport containment oracle on realistic coordinates.
		effW := float64(winW)
		if !(winW > 0 && winW <= math.MaxFloat32) {
			effW = 640
		}
		effH := float64(winH)
		if !(winH > 0 && winH <= math.MaxFloat32) {
			effH = 480
		}
		if effW <= 1e6 && effH <= 1e6 {
			const tol = 1e-2
			if float64(got.PanelX) < -tol || float64(got.PanelX)+float64(got.PanelW) > effW+tol {
				t.Fatalf("horizontal overflow: panel=[%v, %v] winW=%v in=%+v", got.PanelX, got.PanelX+got.PanelW, effW, in)
			}
			if float64(got.EdgeMarginY)+float64(got.TopGap) > effH+tol || float64(got.EdgeMarginY)+float64(got.BottomGap) > effH+tol {
				t.Fatalf("vertical gap overflow: margin=%v top=%v bottom=%v winH=%v", got.EdgeMarginY, got.TopGap, got.BottomGap, effH)
			}
		}

		if !got.HasAnchor {
			if got.PlaceAbove || got.TopGap != 0 || got.BottomGap != 0 || got.MorphDX != 0 || got.MorphDY != 8 {
				t.Fatalf("centered invariant violated: %+v", got)
			}
			return
		}

		// Independent LTR <-> RTL mirror symmetry oracle using exact integer coordinates
		// derived from the fuzzed values to avoid float32 ULP ambiguity at exact ties.
		iw := math.Round(math.Max(20, math.Min(4000, effW)))
		ih := math.Round(math.Max(20, math.Min(4000, effH)))
		iax := math.Round(math.Max(-1000, math.Min(4000, float64(ax))))
		iay := math.Round(math.Max(-1000, math.Min(4000, float64(ay))))
		iaw := math.Round(math.Max(1, math.Min(1000, float64(aw))))
		iah := math.Round(math.Max(1, math.Min(1000, float64(ah))))
		irw := math.Round(math.Max(10, math.Min(2000, float64(got.PanelW))))
		imh := math.Round(math.Max(10, math.Min(2000, float64(got.MaxAvailH))))

		ltr := ResolveLayout(LayoutInput{
			WindowW: float32(iw), WindowH: float32(ih), RequestedWidth: float32(irw), MeasuredHeight: float32(imh),
			Anchor: Rect{X: float32(iax), Y: float32(iay), W: float32(iaw), H: float32(iah)}, Placement: p, RTL: false,
		})
		mirroredX := iw - (iax + iaw)
		rtlOut := ResolveLayout(LayoutInput{
			WindowW: float32(iw), WindowH: float32(ih), RequestedWidth: float32(irw), MeasuredHeight: float32(imh),
			Anchor: Rect{X: float32(mirroredX), Y: float32(iay), W: float32(iaw), H: float32(iah)}, Placement: p, RTL: true,
		})
		wantMirroredPanelX := iw - (float64(ltr.PanelX) + float64(ltr.PanelW))
		if math.Abs(float64(rtlOut.PanelX)-wantMirroredPanelX) > 1e-2 ||
			rtlOut.PlaceAbove != ltr.PlaceAbove ||
			math.Abs(float64(rtlOut.TopGap-ltr.TopGap)) > 1e-2 ||
			math.Abs(float64(rtlOut.BottomGap-ltr.BottomGap)) > 1e-2 ||
			math.Abs(float64(rtlOut.MorphDX+ltr.MorphDX)) > 1e-2 ||
			math.Abs(float64(rtlOut.MorphDY-ltr.MorphDY)) > 1e-2 {
			t.Fatalf("LTR/RTL symmetry violated for placement=%v:\nLTR=%+v\nRTL=%+v", p, ltr, rtlOut)
		}
	})
}

func FuzzEvaluateAnchorResizeAndAvailability(f *testing.F) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	f.Add(uint8(0b1111), float32(100), float32(80), float32(90), float32(30), float32(600), float32(400), float32(100), float32(80), float32(90), float32(30), float32(600), float32(400))
	f.Add(uint8(0b1001), float32(350), float32(320), float32(90), float32(30), float32(320), float32(300), float32(100), float32(80), float32(90), float32(30), float32(600), float32(400))
	f.Add(uint8(0b1011), nan, inf, float32(10), float32(10), float32(600), float32(400), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0))
	f.Add(uint8(0b0000), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0))

	f.Fuzz(func(t *testing.T, flags uint8, nx, ny, nw, nh, nww, nwh, lx, ly, lw, lh, lww, lwh float32) {
		valid := flags&1 != 0
		disabled := flags&2 != 0
		inView := flags&4 != 0
		allowUnbound := flags&8 != 0
		now := AnchorSnapshot{Bounds: Rect{X: nx, Y: ny, W: nw, H: nh}, WindowW: nww, WindowH: nwh}
		last := AnchorSnapshot{Bounds: Rect{X: lx, Y: ly, W: lw, H: lh}, WindowW: lww, WindowH: lwh}

		res := EvaluateAnchor(valid, disabled, inView, allowUnbound, now, last)

		if math.IsNaN(float64(res.RightMargin)) || math.IsInf(float64(res.RightMargin), 0) || res.RightMargin < 0 ||
			math.IsNaN(float64(res.BottomMargin)) || math.IsInf(float64(res.BottomMargin), 0) || res.BottomMargin < 0 {
			t.Fatalf("invalid margins in %+v", res)
		}
		if res.Status != AnchorNeedsMarginCheck && (res.RightMargin != 0 || res.BottomMargin != 0) {
			t.Fatalf("non-zero margins when status=%v: %+v", res.Status, res)
		}

		// Independent oracle.
		finite := func(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
		nowFinite := finite(nx) && finite(ny) && finite(nw) && finite(nh) && finite(nww) && finite(nwh)
		switch {
		case !valid:
			want := AnchorUnavailable
			if allowUnbound && last == (AnchorSnapshot{}) {
				want = AnchorVisible
			}
			if res.Status != want {
				t.Fatalf("!valid: got %v, want %v", res.Status, want)
			}
		case disabled || !nowFinite:
			if res.Status != AnchorUnavailable {
				t.Fatalf("disabled/non-finite: got %v, want AnchorUnavailable", res.Status)
			}
		case inView:
			if res.Status != AnchorVisible || res.Snapshot != now {
				t.Fatalf("inView: got %+v, want AnchorVisible", res)
			}
		default:
			shrank := nww < lww || nwh < lwh
			positive := nw > 0 && nh > 0
			outside := nx >= nww || ny >= nwh
			wantMargin := last != (AnchorSnapshot{}) && positive && (shrank || now.Bounds == last.Bounds) && outside
			if wantMargin {
				if res.Status != AnchorNeedsMarginCheck {
					t.Fatalf("expected AnchorNeedsMarginCheck, got %+v", res)
				}
			} else if res.Status != AnchorUnavailable {
				t.Fatalf("expected AnchorUnavailable, got %+v", res)
			}
		}
	})
}

func FuzzSessionSourceTokenAndFocusMachine(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, "doc-a", "Init", "Edit", "Err")
	f.Add([]byte{1, 0, 5, 2, 7, 3, 9, 4, 11, 6, 13, 8, 15, 10, 2, 12}, "中文-id", "αβγ", "新草稿", "")

	f.Fuzz(func(t *testing.T, ops []byte, idSeed, valSeed, draftSeed, errSeed string) {
		var st State

		// Fully independent shadow model — never inspects unexported fields of st.
		var (
			mOpen          bool
			mPendingCloses int
			mGen           uint64
			mEpoch         uint64
			mHasSource     bool
			mAwaiting      bool
			mPresetDraft   bool
			mSource        Source
			mDraft         string
			mError         string
			mAnchorLost    bool
			mReturnFocus   bool
		)
		var staleTokens []DraftToken

		modelToken := func() DraftToken {
			if !mOpen || mAwaiting || !mHasSource || mSource.ID == "" {
				return DraftToken{}
			}
			return DraftToken{ID: mSource.ID, Revision: mSource.Revision, Generation: mGen}
		}
		recordStaleToken := func() {
			if tok := modelToken(); tok.Valid() {
				staleTokens = append(staleTokens, tok)
			}
		}
		modelResetDraft := func(src Source) {
			mSource = src
			mHasSource = true
			mDraft = src.Value
			mError = ""
			mEpoch++
		}
		modelClose := func() {
			if mOpen {
				mOpen = false
				mReturnFocus = true
				mPendingCloses++
			}
		}

		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		now := base
		rev := uint64(1)
		idA := idSeed
		if idA == "" {
			idA = "a"
		}
		idB := idA + "-other"

		for i := 0; i+1 < len(ops) && i < 240; i += 2 {
			op := ops[i] % 16
			arg := ops[i+1]
			now = now.Add(time.Duration(arg%30) * time.Millisecond)

			switch op {
			case 0: // BeginOpen
				recordStaleToken()
				st.BeginOpen()
				mAnchorLost = false
				mOpen = true
				mReturnFocus = false
				mGen++
				mAwaiting = true
				mPresetDraft = false
			case 1: // OpenDraft
				recordStaleToken()
				id := idA
				if arg&1 != 0 {
					id = idB
				}
				src := Source{ID: id, Revision: rev, Value: valSeed}
				st.OpenDraft(src)
				mAnchorLost = false
				mOpen = true
				mReturnFocus = false
				mGen++
				mAwaiting = false
				mPresetDraft = false
				modelResetDraft(src)
			case 2: // Close
				recordStaleToken()
				st.Close()
				modelClose()
			case 3: // SyncSource
				id := idA
				if arg&1 != 0 {
					id = idB
				}
				if arg&2 != 0 {
					recordStaleToken()
					rev++
				}
				val := valSeed
				if arg&4 != 0 {
					val = draftSeed
				}
				src := Source{ID: id, Revision: rev, Value: val}
				if mOpen && !mAwaiting && mHasSource && mSource.ID != src.ID {
					recordStaleToken()
				}
				st.SyncSource(src)
				switch {
				case mOpen && mAwaiting:
					mAwaiting = false
					if mPresetDraft {
						mSource, mHasSource = src, true
						mPresetDraft = false
					} else {
						modelResetDraft(src)
					}
				case !mHasSource:
					mSource, mHasSource = src, true
					mDraft = src.Value
				case mSource.ID != src.ID:
					if mOpen {
						modelClose()
					}
					modelResetDraft(src)
				case mSource.Revision != src.Revision || (!mOpen && mSource.Value != src.Value):
					modelResetDraft(src)
				}
			case 4: // SetDraft
				st.SetDraft(draftSeed)
				mDraft = draftSeed
				mError = ""
				mEpoch++
				if mOpen {
					mPresetDraft = mAwaiting
				}
			case 5: // ReplaceDraft with valid/invalid ID
				targetID := idA
				if arg&1 != 0 {
					targetID = ""
				} else if arg&2 != 0 {
					targetID = idB
				}
				gotOK := st.ReplaceDraft(targetID, draftSeed)
				wantOK := mOpen && !mAwaiting && targetID != "" && mHasSource && mSource.ID == targetID
				if gotOK != wantOK {
					t.Fatalf("ReplaceDraft(%q) = %v, want %v", targetID, gotOK, wantOK)
				}
				if wantOK {
					mDraft = draftSeed
					mError = ""
					mEpoch++
					mPresetDraft = mAwaiting
				}
			case 6: // Active DraftToken must match model and succeed; stale tokens must fail.
				wantTok := modelToken()
				gotTok := st.DraftToken()
				if gotTok != wantTok {
					t.Fatalf("DraftToken = %+v, want %+v", gotTok, wantTok)
				}
				if wantTok.Valid() {
					if !st.ReplaceDraftForToken(wantTok, draftSeed) {
						t.Fatalf("active model token rejected: %+v", wantTok)
					}
					mDraft = draftSeed
					mError = ""
					mEpoch++
				}
				for _, stale := range staleTokens {
					if st.ReplaceDraftForToken(stale, "stale") {
						t.Fatalf("stale token %+v accepted against model token %+v", stale, wantTok)
					}
				}
				if len(staleTokens) > 12 {
					staleTokens = staleTokens[len(staleTokens)-12:]
				}
			case 7: // SelectDraft + ConsumeTextSelection
				st.SelectDraft()
				start, end, apply := st.ConsumeTextSelection(arg&1 != 0)
				if apply != mOpen {
					t.Fatalf("ConsumeTextSelection apply=%v, want %v", apply, mOpen)
				}
				if apply {
					runes := utf8.RuneCountInString(mDraft)
					if start != runes || end != 0 {
						t.Fatalf("SelectDraft selection = (%d, %d), want (%d, 0)", start, end, runes)
					}
				}
			case 8: // SetError / ClearError / ClearErrorForSession
				if arg&1 != 0 {
					st.SetError(errSeed)
					mError = errSeed
				} else if arg&2 != 0 {
					st.ClearError()
					mError = ""
				} else {
					st.ClearErrorForSession(mGen, mEpoch)
					if mOpen && !mAnchorLost {
						mError = ""
					}
				}
			case 9: // DrainPendingCloses
				got := st.DrainPendingCloses()
				if got != mPendingCloses {
					t.Fatalf("DrainPendingCloses = %d, want %d", got, mPendingCloses)
				}
				mPendingCloses = 0
			case 10: // MarkOwnerUnavailable
				recordStaleToken()
				st.MarkOwnerUnavailable()
				modelClose()
				mReturnFocus = false
			case 11: // MarkAnchorLost
				recordStaleToken()
				st.MarkAnchorLost()
				modelClose()
				mAnchorLost = true
			case 12: // SuspendHidden
				st.SuspendHidden()
				mReturnFocus = false
			case 13: // BeginClose + ClosingRemaining
				if mReturnFocus {
					first := st.BeginClose(arg&1 != 0, now, 115*time.Millisecond)
					mReturnFocus = false
					wantFirst := 0
					if mAnchorLost {
						wantFirst = 1
					}
					if first != wantFirst {
						t.Fatalf("BeginClose first=%d, want %d (anchorLost=%v)", first, wantFirst, mAnchorLost)
					}
				}
				rem, closing := st.ClosingRemaining(arg&2 != 0, now)
				if closing && (rem <= 0 || mOpen) {
					t.Fatalf("invalid ClosingRemaining: rem=%v closing=%v open=%v", rem, closing, mOpen)
				}
			case 14: // SelectFocusCandidate independent oracle
				var cands [3]FocusCandidate
				for k := range 3 {
					bits := (arg >> uint(k*2)) & 3
					cands[k] = FocusCandidate{
						Present:   bits != 0,
						Duplicate: bits == 1 && k > 0,
						Resolved:  bits&2 != 0,
						Disabled:  bits == 2,
						Bounds:    Rect{W: float32(bits & 1), H: 0},
					}
				}
				first := int(arg%5) - 1
				gotIdx, gotOK := st.SelectFocusCandidate(cands, first)
				wantIdx, wantOK := -1, false
				startIdx := max(first, 0)
				for k := startIdx; k < 3; k++ {
					c := cands[k]
					eligible := c.Present && !c.Duplicate && ((c.Resolved && !c.Disabled) || (!c.Resolved && (c.Bounds.W > 0 || c.Bounds.H > 0)))
					if eligible {
						wantIdx, wantOK = k, true
						break
					}
				}
				if gotIdx != wantIdx || gotOK != wantOK {
					t.Fatalf("SelectFocusCandidate(%+v, %d) = (%d, %v), want (%d, %v)", cands, first, gotIdx, gotOK, wantIdx, wantOK)
				}
			case 15: // MarkEntered + ConsumeFocusInput
				_ = st.MarkEntered()
				_ = st.ConsumeFocusInput()
			}

			// Verify ALL public state invariants against the independent model.
			wantActiveSource := mSource
			if mOpen && mAwaiting {
				wantActiveSource = Source{}
			}
			if st.IsOpen() != mOpen ||
				st.OpenGeneration() != mGen ||
				st.Epoch() != mEpoch ||
				st.Draft != mDraft ||
				st.Error() != mError ||
				st.AnchorLost() != mAnchorLost ||
				st.NeedsReturnFocus() != mReturnFocus ||
				st.ActiveSource() != wantActiveSource {
				t.Fatalf("op=%d state diverged from independent model:\ngot:  open=%v gen=%d epoch=%d draft=%q err=%q lost=%v retFocus=%v src=%+v\nwant: open=%v gen=%d epoch=%d draft=%q err=%q lost=%v retFocus=%v src=%+v",
					op,
					st.IsOpen(), st.OpenGeneration(), st.Epoch(), st.Draft, st.Error(), st.AnchorLost(), st.NeedsReturnFocus(), st.ActiveSource(),
					mOpen, mGen, mEpoch, mDraft, mError, mAnchorLost, mReturnFocus, wantActiveSource)
			}
		}
	})
}

func FuzzPendingActionAndConfirmPipeline(f *testing.F) {
	f.Add([]byte{0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7}, "doc", "Original", "Edited", "Invalid", false)
	f.Add([]byte{0, 0xFF, 2, 0x01, 3, 0x07, 4, 0x00, 5, 0x0F, 7, 0x03}, "id", "Same", "Same", "", true)

	f.Fuzz(func(t *testing.T, ops []byte, srcID, srcVal, editVal, errMsg string, confirmUnchanged bool) {
		var p PendingAction
		var st State
		src := Source{ID: srcID, Revision: 1, Value: srcVal}
		st.OpenDraft(src)

		// Independent shadow model for PendingAction stage machine.
		oracleKind := ActionNone
		oracleStage := StageQueued
		oracleGen := uint64(0)
		oracleEpoch := uint64(0)
		oracleVal := ""
		oracleHasVal := false

		clearOracle := func() {
			oracleKind = ActionNone
			oracleStage = StageQueued
			oracleGen = 0
			oracleEpoch = 0
			oracleVal = ""
			oracleHasVal = false
		}

		for i := 0; i+1 < len(ops) && i < 200; i += 2 {
			op := ops[i] % 9
			flags := ops[i+1]
			sessionCurrent := flags&1 != 0
			busy := flags&2 != 0
			hostAvail := flags&4 != 0
			anchorAvail := flags&8 != 0
			anchorLost := flags&16 != 0
			composing := flags&32 != 0
			multiline := flags&64 != 0
			gen := uint64(1 + (flags & 1))
			ep := uint64(1 + ((flags >> 1) & 1))

			switch op {
			case 0: // Queue
				kind := ActionKind(flags % 3)
				got := p.Queue(kind, gen, ep, sessionCurrent, busy)
				want := oracleKind == ActionNone && sessionCurrent && kind != ActionNone && !(kind == ActionSubmit && busy)
				if got != want {
					t.Fatalf("Queue(%v, curr=%v, busy=%v) = %v, want %v", kind, sessionCurrent, busy, got, want)
				}
				if want {
					oracleKind = kind
					oracleStage = StageQueued
					oracleGen = gen
					oracleEpoch = ep
					oracleVal = ""
					oracleHasVal = false
				}
			case 1: // QueueSubmitText
				got := p.QueueSubmitText(editVal, gen, ep, sessionCurrent, busy)
				want := oracleKind == ActionNone && sessionCurrent && !busy
				if got != want {
					t.Fatalf("QueueSubmitText(curr=%v, busy=%v) = %v, want %v", sessionCurrent, busy, got, want)
				}
				if want {
					oracleKind = ActionSubmit
					oracleStage = StageQueued
					oracleGen = gen
					oracleEpoch = ep
					oracleVal = editVal
					oracleHasVal = true
				}
			case 2: // PrepareDispatch
				stage, active := p.PrepareDispatch(busy, gen, ep)
				if oracleKind == ActionNone {
					if active {
						t.Fatal("PrepareDispatch returned active=true when empty")
					}
				} else if oracleGen != gen || oracleEpoch != ep || (busy && oracleKind == ActionSubmit) {
					clearOracle()
					if active || p.value != "" || p.hasValue {
						t.Fatalf("PrepareDispatch did not clear stale/busy action: active=%v p=%+v", active, p)
					}
				} else if !active || stage != oracleStage {
					t.Fatalf("PrepareDispatch = (%v, %v), want (%v, true)", stage, active, oracleStage)
				}
			case 3: // AdvanceQueuedPaint
				got := p.AdvanceQueuedPaint()
				want := oracleKind != ActionNone && oracleStage == StageQueued
				if got != want {
					t.Fatalf("AdvanceQueuedPaint = %v, want %v", got, want)
				}
				if want {
					oracleStage = StageArmed
				}
			case 4: // AdvanceArmedPaint
				got := p.AdvanceArmedPaint(sessionCurrent, hostAvail, anchorAvail)
				want := oracleKind != ActionNone && oracleStage == StageArmed
				if got != want {
					t.Fatalf("AdvanceArmedPaint = %v, want %v", got, want)
				}
				if want {
					if !sessionCurrent || !hostAvail || !anchorAvail {
						clearOracle()
					} else {
						oracleStage = StageReady
					}
				}
			case 5: // TakeReady
				kind, val, hasVal, ok := p.TakeReady(gen, ep, sessionCurrent, hostAvail, anchorLost, anchorAvail, busy)
				wantOK := false
				wantKind := ActionNone
				wantVal := ""
				wantHasVal := false
				if oracleKind != ActionNone && oracleStage == StageReady {
					savedKind, savedGen, savedEp, savedVal, savedHasVal := oracleKind, oracleGen, oracleEpoch, oracleVal, oracleHasVal
					clearOracle()
					if sessionCurrent && hostAvail && !anchorLost && anchorAvail &&
						savedGen == gen && savedEp == ep &&
						!(busy && savedKind == ActionSubmit) {
						wantOK = true
						wantKind = savedKind
						wantVal = savedVal
						wantHasVal = savedHasVal
					}
				}
				if ok != wantOK || kind != wantKind || val != wantVal || hasVal != wantHasVal {
					t.Fatalf("TakeReady = (%v, %q, %v, %v), want (%v, %q, %v, %v)", kind, val, hasVal, ok, wantKind, wantVal, wantHasVal, wantOK)
				}
			case 6: // EvaluateTextKey independent oracle
				tk := TextKeyKind(flags % 3)
				hasSubmitMod := flags&128 != 0
				hasAnyMod := hasSubmitMod || (flags&4 != 0)
				dec := EvaluateTextKey(TextKeyInput{
					Kind: tk, HasSubmitMod: hasSubmitMod, HasAnyMod: hasAnyMod,
					Multiline: multiline, Busy: busy, SessionCurrent: sessionCurrent,
					Composing: composing,
				})
				if tk == TextKeyOther && (dec.Action != TextKeyNone || dec.Consumed) {
					t.Fatalf("TextKeyOther consumed: %+v", dec)
				}
				if busy && dec.Action == TextKeyConfirm {
					t.Fatalf("busy confirmed key: %+v", dec)
				}
				if (composing || !sessionCurrent) && tk != TextKeyOther && (dec.Action != TextKeyNone || !dec.Consumed) {
					t.Fatalf("composing/stale key leaked action: %+v", dec)
				}
				if sessionCurrent && !composing && tk == TextKeyEscape && (dec.Action != TextKeyClose || !dec.Consumed) {
					t.Fatalf("active Escape did not close: %+v", dec)
				}
			case 7: // PrepareConfirm + FinishConfirm
				st.OpenDraft(src)
				sGen, sEp := st.OpenGeneration(), st.Epoch()
				hasOnConfirm := flags&1 != 0
				val := editVal
				if flags&2 != 0 {
					val = src.Value
				}
				ch, invoke := st.PrepareConfirm(src, val, hasOnConfirm, confirmUnchanged)
				wantInvoke := hasOnConfirm && (confirmUnchanged || val != src.Value)
				if invoke != wantInvoke {
					t.Fatalf("PrepareConfirm invoke=%v, want %v", invoke, wantInvoke)
				}
				if !invoke {
					if st.IsOpen() {
						t.Fatal("PrepareConfirm without invoke left panel open")
					}
				} else {
					if ch.ID != src.ID || ch.Revision != src.Revision || ch.Value != val {
						t.Fatalf("PrepareConfirm change mismatch: %+v", ch)
					}
					if flags&4 != 0 {
						st.SetDraft("mutated")
						if st.FinishConfirm(sGen, sEp, nil) || !st.IsOpen() || st.Draft != "mutated" {
							t.Fatal("FinishConfirm clobbered mutated session")
						}
					} else if flags&8 != 0 {
						if st.FinishConfirm(sGen, sEp, errors.New(errMsg)) || !st.IsOpen() || st.Error() != errMsg || !st.HasFocusInput() {
							t.Fatal("FinishConfirm error contract violated")
						}
					} else {
						if !st.FinishConfirm(sGen, sEp, nil) || st.IsOpen() || st.Error() != "" {
							t.Fatal("FinishConfirm success contract violated")
						}
					}
				}
			case 8: // Assert PendingAction mirrors oracle and retains no stale string when empty.
				if p.kind != oracleKind || p.stage != oracleStage || p.generation != oracleGen || p.epoch != oracleEpoch || p.value != oracleVal || p.hasValue != oracleHasVal {
					t.Fatalf("PendingAction diverged: got %+v, want kind=%v stage=%v gen=%d ep=%d val=%q has=%v",
						p, oracleKind, oracleStage, oracleGen, oracleEpoch, oracleVal, oracleHasVal)
				}
				if p.kind == ActionNone && (p.value != "" || p.hasValue) {
					t.Fatalf("empty PendingAction retained string: %+v", p)
				}
			}
		}
	})
}

func FuzzTextSpecAndChromeNormalization(f *testing.F) {
	f.Add("Title", "", "", "", "Hint", "", 0, 0, float32(360), uint16(0))
	f.Add("Title", "Custom Label", "Go", "Stop", "Hint", "Draft", -5, -10, float32(math.NaN()), uint16(0xFFFF))
	f.Add("", "", "", "", "", "", math.MaxInt, 1, float32(94), uint16(0x0055))
	f.Add("T", "L", "", "", "P", "", math.MinInt, math.MinInt, float32(math.Inf(1)), uint16(0x00AA))

	f.Fuzz(func(t *testing.T, title, label, submitLbl, cancelLbl, placeholder, draft string, minL, maxL int, panelW float32, flags uint16) {
		multiline := flags&1 != 0
		hasSubtitle := flags&2 != 0
		hasIcon := flags&4 != 0
		showClose := flags&8 != 0
		hasFooter := flags&16 != 0
		composing := flags&32 != 0
		focused := flags&64 != 0
		busy := flags&128 != 0

		spec := ResolveTextSpec(TextSpecInput{
			Title: title, Label: label, SubmitLabel: submitLbl, CancelLabel: cancelLbl,
			Multiline: multiline, MinLines: minL, MaxLines: maxL,
		})
		wantLabel := label
		if wantLabel == "" {
			wantLabel = title
		}
		if spec.Label != wantLabel {
			t.Fatalf("Label = %q, want %q", spec.Label, wantLabel)
		}
		wantMin := minL
		if wantMin <= 0 {
			wantMin = 3
		}
		wantMax := maxL
		if wantMax < wantMin {
			wantMax = max(6, wantMin)
		}
		if spec.MinLines != wantMin || spec.MaxLines != wantMax {
			t.Fatalf("line bounds = (%d, %d), want (%d, %d)", spec.MinLines, spec.MaxLines, wantMin, wantMax)
		}
		if (submitLbl == "") != (spec.SubmitLocaleKey != "") {
			t.Fatalf("SubmitLocaleKey mismatch: submit=%q key=%q", submitLbl, spec.SubmitLocaleKey)
		}
		if (cancelLbl == "") != (spec.CancelLocaleKey != "") {
			t.Fatalf("CancelLocaleKey mismatch: cancel=%q key=%q", cancelLbl, spec.CancelLocaleKey)
		}

		chrome := ResolveChromeLayout(ChromeInput{
			HasTitle: title != "", HasSubtitle: hasSubtitle, HasIcon: hasIcon,
			ShowCloseButton: showClose, HasFooter: hasFooter, PanelWidth: panelW,
		})
		wantHeader := title != "" || hasSubtitle || hasIcon || showClose
		if chrome.HasHeader != wantHeader {
			t.Fatalf("HasHeader = %v, want %v", chrome.HasHeader, wantHeader)
		}
		if math.IsNaN(float64(chrome.FooterPaddingHoriz)) || math.IsInf(float64(chrome.FooterPaddingHoriz), 0) ||
			chrome.FooterPaddingHoriz < 0 || chrome.FooterPaddingHoriz > 16 {
			t.Fatalf("FooterPaddingHoriz out of bounds: %v", chrome.FooterPaddingHoriz)
		}
		if chrome.IconBoxSize <= chrome.IconSize || chrome.IconSize <= 0 {
			t.Fatalf("invalid icon metrics: box=%v icon=%v", chrome.IconBoxSize, chrome.IconSize)
		}
		wantTop := float32(16)
		if wantHeader {
			wantTop = 6
		}
		wantBottom := float32(16)
		if hasFooter {
			wantBottom = 14
		}
		if chrome.BodyPaddingTop != wantTop || chrome.BodyPaddingBottom != wantBottom {
			t.Fatalf("body padding = (%v, %v), want (%v, %v)", chrome.BodyPaddingTop, chrome.BodyPaddingBottom, wantTop, wantBottom)
		}

		gotShift := ShowShiftedPlaceholder(placeholder, draft, composing, focused, busy)
		wantShift := placeholder != "" && draft == "" && !composing && focused && !busy
		if gotShift != wantShift {
			t.Fatalf("ShowShiftedPlaceholder = %v, want %v", gotShift, wantShift)
		}
	})
}
