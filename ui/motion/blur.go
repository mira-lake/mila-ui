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
	// is unchanged. Key must be comparable.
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
// builds and BlurOutUpWhole animate the complete label through native
// ElementTransition. Typography and color modifiers chain on the returned
// element. Reduced motion, disabled ancestors, hidden windows and clipped
// offscreen routes settle immediately with zero pending frames.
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

type blurWholeState struct {
	initialized  bool
	lastText     string
	lastKey      any
	gen          uint64
	pendingMount bool
	animUntil    time.Time
	lateDisabled bool
}

func renderBlurOutUpWhole(c *ui.Context, text string, o BlurOutUpOptions) ui.Element {
	dur := blurDuration(o)
	dist := blurDistance(o)
	blur := blurSigma(o)

	host := ui.Box(c).MinWidth(0)
	st := ui.Local(host, blurWholeKey{}, func() blurWholeState { return blurWholeState{} })
	disabledNow := host.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	unavailable := reduced || disabledNow || st.lateDisabled || c.WindowHidden() || !c.WindowActive()
	now := c.Now()

	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastKey = o.Key
		if o.RevealOnMount && !unavailable && text != "" {
			st.pendingMount = true
		}
	} else if text != st.lastText || o.Key != st.lastKey {
		st.lastText = text
		st.lastKey = o.Key
		st.pendingMount = false
		if !unavailable && text != "" {
			st.gen++
			st.animUntil = now.Add(dur + 100*time.Millisecond)
		} else {
			// Increment generation if a previous transition could still be in flight
			// so the new instant child starts cleanly at rest.
			if !st.animUntil.IsZero() {
				st.gen++
			}
			st.animUntil = time.Time{}
		}
	}

	if unavailable || text == "" {
		st.pendingMount = false
		if !st.animUntil.IsZero() {
			// Drop any in-flight native ElementTransition immediately on
			// mid-flight ReduceMotion, disable, or window hide.
			st.gen++
			st.animUntil = time.Time{}
		}
	}

	needProbe := st.pendingMount || (!st.animUntil.IsZero() && now.Before(st.animUntil)) || (st.lateDisabled && !disabledNow)
	if needProbe {
		ref := handlepool.Local(c, host, blurHandleKey{})
		host.Bind(ref)
		services := c.Services()
		host.Draw(func(p *ui.Painter, r ui.Rect) {
			if target := c.Resolve(*ref); target.Valid() {
				d := target.IsDisabled()
				if d != st.lateDisabled {
					st.lateDisabled = d
					if d {
						st.pendingMount = false
						if !st.animUntil.IsZero() {
							st.gen++
							st.animUntil = time.Time{}
						}
					}
					services.Invalidate()
					return
				}
			}
			if st.pendingMount && rectVisible(p, r) {
				st.pendingMount = false
				st.gen++
				st.animUntil = p.Now().Add(dur + 100*time.Millisecond)
				services.Invalidate()
			}
		})
	}

	host.Children(func() {
		child := ui.Text(c.Key(st.gen), text)
		if o.SingleLine {
			child.SingleLine()
			if o.Ellipsis != "" {
				child.Ellipsis(o.Ellipsis)
			}
		}
		if st.pendingMount {
			// Reserve exact final layout bounds on frame 1 until Draw confirms visibility.
			child.Opacity(0)
			return
		}
		if !unavailable && text != "" {
			child.Transition(ui.ElementTransition{
				Duration: dur,
				Ease:     blurOutUpEase,
				Enter:    &ui.Motion{Y: dist, Opacity: 0, Blur: blur},
			})
		} else {
			child.Transition(ui.ElementTransition{Duration: -1})
		}
	})
	return host
}
