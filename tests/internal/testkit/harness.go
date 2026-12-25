// Package testkit provides a MyGo 1.0 test harness for Mila UI tests.
package testkit

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultWidth       float32 = 800
	defaultHeight      float32 = 600
	defaultSettleLimit         = 5 * time.Second
	frameStep                  = 16 * time.Millisecond
)

// Config configures a Harness constructed by New.
type Config struct {
	Width             float32
	Height            float32
	Mode              theme.AppearanceMode
	AppearanceOptions theme.AppearanceOptions
	UseOptions        bool
	NoTheme           bool
	Preferences       ui.Preferences
	ReduceMotion      bool
	reduceMotionSet   bool
	HighContrast      bool
	Now               time.Time
	AllowIssues       bool
}

// Option customizes Harness construction in New.
type Option func(*Config)

// WithSize sets the tester viewport dimensions in DIPs.
func WithSize(width, height float32) Option {
	return func(c *Config) {
		c.Width = width
		c.Height = height
	}
}

// WithMode sets the initial adopted appearance mode (Light, Dark, or Black).
func WithMode(mode theme.AppearanceMode) Option {
	return func(c *Config) {
		c.Mode = mode
	}
}

// WithAppearanceOptions adopts full theme.AppearanceOptions instead of a
// bare AppearanceMode signal. Platform accessibility preferences remain
// controlled independently by WithPreferences and WithHighContrast.
func WithAppearanceOptions(opts theme.AppearanceOptions) Option {
	return func(c *Config) {
		c.AppearanceOptions = opts
		c.UseOptions = true
		c.Mode = opts.Mode
	}
}

// WithoutTheme skips automatic theme.Adopt so tests can verify unadopted
// windows or drive custom theme setup directly inside view.
func WithoutTheme() Option {
	return func(c *Config) {
		c.NoTheme = true
	}
}

// WithPreferences sets the initial desktop accessibility preferences.
func WithPreferences(prefs ui.Preferences) Option {
	return func(c *Config) {
		c.Preferences = prefs
	}
}

// WithAlwaysShowScrollbars keeps overlay scrollbar hold timers and fade
// frames out of component motion measurements.
func WithAlwaysShowScrollbars() Option {
	return func(c *Config) {
		c.Preferences.AlwaysShowScrollbars = true
	}
}

// WithReduceMotion sets the initial ReduceMotion preference.
func WithReduceMotion(on bool) Option {
	return func(c *Config) {
		c.ReduceMotion = on
		c.reduceMotionSet = true
	}
}

// WithHighContrast sets the initial HighContrast preference.
func WithHighContrast(on bool) Option {
	return func(c *Config) {
		c.HighContrast = on
	}
}

// WithNow pins the tester clock to at from Frame 1.
func WithNow(at time.Time) Option {
	return func(c *Config) {
		c.Now = at
	}
}

// AllowIssues disables the automatic reactivity hygiene assertions on cleanup.
// Use only in negative tests that deliberately trigger Untracked, OwnedWrites,
// StaticEffects, StoreWrites, or DisposedMemos diagnostics.
func AllowIssues() Option {
	return func(c *Config) {
		c.AllowIssues = true
	}
}

// Zero caps a Budget counter at 0 operations.
var Zero = AtMost(0)

// AtMost returns a pointer to n for setting an upper bound in Budget.
func AtMost(n int) *int {
	v := n
	return &v
}

// Budget caps incremental work allowed during AssertBudget. Nil fields are not
// checked; use Zero or AtMost(n) to enforce an upper bound. Remakes counts
// non-mount Dynamic/DynamicOn remake runs (summing r.Runs where r.Remade()).
type Budget struct {
	Made     *int
	Measured *int
	Arranged *int
	Shaped   *int
	Painted  *int
	Bindings *int
	Restyled *int
	Remakes  *int
}

