package modelpicker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestExecutionLevelRendererKeyAndStaleCallbacks(t *testing.T) {
	t.Run("ClosureRenderersDistinctAndParamsPreserveMount", func(t *testing.T) {
		var state modelpicker.State
		t.Cleanup(state.Dismiss)
		mounts := map[string]int{}
		makeRenderer := func(tag string) modelpicker.LevelRenderer {
			return func(ctx ui.Reader[*modelpicker.LevelContext]) {
				mounts[tag]++
				ui.Text(func() string {
					c := ctx.Get()
					return tag + ":" + c.SelectedID + ":" + c.SpeedID
				})
			}
		}

		modelID := ui.NewSignal("a")
		effort := ui.NewSignal("low")
		speed := ui.NewSignal("std")
		fast := ui.NewSignal(false)
		bKey := ui.NewSignal("v1")
		bTag := ui.NewSignal("beta-v1")

		tt := testkit.NewToolbar(t, 760, 520, false, func() {
			testkit.WithReducedMotion(func() {
				modelpicker.Panel(&state, modelpicker.Options{
					Models: func() []modelpicker.Model {
						return []modelpicker.Model{
							{
								ID: "a", Label: "Alpha",
								SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
								SupportedSpeeds: []modelpicker.SpeedMode{
									{ID: "std", Label: "Standard", Speed: modelpicker.SpeedStandard},
									{ID: "fast", Label: "Fast", Speed: modelpicker.SpeedFast},
								},
								RenderLevel: makeRenderer("alpha"),
							},
							{
								ID: "b", Label: "Beta",
								SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}},
								RenderLevel:      makeRenderer(bTag.Get()),
								RenderLevelKey:   bKey.Get(),
							},
						}
					},
					ModelID: modelID.Get,
					Effort:  effort.Get,
					Speed:   speed.Get,
					Fast:    fast.Get,
				}, 0)
			})
		})
		tt.SettleFrames(2)

		if !tt.HasText("alpha:low:std") || mounts["alpha"] != 1 {
			t.Fatalf("alpha renderer did not mount cleanly: mounts=%v", mounts)
		}
		// Effort, speed, and fast changes must NOT remount the level renderer.
		effort.Set("high")
		speed.Set("fast")
		fast.Set(true)
		tt.Frame()
		if !tt.HasText("alpha:high:fast") || mounts["alpha"] != 1 {
			t.Fatalf("parameter update remounted level renderer: mounts=%v", mounts)
		}

		// Switching to model b with same closure function body must mount beta-v1 (no PC collision).
		modelID.Set("b")
		tt.Frame()
		if !tt.HasText("beta-v1:high:") || mounts["beta-v1"] != 1 {
			t.Fatalf("closure renderer collided across models: mounts=%v", mounts)
		}

		// Swapping RenderLevelKey on the same model remounts cleanly.
		bTag.Set("beta-v2")
		bKey.Set("v2")
		tt.Frame()
		if !tt.HasText("beta-v2:high:") || mounts["beta-v2"] != 1 {
			t.Fatalf("RenderLevelKey swap did not remount renderer: mounts=%v", mounts)
		}
	})

	t.Run("StaleContextCallbacksAndSpeedToggleReverify", func(t *testing.T) {
		var state modelpicker.State
		t.Cleanup(state.Dismiss)
		modelID := ui.NewSignal("a")
		modelsRev := ui.NewSignal(0)
		models := []modelpicker.Model{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
				SupportedSpeeds: []modelpicker.SpeedMode{
					{ID: "std", Label: "Standard", Speed: modelpicker.SpeedStandard},
					{ID: "fast", Label: "Fast", Speed: modelpicker.SpeedFast},
				},
			},
			{
				ID: "b", Label: "Beta",
				SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}},
			},
		}
		var captured *modelpicker.LevelContext
		var efforts, speeds []string
		var fasts []bool
		switchOnSpeed := false

		tt := testkit.NewToolbar(t, 760, 520, false, func() {
			testkit.WithReducedMotion(func() {
				modelpicker.Panel(&state, modelpicker.Options{
					Models:  func() []modelpicker.Model { modelsRev.Get(); return models },
					ModelID: modelID.Get,
					Effort:  prop.Str("low"),
					Speed:   prop.Str("std"),
					RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
						ui.Dynamic(func() {
							captured = ctx.Get()
							ui.Text(captured.Model.ID)
						})
					},
					OnEffortChange: func(id string) { efforts = append(efforts, id) },
					OnSpeedChange: func(id string) {
						speeds = append(speeds, id)
						if switchOnSpeed {
							modelID.Set("b")
							ui.Flush()
						}
					},
					OnFastChange: func(on bool) { fasts = append(fasts, on) },
				}, 0)
			})
		})
		tt.SettleFrames(2)

		staleA := captured
		if staleA == nil || staleA.Model.ID != "a" {
			t.Fatalf("unexpected captured context: %+v", staleA)
		}

		// Switch a -> b -> a: generation changed, so staleA callbacks must all be rejected.
		modelID.Set("b")
		tt.Frame()
		modelID.Set("a")
		tt.Frame()

		staleA.OnSelect("high")
		staleA.OnSpeedChange("fast")
		staleA.OnFastChange(true)
		if len(efforts) != 0 || len(speeds) != 0 || len(fasts) != 0 {
			t.Fatalf("stale generation callbacks fired: efforts=%v speeds=%v fasts=%v", efforts, speeds, fasts)
		}

		// Current generation context rejects removed effort / speed options.
		freshA := captured
		models = []modelpicker.Model{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}},
			},
			{ID: "b", Label: "Beta"},
		}
		modelsRev.Set(modelsRev.Peek() + 1)
		tt.Frame()
		freshA.OnSelect("high")
		freshA.OnSpeedChange("fast")
		freshA.OnFastChange(true)
		if len(efforts) != 0 || len(speeds) != 0 || len(fasts) != 0 {
			t.Fatalf("removed capabilities still fired: efforts=%v speeds=%v fasts=%v", efforts, speeds, fasts)
		}

		// Restore speeds on model a; clicking Fast toggle when OnSpeedChange switches model to b
		// must NOT call OnFastChange for b.
		models = []modelpicker.Model{
			{
				ID: "a", Label: "Alpha",
				SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}},
				SupportedSpeeds: []modelpicker.SpeedMode{
					{ID: "std", Label: "Standard", Speed: modelpicker.SpeedStandard},
					{ID: "fast", Label: "Fast", Speed: modelpicker.SpeedFast},
				},
			},
			{ID: "b", Label: "Beta"},
		}
		modelsRev.Set(modelsRev.Peek() + 1)
		tt.Frame()
		switchOnSpeed = true
		tt.MustClick("Fast")
		if !slices.Equal(speeds, []string{"fast"}) || len(fasts) != 0 {
			t.Fatalf("speed toggle fired OnFastChange after model switch: speeds=%v fasts=%v", speeds, fasts)
		}
	})
}

