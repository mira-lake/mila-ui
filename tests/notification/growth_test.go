package notification_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleStackActionGrowth(t *testing.T) {
	for _, corner := range []struct {
		name      string
		placement notification.Placement
	}{{"top", notification.TopEnd}, {"bottom", notification.BottomEnd}} {
		for _, mode := range []string{"single", "folded", "hover", "keyboard", "reduced"} {
			t.Run(corner.name+"/"+mode, func(t *testing.T) {
				var state notification.State
				h := testkit.New(t, func() {
					notification.Viewport(&state, notification.ViewportOptions{
						Stack:     notification.StackCollapsible,
						Placement: corner.placement,
					})
				}, testkit.WithSize(720, 520), testkit.WithReduceMotion(mode == "reduced"))
				if mode != "single" {
					state.Show(notification.Notice{Title: "Prior", Action: "Review", Duration: -1})
				}
				job := notification.Notice{ID: "job", Title: "Indexing", Description: "Scanning the workspace.", Tone: notification.Info, Duration: -1}
				state.Show(job)
				h.Frame()
				h.Advance(500 * time.Millisecond)
				switch mode {
				case "hover":
					h.MustHover(job.Title)
				case "keyboard":
					h.Key(0, ui.KeyTab)
				}
				h.Advance(500 * time.Millisecond)
				bounds := func(role ui.AccessRole, label string) ui.Rect {
					t.Helper()
					a, ok := h.AccessByRole(role, label)
					if !ok || a.Offscreen || a.Bounds.Empty() {
						t.Fatalf("missing visible %q", label)
					}
					return a.Bounds
				}
				edge := func(r ui.Rect) float32 {
					if corner.placement == notification.BottomEnd {
						return r.Y + r.H
					}
					return r.Y
				}
				initial := bounds(ui.RoleStatus, job.Title)
				title := bounds(ui.RoleText, job.Title)
				actions := 0
				done := notification.Notice{ID: job.ID, Title: "Archive ready", Description: "Search is available.", Tone: notification.Success, Action: "Open", ShowProgress: true, OnAction: func() { actions++ }}
				state.Show(done)
				var intermediate bool
				var heights []float32
				for range 24 {
					h.Frame()
					card := bounds(ui.RoleStatus, done.Title)
					heading := bounds(ui.RoleText, done.Title)
					if math.Abs(float64(edge(card)-edge(initial))) > 0.5 || math.Abs(float64(heading.H-title.H)) > 0.5 || heading.Y <= card.Y {
						t.Fatalf("anchor or title changed during growth: card=%v heading=%v, originally %v %v", card, heading, initial, title)
					}
					if _, ok := h.AccessByRole(ui.RoleButton, "Review"); ok != (mode == "hover" || mode == "keyboard") {
						t.Fatal("update changed stack expansion")
					}
					if a, ok := h.AccessByRole(ui.RoleButton, "Open"); ok {
						r := a.Bounds
						if a.Offscreen || math.Abs(float64(r.H-theme.ControlHeightSmall)) > 0.5 || r.Y+r.H >= card.Y+card.H {
							t.Fatalf("partially visible action %v in card %v", r, card)
						}
					} else if mode == "reduced" {
						t.Fatal("reduced motion deferred the action")
					}
					heights = append(heights, card.H)
				}
				final := bounds(ui.RoleStatus, done.Title)
				for _, height := range heights {
					if height > initial.H+1 && height < final.H-1 {
						intermediate = true
					}
				}
				if final.H <= initial.H || intermediate == (mode == "reduced") {
					t.Fatalf("unexpected growth from %v to %v: %v", initial.H, final.H, heights)
				}
				action := bounds(ui.RoleButton, "Open")
				if mode == "keyboard" {
					h.Key(ui.Shift, ui.KeyTab)
					if !h.Focused("Open") {
						t.Fatal("action did not precede the focused close button")
					}
					h.Key(0, ui.KeyEnter)
				} else {
					h.ClickAt(ui.Point{X: action.Center().X, Y: action.Y + action.H - 2})
				}
				if h.HasText(done.Title) || actions != 1 {
					t.Fatalf("action fired %d times, expected one dismissal", actions)
				}
			})
		}
	}
}

