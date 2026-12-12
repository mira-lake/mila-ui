package filter_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type conditionHost struct {
	state    *ui.Signal[*filter.State]
	scope    *ui.Signal[string]
	revision *ui.Signal[uint64]
	values   *ui.Signal[[]filter.Condition]
	changes  int
}

func newConditionHost(t *testing.T, style filter.MenuStyle) (*conditionHost, *testkit.Harness) {
	t.Helper()
	host := &conditionHost{
		state:    ui.NewSignal(new(filter.State)),
		scope:    ui.NewSignal("first"),
		revision: ui.NewSignal[uint64](0),
		values:   ui.NewSignalFunc([]filter.Condition{{ID: "same", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil),
	}
	fs := fields()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			filter.Editor(nil, host.values, fs, filter.Options{
				StateFunc:    host.state.Get,
				MenuStyle:    style,
				ScopeFunc:    host.scope.Get,
				RevisionFunc: host.revision.Get,
				OnChange:     func(next []filter.Condition) { host.values.Set(next); host.changes++ },
			})
		})
	}, testkit.WithSize(1000, 550))
	h.SetLocale("en")
	return host, h
}

func (ch *conditionHost) update(h *testkit.Harness, change string) {
	switch change {
	case "state":
		ch.state.Set(new(filter.State))
	case "state round trip":
		original := ch.state.Peek()
		ch.state.Set(new(filter.State))
		h.Frame()
		ch.state.Set(original)
	case "scope", "reopen":
		ch.scope.Set("second")
	case "scope round trip":
		ch.scope.Set("second")
		h.Frame()
		ch.scope.Set("first")
	case "revision":
		ch.revision.Set(ch.revision.Peek() + 1)
	case "values":
		cur := ch.values.Peek()
		cur[0].Values[0] = "p2" // Same option label and button bounds.
		ch.values.Notify()
	case "equal snapshot":
		cur := slices.Clone(ch.values.Peek())
		cur[0].Values = slices.Clone(cur[0].Values)
		ch.values.Set(cur)
	}
	h.Frame()
}

func TestDestructivePressStaysWithConditionSource(t *testing.T) {
	for _, name := range []string{"Clear all", "Remove Project: Atlas"} {
		for _, change := range []string{"state", "state round trip", "scope", "scope round trip", "revision", "values", "equal snapshot"} {
			t.Run(name+"/"+change, func(t *testing.T) {
				host, h := newConditionHost(t, filter.ClickMenu)
				b := access(t, h.Tester, ui.RoleButton, name).Bounds
				pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				h.Press(pt, 0)
				host.update(h, change)
				got := access(t, h.Tester, ui.RoleButton, name).Bounds
				dx := got.X + got.W/2 - (b.X + b.W/2)
				dy := got.Y + got.H/2 - (b.Y + b.H/2)
				if pt.X < got.X || pt.X > got.X+got.W || pt.Y < got.Y || pt.Y > got.Y+got.H ||
					dx < -1 || dx > 1 || dy < -1 || dy > 1 {
					t.Fatalf("button moved during press: %+v to %+v", b, got)
				}
				h.Release(pt)
				if change != "equal snapshot" {
					if host.changes != 0 || len(host.values.Peek()) != 1 || len(h.Announcements()) != 0 {
						t.Fatalf("old press fired on replacement: %+v, changes=%d", host.values.Peek(), host.changes)
					}
					click(t, h.Tester, ui.RoleButton, name)
				}
				if host.changes != 1 || len(host.values.Peek()) != 0 || !h.Focused("Add filter") {
					t.Fatalf("valid press: %+v, changes=%d, Add focused=%t", host.values.Peek(), host.changes, h.Focused("Add filter"))
				}
			})
		}
	}
}

