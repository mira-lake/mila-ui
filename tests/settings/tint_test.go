package settings_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTintRowLocalFollowsGlobalPreviewsCancelsCommitsAndResets(t *testing.T) {
	localTint := ui.NewSignal(theme.Tint{})
	var edit settings.SliderEdit
	changes, commits, resets := 0, 0, 0
	var lastPreview theme.Tint

	h := testkit.New(t, func() {
		settings.Section(settings.SectionOptions{Title: prop.Str("Appearance")}, func(sc *settings.Scope) {
			sc.TintRow(&edit, localTint, settings.TintRowOptions{
				Title:      prop.Str("Icon concentration"),
				ResetLabel: prop.Str("Reset tint"),
				OnChange: func() {
					changes++
					lastPreview = edit.PreviewTint(localTint.Peek())
				},
				OnCommit: func() { commits++ },
				OnReset:  func() { resets++ },
			})
		})
	}, testkit.WithSize(640, 320), testkit.WithAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(75)}), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Unset local tint tracks tok.DefaultTint (75%) in both header and middle scale stop.
	if !h.HasText("Follow global 75%") {
		t.Fatalf("expected Follow global 75%% readout, got %v", h.Texts())
	}
	if !h.HasText("Monochrome 0%") || !h.HasText("Vivid 100%") {
		t.Fatalf("expected scale endpoints, got %v", h.Texts())
	}
	if h.HasText("Default 40%") {
		t.Fatalf("expected middle scale stop to follow global 75%% instead of Default 40%%, got %v", h.Texts())
	}
	if edit.PreviewTint(localTint.Peek()).IsSet() {
		t.Fatalf("expected PreviewTint unset at rest, got %+v", edit.PreviewTint(localTint.Peek()))
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint"); ok {
		t.Fatal("reset button should be hidden while local tint is unset")
	}

	// Updating global tint immediately updates unset local tint and middle scale stop.
	h.SetAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(25)})
	h.SettleFrames(2)
	if !h.HasText("Follow global 25%") {
		t.Fatalf("expected unset local tint to track global 25%%, got %v", h.Texts())
	}
	if localTint.Peek().IsSet() {
		t.Fatal("local tint should remain unset while tracking global")
	}

	a, ok := h.AccessByRole(ui.RoleSlider, "Icon concentration")
	if !ok {
		t.Fatal("missing tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Dragging updates live preview without mutating localTint or showing Reset early.
	h.Press(ui.Point{X: x(25), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(60), Y: y})
	h.Frame()
	if localTint.Peek().IsSet() {
		t.Fatalf("during drag committed localTint should remain unset, got %+v", localTint.Peek())
	}
	if got := edit.PreviewTint(localTint.Peek()); !got.IsSet() || got != theme.TintPercent(60) {
		t.Fatalf("PreviewTint during drag = %+v, want explicit 60%%", got)
	}
	if lastPreview != theme.TintPercent(60) {
		t.Fatalf("OnChange observed PreviewTint = %+v, want 60%%", lastPreview)
	}
	if !h.HasText("60%") {
		t.Fatalf("expected live 60%% readout during drag, got %v", h.Texts())
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint"); ok {
		t.Fatal("reset button must stay hidden before drag commits")
	}

	// Canceling the drag restores the unset preview and never mutates localTint.
	h.CancelPress()
	h.Frame()
	if localTint.Peek().IsSet() {
		t.Fatalf("canceled drag must leave localTint unset, got %+v", localTint.Peek())
	}
	if edit.PreviewTint(localTint.Peek()).IsSet() {
		t.Fatalf("canceled drag must restore unset PreviewTint, got %+v", edit.PreviewTint(localTint.Peek()))
	}
	if !h.HasText("Follow global 25%") {
		t.Fatalf("canceled drag must restore Follow global 25%%, got %v", h.Texts())
	}
	if commits != 0 {
		t.Fatalf("canceled drag must not fire OnCommit, got %d", commits)
	}

	// Dragging away and returning to the starting stop before release leaves localTint unset.
	h.Press(ui.Point{X: x(25), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(60), Y: y})
	h.MoveTo(ui.Point{X: x(25), Y: y})
	h.Release(ui.Point{X: x(25), Y: y})
	h.Frame()
	if localTint.Peek().IsSet() {
		t.Fatalf("drag returning to start must leave localTint unset, got %+v", localTint.Peek())
	}
	if edit.PreviewTint(localTint.Peek()).IsSet() {
		t.Fatalf("drag returning to start must leave PreviewTint unset, got %+v", edit.PreviewTint(localTint.Peek()))
	}
	if commits != 0 {
		t.Fatalf("drag returning to start must not fire OnCommit, got %d", commits)
	}

	// Releasing at a new stop commits localTint and shows Reset.
	h.Press(ui.Point{X: x(25), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(80), Y: y})
	h.Release(ui.Point{X: x(80), Y: y})
	h.Frame()
	if !localTint.Peek().IsSet() || localTint.Peek() != theme.TintPercent(80) {
		t.Fatalf("after release localTint = %+v (%.0f%%), want explicit 80%%", localTint.Peek(), localTint.Peek().Percent(0))
	}
	if !h.HasText("80%") {
		t.Fatalf("expected explicit 80%% readout after release, got %v", h.Texts())
	}
	if changes == 0 || commits != 1 {
		t.Fatalf("expected OnChange > 0 (%d) and OnCommit == 1 (%d)", changes, commits)
	}

	// Changing global tint does NOT overwrite the explicit local override,
	// while the middle scale reference reflects the updated global baseline (15%).
	h.SetAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(15)})
	h.SettleFrames(2)
	if !h.HasText("80%") || localTint.Peek() != theme.TintPercent(80) {
		t.Fatalf("explicit local tint should stay 80%% when global changes, got %v", h.Texts())
	}
	if !h.HasText("Follow global 15%") {
		t.Fatalf("expected middle scale stop to reflect global 15%%, got %v", h.Texts())
	}

	// Clicking Reset clears tint back to theme.Tint{} and re-links immediately to global (15%).
	resetBtn, ok := h.AccessByRole(ui.RoleButton, "Icon concentration · Reset tint")
	if !ok {
		t.Fatal("expected reset button when local tint is explicit")
	}
	h.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	h.Frame()
	if localTint.Peek().IsSet() {
		t.Fatalf("expected localTint cleared to unset after reset, got %+v", localTint.Peek())
	}
	if resets != 1 {
		t.Fatalf("resets = %d, want 1", resets)
	}
	if !h.HasText("Follow global 15%") {
		t.Fatalf("expected immediate re-link to Follow global 15%%, got %v", h.Texts())
	}
}

