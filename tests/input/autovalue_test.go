package input_test

import (
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAutoValueThreeStateFlowCaretAndGeometry(t *testing.T) {
	value := ""
	var changes []string
	var submits []string
	disabled := false
	readOnly := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Box(c).Width(200).Children(func() {
					c.Key("branch")
					input.AutoValue(c, &value, input.AutoValueOptions{
						Label:        "Branch name",
						AutoValue:    "sa-amber-tide",
						BadgeLabel:   "Auto",
						SeedText:     "sa-",
						Size:         button.Compact,
						Monospace:    true,
						Disabled:     disabled,
						ReadOnly:     readOnly,
						ReduceMotion: true,
						OnChange: func(v string) {
							changes = append(changes, v)
						},
						OnSubmit: func(v string) {
							submits = append(submits, v)
						},
					})
				})
				c.Key("outside")
				button.Button(c, "Outside", button.Options{
					Style: button.Style{Size: button.Compact, ReduceMotion: true},
				})
			})
		})
	}, 480, 200)
	tt.SetLocale("en")

	// State 1: Resting automatic mode displays AutoValue + Badge without mutating value.
	autoField, ok := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok {
		t.Fatal("missing Branch name field in automatic state")
	}
	if autoField.Value != "sa-amber-tide" {
		t.Fatalf("resting auto field Value = %q, want %q", autoField.Value, "sa-amber-tide")
	}
	if !tt.HasText("Auto") {
		t.Fatal("expected Auto badge in automatic state")
	}
	if value != "" {
		t.Fatalf("bound value mutated on initial render: %q", value)
	}
	if _, hasReset := tt.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should not appear in automatic state")
	}
	outsideInit, _ := tt.AccessByRole(ui.RoleButton, "Outside")

	// State 2: Click enters editing, seeds "sa-" with caret at end and NO selection,
	// without mutating bound *value yet and with 0 DIP geometry jump.
	if err := tt.Click("Branch name"); err != nil {
		t.Fatalf("click auto field: %v", err)
	}
	tt.Frame()
	if value != "" || len(changes) != 0 {
		t.Fatalf("entering edit with untouched seed polluted host: value=%q changes=%v", value, changes)
	}
	editField, ok := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok {
		t.Fatal("missing Branch name editor")
	}
	if editField.Value != "sa-" {
		t.Fatalf("seeded editor Value = %q, want %q", editField.Value, "sa-")
	}
	outsideEdit, _ := tt.AccessByRole(ui.RoleButton, "Outside")
	if math.Abs(float64(outsideEdit.Bounds.X-outsideInit.Bounds.X)) > 0.5 ||
		math.Abs(float64(editField.Bounds.H-autoField.Bounds.H)) > 1 {
		t.Fatalf("entering edit shifted layout: auto=%+v edit=%+v outside=%.1f->%.1f",
			autoField.Bounds, editField.Bounds, outsideInit.Bounds.X, outsideEdit.Bounds.X)
	}

	// Copy should capture nothing because seed text is NOT selected.
	tt.SetClipboard("sentinel")
	tt.Key(ui.Ctrl, ui.KeyC)
	if got := tt.Clipboard(); got != "sentinel" {
		t.Fatalf("seed text was unexpectedly selected; Ctrl+C copied %q", got)
	}

	// Blur while unchanged at seed "sa-" reverts cleanly back to State 1 (auto).
	if err := tt.Click("Outside"); err != nil {
		t.Fatalf("click Outside to blur: %v", err)
	}
	tt.Frame()
	if value != "" {
		t.Fatalf("untouched seed left value=%q after blur, want empty", value)
	}
	restField, _ := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if restField.Value != "sa-amber-tide" || !tt.HasText("Auto") {
		t.Fatalf("did not return to automatic state after untouched blur: value=%q hasAuto=%v", restField.Value, tt.HasText("Auto"))
	}

	// Click again and type immediately: caret at end appends after "sa-" -> "sa-fix-login".
	if err := tt.Click("Branch name"); err != nil {
		t.Fatalf("re-click auto field: %v", err)
	}
	tt.Frame()
	tt.Type("fix-login")
	if value != "sa-fix-login" {
		t.Fatalf("typing after click produced value=%q, want %q", value, "sa-fix-login")
	}

	// Press Enter to commit custom value and fire OnSubmit.
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != "sa-fix-login" {
		t.Fatalf("after Enter value=%q, want %q", value, "sa-fix-login")
	}
	if !slices.Equal(submits, []string{"sa-fix-login"}) {
		t.Fatalf("submits = %v, want [sa-fix-login]", submits)
	}

	// State 3: Resting custom value shows value + Reset button, no Auto badge, zero shift.
	customField, ok := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if !ok || customField.Value != "sa-fix-login" {
		t.Fatalf("custom resting field = %+v, want sa-fix-login", customField)
	}
	if tt.HasText("Auto") {
		t.Fatal("Auto badge should hide while custom value is active")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Reset to auto"); !ok {
		t.Fatal("expected Reset to auto button in custom resting state")
	}
	outsideCustom, _ := tt.AccessByRole(ui.RoleButton, "Outside")
	if math.Abs(float64(outsideCustom.Bounds.X-outsideInit.Bounds.X)) > 0.5 {
		t.Fatalf("custom state shifted neighbor: %.1f -> %.1f", outsideInit.Bounds.X, outsideCustom.Bounds.X)
	}

	// Re-entering edit on custom value keeps custom value and Escape restores origin.
	if err := tt.Click("Branch name"); err != nil {
		t.Fatalf("click custom field: %v", err)
	}
	tt.Frame()
	tt.Type("-v2")
	if value != "sa-fix-login-v2" {
		t.Fatalf("appending on custom field produced %q, want %q", value, "sa-fix-login-v2")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if value != "sa-fix-login" {
		t.Fatalf("Escape did not restore previous custom value: got %q", value)
	}

	// Clicking Reset to auto clears custom value back to State 1 automatic mode.
	if err := tt.Click("Reset to auto"); err != nil {
		t.Fatalf("click Reset to auto: %v", err)
	}
	tt.Frame()
	if value != "" || !tt.HasText("Auto") {
		t.Fatalf("reset did not restore automatic mode: value=%q hasAuto=%v", value, tt.HasText("Auto"))
	}

	// Host external write adopts cleanly without entering edit mode.
	value = "custom/hotfix"
	tt.Frame()
	extField, _ := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if extField.Value != "custom/hotfix" {
		t.Fatalf("host external write not adopted: got %q", extField.Value)
	}

	// ReadOnly and Disabled hide reset button and ignore clicks.
	readOnly = true
	tt.Frame()
	if _, hasReset := tt.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should hide when ReadOnly")
	}
	readOnly = false
	disabled = true
	tt.Frame()
	if _, hasReset := tt.AccessByRole(ui.RoleButton, "Reset to auto"); hasReset {
		t.Fatal("reset button should hide when Disabled")
	}
}