func TestFilterPressSurvivesUnrelatedKeyButNotOwnerChange(t *testing.T) {
	for _, name := range []string{"Clear all", "Remove Project: Atlas"} {
		t.Run(name, func(t *testing.T) {
			host, h := newConditionHost(t, filter.ClickMenu)
			h.MustFocus(name)
			h.KeyPress(0, ui.KeySpace)
			host.update(h, "scope")
			h.KeyRelease(0, ui.KeySpace)
			if host.changes != 0 || len(host.values.Peek()) != 1 {
				t.Fatalf("Space changed a replacement source: changes=%d", host.changes)
			}
			pt := access(t, h.Tester, ui.RoleButton, name).Bounds.Center()
			h.Press(pt, 0)
			host.update(h, "revision")
			h.Key(0, ui.KeyF7)
			h.Release(pt)
			if host.changes != 0 || len(host.values.Peek()) != 1 {
				t.Fatalf("unrelated key allowed a stale press: changes=%d", host.changes)
			}
			h.Press(pt, 0)
			h.Key(0, ui.KeyF7)
			h.Release(pt)
			if host.changes != 1 || len(host.values.Peek()) != 0 {
				t.Fatalf("fresh pointer press after Space: changes=%d", host.changes)
			}
		})
	}
}

func TestMenuPressStaysWithConditionSource(t *testing.T) {
	for _, menu := range menuVariants {
		for _, change := range []string{"scope", "revision", "values", "state", "reopen", "equal snapshot"} {
			t.Run(menu.name+"/"+change, func(t *testing.T) {
				host, h := newConditionHost(t, menu.style)
				click(t, h.Tester, menu.trigger, "Add filter")
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				h.Advance(time.Second)
				b := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
				pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
				h.Press(pt, 0)
				host.update(h, change)
				if change != "equal snapshot" {
					absent(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
				}
				if change == "reopen" {
					for range 4 {
						if h.Focused("Add filter") {
							break
						}
						h.Key(0, ui.KeyTab)
					}
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyHome)
					h.Key(0, ui.KeyRight)
					if got := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds; !got.Contains(pt) {
						t.Fatalf("release at %+v misses reopened item %+v", pt, got)
					}
				}
				h.Release(pt)
				if change == "equal snapshot" {
					cur := host.values.Peek()
					if host.changes != 1 || len(cur) != 1 || cur[0].Values[0] != "p3" {
						t.Fatalf("valid choice: %+v, changes=%d", cur, host.changes)
					}
				} else if host.changes != 0 {
					t.Fatalf("old choice wrote to new source: %+v", host.values.Peek())
				}
			})
		}
	}
}

