package segmented

import (
	"math"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	segmentedTrackGap       float32 = 2
	segmentedFontWeight             = s.Medium
	segmentedMenuContentGap float32 = 2
)

type segmentedMinWidthItem struct {
	label      string
	hasIcon    bool
	hasMenu    bool
	fixedWidth float32
}

type measureInput struct {
	items []segmentedMinWidthItem
}

func measureInputEqual(a, b *measureInput) bool {
	if a == nil || b == nil {
		return a == b
	}
	if len(a.items) != len(b.items) {
		return false
	}
	for i := range a.items {
		if a.items[i] != b.items[i] {
			return false
		}
	}
	return true
}

func buildMeasureInput(options []SegmentOption, st *segmentedMeasureStyle) *measureInput {
	if len(options) == 0 {
		return &measureInput{}
	}
	items := make([]segmentedMinWidthItem, len(options))
	for i, opt := range options {
		items[i] = segmentedMinWidthItem{
			label:      opt.Label,
			hasIcon:    opt.Icon != nil,
			hasMenu:    opt.hasMenu(),
			fixedWidth: segmentedEffectivePinnedWidth(opt, st),
		}
	}
	return &measureInput{items: items}
}

type segmentedFontKey struct {
	family string
	size   float32
	lang   string
}

type segmentedMeasureStyle struct {
	font     segmentedFontKey
	size     theme.ControlSize
	padding  float32
	padY     float32
	iconSize float32
	iconOnly bool
	vertical bool
	block    bool
}

func segmentedMeasureStyleEqual(a, b *segmentedMeasureStyle) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

type segmentedPlanOptions struct {
	size     theme.ControlSize
	block    bool
	vertical bool
	round    bool
	iconOnly bool
}

type segmentedMetrics struct {
	items         []segmentedMinWidthItem
	wordWidths    []float32
	naturalWidths []float32
	maxWordWidth  float32
}

type segmentedLayoutPlan struct {
	wrap      bool
	minWidths []float32
}

func segmentedLayoutPlanEqual(a, b *segmentedLayoutPlan) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.wrap != b.wrap || len(a.minWidths) != len(b.minWidths) {
		return false
	}
	for i := range a.minWidths {
		if math.Abs(float64(a.minWidths[i]-b.minWidths[i])) > 0.5 {
			return false
		}
	}
	return true
}

func segmentedItemMetrics(tok theme.Tokens, size theme.ControlSize) (padding, fontSize float32) {
	switch size {
	case theme.ControlMini:
		return 4, tok.Typography.Caption
	case theme.ControlCompact:
		return 5, tok.Typography.Caption
	case theme.ControlSmall:
		return 8, tok.Typography.Caption
	case theme.ControlLarge:
		return 16, tok.Typography.Body
	default:
		return theme.SpaceControl, tok.Typography.Body
	}
}

func segmentedItemPadY(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlCompact:
		return 2
	case theme.ControlMini:
		return 1
	default:
		return theme.SpaceMicro
	}
}

func segmentedMenuTriggerWidth(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlMini:
		return 16
	case theme.ControlCompact:
		return 18
	case theme.ControlSmall:
		return 20
	case theme.ControlLarge:
		return 28
	default:
		return 24
	}
}

func segmentedMenuLeadPad(iconOnly bool, padding, padY float32) float32 {
	if iconOnly {
		return padY
	}
	return max(padding, 6)
}

func segmentedMenuMinWidth(st *segmentedMeasureStyle) float32 {
	if st == nil {
		return segmentedMenuContentGap + segmentedMenuTriggerWidth(theme.ControlMedium)
	}
	return segmentedMenuLeadPad(st.iconOnly, st.padding, st.padY) +
		segmentedMenuContentGap +
		segmentedMenuTriggerWidth(st.size)
}

func segmentedPinnedWidth(option SegmentOption, vertical, block bool) float32 {
	if option.Width > 0 && !vertical && !block {
		return option.Width
	}
	return 0
}

func segmentedEffectivePinnedWidth(option SegmentOption, st *segmentedMeasureStyle) float32 {
	if st == nil {
		return 0
	}
	w := segmentedPinnedWidth(option, st.vertical, st.block)
	if w <= 0 {
		return 0
	}
	if option.hasMenu() {
		return max(w, segmentedMenuMinWidth(st))
	}
	return w
}

func computeSegmentedMetrics(c *ui.Context, style *segmentedMeasureStyle, input *measureInput) *segmentedMetrics {
	if style == nil || input == nil || len(input.items) == 0 {
		return &segmentedMetrics{}
	}
	items := input.items
	n := len(items)
	wordWidths := make([]float32, n)
	naturalWidths := make([]float32, n)
	pad := style.padding
	if style.iconOnly {
		pad = style.padY
	}
	fontAttr := s.Of(
		s.Font(style.font.family),
		s.FontSize(style.font.size),
		s.FontWeight(segmentedFontWeight),
	)
	needNatural := !style.block
	var maxW float32
	for i, item := range items {
		if style.vertical {
			continue
		}
		if item.fixedWidth > 0 {
			wordWidths[i] = item.fixedWidth
			naturalWidths[i] = item.fixedWidth
			maxW = max(maxW, item.fixedWidth)
			continue
		}
		horizChrome := 2 * pad
		if item.hasMenu {
			horizChrome = segmentedMenuMinWidth(style)
		}
		if style.iconOnly && item.hasIcon {
			w := style.iconSize + horizChrome
			naturalWidths[i] = w
			if style.block {
				wordWidths[i] = w
				maxW = max(maxW, w)
			}
			continue
		}
		if item.label == "" {
			natW := horizChrome
			if item.hasIcon {
				natW += style.iconSize + theme.SpaceInline
			}
			naturalWidths[i] = natW
			if style.block {
				wordWidths[i] = natW
				maxW = max(maxW, natW)
			}
			continue
		}
		if needNatural {
			fullW := c.ShapeText(item.label, fontAttr, 0).Width
			natW := fullW + horizChrome
			if item.hasIcon {
				natW += style.iconSize + theme.SpaceInline
			}
			naturalWidths[i] = natW
		}
		if style.block || (style.iconOnly && !item.hasIcon) {
			wordW := segmentedWidestUnit(c, fontAttr, item.label)
			if wordW <= 0 {
				continue
			}
			minW := float32(math.Ceil(float64(wordW))) + 1 + horizChrome
			if item.hasIcon {
				minW += style.iconSize + theme.SpaceInline
			}
			wordWidths[i] = minW
			maxW = max(maxW, minW)
		}
	}
	return &segmentedMetrics{
		items:         items,
		wordWidths:    wordWidths,
		naturalWidths: naturalWidths,
		maxWordWidth:  maxW,
	}
}