func TestAutoValueEscapeDuringIMECompositionDoesNotCancel(t *testing.T) {
	value := ""
	f := newCompositionTest(t, "Branch name", func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("branch")
		input.AutoValue(c, &value, input.AutoValueOptions{
			Label:      "Branch name",
			AutoValue:  "sa-cobalt-moss",
			BadgeLabel: "Auto",
			SeedText:   "sa-",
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
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("branch")
		input.AutoValue(c, &value, input.AutoValueOptions{
			Label:      "Branch name",
			AutoValue:  "sa-quiet-ridge",
			BadgeLabel: "Auto",
			SeedText:   "sa-",
		})
	}, 360, 120)
	tt.SetLocale("en")
	if err := tt.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.SetWindowHidden(false)
	tt.Frame()
	field, _ := tt.AccessByRole(ui.RoleTextField, "Branch name")
	if field.Value != "sa-quiet-ridge" {
		t.Fatalf("window hide did not retire untouched edit: value=%q", field.Value)
	}
}

func TestAutoValueSeedChangeDuringEditSnapshotsEntrySeed(t *testing.T) {
	value := ""
	seed := "sa-"
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
			c.Key("branch")
			input.AutoValue(c, &value, input.AutoValueOptions{
				Label:      "Branch name",
				AutoValue:  "sa-amber-tide",
				BadgeLabel: "Auto",
				SeedText:   seed,
				OnChange:   func(string) { changes++ },
			})
			c.Key("other")
			ui.ButtonBase(c).Label("Outside").Height(28)
		})
	}, 360, 140)
	tt.SetLocale("en")

	if err := tt.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// Host changes SeedText while editing untouched seed "sa-".
	seed = "ds-"
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if value != "" || changes != 0 {
		t.Fatalf("blur after seed change committed stale seed: value=%q changes=%d", value, changes)
	}

	// Custom input matching a newer SeedText must stay preserved.
	if err := tt.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("custom")
	tt.Frame()
	seed = "ds-custom"
	tt.Frame()
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if value != "ds-custom" {
		t.Fatalf("custom value matching updated seed was cleared: value=%q", value)
	}
}

func TestAutoValueLateAncestorDisableBlocksCommit(t *testing.T) {
	value := ""
	changes := 0
	lateDisable := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		wrap := ui.Box(c).Fill().Padding(12)
		wrap.Children(func() {
			c.Key("branch")
			input.AutoValue(c, &value, input.AutoValueOptions{
				Label:      "Branch name",
				AutoValue:  "sa-amber-tide",
				BadgeLabel: "Auto",
				SeedText:   "sa-",
				OnChange:   func(string) { changes++ },
			})
		})
		if lateDisable {
			wrap.Disabled(true)
		}
	}, 360, 120)
	tt.SetLocale("en")

	if err := tt.Click("Branch name"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	lateDisable = true
	tt.Type("x")
	tt.Frame()
	if value != "" || changes != 0 {
		t.Fatalf("late ancestor disable allowed commit: value=%q changes=%d", value, changes)
	}
}

func TestAutoValueRTLPaddingAndResetBounds(t *testing.T) {
	value := "sa-rtl"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Direction(ui.RightToLeft).Padding(12).Children(func() {
			c.Key("branch")
			input.AutoValue(c, &value, input.AutoValueOptions{
				Label:      "Branch name",
				AutoValue:  "sa-amber-tide",
				BadgeLabel: "Auto",
				SeedText:   "sa-",
				ResetLabel: "Reset branch",
			})
		})
	}, 360, 120)
	tt.SetLocale("en")
	tt.Frame()
	field, okF := tt.AccessByRole(ui.RoleTextField, "Branch name")
	reset, okR := tt.AccessByRole(ui.RoleButton, "Reset branch")
	if !okF || !okR {
		t.Fatalf("missing RTL controls: field=%v reset=%v", okF, okR)
	}
	if reset.Bounds.X >= field.Bounds.X {
		t.Fatalf("expected RTL reset button on leading/left side of display field: reset=%+v field=%+v", reset.Bounds, field.Bounds)
	}
}
