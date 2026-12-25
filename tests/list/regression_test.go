package list_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestOnSelectOnlyFiresForUserSelection(t *testing.T) {
	var st list.State
	items := []list.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
		{ID: "d", Title: "Delta"},
	}
	selectedSig := ui.NewSignal("a")
	accept := true
	var calls []string

	h := testkit.New(t, func() {
		list.List(&st, items, list.Options{
			Label:      prop.Str("Records"),
			SelectedID: selectedSig.Get,
			OnSelect: func(id string) {
				calls = append(calls, id)
				if accept {
					selectedSig.Set(id)
				}
			},
		}).Style(s.Width(300))
	}, testkit.WithSize(320, 180))
	h.Frame()

	// Initial mount with SelectedID="a" must not report a user selection.
	if len(calls) != 0 {
		t.Fatalf("initial mount fired OnSelect: %v", calls)
	}

	// Programmatic host update "a" -> "b" must not fire OnSelect.
	selectedSig.Set("b")
	h.Frame()
	if len(calls) != 0 {
		t.Fatalf("host update fired OnSelect: %v", calls)
	}
	if row, ok := h.AccessByRole(ui.RoleListItem, "Beta"); !ok || !row.Selected {
		t.Fatalf("host update did not render Beta selected: %+v", row)
	}

	// User click on "c" accepted by host fires OnSelect("c") exactly once.
	gamma := h.MustAccessByRole(ui.RoleListItem, "Gamma")
	h.ClickAt(ui.Point{X: gamma.Bounds.X + 8, Y: gamma.Bounds.Y + gamma.Bounds.H/2})
	h.Frame()
	if !slices.Equal(calls, []string{"c"}) || selectedSig.Peek() != "c" {
		t.Fatalf("accepted user click: calls=%v selected=%q, want [c] / c", calls, selectedSig.Peek())
	}

	// User click on "d" rejected by host fires OnSelect("d") once and rolls back cleanly without extra callbacks.
	accept = false
	delta := h.MustAccessByRole(ui.RoleListItem, "Delta")
	h.ClickAt(ui.Point{X: delta.Bounds.X + 8, Y: delta.Bounds.Y + delta.Bounds.H/2})
	h.Frame()
	if !slices.Equal(calls, []string{"c", "d"}) || selectedSig.Peek() != "c" {
		t.Fatalf("rejected user click: calls=%v selected=%q, want [c d] / c", calls, selectedSig.Peek())
	}
	if row, ok := h.AccessByRole(ui.RoleListItem, "Gamma"); !ok || !row.Selected {
		t.Fatalf("rejected rollback did not keep Gamma selected: %+v", row)
	}
	if row, ok := h.AccessByRole(ui.RoleListItem, "Delta"); !ok || row.Selected {
		t.Fatalf("rejected selection left Delta selected: %+v", row)
	}
}

