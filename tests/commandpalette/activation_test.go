package commandpalette_test

import (
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func optionPoint(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	el, ok := tt.AccessByRole(ui.RoleListItem, label)
	if !ok || el.Offscreen || el.Disabled {
		t.Fatalf("missing available option %q", label)
	}
	return ui.Point{X: el.Bounds.X + el.Bounds.W/2, Y: el.Bounds.Y + el.Bounds.H/2}
}

func TestChooseChecksCurrentProjectionAtDelivery(t *testing.T) {
	for _, change := range []string{"scope", "query", "removed", "disabled", "loading", "owner", "reorder"} {
		t.Run(change, func(t *testing.T) {
			s := commandpalette.NewState()
			s.Open.Set(true)
			next := commandpalette.NewState()
			next.Open.Set(true)
			owner := ui.NewSignal(s)
			items := []commandpalette.Item{{ID: "a", Label: "Alpha", Scope: "one"}, {ID: "b", Label: "Beta", Scope: "two"}}
			var chosen []string
			var update func()
			o := commandpalette.Options{
				Title: prop.Str("Commands"),
				Scopes: func() []commandpalette.Scope {
					return []commandpalette.Scope{{Label: "All"}, {ID: "two", Label: "Second"}}
				},
				OnChoose: func(id string) { chosen = append(chosen, id) },
				Configure: func(p ui.Element) {
					p.ObserveInput(func(ev ui.InputEvent) {
						if update != nil && ev.Kind == ui.InputPointerUp {
							update()
							update = nil
						}
					})
				},
			}
			itemsFn, opts, publish := bindCatalog(&items, &o)
			tt := tester(t, func() {
				ui.DynamicOn(owner.Get, func(st *commandpalette.State) {
					commandpalette.Palette(st, itemsFn, opts)
				})
			}, 680, 540)
			pt := optionPoint(t, tt, "Alpha")
			tt.Press(pt, 0)
			if change == "reorder" {
				items[0], items[1] = items[1], items[0]
				publish()
				tt.Frame()
			} else {
				update = func() {
					switch change {
					case "scope":
						s.Scope.Set("two")
					case "query":
						s.Query.Set("beta")
					case "removed":
						items = items[1:]
					case "disabled":
						items[0].Disabled = true
					case "loading":
						o.Loading = prop.True
					case "owner":
						owner.Set(next)
					}
					publish()
				}
			}
			tt.Release(pt)
			if update != nil || len(chosen) != 0 || !owner.Peek().Open.Peek() {
				t.Fatalf("release after %s chose %v or lost the current panel", change, chosen)
			}
			if change == "loading" {
				o.Loading = prop.False
				publish()
				tt.Frame()
			}
			tt.ClickAt(optionPoint(t, tt, "Beta"))
			if len(chosen) != 1 || chosen[0] != "b" || owner.Peek().Open.Peek() {
				t.Fatalf("next pointer activation = %v", chosen)
			}
		})
	}
}

func TestCapturedReleaseCannotChooseAnotherOption(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var chosen []string
	tt := tester(t, func() {
		commandpalette.Palette(s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, commandpalette.Options{OnChoose: func(id string) { chosen = append(chosen, id) }})
	}, 680, 520)
	for _, button := range []int{1, 2} {
		a, b := optionPoint(t, tt, "Alpha"), optionPoint(t, tt, "Beta")
		tt.PressButton(a, 0, 1)
		tt.PressButton(b, button, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, button)
		if !s.Open.Peek() || len(chosen) > 0 {
			t.Fatalf("button %d redirected a click to %v", button, chosen)
		}
	}
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 1 || chosen[0] != "a" {
		t.Fatalf("next Enter = %v", chosen)
	}
	for range 5 {
		s.Open.Set(true)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
	}
	tt.Advance(time.Second)
	if len(chosen) != 1 || s.Open.Peek() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("dismissed palette replayed or stayed busy, choices=%v timers=%d", chosen, tt.Timers())
	}
}

