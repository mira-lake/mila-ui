package actioncluster_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestClusterKeepOpenCallbackCloseRestoresFocus(t *testing.T) {
	cases := []struct {
		name        string
		flush       bool
		focusOther  bool
		wantFocused string
	}{
		{name: "sync-close", wantFocused: "Open"},
		{name: "sync-close-with-flush", flush: true, wantFocused: "Open"},
		{name: "sync-close-respects-explicit-focus-transfer/no-flush", focusOther: true, wantFocused: "Other"},
		{name: "sync-close-respects-explicit-focus-transfer/with-flush", flush: true, focusOther: true, wantFocused: "Other"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var other ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					other = ui.Button("Other")
					actioncluster.Cluster(open, []actioncluster.Item{
						{
							ID:       "toggle",
							Label:    "Toggle item",
							KeepOpen: true,
							OnAction: func() {
								open.Set(false)
								if tc.flush {
									ui.Flush()
								}
								if tc.focusOther {
									other.Focus()
								}
							},
						},
					}, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
					})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Toggle item")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if open.Peek() {
				t.Fatal("callback did not close cluster")
			}
			if !h.Focused(tc.wantFocused) {
				t.Fatalf("after KeepOpen callback close, want %q focused (openFocused=%v otherFocused=%v)",
					tc.wantFocused, h.Focused("Open"), h.Focused("Other"))
			}
		})
	}

	t.Run("sync-close-unmounts-cluster", func(t *testing.T) {
		open := ui.NewSignal(true)
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				ui.Show(mounted, func() {
					actioncluster.Cluster(open, []actioncluster.Item{
						{
							ID:       "toggle",
							Label:    "Toggle item",
							KeepOpen: true,
							OnAction: func() {
								open.Set(false)
								mounted.Set(false)
							},
						},
					}, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
					})
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true), testkit.WithoutTheme())
		h.Frame()

		h.MustFocus("Toggle item")
		h.Advance(700 * time.Millisecond)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTooltip, "Toggle item"); !ok {
			t.Fatal("expected item tooltip to be visible before unmounting cluster")
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if open.Peek() {
			t.Fatal("expected cluster to close on unmount")
		}
	})
}

func TestClusterExternalOpenShowsCloseTooltipOnFirstHover(t *testing.T) {
	hasTooltip := func(h *testkit.Harness, want string) bool {
		_, ok := h.AccessByRole(ui.RoleTooltip, want)
		return ok
	}

	t.Run("external-open-first-hover", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(fillCenter()).Children(func() {
				ui.Button("Other")
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "note", Label: "Quick note", Icon: icons.FileText()},
				}, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Other")
		h.MoveTo(ui.Point{X: 4, Y: 4})
		open.Set(true)
		h.Frame()

		closeBtn := h.MustAccessByRole(ui.RoleMenuButton, "Close actions")
		h.MoveTo(closeBtn.Bounds.Center())
		h.Advance(700 * time.Millisecond)
		h.Frame()
		if !hasTooltip(h, "Close actions") {
			t.Fatalf("first hover on close button after external open showed no tooltip (access=%+v)", h.AccessAll())
		}
	})

	t.Run("click-open-suppresses-until-leave", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "note", Label: "Quick note", Icon: icons.FileText()},
				}, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.Frame()

		trig := h.MustAccessByRole(ui.RoleMenuButton, "Open actions")
		center := trig.Bounds.Center()
		h.MoveTo(center)
		h.ClickAt(center)
		h.Frame()
		h.Advance(700 * time.Millisecond)
		h.Frame()
		if hasTooltip(h, "Close actions") {
			t.Fatal("clicking trigger should suppress immediate close tooltip while pointer stays put")
		}

		// Leaving and re-entering restores the close tooltip.
		h.MoveTo(ui.Point{X: 4, Y: 4})
		h.Frame()
		h.MoveTo(center)
		h.Advance(700 * time.Millisecond)
		h.Frame()
		if !hasTooltip(h, "Close actions") {
			t.Fatal("re-hovering close button after leaving did not restore tooltip")
		}
	})

	t.Run("reopen-during-retraction-syncs-suppression", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Row().Style(fillCenter()).Children(func() {
				ui.Button("Other")
				actioncluster.Cluster(open, []actioncluster.Item{
					{ID: "note", Label: "Quick note", Icon: icons.FileText()},
				}, actioncluster.Options{
					Label:      prop.Str("Open actions"),
					CloseLabel: prop.Str("Close actions"),
				})
			})
		}, testkit.WithSize(480, 360))
		h.Frame()

		// Open by clicking trigger (suppresses), move pointer away, close, then
		// reopen externally while retraction is still active.
		trig := h.MustAccessByRole(ui.RoleMenuButton, "Open actions")
		center := trig.Bounds.Center()
		h.MoveTo(center)
		h.ClickAt(center)
		h.Advance(800 * time.Millisecond)
		h.MoveTo(ui.Point{X: 4, Y: 4})
		h.MustFocus("Other")
		open.Set(false)
		h.Frame()
		h.Advance(32 * time.Millisecond)
		open.Set(true)
		h.Advance(800 * time.Millisecond)

		h.MoveTo(center)
		h.Advance(700 * time.Millisecond)
		h.Frame()
		if !hasTooltip(h, "Close actions") {
			t.Fatal("external reopen during retraction suppressed first hover tooltip")
		}
	})
}

