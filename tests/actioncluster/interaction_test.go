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
	for _, via := range []string{"select", "action", "shortcut", "flush"} {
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
