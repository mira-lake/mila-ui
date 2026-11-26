package button_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func requireHoldFace(t *testing.T, tt *ui.Tester, label string, disabled bool) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || info.Disabled != disabled {
		t.Fatalf("button %q: found=%t disabled=%t, want disabled=%t", label, ok, info.Disabled, disabled)
	}
	return info.Bounds
}

func TestHoldButtonBindingChangeRequiresFreshPress(t *testing.T) {
	inputs := []struct {
		name string
		key  ui.Key
	}{
		{"pointer", ui.KeyUnknown},
		{"Space", ui.KeySpace},
		{"Enter", ui.KeyEnter},
	}
	for _, input := range inputs {
		for _, viaNil := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/viaNil=%t", input.name, viaNil), func(t *testing.T) {
				var a, b bool
				bound := &a
				calls := make(map[*bool]int)
				tt := ui.NewTester(func(c *ui.Context) {
					owner := bound
					button.HoldButton(c.Key("hold"), owner, "Hold", button.HoldButtonOptions{
						ConfirmedLabel: "Confirmed",
						OnConfirm:      func() { calls[owner]++ },
					})
				}, 320, 120)
				r := requireHoldFace(t, tt, "Hold", false)
				x, y := r.X+r.W/2, r.Y+r.H/2
				down := func() { tt.Press(x, y) }
				up := func() { tt.Release(x, y) }
				if input.key != ui.KeyUnknown {
					tt.Key(0, ui.KeyTab)
					down = func() { tt.KeyDown(input.key) }
					up = func() { tt.KeyUp(input.key) }
				}
				down()
				tt.Advance(300 * time.Millisecond)
				if viaNil {
					bound = nil
					tt.Frame()
					requireHoldFace(t, tt, "Hold", true)
				}
				bound = &b
				tt.Frame()
				requireHoldFace(t, tt, "Hold", false)
				if !tt.Focused("Hold") {
					tt.Key(0, ui.KeyTab)
				}
				if !tt.Focused("Hold") {
					t.Fatal("rebound button did not receive focus")
				}
				if input.key != ui.KeyUnknown {
					tt.KeyRepeat(0, input.key)
				}
				tt.Advance(time.Second)
				if a || b || len(calls) != 0 {
					t.Fatalf("old press crossed binding: a=%t b=%t callbacks=%d", a, b, len(calls))
				}
				// A different action key also has to wait for the original release.
				other := ui.KeySpace
				if input.key == other {
					other = ui.KeyEnter
				}
				tt.KeyDown(other)
				tt.Advance(time.Second)
				tt.KeyUp(other)
				up()
				if a || b || len(calls) != 0 {
					t.Fatalf("overlapping press confirmed: a=%t b=%t callbacks=%d", a, b, len(calls))
				}
				down()
				tt.Advance(599 * time.Millisecond)
				if b || len(calls) != 0 {
					t.Fatal("fresh press inherited elapsed time")
				}
				tt.Advance(time.Millisecond)
				up()
				if a || !b || calls[&b] != 1 || len(calls) != 1 {
					t.Fatalf("fresh press: a=%t b=%t calls(a,b)=(%d,%d)", a, b, calls[&a], calls[&b])
				}
				requireHoldFace(t, tt, "Confirmed", true)
			})
		}
	}
}

func TestHoldButtonBindingChangeAfterReleaseWhileDisabled(t *testing.T) {
	var a, b bool
	done := true
	bound := &a
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		button.HoldButton(c.Key("hold"), bound, "Hold", button.HoldButtonOptions{
			ConfirmedLabel: "Confirmed",
			OnConfirm:      func() { calls++ },
		})
	}, 320, 120)
	r := requireHoldFace(t, tt, "Hold", false)
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	tt.Advance(300 * time.Millisecond)
	bound = nil
	tt.Frame()
	requireHoldFace(t, tt, "Hold", true)
	tt.Release(x, y)
	bound = &done
	tt.Frame()
	requireHoldFace(t, tt, "Confirmed", true)
	bound = &b
	tt.Frame()
	requireHoldFace(t, tt, "Hold", false)
	tt.Press(x, y)
	tt.Advance(600 * time.Millisecond)
	tt.Release(x, y)
	if a || !b || !done || calls != 1 {
		t.Fatalf("fresh press after disabled release: a=%t b=%t done=%t calls=%d", a, b, done, calls)
	}
	requireHoldFace(t, tt, "Confirmed", true)
}

func TestHoldButtonBindingChangeClearsMotion(t *testing.T) {
	for _, tc := range []struct {
		name string
		held time.Duration
		done bool
	}{
		{"retract", 300 * time.Millisecond, false},
		{"confirm settle", 600 * time.Millisecond, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := false, tc.done
			bound := &a
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(20).Background(c.Theme().Background).Children(func() {
					button.HoldButton(c.Key("hold"), bound, "Hold", button.HoldButtonOptions{
						Style:          button.Style{Variant: button.Danger},
						ConfirmedLabel: "Confirmed",
					}).Width(160)
				})
			}, 320, 120)
			r := requireHoldFace(t, tt, "Hold", false)
			// Sample inside the wash, clear of the border, label and focus ring.
			surface := func() color.RGBA {
				return tt.Image().RGBAAt(int(r.X+12), int(r.Y+5))
			}
			tt.Key(0, ui.KeyTab)
			tt.KeyDown(ui.KeySpace)
			tt.Advance(tc.held)
			tt.KeyUp(ui.KeySpace)
			tt.Advance(25 * time.Millisecond)
			if a != tc.done {
				t.Fatalf("original binding confirmed=%t, want %t", a, tc.done)
			}
			old := surface()
			bound = &b
			tt.Frame()
			first := surface()
			tt.Advance(time.Second)
			idle := surface()
			if old == idle {
				t.Fatal("expected a visible transition before changing bindings")
			}
			if first != idle || b != tc.done {
				t.Fatalf("new binding: first=%v idle=%v confirmed=%t, want %t", first, idle, b, tc.done)
			}
		})
	}
}
