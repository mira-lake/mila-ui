package holdbutton_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func requireHoldFace(t *testing.T, tt *testkit.Harness, label string, disabled bool) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok || info.Disabled != disabled {
		t.Fatalf("button %q: found=%t disabled=%t, want disabled=%t", label, ok, info.Disabled, disabled)
	}
	return info.Bounds
}

func TestHoldButtonLabelChangeKeepsPress(t *testing.T) {
	label := ui.NewSignal("Hold")
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		holdbutton.Button(confirmed, label.Get, holdbutton.Options{
			Duration: time.Second, ConfirmedLabel: prop.Str("Done"),
			OnConfirm: func() { calls++ },
		})
	})
	tt.MustFocus("Hold")
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(500 * time.Millisecond)
	label.Set("Keep holding")
	tt.Frame()
	if !tt.Focused("Keep holding") || confirmed.Peek() {
		t.Fatal("changing the label lost focus or confirmed early")
	}
	tt.Advance(250 * time.Millisecond)
	if confirmed.Peek() || calls != 0 {
		t.Fatalf("hold ended early after a label change: confirmed=%t calls=%d", confirmed.Peek(), calls)
	}
	tt.Advance(250 * time.Millisecond)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("hold at deadline before release: confirmed=%t calls=%d", confirmed.Peek(), calls)
	}
	tt.KeyRelease(0, ui.KeySpace)
	requireHoldFace(t, tt, "Done", true)
	if calls != 1 {
		t.Fatalf("got %d confirmations after release, want one", calls)
	}
	confirmed.Set(false)
	tt.Frame()
	requireHoldFace(t, tt, "Keep holding", false)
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
				a := ui.NewSignal(false)
				b := ui.NewSignal(false)
				bound := ui.NewSignal[*ui.Signal[bool]](a)
				calls := make(map[*ui.Signal[bool]]int)
				tt := testkit.New(t, func() {
					ui.DynamicOn(bound.Get, func(sig *ui.Signal[bool]) {
						holdbutton.Button(sig, "Hold", holdbutton.Options{
							ConfirmedLabel: prop.Str("Confirmed"),
							OnConfirm: func() {
								calls[sig]++
							},
						})
					})
				}, testkit.WithSize(320, 120))
				r := requireHoldFace(t, tt, "Hold", false)
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				down := func() { tt.Press(pt, 0) }
				up := func() { tt.Release(pt) }
				if input.key != ui.KeyUnknown {
					tt.Key(0, ui.KeyTab)
					down = func() { tt.KeyPress(0, input.key) }
					up = func() { tt.KeyRelease(0, input.key) }
				}
				down()
				tt.Advance(300 * time.Millisecond)
				if viaNil {
					bound.Set(nil)
					tt.Frame()
					requireHoldFace(t, tt, "Hold", true)
				}
				bound.Set(b)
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
				if a.Peek() || b.Peek() || len(calls) != 0 {
					t.Fatalf("old press crossed binding: a=%t b=%t callbacks=%d", a.Peek(), b.Peek(), len(calls))
				}
				up()
				down()
				tt.Advance(580 * time.Millisecond)
				if b.Peek() || len(calls) != 0 {
					t.Fatal("fresh press inherited elapsed time")
				}
				tt.Advance(20 * time.Millisecond)
				up()
				if a.Peek() || !b.Peek() || calls[b] != 1 || len(calls) != 1 {
					t.Fatalf("fresh press: a=%t b=%t calls(a,b)=(%d,%d)", a.Peek(), b.Peek(), calls[a], calls[b])
				}
				requireHoldFace(t, tt, "Confirmed", true)
			})
		}
	}
}

func TestHoldButtonBindingChangeAfterReleaseWhileDisabled(t *testing.T) {
	a := ui.NewSignal(false)
	b := ui.NewSignal(false)
	done := ui.NewSignal(true)
	bound := ui.NewSignal[*ui.Signal[bool]](a)
	calls := 0
	tt := testkit.New(t, func() {
		ui.DynamicOn(bound.Get, func(sig *ui.Signal[bool]) {
			holdbutton.Button(sig, "Hold", holdbutton.Options{
				ConfirmedLabel: prop.Str("Confirmed"),
				OnConfirm:      func() { calls++ },
			})
		})
	}, testkit.WithSize(320, 120))
	r := requireHoldFace(t, tt, "Hold", false)
	pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	tt.Press(pt, 0)
	tt.Advance(300 * time.Millisecond)
	bound.Set(nil)
	tt.Frame()
	requireHoldFace(t, tt, "Hold", true)
	tt.Release(pt)
	bound.Set(done)
	tt.Frame()
	requireHoldFace(t, tt, "Confirmed", true)
	bound.Set(b)
	tt.Frame()
	requireHoldFace(t, tt, "Hold", false)
	tt.Press(pt, 0)
	tt.Advance(600 * time.Millisecond)
	tt.Release(pt)
	if a.Peek() || !b.Peek() || !done.Peek() || calls != 1 {
		t.Fatalf("fresh press after disabled release: a=%t b=%t done=%t calls=%d", a.Peek(), b.Peek(), done.Peek(), calls)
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
			a := ui.NewSignal(false)
			b := ui.NewSignal(tc.done)
			bound := ui.NewSignal[*ui.Signal[bool]](a)
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Padding(20),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					ui.DynamicOn(bound.Get, func(sig *ui.Signal[bool]) {
						holdbutton.Button(sig, "Hold", holdbutton.Options{
							Style:          button.Style{Variant: button.Danger},
							ConfirmedLabel: prop.Str("Confirmed"),
						}).Style(s.Width(160))
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
			r := requireHoldFace(t, tt, "Hold", false)
			// Sample inside the wash, clear of the border, label and focus ring.
			surface := func() color.RGBA {
				return tt.Image().RGBAAt(int(r.X+12), int(r.Y+5))
			}
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(tc.held)
			tt.KeyRelease(0, ui.KeySpace)
			tt.Advance(25 * time.Millisecond)
			if a.Peek() != tc.done {
				t.Fatalf("original binding confirmed=%t, want %t", a.Peek(), tc.done)
			}
			old := surface()
			bound.Set(b)
			tt.Frame()
			first := surface()
			tt.Advance(time.Second)
			idle := surface()
			if old == idle {
				t.Fatal("expected a visible transition before changing bindings")
			}
			if first != idle || b.Peek() != tc.done {
				t.Fatalf("new binding: first=%v idle=%v confirmed=%t, want %t", first, idle, b.Peek(), tc.done)
			}
		})
	}
}

func TestHoldButtonWithHoverCardEscapeCancels(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		btn := holdbutton.Button(confirmed, "Hold", holdbutton.Options{
			Duration:       time.Second,
			ConfirmedLabel: prop.Str("Done"),
			OnConfirm:      func() { calls++ },
		})
		hovercard.HoverCard(btn, hovercard.Options{}, func() {
			ui.Text("Preview")
		})
	})
	tt.MustFocus("Hold")
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(400 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	tt.Advance(2 * time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if confirmed.Peek() || calls != 0 {
		t.Fatalf("Escape failed to cancel hold when HoverCard shared anchor: confirmed=%t calls=%d", confirmed.Peek(), calls)
	}

	// A fresh hold on the same anchor after Escape cancellation must confirm normally.
	if !tt.Focused("Hold") {
		tt.MustFocus("Hold")
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(time.Second)
	tt.KeyRelease(0, ui.KeySpace)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("fresh hold after Escape cancel did not confirm: confirmed=%t calls=%d", confirmed.Peek(), calls)
	}
	requireHoldFace(t, tt, "Done", true)
}