func TestCollapsibleStackFocusDuringGrowth(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{Stack: notification.StackCollapsible})
	}, testkit.WithSize(720, 520))
	h.SetLocale("en")
	state.Show(notification.Notice{ID: "job", Title: "Indexing", Duration: -1})
	state.Show(notification.Notice{Title: "Other", Action: "Review", Duration: -1})
	h.Frame()
	h.Advance(500 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	h.Advance(500 * time.Millisecond)
	if !h.Focused("Review") {
		t.Fatal("failed to focus front action")
	}
	state.Show(notification.Notice{ID: "job", Title: "Done", Action: "Open", Duration: -1})
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.Advance(500 * time.Millisecond)
	if !h.Focused("Close notification") {
		t.Fatal("focus did not move to the available close button during growth")
	}
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Open") {
		t.Fatal("the revealed action is not reachable from Close")
	}
}

func TestCollapsibleActionLayoutCommit(t *testing.T) {
	for _, corner := range []struct {
		name      string
		placement notification.Placement
	}{{"top", notification.TopEnd}, {"bottom", notification.BottomEnd}} {
		for _, mode := range []string{"coarse", "hide", "hover", "keyboard"} {
			t.Run(corner.name+"/"+mode, func(t *testing.T) {
				var state notification.State
				h := testkit.New(t, func() {
					notification.Viewport(&state, notification.ViewportOptions{
						Stack: notification.StackCollapsible, Placement: corner.placement,
					})
				}, testkit.WithSize(720, 520))
				front := notification.Notice{ID: "front", Title: "Archive", Duration: -1}
				back := notification.Notice{ID: "back", Title: "Upload", Duration: -1}
				expanded := mode == "hover" || mode == "keyboard"
				if expanded {
					state.Show(back)
				}
				state.Show(front)
				h.Frame()
				testkit.Settle(t, h, 120)
				switch mode {
				case "hover":
					h.MustHover(front.Title)
				case "keyboard":
					h.Key(0, ui.KeyTab)
				}
				testkit.Settle(t, h, 120)
				bounds := func(role ui.AccessRole, label string) ui.Rect {
					t.Helper()
					a, ok := h.AccessByRole(role, label)
					if !ok || a.Offscreen || a.Bounds.Empty() {
						t.Fatalf("missing visible %q", label)
					}
					return a.Bounds
				}
				edge := func(card ui.Rect) float32 {
					if corner.placement == notification.BottomEnd {
						return card.Y + card.H
					}
					return card.Y
				}
				initial := bounds(ui.RoleStatus, front.Title)
				check := func() ui.Rect {
					t.Helper()
					card := bounds(ui.RoleStatus, front.Title)
					if math.Abs(float64(edge(card)-edge(initial))) > 0.001 {
						t.Fatalf("anchor moved from %v to %v", initial, card)
					}
					for _, job := range []notification.Notice{front, back} {
						if job.ID == back.ID && !expanded {
							continue
						}
						r := bounds(ui.RoleStatus, job.Title)
						title := bounds(ui.RoleText, job.Title)
						if title.Y <= r.Y || title.Y+title.H >= r.Y+r.H {
							t.Fatalf("title %v clipped by %v", title, r)
						}
						if job.Action != "" {
							if b, ok := h.AccessByRole(ui.RoleButton, job.Action); ok && (b.Offscreen || b.Bounds.H != theme.ControlHeightSmall || b.Bounds.Y+b.Bounds.H >= r.Y+r.H) {
								t.Fatalf("action %v clipped by %v", b.Bounds, r)
							}
						}
					}
					return card
				}
				// Reverse before the action is visible. A second update to the
				// same target must not restart or jump the new transition.
				front.Action = "Open"
				state.Show(front)
				h.SettleFrames(2)
				growing := check()
				front.Action = ""
				state.Show(front)
				h.Frame()
				shrinking := check()
				if shrinking.H <= initial.H || shrinking.H >= growing.H {
					t.Fatalf("abrupt reversal: %v -> %v -> %v", initial, growing, shrinking)
				}
				for _, adding := range []bool{true, false} {
					front.Action, back.Action = "", ""
					if adding {
						front.Action, back.Action = "Open", "Retry"
					}
					start := h.Now()
					state.Show(front)
					if expanded {
						state.Show(back)
					}
					h.Frame()
					mid := check()
					state.Show(front)
					if !adding && (h.HasText("Open") || h.HasText("Retry")) {
						t.Fatal("removed action remained visible")
					}
					if mode == "hide" {
						h.SetWindowHidden(true)
						check()
						h.SetWindowHidden(false)
					} else {
						for h.Now().Sub(start) < theme.DurationNormal {
							if mode == "coarse" {
								// Advance also renders a final 16 ms frame.
								h.Advance(15 * time.Millisecond)
							} else {
								h.Frame()
							}
							check()
						}
					}
					end := check()
					if h.Animating() || (adding && end.H <= mid.H) || (!adding && end.H != initial.H) {
						t.Fatalf("action did not settle on its final layout: adding=%v mid=%v end=%v animating=%v", adding, mid, end, h.Animating())
					}
					if adding {
						bounds(ui.RoleButton, front.Action)
						if expanded {
							bounds(ui.RoleButton, back.Action)
						}
					}
					h.AssertBudget("restore reflow", testkit.Budget{Arranged: testkit.Zero}, h.Frame)
					h.AssertZeroIdleRepaints(12)
				}
			})
		}
	}
}

