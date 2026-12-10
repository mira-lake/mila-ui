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

	// When the surround and ink leave too little room, use the ink opposite
	// the fill direction and move the resting hue only to the applicable floor.
	fillLighter := dark
	if floor == 0 {
		fillLighter = ink == f.endpoint(false)
	} else if f.ratio(f.endpoint(fillLighter), ref) < floor {
		fillLighter = !fillLighter
	}
	states.Ink = f.endpoint(!fillLighter)
	if floor > 0 {
		states.Fill = f.AdjustContrast(states.Fill, ref, floor, fillLighter)
	}
	states.Fill = f.AdjustContrast(states.Fill, states.Ink, ContrastNormalText, fillLighter)
	if h, p, ok := f.deriveSolidStates(states.Fill, dark, passes); ok {
		states.Hover, states.Pressed = h, p
		return states
	}

	// Preserve the part of the ramp that fits very narrow host ranges.
	end := f.endpoint(fillLighter)
	states.Hover, states.Pressed = states.Fill.Mix(end, .10), states.Fill.Mix(end, .18)
	return states
}

// ActionBorder fits the fill's outline to its least contrasting surround.
func (f Fitter[C]) ActionBorder(bg, baseBg, overlayBg C, minRatio float64, fallback C) C {
	surround := baseBg
	if f.ratio(bg, overlayBg) < f.ratio(bg, surround) {
		surround = overlayBg
	}
	passes := func(c C) bool { return f.ratio(c, surround) >= minRatio }
	if passes(bg) {
		return bg
	}
	pole := f.FromRGBA(Pole(f.Channels(surround)))
	if !passes(pole) {
		return pole
	}
	preferred := f.WithAlpha(bg, 255)
	if passes(preferred) {
		return preferred
	}
	end := pole
	luminance := Luminance(f.Channels(surround))
	if f.Channels(fallback).A == 255 && passes(fallback) &&
		(Luminance(f.Channels(pole)) > luminance) == (Luminance(f.Channels(fallback)) > luminance) {
		end = fallback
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
