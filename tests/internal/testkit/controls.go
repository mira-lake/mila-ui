package testkit

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/theme"
)

// NewDeferred mounts a view after the native test window has a locale.
func NewDeferred(t testing.TB, view func(), w, h float32, opts ...Option) *Harness {
	t.Helper()
	ready := ui.NewSignal(false)
	tt := New(t, func() { ui.Show(ready.Get, view) }, append(opts, WithSize(w, h), WithoutTheme())...)
	tt.SetLocale("en")
	tt.ctx.Post(func() { ready.Set(true) })
	tt.Frame()
	return tt
}

// NewToolbar mounts a bottom-aligned toolbar in a themed test window.
func NewToolbar(t testing.TB, width, height int, dark bool, build func()) *Harness {
	tt := NewDeferred(t, func() {
		c := ui.Current()
		c.SetTheme(theme.Theme(dark))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
			build()
		})
	}, float32(width), float32(height))
	tt.Frame()
	return tt
}

// Bounds requires a visible node with positive dimensions.
func Bounds(t *testing.T, tt *Harness, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing role %v %q with positive bounds: %+v", role, label, node)
	}
	return node.Bounds
}

// ColorNear allows two units of rounding error while preserving alpha.
func ColorNear(got color.RGBA, want s.Color) bool {
	return got.A == want.A &&
		math.Abs(float64(got.R)-float64(want.R)) <= 2 &&
		math.Abs(float64(got.G)-float64(want.G)) <= 2 &&
		math.Abs(float64(got.B)-float64(want.B)) <= 2
}

// Fixed supplies an immutable fixture through a live getter.
func Fixed[T any](v T) func() T { return func() T { return v } }

// WithReducedMotion mounts a view under a reduced-motion scope.
func WithReducedMotion(build func()) ui.Element {
	return theme.WithReducedMotion(ui.NewSignal(true), build)
}

// AssertButtonOrder checks two button bounds in reading order on one row.
func AssertButtonOrder(t testing.TB, dir ui.Direction, first, second ui.Rect) {
	t.Helper()
	left, right := first, second
	if dir == ui.RightToLeft {
		left, right = second, first
	}
	if left.Empty() || right.Empty() || left.Center().Y != right.Center().Y || left.X+left.W > right.X {
		t.Fatalf("expected non-overlapping buttons on one row in direction %v: %v then %v", dir, first, second)
	}
}
