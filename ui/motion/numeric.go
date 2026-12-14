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

// numericRollDiff marks the runes of a and b that differ when right-aligned so
// stable prefix/suffix digits stay pinned while changed digits roll.
func numericRollDiff(a, b string) ([]bool, []bool) {
	ra, rb := []rune(a), []rune(b)
	ca, cb := make([]bool, len(ra)), make([]bool, len(rb))
	for k := 0; k < max(len(ra), len(rb)); k++ {
		i, j := len(ra)-1-k, len(rb)-1-k
		same := i >= 0 && j >= 0 && ra[i] == rb[j]
		if i >= 0 {
			ca[i] = !same
		}
		if j >= 0 {
			cb[j] = !same
		}
	}
	return ca, cb
}

// numericMaskedSpans builds coalesced spans for text showing only runes whose
// changed flag matches wantChanged (hiding the rest with s.Opacity(0)) so the
// string shapes identically to the full text with zero layout shift.
func numericMaskedSpans(text string, changed []bool, wantChanged bool) []ui.Span {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}
	var out []ui.Span
	start := 0
	showAt := func(i int) bool {
		ch := i < len(changed) && changed[i]
		return ch == wantChanged
	}
	curShow := showAt(0)
	for i := 1; i <= len(runes); i++ {
		if i < len(runes) && showAt(i) == curShow {
			continue
		}
		var attr s.Attr
		if !curShow {
			attr = s.Opacity(0)
		}
		out = append(out, ui.Span{Text: string(runes[start:i]), Style: attr})
		if i < len(runes) {
			start = i
			curShow = showAt(i)
		}
	}
	return out
}

type numericRollFrame struct {
	rolling bool
	down    bool
	oldText string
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
	readText, _, initText := readers.String(text)
	readVal, _, initVal := floatSource(value)
	return mountNumericText(c, o, anim, readText, initText, readVal, initVal)
}

func mountNumericText(c *ui.Context, o NumericOptions, anim ui.Animation, readText func() string, initText string, readVal func() float64, initVal float64) ui.Element {
	instantAnim := anim.Duration < 0
	reduced := Reduced(false)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	initFinite := finiteFloat64(initVal)

	rollSig := ui.NewSignal(numericRollFrame{newText: initText}).OwnedWrite()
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
			_, changedNew := numericRollDiff(rf.oldText, rf.newText)
			return numericMaskedSpans(rf.newText, changedNew, false)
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
			_, changedNew := numericRollDiff(rf.oldText, rf.newText)
			return numericMaskedSpans(rf.newText, changedNew, true)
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
			if !rf.rolling {
				if rf.oldText == "" {
					return nil
				}
				return []ui.Span{{Text: rf.oldText, Style: s.Opacity(0)}}
			}
			changedOld, _ := numericRollDiff(rf.oldText, rf.newText)
			return numericMaskedSpans(rf.oldText, changedOld, true)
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

	initialized := false
	lastText := initText
	lastVal := initVal
	valid := initFinite
	sampledText := initText
	sampledVal := float64(0)
	if initFinite {
		sampledVal = initVal
	}
	var sampleVer uint64

	settleImmediate := func(txt string) {
		stopRollLoop()
		paintutil.Snap(progress, 1)
		cur := rollSig.Peek()
		if cur.rolling || cur.newText != txt {
			rollSig.Set(numericRollFrame{rolling: false, oldText: cur.oldText, newText: txt})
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

	readers.WatchUint64(func() uint64 {
		curText := readText()
		curVal := readVal()
		fin := finiteFloat64(curVal)
		normVal := float64(0)
		if fin {
			normVal = curVal
		}
		if curText != sampledText || normVal != sampledVal {
			sampledText = curText
			sampledVal = normVal
			sampleVer++
		}
		var bits uint64
		if fin {
			bits |= 1 << 0
		}
		if instantAnim || reduced.Get() || winHidden.Get() || !winActive.Get() || !inView.Get() {
			bits |= 1 << 1
		}
		return (sampleVer << 2) | bits
	}, func(next, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		fin := next&(1<<0) != 0
		suppressed := next&(1<<1) != 0 || isDisabledNow()
		curText := sampledText
		curVal := sampledVal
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
		rollSig.Set(numericRollFrame{rolling: false, oldText: cur.oldText, newText: cur.newText})
	})

	return host
}

// ApplyNumeric attaches tabular numerals ("tnum") and MyGo's native numeric
// ContentTransition to an existing ui.Text element, returning el for chaining.
// It reactively follows value, local/window/system ReduceMotion, and window
// visibility on the same mounted native text node, immediately snapping active
// transitions when suppressed or when value becomes non-finite. For full
// numeric-value-driven direction across unit changes (such as 999K to 1M) and
// RollUpOnly support, prefer NumericText.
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
	readVal, valDyn, initVal := floatSource(value)
	reduced := Reduced(false)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	moving := el.Transitioning()

	installed := false
	activeRoll := false
	valid := finiteFloat64(initVal)
	sampledVal := float64(0)
	if valid {
		sampledVal = initVal
	}
	var sampleVer uint64

	readers.WatchUint64(func() uint64 {
		curVal := initVal
		if valDyn {
			curVal = readVal()
		}
		fin := finiteFloat64(curVal)
		normVal := float64(0)
		if fin {
			normVal = curVal
		}
		if normVal != sampledVal {
			sampledVal = normVal
			sampleVer++
		}
		var bits uint64
		if fin {
			bits |= 1 << 0
		}
		if reduced.Get() || winHidden.Get() || !winActive.Get() {
			bits |= 1 << 1
		}
		if moving.Get() {
			bits |= 1 << 2
		}
		return (sampleVer << 3) | bits
	}, func(next, _ uint64) {
		if !el.Valid() {
			return
		}
		fin := next&(1<<0) != 0
		suppressed := next&(1<<1) != 0
		isMoving := next&(1<<2) != 0
		if !fin || suppressed {
			if !fin {
				valid = false
			}
			if installed && (activeRoll || isMoving) {
				// Replacing ContentTransition clears cm.old immediately so any
				// in-flight transition snaps cleanly on the same text node.
				el.ContentTransition(ui.ContentTransition{Animation: instantNumericAnim})
				activeRoll = false
				el.Repaint()
			}
			return
		}
		if !valid {
			valid = true
			if installed {
				// Keep the first finite value after NaN/Inf settled, then
				// restore rolling for subsequent finite changes.
				el.ContentTransition(ui.ContentTransition{Animation: instantNumericAnim})
				activeRoll = false
				el.Repaint()
				c.Post(func() {
					if !el.Valid() {
						return
					}
					if reduced.Peek() || winHidden.Peek() || !winActive.Peek() || !finiteFloat64(ui.Untrack(readVal)) {
						return
					}
					el.ContentTransition(ui.ContentTransition{Numeric: true, Animation: anim})
					activeRoll = true
				})
				return
			}
		}
		if !activeRoll {
			el.ContentTransition(ui.ContentTransition{Numeric: true, Animation: anim})
			installed = true
			activeRoll = true
		}
	})

	return el
}
