package toolbar_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarFirstFrameAfterEmpty(t *testing.T) {
	for _, hidden := range []bool{true, false} {
		t.Run(fmt.Sprintf("hidden=%t", hidden), func(t *testing.T) {
			groups := ui.NewSignalFunc([]toolbar.Group(nil), nil)
			empty := func() bool { return len(groups.Get()) == 0 }
			h := testkit.New(t, func() {
				parent := ui.Column()
				if hidden {
					parent.Style(s.Width(360)).Hidden(empty)
				} else {
					parent.Style(s.Dynamic(func() s.Attr {
						if empty() {
							return s.Width(0)
						}
						return s.Width(360)
					}))
				}
				parent.Children(func() {
					toolbar.Toolbar(nil, groups, toolbar.Options{Align: toolbar.AlignEnd, Label: prop.Str("Actions")})
				})
			}, testkit.WithSize(640, 180), testkit.WithReduceMotion(true))
			items := []toolbar.Item{{ID: "open", Label: "Open"}, {ID: "save", Label: "Save"}}
			for i := range 2 {
				groups.Set([]toolbar.Group{{Items: items}})
				h.Frame()
				bar := h.MustAccessByRole(ui.RoleToolbar, "Actions").Bounds
				first := h.MustAccessByRole(ui.RoleButton, "Open").Bounds
				last := h.MustAccessByRole(ui.RoleButton, "Save").Bounds
				if bar.W != 360 || first.W <= 0 || first.H <= 0 || last.W <= 0 || last.H != first.H ||
					first.X < bar.X || first.X+first.W > last.X || math.Abs(float64(last.X+last.W-bar.X-bar.W)) > 0.1 ||
					first.Y != last.Y || first.Y < bar.Y || last.Y+last.H > bar.Y+bar.H {
					t.Errorf("show %d: bar=%v open=%v save=%v", i+1, bar, first, last)
				}
				groups.Set([]toolbar.Group{})
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleButton, ""); ok {
					t.Fatal("empty toolbar retained a button")
				}
			}
		})
	}
}

func TestToolbarPopulatedAtZeroWidth(t *testing.T) {
	groups := ui.NewSignalFunc([]toolbar.Group(nil), nil)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(0)).Children(func() {
			// Keep both measured dimensions unchanged when items arrive.
			toolbar.Toolbar(nil, groups, toolbar.Options{}).Style(s.Height(36))
		})
	}, testkit.WithSize(640, 180), testkit.WithReduceMotion(true))
	groups.Set([]toolbar.Group{{Items: []toolbar.Item{{Label: "Open"}}}})
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Open"); ok || h.Tester.FrameRequested() {
		t.Fatal("zero-width toolbar retained provisional content or kept scheduling frames")
	}
}

// TestToolbarExplicitParentWidth checks the host-controlled static budget.
func TestToolbarExplicitParentWidth(t *testing.T) {
	for _, chrome := range []bool{false, true} {
		for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
			t.Run(fmt.Sprintf("chrome=%v/align=%d", chrome, align), func(t *testing.T) {
				width := ui.NewSignal[float32](700)
				var state toolbar.State
				h := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					ui.DynamicOn(width.Get, func(w float32) {
						ui.Column().Style(s.Width(w)).Children(func() {
							toolbar.Toolbar(&state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
								{ID: "first", Label: "First long action"},
								{ID: "second", Label: "Second long action"},
								{ID: "third", Label: "Third long action"},
							}}}, toolbar.Options{
								Label:  prop.Str("Parent actions"),
								Width:  w,
								Chrome: chrome,
								Align:  align,
							})
						})
					})
				}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.SetLocale("en")
				check := func(wantMore bool) {
					t.Helper()
					settleLayout(t, tt)
					_, more := tt.AccessByRole(ui.RoleMenuButton, "More actions")
					if more != wantMore {
						t.Fatalf("explicit width=%g More=%v, want %v", width.Peek(), more, wantMore)
					}
					bar := mustAccess(t, tt, ui.RoleToolbar, "Parent actions")
					for _, label := range []string{"First long action", "Second long action", "Third long action", "More actions"} {
						role := ui.RoleButton
						if label == "More actions" {
							role = ui.RoleMenuButton
						}
						if a, ok := tt.AccessByRole(role, label); ok && (a.Bounds.X < bar.Bounds.X-.1 || a.Bounds.X+a.Bounds.W > bar.Bounds.X+bar.Bounds.W+.1) {
							t.Fatalf("%q outside toolbar: %+v versus %+v", label, a.Bounds, bar.Bounds)
						}
					}
				}
				check(false)
				first := mustAccess(t, tt, ui.RoleButton, "First long action")
				last := mustAccess(t, tt, ui.RoleButton, "Third long action")
				threshold := last.Bounds.X + last.Bounds.W - first.Bounds.X
				if chrome {
					threshold += 8
				}
				for _, w := range []float32{130, 160, 210, 300, 480, 700, 130} {
					width.Set(w)
					tt.Frame()
					check(w < 480)
				}
				for _, delta := range []float32{-.25, 0, .25, -.125, .125} {
					width.Set(threshold + delta)
					tt.Frame()
					check(delta < 0)
				}
			})
		}
	}
}

