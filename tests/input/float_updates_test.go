package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFloatInputSourceAndMotionInOneKey(t *testing.T) {
	for _, order := range []string{"motion-first", "source-first"} {
		t.Run(order, func(t *testing.T) {
			a, b := ui.NewSignal(""), ui.NewSignal("")
			source := ui.NewSignal(a)
			reduce := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					ed := input.FloatInput(nil, input.FloatOptions{
						Label: "Workspace", ValueFunc: source.Get, ReduceMotionFunc: reduce.Get,
					})
					ed.OnTextKey(func(k ui.TextKey) bool {
						if k.Key != ui.KeyUp {
							return false
						}
						if order == "motion-first" {
							reduce.Set(false)
							source.Set(b)
						} else {
							source.Set(b)
							reduce.Set(false)
						}
						return true
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
			field := h.MustAccessByRole(ui.RoleTextField, "Workspace")
			tok := h.Tokens().Peek()
			area := field.Bounds
			rest, ok := paintedTintBounds(h.Image(), area, tok.Text.Muted, tok.Surface.Canvas)
			if !ok {
				t.Fatal("missing resting label")
			}
			h.MustFocus("Workspace")
			h.SettleFrames(2)
			h.Key(0, ui.KeyUp)
			ink, found := paintedTintBounds(h.Image(), area, tok.Text.Muted, tok.Surface.Canvas)
			if source.Peek() != b || reduce.Peek() || h.Focused("Workspace") || h.Animating() || !found || absf(ink.Y-rest.Y) > 1 {
				t.Fatalf("new draft did not settle on first frame: focused=%t animating=%t rest=%v ink=%v", h.Focused("Workspace"), h.Animating(), rest, ink)
			}
		})
	}
}

func TestFloatInputRevealGlyphFollowsSize(t *testing.T) {
	for _, initial := range []theme.ControlSize{theme.ControlSmall, theme.ControlLarge} {
		next := theme.ControlLarge
		if initial == next {
			next = theme.ControlSmall
		}
		size := ui.NewSignal(initial)
		ink := func(h *testkit.Harness) ui.Rect {
			t.Helper()
			bounds := h.MustAccessByRole(ui.RoleButton, "Show password").Bounds
			r, ok := paintedBounds(h.Image(), bounds, h.Tokens().Peek().Surface.Canvas)
			if !ok {
				t.Fatal("missing reveal icon")
			}
			return r
		}
		render := func(o input.FloatOptions) *testkit.Harness {
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(24), theme.Style(func(tok *theme.Tokens) s.Attr {
					return s.Background(tok.Surface.Canvas)
				})).Children(func() {
					o.Password, o.Reveal, o.ReduceMotion = true, ui.NewSignal(false), true
					input.FloatInput(ui.NewSignal(""), o)
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight))
			h.SetLocale("en")
			return h
		}
		h := render(input.FloatOptions{SizeFunc: size.Get})
		before := ink(h)
		size.Set(next)
		h.Frame()
		got := ink(h)
		want := ink(render(input.FloatOptions{Size: next}))
		if got != want || before.W == got.W {
			t.Errorf("size %v to %v: icon=%v, want %v (before=%v)", initial, next, got, want, before)
		}
		h.MustFocus("Show password")
		h.KeyPress(0, ui.KeySpace)
		size.Set(initial)
		h.Frame()
		h.KeyRelease(0, ui.KeySpace)
		if !h.Focused("Hide password") {
			t.Fatal("resizing interrupted password activation or focus")
		}
	}
}

func TestFloatInputKeepsCaptionLinks(t *testing.T) {
	errText, help := ui.NewSignal("Unavailable"), ui.NewSignal("Pick another")
	var field ui.Element
	h := testkit.New(t, func() {
		field = ui.Column().Style(s.Width(300))
		field.Children(func() {
			input.FloatInput(nil, input.FloatOptions{Label: "Account", ErrorFunc: errText.Get, HelpFunc: help.Get})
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
