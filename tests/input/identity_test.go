package input_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestInputReturnedEditorRetainsIdentityAcrossDecorations(t *testing.T) {
	value := ""
	decorated, visible := false, false
	var handle ui.Handle
	var id uint64
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Children(func() {
			c.Key("draft")
			o := input.InputOptions{Label: "Draft", Reveal: &visible}
			if decorated {
				o.Icon, o.EndIcon = icons.Search(), icons.Mail()
				o.Prefix, o.Suffix = "$", "USD"
				o.Appearance = input.InputFilled
			}
			editor := input.PasswordInput(c, &value, o).Bind(&handle).OnChange(func() { changes++ })
			id = editor.ID()
		})
	}, 340, 100)
	if err := tt.Click("Draft"); err != nil {
		t.Fatal(err)
	}
	tt.Type("local-only")
	originalID := id
	decorated, visible = true, true
	tt.Frame()
	if id != originalID || !tt.Focused("Draft") || changes != 1 {
		t.Fatal("decoration/visibility change remounted the editor or repeated OnChange")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "Draft")
	if !ok || info.Password || info.Value != value {
		t.Fatal("returned editor does not expose the current native field")
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(ui.Ctrl, ui.KeyC)
	if tt.Clipboard() != value {
		t.Fatal("revealed field did not retain native copy")
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if value != "" || changes != 2 || id != originalID {
		t.Fatal("appearance/reveal discarded native undo or callback ownership")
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

func TestInputControlsSettleWithoutIdleViewRebuilds(t *testing.T) {
	value, number := "", "1.00"
	code := input.NewCodeInput(6)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Width(300).Gap(8).Children(func() {
			c.Key("action")
			input.ActionInput(c, &value, input.ActionInputOptions{Input: input.InputOptions{Label: "Query"}, Action: "Find", Submit: func(string) {}})
			c.Key("code")
			input.CodeInput(c, code, input.CodeInputOptions{Label: "Code"})
			c.Key("number")
			input.DecimalInput(c, &number, input.DecimalInputOptions{Label: "Amount", Step: "0.01"})
		})
	}, 340, 200)
	tt.Advance(time.Second)
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("unfocused inputs kept rebuilding at rest: builds=%d -> %d pending=%v", before, builds, tt.FramePending())
	}
}

func BenchmarkInputWarmFrame(b *testing.B) {
	for _, kind := range []string{"decorated", "action", "code", "decimal"} {
		b.Run(kind, func(b *testing.B) {
			value := "12.50"
			code := input.NewCodeInput(6)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(300).Children(func() {
					switch kind {
					case "decorated":
						input.Input(c, &value, input.InputOptions{Label: "Amount", Prefix: "$", Suffix: "USD", Icon: icons.Search()})
					case "action":
						input.ActionInput(c, &value, input.ActionInputOptions{Input: input.InputOptions{Label: "Query"}, Action: "Find", Submit: func(string) {}})
					case "code":
						input.CodeInput(c, code, input.CodeInputOptions{Label: "Code", Uppercase: true})
					case "decimal":
						input.DecimalInput(c, &value, input.DecimalInputOptions{Label: "Amount", Step: "0.05"})
					}
				})
			}, 340, 100)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}
