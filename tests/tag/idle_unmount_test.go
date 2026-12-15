package tag_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func TestTagZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	checked := ui.NewSignal(false)
	selected := ui.NewSignalFunc([]string{"search"}, slices.Equal)
	items := []tag.AnimatedItem{
		{ID: "search", Label: "Code Search", Icon: icons.Search()},
		{ID: "terminal", Label: "Terminal", Icon: icons.Terminal()},
		{ID: "git", Label: "Git Worktree", Icon: icons.GitBranch()},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(500), s.Gap(12), s.Padding(16)).Children(func() {
			ui.Show(mounted, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						tag.Tag("Release", tag.Options{Tone: func() tag.Tone { return tag.Brand }}).Key("tag-static-idle")
						tag.CheckableTag(checked, "Pinned", tag.Options{Tone: func() tag.Tone { return tag.Processing }}).Key("tag-checkable-idle")
						tag.LinkTag("Docs", "https://example.invalid/docs", tag.LinkTagOptions{}).Key("tag-link-idle")
					})
					tag.AnimatedTags(selected, items, tag.AnimatedTagsOptions{
						ShowClear: true,
					}).Key("tag-animated-idle")
				})
			})
		})
	}, testkit.WithSize(560, 380))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Toggle checkable tag and transfer an item in AnimatedTags, settle, and re-verify zero idle repaints.
	h.MustClick("Pinned")
	h.MustClick("Add Terminal")
	testkit.Settle(t, h, 120)
	if !checked.Peek() || !slices.Contains(selected.Peek(), "terminal") {
		t.Fatalf("tag interaction did not apply: checked=%t selected=%v", checked.Peek(), selected.Peek())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Start another transfer animation and unmount mid-flight to verify clean teardown.
	h.MustClick("Remove Terminal")
	h.SettleFrames(2)
	testkit.AssertCleanUnmount(t, h, mounted)
}
