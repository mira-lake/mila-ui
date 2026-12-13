package input_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCompositeEditorRetiresCaret(t *testing.T) {
	for _, kind := range []string{"decimal", "number", "auto", "code"} {
		t.Run(kind, func(t *testing.T) {
			show := ui.NewSignal(true)
			value := ui.NewSignal("1")
			code := input.NewCodeInput(2)
			label := "Draft"
			if kind == "code" {
				label = "Code, digit 1"
			}
			var sibling *ui.TextInputElement
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Show(show, func() {
						switch kind {
						case "decimal":
							input.DecimalInput(value, input.DecimalInputOptions{Label: prop.Str(label)})
						case "number":
							input.NumberInput(value, input.NumberOptions{Label: prop.Str(label)})
						case "auto":
							input.AutoValue(value, input.AutoValueOptions{Label: prop.Str(label)})
						case "code":
							input.CodeInput(code, input.CodeInputOptions{Label: prop.Str("Code")})
						}
					})
					sibling = input.Input(nil, input.Options{Label: prop.Str("Sibling")})
				})
			}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			start := func() {
				t.Helper()
				h.ClickAt(h.MustAccessByRole(ui.RoleTextField, label).Bounds.Center())
				h.Key(0, ui.KeyEnd)
				h.Compose("ni", 2)
				if active, _ := h.TextInputActive(); !active || !h.Focused(label) || h.Timers() != 1 {
					t.Fatalf("before retirement: active=%t focused=%t timers=%d", active, h.Focused(label), h.Timers())
				}
			}
			start()
			show.Set(false)
			if h.Timers() != 0 || value.Peek() != "1" || code.Value() != "" {
				t.Fatalf("immediate retirement: timers=%d value=%q code=%q", h.Timers(), value.Peek(), code.Value())
			}

			show.Set(true)
			h.Frame()
			start()
			h.MustFocus("Sibling")
			h.Compose("ni", 2)
			next, ok := h.NextTimer()
			show.Set(false)
			if after, _ := h.NextTimer(); !ok || next != after || h.Timers() != 1 || !sibling.Focused() || !sibling.Composing() {
				t.Fatalf("sibling: timers=%d focused=%t composing=%t", h.Timers(), sibling.Focused(), sibling.Composing())
			}
		})
	}
}
