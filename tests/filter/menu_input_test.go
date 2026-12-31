package filter_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func projectConditions() []filter.Condition {
	return []filter.Condition{{ID: "project", Field: "project", Operator: "eq", Values: []string{"p1"}}}
}

func TestClickMenuHoverThenConfirm(t *testing.T) {
	var st filter.State
	var got []filter.Condition
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{OnChange: func(v []filter.Condition) {
			if st.Open() {
				t.Error("menu still open in change callback")
			}
			got = v
		}})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.MoveTo(access(t, h.Tester, ui.RoleMenuItem, "Run status").Bounds.Center())
	h.Key(0, ui.KeyEnter)
	h.MoveTo(access(t, h.Tester, ui.RoleMenuItemRadio, "Idle").Bounds.Center())
	h.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].Values[0] != "idle" {
		t.Fatalf("hover committed %v", got)
	}
}

func TestFilterFirstAsyncValues(t *testing.T) {
	var st filter.State
	var fs *ui.AsyncSource[[]filter.Field]
	var cs *ui.AsyncSource[[]filter.Condition]
	h := testkit.New(t, func() {
		var f *ui.Async[[]filter.Field]
		var c *ui.Async[[]filter.Condition]
		f, fs = ui.NewAsyncSource[[]filter.Field]()
		c, cs = ui.NewAsyncSource[[]filter.Condition]()
		filter.Editor(&st, c, f, filter.Options{OnChange: cs.Resolve})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	fs.Resolve(fields())
	cs.Resolve(projectConditions())
	h.Frame()
	if access(t, h.Tester, ui.RoleButton, "Add filter").Disabled {
		t.Error("first field load ignored")
	}
	access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
}

func TestCascadeHoverAfterKeyboardScroll(t *testing.T) {
	fs := fields()[:1]
	fs[0].Options = make([]filter.Option, 30)
	for i := range fs[0].Options {
		id := strconv.Itoa(i)
		fs[0].Options[i] = filter.Option{ID: id, Label: "Item " + id}
	}
	var st filter.State
	var got []filter.Condition
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fs, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(v []filter.Condition) { got = v }})
	}, testkit.WithSize(1080, 580), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnd)
	h.Frame()
	h.MoveTo(access(t, h.Tester, ui.RoleMenuItemRadio, "Item 27").Bounds.Center())
	h.Key(0, ui.KeyEnter)
	if len(got) != 1 || got[0].Values[0] != "27" {
		t.Fatalf("hover committed %v", got)
	}
}

func TestCascadeDisablingActiveBranch(t *testing.T) {
	for _, sub := range []bool{false, true} {
		t.Run(strconv.FormatBool(sub), func(t *testing.T) {
			fs := fields()
			sig := ui.NewSignalFunc(fs, nil)
			var st filter.State
			h := testkit.New(t, func() {
				filter.Editor(&st, []filter.Condition(nil), sig, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func([]filter.Condition) {}})
			}, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, ui.RoleMenuButton, "Add filter")
			h.Key(0, ui.KeyHome)
			if sub {
				h.Key(0, ui.KeyRight)
				access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			}
			fs[0].Kind = filter.Multiple
			sig.Set(fs)
			h.Frame()
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
		})
	}
}

func TestFilterMenuFocusReturn(t *testing.T) {
	for _, tc := range []struct {
		name            string
		cascade, resize bool
		key             ui.Key
	}{
		{"submenu-update", true, false, 0},
		{"reanchor-update", false, true, 0},
		{"submenu-resize-escape", true, true, ui.KeyEscape},
		{"submenu-resize-tab", true, true, ui.KeyTab},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			cs := ui.NewSignalFunc([]filter.Condition(nil), nil)
			width := ui.NewSignal[float32](600)
			opts := filter.Options{OnChange: cs.Set}
			role := ui.RoleButton
			if tc.cascade {
				opts.MenuStyle = filter.CascadingMenu
				role = ui.RoleMenuButton
			}
			h := testkit.New(t, func() { ui.Column().Style(s.Width(width)).Children(func() { filter.Editor(&st, cs, fields(), opts) }) }, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, role, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			if tc.resize {
				width.Set(400)
				h.Frame()
				h.Frame()
			}
			if tc.key != 0 {
				if !h.Focused("Project") {
					t.Error("resize lost active branch")
				}
				h.Key(0, tc.key)
			} else {
				cs.Set(projectConditions())
			}
			h.Frame()
			if st.Open() || !h.Focused("Add filter") {
				t.Errorf("open %v, expected focus on Add filter", st.Open())
			}
		})
	}
}