func TestTintRowNilEditSharesPreviewAndReset(t *testing.T) {
	localTint := ui.NewSignal(theme.Tint{})
	commits, resets := 0, 0

	h := testkit.New(t, func() {
		settings.TintRow(nil, localTint, settings.TintRowOptions{
			Title:      prop.Str("Accent strength"),
			ResetLabel: prop.Str("Reset strength"),
			OnCommit:   func() { commits++ },
			OnReset:    func() { resets++ },
		})
	}, testkit.WithSize(640, 320), testkit.WithAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(40)}), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if !h.HasText("Follow global 40%") || !h.HasText("Default 40%") {
		t.Fatalf("expected Follow global 40%% header and Default 40%% scale stop, got %v", h.Texts())
	}

	a, ok := h.AccessByRole(ui.RoleSlider, "Accent strength")
	if !ok {
		t.Fatal("missing tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Drag previews in header without mutating committed tint.
	h.Press(ui.Point{X: x(40), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(70), Y: y})
	h.Frame()
	if localTint.Peek().IsSet() {
		t.Fatalf("nil-edit drag must not mutate committed tint before release, got %+v", localTint.Peek())
	}
	if !h.HasText("70%") {
		t.Fatalf("nil-edit header should preview 70%% during drag, got %v", h.Texts())
	}

	// Releasing commits, then Reset clears the shared internal draft too.
	h.Release(ui.Point{X: x(70), Y: y})
	h.Frame()
	if localTint.Peek() != theme.TintPercent(70) || commits != 1 {
		t.Fatalf("after release localTint=%+v commits=%d, want 70%% and 1", localTint.Peek(), commits)
	}
	resetBtn, ok := h.AccessByRole(ui.RoleButton, "Accent strength · Reset strength")
	if !ok {
		t.Fatal("expected reset button after nil-edit commit")
	}
	h.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	h.Frame()
	if localTint.Peek().IsSet() || resets != 1 {
		t.Fatalf("after reset localTint=%+v resets=%d, want unset and 1", localTint.Peek(), resets)
	}
	if !h.HasText("Follow global 40%") {
		t.Fatalf("expected Follow global 40%% after nil-edit reset, got %v", h.Texts())
	}
}

func TestTintRowExternalMutationAndRemountDropStaleCommit(t *testing.T) {
	first := ui.NewSignal(theme.TintPercent(50))
	second := ui.NewSignal(theme.TintPercent(20))
	active := ui.NewSignal(first)
	var edit settings.SliderEdit
	commits := 0

	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(sig *ui.Signal[theme.Tint]) {
			settings.TintRow(&edit, sig, settings.TintRowOptions{
				Title:    prop.Str("Badge tint"),
				OnCommit: func() { commits++ },
			})
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	a, ok := h.AccessByRole(ui.RoleSlider, "Badge tint")
	if !ok {
		t.Fatal("missing badge tint slider")
	}
	r := a.Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2

	// Start dragging first, then externally overwrite first before release.
	h.Press(ui.Point{X: x(50), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(85), Y: y})
	first.Set(theme.TintPercent(30))
	h.Release(ui.Point{X: x(85), Y: y})
	h.Frame()
	if first.Peek() != theme.TintPercent(30) || commits != 0 {
		t.Fatalf("external write during drag should drop stale commit: first=%+v commits=%d", first.Peek(), commits)
	}

	// Start dragging first, then remount onto second before release.
	h.Frame()
	h.Press(ui.Point{X: x(30), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(75), Y: y})
	active.Set(second)
	h.Frame()
	h.Release(ui.Point{X: x(75), Y: y})
	h.Frame()
	if first.Peek() != theme.TintPercent(30) || second.Peek() != theme.TintPercent(20) || commits != 0 {
		t.Fatalf("remount during drag should drop stale commit: first=%+v second=%+v commits=%d", first.Peek(), second.Peek(), commits)
	}
}

func TestTintRowGlobalDefaultReadoutBilingualAndReset(t *testing.T) {
	globalTint := ui.NewSignal(theme.Tint{})
	var edit settings.SliderEdit
	resets := 0

	h := testkit.New(t, func() {
		settings.TintRow(&edit, globalTint, settings.TintRowOptions{
			Global:     true,
			ResetLabel: prop.Str("Reset default"),
			OnReset:    func() { resets++ },
		})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Global unset tracks 40% and shows "Default 40%" (never "Follow global").
	if !h.HasText("Color concentration") {
		t.Fatalf("expected default English title, got %v", h.Texts())
	}
	if !h.HasText("Default 40%") {
		t.Fatalf("expected Default 40%% readout in Global mode, got %v", h.Texts())
	}
	if h.HasText("Follow global 40%") {
		t.Fatalf("Global mode must never display Follow global, got %v", h.Texts())
	}

	// Switch to Simplified Chinese locale.
	h.SetLocale("zh-Hans")
	h.SettleFrames(2)
	if !h.HasText("染色浓度") || !h.HasText("默认 40%") || !h.HasText("单色 0%") || !h.HasText("鲜明 100%") {
		t.Fatalf("expected zh-Hans default strings, got %v", h.Texts())
	}
	if h.HasText("跟随全局 40%") {
		t.Fatalf("Global mode must never display 跟随全局, got %v", h.Texts())
	}

	// Click slider track to write explicit 90%, then reset back to unset.
	a, ok := h.AccessByRole(ui.RoleSlider, "染色浓度")
	if !ok {
		t.Fatal("missing global tint slider")
	}
	r := a.Bounds
	h.ClickAt(ui.Point{X: r.X + r.W*0.90, Y: r.Y + r.H/2})
	h.Frame()
	if !globalTint.Peek().IsSet() || globalTint.Peek() != theme.TintPercent(90) {
		t.Fatalf("globalTint = %+v (%.0f%%), want explicit 90%%", globalTint.Peek(), globalTint.Peek().Percent(0))
	}
	if !h.HasText("90%") {
		t.Fatalf("expected 90%% readout, got %v", h.Texts())
	}

	resetBtn, ok := h.AccessByRole(ui.RoleButton, "染色浓度 · Reset default")
	if !ok {
		t.Fatal("expected reset button for explicit global tint")
	}
	h.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
	h.Frame()
	if globalTint.Peek().IsSet() || resets != 1 {
		t.Fatalf("expected globalTint cleared and resets=1, got %+v resets=%d", globalTint.Peek(), resets)
	}
	if !h.HasText("默认 40%") {
		t.Fatalf("expected 默认 40%% after reset, got %v", h.Texts())
	}
}

func TestTintRowDisabledExplicitAndLateAncestor(t *testing.T) {
	explicitTint := ui.NewSignal(theme.TintPercent(60))
	ancestorTint := ui.NewSignal(theme.TintPercent(60))
	var explicitEdit, ancestorEdit settings.SliderEdit
	changes, resets := 0, 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			settings.Section(settings.SectionOptions{Title: prop.Str("Disabled")}, func(sc *settings.Scope) {
				sc.TintRow(&explicitEdit, explicitTint, settings.TintRowOptions{
					Title:      prop.Str("Disabled tint"),
					ResetLabel: prop.Str("Reset disabled"),
					OnChange:   func() { changes++ },
					OnReset:    func() { resets++ },
				}).Disabled(true)
			})
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				settings.TintRow(&ancestorEdit, ancestorTint, settings.TintRowOptions{
					Title:      prop.Str("Ancestor disabled tint"),
					ResetLabel: prop.Str("Reset ancestor"),
					OnChange:   func() { changes++ },
					OnReset:    func() { resets++ },
				})
			}).Disabled(true)
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	for _, tc := range []struct {
		sliderLabel string
		resetLabel  string
		tint        *ui.Signal[theme.Tint]
	}{
		{"Disabled tint", "Disabled tint · Reset disabled", explicitTint},
		{"Ancestor disabled tint", "Ancestor disabled tint · Reset ancestor", ancestorTint},
	} {
		a, ok := h.AccessByRole(ui.RoleSlider, tc.sliderLabel)
		if !ok {
			t.Fatalf("missing disabled slider %q", tc.sliderLabel)
		}
		if !a.Disabled {
			t.Fatalf("expected slider %q to be disabled", tc.sliderLabel)
		}
		h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W*0.2, Y: a.Bounds.Y + a.Bounds.H/2})
		h.Frame()
		if tc.tint.Peek() != theme.TintPercent(60) || changes != 0 {
			t.Fatalf("disabled slider %q should ignore pointer input, got %.0f%% changes=%d", tc.sliderLabel, tc.tint.Peek().Percent(0), changes)
		}

		resetBtn, ok := h.AccessByRole(ui.RoleButton, tc.resetLabel)
		if !ok || !resetBtn.Disabled {
			t.Fatalf("expected disabled reset button %q, got ok=%t disabled=%t", tc.resetLabel, ok, resetBtn.Disabled)
		}
		h.ClickAt(ui.Point{X: resetBtn.Bounds.X + resetBtn.Bounds.W/2, Y: resetBtn.Bounds.Y + resetBtn.Bounds.H/2})
		h.Frame()
		if !tc.tint.Peek().IsSet() || resets != 0 {
			t.Fatalf("disabled reset button %q should not clear tint, got %+v resets=%d", tc.resetLabel, tc.tint.Peek(), resets)
		}
	}
}

