package numberinput_test

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAutoValueThreeStateFlowCaretAndGeometry(t *testing.T) {
	value := ui.NewSignal("")
	var changes []string
	var submits []string
	disabled := ui.NewSignal(false)
	readOnly := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(200)).Children(func() {
					numberinput.AutoValue(value, numberinput.AutoValueOptions{
						Label:      prop.Str("Branch name"),
						AutoValue:  prop.Str("sa-amber-tide"),
						BadgeLabel: prop.Str("Auto"),
						SeedText:   prop.Str("sa-"),
						Size:       button.Compact,
						Monospace:  true,
						ReadOnly:   readOnly.Get,
						OnChange: func(v string) {
							changes = append(changes, v)
						},
						OnSubmit: func(v string) {
							submits = append(submits, v)
						},
					}).Disabled(disabled)
				})
				button.Button("Outside", button.Options{
					Style: button.Style{Size: button.Compact},
				})
			})
		})
	}, testkit.WithSize(480, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// State 1: Resting automatic mode displays AutoValue + Badge without mutating value.
	autoField, ok := h.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok {
		t.Fatal("missing Branch name field in automatic state")
	}
	if autoField.Value != "sa-amber-tide" {
		t.Fatalf("resting auto field Value = %q, want %q", autoField.Value, "sa-amber-tide")
	}
	if !h.HasText("Auto") {
		t.Fatal("expected Auto badge in automatic state")
	}
	if value.Peek() != "" {
		t.Fatalf("bound value mutated on initial render: %q", value.Peek())
	}
	if _, hasReset := h.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should not appear in automatic state")
	}
	outsideInit, _ := h.AccessByRole(ui.RoleButton, "Outside")

	// State 2: Click enters editing, seeds "sa-" with caret at end and NO selection,
	// without mutating bound value yet and with 0 DIP geometry jump.
	if err := h.Click("Branch name"); err != nil {
		t.Fatalf("click auto field: %v", err)
	}
	h.Frame()
	if value.Peek() != "" || len(changes) != 0 {
		t.Fatalf("entering edit with untouched seed polluted host: value=%q changes=%v", value.Peek(), changes)
	}
	editField, ok := h.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok {
		t.Fatal("missing Branch name editor")
	}
	if editField.Value != "sa-" {
		t.Fatalf("seeded editor Value = %q, want %q", editField.Value, "sa-")
	}
	outsideEdit, _ := h.AccessByRole(ui.RoleButton, "Outside")
	if math.Abs(float64(outsideEdit.Bounds.X-outsideInit.Bounds.X)) > 0.5 ||
		math.Abs(float64(editField.Bounds.H-autoField.Bounds.H)) > 1 {
		t.Fatalf("entering edit shifted layout: auto=%+v edit=%+v outside=%.1f->%.1f",
			autoField.Bounds, editField.Bounds, outsideInit.Bounds.X, outsideEdit.Bounds.X)
	}

	// Copy should capture nothing because seed text is NOT selected.
	h.SetClipboard("sentinel")
	h.Key(ui.Ctrl, ui.KeyC)
	if got := h.Clipboard(); got != "sentinel" {
		t.Fatalf("seed text was unexpectedly selected; Ctrl+C copied %q", got)
	}

	// Blur while unchanged at seed "sa-" reverts cleanly back to State 1 (auto).
	if err := h.Click("Outside"); err != nil {
		t.Fatalf("click Outside to blur: %v", err)
	}
	h.Frame()
	if value.Peek() != "" {
		t.Fatalf("untouched seed left value=%q after blur, want empty", value.Peek())
	}
	restField, _ := h.AccessByRole(ui.RoleTextField, "Branch name")
	if restField.Value != "sa-amber-tide" || !h.HasText("Auto") {
		t.Fatalf("did not return to automatic state after untouched blur: value=%q hasAuto=%v", restField.Value, h.HasText("Auto"))
	}

	// Click again and type immediately: caret at end appends after "sa-" -> "sa-fix-login".
	if err := h.Click("Branch name"); err != nil {
		t.Fatalf("re-click auto field: %v", err)
	}
	h.Frame()
	h.Type("fix-login")
	if value.Peek() != "sa-fix-login" {
		t.Fatalf("typing after click produced value=%q, want %q", value.Peek(), "sa-fix-login")
	}

	// Press Enter to commit custom value and fire OnSubmit.
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if value.Peek() != "sa-fix-login" {
		t.Fatalf("after Enter value=%q, want %q", value.Peek(), "sa-fix-login")
	}
	if !slices.Equal(submits, []string{"sa-fix-login"}) {
		t.Fatalf("submits = %v, want [sa-fix-login]", submits)
	}

	// State 3: Resting custom value shows value + Reset button, no Auto badge, zero shift.
	customField, ok := h.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok || customField.Value != "sa-fix-login" {
		t.Fatalf("custom resting field = %+v, want sa-fix-login", customField)
	}
	if h.HasText("Auto") {
		t.Fatal("Auto badge should hide while custom value is active")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Reset to auto"); !ok {
		t.Fatal("expected Reset to auto button in custom resting state")
	}
	outsideCustom, _ := h.AccessByRole(ui.RoleButton, "Outside")
	if math.Abs(float64(outsideCustom.Bounds.X-outsideInit.Bounds.X)) > 0.5 {
		t.Fatalf("custom state shifted neighbor: %.1f -> %.1f", outsideInit.Bounds.X, outsideCustom.Bounds.X)
	}

	// Re-entering edit on custom value keeps custom value and Escape restores origin.
	if err := h.Click("Branch name"); err != nil {
		t.Fatalf("click custom field: %v", err)
	}
	h.Frame()
	h.Type("-v2")
	if value.Peek() != "sa-fix-login-v2" {
		t.Fatalf("appending on custom field produced %q, want %q", value.Peek(), "sa-fix-login-v2")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if value.Peek() != "sa-fix-login" {
		t.Fatalf("Escape did not restore previous custom value: got %q", value.Peek())
	}

	// Clicking Reset to auto clears custom value back to State 1 automatic mode.
	if err := h.Click("Reset to auto"); err != nil {
		t.Fatalf("click Reset to auto: %v", err)
	}
	h.Frame()
	if value.Peek() != "" || !h.HasText("Auto") {
		t.Fatalf("reset did not restore automatic mode: value=%q hasAuto=%v", value.Peek(), h.HasText("Auto"))
	}

	// Host external write adopts cleanly without entering edit mode.
	value.Set("custom/hotfix")
	h.Frame()
	extField, _ := h.AccessByRole(ui.RoleTextField, "Branch name")
	if extField.Value != "custom/hotfix" {
		t.Fatalf("host external write not adopted: got %q", extField.Value)
	}

	// ReadOnly and Disabled hide reset button and ignore clicks.
	readOnly.Set(true)
	h.Frame()
	if _, hasReset := h.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should hide when ReadOnly")
	}
	readOnly.Set(false)
	disabled.Set(true)
	h.SettleFrames(2)
	if _, hasReset := h.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should hide when Disabled")
	}
}

