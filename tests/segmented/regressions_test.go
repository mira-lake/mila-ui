package segmented_test

import (
	"context"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func segCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestSegmentedReleaseGuardKeepFocusAndFocusShift(t *testing.T) {
	for _, keepFocus := range []bool{false, true} {
		name := "normal"
		if keepFocus {
			name = "keep-focus"
		}
		t.Run(name, func(t *testing.T) {
			ancestorDis := ui.NewSignal(false)
			selected := ui.NewSignal("alpha")
			menuOpen := ui.NewSignal(false)
			changes := 0
			var otherBtn ui.Element

			opts := []segmented.SegmentOption{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
				{
					ID:        "gamma",
					Label:     "Gamma",
					MenuOpen:  menuOpen,
					MenuLabel: "Gamma menu",
					RenderMenu: func(parts *ui.MenuParts) {
						parts.Popup(func(panel ui.Element) {
							panel.Style(testMenuPanelStyle(140)).Label("Gamma menu")
							parts.Item().Style(testMenuItemStyle()).Label("Run Gamma").OnClick(func() {
								menuOpen.Set(false)
							}).Children(func() { ui.Text("Run Gamma") })
						}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
					},
				},
			}

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(10)).Children(func() {
					otherBtn = ui.Button("Other")
					host := ui.Row().Disabled(ancestorDis)
					if keepFocus {
						host.KeepFocus()
					}
					host.Children(func() {
						segmented.Segmented(selected, opts, segmented.Options{
							Label:    prop.Str("Guard"),
							OnChange: func(string) { changes++ },
						})
					})
				})
			}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			if keepFocus {
				otherBtn.Focus()
				tt.Frame()
			}

			betaPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
			gammaPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Gamma").Bounds)

			// 1. Plain radio: press -> disable ancestor (no frame) -> release must block mutation.
			tt.Press(betaPt, 0)
			ancestorDis.Set(true)
			tt.Release(betaPt)
			if selected.Peek() != "alpha" || changes != 0 {
				t.Fatalf("plain radio mutated while ancestor disabled: selected=%q changes=%d", selected.Peek(), changes)
			}
			ancestorDis.Set(false)
			tt.Frame()

			// 2. Menu radio: press -> disable ancestor (no frame) -> release must block mutation.
			tt.Press(gammaPt, 0)
			ancestorDis.Set(true)
			tt.Release(gammaPt)
			if selected.Peek() != "alpha" || changes != 0 || menuOpen.Peek() {
				t.Fatalf("menu radio mutated while ancestor disabled: selected=%q changes=%d menuOpen=%v",
					selected.Peek(), changes, menuOpen.Peek())
			}
			ancestorDis.Set(false)
			tt.Frame()

			// 3. Legitimate programmatic focus shift mid-press while enabled must NOT block selection.
			tt.Press(betaPt, 0)
			otherBtn.Focus()
			tt.Release(betaPt)
			if selected.Peek() != "beta" || changes != 1 {
				t.Fatalf("plain radio blocked after legitimate focus shift: selected=%q changes=%d", selected.Peek(), changes)
			}

			// 4. Legitimate programmatic focus shift mid-press on menu radio selects and then opens menu.
			tt.Press(gammaPt, 0)
			otherBtn.Focus()
			tt.Release(gammaPt)
			if selected.Peek() != "gamma" || changes != 2 {
				t.Fatalf("menu radio blocked after legitimate focus shift: selected=%q changes=%d", selected.Peek(), changes)
			}

			// Already-selected menu radio with legitimate focus shift opens menu.
			tt.Press(gammaPt, 0)
			otherBtn.Focus()
			tt.Release(gammaPt)
			if !menuOpen.Peek() {
				t.Fatal("already-selected menu radio failed to open menu after legitimate focus shift")
			}
			menuOpen.Set(false)
			tt.Frame()

			// Already-selected menu radio pressed then ancestor disabled must NOT open menu.
			tt.Press(gammaPt, 0)
			ancestorDis.Set(true)
			tt.Release(gammaPt)
			if menuOpen.Peek() {
				t.Fatal("already-selected menu radio opened menu while ancestor disabled")
			}
		})
	}
}

