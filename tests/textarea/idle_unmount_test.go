package textarea_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
)

func TestTextAreaZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	value := ui.NewSignal("Initial notes\nSecond line")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Height(s.Fill), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Button("Outside").Key("outside")
			ui.Show(mounted, func() {
				textarea.TextArea(value, textarea.Options{
					Label:       prop.Str("Release notes"),
					Placeholder: prop.Str("Enter notes..."),
					MinLines:    3,
					MaxLines:    6,
					MaxLength:   240,
				}).Key("textarea-idle")
			})
		})
	}, testkit.WithSize(480, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus, type text, blur to outside button, and verify zero idle repaints after editing.
	h.MustClick("Release notes")
	h.Type("\nThird line")
	h.MustClick("Outside")
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Refocus TextArea (activating native caret timer) and verify clean unmount tears down cleanly.
	h.MustClick("Release notes")
	h.SettleFrames(2)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
}