func TestEditorTakesNavigationBeforeWindowShortcut(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var calls, global int
	tt := tester(t, func() {
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeyDown, ui.KeyTab} {
			ui.Shortcut(0, key, func() { global++ })
		}
		commandpalette.Palette(s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, commandpalette.Options{
			OnChoose: func(id string) {
				if id != "b" {
					t.Errorf("Enter got %q", id)
				}
				calls++
				s.Open.Set(true)
			},
			OnSearch: func(string) { calls++ },
		})
	}, 680, 520)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if calls != 1 || global != 0 || !s.Open.Peek() {
		t.Fatalf("reopen dispatched calls=%d shortcuts=%d", calls, global)
	}
	tt.Key(0, ui.KeyTab)
	if calls != 2 || global != 0 || s.Open.Peek() {
		t.Fatalf("handoff dispatched calls=%d shortcuts=%d", calls, global)
	}
	tt.Key(0, ui.KeyDown)
	if global != 1 {
		t.Fatalf("host shortcut failed after dismissal, got %d", global)
	}
}

func TestPaletteChainedDisableAndTransform(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	disabled := ui.NewSignal(false)
	var count int
	tt := tester(t, func() {
		commandpalette.Palette(s, []commandpalette.Item{{ID: "a", Label: "Action"}}, commandpalette.Options{
			Configure: func(panel ui.Element) { panel.Style(st.Scale(.87), st.X(9)) },
			OnChoose:  func(string) { count++ },
		}).Disabled(disabled)
	}, 640, 480)
	pt := optionPoint(t, tt, "Action")
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Frame()
	tt.Release(pt)
	if s.Open.Peek() || count != 0 {
		t.Fatalf("disabled release chose %d or retained the dialog", count)
	}
	disabled.Set(false)
	tt.Frame()
	s.Open.Set(true)
	tt.Frame()
	tt.ClickAt(optionPoint(t, tt, "Action"))
	if count != 1 || s.Open.Peek() {
		t.Fatalf("transformed option chose %d", count)
	}
}

func TestReopeningAfterEnterRetiresHeldPrimaryPress(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var chosen []string
	tt := tester(t, func() {
		commandpalette.Palette(s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, commandpalette.Options{
			OnChoose: func(id string) { chosen = append(chosen, id); s.Open.Set(true) },
		})
	}, 640, 520)
	point := optionPoint(t, tt, "Beta")
	tt.Press(point, 0)
	tt.Key(0, ui.KeyEnter)
	tt.Release(point)
	if len(chosen) != 1 || chosen[0] != "a" {
		t.Fatalf("old press was replayed across reopening, got %v", chosen)
	}
	tt.ClickAt(optionPoint(t, tt, "Beta"))
	if len(chosen) != 2 || chosen[1] != "b" {
		t.Fatalf("fresh press was suppressed, got %v", chosen)
	}
}

func TestPaletteDisabledContract(t *testing.T) {
	items := []commandpalette.Item{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	var (
		state *commandpalette.State
		fires int
	)
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			state = commandpalette.NewState()
			return ui.Column().Children(func() {
				ui.Button("Open Palette").OnClick(func() { state.Open.Set(true) })
				commandpalette.Palette(state, items, commandpalette.Options{
					Title:    prop.Str("Commands"),
					OnChoose: func(string) { fires++ },
				})
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			state.Open.Set(true)
			h.SettleFrames(2)
			if state.Open.Peek() {
				t.Fatal("disabled palette stayed open after programmatic Open.Set(true)")
			}
		},
		Trigger: func(h *testkit.Harness) {
			if btn, ok := h.AccessByRole(ui.RoleButton, "Open Palette"); ok {
				h.ClickAt(testkit.AccessCenter(btn))
				h.SettleFrames(1)
			}
			if state.Open.Peek() {
				h.Key(0, ui.KeyEnter)
				h.SettleFrames(1)
			}
		},
		Fires: func() int { return fires },
	})
}