func TestSegmentedOffElementReleaseDoesNotSwallowKeyboardOrMenuReopen(t *testing.T) {
	t.Run("plain-radio-space-before-post-drain", func(t *testing.T) {
		selected := ui.NewSignal("alpha")
		changes := 0
		armRehover := false
		rehoverFired := false
		var outsideEl ui.Element
		var tt *testkit.Harness

		tt = testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(16)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "alpha", Label: "Alpha"},
					{ID: "beta", Label: "Beta"},
				}, segmented.Options{
					Label:    prop.Str("Plain"),
					OnChange: func(string) { changes++ },
				})
				outsideEl = ui.Box().Style(s.Size(80, 28)).OnHover(func(in bool) {
					if !in || !armRehover {
						return
					}
					armRehover = false
					rehoverFired = true
					// Runs inside PointerUp's rehover strictly BEFORE Release's Frame drains c.Post.
					tt.Key(0, ui.KeySpace)
				})
			})
		}, testkit.WithSize(280, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		betaPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
		outPt := segCenter(outsideEl.LayoutBounds())

		// Pressing Beta focuses it, then dragging off-element aborts the pointer click.
		// An immediate Space before Post drains must select Beta cleanly.
		tt.Press(betaPt, 0)
		armRehover = true
		tt.Release(outPt)
		if !rehoverFired {
			t.Fatal("pre-Post rehover hook did not fire")
		}
		if selected.Peek() != "beta" || changes != 1 {
			t.Fatalf("Space before Post drain was swallowed: selected=%q changes=%d", selected.Peek(), changes)
		}
	})

	for _, drainPost := range []bool{false, true} {
		name := "menu-reopen-before-post-drain"
		if drainPost {
			name = "menu-reopen-after-post-drain"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("term")
			menuOpen := ui.NewSignal(false)
			armRehover := false
			rehoverFired := false
			var outsideEl ui.Element
			var tt *testkit.Harness

			tt = testkit.New(t, func() {
				ui.Column().Style(s.Padding(12), s.Gap(16)).Children(func() {
					segmented.Segmented(selected, []segmented.SegmentOption{
						{ID: "chat", Label: "Chat"},
						{
							ID:        "term",
							Label:     "Term",
							MenuOpen:  menuOpen,
							MenuLabel: "Term menu",
							RenderMenu: func(parts *ui.MenuParts) {
								parts.Popup(func(panel ui.Element) {
									panel.Style(testMenuPanelStyle(140)).Label("Term menu")
									parts.Item().Style(testMenuItemStyle()).Label("Action").OnClick(func() {
										menuOpen.Set(false)
									}).Children(func() { ui.Text("Action") })
								}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
							},
						},
					}, segmented.Options{
						Label: prop.Str("MenuReopen"),
					})
					outsideEl = ui.Box().Style(s.Size(80, 28)).OnHover(func(in bool) {
						if !in || !armRehover {
							return
						}
						armRehover = false
						rehoverFired = true
						// Trigger keyboard Space on already-selected menu radio BEFORE c.Post drains.
						tt.Key(0, ui.KeySpace)
					})
				})
			}, testkit.WithSize(320, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

			termPt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Term").Bounds)
			outPt := segCenter(outsideEl.LayoutBounds())

			// Open menu via radio click, then press radio (closes menu via outside-press & arms suppressNextRadioOpen)
			// and drag OFF-element to release.
			tt.ClickAt(termPt)
			if !menuOpen.Peek() {
				t.Fatal("menu did not open on initial click")
			}
			tt.Press(termPt, 0)
			if menuOpen.Peek() {
				t.Fatal("menu did not close on outside press over radio")
			}
			if !drainPost {
				armRehover = true
			}
			tt.Release(outPt)

			if !drainPost {
				if !rehoverFired {
					t.Fatal("pre-Post rehover hook did not fire")
				}
			} else {
				tt.Key(0, ui.KeySpace)
			}

			if !menuOpen.Peek() {
				t.Fatalf("aborted off-element release swallowed subsequent menu reopen (%s)", name)
			}
		})
	}
}

func TestSegmentedSameIDRenderMenuClosureSwap(t *testing.T) {
	selected := ui.NewSignal("term")
	menuOpen := ui.NewSignal(false)
	var hits []string

	makeOpts := func(receiver, itemLabel string) []segmented.SegmentOption {
		return []segmented.SegmentOption{
			{ID: "chat", Label: "Chat"},
			{
				ID:        "term",
				Label:     "Terminal",
				MenuOpen:  menuOpen,
				MenuLabel: "Terminal menu",
				RenderMenu: func(parts *ui.MenuParts) {
					parts.Popup(func(panel ui.Element) {
						panel.Style(testMenuPanelStyle(160)).Label("Terminal menu")
						parts.Item().Style(testMenuItemStyle()).Label(itemLabel).OnClick(func() {
							hits = append(hits, receiver)
							menuOpen.Set(false)
						}).Children(func() { ui.Text(itemLabel) })
					}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 4})
				},
			},
		}
	}

	optsSig := ui.NewSignalFunc(makeOpts("receiver-A", "Run A"), nil)

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12)).Children(func() {
			segmented.Segmented(selected, optsSig, segmented.Options{
				Label: prop.Str("ClosureSwap"),
				Size:  button.Compact,
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	// Focus the menu radio before swapping while closed; focus must survive swap!
	tt.MustFocus("Terminal")
	if !tt.Focused("Terminal") {
		t.Fatal("expected focus on Terminal radio")
	}

	// 1. Swap RenderMenu while CLOSED (same ID, same MenuOpen signal, same Size).
	optsSig.Set(makeOpts("receiver-B", "Run B"))
	tt.Frame()
	if !tt.Focused("Terminal") {
		t.Fatal("swapping RenderMenu while closed remounted radio and dropped focus")
	}

	// Open menu: must display fresh item "Run B" and invoke receiver-B (NOT receiver-A).
	tt.MustClick("Terminal menu")
	if !menuOpen.Peek() {
		t.Fatal("menu did not open after closed RenderMenu swap")
	}
	if !tt.HasText("Run B") || tt.HasText("Run A") {
		t.Fatalf("closed swap showed stale menu items: texts=%v", tt.Texts())
	}

	// 2. Swap RenderMenu while OPEN (same ID, same MenuOpen signal, same Size).
	optsSig.Set(makeOpts("receiver-C", "Run C"))
	tt.Frame()
	if !menuOpen.Peek() {
		t.Fatal("menu closed unexpectedly during open RenderMenu swap")
	}
	if !tt.HasText("Run C") || tt.HasText("Run B") {
		t.Fatalf("open swap did not refresh live menu items: texts=%v", tt.Texts())
	}

	tt.MustClick("Run C")
	if len(hits) != 1 || hits[0] != "receiver-C" {
		t.Fatalf("menu callback hits = %v, want [receiver-C]", hits)
	}
}

func TestSegmentedInPlaceOptionSliceMutationUpdatesIndexAndOrder(t *testing.T) {
	t.Run("signal-with-nil-equal-in-place-mutation", func(t *testing.T) {
		backing := []segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}
		optsSig := ui.NewSignalFunc(backing, nil)
		selected := ui.NewSignal("a")

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, optsSig, segmented.Options{
					Label: prop.Str("InPlaceSig"),
				})
			})
		}, testkit.WithSize(400, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		// Mutate ID, label, and swap order IN-PLACE on the exact same backing array.
		backing[1].ID = "delta"
		backing[1].Label = "Delta"
		backing[0], backing[2] = backing[2], backing[0]
		optsSig.Set(backing)
		tt.Frame()

		// Accessible names must reflect new order & labels: [Gamma, Delta, Alpha].
		gamma := tt.MustAccessByRole(ui.RoleRadio, "Gamma")
		delta := tt.MustAccessByRole(ui.RoleRadio, "Delta")
		alpha := tt.MustAccessByRole(ui.RoleRadio, "Alpha")
		if !(gamma.Bounds.X < delta.Bounds.X && delta.Bounds.X < alpha.Bounds.X) {
			t.Fatalf("order did not update after in-place swap: gamma=%v delta=%v alpha=%v",
				gamma.Bounds, delta.Bounds, alpha.Bounds)
		}

		// Clicking Delta must write the new ID "delta" (not stale "b").
		tt.MustClick("Delta")
		if selected.Peek() != "delta" {
			t.Fatalf("click after in-place mutation selected %q, want %q", selected.Peek(), "delta")
		}

		// Arrow Left from Delta moves to Gamma ("c"); Arrow Right twice moves to Alpha ("a").
		tt.Key(0, ui.KeyLeft)
		if selected.Peek() != "c" {
			t.Fatalf("KeyLeft after in-place mutation selected %q, want %q", selected.Peek(), "c")
		}
		tt.Key(0, ui.KeyRight)
		if selected.Peek() != "delta" {
			t.Fatalf("KeyRight #1 after in-place mutation selected %q, want %q", selected.Peek(), "delta")
		}
		tt.Key(0, ui.KeyRight)
		if selected.Peek() != "a" {
			t.Fatalf("KeyRight #2 after in-place mutation selected %q, want %q", selected.Peek(), "a")
		}
	})

	t.Run("getter-returning-same-mutated-backing-slice", func(t *testing.T) {
		backing := []segmented.SegmentOption{
			{ID: "one", Label: "One"},
			{ID: "two", Label: "Two"},
		}
		ver := ui.NewSignal(0)
		selected := ui.NewSignal("one")

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				segmented.Segmented(selected, func() []segmented.SegmentOption {
					_ = ver.Get()
					return backing
				}, segmented.Options{
					Label: prop.Str("InPlaceGetter"),
				})
			})
		}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		backing[1].ID = "renamed"
		backing[1].Label = "Renamed"
		backing[0], backing[1] = backing[1], backing[0]
		ver.Set(1)
		tt.Frame()

		renamed := tt.MustAccessByRole(ui.RoleRadio, "Renamed")
		one := tt.MustAccessByRole(ui.RoleRadio, "One")
		if renamed.Bounds.X >= one.Bounds.X {
			t.Fatalf("getter order did not update: renamed=%v one=%v", renamed.Bounds, one.Bounds)
		}
		tt.MustClick("Renamed")
		if selected.Peek() != "renamed" {
			t.Fatalf("click after getter in-place mutation selected %q, want %q", selected.Peek(), "renamed")
		}
	})
}

