package icons_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestIconsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	active := ui.NewSignal(false)
	fileName := ui.NewSignal("README.md")
	folderOpen := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(12), s.Padding(16), s.Align(s.Center)).Children(func() {
			ui.Show(mounted, func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					icons.Morph(icons.MorphMenu, active, icons.MorphOptions{Size: 24}).Key("morph-menu-idle")
					icons.Morph(icons.MorphPlay, active, icons.MorphOptions{Size: 24}).Key("morph-play-idle")
					icons.DrawFileType(fileName, 20, theme.Tint{}).Key("filetype-idle")
					icons.DrawFolder(folderOpen, 20, theme.Tint{}).Key("folder-idle")
					ui.Icon(icons.Sparkles()).Style(s.Width(20), s.Height(20)).Key("svg-idle")
				})
			})
		})
	}, testkit.WithSize(320, 120))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle morph active state, file type, and folder open state; verify settling back to zero idle repaints.
	active.Set(true)
	fileName.Set("main.go")
	folderOpen.Set(true)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Start another morph transition and unmount mid-animation to verify clean teardown.
	active.Set(false)
	h.SettleFrames(3)
	testkit.AssertCleanUnmount(t, h, mounted)
}