func TestAutoValueEscapeDuringIMECompositionDoesNotCancel(t *testing.T) {
	value := ui.NewSignal("")
	f := newCompositionTest(t, "Branch name", func() {
		numberinput.AutoValue(value, numberinput.AutoValueOptions{
			Label:      prop.Str("Branch name"),
			AutoValue:  prop.Str("sa-cobalt-moss"),
			BadgeLabel: prop.Str("Auto"),
			SeedText:   prop.Str("sa-"),
		})
	})
	f.Frame()
	f.keyDuringPreedit(t, 0, ui.KeyEscape)
	f.Frame()
	// Editor must still be in edit mode showing "sa-" rather than reverted to Auto.
	field, ok := f.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok {
		t.Fatal("missing editor after preedit Escape")
	}
	if field.Value == "sa-cobalt-moss" {
		t.Fatal("Escape during IME composition cancelled edit unexpectedly")
	}
}

func TestAutoValueWindowHiddenRetiresEditing(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		numberinput.AutoValue(value, numberinput.AutoValueOptions{
			Label:      prop.Str("Branch name"),
			AutoValue:  prop.Str("sa-quiet-ridge"),
			BadgeLabel: prop.Str("Auto"),
			SeedText:   prop.Str("sa-"),
		})
	}, testkit.WithSize(360, 120))
	h.SetLocale("en")
	if err := h.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.Frame()
	field, _ := h.AccessByRole(ui.RoleTextField, "Branch name")
	if field.Value != "sa-quiet-ridge" {
		t.Fatalf("window hide did not retire untouched edit: value=%q", field.Value)
	}
}

func TestAutoValueSeedChangeDuringEditSnapshotsEntrySeed(t *testing.T) {
	value := ui.NewSignal("")
	seed := ui.NewSignal("sa-")
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			numberinput.AutoValue(value, numberinput.AutoValueOptions{
				Label:      prop.Str("Branch name"),
				AutoValue:  prop.Str("sa-amber-tide"),
				BadgeLabel: prop.Str("Auto"),
				SeedText:   seed.Get,
				OnChange:   func(string) { changes++ },
			})
			ui.ButtonBase().Label("Outside").Style(s.Height(28))
		})
	}, testkit.WithSize(360, 140))
	h.SetLocale("en")

	if err := h.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	// Host changes SeedText while editing untouched seed "sa-".
	seed.Set("ds-")
	h.Frame()
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if value.Peek() != "" || changes != 0 {
		t.Fatalf("blur after seed change committed stale seed: value=%q changes=%d", value.Peek(), changes)
	}

	// Custom input matching a newer SeedText must stay preserved.
	if err := h.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.Type("custom")
	h.Frame()
	seed.Set("ds-custom")
	h.Frame()
	if err := h.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if value.Peek() != "ds-custom" {
		t.Fatalf("custom value matching updated seed was cleared: value=%q", value.Peek())
	}
}

