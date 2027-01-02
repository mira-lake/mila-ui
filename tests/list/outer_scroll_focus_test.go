package list_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestOuterScrollWindowedEnterActivation(t *testing.T) {
	const total = 2500
	items := numberedItems(total)
	items[1].Disabled = true
	actionHits := 0
	items[2495].Actions = func() {
		ui.Button("Row action").OnClick(func() { actionHits++ })
	}

	var st list.State
	selected := ui.NewSignal("0")
	scroll := ui.NewScrollState()
	var activated []string

	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
			list.List(&st, items, list.Options{
				Label:        prop.Str("Items"),
				SelectedID:   selected.Get,
				ActionsWidth: 96,
				OnSelect:     selected.Set,
				OnActivate:   func(id string) { activated = append(activated, id) },
			})
		})
	}, testkit.WithSize(340, 220))

	st.Focus()
	h.SettleFrames(3)
	if !h.Focused("Items") {
		t.Fatal("list did not take focus")
	}

	// Scroll to the bottom so item "0" and disabled item "1" leave the mounted window.
	scroll.ScrollTo(0, float32(total)*28)
	h.SettleFrames(4)
	if _, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); ok {
		t.Fatal("expected Record 0 to be outside the mounted outer window")
	}

	// Focused list pressing Enter activates off-window selected item exactly once.
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []string{"0"}) {
		t.Fatalf("off-window Enter activated %v, want [0]", activated)
	}

	// Key repeat must not fire activation.
	activated = nil
	h.KeyRepeat(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("off-window repeat Enter activated %v, want empty", activated)
	}

	// Disabled off-window selected item must not activate.
	selected.Set("1")
	h.SettleFrames(2)
	h.Key(0, ui.KeyEnter)
	if len(activated) != 0 {
		t.Fatalf("disabled off-window item activated %v, want empty", activated)
	}

	// Child action button inside the mounted window keeps its own Enter without hijacking.
	selected.Set("0")
	h.SettleFrames(2)
	h.MustFocus("Row action")
	h.Key(0, ui.KeyEnter)
	if actionHits != 1 || len(activated) != 0 {
		t.Fatalf("child action Enter hijacked: actionHits=%d activated=%v", actionHits, activated)
	}

	// Selected item inside the mounted window activates exactly once (no double trigger).
	selected.Set("2495")
	st.Focus()
	h.SettleFrames(3)
	if !h.Focused("Items") {
		t.Fatal("list did not reclaim focus")
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(activated, []string{"2495"}) {
		t.Fatalf("in-window Enter activated %v, want [2495]", activated)
	}
}

func TestOuterScrollFocusPreservesRevealAndManualScroll(t *testing.T) {
	items := numberedItems(100)

	newHarness := func(t *testing.T) (*testkit.Harness, *list.State, *ui.ScrollState, *ui.Signal[bool]) {
		t.Helper()
		var st list.State
		scroll := ui.NewScrollState()
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Gap(4)).Children(func() {
				ui.Button("Outside")
				ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
					ui.Show(mounted, func() {
						list.List(&st, items, list.Options{
							Label: prop.Str("Items"),
						})
					})
				})
			})
		}, testkit.WithSize(340, 260))
		h.SettleFrames(2)
		h.MustFocus("Outside")
		h.SettleFrames(1)
		return h, &st, scroll, mounted
	}

	assertRecord90VisibleAndFocused := func(t *testing.T, h *testkit.Harness, scroll *ui.ScrollState) {
		t.Helper()
		row, ok := h.AccessByRole(ui.RoleListItem, "Record 90")
		if scroll.Y() <= 0 || !ok || row.Offscreen || !h.Focused("Items") {
			t.Fatalf("expected Record 90 visible and list focused: scrollY=%.1f ok=%t offscreen=%t bounds=%+v focused=%t",
				scroll.Y(), ok, row.Offscreen, row.Bounds, h.Focused("Items"))
		}
	}

	t.Run("reveal_then_focus", func(t *testing.T) {
		h, st, scroll, _ := newHarness(t)
		st.Reveal("90")
		st.Focus()
		h.SettleFrames(5)
		assertRecord90VisibleAndFocused(t, h, scroll)
	})

	t.Run("focus_then_reveal", func(t *testing.T) {
		h, st, scroll, _ := newHarness(t)
		st.Focus()
		st.Reveal("90")
		h.SettleFrames(5)
		assertRecord90VisibleAndFocused(t, h, scroll)
	})

	t.Run("unmount_focus_and_reveal_then_remount", func(t *testing.T) {
		h, st, scroll, mounted := newHarness(t)
		mounted.Set(false)
		h.SettleFrames(2)
		st.Focus()
		st.Reveal("90")
		mounted.Set(true)
		h.SettleFrames(5)
		assertRecord90VisibleAndFocused(t, h, scroll)
	})

	t.Run("manual_scroll_then_focus", func(t *testing.T) {
		h, st, scroll, _ := newHarness(t)
		scroll.ScrollTo(0, 2300)
		h.SettleFrames(3)
		before := scroll.Y()
		if before < 2000 {
			t.Fatalf("setup scroll did not reach deep offset: y=%.1f", before)
		}
		st.Focus()
		h.SettleFrames(5)
		if scroll.Y() != before || !h.Focused("Items") {
			t.Fatalf("Focus clobbered manual outer scroll: before=%.1f after=%.1f focused=%t", before, scroll.Y(), h.Focused("Items"))
		}
	})
}

