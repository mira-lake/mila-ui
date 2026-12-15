package composer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestComposerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	st := composer.NewState()
	st.Text = "Review the release checklist before shipping."
	t.Cleanup(st.Close)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				composer.Composer(st, composer.Options{
					Label:       prop.Str("Message composer"),
					Placeholder: prop.Str("Write a message..."),
					Status:      func() composer.Status { return composer.StatusIdle },
					Attachments: composer.AttachmentOptions{Enabled: prop.True},
					Voice:       composer.VoiceOptions{Enabled: true},
					OnSubmit:    func(composer.SubmitEvent) {},
				}).Key("composer-idle")
			})
		})
	}, testkit.WithSize(720, 420))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Close()
}
