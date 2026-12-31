package numberinput_test

import (
	"bytes"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDecimalInputRetainsInvalidDraftAndReportsOnlyValidChanges(t *testing.T) {
	value := ui.NewSignal("0.10")
	disabled := ui.NewSignal(false)
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
				Label: prop.Str("Amount"),
				Min:   "0.00",
				Max:   "1.00",
				Step:  "0.05",
			}).Disabled(disabled).OnChange(func() { changes = append(changes, value.Peek()) })
			ui.Button("Leave field")
		})
	}, testkit.WithSize(340, 150))
	h.SetLocale("en")
	if err := h.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"0.123", "2.00", "invalid"} {
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type(text)
		info, ok := h.AccessByRole(ui.RoleTextField, "Amount")
		if !ok || !info.Invalid || info.Value != text || value.Peek() != "0.10" || len(changes) != 0 {
			t.Fatalf("invalid numeric draft was adopted or lost: text=%q value=%q info=%+v changes=%q", text, value.Peek(), info, changes)
		}
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("0.2")
	if value.Peek() != "0.20" || !slices.Equal(changes, []string{"0.20"}) {
		t.Fatalf("valid numeric input did not report the canonical value once: value=%q changes=%q", value.Peek(), changes)
	}
	h.Key(0, ui.KeyUp)
	if value.Peek() != "0.25" || !slices.Equal(changes, []string{"0.20", "0.25"}) {
		t.Fatalf("native exact stepping repeated or lost a callback: value=%q changes=%q", value.Peek(), changes)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Key(0, ui.KeyBackspace)
	if err := h.Click("Leave field"); err != nil {
		t.Fatal(err)
	}
	info, _ := h.AccessByRole(ui.RoleTextField, "Amount")
	if info.Value != "0.25" || value.Peek() != "0.25" || len(changes) != 2 {
		t.Fatal("empty native edit did not restore its last value on blur")
	}
	disabled.Set(true)
	h.Frame()
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if err := h.Click("Amount"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyDown)
	h.Type("0.50")
	if value.Peek() != "0.25" || len(changes) != 2 {
		t.Fatal("disabled numeric composite changed its value")
	}
}

func TestDecimalInputShowsNativeReasonAndStepsFromLastAcceptedValue(t *testing.T) {
	value := ui.NewSignal("12.50")
	var changes []string
	var fieldEl ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(230), s.Padding(8)).Children(func() {
			ui.Form(func() {
				ui.Field("Amount", func() {
					fieldEl = numberinput.DecimalInput(value, numberinput.DecimalInputOptions{
						Min: "0.00", Max: "20.00", Step: "0.05",
					}).OnChange(func() { changes = append(changes, value.Peek()) })
				})
			})
		})
	}, testkit.WithSize(240, 140), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	h.Frame()

	editor, ok := h.AccessByRole(ui.RoleTextField, "Amount")
	if !ok {
		t.Fatal("host form label no longer names the numeric editor")
	}
	bounds := fieldEl.Bounds()
	h.ClickAt(ui.Point{X: editor.Bounds.X + 10, Y: editor.Bounds.Y + 10})
	wantEdge := testkit.ColorFromStyle(h.Tokens().Peek().Focus.InvalidRing)
	for _, tc := range []struct{ draft, reason string }{
		{"25.00", "Enter 20.00 or less"},
		{"3.14159", "Use at most 2 decimal places"},
		{"abc", "Enter a number"},
	} {
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type(tc.draft)
		editor, _ := h.AccessByRole(ui.RoleTextField, "Amount")
		reason, shown := h.AccessByRole(ui.RoleText, tc.reason)
		if !editor.Invalid || editor.Description != tc.reason || !shown ||
			reason.Bounds.Y < editor.Bounds.Y+editor.Bounds.H || reason.Bounds.X+reason.Bounds.W > 230 ||
			value.Peek() != "12.50" || len(changes) != 0 {
			t.Fatalf("draft %q: editor=%+v reason=%+v value=%q changes=%v", tc.draft, editor, reason, value.Peek(), changes)
		}
		if edge := h.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y)); edge != wantEdge {
			t.Fatalf("draft %q single-ring invalid focus edge = %v, want %v", tc.draft, edge, wantEdge)
		}
	}
	h.Key(0, ui.KeyDown)
	editor, _ = h.AccessByRole(ui.RoleTextField, "Amount")
	_, shown := h.AccessByRole(ui.RoleText, "Enter a number")
	if editor.Invalid || shown || editor.Value != "12.45" || !slices.Equal(changes, []string{"12.45"}) {
		t.Fatalf("Down did not replace the invalid draft: editor=%+v changes=%v", editor, changes)
	}
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("abc")
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	editor, _ = h.AccessByRole(ui.RoleTextField, "Amount")
	if editor.Invalid || editor.Value != "12.50" || !slices.Equal(changes, []string{"12.45", "12.50"}) {
		t.Fatalf("Increase did not replace the invalid draft: editor=%+v changes=%v", editor, changes)
	}
}

