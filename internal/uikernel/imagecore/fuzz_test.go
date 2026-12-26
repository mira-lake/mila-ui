package imagecore

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
)

func FuzzFitZoomPanClamping(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	f.Add(float32(1600), float32(1000), float32(800), float32(600), float32(1), float32(1.5), float32(100))
	f.Add(float32(64), float32(64), float32(800), float32(600), float32(0.05), float32(0.03), float32(-500))
	f.Add(float32(9000), float32(10), float32(752), float32(512), float32(12), float32(18), float32(99999))
	f.Add(float32(1), float32(1200), float32(752), float32(512), float32(0.1), float32(8), float32(0))
	f.Add(nan, float32(100), float32(800), float32(600), nan, nan, nan)
	f.Add(posInf, negInf, float32(0), float32(-10), posInf, negInf, posInf)
	f.Add(float32(1e38), float32(1e-38), float32(1e-38), float32(1e38), float32(1e-30), float32(1e30), float32(-1e38))

	f.Fuzz(func(t *testing.T, iw, ih, sw, sh, cur, next, pan float32) {
		fit := fittedScale(iw, ih, sw, sh)
		if !finitePositive(fit) || fit > 1 {
			t.Fatalf("fittedScale(%v,%v,%v,%v) = %v outside (0, 1]", iw, ih, sw, sh, fit)
		}
		if finitePositive(iw) && finitePositive(ih) && finitePositive(sw) && finitePositive(sh) {
			ref := math.Min(1, math.Min(float64(sw)/float64(iw), float64(sh)/float64(ih)))
			ref32 := float32(ref)
			if finitePositive(ref32) {
				if math.Abs(float64(fit)-float64(ref32)) > 1e-6*math.Max(1, math.Abs(float64(ref32))) {
					t.Fatalf("fittedScale = %v, float64 reference = %v", fit, ref32)
				}
				if float64(fit)*float64(iw) > float64(sw)*(1+1e-5)+1e-5 || float64(fit)*float64(ih) > float64(sh)*(1+1e-5)+1e-5 {
					t.Fatalf("fitted image (%v*%v, %v*%v) exceeds stage (%v, %v)", fit, iw, fit, ih, sw, sh)
				}
			}
		} else if fit != 1 {
			t.Fatalf("invalid dims (%v,%v,%v,%v) yielded fit=%v, want 1", iw, ih, sw, sh, fit)
		}

		clamped := clampZoom(next, cur)
		if !finitePositive(clamped) {
			t.Fatalf("clampZoom(%v, %v) = %v not finite positive", next, cur, clamped)
		}
		effCur := cur
		if !finitePositive(effCur) {
			effCur = 1
		}
		lo := float32(math.Min(float64(minManualScale), float64(effCur)))
		hi := float32(math.Max(float64(maxManualScale), float64(effCur)))
		if clamped < lo || clamped > hi {
			t.Fatalf("clampZoom(%v, %v) = %v outside [%v, %v]", next, cur, clamped, lo, hi)
		}
		if finitePositive(next) {
			if next > effCur && clamped < effCur {
				t.Fatalf("clampZoom reversed upward step: cur=%v next=%v got=%v", effCur, next, clamped)
			}
			if next < effCur && clamped > effCur {
				t.Fatalf("clampZoom reversed downward step: cur=%v next=%v got=%v", effCur, next, clamped)
			}
		}

		cp := clampPanAxis(pan, iw, sw)
		if !isFinite(cp) {
			t.Fatalf("clampPanAxis(%v, %v, %v) = %v non-finite", pan, iw, sw, cp)
		}
		if !finitePositive(iw) || !finitePositive(sw) || iw <= sw {
			if cp != 0 {
				t.Fatalf("clampPanAxis(%v, %v, %v) = %v, want 0", pan, iw, sw, cp)
			}
		} else {
			limit := (float64(iw) - float64(sw)) * 0.5
			if math.Abs(float64(cp)) > limit*(1+1e-5)+1e-5 {
				t.Fatalf("clampPanAxis(%v, %v, %v) = %v exceeds limit %v", pan, iw, sw, cp, limit)
			}
			// Idempotence oracle.
			if again := clampPanAxis(cp, iw, sw); again != cp {
				t.Fatalf("clampPanAxis not idempotent: %v -> %v", cp, again)
			}
		}
	})
}

