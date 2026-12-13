package tabs_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsIndependentHostAndInternalDisabled(t *testing.T) {
	hostDis := ui.NewSignal(true)
	ownDis := ui.NewSignal(true)
	selected := ui.NewSignal("a")
	selects := 0

	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, tabs.Options{
			DisabledFunc: ownDis.Get,
			ReduceMotion: true,
			OnSelect:     func(string) { selects++ },
		}).Disabled(hostDis.Get)
	}, testkit.WithSize(440, 180))

	check := func(wantDis bool, phase string) {
		t.Helper()
		h.Frame()
		bTab, ok := h.AccessByRole(ui.RoleTab, "Beta")
		if !ok {
			t.Fatalf("%s: missing Beta tab", phase)
		}
		if bTab.Disabled != wantDis {
			t.Fatalf("%s: Beta Disabled=%t, want %t", phase, bTab.Disabled, wantDis)
		}
		if wantDis {
			clickAccess(h, bTab)
			h.Frame()
			if selected.Peek() != "a" || selects != 0 {
				t.Fatalf("%s: disabled tab activated: selected=%q selects=%d", phase, selected.Peek(), selects)
			}
		}
	}

	check(true, "host=true own=true")
	ownDis.Set(false)
	check(true, "host=true own=false")
	ownDis.Set(true)
	hostDis.Set(false)
	check(true, "host=false own=true")
	ownDis.Set(false)
	check(false, "host=false own=false")

	bTab, _ := h.AccessByRole(ui.RoleTab, "Beta")
	clickAccess(h, bTab)
	h.Frame()
	if selected.Peek() != "b" || selects != 1 {
		t.Fatalf("enabled tab did not activate: selected=%q selects=%d", selected.Peek(), selects)
	}
}