func TestPaletteFrame1StaysOpenWhenSizeRegisteredBeforeInView(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	tt := tester(t, func() {
		early := ui.Box().Style(st.Size(16, 16))
		_ = early.Size()
		commandpalette.Palette(s, []commandpalette.Item{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, commandpalette.Options{
			Title: prop.Str("Commands"),
		})
	}, 640, 480)
	tt.Frame()
	tt.Frame()
	if !s.Open.Peek() || !tt.HasText("Alpha") {
		t.Fatalf("Palette closed prematurely on Frame 1 when Size registered before InView: open=%v texts=%v", s.Open.Peek(), tt.Texts())
	}
}

func TestReopenedPaletteIgnoresHeldActivation(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeyTab} {
		s := commandpalette.NewState()
		s.Open.Set(true)
		var calls []string
		reopen := func(v string) {
			calls = append(calls, v)
			s.Open.Set(true)
		}
		tt := tester(t, func() {
			commandpalette.Palette(s, []commandpalette.Item{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, commandpalette.Options{OnChoose: reopen, OnSearch: reopen})
		}, 680, 540)
		tt.Key(0, ui.KeyDown)
		tt.KeyPress(0, key)
		tt.KeyRepeat(0, key)
		tt.KeyRelease(0, key)
		if len(calls) != 1 || key == ui.KeyEnter && calls[0] != "b" {
			t.Errorf("key %v invoked %q", key, calls)
		}
	}
}

func TestPalettePendingKeys(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var source *ui.AsyncSource[[]commandpalette.Item]
	var chosen string
	tt := tester(t, func() {
		items, src := ui.NewAsyncSource[[]commandpalette.Item]()
		source = src
		commandpalette.Palette(s, items, commandpalette.Options{OnChoose: func(id string) { chosen = id }})
	}, 680, 540)
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnter} {
		func() {
			defer func() {
				if failure := recover(); failure != nil {
					t.Errorf("pending command key %v panicked: %v", key, failure)
				}
			}()
			tt.Key(0, key)
		}()
	}
	if !s.Open.Peek() || chosen != "" {
		t.Fatal("activated a pending command")
	}
	source.Resolve([]commandpalette.Item{{ID: "run", Label: "Run"}})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen != "run" {
		t.Fatal("resolved command did not activate")
	}
}

func TestPaletteAsyncPendingAfterResolveBlocksStaleEnter(t *testing.T) {
	for _, tc := range []struct {
		name         string
		hostFiltered bool
		switchScope  bool
	}{
		{name: "local_query_pending"},
		{name: "host_filtered_query_pending", hostFiltered: true},
		{name: "scope_switch_pending", switchScope: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := commandpalette.NewState()
			s.Open.Set(true)
			var chosen []string
			var initialSrc, nextSrc *ui.AsyncSource[[]commandpalette.Item]
			var initialItems, nextItems ui.Reader[[]commandpalette.Item]

			opts := commandpalette.Options{
				Title:    prop.Str("Commands"),
				OnChoose: func(id string) { chosen = append(chosen, id) },
			}
			if tc.hostFiltered {
				opts.HostFiltered = prop.True
			}
			if tc.switchScope {
				s.Scope.Set("files")
				opts.Scopes = func() []commandpalette.Scope {
					return []commandpalette.Scope{
						{ID: "files", Label: "Files"},
						{ID: "symbols", Label: "Symbols"},
					}
				}
			}

			tt := tester(t, func() {
				initialItems, initialSrc = ui.NewAsyncSource[[]commandpalette.Item]()
				nextItems, nextSrc = ui.NewAsyncSource[[]commandpalette.Item]()
				items := func() []commandpalette.Item {
					if tc.switchScope {
						if s.Scope.Get() == "symbols" {
							return nextItems.Get()
						}
						return initialItems.Get()
					}
					if s.Query.Get() != "" {
						return nextItems.Get()
					}
					return initialItems.Get()
				}
				commandpalette.Palette(s, items, opts)
			}, 680, 540)

			initialSrc.Resolve([]commandpalette.Item{
				{ID: "alpha", Label: "Alpha", Scope: "files"},
			})
			tt.Frame()
			if !tt.HasText("Alpha") {
				t.Fatalf("initial resolved item missing: texts=%v", tt.Texts())
			}

			// Transition to a pending query or scope after the first resolution.
			if tc.switchScope {
				tab, ok := tt.AccessByRole(ui.RoleTab, "Symbols")
				if !ok {
					t.Fatal("missing Symbols scope tab")
				}
				tt.ClickAt(testkit.AccessCenter(tab))
				tt.Frame()
			} else {
				tt.Type("zzz")
				tt.Frame()
			}

			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if len(chosen) != 0 || !s.Open.Peek() {
				t.Fatalf("stale command invoked while pending: query=%q scope=%q chosen=%v open=%v",
					s.Query.Peek(), s.Scope.Peek(), chosen, s.Open.Peek())
			}

			// Once the new async source resolves, Enter activates the fresh command.
			nextSrc.Resolve([]commandpalette.Item{
				{ID: "fresh", Label: "Zzz Fresh", Scope: "symbols"},
			})
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if len(chosen) != 1 || chosen[0] != "fresh" || s.Open.Peek() {
				t.Fatalf("resolved command did not activate: chosen=%v open=%v", chosen, s.Open.Peek())
			}
		})
	}
}