func FuzzCursorAnchoredZoomAndScroll(f *testing.F) {
	nan := float32(math.NaN())
	f.Add(float32(1000), float32(720), float32(2000), float32(1400), float32(620), float32(430), float32(1.5), true, float32(20), float32(-120), uint8(0))
	f.Add(float32(420), float32(600), float32(64), float32(64), float32(210), float32(300), float32(0.5), false, float32(-10), float32(120), uint8(3))
	f.Add(float32(800), float32(600), float32(12000), float32(10), float32(400), float32(300), float32(1.1), true, float32(0), float32(-999999), uint8(5))
	f.Add(nan, float32(600), float32(1600), float32(1000), nan, float32(300), nan, true, nan, float32(math.Inf(1)), uint8(7))

	f.Fuzz(func(t *testing.T, winW, winH, imgW, imgH, px, py, factor float32, relative bool, scrollDX, scrollDY float32, op uint8) {
		var s State
		s.Open(Origin{Item: "fuzz"})
		layout := s.ResolveStage(StageInput{
			WindowW: winW, WindowH: winH,
			ImageW: imgW, ImageH: imgH, HasImage: true,
		})

		checkStateInvariants := func(step string) {
			t.Helper()
			sc := s.EffectiveScale()
			if !finitePositive(sc) {
				t.Fatalf("%s: non-finite/non-positive scale %v", step, sc)
			}
			gx, gy := s.Pan()
			if !isFinite(gx) || !isFinite(gy) {
				t.Fatalf("%s: non-finite pan (%v, %v)", step, gx, gy)
			}
			if s.IsFitted() && (gx != 0 || gy != 0) {
				t.Fatalf("%s: IsFitted true with non-zero pan (%v, %v)", step, gx, gy)
			}
			if layout.HasImage {
				tw := float64(layout.ImageW) * float64(sc)
				th := float64(layout.ImageH) * float64(sc)
				limX := math.Max(0, (tw-float64(layout.stage.W))*0.5)
				limY := math.Max(0, (th-float64(layout.stage.H))*0.5)
				if isFinite64(limX) && math.Abs(float64(gx)) > limX*(1+1e-4)+1e-3 {
					t.Fatalf("%s: panX %v escaped bound %v", step, gx, limX)
				}
				if isFinite64(limY) && math.Abs(float64(gy)) > limY*(1+1e-4)+1e-3 {
					t.Fatalf("%s: panY %v escaped bound %v", step, gy, limY)
				}
			}
		}

		// Cursor-anchored zoom independent oracle when strictly interior to pan bounds.
		s1 := s.EffectiveScale()
		panX1, panY1 := s.Pan()
		if s.ZoomAround(px, py, factor, relative, imgW, imgH, layout) {
			checkStateInvariants("ZoomAround")
			s2 := s.EffectiveScale()
			panX2, panY2 := s.Pan()
			if layout.HasImage && finitePositive(imgW) && finitePositive(imgH) && isFinite(px) && isFinite(py) &&
				math.Abs(float64(px)) < 1e5 && math.Abs(float64(py)) < 1e5 &&
				float64(imgW) < 1e6 && float64(imgH) < 1e6 && float64(s2) < 100 && float64(s2) > 1e-3 {
				limX := math.Max(0, (float64(imgW)*float64(s2)-float64(layout.stage.W))*0.5)
				limY := math.Max(0, (float64(imgH)*float64(s2)-float64(layout.stage.H))*0.5)
				interiorX := limX > 1 && math.Abs(float64(panX2)) < limX-0.5
				interiorY := limY > 1 && math.Abs(float64(panY2)) < limY-0.5
				if interiorX {
					before := (float64(px) - float64(layout.CenterX) - float64(panX1)) / float64(s1)
					after := (float64(px) - float64(layout.CenterX) - float64(panX2)) / float64(s2)
					if math.Abs(before-after) > 1e-2*math.Max(1, math.Abs(before)) {
						t.Fatalf("cursor X anchor drifted: before=%v after=%v (s %v->%v pan %v->%v)", before, after, s1, s2, panX1, panX2)
					}
				}
				if interiorY {
					before := (float64(py) - float64(layout.CenterY) - float64(panY1)) / float64(s1)
					after := (float64(py) - float64(layout.CenterY) - float64(panY2)) / float64(s2)
					if math.Abs(before-after) > 1e-2*math.Max(1, math.Abs(before)) {
						t.Fatalf("cursor Y anchor drifted: before=%v after=%v (s %v->%v pan %v->%v)", before, after, s1, s2, panY1, panY2)
					}
				}
			}
		}

		// Apply scroll, pan, drag, and toggle operations.
		testHandleScroll(&s, px, py, scrollDX, scrollDY, op&1 != 0, op&2 != 0, op&32 != 0, ScrollPhase(op%5), imgW, imgH, layout)
		checkStateInvariants("HandleScroll")

		s.PanBy(scrollDX, scrollDY, imgW, imgH, layout, op&4 != 0)
		checkStateInvariants("PanBy")

		s.PointerDown(px, py, int(op%3), op&8 != 0)
		s.PointerMove(px+scrollDX, py+scrollDY, imgW, imgH, layout)
		s.PointerUp(px+scrollDX, py+scrollDY, op&16 != 0)
		checkStateInvariants("PointerGesture")

		s.TogglePointZoom(px, py, imgW, imgH, layout)
		checkStateInvariants("TogglePointZoom")
	})
}

