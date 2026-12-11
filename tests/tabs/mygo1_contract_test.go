package tabs_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestTabsPluckedAndDragSettleArePurePaint(t *testing.T) {
	t.Run("plucked oscillation pure paint", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Architecture and Release Notes"},
			}, tabs.Options{Variant: tabs.Plucked})
		}, testkit.WithSize(520, 140))
		h.Advance(20 * time.Millisecond)

		bTab, ok := h.AccessByRole(ui.RoleTab, "Architecture and Release Notes")
		if !ok {
			t.Fatal("missing tab")
		}
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.4, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(32 * time.Millisecond)
		if !framePending(h) {
			t.Fatal("expected active plucked animation")
		}

		before := h.Stats()
		h.Advance(240 * time.Millisecond)
		after := h.Stats()
		if after.Frames <= before.Frames {
			t.Fatal("expected paint frames during plucked oscillation")
		}
		if after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("plucked frames were not pure-paint: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
		}
	})

	t.Run("drag settle pure paint", func(t *testing.T) {
		selected := ui.NewSignal("a")
		order := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
		h := testkit.New(t, func() {
			tabs.Tabs(selected, func() []tabs.Item {
				cur := order.Get()
				out := make([]tabs.Item, len(cur))
				for i, id := range cur {
					out[i] = tabs.Item{ID: id, Label: "Tab " + id}
				}
				return out
			}, tabs.Options{
				Variant: tabs.Deck,
				OnReorder: func(id string, to int) {
					cur := order.Peek()
					order.Set(moveSliceItem(cur, indexOfString(cur, id), to))
				},
			})
		}, testkit.WithSize(520, 140))

		ax, ay, _ := tabCenter(t, h, "Tab a")
		_, _, cRect := tabCenter(t, h, "Tab c")
		h.Press(pt(ax, ay), 0)
		h.MoveTo(pt(cRect.X+cRect.W-6, ay))
		h.Release(pt(cRect.X+cRect.W-6, ay))
		// Step past the seed frame so the settle spring is actively ticking.
		h.Frame()

		before := h.Stats()
		h.Advance(120 * time.Millisecond)
		after := h.Stats()
		if after.Made != before.Made || after.Measured != before.Measured {
			t.Fatalf("drag settle frames were not pure-paint: made=%d measured=%d", after.Made-before.Made, after.Measured-before.Measured)
		}
		h.Advance(time.Second)
		if framePending(h) {
			t.Fatal("drag settle did not come to rest")
		}
	})
}

func TestTabsPluckedWindowInactiveAndOffscreenCutoffs(t *testing.T) {
	t.Run("window inactive cuts off plucked timers", func(t *testing.T) {
		selected := ui.NewSignal("a")
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Long Tab Label"},
			}, tabs.Options{Variant: tabs.Plucked})
		}, testkit.WithSize(460, 140))
		h.Advance(20 * time.Millisecond)
		baselineTimers := h.Timers()

		bTab, _ := h.AccessByRole(ui.RoleTab, "Long Tab Label")
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(32 * time.Millisecond)
		if !framePending(h) {
			t.Fatal("expected active plucked animation")
		}
		h.SetWindowActive(false)
		h.Frame()
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)
	})

	t.Run("scrolled offscreen cuts off plucked timers", func(t *testing.T) {
		selected := ui.NewSignal("a")
		outer := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Long Tab Label"},
				}, tabs.Options{Variant: tabs.Plucked})
				ui.Box().Style(s.Height(900))
			})
		}, testkit.WithSize(460, 180))
		h.Advance(20 * time.Millisecond)
		baselineTimers := h.Timers()

		bTab, _ := h.AccessByRole(ui.RoleTab, "Long Tab Label")
		h.MoveTo(pt(bTab.Bounds.X+bTab.Bounds.W*0.5, bTab.Bounds.Y+bTab.Bounds.H*0.4))
		h.Advance(32 * time.Millisecond)
		if !framePending(h) {
			t.Fatal("expected active plucked animation")
		}
		outer.ScrollTo(0, 600)
		h.Frame()
		h.Frame()
		assertZeroComponentTimersAndIdle(t, h, baselineTimers)
	})
}