func TestTintRowOnCancelAndStaleGuard(t *testing.T) {
	for _, cause := range []string{"cancel", "disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			committed := ui.NewSignal(theme.TintPercent(30))
			var edit settings.SliderEdit
			mounted := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			commits, cancels := 0, 0
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					settings.TintRow(&edit, committed, settings.TintRowOptions{
						Title:    prop.Str("Global tint"),
						Global:   true,
						OnCommit: func() { commits++ },
						OnCancel: func() { cancels++ },
					}).Disabled(disabled)
				})
			}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)
			a, ok := h.AccessByRole(ui.RoleSlider, "Global tint")
			if !ok {
				t.Fatal("missing Global tint slider")
			}
			y := a.Bounds.Y + a.Bounds.H/2
			h.Press(ui.Point{X: a.Bounds.X + a.Bounds.W*0.30, Y: y}, 0)
			h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W*0.80, Y: y})
			h.Frame()
			switch cause {
			case "cancel":
				h.CancelPress()
			case "disable":
				disabled.Set(true)
			case "unmount":
				mounted.Set(false)
			}
			h.SettleFrames(2)
			if committed.Peek() != theme.TintPercent(30) || commits != 0 || cancels != 1 {
				t.Fatalf("%s: committed=%+v commits=%d cancels=%d, want 30%%/0/1", cause, committed.Peek(), commits, cancels)
			}
		})
	}

	t.Run("external-commit-replacement-suppresses-cancel", func(t *testing.T) {
		committed := ui.NewSignal(theme.TintPercent(30))
		var edit settings.SliderEdit
		commits, cancels := 0, 0
		h := testkit.New(t, func() {
			settings.TintRow(&edit, committed, settings.TintRowOptions{
				Title:    prop.Str("Global tint"),
				Global:   true,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		a, _ := h.AccessByRole(ui.RoleSlider, "Global tint")
		y := a.Bounds.Y + a.Bounds.H/2
		h.Press(ui.Point{X: a.Bounds.X + a.Bounds.W*0.30, Y: y}, 0)
		h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W*0.80, Y: y})
		h.Frame()
		committed.Set(theme.TintPercent(65))
		h.Frame()
		h.Release(ui.Point{X: a.Bounds.X + a.Bounds.W*0.80, Y: y})
		h.Frame()
		if committed.Peek() != theme.TintPercent(65) || commits != 0 || cancels != 0 {
			t.Fatalf("external replace: committed=%+v commits=%d cancels=%d, want 65%%/0/0", committed.Peek(), commits, cancels)
		}
	})

	t.Run("reset-draft-restores-preview-without-mutating-host", func(t *testing.T) {
		committed := ui.NewSignal(theme.Tint{})
		var edit settings.SliderEdit
		commits, cancels := 0, 0
		h := testkit.New(t, func() {
			settings.TintRow(&edit, committed, settings.TintRowOptions{
				Title:    prop.Str("Global tint"),
				Global:   true,
				OnCommit: func() { commits++ },
				OnCancel: func() { cancels++ },
			})
		}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		a := h.MustAccessByRole(ui.RoleSlider, "Global tint")
		y := a.Bounds.Y + a.Bounds.H/2
		h.Press(ui.Point{X: a.Bounds.X + a.Bounds.W*0.40, Y: y}, 0)
		h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W*0.80, Y: y})
		h.Frame()
		if !edit.PreviewTint(committed.Peek()).IsSet() {
			t.Fatal("expected active preview during drag")
		}
		edit.ResetDraft()
		h.Frame()
		h.Release(ui.Point{X: a.Bounds.X + a.Bounds.W*0.80, Y: y})
		h.Frame()
		if committed.Peek().IsSet() || edit.PreviewTint(committed.Peek()).IsSet() || commits != 0 || cancels != 0 {
			t.Fatalf("ResetDraft: committed=%+v preview=%+v commits=%d cancels=%d",
				committed.Peek(), edit.PreviewTint(committed.Peek()), commits, cancels)
		}
	})
}