func TestNumberInputRollsOnStepAndSwitchesCleanlyToNativeEdit(t *testing.T) {
	value := ui.NewSignal("9.00")
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(16), s.Gap(12)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:    prop.Str("Budget"),
				Prefix:   prop.Str("$"),
				Min:      "0.00",
				Max:      "20.00",
				Step:     "1.00",
				Scrub:    true,
				OnChange: func(v string) { changes = append(changes, v) },
			})
			ui.Button("Done")
		})
	}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	if h.Animating() || h.FrameRequested() {
		t.Fatal("resting NumberInput scheduled animation frames")
	}

	// Clicking Increase steps exact decimal and starts per-digit rolling.
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "10.00" || !slices.Equal(changes, []string{"10.00"}) {
		t.Fatalf("Increase step failed: value=%q changes=%v", value.Peek(), changes)
	}
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("Increase step did not start numeric rolling")
	}
	h.Advance(64 * time.Millisecond)
	mid := slices.Clone(h.Image().Pix)
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("NumberInput roll did not settle")
	}
	if bytes.Equal(mid, h.Image().Pix) {
		t.Fatal("midpoint frame matched settled frame during NumberInput step roll")
	}

	// Horizontal scrub drags smoothly across the display slot without entering text edit.
	field, ok := h.AccessByRole(ui.RoleTextField, "Budget")
	if !ok {
		t.Fatal("Budget display field missing")
	}
	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 24, Y: cy})
	h.Release(ui.Point{X: cx + 24, Y: cy})
	h.SettleMotion(2 * time.Second)
	if value.Peek() != "13.00" {
		t.Fatalf("horizontal scrub expected 13.00, got %q", value.Peek())
	}

	// Clicking without dragging enters real native text editing.
	h.ClickAt(ui.Point{X: cx, Y: cy})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("abc")
	ed, ok := h.AccessByRole(ui.RoleTextField, "Budget")
	if !ok || !ed.Invalid || !h.HasText("Enter a number") || value.Peek() != "13.00" {
		t.Fatalf("invalid draft should remain editable without mutating value: ed=%+v value=%q", ed, value.Peek())
	}

	// Escape cancels invalid draft and returns cleanly to display mode.
	h.Key(0, ui.KeyEscape)
	ed, ok = h.AccessByRole(ui.RoleTextField, "Budget")
	if !ok || !ed.Focused || ed.Invalid || ed.Value != "13.00" || h.HasText("Enter a number") {
		t.Fatalf("Escape did not restore canonical value and focus: ed=%+v", ed)
	}

	// Keyboard stepping in display mode (Shift+Up = +10, clamped to max 20.00).
	h.Key(ui.Shift, ui.KeyUp)
	h.SettleMotion(2 * time.Second)
	if value.Peek() != "20.00" {
		t.Fatalf("Shift+Up did not clamp to max 20.00: got %q", value.Peek())
	}
	inc, ok := h.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("Increase button should disable at max bound: %+v", inc)
	}
}

func TestNumberInputMotionGuardsAndClampOnBlur(t *testing.T) {
	value := ui.NewSignal("5")
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(16), s.Gap(8)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:       prop.Str("Count"),
				Min:         "0",
				Max:         "10",
				Step:        "1",
				ClampOnBlur: true,
			}).Disabled(disabled)
			ui.Button("Blur")
		})
	}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "6" || h.Animating() {
		t.Fatalf("reduced-motion step should settle immediately: value=%q animating=%v", value.Peek(), h.Animating())
	}

	// Typing an out-of-range number clamps cleanly on blur when ClampOnBlur is set.
	field, _ := h.AccessByRole(ui.RoleTextField, "Count")
	h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("99")
	if value.Peek() != "6" {
		t.Fatalf("out-of-range draft mutated value before blur: %q", value.Peek())
	}
	if err := h.Click("Blur"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "10" {
		t.Fatalf("ClampOnBlur did not clamp 99 to 10: got %q", value.Peek())
	}

	disabled.Set(true)
	h.Frame()
	if err := h.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "10" {
		t.Fatalf("disabled NumberInput changed value: %q", value.Peek())
	}
}

