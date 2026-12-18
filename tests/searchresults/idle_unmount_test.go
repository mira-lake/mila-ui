package searchresults_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestSearchResultsZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st searchresults.State
	t.Cleanup(st.Reset)

	docA := searchresults.NewDocument("doc-a", "v1", "router.go", "internal/http/router.go", "func mountRouter() {\n\tregisterHealth()\n}\n")
	docB := searchresults.NewDocument("doc-b", "v1", "server.go", "internal/http/server.go", "func startServer() {\n\tmountRouter()\n}\n")
	initialRows := append(hits(t, docA, "Router"), hits(t, docB, "Router")...)

	req := st.Begin("Router")
	if !st.Apply(req, searchresults.Batch{Results: initialRows, Complete: true}) {
		t.Fatal("failed to apply initial search batch")
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				searchresults.Panel(&st, searchresults.Options{
					Height: 380,
					OnSearch: func(r searchresults.Request) {
						st.Apply(r, searchresults.Batch{Results: initialRows, Complete: true})
					},
					OnOpen: func(searchresults.Result) {},
					Preview: func(p searchresults.Preview) ui.Element {
						return ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
							ui.Text(p.Document.Title())
							ui.Text(p.Document.Text())
						})
					},
				}).Key("searchresults-idle")
			})
		})
	}, testkit.WithSize(840, 460))
	h.SetLocale("en")

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Switch the selected search result, settle preview reveal, and re-verify zero idle repaints.
	if len(initialRows) < 2 {
		t.Fatalf("expected at least 2 hits, got %d", len(initialRows))
	}
	if !st.Select(initialRows[1].ID()) {
		t.Fatal("failed to select second search hit")
	}
	h.Frame()
	testkit.Settle(t, h, 120)
	if sel, ok := st.Selected(); !ok || sel.ID() != initialRows[1].ID() {
		t.Fatalf("selected hit = (%+v, %t), want %q", sel, ok, initialRows[1].ID())
	}
	testkit.AssertZeroIdleRepaints(t, h, 100)

	// Focus the query field (activating the native caret blink timer) and verify clean unmount stops it.
	st.FocusQuery()
	h.SettleFrames(4)
	h.UnmountFocusedInput(mounted)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Reset()
}

func TestSearchResultsLoadingCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	var st searchresults.State
	t.Cleanup(st.Reset)

	_ = st.Begin("pending")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			ui.Show(mounted, func() {
				searchresults.Panel(&st, searchresults.Options{
					Height: 340,
				}).Key("searchresults-loading")
			})
		})
	}, testkit.WithSize(760, 420))
	h.SetLocale("en")

	// Step several frames while the loading spinner ticks, then unmount cleanly.
	h.SettleFrames(10)
	testkit.AssertCleanUnmount(t, h, mounted)
	st.Reset()
}
