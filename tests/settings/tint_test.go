package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTintRowLocalFollowsGlobalPreviewsCancelsCommitsAndResets(t *testing.T) {
	globalTint := theme.TintPercent(75)
	var localTint theme.Tint
	var edit settings.SliderEdit
	changes, commits, resets := 0, 0, 0
	var lastPreview theme.Tint

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Tint: globalTint})
		theme.Adopt(c, app)
		settings.Section(c.Key("local"), settings.SectionOptions{Title: "Appearance"}, func(s *settings.Scope) {
			s.TintRow(c.Key("tint"), &edit, &localTint, settings.TintRowOptions{
				Title:      "Icon concentration",
				ResetLabel: "Reset tint",
				OnChange: func() {
					changes++
					lastPreview = edit.PreviewTint(localTint)
				},
				OnCommit: func() { commits++ },
				OnReset:  func() { resets++ },
			})
		})
	}, 640, 320)
	tt.SetLocale("en")

	// Unset local tint tracks tok.DefaultTint (75%) in both header and middle scale stop.
	if !tt.HasText("Follow global 75%") {
		t.Fatalf("expected Follow global 75%% readout, got %v", tt.Texts())
	}
	if !tt.HasText("Monochrome 0%") || !tt.HasText("Vivid 100%") {
		t.Fatalf("expected scale endpoints, got %v", tt.Texts())
	}
	if tt.HasText("Default 40%") {
		t.Fatalf("expected middle scale stop to follow global 75%% instead of Default 40%%, got %v", tt.Texts())
	}
	if edit.PreviewTint(localTint).IsSet() {
		t.Fatalf("expected PreviewTint unset at rest, got %+v", edit.PreviewTint(localTint))
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint"); ok {
		t.Fatal("reset button should be hidden while local tint is unset")
	}

	// Updating global tint immediately updates unset local tint and middle scale stop.
	globalTint = theme.TintPercent(25)
	tt.Frame()
	if !tt.HasText("Follow global 25%") {
		t.Fatalf("expected unset local tint to track global 25%%, got %v", tt.Texts())
	}
	if localTint.IsSet() {
		t.Fatal("local tint should remain unset while tracking global")
	}

	a, ok := tt.AccessByRole(ui.RoleSlider, "Icon concentration")
	if !ok {
		t.Fatal("missing tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Dragging updates live preview without mutating *localTint or showing Reset early.
	tt.Press(x(25), y)
	tt.Move(x(60), y)
	if localTint.IsSet() {
		t.Fatalf("during drag committed localTint should remain unset, got %+v", localTint)
	}
	if got := edit.PreviewTint(localTint); !got.IsSet() || got != theme.TintPercent(60) {
		t.Fatalf("PreviewTint during drag = %+v, want explicit 60%%", got)
	}
	if lastPreview != theme.TintPercent(60) {
		t.Fatalf("OnChange observed PreviewTint = %+v, want 60%%", lastPreview)
	}
	if !tt.HasText("60%") {
		t.Fatalf("expected live 60%% readout during drag, got %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint"); ok {
		t.Fatal("reset button must stay hidden before drag commits")
	}

	// Canceling the drag restores the unset preview and never mutates *localTint.
	tt.CancelPress()
	if localTint.IsSet() {
		t.Fatalf("canceled drag must leave localTint unset, got %+v", localTint)
	}
	if edit.PreviewTint(localTint).IsSet() {
		t.Fatalf("canceled drag must restore unset PreviewTint, got %+v", edit.PreviewTint(localTint))
	}
	if !tt.HasText("Follow global 25%") {
		t.Fatalf("canceled drag must restore Follow global 25%%, got %v", tt.Texts())
	}
	if commits != 0 {
		t.Fatalf("canceled drag must not fire OnCommit, got %d", commits)
	}

	// Dragging away and returning to the starting stop before release leaves *localTint unset.
	tt.Press(x(25), y)
	tt.Move(x(60), y)
	tt.Move(x(25), y)
	tt.Release(x(25), y)
	if localTint.IsSet() {
		t.Fatalf("drag returning to start must leave localTint unset, got %+v", localTint)
	}
	if edit.PreviewTint(localTint).IsSet() {
		t.Fatalf("drag returning to start must leave PreviewTint unset, got %+v", edit.PreviewTint(localTint))
	}
	if commits != 0 {
		t.Fatalf("drag returning to start must not fire OnCommit, got %d", commits)
	}

	// Releasing at a new stop commits *localTint and shows Reset.
	tt.Press(x(25), y)
	tt.Move(x(80), y)
	tt.Release(x(80), y)
	if !localTint.IsSet() || localTint != theme.TintPercent(80) {
		t.Fatalf("after release localTint = %+v (%.0f%%), want explicit 80%%", localTint, localTint.Percent(0))
	}
	if !tt.HasText("80%") {
		t.Fatalf("expected explicit 80%% readout after release, got %v", tt.Texts())
	}
	if changes == 0 || commits != 1 {
		t.Fatalf("expected OnChange > 0 (%d) and OnCommit == 1 (%d)", changes, commits)
	}

	// Changing global tint does NOT overwrite the explicit local override,
	// while the middle scale reference reflects the updated global baseline (15%).
	globalTint = theme.TintPercent(15)
	tt.Frame()
	if !tt.HasText("80%") || localTint != theme.TintPercent(80) {
		t.Fatalf("explicit local tint should stay 80%% when global changes, got %v", tt.Texts())
	}
	if !tt.HasText("Follow global 15%") {
		t.Fatalf("expected middle scale stop to reflect global 15%%, got %v", tt.Texts())
	}

	// Clicking Reset clears *tint back to theme.Tint{} and re-links immediately to global (15%).
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint")
	if !ok {
		t.Fatal("expected reset button when local tint is explicit")
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if localTint.IsSet() {
		t.Fatalf("expected localTint cleared to unset after reset, got %+v", localTint)
	}
	if resets != 1 {
		t.Fatalf("resets = %d, want 1", resets)
	}
	if !tt.HasText("Follow global 15%") {
		t.Fatalf("expected immediate re-link to Follow global 15%%, got %v", tt.Texts())
	}
}

func TestTintRowNilEditSharesPreviewAndReset(t *testing.T) {
	globalTint := theme.TintPercent(40)
	var localTint theme.Tint
	commits, resets := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Tint: globalTint})
		theme.Adopt(c, app)
		settings.TintRow(c.Key("nil-edit-tint"), nil, &localTint, settings.TintRowOptions{
			Title:      "Accent strength",
			ResetLabel: "Reset strength",
			OnCommit:   func() { commits++ },
			OnReset:    func() { resets++ },
		})
	}, 640, 320)
	tt.SetLocale("en")

	if !tt.HasText("Follow global 40%") || !tt.HasText("Default 40%") {
		t.Fatalf("expected Follow global 40%% header and Default 40%% scale stop, got %v", tt.Texts())
	}

	a, ok := tt.AccessByRole(ui.RoleSlider, "Accent strength")
	if !ok {
		t.Fatal("missing tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Drag previews in header without mutating *localTint.
	tt.Press(x(40), y)
	tt.Move(x(70), y)
	if localTint.IsSet() {
		t.Fatalf("nil-edit drag must not mutate committed tint before release, got %+v", localTint)
	}
	if !tt.HasText("70%") {
		t.Fatalf("nil-edit header should preview 70%% during drag, got %v", tt.Texts())
	}

	// Releasing commits, then Reset clears the shared internal draft too.
	tt.Release(x(70), y)
	if localTint != theme.TintPercent(70) || commits != 1 {
		t.Fatalf("after release localTint=%+v commits=%d, want 70%% and 1", localTint, commits)
	}
	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "Accent strength · Reset strength")
	if !ok {
		t.Fatal("expected reset button after nil-edit commit")
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if localTint.IsSet() || resets != 1 {
		t.Fatalf("after reset localTint=%+v resets=%d, want unset and 1", localTint, resets)
	}
	if !tt.HasText("Follow global 40%") {
		t.Fatalf("expected Follow global 40%% after nil-edit reset, got %v", tt.Texts())
	}
}

func TestTintRowExternalMutationDropsStaleCommit(t *testing.T) {
	first := theme.TintPercent(50)
	second := theme.TintPercent(20)
	active := &first
	var edit settings.SliderEdit
	commits := 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{})
		theme.Adopt(c, app)
		settings.TintRow(c.Key("swap-tint"), &edit, active, settings.TintRowOptions{
			Title:    "Badge tint",
			OnCommit: func() { commits++ },
		})
	}, 640, 320)
	tt.SetLocale("en")

	a, ok := tt.AccessByRole(ui.RoleSlider, "Badge tint")
	if !ok {
		t.Fatal("missing badge tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Start dragging first, then externally overwrite *first before release.
	tt.Press(x(50), y)
	tt.Move(x(85), y)
	first = theme.TintPercent(30)
	tt.Release(x(85), y)
	if first != theme.TintPercent(30) || commits != 0 {
		t.Fatalf("external write during drag should drop stale commit: first=%+v commits=%d", first, commits)
	}

	// Start dragging first, then swap pointer to second before release.
	tt.Frame()
	tt.Press(x(30), y)
	tt.Move(x(75), y)
	active = &second
	tt.Frame()
	tt.Release(x(75), y)
	if first != theme.TintPercent(30) || second != theme.TintPercent(20) || commits != 0 {
		t.Fatalf("pointer swap during drag should drop stale commit: first=%+v second=%+v commits=%d", first, second, commits)
	}
}

func TestTintRowGlobalDefaultReadoutBilingualAndReset(t *testing.T) {
	var globalTint theme.Tint
	var edit settings.SliderEdit
	resets := 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{Tint: globalTint})
		theme.Adopt(c, app)
		settings.TintRow(c.Key("global-tint"), &edit, &globalTint, settings.TintRowOptions{
			Global:     true,
			ResetLabel: "Reset default",
			OnReset:    func() { resets++ },
		})
	}, 640, 320)
	tt.SetLocale("en")

	// Global unset tracks 40% and shows "Default 40%" (never "Follow global").
	if !tt.HasText("Color concentration") {
		t.Fatalf("expected default English title, got %v", tt.Texts())
	}
	if !tt.HasText("Default 40%") {
		t.Fatalf("expected Default 40%% readout in Global mode, got %v", tt.Texts())
	}
	if tt.HasText("Follow global 40%") {
		t.Fatalf("Global mode must never display Follow global, got %v", tt.Texts())
	}

	// Switch to Simplified Chinese locale.
	tt.SetLocale("zh-Hans")
	if !tt.HasText("染色浓度") || !tt.HasText("默认 40%") || !tt.HasText("单色 0%") || !tt.HasText("鲜明 100%") {
		t.Fatalf("expected zh-Hans default strings, got %v", tt.Texts())
	}
	if tt.HasText("跟随全局 40%") {
		t.Fatalf("Global mode must never display 跟随全局, got %v", tt.Texts())
	}

	// Click slider track to write explicit 90%, then reset back to unset.
	a, ok := tt.AccessByRole(ui.RoleSlider, "染色浓度")
	if !ok {
		t.Fatal("missing global tint slider")
	}
	r := a.Bounds
	tt.ClickAt(r.X+r.W*0.90, r.Y+r.H/2)
	if !globalTint.IsSet() || globalTint != theme.TintPercent(90) {
		t.Fatalf("globalTint = %+v (%.0f%%), want explicit 90%%", globalTint, globalTint.Percent(0))
	}
	if !tt.HasText("90%") {
		t.Fatalf("expected 90%% readout, got %v", tt.Texts())
	}

	resetBtn, ok := tt.AccessByRole(ui.RoleButton, "染色浓度 · Reset default")
	if !ok {
		t.Fatal("expected reset button for explicit global tint")
	}
	tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
	if globalTint.IsSet() || resets != 1 {
		t.Fatalf("expected globalTint cleared and resets=1, got %+v resets=%d", globalTint, resets)
	}
	if !tt.HasText("默认 40%") {
		t.Fatalf("expected 默认 40%% after reset, got %v", tt.Texts())
	}
}

