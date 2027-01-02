package motion

import (
	"math"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const (
	blurOutUpDefaultDuration  = 560 * time.Millisecond
	blurOutUpMaxDuration      = 24 * time.Hour
	blurOutUpDefaultStagger   = 28 * time.Millisecond
	blurOutUpMaxStaggerSpan   = 240 * time.Millisecond
	blurMaxSegments           = 64
	blurOutUpDefaultDistance  = float32(10)
	blurOutUpDefaultBlurSigma = float32(6)
)

// BlurOutUpMode selects how BlurOutUp segments text during its blur-and-rise reveal.
type BlurOutUpMode uint8

const (
	// BlurOutUpStaggered staggers across semantic units (contiguous words for
	// spaced scripts and native UAX #29 grapheme clusters for CJK and emoji).
	BlurOutUpStaggered BlurOutUpMode = iota
	// BlurOutUpWhole animates the complete label as one stable block.
	BlurOutUpWhole
	// BlurOutUpGrapheme staggers across every non-whitespace UAX #29 grapheme
	// cluster while keeping native shaping, bidi/RTL ordering, selection, and
	// accessibility intact.
	BlurOutUpGrapheme
)

// BlurOutUpOptions configures calm blur-and-rise text entrances and keyed
// updates. Its zero value is safe: 560ms cubic-bezier(0.22, 1, 0.36, 1),
// 10 DIP vertical travel, 6 DIP Gaussian blur sigma, 28ms segment stagger,
// settling quietly on initial mount and animating whenever text or Key changes.
type BlurOutUpOptions struct {
	// Key optionally identifies the current presentation revision. Pass a getter
	// returning a comparable value (for example func() any { return rev.Get() });
	// nil disables keyed replay. Changing the key replays the reveal even when
	// text is unchanged. Non-reflexive values such as NaN normalize to a single
	// stable sentinel.
	Key func() any
	// Mode selects staggered word/CJK, per-grapheme, or whole-label motion.
	Mode BlurOutUpMode
	// RevealOnMount plays the reveal once when the element first becomes
	// visible. When false (default), initial mount renders settled immediately.
	RevealOnMount bool
	// Duration overrides the per-unit reveal duration (default 560ms, capped at
	// 24h; staggered modes add up to 240ms of stagger span to total duration).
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
	// Ellipsis optionally sets the truncation marker when SingleLine overflows.
	Ellipsis prop.Text
}

func saturatingAddDuration(a, b time.Duration) time.Duration {
	if a > 0 && b > math.MaxInt64-a {
		return math.MaxInt64
	}
	if a < 0 && b < math.MinInt64-a {
		return math.MinInt64
	}
	return a + b
}

func blurDuration(o BlurOutUpOptions) time.Duration {
	if o.Duration > 0 {
		return min(o.Duration, blurOutUpMaxDuration)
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
	if uimath.FinitePositive(o.Distance) {
		return o.Distance
	}
	return blurOutUpDefaultDistance
}

func blurSigma(o BlurOutUpOptions) float32 {
	if uimath.FinitePositive(o.Blur) {
		return o.Blur
	}
	return blurOutUpDefaultBlurSigma
}

func quantizeBlurSigma(sigma float32) float32 {
	if sigma <= 0.06 {
		return 0
	}
	if sigma <= 1.25 {
		return float32(math.Round(float64(sigma)*8)) / 8
	}
	return float32(math.Round(float64(sigma)*4)) / 4
}

func isIndividualScriptCluster(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Bopomofo) ||
		unicode.Is(unicode.So, r)
}

func isWordJoinerRune(r rune) bool {
	if unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
		return !isIndividualScriptCluster(r)
	}
	switch r {
	case '\'', '\u2019', '-', '_', '.', '/', ':':
		return true
	}
	return false
}

type blurSegment struct {
	text  string
	order int
}

type blurPlan struct {
	text     string
	segs     []blurSegment
	count    int
	step     time.Duration
	totalDur time.Duration
}

