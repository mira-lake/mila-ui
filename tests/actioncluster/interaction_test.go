package actioncluster_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/actioncluster"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestClusterDelayedItemPress(t *testing.T) {
	for _, via := range []string{"click", "hold", "keyboard", "settled"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(false)
			calls := 0
			items := make([]actioncluster.Item, 8)
			for i := range items {
				id := fmt.Sprintf("Action %d", i)
				items[i] = actioncluster.Item{ID: id, Label: id}
			}
			items[7].Danger = true
			items[7].OnAction = func() { calls++ }
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Children(func() {
					actioncluster.Cluster(open, items, actioncluster.Options{Layout: actioncluster.LayoutLineRight})
				})
			}, testkit.WithSize(1200, 400))
			testkit.Settle(t, h, 120)
			open.Set(true)
			h.Frame()
			item, ok := h.AccessNamed("Action 7")
			if !ok {
				t.Fatal("missing last item")
			}
			p := item.Bounds.Center()
			want := 0
			switch via {
			case "click":
				h.ClickAt(p)
			case "hold":
				h.Press(p, 0)
				h.Advance(time.Second)
				h.Release(p)
			case "keyboard":
				h.MustFocus("Action 7")
				h.Key(0, ui.KeyEnter)
				want = 1
			case "settled":
				h.Advance(time.Second)
				h.ClickAt(p)
				want = 1
			}
			if calls != want {
				t.Fatalf("action calls = %d, want %d", calls, want)
			}
		})
	}
}

func TestClusterSelectionRespectsCallbackFocus(t *testing.T) {
	for _, via := range []string{"select", "action", "shortcut", "flush", "focus-then-flush"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(true)
			var other ui.Element
			h := testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					other = ui.Button("Other")
					ui.Button("Start")
					item := actioncluster.Item{ID: "run", Label: "Run", Shortcut: "a"}
					opts := actioncluster.Options{Label: prop.Str("Open")}
					if via == "select" {
						opts.OnSelect = func(string) { other.Focus() }
					} else {
						item.OnAction = func() {
							if via == "flush" {
								ui.Flush()
							}
							other.Focus()
							if via == "focus-then-flush" {
								ui.Flush()
							}
						}
					}
					actioncluster.Cluster(open, []actioncluster.Item{item}, opts)
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()
			if via == "shortcut" {
				h.MustFocus("Start")
				h.Key(0, ui.KeyA)
			} else {
				h.MustFocus("Run")
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			if open.Peek() || !h.Focused("Other") {
				t.Fatalf("open=%v, other focused=%v", open.Peek(), h.Focused("Other"))
			}
		})
	}
}

func TestClusterLeftwardNavigation(t *testing.T) {
	for _, layout := range []actioncluster.Layout{actioncluster.LayoutLineLeft, actioncluster.LayoutLineRight} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter(), s.Align(s.End), s.Padding(20)).Children(func() {
					actioncluster.Cluster(ui.NewSignal(false), []actioncluster.Item{
						{ID: "near", Label: "Near"},
						{ID: "skip", Label: "Skip", Disabled: true},
						{ID: "far", Label: "Far"},
					}, actioncluster.Options{Layout: layout})
				})
			}, testkit.WithSize(520, 360), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			near, n := h.AccessNamed("Near")
			far, f := h.AccessNamed("Far")
			if !n || !f || far.Bounds.X >= near.Bounds.X {
				t.Fatal("expected leftward layout")
			}
			for _, step := range []struct {
				key  ui.Key
				want string
			}{{ui.KeyLeft, "Near"}, {ui.KeyLeft, "Far"}, {ui.KeyRight, "Near"}} {
				h.Key(0, step.key)
				if !h.Focused(step.want) {
					t.Fatalf("after %v, want focus on %s", step.key, step.want)
				}
			}
		})
	}
}

