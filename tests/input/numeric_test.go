package input_test

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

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
	tt.SetLocale("en")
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
	wantEdge := inputColor(theme.TokensFor(th).Border.Control)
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

func TestNumberInputRollsOnStepAndSwitchesCleanlyToNativeEdit(t *testing.T) {
	value := "9.00"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(260).Padding(16).Gap(12).Children(func() {
			c.Key("budget")
			input.NumberInput(c, &value, input.NumberOptions{
				Label:    "Budget",
				Prefix:   "$",
				Min:      "0.00",
				Max:      "20.00",
				Step:     "1.00",
				Scrub:    true,
				OnChange: func(v string) { changes = append(changes, v) },
			})
			ui.Button(c, "Done")
		})
	}, 320, 160)
	tt.SetLocale("en")

	if tt.FramePending() {
		t.Fatal("resting NumberInput scheduled animation frames")
	}

	// Clicking Increase steps exact decimal and starts per-digit rolling.
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value != "10.00" || !slices.Equal(changes, []string{"10.00"}) {
		t.Fatalf("Increase step failed: value=%q changes=%v", value, changes)
	}
	if !tt.FramePending() {
		t.Fatal("Increase step did not start numeric rolling")
	}
	tt.Advance(64 * time.Millisecond)
	mid := slices.Clone(tt.Image().Pix)
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("NumberInput roll did not settle")
	}
	if bytes.Equal(mid, tt.Image().Pix) {
		t.Fatal("midpoint frame matched settled frame during NumberInput step roll")
	}

	// Horizontal scrub drags smoothly across the display slot without entering text edit.
	field, ok := tt.AccessByRole(ui.RoleTextField, "Budget")
	if !ok {
		t.Fatal("Budget display field missing")
	}
	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	tt.Press(cx, cy)
	tt.Move(cx+24, cy)
	tt.Release(cx+24, cy)
	tt.Advance(600 * time.Millisecond)
	if value != "13.00" {
		t.Fatalf("horizontal scrub expected 13.00, got %q", value)
	}

	// Clicking without dragging enters real native text editing.
	tt.ClickAt(cx, cy)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("abc")
	ed, ok := tt.AccessByRole(ui.RoleTextField, "Budget")
	if !ok || !ed.Invalid || !tt.HasText("Enter a number") || value != "13.00" {
		t.Fatalf("invalid draft should remain editable without mutating value: ed=%+v value=%q", ed, value)
	}

	// Escape cancels invalid draft and returns cleanly to display mode.
	tt.Key(0, ui.KeyEscape)
	ed, ok = tt.AccessByRole(ui.RoleTextField, "Budget")
	if !ok || !ed.Focused || ed.Invalid || ed.Value != "13.00" || tt.HasText("Enter a number") {
		t.Fatalf("Escape did not restore canonical value and focus: ed=%+v", ed)
	}

	// Keyboard stepping in display mode (Shift+Up = +10, clamped to max 20.00).
	tt.Key(ui.Shift, ui.KeyUp)
	tt.Advance(600 * time.Millisecond)
	if value != "20.00" {
		t.Fatalf("Shift+Up did not clamp to max 20.00: got %q", value)
	}
	inc, ok := tt.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("Increase button should disable at max bound: %+v", inc)
	}
}

func TestNumberInputMotionGuardsAndClampOnBlur(t *testing.T) {
	value := "5"
	reduced := true
	disabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(240).Padding(16).Gap(8).Children(func() {
			input.NumberInput(c, &value, input.NumberOptions{
				Label:        "Count",
				Min:          "0",
				Max:          "10",
				Step:         "1",
				ClampOnBlur:  true,
				Disabled:     disabled,
				ReduceMotion: reduced,
			})
			ui.Button(c, "Blur")
		})
	}, 300, 140)
	tt.SetLocale("en")

	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value != "6" || tt.FramePending() {
		t.Fatalf("reduced-motion step should settle immediately: value=%q pending=%v", value, tt.FramePending())
	}

	// Typing an out-of-range number clamps cleanly on blur when ClampOnBlur is set.
	field, _ := tt.AccessByRole(ui.RoleTextField, "Count")
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("99")
	if value != "6" {
		t.Fatalf("out-of-range draft mutated value before blur: %q", value)
	}
	if err := tt.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	if value != "10" {
		t.Fatalf("ClampOnBlur did not clamp 99 to 10: got %q", value)
	}

	disabled = true
	tt.Frame()
	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if value != "10" {
		t.Fatalf("disabled NumberInput changed value: %q", value)
	}
}