// buildBlurPlan partitions text into UAX #29 grapheme or semantic word/CJK
// segments and computes the capped stagger cadence for one reveal pass.
func buildBlurPlan(text string, mode BlurOutUpMode, dur, stagger time.Duration) blurPlan {
	if text == "" {
		return blurPlan{text: text, totalDur: dur}
	}
	if mode == BlurOutUpWhole {
		return blurPlan{
			text:     text,
			segs:     []blurSegment{{text: text, order: 0}},
			count:    1,
			totalDur: dur,
		}
	}

	var seg segmenter.Segmenter
	seg.InitWithString(text)
	it := seg.GraphemeIterator()

	type rawCluster struct {
		start, end int
		first      rune
	}
	var clusters []rawCluster
	for it.Next() {
		g := it.Grapheme()
		if g.LengthInBytes <= 0 || len(g.Text) == 0 {
			continue
		}
		clusters = append(clusters, rawCluster{
			start: g.OffsetInBytes,
			end:   g.OffsetInBytes + g.LengthInBytes,
			first: g.Text[0],
		})
	}
	if len(clusters) == 0 {
		return blurPlan{
			text:     text,
			segs:     []blurSegment{{text: text, order: 0}},
			count:    1,
			totalDur: dur,
		}
	}

	orders := make([]int, len(clusters))
	segCount := 0
	if mode == BlurOutUpGrapheme {
		ord := 0
		hasVisible := false
		for i, cl := range clusters {
			if unicode.IsSpace(cl.first) {
				target := ord
				if hasVisible && target > 0 {
					target--
				}
				orders[i] = target
				continue
			}
			orders[i] = ord
			ord++
			hasVisible = true
		}
		segCount = ord
	} else {
		ord := -1
		inWord := false
		for i, cl := range clusters {
			r := cl.first
			if unicode.IsSpace(r) {
				inWord = false
				orders[i] = max(ord, 0)
				continue
			}
			if isIndividualScriptCluster(r) {
				ord++
				inWord = false
				orders[i] = ord
				continue
			}
			if unicode.IsPunct(r) && !isWordJoinerRune(r) {
				if ord < 0 {
					ord = 0
				}
				inWord = false
				orders[i] = ord
				continue
			}
			if isWordJoinerRune(r) {
				if !inWord {
					ord++
					inWord = true
				}
				orders[i] = ord
				continue
			}
			ord++
			inWord = false
			orders[i] = ord
		}
		segCount = ord + 1
	}

	// Group nearby onsets within the capped stagger window. Even at 120 Hz
	// several adjacent groups start on the same frame. Never split a cluster.
	if segCount > blurMaxSegments {
		for i, ord := range orders {
			orders[i] = int(int64(ord) * blurMaxSegments / int64(segCount))
		}
		segCount = blurMaxSegments
	}
	if segCount <= 0 {
		segCount = 1
	}

	// Coalesce adjacent clusters sharing the same stagger ordinal so shaping
	// runs stay compact and span evaluation does minimal work per paint frame.
	segs := make([]blurSegment, 0, segCount)
	curStart := clusters[0].start
	curEnd := clusters[0].end
	curOrd := orders[0]
	for i := 1; i < len(clusters); i++ {
		if orders[i] == curOrd {
			curEnd = clusters[i].end
			continue
		}
		segs = append(segs, blurSegment{text: text[curStart:curEnd], order: curOrd})
		curStart = clusters[i].start
		curEnd = clusters[i].end
		curOrd = orders[i]
	}
	segs = append(segs, blurSegment{text: text[curStart:curEnd], order: curOrd})

	step := stagger
	if segCount > 1 {
		maxStep := blurOutUpMaxStaggerSpan / time.Duration(segCount-1)
		if step > maxStep {
			step = maxStep
		}
	} else {
		step = 0
	}
	span := step * time.Duration(max(segCount-1, 0))
	totalDur := saturatingAddDuration(dur, span)
	return blurPlan{
		text:     text,
		segs:     segs,
		count:    segCount,
		step:     step,
		totalDur: totalDur,
	}
}

