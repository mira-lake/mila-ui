package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

// NumericTempo selects the shared rolling spring cadence for dynamic numeric readouts.
type NumericTempo uint8

const (
	// NumericDefault uses a balanced spring (260ms, subtle 0.06 bounce) suited
	// to inline counters, checklist totals and status readouts.
	NumericDefault NumericTempo = iota
	// NumericCompact uses a brisker spring (240ms, 0.14 bounce) suited to
	// count badges, compact pills and step-by-step indicators.
	NumericCompact
	// NumericMetric uses a deliberate zero-bounce spring (320ms) suited to
	// larger KPI totals, capacity meters and chart readouts.
	NumericMetric
)

var instantNumericAnim = ui.Animation{
	Duration: time.Nanosecond,
	Ease:     func(float32) float32 { return 1 },
}

// NumericOptions configures tabular numeric rolling for NumericText and
// ApplyNumeric. Its zero value is safe: tabular numerals stay enabled,
// changes roll using NumericDefault, and reduced-motion, disabled, or hidden
// window states settle immediately without stale replay.
type NumericOptions struct {
	// Tempo selects the shared rolling cadence (defaults to NumericDefault).
	Tempo NumericTempo
	// Animation overrides Tempo when non-nil. A negative Duration disables
	// rolling and updates immediately.
	Animation *ui.Animation
	// InheritFontFeatures keeps the surrounding text's OpenType features
	// instead of assigning "tnum" for this readout.
	InheritFontFeatures bool
	// RollUpOnly keeps the upward roll direction on both increases and decreases.
	RollUpOnly bool
	// AnimateFormatChanges rolls when only the displayed text changes while the
	// numeric value remains equal.
	AnimateFormatChanges bool
}

func numericAnimation(o NumericOptions) ui.Animation {
	if o.Animation != nil {
		return *o.Animation
	}
	switch o.Tempo {
	case NumericCompact:
		return SpringNumericCompact
	case NumericMetric:
		return SpringNumericMetric
	default:
		return SpringNumericDefault
	}
}

func finiteFloat64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// Only pin characters whose preceding advances agree. Changing length,
// non-tabular glyphs and substitutions outside ASCII digits roll as a unit.
func numericMask(a, b string, inherit bool) string {
	if inherit || len(a) != len(b) {
		return ""
	}
	mask := make([]byte, len(a))
	for i := 0; i < len(a); i++ {
		if a[i] == b[i] {
			continue
		}
		if a[i] < '0' || a[i] > '9' || b[i] < '0' || b[i] > '9' {
			return ""
		}
		mask[i] = 1
	}
	return string(mask)
}

func numericMaskedSpans(text, mask string, changed bool) []ui.Span {
	if text == "" {
		return nil
	}
	var out []ui.Span
	for start := 0; start < len(text); {
		end := len(text)
		show := changed
		if mask != "" {
			show = (mask[start] != 0) == changed
			end = start + 1
			for end < len(text) && mask[start] == mask[end] {
				end++
			}
		}
		var attr s.Attr
		if !show {
			attr = s.Opacity(0)
		}
		out = append(out, ui.Span{Text: text[start:end], Style: attr})
		start = end
	}
	return out
}

type numericRollFrame struct {
	rolling bool
	down    bool
	oldText string
	mask    string
	newText string
}

// NumericText creates a native text readout displaying text with tabular
// numerals ("tnum") and direction-aware per-digit rolling driven by value.
// Increasing values roll upward and decreasing values roll downward (unless
// RollUpOnly is set) in pure paint frames without rebuilding views or laying
// out. Non-finite values (NaN or Inf) render without rolling and clear the
// numeric baseline. Formatting-only text changes that keep the same finite
// value synchronize immediately unless AnimateFormatChanges is set. Typography,
// color, custom Draw, and accessibility modifiers chain on the returned element.
func NumericText[S ui.StringValue, V ui.FloatValue](text S, value V, o NumericOptions) ui.Element {
	c := ui.Current()
	anim := numericAnimation(o)
	readVal, _ := readers.MemoFloat64(value)
	return mountNumericText(c, o, anim, readers.StringGetter(text), readVal)
}