func TestFilterSecondaryButtonHijackBlocksClearChipAndCascade(t *testing.T) {
	t.Run("clear_all", func(t *testing.T) {
		var st filter.State
		conds := ui.NewSignalFunc([]filter.Condition{
			{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}},
		}, nil)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				filter.Editor(&st, conds, fields(), filter.Options{
					MenuStyle:    filter.ClickMenu,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { changes++; conds.Set(next) },
				})
			})
		}, testkit.WithSize(900, 400))
		h.SetLocale("en")

		rmBtn := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
		clearBtn := access(t, h.Tester, ui.RoleButton, "Clear all")
		h.PressButton(rmBtn.Bounds.Center(), 0, 1)
		h.PressButton(clearBtn.Bounds.Center(), 1, 1)
		h.ReleaseButton(clearBtn.Bounds.Center(), 0)
		h.ReleaseButton(clearBtn.Bounds.Center(), 1)
		if changes != 0 || len(conds.Peek()) != 1 {
			t.Fatalf("secondary hijack triggered Clear all: changes=%d conds=%+v", changes, conds.Peek())
		}

		// Normal primary click still clears cleanly.
		h.ClickAt(clearBtn.Bounds.Center())
		if changes != 1 || len(conds.Peek()) != 0 {
			t.Fatalf("normal click on Clear all after hijack failed: changes=%d conds=%+v", changes, conds.Peek())
		}
		// Keyboard Enter on Clear all also works.
		conds.Set([]filter.Condition{{ID: "c2", Field: "project", Operator: "eq", Values: []string{"p1"}}})
		h.Frame()
		if err := h.Focus("Clear all"); err != nil {
			t.Fatalf("focus Clear all: %v", err)
		}
		h.Key(0, ui.KeyEnter)
		if changes != 2 || len(conds.Peek()) != 0 {
			t.Fatalf("Enter on Clear all after hijack failed: changes=%d conds=%+v", changes, conds.Peek())
		}
	})

	t.Run("chip_remove", func(t *testing.T) {
		var st filter.State
		conds := ui.NewSignalFunc([]filter.Condition{
			{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}},
			{ID: "c2", Field: "status", Operator: "in", Values: []string{"running"}},
		}, nil)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(700)).Children(func() {
				filter.Editor(&st, conds, fields(), filter.Options{
					MenuStyle:    filter.ClickMenu,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { changes++; conds.Set(next) },
				})
			})
		}, testkit.WithSize(900, 400))
		h.SetLocale("en")

		rmA := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
		rmB := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
		h.PressButton(rmA.Bounds.Center(), 0, 1)
		h.PressButton(rmB.Bounds.Center(), 1, 1)
		h.ReleaseButton(rmB.Bounds.Center(), 0)
		h.ReleaseButton(rmB.Bounds.Center(), 1)
		if changes != 0 || len(conds.Peek()) != 2 {
			t.Fatalf("secondary hijack triggered chip remove: changes=%d conds=%+v", changes, conds.Peek())
		}

		// Normal primary click removes chip B (automatically focusing neighbor chip A),
		// and Enter removes remaining chip A.
		h.ClickAt(rmB.Bounds.Center())
		if changes != 1 || len(conds.Peek()) != 1 || conds.Peek()[0].ID != "c1" {
			t.Fatalf("normal click on chip remove after hijack failed: changes=%d conds=%+v", changes, conds.Peek())
		}
		if !h.Focused("Remove Project: Atlas") {
			t.Fatal("removing chip B did not focus remaining chip A remove button")
		}
		h.Key(0, ui.KeyEnter)
		if changes != 2 || len(conds.Peek()) != 0 {
			t.Fatalf("Enter on chip remove after hijack failed: changes=%d conds=%+v", changes, conds.Peek())
		}
	})

	t.Run("cascade_item", func(t *testing.T) {
		var st filter.State
		conds := ui.NewSignalFunc([]filter.Condition(nil), nil)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				filter.Editor(&st, conds, fields(), filter.Options{
					MenuStyle:    filter.CascadingMenu,
					ReduceMotion: true,
					OnChange:     func(next []filter.Condition) { changes++; conds.Set(next) },
				})
			})
		}, testkit.WithSize(1000, 520))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Advance(time.Second)

		optA := access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
		optB := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
		h.PressButton(optA.Bounds.Center(), 0, 1)
		h.PressButton(optB.Bounds.Center(), 1, 1)
		h.ReleaseButton(optB.Bounds.Center(), 0)
		h.ReleaseButton(optB.Bounds.Center(), 1)
		if changes != 0 || len(conds.Peek()) != 0 {
			t.Fatalf("secondary hijack triggered cascade option: changes=%d conds=%+v", changes, conds.Peek())
		}

		// Re-open cascade menu if secondary press dismissed it, then verify normal primary click works.
		if _, ok := h.Tester.AccessByRole(ui.RoleMenuItemRadio, "中文项目"); !ok {
			click(t, h.Tester, ui.RoleMenuButton, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)
		}
		optBAfter := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目")
		h.ClickAt(optBAfter.Bounds.Center())
		if changes != 1 || len(conds.Peek()) != 1 || conds.Peek()[0].Values[0] != "p3" {
			t.Fatalf("normal click on cascade option after hijack failed: changes=%d conds=%+v", changes, conds.Peek())
		}
	})
}