func TestNumberInputEscapeCancelsValidTypedDraft(t *testing.T) {
	value := ui.NewSignal("1.00")
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(16), s.Gap(8)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:    prop.Str("Rate"),
				Min:      "0.00",
				Max:      "10.00",
				Step:     "0.50",
				OnChange: func(v string) { changes = append(changes, v) },
			})
		})
	}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceDark))

	field, _ := h.AccessByRole(ui.RoleTextField, "Rate")
	h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("2.50")
	h.Key(0, ui.KeyEscape)

	if value.Peek() != "1.00" || len(changes) != 0 {
		t.Fatalf("Escape did not cancel valid typed draft: value=%q changes=%v", value.Peek(), changes)
	}
	field, _ = h.AccessByRole(ui.RoleTextField, "Rate")
	if field.Value != "1.00" {
		t.Fatalf("display value after Escape = %q, want 1.00", field.Value)
	}

	// Typing valid value and pressing Enter commits once.
	h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("3.50")
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "3.50" || !slices.Equal(changes, []string{"3.50"}) {
		t.Fatalf("Enter commit failed: value=%q changes=%v", value.Peek(), changes)
	}
}

func TestNumberInputOwnerSwapRetiresInvalidDraft(t *testing.T) {
	valA, valB := ui.NewSignal("5"), ui.NewSignal("5")
	active := ui.NewSignal(valA)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(16), s.Gap(8)).Children(func() {
			ui.DynamicOn(active.Get, func(sig *ui.Signal[string]) {
				numberinput.NumberInput(sig, numberinput.NumberOptions{
					Label:       prop.Str("Item"),
					Min:         "0",
					Max:         "10",
					Step:        "1",
					ClampOnBlur: true,
				})
			})
			ui.Button("Other")
		})
	}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceDark))

	field, _ := h.AccessByRole(ui.RoleTextField, "Item")
	h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("99")

	// Swap to another signal holding the same value "5".
	active.Set(valB)
	h.Frame()
	field, _ = h.AccessByRole(ui.RoleTextField, "Item")
	if field.Invalid || field.Value != "5" {
		t.Fatalf("new owner inherited stale invalid draft: %+v", field)
	}
	if err := h.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if valB.Peek() != "5" {
		t.Fatalf("blur after owner swap mutated new owner: valB=%q", valB.Peek())
	}
}

func TestNumberInputReadOnlyAndLateDisableGuardEditsAndScrub(t *testing.T) {
	value := ui.NewSignal("5")
	readOnly := ui.NewSignal(false)
	routeHidden := ui.NewSignal(false)
	lateDisabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		col := ui.Column().Style(s.Width(240), s.Padding(16), s.Gap(8)).Hidden(routeHidden)
		col.Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label:       prop.Str("Limit"),
				Min:         "0",
				Max:         "10",
				Step:        "1",
				Scrub:       true,
				ClampOnBlur: true,
				ReadOnly:    readOnly.Get,
			})
			ui.Button("Outside")
		})
		col.Disabled(lateDisabled)
	}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceDark))

	// Switching to ReadOnly while holding an out-of-range draft must NOT clamp/commit on blur.
	field, _ := h.AccessByRole(ui.RoleTextField, "Limit")
	h.ClickAt(ui.Point{X: field.Bounds.X + 10, Y: field.Bounds.Y + field.Bounds.H/2})
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("99")
	readOnly.Set(true)
	h.Frame()
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "5" {
		t.Fatalf("switching to ReadOnly clamped/committed stale draft: value=%q", value.Peek())
	}
	field, ok := h.AccessByRole(ui.RoleTextField, "Limit")
	if !ok || !field.ReadOnly {
		t.Fatalf("ReadOnly display slot missing AX ReadOnly state: %+v", field)
	}
	// Host update while ReadOnly must not roll.
	value.Set("7")
	h.Frame()
	if h.Animating() {
		t.Fatal("ReadOnly NumberInput animated on host value update")
	}

	// Scrubbing interrupted by route Hidden(true) must not keep mutating.
	readOnly.Set(false)
	h.Frame()
	field, _ = h.AccessByRole(ui.RoleTextField, "Limit")
	cx, cy := field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 16, Y: cy})
	beforeHide := value.Peek()
	routeHidden.Set(true)
	h.Frame()
	h.MoveTo(ui.Point{X: cx + 48, Y: cy})
	h.Release(ui.Point{X: cx + 48, Y: cy})
	if value.Peek() != beforeHide {
		t.Fatalf("route-hidden NumberInput mutated during scrub: %q -> %q", beforeHide, value.Peek())
	}

	// Scrubbing interrupted by late parent Disabled(true) after Children must not keep mutating.
	routeHidden.Set(false)
	h.Frame()
	field, _ = h.AccessByRole(ui.RoleTextField, "Limit")
	cx, cy = field.Bounds.X+field.Bounds.W/2, field.Bounds.Y+field.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	h.MoveTo(ui.Point{X: cx + 16, Y: cy})
	beforeDisable := value.Peek()
	lateDisabled.Set(true)
	h.Frame()
	h.MoveTo(ui.Point{X: cx + 48, Y: cy})
	h.Release(ui.Point{X: cx + 48, Y: cy})
	if value.Peek() != beforeDisable {
		t.Fatalf("late-disabled NumberInput mutated during scrub: %q -> %q", beforeDisable, value.Peek())
	}
}