func TestClickMenuLocaleKeepsView(t *testing.T) {
	var st filter.State
	mounts := 0
	h := testkit.New(t, func() { mounts++; filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{}) }, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	before := mounts
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.SetLocale("zh-Hans")
	h.Frame()
	if mounts != before || !st.Open() {
		t.Errorf("mounts %d to %d open %v", before, mounts, st.Open())
	}
}

func TestFilterOpenAcrossRemount(t *testing.T) {
	var st filter.State
	gen := ui.NewSignal(0)
	var before, after bool
	h := testkit.New(t, func() {
		ui.Watch(st.Open, func(v, _ bool) { before = v })
		ui.DynamicOn(gen.Get, func(int) {
			filter.Editor(&st, editConditions(), fields(), filter.Options{OnChange: func([]filter.Condition) {}})
		})
		ui.Watch(st.Open, func(v, _ bool) { after = v })
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for i, name := range []string{"Add filter", statusChip, "Add filter", statusChip} {
		click(t, h.Tester, ui.RoleButton, name)
		if !before || !after {
			t.Errorf("mount %d before %v after %v", i, before, after)
		}
		h.Key(0, ui.KeyRight)
		gen.Set(i + 1)
		h.Frame()
		if before || after || st.Open() {
			t.Errorf("menu still open after remount %d", i)
		}
	}
}

func TestStackedClickMenuDismissOnReadOnlyChip(t *testing.T) {
	var st filter.State
	h := testkit.New(t, func() { filter.Editor(&st, projectConditions(), fields(), filter.Options{Stacked: true}) }, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleText, "Project · Atlas")
	if st.Open() {
		t.Error("menu still open")
	}
}

func TestClickMenuConfirmLiveTarget(t *testing.T) {
	for _, mode := range []string{"repeat", "disabled", "replaced", "reenabled", "long-label"} {
		t.Run(mode, func(t *testing.T) {
			fs := fields()
			if mode == "long-label" {
				fs[0].Label = strings.Repeat("Long field ", 15)
			}
			var st filter.State
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&st, []filter.Condition(nil), fs, filter.Options{OnChange: func([]filter.Condition) { changes++ }})
			}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if mode == "reenabled" {
				fs[0].Kind = filter.Multiple
			}
			click(t, h.Tester, ui.RoleButton, "Add filter")
			switch mode {
			case "repeat":
				h.KeyPress(0, ui.KeyEnter)
				h.KeyRepeat(0, ui.KeyEnter)
				h.KeyRelease(0, ui.KeyEnter)
				if changes != 0 {
					t.Error("repeat committed a value")
				}
			case "disabled":
				fs[0].Kind = filter.Multiple
				h.Key(0, ui.KeyEnter)
				access(t, h.Tester, ui.RoleMenuItem, "Project")
			case "replaced":
				h.Key(0, ui.KeyRight)
				fs[0].Options = fs[0].Options[1:]
				h.Key(0, ui.KeyEnter)
				if changes != 0 {
					t.Error("committed replacement")
				}
			case "reenabled":
				fs[0].Kind = filter.Choice
				h.Key(0, ui.KeyHome)
				h.Key(0, ui.KeyEnter)
				access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			case "long-label":
				h.Key(0, ui.KeyRight)
				if b, ok := h.Find(fs[0].Label); !ok || b.H > 28 {
					t.Errorf("back label wraps: %v", b)
				}
			}
		})
	}
}

func TestCascadeTouchDismissDuringPress(t *testing.T) {
	var st filter.State
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{MenuStyle: filter.CascadingMenu})
	}, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	p := access(t, h.Tester, ui.RoleMenuButton, "Add filter").Bounds.Center()
	h.FingerDown(p)
	h.Advance(150 * time.Millisecond)
	st.Dismiss()
	h.FingerUp(p)
	h.Advance(time.Second)
	if st.Open() {
		t.Error("stale release opened menu")
		st.Dismiss()
		h.Frame()
	}
	h.FingerDown(p)
	h.Advance(150 * time.Millisecond)
	h.FingerUp(p)
	h.Frame()
	if !st.Open() {
		t.Error("fresh touch failed")
	}
}

func TestFilterResizeRespectsHostFocus(t *testing.T) {
	var st filter.State
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{MenuStyle: filter.CascadingMenu})
		outside := ui.Button("Outside")
		size := ui.Current().Size()
		ui.Watch(func() bool { return size.Get().Width < 800 }, func(small, _ bool) {
			if small {
				outside.Focus()
			}
		})
	}, testkit.WithSize(1000, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Resize(700, 600)
	h.Frame()
	if !h.Focused("Outside") {
		t.Error("host focus lost")
	}
}

