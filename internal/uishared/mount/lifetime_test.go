package mount_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTemporaryBindingsLeaveNoPaintChildren(t *testing.T) {
	for name, bind := range map[string]func(ui.Element){
		"button": func(b ui.Element) { buttonface.ObserveDisabled(b) },
		"choice": func(b ui.Element) { choiceface.PressSwell(b, choiceface.PressSwellOptions{}) },
		"clipboard": func(b ui.Element) {
			clipboard.Bind(b, func() string { return "a" }, clipboard.Options[int]{Busy: prop.True})
		},
		"hold":      func(b ui.Element) { hold.Bind(b, hold.Options{}) },
		"blur":      func(b ui.Element) { inputframe.AttachBlurProbe(b, nil, nil) },
		"scheduler": func(b ui.Element) { mount.NewScheduler(b) },
		"row":       func(b ui.Element) { navrow.StyleNavigationRow(b, 0, false) },
		"lockout":   func(b ui.Element) { mount.BindLockout(b, prop.True, nil, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			show := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				b := ui.ButtonBase().Style(s.Size(80, 30))
				ui.Show(show, func() { bind(b) })
			}, 160, 80)
			defer tt.Close()
			repaint := func() int {
				// Redraw the complete tree, including access-hidden probes.
				before := tt.Stats().Painted
				tt.SetScale(1)
				return tt.Stats().Painted - before
			}
			idle := repaint()
			for range 3 {
				show.Set(true)
				tt.Frame()
				show.Set(false)
				tt.Frame()
			}
			if n := repaint(); n > idle {
				t.Fatalf("painted %d nodes after unmount, initially %d", n, idle)
			}
		})
	}
}
