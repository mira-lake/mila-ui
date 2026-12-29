package numberinput_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCompositionHostReload(t *testing.T) {
	for _, kind := range []string{"decimal", "number", "auto"} {
		for _, tc := range []struct {
			name, host, want   string
			valueFirst, reject bool
			changes            []string
		}{
			{"blur first", "5", "5", false, false, nil},
			{"host first", "5", "5", true, false, nil},
			{"same value", "1", "12", false, false, []string{"12"}},
			{"rejected", "1", "1", false, true, []string{"12"}},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				value := ui.NewSignal("1")
				var changes []string
				change := func(v string) {
					changes = append(changes, v)
					if tc.reject {
						value.Set("1")
					}
				}
				label := prop.Str("Price")
				h := testkit.New(t, func() {
					title := ui.TextInput(ui.NewSignal("item")).Label("Name")
					switch kind {
					case "decimal":
						numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: label, OnChange: change})
					case "number":
						numberinput.NumberInput(value, numberinput.NumberOptions{Label: label, Max: "15", ClampOnBlur: true, OnChange: change})
					case "auto":
						numberinput.AutoValue(value, numberinput.AutoValueOptions{Label: label, AutoValue: prop.Str("auto"), OnChange: change})
					}
					ui.Shortcut(ui.Cmd, ui.KeyR, func() {
						if tc.valueFirst {
							value.Set(tc.host)
						}
						title.Focus()
						if !tc.valueFirst {
							value.Set(tc.host)
						}
					})
				})
				h.MustClick("Price")
				if kind == "decimal" {
					h.MustClickRole(ui.RoleTextField, "Price")
				}
				h.Key(0, ui.KeyEnd)
				h.Compose("2", 1)
				if value.Peek() != "1" || len(changes) != 0 {
					t.Fatal("preedit leaked")
				}
				if c := h.TextInputState().Client; c == nil {
					t.Fatal("no client")
				} else if _, ok := c.MarkedRange(); !ok {
					t.Fatal("no preedit")
				}
				h.Key(ui.Cmd, ui.KeyR)
				h.SettleFrames(3)
				if !h.Focused("Name") || value.Peek() != tc.want || !slices.Equal(changes, tc.changes) {
					t.Fatalf("focus=%t host=%q changes=%q", h.Focused("Name"), value.Peek(), changes)
				}
				if kind == "decimal" {
					if got := h.MustAccessByRole(ui.RoleTextField, "Price").Value; got != tc.want {
						t.Errorf("field=%q", got)
					}
				}
			})
		}
	}
}

func TestDecimalHostReplacementCancelsPreedit(t *testing.T) {
	for _, tc := range []struct{ name, initial, step, host, display string }{
		{"clear", "10", "", "", ""},
		{"equivalent", "1.00", "0.01", "1", "1.00"},
		{"continue", "10", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.initial)
			var changes []string
			h := testkit.New(t, func() {
				numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Price"), Step: tc.step, OnChange: func(next string) { changes = append(changes, next) }})
				ui.Button("Other")
			})
			h.MustClickRole(ui.RoleTextField, "Price")
			if tc.host == "" {
				h.Key(ui.Ctrl, ui.KeyA)
			} else {
				h.Key(0, ui.KeyEnd)
			}
			h.Compose("2", 1)
			client := h.TextInputState().Client
			if _, marked := client.MarkedRange(); !marked {
				t.Fatal("missing preedit")
			}
			value.Set(tc.host)
			h.Frame()
			if _, marked := client.MarkedRange(); marked || !h.Focused("Price") {
				t.Error("expected focused field without preedit")
			}
			if tc.name == "continue" {
				h.SettleFrames(3)
				if h.TextInputState().NoInputMethod {
					t.Fatal("input method did not resume")
				}
				h.Type("7")
				if value.Peek() != "7" || !slices.Equal(changes, []string{"7"}) {
					t.Fatalf("value=%q changes=%q", value.Peek(), changes)
				}
				h.Command("undo")
				if got := h.MustAccessByRole(ui.RoleTextField, "Price"); got.Value != "" || !got.Focused {
					t.Fatalf("undo restored %q", got.Value)
				}
				return
			}
			h.MustClick("Other")
			got := h.MustAccessByRole(ui.RoleTextField, "Price")
			if value.Peek() != tc.host || got.Invalid || got.Value != tc.display || len(changes) != 0 {
				t.Fatalf("value=%q display=%q invalid=%t changes=%q", value.Peek(), got.Value, got.Invalid, changes)
			}
		})
	}
}
