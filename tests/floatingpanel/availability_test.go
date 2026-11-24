package floatingpanel_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
)

func TestPanelRetiresUnavailableOwner(t *testing.T) {
	for _, cause := range []string{"disabled", "late disable", "hidden", "unmounted", "replaced"} {
		t.Run(cause, func(t *testing.T) {
			var a, b floatingpanel.State
			state := &a
			unavailable, closes := false, 0
			a.Open(nil)
			a.SetDraft("Host draft")
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Button(c, "Outside").Size(100, 28)
				if unavailable && cause == "unmounted" {
					return
				}
				route := ui.Column(c).Size(400, 200).
					Disabled(unavailable && cause == "disabled").Hidden(unavailable && cause == "hidden")
				route.Children(func() {
					floatingpanel.Panel(c.Key("editor"), state, floatingpanel.PanelOptions{
						Title: "Editor", ReduceMotion: true, OnClose: func() { closes++ },
					}, nil, nil)
				})
				if cause == "late disable" {
					route.Disabled(unavailable)
				}
			}, 640, 400)
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); !ok || !a.IsOpen() {
				t.Fatal("initial panel did not open")
			}
			unavailable = true
			if cause == "replaced" {
				state = &b
				b.Open(nil)
			}
			tt.Frame()
			if a.IsOpen() || closes != 1 || a.Draft() != "Host draft" {
				t.Fatalf("retirement left open=%v, closes=%d, draft=%q", a.IsOpen(), closes, a.Draft())
			}
			if cause == "replaced" {
				if !b.IsOpen() {
					t.Fatal("replacement panel did not open")
				}
				state = &a
			} else if err := tt.Click("Outside"); err != nil {
				t.Fatalf("retired panel still blocks focus: %v", err)
			}
			unavailable = false
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Editor"); ok || a.IsOpen() || b.IsOpen() {
				t.Fatal("retired session reopened when the call site returned")
			}
		})
	}
}

func TestPanelNonFiniteWidthUsesDefault(t *testing.T) {
	var state floatingpanel.State
	state.Open(nil)
	width := float32(0)
	tt := ui.NewTester(func(c *ui.Context) {
		floatingpanel.Panel(c, &state, floatingpanel.PanelOptions{Title: "Editor", Width: width, ReduceMotion: true}, nil, nil)
	}, 640, 400)
	for _, invalid := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		width = float32(invalid)
		tt.Frame()
		got, ok := tt.AccessByRole(ui.RoleDialog, "Editor")
		if !ok || got.Bounds.W != 360 || got.Bounds.X < 0 || got.Bounds.X+got.Bounds.W > 640 {
			t.Fatalf("width %v: panel bounds %+v", width, got.Bounds)
		}
	}
}