func TestTabSearchZeroFrameAncestorDisableAndFocusHygiene(t *testing.T) {
	t.Run("zero-frame ancestor disable blocks open release recent restore close and Enter", func(t *testing.T) {
		for _, mode := range []string{"open_release", "recent_release", "close_release", "enter"} {
			t.Run(mode, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				selected := ui.NewSignal("a")
				selects, closes, restores := 0, 0, 0
				hostFocusEvents := 0
				var hostBtn ui.Element

				h := testkit.New(t, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						ui.Column().Disabled(ancDis.Get).Children(func() {
							tabs.Tabs(selected, []tabs.Item{
								{ID: "a", Label: "Alpha", Closable: true},
								{ID: "b", Label: "Beta", Closable: true},
							}, tabs.Options{
								ReduceMotion: true,
								OnSelect:     func(string) { selects++ },
								OnClose:      func(string) { closes++ },
								Search: &tabs.TabSearchOptions{
									Label: "Search tabs",
									RecentlyClosed: []tabs.TabSearchEntry{
										{ID: "old", Label: "Archived Tab"},
									},
									OnRestoreClosed: func(string) { restores++ },
								},
							})
						})
						hostBtn = button.Button("Host Observer", button.Options{})
						hostBtn.OnFocus(func(bool) { hostFocusEvents++ })
					})
				}, testkit.WithSize(560, 380), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
				if !ok {
					t.Fatal("missing Search tabs trigger")
				}
				clickAccess(h, trigger)
				h.Frame()
				dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("search dialog did not open")
				}
				beforeHostFocus := hostFocusEvents

				switch mode {
				case "open_release":
					row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Beta")
					if !ok {
						t.Fatal("missing Beta search row")
					}
					p := pt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				case "recent_release":
					row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Archived Tab")
					if !ok {
						t.Fatal("missing Archived Tab recent row")
					}
					p := pt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				case "close_release":
					btn, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Close Beta")
					if !ok {
						t.Fatal("missing Close Beta button in search")
					}
					p := pt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				case "enter":
					h.Type("Beta")
					h.Frame()
					ancDis.Set(true) // NO Frame!
					h.Key(0, ui.KeyEnter)
				}
				h.Frame()
				if selected.Peek() != "a" || selects != 0 || closes != 0 || restores != 0 {
					t.Fatalf("%s mutated host despite zero-frame ancestor disable: sel=%q selects=%d closes=%d restores=%d",
						mode, selected.Peek(), selects, closes, restores)
				}
				if hostFocusEvents != beforeHostFocus {
					t.Fatalf("%s caused unexpected host focus notifications: delta=%d", mode, hostFocusEvents-beforeHostFocus)
				}
			})
		}
	})

	t.Run("held recent row revalidates removed entry and cleared OnRestoreClosedFunc", func(t *testing.T) {
		for _, mode := range []string{"removed_recent", "nil_callback"} {
			t.Run(mode, func(t *testing.T) {
				selected := ui.NewSignal("a")
				restores := 0
				recent := ui.NewSignalFunc([]tabs.TabSearchEntry{
					{ID: "old", Label: "Archived Tab"},
				}, nil)
				restoreFn := ui.NewSignalFunc(func(string) { restores++ }, nil)

				h := testkit.New(t, func() {
					tabs.Tabs(selected, []tabs.Item{
						{ID: "a", Label: "Alpha"},
					}, tabs.Options{
						ReduceMotion: true,
						Search: &tabs.TabSearchOptions{
							Label:               "Search tabs",
							RecentlyClosedFunc:  recent.Get,
							OnRestoreClosedFunc: restoreFn.Get,
						},
					})
				}, testkit.WithSize(520, 340))
				h.SetLocale("en")
				h.Frame()

				trig, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
				clickAccess(h, trig)
				h.Frame()
				dlg, ok := h.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("missing search dialog")
				}
				row, ok := accessInRect(h, dlg.Bounds, ui.RoleButton, "Archived Tab")
				if !ok {
					t.Fatal("missing Archived Tab row")
				}
				p := pt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
				h.Press(p, 0)
				if mode == "removed_recent" {
					recent.Set([]tabs.TabSearchEntry{{ID: "other", Label: "Other Closed"}})
				} else {
					restoreFn.Set(nil)
				}
				h.Release(p)
				h.Frame()
				if restores != 0 {
					t.Fatalf("%s restored stale entry: restores=%d", mode, restores)
				}
			})
		}
	})

	t.Run("no-match Enter in TabSearch keeps focus in search input for continued typing", func(t *testing.T) {
		selected := ui.NewSignal("a")
		selects := 0
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, tabs.Options{
				ReduceMotion: true,
				OnSelect:     func(string) { selects++ },
				Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
			})
		}, testkit.WithSize(560, 360))
		h.SetLocale("en")
		h.Frame()

		trigger, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
		clickAccess(h, trigger)
		h.Frame()
		h.Type("zzz")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if selects != 0 || selected.Peek() != "a" {
			t.Fatalf("no-match Enter unexpectedly selected: sel=%q selects=%d", selected.Peek(), selects)
		}
		// Focus must stay in search input: selectAll + type "Beta" + Enter works without refocusing.
		h.Command("selectAll")
		h.Type("Beta")
		h.Frame()
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if selected.Peek() != "b" || selects != 1 {
			t.Fatalf("typing after no-match Enter failed (focus lost): sel=%q selects=%d", selected.Peek(), selects)
		}
	})

	t.Run("empty-to-nonempty tooltip during held Space keeps Space alive with zero focus bounce", func(t *testing.T) {
		aNotice := ui.NewSignal("")
		selected := ui.NewSignal("a")
		selects := 0
		outsideFocusEvents := 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				tabs.Tabs(selected, func() []tabs.Item {
					return []tabs.Item{
						{ID: "a", Label: "Alpha", Attention: aNotice.Get()},
						{ID: "b", Label: "Beta"},
					}
				}, tabs.Options{
					ReduceMotion: true,
					OnSelect:     func(string) { selects++ },
				})
				b := button.Button("Outside", button.Options{})
				b.OnFocus(func(bool) { outsideFocusEvents++ })
			})
		}, testkit.WithSize(460, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Keyboard focus Alpha (initially empty tooltip).
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.Focused("Alpha") {
			t.Fatal("Alpha tab did not gain keyboard focus")
		}
		beforeOut := outsideFocusEvents

		// Hold Space down, transition empty tooltip -> non-empty while Space is held!
		h.KeyPress(0, ui.KeySpace)
		aNotice.Set("Needs attention")
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTooltip, "Alpha\nNeeds attention"); !ok {
			t.Fatal("reactive fallback tooltip did not appear when empty tooltip became non-empty")
		}
		// Release Space: must STILL activate Alpha cleanly (not cancelled by focus bounce!).
		h.KeyRelease(0, ui.KeySpace)
		h.Frame()
		if selects != 1 {
			t.Fatalf("held Space activation was broken by empty->nonempty tooltip update: selects=%d", selects)
		}
		if outsideFocusEvents != beforeOut {
			t.Fatalf("unexpected focus notification on outside button: delta=%d", outsideFocusEvents-beforeOut)
		}
	})

	t.Run("OnSelect callback focus move is preserved on both tab click and TabSearch", func(t *testing.T) {
		for _, viaSearch := range []bool{false, true} {
			name := "tab_click"
			if viaSearch {
				name = "tab_search"
			}
			t.Run(name, func(t *testing.T) {
				selected := ui.NewSignal("a")
				var target ui.Element
				h := testkit.New(t, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						tabs.Tabs(selected, []tabs.Item{
							{ID: "a", Label: "Alpha"},
							{ID: "b", Label: "Beta"},
						}, tabs.Options{
							ReduceMotion: true,
							Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
							OnSelect: func(string) {
								if target.Valid() {
									target.Focus()
								}
							},
						})
						target = button.Button("Focus Target", button.Options{})
					})
				}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				if viaSearch {
					trig, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
					clickAccess(h, trig)
					h.Frame()
					h.Type("Beta")
					h.Frame()
					h.Key(0, ui.KeyEnter)
				} else {
					bTab, _ := h.AccessByRole(ui.RoleTab, "Beta")
					clickAccess(h, bTab)
				}
				h.Frame()
				if selected.Peek() != "b" || !h.Focused("Focus Target") {
					t.Fatalf("%s clobbered OnSelect focus move: selected=%q focused=%t", name, selected.Peek(), h.Focused("Focus Target"))
				}
			})
		}
	})

	t.Run("same-release outer ObserveInput disable blocks tab close and add", func(t *testing.T) {
		ancDis := ui.NewSignal(false)
		disableOnUp := false
		selected := ui.NewSignal("a")
		selects, closes, adds := 0, 0, 0

		h := testkit.New(t, func() {
			ui.Column().Disabled(ancDis.Get).ObserveInput(func(ev ui.InputEvent) {
				if disableOnUp && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
					ancDis.Set(true)
				}
			}).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha", Closable: true},
					{ID: "b", Label: "Beta", Closable: true},
				}, tabs.Options{
					ReduceMotion: true,
					OnSelect:     func(string) { selects++ },
					OnClose:      func(string) { closes++ },
					OnAdd:        func() { adds++ },
				})
			})
		}, testkit.WithSize(460, 180))
		h.SetLocale("en")
		h.Frame()

		// 1. Tab click blocked by same-release outer ObserveInput disable.
		bx, by, _ := tabCenter(t, h, "Beta")
		h.Press(pt(bx, by), 0)
		disableOnUp = true
		h.Release(pt(bx, by))
		h.Frame()
		if selected.Peek() != "a" || selects != 0 {
			t.Fatalf("tab activated despite same-release outer ObserveInput disable: sel=%q selects=%d", selected.Peek(), selects)
		}
		disableOnUp = false
		ancDis.Set(false)
		h.Frame()

		// 2. Close button blocked by same-release outer ObserveInput disable.
		closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close Alpha")
		if !ok {
			t.Fatal("missing Close Alpha")
		}
		p := pt(closeBtn.Bounds.X+closeBtn.Bounds.W/2, closeBtn.Bounds.Y+closeBtn.Bounds.H/2)
		h.Press(p, 0)
		disableOnUp = true
		h.Release(p)
		h.Frame()
		if closes != 0 {
			t.Fatalf("close fired despite same-release outer ObserveInput disable: closes=%d", closes)
		}
		disableOnUp = false
		ancDis.Set(false)
		h.Frame()

		// 3. Add button blocked by same-release outer ObserveInput disable.
		addBtn, ok := h.AccessByRole(ui.RoleButton, "Add tab")
		if !ok {
			t.Fatal("missing Add tab button")
		}
		p = pt(addBtn.Bounds.X+addBtn.Bounds.W/2, addBtn.Bounds.Y+addBtn.Bounds.H/2)
		h.Press(p, 0)
		disableOnUp = true
		h.Release(p)
		h.Frame()
		if adds != 0 {
			t.Fatalf("add fired despite same-release outer ObserveInput disable: adds=%d", adds)
		}
	})
}