func blurSegmentEase(elapsed time.Duration, order int, step, dur time.Duration) float32 {
	segElapsed := elapsed - time.Duration(order)*step
	if segElapsed <= 0 {
		return 0
	}
	if segElapsed >= dur {
		return 1
	}
	return uimath.Clamp01(EaseOutExpo(float32(float64(segElapsed) / float64(dur))))
}

// BlurOutUp renders text with an airy blur-and-rise entrance on keyed updates
// or optional mount reveals while keeping native shaping, bidi/RTL ordering,
// text selection across same-text replays, and accessibility intact. In
// BlurOutUpStaggered and BlurOutUpGrapheme modes, segments reveal sequentially
// in pure paint frames without rebuilding views or laying out, capping per-unit
// Duration at 24h plus up to 240ms of total stagger span. Typography,
// color, and custom Draw modifiers chain on the returned element without
// interfering with disabled-state observation. Reduced motion, disabled
// ancestors, hidden or inactive windows, and offscreen clipped routes settle
// immediately with zero pending frames.
func BlurOutUp[S ui.StringValue](text S, o BlurOutUpOptions) ui.Element {
	c := ui.Current()
	return mountBlurOutUp(c, o, readers.StringGetter(text))
}

func mountBlurOutUp(c *ui.Context, o BlurOutUpOptions, readText func() string) ui.Element {
	dur := blurDuration(o)
	stagger := blurStagger(o)
	dist := blurDistance(o)
	sigma := blurSigma(o)
	wholeSpec := ui.Animation{Duration: dur, Ease: EaseOutExpo}

	reduced := Reduced()
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	host := ui.Box().Style(s.MinWidth(0))
	inView := host.InView(ui.InViewOptions{})
	disabledSig := ui.NewSignal(false).OwnedWrite()
	// Text and selection remain live while a replay key is pending.
	text := ui.NewMemo(readText)
	pendingMount := ui.NewSignal(o.RevealOnMount).OwnedWrite()
	motionUnavailable := func() bool {
		return reduced.Get() || winHidden.Get() || !winActive.Get() || disabledSig.Get()
	}
	hideUntilReveal := func() bool { return pendingMount.Get() && !motionUnavailable() }

	var planMemo *ui.Memo[*blurPlan]
	var progress *ui.Animated
	if o.Mode == BlurOutUpWhole {
		progress = ui.NewAnimated(1, wholeSpec)
	} else {
		planMemo = ui.NewMemo(func() *blurPlan {
			pl := buildBlurPlan(text.Get(), o.Mode, dur, stagger)
			return &pl
		})
		progress = ui.NewAnimated(1, ui.Animation{Duration: dur, Ease: ui.Linear})
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	lastDisabled := false
	mountDisabledProbe(host, func(d bool) {
		if !alive || d == lastDisabled {
			return
		}
		lastDisabled = d
		if d && (progress.Peek() < 1 || pendingMount.Peek()) {
			c.Post(func() {
				if alive {
					disabledSig.Set(true)
				}
			})
		} else if !d && disabledSig.Peek() {
			c.Post(func() {
				if alive {
					disabledSig.Set(false)
				}
			})
		}
	})

	host.Children(func() {
		leafAttrs := []s.Attr{s.MinWidth(0)}
		if o.SingleLine {
			leafAttrs = append(leafAttrs, s.SingleLine(true))
			if o.Ellipsis != nil {
				leafAttrs = append(leafAttrs, s.Ellipsis(o.Ellipsis))
			}
		}

		if o.Mode == BlurOutUpWhole {
			leafAttrs = append(leafAttrs,
				ui.LivePose(func() s.Transform {
					p := uimath.Clamp01(progress.Get())
					if p >= 1 {
						return s.Transform{}
					}
					return s.Transform{Y: dist * (1 - p)}
				}),
				ui.LiveOpacity(func() float32 {
					if hideUntilReveal() {
						return 0
					}
					p := uimath.Clamp01(progress.Get())
					if p >= 1 {
						return 1
					}
					return p
				}),
				s.Blur(func() float32 {
					p := uimath.Clamp01(progress.Get())
					if p >= 1 {
						return 0
					}
					return quantizeBlurSigma(sigma * (1 - p))
				}),
			)
			ui.Text(text.Get).Style(leafAttrs...)
			return
		}

		leafAttrs = append(leafAttrs,
			ui.LivePose(func() s.Transform {
				p := uimath.Clamp01(progress.Get())
				if p >= 1 {
					return s.Transform{}
				}
				eased := uimath.Clamp01(EaseOutExpo(p))
				return s.Transform{Y: dist * (1 - eased)}
			}),
			s.Blur(func() float32 {
				p := uimath.Clamp01(progress.Get())
				if p >= 1 {
					return 0
				}
				eased := uimath.Clamp01(EaseOutExpo(p))
				return quantizeBlurSigma(sigma * (1 - eased))
			}),
		)

		ui.Spans(func() []ui.Span {
			pl := planMemo.Get()
			if hideUntilReveal() {
				if pl.text == "" {
					return nil
				}
				return []ui.Span{{Text: pl.text, Style: s.Opacity(0)}}
			}
			p := uimath.Clamp01(progress.Get())
			if p >= 1 || len(pl.segs) <= 1 {
				if p >= 1 {
					if pl.text == "" {
						return nil
					}
					return []ui.Span{{Text: pl.text}}
				}
				eased := uimath.Clamp01(EaseOutExpo(p))
				return []ui.Span{{Text: pl.text, Style: s.Opacity(eased)}}
			}
			elapsed := time.Duration(float64(p) * float64(pl.totalDur))
			out := make([]ui.Span, len(pl.segs))
			for i, seg := range pl.segs {
				segP := blurSegmentEase(elapsed, seg.order, pl.step, dur)
				out[i] = ui.Span{Text: seg.text, Style: s.Opacity(segP)}
			}
			return out
		}).Style(leafAttrs...)
	})

	startReveal := func() {
		if o.Mode == BlurOutUpWhole {
			progress.Jump(0)
			progress.Animate(1, wholeSpec)
			return
		}
		progress.Jump(0)
		progress.Animate(1, ui.Animation{Duration: planMemo.Peek().totalDur, Ease: ui.Linear})
	}

	var lastText string
	var lastKey any

	type blurWatchSnap struct {
		text        string
		key         any
		inView      bool
		unavailable bool
	}
	readers.WatchAny(func() any {
		curText := text.Get()
		var curKey any
		if o.Key != nil {
			curKey = normalizeReplayKey(o.Key())
		}
		return blurWatchSnap{
			text:        curText,
			key:         curKey,
			inView:      inView.Get(),
			unavailable: motionUnavailable(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(blurWatchSnap)
		unavailable := next.unavailable || lastDisabled
		if prevRaw == nil {
			// A suspended mount may already be in view when the key or text arrives.
			lastText, lastKey = next.text, next.key
			pendingMount.Set(o.RevealOnMount && !unavailable && lastText != "")
		}
		curInView := next.inView
		curText := next.text
		curKey := next.key
		changed := curText != lastText || curKey != lastKey
		if changed {
			lastText = curText
			lastKey = curKey
			pendingMount.Set(false)
			if !unavailable && curInView && curText != "" {
				startReveal()
				return
			}
			if !progress.Settled() || progress.Peek() < 1 {
				progress.Jump(1)
			}
			return
		}

		if pendingMount.Peek() {
			if unavailable || curText == "" {
				pendingMount.Set(false)
				if !progress.Settled() || progress.Peek() < 1 {
					progress.Jump(1)
				}
				return
			}
			if curInView {
				pendingMount.Set(false)
				startReveal()
				return
			}
		}

		if unavailable || !curInView || curText == "" {
			if !progress.Settled() || progress.Peek() < 1 {
				progress.Jump(1)
			}
		}
	})

	return host
}