func TestAutoValueLateAncestorDisableBlocksCommit(t *testing.T) {
	value := ui.NewSignal("")
	changes := 0
	lateDisable := ui.NewSignal(false)

	h := testkit.New(t, func() {
		wrap := ui.Box().Style(s.Size(s.Fill), s.Padding(12))
		wrap.Children(func() {
			numberinput.AutoValue(value, numberinput.AutoValueOptions{
				Label:      prop.Str("Branch name"),
				AutoValue:  prop.Str("sa-amber-tide"),
				BadgeLabel: prop.Str("Auto"),
				SeedText:   prop.Str("sa-"),
				OnChange:   func(string) { changes++ },
			})
		})
		wrap.Disabled(lateDisable)
	}, testkit.WithSize(360, 120))
	h.SetLocale("en")

	if err := h.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	lateDisable.Set(true)
	h.Type("x")
	h.Frame()
	if value.Peek() != "" || changes != 0 {
		t.Fatalf("late ancestor disable allowed commit: value=%q changes=%d", value.Peek(), changes)
	}
}

func TestAutoValueRTLPaddingAndResetBounds(t *testing.T) {
	value := ui.NewSignal("sa-rtl")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Padding(12)).Direction(ui.RightToLeft).Children(func() {
			numberinput.AutoValue(value, numberinput.AutoValueOptions{
				Label:      prop.Str("Branch name"),
				AutoValue:  prop.Str("sa-amber-tide"),
				BadgeLabel: prop.Str("Auto"),
				SeedText:   prop.Str("sa-"),
				ResetLabel: prop.Str("Reset branch"),
			})
		})
	}, testkit.WithSize(360, 120))
	h.SetLocale("en")
	h.Frame()
	field, okF := h.AccessByRole(ui.RoleTextField, "Branch name")
	reset, okR := h.AccessByRole(ui.RoleButton, "Reset branch")
	if !okF || !okR {
		t.Fatalf("missing RTL controls: field=%v reset=%v", okF, okR)
	}
	if reset.Bounds.X >= field.Bounds.X {
		t.Fatalf("expected RTL reset button on leading/left side of display field: reset=%+v field=%+v", reset.Bounds, field.Bounds)
	}
}

func TestAutoValueHoverTracksFrameState(t *testing.T) {
	for _, tc := range []struct {
		name string
		face input.Appearance
	}{
		{"outlined", input.Outlined},
		{"filled", input.Filled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := ui.NewSignal(false)
			var field ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					field = numberinput.AutoValue(nil, numberinput.AutoValueOptions{
						Label: prop.Str("Draft"), AutoValue: prop.Str("Default"), Icon: icons.Search,
						Appearance: tc.face, Invalid: invalid.Get,
					})
				})
			}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
			tok := h.Tokens().Peek()
			edge := func(want s.Color) {
				t.Helper()
				h.Frame()
				r := field.Bounds()
				if got := h.Image().RGBAAt(int(r.X+r.W/2), int(r.Y)); got != testkit.ColorFromStyle(want) {
					t.Fatalf("top border = %v, want %v", got, want)
				}
			}
			restBorder := tok.Border.Control
			hoverBorder := tok.Border.Strong
			if tc.face == input.Filled {
				restBorder = tok.Surface.Hover
				hoverBorder = restBorder
			}
			edge(restBorder)
			// Hover the icon gutter outside the editable trigger.
			p := field.Bounds().Center()
			p.X = field.Bounds().X + 5
			h.MoveTo(p)
			edge(hoverBorder)
			invalid.Set(true)
			edge(tok.Status.Danger.Mark)
			invalid.Set(false)
			edge(hoverBorder)
		})
	}
}

func TestAutoValueMaxLengthUTF16(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		numberinput.AutoValue(value, numberinput.AutoValueOptions{AutoValue: prop.Str("Automatic"), Label: prop.Str("Name"), MaxLength: 2})
	}, testkit.WithSize(250, 90))
	h.MustClick("Name")
	h.Type("😀x")
	if got := value.Peek(); got != "😀" {
		t.Fatalf("two UTF-16 units accepted %q", got)
	}
}

