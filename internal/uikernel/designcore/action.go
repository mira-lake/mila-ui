package designcore

// SolidStates contains the resting, hovered and pressed fills and their shared ink.
type SolidStates[C any] struct{ Fill, Hover, Pressed, Ink C }

func (f Fitter[C]) ratio(fg, bg C) float64 {
	return ContrastRatio(f.Channels(fg), f.Channels(bg))
}

func (f Fitter[C]) valid(s SolidStates[C], passes func(C) bool) bool {
	rest, hover, pressed := Luminance(f.Channels(s.Fill)), Luminance(f.Channels(s.Hover)), Luminance(f.Channels(s.Pressed))
	return f.Channels(s.Hover).A != 0 && f.Channels(s.Pressed).A != 0 &&
		((rest < hover && hover < pressed) || (rest > hover && hover > pressed)) &&
		passes(s.Fill) && passes(s.Hover) && passes(s.Pressed)
}

func (f Fitter[C]) withDerived(s SolidStates[C], hover, pressed C, passes func(C) bool) SolidStates[C] {
	// Keep an authored stop when it still fits the repaired ramp.
	candidate := SolidStates[C]{s.Fill, hover, s.Pressed, s.Ink}
	if f.valid(candidate, passes) {
		return candidate
	}
	candidate = SolidStates[C]{s.Fill, s.Hover, pressed, s.Ink}
	if f.valid(candidate, passes) {
		return candidate
	}
	return SolidStates[C]{s.Fill, hover, pressed, s.Ink}
}

// deriveSolidStates shades toward black while there is room, or lifts a fill
// near the floor. Try the opposite direction when the preferred direction
// cannot fit two visible steps within the available contrast.
func (f Fitter[C]) deriveSolidStates(fill C, dark bool, passes func(C) bool) (hover, pressed C, ok bool) {
	lum := Luminance(f.Channels(fill))
	lighten := lum < .04
	hoverMix, pressedMix := float32(.12), float32(.22)
	if dark || lum > .65 {
		hoverMix, pressedMix = .10, .18
	}
	if !passes(fill) {
		return fill, fill, false
	}
	for _, direction := range [...]bool{lighten, !lighten} {
		endpoint := f.endpoint(direction)
		amount := pressedMix
		if !passes(fill.Mix(endpoint, amount)) {
			lo, hi := float32(0), amount
			for range 12 {
				mid := (lo + hi) * .5
				if passes(fill.Mix(endpoint, mid)) {
					lo = mid
				} else {
					hi = mid
				}
			}
			amount = lo
		}
		h, p := fill.Mix(endpoint, amount*hoverMix/pressedMix), fill.Mix(endpoint, amount)
		// Enforce a visible step after RGB quantization, even at a gamut pole.
		if stateColorDistance(f.Channels(fill), f.Channels(h)) >= 8 && stateColorDistance(f.Channels(h), f.Channels(p)) >= 8 &&
			passes(h) && passes(p) {
			return h, p, true
		}
		// When the preferred percentage mix falls below the visible step threshold
		// (e.g. near black or white), search a deeper mix toward the same pole
		// while keeping all derived states within passes.
		if amount == pressedMix && passes(fill.Mix(endpoint, 1)) {
			lo, hi := amount, float32(1)
			found := false
			var bestH, bestP C
			for range 12 {
				mid := (lo + hi) * .5
				ch, cp := fill.Mix(endpoint, mid*hoverMix/pressedMix), fill.Mix(endpoint, mid)
				if stateColorDistance(f.Channels(fill), f.Channels(ch)) >= 8 &&
					stateColorDistance(f.Channels(ch), f.Channels(cp)) >= 8 {
					if passes(ch) && passes(cp) {
						found, bestH, bestP = true, ch, cp
					}
					hi = mid
				} else {
					lo = mid
				}
			}
			if found {
				return bestH, bestP, true
			}
		}
	}
	return fill, fill, false
}

func stateColorDistance(a, b RGBA) int {
	dr, dg, db := int(a.R)-int(b.R), int(a.G)-int(b.G), int(a.B)-int(b.B)
	return max(dr, -dr, dg, -dg, db, -db)
}