func TestModelPanelRemountStalePostDoesNotStealPendingSubmit(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	state.Query = "al"
	mountRev := ui.NewSignal(0)
	var picks []string
	var post func(func())
	var curInput *ui.TextInputElement

	models := []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}
	tt := testkit.NewToolbar(t, 760, 520, false, func() {
		c := ui.Current()
		post = c.Post
		testkit.WithReducedMotion(func() {
			ui.DynamicOn(mountRev.Get, func(rev int) {
				tag := "m1"
				if rev > 0 {
					tag = "m2"
				}
				modelpicker.Panel(&state, modelpicker.Options{
					Models:            testkit.Fixed(models),
					ModelID:           prop.Str("beta"),
					SearchPlaceholder: prop.Str("Filter models"),
					OnSearchInput:     func(inp *ui.TextInputElement) { curInput = inp },
					OnModelChange: func(id string) {
						picks = append(picks, tag+":"+id)
					},
				}, 0)
			})
		})
	})
	tt.SettleFrames(2)
	tt.MustClick("Filter models")

	// Schedule mount 1 submit, remount mount 2 before mount 1's Post runs, and schedule mount 2 submit.
	post(func() {
		tt.Key(0, ui.KeyEnter)
		ui.Flush()
		mountRev.Set(1)
		ui.Flush()
		if curInput != nil {
			curInput.Focus()
		}
		tt.Key(0, ui.KeyEnter)
		ui.Flush()
	})
	tt.SettleFrames(3)

	if !slices.Equal(picks, []string{"m2:alpha"}) {
		t.Fatalf("stale mount Post stole or leaked pendingSubmit: picks=%v", picks)
	}
}

func TestInlineModelPanelCloseNotifiesQueryClear(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	state.Query = "alpha"
	mounted := ui.NewSignal(true)
	models := []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}

	tt := testkit.NewToolbar(t, 760, 520, false, func() {
		testkit.WithReducedMotion(func() {
			ui.Show(mounted.Get, func() {
				modelpicker.Panel(&state, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: prop.Str("alpha"),
				}, 0)
			})
		})
	})
	tt.SettleFrames(2)
	checkPickerOptions(t, tt, "Alpha")

	// Close() on mounted inline panel clears Query and notifies live so full list reappears.
	state.Dismiss()
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("Close() did not clear Query: %q", state.Query)
	}
	checkPickerOptions(t, tt, "Alpha", "Beta")

	// Repeated Close() is a silent no-op.
	state.Dismiss()
	tt.Frame()
	checkPickerOptions(t, tt, "Alpha", "Beta")

	// Unmounting inline panel with active Query clears Query silently during cleanup.
	state.Query = "beta"
	state.Refresh()
	tt.Frame()
	checkPickerOptions(t, tt, "Beta")
	mounted.Set(false)
	tt.Frame()
	if state.Query != "" {
		t.Fatalf("unmount cleanup did not clear Query: %q", state.Query)
	}
}
