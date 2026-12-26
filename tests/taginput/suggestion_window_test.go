package taginput_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

func choices(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("Choice %04d", i)
	}
	return out
}

func TestSuggestionPrimaryReleaseRequiresOriginalRow(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"beta", "best"} }}, true)
	f.Type("b")
	a := f.MustAccessByRole(ui.RoleListItem, "beta").Bounds.Center()
	b := f.MustAccessByRole(ui.RoleListItem, "best").Bounds.Center()
	f.Press(a, 0)
	f.MoveTo(b)
	f.PressButton(b, 1, 1)
	f.Release(b)
	f.ReleaseButton(b, 1)
	f.check(t, "b", 0, "alpha")
	f.ClickAt(b)
	f.check(t, "", 1, "alpha", "best")
}

func TestSuggestionInitialArrowKeepsIdentity(t *testing.T) {
	dir := ui.NewSignalFunc([]string{"A", "B"}, slices.Equal)
	f := newIMEField(t, taginput.Options{Suggestions: dir.Get}, true)
	f.Key(0, ui.KeyEscape)
	f.Key(0, ui.KeyUp)
	dir.Set([]string{"A", "B", "C"})
	f.Frame()
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", "B")
}

func TestSuggestionResizeRevealsActive(t *testing.T) {
	dir := choices(40)
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return dir }}, true)
	f.Resize(420, 460)
	for range 7 {
		f.Key(0, ui.KeyDown)
	}
	f.Resize(420, 170)
	f.SettleFrames(2)
	if row := f.MustAccessByRole(ui.RoleListItem, dir[6]); !row.Focused || row.Offscreen || row.Bounds.H == 0 {
		t.Fatalf("active row after resize: %+v", row)
	}
}

func TestSuggestionWindowNavigation(t *testing.T) {
	dir := choices(1000)
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return dir }}, true)
	f.Key(0, ui.KeyDown)
	if n := len(f.AccessAll()); n > 60 {
		t.Errorf("mounted %d nodes", n)
	}
	active := func() int {
		t.Helper()
		f.SettleFrames(2)
		for _, row := range f.AccessAll() {
			if row.Role == ui.RoleListItem && row.Focused {
				if row.Offscreen || row.Bounds.H == 0 || row.SetSize != len(dir) || row.PosInSet < 1 || row.PosInSet > len(dir) || row.Name != dir[row.PosInSet-1] {
					t.Fatalf("active option: %+v", row)
				}
				return row.PosInSet
			}
		}
		t.Fatal("no active option")
		return 0
	}
	f.Key(0, ui.KeyEnd)
	if got := active(); got != len(dir) {
		t.Fatalf("End reached %d", got)
	}
	f.Key(0, ui.KeyPageUp)
	if got := active(); got >= len(dir)-1 || got <= 1 {
		t.Fatalf("PageUp reached %d", got)
	}
	f.Key(0, ui.KeyHome)
	if got := active(); got != 1 {
		t.Fatalf("Home reached %d", got)
	}
	f.Key(0, ui.KeyPageDown)
	at := active()
	if at <= 2 || at >= len(dir) {
		t.Fatalf("PageDown reached %d", at)
	}
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", dir[at-1])
}

func TestSuggestionDirectoryReusedAcrossQueries(t *testing.T) {
	dir := choices(50)
	calls := 0
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { calls++; return dir }}, true)
	before := calls
	f.Type("C")
	f.Type("h")
	if calls != before {
		t.Fatalf("unchanged directory read %d times", calls-before)
	}
}

func TestTagEditorNarrowWidth(t *testing.T) {
	for _, w := range []float32{60, 80, 100} {
		state := taginput.NewState("")
		values := ui.NewSignalFunc([]string(nil), slices.Equal)
		h := testkit.New(t, func() { taginput.Input(state, values, taginput.Options{}) }, testkit.WithSize(w, 160))
		r := h.MustAccessByRole(ui.RoleTextField, "").Bounds
		if r.W <= 0 || r.X+r.W > w-6 {
			t.Errorf("width %v editor %v", w, r)
		}
	}
}