// FitSolidStates preserves legible authored steps or repairs the three fills
// and their common ink against the surrounding surface.
func (f Fitter[C]) FitSolidStates(states SolidStates[C], dark bool, ref C, floor float64) SolidStates[C] {
	passes := func(fill C) bool {
		return f.ratio(states.Ink, fill) >= ContrastNormalText &&
			(floor == 0 || f.ratio(fill, ref) >= floor)
	}
	if f.valid(states, passes) {
		return states
	}
	// First keep the resting fill and the authored ink. Try a new ink at
	// the same fill before moving the resting hue.
	if h, p, ok := f.deriveSolidStates(states.Fill, dark, passes); ok {
		return f.withDerived(states, h, p, passes)
	}
	ink := f.FromRGBA(Pole(f.Channels(states.Fill)))
	if states.Ink != ink {
		states.Ink = ink
		if h, p, ok := f.deriveSolidStates(states.Fill, dark, passes); ok {
			return f.withDerived(states, h, p, passes)
		}
	}

	// When the surround and ink leave too little room, solve both constraints
	// on a chosen polarity side of ref so adjusting for text contrast never
	// pulls the fill back into the surround dead zone.
	preferredLighter := dark
	if floor == 0 {
		preferredLighter = ink == f.endpoint(false)
	}
	refLum := Luminance(f.Channels(ref))
	var (
		hasFallback bool
		fbFill      C
		fbInk       C
		fbEnd       C
	)
	for _, fillLighter := range [...]bool{preferredLighter, !preferredLighter} {
		candInk := f.endpoint(!fillLighter)
		candEnd := f.endpoint(fillLighter)
		candPasses := func(c C) bool {
			return f.ratio(candInk, c) >= ContrastNormalText &&
				(floor == 0 || f.ratio(c, ref) >= floor)
		}
		if !candPasses(candEnd) {
			continue
		}
		candPassesOnSide := func(c C) bool {
			if !candPasses(c) {
				return false
			}
			if floor == 0 {
				return true
			}
			if fillLighter {
				return Luminance(f.Channels(c)) >= refLum
			}
			return Luminance(f.Channels(c)) <= refLum
		}
		candFill := candEnd
		if candPassesOnSide(states.Fill) {
			candFill = states.Fill
		} else {
			lo, hi := float32(0), float32(1)
			for range 16 {
				mid := (lo + hi) * .5
				if c := states.Fill.Mix(candEnd, mid); candPassesOnSide(c) {
					candFill, hi = c, mid
				} else {
					lo = mid
				}
			}
		}
		if h, p, ok := f.deriveSolidStates(candFill, dark, candPasses); ok {
			return SolidStates[C]{candFill, h, p, candInk}
		}
		if !hasFallback {
			hasFallback = true
			fbFill, fbInk, fbEnd = candFill, candInk, candEnd
		}
	}
	if hasFallback {
		// Moving candFill toward candEnd on the chosen side of ref preserves
		// both text and surround contrast monotonically.
		return SolidStates[C]{fbFill, fbFill.Mix(fbEnd, .10), fbFill.Mix(fbEnd, .18), fbInk}
	}

	// Truly unreachable floor: choose the pole with higher surround contrast
	// and still guarantee text contrast.
	fillLighter := preferredLighter
	if floor > 0 && f.ratio(f.endpoint(!fillLighter), ref) > f.ratio(f.endpoint(fillLighter), ref) {
		fillLighter = !fillLighter
	}
	states.Ink = f.endpoint(!fillLighter)
	states.Fill = f.AdjustContrast(states.Fill, states.Ink, ContrastNormalText, fillLighter)
	end := f.endpoint(fillLighter)
	states.Hover, states.Pressed = states.Fill.Mix(end, .10), states.Fill.Mix(end, .18)
	return states
}

// ActionBorder fits the fill's outline to clear minRatio against both baseBg
// and overlayBg.
func (f Fitter[C]) ActionBorder(bg, baseBg, overlayBg C, minRatio float64, fallback C) C {
	minContrast := func(c C) float64 {
		return min(f.ratio(c, baseBg), f.ratio(c, overlayBg))
	}
	passes := func(c C) bool {
		return minContrast(c) >= minRatio
	}
	if passes(bg) {
		return bg
	}
	preferred := f.WithAlpha(bg, 255)
	if passes(preferred) {
		return preferred
	}
	surround := baseBg
	if f.ratio(preferred, overlayBg) < f.ratio(preferred, surround) {
		surround = overlayBg
	}
	poleRGBA := Pole(f.Channels(surround))
	otherPoleRGBA := gray(0)
	if poleRGBA == gray(0) {
		otherPoleRGBA = gray(255)
	}
	pole := f.FromRGBA(poleRGBA)
	otherPole := f.FromRGBA(otherPoleRGBA)
	lumSurround := Luminance(f.Channels(surround))
	sameSide := func(a, b C) bool {
		return (Luminance(f.Channels(a)) > lumSurround) == (Luminance(f.Channels(b)) > lumSurround)
	}
	fallbackOpaque := f.Channels(fallback).A == 255

	var (
		end      C
		hasValid bool
	)
	switch {
	case passes(pole):
		end, hasValid = pole, true
		if fallbackOpaque && passes(fallback) && sameSide(pole, fallback) {
			end = fallback
		}
	case passes(otherPole):
		end, hasValid = otherPole, true
		if fallbackOpaque && passes(fallback) && sameSide(otherPole, fallback) {
			end = fallback
		}
	case fallbackOpaque && passes(fallback):
		end, hasValid = fallback, true
	default:
		var buf [2]Backdrop
		backs := AppendBackdrop(AppendBackdrop(buf[:0], RGBA{}, f.Channels(baseBg)), RGBA{}, f.Channels(overlayBg))
		mid := f.FromRGBA(bestGrayInk(f.Channels(preferred), backs, minRatio))
		if passes(mid) {
			end, hasValid = mid, true
		} else {
			best := pole
			bestRatio := minContrast(best)
			for _, cand := range [...]C{otherPole, mid} {
				if r := minContrast(cand); r > bestRatio {
					best, bestRatio = cand, r
				}
			}
			if fallbackOpaque {
				if r := minContrast(fallback); r > bestRatio {
					best = fallback
				}
			}
			return best
		}
	}
	if !hasValid {
		return end
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * .5
		if candidate := preferred.Mix(end, mid); passes(candidate) {
			best, hi = candidate, mid
		} else {
			lo = mid
		}
	}
	return best
}
