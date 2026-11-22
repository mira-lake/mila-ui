package surface_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestShortModalScrollsLocalizedChromeAndBodyIndependently(t *testing.T) {
	title := strings.Repeat("Arbeitsbereichseinstellungen für gemeinsam verwaltete Projekte ", 3)
	description := strings.Repeat("Prüfen Sie die Zugriffsrechte, bevor Sie diese Änderungen übernehmen. ", 4)
	for _, name := range []string{"Dialog", "Drawer"} {
		t.Run(name, func(t *testing.T) {
			open := true
			var scroll ui.ScrollState
			var bodyClicked, actionClicked bool
			const lastBody = "Letzter Eintrag"
			const lastAction = "Übernehmen"
			tt := ui.NewTesterWith(func(c *ui.Context) {
				body := func() {
					for i := range 9 {
						ui.Text(c, fmt.Sprintf("Projekt %d", i))
					}
					ui.Button(c, lastBody).Height(24).OnClick(func() { bodyClicked = true })
				}
				actions := func() {
					for i := range 4 {
						ui.Button(c, fmt.Sprintf("Option %d", i)).Size(110, 27).Shrink(0)
					}
					ui.Button(c, lastAction).Size(110, 27).Shrink(0).OnClick(func() { actionClicked = true })
				}
				switch name {
				case "Dialog":
					surface.Dialog(c, &open, surface.DialogOptions{Title: title, Description: description}, body, actions, &scroll)
				case "Drawer":
					surface.Drawer(c, &open, surface.DrawerOptions{Title: title, Description: description}, body, actions, &scroll)
				}
			}, 195, 156, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			panel, ok := tt.AccessByRole(ui.RoleDialog, title)
			if !ok || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > 156 {
				t.Fatalf("modal outside window or missing: %+v", panel.Bounds)
			}
			firstBody, bodyOK := tt.Find("Projekt 0")
			firstAction, actionOK := tt.Find("Option 0")
			if !bodyOK || !actionOK || firstAction.Y-firstBody.Y < 32 {
				t.Fatalf("body has no useful viewport: first row=%+v first action=%+v", firstBody, firstAction)
			}
			before, ok := tt.Find(description)
			if !ok {
				t.Fatal("localized description missing")
			}
			tt.Scroll(panel.Bounds.X+20, panel.Bounds.Y+10, 0, 1000)
			after, ok := tt.Find(description)
			if !ok || after.Y >= before.Y || after.Y+after.H >= firstBody.Y || scroll.Y != 0 {
				t.Fatalf("description did not scroll to its end independently: before=%+v after=%+v body=%+v scroll=%v", before, after, firstBody, scroll.Y)
			}

			tt.Scroll(firstBody.X+6, firstBody.Y+6, 0, 1000)
			if err := tt.Click(lastBody); err != nil || scroll.Y <= 0 || !bodyClicked {
				t.Fatalf("last body control unreachable: scroll=%v clicked=%v err=%v", scroll.Y, bodyClicked, err)
			}
			bodyOffset := scroll.Y
			tt.Scroll(firstAction.X+6, firstAction.Y+6, 0, 1000)
			if err := tt.Click(lastAction); err != nil || !actionClicked || scroll.Y != bodyOffset {
				t.Fatalf("last wrapped action unreachable: body scroll=%v clicked=%v err=%v", scroll.Y, actionClicked, err)
			}
		})
	}
}
