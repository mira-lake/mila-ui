package quotapool_test

import (
	"reflect"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestRailWithoutStateKeepsCallerKey(t *testing.T) {
	var railEl ui.Element
	addSibling := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
			ui.Show(addSibling, func() {
				ui.Box().Style(s.Width(20), s.Height(20))
			})
			railEl = quotapool.Rail(nil, []quotapool.Pool(nil), quotapool.RailOptions{
				Label: prop.Str("Quota rail"),
			}).Key("quota")
		})
	}, testkit.WithSize(250, 200), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	initialID := railEl.ID()
	rail, ok := tt.AccessByRole(ui.RoleGroup, "Quota rail")
	if !ok || rail.Bounds.X != 0 {
		t.Fatalf("rail starts at %g, want no preceding layout item", rail.Bounds.X)
	}
	addSibling.Set(true)
	tt.Frame()
	if railID := railEl.ID(); railID != initialID || !railEl.Valid() || railEl.Bounds().X < 20 {
		t.Fatalf("inserting an unkeyed sibling changed keyed rail identity from %d to %d", initialID, railID)
	}
}

type railFixture struct {
	tt           *testkit.Harness
	state        quotapool.RailState
	pools        []quotapool.Pool
	options      quotapool.RailOptions
	onOpenChange func(string, bool)
	refreshes    []quotapool.Pool
	hidden       *ui.Signal[bool]
	data         *ui.Signal[[]quotapool.Pool]
}

func newRailFixture(t *testing.T, pools ...quotapool.Pool) *railFixture {
	return newRailFixtureWith(t, false, pools...)
}

