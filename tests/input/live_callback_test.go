package input_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchAndPasswordRevealLiveDisabledGuards(t *testing.T) {
	t.Run("ancestor disabled blocks SearchInput clear button and Escape", func(t *testing.T) {
		query := ui.NewSignal("active")
		disabled := ui.NewSignal(false)
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260)).Disabled(disabled).Children(func() {
				input.SearchInput(query, input.SearchOptions{
					Label:   prop.Str("Search"),
					OnClear: func() { clears++ },
				})
			})
		}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if err := h.Click("Search"); err != nil {
			t.Fatal(err)
		}
		disabled.Set(true)
		h.Frame()
		h.Key(0, ui.KeyEscape)
		if query.Peek() != "active" || clears != 0 {
			t.Fatalf("ancestor-disabled Escape cleared query: query=%q clears=%d", query.Peek(), clears)
		}
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("clear button should stay hidden when ancestor is disabled")
		}
	})

	t.Run("ancestor disable blocks password reveal click and re-enable restores it", func(t *testing.T) {
		secret := ui.NewSignal("local-secret")
		reveal := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			parent := ui.Column().Style(s.Width(260)).Disabled(disabled)
			parent.Children(func() {
				input.PasswordInput(secret, input.Options{
					Label:  prop.Str("Password"),
					Reveal: reveal,
				})
			})
		}, testkit.WithSize(320, 100))
		h.SetLocale("en")

		revBtn := h.MustAccessByRole(ui.RoleButton, "Show password")
		disabled.Set(true)
		h.SettleFrames(2)
		h.ClickAt(revBtn.Bounds.Center())
		if !disabled.Peek() || reveal.Peek() {
			t.Fatalf("ancestor disable allowed reveal toggle: disabled=%v reveal=%v", disabled.Peek(), reveal.Peek())
		}
		disabled.Set(false)
		h.SettleFrames(2)
		if err := h.Click("Show password"); err != nil {
			t.Fatal(err)
		}
		if !reveal.Peek() {
			t.Fatal("re-enabled reveal toggle failed")
		}
	})
}

func TestActionSearchPasswordOwnerSwapIsolation(t *testing.T) {
	t.Run("ActionInput button press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			name := "A-to-B"
			if bounceBack {
				name = "A-to-B-to-A"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
				active := ui.NewSignal(a)
				var submitted []string
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(300)).Children(func() {
						ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
							input.ActionInput(sig, input.ActionInputOptions{
								Input:    input.Options{Label: prop.Str("Query")},
								Action:   prop.Str("Find"),
								OnSubmit: func(v string) { submitted = append(submitted, v) },
							})
						})
					})
				}, testkit.WithSize(340, 100))
				h.SetLocale("en")

				btn := h.MustAccessByRole(ui.RoleButton, "Find")
				pt := btn.Bounds.Center()
				h.Press(pt, 0)
				active.Set(b)
				h.Frame()
				if bounceBack {
					active.Set(a)
					h.Frame()
				}
				h.Release(pt)
				if len(submitted) != 0 {
					t.Fatalf("stale button press survived %s swap: submitted=%q", name, submitted)
				}
				if err := h.Click("Find"); err != nil {
					t.Fatal(err)
				}
				want := "beta"
				if bounceBack {
					want = "alpha"
				}
				if !slices.Equal(submitted, []string{want}) {
					t.Fatalf("fresh click after %s = %q, want [%q]", name, submitted, want)
				}
			})
		}
	})

	t.Run("ActionInput Enter targets new owner after DynamicOn remount", func(t *testing.T) {
		for _, readOnly := range []bool{false, true} {
			name := "editable"
			if readOnly {
				name = "readonly"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("alpha"), ui.NewSignal("beta")
				active := ui.NewSignal(a)
				var submitted []string
				h := testkit.New(t, func() {
					ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
						input.ActionInput(sig, input.ActionInputOptions{
							Input:    input.Options{Label: prop.Str("Query"), ReadOnly: prop.Flag(readOnly)},
							Action:   prop.Str("Find"),
							OnSubmit: func(v string) { submitted = append(submitted, v) },
						})
					})
				}, testkit.WithSize(340, 100))
				h.SetLocale("en")
				if err := h.Click("Query"); err != nil {
					t.Fatal(err)
				}
				active.Set(b)
				h.Frame()
				h.Key(0, ui.KeyEnter)
				if !slices.Equal(submitted, []string{"beta"}) {
					t.Fatalf("Enter (%s) after remount = %q, want [beta]", name, submitted)
				}
			})
		}
	})

	t.Run("SearchInput clear button press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			name := "A-to-B"
			if bounceBack {
				name = "A-to-B-to-A"
			}
			t.Run(name, func(t *testing.T) {
				a, b := ui.NewSignal("first"), ui.NewSignal("second")
				active := ui.NewSignal(a)
				clears := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
							input.SearchInput(sig, input.SearchOptions{
								Label:   prop.Str("Search"),
								OnClear: func() { clears++ },
							})
						})
					})
				}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				btn := h.MustAccessByRole(ui.RoleButton, "Clear search")
				pt := btn.Bounds.Center()
				h.Press(pt, 0)
				active.Set(b)
				h.Frame()
				if bounceBack {
					active.Set(a)
					h.Frame()
				}
				h.Release(pt)
				if a.Peek() != "first" || b.Peek() != "second" || clears != 0 {
					t.Fatalf("stale clear press survived %s swap: a=%q b=%q clears=%d", name, a.Peek(), b.Peek(), clears)
				}
			})
		}
	})

	t.Run("PasswordInput reveal press isolated across A->B and A->B->A", func(t *testing.T) {
		for _, bounceBack := range []bool{false, true} {
			swapName := "A-to-B"
			if bounceBack {
				swapName = "A-to-B-to-A"
			}
			t.Run(swapName, func(t *testing.T) {
				type pair struct {
					val *ui.Signal[string]
					rev *ui.Signal[bool]
				}
				valA, valB := ui.NewSignal("secret-a"), ui.NewSignal("secret-b")
				revA, revB := ui.NewSignal(false), ui.NewSignal(false)
				active := ui.NewSignal(pair{val: valA, rev: revA})
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						ui.DynamicOn(active.Get, func(p pair) {
							input.PasswordInput(p.val, input.Options{
								Label:  prop.Str("Password"),
								Reveal: p.rev,
							})
						})
					})
				}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				btn := h.MustAccessByRole(ui.RoleButton, "Show password")
				pt := btn.Bounds.Center()
				h.Press(pt, 0)
				active.Set(pair{val: valB, rev: revB})
				h.Frame()
				if bounceBack {
					active.Set(pair{val: valA, rev: revA})
					h.Frame()
				}
				h.Release(pt)
				if revA.Peek() || revB.Peek() {
					t.Fatalf("stale reveal press survived %s swap: revA=%v revB=%v", swapName, revA.Peek(), revB.Peek())
				}
			})
		}
	})
}