func TestTabsSameFactoryContentAndTrailingUpdatesKeepSiblingInput(t *testing.T) {
	makePanel := func(label string) func() {
		return func() {
			ui.Text(label)
		}
	}
	makeTrailing := func(label string) func() {
		return func() {
			ui.Text(label)
		}
	}

	for _, activeOnly := range []bool{false, true} {
		name := "persistent"
		if activeOnly {
			name = "mount_active_only"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			draftA := ui.NewSignal("hello world")
			var inA *ui.TextInputElement
			panelA := func() {
				inA = input.Input(draftA, input.Options{Label: prop.Str("Draft A")})
			}
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "a", Label: "Alpha", Content: panelA},
				{ID: "b", Label: "Beta", Content: makePanel("Body V1")},
			}, nil)
			trailing := ui.NewSignalFunc(makeTrailing("Trail V1"), nil)

			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					MountActiveOnly: activeOnly,
					TrailingFunc:    trailing.Get,
					ReduceMotion:    true,
				})
			}, testkit.WithSize(460, 220))

			if !h.HasText("Trail V1") {
				t.Fatal("initial trailing missing")
			}

			// Focus Draft A and create a non-empty text selection.
			if err := h.Click("Draft A"); err != nil {
				t.Fatal(err)
			}
			inA.SetTextSelection(1, 5)
			h.Frame()
			origInA := inA

			// Replace ONLY tab "b"'s Content with a new closure from the SAME factory
			// (same ID, identical Label/fields) AND replace TrailingFunc from the SAME factory!
			items.Set([]tabs.Item{
				{ID: "a", Label: "Alpha", Content: panelA},
				{ID: "b", Label: "Beta", Content: makePanel("Body V2")},
			})
			trailing.Set(makeTrailing("Trail V2"))
			h.Frame()

			if !h.HasText("Trail V2") || h.HasText("Trail V1") {
				t.Fatal("same-factory TrailingFunc replacement stayed stale")
			}
			// Sibling panel A input identity, focus, and text selection MUST survive!
			if inA != origInA || !h.Focused("Draft A") {
				t.Fatalf("sibling panel A was rebuilt: sameInput=%t focused=%t", inA == origInA, h.Focused("Draft A"))
			}
			if s0, e0 := inA.TextSelection(); s0 != 1 || e0 != 5 {
				t.Fatalf("sibling panel A selection lost: (%d,%d), want (1,5)", s0, e0)
			}

			// Switching to tab B must show the NEW same-factory content "Body V2".
			selected.Set("b")
			h.Frame()
			if !h.HasText("Body V2") || h.HasText("Body V1") {
				t.Fatal("same-factory Content replacement on tab B stayed stale")
			}

			// Replacing tab B's Content AGAIN while tab B is active also updates immediately!
			items.Set([]tabs.Item{
				{ID: "a", Label: "Alpha", Content: panelA},
				{ID: "b", Label: "Beta", Content: makePanel("Body V3")},
			})
			h.Frame()
			if !h.HasText("Body V3") || h.HasText("Body V2") {
				t.Fatal("active same-factory Content replacement stayed stale")
			}
		})
	}
}