func newRailFixtureWith(t *testing.T, openOnHover bool, pools ...quotapool.Pool) *railFixture {
	f := &railFixture{pools: pools}
	f.hidden = ui.NewSignal(false)
	f.data = ui.NewSignalFunc(pools, nil)
	f.options.OpenOnHover = openOnHover
	f.options.OnOpenChange = func(id string, pinned bool) {
		if f.onOpenChange != nil {
			f.onOpenChange(id, pinned)
		}
	}
	f.options.OnRefresh = func(p quotapool.Pool) { f.refreshes = append(f.refreshes, p) }
	f.tt = testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(f.hidden).Children(func() {
			quotapool.Rail(&f.state, f.data, f.options)
			ui.Box().Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(680, 500), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	f.tt.SetLocale("en")
	return f
}

func (f *railFixture) click(t *testing.T, label string) {
	t.Helper()
	if err := f.tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func (f *railFixture) enterCard(t *testing.T, label string) {
	t.Helper()
	dialog, ok := f.tt.AccessByRole(ui.RoleDialog, label)
	if !ok {
		t.Fatalf("missing dialog %q, OpenID = %q", label, f.state.OpenID())
	}
	f.tt.MoveTo(ui.Point{X: dialog.Bounds.X + 16, Y: dialog.Bounds.Y + 18})
}

func (f *railFixture) checkRefreshes(t *testing.T, want ...quotapool.Pool) {
	t.Helper()
	if !reflect.DeepEqual(f.refreshes, want) {
		t.Fatalf("OnRefresh got %+v, want %+v", f.refreshes, want)
	}
	f.refreshes = nil
}

func TestRailOpenSourceAcrossUpdates(t *testing.T) {
	for _, source := range []string{"anonymous", "duplicate"} {
		for _, entry := range []string{"click", "hover"} {
			for _, update := range []string{"values", "reserve-alias", "replace", "reopen", "disable", "hide"} {
				t.Run(source+"/"+entry+"/"+update, func(t *testing.T) {
					first := quotapool.Pool{ID: "group", Label: "First"}
					target := quotapool.Pool{Label: "Second", Primary: 24}
					if source == "duplicate" {
						target.ID = first.ID
					}
					f := newRailFixture(t, first, target)
					if entry == "hover" {
						f.click(t, first.Label)
						hoverButton(t, f.tt, target.Label)
						f.checkRefreshes(t, first)
					} else {
						f.click(t, target.Label)
						f.checkRefreshes(t, target)
					}
					f.enterCard(t, target.Label)
					alias := f.state.OpenID()
					current := target
					current.Label, current.Primary = "Updated", 72
					other := quotapool.Pool{ID: alias, Label: "Another", Primary: 15}
					f.pools[1] = current
					want, wantID := current, alias
					wantAuto := entry == "hover"
					if update != "values" {
						f.pools = append(f.pools, other)
						wantID = alias + "#1"
					}
					switch update {
					case "replace":
						f.pools = []quotapool.Pool{first, other}
						wantID = ""
					case "reopen":
						f.data.Set(f.pools)
						f.state.Open(alias)
						want, wantID, wantAuto = other, alias, false
					case "disable":
						f.pools[1].Disabled = true
						wantID = ""
					case "hide":
						f.data.Set(f.pools)
						f.hidden.Set(true)
						wantID = ""
					}
					f.data.Set(f.pools)
					f.tt.Frame()
					f.tt.Advance(240 * time.Millisecond)
					if f.state.OpenID() != wantID {
						t.Fatalf("OpenID = %q, want %q", f.state.OpenID(), wantID)
					}
					if wantID == "" {
						f.checkRefreshes(t)
						if _, ok := f.tt.AccessByRole(ui.RoleDialog, ""); ok {
							t.Fatal("dialog remained after its source became unavailable")
						}
						return
					}
					if _, ok := f.tt.AccessByRole(ui.RoleDialog, want.Label); !ok {
						t.Fatalf("missing dialog %q", want.Label)
					}
					if label := strconv.Itoa(int(want.Primary)) + "%"; !f.tt.HasText(label) {
						t.Fatalf("detail card did not show %q", label)
					}
					if wantAuto {
						f.checkRefreshes(t, want)
					} else {
						f.checkRefreshes(t)
					}
					f.click(t, "Refresh quota")
					f.checkRefreshes(t, want)
				})
			}
		}
	}
}

func TestRailDuplicateFollowsOccurrenceOnReorder(t *testing.T) {
	first := quotapool.Pool{ID: "pair", Label: "First", Primary: 12}
	second := quotapool.Pool{ID: "pair", Label: "Second", Primary: 34}
	f := newRailFixture(t, first, second)
	f.click(t, first.Label)
	hoverButton(t, f.tt, second.Label)
	f.enterCard(t, second.Label)
	alias := f.state.OpenID()
	var changes []string
	f.onOpenChange = func(id string, _ bool) { changes = append(changes, id) }
	f.pools = []quotapool.Pool{{ID: alias, Label: "New"}, second, first}
	f.data.Set(f.pools)
	f.tt.Frame()
	f.enterCard(t, first.Label)
	f.tt.Advance(240 * time.Millisecond)
	if _, ok := f.tt.AccessByRole(ui.RoleDialog, first.Label); !ok || f.state.OpenID() != alias+"#1" {
		t.Fatalf("second occurrence did not follow the reordered data, OpenID = %q", f.state.OpenID())
	}
	if !reflect.DeepEqual(changes, []string{f.state.OpenID()}) {
		t.Fatalf("OnOpenChange = %q, want the new public ID", changes)
	}
	f.checkRefreshes(t, first, first)
}

func TestRailSetOpenOverridesSelection(t *testing.T) {
	f := newRailFixture(t, quotapool.Pool{Label: "First"}, quotapool.Pool{ID: "next", Label: "Next"})
	f.state.SetOpen("pool-0", true)
	f.data.Set(f.pools)
	f.tt.Frame()
	f.enterCard(t, "First")
	f.pools = append(f.pools, quotapool.Pool{ID: "pool-0", Label: "New"})
	f.data.Set(f.pools)
	f.tt.Frame()
	f.enterCard(t, "First")
	f.state.SetOpen("pool-0", true)
	f.data.Set(f.pools)
	f.tt.Frame()
	f.enterCard(t, "New")
	f.checkRefreshes(t)
	f.click(t, "Refresh quota")
	f.checkRefreshes(t, f.pools[2])
	f.state.SetOpen("", false)
	f.data.Set(f.pools)
	f.tt.Frame()
	if _, ok := f.tt.AccessByRole(ui.RoleDialog, ""); ok {
		t.Fatal("clearing OpenID kept a dialog")
	}
}

func TestRailEscapeRestoresSourceAfterUpdate(t *testing.T) {
	for _, update := range []string{"reserve-alias", "replace"} {
		t.Run(update, func(t *testing.T) {
			f := newRailFixture(t, quotapool.Pool{Label: "First"})
			f.click(t, "First")
			f.enterCard(t, "First")
			other := quotapool.Pool{ID: f.state.OpenID(), Label: "New"}
			f.onOpenChange = func(id string, _ bool) {
				if id == "" {
					if update == "reserve-alias" {
						f.pools = append(f.pools, other)
					} else {
						f.pools[0] = other
					}
					f.data.Set(f.pools)
				}
			}
			f.tt.Key(0, ui.KeyEscape)
			if f.state.OpenID() != "" || f.tt.Focused("New") || f.tt.Focused("First") != (update == "reserve-alias") {
				t.Fatalf("after Escape: open=%q, first focused=%t, new focused=%t", f.state.OpenID(), f.tt.Focused("First"), f.tt.Focused("New"))
			}
		})
	}
}

func TestRailHoverDwellAndSuppressionFollowSource(t *testing.T) {
	for _, update := range []string{"reserve-alias", "replace"} {
		t.Run(update, func(t *testing.T) {
			first := quotapool.Pool{Label: "First"}
			other := quotapool.Pool{ID: "pool-0", Label: "New"}
			f := newRailFixtureWith(t, true, first)
			hoverButton(t, f.tt, first.Label)
			f.tt.Advance(120 * time.Millisecond)
			if update == "replace" {
				f.pools[0] = other
			} else {
				f.pools = append(f.pools, other)
			}
			f.data.Set(f.pools)
			f.tt.Frame()
			f.tt.Advance(50 * time.Millisecond)
			if update == "replace" {
				if f.state.OpenID() != "" {
					t.Fatal("replacement inherited the first trigger's hover deadline")
				}
				f.checkRefreshes(t)
				return
			}
			f.checkRefreshes(t, first)
			f.tt.Key(0, ui.KeyEscape)
			f.pools = f.pools[:1]
			f.data.Set(f.pools)
			f.tt.Frame()
			f.tt.Advance(220 * time.Millisecond)
			if f.state.OpenID() != "" {
				t.Fatal("dismissed trigger reopened while still hovered")
			}
			f.checkRefreshes(t)
		})
	}
}

func TestRailCardActionsAfterProgrammaticReopen(t *testing.T) {
	for _, action := range []string{"Refresh quota", "Close quota details"} {
		t.Run(action, func(t *testing.T) {
			first := quotapool.Pool{Label: "First"}
			f := newRailFixture(t, first)
			f.click(t, first.Label)
			f.checkRefreshes(t, first)
			alias := f.state.OpenID()
			btn, ok := f.tt.AccessByRole(ui.RoleButton, action)
			if !ok {
				t.Fatalf("missing %q", action)
			}
			x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
			f.tt.Press(ui.Point{X: x, Y: y}, 0)
			// Replace the selection between press and release, reassigning
			// the same alias to another source.
			f.pools = append(f.pools, quotapool.Pool{ID: alias, Label: "New"})
			f.data.Set(f.pools)
			f.state.Open(alias)
			f.tt.Release(ui.Point{X: x, Y: y})
			f.tt.Advance(250 * time.Millisecond)
			f.enterCard(t, "New")
			f.checkRefreshes(t)
		})
	}
}

func TestRailHiddenAtInitialHoverDeadline(t *testing.T) {
	first := quotapool.Pool{Label: "First"}
	f := newRailFixtureWith(t, true, first)
	hoverButton(t, f.tt, first.Label)
	// MoveTo and Advance each include an extra 16 ms frame.
	f.tt.Advance((159 - 32) * time.Millisecond)
	f.pools = append(f.pools, quotapool.Pool{ID: "pool-0", Label: "New"})
	f.data.Set(f.pools)
	f.hidden.Set(true)
	f.tt.Advance(time.Millisecond)
	f.tt.Advance(220 * time.Millisecond)
	if f.state.OpenID() != "" {
		t.Fatalf("hidden trigger opened %q", f.state.OpenID())
	}
	f.checkRefreshes(t)
}

func TestRailOpenChangeCanSelectReassignedID(t *testing.T) {
	f := newRailFixture(t, quotapool.Pool{Label: "First"})
	f.state.Open("pool-0")
	f.data.Set(f.pools)
	f.tt.Frame()
	f.enterCard(t, "First")
	f.onOpenChange = func(id string, _ bool) {
		if id == "pool-0#1" {
			f.state.Open("pool-0")
		}
	}
	f.pools = append(f.pools, quotapool.Pool{ID: "pool-0", Label: "New"})
	f.data.Set(f.pools)
	f.tt.Frame()
	if _, ok := f.tt.AccessByRole(ui.RoleDialog, "New"); !ok {
		t.Fatalf("missing programmatically reopened card, OpenID = %q", f.state.OpenID())
	}
	f.checkRefreshes(t)
}

func TestRailProgrammaticOpenWhilePointerStaysOnSource(t *testing.T) {
	first := quotapool.Pool{ID: "first", Label: "First"}
	second := quotapool.Pool{Label: "Second"}
	f := newRailFixture(t, first, second)
	f.click(t, first.Label)
	hoverButton(t, f.tt, second.Label)
	alias := f.state.OpenID()
	other := quotapool.Pool{ID: alias, Label: "New"}
	f.pools = append(f.pools, other)
	f.data.Set(f.pools)
	f.state.Open(alias)
	f.data.Set(f.pools)
	f.tt.Frame()
	f.tt.Advance(220 * time.Millisecond)
	if _, ok := f.tt.AccessByRole(ui.RoleDialog, other.Label); !ok {
		t.Fatalf("stationary pointer displaced programmatic selection, OpenID = %q", f.state.OpenID())
	}
	f.checkRefreshes(t, first)
	f.enterCard(t, other.Label)
	hoverButton(t, f.tt, second.Label)
	f.tt.Advance(220 * time.Millisecond)
	f.checkRefreshes(t, second)
}

func TestRailProgrammaticOpenOnFirstLayout(t *testing.T) {
	for _, mode := range []string{"visible", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state quotapool.RailState
			state.Open("pool-0")
			hidden := mode == "hidden"
			hide := ui.NewSignal(hidden)
			refreshes := 0
			tt := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hide).Children(func() {
					quotapool.Rail(&state, []quotapool.Pool{{Label: "First"}}, quotapool.RailOptions{
						OnRefresh: func(quotapool.Pool) { refreshes++ },
					})
				})
			}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
			tt.Advance(200 * time.Millisecond)
			_, shown := tt.AccessByRole(ui.RoleDialog, "First")
			if shown == hidden || (state.OpenID() == "") != hidden || refreshes != 0 {
				t.Fatalf("after first layout: open=%q dialog=%t refreshes=%d", state.OpenID(), shown, refreshes)
			}
			if hidden {
				hide.Set(false)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleDialog, "First"); ok || state.OpenID() != "" {
					t.Fatal("revealing the rail reopened a retired selection")
				}
			}
		})
	}
}