func TestOuterScrollWindowedHeldEnterWithRevealActivatesOnce(t *testing.T) {
	const total = 2500
	items := numberedItems(total)

	var st list.State
	selected := ui.NewSignal("0")
	scroll := ui.NewScrollState()
	var activated []string

	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
			list.List(&st, items, list.Options{
				Label:      prop.Str("Items"),
				SelectedID: selected.Get,
				OnSelect:   selected.Set,
				OnActivate: func(id string) {
					activated = append(activated, id)
					st.Reveal(id)
				},
			})
		})
	}, testkit.WithSize(340, 220))

	st.Focus()
	h.SettleFrames(3)
	if !h.Focused("Items") {
		t.Fatal("list did not take focus")
	}

	scroll.ScrollTo(0, float32(total)*28)
	h.SettleFrames(4)
	if _, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); ok {
		t.Fatal("expected Record 0 to be outside the mounted outer window")
	}

	h.KeyPress(0, ui.KeyEnter)
	h.SettleFrames(5)
	if row, ok := h.AccessByRole(ui.RoleListItem, "Record 0"); !ok || row.Offscreen || !h.Focused("Items") {
		t.Fatalf("expected Record 0 revealed while holding Enter: ok=%t offscreen=%t focused=%t scrollY=%.1f",
			ok, row.Offscreen, h.Focused("Items"), scroll.Y())
	}

	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.SettleFrames(2)
	if !slices.Equal(activated, []string{"0"}) {
		t.Fatalf("held Enter across window re-entry activated %v, want [0]", activated)
	}
}

