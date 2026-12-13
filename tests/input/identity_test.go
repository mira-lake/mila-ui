package input_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestInputReturnedEditorRetainsIdentityAcrossDecorations(t *testing.T) {
	value := ui.NewSignal("")
	decorated := ui.NewSignal(false)
	visible := ui.NewSignal(false)
	var editor *ui.TextInputElement
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			editor = input.PasswordInput(value, input.Options{
				Label:  prop.Str("Draft"),
				Reveal: visible,
				Icon: func() *ui.SVG {
					if decorated.Get() {
						return icons.Search()
					}
					return nil
				},
				EndIcon: func() *ui.SVG {
					if decorated.Get() {
						return icons.Mail()
					}
					return nil
				},
				Prefix: func() string {
					if decorated.Get() {
						return "$"
					}
					return ""
				},
				Suffix: func() string {
					if decorated.Get() {
						return "USD"
					}
					return ""
				},
			}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(340, 100))

	if err := h.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	h.Type("local-only")
	decorated.Set(true)
	visible.Set(true)
	h.Frame()
	if !editor.Valid() || !h.Focused("Draft") || changes != 1 {
		t.Fatal("decoration/visibility change remounted the editor or repeated OnChange")
	}
	info, ok := h.AccessByRole(ui.RoleTextField, "Draft")
	if !ok || info.Password || info.Value != value.Peek() {
		t.Fatal("returned editor does not expose the current native field")
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(ui.Ctrl, ui.KeyC)
	if h.Clipboard() != value.Peek() {
		t.Fatal("revealed field did not retain native copy")
	}
	h.Key(ui.Ctrl, ui.KeyZ)
	if value.Peek() != "" || !editor.Valid() {
		t.Fatalf("appearance/reveal discarded native undo: value=%q valid=%v", value.Peek(), editor.Valid())
	}
	h.Type("after-undo")
	if value.Peek() != "after-undo" || changes != 2 || !editor.Valid() {
		t.Fatalf("appearance/reveal discarded callback ownership: value=%q changes=%d valid=%v", value.Peek(), changes, editor.Valid())
	}
}

func TestSecretIntentRemainsWriteOnlyAndDoesNotConsumeDraft(t *testing.T) {
	for _, tc := range []struct {
		edit input.SecretEdit
		want input.SecretIntent
	}{
		{edit: input.SecretEdit{}, want: input.KeepSecret},
		{edit: input.SecretEdit{NewValue: "synthetic-local"}, want: input.ReplaceSecret},
		{edit: input.SecretEdit{Clear: true}, want: input.RemoveSecret},
		{edit: input.SecretEdit{NewValue: "synthetic-local", Clear: true}, want: input.RemoveSecret},
	} {
		before := tc.edit
		if got := tc.edit.Intent(); got != tc.want || tc.edit != before {
			t.Fatalf("intent=%v want=%v; draft mutated=%v", got, tc.want, tc.edit != before)
		}
	}
}

func TestInputControlsSettleWithoutIdleWork(t *testing.T) {
	value := ui.NewSignal("")
	number := ui.NewSignal("1.00")
	code := input.NewCodeInput(6)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			input.ActionInput(value, input.ActionInputOptions{Input: input.Options{Label: prop.Str("Query")}, Action: prop.Str("Find"), OnSubmit: func(string) {}})
			input.CodeInput(code, input.CodeInputOptions{Label: prop.Str("Code")})
			input.DecimalInput(number, input.DecimalInputOptions{Label: prop.Str("Amount"), Step: "0.01"})
		})
	}, testkit.WithSize(340, 200))

	h.Advance(time.Second)
	h.AssertBudget("resting inputs idle", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
		Painted:  testkit.Zero,
	}, func() {
		h.Advance(time.Second)
	})
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("unfocused inputs kept requesting frames at rest: animating=%v frameRequested=%v", h.Animating(), h.FrameRequested())
	}
}

func BenchmarkInputWarmFrame(b *testing.B) {
	for _, kind := range []string{"decorated", "action", "code", "decimal"} {
		b.Run(kind, func(b *testing.B) {
			value := ui.NewSignal("12.50")
			code := input.NewCodeInput(6)
			h := testkit.New(b, func() {
				ui.Column().Style(s.Width(300)).Children(func() {
					switch kind {
					case "decorated":
						input.Input(value, input.Options{Label: prop.Str("Amount"), Prefix: prop.Str("$"), Suffix: prop.Str("USD"), Icon: icons.Search})
					case "action":
						input.ActionInput(value, input.ActionInputOptions{Input: input.Options{Label: prop.Str("Query")}, Action: prop.Str("Find"), OnSubmit: func(string) {}})
					case "code":
						input.CodeInput(code, input.CodeInputOptions{Label: prop.Str("Code"), Uppercase: true})
					case "decimal":
						input.DecimalInput(value, input.DecimalInputOptions{Label: prop.Str("Amount"), Step: "0.05"})
					}
				})
			}, testkit.WithSize(340, 100))
			h.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				h.Frame()
			}
		})
	}
}