func TestExitingChipRetainsSummary(t *testing.T) {
	var st filter.State
	cs := ui.NewSignalFunc(projectConditions(), nil)
	h := testkit.New(t, func() { filter.Editor(&st, cs, fields(), filter.Options{OnChange: cs.Set}) }, testkit.WithSize(900, 480), testkit.WithReduceMotion(false))
	h.SetLocale("en")
	h.Advance(time.Second)
	b := access(t, h.Tester, ui.RoleButton, "Project · Atlas").Bounds
	// Count adjacent high-contrast edges in the value half of the chip,
	// away from the replacement placeholder, chip outline and remove icon.
	edges := func() int {
		img := h.Image()
		n := 0
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			for x := int(b.X + b.W*0.6); x < int(b.X+b.W); x++ {
				delta := int(img.RGBAAt(x, y).G) - int(img.RGBAAt(x-1, y).G)
				if delta > 30 || delta < -30 {
					n++
				}
			}
		}
		return n
	}
	before := edges()
	cs.Set(nil)
	h.Frame()
	if after := edges(); before == 0 || after < before/3 {
		t.Errorf("text edges before %d during exit %d", before, after)
	}
}

func TestFilterPendingConditions(t *testing.T) {
	var st filter.State
	var source *ui.AsyncSource[[]filter.Condition]
	h := testkit.New(t, func() {
		c, s := ui.NewAsyncSource[[]filter.Condition]()
		source = s
		filter.Editor(&st, c, fields(), filter.Options{OnChange: func([]filter.Condition) { t.Fatal("submitted before first conditions") }})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Add filter")
	if st.Open() {
		h.Key(0, ui.KeyEnter)
		h.Key(0, ui.KeyEnter)
		t.Fatal("opened before conditions loaded")
	}
	source.Resolve(nil)
	h.Frame()
	click(t, h.Tester, ui.RoleButton, "Add filter")
	if !st.Open() {
		t.Fatal("empty conditions did not enable Add")
	}
}

func TestClickMenuForwardRetainsTarget(t *testing.T) {
	for _, input := range []string{"click", "repeat"} {
		t.Run(input, func(t *testing.T) {
			var st filter.State
			fs := fields()
			h := testkit.New(t, func() {
				filter.Editor(&st, []filter.Condition(nil), fs, filter.Options{OnChange: func([]filter.Condition) {}})
			}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, ui.RoleButton, "Add filter")
			h.Key(0, ui.KeyHome)
			fs[0].ID = "replacement"
			if input == "click" {
				click(t, h.Tester, ui.RoleMenuItem, "Project")
			} else {
				h.KeyPress(0, ui.KeyRight)
				absent(t, h.Tester, ui.RoleButton, "Back to fields")
				h.KeyRepeat(0, ui.KeyRight)
				h.KeyRelease(0, ui.KeyRight)
			}
			absent(t, h.Tester, ui.RoleButton, "Back to fields")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			access(t, h.Tester, ui.RoleButton, "Back to fields")
		})
	}
}

func TestFilterFocusOwnership(t *testing.T) {
	for _, scenario := range []string{"clear", "dismiss", "remove", "flush", "back", "branch", "option"} {
		t.Run(scenario, func(t *testing.T) {
			var st filter.State
			var outside ui.Element
			cs := ui.NewSignalFunc(projectConditions(), nil)
			fs := fields()
			data := ui.NewSignalFunc(fs, nil)
			style, role := filter.ClickMenu, ui.RoleButton
			if scenario == "branch" || scenario == "option" {
				style, role = filter.CascadingMenu, ui.RoleMenuButton
			}
			h := testkit.New(t, func() {
				filter.Editor(&st, cs, data, filter.Options{MenuStyle: style, OnChange: func(next []filter.Condition) {
					if scenario == "flush" {
						outside.Focus()
						cs.Set(next)
						ui.Flush()
						return
					}
					cs.Set(next)
					outside.Focus()
				}})
				outside = ui.Button("Outside")
				ui.Shortcut(0, ui.KeyF4, func() { cs.Set(nil); st.Dismiss() })
			}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			want := "Outside"
			switch scenario {
			case "clear", "remove", "flush":
				if scenario != "clear" {
					cs.Set(append(projectConditions(), filter.Condition{ID: "status", Field: "status", Operator: "in", Values: []string{"running"}}))
					h.Frame()
				}
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				if scenario == "clear" {
					want = "Add filter"
					h.Key(0, ui.KeyF4)
				} else {
					h.Key(0, ui.KeyEnter)
				}
			default:
				click(t, h.Tester, role, "Add filter")
				h.Key(0, ui.KeyHome)
				if scenario == "option" || scenario == "back" {
					h.Key(0, ui.KeyRight)
				}
				h.MustFocus("Outside")
				switch scenario {
				case "dismiss":
					st.Dismiss()
				case "option":
					fs[0].Options[0].Disabled = true
					data.Set(fs)
				default:
					data.Set(fs[1:])
				}
			}
			h.Frame()
			if !h.Focused(want) {
				t.Fatalf("expected focus on %s", want)
			}
		})
	}
}

func TestCascadeOrderTracksReorder(t *testing.T) {
	var st filter.State
	fs := fields()
	data := ui.NewSignalFunc(fs, nil)
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), data, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func([]filter.Condition) {}})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleMenuButton, "Add filter")
	h.Key(0, ui.KeyHome)
	fs[1], fs[2] = fs[2], fs[1]
	data.Set(fs)
	h.Frame()
	h.Key(0, ui.KeyDown)
	if !h.Focused("Unread") {
		t.Fatal("Down followed old order")
	}
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	fs[0].Options[1], fs[0].Options[2] = fs[0].Options[2], fs[0].Options[1]
	data.Set(fs)
	h.Frame()
	h.Key(0, ui.KeyDown)
	if !h.Focused(fs[0].Options[1].Label) {
		t.Fatal("Down followed old option order")
	}
}