func (m *segmentedMetrics) naturalTrackWidth(o segmentedPlanOptions) float32 {
	if m == nil {
		return 0
	}
	n := len(m.naturalWidths)
	if o.vertical || n == 0 {
		return 0
	}
	var sum float32
	for i, w := range m.naturalWidths {
		effMin := segmentedPlannedWidthAt(m.wordWidths, m.maxWordWidth, m.items, i, 0, o)
		sum += max(w, effMin)
	}
	if n > 1 {
		sum += segmentedTrackGap * float32(n-1)
	}
	return sum
}

func (m *segmentedMetrics) shouldWrap(availW float32, o segmentedPlanOptions) bool {
	if o.vertical {
		return false
	}
	if o.block {
		return true
	}
	if availW <= 0 {
		return false
	}
	// Only enable flex wrapping when the observed track is genuinely narrower
	// than the natural single-line width of all items. Auto-sized tracks add
	// and subtract outer padding in float32, which can lose 1 ULP across
	// power-of-two boundaries (e.g. 64 DIP) and trigger a spurious wrap.
	return availW+0.5 < m.naturalTrackWidth(o)
}

func (m *segmentedMetrics) plan(availW float32, o segmentedPlanOptions) *segmentedLayoutPlan {
	if m == nil {
		return &segmentedLayoutPlan{wrap: o.block && !o.vertical}
	}
	n := len(m.wordWidths)
	if n == 0 {
		return &segmentedLayoutPlan{wrap: m.shouldWrap(availW, o)}
	}
	planned := make([]float32, n)
	for i := range n {
		planned[i] = segmentedPlannedWidthAt(m.wordWidths, m.maxWordWidth, m.items, i, availW, o)
	}
	return &segmentedLayoutPlan{
		wrap:      m.shouldWrap(availW, o),
		minWidths: planned,
	}
}

// segmentedPlannedWidthAt computes the MinWidth for item i given the track's
// observed available width so selection motion and layout stay aligned while
// preventing narrow-container overflow and preserving equal-width Block tracks.
func segmentedPlannedWidthAt(wordWidths []float32, maxWord float32, items []segmentedMinWidthItem, i int, availW float32, o segmentedPlanOptions) float32 {
	if o.vertical {
		return 0
	}
	if o.block {
		if availW <= 0 {
			return 0
		}
		floor := float32(0)
		if o.iconOnly {
			floor = o.size.Height()
		} else if o.round {
			floor = o.size.Height() + 8
		} else if i < len(items) && items[i].label != "" {
			floor = o.size.Height()
		}
		uniform := max(maxWord, floor)
		equalW := (availW - float32(len(wordWidths)-1)*segmentedTrackGap) / float32(len(wordWidths))
		if uniform <= equalW || uniform > availW {
			return 0
		}
		return uniform
	}
	if o.iconOnly {
		want := o.size.Height()
		if i < len(items) && !items[i].hasIcon && wordWidths[i] > want {
			want = wordWidths[i]
		}
		if availW > 0 && want > availW {
			return availW
		}
		return want
	}
	floor := float32(0)
	if o.round {
		floor = o.size.Height() + 8
	} else if i < len(items) && items[i].label != "" {
		floor = o.size.Height()
	}
	// Natural-width horizontal items use NoShrink so words stay intact on wide
	// tracks without forcing an explicit MinWidth that would defeat
	// MaxWidth(Percent(100)) in narrow containers. Round items enforce
	// Height+8 and non-vertical labeled items enforce Height as a minimum
	// floor, both capped to the observed track width.
	if floor > 0 && availW > 0 && floor > availW {
		return 0
	}
	return floor
}

// segmentedWidestUnit measures the widest indivisible text unit in label so
// Latin words stay intact on wide viewports while CJK phrases still wrap
// naturally across characters in narrow containers.
func segmentedWidestUnit(c *ui.Context, fontAttr s.Attr, label string) float32 {
	var widest float32
	measure := func(token string) {
		if token == "" {
			return
		}
		w := c.ShapeText(token, fontAttr, 0).Width
		widest = max(widest, w)
	}
	start := -1
	for i, r := range label {
		if unicode.IsSpace(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			continue
		}
		if isBreakableIdeograph(r) {
			if start >= 0 {
				measure(label[start:i])
				start = -1
			}
			measure(label[i : i+utf8.RuneLen(r)])
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		measure(label[start:])
	}
	return widest
}

func isBreakableIdeograph(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		unicode.Is(unicode.Hangul, r)
}