func mountNumericText(c *ui.Context, o NumericOptions, anim ui.Animation, readText func() string, readVal func() float64) ui.Element {
	instantAnim := anim.Duration < 0
	reduced := Reduced()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	rollSig := ui.NewSignal(numericRollFrame{}).OwnedWrite()
	animSpec := anim
	if instantAnim {
		animSpec = SpringNumericDefault
	}
	progress := ui.NewAnimated(1, animSpec)

	alive := true
	var rollLoop *ui.FrameLoop
	stopRollLoop := func() {
		if rollLoop != nil {
			rollLoop.Stop()
		}
	}
	ui.OnCleanup(func() {
		alive = false
		if rollLoop != nil {
			rollLoop.Stop()
			rollLoop = nil
		}
		progress.Stop()
	})

	lastDisabled := false
	hostAttrs := []s.Attr{
		s.Columns(s.Repeat(1, s.Fr(1))),
		s.Overflow(s.Clip),
	}
	if !o.InheritFontFeatures {
		hostAttrs = append(hostAttrs, s.FontFeatures("tnum"))
	}
	host := ui.Box().Style(hostAttrs...)
	inView := host.InView(ui.InViewOptions{})
	disProbe := paintutil.DisabledProbe(host)
	isDisabledNow := func() bool {
		if !paintutil.DisabledNow(host, disProbe) {
			return false
		}
		_, _, ok := host.WindowToLocal(0, 0)
		return ok || lastDisabled
	}
	mountDisabledProbe(host, func(d bool) {
		if alive {
			lastDisabled = d
		}
	})

	host.Children(func() {
		// Stable primary text node owns layout, accessibility, and selection.
		// While rolling, changed incoming runes hide in place so the rolling
		// incoming overlay carries them without double-painting.
		ui.Spans(func() []ui.Span {
			rf := rollSig.Get()
			if !rf.rolling {
				if rf.newText == "" {
					return nil
				}
				return []ui.Span{{Text: rf.newText}}
			}
			return numericMaskedSpans(rf.newText, rf.mask, false)
		}).Style(s.ColumnStart(1), s.RowStart(1))

		// Incoming and outgoing rolling changed-rune overlays stay out-of-flow
		// and animate purely via LivePose and LiveOpacity so neither animation
		// frames nor settlement trigger layout or element churn.
		ui.Spans(func() []ui.Span {
			rf := rollSig.Get()
			if !rf.rolling {
				if rf.newText == "" {
					return nil
				}
				return []ui.Span{{Text: rf.newText, Style: s.Opacity(0)}}
			}
			return numericMaskedSpans(rf.newText, rf.mask, true)
		}).Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0), s.Right(0),
			ui.LivePose(func() s.Transform {
				rf := rollSig.Get()
				if !rf.rolling {
					return s.Transform{}
				}
				dir := float32(-1)
				if rf.down {
					dir = 1
				}
				v := progress.Get()
				return s.Transform{YPercent: -dir * (1 - v) * 100}
			}),
			ui.LiveOpacity(func() float32 {
				if !rollSig.Get().rolling {
					return 0
				}
				return uimath.Clamp01(progress.Get())
			}),
		).PassThrough(true).IgnoreInput(true).Unselectable().AccessHidden(true)

		ui.Spans(func() []ui.Span {
			rf := rollSig.Get()
			// Preserve the outgoing shape through settlement. Changing its
			// text here would schedule layout on the final paint-only frame.
			if !rf.rolling && rf.oldText != "" {
				return []ui.Span{{Text: rf.oldText, Style: s.Opacity(0)}}
			}
			return numericMaskedSpans(rf.oldText, rf.mask, true)
		}).Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0), s.Right(0),
			ui.LivePose(func() s.Transform {
				rf := rollSig.Get()
				if !rf.rolling {
					return s.Transform{}
				}
				dir := float32(-1)
				if rf.down {
					dir = 1
				}
				v := progress.Get()
				return s.Transform{YPercent: dir * v * 100}
			}),
			ui.LiveOpacity(func() float32 {
				if !rollSig.Get().rolling {
					return 0
				}
				return uimath.Clamp01(1 - progress.Get())
			}),
		).PassThrough(true).IgnoreInput(true).Unselectable().AccessHidden(true)
	})

	var lastText string
	var lastVal float64
	var valid bool

	settleImmediate := func(txt string) {
		stopRollLoop()
		paintutil.Snap(progress, 1)
		cur := rollSig.Peek()
		if cur.rolling || cur.newText != txt {
			rollSig.Set(numericRollFrame{oldText: cur.oldText, newText: txt})
		}
	}

	rollLoop = ui.OnFrame(func(ui.Frame) bool {
		if !alive || !rollSig.Peek().rolling {
			return false
		}
		ui.Flush()
		if isDisabledNow() {
			settleImmediate(lastText)
			return false
		}
		return true
	})
	rollLoop.Stop()

	startRollLoop := func() {
		if alive && rollLoop != nil {
			rollLoop.Start()
		}
	}

	type numericWatchSnap struct {
		text       string
		valBits    uint64
		fin        bool
		suppressed bool
	}
	readers.WatchAny(func() any {
		curText := readText()
		curVal := readVal()
		fin := finiteFloat64(curVal)
		var valBits uint64
		if fin && curVal != 0 {
			valBits = math.Float64bits(curVal)
		}
		return numericWatchSnap{
			text:       curText,
			valBits:    valBits,
			fin:        fin,
			suppressed: instantAnim || reduced.Get() || winHidden.Get() || !winActive.Get() || !inView.Get(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(numericWatchSnap)
		if prevRaw == nil {
			// The first readable pair establishes the baseline without rolling.
			lastVal, valid = math.Float64frombits(next.valBits), next.fin
			if lastText != next.text {
				lastText = next.text
				settleImmediate(lastText)
			}
			return
		}
		fin := next.fin
		suppressed := next.suppressed || isDisabledNow()
		curText := next.text
		curVal := math.Float64frombits(next.valBits)
		if !fin {
			valid = false
			lastText = curText
			settleImmediate(curText)
			return
		}

		valueChanged := valid && curVal != lastVal
		textChanged := curText != lastText
		formatOnly := valid && !valueChanged && textChanged
		firstFiniteAfterInvalid := !valid
		prevText := lastText
		down := !o.RollUpOnly && valueChanged && curVal < lastVal

		lastVal = curVal
		valid = true
		lastText = curText

		if suppressed || firstFiniteAfterInvalid || (formatOnly && !o.AnimateFormatChanges) {
			settleImmediate(curText)
			return
		}

		if !textChanged {
			return
		}

		rollSig.Set(numericRollFrame{
			rolling: true,
			down:    down,
			oldText: prevText,
			mask:    numericMask(prevText, curText, o.InheritFontFeatures),
			newText: curText,
		})
		progress.Jump(0)
		progress.Animate(1, anim)
		if ui.Untrack(progress.Settled) {
			stopRollLoop()
			rollSig.Set(numericRollFrame{rolling: false, newText: curText})
		} else {
			startRollLoop()
		}
	})

	ui.Watch(progress.Settled, func(settled, _ bool) {
		if !alive || !settled {
			return
		}
		stopRollLoop()
		cur := rollSig.Peek()
		if !cur.rolling {
			return
		}
		rollSig.Set(numericRollFrame{oldText: cur.oldText, newText: cur.newText})
	})

	return host
}

// ApplyNumeric attaches tabular numerals ("tnum") and MyGo's native numeric
// ContentTransition to an existing ui.Text element, returning el for chaining.
// It reactively follows value, local/window/system ReduceMotion, and window
// visibility on the same mounted native text node, immediately snapping active
// transitions when suppressed or when value becomes non-finite. For full
// numeric-value-driven direction across unit changes (such as 999K to 1M) and
// RollUpOnly support, prefer NumericText. With AnimateFormatChanges off,
// formatting between rolls is immediate. Text updates within the animation
// interval of a value change are treated as part of that roll. MyGo can keep
// ticking a suppressed track until its deadline after the ink has settled.
//
// ApplyNumeric replaces any Draw handler on el. Chaining Draw after this call
// replaces the hook that handles inherited disabled state, recovery and format
// changes. Use NumericText if you need to install your own Draw handler.
func ApplyNumeric[V ui.FloatValue](el ui.Element, value V, o NumericOptions) ui.Element {
	return applyNumeric(el, value, o)
}

func applyNumeric(el ui.Element, value any, o NumericOptions) ui.Element {
	if !el.Valid() {
		return el
	}
	if !o.InheritFontFeatures {
		el.Style(s.FontFeatures("tnum"))
	}
	anim := numericAnimation(o)
	if anim.Duration < 0 {
		return el
	}

	c := ui.Current()
	readVal, _ := readers.MemoFloat64(value)
	reduced := Reduced()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := el.InView(ui.InViewOptions{})

	// Keep native rolling armed between updates. Text bindings can run
	// before the value watcher, especially when both use the same signal.
	native := ui.ContentTransition{Numeric: true, Animation: anim}
	armed := false
	configure := func(roll bool) {
		if armed == roll {
			return
		}
		armed = roll
		if roll {
			el.ContentTransition(native)
		} else {
			el.ContentTransition(ui.ContentTransition{Animation: instantNumericAnim})
		}
	}
	var rollUntil time.Time
	duration := anim.Duration
	available, disabled := false, false
	rearm := func() {
		if el.Valid() && available && !disabled {
			configure(true)
		}
	}
	type applyNumericSnap struct {
		value     float64
		available bool
		inView    bool
	}
	readers.WatchAny(func() any {
		v := readVal()
		iv := inView.Get()
		if !finiteFloat64(v) || reduced.Get() || winHidden.Get() || !winActive.Get() || !iv {
			return applyNumericSnap{inView: iv}
		}
		return applyNumericSnap{value: v, available: true, inView: iv}
	}, func(raw, prev any) {
		if !el.Valid() {
			return
		}
		next := raw.(applyNumericSnap)
		available = next.available
		switch {
		case !available:
			rollUntil = time.Time{}
			wasArmed := armed
			configure(false)
			if wasArmed && next.inView {
				el.Repaint()
			}
		case prev == nil:
			configure(true)
		case !armed:
			prevSnap := prev.(applyNumericSnap)
			if !prevSnap.inView && next.inView {
				// InView updates after the frame that already painted the
				// settled text, so re-arming here avoids an extra mount paint.
				if !disabled {
					configure(true)
				}
				return
			}
			// Commit the settled label first, even if this node skips paint.
			c.Post(rearm)
			el.Repaint()
		case !o.AnimateFormatChanges:
			// Only a value change opens the roll window. A paint retry or
			// unrelated style transition must neither close nor extend it.
			if duration == 0 {
				duration = anim.Spring.SettleTime()
			}
			rollUntil = c.Now().Add(saturatingAddDuration(anim.Delay, duration))
		}
	})
	// Plain Text cannot host a child disabled probe. Draw runs before
	// native text paint, so replacing the transition here drops the old
	// layout even if an inherited disable arrives halfway through a roll.
	el.Draw(func(p *ui.Painter, _ ui.Rect) {
		if !el.Valid() {
			return
		}
		disabled = p.Disabled()
		if !available || disabled {
			rollUntil = time.Time{}
			configure(false)
		} else if !armed {
			configure(true)
		} else if !o.AnimateFormatChanges && !p.Now().Before(rollUntil) {
			el.ContentTransition(native)
		}
	})
	return el
}