func TestOffscreenListFocusScrollsIntoOuterViewport(t *testing.T) {
	items := numberedItems(100)

	assertListVisibleAndFocused := func(t *testing.T, h *testkit.Harness, wantRow string) {
		t.Helper()
		listNode, ok := h.AccessByRole(ui.RoleList, "Items")
		if !ok || listNode.Offscreen || !h.Focused("Items") {
			t.Fatalf("expected list visible and focused: ok=%t offscreen=%t bounds=%+v focused=%t",
				ok, listNode.Offscreen, listNode.Bounds, h.Focused("Items"))
		}
		if wantRow != "" {
			row, rowOK := h.AccessByRole(ui.RoleListItem, wantRow)
			if !rowOK || row.Offscreen {
				t.Fatalf("expected %s visible: ok=%t offscreen=%t bounds=%+v",
					wantRow, rowOK, row.Offscreen, row.Bounds)
			}
		}
	}

	t.Run("mounted_bounded_below_spacer_focus_and_reveal", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(s.Height(300), s.Shrink(0))
				list.List(&st, items, list.Options{Label: prop.Str("Items")}).Style(s.Height(84), s.Shrink(0))
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		h.SettleFrames(2)
		st.Focus()
		st.Reveal("90")
		h.SettleFrames(10)
		if scroll.Y() <= 0 {
			t.Fatalf("outer scroll stayed at y=%.1f", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "Record 90")
	})

	t.Run("remounted_bounded_below_spacer_focus_and_reveal", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(s.Height(300), s.Shrink(0))
				ui.Show(mounted, func() {
					list.List(&st, items, list.Options{Label: prop.Str("Items")}).Style(s.Height(84), s.Shrink(0))
				})
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		h.SettleFrames(2)
		mounted.Set(false)
		h.SettleFrames(2)
		st.Focus()
		st.Reveal("90")
		mounted.Set(true)
		h.SettleFrames(10)
		if scroll.Y() <= 0 {
			t.Fatalf("outer scroll stayed at y=%.1f after remount", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "Record 90")
	})

	t.Run("bounded_scrolled_past_bottom_focus_and_reveal", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				list.List(&st, items, list.Options{Label: prop.Str("Items")}).Style(s.Height(84), s.Shrink(0))
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		h.SettleFrames(2)
		scroll.ScrollTo(0, 384)
		h.SettleFrames(3)
		st.Focus()
		st.Reveal("90")
		h.SettleFrames(10)
		if scroll.Y() >= 84 {
			t.Fatalf("outer scroll stayed past bounded list at y=%.1f", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "Record 90")
	})

	t.Run("unbounded_scrolled_past_bottom_focus_only", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				list.List(&st, items, list.Options{Label: prop.Str("Items")})
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		h.SettleFrames(2)
		scroll.ScrollTo(0, 3100)
		h.SettleFrames(3)
		if scroll.Y() < 3000 {
			t.Fatalf("setup scroll did not move past list: y=%.1f", scroll.Y())
		}
		st.Focus()
		h.SettleFrames(10)
		if scroll.Y() >= 2800 {
			t.Fatalf("outer scroll stayed past unbounded list at y=%.1f", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "")
	})

	t.Run("reloaded_bounded_below_spacer_focus_and_reveal", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		itemsSig := ui.NewSignalFunc([]list.Item(nil), nil)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(s.Height(300), s.Shrink(0))
				list.List(&st, itemsSig, list.Options{Label: prop.Str("Items")}).Style(s.Height(84), s.Shrink(0))
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		st.Focus()
		h.Frame()
		itemsSig.Set(items)
		st.Reveal("90")
		h.SettleFrames(10)
		if scroll.Y() <= 0 {
			t.Fatalf("outer scroll stayed at y=%.1f after reload", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "Record 90")
	})

	t.Run("remounted_unbounded_below_spacer_missing_reveal_scrolls_list", func(t *testing.T) {
		var st list.State
		scroll := ui.NewScrollState()
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
				ui.Box().Style(s.Height(300), s.Shrink(0))
				ui.Show(mounted, func() {
					list.List(&st, items, list.Options{Label: prop.Str("Items")})
				})
				ui.Box().Style(s.Height(500), s.Shrink(0))
			})
		}, testkit.WithSize(340, 220))
		h.SettleFrames(2)
		mounted.Set(false)
		h.SettleFrames(2)
		st.Focus()
		st.Reveal("missing")
		mounted.Set(true)
		h.SettleFrames(10)
		if scroll.Y() <= 0 {
			t.Fatalf("outer scroll stayed at y=%.1f for missing reveal target", scroll.Y())
		}
		assertListVisibleAndFocused(t, h, "")
	})
}

func TestRemountedUnboundedListBelowSpacerPreservesRevealAndFocus(t *testing.T) {
	for _, count := range []int{100, 2500} {
		for _, revealFirst := range []bool{false, true} {
			order := "focus_then_reveal"
			if revealFirst {
				order = "reveal_then_focus"
			}
			t.Run(fmt.Sprintf("n=%d/%s", count, order), func(t *testing.T) {
				items := numberedItems(count)
				var st list.State
				scroll := ui.NewScrollState()
				mounted := ui.NewSignal(true)
				h := testkit.New(t, func() {
					ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
						ui.Box().Style(s.Height(300), s.Shrink(0))
						ui.Show(mounted, func() {
							list.List(&st, items, list.Options{Label: prop.Str("Items")})
						})
						ui.Box().Style(s.Height(500), s.Shrink(0))
					})
				}, testkit.WithSize(340, 220))
				h.SettleFrames(2)
				mounted.Set(false)
				h.SettleFrames(2)
				if revealFirst {
					st.Reveal("90")
					st.Focus()
				} else {
					st.Focus()
					st.Reveal("90")
				}
				mounted.Set(true)
				h.SettleFrames(20)

				row, ok := h.AccessByRole(ui.RoleListItem, "Record 90")
				if !h.Focused("Items") || scroll.Y() != 2648 || !ok || row.Offscreen || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 200 {
					t.Fatalf("expected focused list at y=2648 with Record 90 visible: focused=%t scrollY=%.1f ok=%t offscreen=%t bounds=%+v",
						h.Focused("Items"), scroll.Y(), ok, row.Offscreen, row.Bounds)
				}
			})
		}
	}
}