func TestTabsDragCancelOnSecondaryPressFocusLossAndOwnerSwap(t *testing.T) {
	for _, reorderable := range []bool{true, false} {
		name := "secondary press with primary released first while secondary held"
		if !reorderable {
			name += " (no reorder)"
		}
		t.Run(name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			order := ui.NewSignalFunc([]string{"a", "b", "c"}, slices.Equal)
			selects := 0
			reorders := 0
			opts := tabs.Options{
				Variant:      tabs.Deck,
				ReduceMotion: true,
				OnSelect:     func(string) { selects++ },
			}
			if reorderable {
				opts.OnReorder = func(string, int) { reorders++ }
			}
			h := testkit.New(t, func() {
				tabs.Tabs(selected, func() []tabs.Item {
					cur := order.Get()
					out := make([]tabs.Item, len(cur))
					for i, id := range cur {
						out[i] = tabs.Item{ID: id, Label: "Tab " + id}
					}
					return out
				}, opts)
			}, testkit.WithSize(460, 160))

			ax, ay, _ := tabCenter(t, h, "Tab a")
			cx, cy, _ := tabCenter(t, h, "Tab c")
			// Hold primary on A, press secondary on C (stealing capture), KEEP
			// secondary held while releasing primary on C, then release secondary.
			h.PressButton(pt(ax, ay), 0, 1)
			h.MoveTo(pt(cx, ay))
			h.PressButton(pt(cx, cy), 2, 1)
			h.ReleaseButton(pt(cx, cy), 0)
			h.ReleaseButton(pt(cx, cy), 2)
			h.Advance(200 * time.Millisecond)
			if selected.Peek() != "a" || selects != 0 || reorders != 0 {
				t.Fatalf("secondary capture steal activated/reordered C: selected=%q selects=%d reorders=%d", selected.Peek(), selects, reorders)
			}

			// Subsequent legitimate click on Tab c succeeds cleanly.
			h.ClickAt(pt(cx, cy))
			h.Frame()
			if selected.Peek() != "c" || selects != 1 || reorders != 0 {
				t.Fatalf("valid click after blocked steal failed: selected=%q selects=%d reorders=%d", selected.Peek(), selects, reorders)
			}
		})
	}

	t.Run("focus loss cancels active drag", func(t *testing.T) {
		selected := ui.NewSignal("a")
		reorders := 0
		var outsideBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Tab a"},
					{ID: "b", Label: "Tab b"},
					{ID: "c", Label: "Tab c"},
				}, tabs.Options{
					Variant:      tabs.Deck,
					ReduceMotion: true,
					OnReorder:    func(string, int) { reorders++ },
				})
				outsideBtn = button.Button("Steal focus", button.Options{
					Style: button.Style{ReduceMotion: true},
				})
			})
		}, testkit.WithSize(460, 200))

		ax, ay, _ := tabCenter(t, h, "Tab a")
		cx, _, _ := tabCenter(t, h, "Tab c")
		h.Press(pt(ax, ay), 0)
		h.MoveTo(pt(cx, ay))
		outsideBtn.Focus()
		h.Frame()
		h.Release(pt(cx, ay))
		h.Advance(200 * time.Millisecond)
		if reorders != 0 {
			t.Fatalf("focus loss did not cancel active drag: reorders=%d", reorders)
		}
	})

	t.Run("owner signal swap cancels drag without overwriting newer host state", func(t *testing.T) {
		selA := ui.NewSignal("a")
		selB := ui.NewSignal("c")
		owner := ui.NewSignal(selA)
		reorders := 0
		h := testkit.New(t, func() {
			tabs.Tabs(nil, []tabs.Item{
				{ID: "a", Label: "Tab a"},
				{ID: "b", Label: "Tab b"},
				{ID: "c", Label: "Tab c"},
			}, tabs.Options{
				Variant:        tabs.Deck,
				ReduceMotion:   true,
				SelectedIDFunc: owner.Get,
				OnReorder:      func(string, int) { reorders++ },
			})
		}, testkit.WithSize(460, 160))

		ax, ay, _ := tabCenter(t, h, "Tab a")
		cx, _, _ := tabCenter(t, h, "Tab c")
		h.Press(pt(ax, ay), 0)
		h.MoveTo(pt(cx, ay))
		owner.Set(selB)
		h.Frame()
		h.Release(pt(cx, ay))
		h.Advance(200 * time.Millisecond)
		if reorders != 0 || selB.Peek() != "c" {
			t.Fatalf("owner swap failed cleanly: reorders=%d selB=%q", reorders, selB.Peek())
		}
	})
}

