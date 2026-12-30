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
	lock := ui.NewSignal(false)
	var before ui.Element
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { submits++ })
		ui.Column().Children(func() {
			before = ui.Button("Before")
			searchresults.Panel(&st, searchresults.Options{
				Width: 760, Height: 420,
				SearchDisabled: func() bool { return lock.Get() && st.Loading() },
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
	// A new query replaces the button without disabling it. Lock only on retry.
	for i := 1; i <= 2; i++ {
		lock.Set(i == 2)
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

	for _, touch := range []bool{false, true} {
		h.MustFocus("Search files")
		h.Type("x")
		for _, retry := range []bool{false, true} {
			lock.Set(retry)
			if retry {
				h.MustFocus("Search")
			}
			at := h.MustAccessByRole(ui.RoleButton, "Search").Bounds.Center()
			prev := calls
			if touch {
				h.FingerDown(at)
				h.FingerUp(at)
			} else {
				h.ClickAt(at)
			}
			if calls != prev+1 || !st.Loading() || h.Focused("Search files") || h.TextInputState().Active {
				t.Errorf("touch=%t retry=%t: calls=%d loading=%t query focus=%t input active=%t",
					touch, retry, calls-prev, st.Loading(), h.Focused("Search files"), h.TextInputState().Active)
			}
			st.Apply(request, searchresults.Batch{Complete: true})
			h.Frame()
			// Focus inherits the window's keyboard ring policy.
			before.Focus()
			if !before.Focused() || before.FocusVisible() {
				t.Fatal("pointer action enabled keyboard focus rings")
			}
		}
	}
}
