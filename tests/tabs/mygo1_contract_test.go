package tabs_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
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
		if !h.MotionPending() {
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
		if h.MotionPending() {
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
		if !h.MotionPending() {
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
			ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(outer).Children(func() {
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
		if !h.MotionPending() {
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
				Variant:  tabs.Deck,
				OnSelect: func(string) { selects++ },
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
			}, testkit.WithSize(460, 160), testkit.WithReduceMotion(true))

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
					Variant:   tabs.Deck,
					OnReorder: func(string, int) { reorders++ },
				})
				outsideBtn = button.Button("Steal focus", button.Options{})
			})
		}, testkit.WithSize(460, 200), testkit.WithReduceMotion(true))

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
}

func TestTabsInPlaceSliceMutationAndReactiveContent(t *testing.T) {
	selected := ui.NewSignal("doc")
	body := ui.NewSignal("Body v1")
	backing := []tabs.Item{
		{ID: "doc", Label: "Draft v1", Content: func() { ui.Text(body) }},
	}
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			_ = ver.Get()
			return backing
		}, tabs.Options{})
	}, testkit.WithSize(400, 160), testkit.WithReduceMotion(true))

	if !h.HasText("Draft v1") || !h.HasText("Body v1") {
		t.Fatalf("initial render missing expected text: %v", h.Texts())
	}

	// Mutate backing slice label in place and update reactive panel content for the same tab ID.
	backing[0].Label = "Draft v2"
	body.Set("Body v2")
	ver.Set(1)
	h.Frame()

	if !h.HasText("Draft v2") || !h.HasText("Body v2") || h.HasText("Body v1") {
		t.Fatalf("in-place mutation & reactive content update did not propagate: %v", h.Texts())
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
			}, tabs.Options{}).Disabled(dis)
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))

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

	t.Run("nil typed-nil and static options mount cleanly", func(t *testing.T) {
		var nilSig *ui.Signal[[]tabs.Item]
		h := testkit.New(t, func() {
			tabs.Tabs(nil, nilSig, tabs.Options{
				Label:    prop.Str("Static"),
				Variant:  tabs.Deck,
				Overflow: tabs.TabOverflowCompress,
				Compact:  true,
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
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
					Overflow: tabs.TabOverflowCompress,
					OnSelect: func(string) { activations++ },
					Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
				})
			}, testkit.WithSize(560, 360), testkit.WithReduceMotion(true))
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

func TestTabsDisabledContractWithAllVariantsAndModes(t *testing.T) {
	cases := []struct {
		name string
		opts func(onSelect func(string), onAdd func()) tabs.Options
	}{
		{
			name: "line_scroll",
			opts: func(onSelect func(string), _ func()) tabs.Options {
				return tabs.Options{Variant: tabs.Line, OnSelect: onSelect}
			},
		},
		{
			name: "deck_compress_compact",
			opts: func(onSelect func(string), onAdd func()) tabs.Options {
				return tabs.Options{
					Variant:  tabs.Deck,
					Overflow: tabs.TabOverflowCompress,
					Compact:  true,
					OnSelect: onSelect,
					OnAdd:    onAdd,
					OnClose:  func(string) {},
				}
			},
		},
		{
			name: "card_search",
			opts: func(onSelect func(string), _ func()) tabs.Options {
				return tabs.Options{
					Variant:  tabs.Card,
					OnSelect: onSelect,
					Search:   &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
				}
			},
		},
		{
			name: "plucked",
			opts: func(onSelect func(string), _ func()) tabs.Options {
				return tabs.Options{Variant: tabs.Plucked, OnSelect: onSelect}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var fires int
			labelVer := ui.NewSignal(0)
			testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
				Build: func() ui.Element {
					selected := ui.NewSignal("a")
					return tabs.Tabs(selected, func() []tabs.Item {
						_ = labelVer.Get()
						return []tabs.Item{
							{ID: "a", Label: "Alpha", Closable: true},
							{ID: "b", Label: "Beta", Closable: true},
						}
					}, tc.opts(func(string) { fires++ }, func() { fires++ }))
				},
				ChurnInternal: func(h *testkit.Harness) {
					labelVer.Set(labelVer.Peek() + 1)
					h.Frame()
				},
				Trigger: func(h *testkit.Harness) {
					if tab, ok := h.AccessByRole(ui.RoleTab, "Beta"); ok {
						h.ClickAt(testkit.AccessCenter(tab))
					}
				},
				Fires: func() int { return fires },
			})
		})
	}
}

func TestTabsCallerRootObserveInputPreserved(t *testing.T) {
	selected := ui.NewSignal("a")
	observed := 0
	h := testkit.New(t, func() {
		tabs.Tabs(selected, []tabs.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, tabs.Options{
			Variant: tabs.Deck,
			Search:  &tabs.TabSearchOptions{Label: prop.Str("Search tabs")},
		}).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				observed++
			}
		})
	}, testkit.WithSize(440, 160), testkit.WithReduceMotion(true))

	bTab := h.MustAccessByRole(ui.RoleTab, "Beta")
	clickAccess(h, bTab)
	h.Frame()
	if selected.Peek() != "b" {
		t.Fatalf("selected = %q, want b", selected.Peek())
	}
	if observed == 0 {
		t.Fatal("caller root ObserveInput was clobbered by Tabs")
	}
}

func TestTabsMountActiveOnlyUsesLatestContentClosureOnFirstMount(t *testing.T) {
	selected := ui.NewSignal("a")
	version := ui.NewSignal("v1")
	aMounts := 0
	bMountedVersion := ""

	h := testkit.New(t, func() {
		tabs.Tabs(selected, func() []tabs.Item {
			ver := version.Get()
			return []tabs.Item{
				{
					ID:    "a",
					Label: "Alpha",
					Content: func() {
						aMounts++
						ui.Text("Alpha " + ver)
					},
				},
				{
					ID:    "b",
					Label: "Beta",
					Content: func() {
						bMountedVersion = ver
						ui.Text("Beta " + ver)
					},
				},
			}
		}, tabs.Options{MountActiveOnly: true})
	}, testkit.WithSize(440, 200), testkit.WithReduceMotion(true))
	h.Frame()

	if aMounts != 1 || bMountedVersion != "" {
		t.Fatalf("initial mount: aMounts=%d bMountedVersion=%q", aMounts, bMountedVersion)
	}

	// Update items with a fresh Content closure for unmounted B while metadata stays identical.
	version.Set("v2")
	h.Frame()
	if aMounts != 1 {
		t.Fatalf("already-mounted panel A remounted when only closure changed: aMounts=%d", aMounts)
	}

	// Selecting B for the first time must invoke its latest Content closure ("v2"), not "v1".
	selected.Set("b")
	h.Frame()
	if bMountedVersion != "v2" || !h.HasText("Beta v2") {
		t.Fatalf("first mount of B called stale closure: version=%q texts=%v", bMountedVersion, h.Texts())
	}
}
