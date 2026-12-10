// Package textmeasure caches single-line text widths measured through MyGo.
package textmeasure

import "github.com/egoist/mygo/ui"

// DefaultCap is the default maximum number of entries retained by a Table
// before it clears and refills.
const DefaultCap = 256

// Key identifies a single-line text measurement string and typography style.
type Key struct {
	Text     string
	Font     string
	Size     float32
	Weight   int
	Italic   bool
	Features string
	Tracking float32
	Lang     string
}

// Span converts k into the MyGo rich-text span passed to Context.MeasureText.
func (k Key) Span() ui.Span {
	return ui.Span{
		Text:          k.Text,
		Font:          k.Font,
		Size:          k.Size,
		Weight:        k.Weight,
		Italic:        k.Italic,
		Features:      k.Features,
		LetterSpacing: k.Tracking,
		Lang:          k.Lang,
	}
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

func contextEnv(c *ui.Context) envKey {
	env := envKey{
		locale: c.Locale(),
		zoom:   c.Zoom(),
	}
	if t := c.Theme(); t != nil {
		env.font = t.Font
		env.fontSize = t.FontSize
	}
	return env
}

func measureContext(c *ui.Context, key Key) float32 {
	w, _ := c.MeasureText(0, key.Span())
	return w
}

// Single caches the most recent measured width in an inline struct with no map
// allocation. Its zero value is ready to use on the UI thread.
type Single struct {
	valid bool
	env   envKey
	key   Key
	width float32
}

// Measure returns the intrinsic single-line width of key in c, reusing the
// cached width when key and the window typography environment are unchanged.
func (s *Single) Measure(c *ui.Context, key Key) float32 {
	return s.measure(c, key, measureContext)
}

func (s *Single) measure(c *ui.Context, key Key, fn func(*ui.Context, Key) float32) float32 {
	if c == nil {
		return 0
	}
	if s == nil {
		return fn(c, key)
	}
	env := contextEnv(c)
	if key.hasNaN() || env.hasNaN() {
		return fn(c, key)
	}
	if s.valid && s.env == env && s.key == key {
		return s.width
	}
	w := fn(c, key)
	s.valid = true
	s.env = env
	s.key = key
	s.width = w
	return w
}

// Reset discards the cached measurement.
func (s *Single) Reset() {
	if s == nil {
		return
	}
	*s = Single{}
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

// Measure returns the intrinsic single-line width of key in c, caching up to
// the table's capacity for the current window typography environment.
func (t *Table) Measure(c *ui.Context, key Key) float32 {
	return t.measure(c, key, measureContext)
}

func (t *Table) measure(c *ui.Context, key Key, fn func(*ui.Context, Key) float32) float32 {
	if c == nil {
		return 0
	}
	if t == nil {
		return fn(c, key)
	}
	env := contextEnv(c)
	if key.hasNaN() || env.hasNaN() {
		return fn(c, key)
	}
	limit := t.limit()
	if !t.hasEnv || t.env != env {
		t.env = env
		t.hasEnv = true
		clear(t.entries)
	} else if len(t.entries) > limit {
		clear(t.entries)
	} else if w, ok := t.entries[key]; ok {
		return w
	}
	if t.entries == nil {
		t.entries = make(map[Key]float32, min(limit, 32))
	} else if len(t.entries) >= limit {
		clear(t.entries)
	}
	w := fn(c, key)
	t.entries[key] = w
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

// Len reports the number of currently cached measurements.
func (t *Table) Len() int {
	if t == nil {
		return 0
	}
	return len(t.entries)
}