func TestFilterChainedDisabledSurvivesInternalToggle(t *testing.T) {
	var st filter.State
	innerDis := ui.NewSignal(false)
	conds := ui.NewSignalFunc([]filter.Condition{
		{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}},
	}, nil)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			filter.Editor(&st, conds, fields(), filter.Options{
				MenuStyle:    filter.ClickMenu,
				DisabledFunc: innerDis.Get,
				ReduceMotion: true,
				OnChange:     func(next []filter.Condition) { changes++; conds.Set(next) },
			}).Disabled(true)
		})
	}, testkit.WithSize(900, 400))
	h.SetLocale("en")

	innerDis.Set(true)
	h.Frame()
	innerDis.Set(false)
	h.Frame()
	innerDis.Set(true)
	h.Frame()
	innerDis.Set(false)
	h.Frame()

	addBtn := access(t, h.Tester, ui.RoleButton, "Add filter")
	rmBtn := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
	clearBtn := access(t, h.Tester, ui.RoleButton, "Clear all")
	if !addBtn.Disabled || !rmBtn.Disabled || !clearBtn.Disabled {
		t.Fatalf("chained Disabled(true) lost after internal DisabledFunc toggle: add=%v rm=%v clear=%v",
			addBtn.Disabled, rmBtn.Disabled, clearBtn.Disabled)
	}
	h.ClickAt(addBtn.Bounds.Center())
	h.ClickAt(rmBtn.Bounds.Center())
	h.ClickAt(clearBtn.Bounds.Center())
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyDown)
	if changes != 0 || len(conds.Peek()) != 1 {
		t.Fatalf("chained Disabled(true) filter accepted interaction: changes=%d conds=%+v", changes, conds.Peek())
	}
}

func TestFilterSameBatchSourceSwitchDropsStaleRelease(t *testing.T) {
	for _, target := range []string{"clear", "remove", "menu"} {
		t.Run(target, func(t *testing.T) {
			var st filter.State
			scope := ui.NewSignal("source-a")
			rev := ui.NewSignal[uint64](1)
			conds := ui.NewSignalFunc([]filter.Condition{
				{ID: "same-id", Field: "project", Operator: "eq", Values: []string{"p1"}},
			}, nil)
			var callsA, callsB int
			makeHandler := func(dst *int) func([]filter.Condition) {
				return func(next []filter.Condition) {
					*dst++
					conds.Set(next)
				}
			}
			onChange := ui.NewSignalFunc(makeHandler(&callsA), nil)

			var pt ui.Point
			swapped := false
			var h *testkit.Harness
			h = testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyF2, func() {
					swapped = true
					scope.Set("source-b")
					rev.Set(2)
					// Same condition ID and same handler factory as A!
					conds.Set([]filter.Condition{
						{ID: "same-id", Field: "project", Operator: "eq", Values: []string{"p2"}},
					})
					onChange.Set(makeHandler(&callsB))
					// Dispatch pointer release BEFORE this handler's reactive batch flushes Watches.
					h.ReleaseButton(pt, 0)
				})
				ui.Column().Style(s.Width(650)).Children(func() {
					filter.Editor(&st, conds, fields(), filter.Options{
						MenuStyle:    filter.ClickMenu,
						ScopeFunc:    scope.Get,
						RevisionFunc: rev.Get,
						OnChangeFunc: onChange.Get,
						ReduceMotion: true,
					})
				})
			}, testkit.WithSize(1000, 500))
			h.SetLocale("en")

			switch target {
			case "clear":
				pt = access(t, h.Tester, ui.RoleButton, "Clear all").Bounds.Center()
			case "remove":
				pt = access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas").Bounds.Center()
			case "menu":
				click(t, h.Tester, ui.RoleButton, "Add filter")
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyRight)
				pt = access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds.Center()
			}
			h.PressButton(pt, 0, 1)
			h.Key(0, ui.KeyF2)
			if !swapped {
				t.Fatalf("%s: test setup failed to run same-batch swap shortcut", target)
			}
			if callsA != 0 || callsB != 0 {
				t.Fatalf("%s: same-batch source switch fired stale release: callsA=%d callsB=%d conds=%+v",
					target, callsA, callsB, conds.Peek())
			}
			if got := conds.Peek(); len(got) != 1 || got[0].Values[0] != "p2" {
				t.Fatalf("%s: source B conditions mutated: %+v", target, got)
			}
		})
	}
}