func TestSameIDSlotBuilderReplacementRebindsClosures(t *testing.T) {
	type target struct {
		name  string
		hits  int
		leads int
		trail int
	}
	objA := &target{name: "ObjA"}
	objB := &target{name: "ObjB"}

	makeLeading := func(tgt *target) func() {
		return func() {
			ui.ButtonBase().Label("Lead "+tgt.name).Style(s.Width(14), s.Height(14)).OnClick(func() {
				tgt.leads++
			}).Children(func() {
				ui.Text("L-" + tgt.name)
			})
		}
	}
	makeTrailing := func(tgt *target) func() {
		return func() {
			button.Button("Trail "+tgt.name, button.Options{Style: button.Style{Size: button.Compact}}).OnClick(func() {
				tgt.trail++
			})
		}
	}
	makeActions := func(tgt *target) func() {
		return func() {
			button.Button("Act "+tgt.name, button.Options{Style: button.Style{Size: button.Compact}}).OnClick(func() {
				tgt.hits++
			})
		}
	}

	// Mutate the exact same slice backing array and publish via revision signal.
	backing := []list.Item{
		{
			ID:       "same-id",
			Title:    "Row One",
			Leading:  makeLeading(objA),
			Trailing: makeTrailing(objA),
			Actions:  makeActions(objA),
		},
		{
			ID:    "plain-id",
			Title: "Plain One",
		},
	}
	revSig := ui.NewSignal(0)
	var st list.State
	h := testkit.New(t, func() {
		list.List(&st, func() []list.Item {
			_ = revSig.Get()
			return backing
		}, list.Options{
			TrailingWidth: 96,
			ActionsWidth:  96,
			OnActivate:    func(string) {},
		}).Style(s.Width(480))
	}, testkit.WithSize(520, 120))

	// Focus plain row title to verify plain title-only updates keep identity & focus.
	h.MustClick("Plain One")
	if !h.Focused("Plain One") {
		t.Fatal("plain title button did not take focus")
	}

	// Swap all three builders on same-id from objA -> objB (same factory, same backing array).
	backing[0].Leading = makeLeading(objB)
	backing[0].Trailing = makeTrailing(objB)
	backing[0].Actions = makeActions(objB)
	backing[1].Title = "Plain Updated"
	revSig.Set(1)
	h.Frame()

	if !h.Focused("Plain Updated") {
		t.Fatal("plain title-only update lost title focus")
	}
	if !h.HasText("L-ObjB") || h.HasText("L-ObjA") {
		t.Fatalf("leading slot did not refresh to ObjB: texts=%v", h.Texts())
	}
	if !h.HasText("Trail ObjB") || h.HasText("Trail ObjA") {
		t.Fatalf("trailing slot did not refresh to ObjB: texts=%v", h.Texts())
	}
	if !h.HasText("Act ObjB") || h.HasText("Act ObjA") {
		t.Fatalf("actions slot did not refresh to ObjB: texts=%v", h.Texts())
	}

	h.MustClick("Lead ObjB")
	h.MustClick("Trail ObjB")
	h.MustClick("Act ObjB")
	if objA.leads != 0 || objA.trail != 0 || objA.hits != 0 {
		t.Fatalf("stale ObjA closure invoked: %+v", objA)
	}
	if objB.leads != 1 || objB.trail != 1 || objB.hits != 1 {
		t.Fatalf("fresh ObjB closure missed click: %+v", objB)
	}
}

func TestStandaloneRowNoFrameAncestorDisableBeforeRelease(t *testing.T) {
	disSig := ui.NewSignal(false)
	activations := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(12)).Disabled(disSig).Children(func() {
			list.Row(list.Item{ID: "r1", Title: "Deploy"}, list.RowOptions{
				OnActivate: func() { activations++ },
			})
		})
	}, testkit.WithSize(340, 120))

	btn := h.MustAccessByRole(ui.RoleButton, "Deploy")
	pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

	// Press -> ancestor Disabled(true) -> release IN-BOUNDS with NO intervening Frame().
	h.Press(pt, 0)
	disSig.Set(true)
	h.Release(pt)
	if activations != 0 {
		t.Fatalf("same-frame ancestor disable before in-bounds release invoked OnActivate %d times", activations)
	}

	// Re-enable, press -> ancestor disable -> release OFF-BUTTON -> re-enable -> Tab -> Enter activates on first press.
	disSig.Set(false)
	h.Frame()
	h.Press(pt, 0)
	disSig.Set(true)
	h.Release(ui.Point{X: 330, Y: 110})
	disSig.Set(false)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	if activations != 1 {
		t.Fatalf("after off-button aborted release and re-enable, keyboard Enter activations=%d, want 1", activations)
	}
}

func TestEmbeddedUnboundedListInOuterScrollViewVirtualizes100k(t *testing.T) {
	const total = 100000
	builds := 0
	items := make([]list.Item, total)
	for i := range items {
		id := fmt.Sprint(i)
		title := fmt.Sprintf("Record %d", i)
		items[i] = list.Item{
			ID:    id,
			Title: title,
			Trailing: func() {
				builds++
				ui.Text("#" + id)
			},
		}
	}

	scroll := ui.NewScrollState()
	var st list.State
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(320), s.Height(200)).TrackScroll(scroll).Children(func() {
			list.List(&st, items, list.Options{Label: prop.Str("Huge embedded")})
		})
	}, testkit.WithSize(340, 220))
	h.Frame()

	initialBuilds := builds
	if initialBuilds == 0 || initialBuilds > 120 {
		t.Fatalf("initial embedded 100k viewport built %d rows, want bounded small count", initialBuilds)
	}
	if _, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); !ok {
		t.Fatal("initial embedded viewport missing Record 0")
	}

	// Jump outer ScrollView directly to the end (row 99,999).
	scroll.ScrollTo(0, float32(total)*28)
	h.Frame()
	h.Frame()
	afterJumpBuilds := builds - initialBuilds
	if afterJumpBuilds > 160 {
		t.Fatalf("jumping to end of 100k embedded list built %d additional rows, want bounded", afterJumpBuilds)
	}
	lastRow, ok := h.AccessByRole(ui.RoleListItem, "Record 99999")
	if !ok || lastRow.Offscreen || lastRow.Bounds.Y+lastRow.Bounds.H <= 0 || lastRow.Bounds.Y >= 200 {
		t.Fatalf("Record 99999 not visible after jumping outer ScrollView to end: ok=%v row=%+v", ok, lastRow)
	}

	// Scroll back to top and verify State.Reveal("99999") also reveals the target row with bounded builds.
	scroll.ScrollTo(0, 0)
	h.Frame()
	h.Frame()
	beforeReveal := builds
	st.Reveal("99999")
	h.Frame()
	h.Frame()
	h.Frame()
	if builds-beforeReveal > 160 {
		t.Fatalf("Reveal(99999) in embedded list built %d rows, want bounded", builds-beforeReveal)
	}
	lastRow, ok = h.AccessByRole(ui.RoleListItem, "Record 99999")
	if !ok || lastRow.Offscreen || lastRow.Bounds.Y+lastRow.Bounds.H <= 0 || lastRow.Bounds.Y >= 200 {
		t.Fatalf("Record 99999 not visible after Reveal in outer ScrollView: ok=%v row=%+v", ok, lastRow)
	}
}

