package modelpicker_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestPickerDismissPreservesFocusedModalDialog(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	dlgOpen := ui.NewSignal(false)
	models := []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}

	tt := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
			modelpicker.Picker(&state, modelpicker.Options{
				Models:  testkit.Fixed(models),
				ModelID: prop.Str("alpha"),
			})
			surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm action")}, func() {
				ui.Button("Dialog Confirm").AutoFocus()
			}, nil, nil)
		})
	}, 760, 560, testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	tt.MustClick("Alpha")
	if !state.Open {
		t.Fatal("picker did not open")
	}

	dlgOpen.Set(true)
	tt.SettleFrames(4)
	if !tt.Focused("Dialog Confirm") {
		t.Fatal("dialog button did not receive focus")
	}

	state.Dismiss()
	tt.SettleFrames(4)

	if state.Open {
		t.Fatal("picker remained open after Dismiss")
	}
	if !tt.Focused("Dialog Confirm") {
		t.Fatalf("picker Dismiss stole focus from modal Dialog (trigger focused=%v)", tt.Focused("Alpha"))
	}
}

func TestPickerKeepFocusToolbarPreservesEditorFocusOnDismiss(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	text := ui.NewSignal("draft")
	models := []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
	}

	tt := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12), s.Justify(s.End)).Children(func() {
			ui.TextInput(text).Label("Editor").Style(s.Width(280), s.Height(32))
			ui.Row().KeepFocus().Children(func() {
				modelpicker.Picker(&state, modelpicker.Options{
					Models:  testkit.Fixed(models),
					ModelID: prop.Str("alpha"),
				})
			})
		})
	}, 760, 560, testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	tt.MustClick("Editor")
	if !tt.Focused("Editor") {
		t.Fatal("editor did not receive focus")
	}
	tt.MustClick("Alpha")
	if !state.Open {
		t.Fatal("picker did not open")
	}

	tt.Key(0, ui.KeyEscape)
	tt.SettleFrames(4)

	if state.Open {
		t.Fatal("Escape did not dismiss picker")
	}
	if !tt.Focused("Editor") {
		t.Fatalf("Escape stole focus from Editor (trigger focused=%v)", tt.Focused("Alpha"))
	}
}

func TestPickerNormalTriggerDismissRestoresTriggerFocus(t *testing.T) {
	for _, keyboard := range []bool{false, true} {
		name := "click"
		if keyboard {
			name = "keyboard"
		}
		t.Run(name, func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			models := []modelpicker.Model{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
			}
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Justify(s.End)).Children(func() {
					modelpicker.Picker(&state, modelpicker.Options{
						Models:  testkit.Fixed(models),
						ModelID: prop.Str("alpha"),
					})
				})
			}, 760, 560, testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if keyboard {
				tt.MustFocus("Alpha")
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.MustClick("Alpha")
			}
			if !state.Open {
				t.Fatal("picker did not open")
			}
			tt.Key(0, ui.KeyEscape)
			tt.SettleFrames(4)
			if state.Open || !tt.Focused("Alpha") {
				t.Fatalf("Escape: open=%v triggerFocused=%v", state.Open, tt.Focused("Alpha"))
			}
		})
	}
}

