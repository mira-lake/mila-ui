package tabs

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBodyFocusLeavePreservesBookkeepingWhileFocusRemainsInside(t *testing.T) {
	ui.TakeTurn(t)
	selected := ui.NewSignal("a")
	items := ui.NewSignalFunc([]Item{
		{ID: "a", Label: "Alpha", Closable: true},
		{ID: "b", Label: "Beta", Closable: true},
	}, nil)
	var (
		st         *tabsState
		extBtn     ui.Element
		closeCalls []string
	)
	tt := ui.NewTester(func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		theme.WithAppearance(app, func() {
			ui.Column().Children(func() {
				source := readers.SplitList[Item](items)
				st = &tabsState{c: ui.Current(), alive: true}
				st.readRaw, st.itemsDyn = source.Getter(), source.Live != nil
				o := Options{
					Overflow: TabOverflowScroll,
					OnClose:  func(id string) { closeCalls = append(closeCalls, id) },
				}
				st.bindInputs(selected, &o)
				st.mount()
				extBtn = ui.Button("Outside")
			})
		})
	}, 420, 200)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if st.focusedTabID != "a" || !st.focusedTabVis {
		t.Fatalf("expected focusedTabID=a focusedTabVis=true, got id=%q vis=%t", st.focusedTabID, st.focusedTabVis)
	}

	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	if !slices.Equal(closeCalls, []string{"a"}) {
		t.Fatalf("expected Delete to request closing a, got %v", closeCalls)
	}
	if st.stripState.CloseFocusID != "a" {
		t.Fatalf("expected CloseFocusID=a after Delete, got %q", st.stripState.CloseFocusID)
	}

	// Simulate window-level SurfaceBlur notifying body.OnFocusLeave while Alpha
	// still holds element focus inside the strip.
	st.handleBodyFocusLeave()
	if st.focusedTabID != "a" || !st.focusedTabVis || st.stripState.CloseFocusID != "a" {
		t.Fatalf("body focus leave while focus stayed inside cleared bookkeeping: id=%q vis=%t closeFocus=%q",
			st.focusedTabID, st.focusedTabVis, st.stripState.CloseFocusID)
	}

	// Genuine focus movement outside the strip must clear focus and pending close records.
	extBtn.Focus()
	tt.Frame()
	if st.focusedTabID != "" || st.focusedTabVis || st.stripState.CloseFocusID != "" {
		t.Fatalf("leaving strip to external control kept stale bookkeeping: id=%q vis=%t closeFocus=%q",
			st.focusedTabID, st.focusedTabVis, st.stripState.CloseFocusID)
	}

	st.pendingFocusID = "b"
	st.pendingFocusVis = true
	st.stripState.CloseFocusID = "a"
	st.handleBodyFocusLeave()
	if st.pendingFocusID != "" || st.pendingFocusVis || st.stripState.CloseFocusID != "" {
		t.Fatalf("body focus leave with external focus kept pending recovery state: pending=%q vis=%t closeFocus=%q",
			st.pendingFocusID, st.pendingFocusVis, st.stripState.CloseFocusID)
	}
}