func TestTabsInPlaceSliceMutationAndSameIDContentClosureSwap(t *testing.T) {
	selected := ui.NewSignal("doc")
	backing := []tabs.Item{
		{ID: "doc", Label: "Draft v1", Content: func() { ui.Text("Body v1") }},
	}
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			_ = ver.Get()
			return backing
		}, tabs.Options{ReduceMotion: true})
	}, testkit.WithSize(400, 160))

	if !h.HasText("Draft v1") || !h.HasText("Body v1") {
		t.Fatalf("initial render missing expected text: %v", h.Texts())
	}

	// Mutate backing slice IN PLACE and swap Content closure for the SAME tab ID.
	backing[0].Label = "Draft v2"
	backing[0].Content = func() { ui.Text("Body v2") }
	ver.Set(1)
	h.Frame()

	if !h.HasText("Draft v2") || !h.HasText("Body v2") || h.HasText("Body v1") {
		t.Fatalf("in-place mutation & same-ID closure swap did not propagate: %v", h.Texts())
	}
}

func TestTabsDynamicThemedAndSymbolicAccent(t *testing.T) {
	selected := ui.NewSignal("a")
	lightTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Theme
	darkTheme := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Theme
	curTheme := ui.NewSignal(lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(curTheme).Children(func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Overview"},
				{ID: "b", Label: "Details"},
			}, tabs.Options{
				Variant: tabs.Plucked,
				Accent:  s.Palette.Accent,
			})
		})
	}, testkit.WithSize(400, 160), testkit.WithoutTheme())
	h.Advance(30 * time.Millisecond)
	imgLight := h.Image()

	curTheme.Set(darkTheme)
	h.Frame()
	h.Advance(30 * time.Millisecond)
	imgDark := h.Image()

	tab, ok := h.AccessByRole(ui.RoleTab, "Overview")
	if !ok {
		t.Fatal("missing Overview tab")
	}
	cx := int(tab.Bounds.X + tab.Bounds.W/2)
	restY := int(tab.Bounds.Y + tab.Bounds.H)
	if !hasColorNearY(imgLight, cx, restY-1, restY+1, tabPixel(lightTheme.Resolve(s.Palette.Accent))) {
		t.Fatalf("light dynamic themed symbolic accent not painted")
	}
	if !hasColorNearY(imgDark, cx, restY-1, restY+1, tabPixel(darkTheme.Resolve(s.Palette.Accent))) {
		t.Fatalf("dark dynamic themed symbolic accent not painted")
	}
}

