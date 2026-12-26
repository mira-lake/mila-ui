package list_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	st.Reveal("12")
	ui.Flush()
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

func TestDisabledItemUsesDisabledTokensAndRemainsSelectableForInspection(t *testing.T) {
	testkit.ForEachMode(t, func(t *testing.T, mode theme.AppearanceMode) {
		var st list.State
		selected := ui.NewSignal("")
		var activated []string
		items := []list.Item{
			{ID: "enabled", Title: "Verify layout", Context: "tests/layout", Time: "18m", Icon: icons.Layers()},
			{ID: "disabled", Title: "Organize icons", Context: "assets/icons", Time: "21m", Icon: icons.Images(), Disabled: true},
		}
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: mode}).Tokens()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				list.List(&st, items, list.Options{
					Label:      prop.Str("Tasks"),
					Bordered:   true,
					SelectedID: selected.Get,
					OnSelect:   func(id string) { selected.Set(id) },
					OnActivate: func(id string) { activated = append(activated, id) },
				}).Style(s.Width(360))
			})
		}, testkit.WithSize(400, 140), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.MoveTo(ui.Point{X: 2, Y: 2})
		h.Frame()

		enabledBtn := h.MustAccessByRole(ui.RoleButton, "Verify layout")
		disabledBtn := h.MustAccessByRole(ui.RoleButton, "Organize icons")
		if !disabledBtn.Disabled {
			t.Fatalf("disabled item title button should report Disabled=true: %+v", disabledBtn)
		}

		img := h.Image()
		bg := img.RGBAAt(int(enabledBtn.Bounds.X+enabledBtn.Bounds.W+4), int(enabledBtn.Bounds.Y+2))
		enabledContrast := testkit.PeakContrast(img, h.PixelRect(enabledBtn.Bounds), bg)
		disabledContrast := testkit.PeakContrast(img, h.PixelRect(disabledBtn.Bounds), bg)
		if enabledContrast < 4.5 || disabledContrast < 1.3 {
			t.Fatalf("unexpected title contrast: enabled=%.2f disabled=%.2f on bg=%v",
				enabledContrast, disabledContrast, bg)
		}
		if disabledContrast >= enabledContrast-2.0 {
			t.Fatalf("disabled title contrast (%.2f) is too close to enabled title contrast (%.2f) on bg=%v",
				disabledContrast, enabledContrast, bg)
		}
		if !h.AreaHasColor(disabledBtn.Bounds, tok.Disabled.Text, 16) {
			t.Fatalf("disabled title did not render with Disabled.Text %v", tok.Disabled.Text)
		}

		// Enabled row separator dot retains Text.Tertiary (strictly stronger than disabled row's dot).
		ctxRect := h.MustFind("tests/layout")
		dotArea := ui.Rect{
			X: enabledBtn.Bounds.X + enabledBtn.Bounds.W,
			Y: enabledBtn.Bounds.Y,
			W: max(1, ctxRect.X-(enabledBtn.Bounds.X+enabledBtn.Bounds.W)),
			H: enabledBtn.Bounds.H,
		}
		disCtxRect := h.MustFind("assets/icons")
		disDotArea := ui.Rect{
			X: disabledBtn.Bounds.X + disabledBtn.Bounds.W,
			Y: disabledBtn.Bounds.Y,
			W: max(1, disCtxRect.X-(disabledBtn.Bounds.X+disabledBtn.Bounds.W)),
			H: disabledBtn.Bounds.H,
		}
		dotContrast := testkit.PeakContrast(img, h.PixelRect(dotArea), bg)
		disDotContrast := testkit.PeakContrast(img, h.PixelRect(disDotArea), bg)
		if dotContrast <= disDotContrast+0.6 {
			t.Fatalf("enabled row separator dot contrast %.2f did not exceed disabled dot contrast %.2f",
				dotContrast, disDotContrast)
		}

		// Clicking near leading and trailing edges of the disabled title must not activate it.
		for _, x := range []float32{disabledBtn.Bounds.X + 4, disabledBtn.Bounds.X + disabledBtn.Bounds.W - 4} {
			h.ClickAt(ui.Point{X: x, Y: disabledBtn.Bounds.Center().Y})
			h.Frame()
		}
		if len(activated) != 0 {
			t.Fatalf("disabled item fired OnActivate: %v", activated)
		}

		// The disabled row remains selectable for inspection via native list navigation,
		// keeps muted Disabled.Text contrast on the selected surface, and still blocks Enter activation.
		enabledRow := h.MustAccessByRole(ui.RoleListItem, "Verify layout")
		h.ClickAt(ui.Point{X: enabledRow.Bounds.X + enabledRow.Bounds.W - 8, Y: enabledRow.Bounds.Center().Y})
		h.Key(0, ui.KeyDown)
		h.MoveTo(ui.Point{X: 2, Y: 2})
		h.Frame()
		if selected.Peek() != "disabled" {
			t.Fatalf("navigating to disabled row did not select it for inspection: selected=%q", selected.Peek())
		}
		if row, ok := h.AccessByRole(ui.RoleListItem, "Organize icons"); !ok || !row.Selected {
			t.Fatalf("disabled inspection row did not expose Selected=true: %+v", row)
		}
		selImg := h.Image()
		selBg := selImg.RGBAAt(int(disabledBtn.Bounds.X+disabledBtn.Bounds.W+4), int(disabledBtn.Bounds.Y+2))
		selDisabledContrast := testkit.PeakContrast(selImg, h.PixelRect(disabledBtn.Bounds), selBg)
		if selDisabledContrast < 1.3 || selDisabledContrast >= enabledContrast-2.0 {
			t.Fatalf("selected disabled title contrast %.2f out of expected muted-legible range on selBg=%v (enabled=%.2f)",
				selDisabledContrast, selBg, enabledContrast)
		}
		if !testkit.AreaHasColor(selImg, h.PixelRect(disabledBtn.Bounds), tok.Disabled.Text, 18) {
			t.Fatalf("selected disabled title did not keep Disabled.Text %v on selBg=%v", tok.Disabled.Text, selBg)
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if len(activated) != 0 {
			t.Fatalf("Enter on selected disabled row fired OnActivate: %v", activated)
		}
	})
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