func TestTabsPressAndSpaceBlockedAcrossSelectedIDOwnerSwap(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reorder   bool
		bySpace   bool
		swapBackA bool
	}{
		{"no_reorder_A_to_B", false, false, false},
		{"no_reorder_A_to_B_to_A", false, false, true},
		{"with_reorder_below_threshold_A_to_B", true, false, false},
		{"with_reorder_below_threshold_A_to_B_to_A", true, false, true},
		{"space_held_A_to_B", false, true, false},
		{"space_held_A_to_B_to_A", false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selA := ui.NewSignal("a")
			selB := ui.NewSignal("c")
			owner := ui.NewSignal(selA)
			selects := 0
			opts := tabs.Options{
				SelectedIDFunc: owner.Get,
				ReduceMotion:   true,
				OnSelect:       func(string) { selects++ },
			}
			if tc.reorder {
				opts.OnReorder = func(string, int) {}
			}

			h := testkit.New(t, func() {
				tabs.Tabs(nil, []tabs.Item{
					{ID: "a", Label: "Tab a"},
					{ID: "b", Label: "Tab b"},
					{ID: "c", Label: "Tab c"},
				}, opts)
			}, testkit.WithSize(460, 180))

			bx, by, _ := tabCenter(t, h, "Tab b")
			if tc.bySpace {
				// Focus Tab a via keyboard, hold Space on Tab a, swap owner, release Space!
				h.Key(0, ui.KeyTab)
				h.Frame()
				h.KeyPress(0, ui.KeySpace)
				owner.Set(selB)
				if tc.swapBackA {
					h.Frame()
					owner.Set(selA)
					h.Frame()
				}
				h.KeyRelease(0, ui.KeySpace)
				h.Frame()
			} else {
				h.Press(pt(bx, by), 0)
				if tc.reorder {
					// Small move strictly below drag threshold.
					h.MoveTo(pt(bx+2, by))
				}
				owner.Set(selB)
				if tc.swapBackA {
					h.Frame()
					owner.Set(selA)
					h.Frame()
				}
				h.Release(pt(bx, by))
				h.Frame()
			}

			if selA.Peek() != "a" || selB.Peek() != "c" || selects != 0 {
				t.Fatalf("%s wrote host across owner swap: selA=%q selB=%q selects=%d", tc.name, selA.Peek(), selB.Peek(), selects)
			}

			// Subsequent legitimate click on Tab b works cleanly on whichever owner is active!
			h.ClickAt(pt(bx, by))
			h.Frame()
			wantOwner := selB
			if tc.swapBackA {
				wantOwner = selA
			}
			if wantOwner.Peek() != "b" || selects != 1 {
				t.Fatalf("%s subsequent valid click failed: activeOwner=%q selects=%d", tc.name, wantOwner.Peek(), selects)
			}
		})
	}
}