func TestCollapsibleActionTucked(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{Stack: notification.StackCollapsible})
	}, testkit.WithSize(720, 520))
	job := notification.Notice{ID: "job", Title: "Archive", Duration: -1}
	front := notification.Notice{ID: "front", Title: "Upload", Duration: -1}
	state.Show(job)
	h.Frame()
	testkit.Settle(t, h, 120)
	job.Action = "Open"
	state.Show(job)
	h.Frame()
	if !h.Animating() || h.HasText(job.Action) {
		t.Fatal("action should start hidden")
	}
	state.Show(front)
	h.Frame()
	// Tucking the growing card finishes its row. Reopening immediately
	// must reveal the action without waiting for a second animation.
	h.MustHover(front.Title)
	if _, ok := h.AccessByRole(ui.RoleButton, job.Action); !ok {
		t.Fatal("reopened stack lost the action")
	}
	h.MoveTo(ui.Point{})
	testkit.Settle(t, h, 120)
	initial, _ := h.AccessByRole(ui.RoleStatus, front.Title)
	for _, label := range []string{"", "", "Review", "Review", "Open"} {
		job.Action = label
		state.Show(job)
		h.Frame()
		current, ok := h.AccessByRole(ui.RoleStatus, front.Title)
		if !ok || current.Bounds != initial.Bounds {
			t.Fatalf("tucked update moved the front card: %v -> %v", initial.Bounds, current.Bounds)
		}
		if label != "" {
			if _, ok := h.AccessByRole(ui.RoleButton, label); ok {
				t.Fatalf("tucked action %q is accessible", label)
			}
		}
		h.AssertZeroIdleRepaints(14)
	}
	h.MustHover(front.Title)
	testkit.Settle(t, h, 120)
	h.MustClick(job.Action)
	if h.HasText(job.Title) || !h.HasText(front.Title) {
		t.Fatal("action dismissed the wrong card")
	}
}

func TestExpandedStackRevealsNewNotice(t *testing.T) {
	for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
		var state notification.State
		h := testkit.New(t, func() { notification.Viewport(&state, notification.ViewportOptions{Placement: placement}) }, testkit.WithSize(640, 220))
		for _, title := range []string{"First", "Second", "Latest"} {
			n := notification.Notice{Title: title, Description: "Processing files", Duration: -1}
			if title == "Latest" {
				n.Duration = 0
			} else {
				n.Action = "Review"
				n.OnAction = func() {}
			}
			state.Show(n)
			h.Frame()
			h.Advance(500 * time.Millisecond)
		}
		a := h.MustAccessByRole(ui.RoleStatus, "Latest")
		if a.Offscreen || a.Bounds.Y < 0 || a.Bounds.Y+a.Bounds.H > 220 {
			t.Errorf("placement %d latest bounds=%v", placement, a.Bounds)
		}
	}
}

