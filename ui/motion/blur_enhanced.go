//go:build mila_enhanced

package motion

import (
	"math"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

type blurMotionKey struct{}

type blurMotionState struct {
	initialized   bool
	lastText      string
	lastKey       any
	lastMode      BlurOutUpMode
	segmentsReady bool
	order         []int
	segmentCount  int
	glyphs        []ui.TextGlyphMotion
	segPoses      []ui.TextGlyphMotion
	frame         ui.TextMotionFrame
	started       time.Time
	pendingMount  bool
	pendingStart  bool
	active        bool
	lateDisabled  bool
}

// quantizeBlurDiameter quantizes glyph shadow blur diameters (2 * sigma) to
// bound mask-atlas variants while keeping blur resolution smooth.
func quantizeBlurDiameter(diameter float32) float32 {
	if diameter <= 0.12 {
		return 0
	}
	if diameter <= 2.5 {
		return float32(math.Round(float64(diameter)*4)) / 4
	}
	return float32(math.Round(float64(diameter)*2)) / 2
}

// isIndividualScriptCluster reports whether a grapheme cluster's base rune
// belongs to a script where each character/syllable/symbol is an independent
// semantic unit (CJK ideographs, kana, Hangul, symbols/emoji) rather than a
// multi-character Latin/Cyrillic/Arabic word.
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

// rebuildSegments maps each source rune of text to a stagger ordinal using
// MyGo's native UAX #29 grapheme boundaries. Combining marks and emoji ZWJ
// sequences stay atomic; BlurOutUpStaggered groups contiguous non-CJK words
// while giving each CJK character or emoji its own flowing step.
func (st *blurMotionState) rebuildSegments(text string, mode BlurOutUpMode, c *ui.Context) {
	runeCount := utf8.RuneCountInString(text)
	if runeCount == 0 {
		st.order = st.order[:0]
		st.glyphs = st.glyphs[:0]
		st.segPoses = st.segPoses[:0]
		st.segmentCount = 0
		return
	}
	if cap(st.order) < runeCount {
		st.order = make([]int, runeCount)
	} else {
		st.order = st.order[:runeCount]
	}
	if cap(st.glyphs) < runeCount {
		st.glyphs = make([]ui.TextGlyphMotion, runeCount)
	} else {
		st.glyphs = st.glyphs[:runeCount]
	}

	layout := ui.ShapeText(text, ui.Font{Family: c.Theme().Font, Size: c.Theme().FontSize, Lang: c.Locale()}, 0)

	// First collect native grapheme clusters as [startRune, endRune) spans.
	type clusterSpan struct {
		start, end int
		first      rune
	}
	clusters := make([]clusterSpan, 0, runeCount)
	unit, runeIdx := 0, 0
	next := layout.NextBoundary(0)
	clusterStart := 0
	var clusterFirst rune
	hasFirst := false
	for _, r := range text {
		if runeIdx > clusterStart && unit >= next {
			clusters = append(clusters, clusterSpan{start: clusterStart, end: runeIdx, first: clusterFirst})
			clusterStart = runeIdx
			hasFirst = false
			next = layout.NextBoundary(unit)
		}
		if !hasFirst {
			clusterFirst = r
			hasFirst = true
		}
		unit += utf16.RuneLen(r)
		runeIdx++
	}
	if runeIdx > clusterStart {
		clusters = append(clusters, clusterSpan{start: clusterStart, end: runeIdx, first: clusterFirst})
	}

	if mode == BlurOutUpGrapheme {
		ord := 0
		hasVisible := false
		for _, cl := range clusters {
			if unicode.IsSpace(cl.first) {
				target := ord
				if hasVisible && target > 0 {
					target--
				}
				for i := cl.start; i < cl.end; i++ {
					st.order[i] = target
				}
				continue
			}
			for i := cl.start; i < cl.end; i++ {
				st.order[i] = ord
			}
			ord++
			hasVisible = true
		}
		st.segmentCount = ord
	} else {
		// BlurOutUpStaggered: group contiguous non-CJK word runs; step individual
		// CJK/emoji clusters; attach trailing punctuation to the preceding unit.
		ord := -1
		inWord := false
		for _, cl := range clusters {
			r := cl.first
			if unicode.IsSpace(r) {
				inWord = false
				target := max(ord, 0)
				for i := cl.start; i < cl.end; i++ {
					st.order[i] = target
				}
				continue
			}
			if isIndividualScriptCluster(r) {
				ord++
				inWord = false
				for i := cl.start; i < cl.end; i++ {
					st.order[i] = ord
				}
				continue
			}
			if unicode.IsPunct(r) && !isWordJoinerRune(r) {
				if ord < 0 {
					ord = 0
				}
				inWord = false
				for i := cl.start; i < cl.end; i++ {
					st.order[i] = ord
				}
				continue
			}
			if isWordJoinerRune(r) {
				if !inWord {
					ord++
					inWord = true
				}
				for i := cl.start; i < cl.end; i++ {
					st.order[i] = ord
				}
				continue
			}
			ord++
			inWord = false
			for i := cl.start; i < cl.end; i++ {
				st.order[i] = ord
			}
		}
		st.segmentCount = ord + 1
	}

	if st.segmentCount < 0 {
		st.segmentCount = 0
	}
	if cap(st.segPoses) < st.segmentCount {
		st.segPoses = make([]ui.TextGlyphMotion, st.segmentCount)
	} else {
		st.segPoses = st.segPoses[:st.segmentCount]
	}
}

func (st *blurMotionState) ensureSegments(text string, mode BlurOutUpMode, c *ui.Context) {
	if st.segmentsReady {
		return
	}
	st.rebuildSegments(text, mode, c)
	st.segmentsReady = true
}

func renderBlurOutUp(c *ui.Context, text string, o BlurOutUpOptions) ui.Element {
	if o.Mode == BlurOutUpWhole {
		return renderBlurOutUpWhole(c, text, o)
	}

	dur := blurDuration(o)
	stagger := blurStagger(o)
	dist := blurDistance(o)
	blur := blurSigma(o)
	key := normalizeReplayKey(o.Key)

	spans := []ui.Span{{Text: text}}
	root := ui.RichText(c, spans...)
	if o.SingleLine {
		root.SingleLine()
		if o.Ellipsis != "" {
			root.Ellipsis(o.Ellipsis)
		}
	}

	st := ui.Local(root, blurMotionKey{}, func() blurMotionState { return blurMotionState{} })
	disabledNow := root.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	inView := root.InView()
	reduced := Reduced(c, o.ReduceMotion)
	unavailable := reduced || disabledNow || st.lateDisabled || c.WindowHidden() || !c.WindowActive()

	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastKey = key
		st.lastMode = o.Mode
		st.segmentsReady = false
		st.segmentCount = 0
		if o.RevealOnMount && !unavailable && text != "" {
			st.pendingMount = true
		}
	} else {
		textChanged := text != st.lastText
		keyChanged := key != st.lastKey
		modeChanged := o.Mode != st.lastMode
		if textChanged || modeChanged {
			st.segmentsReady = false
		}
		if textChanged || keyChanged {
			st.lastText = text
			st.lastKey = key
			st.lastMode = o.Mode
			st.pendingMount = false
			if !unavailable && inView && text != "" {
				st.ensureSegments(text, o.Mode, c)
				if st.segmentCount > 0 {
					st.started = c.Now()
					st.pendingStart = false
					st.active = true
				} else {
					st.active = false
					st.pendingStart = false
				}
			} else {
				st.active = false
				st.pendingStart = false
			}
		} else if modeChanged {
			st.lastMode = o.Mode
			if st.active && !unavailable && inView && text != "" {
				st.ensureSegments(text, o.Mode, c)
				if st.segmentCount == 0 {
					st.active = false
					st.pendingStart = false
				}
			}
		}
		if st.pendingMount {
			if unavailable || text == "" {
				st.pendingMount = false
				st.active = false
				st.pendingStart = false
			} else if inView {
				st.pendingMount = false
				st.ensureSegments(text, o.Mode, c)
				if st.segmentCount > 0 {
					st.pendingStart = true
					st.active = true
				} else {
					st.active = false
					st.pendingStart = false
				}
			}
		}
	}

	if unavailable || !inView || !st.active || st.segmentCount == 0 {
		st.active = false
		st.pendingStart = false
		st.frame = ui.TextMotionFrame{}
	} else {
		initPose := ui.TextGlyphMotion{
			Opacity: 0,
			OffsetY: dist,
			Blur:    quantizeBlurDiameter(2 * blur),
		}
		for i := range st.glyphs {
			st.glyphs[i] = initPose
		}
		st.frame.Glyphs = st.glyphs
		st.frame.Active = true
		spans[0].Motion = &st.frame
	}

	if st.pendingMount {
		root.Opacity(0)
	}

	if st.active || (st.lateDisabled && !disabledNow) {
		watch := paintutil.BindDisabledWatch(c, root)
		pace := PaceOf(c, CadenceInteractive)
		root.Draw(func(p *ui.Painter, r ui.Rect) {
			disabled, changed := watch.Sample(c, &st.lateDisabled)
			if changed && disabled {
				st.pendingMount = false
				st.active = false
				st.pendingStart = false
			}
			if disabled || !st.active || st.segmentCount == 0 {
				st.frame.Active = false
				st.frame.Glyphs = nil
				return
			}
			if !paintutil.PaintActive(c, r, p.Visible()) {
				st.active = false
				st.pendingStart = false
				st.frame.Active = false
				st.frame.Glyphs = nil
				return
			}
			now := p.Now()
			if st.pendingStart {
				st.started = now
				st.pendingStart = false
			}
			elapsed := max(time.Duration(0), now.Sub(st.started))
			step := stagger
			if st.segmentCount > 1 {
				maxStep := blurOutUpMaxStaggerSpan / time.Duration(st.segmentCount-1)
				if step > maxStep {
					step = maxStep
				}
			}
			totalDur := dur + step*time.Duration(max(st.segmentCount-1, 0))
			if elapsed >= totalDur {
				st.active = false
				st.frame.Active = false
				st.frame.Glyphs = nil
				return
			}
			for seg := 0; seg < st.segmentCount; seg++ {
				segElapsed := elapsed - time.Duration(seg)*step
				if segElapsed <= 0 {
					st.segPoses[seg] = ui.TextGlyphMotion{
						Opacity: 0,
						OffsetY: dist,
						Blur:    quantizeBlurDiameter(2 * blur),
					}
					continue
				}
				rawT := float64(segElapsed) / float64(dur)
				if rawT >= 1 {
					st.segPoses[seg] = ui.TextGlyphMotion{Opacity: 1}
					continue
				}
				eased := uimath.Clamp01(blurOutUpEase(float32(rawT)))
				inv := 1 - eased
				st.segPoses[seg] = ui.TextGlyphMotion{
					Opacity: eased,
					OffsetY: dist * inv,
					Blur:    quantizeBlurDiameter(2 * blur * inv),
				}
			}
			for i, ord := range st.order {
				st.glyphs[i] = st.segPoses[ord]
			}
			st.frame.Glyphs = st.glyphs
			st.frame.Active = true
			st.frame.FrameRate = pace.EffectiveFPS(p.Accelerated())
			RequestFrame(p, pace)
		})
	}
	return root
}