func TestTintRowOuterDynamicRemountAndDragBackToStart(t *testing.T) {
	tint := ui.NewSignal(theme.TintPercent(40))
	remountKey := ui.NewSignal(0)
	var edit settings.SliderEdit
	commits := 0

	h := testkit.New(t, func() {
		ui.DynamicOn(remountKey.Get, func(int) {
			settings.TintRow(&edit, tint, settings.TintRowOptions{
				Title:    prop.Str("Accent tint"),
				Global:   true,
				Step:     5,
				OnCommit: func() { commits++ },
			})
		})
	}, testkit.WithSize(600, 220), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	focusSlider := func() {
		t.Helper()
		for range 8 {
			if h.MustAccessByRole(ui.RoleSlider, "Accent tint").Focused {
				return
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
		}
		if !h.MustAccessByRole(ui.RoleSlider, "Accent tint").Focused {
			t.Fatal("failed to focus Accent tint slider")
		}
	}

	// Outer DynamicOn remount reusing *SliderEdit -> external Set -> arrow key steps from NEW value.
	remountKey.Set(1)
	h.SettleFrames(2)
	tint.Set(theme.TintPercent(70))
	h.Frame()
	focusSlider()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if tint.Peek() != theme.TintPercent(75) || commits != 1 {
		t.Fatalf("arrow step after outer remount: tint=%+v commits=%d, want 75%%/1", tint.Peek(), commits)
	}

	// Drag out and back to 75% -> release -> external Set must NOT remount slider.
	r := h.MustAccessByRole(ui.RoleSlider, "Accent tint").Bounds
	x := func(pct float32) float32 { return r.X + r.W*pct/100 }
	y := r.Y + r.H/2
	h.Press(ui.Point{X: x(75), Y: y}, 0)
	h.MoveTo(ui.Point{X: x(25), Y: y})
	h.Frame()
	h.MoveTo(ui.Point{X: x(75), Y: y})
	h.Frame()
	h.Release(ui.Point{X: x(75), Y: y})
	h.Frame()
	focusSlider()

	before := h.Stats()
	tint.Set(theme.TintPercent(30))
	h.Frame()
	after := h.Stats()
	if after.Made != before.Made {
		t.Fatalf("external write after drag-back-to-start remounted TintRow slider: Made delta=%d", after.Made-before.Made)
	}
	if !h.MustAccessByRole(ui.RoleSlider, "Accent tint").Focused {
		t.Fatal("external write after drag-back-to-start lost TintRow slider focus")
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if tint.Peek() != theme.TintPercent(35) || commits != 2 {
		t.Fatalf("arrow step after in-place external tint write: tint=%+v commits=%d, want 35%%/2", tint.Peek(), commits)
	}
}

func tintRectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func TestTintRowScaleAlignmentWidthsInheritanceAndRTL(t *testing.T) {
	checkScale := func(t *testing.T, h *testkit.Harness, sl ui.Rect, monoText, midText, vividText string) (mono, mid, vivid ui.Rect) {
		t.Helper()
		mono, mid, vivid = h.MustFind(monoText), h.MustFind(midText), h.MustFind(vividText)
		if tintRectsOverlap(mono, mid) || tintRectsOverlap(mid, vivid) || tintRectsOverlap(mono, vivid) {
			t.Fatalf("scale labels overlapped (%q/%q/%q): mono=%+v mid=%+v vivid=%+v", monoText, midText, vividText, mono, mid, vivid)
		}
		if mid.X < sl.X-1 || mid.X+mid.W > sl.X+sl.W+1 {
			t.Fatalf("mid label %q out of track bounds: mid=%+v slider=%+v", midText, mid, sl)
		}
		return mono, mid, vivid
	}
	mountRow := func(t *testing.T, width *ui.Signal[float32], tint *ui.Signal[theme.Tint], global bool, locale string, opts theme.AppearanceOptions, font string) *testkit.Harness {
		t.Helper()
		var edit settings.SliderEdit
		h := testkit.New(t, func() {
			box := ui.Box().Style(s.Width(width.Get))
			if font != "" {
				box.Style(s.Font(font))
			}
			box.Children(func() {
				settings.TintRow(&edit, tint, settings.TintRowOptions{Global: global, Title: prop.Str("Tint")})
			})
		}, testkit.WithSize(720, 320), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
		h.SetLocale(locale)
		return h
	}
	clickAndCheck := func(t *testing.T, h *testkit.Harness, tint *ui.Signal[theme.Tint], x, y, want float32, tag string) {
		t.Helper()
		h.ClickAt(ui.Point{X: x, Y: y})
		h.Frame()
		if tint.Peek() != theme.TintPercent(want) {
			t.Fatalf("%s: got %.0f%%, want %.0f%%", tag, tint.Peek().Percent(0), want)
		}
	}

	t.Run("widths-global-local-and-locales", func(t *testing.T) {
		for _, tc := range []struct {
			name, locale, mono, def, vivid, font string
			global                               bool
			baseSz                               float32
			widths                               []float32
		}{
			{"en-global", "en", "Monochrome 0%", "Default 40%", "Vivid 100%", "", true, 0, []float32{220, 280, 290, 300, 310, 320, 335, 355, 375, 580}},
			{"en-local", "en", "Monochrome 0%", "Default 40%", "Vivid 100%", "", false, 0, []float32{220, 280, 300, 320, 335, 355, 375, 580}},
			{"zh-local", "zh-Hans", "单色 0%", "默认 40%", "鲜明 100%", "", false, 0, []float32{220, 280, 320, 480}},
			{"en-large-and-ancestor-font", "en", "Monochrome 0%", "Default 40%", "Vivid 100%", "monospace", false, 17, []float32{280, 335, 420, 620}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tint, width := ui.NewSignal(theme.TintPercent(80)), ui.NewSignal(tc.widths[0])
				opts := theme.AppearanceOptions{Tint: theme.TintPercent(40)}
				opts.Typography.BaseSize = tc.baseSz
				h := mountRow(t, width, tint, tc.global, tc.locale, opts, tc.font)
				var madeAfterFirst int
				for i, w := range tc.widths {
					tint.Set(theme.TintPercent(80))
					width.Set(w)
					h.SettleFrames(3)
					if i == 0 {
						madeAfterFirst = h.Stats().Made
					}
					sl := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
					mono, mid, vivid := checkScale(t, h, sl, tc.mono, tc.def, tc.vivid)
					cx, cy := mid.X+mid.W/2, sl.Y+sl.H/2
					if math.Abs(float64(cx-(sl.X+sl.W*0.40))) > 2 {
						t.Fatalf("width=%g: %q center=%.1f, want %.1f (slider=%+v)", w, tc.def, cx, sl.X+sl.W*0.40, sl)
					}
					clickAndCheck(t, h, tint, cx, cy, 40, fmt.Sprintf("width=%g default", w))
					if i == len(tc.widths)-1 {
						if math.Abs(float64(mono.Y-mid.Y)) > 1 || math.Abs(float64(vivid.Y-mid.Y)) > 1 {
							t.Fatalf("width=%g: wide scale not inline: mono=%+v mid=%+v vivid=%+v", w, mono, mid, vivid)
						}
						clickAndCheck(t, h, tint, sl.X+sl.W*0.50, cy, 50, "midpoint")
						clickAndCheck(t, h, tint, sl.X+1, cy, 0, "min-edge")
						clickAndCheck(t, h, tint, sl.X+sl.W-1, cy, 100, "max-edge")
					}
				}
				if h.Stats().Made != madeAfterFirst {
					t.Fatalf("width sweep remounted nodes (Made delta=%d)", h.Stats().Made-madeAfterFirst)
				}
			})
		}
	})

	t.Run("inheritance-stable-height-and-no-overlap", func(t *testing.T) {
		for _, tc := range []struct {
			name, locale, mono, def, vivid, followFmt string
			width                                     float32
			inline                                    bool
		}{
			{"en-wide", "en", "Monochrome 0%", "Default 40%", "Vivid 100%", "Follow global %d%%", 580, true},
			{"en-mid", "en", "Monochrome 0%", "Default 40%", "Vivid 100%", "Follow global %d%%", 320, false},
			{"zh-wide", "zh-Hans", "单色 0%", "默认 40%", "鲜明 100%", "跟随全局 %d%%", 520, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tint, width := ui.NewSignal(theme.TintPercent(50)), ui.NewSignal(tc.width)
				h := mountRow(t, width, tint, false, tc.locale, theme.AppearanceOptions{Tint: theme.TintPercent(40)}, "")
				h.SettleFrames(3)
				sl := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
				mono0, mid0, _ := checkScale(t, h, sl, tc.mono, tc.def, tc.vivid)
				if (math.Abs(float64(mono0.Y-mid0.Y)) <= 1) != tc.inline {
					t.Fatalf("inline=%v, want %v", math.Abs(float64(mono0.Y-mid0.Y)) <= 1, tc.inline)
				}
				baseY, madeBefore := mid0.Y, h.Stats().Made
				for _, pct := range []int{75, 5, 0, 95, 100, 40} {
					h.SetAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(float32(pct))})
					h.SettleFrames(2)
					label := tc.def
					if pct != 40 {
						label = fmt.Sprintf(tc.followFmt, pct)
					}
					_, curMid, _ := checkScale(t, h, sl, tc.mono, label, tc.vivid)
					if math.Abs(float64(curMid.Y-baseY)) > 1 {
						t.Fatalf("pct=%d: scale height bounced from Y=%.1f to %.1f", pct, baseY, curMid.Y)
					}
					if pct == 75 {
						cx := curMid.X + curMid.W/2
						if math.Abs(float64(cx-(sl.X+sl.W*0.75))) > 2 {
							t.Fatalf("pct=75: %q center=%.1f, want %.1f", label, cx, sl.X+sl.W*0.75)
						}
						clickAndCheck(t, h, tint, cx, sl.Y+sl.H/2, 75, "follow-75")
					}
				}
				if h.Stats().Made != madeBefore {
					t.Fatalf("inherited updates remounted nodes (Made delta=%d)", h.Stats().Made-madeBefore)
				}
			})
		}
	})

	t.Run("resize-and-inherit-with-letter-spacing", func(t *testing.T) {
		var edit settings.SliderEdit
		tint, width := ui.NewSignal(theme.TintPercent(80)), ui.NewSignal(float32(580))
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(width.Get), s.LetterSpacing(2)).Children(func() {
				settings.TintRow(&edit, tint, settings.TintRowOptions{Title: prop.Str("Tint")})
			})
		}, testkit.WithSize(720, 360), testkit.WithAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(40)}), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.SettleFrames(2)
		width.Set(220)
		h.Frame()
		sl := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
		_, mid, vivid := checkScale(t, h, sl, "Monochrome 0%", "Default 40%", "Vivid 100%")
		if math.Abs(float64(vivid.X+vivid.W-sl.X-sl.W)) > 1 || math.Abs(float64(mid.Center().X-sl.X-sl.W*0.4)) > 2 {
			t.Fatalf("stale scale on first narrow frame: slider=%v end=%v middle=%v", sl, vivid, mid)
		}
		h.SetAppearanceOptions(theme.AppearanceOptions{Tint: theme.TintPercent(100)})
		h.SettleFrames(3)
		_, narrow, _ := checkScale(t, h, sl, "Monochrome 0%", "Follow global 100%", "Vivid 100%")
		width.Set(580)
		h.SettleFrames(2)
		if wide := h.MustFind("Follow global 100%"); narrow.W+1 < wide.W && wide.W <= sl.W {
			t.Fatalf("inherited reference clipped despite available space: narrow=%v wide=%v", narrow, wide)
		}
	})

	t.Run("rtl-wide-and-mid", func(t *testing.T) {
		tint, width := ui.NewSignal(theme.TintPercent(80)), ui.NewSignal(float32(580))
		h := mountRow(t, width, tint, false, "en", theme.AppearanceOptions{Tint: theme.TintPercent(40)}, "")
		h.SetDirection(ui.RightToLeft)
		for _, w := range []float32{580, 320} {
			tint.Set(theme.TintPercent(80))
			width.Set(w)
			h.SettleFrames(3)
			sl := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
			mono, mid, vivid := checkScale(t, h, sl, "Monochrome 0%", "Default 40%", "Vivid 100%")
			if !(vivid.X < mono.X) {
				t.Fatalf("RTL width=%g endpoints not mirrored: vivid=%+v mono=%+v", w, vivid, mono)
			}
			cx := mid.X + mid.W/2
			if math.Abs(float64(cx-(sl.X+sl.W*0.60))) > 2 {
				t.Fatalf("RTL width=%g Default 40%% center=%.1f, want %.1f", w, cx, sl.X+sl.W*0.60)
			}
			clickAndCheck(t, h, tint, cx, sl.Y+sl.H/2, 40, fmt.Sprintf("RTL width=%g default", w))
		}
		sl := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
		clickAndCheck(t, h, tint, sl.X+sl.W*0.50, sl.Y+sl.H/2, 50, "RTL midpoint")
		h.Key(0, ui.KeyLeft)
		h.Frame()
		if tint.Peek() != theme.TintPercent(55) {
			t.Fatalf("RTL KeyLeft from 50%% committed %.0f%%, want 55%%", tint.Peek().Percent(0))
		}
	})
}

