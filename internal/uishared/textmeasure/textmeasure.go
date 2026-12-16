// Package textmeasure caches single-line text widths measured through MyGo.
package textmeasure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DefaultCap is the default maximum number of entries retained by a Table
// before it clears and refills.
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
	if k.Size > 0 {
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
	if k.Tracking != 0 {
		attrs[n] = s.LetterSpacing(k.Tracking)
		n++
	}
	return s.Of(attrs[:n]...)
}

// span converts k into a MyGo rich-text span.
func (k Key) span() ui.Span {
	return ui.Span{
		Text:  k.Text,
		Style: k.Attr(),
	}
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

func (k Key) hasNaN() bool {
	return k.Size != k.Size || k.Tracking != k.Tracking
}

func (e envKey) hasNaN() bool {
	return e.zoom != e.zoom || e.fontSize != e.fontSize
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
	if eff.Size == 0 {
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

// measureCurrent returns the intrinsic single-line width of key in the current window,
// reusing the cached width when key and the typography environment are unchanged.
func (m *Single) measureCurrent(key Key) float32 {
	return m.MeasureIn(ui.Current(), key)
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
	if eff.hasNaN() || env.hasNaN() {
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

// reset discards the cached measurement.
func (m *Single) reset() {
	if m == nil {
		return
	}
	*m = Single{}
}

// Table caches single-line measured widths in a bounded map. When the table
// reaches its capacity (Cap if positive, otherwise DefaultCap) or when the
// window typography environment changes, it clears before inserting new keys.
// Its zero value is ready to use on the UI thread.
type Table struct {
	// Cap sets the maximum number of cached entries before clearing.
	// Non-positive values use DefaultCap.
	Cap int

	hasEnv  bool
	env     envKey
	entries map[Key]float32
}

func (t *Table) limit() int {
	if t != nil && t.Cap > 0 {
		return t.Cap
	}
	return DefaultCap
}

// Measure returns the intrinsic single-line width of key in the current window,
// caching up to the table's capacity for the current typography environment.
func (t *Table) Measure(key Key) float32 {
	return t.MeasureIn(ui.Current(), key)
}

// MeasureIn returns the intrinsic single-line width of key in c, caching up to
// the table's capacity for the current window typography environment.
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
	if eff.hasNaN() || env.hasNaN() {
		return fn(c, eff)
	}
	limit := t.limit()
	if !t.hasEnv || t.env != env {
		t.env = env
		t.hasEnv = true
		clear(t.entries)
	} else if len(t.entries) > limit {
		clear(t.entries)
	} else if w, ok := t.entries[eff]; ok {
		return w
	}
	if t.entries == nil {
		t.entries = make(map[Key]float32, min(limit, 32))
	} else if len(t.entries) >= limit {
		clear(t.entries)
	}
	w := fn(c, eff)
	t.entries[eff] = w
	return w
}

// Clear removes all cached measurements while retaining map capacity for reuse.
func (t *Table) Clear() {
	if t == nil {
		return
	}
	clear(t.entries)
	t.hasEnv = false
	t.env = envKey{}
}

// lenEntries reports the number of currently cached measurements.
func (t *Table) lenEntries() int {
	if t == nil {
		return 0
	}
	return len(t.entries)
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