func TestSegmentedThumbMidFlightResizeAndReorderSnap(t *testing.T) {
	t.Run("mid-flight-resize-snaps-thumb-and-stops-springs", func(t *testing.T) {
		selected := ui.NewSignal("a")
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				segmented.Segmented(selected, []segmented.SegmentOption{
					{ID: "a", Label: "Day"},
					{ID: "b", Label: "Week"},
					{ID: "c", Label: "Month"},
				}, segmented.Options{
					Label: prop.Str("Motion"),
					Block: true,
				})
			})
		}, testkit.WithSize(520, 140))

		tt.MustClick("Month")
		tt.Advance(60 * time.Millisecond)
		if !tt.Animating() && !tt.FrameRequested() {
			t.Fatal("expected thumb glide to be mid-flight at 60ms")
		}

		// Resize container mid-flight: thumb must snap immediately to Month's new rect
		// and stop all 4 springs without trailing stale-target frames.
		tt.Resize(280, 140)
		monthBox := radioMotionBounds(t, tt, "Month")
		gotCenter := segmentedFaceCenter(t, tt)
		wantCenter := float64(monthBox.X + monthBox.W/2)
		if math.Abs(gotCenter-wantCenter) > 2 {
			t.Fatalf("mid-flight resize thumb center = %.1f, want %.1f (bounds=%+v)", gotCenter, wantCenter, monthBox)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("mid-flight resize left animation running: animating=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
		}
	})

	t.Run("mid-flight-reorder-snaps-thumb-and-stops-springs", func(t *testing.T) {
		opts := ui.NewSignalFunc([]segmented.SegmentOption{
			{ID: "a", Label: "Day"},
			{ID: "b", Label: "Week"},
			{ID: "c", Label: "Month"},
		}, nil)
		selected := ui.NewSignal("a")

		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				segmented.Segmented(selected, opts, segmented.Options{
					Label: prop.Str("Motion"),
					Block: true,
				})
			})
		}, testkit.WithSize(480, 140))

		tt.MustClick("Month")
		tt.Advance(60 * time.Millisecond)
		if !tt.Animating() && !tt.FrameRequested() {
			t.Fatal("expected thumb glide to be mid-flight at 60ms")
		}

		// Reorder Month to index 0 mid-flight: thumb must immediately snap to Month's new slot
		// and stop the springs with zero stale frames.
		opts.Set([]segmented.SegmentOption{
			{ID: "c", Label: "Month"},
			{ID: "a", Label: "Day"},
			{ID: "b", Label: "Week"},
		})
		tt.Frame()
		monthBox := radioMotionBounds(t, tt, "Month")
		gotCenter := segmentedFaceCenter(t, tt)
		wantCenter := float64(monthBox.X + monthBox.W/2)
		if math.Abs(gotCenter-wantCenter) > 2 {
			t.Fatalf("mid-flight reorder thumb center = %.1f, want %.1f (bounds=%+v)", gotCenter, wantCenter, monthBox)
		}
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("mid-flight reorder left animation running: animating=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
		}
	})
}