func TestPaletteAsyncPendingArrowsPreserveHighlight(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var chosen []string
	var cachedSrc *ui.AsyncSource[[]commandpalette.Item]
	var cachedItems, pendingItems ui.Reader[[]commandpalette.Item]

	tt := tester(t, func() {
		cachedItems, cachedSrc = ui.NewAsyncSource[[]commandpalette.Item]()
		pendingItems, _ = ui.NewAsyncSource[[]commandpalette.Item]()
		items := func() []commandpalette.Item {
			if s.Query.Get() != "" {
				return pendingItems.Get()
			}
			return cachedItems.Get()
		}
		commandpalette.Palette(s, items, commandpalette.Options{
			Title:    prop.Str("Commands"),
			OnChoose: func(id string) { chosen = append(chosen, id) },
		})
	}, 680, 540)

	cachedSrc.Resolve([]commandpalette.Item{
		{ID: "alpha", Label: "Alpha"},
		{ID: "beta", Label: "Beta"},
		{ID: "gamma", Label: "Gamma"},
	})
	tt.Frame()

	// Move highlight to the second item (Beta).
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if beta, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); !ok || !beta.Selected {
		t.Fatalf("expected Beta selected before pending switch, got ok=%v selected=%v", ok, beta.Selected)
	}

	// Switch to an unresolved async query and press Up and Down while pending.
	tt.Type("zzz")
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !s.Open.Peek() || len(chosen) != 0 {
		t.Fatalf("pending navigation dismissed or invoked: open=%v chosen=%v", s.Open.Peek(), chosen)
	}

	// Return to the original cached query: Beta must remain highlighted and Enter must choose Beta.
	s.Query.Set("")
	tt.Frame()
	if beta, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); !ok || !beta.Selected {
		alpha, _ := tt.AccessByRole(ui.RoleListItem, "Alpha")
		t.Fatalf("pending arrows clobbered highlight: betaSelected=%v alphaSelected=%v", beta.Selected, alpha.Selected)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(chosen) != 1 || chosen[0] != "beta" || s.Open.Peek() {
		t.Fatalf("expected Beta chosen after returning to cached query, got chosen=%v open=%v", chosen, s.Open.Peek())
	}
}

func TestFocusedResultEnterFollowsHighlight(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	var calls []string
	h := testkit.NewCanvas(t, func() {
		commandpalette.Palette(s, []commandpalette.Item{
			{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}, {ID: "gamma", Label: "Gamma"},
		}, commandpalette.Options{OnChoose: func(id string) {
			calls = append(calls, id)
			s.Open.Set(true)
		}})
	}, testkit.WithSize(700, 520))
	h.SettleFrames(3)
	h.MustFocus("Alpha")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyDown)
	if !h.MustAccessByRole(ui.RoleListItem, "Gamma").Selected {
		t.Fatal("expected Gamma to be highlighted")
	}
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if len(calls) != 1 || calls[0] != "gamma" {
		t.Fatalf("chosen=%v", calls)
	}

	h.MustFocus("Alpha")
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if len(calls) != 2 || calls[1] != "alpha" {
		t.Fatalf("held Enter on reopened result chose %v", calls)
	}
}

func TestFocusedResultHeldNavigation(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	modified := 0
	h := testkit.NewCanvas(t, func() {
		commandpalette.Palette(s, []commandpalette.Item{
			{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"},
		}, commandpalette.Options{Configure: func(panel ui.Element) {
			panel.OverlayShortcut(ui.Ctrl, ui.KeyEnter, func() { modified++ })
		}})
	}, testkit.WithSize(680, 540))
	h.SettleFrames(3)
	h.MustFocus("Alpha")
	h.KeyPress(ui.Ctrl, ui.KeyEnter)
	h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
	h.KeyRelease(ui.Ctrl, ui.KeyEnter)
	if modified != 2 {
		t.Errorf("modified Enter delivered %d times", modified)
	}
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyUp} {
		h.MustFocus("Alpha")
		h.KeyPress(0, key)
		first, second := "Beta", "Gamma"
		if key == ui.KeyUp {
			first, second = second, first
		}
		if !h.MustAccessByRole(ui.RoleListItem, first).Selected {
			t.Fatalf("first press missed %s", first)
		}
		h.KeyRepeat(0, key)
		if !h.MustAccessByRole(ui.RoleListItem, second).Selected {
			t.Fatalf("repeat missed %s", second)
		}
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if !h.MustAccessByRole(ui.RoleListItem, "Alpha").Selected {
			t.Fatal("repeat did not wrap")
		}
	}
}