func TestTabsInitialDeferredNormalizationRespectsPreFrameUpdates(t *testing.T) {
	t.Run("adding missing selected ID before Frame 1 prevents stale overwrite", func(t *testing.T) {
		selA := ui.NewSignal("x")
		var writesA []string
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha"},
		}, nil)

		h := testkit.New(t, func() {
			ui.Watch(selA.Get, func(next, prev string) {
				if prev != "" {
					writesA = append(writesA, next)
				}
			})
			// Schedule pre-Frame-1 update before Tabs queues its initial normalization Post.
			ui.Current().Post(func() {
				items.Set([]tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "x", Label: "Xray"},
				})
			})
			tabs.Tabs(selA, items, tabs.Options{ReduceMotion: true})
		}, testkit.WithSize(400, 160))

		h.Frame()
		if selA.Peek() != "x" || len(writesA) != 0 {
			t.Fatalf("stale initial normalization clobbered newly valid x: selA=%q writes=%v", selA.Peek(), writesA)
		}
	})

	t.Run("swapping owner before Frame 1 never overwrites old owner", func(t *testing.T) {
		selA := ui.NewSignal("x")
		selB := ui.NewSignal("b")
		owner := ui.NewSignal(selA)
		var writesA, writesB []string
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)

		h := testkit.New(t, func() {
			ui.Watch(selA.Get, func(next, prev string) {
				if prev != "" {
					writesA = append(writesA, next)
				}
			})
			ui.Watch(selB.Get, func(next, prev string) {
				if prev != "" {
					writesB = append(writesB, next)
				}
			})
			ui.Current().Post(func() {
				owner.Set(selB)
			})
			tabs.Tabs(nil, items, tabs.Options{
				SelectedIDFunc: owner.Get,
				ReduceMotion:   true,
			})
		}, testkit.WithSize(400, 160))

		h.Frame()
		if selA.Peek() != "x" || selB.Peek() != "b" || len(writesA) != 0 || len(writesB) != 0 {
			t.Fatalf("owner swap before Frame 1 wrote unexpectedly: selA=%q writesA=%v selB=%q writesB=%v",
				selA.Peek(), writesA, selB.Peek(), writesB)
		}
	})

	t.Run("swap A to B to A while adding x before Frame 1 keeps x untouched", func(t *testing.T) {
		selA := ui.NewSignal("x")
		selB := ui.NewSignal("a")
		owner := ui.NewSignal(selA)
		var writesA, writesB []string
		items := ui.NewSignalFunc([]tabs.Item{
			{ID: "a", Label: "Alpha"},
		}, nil)

		h := testkit.New(t, func() {
			ui.Watch(selA.Get, func(next, prev string) {
				if prev != "" {
					writesA = append(writesA, next)
				}
			})
			ui.Watch(selB.Get, func(next, prev string) {
				if prev != "" {
					writesB = append(writesB, next)
				}
			})
			ui.Current().Post(func() {
				owner.Set(selB)
				owner.Set(selA)
				items.Set([]tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "x", Label: "Xray"},
				})
			})
			tabs.Tabs(nil, items, tabs.Options{
				SelectedIDFunc: owner.Get,
				ReduceMotion:   true,
			})
		}, testkit.WithSize(400, 160))

		h.Frame()
		if selA.Peek() != "x" || selB.Peek() != "a" || len(writesA) != 0 || len(writesB) != 0 {
			t.Fatalf("A->B->A before Frame 1 wrote unexpectedly: selA=%q writesA=%v selB=%q writesB=%v",
				selA.Peek(), writesA, selB.Peek(), writesB)
		}
	})

	t.Run("unmounting before Frame 1 skips initial normalization", func(t *testing.T) {
		selA := ui.NewSignal("x")
		mounted := ui.NewSignal(true)
		var writesA []string

		h := testkit.New(t, func() {
			ui.Watch(selA.Get, func(next, prev string) {
				if prev != "" {
					writesA = append(writesA, next)
				}
			})
			ui.Current().Post(func() {
				mounted.Set(false)
			})
			ui.Show(mounted, func() {
				tabs.Tabs(selA, []tabs.Item{{ID: "a", Label: "Alpha"}}, tabs.Options{ReduceMotion: true})
			})
		}, testkit.WithSize(400, 160))

		h.Frame()
		if selA.Peek() != "x" || len(writesA) != 0 {
			t.Fatalf("unmounted Tabs still ran initial normalization: selA=%q writes=%v", selA.Peek(), writesA)
		}
	})
}