func TestRemountedUnboundedListBlurCancelsRevealScrollsIntoView(t *testing.T) {
	for _, count := range []int{100, 2500} {
		for _, revealFirst := range []bool{false, true} {
			order := "focus_then_reveal"
			if revealFirst {
				order = "reveal_then_focus"
			}
			for _, action := range []string{"shrink", "missing_reveal", "shift_target"} {
				t.Run(fmt.Sprintf("n=%d/%s/%s", count, order, action), func(t *testing.T) {
					data := numberedItems(count)
					items := ui.NewSignalFunc(data, nil)
					var st list.State
					scroll := ui.NewScrollState()
					mounted := ui.NewSignal(true)
					h := testkit.New(t, func() {
						ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
							ui.Column().Style(s.Height(300), s.Shrink(0)).Children(func() {
								ui.Button("External").OnFocus(func(in bool) {
									if in {
										return
									}
									switch action {
									case "shrink":
										items.Set(data[:10])
									case "missing_reveal":
										st.Reveal("gone")
									case "shift_target":
										items.Set(data[50:])
									}
								})
							})
							ui.Show(mounted, func() {
								list.List(&st, items, list.Options{Label: prop.Str("Items")})
							})
							ui.Box().Style(s.Height(500), s.Shrink(0))
						})
					}, testkit.WithSize(340, 220))
					h.SettleFrames(3)
					h.MustFocus("External")
					h.SettleFrames(2)
					mounted.Set(false)
					h.SettleFrames(2)
					if revealFirst {
						st.Reveal("90")
						st.Focus()
					} else {
						st.Focus()
						st.Reveal("90")
					}
					mounted.Set(true)
					h.SettleFrames(20)

					listNode, listOK := h.AccessByRole(ui.RoleList, "Items")
					if !h.Focused("Items") || !listOK || listNode.Offscreen {
						t.Fatalf("focused list left offscreen after blur %s: focused=%t scrollY=%.1f ok=%t offscreen=%t bounds=%+v",
							action, h.Focused("Items"), scroll.Y(), listOK, listNode.Offscreen, listNode.Bounds)
					}
					if action == "shift_target" {
						row, rowOK := h.AccessByRole(ui.RoleListItem, "Record 90")
						if scroll.Y() != 1248 || !rowOK || row.Offscreen || row.Bounds.Y < 0 || row.Bounds.Y+row.Bounds.H > 200 {
							t.Fatalf("shifted target did not land at y=1248 with Record 90 visible: scrollY=%.1f ok=%t offscreen=%t bounds=%+v",
								scroll.Y(), rowOK, row.Offscreen, row.Bounds)
						}
					} else if scroll.Y() <= 0 {
						t.Fatalf("outer scroll stayed at y=%.1f after blur %s", scroll.Y(), action)
					}
				})
			}
		}
	}
}