func TestNumberInputHugeExactDecimalRollsWithoutNaNRange(t *testing.T) {
	huge := "1" + strings.Repeat("0", 350)
	value := ui.NewSignal(huge)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(260), s.Padding(16)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{
				Label: prop.Str("Huge"),
				Min:   "0",
				Step:  "1",
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")

	field, ok := h.AccessByRole(ui.RoleTextField, "Huge")
	if !ok {
		t.Fatal("Huge field missing")
	}
	if math.IsNaN(field.Now) || math.IsNaN(field.Min) || math.IsNaN(field.Max) {
		t.Fatalf("Huge decimal exposed NaN in AX range: %+v", field)
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	want := "1" + strings.Repeat("0", 349) + "1"
	if value.Peek() != want {
		t.Fatalf("Huge decimal exact step failed: got len=%d tail=%q", len(value.Peek()), value.Peek()[len(value.Peek())-4:])
	}
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("Huge decimal step did not trigger rolling animation")
	}
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("Huge decimal roll did not settle")
	}
}

func TestNumberInputRejectsInvalidStepAndOverpreciseBounds(t *testing.T) {
	cases := []struct {
		name string
		opts numberinput.NumberOptions
	}{
		{name: "overprecise max", opts: numberinput.NumberOptions{Step: "1", Max: "1.5"}},
		{name: "overprecise min", opts: numberinput.NumberOptions{Step: "1", Min: "0.5"}},
		{name: "overprecise decimal max", opts: numberinput.NumberOptions{Step: "0.1", Max: "1.25"}},
		{name: "non-numeric bound", opts: numberinput.NumberOptions{Step: "1", Max: "abc"}},
		{name: "zero step", opts: numberinput.NumberOptions{Step: "0"}},
		{name: "negative step", opts: numberinput.NumberOptions{Step: "-1"}},
		{name: "non-numeric step", opts: numberinput.NumberOptions{Step: "abc"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("1")
			var panicked any
			func() {
				defer func() { panicked = recover() }()
				_ = testkit.New(t, func() {
					numberinput.NumberInput(value, tc.opts)
				}, testkit.WithSize(240, 120), testkit.AllowIssues())
			}()
			if panicked == nil {
				t.Fatalf("expected panic for options %+v", tc.opts)
			}
		})
	}

	// Trailing zeros past Step's scale remain exact and valid, matching DecimalInput.
	value := ui.NewSignal("1")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(16)).Children(func() {
			numberinput.NumberInput(value, numberinput.NumberOptions{Label: prop.Str("Exact"), Step: "1", Min: "0.0", Max: "1.0"})
		})
	}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceDark))
	h.SetLocale("en")
	inc, ok := h.AccessByRole(ui.RoleButton, "Increase")
	if !ok || !inc.Disabled {
		t.Fatalf("Increase button should be disabled at trailing-zero max bound: ok=%v inc=%+v", ok, inc)
	}
	if err := h.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "1" {
		t.Fatalf("trailing-zero max bound was not enforced: got %q, want %q", value.Peek(), "1")
	}
}

