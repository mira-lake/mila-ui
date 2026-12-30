package floatinput_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputSourceAndMotionInOneKey(t *testing.T) {
	for _, order := range []string{"motion-first", "source-first"} {
		t.Run(order, func(t *testing.T) {
			a, b := ui.NewSignal(""), ui.NewSignal("")
			source := ui.NewSignal(a)
			var h *testkit.Harness
			h = testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					ui.DynamicOn(source.Get, func(sig *ui.Signal[string]) {
						ed := floatinput.Input(sig, floatinput.Options{
							Label: prop.Str("Workspace"),
						})
						ed.OnTextKey(func(k ui.TextKey) bool {
							if k.Key != ui.KeyUp {
								return false
							}
							if order == "motion-first" {
								h.SetReduceMotion(false)
								source.Set(b)
							} else {
								source.Set(b)
								h.SetReduceMotion(false)
							}
							return true
						})
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			field := h.MustAccessByRole(ui.RoleTextField, "Workspace")
			tok := h.Tokens().Peek()
			area := field.Bounds
			if _, ok := paintedTintBounds(h.Image(), area, tok.Text.Muted, tok.Surface.Canvas); !ok {
				t.Fatal("missing resting label")
			}
			h.MustFocus("Workspace")
			h.SettleFrames(2)
			h.Key(0, ui.KeyUp)
			if source.Peek() != b || h.Animating() {
				t.Fatalf("new draft did not settle on first frame: source=%v animating=%t", source.Peek() == b, h.Animating())
			}
			// Blurring the fresh editor returns the label to rest without lingering frames.
			h.SetReduceMotion(true)
			h.Frame()
			if h.Animating() {
				t.Fatal("settled FloatInput kept animating")
			}
		})
	}
}

func TestFloatInputRevealGlyphFollowsSize(t *testing.T) {
	ink := func(h *testkit.Harness) ui.Rect {
		t.Helper()
		bounds := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds
		r, ok := floatInkBounds(h.Image(), bounds, h.Tokens().Peek().FieldSurface())
		if !ok {
			t.Fatal("missing reveal icon")
		}
		return r
	}
	render := func(sz theme.ControlSize) *testkit.Harness {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
				return s.Background(tok.Surface.Canvas)
			})).Children(func() {
				floatinput.Input(ui.NewSignal(""), floatinput.Options{
					Size: sz, Password: true, Reveal: ui.NewSignal(false),
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		return h
	}
	smallH := render(theme.ControlSmall)
	largeH := render(theme.ControlLarge)
	smallInk := ink(smallH)
	largeInk := ink(largeH)
	if largeInk.W <= smallInk.W {
		t.Errorf("large reveal icon %v should be wider than small %v", largeInk, smallInk)
	}
	largeH.MustFocus("Show password")
	largeH.Key(0, ui.KeySpace)
	if !largeH.Focused("Hide password") {
		t.Fatal("Space did not toggle password reveal")
	}
}

func TestFloatInputKeepsCaptionLinks(t *testing.T) {
	errText, help := ui.NewSignal("Unavailable"), ui.NewSignal("Pick another")
	var field ui.Element
	h := testkit.New(t, func() {
		field = ui.Column().Style(s.Width(300))
		field.Children(func() {
			floatinput.Input(nil, floatinput.Options{Label: prop.Str("Account"), Error: errText.Get, Help: help.Get})
		})
	}, testkit.WithSize(320, 150))
	full := field.Bounds()
	for range 3 {
		errText.Set("")
		help.Set("")
		h.Frame()
		info := h.MustAccessByRole(ui.RoleTextField, "Account")
		if info.Description != "" || info.Invalid || len(info.ErrorMessage) != 0 || len(info.DescribedBy) != 0 || field.Bounds().H != theme.ControlMedium.Height() {
			t.Fatalf("hidden captions still visible: field=%v description=%q", field.Bounds(), info.Description)
		}
		h.AssertBudget("show captions again", testkit.Budget{Made: testkit.Zero}, func() {
			errText.Set("Already taken")
			help.Set("Try another")
			h.Frame()
		})
		info = h.MustAccessByRole(ui.RoleTextField, "Account")
		if !info.Invalid || info.Description != "Already taken\nTry another" || len(info.ErrorMessage) != 1 || len(info.DescribedBy) != 1 || field.Bounds() != full {
			t.Fatalf("bad restored captions: field=%v info=%+v", field.Bounds(), info)
		}
	}
}
