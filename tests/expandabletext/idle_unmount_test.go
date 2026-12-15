package expandabletext_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestExpandableTextZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	expanded := ui.NewSignal(false)
	content := ui.NewSignal(
		"First sentence explains the release process across build, verification, and packaging stages. " +
			"Second sentence covers artifact checksums, incremental diffs, and deterministic metadata. " +
			"Third sentence documents rollback checkpoints and post-deploy verification criteria. " +
			"Fourth sentence ensures the paragraph exceeds the collapsed two-line clamp in the viewport.",
	)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Height(s.Fill), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				expandabletext.Text(expanded, content, expandabletext.Options{
					Lines:     2,
					MoreLabel: prop.Str("Show more"),
					LessLabel: prop.Str("Show less"),
				}).Key("expandabletext-idle")
			})
		})
	}, testkit.WithSize(380, 360))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Expand and collapse through the toggle button, verifying height/fade animation settles cleanly.
	h.MustClick("Show more")
	testkit.Settle(t, h, 120)
	if !expanded.Peek() {
		t.Fatal("ExpandableText did not expand")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	h.MustClick("Show less")
	testkit.Settle(t, h, 120)
	if expanded.Peek() {
		t.Fatal("ExpandableText did not collapse")
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)
	testkit.AssertCleanUnmount(t, h, mounted)
}
