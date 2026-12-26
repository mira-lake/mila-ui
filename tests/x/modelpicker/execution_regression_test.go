package modelpicker_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/goal"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestComposerDynamicSubtreeThemeExecutionAndGoal(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	light := *lightTok.Native
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	dark := *darkTok.Native
	subTheme := ui.NewSignal(&light)
	var es modelpicker.State
	t.Cleanup(es.Dismiss)
	var gs goal.State
	t.Cleanup(gs.Dismiss)

	var panelEl ui.Element
	tt := testkit.NewDeferred(t, func() {
		ui.Themed(subTheme).Style(s.Width(580), s.Padding(12), s.Gap(8)).Children(func() {
			panelEl = modelpicker.Panel(&es, modelpicker.Options{
				Models:  testkit.Fixed([]modelpicker.Model{{ID: "m1", Label: "Alpha"}}),
				ModelID: prop.Str("m1"),
				Permissions: func() []modelpicker.Permission {
					return []modelpicker.Permission{
						{ID: "p1", Label: "Ask"},
						{ID: "p2", Label: "Auto"},
					}
				},
				PermissionID: prop.Str("p1"),
			}, 580)
			goal.Popover(&gs, goal.Options{
				Status: func() goal.Status { return goal.Active },
				Title:  prop.Str("Ship fixes"),
			})
		})
	}, 640, 560, testkit.WithReduceMotion(true))
	tt.SettleFrames(3)

	goalBtn := tt.MustAccessByRole(ui.RoleButton, "Goal")
	goalBefore := testkit.CropRGBA(tt.Image(), goalBtn.Bounds).Pix
	goalBeforeCopy := append([]byte(nil), goalBefore...)

	subTheme.Set(&dark)
	tt.SettleFrames(4)

	pb := panelEl.Bounds()
	bg := tt.Image().RGBAAt(int(pb.X+pb.W-8), int(pb.Y+8))
	if !testkit.ColorNear(bg, darkTok.Surface.Base) && !testkit.ColorNear(bg, darkTok.Surface.Overlay) {
		t.Fatalf("modelpicker.Panel surface ignored dynamic ui.Themed dark switch: got %v, want dark surface (%v / %v)", bg, darkTok.Surface.Base, darkTok.Surface.Overlay)
	}

	goalBtn = tt.MustAccessByRole(ui.RoleButton, "Goal")
	goalAfter := testkit.CropRGBA(tt.Image(), goalBtn.Bounds).Pix
	if bytes.Equal(goalBeforeCopy, goalAfter) {
		t.Fatal("goal.Popover trigger ignored dynamic ui.Themed dark switch (pixels unchanged)")
	}
	gb := goalBtn.Bounds
	goalBg := tt.Image().RGBAAt(int(gb.X+3), int(gb.Y+3))
	if lum := (int(goalBg.R) + int(goalBg.G) + int(goalBg.B)) / 3; lum > 140 {
		t.Fatalf("goal.Popover trigger surface stayed light under dark ui.Themed switch: got %v (lum=%d, light surface=%v)", goalBg, lum, lightTok.Surface.Base)
	}

	tt.ClickAt(testkit.AccessCenter(goalBtn))
	tt.SettleFrames(3)
	dlg := tt.MustAccessByRole(ui.RoleDialog, "Goal")
	db := dlg.Bounds
	dlgBg := tt.Image().RGBAAt(int(db.X+db.W-6), int(db.Y+db.H-6))
	if !testkit.ColorNear(dlgBg, darkTok.Surface.Overlay) && !testkit.ColorNear(dlgBg, darkTok.Surface.Base) {
		t.Fatalf("goal.Popover dialog surface ignored dynamic ui.Themed dark switch: got %v, want dark surface (%v / %v)", dlgBg, darkTok.Surface.Overlay, darkTok.Surface.Base)
	}

	subTheme.Set(&light)
	tt.SettleFrames(4)
	dlg = tt.MustAccessByRole(ui.RoleDialog, "Goal")
	db = dlg.Bounds
	dlgLightBg := tt.Image().RGBAAt(int(db.X+db.W-6), int(db.Y+db.H-6))
	if !testkit.ColorNear(dlgLightBg, lightTok.Surface.Overlay) && !testkit.ColorNear(dlgLightBg, lightTok.Surface.Base) {
		t.Fatalf("open goal.Popover dialog ignored live ui.Themed light switch: got %v, want light surface (%v / %v)", dlgLightBg, lightTok.Surface.Overlay, lightTok.Surface.Base)
	}
}

func TestComposerExecutionPermissionsPreservesSegmentedOnChange(t *testing.T) {
	var es modelpicker.State
	t.Cleanup(es.Dismiss)
	permID := ui.NewSignal("ask")
	perms := []modelpicker.Permission{
		{ID: "read", Label: "Read"},
		{ID: "ask", Label: "Ask"},
		{ID: "auto", Label: "Auto"},
	}
	tt := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(640), s.Padding(8)).Children(func() {
			modelpicker.Panel(&es, modelpicker.Options{
				Permissions:        func() []modelpicker.Permission { return perms },
				PermissionID:       permID.Get,
				OnPermissionChange: func(id string) { permID.Set(id) },
			}, 640)
		})
	}, 680, 320, testkit.WithReduceMotion(true))
	tt.SettleFrames(2)

	before := tt.Stats()
	permID.Set("auto")
	tt.Frame()
	after := tt.Stats()
	if made := after.Made - before.Made; made != 0 {
		t.Fatalf("changing modelpicker.Panel permission rebuilt %d nodes (want 0)", made)
	}
}
