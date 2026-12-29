package button_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBindClickLosesFocus(t *testing.T) {
	hits := 0
	h := testkit.New(t, func() {
		button.BindClick(ui.Element{}, nil, func() { t.Fatal("invalid target") })
		ui.Column().Children(func() {
			button.BindClick(button.Button("Target", button.Options{}), nil, func() { hits++ })
			button.BindClick(button.Button("Other", button.Options{}), nil, nil)
		})
	})
	h.Frame()
	point := h.MustFind("Target").Center()
	h.Press(point, 0)
	if !h.Focused("Target") {
		t.Fatal("press did not focus target")
	}
	h.MustFocus("Other")
	h.Release(point)
	if hits != 0 {
		t.Fatal("activated after focus loss")
	}
	h.ClickAt(point)
	if hits != 1 {
		t.Fatal("fresh press was blocked")
	}
}

func TestBindClickKeepsOriginalTarget(t *testing.T) {
	target, hits := 1, 0
	h := testkit.New(t, func() {
		b := button.Button("Inspect", button.Options{})
		button.BindClick(b, func() func() bool {
			id := target
			return func() bool { return id == target }
		}, func() { hits++ })
	}, testkit.WithSize(260, 140))
	h.Frame()
	point := h.MustFind("Inspect").Center()
	h.Press(point, 0)
	target++
	h.Release(point)
	if err := h.Focus("Inspect"); err != nil {
		t.Fatal(err)
	}
	h.KeyPress(0, ui.KeySpace)
	target++
	h.KeyRelease(0, ui.KeySpace)
	if hits != 0 {
		t.Fatal("a held click followed a changed target")
	}
	h.Key(0, ui.KeySpace)
	h.Key(0, ui.KeyEnter)
	h.ClickAt(point)
	if hits != 3 {
		t.Fatal("missing activations", hits)
	}
}

func TestNativeActionsAndIdentity(t *testing.T) {
	busy := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	keys := ui.NewSignalFunc([]string{"first", "second"}, nil)
	count := 0
	tt := testkit.New(t, func() {
		button.ActionGroup().Children(func() {
			ui.For(keys, func(k string) string { return k }, func(key string) {
				isFirst := key == "first"
				button.StyleButton(ui.Button(key), button.Style{
					Busy: func() bool { return isFirst && busy.Get() },
				}).Disabled(func() bool { return isFirst && disabled.Get() }).OnClick(func() {
					if isFirst {
						count++
					} else {
						count += 10
					}
				})
			})
		})
	}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("first") {
		t.Fatal("Tab did not focus first")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if count != 2 {
		t.Fatalf("Enter/Space count=%d, want 2", count)
	}
	keys.Set([]string{"second", "first"})
	tt.Frame()
	if !tt.Focused("first") {
		t.Fatal("keyed button lost focus after reorder")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("second") {
		t.Fatal("Tab did not follow reordered group")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("first") {
		t.Fatal("Shift Tab did not return")
	}
	before := tt.MustFind("first")
	busy.Set(true)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "first")
	if !ok || !info.Busy || !info.Disabled {
		t.Fatalf("busy accessibility=%+v found=%v", info, ok)
	}
	after := tt.MustFind("first")
	if before.W != after.W || before.H != after.H {
		t.Fatalf("busy resized button: %v -> %v", before, after)
	}
	_ = tt.Click("first")
	tt.Key(0, ui.KeyEnter)
	if count != 2 {
		t.Fatalf("busy activated count=%d", count)
	}
	busy.Set(false)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("first")
	if count != 2 {
		t.Fatal("disabled button activated")
	}
	disabled.Set(false)
	tt.Frame()
	tt.MustClick("first")
	if count != 3 {
		t.Fatalf("re-enabled action count=%d", count)
	}
}

func TestStyleButtonPreservesNativeDisabled(t *testing.T) {
	for _, busy := range []bool{false, true} {
		t.Run(fmt.Sprintf("busy=%v", busy), func(t *testing.T) {
			disabled := ui.NewSignal(true)
			calls := 0
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Padding(12),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					b := ui.Button("Action").Disabled(disabled)
					button.StyleButton(b, button.Style{Variant: button.Primary, Busy: prop.Flag(busy)}).OnClick(func() { calls++ })
					ui.Button("Next")
				})
			}, testkit.WithSize(300, 120), testkit.WithMode(theme.AppearanceLight))
			info := tt.MustAccessByRole(ui.RoleButton, "Action")
			if !info.Disabled || info.Busy != busy {
				t.Fatalf("native disabled/busy state lost: %+v", info)
			}
			x, y := int(info.Bounds.X)+8, int(info.Bounds.Y)+8
			dimmed := tt.Image().RGBAAt(x, y)
			tt.ClickAt(ui.Point{X: info.Bounds.X + 30, Y: info.Bounds.Y + 18})
			tt.Key(0, ui.KeyTab)
			if calls != 0 || !tt.Focused("Next") {
				t.Fatalf("disabled action took input: calls=%d, focused=%v", calls, tt.Focused("Action"))
			}
			tt.MoveTo(ui.Point{})
			disabled.Set(false)
			tt.Frame()
			if tt.Image().RGBAAt(x, y) == dimmed {
				t.Fatal("removing native disabled state did not restore face contrast")
			}
			if !busy {
				tt.MustClick("Action")
				if calls != 1 {
					t.Fatalf("enabled action fired %d times, want 1", calls)
				}
			}
		})
	}
}