func TestTabsShortcutsDoNotStealFromPanelOrSearchTextInputs(t *testing.T) {
	selected := ui.NewSignal("a")
	panelDraft := ui.NewSignal("editor text")
	closes, reorders := 0, 0
	panelA := func() {
		input.Input(panelDraft, input.Options{Label: prop.Str("Panel Editor")})
	}

	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha", Closable: true, Content: panelA},
			{ID: "b", Label: "Beta", Closable: true},
		}, tabs.Options{
			ReduceMotion: true,
			OnClose:      func(string) { closes++ },
			OnReorder:    func(string, int) { reorders++ },
			Search: &tabs.TabSearchOptions{
				Label:          "Search tabs",
				EnableShortcut: true,
			},
		})
	}, testkit.WithSize(560, 340))
	h.SetLocale("en")
	h.Frame()

	// 1. From panel TextInput: Ctrl/Super+Shift+A, Delete, Alt+Shift+Right must NOT trigger Tabs shortcuts.
	if err := h.Click("Panel Editor"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Key(ui.Super|ui.Shift, ui.KeyA)
	h.Key(0, ui.KeyDelete)
	h.Key(ui.Alt|ui.Shift, ui.KeyRight)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("Ctrl/Super+Shift+A stole shortcut from panel TextInput")
	}
	if closes != 0 || reorders != 0 {
		t.Fatalf("Delete or Alt+Shift+Right fired from panel TextInput: closes=%d reorders=%d", closes, reorders)
	}

	// 2. Open TabSearch (focus enters search TextInput): Ctrl/Super+Shift+A, Delete, Alt+Shift+Right must NOT hijack search input.
	trig, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
	clickAccess(h, trig)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); !open {
		t.Fatal("TabSearch did not open")
	}
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Key(ui.Super|ui.Shift, ui.KeyA)
	h.Key(0, ui.KeyDelete)
	h.Key(ui.Alt|ui.Shift, ui.KeyRight)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); !open {
		t.Fatal("Ctrl/Super+Shift+A closed TabSearch while focus was inside search TextInput")
	}
	if closes != 0 || reorders != 0 {
		t.Fatalf("Delete or Alt+Shift+Right fired from search TextInput: closes=%d reorders=%d", closes, reorders)
	}

	// Close search popover with Escape.
	h.Key(0, ui.KeyEscape)
	h.Frame()

	// 3. From a focused RoleTab: all three shortcuts MUST work normally!
	aTab, _ := h.AccessByRole(ui.RoleTab, "Alpha")
	clickAccess(h, aTab)
	h.Frame()

	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); !open {
		t.Fatal("Ctrl+Shift+A did not open TabSearch from focused tab")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()

	clickAccess(h, aTab)
	h.Frame()
	h.Key(ui.Alt|ui.Shift, ui.KeyRight)
	h.Frame()
	if reorders != 1 {
		t.Fatalf("Alt+Shift+Right did not reorder focused tab: reorders=%d", reorders)
	}
	h.Key(0, ui.KeyDelete)
	h.Frame()
	if closes != 1 {
		t.Fatalf("Delete did not close focused tab: closes=%d", closes)
	}
}