func FuzzCaptionClearanceAndFlightGeometry(f *testing.F) {
	nan := float32(math.NaN())
	f.Add(float32(900), float32(640), float32(800), float32(1200), uint8(0b001111), float32(40), float32(60), float32(240), float32(156), float32(0), float32(0))
	f.Add(float32(390), float32(560), float32(1200), float32(800), uint8(0b010101), float32(12), float32(12), float32(100), float32(80), float32(20), float32(-30))
	f.Add(float32(1280), float32(760), float32(64), float32(64), uint8(0b101111), float32(0), float32(0), float32(0), float32(0), float32(0), float32(0))
	f.Add(nan, float32(-10), nan, float32(math.Inf(1)), uint8(0b111111), nan, nan, nan, nan, nan, nan)

	f.Fuzz(func(t *testing.T, winW, winH, imgW, imgH float32, flags uint8, trigX, trigY, trigW, trigH, panX, panY float32) {
		in := StageInput{
			WindowW:     winW,
			WindowH:     winH,
			ImageW:      imgW,
			ImageH:      imgH,
			HasImage:    flags&1 != 0,
			HasTitle:    flags&2 != 0,
			HasCaption:  flags&4 != 0,
			HasMetadata: flags&8 != 0,
			Loading:     flags&16 != 0,
			HasError:    flags&32 != 0,
			HideCaption: flags&64 != 0,
		}
		var s State
		s.Open(Origin{Item: "clearance"})
		layout := s.ResolveStage(in)

		if !finitePositive(layout.WindowW) || !finitePositive(layout.WindowH) || !layout.stage.valid() {
			t.Fatalf("stage layout non-finite: %+v", layout)
		}
		if !finitePositive(layout.EmptyMaxW) || !finitePositive(layout.FooterMaxW) || !finitePositive(layout.FooterPadY) {
			t.Fatalf("chrome metrics non-finite: %+v", layout)
		}

		// Independent caption-clearance separation oracle:
		// Whenever footer is present and the window has room for chrome + at least 1 DIP stage,
		// the fitted image box must stay strictly above the footer pill and below the top toolbar.
		if layout.HasImage && layout.HasFooter {
			hasTitle := !in.HideCaption && in.HasTitle
			hasCaption := !in.HideCaption && in.HasCaption
			hasMetadata := !in.HideCaption && in.HasMetadata
			hasTopLine := hasTitle || hasMetadata
			hasSubLine := hasCaption || in.Loading || in.HasError
			footerH := float32(32)
			if hasTopLine && hasSubLine {
				footerH = 56
			}
			padY := float32(12)
			if layout.WindowW < 520 {
				padY = 8
			}
			footerTop := layout.WindowH - padY - footerH
			if layout.WindowH >= 64+padY+footerH+16+1 && float64(layout.FitH) <= float64(layout.stage.H)+1e-3 {
				imgBottom := layout.CenterY + layout.FitH*0.5
				if imgBottom > footerTop-16+1e-2 {
					t.Fatalf("fitted image bottom %.2f infringed footer clearance (footerTop=%.2f, layout=%+v)", imgBottom, footerTop, layout)
				}
				imgTop := layout.CenterY - layout.FitH*0.5
				if imgTop < 64-1e-2 {
					t.Fatalf("fitted image top %.2f infringed top toolbar clearance 64", imgTop)
				}
			}
		}

		// FlightMotion independent bounds oracle.
		fm := layout.FlightMotion(layout.FitW, layout.FitH, panX, panY, Rect{X: trigX, Y: trigY, W: trigW, H: trigH})
		if fm.HasTrigger {
			for _, v := range []float32{fm.EnterX, fm.EnterY, fm.EnterScale, fm.ExitX, fm.ExitY, fm.ExitScale} {
				if !isFinite(v) {
					t.Fatalf("FlightMotion returned non-finite field: %+v", fm)
				}
			}
			if fm.EnterScale < minFlightScale || fm.EnterScale > maxFlightScale || fm.ExitScale < minFlightScale || fm.ExitScale > maxFlightScale {
				t.Fatalf("FlightMotion scale out of [%v,%v]: %+v", minFlightScale, maxFlightScale, fm)
			}
		}

		// RTL/LTR toolbar overflow mirror-symmetry oracle.
		m := ComputeToolbarMetrics(winW)
		if !finitePositive(m.MaxBarW) || m.MaxBarW < 120 {
			t.Fatalf("ComputeToolbarMetrics invalid MaxBarW: %+v", m)
		}
		if isFinite(trigX) && finitePositive(trigW) && trigW < 1e5 && math.Abs(float64(trigX)) < 1e5 {
			bar := Rect{X: 16, Y: 12, W: 400, H: 36}
			closeLTR := Rect{X: 380, Y: 16, W: 28, H: 28}
			actLTR := Rect{X: trigX, Y: 16, W: trigW, H: 28}
			// Mirror across bar center (bar.X + bar.W/2) to construct RTL equivalent.
			mirror := func(r Rect) Rect {
				return Rect{X: 2*bar.X + bar.W - (r.X + r.W), Y: r.Y, W: r.W, H: r.H}
			}
			var ovLTR, ovRTL ToolbarOverflow
			gotLTR := ovLTR.RecordOverflow(winW, bar, closeLTR, actLTR, m.MaxBarW, false)
			gotRTL := ovRTL.RecordOverflow(winW, bar, mirror(closeLTR), mirror(actLTR), m.MaxBarW, true)
			if gotLTR != gotRTL {
				t.Fatalf("LTR/RTL mirror asymmetry: ltr=%v rtl=%v (actLTR=%+v maxBarW=%v)", gotLTR, gotRTL, actLTR, m.MaxBarW)
			}
		}
	})
}

