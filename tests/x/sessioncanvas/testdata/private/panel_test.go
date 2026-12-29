package sessioncanvas

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCompanionReleasesPanels(t *testing.T) {
	for _, label := range []string{"Open companion panel overlay", "Companion panel settings"} {
		t.Run(label, func(t *testing.T) {
			ui.TakeTurn(t)
			var st CompanionState
			tt := ui.NewTesterWith(func() {
				CompanionPane(&st, CompanionOptions{AvailableWidth: func() float32 { return 600 }, Cards: []CompanionCard{{ID: "a", Title: "Card", Render: func() { ui.Text("Content") }}}})
			}, 700, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !st.previewPanel.Valid() && !st.configPanel.Valid() {
				t.Fatal("no panel")
			}
			check := func() {
				t.Helper()
				if st.previewPanel != (ui.Element{}) || st.configPanel != (ui.Element{}) {
					t.Error("closed panel retained a window")
				}
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			check()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Close()
			check()
		})
	}
}