func TestTabsMountActiveOnlyDynamicTogglePreservesActivePanel(t *testing.T) {
	selected := ui.NewSignal("a")
	activeOnly := ui.NewSignal(false)
	draftA := ui.NewSignal("")
	var inA *ui.TextInputElement
	bMounts, bCleanups := 0, 0

	panelA := func() {
		inA = input.Input(draftA, input.Options{Label: prop.Str("Active Draft")})
	}
	panelB := func() {
		bMounts++
		ui.OnCleanup(func() { bCleanups++ })
		ui.Text("Inactive Panel B")
	}

	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha", Content: panelA},
			{ID: "b", Label: "Beta", Content: panelB},
		}, tabs.Options{
			MountActiveOnlyFunc: activeOnly.Get,
			ReduceMotion:        true,
		})
	}, testkit.WithSize(460, 220))

	if bMounts != 1 || bCleanups != 0 {
		t.Fatalf("initial persistent mount: bMounts=%d bCleanups=%d", bMounts, bCleanups)
	}

	if err := h.Click("Active Draft"); err != nil {
		t.Fatal(err)
	}
	h.Type("draft text")
	inA.SetTextSelection(2, 6)
	h.Frame()
	origInA := inA

	// Toggle persistent -> active-only: inactive B unmounts, active A input/focus/selection/undo survive!
	activeOnly.Set(true)
	h.Frame()
	if bCleanups != 1 {
		t.Fatalf("switching to MountActiveOnly did not unmount inactive panel B: cleanups=%d", bCleanups)
	}
	if inA != origInA || !h.Focused("Active Draft") || draftA.Peek() != "draft text" {
		t.Fatalf("active panel A lost identity/focus/draft on false->true: same=%t focused=%t draft=%q",
			inA == origInA, h.Focused("Active Draft"), draftA.Peek())
	}
	if s0, e0 := inA.TextSelection(); s0 != 2 || e0 != 6 {
		t.Fatalf("active panel A lost selection on false->true: (%d,%d), want (2,6)", s0, e0)
	}

	// Toggle active-only -> persistent: inactive B remounts, active A still untouched!
	activeOnly.Set(false)
	h.Frame()
	if bMounts != 2 {
		t.Fatalf("switching back to persistent did not mount inactive panel B: mounts=%d", bMounts)
	}
	if inA != origInA || !h.Focused("Active Draft") || draftA.Peek() != "draft text" {
		t.Fatalf("active panel A lost identity/focus/draft on true->false: same=%t focused=%t draft=%q",
			inA == origInA, h.Focused("Active Draft"), draftA.Peek())
	}
	if s0, e0 := inA.TextSelection(); s0 != 2 || e0 != 6 {
		t.Fatalf("active panel A lost selection on true->false: (%d,%d), want (2,6)", s0, e0)
	}
}

