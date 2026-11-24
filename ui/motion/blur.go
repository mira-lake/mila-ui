package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

const (
	blurOutUpDefaultDuration  = 560 * time.Millisecond
	blurOutUpDefaultStagger   = 28 * time.Millisecond
	blurOutUpMaxStaggerSpan   = 240 * time.Millisecond
	blurOutUpDefaultDistance  = float32(10)
	blurOutUpDefaultBlurSigma = float32(6)
)

var blurOutUpEase = ui.CubicBezier(.22, 1, .36, 1)

// BlurOutUpMode selects how BlurOutUp segments text during its blur-and-rise reveal.
type BlurOutUpMode uint8

const (
	// BlurOutUpStaggered staggers across semantic units (contiguous words for
	// spaced scripts and native grapheme clusters for CJK and emoji) under the
	// enhanced SDK, degrading calmly to whole-label blur-and-rise under the
	// official SDK.
	BlurOutUpStaggered BlurOutUpMode = iota
	// BlurOutUpWhole animates the entire label as one block on both SDKs.
	BlurOutUpWhole
	// BlurOutUpGrapheme staggers across every native grapheme cluster under
	// the enhanced SDK, degrading calmly to whole-label blur-and-rise under
	// the official SDK.
	BlurOutUpGrapheme
)

// BlurOutUpOptions configures calm blur-and-rise text entrances and keyed
// updates. Its zero value is safe: 560ms cubic-bezier(0.22, 1, 0.36, 1),
// 10 DIP vertical travel, 6 DIP Gaussian blur sigma, 28ms segment stagger,
// settling quietly on initial mount and animating whenever text or Key changes.
type BlurOutUpOptions struct {
	// Key identifies the current presentation revision. Changing Key (for
	// example incrementing a replay counter) replays the reveal even when text
	// is unchanged. Key must be comparable and reflexive; non-reflexive values
	// such as NaN normalize to a single stable sentinel.
	Key any
	// Mode selects staggered word/CJK, per-grapheme, or whole-label motion.
	Mode BlurOutUpMode
	// RevealOnMount plays the reveal once when the element first becomes
	// visible. When false (default), initial mount renders settled immediately.
	RevealOnMount bool
	// Duration overrides the per-unit reveal duration (default 560ms).
	Duration time.Duration
	// Stagger overrides the delay between consecutive segments in staggered
	// modes (default 28ms, auto-compressed on long text to stay responsive).
	Stagger time.Duration
	// Distance overrides the initial downward Y offset in DIPs (default 10).
	Distance float32
	// Blur overrides the initial Gaussian blur sigma in DIPs (default 6).
	Blur float32
	// SingleLine constrains the text to a single line.
	SingleLine bool
	// Ellipsis sets the truncation marker when SingleLine overflows.
	Ellipsis string
	// ReduceMotion suppresses animated blur and vertical travel for this
	// instance, converging with the system ReduceMotion preference.
	ReduceMotion bool
}

// BlurOutUp renders text with an airy blur-and-rise entrance on keyed updates
// or optional mount reveals. Under the enhanced SDK, staggered modes animate
// shaped clusters on a single native RichText element without breaking shaping,
// bidi/RTL ordering, text selection or screen-reader semantics; official SDK
// builds and BlurOutUpWhole animate the complete label on a single stable Text
// element so native selection survives same-text replays. Typography and color
// modifiers chain on the returned element. Reduced motion, disabled ancestors,
// hidden windows and clipped offscreen routes settle immediately with zero
// pending frames.
func BlurOutUp(c *ui.Context, text string, o BlurOutUpOptions) ui.Element {
	return renderBlurOutUp(c, text, o)
}

func blurDuration(o BlurOutUpOptions) time.Duration {
	if o.Duration > 0 {
		return o.Duration
	}
	return blurOutUpDefaultDuration
}

func blurStagger(o BlurOutUpOptions) time.Duration {
	if o.Stagger > 0 {
		return o.Stagger
	}
	return blurOutUpDefaultStagger
}

func blurDistance(o BlurOutUpOptions) float32 {
	if finitePositive(o.Distance) {
		return o.Distance
	}
	return blurOutUpDefaultDistance
}

func blurSigma(o BlurOutUpOptions) float32 {
	if finitePositive(o.Blur) {
		return o.Blur
	}
	return blurOutUpDefaultBlurSigma
}

type blurWholeKey struct{}
type blurHandleKey struct{}

const blurWholeChannel = "blur-out-up"

type blurWholeState struct {
	initialized  bool
	lastText     string
	lastKey      any
	pendingMount bool
	active       bool
	lateDisabled bool
}

func renderBlurOutUpWhole(c *ui.Context, text string, o BlurOutUpOptions) ui.Element {
	dur := blurDuration(o)
	dist := blurDistance(o)
	blur := blurSigma(o)
	key := normalizeReplayKey(o.Key)

	el := ui.Text(c, text).MinWidth(0)
	if o.SingleLine {
		el.SingleLine()
		if o.Ellipsis != "" {
			el.Ellipsis(o.Ellipsis)
		}
	}

	st := ui.Local(el, blurWholeKey{}, func() blurWholeState { return blurWholeState{} })
	disabledNow := el.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	inView := el.InView()
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	unavailable := reduced || disabledNow || st.lateDisabled || c.WindowHidden() || !c.WindowActive()

	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastKey = key
		if o.RevealOnMount && !unavailable && text != "" {
			st.pendingMount = true
			el.Jump(blurWholeChannel, 0)
		} else {
			el.Jump(blurWholeChannel, 1)
		}
	} else if text != st.lastText || key != st.lastKey {
		st.lastText = text
		st.lastKey = key
		st.pendingMount = false
		if !unavailable && inView && text != "" {
			st.active = true
			el.Jump(blurWholeChannel, 0)
		} else {
			st.active = false
			el.Jump(blurWholeChannel, 1)
		}
	} else if st.pendingMount {
		if unavailable || text == "" {
			st.pendingMount = false
			st.active = false
			el.Jump(blurWholeChannel, 1)
		} else if inView {
			st.pendingMount = false
			st.active = true
			el.Jump(blurWholeChannel, 0)
		}
	}

	if st.active && (unavailable || !inView || text == "") {
		st.active = false
		el.Jump(blurWholeChannel, 1)
	}

	if st.pendingMount {
		// Reserve exact final layout bounds on frame 1 until InView confirms visibility.
		el.Opacity(0)
	} else if st.active {
		progress := el.AnimateTo(blurWholeChannel, 1, ui.Animation{
			Duration: dur,
			Ease:     blurOutUpEase,
		})
		if progress >= 1 && el.Settled(blurWholeChannel) {
			st.active = false
		} else {
			eased := clamp01(progress)
			inv := 1 - eased
			// Floor active alpha just above MyGo's 0.001 paint-skip threshold
			// (rounds to 0/255 in 8-bit sRGB) so frame-0 Draw still catches
			// late ancestor Disabled(true) without showing visible ink.
			alpha := max(eased, float32(0.0015))
			el.Translate(0, dist*inv).Opacity(alpha).Blur(blur * inv)
		}
	}

	if st.active || (st.lateDisabled && !disabledNow) {
		ref := handlepool.Local(c, el, blurHandleKey{})
		el.Bind(ref)
		services := c.Services()
		el.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if target := c.Resolve(*ref); target.Valid() {
				if d := target.IsDisabled(); d != st.lateDisabled {
					st.lateDisabled = d
					if d {
						st.pendingMount = false
						st.active = false
					}
					services.Invalidate()
				}
			}
		})
	}
	return el
}