func TestClusterOverflowLargeListMountsOnlyVisiblePrefix(t *testing.T) {
	makeItems := func(n int) []actioncluster.Item {
		out := make([]actioncluster.Item, n)
		for i := range n {
			out[i] = actioncluster.Item{
				ID:       fmt.Sprintf("item-%d", i),
				Label:    fmt.Sprintf("Act %d", i+1),
				KeepOpen: true,
			}
		}
		return out
	}

	measureOpenMade := func(n int) int {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(fillCenter()).Children(func() {
				actioncluster.Cluster(open, makeItems(n), actioncluster.Options{
					Label:      prop.Str("Open"),
					CloseLabel: prop.Str("Close"),
					Layout:     actioncluster.LayoutLineRight,
				})
			})
		}, testkit.WithSize(64, 180), testkit.WithReduceMotion(true))
		h.Frame()
		before := h.Stats().Made
		open.Set(true)
		h.Frame()
		return h.Stats().Made - before
	}

	madeSmall := measureOpenMade(10)
	madeLarge := measureOpenMade(500)
	if madeLarge > madeSmall+10 {
		t.Fatalf("narrow 64x180 open created %d nodes for 500 items vs %d for 10 items; overflow items should not mount reactive branches", madeLarge, madeSmall)
	}

	// Expanding a narrow window exposes prefix items past the initial narrow cap
	// (64x180 has a capacity cap of 17, so Act 20 crosses the cap boundary).
	open := ui.NewSignal(true)
	var hits []string
	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, makeItems(200), actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Layout:     actioncluster.LayoutLineRight,
				OnSelect:   func(id string) { hits = append(hits, id) },
			})
		})
	}, testkit.WithSize(64, 180), testkit.WithReduceMotion(true))
	h.Frame()
	if _, ok := findAccess(h, "Act 2"); !ok {
		t.Fatal("missing Act 2 in narrow viewport")
	}
	if _, ok := findAccess(h, "Act 20"); ok {
		t.Fatal("Act 20 should not mount in 64x180 viewport")
	}
	h.Resize(420, 320)
	h.Frame()
	act20, ok := findAccess(h, "Act 20")
	if !ok {
		t.Fatal("expanding viewport did not mount Act 20 beyond narrow cap")
	}
	h.ClickAt(act20.Bounds.Center())
	if len(hits) != 1 || hits[0] != "item-19" {
		t.Fatalf("clicking newly exposed Act 20 fired %v, want [item-19]", hits)
	}
}

