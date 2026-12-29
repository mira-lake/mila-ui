package table

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type valueBarMeasureEnv struct {
	font    string
	size    float32
	locale  string
	zoom    float32
	textGen uint64
}

type readoutMeasureKey struct {
	env       valueBarMeasureEnv
	isUnknown bool
	isZero    bool
	unkText   string
	text      string
	unit      string
	valBits   uint64
	scaleBits uint64
}

type valueBarWidthSlot struct {
	unknown bool
	width   float32
	scale   float64
	env     valueBarMeasureEnv
}

type valueBarColumnWidth struct {
	sig           *ui.Signal[float32]
	slots         map[*valueBarWidthSlot]struct{}
	hasEnv        bool
	env           valueBarMeasureEnv
	scale         float64
	maxScaleCount int
	highWater     float32
	needsRescan   bool
	rescanPosted  bool
}

func newValueBarColumnWidth() *valueBarColumnWidth {
	return &valueBarColumnWidth{
		sig:   ui.NewSignal(float32(0)).OwnedWrite(),
		slots: make(map[*valueBarWidthSlot]struct{}, 8),
	}
}

func normalizeFiniteWidth(w float32) float32 {
	if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) || w <= 0 {
		return 0
	}
	return w
}

func normalizePositiveScale(scale float64) float64 {
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 {
		return 0
	}
	return scale
}

func (cw *valueBarColumnWidth) rescan() {
	var liveMax, measuredMax float32
	var liveMaxScale float64
	var maxScaleCount int
	for sl := range cw.slots {
		if sl.env != cw.env {
			continue
		}
		if sl.width > liveMax {
			liveMax = sl.width
		}
		if !sl.unknown {
			measuredMax = max(measuredMax, sl.width)
		}
		if sl.scale > liveMaxScale {
			liveMaxScale = sl.scale
			maxScaleCount = 1
		} else if sl.scale == liveMaxScale && liveMaxScale > 0 {
			maxScaleCount++
		}
	}
	// Unknown labels participate in alignment only while they are present.
	if liveMaxScale == 0 || liveMaxScale != cw.scale {
		cw.scale = liveMaxScale
		cw.highWater = 0
	}
	cw.highWater = max(cw.highWater, measuredMax)
	cw.maxScaleCount = maxScaleCount
	cw.needsRescan = false
	next := max(liveMax, cw.highWater)
	if cw.sig.Peek() != next {
		cw.sig.Set(next)
	}
}

func (cw *valueBarColumnWidth) update(slot *valueBarWidthSlot, width float32, scale float64, unknown bool, env valueBarMeasureEnv) {
	if cw == nil || slot == nil {
		return
	}
	nextW := normalizeFiniteWidth(width)
	nextScale := normalizePositiveScale(scale)
	_, existed := cw.slots[slot]
	oldScale := slot.scale
	oldEnv := slot.env
	lostWidest := existed && oldEnv == cw.env && slot.width >= cw.sig.Peek() && nextW < slot.width && (slot.unknown || cw.scale == 0)
	slot.unknown = unknown
	slot.width = nextW
	slot.scale = nextScale
	slot.env = env
	cw.slots[slot] = struct{}{}

	if !cw.hasEnv || cw.env != env {
		cw.env = env
		cw.hasEnv = true
		cw.highWater = 0
		cw.scale = 0
		cw.maxScaleCount = 0
		cw.rescan()
		return
	}
	if cw.needsRescan || lostWidest {
		cw.rescan()
		return
	}

	// Fast O(1) path when the column's active max scale is unchanged.
	if nextScale > cw.scale {
		cw.rescan()
		return
	}
	if existed && oldEnv == cw.env && oldScale == cw.scale && cw.scale > 0 && nextScale < cw.scale {
		cw.maxScaleCount--
		if cw.maxScaleCount <= 0 {
			cw.rescan()
			return
		}
	} else if nextScale == cw.scale && cw.scale > 0 && (!existed || oldEnv != cw.env || oldScale != cw.scale) {
		cw.maxScaleCount++
	}

	if !unknown {
		cw.highWater = max(cw.highWater, nextW)
	}
	if nextW > cw.sig.Peek() {
		cw.sig.Set(nextW)
	}
}

func (cw *valueBarColumnWidth) remove(c *ui.Context, slot *valueBarWidthSlot) {
	if cw == nil || slot == nil {
		return
	}
	if _, existed := cw.slots[slot]; !existed {
		return
	}
	wasMaxScale := cw.hasEnv && slot.env == cw.env && cw.scale > 0 && slot.scale == cw.scale
	wasWidest := cw.hasEnv && slot.env == cw.env && (cw.scale == 0 || slot.unknown) && slot.width >= cw.sig.Peek()
	delete(cw.slots, slot)
	if len(cw.slots) == 0 {
		cw.highWater = 0
		cw.scale = 0
		cw.maxScaleCount = 0
		cw.hasEnv = false
		cw.needsRescan = false
		return
	}
	if wasMaxScale && cw.maxScaleCount > 0 {
		cw.maxScaleCount--
		if cw.maxScaleCount == 0 {
			cw.needsRescan = true
		}
	}
	if wasWidest {
		cw.needsRescan = true
	}
	if cw.needsRescan && c != nil && !cw.rescanPosted {
		cw.rescanPosted = true
		c.Post(func() {
			cw.rescanPosted = false
			if cw.needsRescan && len(cw.slots) > 0 {
				cw.rescan()
			}
		})
	}
}

