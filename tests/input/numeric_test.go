package input_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
)

func TestDecimalInputRetainsInvalidDraftAndReportsOnlyValidChanges(t *testing.T) {
	value := "0.10"
	disabled := false
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(300).Gap(8).Children(func() {
			c.Key("amount")
			input.DecimalInput(c, &value, input.DecimalInputOptions{
				Label: "Amount", Min: "0.00", Max: "1.00", Step: "0.05", Disabled: disabled,
			}).OnChange(func() { changes = append(changes, value) })
			ui.Button(c, "Leave field")
		})
	}, 340, 150)
	if err := tt.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"0.123", "2.00", "invalid"} {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(text)
		// Native DecimalInput labels its composite; its inner text field
		// remains unnamed without a native Field wrapper.
		info, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok || !info.Invalid || info.Value != text || value != "0.10" || len(changes) != 0 {
			t.Fatalf("invalid numeric draft was adopted or lost: text=%q value=%q info=%+v changes=%q", text, value, info, changes)
		}
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("0.2")
	if value != "0.20" || !slices.Equal(changes, []string{"0.20"}) {
		t.Fatalf("valid numeric input did not report the canonical value once: value=%q changes=%q", value, changes)
	}
	tt.Key(0, ui.KeyUp)
	if value != "0.25" || !slices.Equal(changes, []string{"0.20", "0.25"}) {
		t.Fatalf("native exact stepping repeated or lost a callback: value=%q changes=%q", value, changes)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if err := tt.Click("Leave field"); err != nil {
		t.Fatal(err)
	}
	info, _ := tt.AccessByRole(ui.RoleTextField, "")
	if info.Value != "0.25" || value != "0.25" || len(changes) != 2 {
		t.Fatal("empty native edit did not restore its last value on blur")
	}
	disabled = true
	tt.Frame()
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Type("0.50")
	if value != "0.25" || len(changes) != 2 {
		t.Fatal("disabled numeric composite changed its value")
	}
}