func TestFilterFieldsAfterLocale(t *testing.T) {
	var st filter.State
	fs := fields()
	h := testkit.New(t, func() {
		filter.Editor(&st, []filter.Condition(nil), fs, filter.Options{OnChange: func([]filter.Condition) {}})
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	fs[0].Options[0].Label = "Revised"
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyEnter)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Revised")
	h.SetLocale("zh-Hans")
	h.Frame()
	access(t, h.Tester, ui.RoleMenuItemRadio, "Revised")
}

func TestFilterConditionsWhileReloading(t *testing.T) {
	for _, mode := range []string{"pending", "retry", "switch", "key"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var st filter.State
				var begin, finish func()
				calls := 0
				opts := filter.Options{OnChange: func([]filter.Condition) { calls++ }}
				h := testkit.New(t, func() {
					ui.Shortcut(0, ui.KeyF5, func() { begin() })
					if mode == "key" {
						key := ui.NewSignal(false)
						ready := make(chan struct{})
						async := ui.NewAsync(key.Get, func(ctx context.Context, wait bool) ([]filter.Condition, error) {
							if wait {
								select {
								case <-ready:
								case <-ctx.Done():
									return nil, ctx.Err()
								}
							}
							return projectConditions(), nil
						})
						begin = func() { key.Set(true) }
						finish = func() { close(ready) }
						filter.Editor(&st, async, fields(), opts)
						return
					}
					first, source := ui.NewAsyncSource[[]filter.Condition]()
					source.Resolve(projectConditions())
					if mode == "switch" {
						second, next := ui.NewAsyncSource[[]filter.Condition]()
						current := ui.NewSignal(first)
						begin = func() { current.Set(second) }
						finish = func() { next.Resolve(projectConditions()) }
						filter.Editor(&st, func() []filter.Condition { return current.Get().Get() }, fields(), opts)
						return
					}
					begin = func() {
						if mode == "retry" {
							source.Reject(errors.New("offline"))
						}
						source.SetPending()
					}
					finish = func() { source.Resolve(projectConditions()) }
					filter.Editor(&st, first, fields(), opts)
				}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				synctest.Wait()
				h.Frame()
				const remove = "Remove Project: Atlas"
				access(t, h.Tester, ui.RoleButton, remove)
				h.Key(0, ui.KeyF5)
				h.Frame()
				for _, name := range []string{remove, "Clear all", "Add filter"} {
					if !access(t, h.Tester, ui.RoleButton, name).Disabled {
						t.Errorf("%s enabled during reload", name)
					}
					click(t, h.Tester, ui.RoleButton, name)
					if calls != 0 || st.Open() {
						t.Errorf("%s emitted=%d open=%t", name, calls, st.Open())
						calls = 0
					}
				}
				finish()
				synctest.Wait()
				h.Frame()
				for _, name := range []string{remove, "Clear all", "Add filter"} {
					if access(t, h.Tester, ui.RoleButton, name).Disabled {
						t.Errorf("%s did not recover", name)
					}
				}
				click(t, h.Tester, ui.RoleButton, remove)
				if calls != 1 {
					t.Fatal("fresh removal lost")
				}
			})
		})
	}
}