func TestRemountedUnboundedListBlurWatchTakesFocusDoesNotScrollList(t *testing.T) {
	for _, count := range []int{100, 2500} {
		for _, revealFirst := range []bool{false, true} {
			order := "focus_then_reveal"
			if revealFirst {
				order = "reveal_then_focus"
			}
			for _, target := range []string{"dest_prevent_scroll", "outside_focus"} {
				t.Run(fmt.Sprintf("n=%d/%s/%s", count, order, target), func(t *testing.T) {
					data := numberedItems(count)
					items := ui.NewSignalFunc(data, nil)
					var st list.State
					scroll := ui.NewScrollState()
					mounted := ui.NewSignal(true)
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(320), s.Gap(4)).Children(func() {
							outside := ui.Button("Outside")
							ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
								ui.Column().Style(s.Height(300), s.Shrink(0)).Children(func() {
									dest := ui.Button("Dest")
									ui.Watch(func() int { return len(items.Get()) }, func(n, _ int) {
										if n != 10 {
											return
										}
										if target == "dest_prevent_scroll" {
											dest.Focus(ui.FocusOptions{PreventScroll: true})
										} else {
											outside.Focus()
										}
									})
									ui.Button("External").OnFocus(func(in bool) {
										if !in {
											items.Set(data[:10])
										}
									})
								})
								ui.Show(mounted, func() {
									list.List(&st, items, list.Options{Label: prop.Str("Items")})
								})
								ui.Box().Style(s.Height(500), s.Shrink(0))
							})
						})
					}, testkit.WithSize(340, 260))
					h.SettleFrames(3)
					h.MustFocus("External")
					h.SettleFrames(2)
					mounted.Set(false)
					h.SettleFrames(2)
					if revealFirst {
						st.Reveal("90")
						st.Focus()
					} else {
						st.Focus()
						st.Reveal("90")
					}
					mounted.Set(true)
					h.SettleFrames(20)

					if target == "dest_prevent_scroll" {
						btn, ok := h.AccessByRole(ui.RoleButton, "Dest")
						if scroll.Y() != 0 || !h.Focused("Dest") || !ok || btn.Offscreen {
							t.Fatalf("stale list scroll moved focused Dest offscreen: scrollY=%.1f focused=%t ok=%t offscreen=%t bounds=%+v",
								scroll.Y(), h.Focused("Dest"), ok, btn.Offscreen, btn.Bounds)
						}
					} else {
						btn, ok := h.AccessByRole(ui.RoleButton, "Outside")
						if scroll.Y() != 0 || !h.Focused("Outside") || !ok || btn.Offscreen || btn.Bounds.H <= 0 {
							t.Fatalf("stale list scroll moved viewport after Outside took focus: scrollY=%.1f focused=%t ok=%t offscreen=%t bounds=%+v",
								scroll.Y(), h.Focused("Outside"), ok, btn.Offscreen, btn.Bounds)
						}
					}
				})
			}
		}
	}
}

func TestRemountedUnboundedListBlurReentrantFocusScrollsIntoView(t *testing.T) {
	for _, count := range []int{100, 2500} {
		for _, revealFirst := range []bool{false, true} {
			order := "focus_then_reveal"
			if revealFirst {
				order = "reveal_then_focus"
			}
			for _, mode := range []string{"shrink_then_focus", "shrink_watch_focus", "missing_reveal_then_focus"} {
				t.Run(fmt.Sprintf("n=%d/%s/%s", count, order, mode), func(t *testing.T) {
					data := numberedItems(count)
					items := ui.NewSignalFunc(data, nil)
					var st list.State
					scroll := ui.NewScrollState()
					mounted := ui.NewSignal(true)
					h := testkit.New(t, func() {
						ui.ScrollView().Style(s.Size(320, 200)).TrackScroll(scroll).Children(func() {
							ui.Column().Style(s.Height(300), s.Shrink(0)).Children(func() {
								if mode == "shrink_watch_focus" {
									ui.Watch(func() int { return len(items.Get()) }, func(n, _ int) {
										if n == 10 {
											st.Focus()
										}
									})
								}
								ui.Button("External").OnFocus(func(in bool) {
									if in {
										return
									}
									switch mode {
									case "shrink_then_focus":
										items.Set(data[:10])
										st.Focus()
									case "shrink_watch_focus":
										items.Set(data[:10])
									case "missing_reveal_then_focus":
										st.Reveal("gone")
										st.Focus()
									}
								})
							})
							ui.Show(mounted, func() {
								list.List(&st, items, list.Options{Label: prop.Str("Items")})
							})
							ui.Box().Style(s.Height(500), s.Shrink(0))
						})
					}, testkit.WithSize(340, 220))
					h.SettleFrames(3)
					h.MustFocus("External")
					h.SettleFrames(2)
					mounted.Set(false)
					h.SettleFrames(2)
					if revealFirst {
						st.Reveal("90")
						st.Focus()
					} else {
						st.Focus()
						st.Reveal("90")
					}
					mounted.Set(true)
					h.SettleFrames(20)

					wantY := float32(300)
					if mode == "missing_reveal_then_focus" && count == 2500 {
						wantY = 1476
					}
					listNode, listOK := h.AccessByRole(ui.RoleList, "Items")
					if !h.Focused("Items") || !listOK || listNode.Offscreen || scroll.Y() != wantY {
						t.Fatalf("reentrant Focus left list offscreen (%s): focused=%t scrollY=%.1f wantY=%.1f ok=%t offscreen=%t bounds=%+v",
							mode, h.Focused("Items"), scroll.Y(), wantY, listOK, listNode.Offscreen, listNode.Bounds)
					}
				})
			}
		}
	}
}
