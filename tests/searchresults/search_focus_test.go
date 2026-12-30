package searchresults_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestSearchButtonFocusWhileLoading(t *testing.T) {
	var st searchresults.State
	var request searchresults.Request
	calls, submits := 0, 0
	var before ui.Element
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submits++ })
		ui.Column().Children(func() {
			before = ui.Button("Before")
			searchresults.Panel(&st, searchresults.Options{
				Width: 760, Height: 420, SearchDisabled: st.Loading,
				OnSearch: func(r searchresults.Request) {
					calls++
					request = r
				},
			})
			ui.Button("After")
		})
	}, testkit.WithSize(800, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.Type("hit")
	for i := 1; i <= 2; i++ {
		h.Key(0, ui.KeyTab)
		h.KeyPress(0, ui.KeyEnter)
		if !st.Loading() || request.Query() != "hit" || calls != i {
			t.Fatalf("search %d: calls=%d query=%q", i, calls, request.Query())
		}
		if !h.Focused("Search files") {
			t.Fatalf("search %d dropped focus", i)
		}
		st.Apply(request, searchresults.Batch{Complete: true})
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if calls != i || submits != 0 {
			t.Fatalf("held Enter: calls=%d submits=%d", calls, submits)
		}
	}

	h.MustClick("Search")
	if calls != 3 || !st.Loading() || !h.Focused("Search files") {
		t.Fatal("click did not submit and return to the query")
	}
	// Focus inherits the window's keyboard ring policy.
	before.Focus()
	if !before.Focused() || before.FocusVisible() {
		t.Fatal("pointer action enabled keyboard focus rings")
	}
}