// valueBarWidthRegistry lazily allocates one readout-width coordinator per
// stable column ID for a mounted Table instance. Tables without ValueBarCell
// cells leave byCol nil with zero allocation overhead.
type valueBarWidthRegistry struct {
	byCol map[string]*valueBarColumnWidth
}

func (r *valueBarWidthRegistry) column(colID string) *valueBarColumnWidth {
	if r == nil || colID == "" {
		return nil
	}
	if r.byCol == nil {
		r.byCol = make(map[string]*valueBarColumnWidth, 4)
	}
	cw := r.byCol[colID]
	if cw == nil {
		cw = newValueBarColumnWidth()
		r.byCol[colID] = cw
	}
	return cw
}

func floatSource(value any) (func() float64, bool, float64) {
	return readers.Float64(value)
}

func canonicalFloat64Bits(v float64) uint64 {
	if math.IsNaN(v) {
		return 0x7ff8000000000001
	}
	return math.Float64bits(v)
}

func readFloat64(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return fn()
}

func peekFloat64(fn func() float64) float64 {
	if fn == nil {
		return 0
	}
	return ui.Untrack(fn)
}

func resolveValueBarFont(tok *theme.Tokens) string {
	if tok != nil && tok.Native != nil && tok.Native.Font != "" {
		return tok.Native.Font
	}
	return ""
}

func watchValueBarFont(c *ui.Context, content ui.Element, fontGen *ui.Signal[uint64]) {
	// Font registration changes the text system without notifying bindings.
	// Observe the whole row even when the bar lane has collapsed.
	fontPostQueued := false
	content.Draw(func(*ui.Painter, ui.Rect) {
		if fontPostQueued || valueBarTextGeneration(c) == fontGen.Peek() {
			return
		}
		fontPostQueued = true
		c.Post(func() {
			fontPostQueued = false
			if content.Valid() {
				fontGen.Set(valueBarTextGeneration(c))
			}
		})
	})
}

func valueBarTextGeneration(c *ui.Context) uint64 {
	if sys := c.TextSystem(); sys != nil {
		return sys.Generation() + sys.FontGeneration()
	}
	return 0
}

func sampleValueBarMeasureEnv(tok *theme.Tokens, locale string, zoom float32, textGen uint64) valueBarMeasureEnv {
	var size float32 = 14
	if tok != nil && tok.Typography.Body > 0 {
		size = tok.Typography.Body
	}
	return valueBarMeasureEnv{
		font:    resolveValueBarFont(tok),
		size:    size,
		locale:  locale,
		zoom:    zoom,
		textGen: textGen,
	}
}

func measureValueBarTextWidth(c *ui.Context, text, font string, size float32, weight s.Weight) float32 {
	if text == "" || c == nil {
		return 0
	}
	attrs := s.Of(
		s.FontSize(size),
		s.FontWeight(weight),
		s.FontFeatures("tnum"),
		s.SingleLine(true),
	)
	if font != "" {
		attrs = s.Of(s.Font(font), attrs)
	}
	lay := c.ShapeText(text, attrs, 0)
	if lay == nil || !(lay.Width > 0) {
		return 0
	}
	return float32(math.Ceil(float64(lay.Width)))
}

func combineReadoutWidth(textW, unitW float32) float32 {
	if textW > 0 && unitW > 0 {
		return textW + theme.SpaceMicro + unitW
	}
	return textW + unitW
}

func measureValueBarReadoutWidth(
	c *ui.Context,
	env valueBarMeasureEnv,
	plan tablecore.ValueBarPlan,
	val, scale float64,
	text, unit string,
) float32 {
	if plan.IsUnknown {
		return measureValueBarTextWidth(c, plan.UnknownText, env.font, env.size, s.Regular)
	}
	weight := s.Medium
	if plan.IsZero {
		weight = s.Regular
	}
	textW := measureValueBarTextWidth(c, text, env.font, env.size, weight)
	var unitW float32
	if unit != "" {
		unitW = measureValueBarTextWidth(c, unit, env.font, env.size, s.Regular)
	}
	width := combineReadoutWidth(textW, unitW)
	if scaleText, ok := tablecore.FormatValueBarScaleText(text, val, scale); ok {
		scaleW := measureValueBarTextWidth(c, scaleText, env.font, env.size, s.Medium)
		if projected := combineReadoutWidth(scaleW, unitW); projected > width {
			width = projected
		}
	}
	return width
}
