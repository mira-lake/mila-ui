package heatmap_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestHeatmapReplacePreservesWindowFocusAndTabOrder(t *testing.T) {
	t.Run("disjoint-forward-tab-enters-new-window-without-accidental-select", func(t *testing.T) {
		var st heatmap.ActivityHeatmapState
		mustReplace(t, &st, "2026-01-01", "2026-01-04", nil)
		picks := 0
		var hm ui.Element
		var c *ui.Context
		h := testkit.New(t, func() {
			c = ui.Current()
			ui.Column().Children(func() {
				ui.Button("Before")
				hm = heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{
					OnSelect: func(heatmap.HeatmapDay) { picks++ },
				})
				ui.Button("After")
			})
		}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("2026-01-01 · 0")
		h.KeyPress(0, ui.KeyEnter)
		mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
		h.Frame()

		// Window focus stays inside the heatmap on its neutral focus anchor.
		if !ui.Untrack(c.Root().FocusWithin) || !ui.Untrack(hm.FocusWithin) {
			t.Fatal("Replace shifting window forward dropped focus outside heatmap")
		}
		// Inherited Enter repeat and fresh Enter on the anchor must not select a different day.
		before := picks
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if picks != before {
			t.Fatalf("Enter on post-Replace focus anchor selected a new day: picks %d -> %d", before, picks)
		}

		// Tab enters the new window's first date cell, where arrow navigation works immediately.
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("2026-01-05 · 0") {
			t.Fatal("Tab after Replace did not enter the new window's first day 2026-01-05")
		}
		h.Key(0, ui.KeyDown)
		h.Frame()
		if !h.Focused("2026-01-06 · 0") {
			t.Fatal("Down arrow after entering new window did not move focus to 2026-01-06")
		}
	})

	t.Run("shift-tab-moves-before-heatmap-and-overlapping-removal-keeps-focus", func(t *testing.T) {
		for _, tc := range []struct {
			name             string
			initStart, initE string
			focusDay         string
			nextStart, nextE string
		}{
			{
				name:      "disjoint-backward",
				initStart: "2026-01-10", initE: "2026-01-16",
				focusDay:  "2026-01-12 · 0",
				nextStart: "2026-01-01", nextE: "2026-01-07",
			},
			{
				name:      "overlapping-shift",
				initStart: "2026-01-01", initE: "2026-01-10",
				focusDay:  "2026-01-01 · 0",
				nextStart: "2026-01-04", nextE: "2026-01-14",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var st heatmap.ActivityHeatmapState
				mustReplace(t, &st, tc.initStart, tc.initE, nil)
				var hm ui.Element
				h := testkit.New(t, func() {
					ui.Column().Children(func() {
						ui.Button("Before")
						hm = heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
						ui.Button("After")
					})
				}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.MustFocus(tc.focusDay)
				h.Frame()
				mustReplace(t, &st, tc.nextStart, tc.nextE, nil)
				h.Frame()

				if !ui.Untrack(hm.FocusWithin) {
					t.Fatalf("%s: Replace removing focused date dropped focus outside heatmap", tc.name)
				}
				h.Key(ui.Shift, ui.KeyTab)
				h.Frame()
				if !h.Focused("Before") {
					t.Fatalf("%s: Shift+Tab from post-Replace anchor did not move focus before heatmap", tc.name)
				}
			})
		}
	})

	t.Run("respects-host-blur-external-focus-and-window-state", func(t *testing.T) {
		for _, mode := range []string{"host-blur", "host-redirect", "external-focus", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				var st heatmap.ActivityHeatmapState
				mustReplace(t, &st, "2026-01-01", "2026-01-04", nil)
				var c *ui.Context
				var outside, hm ui.Element
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Children(func() {
						outside = ui.Button("Outside")
						hm = heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
					})
				}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				switch mode {
				case "external-focus":
					outside.Focus()
					h.Frame()
					mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
					h.Frame()
					if !outside.Focused() {
						t.Fatal("Replace while external button focused stole focus")
					}
				case "host-blur":
					h.MustFocus("2026-01-01 · 0")
					h.Frame()
					mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
					ui.Flush()
					c.Blur()
					h.SettleFrames(2)
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("Replace focus handoff overrode host Blur")
					}
				case "host-redirect":
					h.MustFocus("2026-01-01 · 0")
					h.Frame()
					mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
					ui.Flush()
					outside.Focus()
					h.SettleFrames(2)
					if !outside.Focused() {
						t.Fatal("Replace focus handoff overrode explicit host focus redirect")
					}
				case "inactive":
					h.MustFocus("2026-01-01 · 0")
					h.Frame()
					h.SetWindowActive(false)
					mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
					h.SettleFrames(2)
					if ui.Untrack(hm.FocusWithin) {
						t.Fatal("Replace handed off focus while window was inactive")
					}
				case "hidden":
					h.MustFocus("2026-01-01 · 0")
					h.Frame()
					h.SetWindowHidden(true)
					mustReplace(t, &st, "2026-01-05", "2026-01-11", nil)
					h.SettleFrames(2)
					if ui.Untrack(hm.FocusWithin) {
						t.Fatal("Replace handed off focus while window was hidden")
					}
				}
			})
		}
	})

	t.Run("held-escape-isolated-across-replace-to-anchor", func(t *testing.T) {
		t.Run("host-shortcut", func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			mustReplace(t, &st, "2025-01-05", "2025-01-18", nil)
			presses, repeats := 0, 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() {
					if ui.Current().ShortcutRepeated() {
						repeats++
					} else {
						presses++
					}
				})
				heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
			}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			h.KeyPress(0, ui.KeyEscape)
			mustReplace(t, &st, "2025-02-05", "2025-02-18", nil)
			h.Frame()
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if presses != 0 || repeats != 0 {
				t.Fatalf("held Escape leaked to host after Replace moved focus to anchor: presses=%d repeats=%d", presses, repeats)
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if presses != 1 {
				t.Fatalf("fresh Escape did not reach host: presses=%d", presses)
			}
		})

		t.Run("outer-dialog", func(t *testing.T) {
			var st heatmap.ActivityHeatmapState
			mustReplace(t, &st, "2025-01-05", "2025-01-18", nil)
			dialogOpen := ui.NewSignal(true)
			var hm ui.Element
			h := testkit.New(t, func() {
				surface.Dialog(dialogOpen, surface.DialogOptions{Title: prop.Str("Activity")}, func() {
					hm = heatmap.ActivityHeatmap(&st, heatmap.ActivityHeatmapOptions{})
				}, nil, nil)
			}, testkit.WithSize(560, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			h.MustFocus("2025-01-05 · 0")
			h.Frame()
			h.KeyPress(0, ui.KeyEscape)
			mustReplace(t, &st, "2025-02-05", "2025-02-18", nil)
			h.Frame()
			if !dialogOpen.Peek() || !ui.Untrack(hm.FocusWithin) {
				t.Fatalf("after Replace during held Escape: dialog=%v focusWithin=%v", dialogOpen.Peek(), ui.Untrack(hm.FocusWithin))
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !dialogOpen.Peek() {
				t.Fatal("held Escape repeat after Replace leaked and closed outer surface.Dialog")
			}
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if dialogOpen.Peek() {
				t.Fatal("fresh Escape did not close outer surface.Dialog")
			}
		})
	})
}