// Harness wraps ui.Tester with parallel turn serialization, zero-flicker
// theme adoption, motion settling, incremental work budgets, strict lookup
// helpers, and automatic reactivity hygiene checks on cleanup.
type Harness struct {
	*ui.Tester
	ctx         *ui.Context
	t           testing.TB
	mode        *ui.Signal[theme.AppearanceMode]
	opts        *ui.Signal[theme.AppearanceOptions]
	tokens      *ui.Memo[*theme.Tokens]
	allowIssues bool
	closed      bool
}

func parseConfig(opts []Option) Config {
	cfg := Config{
		Width:  defaultWidth,
		Height: defaultHeight,
		Mode:   theme.AppearanceLight,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.Width <= 0 {
		cfg.Width = defaultWidth
	}
	if cfg.Height <= 0 {
		cfg.Height = defaultHeight
	}
	return cfg
}

// New constructs a MyGo 1.0 test harness for view. It acquires ui.TakeTurn(t)
// for safe parallel execution, adopts the configured theme before view runs so
// Frame 1 renders without flash, and registers t.Cleanup to verify zero
// reactivity issues and close the tester.
func New(t testing.TB, view func(), opts ...Option) *Harness {
	t.Helper()
	return newWithConfig(t, parseConfig(opts), view)
}

func newWithConfig(t testing.TB, cfg Config, view func()) *Harness {
	t.Helper()
	ui.TakeTurn(t)

	prefs := cfg.Preferences
	if cfg.HighContrast {
		prefs.HighContrast = true
	}
	if cfg.reduceMotionSet {
		prefs.ReduceMotion = cfg.ReduceMotion
	} else if cfg.ReduceMotion {
		prefs.ReduceMotion = true
	}

	h := &Harness{
		t:           t,
		allowIssues: cfg.AllowIssues,
	}
	if !cfg.NoTheme {
		if cfg.UseOptions {
			h.opts = ui.NewSignal(cfg.AppearanceOptions)
		} else {
			h.mode = ui.NewSignal(cfg.Mode)
		}
	}

	testerOpts := ui.TesterOptions{
		Preferences:  prefs,
		Dark:         cfg.Mode == theme.AppearanceDark || cfg.Mode == theme.AppearanceBlack,
		ReduceMotion: prefs.ReduceMotion,
		Now:          cfg.Now,
	}

	h.Tester = ui.NewTesterWith(func() {
		h.ctx = ui.Current()
		if !cfg.NoTheme {
			if cfg.UseOptions {
				h.tokens = theme.AdoptOptions(h.opts)
			} else {
				h.tokens = theme.Adopt(h.mode)
			}
		}
		if view != nil {
			view()
		}
	}, cfg.Width, cfg.Height, testerOpts)

	t.Cleanup(func() {
		h.finish()
	})
	return h
}

// NewCanvas constructs a Harness whose root is a fill-sized ui.Box container
// painted with the adopted theme's Surface.Canvas background (unless
// WithoutTheme is passed), mounting content as its children.
func NewCanvas(t testing.TB, content func(), opts ...Option) *Harness {
	t.Helper()
	cfg := parseConfig(opts)
	return newWithConfig(t, cfg, func() {
		attrs := []s.Attr{s.Size(s.Fill)}
		if !cfg.NoTheme {
			attrs = append(attrs, s.Background(theme.Color(func(tok *theme.Tokens) s.Color {
				return tok.Surface.Canvas
			})))
		}
		box := ui.Box().Style(attrs...)
		if content != nil {
			box.Children(content)
		}
	})
}

func (h *Harness) windowScale() float32 {
	if h.ctx == nil {
		return 1
	}
	if scale := h.ctx.Scale().Peek(); scale > 0 {
		return scale
	}
	return 1
}

func (h *Harness) windowSize() ui.Size {
	if h.ctx == nil {
		return ui.Size{Width: defaultWidth, Height: defaultHeight}
	}
	sz := h.ctx.Size().Peek()
	if sz.Width <= 0 || sz.Height <= 0 {
		return ui.Size{Width: defaultWidth, Height: defaultHeight}
	}
	z := ui.Untrack(h.ctx.Zoom)
	if z <= 0 {
		z = 1
	}
	return ui.Size{Width: sz.Width * z, Height: sz.Height * z}
}

func (h *Harness) finish() {
	if h.closed {
		return
	}
	h.closed = true
	if h.ctx != nil {
		// Tester text systems are pooled across tests and System.Reuse resets
		// language and atlases but not SetUIFamily. Restore the default UI
		// family before closing so overrides cannot leak into later tests.
		if sys := h.ctx.TextSystem(); sys != nil {
			sys.SetUIFamily("")
		}
	}
	h.Tester.Close()
	if !h.allowIssues {
		h.AssertClean()
	}
}

// AssertClean verifies that the tester has recorded zero reactivity hygiene
// violations (Untracked reads, OwnedWrites, StaticEffects, StoreWrites, and
// DisposedMemos).
func (h *Harness) AssertClean() {
	h.t.Helper()
	if got := h.Untracked(); len(got) > 0 {
		h.t.Errorf("testkit: %d untracked signal read(s): %v", len(got), got)
	}
	if got := h.OwnedWrites(); len(got) > 0 {
		h.t.Errorf("testkit: %d owned signal write(s): %v", len(got), got)
	}
	if got := h.StaticEffects(); len(got) > 0 {
		h.t.Errorf("testkit: %d static effect(s)/watch(es): %v", len(got), got)
	}
	if got := h.StoreWrites(); len(got) > 0 {
		h.t.Errorf("testkit: %d direct store write(s) outside Update: %v", len(got), got)
	}
	if got := h.DisposedMemos(); len(got) > 0 {
		h.t.Errorf("testkit: %d disposed memo issue(s): %v", len(got), got)
	}
}

// Tokens returns the adopted root *theme.Tokens memo, or nil when constructed
// with WithoutTheme.
func (h *Harness) Tokens() *ui.Memo[*theme.Tokens] {
	return h.tokens
}

// SetMode switches the adopted appearance mode at runtime and steps one frame.
func (h *Harness) SetMode(mode theme.AppearanceMode) {
	h.t.Helper()
	switch {
	case h.mode != nil:
		h.mode.Set(mode)
	case h.opts != nil:
		cur := h.opts.Peek()
		cur.Mode = mode
		h.opts.Set(cur)
	default:
		h.t.Fatal("testkit: SetMode called on a harness created with WithoutTheme")
	}
	h.Frame()
}

// SetAppearanceOptions replaces the adopted AppearanceOptions at runtime and
// steps one frame. Requires WithAppearanceOptions.
func (h *Harness) SetAppearanceOptions(opts theme.AppearanceOptions) {
	h.t.Helper()
	if h.opts == nil {
		h.t.Fatal("testkit: SetAppearanceOptions requires WithAppearanceOptions")
	}
	h.opts.Set(opts)
	h.Frame()
}

// Now returns the tester's current virtual clock time.
func (h *Harness) Now() time.Time {
	return h.ctx.Now()
}

// SettleFrames renders n consecutive frames.
func (h *Harness) SettleFrames(n int) {
	for range n {
		h.Frame()
	}
}

// SettleMotion advances the tester one 16ms frame at a time until Animating
// and FrameRequested both report false, measuring actual elapsed virtual clock
// time via h.Now(). Because Tester.Frame steps in 16ms ticks, if motion is
// still active when the next 16ms frame would exceed maxDuration, SettleMotion
// fails the test immediately. A non-positive maxDuration defaults to 5s.
func (h *Harness) SettleMotion(maxDuration time.Duration) time.Duration {
	h.t.Helper()
	if maxDuration <= 0 {
		maxDuration = defaultSettleLimit
	}
	start := h.Now()
	deadline := start.Add(maxDuration)
	for h.Animating() || h.FrameRequested() {
		now := h.Now()
		if now.Add(frameStep).After(deadline) {
			h.t.Fatalf("testkit: motion did not settle within %v (elapsed=%v animating=%t frameRequested=%t)",
				maxDuration, now.Sub(start), h.Animating(), h.FrameRequested())
		}
		h.Frame()
	}
	return h.Now().Sub(start)
}

// AssertBudget runs fn and checks incremental ui.Stats and Remake deltas
// against budget. It returns the measured ui.Stats delta.
func (h *Harness) AssertBudget(name string, budget Budget, fn func()) ui.Stats {
	h.t.Helper()
	before := h.Stats()
	beforeRemakes := len(h.Remakes())
	if fn != nil {
		fn()
	}
	after := h.Stats()
	delta := ui.Stats{
		Frames:   after.Frames - before.Frames,
		Made:     after.Made - before.Made,
		Measured: after.Measured - before.Measured,
		Arranged: after.Arranged - before.Arranged,
		Shaped:   after.Shaped - before.Shaped,
		Painted:  after.Painted - before.Painted,
		Reused:   after.Reused - before.Reused,
		Moved:    after.Moved - before.Moved,
		Bindings: after.Bindings - before.Bindings,
		Restyled: after.Restyled - before.Restyled,
		Layers:   after.Layers - before.Layers,
	}
	check := func(field string, got int, limit *int) {
		if limit != nil && got > *limit {
			h.t.Errorf("testkit: budget %q exceeded %s: got %d, max %d", name, field, got, *limit)
		}
	}
	check("Made", delta.Made, budget.Made)
	check("Measured", delta.Measured, budget.Measured)
	check("Arranged", delta.Arranged, budget.Arranged)
	check("Shaped", delta.Shaped, budget.Shaped)
	check("Painted", delta.Painted, budget.Painted)
	check("Bindings", delta.Bindings, budget.Bindings)
	check("Restyled", delta.Restyled, budget.Restyled)
	if budget.Remakes != nil {
		var remade []ui.Remake
		remakeRuns := 0
		for _, r := range h.Remakes()[beforeRemakes:] {
			if r.Remade() {
				remade = append(remade, r)
				remakeRuns += max(r.Runs, 1)
			}
		}
		if remakeRuns > *budget.Remakes {
			h.t.Errorf("testkit: budget %q exceeded Remakes: got %d, max %d (%+v)", name, remakeRuns, *budget.Remakes, remade)
		}
	}
	return delta
}

// MustClick clicks the element named label or fails the test immediately.
func (h *Harness) MustClick(label string) {
	h.t.Helper()
	if err := h.Click(label); err != nil {
		h.t.Fatalf("testkit: Click(%q): %v", label, err)
	}
}

// MustHover moves the pointer over the element named label or fails the test.
func (h *Harness) MustHover(label string) {
	h.t.Helper()
	if err := h.Hover(label); err != nil {
		h.t.Fatalf("testkit: Hover(%q): %v", label, err)
	}
}

// MustFocus moves keyboard focus to the element named label or fails the test.
func (h *Harness) MustFocus(label string) {
	h.t.Helper()
	if err := h.Focus(label); err != nil {
		h.t.Fatalf("testkit: Focus(%q): %v", label, err)
	}
}

// MustFind returns the bounding rect of label or fails the test.
func (h *Harness) MustFind(label string) ui.Rect {
	h.t.Helper()
	r, ok := h.Find(label)
	if !ok {
		h.t.Fatalf("testkit: Find(%q): element not found", label)
	}
	return r
}

// MustAccessByRole returns the first accessibility node matching role and name
// (empty name matches any node with role) or fails the test.
func (h *Harness) MustAccessByRole(role ui.AccessRole, name string) ui.AccessInfo {
	h.t.Helper()
	info, ok := h.AccessByRole(role, name)
	if !ok {
		h.t.Fatalf("testkit: AccessByRole(%v, %q): node not found", role, name)
	}
	return info
}

// MustAccessNamed returns the accessibility node with accessible name or fails
// the test.
func (h *Harness) MustAccessNamed(name string) ui.AccessInfo {
	h.t.Helper()
	info, ok := h.AccessNamed(name)
	if !ok {
		h.t.Fatalf("testkit: AccessNamed(%q): node not found", name)
	}
	return info
}
