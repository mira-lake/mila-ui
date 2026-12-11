package toolbar_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// TestToolbarExplicitParentWidth checks the host-controlled budget.
func TestToolbarExplicitParentWidth(t *testing.T) {
	testToolbarParentWidth(t, true, 0)
}

func testToolbarParentWidth(t *testing.T, explicit bool, defaultWidth float32) {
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
							Label: "Parent actions",
							WidthFunc: func() float32 {
								if explicit {
									return width.Get()
								}
								return defaultWidth
							},
							Chrome:       chrome,
							Align:        align,
							ReduceMotion: true,
						})
					})
				}, testkit.WithSize(800, 400))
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
			}}}, toolbar.Options{MoreLabel: "More", ReduceMotion: true})
		})
	}, testkit.WithSize(520, 200))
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