func TestTabsCallerChainedDisabledAndStaticNilInputs(t *testing.T) {
	t.Run("caller chained disabled preserved", func(t *testing.T) {
		selected := ui.NewSignal("a")
		dis := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tabs.Tabs(selected, []tabs.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, tabs.Options{ReduceMotion: true}).Disabled(dis)
		}, testkit.WithSize(360, 140))

		dis.Set(true)
		h.Frame()
		_ = h.Click("Beta")
		if selected.Peek() != "a" {
			t.Fatalf("caller-chained Disabled(true) still allowed selection change: %q", selected.Peek())
		}
		dis.Set(false)
		h.Frame()
		if err := h.Click("Beta"); err != nil {
			t.Fatal(err)
		}
		if selected.Peek() != "b" {
			t.Fatalf("re-enabling caller-chained Disabled did not allow selection: %q", selected.Peek())
		}
	})

	t.Run("nil typed-nil and constant closures produce zero static effects", func(t *testing.T) {
		var nilSig *ui.Signal[[]tabs.Item]
		h := testkit.New(t, func() {
			tabs.Tabs(nil, nilSig, tabs.Options{
				LabelFunc:        func() string { return "Static" },
				VariantFunc:      func() tabs.Variant { return tabs.Deck },
				OverflowFunc:     func() tabs.TabOverflowMode { return tabs.TabOverflowCompress },
				CompactFunc:      func() bool { return true },
				DisabledFunc:     func() bool { return false },
				ReduceMotionFunc: func() bool { return true },
			})
		}, testkit.WithSize(320, 120))
		h.Frame()
	})
}

func TestTabSearchIMEPreeditDoesNotSubmitOrDismiss(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"Enter", ui.KeyEnter},
		{"Escape", ui.KeyEscape},
		{"Down", ui.KeyDown},
		{"Up", ui.KeyUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal("a")
			activations := 0
			var winCtx *ui.Context
			h := testkit.New(t, func() {
				winCtx = ui.Current()
				tabs.Tabs(selected, []tabs.Item{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
					{ID: "c", Label: "Gamma"},
				}, tabs.Options{
					Overflow:     tabs.TabOverflowCompress,
					ReduceMotion: true,
					OnSelect:     func(string) { activations++ },
					Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
				})
			}, testkit.WithSize(560, 360))
			_ = ui.Untrack(winCtx.KeysDown)
			h.SetLocale("en")
			h.Frame()

			trigger, ok := h.AccessByRole(ui.RoleButton, "Search tabs")
			if !ok {
				t.Fatal("missing Search tabs trigger")
			}
			clickAccess(h, trigger)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); !ok {
				t.Fatal("search popover did not open")
			}

			// Direct KeyPress bypasses Tester.Key preedit filtering so the key
			// genuinely enters the engine and TabSearch's own IME guards;
			// winCtx.KeyDown proves arrival.
			h.Compose("be", 2)
			h.KeyPress(0, tc.key)
			if !ui.Untrack(func() bool { return winCtx.KeyDown(tc.key) }) {
				t.Fatalf("key %v did not enter engine during active composition", tc.key)
			}
			h.KeyRelease(0, tc.key)
			if ui.Untrack(func() bool { return winCtx.KeyDown(tc.key) }) {
				t.Fatalf("key %v remained down after KeyRelease", tc.key)
			}
			h.Frame()
			if activations != 0 || selected.Peek() != "a" {
				t.Fatalf("%s mid-IME-preedit submitted search: selected=%q activations=%d", tc.name, selected.Peek(), activations)
			}
			if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); !ok {
				t.Fatalf("%s mid-IME-preedit dismissed search popover", tc.name)
			}

			// Commit preedit text and confirm the very first key after commit works.
			h.Type("Beta")
			h.Frame()
			if tc.key == ui.KeyEscape {
				h.KeyPress(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); !ok {
					t.Fatal("first Escape after commit closed popover instead of clearing query")
				}
				h.KeyPress(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
					t.Fatal("second Escape after commit did not close popover")
				}
				return
			}
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			h.Frame()
			if selected.Peek() != "b" || activations != 1 {
				t.Fatalf("first Enter after commit did not select Beta: selected=%q activations=%d", selected.Peek(), activations)
			}
		})
	}
}