func TestFilterThemeProbeCoalescesBounceBeforePostDrain(t *testing.T) {
	var st filter.State
	lightApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	scopedTheme := ui.NewSignal(lightApp.Theme)

	h := testkit.New(t, func() {
		ui.Themed(scopedTheme).Style(s.Size(s.Fill, s.Fill)).Children(func() {
			filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{
				Labels:       filter.Labels{All: "Scoped filters"},
				ReduceMotion: true,
			})
		})
	}, testkit.WithSize(600, 200), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")

	scopedTheme.Set(darkApp.Theme)
	scopedTheme.Set(lightApp.Theme)
	h.Frame()
	h.Frame()

	bar := access(t, h.Tester, ui.RoleGroup, "Scoped filters")
	img := h.Image()
	got := img.RGBAAt(int(bar.Bounds.X+bar.Bounds.W-6), int(bar.Bounds.Y+bar.Bounds.H/2))
	want := lightApp.Tokens().Surface.Base
	if dr := int(got.R) - int(want.R); dr < -4 || dr > 4 {
		t.Fatalf("coalesced filter surface = %+v, want near light %+v", got, want)
	}
}

func TestFilterDeferredBackAndTriggerFocusIgnoreReopenedSession(t *testing.T) {
	t.Run("deferred_back_does_not_hit_reopened_same_field", func(t *testing.T) {
		var st filter.State
		allFields := fields()
		withoutStatus := []filter.Field{allFields[0], allFields[2]}
		fieldsSig := ui.NewSignalFunc(allFields, nil)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				filter.Editor(&st, []filter.Condition(nil), fieldsSig, filter.Options{
					MenuStyle:    filter.ClickMenu,
					ReduceMotion: true,
					OnChange:     func([]filter.Condition) {},
				})
			})
		}, testkit.WithSize(900, 480))
		h.SetLocale("en")

		// Open ClickMenu into "status" values stage.
		click(t, h.Tester, ui.RoleButton, "Add filter")
		click(t, h.Tester, ui.RoleMenuItem, "Run status")
		access(t, h.Tester, ui.RoleMenuItemRadio, "Running")

		// Remove "status" (queuing deferred Back Post), then restore "status"
		// before the Post drains so a fresh session / restored field stays intact.
		fieldsSig.Set(withoutStatus)
		fieldsSig.Set(allFields)
		h.Frame()
		h.Frame()

		// Field was restored before the Post drained: stage must remain on "status" values.
		access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	})

	t.Run("resize_trigger_focus_post_does_not_steal_reopened_menu", func(t *testing.T) {
		var st filter.State
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{
					MenuStyle:    filter.CascadingMenu,
					ReduceMotion: true,
					OnChange:     func([]filter.Condition) {},
				})
			})
		}, testkit.WithSize(960, 480))
		h.SetLocale("en")

		// Open cascading menu at wide width, then shrink below 800 DIP to trigger
		// style switch + deferred focus Post, and reopen the ClickMenu immediately.
		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Resize(680, 480)
		click(t, h.Tester, ui.RoleButton, "Add filter")
		h.Frame()
		h.Frame()

		// Reopened ClickMenu must stay open and keep keyboard focus inside its list.
		access(t, h.Tester, ui.RoleMenuItem, "Project")
		if h.Focused("Add filter") {
			t.Fatal("stale resize focus Post stole focus back to Add filter while reopened menu was open")
		}
	})
}