func testToolbarParentWidth(t *testing.T, _ bool, defaultWidth float32) {
	for _, chrome := range []bool{false, true} {
		for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
			t.Run(fmt.Sprintf("chrome=%v/align=%d", chrome, align), func(t *testing.T) {
				width := ui.NewSignal[float32](700)
				var state toolbar.State
				h := testkit.New(t, func() {
					ui.Current().SetTheme(theme.Theme(true))
					ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
						toolbar.Toolbar(&state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
							{ID: "first", Label: "First long action"},
							{ID: "second", Label: "Second long action"},
							{ID: "third", Label: "Third long action"},
						}}}, toolbar.Options{
							Label:  prop.Str("Parent actions"),
							Width:  defaultWidth,
							Chrome: chrome,
							Align:  align,
						})
					})
				}, testkit.WithSize(800, 400), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.SetLocale("en")
				settle := func() {
					t.Helper()
					for i := 0; tt.FrameRequested() && i < 8; i++ {
						tt.Advance(time.Second / 60)
					}
					if tt.FrameRequested() {
						t.Fatal("layout did not settle")
					}
					h.AssertBudget("settled-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
						tt.Advance(time.Second)
					})
					if tt.Timers() != 0 {
						t.Fatalf("idle left timers: %d", tt.Timers())
					}
				}
				check := func(wantMore bool) {
					t.Helper()
					settle()
					_, more := tt.AccessByRole(ui.RoleMenuButton, "More actions")
					if more != wantMore {
						t.Fatalf("parent width=%g More=%v, want %v", width.Peek(), more, wantMore)
					}
					bar := mustAccess(t, tt, ui.RoleToolbar, "Parent actions")
					for _, label := range []string{"First long action", "Second long action", "Third long action", "More actions"} {
						role := ui.RoleButton
						if label == "More actions" {
							role = ui.RoleMenuButton
						}
						if a, ok := tt.AccessByRole(role, label); ok && (a.Bounds.X < bar.Bounds.X-.1 || a.Bounds.X+a.Bounds.W > bar.Bounds.X+bar.Bounds.W+.1) {
							t.Fatalf("%q outside toolbar: %+v versus %+v", label, a.Bounds, bar.Bounds)
						}
					}
				}
				resize := func(w float32, wantMore bool) {
					t.Helper()
					width.Set(w)
					tt.Frame()
					check(wantMore)
				}
				check(false)
				first := mustAccess(t, tt, ui.RoleButton, "First long action")
				last := mustAccess(t, tt, ui.RoleButton, "Third long action")
				threshold := last.Bounds.X + last.Bounds.W - first.Bounds.X
				if chrome {
					threshold += 8
				}
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				if !tt.Focused("Third long action") {
					t.Fatal("last inline action not focused")
				}
				resize(130, true)
				if !tt.Focused("More actions") {
					t.Fatal("folded action focus not recovered")
				}
				mustClick(t, tt, "More actions")
				// Park pointer away so subsequent width sweeps do not trigger a hover tooltip on More.
				tt.MoveTo(ui.Point{X: 799, Y: 399})
				if !state.IsMoreOpen() {
					t.Fatal("More not open")
				}
				resize(700, false)
				if state.IsMoreOpen() {
					t.Fatal("More remained open after widening")
				}
				if !tt.Focused("Third long action") {
					t.Fatal("disappearing More focus not recovered")
				}
				for _, w := range []float32{130, 160, 210, 300, 480, 700, 480, 300, 210, 160, 130, 700} {
					resize(w, w < 480)
				}
				// Cross the actual all-inline threshold with sub-DIP budgets.
				for _, delta := range []float32{-.25, 0, .25, -.125, .125} {
					resize(threshold+delta, delta < 0)
				}
			})
		}
	}
}

func TestToolbarImplicitWidthUsesLayoutBeforeAncestorScale(t *testing.T) {
	scale := ui.NewSignal[float32](.9)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Dynamic(func() s.Attr {
			sc := scale.Get()
			return s.Scale(sc)
		})).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "first", Label: "First action"},
				{ID: "second", Label: "Second action"},
			}}}, toolbar.Options{MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
	tt := h.Tester
	for _, sc := range []float32{.9, .4, 1, .9} {
		scale.Set(sc)
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		mustAccess(t, tt, ui.RoleButton, "First action")
		mustAccess(t, tt, ui.RoleButton, "Second action")
		if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); ok || tt.FrameRequested() {
			t.Fatalf("scale %g changed the partition or left a pending frame", sc)
		}
		h.AssertBudget("scale-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
			tt.Advance(time.Second)
		})
		if tt.Timers() != 0 {
			t.Fatalf("scale %g left timers: %d", sc, tt.Timers())
		}
	}
}