func FuzzThumbnailAndToolbarControls(f *testing.F) {
	nan := float32(math.NaN())
	f.Add(float32(240), float32(156), float32(8), float32(6), float32(1), float32(0), float32(0), uint8(1), "w", "s", "i")
	f.Add(nan, float32(-5), float32(math.Inf(1)), float32(-2), float32(8), float32(10), float32(-10), uint8(7), "", "", "")
	f.Add(float32(0), float32(0), float32(0), float32(0), float32(0.1), float32(0.49), float32(-0.49), uint8(15), "w1", "s1", "a")
	f.Add(float32(500), float32(300), float32(12), float32(4), float32(1e37), float32(0), float32(0), uint8(2), "w1", "s1", "b")

	f.Fuzz(func(t *testing.T, w, h, rad, fb, scale, panX, panY float32, bits uint8, win, src, item string) {
		tw, th, tr := ThumbnailMetrics(w, h, rad, fb)
		if !finitePositive(tw) || !finitePositive(th) || !isFinite(tr) || tr < 0 {
			t.Fatalf("ThumbnailMetrics(%v,%v,%v,%v) = (%v,%v,%v)", w, h, rad, fb, tw, th, tr)
		}
		if finitePositive(w) && tw != w {
			t.Fatalf("ThumbnailMetrics altered valid width %v -> %v", w, tw)
		}
		if !finitePositive(w) && tw != defaultThumbnailWidth {
			t.Fatalf("ThumbnailMetrics fallback width = %v, want %v", tw, defaultThumbnailWidth)
		}

		// ToolbarAvailability & ScalePercent oracle with independent shadow model.
		var s State
		origin := Origin{Window: win, Source: src, Item: item}
		otherOrigin := Origin{Window: win, Source: src, Item: item + "-other"}
		modelOpen := bits&1 != 0
		modelPainted := modelOpen && (bits&2 != 0)
		var modelOrigin Origin
		if modelOpen {
			s.Open(origin)
			modelOrigin = origin
			if modelPainted {
				s.AdvancePaint(time.Now(), false, false, time.Millisecond)
			}
		}
		if bits&4 != 0 {
			s.ActualSize()
		}
		if isFinite(panX) && isFinite(panY) {
			s.panX, s.panY = panX, panY
		}
		hasImage := bits&8 != 0
		avail := s.ToolbarAvailability(hasImage, scale)
		if !hasImage || !finitePositive(scale) {
			if avail != (ToolbarAvailability{}) {
				t.Fatalf("invalid image/scale produced non-empty availability: %+v", avail)
			}
		} else {
			if avail.FitSelected && avail.ActualSelected {
				t.Fatalf("FitSelected and ActualSelected cannot both be true: %+v", avail)
			}
			if scale == maxManualScale && avail.CanZoomIn {
				t.Fatal("CanZoomIn true at maxManualScale")
			}
			if scale == minManualScale && avail.CanZoomOut {
				t.Fatal("CanZoomOut true at minManualScale")
			}
		}

		pct := s.ScalePercent(hasImage, scale)
		if !hasImage || !finitePositive(scale) {
			if pct != "—" {
				t.Fatalf("ScalePercent(%v, %v) = %q, want —", hasImage, scale, pct)
			}
		} else {
			if !strings.HasSuffix(pct, "%") || strings.Contains(pct, "NaN") || strings.Contains(pct, "Inf") {
				t.Fatalf("ScalePercent(%v, %v) malformed: %q", hasImage, scale, pct)
			}
			if scale < 0.01 {
				if pct != "<1%" {
					t.Fatalf("ScalePercent(%v, %v) = %q, want <1%%", hasImage, scale, pct)
				}
			} else {
				digits := strings.TrimSuffix(pct, "%")
				if _, err := strconv.ParseFloat(digits, 64); err != nil {
					t.Fatalf("ScalePercent(%v, %v) = %q not numeric: %v", hasImage, scale, pct, err)
				}
			}
			// Second call at identical scale must return the identical cached string.
			if again := s.ScalePercent(hasImage, scale); again != pct {
				t.Fatalf("ScalePercent cache mismatch: %q -> %q", pct, again)
			}
		}

		// Independent lifted-thumbnail oracle covering matching, cross-origin, and empty queries.
		sameTrigger := bits&16 != 0
		for _, query := range []Origin{origin, otherOrigin, {}} {
			got := s.IsThumbnailLifted(hasImage, sameTrigger, query)
			var want bool
			if modelOpen && modelPainted && hasImage {
				if modelOrigin != (Origin{}) && query != (Origin{}) {
					want = modelOrigin == query
				} else {
					want = sameTrigger
				}
			}
			if got != want {
				t.Fatalf("IsThumbnailLifted(query=%+v, modelOpen=%v, modelPainted=%v, modelOrigin=%+v) = %v, want %v",
					query, modelOpen, modelPainted, modelOrigin, got, want)
			}
		}

		// Numpad & pan delta oracle.
		nk := NumpadKey(bits % 6)
		hasMods := bits&32 != 0
		dup := bits&64 != 0
		cmd := ResolveNumpadCommand(nk, hasMods, dup)
		if (hasMods || dup) && cmd != CommandNone {
			t.Fatalf("ResolveNumpadCommand did not suppress modified/duplicate keypad: %v", cmd)
		}
		dx, dy := PanStepDelta(PanDirection(bits%5), bits&128 != 0)
		if !isFinite(dx) || !isFinite(dy) || (dx != 0 && dy != 0) {
			t.Fatalf("PanStepDelta returned invalid vector (%v, %v)", dx, dy)
		}
	})
}