func BenchmarkSuggestionWindow(b *testing.B) {
	for _, n := range []int{20, 1000, 5000} {
		dir := choices(n)
		for _, op := range []string{"reopen", "filter"} {
			b.Run(fmt.Sprintf("%s/%d", op, n), func(b *testing.B) {
				state := taginput.NewState("")
				values := ui.NewSignalFunc([]string(nil), slices.Equal)
				h := testkit.New(b, func() {
					taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags"), Suggestions: func() []string { return dir }})
				}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
				h.MustClick("Tags")
				if op == "filter" {
					h.Type("C")
				}
				var made int
				b.ReportAllocs()
				for b.Loop() {
					b.StopTimer()
					if op == "reopen" {
						h.Key(0, ui.KeyEscape)
					} else {
						state.Draft.Set("C")
						h.Frame()
					}
					start := h.Stats().Made
					b.StartTimer()
					if op == "reopen" {
						h.Key(0, ui.KeyDown)
					} else {
						h.Type("h")
					}
					made += h.Stats().Made - start
				}
				b.ReportMetric(float64(made)/float64(b.N), "nodes/op")
			})
		}
	}
}

func TestSuggestionDuplicateQueryKeepsFeedback(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"alpha", "alphabet", "alphanumeric"} }}, true)
	f.Type("alph")
	f.Type("a")
	for _, name := range []string{"alphabet", "alphanumeric"} {
		row := f.MustAccessByRole(ui.RoleListItem, name)
		if row.Focused || row.Selected || row.Offscreen {
			t.Errorf("unexpected duplicate query match: %+v", row)
		}
	}
	for _, name := range []string{"alpha", "Create “alpha”"} {
		if _, ok := f.AccessByRole(ui.RoleListItem, name); ok {
			t.Errorf("duplicate query offered %q", name)
		}
	}
	f.Key(0, ui.KeyEnter)
	f.check(t, "alpha", 0, "alpha")
	if !f.HasText("alpha is already added.") {
		t.Error("missing duplicate feedback")
	}
	f.SettleFrames(2)
	status := f.MustAccessByRole(ui.RoleStatus, "alpha is already added.").Bounds
	popup := f.MustAccessByRole(ui.RoleList, "").Bounds
	if popup.Y < status.Y+status.H && popup.Y+popup.H > status.Y {
		t.Errorf("popup %v covers duplicate feedback %v", popup, status)
	}
	f.Key(0, ui.KeyDown)
	if row := f.MustAccessByRole(ui.RoleListItem, "alphabet"); !row.Focused {
		t.Error("Down did not highlight alphabet")
	}
	f.Key(0, ui.KeyEnter)
	f.check(t, "", 1, "alpha", "alphabet")
}

func TestSuggestionDottedISearchAndIdentity(t *testing.T) {
	f := newIMEField(t, taginput.Options{Suggestions: func() []string { return []string{"İ"} }}, true)
	f.Type("i")
	f.MustAccessByRole(ui.RoleListItem, "İ")
	f.MustAccessByRole(ui.RoleListItem, "Create “i”")
}

func TestTagInputTrimmedValueReleasesPadding(t *testing.T) {
	draft := "tag" + strings.Repeat(" ", 1<<16)
	state := taginput.NewState(draft)
	values := ui.NewSignalFunc([]string(nil), slices.Equal)
	h := testkit.New(t, func() { taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags")}) }, testkit.WithSize(420, 160))
	h.MustClick("Tags")
	h.Key(0, ui.KeyEnter)
	if got := values.Peek(); !slices.Equal(got, []string{"tag"}) || unsafe.StringData(got[0]) == unsafe.StringData(draft) {
		t.Error("trimmed tag missing or retains padded draft")
	}
}

func TestTagInputDuplicateStyleUpdates(t *testing.T) {
	dir := choices(100)
	state := taginput.NewState(dir[0])
	values := ui.NewSignalFunc(dir, slices.Equal)
	h := testkit.New(t, func() { taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags")}) }, testkit.WithSize(640, 1100), testkit.WithReduceMotion(true))
	h.MustClick("Tags")
	h.SettleFrames(2)
	before := h.Stats()
	h.Key(0, ui.KeyEnter)
	if n := h.Stats().Bindings - before.Bindings; n >= len(dir) {
		t.Errorf("duplicate updated %d bindings", n)
	}
}

func TestTagInputDisabledIdle(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"A"}, slices.Equal)
	h := testkit.New(t, func() { taginput.Input(state, values, taginput.Options{}).Disabled(true) }, testkit.WithSize(420, 160))
	h.SettleFrames(2)
	testkit.AssertZeroIdleRepaints(t, h, 20)
}

func TestChipPasteMenuQueryAllocations(t *testing.T) {
	state := taginput.NewState("")
	values := ui.NewSignalFunc([]string{"alpha"}, slices.Equal)
	h := testkit.New(t, func() {
		taginput.Input(state, values, taginput.Options{Label: prop.Str("Tags")}).ContextMenu(func(m *ui.Menu) { m.EditItems() })
	}, testkit.WithSize(420, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SetSystemMenus(true)
	h.MustClick("Tags")
	h.Key(0, ui.KeyBackspace)
	pt := h.MustAccessByRole(ui.RoleButton, "Remove alpha").Bounds.Center()
	query := func() {
		h.RightClickAt(pt)
		if len(h.Menu()) == 0 {
			t.Fatal("missing edit menu")
		}
		h.CloseMenu()
	}
	h.SetClipboard("text")
	small := testing.AllocsPerRun(3, query)
	h.SetClipboard(strings.Repeat("text", 1<<15))
	if large := testing.AllocsPerRun(3, query); large > small+5 {
		t.Errorf("paste query allocations: short %v long %v", small, large)
	}
}
