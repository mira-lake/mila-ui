package textdiff_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

func TestTextDiffZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	c1, err := textdiff.Compare(
		"Enable automatic caching for read requests.",
		"Enable bounded automatic caching for read and head requests.",
		textdiff.Words,
	)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := textdiff.Compare(
		"Timeout defaults to 30 seconds.",
		"Timeout defaults to 15 seconds with jitter.",
		textdiff.Characters,
	)
	if err != nil {
		t.Fatal(err)
	}

	mounted := ui.NewSignal(true)
	comparison := ui.NewSignal(c1)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(520), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				textdiff.View(comparison.Get, textdiff.Options{
					Description: prop.Str("Configuration summary diff"),
					Display:     textdiff.Combined,
				}).Key("textdiff-idle")
			})
		})
	}, testkit.WithSize(580, 280))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Swap reactive comparison snapshot and verify zero idle repaints.
	comparison.Set(c2)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