func FuzzProgressiveUpgradeAndLifecycle(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, float32(400), float32(250), float32(1600), float32(1000), int64(50))
	f.Add([]byte{0, 2, 2, 2, 5, 1, 6, 7, 8, 9}, float32(40), float32(25), float32(2400), float32(1500), int64(-100))
	f.Add([]byte{0, 4, 5, 3, 8, 9, 10}, float32(0), float32(0), float32(math.NaN()), float32(math.Inf(1)), int64(250))

	f.Fuzz(func(t *testing.T, ops []byte, w1, h1, w2, h2 float32, deltaMs int64) {
		var s State
		origins := []Origin{
			{Window: "w1", Source: "doc", Item: "a"},
			{Window: "w1", Source: "doc", Item: "b"},
			{Window: "w2", Source: "doc", Item: "a"},
		}
		// Independent shadow model derived strictly from operations and inputs.
		var (
			modelOpen          bool
			modelPainted       bool
			modelCustom        bool
			modelHasFit        bool
			modelFitScale      float32
			modelScale         float32
			modelLastEff       float32
			modelOrigin        Origin
			modelGen           uint64
			modelPendingActual bool
			modelPending       []stageAction
			lastReq            Request
			curW, curH         float32
		)
		modelCurrentScale := func(fit float32) float32 {
			if modelCustom && finitePositive(modelScale) {
				return modelScale
			}
			if finitePositive(fit) {
				return fit
			}
			return 1
		}
		modelZoom := func(act stageAction) {
			if !modelOpen {
				return
			}
			if !modelHasFit {
				if act == actionSetActual {
					modelPendingActual = true
					modelPending = nil
				} else if len(modelPending) < maxPendingActions {
					modelPending = append(modelPending, act)
				} else {
					copy(modelPending, modelPending[1:])
					modelPending[len(modelPending)-1] = act
				}
				return
			}
			cur := modelCurrentScale(modelFitScale)
			next := float32(1)
			switch act {
			case actionStepIn:
				next = clampZoom(cur*zoomStepFactor, cur)
			case actionStepOut:
				next = clampZoom(cur/zoomStepFactor, cur)
			}
			if next != cur || act == actionSetActual {
				modelCustom = true
				modelScale = next
			}
		}

		now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
		exitDur := 210 * time.Millisecond

		for i, raw := range ops {
			if i >= 64 {
				break
			}
			switch raw % 12 {
			case 0: // Open
				orig := origins[int(raw>>4)%len(origins)]
				req := s.Open(orig)
				if req.Generation <= modelGen || req.Origin != orig {
					t.Fatalf("step %d: Open returned invalid req %+v (prevGen=%d wantOrigin=%+v)", i, req, modelGen, orig)
				}
				lastReq = req
				modelGen = req.Generation
				modelOrigin = orig
				modelOpen = true
				modelCustom = false
				modelHasFit = false
				modelFitScale = 0
				modelScale = 0
				modelLastEff = 0
				modelPendingActual = false
				modelPending = nil
				curW, curH = w1, h1
			case 1: // ResolveStage
				hasImg := ValidImageSize(curW, curH)
				layout := s.ResolveStage(StageInput{
					WindowW: 800, WindowH: 600,
					ImageW: curW, ImageH: curH, HasImage: hasImg,
				})
				modelHasFit = false
				modelFitScale = 0
				fit := fittedScale(curW, curH, 752, 512)
				if !hasImg {
					fit = 1
				} else {
					modelHasFit = true
					modelFitScale = fit
					actual := modelPendingActual
					queued := append([]stageAction(nil), modelPending...)
					modelPendingActual = false
					modelPending = nil
					if actual {
						modelZoom(actionSetActual)
					}
					for _, act := range queued {
						modelZoom(act)
					}
				}
				modelLastEff = modelCurrentScale(fit)
				if layout.HasImage != hasImg {
					t.Fatalf("step %d: ResolveStage HasImage=%v, model=%v", i, layout.HasImage, hasImg)
				}
			case 2: // ZoomIn
				s.ZoomIn()
				modelZoom(actionStepIn)
			case 3: // ZoomOut
				s.ZoomOut()
				modelZoom(actionStepOut)
			case 4: // ActualSize
				s.ActualSize()
				modelZoom(actionSetActual)
			case 5: // Valid progressive upgrade
				prevModelScale := modelScale
				if !modelCustom {
					prevModelScale = modelLastEff
					if !finitePositive(prevModelScale) {
						prevModelScale = 1
					}
				}
				ok := s.ApplyUpgrade(lastReq, modelOrigin, curW, curH, w2, h2)
				wantOK := modelOpen && lastReq.Generation == modelGen && lastReq.Origin == modelOrigin
				if ok != wantOK {
					t.Fatalf("step %d: ApplyUpgrade(live) = %v, shadow model wants %v", i, ok, wantOK)
				}
				if ok {
					validOld := ValidImageSize(curW, curH)
					validNew := ValidImageSize(w2, h2)
					if !validNew || (!modelCustom && (!validOld || curW != w2 || curH != h2)) {
						modelHasFit = false
						modelFitScale = 0
					} else if modelCustom && validOld && validNew && curW != w2 {
						expected := float32(float64(prevModelScale) * (float64(curW) / float64(w2)))
						if finitePositive(expected) {
							modelScale = expected
							if math.Abs(float64(s.EffectiveScale())-float64(expected)) > 1e-5*math.Max(1, float64(expected)) {
								t.Fatalf("step %d: upgrade scale = %v, shadow model wants %v", i, s.EffectiveScale(), expected)
							}
						}
					}
					curW, curH = w2, h2
				}
			case 6: // Stale generation upgrade MUST fail without mutating state
				beforeScale := s.EffectiveScale()
				stale := Request{Origin: modelOrigin, Generation: modelGen + 999}
				if s.ApplyUpgrade(stale, modelOrigin, curW, curH, w2, h2) {
					t.Fatalf("step %d: stale generation accepted", i)
				}
				if s.EffectiveScale() != beforeScale || s.IsOpen() != modelOpen {
					t.Fatalf("step %d: rejected upgrade mutated state", i)
				}
			case 7: // Fit
				s.Fit()
				if modelOpen {
					modelCustom = false
					modelScale = 0
					modelPendingActual = false
					modelPending = nil
				}
			case 8: // AdvancePaint with potentially non-monotonic deltaMs
				clampedMs := deltaMs
				if clampedMs > 10_000 {
					clampedMs = 10_000
				} else if clampedMs < -10_000 {
					clampedMs = -10_000
				}
				now = now.Add(time.Duration(clampedMs) * time.Millisecond)
				reduce := raw&16 != 0
				step := s.AdvancePaint(now, reduce, raw&32 != 0, exitDur)
				if modelOpen {
					if step.Action != PaintOpen || step.Generation != modelGen {
						t.Fatalf("step %d: open AdvancePaint = %+v, want PaintOpen gen %d", i, step, modelGen)
					}
					modelPainted = true
				} else {
					modelPainted = false
					if reduce && step.Action != PaintNone {
						t.Fatalf("step %d: reduced-motion closed viewer painted %v", i, step.Action)
					}
				}
			case 9: // SuspendPaint
				needInv := s.SuspendPaint()
				if needInv != modelPainted {
					t.Fatalf("step %d: SuspendPaint needInvalidate=%v, shadow model painted=%v", i, needInv, modelPainted)
				}
				modelPainted = false
				modelHasFit = false
				modelFitScale = 0
				if s.PaintedOpen() || s.DragActive() {
					t.Fatalf("step %d: SuspendPaint left paintedOpen or dragActive", i)
				}
			case 10: // Invalidate
				target := origins[int(raw>>4)%len(origins)]
				wantClosed := modelOpen && modelOrigin == target
				closed := s.Invalidate(target)
				if closed != wantClosed {
					t.Fatalf("step %d: Invalidate(%+v) = %v, shadow model wants %v (open=%v origin=%+v)", i, target, closed, wantClosed, modelOpen, modelOrigin)
				}
				if closed {
					if s.Request().Generation <= modelGen {
						t.Fatalf("step %d: Invalidate did not advance generation", i)
					}
					modelGen = s.Request().Generation
					modelOpen = false
					modelOrigin = Origin{}
					modelPendingActual = false
					modelPending = nil
				}
			case 11: // Dismiss
				s.Dismiss()
				if modelOpen {
					if s.Request().Generation <= modelGen {
						t.Fatalf("step %d: Dismiss did not advance generation", i)
					}
					modelGen = s.Request().Generation
				} else if s.Request().Generation != modelGen {
					t.Fatalf("step %d: repeated Dismiss advanced generation from %d to %d", i, modelGen, s.Request().Generation)
				}
				modelOpen = false
				modelOrigin = Origin{}
				modelPendingActual = false
				modelPending = nil
				if s.IsOpen() || s.Request().Origin != (Origin{}) || s.DragActive() || s.BackdropTap() || s.pendingLen != 0 || s.cachedPctValid || s.cachedPctText != "" {
					t.Fatalf("step %d: Dismiss did not cleanly clear state", i)
				}
			}

			// Global invariants checked against independent shadow model after every step.
			if s.IsOpen() != modelOpen {
				t.Fatalf("step %d: IsOpen=%v, shadow model=%v", i, s.IsOpen(), modelOpen)
			}
			if s.PaintedOpen() != modelPainted {
				t.Fatalf("step %d: PaintedOpen=%v, shadow model=%v", i, s.PaintedOpen(), modelPainted)
			}
			if !finitePositive(s.EffectiveScale()) {
				t.Fatalf("step %d: invalid scale %v", i, s.EffectiveScale())
			}
			px, py := s.Pan()
			if !isFinite(px) || !isFinite(py) {
				t.Fatalf("step %d: non-finite pan (%v, %v)", i, px, py)
			}
			if int(s.pendingLen) > maxPendingActions {
				t.Fatalf("step %d: pending queue exceeded bound: %d", i, s.pendingLen)
			}
		}
	})
}