func TestBindClickPreservesHostCallbacks(t *testing.T) {
	for _, withTarget := range []bool{false, true} {
		t.Run(fmt.Sprint(withTarget), func(t *testing.T) {
			var capture func() func() bool
			if withTarget {
				capture = func() func() bool { return func() bool { return true } }
			}
			var inputs, leaves, hits int
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					b := button.Button("Action", button.Options{})
					b.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerUp {
							inputs++
						}
					})
					b.OnFocusLeave(func() { leaves++ })
					button.BindClick(b, capture, func() { hits++ })
					ui.Button("Other")
				})
			})
			h.MustClick("Action")
			h.MustFocus("Other")
			h.Frame()
			if inputs != 1 || leaves != 1 || hits != 1 {
				t.Fatalf("inputs=%d leaves=%d hits=%d", inputs, leaves, hits)
			}
		})
	}
}

func TestBindClickCapturedWithOverlayAndHitSlop(t *testing.T) {
	for _, overlay := range []bool{true, false} {
		t.Run(fmt.Sprint(overlay), func(t *testing.T) {
			var hits, target int
			var b ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(180, 70), s.Padding(16)).Children(func() {
					b = ui.ButtonBase().Label("Act").Style(s.Size(100, 30), s.HitSlop(10))
					button.BindClick(b, func() func() bool { at := target; return func() bool { return at == target } }, func() { hits++ })
					if overlay {
						ui.Box().Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).PassThrough(false)
					}
				})
			})
			r := b.Bounds()
			pt := r.Center()
			if !overlay {
				pt.X = r.X - 4
			}
			h.ClickAt(pt)
			if hits != 1 {
				t.Fatalf("valid activation count=%d", hits)
			}
			h.Press(pt, 0)
			target++
			h.Release(pt)
			if hits != 1 {
				t.Fatal("stale activation")
			}
		})
	}
}

func TestBindClickRechecksAfterPredicate(t *testing.T) {
	for _, path := range []string{"pointer", "space"} {
		for _, effect := range []string{"disable", "hide", "focus", "unmount"} {
			t.Run(path+"/"+effect, func(t *testing.T) {
				checked := ui.NewSignal(false)
				show := ui.NewSignal(true)
				var btn, other ui.Element
				hits, checks := 0, 0
				h := testkit.New(t, func() {
					other = ui.Button("Other")
					ui.Show(show, func() {
						btn = button.Button("Act", button.Options{})
						button.BindClick(btn, func() func() bool {
							return func() bool {
								checks++
								checked.Set(true)
								return true
							}
						}, func() { hits++ })
					})
					ui.Watch(checked.Get, func(on, _ bool) {
						if !on {
							return
						}
						switch effect {
						case "disable":
							btn.Disabled(true)
						case "hide":
							btn.Hidden(true)
						case "focus":
							other.Focus()
						case "unmount":
							show.Set(false)
						}
					})
				})
				if path == "pointer" {
					h.MustClick("Act")
				} else {
					h.MustFocus("Act")
					h.Key(0, ui.KeySpace)
				}
				if hits != 0 || checks != 1 {
					t.Fatalf("checks=%d hits=%d", checks, hits)
				}
			})
		}
	}
}