func TestClusterClosedAfterReopenSkipsSourceReads(t *testing.T) {
	open := ui.NewSignal(false)
	itemsSig := ui.NewSignalFunc([]actioncluster.Item{
		{ID: "a", Label: "Act A"},
		{ID: "b", Label: "Act B"},
	}, func(_, _ []actioncluster.Item) bool { return false })
	sourceReads := 0

	h := testkit.New(t, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, func() []actioncluster.Item {
				sourceReads++
				return itemsSig.Get()
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()

	// Open once, then close and settle.
	open.Set(true)
	h.Frame()
	if _, ok := findAccess(h, "Act A"); !ok {
		t.Fatal("cluster did not open")
	}
	open.Set(false)
	h.Frame()

	readsAfterClose := sourceReads
	for i := range 5 {
		itemsSig.Set([]actioncluster.Item{
			{ID: fmt.Sprintf("x-%d", i), Label: fmt.Sprintf("Next %d", i)},
		})
		h.Frame()
	}
	if sourceReads != readsAfterClose {
		t.Fatalf("closed cluster read items source %d extra times after close-and-settle", sourceReads-readsAfterClose)
	}

	// Reopening picks up the latest items immediately.
	open.Set(true)
	h.Frame()
	if _, ok := findAccess(h, "Next 4"); !ok {
		t.Fatal("reopened cluster did not pick up latest items after closed updates")
	}
}

func TestClusterShortcutFocusChangeResize(t *testing.T) {
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Shortcut: "1", KeepOpen: true},
		{ID: "i2", Label: "Act 2", Shortcut: "2", KeepOpen: true},
		{ID: "i3", Label: "Act 3", Shortcut: "3", KeepOpen: true},
		{ID: "i4", Label: "Act 4", Shortcut: "4", KeepOpen: true},
		{ID: "i5", Label: "Act 5", Shortcut: "5", KeepOpen: true},
	}

	cases := []struct {
		name     string
		toW, toH float32
		wantHits int
	}{
		{name: "overflowed-blocks-shortcut", toW: 64, toH: 180, wantHits: 0},
		{name: "still-fits-allows-shortcut", toW: 480, toH: 360, wantHits: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			var hits []string
			var h *testkit.Harness
			resized := false
			h = testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					ui.Button("Other").OnFocus(func(focused bool) {
						if !focused && !resized {
							resized = true
							h.Resize(tc.toW, tc.toH)
						}
					})
					actioncluster.Cluster(open, items, actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
						Layout:     actioncluster.LayoutLineRight,
						OnSelect:   func(id string) { hits = append(hits, id) },
					})
				})
			}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
			h.Frame()
			h.MustFocus("Other")

			h.Key(0, ui.Key5)
			if !resized {
				t.Fatal("expected blur handler to resize viewport")
			}
			if len(hits) != tc.wantHits {
				t.Fatalf("Key5 hits=%v (len=%d), want %d", hits, len(hits), tc.wantHits)
			}
		})
	}
}

func TestClusterHoverLeaveResumesAfterWindowReactivate(t *testing.T) {
	cases := []struct {
		name         string
		hoverOpen    bool
		wantOpenPost bool
	}{
		{name: "hover-open-closes-after-reactivate", hoverOpen: true, wantOpenPost: false},
		{name: "explicit-open-stays-open-after-reactivate", hoverOpen: false, wantOpenPost: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Children(func() {
					actioncluster.Cluster(open, sampleItems(&actions), actioncluster.Options{
						Label:      prop.Str("Open"),
						CloseLabel: prop.Str("Close"),
						Layout:     actioncluster.LayoutLineUp,
						HoverOpen:  true,
					})
				})
			}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
			h.Frame()

			trig := h.MustAccessByRole(ui.RoleMenuButton, "Open")
			center := trig.Bounds.Center()
			if tc.hoverOpen {
				h.MoveTo(center)
				h.Advance(250 * time.Millisecond)
			} else {
				h.ClickAt(center)
			}
			h.Frame()
			if !open.Peek() {
				t.Fatal("cluster did not open")
			}

			// Move pointer away to start hover leave-grace, then deactivate the window
			// before the grace timer expires.
			h.MoveTo(ui.Point{X: 4, Y: 4})
			h.SetWindowActive(false)
			h.Advance(400 * time.Millisecond)
			h.Frame()

			// Reactivate the window without any fresh hover edge.
			h.SetWindowActive(true)
			h.Advance(400 * time.Millisecond)
			h.Frame()
			if open.Peek() != tc.wantOpenPost {
				t.Fatalf("after window reactivation open=%v, want %v", open.Peek(), tc.wantOpenPost)
			}
		})
	}
}

