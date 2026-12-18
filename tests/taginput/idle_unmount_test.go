package taginput_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func TestTagInputZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := taginput.NewState("")
	tags := ui.NewSignalFunc([]string{"release", "desktop"}, slices.Equal)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Button("Outside").Key("outside")
			ui.Show(mounted, func() {
				taginput.Input(st, tags, taginput.Options{
					Label:       prop.Str("Labels"),
					Placeholder: prop.Str("Add label"),
					Comma:       true,
					Suggestions: func() []string { return []string{"release", "desktop", "backend", "docs"} },
					OnChange:    func([]string) {},
				}).Key("taginput-idle")
			})
		})
	}, testkit.WithSize(460, 360))
	h.SetLocale("en")
	h.Frame()

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus tag input, type and commit a new tag, blur focus, and verify zero idle repaints.
	h.MustClick("Labels")
	h.Type("backend")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(tags.Peek(), []string{"release", "desktop", "backend"}) {
		t.Fatalf("TagInput did not commit tag: got %v", tags.Peek())
	}
	h.MustClick("Outside")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Refocus tag input (opening suggestions and native text caret) and verify clean unmount.
	h.MustClick("Labels")
	h.Type("do")
	h.SettleFrames(2)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
}