func TestAutoValueBadgeCentered(t *testing.T) {
	for _, tc := range []struct {
		name string
		size theme.ControlSize
	}{
		{"medium", button.Medium}, {"compact", button.Compact}, {"mini", button.Mini},
	} {
		t.Run(tc.name, func(t *testing.T) {
			badge := ui.NewSignal("随机")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(10)).Children(func() {
					numberinput.AutoValue(nil, numberinput.AutoValueOptions{
						Label:      prop.Str("Branch"),
						AutoValue:  prop.Str("sa-quiet-ridge"),
						BadgeLabel: badge.Get,
						Size:       tc.size,
					})
				})
			}, testkit.WithSize(280, 96))
			for _, translation := range []struct{ locale, label string }{{"zh-Hans", "随机"}, {"en", "Auto"}} {
				h.SetLocale(translation.locale)
				badge.Set(translation.label)
				h.Frame()
				field := h.MustAccessByRole(ui.RoleTextField, "Branch")
				line, ok := h.Find(translation.label)
				if !ok || math.Abs(float64(line.Center().Y-field.Bounds.Center().Y)) > 0.5 {
					t.Fatalf("badge %q at %v outside the field center %v", translation.label, line, field.Bounds)
				}
			}
		})
	}
}

func TestAutoValueEscapeReturnsToField(t *testing.T) {
	for _, tc := range []struct {
		name, initial, display, draft string
	}{
		{"auto", "", "sa-amber-tide", "sa-"},
		{"custom", "sa-custom", "sa-custom", "sa-custom"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(tc.initial)
			h := testkit.New(t, func() {
				numberinput.AutoValue(value, numberinput.AutoValueOptions{
					Label:     prop.Str("Branch"),
					AutoValue: prop.Str("sa-amber-tide"),
					SeedText:  prop.Str("sa-"),
					OnSubmit:  func(string) { t.Error("cancellation submitted a value") },
				})
			})
			h.MustClick("Branch")
			for _, suffix := range []string{"draft", ""} {
				if suffix != "" {
					h.Type(suffix)
					if got := value.Peek(); got != tc.draft+suffix {
						t.Fatalf("edit not applied: %q", got)
					}
				}
				h.Key(0, ui.KeyEscape)
				h.Frame()
				field, ok := h.AccessByRole(ui.RoleTextField, "Branch")
				if !ok || !field.Focused || field.Value != tc.display || value.Peek() != tc.initial {
					t.Fatalf("after Escape: focused=%v, display=%q, value=%q", field.Focused, field.Value, value.Peek())
				}
				h.Key(0, ui.KeyEnter)
				h.Frame()
				if active, _ := h.TextInputActive(); !active {
					t.Fatal("Enter did not reopen the editor")
				}
			}
		})
	}
}

func TestAutoValueEscapeRespectsHostFocus(t *testing.T) {
	value := ui.NewSignal("")
	var outside ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			numberinput.AutoValue(value, numberinput.AutoValueOptions{
				Label:     prop.Str("Branch"),
				AutoValue: prop.Str("sa-amber-tide"),
				OnChange: func(v string) {
					if v == "" {
						outside.Focus()
					}
				},
			})
			outside = button.Button("Outside", button.Options{})
		})
	})
	h.MustClick("Branch")
	h.Type("test")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(2)
	if !h.Focused("Outside") {
		t.Fatal("Escape stole focus from the host")
	}
}

func TestAsyncReadOnlyHostChange(t *testing.T) {
	for _, kind := range []string{"number", "auto"} {
		t.Run(kind, func(t *testing.T) {
			var src *ui.AsyncSource[bool]
			value := ui.NewSignal("13")
			h := testkit.New(t, func() {
				ro, supply := ui.NewAsyncSource[bool]()
				src = supply
				if kind == "number" {
					numberinput.NumberInput(value, numberinput.NumberOptions{ReadOnly: ro.Get})
				} else {
					numberinput.AutoValue(value, numberinput.AutoValueOptions{Label: prop.Str("Custom"), ReadOnly: ro.Get})
				}
			})
			value.Set("75")
			h.Frame()
			src.Resolve(false)
			h.Frame()
			if !h.HasText("75") {
				t.Fatal("pending host change was lost")
			}
			if kind == "auto" {
				if err := h.Click("Custom"); err != nil {
					t.Fatal(err)
				}
				h.Frame()
				if !h.Focused("Custom") || h.MustAccessByRole(ui.RoleTextField, "Custom").Value != "75" {
					t.Fatal("first edit did not adopt the pending host value")
				}
				h.Type("6")
				if value.Peek() != "756" {
					t.Fatalf("first edit wrote %q", value.Peek())
				}
				h.Key(0, ui.KeyEscape)
				if value.Peek() != "75" {
					t.Fatalf("escape returned to %q", value.Peek())
				}
			}
		})
	}
}