func TestClusterBuiltInTriggerIconClampsOvershoot(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(
			fillCenter(),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Surface.Canvas })),
		).Children(func() {
			actioncluster.Cluster(open, []actioncluster.Item{
				{ID: "a", Label: "Act A", Icon: icons.FileText()},
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
				Size:       actioncluster.SizeLarge,
				Layout:     actioncluster.LayoutLineUp,
			})
		})
	}, testkit.WithSize(360, 280), testkit.WithMode(theme.AppearanceBlack))
	h.SetScale(2)
	h.Frame()

	trig := h.MustAccessByRole(ui.RoleMenuButton, "Open")
	inner := h.PixelRect(ui.Rect{
		X: trig.Bounds.X + 10,
		Y: trig.Bounds.Y + 10,
		W: trig.Bounds.W - 20,
		H: trig.Bounds.H - 20,
	})

	open.Set(true)
	h.Frame()
	h.Advance(1500 * time.Millisecond)
	h.Frame()
	settledGlyph := snapshotRectPixels(h.Image(), inner)

	open.Set(false)
	h.Frame()
	h.Advance(1500 * time.Millisecond)
	h.Frame()

	open.Set(true)
	h.Frame()
	// Advance to peak underdamped triggerSpring overshoot (~176ms, progress ~1.043).
	h.Advance(176 * time.Millisecond)
	overshootGlyph := snapshotRectPixels(h.Image(), inner)
	if !bytes.Equal(overshootGlyph, settledGlyph) {
		t.Fatal("built-in trigger icon rotated past 45 degrees during spring overshoot")
	}
}

func makeReversedItemPairs(n int) ([]actioncluster.Item, []actioncluster.Item) {
	fwd := make([]actioncluster.Item, n)
	rev := make([]actioncluster.Item, n)
	for i := range n {
		it := actioncluster.Item{
			ID:     fmt.Sprintf("item-%d", i),
			Label:  fmt.Sprintf("Item %d", i),
			Status: actioncluster.StatusInfo,
		}
		fwd[i] = it
		rev[n-1-i] = it
	}
	return fwd, rev
}

func benchItemsUpdate(b *testing.B, w, h float32, initialOpen, openThenClose bool) {
	open := ui.NewSignal(initialOpen)
	fwd, rev := makeReversedItemPairs(256)
	itemsSig := ui.NewSignalFunc(fwd, func(_, _ []actioncluster.Item) bool { return false })
	tt := testkit.New(b, func() {
		ui.Box().Style(fillCenter()).Children(func() {
			actioncluster.Cluster(open, itemsSig, actioncluster.Options{
				Layout: actioncluster.LayoutLineRight,
			})
		})
	}, testkit.WithSize(w, h), testkit.WithReduceMotion(true))
	tt.Frame()
	if openThenClose {
		open.Set(true)
		tt.Frame()
		open.Set(false)
		tt.Frame()
	}
	flip := false
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		flip = !flip
		if flip {
			itemsSig.Set(rev)
		} else {
			itemsSig.Set(fwd)
		}
		tt.Frame()
	}
}

func BenchmarkClusterNarrowOverflowReorder(b *testing.B) {
	benchItemsUpdate(b, 64, 180, true, false)
}

func BenchmarkClusterClosedItemsUpdate(b *testing.B) {
	for _, tc := range []struct {
		name          string
		openThenClose bool
	}{
		{name: "never-opened", openThenClose: false},
		{name: "after-open-close", openThenClose: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			benchItemsUpdate(b, 480, 360, false, tc.openThenClose)
		})
	}
}