func TestRailUncontrolledMountUnmountRemount(t *testing.T) {
	pools := []quotapool.Pool{
		{ID: "estuary", Label: "Estuary", Primary: 72},
		{ID: "beacon", Label: "Beacon", Primary: 45},
	}
	mounted := ui.NewSignal(true)
	useCaller := ui.NewSignal(false)
	var caller quotapool.RailState
	var openEvents int
	var rail ui.Element
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				ui.DynamicOn(useCaller.Get, func(owned bool) {
					var st *quotapool.RailState
					if owned {
						st = &caller
					}
					rail = quotapool.Rail(st, pools, quotapool.RailOptions{
						OnOpenChange: func(string, bool) { openEvents++ },
					})
				})
			})
			ui.Box().Style(s.Width(24), s.Height(24))
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	var rest, themeScopes, motionScopes int
	for cycle := range 7 {
		mounted.Set(true)
		tt.Frame()
		tt.MustClick("Estuary")
		tt.MustAccessByRole(ui.RoleDialog, "Estuary")
		mounted.Set(false)
		tt.SettleFrames(2)
		if rail.Valid() || pending(tt) {
			t.Fatalf("cycle %d: resources retained after unmount", cycle)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Estuary"); ok {
			t.Fatal("unmounted rail left dialog open")
		}
		if cycle == 0 {
			rest = len(tt.AccessAll())
			themeScopes, motionScopes = theme.ActiveScopeCount(), motion.ActiveScopeCount()
		} else if theme.ActiveScopeCount() != themeScopes || motion.ActiveScopeCount() != motionScopes {
			t.Fatal("unmounted rail left theme or motion scopes")
		} else if len(tt.AccessAll()) != rest {
			t.Fatal("unmounted rail left accessibility nodes")
		}
	}
	if openEvents != 7 {
		t.Fatalf("open events %d", openEvents)
	}
	// The native scroll state belongs to the caller across mounts.
	useCaller.Set(true)
	mounted.Set(true)
	tt.Frame()
	callerScroll := caller.Scroll()
	if callerScroll == nil {
		t.Fatal("missing native viewport")
	}
	tt.MustClick("Beacon")
	if caller.OpenID() != "beacon" {
		t.Fatal("caller did not own the selection")
	}
	mounted.Set(false)
	tt.SettleFrames(2)
	if caller.Scroll() != callerScroll || caller.OpenID() != "" {
		t.Fatal("unmount did not preserve only the viewport")
	}
	useCaller.Set(false)
	mounted.Set(true)
	tt.Frame()
	tt.MustClick("Estuary")
	if caller.Scroll() != callerScroll || caller.OpenID() != "" {
		t.Fatal("local rail stole caller state")
	}
}

