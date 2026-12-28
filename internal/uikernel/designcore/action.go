package designcore

// SolidStates contains the resting, hovered and pressed fills and their shared ink.
type SolidStates[C any] struct{ Fill, Hover, Pressed, Ink C }

func (f Fitter[C]) valid(s SolidStates[C], passes func(C) bool) bool {
	a, b, c := f.Channels(s.Fill), f.Channels(s.Hover), f.Channels(s.Pressed)
	if a.A != 255 || b.A != 255 || c.A != 255 {
		return false
	}
	rest, hover, pressed := Luminance(a), Luminance(b), Luminance(c)
	return ((rest < hover && hover < pressed) || (rest > hover && hover > pressed)) &&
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
	// Use the same quantized steps for both normal and deep mixes.
	steps := func(end C, amount float32) (C, C, bool) {
		h, p := fill.Mix(end, amount*hoverMix/pressedMix), fill.Mix(end, amount)
		hover := f.Channels(h)
		return h, p, stateColorDistance(f.Channels(fill), hover) >= 8 &&
			stateColorDistance(hover, f.Channels(p)) >= 8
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
		if h, p, visible := steps(endpoint, amount); visible && passes(h) && passes(p) {
			return h, p, true
		}
	}
	// Only deepen a mix when neither standard direction produced visible steps.
	for _, direction := range [...]bool{lighten, !lighten} {
		endpoint := f.endpoint(direction)
		if passes(endpoint) && passes(fill.Mix(endpoint, pressedMix)) {
			lo, hi := pressedMix, float32(1)
			found := false
			var bestH, bestP C
			for range 12 {
				mid := (lo + hi) * .5
				if ch, cp, visible := steps(endpoint, mid); visible {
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
	base := f.Channels(ref)
	passes := func(fill C) bool {
		c := f.Channels(fill)
		return c.A == 255 && ContrastRatio(f.Channels(states.Ink), c) >= ContrastNormalText &&
			(floor == 0 || ContrastRatio(c, base) >= floor)
	}
	if f.valid(states, passes) {
		return states
	}
	// Solid fills use the seed hue. Missing hover and press colors are
	// derived below, so keep their zero alpha until the ramp is repaired.
	if f.Channels(states.Fill).A != 255 {
		states.Fill = f.WithAlpha(states.Fill, 255)
	}
	// First try the authored ink, then its most legible replacement.
	ink := f.FromRGBA(Pole(f.Channels(states.Fill)))
	for range 2 {
		if h, p, ok := f.deriveSolidStates(states.Fill, dark, passes); ok {
			return f.withDerived(states, h, p, passes)
		}
		if states.Ink == ink {
			break
		}
		states.Ink = ink
	}

	// When the surround and ink leave too little room, solve both constraints
	// on a chosen polarity side of ref so adjusting for text contrast never
	// pulls the fill back into the surround dead zone.
	preferredLighter := dark
	if floor == 0 {
		preferredLighter = ink == f.endpoint(false)
	}
	refLum := Luminance(base)
	var fallback SolidStates[C]
	found := false
	for _, lighter := range [...]bool{preferredLighter, !preferredLighter} {
		states.Ink = f.endpoint(!lighter)
		end := f.endpoint(lighter)
		if !passes(end) {
			continue
		}
		onSide := func(c C) bool {
			if valid := passes(c); !valid || floor == 0 {
				return valid
			}
			lum := Luminance(f.Channels(c))
			if lighter {
				return lum >= refLum
			}
			return lum <= refLum
		}
		fill := states.Fill
		if !onSide(fill) {
			fill = firstPassingMix(fill, end, 16, onSide)
		}
		if h, p, ok := f.deriveSolidStates(fill, dark, passes); ok {
			return SolidStates[C]{fill, h, p, states.Ink}
		}
		if !found {
			fallback = solidRamp(fill, end, states.Ink)
			found = true
		}
	}
	if found {
		return fallback
	}

	// Truly unreachable floor: choose the pole with higher surround contrast
	// and still guarantee text contrast.
	fillLighter := preferredLighter
	if floor > 0 && ContrastRatio(f.Channels(f.endpoint(!fillLighter)), base) > ContrastRatio(f.Channels(f.endpoint(fillLighter)), base) {
		fillLighter = !fillLighter
	}
	states.Ink = f.endpoint(!fillLighter)
	states.Fill = f.AdjustContrast(states.Fill, states.Ink, ContrastNormalText, fillLighter)
	return solidRamp(states.Fill, f.endpoint(fillLighter), states.Ink)
}

func solidRamp[C Mixable[C]](fill, end, ink C) SolidStates[C] {
	return SolidStates[C]{fill, fill.Mix(end, .10), fill.Mix(end, .18), ink}
}

// ActionBorder fits the fill's outline to clear minRatio against both baseBg
// and overlayBg.
func (f Fitter[C]) ActionBorder(bg, baseBg, overlayBg C, minRatio float64, fallback C) C {
	base, overlay := f.Channels(baseBg), f.Channels(overlayBg)
	// Both are final backing colors. Keep the mixed-polarity search on
	// the same opaque RGB samples that ContrastRatio measures.
	base.A, overlay.A = 255, 255
	ratio := func(c C) float64 {
		fg := f.Channels(c)
		return min(ContrastRatio(fg, base), ContrastRatio(fg, overlay))
	}
	passes := func(c C) bool { return ratio(c) >= minRatio }
	if passes(bg) {
		return bg
	}
	preferred := f.WithAlpha(bg, 255)
	if passes(preferred) {
		return preferred
	}
	fg := f.Channels(preferred)
	surround := base
	if ContrastRatio(fg, overlay) < ContrastRatio(fg, base) {
		surround = overlay
	}

	// Prefer the pole of the closer surround. When neither pole works,
	// keep the best candidate in case the requested floor is unreachable.
	light := Pole(surround) == gray(255)
	best := f.endpoint(light)
	score := ratio(best)
	if score < minRatio {
		other := f.endpoint(!light)
		if r := ratio(other); r > score {
			best, score = other, r
		}
	}
	alt := f.Channels(fallback)
	if alt.A == 255 && passes(fallback) {
		lum := Luminance(surround)
		if score < minRatio || (Luminance(f.Channels(best)) > lum) == (Luminance(alt) > lum) {
			best = fallback
		}
	} else if score < minRatio {
		var buf [2]Backdrop
		backs := AppendBackdrop(AppendBackdrop(buf[:0], RGBA{}, base), RGBA{}, overlay)
		mid := f.FromRGBA(bestGrayInk(fg, backs, minRatio))
		if r := ratio(mid); r > score {
			best, score = mid, r
		}
		if score < minRatio {
			if alt.A == 255 && ratio(fallback) > score {
				return fallback
			}
			return best
		}
	}
	return firstPassingMix(preferred, best, 12, passes)
}