func TestRowTitleDescriptionNotDuplicatedWhenContextHidden(t *testing.T) {
	ctxText := "Check keyboard controls and focus order"
	longTitle := "Very long document title that truncates at narrow widths"

	t.Run("interactive-button", func(t *testing.T) {
		var st list.State
		width := ui.NewSignal(float32(560))
		items := ui.NewSignalFunc([]list.Item{{
			ID:      "r1",
			Title:   "Keyboard navigation report",
			Context: ctxText,
		}}, nil)
		h := testkit.New(t, func() {
			list.List(&st, items, list.Options{
				Label:      prop.Str("Artifacts"),
				OnActivate: func(string) {},
			}).Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) }))
		}, testkit.WithSize(600, 100), testkit.WithReduceMotion(true))

		// Wide: title fits and context is visible; description still exposes context once.
		wideBtn := h.MustAccessByRole(ui.RoleButton, "Keyboard navigation report")
		if wideBtn.Description != ctxText {
			t.Fatalf("wide interactive title Description = %q, want %q", wideBtn.Description, ctxText)
		}

		// Narrow enough to hide context while keeping title untruncated: description must not duplicate.
		width.Set(195)
		h.SettleFrames(3)
		tightBtn := h.MustAccessByRole(ui.RoleButton, "Keyboard navigation report")
		if tightBtn.Description != ctxText {
			t.Fatalf("hidden-context interactive title Description = %q, want single %q", tightBtn.Description, ctxText)
		}

		// Both title truncated and context hidden: title + single detail, no repeated detail line.
		items.Set([]list.Item{{ID: "r1", Title: longTitle, Context: ctxText}})
		width.Set(180)
		h.SettleFrames(3)
		truncBtn := h.MustAccessByRole(ui.RoleButton, longTitle)
		wantTrunc := longTitle + "\n" + ctxText
		if truncBtn.Description != wantTrunc {
			t.Fatalf("truncated+hidden-context Description = %q, want %q", truncBtn.Description, wantTrunc)
		}

		// Disabled row keeps single accessible description without duplication.
		items.Set([]list.Item{{ID: "r1", Title: "Keyboard navigation report", Context: ctxText, Disabled: true}})
		width.Set(195)
		h.SettleFrames(3)
		disBtn := h.MustAccessByRole(ui.RoleButton, "Keyboard navigation report")
		if disBtn.Description != ctxText {
			t.Fatalf("disabled hidden-context Description = %q, want single %q", disBtn.Description, ctxText)
		}
	})

	t.Run("static-text", func(t *testing.T) {
		var st list.State
		width := ui.NewSignal(float32(560))
		items := ui.NewSignalFunc([]list.Item{{
			ID:      "r1",
			Title:   "Keyboard navigation report",
			Context: ctxText,
		}}, nil)
		h := testkit.New(t, func() {
			list.List(&st, items, list.Options{
				Label: prop.Str("Artifacts"),
			}).Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) }))
		}, testkit.WithSize(600, 100), testkit.WithReduceMotion(true))

		wideTxt := h.MustAccessByRole(ui.RoleText, "Keyboard navigation report")
		if wideTxt.Description != ctxText {
			t.Fatalf("wide static title Description = %q, want %q", wideTxt.Description, ctxText)
		}

		width.Set(195)
		h.SettleFrames(3)
		tightTxt := h.MustAccessByRole(ui.RoleText, "Keyboard navigation report")
		if tightTxt.Description != ctxText {
			t.Fatalf("hidden-context static title Description = %q, want single %q", tightTxt.Description, ctxText)
		}

		items.Set([]list.Item{{ID: "r1", Title: longTitle, Context: ctxText}})
		width.Set(180)
		h.SettleFrames(3)
		truncTxt := h.MustAccessByRole(ui.RoleText, longTitle)
		wantTrunc := longTitle + "\n" + ctxText
		if truncTxt.Description != wantTrunc {
			t.Fatalf("truncated+hidden-context static Description = %q, want %q", truncTxt.Description, wantTrunc)
		}
	})
}