func TestRailSnapshotProtectsFrameOnOpenChangePoolMutation(t *testing.T) {
	t.Run("in-place mutation", func(t *testing.T) {
		first := quotapool.Pool{ID: "pool-a", Label: "Alpha", Primary: 72}
		second := quotapool.Pool{ID: "pool-b", Label: "Beta", Primary: 41}
		f := newRailFixture(t, first, second)
		mutated := false
		f.onOpenChange = func(id string, _ bool) {
			if id == "pool-a" && !mutated {
				mutated = true
				f.pools[0] = quotapool.Pool{ID: "pool-a", Label: "Overwritten", Primary: 5}
				f.data.Set(f.pools)
			}
		}
		f.click(t, "Alpha")
		// The click's immediate refresh must receive the snapshotted Alpha pool,
		// not the mutated slice entry written mid-frame inside OnOpenChange.
		f.checkRefreshes(t, first)
		if !mutated {
			t.Fatal("expected OnOpenChange mutation callback to run")
		}
	})

	t.Run("slice truncation", func(t *testing.T) {
		first := quotapool.Pool{ID: "pool-a", Label: "Alpha", Primary: 72}
		second := quotapool.Pool{ID: "pool-b", Label: "Beta", Primary: 41}
		f := newRailFixture(t, first, second)
		f.onOpenChange = func(id string, _ bool) {
			if id == "pool-b" {
				f.pools = f.pools[:0]
				f.data.Set(f.pools)
			}
		}
		// Must not panic when OnOpenChange truncates the caller's slice mid-frame;
		// the removed pool must no longer receive a refresh.
		f.click(t, "Beta")
		f.checkRefreshes(t)
		f.data.Set(f.pools)
		f.tt.Frame()
		if f.state.OpenID() != "" {
			t.Fatalf("OpenID = %q after pools truncated, want empty", f.state.OpenID())
		}
	})
}

