package gallery

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSessionMenuHoldAndPresentation(t *testing.T) {
	for _, width := range []int{390, 1440} {
		for _, dark := range []bool{false, true} {
			for _, language := range []string{"zh-Hans", "en"} {
				for _, keyboard := range []bool{false, true} {
					t.Run(fmt.Sprintf("%d/%v/%s/keyboard%v", width, dark, language, keyboard), func(t *testing.T) {
						s := New()
						defer s.Close()
						s.ComponentsOnly, s.Dark = true, dark
						s.RestoreBrowserLocation("#components/SessionMenu-01")
						tt := ui.NewTester(s.View, width, 900)
						tt.SetLocale(language)
						d := &s.Menus.Forms[8]
						if !tt.HasText(menuCopy(language, "SessionTitle")) || !tt.HasText(menuCopy(language, "SessionDetail")) {
							t.Fatal("target title and metadata are missing")
						}
						mustClick(t, tt, menuCopy(language, "SessionTrigger"))
						// Reveal lifecycle actions through native scrolling/navigation.
						tt.Key(0, ui.KeyEnd)
						tt.Key(0, ui.KeyUp)
						tt.Advance(time.Second)
						mustClick(t, tt, menuCopy(language, "HoldDelete"))
						if d.Last != "" || !d.Object.Open || d.Object.Armed != "" {
							t.Fatal("short delete click dispatched, closed or armed a second click")
						}
						a, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "HoldDelete"))
						if !ok || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) || a.Bounds.Y < 0 || a.Bounds.Y+a.Bounds.H > 900 {
							t.Fatal("hold target is outside the viewport")
						}
						r := a.Bounds
						if keyboard {
							tt.KeyDown(ui.KeySpace)
						} else {
							tt.Press(r.X+r.W/2, r.Y+r.H/2)
						}
						tt.Advance(599 * time.Millisecond)
						if d.Last != "" {
							t.Fatal("session delete fired early")
						}
						tt.Advance(time.Millisecond)
						if d.Last != menuCopy(language, "Delete") || d.Object.Open || d.Object.Dispatched != "delete" {
							t.Fatal("completed hold did not dispatch the original session deletion intent")
						}
						if keyboard {
							tt.KeyUp(ui.KeySpace)
						} else {
							tt.Release(r.X+r.W/2, r.Y+r.H/2)
						}
						tt.Key(0, ui.KeyF2)
						if d.Last != menuCopy(language, "Rename") {
							t.Fatal("rename shortcut changed")
						}
						tt.Key(ui.Alt, ui.KeyE)
						if d.Last != menuCopy(language, "Export") || s.Menus.Previews[8].Last != "" {
							t.Fatal("export shortcut failed or detail state leaked into preview")
						}
						source := d.code.text
						if !strings.Contains(source, "HoldDuration: 600 * time.Millisecond") || !strings.Contains(source, "LeadingIcon: icons.Trash2()") || strings.Contains(source, "ConfirmLabel:") {
							t.Fatal("usage does not match the typed-icon hold interaction")
						}
					})
				}
			}
		}
	}
}

func TestSessionMenuUsesAvailableHeight(t *testing.T) {
	for _, height := range []int{640, 1100} {
		for _, language := range []string{"zh-Hans", "en"} {
			t.Run(fmt.Sprintf("%d/%s", height, language), func(t *testing.T) {
				s := New()
				defer s.Close()
				s.ComponentsOnly = true
				s.RestoreBrowserLocation("#components/SessionMenu-01")
				tt := ui.NewTester(s.View, 1440, height)
				tt.SetLocale(language)
				mustClick(t, tt, menuCopy(language, "SessionTrigger"))
				panel, ok := tt.AccessByRole(ui.RoleMenu, menuCopy(language, "SessionTrigger"))
				if !ok || panel.Bounds.Y < 12 || panel.Bounds.Y+panel.Bounds.H > float32(height)-12 {
					t.Fatalf("menu escaped the window edge margin: %+v", panel.Bounds)
				}
				if height == 1100 {
					for _, spec := range sessionCommandSpecs(&s.Menus.Forms[8], language) {
						row, ok := tt.AccessByRole(ui.RoleMenuItem, spec.entry.Label)
						if !ok || row.Offscreen || row.Bounds.H < 36 {
							t.Fatalf("roomy window clipped %q: %+v", spec.entry.Label, row)
						}
					}
				} else {
					last, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "Details"))
					if !ok || (!last.Offscreen && last.Bounds.H >= 36) {
						t.Fatal("constrained menu no longer has a bounded scroll viewport")
					}
				}
				tt.Key(0, ui.KeyEnd)
				last, ok := tt.AccessByRole(ui.RoleMenuItem, menuCopy(language, "Details"))
				if !ok || last.Offscreen || last.Bounds.H < 36 {
					t.Fatal("native navigation did not reveal the full last action")
				}
				tt.Key(0, ui.KeyEnter)
				if s.Menus.Forms[8].Last != menuCopy(language, "Details") || s.Menus.Forms[8].Object.Open {
					t.Fatal("last action cannot dispatch after height fitting")
				}
			})
		}
	}
}