func TestFilterPendingFieldsCannotReopen(t *testing.T) {
	for _, style := range []filter.MenuStyle{filter.ClickMenu, filter.CascadingMenu} {
		var st filter.State
		var replace, resolve func()
		h := testkit.New(t, func() {
			first, source := ui.NewAsyncSource[[]filter.Field]()
			source.Resolve(fields())
			second, next := ui.NewAsyncSource[[]filter.Field]()
			current := ui.NewSignal(first)
			replace = func() { st.Dismiss(); current.Set(second) }
			resolve = func() { next.Resolve(fields()) }
			filter.Editor(&st, []filter.Condition(nil), func() []filter.Field { return current.Get().Get() }, filter.Options{MenuStyle: style, OnChange: func([]filter.Condition) { t.Error("stale selection") }})
		}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		role := ui.RoleButton
		if style == filter.CascadingMenu {
			role = ui.RoleMenuButton
		}
		click(t, h.Tester, role, "Add filter")
		replace()
		h.Frame()
		click(t, h.Tester, role, "Add filter")
		if st.Open() {
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Key(0, ui.KeyEnter)
			t.Errorf("style %d reopened stale fields", style)
			st.Dismiss()
		}
		resolve()
		h.Frame()
		click(t, h.Tester, role, "Add filter")
		if !st.Open() {
			t.Errorf("style %d did not recover", style)
		}
	}
}

func TestFilterOpenMenuSuspendsPendingFields(t *testing.T) {
	for _, menu := range menuVariants {
		t.Run(menu.name, func(t *testing.T) {
			var replace func()
			h := testkit.New(t, func() {
				first, source := ui.NewAsyncSource[[]filter.Field]()
				source.Resolve(fields())
				second, _ := ui.NewAsyncSource[[]filter.Field]()
				current := ui.NewSignal(first)
				replace = func() { current.Set(second) }
				filter.Editor(new(filter.State), []filter.Condition(nil), func() []filter.Field { return current.Get().Get() }, filter.Options{MenuStyle: menu.style, OnChange: func([]filter.Condition) { t.Error("submitted stale option") }})
			}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Frame()
			option := access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
			replace()
			h.Key(0, ui.KeyEnter)
			h.ClickAt(option.Bounds.Center())
		})
	}
}

func TestNarrowMenuOverlapsAddButton(t *testing.T) {
	var st filter.State
	h := testkit.New(t, func() { filter.Editor(&st, projectConditions(), fields(), filter.Options{}) }, testkit.WithSize(432, 740), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for range 2 {
		click(t, h.Tester, ui.RoleButton, "Add filter")
		add := access(t, h.Tester, ui.RoleButton, "Add filter").Bounds
		row := access(t, h.Tester, ui.RoleMenuItem, "Project").Bounds
		if row.X >= add.X+add.W || row.X+row.W <= add.X {
			t.Fatalf("menu row %v detached from Add %v", row, add)
		}
		h.Key(0, ui.KeyEscape)
	}
}

func TestClickMenuDoubleClickStaysOnValues(t *testing.T) {
	for _, double := range []bool{false, true} {
		var st filter.State
		conditions := projectConditions()
		conditions[0].Values[0] = "p2"
		var got []filter.Condition
		changes := 0
		h := testkit.New(t, func() {
			filter.Editor(&st, conditions, fields(), filter.Options{OnChange: func(next []filter.Condition) {
				changes++
				got = next
			}})
		}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		click(t, h.Tester, ui.RoleButton, "Add filter")
		point := access(t, h.Tester, ui.RoleMenuItem, "Project").Bounds.Center()
		h.ClickAt(point)
		if double {
			press := point
			press.X++ // Still part of the native double-click.
			h.ClickCount(press, 2)
			if changes != 0 || !st.Open() {
				t.Fatalf("double-click committed %v, open=%t", got, st.Open())
			}
		}
		h.ClickAt(point)
		if changes != 1 || st.Open() || len(got) != 1 || len(got[0].Values) != 1 || got[0].Values[0] != "p1" {
			t.Fatalf("independent click at the same point after double=%t: got %v, changes=%d, open=%t", double, got, changes, st.Open())
		}
	}
}
