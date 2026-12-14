package surface_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestShortModalScrollsLocalizedChromeAndBodyIndependently(t *testing.T) {
	title := strings.Repeat("Arbeitsbereichseinstellungen für gemeinsam verwaltete Projekte ", 3)
	description := strings.Repeat("Prüfen Sie die Zugriffsrechte, bevor Sie diese Änderungen übernehmen. ", 4)
	for _, name := range []string{"Dialog", "Drawer"} {
		t.Run(name, func(t *testing.T) {
			open := ui.NewSignal(true)
			scroll := ui.NewScrollState()
			var bodyClicked, actionClicked bool
			const lastBody = "Letzter Eintrag"
			const lastAction = "Übernehmen"
			tt := testkit.New(t, func() {
				body := func() {
					for i := range 9 {
						ui.Text(fmt.Sprintf("Projekt %d", i))
					}
					ui.Button(lastBody).Style(s.Height(24)).OnClick(func() { bodyClicked = true })
				}
				actions := func() {
					for i := range 4 {
						ui.Button(fmt.Sprintf("Option %d", i)).Style(s.Size(110, 27), s.NoShrink(true))
					}
					ui.Button(lastAction).Style(s.Size(110, 27), s.NoShrink(true)).OnClick(func() { actionClicked = true })
				}
				switch name {
				case "Dialog":
					surface.Dialog(open, surface.DialogOptions{Title: prop.Str(title), Description: prop.Str(description)}, body, actions, scroll)
				case "Drawer":
					surface.Drawer(open, surface.DrawerOptions{Title: prop.Str(title), Description: prop.Str(description)}, body, actions, scroll)
				}
			}, testkit.WithSize(195, 156), testkit.WithReduceMotion(true))

			panel, ok := tt.AccessByRole(ui.RoleDialog, title)
			if !ok || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > 156 {
				t.Fatalf("modal outside window or missing: %+v", panel.Bounds)
			}
			firstBody, bodyOK := tt.Find("Projekt 0")
			firstAction, actionOK := tt.Find("Option 0")
			if !bodyOK || !actionOK || firstAction.Y-firstBody.Y < 32 {
				t.Fatalf("body has no useful viewport: first row=%+v first action=%+v", firstBody, firstAction)
			}
			before := tt.MustFind(description)
			tt.Scroll(ui.Point{X: panel.Bounds.X + 20, Y: panel.Bounds.Y + 10}, 0, 2000)
			after := tt.MustFind(description)
			if after.Y >= before.Y || after.Y+after.H >= firstBody.Y || scroll.Y() != 0 {
				t.Fatalf("description did not scroll to its end independently: before=%+v after=%+v body=%+v scroll=%v", before, after, firstBody, scroll.Y())
			}

			tt.Scroll(ui.Point{X: firstBody.X + 6, Y: firstBody.Y + 6}, 0, 1000)
			if err := tt.Click(lastBody); err != nil || scroll.Y() <= 0 || !bodyClicked {
				t.Fatalf("last body control unreachable: scroll=%v clicked=%v err=%v", scroll.Y(), bodyClicked, err)
			}
			bodyOffset := scroll.Y()
			tt.Scroll(ui.Point{X: firstAction.X + 6, Y: firstAction.Y + 6}, 0, 1000)
			if err := tt.Click(lastAction); err != nil || !actionClicked || scroll.Y() != bodyOffset {
				t.Fatalf("last wrapped action unreachable: body scroll=%v clicked=%v err=%v", scroll.Y(), actionClicked, err)
			}
		})
	}
}
