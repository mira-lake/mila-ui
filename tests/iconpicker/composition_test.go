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
	if _, live := any(ui.TextKey{}).(interface{ Composing() bool }); !live {
		if !state.Open {
			t.Fatal("Escape dismissed the picker while the build snapshot was composing")
		}
		tt.Key(0, ui.KeyEscape)
	}
	if state.Open || !tt.Focused("Project") || value != "folder" || changes != 0 {
		t.Fatalf("Escape after composition: open=%t trigger focused=%t value=%q changes=%d", state.Open, tt.Focused("Project"), value, changes)
	}
}