func TestRailRefreshAfterOpenChange(t *testing.T) {
	first := quotapool.Pool{ID: "a", Label: "First", Account: "one"}
	for _, next := range []quotapool.Pool{
		{ID: "a", Label: "First", Account: "two"},
		{ID: "a", Label: "First", Account: "one", Disabled: true},
	} {
		f := newRailFixture(t, first)
		f.onOpenChange = func(id string, _ bool) {
			if id != "" {
				f.data.Set([]quotapool.Pool{next})
			}
		}
		f.click(t, first.Label)
		f.checkRefreshes(t)
	}
}

func TestRailCloseRestoresFocus(t *testing.T) {
	var state quotapool.RailState
	h := testkit.New(t, func() {
		quotapool.Rail(&state, []quotapool.Pool{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, quotapool.RailOptions{})
	}, testkit.WithSize(680, 500), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.MustClick("Second")
	h.Advance(time.Second)
	h.MustFocus("Close quota details")
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)
	if state.OpenID() != "" || !h.Focused("Second") {
		t.Fatalf("close did not restore focus, open=%q", state.OpenID())
	}
}

func TestRailHostChangeDuringOpen(t *testing.T) {
	for _, change := range []string{"disable", "unmount"} {
		t.Run(change, func(t *testing.T) {
			visible := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Show(visible, func() {
					quotapool.Rail(nil, []quotapool.Pool{{ID: "first", Label: "First"}}, quotapool.RailOptions{
						OnOpenChange: func(id string, _ bool) {
							if id == "" {
								return
							}
							if change == "disable" {
								disabled.Set(true)
							} else {
								visible.Set(false)
							}
						},
						OnRefresh: func(quotapool.Pool) { t.Error("refresh reached a retired rail") },
					}).Disabled(disabled)
				})
			}, testkit.WithSize(680, 500))
			h.MustClick("First")
			if visible.Peek() && !disabled.Peek() {
				t.Fatal("open callback did not run")
			}
		})
	}
}

