// Package textmeasure caches single-line text widths measured through MyGo.
package textmeasure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// DefaultCap is the default entry limit per generation of a Table.
const DefaultCap = 256

// Key identifies a single-line text measurement string and typography style.
type Key struct {
	Text     string
	Font     string
	Size     float32
	Weight   s.Weight
	Italic   bool
	Features string
	Tracking float32
}

// Attr converts k's typography fields into a style.Attr suitable for
// Context.ShapeText and ui.Span.Style.
func (k Key) Attr() s.Attr {
	var attrs [6]s.Attr
	n := 0
	if k.Font != "" {
		attrs[n] = s.Font(k.Font)
		n++
	}
	if kernelbase.PosFinite32(k.Size) {
		attrs[n] = s.FontSize(k.Size)
		n++
	}
	if k.Weight > 0 {
		attrs[n] = s.FontWeight(k.Weight)
		n++
	}
	if k.Italic {
		attrs[n] = s.Italic(true)
		n++
	}
	if k.Features != "" {
		attrs[n] = s.FontFeatures(k.Features)
		n++
	}
	if k.Tracking != 0 && kernelbase.IsFinite32(k.Tracking) {
		attrs[n] = s.LetterSpacing(k.Tracking)
		n++
	}
	return s.Of(attrs[:n]...)
}

// MeasureWidth shapes key once in the current window and returns its intrinsic
// single-line width without caching, honoring the active theme subtree's font
// and size when key omits them.
func MeasureWidth(key Key) float32 {
	c := ui.Current()
	_, eff := resolveMeasurement(c, key)
	return measureContext(c, eff)
}

type envKey struct {
	locale   string
	zoom     float32
	font     string
	fontSize float32
}

func (k Key) nonFinite() bool {
	return !kernelbase.IsFinite32(k.Size) || !kernelbase.IsFinite32(k.Tracking)
}

func (e envKey) nonFinite() bool {
	return !kernelbase.IsFinite32(e.zoom) || !kernelbase.IsFinite32(e.fontSize)
}

func resolveMeasurement(c *ui.Context, key Key) (envKey, Key) {
	if c == nil {
		return envKey{}, key
	}
	env := envKey{
		locale: c.Locale(),
		zoom:   c.Zoom(),
	}
	if t := c.Theme(); t != nil {
		env.font = t.Font
		env.fontSize = t.FontSize
	}
	eff := key
	if eff.Font == "" {
		eff.Font = env.font
	}
	if eff.Size == 0 || !kernelbase.IsFinite32(eff.Size) {
		eff.Size = env.fontSize
	}
	return env, eff
}

func measureContext(c *ui.Context, key Key) float32 {
	if c == nil {
		return 0
	}
	layout := c.ShapeText(key.Text, key.Attr(), 0)
	if layout == nil {
		return 0
	}
	return layout.Width
}

// Single caches the most recent measured width in an inline struct with no map
// allocation. Its zero value is ready to use on the UI thread.
type Single struct {
	valid bool
	env   envKey
	key   Key
	width float32
}

// MeasureIn returns the intrinsic single-line width of key in c, reusing the
// cached width when key and the window typography environment are unchanged.
func (m *Single) MeasureIn(c *ui.Context, key Key) float32 {
	return m.measure(c, key, measureContext)
}

func (m *Single) measure(c *ui.Context, key Key, fn func(*ui.Context, Key) float32) float32 {
	if c == nil {
		return 0
	}
	env, eff := resolveMeasurement(c, key)
	if m == nil {
		return fn(c, eff)
	}
	if key.nonFinite() || env.nonFinite() {
		return fn(c, eff)
	}
	if m.valid && m.env == env && m.key == eff {
		return m.width
	}
	w := fn(c, eff)
	m.valid = true
	m.env = env
	m.key = eff
	m.width = w
	return w
}

// Table caches single-line widths in two generations. A full generation
// becomes the previous one on the next insertion. Hits in the previous
// generation are promoted to the current one. A change to the window's
// typography environment invalidates both generations.
// Its zero value is ready to use on the UI thread. A Table must not be
// copied after first use because copies share maps but track environments separately.
type Table struct {
	// Cap limits each generation. The table holds at most twice this many entries.
	// Non-positive values use DefaultCap.
	Cap int

	env               envKey
	entries, previous map[Key]float32
}

func (t *Table) limit() int {
	if t != nil && t.Cap > 0 {
		return t.Cap
	}
	return DefaultCap
}

// Measure returns the cached or newly measured width of key in the current window.
func (t *Table) Measure(key Key) float32 {
	return t.MeasureIn(ui.Current(), key)
}

// MeasureIn returns the cached or newly measured width of key in c.
func (t *Table) MeasureIn(c *ui.Context, key Key) float32 {
	return t.measure(c, key, measureContext)
}

func (t *Table) measure(c *ui.Context, key Key, fn func(*ui.Context, Key) float32) float32 {
	if c == nil {
		return 0
	}
	env, eff := resolveMeasurement(c, key)
	if t == nil {
		return fn(c, eff)
	}
	if key.nonFinite() || env.nonFinite() {
		return fn(c, eff)
	}
	limit := t.limit()
	if t.env != env || len(t.entries) > limit || len(t.previous) > limit {
		t.Clear()
		t.env = env
	} else if w, ok := t.entries[eff]; ok {
		return w
	}
	// Look up the width before rotating: the key being promoted may be
	// the last one needed from the generation we are about to recycle.
	w, ok := t.previous[eff]
	if !ok {
		w = fn(c, eff)
	}
	if len(t.entries) == limit {
		t.entries, t.previous = t.previous, t.entries
		clear(t.entries)
	}
	if t.entries == nil {
		t.entries = make(map[Key]float32, min(limit, 32))
	}
	t.entries[eff] = w
	return w
}

// Clear removes all cached measurements while retaining map capacity for reuse.
func (t *Table) Clear() {
	if t == nil {
		return
	}
	clear(t.entries)
	clear(t.previous)
	t.env = envKey{}
}

// WidthIn measures styled text, using the supplied cache when present.
func WidthIn(c *ui.Context, mt *Table, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	key := Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}
	return mt.MeasureIn(c, key)
}
