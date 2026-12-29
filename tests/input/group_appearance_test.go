package input_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGroupFocusDrivenAppearance(t *testing.T) {
	active := ui.NewSignal(false)
	v := ui.NewSignal("123")
	gains := 0

	h := testkit.New(t, func() {
		g := input.Group("G", func() []input.InputSegment {
			o := input.Options{Label: prop.Str("Phone")}

			if !active.Get() {
				o.Appearance = input.Borderless
			}

			return []input.InputSegment{
				{ID: "p", Value: v, Options: o},
			}
		})

		ui.Watch(g.FocusWithin, func(on, _ bool) {
			if on {
				gains++
			}

			// Limit feedback so an accidental remount fails without hanging.
			if gains < 12 {
				active.Set(on)
			}
		})
	})

	h.MustFocus("Phone")
	h.SettleFrames(3)

	if gains != 1 || !h.Focused("Phone") {
		t.Fatalf("focus gains=%d", gains)
	}
}

func TestGroupLiveAppearance(t *testing.T) {
	app := ui.NewSignal(input.Borderless)
	pass := ui.NewSignal(false)
	phone := ui.NewSignal("123")
	secret := ui.NewSignal("abc")
	disabled := ui.NewSignal(false)
	extra := ui.NewSignal(false)
	var a, b ui.Element
	h := testkit.New(t, func() {
		input.Group("Account", func() []input.InputSegment {
			o := input.Options{Label: prop.Str("Phone"), Appearance: app.Get(), Prefix: prop.Str("+"), Suffix: prop.Str("ext")}
			rows := []input.InputSegment{
				{ID: "phone", Value: phone, Options: o, Ref: &a},
				{ID: "secret", Value: secret, Options: input.Options{Label: prop.Str("Secret"), Appearance: app.Get(), Password: true, Reveal: pass}, Disabled: disabled.Get, Ref: &b},
			}
			if extra.Get() {
				rows = append(rows, input.InputSegment{ID: "other", Options: input.Options{Label: prop.Str("Other")}})
			}
			return rows
		})
	})
	first, second := a, b
	h.MustClick("Phone")
	h.Key(0, ui.KeyEnd)
	h.Type("4")
	h.Key(ui.Shift, ui.KeyLeft)
	change := func(next input.Appearance) {
		t.Helper()
		c := h.TextInputState().Client
		if c == nil {
			// Masked passwords do not expose a text client.
			if !h.Focused("Secret") || pass.Peek() {
				t.Fatal("missing focused client")
			}
			app.Set(next)
			h.Frame()
			if a != first || b != second || !h.Focused("Secret") {
				t.Fatal("password field replaced")
			}
			return
		}
		sel := c.Selection()
		mark, marked := c.MarkedRange()
		app.Set(next)
		h.Frame()
		if a != first || b != second || h.TextInputState().Client != c || sel != c.Selection() {
			t.Fatal("appearance replaced editor, focus or selection")
		}
		if got, ok := c.MarkedRange(); ok != marked || got != mark {
			t.Fatalf("mark changed from %v to %v", mark, got)
		}
	}
	change(input.Outlined)
	h.Key(ui.Ctrl, ui.KeyZ)
	if phone.Peek() != "123" {
		t.Fatalf("undo=%q", phone.Peek())
	}
	h.Compose("ni", 2)
	if _, ok := h.TextInputState().Client.MarkedRange(); !ok {
		t.Fatal("missing preedit")
	}
	change(input.Underlined)
	h.Type("你")
	if got := phone.Peek(); got != "123你" {
		t.Fatalf("committed text = %q", got)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Secret") {
		t.Fatal("tab skipped password")
	}
	h.Key(0, ui.KeyEnd)
	h.Key(ui.Shift, ui.KeyLeft)
	change(input.Filled)
	h.Type("d")
	if secret.Peek() != "abd" {
		t.Fatalf("password selection lost: %q", secret.Peek())
	}
	disabled.Set(true)
	h.SettleFrames(2)
	if !h.Focused("Phone") {
		t.Fatal("lost focus on disable")
	}
	rng := rand.New(rand.NewPCG(23, 77))
	deadline := time.Now().Add(5 * time.Second)
	for i := range 100 {
		if time.Now().After(deadline) {
			t.Fatalf("timed out at step %d", i)
		}
		switch rng.IntN(7) {
		case 0:
			extra.Set(!extra.Peek())
		case 1:
			disabled.Set(!disabled.Peek())
		case 2:
			h.SetWindowHidden(true)
			app.Set(input.Borderless)
			h.Frame()
			h.SetWindowHidden(false)
		case 3:
			h.MustFocus("Phone")
		case 4:
			if !disabled.Peek() {
				h.MustClick("Secret")
			}
		case 5:
			h.Key(0, ui.KeyLeft)
		case 6:
			pass.Set(!pass.Peek())
		}
		h.SettleFrames(2)
		if !h.Focused("Secret") && !h.Focused("Phone") {
			h.MustFocus("Phone")
		}
		change(input.Appearance(rng.IntN(4)))
	}
}

func TestGroupAppearanceMatchesStatic(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		app := ui.NewSignal(input.Outlined)
		val := ui.NewSignal("123")
		reveal := ui.NewSignal(false)
		segments := func() []input.InputSegment {
			return []input.InputSegment{
				{ID: "prefix", Value: val, Options: input.Options{Appearance: app.Get(), Icon: icons.Search, Prefix: prop.Str("ABC"), Suffix: prop.Str("USD")}},
				{ID: "password", Value: val, Options: input.Options{Appearance: app.Get(), Password: true, Reveal: reveal}},
			}
		}
		mount := func(live bool) *testkit.Harness {
			return testkit.New(t, func() {
				if live {
					input.Group("Details", segments)
				} else {
					input.Group("Details", ui.Untrack(segments))
				}
			}, testkit.WithMode(mode), testkit.WithSize(420, 70), testkit.WithReduceMotion(true))
		}
		live := mount(true)
		for _, face := range []input.Appearance{input.Borderless, input.Underlined, input.Filled, input.Outlined} {
			app.Set(face)
			live.SettleFrames(2)
			fixed := mount(false)
			fixed.SettleFrames(2)
			if !testkit.ImagesEqual(live.SnapshotRGBA(), fixed.SnapshotRGBA()) {
				t.Errorf("mode %v appearance %v: live and static groups differ", mode, face)
			}
		}
	}
}