func TestTintRowDisabledExplicitAndLateAncestor(t *testing.T) {
	explicitTint := theme.TintPercent(60)
	ancestorTint := theme.TintPercent(60)
	var explicitEdit, ancestorEdit settings.SliderEdit
	changes, resets := 0, 0

	tt := ui.NewTester(func(c *ui.Context) {
		app := theme.NewAppearance(theme.AppearanceOptions{})
		theme.Adopt(c, app)
		ui.Column(c.Key("root")).FillWidth().Gap(12).Children(func() {
			settings.Section(c.Key("sec"), settings.SectionOptions{Title: "Disabled"}, func(s *settings.Scope) {
				s.TintRow(c.Key("tint"), &explicitEdit, &explicitTint, settings.TintRowOptions{
					Title:      "Disabled tint",
					Disabled:   true,
					ResetLabel: "Reset disabled",
					OnChange:   func() { changes++ },
					OnReset:    func() { resets++ },
				})
			})
			ui.Column(c.Key("late-disabled")).FillWidth().Children(func() {
				settings.TintRow(c.Key("ancestor-tint"), &ancestorEdit, &ancestorTint, settings.TintRowOptions{
					Title:      "Ancestor disabled tint",
					ResetLabel: "Reset ancestor",
					OnChange:   func() { changes++ },
					OnReset:    func() { resets++ },
				})
			}).Disabled(true)
		})
	}, 640, 480)
	// Allow effectiveDisabled's paint-time observer frame to settle.
	tt.Frame()

	for _, tc := range []struct {
		sliderLabel string
		resetLabel  string
		tint        *theme.Tint
	}{
		{"Disabled tint", "Disabled tint · Reset disabled", &explicitTint},
		{"Ancestor disabled tint", "Ancestor disabled tint · Reset ancestor", &ancestorTint},
	} {
		a, ok := tt.AccessByRole(ui.RoleSlider, tc.sliderLabel)
		if !ok {
			t.Fatalf("missing disabled slider %q", tc.sliderLabel)
		}
		if !a.Disabled {
			t.Fatalf("expected slider %q to be disabled", tc.sliderLabel)
		}
		tt.ClickAt(a.Bounds.X+a.Bounds.W*0.2, a.Bounds.Y+a.Bounds.H/2)
		if *tc.tint != theme.TintPercent(60) || changes != 0 {
			t.Fatalf("disabled slider %q should ignore pointer input, got %.0f%% changes=%d", tc.sliderLabel, tc.tint.Percent(0), changes)
		}

		resetBtn, ok := tt.AccessByRole(ui.RoleButton, tc.resetLabel)
		if !ok || !resetBtn.Disabled {
			t.Fatalf("expected disabled reset button %q, got ok=%t disabled=%t", tc.resetLabel, ok, resetBtn.Disabled)
		}
		tt.ClickAt(resetBtn.Bounds.X+resetBtn.Bounds.W/2, resetBtn.Bounds.Y+resetBtn.Bounds.H/2)
		if !tc.tint.IsSet() || resets != 0 {
			t.Fatalf("disabled reset button %q should not clear tint, got %+v resets=%d", tc.resetLabel, *tc.tint, resets)
		}
	}
}

