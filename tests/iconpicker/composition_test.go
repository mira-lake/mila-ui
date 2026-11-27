package iconpicker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/iconpicker"
)

func TestEscapeAfterCompositionBetweenBuildsReturnsFocus(t *testing.T) {
	var state iconpicker.State
	value, changes := "folder", 0
	builds := 0
	endComposition := false
	var tt *ui.Tester
	tt = ui.NewTester(func(c *ui.Context) {
		builds++
		iconpicker.Picker(c, &value, &state, iconpicker.Options{
			Label: "Project", OnChange: func(string) { changes++ },
		})
		if endComposition {
			endComposition = false
			frame := builds
			c.WriteClipboardThen("", func(error) { tt.Compose("", 0) })
			c.WriteClipboardThen("", func(error) {
				if builds != frame {
					t.Fatal("unexpected build before Escape")
				}
				tt.Key(0, ui.KeyEscape)
			})
		}
	}, 380, 450)
	click(t, tt, ui.RolePopUpButton, "Project")
	tt.Compose("star", 4)
	endComposition = true
	tt.Frame()
	if state.Open || !tt.Focused("Project") || value != "folder" || changes != 0 {
		t.Fatalf("Escape after composition: open=%t trigger focused=%t value=%q changes=%d", state.Open, tt.Focused("Project"), value, changes)
	}
}

func TestSearchPreeditKeysBetweenBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{{"Down", ui.KeyDown}, {"Escape", ui.KeyEscape}} {
		t.Run(tc.name, func(t *testing.T) {
			cat := makeCatalog(t, iconpicker.Entry{Name: "star"}, iconpicker.Entry{Name: "folder"})
			s := iconpicker.State{Open: true}
			value, changes := "folder", 0
			var tt *ui.Tester
			var batch func()
			markOnKey := false
			tt = ui.NewTester(func(c *ui.Context) {
				c.Root().ObserveInput(func(ev ui.InputEvent) {
					if markOnKey && ev.Kind == ui.InputKeyDown {
						// Inject the mark after Tester's platform IME filter.
						markOnKey = false
						tt.Compose("ta", 2)
					}
				}).DrawOver(func(*ui.Painter, ui.Rect) {
					if send := batch; send != nil {
						batch = nil
						send()
					}
				})
				iconpicker.Picker(c, &value, &s, iconpicker.Options{Catalog: cat, OnChange: func(string) { changes++ }})
			}, 380, 450)
			tt.Type("s")
			markOnKey = true
			batch = func() { tt.Key(0, tc.key); tt.Compose("", 0) }
			tt.Frame()
			tt.Frame()
			if markOnKey || !s.Open || !tt.Focused("Search icons") || s.Query != "s" || changes != 0 || value != "folder" {
				t.Fatalf("candidate key delivered=%t open=%t editing=%t query=%q changes=%d value=%q",
					!markOnKey, s.Open, tt.Focused("Search icons"), s.Query, changes, value)
			}
			batch = func() { tt.Type("ta"); tt.Key(0, ui.KeyDown) }
			tt.Frame()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if s.Open || s.Query != "sta" || value != "star" || changes != 1 || !tt.Focused("Icon") {
				t.Fatalf("ordinary confirmation: open=%t query=%q value=%q changes=%d", s.Open, s.Query, value, changes)
			}
		})
	}
}