func TestTintRowIndivisibleStepFallsBackToDefault(t *testing.T) {
	for _, badStep := range []float64{3, 7, 15, 30, 150} {
		t.Run(fmt.Sprintf("step-%g", badStep), func(t *testing.T) {
			tint := ui.NewSignal(theme.TintPercent(50))
			var edit settings.SliderEdit
			h := testkit.New(t, func() {
				settings.TintRow(&edit, tint, settings.TintRowOptions{
					Title: prop.Str("Tint"),
					Step:  badStep,
				})
			}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			sl := h.MustAccessByRole(ui.RoleSlider, "Tint")
			h.ClickRect(sl.Bounds)
			h.Key(0, ui.KeyRight)
			h.Frame()
			if tint.Peek() != theme.TintPercent(55) {
				t.Fatalf("step=%g: KeyRight from 50%% got %.0f%%, want default step 55%%", badStep, tint.Peek().Percent(0))
			}
		})
	}
}

func TestTintEndpointAndFractionalStep(t *testing.T) {
	for _, end := range []float32{0, 100} {
		v := ui.NewSignal(theme.TintPercent(40.004))
		var e settings.SliderEdit
		commits := 0
		h := testkit.New(t, func() {
			settings.TintRow(&e, v, settings.TintRowOptions{Title: prop.Str("Tint"), Step: .001, OnCommit: func() { commits++ }})
		}, testkit.WithSize(540, 200), testkit.WithReduceMotion(true))
		for range 3 {
			if h.MustAccessByRole(ui.RoleSlider, "Tint").Focused {
				break
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
		}
		if !h.MustAccessByRole(ui.RoleSlider, "Tint").Focused {
			t.Fatal("slider not focused")
		}
		h.Key(0, ui.KeyRight)
		h.Frame()
		if v.Peek() != theme.TintPercent(40.005) || !h.HasText("40.005%") {
			t.Errorf("fractional step: %v %v", v.Peek(), h.Texts())
		}
		r := h.MustAccessByRole(ui.RoleSlider, "Tint").Bounds
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		h.Press(p, 0)
		p.X = r.X + r.W*end/100
		h.MoveTo(p)
		h.Frame()
		if end == 0 {
			h.Key(0, ui.KeyHome)
		} else {
			h.Key(0, ui.KeyEnd)
		}
		h.Release(p)
		h.Frame()
		if v.Peek() != theme.TintPercent(end) || commits != 2 || e.PreviewTint(v.Peek()) != v.Peek() {
			t.Errorf("end=%v committed=%v count=%d", end, v.Peek(), commits)
		}
	}
}

func TestTintRowSynchronousRevertAllowsSubsequentCommitAndReset(t *testing.T) {
	v := ui.NewSignal(theme.TintPercent(50))
	var e settings.SliderEdit
	commits, resets := 0, 0
	h := testkit.New(t, func() {
		settings.TintRow(&e, v, settings.TintRowOptions{
			Title:      prop.Str("Tint"),
			ResetLabel: prop.Str("Reset"),
			Step:       5,
			OnCommit: func() {
				commits++
				if commits == 1 {
					v.Set(theme.TintPercent(50))
				}
			},
			OnReset: func() {
				resets++
				if resets == 1 {
					v.Set(theme.TintPercent(55))
				}
			},
		})
	}, testkit.WithSize(540, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	focusSlider := func() {
		for range 4 {
			if h.MustAccessByRole(ui.RoleSlider, "Tint").Focused {
				return
			}
			h.Key(0, ui.KeyTab)
			h.Frame()
		}
		t.Fatal("Tint slider did not receive focus")
	}

	focusSlider()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if commits != 1 || v.Peek() != theme.TintPercent(50) {
		t.Fatalf("first rejected commit: commits=%d tint=%+v", commits, v.Peek())
	}

	h.Key(0, ui.KeyRight)
	h.Frame()
	if commits != 2 || v.Peek() != theme.TintPercent(55) {
		t.Fatalf("second commit after synchronous revert failed: commits=%d tint=%+v", commits, v.Peek())
	}

	resetBtn := h.MustAccessByRole(ui.RoleButton, "Tint · Reset")
	h.ClickAt(resetBtn.Bounds.Center())
	h.Frame()
	if resets != 1 || v.Peek() != theme.TintPercent(55) {
		t.Fatalf("rejected reset: resets=%d tint=%+v", resets, v.Peek())
	}

	focusSlider()
	h.Key(0, ui.KeyRight)
	h.Frame()
	if commits != 3 || v.Peek() != theme.TintPercent(60) {
		t.Fatalf("commit after synchronously reverted reset failed: commits=%d tint=%+v", commits, v.Peek())
	}
}