func TestDecimalStepContinuity(t *testing.T) {
	value := ui.NewSignal("5")
	var field ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			field = numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), Min: "0", Max: "10"})
			ui.Button("Done")
		})
	}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Increase")
	h.MustClick("Increase")
	h.Key(0, ui.KeyDown)
	if value.Peek() != "6" {
		t.Errorf("two clicks then Down = %s", value.Peek())
	}
	for _, tc := range []struct{ button, start, end string }{{"Increase", "9", "10"}, {"Decrease", "1", "0"}} {
		value.Set(tc.start)
		h.Frame()
		h.MustFocus(tc.button)
		h.Key(0, ui.KeySpace)
		if value.Peek() != tc.end || !h.MustAccessByRole(ui.RoleTextField, "Amount").Focused {
			t.Errorf("%s at %s lost editor focus or missed step: %s", tc.button, tc.end, value.Peek())
		}
	}
	edit := func(text string) {
		h.ClickAt(h.MustAccessByRole(ui.RoleTextField, "Amount").Bounds.Center())
		h.Key(ui.Cmd, ui.KeyA)
		h.Type(text)
	}
	for _, tc := range []struct{ draft, want string }{{"13", "10"}, {"-2", "0"}} {
		for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown} {
			edit("8")
			edit(tc.draft)
			h.Key(0, key)
			if value.Peek() != tc.want || h.MustAccessByRole(ui.RoleTextField, "Amount").Invalid {
				t.Errorf("%s then %v = %s, want %s", tc.draft, key, value.Peek(), tc.want)
			}
		}
	}
	for _, text := range []string{"abc", "3.5"} {
		edit("5")
		edit(text)
		h.Key(0, ui.KeyUp)
		if value.Peek() != "6" {
			t.Errorf("step after %q = %s", text, value.Peek())
		}
	}
	for _, text := range []string{"abc", "5"} {
		edit(text)
		h.MustFocus("Done")
		r := field.Bounds()
		want := h.Tokens().Peek().Border.Control
		if text == "abc" {
			want = h.Tokens().Peek().Status.Danger.Mark
		}
		if got := h.Image().RGBAAt(int(r.Center().X), int(r.Y)); got != testkit.ColorFromStyle(want) {
			t.Errorf("resting edge after %q = %v, want %v", text, got, testkit.ColorFromStyle(want))
		}
	}
}

func TestDecimalStepHandoff(t *testing.T) {
	for _, reject := range []bool{false, true} {
		value := ui.NewSignal("9")
		h := testkit.New(t, func() {
			ui.Button("Before")
			numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), Min: "0", Max: "10", OnChange: func(string) {
				if reject {
					value.Set("9")
				}
			}})
		}, testkit.WithSize(350, 150))
		h.SetLocale("en")
		h.MustFocus("Before")
		for range 3 {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Increase") {
			t.Fatal("Tab did not reach Increase")
		}
		h.Key(0, ui.KeySpace)
		if reject {
			if !h.Focused("Increase") || value.Peek() != "9" {
				t.Error("rejected step stole button focus")
			}
			continue
		}
		h.Type("5")
		if got := h.MustAccessByRole(ui.RoleTextField, "Amount").Value; got != "105" {
			t.Errorf("typing after step got %q", got)
		}
	}
}

func TestNumberStepHandoff(t *testing.T) {
	v := ui.NewSignal("5")
	h := newNumberHost(t, v, numberinput.NumberOptions{Min: "0", Max: "10"})
	h.view.MustClick("Increase")
	h.view.Key(0, ui.KeyDown)
	if v.Peek() != "5" {
		t.Errorf("click then Down = %s", v.Peek())
	}
	v.Set("9")
	h.view.Frame()
	h.view.MustFocus("Increase")
	h.view.Key(0, ui.KeySpace)
	if v.Peek() != "10" || !h.view.MustAccessByRole(ui.RoleTextField, "Quantity").Focused {
		t.Error("lost display focus at limit")
	}
}

func TestDecimalStepperClampsOutOfRangeDraft(t *testing.T) {
	for _, start := range []string{"4", "0"} {
		value := ui.NewSignal(start)
		h := testkit.New(t, func() {
			numberinput.DecimalInput(value, numberinput.DecimalInputOptions{Label: prop.Str("Amount"), Min: "0", Max: "10"})
		})
		h.SetLocale("en")
		h.MustClick("Amount")
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("999")
		h.MustClick("Decrease")
		if value.Peek() != "10" {
			t.Errorf("from %s got %s, want 10", start, value.Peek())
		}
	}
}