func TestClusterTransformedAnchor(t *testing.T) {
	for _, tc := range []struct {
		name string
		attr s.Attr
	}{{"scale", s.Scale(2)}, {"translate", s.Translate(30, 20)}} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var trigger ui.Element
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter(), tc.attr).Children(func() {
					trigger = actioncluster.Cluster(open, []actioncluster.Item{{ID: "a", Label: "Action"}}, actioncluster.Options{CloseLabel: prop.Str("Close")})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()
			open.Set(true)
			h.Frame()
			closeBtn, ok := h.AccessNamed("Close")
			if !ok || closeBtn.Bounds.Center() != trigger.Bounds().Center() {
				t.Fatalf("close=%v, trigger=%v", closeBtn.Bounds, trigger.Bounds())
			}
		})
	}
}

func TestClusterRepeatAfterFocusTransfer(t *testing.T) {
	var editor ui.Element
	calls, passed := 0, 0
	h := testkit.New(t, func() {
		ui.Box().OverlayShortcut(0, ui.KeyA, func() { passed++ })
		ui.Column().Style(fillCenter()).Children(func() {
			editor = ui.Box().Style(s.Width(100), s.Height(32)).Focusable().Label("Editor").TextClient(&customTextReceiver{})
			actioncluster.Cluster(ui.NewSignal(true), []actioncluster.Item{
				{ID: "a", Label: "Action", Shortcut: "a", KeepOpen: true, OnAction: func() { calls++; editor.Focus() }},
			}, actioncluster.Options{})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.Frame()
	h.MustFocus("Action")
	h.KeyPress(0, ui.KeyA)
	if !h.Focused("Editor") {
		t.Fatal("focus did not move to editor")
	}
	h.KeyRepeat(0, ui.KeyA)
	h.KeyRelease(0, ui.KeyA)
	if calls != 1 || passed != 1 {
		t.Fatalf("action=%d, fallback=%d, want one each", calls, passed)
	}
}

func TestClusterStatusFollowsDirection(t *testing.T) {
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Box().Style(fillCenter()).Direction(ui.RightToLeft)
		parent.Children(func() {
			actioncluster.Cluster(ui.NewSignal(true), []actioncluster.Item{
				{ID: "build", Label: "Build", Shortcut: "1", Status: actioncluster.StatusSuccess},
			}, actioncluster.Options{Layout: actioncluster.LayoutLineDown, Size: actioncluster.SizeSmall})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight, ui.RightToLeft} {
		parent.Direction(dir)
		h.Frame()
		item := h.MustAccessByRole(ui.RoleMenuItem, "Build").Bounds
		dot := ui.Rect{X: item.X, Y: item.Center().Y, W: item.W / 2, H: item.H / 2}
		if dir == ui.LeftToRight {
			dot.X = item.Center().X
		}
		if !h.AreaHasColor(dot, h.Tokens().Peek().Status.Success.Mark, 2) {
			t.Errorf("missing status dot at lower trailing corner in %v", dir)
		}
		badge, ok := h.Find("1")
		if !ok || dot.Contains(badge.Center()) {
			t.Errorf("badge at %v, want clear of %v", badge, dot)
		}
	}
}

func TestEscapeKeepsTextFocus(t *testing.T) {
	for _, hover := range []bool{false, true} {
		t.Run(fmt.Sprintf("hover=%v", hover), func(t *testing.T) {
			open := ui.NewSignal(false)
			draft := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(fillCenter()).Children(func() {
					ui.TextInput(draft).Label("Draft")
					actioncluster.Cluster(open, []actioncluster.Item{{ID: "run", Label: "Run"}}, actioncluster.Options{Label: prop.Str("Actions"), HoverOpen: hover})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.MustFocus("Draft")
			if hover {
				h.MoveTo(h.MustFind("Actions").Center())
			} else {
				open.Set(true)
			}
			h.Advance(220 * time.Millisecond)
			if !open.Peek() {
				t.Fatal("did not open")
			}
			h.Key(0, ui.KeyEscape)
			h.Type("x")
			if open.Peek() || draft.Peek() != "x" {
				t.Fatalf("open=%t draft=%q", open.Peek(), draft.Peek())
			}
		})
	}
}

func TestHeldTriggerPreemptsHover(t *testing.T) {
	for _, via := range []string{"pointer", "space", "space-first"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Box().Style(fillCenter()).Children(func() {
					actioncluster.Cluster(open, []actioncluster.Item{{ID: "run", Label: "Run"}}, actioncluster.Options{Label: prop.Str("Actions"), HoverOpen: true})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.MustFocus("Actions")
			p := h.MustAccessByRole(ui.RoleMenuButton, "Actions").Bounds.Center()
			if via == "space-first" {
				h.KeyPress(0, ui.KeySpace)
			}
			h.MoveTo(p)
			h.Advance(60 * time.Millisecond)
			if via == "space" {
				h.KeyPress(0, ui.KeySpace)
			} else if via == "pointer" {
				h.Press(p, 0)
			}
			h.Advance(140 * time.Millisecond)
			if open.Peek() {
				t.Fatal("opened before release")
			}
			if via != "pointer" {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(p)
			}
			if !open.Peek() {
				t.Fatal("release did not open")
			}
		})
	}
}

func TestClusterFlushWithoutFocusTransfer(t *testing.T) {
	for _, from := range []string{"item", "trigger", "keep"} {
		t.Run(from, func(t *testing.T) {
			open := ui.NewSignal(true)
			var trigger ui.Element
			calls := 0
			h := testkit.New(t, func() {
				ui.Row().Style(fillCenter()).Children(func() {
					ui.Button("Other")
					trigger = actioncluster.Cluster(open, []actioncluster.Item{{ID: "run", Label: "Run", Shortcut: "a", KeepOpen: from == "keep", OnAction: func() {
						calls++
						if from == "keep" {
							open.Set(false)
						}
						ui.Flush()
					}}}, actioncluster.Options{Label: prop.Str("Actions")})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			h.Frame()
			if from == "trigger" {
				trigger.Focus()
				h.Key(0, ui.KeyA)
			} else {
				h.MustFocus("Run")
				h.Key(0, ui.KeyEnter)
			}
			h.Frame()
			if calls != 1 || open.Peek() || !trigger.Focused() {
				t.Fatalf("calls=%d open=%v focus=%v", calls, open.Peek(), trigger.Focused())
			}
			h.MustFocus("Other")
			h.Resize(520, 400)
			h.SettleFrames(3)
			if !h.Focused("Other") {
				t.Fatal("later resize took external focus")
			}
		})
	}
}

func TestKeyboardOpenWaitsForActions(t *testing.T) {
	for _, via := range []string{"resolve", "move", "close"} {
		t.Run(via, func(t *testing.T) {
			open := ui.NewSignal(false)
			var src *ui.AsyncSource[[]actioncluster.Item]
			var trigger ui.Element
			h := testkit.New(t, func() {
				items, source := ui.NewAsyncSource[[]actioncluster.Item]()
				src = source
				ui.Row().Style(fillCenter()).Children(func() {
					ui.Button("Other")
					trigger = actioncluster.Cluster(open, items, actioncluster.Options{Label: prop.Str("Actions")})
				})
			}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
			trigger.Focus()
			h.Key(0, ui.KeyDown)
			h.SettleFrames(2)
			switch via {
			case "move":
				h.MustFocus("Other")
			case "close":
				h.Key(0, ui.KeyEscape)
			}
			src.Resolve([]actioncluster.Item{{ID: "off", Label: "Disabled", Disabled: true}, {ID: "run", Label: "Run"}})
			h.SettleFrames(3)
			switch via {
			case "resolve":
				if !h.Focused("Run") {
					t.Fatal("first available action did not receive focus")
				}
			case "move":
				if !h.Focused("Other") {
					t.Fatal("late items took external focus")
				}
			case "close":
				if open.Peek() || !trigger.Focused() {
					t.Fatal("late items reopened or took focus")
				}
			}
		})
	}
}

func TestReopenWaitsForNewActions(t *testing.T) {
	open, changed := ui.NewSignal(false), ui.NewSignal(false)
	var trigger ui.Element
	var src *ui.AsyncSource[[]actioncluster.Item]
	h := testkit.New(t, func() {
		pending, source := ui.NewAsyncSource[[]actioncluster.Item]()
		src = source
		ui.Row().Style(fillCenter()).Children(func() {
			trigger = actioncluster.Cluster(open, func() []actioncluster.Item {
				if changed.Get() {
					return pending.Get()
				}
				return []actioncluster.Item{{ID: "save", Label: "Save first", OnAction: func() { t.Error("ran previous document action") }}}
			}, actioncluster.Options{Label: prop.Str("Actions")})
		})
	}, testkit.WithSize(480, 360))
	trigger.Focus()
	h.Key(0, ui.KeyDown)
	h.Advance(time.Second)
	if !h.Focused("Save first") {
		t.Fatal("first action not focused")
	}
	h.Key(0, ui.KeyEscape)
	changed.Set(true)
	h.Key(0, ui.KeyDown)
	h.SettleFrames(2)
	if h.Focused("Save first") {
		h.Key(0, ui.KeyEnter)
		t.Fatal("reopened stale action")
	}
	src.Resolve([]actioncluster.Item{{ID: "save", Label: "Save second"}})
	h.SettleFrames(3)
	if !h.Focused("Save second") {
		t.Fatal("new action not focused")
	}
}

func TestActionSelectionUnmountsTrigger(t *testing.T) {
	selected := ui.NewSignal(true)
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Row().Style(fillCenter()).Children(func() {
			ui.Show(selected, func() {
				actioncluster.Cluster(open, []actioncluster.Item{{ID: "next", Label: "Next", OnAction: func() { selected.Set(false) }}}, actioncluster.Options{Label: prop.Str("Actions")}).OnFocus(func(in bool) {
					if in {
						selected.Set(true)
					}
				})
			})
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	h.MustFocus("Next")
	h.Key(0, ui.KeyEnter)
	if selected.Peek() {
		t.Fatal("restoring trigger focus reverted selection")
	}
}

func TestClusterFocusWhenActionDisabled(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		for _, mode := range []string{"enabled", "external", "self", "all"} {
			t.Run(fmt.Sprintf("%s/reduced=%t", mode, reduced), func(t *testing.T) {
				open, busy := ui.NewSignal(false), ui.NewSignal(false)
				x := 40
				var c *ui.Context

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Shortcut(0, ui.KeyRight, func() { x++ })

					ui.Box().Style(s.Padding(80)).Children(func() {
						actioncluster.Cluster(open, func() []actioncluster.Item {
							return []actioncluster.Item{
								{
									ID:       "sync",
									Label:    "Sync",
									KeepOpen: true,
									Disabled: busy.Get(),
									OnAction: func() { busy.Set(true) },
								},
								{
									ID:       "history",
									Label:    "History",
									Disabled: mode == "all" && busy.Get(),
								},
							}
						}, actioncluster.Options{
							Layout: actioncluster.LayoutLineRight,
						})
					})
				}, testkit.WithSize(640, 320), testkit.WithReduceMotion(reduced))

				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyDown)

				if !h.Focused("Sync") || !c.FocusInOverlay() {
					t.Fatal("Sync not focused")
				}

				switch mode {
				case "external", "all":
					busy.Set(true)
					h.Frame()
				case "self":
					h.Key(0, ui.KeyEnter)
				}

				disabled := h.MustAccessNamed("Sync").Disabled
				if !open.Peek() || disabled != (mode != "enabled") || x != 40 {
					t.Fatal("bad setup")
				}

				if disabled && (h.Focused("Sync") || mode != "all" && !h.Focused("History")) {
					t.Fatal("focus did not leave the disabled row")
				}
				inside := c.FocusInOverlay()
				h.Key(0, ui.KeyRight)
				history := h.Focused("History")

				if !inside || x != 40 || mode != "all" && !history {
					t.Fatalf(
						"open=%t disabled=%t overlay=%t history=%t x=%d",
						open.Peek(), disabled, inside, history, x,
					)
				}
			})
		}
	}

}
func TestHoverSelectionDoesNotReactivateOldRow(t *testing.T) {
	for _, reduced := range []bool{true, false} {
		for _, keyboard := range []bool{false, true} {
			t.Run(fmt.Sprintf("reduced=%t/keyboard=%t", reduced, keyboard), func(t *testing.T) {
				active, open := ui.NewSignal(""), ui.NewSignal(false)
				var trace []string

				h := testkit.New(t, func() {
					ui.Row().Style(
						s.Size(s.Fill),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						ui.Button("File A").OnFocus(func(in bool) {
							if in {
								active.Set("A")
								trace = append(trace, "focus-A")
							}
						})

						actioncluster.Cluster(open, []actioncluster.Item{{
							ID:    "B",
							Label: "Open B",
							OnAction: func() {
								trace = append(trace, "action-"+active.Peek())
							},
						}}, actioncluster.Options{
							Label:     prop.Str("Actions"),
							HoverOpen: true,
							OnSelect: func(id string) {
								if open.Peek() {
									t.Error("still open in OnSelect")
								}
								active.Set(id)
								trace = append(trace, "select-"+id)
							},
						})

						ui.Button("Next")
					})
				}, testkit.WithSize(480, 360),
					testkit.WithReduceMotion(reduced))

				h.Key(0, ui.KeyTab)
				if !h.Focused("File A") || active.Peek() != "A" {
					t.Fatal("initial focus")
				}

				h.MoveTo(h.MustFind("Actions").Center())
				h.Advance(time.Second)
				if !open.Peek() {
					t.Fatal("hover did not open")
				}

				if keyboard {
					h.MustFocus("Open B")
					h.Key(0, ui.KeyEnter)
				} else {
					p := h.MustFind("Open B").Center()
					h.MoveTo(p)
					h.Press(p, 0)
					h.Advance(100 * time.Millisecond)
					h.Release(p)
				}
				h.Advance(time.Second)

				if active.Peek() != "B" || !h.Focused("Actions") ||
					len(trace) != 3 ||
					trace[1] != "select-B" ||
					trace[2] != "action-B" {
					t.Fatalf(
						"active=%s focusA=%t trigger=%t trace=%v",
						active.Peek(),
						h.Focused("File A"),
						h.Focused("Actions"),
						trace,
					)
				}

				h.Key(0, ui.KeyTab)
				if !h.Focused("Next") {
					t.Fatal("Tab missed Next")
				}
			})
		}
	}
}

func TestClusterScrolledAwayAfterSelection(t *testing.T) {
	scroll := ui.NewScrollState()
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		ui.ScrollView().Style(s.Size(s.Fill)).TrackScroll(scroll).Children(func() {
			ui.Column().Style(s.Height(1400), s.Padding(120)).Children(func() {
				actioncluster.Cluster(ui.NewSignal(true), []actioncluster.Item{{ID: "go", Label: "Go", OnAction: func() { scroll.ScrollTo(0, 800) }}}, actioncluster.Options{Label: prop.Str("Actions")})
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	h.MustFocus("Go")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(4)
	if scroll.Y() < 600 || c.Root().FocusWithin() {
		t.Fatalf("scroll=%v root focus=%t trigger focus=%t", scroll.Y(), c.Root().FocusWithin(), h.Focused("Actions"))
	}
}