func TestRailHoverHandoffWhileInactive(t *testing.T) {
	pools := []quotapool.Pool{{ID: "a", Label: "Aurora"}, {ID: "b", Label: "Beacon"}, {ID: "c", Label: "Canyon"}}
	f := newRailFixture(t, pools...)
	f.click(t, "Aurora")
	hoverButton(t, f.tt, "Beacon")
	// Cross the debounce deadline on the last frame, before the layout retry.
	f.tt.Advance(116 * time.Millisecond)
	f.checkRefreshes(t, pools[0])
	f.tt.SetWindowActive(false)
	hoverButton(t, f.tt, "Canyon")
	f.tt.Advance(time.Second)
	f.tt.SetWindowActive(true)
	f.tt.Advance(time.Second)
	f.checkRefreshes(t, pools[2])
}

func TestRailAliasChangesOnActivation(t *testing.T) {
	first := quotapool.Pool{ID: "group", Label: "First"}
	target := quotapool.Pool{Label: "Second", Primary: 24}
	var st quotapool.RailState
	var refreshed []quotapool.Pool
	reserve := ui.NewSignal("")
	h := testkit.New(t, func() {
		active := ui.Current().WindowActive()
		quotapool.Rail(&st, func() []quotapool.Pool {
			pools := []quotapool.Pool{first, target}
			if id := reserve.Get(); id != "" && active.Get() {
				pools = append(pools, quotapool.Pool{ID: id, Label: "New"})
			}
			return pools
		}, quotapool.RailOptions{OnRefresh: func(p quotapool.Pool) { refreshed = append(refreshed, p) }})
	}, testkit.WithSize(680, 500), testkit.WithReduceMotion(true))
	h.MustClick("First")
	hoverButton(t, h, "Second")
	alias := st.OpenID()
	h.SetWindowActive(false)
	reserve.Set(alias)
	h.Advance(time.Second)
	h.SetWindowActive(true)
	h.Advance(time.Second)
	if st.OpenID() != alias+"#1" {
		t.Fatalf("alias %q was not reserved: %q", alias, st.OpenID())
	}
	if !reflect.DeepEqual(refreshed, []quotapool.Pool{first, target}) {
		t.Fatalf("refreshes after alias change: %v", refreshed)
	}
}