func TestExpandedStackFollowsOnlyIdleTail(t *testing.T) {
	for _, mode := range []string{"history", "scroll on arrival", "hover", "press", "focus", "remount", "remount midway", "tail", "automatic tail"} {
		t.Run(mode, func(t *testing.T) {
			var state notification.State
			var viewport ui.Element
			version := ui.NewSignal(0)
			height := float32(300)
			switch mode {
			case "history", "scroll on arrival", "remount", "remount midway", "tail", "automatic tail":
				height = 220
			}
			h := testkit.New(t, func() {
				ui.DynamicOn(version.Get, func(int) { viewport = notification.Viewport(&state, notification.ViewportOptions{}) })
			}, testkit.WithSize(640, height), testkit.WithReduceMotion(true))
			show := func(title string) {
				state.Show(notification.Notice{Title: title, Description: "Processing files", Action: "Review " + title, OnAction: func() {}, Duration: -1})
				if title == "Latest" && mode == "scroll on arrival" {
					viewport.ScrollTo(0, 0)
				}
				h.Frame()
				h.Frame()
			}
			show("First")
			show("Second")
			first := func() ui.Rect { return h.MustAccessByRole(ui.RoleStatus, "First").Bounds }
			point := h.MustAccessByRole(ui.RoleButton, "Review First").Bounds.Center()
			switch mode {
			case "history", "remount":
				viewport.ScrollTo(0, 0)
			case "remount midway":
				viewport.ScrollTo(0, 25)
			case "hover":
				h.MoveTo(point)
			case "press":
				h.PressButton(point, 0, 1)
				h.MoveTo(ui.Point{X: 10, Y: 10})
			case "focus":
				h.MustFocus("Review First")
			case "tail":
				viewport.ScrollTo(0, 1000)
			}
			h.Frame()
			before := first()
			if mode == "remount" || mode == "remount midway" {
				version.Set(1)
				h.Frame()
				h.Frame()
			} else {
				show("Latest")
			}
			if mode == "scroll on arrival" {
				if after := first(); after.H <= before.H {
					t.Errorf("scroll to top did not expose more of first card: %v to %v", before, after)
				}
			} else if mode == "tail" || mode == "automatic tail" {
				a := h.MustAccessByRole(ui.RoleStatus, "Latest")
				if a.Offscreen || a.Bounds.H < 100 {
					t.Errorf("latest clipped: %v", a.Bounds)
				}
			} else if after := first(); after != before || before.Empty() {
				t.Errorf("%s moved first card from %v to %v", mode, before, after)
			}
			if mode == "press" {
				h.ReleaseButton(point, 0)
			}
		})
	}
}

func TestArrivalBeforeTabKeepsFocusVisible(t *testing.T) {
	var st notification.State
	h := testkit.New(t, func() {
		notification.Viewport(&st, notification.ViewportOptions{})
	}, testkit.WithSize(640, 280))
	show := func(title string) {
		st.Show(notification.Notice{Title: title, Description: "Processing files", Duration: -1, Action: "Review " + title, OnAction: func() {}})
	}
	show("First")
	h.Advance(time.Second)
	show("Second")
	h.Advance(time.Second)
	if h.MustAccessByRole(ui.RoleButton, "Review First").Bounds.Empty() {
		t.Fatal("first action initially hidden")
	}

	show("Third")
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	a := h.MustAccessByRole(ui.RoleButton, "Review First")
	if !a.Focused || a.Offscreen || a.Bounds.Empty() {
		t.Fatalf("focused=%t offscreen=%t bounds=%v", a.Focused, a.Offscreen, a.Bounds)
	}
}
