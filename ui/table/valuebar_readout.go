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
	width float32
	scale float64
	env   valueBarMeasureEnv
}

type valueBarColumnWidth struct {
	sig       *ui.Signal[float32]
	slots     map[*valueBarWidthSlot]struct{}
	hasEnv    bool
	env       valueBarMeasureEnv
	scale     float64
	highWater float32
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

func (cw *valueBarColumnWidth) update(slot *valueBarWidthSlot, width float32, scale float64, env valueBarMeasureEnv) {
	if cw == nil || slot == nil {
		return
	}
	slot.width = normalizeFiniteWidth(width)
	slot.scale = normalizePositiveScale(scale)
	slot.env = env
	cw.slots[slot] = struct{}{}

	if !cw.hasEnv || cw.env != env {
		cw.env = env
		cw.hasEnv = true
		cw.highWater = 0
		cw.scale = 0
	}

	var liveMax float32
	var liveMaxScale float64
	for sl := range cw.slots {
		if sl.env != cw.env {
			continue
		}
		if sl.width > liveMax {
			liveMax = sl.width
		}
		if sl.scale > liveMaxScale {
			liveMaxScale = sl.scale
		}
	}

	if liveMaxScale == 0 || liveMaxScale != cw.scale {
		cw.scale = liveMaxScale
		cw.highWater = liveMax
	} else if liveMax > cw.highWater {
		cw.highWater = liveMax
	}

	next := max(liveMax, cw.highWater)
	if cw.sig.Peek() != next {
		cw.sig.Set(next)
	}
}

func (cw *valueBarColumnWidth) remove(slot *valueBarWidthSlot) {
	if cw == nil || slot == nil {
		return
	}
	delete(cw.slots, slot)
	if len(cw.slots) == 0 {
		cw.highWater = 0
		cw.scale = 0
		cw.hasEnv = false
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

func sampleValueBarMeasureEnv(c *ui.Context, tok *theme.Tokens, locale string, zoom float32) valueBarMeasureEnv {
	var textGen uint64
	if c != nil {
		if sys := c.TextSystem(); sys != nil {
			textGen = sys.Generation()
		}
	}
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
