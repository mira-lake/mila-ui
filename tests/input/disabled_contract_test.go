package input_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDisabledContractAllControls(t *testing.T) {
	t.Run("Input", func(t *testing.T) {
		val := ui.NewSignal("abc")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.Input(val, input.Options{Label: prop.Str("Name")}).
					OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Name"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("x")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("PasswordInput", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.PasswordInput(val, input.Options{
					Label:  prop.Str("Password"),
					Reveal: reveal,
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Password"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("1")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("SearchInput", func(t *testing.T) {
		val := ui.NewSignal("hello")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.SearchInput(val, input.SearchOptions{
					Label: prop.Str("Search"),
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Search"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("q")
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("ActionInput", func(t *testing.T) {
		val := ui.NewSignal("query")
		submits := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.ActionInput(val, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Query")},
					Action:   prop.Str("Run"),
					OnSubmit: func(string) { submits++ },
				}).Element
			},
			Trigger: func(h *testkit.Harness) {
				if btn, ok := h.AccessByRole(ui.RoleButton, "Run"); ok {
					h.ClickAt(btn.Bounds.Center())
				}
			},
			Fires: func() int { return submits },
		})
	})

	t.Run("SelectInput", func(t *testing.T) {
		choice := ui.NewSignal("https")
		val := ui.NewSignal("example.com")
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return input.SelectInput(choice, val, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Host")},
				}).OnChange(func() { fires++ }).Element
			},
			Trigger: func(h *testkit.Harness) {
				if field, ok := h.AccessByRole(ui.RoleTextField, "Host"); ok {
					h.ClickAt(field.Bounds.Center())
					h.Type("a")
				}
			},
			Fires: func() int { return fires },
		})
	})
}