func TestTabSearchEnableShortcutDynamicToggleSyncsAccessAndKeys(t *testing.T) {
	selected := ui.NewSignal("a")
	enableShortcut := ui.NewSignal(false)

	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, tabs.Options{
			ReduceMotion: true,
			Search: &tabs.TabSearchOptions{
				Label:              "Search tabs",
				EnableShortcutFunc: enableShortcut.Get,
			},
		})
	}, testkit.WithSize(480, 260))
	h.SetLocale("en")
	h.Frame()

	// 1. Initially disabled: no KeyShortcuts metadata and Ctrl+Shift+A does NOT open search.
	trig, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok {
		t.Fatal("missing Search tabs trigger")
	}
	if trig.KeyShortcuts != "" {
		t.Fatalf("unexpected KeyShortcuts when EnableShortcutFunc=false: %q", trig.KeyShortcuts)
	}
	aTab, _ := h.AccessByRole(ui.RoleTab, "Alpha")
	clickAccess(h, aTab)
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("shortcut opened search when EnableShortcutFunc=false")
	}

	// 2. Flip false -> true: KeyShortcuts appears AND Ctrl+Shift+A opens search.
	enableShortcut.Set(true)
	h.Frame()
	trig, _ = h.AccessByRole(ui.RoleButton, "Search tabs")
	if trig.KeyShortcuts == "" {
		t.Fatal("missing KeyShortcuts after EnableShortcutFunc flipped true")
	}
	clickAccess(h, aTab)
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); !open {
		t.Fatal("Ctrl+Shift+A did not open search after EnableShortcutFunc flipped true")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()

	// 3. Flip true -> false: KeyShortcuts clears AND Ctrl+Shift+A no longer opens search.
	enableShortcut.Set(false)
	h.Frame()
	trig, _ = h.AccessByRole(ui.RoleButton, "Search tabs")
	if trig.KeyShortcuts != "" {
		t.Fatalf("stale KeyShortcuts remained after EnableShortcutFunc flipped false: %q", trig.KeyShortcuts)
	}
	clickAccess(h, aTab)
	h.Key(ui.Ctrl|ui.Shift, ui.KeyA)
	h.Frame()
	if _, open := h.AccessByRole(ui.RoleDialog, "Search tabs"); open {
		t.Fatal("shortcut still opened search after EnableShortcutFunc flipped false")
	}
}

func TestTabsZeroTimerAndIdleFramesAcrossPacesAndStates(t *testing.T) {
	// Measure isolated empty-host baseline timers.
	baseH := testkit.New(t, func() {
		ui.Box().Style(s.Size(100, 40))
	}, testkit.WithSize(460, 200))
	baseH.Frame()
	baselineTimers := baseH.Timers()

	t.Run("slow frame pace settles to zero component timers", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			motion.Adopt(motion.Policy{MaxFPS: 15})
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Long Tab Title"},
			}, tabs.Options{Variant: tabs.Plucked})
		}, testkit.WithSize(460, 160))
		h.Advance(20 * time.Millisecond)
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)

		bTab, _ := h.AccessByRole(ui.RoleTab, "Long Tab Title")
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(80 * time.Millisecond)
		if h.Timers() <= baselineTimers && !h.Animating() && !h.FrameRequested() {
			t.Fatalf("expected slow-pace plucked timer to be active: %s", framePendingDesc(h))
		}
		// Disable window while slow-pace 66ms timer is active: must immediately cancel all timers!
		h.SetWindowActive(false)
		h.Frame()
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)
	})

	t.Run("parked pointer on idle tab and post TabSearch leave zero timers", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, tabs.Options{
				Variant: tabs.Plucked,
				Search:  &tabs.TabSearchOptions{Label: "Search tabs"},
			})
		}, testkit.WithSize(480, 320))
		h.SetLocale("en")
		h.Frame()
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)

		trig, _ := h.AccessByRole(ui.RoleButton, "Search tabs")
		clickAccess(h, trig)
		h.Frame()
		h.Key(0, ui.KeyEscape)
		h.Frame()

		// Park pointer over an unselected tab, let pluck settle, then verify zero timers.
		bTab, _ := h.AccessByRole(ui.RoleTab, "Beta")
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(1500 * time.Millisecond)
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)
	})
}