func TestNumberInputEscapeCancelsValidTypedDraft(t *testing.T) {
	value := "1.00"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(260).Padding(16).Gap(8).Children(func() {
			input.NumberInput(c, &value, input.NumberOptions{
				Label:    "Rate",
				Min:      "0.00",
				Max:      "10.00",
				Step:     "0.50",
				OnChange: func(v string) { changes = append(changes, v) },
			})
		})
	}, 320, 140)

	field, _ := tt.AccessByRole(ui.RoleTextField, "Rate")
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("2.50")
	tt.Key(0, ui.KeyEscape)

	if value != "1.00" || len(changes) != 0 {
		t.Fatalf("Escape did not cancel valid typed draft: value=%q changes=%v", value, changes)
	}
	field, _ = tt.AccessByRole(ui.RoleTextField, "Rate")
	if field.Value != "1.00" {
		t.Fatalf("display value after Escape = %q, want 1.00", field.Value)
	}

	// Typing valid value and pressing Enter commits once.
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("3.50")
	tt.Key(0, ui.KeyEnter)
	if value != "3.50" || !slices.Equal(changes, []string{"3.50"}) {
		t.Fatalf("Enter commit failed: value=%q changes=%v", value, changes)
	}
}

func TestNumberInputOwnerSwapRetiresInvalidDraft(t *testing.T) {
	valA, valB := "5", "5"
	active := &valA
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(240).Padding(16).Gap(8).Children(func() {
			input.NumberInput(c, active, input.NumberOptions{
				Label:       "Item",
				Min:         "0",
				Max:         "10",
				Step:        "1",
				ClampOnBlur: true,
			})
			ui.Button(c, "Other")
		})
	}, 300, 140)

	field, _ := tt.AccessByRole(ui.RoleTextField, "Item")
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("99")

	// Swap to another *string holding the same value "5".
	active = &valB
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, "Item")
	if field.Invalid || field.Value != "5" {
		t.Fatalf("new owner inherited stale invalid draft: %+v", field)
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if valB != "5" {
		t.Fatalf("blur after owner swap mutated new owner: valB=%q", valB)
	}
}

func TestNumberInputReadOnlyAndLateDisableGuardEditsAndScrub(t *testing.T) {
	value := "5"
	readOnly := false
	routeHidden := false
	lateDisabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		col := ui.Column(c).Width(240).Padding(16).Gap(8).Hidden(routeHidden)
		col.Children(func() {
			input.NumberInput(c, &value, input.NumberOptions{
				Label:       "Limit",
				Min:         "0",
				Max:         "10",
				Step:        "1",
				Scrub:       true,
				ClampOnBlur: true,
				ReadOnly:    readOnly,
			})
			ui.Button(c, "Outside")
		})
		col.Disabled(lateDisabled)
	}, 300, 140)

	// Switching to ReadOnly while holding an out-of-range draft must NOT clamp/commit on blur.
	field, _ := tt.AccessByRole(ui.RoleTextField, "Limit")
	tt.ClickAt(field.Bounds.X+10, field.Bounds.Y+field.Bounds.H/2)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("99")
	readOnly = true
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if value != "5" {
		t.Fatalf("switching to ReadOnly clamped/committed stale draft: value=%q", value)
	}
	field, ok := tt.AccessByRole(ui.RoleTextField, "Limit")
	if !ok || !field.ReadOnly {
		t.Fatalf("ReadOnly display slot missing AX ReadOnly state: %+v", field)
	}
	// Host update while ReadOnly must not roll.
	value = "7"
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("ReadOnly NumberInput animated on host value update")
	}

	// Scrubbing interrupted by route Hidden(true) must not keep mutating.
	readOnly = false
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, "Limit")
	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	tt.Press(cx, cy)
	tt.Move(cx+16, cy)
	beforeHide := value
	routeHidden = true
	tt.Frame()
	tt.Move(cx+48, cy)
	tt.Release(cx+48, cy)
	if value != beforeHide {
		t.Fatalf("route-hidden NumberInput mutated during scrub: %q -> %q", beforeHide, value)
	}

	// Scrubbing interrupted by late parent Disabled(true) after Children must not keep mutating.
	routeHidden = false
	tt.Frame()
	field, _ = tt.AccessByRole(ui.RoleTextField, "Limit")
	cx, cy = field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	tt.Press(cx, cy)
	tt.Move(cx+16, cy)
	beforeDisable := value
	lateDisabled = true
	tt.Frame()
	tt.Move(cx+48, cy)
	tt.Release(cx+48, cy)
	if value != beforeDisable {
		t.Fatalf("late-disabled NumberInput mutated during scrub: %q -> %q", beforeDisable, value)
	}
}

