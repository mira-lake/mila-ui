package toolbar_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

// TestToolbarExplicitParentWidth is the supported control for the default-width
// regression retained in the repair delivery. A host-provided budget must track
// parent changes without a window resize or unrelated input frame.
func TestToolbarExplicitParentWidth(t *testing.T) {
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
						toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
							{ID: "first", Label: "First long action"},
							{ID: "second", Label: "Second long action"},
							{ID: "third", Label: "Third long action"},
						}}}, toolbar.Options{Label: "Parent actions", Width: width, Chrome: chrome, Align: align, ReduceMotion: true})
					})
				}, 800, 400)
				tt.SetLocale("en")
				settle := func() {
					t.Helper()
					// Advance executes only frames actually scheduled by the framework,
					// including timers; Frame here would inject an unrelated host event.
					tt.Advance(250 * time.Millisecond)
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
				check(false)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
				if !tt.Focused("Third long action") {
					t.Fatal("last inline action not focused")
				}
				width = 130
				tt.Frame() // Exactly one host parent-width-change event.
				check(true)
				if !tt.Focused("More actions") {
					t.Fatal("folded action focus not recovered")
				}
				mustClick(t, tt, "More actions")
				if !state.MoreOpen {
					t.Fatal("More not open")
				}
				width = 700
				tt.Frame()
				check(false)
				if state.MoreOpen {
					t.Fatal("More remained open after widening")
				}
				if !tt.Focused("Third long action") {
					t.Fatal("disappearing More focus not recovered")
				}
				for _, w := range []float32{130, 160, 210, 300, 480, 700, 480, 300, 210, 160, 130, 700} {
					width = w
					tt.Frame()
					check(w < 480)
				}
				check(false)
			})
		}
	}
}