func TestPanelCollapseSearchDoesNotJumpOuterScrollView(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	outerScroll := ui.NewScrollState()
	models := []modelpicker.Model{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
		{ID: "gamma", Label: "Gamma"},
	}

	tt := testkit.NewDeferred(t, func() {
		ui.ScrollView().Style(s.Width(640), s.Height(220), s.Overflow(s.Scroll)).TrackScroll(outerScroll).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(260), s.NoShrink(true))
			modelpicker.Panel(&state, modelpicker.Options{
				Models:            testkit.Fixed(models),
				ModelID:           prop.Str("alpha"),
				SearchPlaceholder: prop.Str("Filter models"),
			}, 560)
			ui.Box().Style(s.Width(s.Fill), s.Height(260), s.NoShrink(true))
		})
	}, 680, 260, testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	outerScroll.ScrollTo(0, 260)
	tt.SettleFrames(4)
	beforeY := outerScroll.Y()
	if beforeY < 200 {
		t.Fatalf("outer scroll did not move to target offset: got %v", beforeY)
	}

	tt.MustClick("Filter models")
	tt.Type("Be")
	tt.SettleFrames(2)
	afterSearchY := outerScroll.Y()

	tt.Key(0, ui.KeyEscape)
	tt.SettleFrames(4)

	if _, expanded := tt.AccessByRole(ui.RoleTextField, "Filter models"); expanded || state.Query != "" {
		t.Fatalf("search did not collapse: expanded=%v query=%q", expanded, state.Query)
	}
	if afterCollapseY := outerScroll.Y(); afterCollapseY != afterSearchY {
		t.Fatalf("collapseSearch jumped outer ScrollView from %v to %v (delta=%v)", afterSearchY, afterCollapseY, afterCollapseY-afterSearchY)
	}
}

func TestModelFavoriteRebuildPreservesModalDialogFocus(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	dlgOpen := ui.NewSignal(false)
	modelsSig := ui.NewSignalFunc([]modelpicker.Model{
		{ID: "alpha", Label: "Alpha", Favorite: false},
		{ID: "beta", Label: "Beta", Favorite: false},
	}, nil)

	tt := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			modelpicker.Panel(&state, modelpicker.Options{
				Models:  modelsSig.Get,
				ModelID: prop.Str("alpha"),
				OnToggleFavorite: func(id string) {
					next := slices.Clone(modelsSig.Peek())
					for i := range next {
						if next[i].ID == id {
							next[i].Favorite = !next[i].Favorite
						}
					}
					modelsSig.Set(next)
					dlgOpen.Set(true)
				},
			}, 560)
			surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Favorite updated")}, func() {
				ui.Button("Confirm favorite").AutoFocus()
			}, nil, nil)
		})
	}, 760, 560, testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	row := tt.MustAccessByRole(ui.RoleListItem, "Alpha")
	tt.MoveTo(row.Bounds.Center())
	tt.Frame()
	tt.MustFocus("Favorite Alpha")
	tt.Key(0, ui.KeyEnter)
	tt.SettleFrames(4)

	if !dlgOpen.Peek() {
		t.Fatal("dialog did not open on favorite toggle")
	}
	if !tt.Focused("Confirm favorite") {
		t.Fatalf("favorite list rebuild stole focus from modal dialog (star focused=%v)", tt.Focused("Unfavorite Alpha"))
	}
}

func TestModelFavoriteRebuildPreservesAttachedOverlayFocus(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	modelsSig := ui.NewSignalFunc([]modelpicker.Model{
		{ID: "alpha", Label: "Alpha", Favorite: false},
		{ID: "beta", Label: "Beta", Favorite: false},
	}, nil)
	var overlayBtn ui.Element
	var ctx *ui.Context

	tt := testkit.NewDeferred(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
			anchor := ui.Button("Overlay anchor")
			ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Offset: 4}, func(ui.Element) {
				overlayBtn = ui.Button("Attached Overlay Action")
			})
			modelpicker.Panel(&state, modelpicker.Options{
				Models:  modelsSig.Get,
				ModelID: prop.Str("alpha"),
				OnToggleFavorite: func(id string) {
					next := slices.Clone(modelsSig.Peek())
					for i := range next {
						if next[i].ID == id {
							next[i].Favorite = !next[i].Favorite
						}
					}
					slices.Reverse(next)
					modelsSig.Set(next)
					ctx.Post(func() { overlayBtn.Focus() })
				},
			}, 560)
		})
	}, 760, 560, testkit.WithReduceMotion(true))
	tt.SetLocale("en")

	row := tt.MustAccessByRole(ui.RoleListItem, "Alpha")
	tt.MoveTo(row.Bounds.Center())
	tt.Frame()
	tt.MustFocus("Favorite Alpha")
	tt.Key(0, ui.KeyEnter)
	tt.SettleFrames(4)

	if !tt.Focused("Attached Overlay Action") {
		t.Fatalf("favorite list rebuild stole focus from attached overlay button (star focused=%v)", tt.Focused("Unfavorite Alpha"))
	}
}

