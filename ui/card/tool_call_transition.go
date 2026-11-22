package card

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolCallCheckHandoffDuration  = 680 * time.Millisecond
	toolCallDirectHandoffDuration = 220 * time.Millisecond
	toolCallTextRollDuration      = 220 * time.Millisecond
	toolCallTextRollShift         = float32(7)
)

type toolCallStatusHandoff struct {
	initialized bool
	wasBusy     bool
	active      bool
	withCheck   bool
	fromVariant spinner.Variant
	fromInk     ui.Color
	frozenAt    time.Time
	busyVariant spinner.Variant
	busyInk     ui.Color
}

type toolCallTextRoll struct {
	initialized bool
	lastText    string
	lastColor   ui.Color
	lastVisible bool
	oldText     string
	oldColor    ui.Color
	fadeInOnly  bool
	rolling     bool
}

type toolCallTextRollFrame struct {
	rolling   bool
	progress  float32
	oldText   string
	oldColor  ui.Color
	shift     float32
	fadeInNew bool
}

func clamp01(v float32) float32 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func easeOutCubic(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

func (st *toolCallStatusHandoff) step(c *ui.Context, owner ui.Element, busy, success, hasResultMark, instant bool, variant spinner.Variant, busyInk ui.Color) (active bool, progress float32) {
	if !st.initialized {
		st.initialized = true
		st.wasBusy = busy
		st.busyVariant = variant
		st.busyInk = busyInk
		owner.Jump("status-handoff", 1)
		return false, 1
	}
	if busy {
		st.wasBusy = true
		st.busyVariant = variant
		st.busyInk = busyInk
		st.active = false
		owner.Jump("status-handoff", 1)
		return false, 1
	}
	if instant {
		st.wasBusy = false
		st.active = false
		owner.Jump("status-handoff", 1)
		return false, 1
	}
	if st.wasBusy {
		st.wasBusy = false
		st.active = true
		st.withCheck = success && !hasResultMark
		st.fromVariant = st.busyVariant
		st.fromInk = st.busyInk
		st.frozenAt = c.Now()
		owner.Jump("status-handoff", 0)
	}
	if !st.active {
		return false, 1
	}
	dur := toolCallDirectHandoffDuration
	if st.withCheck {
		dur = toolCallCheckHandoffDuration
	}
	progress = owner.AnimateTo("status-handoff", 1, ui.Animation{Duration: dur, Ease: ui.Linear})
	if progress >= 1 && owner.Settled("status-handoff") {
		st.active = false
		return false, 1
	}
	return true, progress
}

func (st *toolCallTextRoll) step(owner ui.Element, key string, text string, color ui.Color, visible, suppress, allowEnterFromHidden, instant bool) toolCallTextRollFrame {
	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastColor = color
		st.lastVisible = visible
		owner.Jump(key, 1)
		return toolCallTextRollFrame{}
	}
	if instant || !visible {
		st.lastText = text
		st.lastColor = color
		st.lastVisible = visible
		st.rolling = false
		st.fadeInOnly = false
		owner.Jump(key, 1)
		return toolCallTextRollFrame{}
	}
	changed := false
	if !suppress {
		if st.lastVisible && text != st.lastText && st.lastText != "" && text != "" {
			st.oldText = st.lastText
			st.oldColor = st.lastColor
			st.fadeInOnly = false
			changed = true
		} else if !st.lastVisible && allowEnterFromHidden && text != "" {
			st.oldText = ""
			st.oldColor = color
			st.fadeInOnly = true
			changed = true
		}
	}
	st.lastText = text
	st.lastColor = color
	st.lastVisible = visible
	if changed {
		st.rolling = true
		owner.Jump(key, 0)
	}
	if !st.rolling {
		return toolCallTextRollFrame{}
	}
	progress := owner.AnimateTo(key, 1, ui.Animation{Duration: toolCallTextRollDuration, Ease: ui.Linear})
	if progress >= 1 && owner.Settled(key) {
		st.rolling = false
		st.fadeInOnly = false
		return toolCallTextRollFrame{}
	}
	return toolCallTextRollFrame{
		rolling:   true,
		progress:  progress,
		oldText:   st.oldText,
		oldColor:  st.oldColor,
		shift:     toolCallTextRollShift,
		fadeInNew: st.fadeInOnly,
	}
}

func renderToolCallRollText(c *ui.Context, frame toolCallTextRollFrame, current string, color ui.Color, grow bool, tooltip string, build func(text string, ink ui.Color, ghost bool) ui.Element) ui.Element {
	if !frame.rolling {
		el := build(current, color, false)
		if tooltip != "" {
			el.Tooltip(tooltip)
		}
		return el
	}
	enterT := easeOutCubic(frame.progress)
	enterAlpha := easeOutCubic(clamp01(frame.progress / .82))
	shift := frame.shift
	if frame.fadeInNew {
		shift = 5
	}
	enterY := shift * (1 - enterT)

	exitT := easeOutCubic(clamp01(frame.progress / .68))
	exitY := -shift * exitT
	exitAlpha := 1 - exitT

	wrap := ui.Box(c).Clip().MinWidth(0)
	if grow {
		wrap.Basis(0).Grow(1)
	} else {
		wrap.Shrink(1)
	}
	if tooltip != "" {
		wrap.Tooltip(tooltip)
	}
	return wrap.Children(func() {
		incoming := build(current, color, false)
		incoming.Translate(0, enterY).Opacity(enterAlpha)
		if frame.oldText != "" && exitAlpha > .01 {
			outgoing := build(frame.oldText, frame.oldColor, true)
			outgoing.Absolute().Top(0).Start(0).End(0).PassThrough().AccessHidden(true).
				Translate(0, exitY).Opacity(exitAlpha)
		}
	})
}

