package toolbar_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// TestToolbarExplicitParentWidth checks the host-controlled budget on both SDKs.
func TestToolbarExplicitParentWidth(t *testing.T) {
	testToolbarParentWidth(t, true, 0)
}

func testToolbarParentWidth(t *testing.T, explicit bool, defaultWidth float32) {
	for _, chrome := range []bool{false, true} {
		for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
			t.Run(fmt.Sprintf("chrome=%v/align=%d", chrome, align), func(t *testing.T) {
				width := float32(700)
				builds := 0
				var state toolbar.State
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Width(width).Children(func() {
						budget := defaultWidth
						if explicit {
							budget = width
						}
						toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
							{ID: "first", Label: "First long action"},
							{ID: "second", Label: "Second long action"},
							{ID: "third", Label: "Third long action"},
						}}}, toolbar.Options{Label: "Parent actions", Width: budget, Chrome: chrome, Align: align, ReduceMotion: true})
					})
				}, 800, 400)
				tt.SetLocale("en")
				settle := func() {
					t.Helper()
					// Advance executes only frames actually scheduled by the framework,
					// including timers; Frame here would inject an unrelated host event.
					beforeSettle := builds
					for i := 0; tt.FramePending() && i < 8; i++ {
						tt.Advance(time.Second / 60)
					}
					if builds-beforeSettle > 24 {
						t.Fatalf("unbounded settling: %d builds", builds-beforeSettle)
					}
					if tt.FramePending() {
						t.Fatal("layout did not settle")
					}
					before := builds
					tt.Advance(time.Second)
					if builds != before {
						t.Fatalf("idle rebuilt %d times", builds-before)
					}
				}
				check := func(wantMore bool) {
					t.Helper()
					settle()
					_, more := tt.AccessByRole(ui.RoleMenuButton, "More actions")
					if more != wantMore {
						t.Fatalf("parent width=%g More=%v, want %v", width, more, wantMore)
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
					before := builds
					width = w
					tt.Frame() // One host change; all subsequent frames must be requested.
					check(wantMore)
					if builds-before > 24 {
						t.Fatalf("width %g exceeded build bound: %d", w, builds-before)
					}
					t.Logf("width=%g More=%v builds=%d pending=%v", w, wantMore, builds-before, tt.FramePending())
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
				if !state.MoreOpen {
					t.Fatal("More not open")
				}
				resize(700, false)
				if state.MoreOpen {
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
	scale := float32(.9)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(320).Scale(scale, scale).Children(func() {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "first", Label: "First action"},
				{ID: "second", Label: "Second action"},
			}}}, toolbar.Options{MoreLabel: "More", ReduceMotion: true})
		})
	}, 520, 200)
	for _, scale = range []float32{.9, .4, 1, .9} {
		tt.Frame()
		tt.Advance(250 * time.Millisecond)
		mustAccess(t, tt, ui.RoleButton, "First action")
		mustAccess(t, tt, ui.RoleButton, "Second action")
		if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); ok || tt.FramePending() {
			t.Fatalf("scale %g changed the partition or left a pending frame", scale)
		}
		before := builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("scale %g scheduled %d idle builds, pending=%t", scale, builds-before, tt.FramePending())
		}
	}
}