func TestModelFavoriteReorderKeepsStarVisibleWithoutOuterScroll(t *testing.T) {
	makeModels := func() []modelpicker.Model {
		list := make([]modelpicker.Model, 31)
		list[0] = modelpicker.Model{ID: "alpha", Label: "Alpha"}
		for i := 1; i < len(list); i++ {
			list[i] = modelpicker.Model{
				ID:    fmt.Sprintf("m%02d", i),
				Label: fmt.Sprintf("Model %02d", i),
			}
		}
		return list
	}

	for _, mode := range []string{"picker", "panel"} {
		t.Run(mode, func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			modelsSig := ui.NewSignalFunc(makeModels(), nil)
			outerScroll := ui.NewScrollState()

			tt := testkit.NewDeferred(t, func() {
				opts := modelpicker.Options{
					Models:  modelsSig.Get,
					ModelID: prop.Str("alpha"),
					OnToggleFavorite: func(id string) {
						next := slices.Clone(modelsSig.Peek())
						for i := range next {
							if next[i].ID == id {
								next[i].Favorite = !next[i].Favorite
							}
						}
						slices.Reverse(next)
						modelsSig.Set(next)
					},
				}
				if mode == "picker" {
					ui.ScrollView().Style(s.Width(760), s.Height(560), s.Overflow(s.Scroll)).TrackScroll(outerScroll).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(460), s.NoShrink(true))
						modelpicker.Picker(&state, opts)
						ui.Box().Style(s.Width(s.Fill), s.Height(300), s.NoShrink(true))
					})
				} else {
					ui.ScrollView().Style(s.Width(760), s.Height(360), s.Overflow(s.Scroll)).TrackScroll(outerScroll).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(240), s.NoShrink(true))
						modelpicker.Panel(&state, opts, 560)
						ui.Box().Style(s.Width(s.Fill), s.Height(300), s.NoShrink(true))
					})
				}
			}, 800, 600, testkit.WithReduceMotion(true))
			tt.SetLocale("en")

			if mode == "panel" {
				outerScroll.ScrollTo(0, 240)
				tt.SettleFrames(4)
			} else {
				tt.MustClick("Alpha")
				tt.SettleFrames(4)
			}
			beforeOuterY := outerScroll.Y()

			tt.MustFocus("Alpha")
			for i := 0; i < 4 && !tt.Focused("Favorite Alpha"); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("Favorite Alpha") {
				t.Fatal("Tab did not reach Favorite Alpha")
			}

			tt.Key(0, ui.KeyEnter)
			tt.SettleFrames(20)

			star, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Alpha")
			if !ok || !star.Focused {
				t.Fatalf("Unfavorite Alpha missing or unfocused after reorder: ok=%v focused=%v", ok, star.Focused)
			}
			listBox := tt.MustAccessByRole(ui.RoleList, "Model").Bounds
			if star.Bounds.W <= 0 || star.Bounds.H <= 0 || star.Bounds.Y < listBox.Y || star.Bounds.Y+star.Bounds.H > listBox.Y+listBox.H+1 {
				t.Fatalf("focused Unfavorite Alpha is off-screen after reorder: star=%+v list=%+v", star.Bounds, listBox)
			}
			if gotOuterY := outerScroll.Y(); gotOuterY != beforeOuterY {
				t.Fatalf("reordering favorite jumped outer ScrollView from %v to %v", beforeOuterY, gotOuterY)
			}
		})
	}
}