func renderToolCallStatusHandoff(c *ui.Context, st *toolCallStatusHandoff, progress float32, tok theme.Tokens, renderSettled func()) {
	if st.withCheck {
		const (
			enterEnd  = float32(180.0 / 680.0)
			settleBeg = float32(460.0 / 680.0)
		)
		if progress < enterEnd {
			u := easeOutCubic(progress / enterEnd)
			outAlpha := 1 - u
			outScale := 1 - .18*u
			if outAlpha > .01 {
				ui.Box(c.Key("handoff-busy")).Absolute().Top(0).Start(0).Size(16, 16).Center().
					Opacity(outAlpha).Scale(outScale, outScale).AccessHidden(true).
					Draw(func(p *ui.Painter, r ui.Rect) {
						paintFrozenBusyIndicator(p, r, st.fromVariant, st.fromInk, tok.Border.Hairline, st.frozenAt)
					})
			}
			inScale := .72 + .28*u
			ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
				Opacity(u).Scale(inScale, inScale).AccessHidden(true).Children(func() {
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
			})
			return
		}
		if progress < settleBeg {
			ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
				AccessHidden(true).Children(func() {
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
			})
			return
		}
		u := easeOutCubic((progress - settleBeg) / (1 - settleBeg))
		checkAlpha := 1 - u
		checkScale := 1 - .16*u
		if checkAlpha > .01 {
			ui.Box(c.Key("handoff-check")).Absolute().Top(0).Start(0).Size(16, 16).Center().
				Opacity(checkAlpha).Scale(checkScale, checkScale).AccessHidden(true).Children(func() {
				ui.Icon(c, icons.Check()).Size(13, 13).TextColor(tok.Status.Success.Mark).AccessHidden(true)
			})
		}
		dotScale := .78 + .22*u
		ui.Box(c.Key("handoff-settled")).Absolute().Top(0).Start(0).Size(16, 16).Center().
			Opacity(u).Scale(dotScale, dotScale).AccessHidden(true).Children(renderSettled)
		return
	}

	outT := easeOutCubic(clamp01(progress / .68))
	outAlpha := 1 - outT
	outScale := 1 - .16*outT
	if outAlpha > .01 {
		ui.Box(c.Key("handoff-busy")).Absolute().Top(0).Start(0).Size(16, 16).Center().
			Opacity(outAlpha).Scale(outScale, outScale).AccessHidden(true).
			Draw(func(p *ui.Painter, r ui.Rect) {
				paintFrozenBusyIndicator(p, r, st.fromVariant, st.fromInk, tok.Border.Hairline, st.frozenAt)
			})
	}
	inT := easeOutCubic(progress)
	inScale := .78 + .22*inT
	ui.Box(c.Key("handoff-settled")).Absolute().Top(0).Start(0).Size(16, 16).Center().
		Opacity(inT).Scale(inScale, inScale).AccessHidden(true).Children(renderSettled)
}

// paintFrozenBusyIndicator renders a snapshot of the outgoing running indicator
// at the exact timestamp execution ended, without scheduling any paint frames.
func paintFrozenBusyIndicator(p *ui.Painter, r ui.Rect, variant spinner.Variant, ink, track ui.Color, at time.Time) {
	diameter := min(r.W, r.H)
	if diameter <= 0 {
		return
	}
	if variant == spinner.DotMatrix {
		const period = 1100 * time.Millisecond
		phase := float64(at.UnixNano()%int64(period)) / float64(period)
		grid := diameter * .75
		dot := grid * .235
		gap := (grid - 3*dot) / 2
		pitch := dot + gap
		startX := r.X + (r.W-grid)/2
		startY := r.Y + (r.H-grid)/2
		radius := dot / 2
		for row := range 3 {
			for col := range 3 {
				local := phase - float64(row+col)/5.0
				local -= math.Floor(local)
				wave := 0.5 * (1 + math.Cos(2*math.Pi*local))
				pulse := float32(wave * wave * (3 - 2*wave))
				alpha := float32(.22) + .78*pulse
				p.Fill(ui.Rect{X: startX + float32(col)*pitch, Y: startY + float32(row)*pitch, W: dot, H: dot}, ink.Alpha(alpha), radius)
			}
		}
		return
	}
	const period = 1200 * time.Millisecond
	head := -math.Pi/2 + float64(at.UnixNano()%int64(period))/float64(period)*2*math.Pi
	stroke := max(1.1, diameter*.075)
	radius := float64((diameter - stroke*3.4) / 2)
	cx, cy := float64(r.X+r.W/2), float64(r.Y+r.H/2)
	if track.A != 0 {
		inset := stroke * 1.2
		circle := ui.Rect{X: float32(cx) - diameter/2 + inset, Y: float32(cy) - diameter/2 + inset, W: diameter - 2*inset, H: diameter - 2*inset}
		p.Stroke(circle, track, circle.W/2, stroke)
	}
	const pieces = 24
	const sweep = 1.35 * math.Pi
	for i := range pieces {
		t := float64(i+1) / pieces
		a := head - sweep*(1-float64(i)/pieces)
		b := head - sweep*(1-t)
		points := [2][2]float32{
			{float32(cx + radius*math.Cos(a)), float32(cy + radius*math.Sin(a))},
			{float32(cx + radius*math.Cos(b)), float32(cy + radius*math.Sin(b))},
		}
		p.StrokePolyline(points[:], stroke, ink.Alpha(float32(t*t)))
	}
}