func TestRevealClearedAfterCommitDoesNotRestealScrollOnDataRevision(t *testing.T) {
	var st list.State
	items := numberedItems(40)
	itemsSig := ui.NewSignalFunc(items, nil)
	h := testkit.New(t, func() {
		list.List(&st, itemsSig, list.Options{Label: prop.Str("Long")}).Style(s.Width(300), s.Height(84))
	}, testkit.WithSize(320, 100))

	// Reveal far item and wait until it commits visibly.
	st.Reveal("25")
	h.Frame()
	h.Frame()
	row25, ok := h.AccessByRole(ui.RoleListItem, "Record 25")
	if !ok || row25.Offscreen || row25.Bounds.Y < 0 || row25.Bounds.Y+row25.Bounds.H > 84 {
		t.Fatalf("Reveal(25) did not commit visibly: ok=%v row=%+v", ok, row25)
	}

	// Manually scroll back to the top.
	h.Scroll(ui.Point{X: 150, Y: 40}, 0, -2000)
	h.Frame()
	row0, ok := h.AccessByRole(ui.RoleListItem, "Record 0")
	if !ok || row0.Offscreen || row0.Bounds.Y != 0 {
		t.Fatalf("manual scroll back to top failed: ok=%v row=%+v", ok, row0)
	}

	// Update an item title without calling Reveal again; viewport must stay at user's scroll position.
	updated := append([]list.Item(nil), itemsSig.Peek()...)
	updated[0].Title = "Record 0 revised"
	itemsSig.Set(updated)
	h.Frame()
	h.Frame()
	row0After, ok := h.AccessByRole(ui.RoleListItem, "Record 0 revised")
	if !ok || row0After.Offscreen || row0After.Bounds.Y != 0 {
		t.Fatalf("later data revision stole scroll back to old Reveal target: ok=%v row=%+v", ok, row0After)
	}
}

func TestListWindowHiddenPreservesCustomSlots(t *testing.T) {
	for _, tc := range []struct {
		name    string
		dynamic bool
	}{
		{"static items with static Expanded", false},
		{"dynamic signal items", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			leadingMounts, trailingMounts, actionsMounts := 0, 0, 0
			items := []list.Item{
				{
					ID:       "row-1",
					Title:    "Alpha",
					Leading:  func() { leadingMounts++; ui.Text("L") },
					Trailing: func() { trailingMounts++; ui.Text("T") },
					Actions:  func() { actionsMounts++; ui.Text("A") },
				},
			}
			itemsSig := ui.NewSignalFunc(items, nil)
			var st list.State
			h := testkit.New(t, func() {
				if tc.dynamic {
					list.List(&st, itemsSig, list.Options{})
				} else {
					list.List(&st, items, list.Options{Expanded: prop.True})
				}
			}, testkit.WithSize(420, 200))

			initL, initT, initA := leadingMounts, trailingMounts, actionsMounts
			h.SetWindowHidden(true)
			h.Frame()
			h.SetWindowHidden(false)
			h.Frame()

			if leadingMounts != initL || trailingMounts != initT || actionsMounts != initA {
				t.Fatalf("WindowHidden toggle remounted custom slots: before=(%d,%d,%d) after=(%d,%d,%d)",
					initL, initT, initA, leadingMounts, trailingMounts, actionsMounts)
			}
			h.AssertClean()
		})
	}
}