func TestChainedDisabledSyncsSiblingButtonsAndChromeBidirectionally(t *testing.T) {
	t.Run("PasswordInput reveal button", func(t *testing.T) {
		val := ui.NewSignal("secret")
		reveal := ui.NewSignal(false)
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.PasswordInput(val, input.Options{
					Label:  prop.Str("Secret"),
					Reveal: reveal,
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		btn := h.MustAccessByRole(ui.RoleButton, "Show password")
		if btn.Disabled {
			t.Fatal("reveal button disabled initially")
		}
		dis.Set(true)
		h.SettleFrames(2)
		btn = h.MustAccessByRole(ui.RoleButton, "Show password")
		if !btn.Disabled {
			t.Fatal("chained Disabled(true) did not disable reveal button")
		}
		h.ClickAt(btn.Bounds.Center())
		if reveal.Peek() {
			t.Fatal("disabled reveal button toggled")
		}
		dis.Set(false)
		h.SettleFrames(2)
		btn = h.MustAccessByRole(ui.RoleButton, "Show password")
		if btn.Disabled {
			t.Fatal("chained Disabled(false) did not re-enable reveal button")
		}
		h.MustClick("Show password")
		if !reveal.Peek() {
			t.Fatal("re-enabled reveal button did not toggle")
		}
	})

	t.Run("SearchInput clear button", func(t *testing.T) {
		query := ui.NewSignal("hello")
		dis := ui.NewSignal(false)
		clears := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.SearchInput(query, input.SearchOptions{
					Label:   prop.Str("Search"),
					OnClear: func() { clears++ },
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)

		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
			t.Fatal("Clear search missing when enabled and non-empty")
		}
		dis.Set(true)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); ok {
			t.Fatal("chained Disabled(true) left Clear search visible")
		}
		dis.Set(false)
		h.SettleFrames(2)
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear search"); !ok {
			t.Fatal("chained Disabled(false) did not restore Clear search")
		}
		h.MustClick("Clear search")
		if query.Peek() != "" || clears != 1 {
			t.Fatalf("Clear search after re-enable failed: query=%q clears=%d", query.Peek(), clears)
		}
	})

	t.Run("ActionInput action button", func(t *testing.T) {
		val := ui.NewSignal("cmd")
		dis := ui.NewSignal(false)
		submits := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				input.ActionInput(val, input.ActionInputOptions{
					Input:    input.Options{Label: prop.Str("Command")},
					Action:   prop.Str("Run"),
					OnSubmit: func(string) { submits++ },
				}).Disabled(dis)
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		dis.Set(true)
		h.SettleFrames(2)
		btn := h.MustAccessByRole(ui.RoleButton, "Run")
		if !btn.Disabled {
			t.Fatal("chained Disabled(true) did not disable ActionInput button")
		}
		h.ClickAt(btn.Bounds.Center())
		if submits != 0 {
			t.Fatal("disabled ActionInput button fired")
		}
		dis.Set(false)
		h.SettleFrames(2)
		if h.MustAccessByRole(ui.RoleButton, "Run").Disabled {
			t.Fatal("chained Disabled(false) did not re-enable ActionInput button")
		}
		h.MustClick("Run")
		if submits != 1 {
			t.Fatalf("re-enabled ActionInput button failed: submits=%d", submits)
		}
	})

	t.Run("SelectInput choice trigger", func(t *testing.T) {
		scheme := ui.NewSignal("https")
		host := ui.NewSignal("example.com")
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(300), s.Padding(12)).Children(func() {
				input.SelectInput(scheme, host, input.SelectInputOptions{
					SelectLabel: prop.Str("Scheme"),
					Choices:     func() []string { return []string{"https", "http"} },
					Input:       input.Options{Label: prop.Str("Host")},
				}).Disabled(dis)
			})
		}, testkit.WithSize(340, 160), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		dis.Set(true)
		h.SettleFrames(2)
		if info, ok := h.AccessNamed("Scheme"); !ok || !info.Disabled {
			t.Fatalf("chained Disabled(true) did not disable SelectInput choice trigger: ok=%v info=%+v", ok, info)
		}
		dis.Set(false)
		h.SettleFrames(2)
		if info, ok := h.AccessNamed("Scheme"); !ok || info.Disabled {
			t.Fatalf("chained Disabled(false) did not re-enable SelectInput choice trigger: ok=%v info=%+v", ok, info)
		}
		h.MustClick("Scheme")
		h.MustClick("http")
		if scheme.Peek() != "http" {
			t.Fatalf("re-enabled SelectInput choice failed: scheme=%q", scheme.Peek())
		}
	})

	t.Run("InputGroup per-segment Disabled", func(t *testing.T) {
		area := ui.NewSignal("021")
		phone := ui.NewSignal("1234")
		areaDis := ui.NewSignal(true)
		h := testkit.New(t, func() {
			input.Group("Contact", []input.InputSegment{
				{ID: "area", Value: area, Width: 88, Disabled: areaDis.Get, Options: input.Options{Label: prop.Str("Area")}},
				{ID: "phone", Value: phone, Options: input.Options{Label: prop.Str("Phone")}},
			})
		}, testkit.WithSize(340, 100))
		h.SettleFrames(2)

		if !h.MustAccessByRole(ui.RoleTextField, "Area").Disabled {
			t.Fatal("InputSegment.Disabled did not disable Area segment")
		}
		if h.MustAccessByRole(ui.RoleTextField, "Phone").Disabled {
			t.Fatal("InputSegment.Disabled leaked to sibling Phone segment")
		}
		h.MustClick("Phone")
		h.Key(0, ui.KeyEnd)
		h.Type("5")
		if phone.Peek() != "12345" {
			t.Fatalf("enabled Phone segment failed: %q", phone.Peek())
		}
		areaDis.Set(false)
		h.SettleFrames(2)
		if h.MustAccessByRole(ui.RoleTextField, "Area").Disabled {
			t.Fatal("Area segment remained disabled after clearing InputSegment.Disabled")
		}
		h.MustClick("Area")
		h.Key(0, ui.KeyEnd)
		h.Type("0")
		if area.Peek() != "0210" {
			t.Fatalf("re-enabled Area segment failed: %q", area.Peek())
		}
	})
}