func TestNumberInputHugeExactDecimalRollsWithoutNaNRange(t *testing.T) {
	huge := "1" + strings.Repeat("0", 350)
	value := huge
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(260).Padding(16).Children(func() {
			input.NumberInput(c, &value, input.NumberOptions{
				Label: "Huge",
				Min:   "0",
				Step:  "1",
			})
		})
	}, 320, 120)
	tt.SetLocale("en")

	field, ok := tt.AccessByRole(ui.RoleTextField, "Huge")
	if !ok {
		t.Fatal("Huge field missing")
	}
	if math.IsNaN(field.Now) || math.IsNaN(field.Min) || math.IsNaN(field.Max) {
		t.Fatalf("Huge decimal exposed NaN in AX range: %+v", field)
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	want := "1" + strings.Repeat("0", 349) + "1"
	if value != want {
		t.Fatalf("Huge decimal exact step failed: got len=%d tail=%q", len(value), value[len(value)-4:])
	}
	if !tt.FramePending() {
		t.Fatal("Huge decimal step did not trigger rolling animation")
	}
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("Huge decimal roll did not settle")
	}
}

func TestNumberInputRejectsInvalidStepAndOverpreciseBounds(t *testing.T) {
	cases := []struct {
		name string
		opts input.NumberOptions
	}{
		{name: "overprecise max", opts: input.NumberOptions{Step: "1", Max: "1.5"}},
		{name: "overprecise min", opts: input.NumberOptions{Step: "1", Min: "0.5"}},
		{name: "overprecise decimal max", opts: input.NumberOptions{Step: "0.1", Max: "1.25"}},
		{name: "non-numeric bound", opts: input.NumberOptions{Step: "1", Max: "abc"}},
		{name: "zero step", opts: input.NumberOptions{Step: "0"}},
		{name: "negative step", opts: input.NumberOptions{Step: "-1"}},
		{name: "non-numeric step", opts: input.NumberOptions{Step: "abc"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := "1"
			var panicked any
			func() {
				defer func() { panicked = recover() }()
				ui.NewTester(func(c *ui.Context) {
					input.NumberInput(c, &value, tc.opts)
				}, 240, 120)
			}()
			if panicked == nil {
				t.Fatalf("expected panic for options %+v", tc.opts)
			}
		})
	}

	// Trailing zeros past Step's scale remain exact and valid, matching DecimalInput.
	value := "1"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(240).Padding(16).Children(func() {
			input.NumberInput(c, &value, input.NumberOptions{Label: "Exact", Step: "1", Min: "0.0", Max: "1.0"})
		})
	}, 280, 120)
	tt.SetLocale("en")
	inc, ok := tt.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("Increase button should be disabled at trailing-zero max bound: ok=%v inc=%+v", ok, inc)
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value != "1" {
		t.Fatalf("trailing-zero max bound was not enforced: got %q, want %q", value, "1")
	}
}