func TestTintRowOnCancelAndStaleGuard(t *testing.T) {
	for _, cause := range []string{"cancel", "disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			committed := theme.TintPercent(30)
			var edit settings.SliderEdit
			mounted, disabled := true, false
			commits, cancels := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
				if mounted {
					settings.TintRow(c.Key("tint"), &edit, &committed, settings.TintRowOptions{
						Title:    "Global tint",
						Global:   true,
						Disabled: disabled,
						OnCommit: func() { commits++ },
						OnCancel: func() { cancels++ },
					})
				}
			}, 600, 200)
			tt.SetLocale("en")
			tt.Frame()
			a, ok := tt.AccessByRole(ui.RoleSlider, "Global tint")
			if !ok {
				t.Fatal("missing Global tint slider")
			}
			y := a.Bounds.Y + a.Bounds.H/2
			tt.Press(a.Bounds.X+a.Bounds.W*0.30, y)
			tt.Move(a.Bounds.X+a.Bounds.W*0.80, y)
			tt.Frame()
			switch cause {
			case "cancel":
				tt.CancelPress()
			case "disable":
				disabled = true
			case "unmount":
				mounted = false
			}
			tt.Frame()
			tt.Frame()
			if committed != theme.TintPercent(30) || commits != 0 || cancels != 1 {
				t.Fatalf("%s: committed=%+v commits=%d cancels=%d, want 30%%/0/1", cause, committed, commits, cancels)
			}
		})
	}

	t.Run("external-commit-replacement-suppresses-cancel", func(t *testing.T) {
		committed := theme.TintPercent(30)
		var edit settings.SliderEdit
		commits, cancels := 0, 0
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
			settings.TintRow(c.Key("tint"), &edit, &committed, settings.TintRowOptions{
				Title:    "Global tint",
				Global:   true,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		}, 600, 200)
		tt.SetLocale("en")
		tt.Frame()
		a, _ := tt.AccessByRole(ui.RoleSlider, "Global tint")
		y := a.Bounds.Y + a.Bounds.H/2
		tt.Press(a.Bounds.X+a.Bounds.W*0.30, y)
		tt.Move(a.Bounds.X+a.Bounds.W*0.80, y)
		tt.Frame()
		committed = theme.TintPercent(65)
		tt.Frame()
		tt.Release(a.Bounds.X+a.Bounds.W*0.80, y)
		tt.Frame()
		if committed != theme.TintPercent(65) || commits != 0 || cancels != 0 {
			t.Fatalf("external replace: committed=%+v commits=%d cancels=%d, want 65%%/0/0", committed, commits, cancels)
		}
	})
}