func TestRailResumeOwner(t *testing.T) {
	first := quotapool.Pool{ID: "a", Label: "First", Account: "one"}
	second := quotapool.Pool{ID: "b", Label: "Second", Account: "two"}
	f := newRailFixture(t, first, second)
	f.click(t, "First")
	hoverButton(t, f.tt, "Second")
	f.tt.Advance(45 * time.Millisecond)
	f.enterCard(t, "Second")
	f.checkRefreshes(t, first)
	f.tt.SetWindowActive(false)
	f.tt.Advance(time.Second)
	second.Account = "three"
	f.data.Set([]quotapool.Pool{first, second})
	f.tt.Advance(time.Second)
	f.checkRefreshes(t)
	f.tt.SetWindowActive(true)
	f.tt.Advance(time.Second)
	f.checkRefreshes(t)
}

func TestRailCloseHostFocus(t *testing.T) {
	var st quotapool.RailState
	var next ui.Element
	var clicks int
	h := testkit.New(t, func() {
		ui.Row().Style(s.Size(s.Fill)).Children(func() {
			quotapool.Rail(&st, []quotapool.Pool{{ID: "a", Label: "First"}}, quotapool.RailOptions{
				OnOpenChange: func(id string, _ bool) {
					if id == "" {
						next.Focus()
					}
				},
			})
			next = ui.Button("Continue").OnClick(func() { clicks++ })
		})
	}, testkit.WithSize(680, 500))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Close quota details") {
		t.Fatal("close button not focused")
	}
	h.Key(0, ui.KeyEnter)
	h.Advance(time.Second)
	if !next.Focused() {
		t.Errorf("Continue not focused, First=%v", h.Focused("First"))
	}
	h.Key(0, ui.KeyEnter)
	if clicks != 1 || st.OpenID() != "" {
		t.Fatalf("clicks=%d open=%q", clicks, st.OpenID())
	}
}

func TestRailFooterDismissal(t *testing.T) {
	for _, next := range []string{"", "a", "b", "blur"} {
		t.Run("open="+next, func(t *testing.T) {
			var st quotapool.RailState
			var saved string
			draft := ui.NewSignal("")
			h := testkit.New(t, func() {
				c := ui.Current()
				quotapool.Rail(&st, []quotapool.Pool{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, quotapool.RailOptions{
					RenderCardFooter: func(ui.Reader[quotapool.Pool]) {
						ui.TextInput(draft).Label("Note").Style(s.Width(s.Fill)).OnFocus(func(on bool) {
							if !on {
								draft.Set("")
							}
						})
					},
					OnOpenChange: func(id string, _ bool) {
						if id != "" {
							return
						}
						saved = draft.Peek()
						switch next {
						case "blur":
							c.Blur()
						case "a", "b":
							st.Open(next)
						}
					},
				})
			}, testkit.WithSize(680, 500), testkit.WithReduceMotion(true))
			h.MustClick("First")
			h.MustClick("Note")
			h.Type("draft")
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(2)
			if saved != "draft" {
				t.Errorf("snapshot before blur = %q", saved)
			}
			if h.Focused("First") != (next == "") {
				t.Errorf("first focused=%t after host selected %q", h.Focused("First"), next)
			}
			if next == "a" && !h.Focused("Note") {
				t.Error("reopening lost footer focus")
			}
			if next == "b" && !h.MustAccessByRole(ui.RoleDialog, "Second").Focused {
				t.Error("new pool did not receive footer focus")
			}
			if (next == "a" || next == "b") && st.OpenID() != next {
				t.Errorf("host selection lost: %q", st.OpenID())
			}
		})
	}
}
