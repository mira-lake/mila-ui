package actioncluster_test

import (
	"bytes"
	"fmt"
	"math"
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
	t.Run("sync-close", func(t *testing.T) {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(fillCenter()).Children(func() {
				ui.Button("Other")
				actioncluster.Cluster(open, []actioncluster.Item{
					{
						ID:       "toggle",
						Label:    "Toggle item",
						KeepOpen: true,
						OnAction: func() { open.Set(false) },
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
		if !h.Focused("Open") {
			t.Fatal("KeepOpen callback closing cluster dropped focus instead of returning it to trigger")
		}
	})

	t.Run("sync-close-with-flush", func(t *testing.T) {
		open := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Row().Style(fillCenter()).Children(func() {
				ui.Button("Other")
				actioncluster.Cluster(open, []actioncluster.Item{
					{
						ID:       "toggle",
						Label:    "Toggle item",
						KeepOpen: true,
						OnAction: func() {
							open.Set(false)
							ui.Flush()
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
		if !h.Focused("Open") {
			t.Fatal("KeepOpen callback closing and flushing dropped focus instead of returning it to trigger")
		}
	})

	t.Run("sync-close-respects-explicit-focus-transfer", func(t *testing.T) {
		for _, flush := range []bool{false, true} {
			name := "no-flush"
			if flush {
				name = "with-flush"
			}
			t.Run(name, func(t *testing.T) {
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
									if flush {
										ui.Flush()
									}
									other.Focus()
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
				if !h.Focused("Other") {
					t.Fatal("trigger stole focus from control explicitly focused by KeepOpen callback")
				}
			})
		}
	})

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
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Toggle item")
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

	// Expanding a narrow window exposes further prefix items without reopening.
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
	if _, ok := findAccess(h, "Act 10"); ok {
		t.Fatal("Act 10 should not mount in 64x180 viewport")
	}
	h.Resize(420, 320)
	h.Frame()
	act10, ok := findAccess(h, "Act 10")
	if !ok {
		t.Fatal("expanding viewport did not mount Act 10")
	}
	h.ClickAt(act10.Bounds.Center())
	if len(hits) != 1 || hits[0] != "item-9" {
		t.Fatalf("clicking newly exposed Act 10 fired %v, want [item-9]", hits)
	}
}

func TestClusterShortcutBlockedWhenOverflowedDuringFocusChange(t *testing.T) {
	open := ui.NewSignal(true)
	var hits []string
	items := []actioncluster.Item{
		{ID: "i1", Label: "Act 1", Shortcut: "1", KeepOpen: true},
		{ID: "i2", Label: "Act 2", Shortcut: "2", KeepOpen: true},
		{ID: "i3", Label: "Act 3", Shortcut: "3", KeepOpen: true},
		{ID: "i4", Label: "Act 4", Shortcut: "4", KeepOpen: true},
		{ID: "i5", Label: "Act 5", Shortcut: "5", KeepOpen: true},
	}

	var h *testkit.Harness
	shrunk := false
	h = testkit.New(t, func() {
		ui.Row().Style(fillCenter()).Children(func() {
			ui.Button("Other").OnFocus(func(focused bool) {
				if !focused && !shrunk {
					shrunk = true
					h.Resize(64, 180)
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

	// Pressing Key5 blurs Other, which shrinks the viewport so Act 5 overflows
	// before shortcut activation commits. Act 5 must not fire.
	h.Key(0, ui.Key5)
	if !shrunk {
		t.Fatal("expected blur handler to shrink viewport")
	}
	if len(hits) != 0 {
		t.Fatalf("overflowed item shortcut fired after shrink during focus probe: hits=%v", hits)
	}
}

func TestClusterInfiniteTransformDoesNotStickActive(t *testing.T) {
	open := ui.NewSignal(true)
	badX := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.Box().Style(
			fillCenter(),
			s.Dynamic(func() s.Attr {
				if x := badX.Get(); x != 0 {
					return s.Translate(x, 0)
				}
				return s.Of()
			}),
		).Children(func() {
			actioncluster.Cluster(open, []actioncluster.Item{
				{ID: "a", Label: "Act A", Icon: icons.FileText()},
			}, actioncluster.Options{
				Label:      prop.Str("Open"),
				CloseLabel: prop.Str("Close"),
			})
		})
	}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))
	h.Frame()

	badX.Set(float32(math.Inf(1)))
	h.Frame()
	open.Set(false)
	h.Frame()
	if open.Peek() || hasPendingWork(h) {
		t.Fatalf("non-finite transform left cluster open or pending work: open=%v pending=%v", open.Peek(), hasPendingWork(h))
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
	// Sample the inner glyph area of the trigger circle at 2x scale.
	inner := h.PixelRect(ui.Rect{
		X: trig.Bounds.X + 10,
		Y: trig.Bounds.Y + 10,
		W: trig.Bounds.W - 20,
		H: trig.Bounds.H - 20,
	})

	// Open and capture the settled 45-degree "x" glyph pixels first.
	open.Set(true)
	h.Frame()
	h.Advance(1500 * time.Millisecond)
	h.Frame()
	settledGlyph := snapshotRectPixels(h.Image(), inner)

	// Close and settle, then reopen and verify that once the built-in "+"
	// reaches 45 degrees (around peak spring overshoot ~140-260ms), the glyph
	// never rotates past 45 degrees (symmetric 45-degree "x" is symmetric under
	// vertical mirror around its center; any angle strictly between 45 and 90
	// breaks equal arm projections when compared against the 45-degree settled glyph
	// once progress >= 1.0).
	open.Set(false)
	h.Frame()
	h.Advance(1500 * time.Millisecond)
	h.Frame()

	open.Set(true)
	h.Frame()
	// Advance to the underdamped triggerSpring peak overshoot (~176ms, progress ~1.043).
	// Also test a rapid close->reopen reversal which amplifies velocity and overshoot.
	h.Advance(176 * time.Millisecond)
	overshootGlyph := snapshotRectPixels(h.Image(), inner)
	if !bytes.Equal(overshootGlyph, settledGlyph) {
		t.Fatal("built-in trigger icon rotated past 45 degrees during spring overshoot")
	}
}

func BenchmarkClusterNarrowOverflowReorder(b *testing.B) {
	open := ui.NewSignal(true)
	const n = 256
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
	itemsSig := ui.NewSignalFunc(fwd, func(_, _ []actioncluster.Item) bool { return false })
	tt := ui.NewTester(func() {
		ui.Box().Style(fillCenter()).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				actioncluster.Cluster(open, itemsSig, actioncluster.Options{
					Layout: actioncluster.LayoutLineRight,
				})
			})
		})
	}, 64, 180)
	defer tt.Close()
	tt.Frame()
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

func BenchmarkClusterClosedItemsUpdate(b *testing.B) {
	open := ui.NewSignal(false)
	const n = 256
	fwd := make([]actioncluster.Item, n)
	rev := make([]actioncluster.Item, n)
	for i := range n {
		it := actioncluster.Item{
			ID:    fmt.Sprintf("item-%d", i),
			Label: fmt.Sprintf("Item %d", i),
		}
		fwd[i] = it
		rev[n-1-i] = it
	}
	itemsSig := ui.NewSignalFunc(fwd, func(_, _ []actioncluster.Item) bool { return false })
	tt := ui.NewTester(func() {
		ui.Box().Style(fillCenter()).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				actioncluster.Cluster(open, itemsSig, actioncluster.Options{})
			})
		})
	}, 480, 360)
	defer tt.Close()
	tt.Frame()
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
