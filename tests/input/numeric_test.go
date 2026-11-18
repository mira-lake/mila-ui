package input_test

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestDecimalInputShowsNativeReasonAndStepsFromLastAcceptedValue(t *testing.T) {
	value := "12.50"
	var changes []string
	th := theme.Theme(true)
	var frame ui.Handle
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(th)
		ui.Column(c).Width(230).Padding(8).Children(func() {
			ui.Form(c, func() {
				ui.Field(c, "Amount", func() {
					input.DecimalInput(c, &value, input.DecimalInputOptions{
						Min: "0.00", Max: "20.00", Step: "0.05",
					}).Bind(&frame).OnChange(func() { changes = append(changes, value) })
					bounds = frame.Bounds(c)
				})
			})
		})
	}, 240, 140)
	tt.SetLocale("en")
	editor, ok := tt.AccessByRole(ui.RoleTextField, "Amount")
	if !ok {
		t.Fatal("host form label no longer names the numeric editor")
	}
	tt.ClickAt(editor.Bounds.X+10, editor.Bounds.Y+10)
	wantEdge := color.RGBA{R: th.Border.R, G: th.Border.G, B: th.Border.B, A: 255}
	for _, tc := range []struct{ draft, reason string }{
		{"25.00", "Enter 20.00 or less"},
		{"3.14159", "Use at most 2 decimal places"},
		{"abc", "Enter a number"},
	} {
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type(tc.draft)
		editor, _ := tt.AccessByRole(ui.RoleTextField, "Amount")
		reason, shown := tt.AccessByRole(ui.RoleText, tc.reason)
		if !editor.Invalid || editor.Description != tc.reason || !shown ||
			reason.Bounds.Y < editor.Bounds.Y+editor.Bounds.H || reason.Bounds.X+reason.Bounds.W > 230 ||
			value != "12.50" || len(changes) != 0 {
			t.Fatalf("draft %q: editor=%+v reason=%+v value=%q changes=%v", tc.draft, editor, reason, value, changes)
		}
		if edge := tt.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)); edge != wantEdge {
			t.Fatalf("draft %q has a competing outer focus edge: got %v, want %v", tc.draft, edge, wantEdge)
		}
	}
	tt.Key(0, ui.KeyDown)
	editor, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
	_, shown := tt.AccessByRole(ui.RoleText, "Enter a number")
	if editor.Invalid || shown || editor.Value != "12.45" || !slices.Equal(changes, []string{"12.45"}) {
		t.Fatalf("Down did not replace the invalid draft: editor=%+v changes=%v", editor, changes)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("abc")
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	editor, _ = tt.AccessByRole(ui.RoleTextField, "Amount")
	if editor.Invalid || editor.Value != "12.50" || !slices.Equal(changes, []string{"12.45", "12.50"}) {
		t.Fatalf("Increase did not replace the invalid draft: editor=%+v changes=%v", editor, changes)
	}
}