func TestSegmentedListValueConsumerForms(t *testing.T) {
	selected := ui.NewSignal("a")
	baseOpts := []segmented.SegmentOption{
		{ID: "a", Label: "SliceA"},
		{ID: "b", Label: "SliceB"},
	}
	var readerOpts ui.Reader[[]segmented.SegmentOption] = ui.NewSignalFunc([]segmented.SegmentOption{
		{ID: "a", Label: "ReaderA"},
		{ID: "b", Label: "ReaderB"},
	}, nil)
	keySig := ui.NewSignal(1)
	var asyncOpts *ui.Async[[]segmented.SegmentOption]

	tt := testkit.New(t, func() {
		asyncOpts = ui.NewAsync(keySig.Get, func(_ context.Context, _ int) ([]segmented.SegmentOption, error) {
			return []segmented.SegmentOption{
				{ID: "a", Label: "AsyncA"},
				{ID: "b", Label: "AsyncB"},
			}, nil
		})
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			segmented.Segmented(selected, baseOpts, segmented.Options{Label: prop.Str("ExplicitSlice")})
			segmented.Segmented(selected, readerOpts.Get, segmented.Options{Label: prop.Str("ReaderGet")})
			segmented.Segmented(selected, asyncOpts, segmented.Options{Label: prop.Str("AsyncOpts")})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

	// Wait briefly for the in-process async fetch to settle.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleRadio, "AsyncB"); ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	tt.MustAccessByRole(ui.RoleRadio, "SliceB")
	tt.MustAccessByRole(ui.RoleRadio, "ReaderB")
	tt.MustAccessByRole(ui.RoleRadio, "AsyncB")
	tt.MustClick("AsyncB")
	if selected.Peek() != "b" {
		t.Fatalf("clicking Async-backed option selected %q, want %q", selected.Peek(), "b")
	}
}
