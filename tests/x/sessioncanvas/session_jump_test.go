package sessioncanvas_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

type jumpView struct {
	*ui.Tester
	state   sessioncanvas.State
	visible *ui.Signal[bool]
	height  *ui.Signal[float32]
	items   *ui.Signal[[]int]
}

func newJumpView(t *testing.T, target int) *jumpView {
	t.Helper()
	data := make([]int, 100)
	for i := range data {
		data[i] = i
	}
	v := &jumpView{
		visible: ui.NewSignal(true),
		height:  ui.NewSignal(float32(1200)),
		items:   ui.NewSignalFunc(data, slices.Equal[[]int]),
	}
	var prefs sessioncanvas.CompanionPrefs
	exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
	v.Tester = panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(v.visible, func() {
			sessioncanvas.ListCanvas(&v.state, v.items, func(n int) int { return n }, func(n int) {
				ui.Textf("Prompt %d", n).Style(s.Width(s.Fill), s.Height(func() float32 {
					if n == target-1 {
						return v.height.Get()
					}
					return 220
				}))
			}, sessioncanvas.Options{
				BodyPaddingTop: 56,
				Companion:      sessioncanvas.CompanionOptions{Prefs: &prefs, Cards: sampleCompanionCards(ui.NewSignal(false), ui.NewSignal(false), nil, nil)},
			}).Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
		})
	}, 1160, 680)
	v.Frame()
	if !v.state.ScrollToRow(target) {
		t.Fatal("jump failed")
	}
	return v
}

func (v *jumpView) top(t *testing.T, n int) float32 {
	t.Helper()
	for range 3 {
		v.Frame()
	}
	b, ok := v.Find(fmt.Sprintf("Prompt %d", n))
	if !ok {
		t.Fatalf("prompt %d is missing", n)
	}
	return b.Y - v.state.ScrollBounds().Y
}

func (v *jumpView) check(t *testing.T, n int, want float32) {
	t.Helper()
	if y := v.top(t, n); !almostEqual(y, want, 1) {
		t.Fatalf("prompt %d at %v, want %v", n, y, want)
	}
}

func TestSessionListCanvasJumpSurvivesPreviousRowMeasurement(t *testing.T) {
	v := newJumpView(t, 49)
	v.check(t, 49, 56)
	v.height.Set(32000)
	v.check(t, 49, 56)
	v.height.Set(1800)
	v.check(t, 49, 56)
	v.Scroll(v.state.ScrollBounds().Center(), 0, 140)
	v.check(t, 49, -84)
	v.state.FollowLatest()
	for range 4 {
		v.Frame()
	}
	if v.state.Scroll.Y() != v.state.Scroll.MaxY() {
		t.Fatal("did not reach the end")
	}
}

func TestSessionListCanvasJumpYieldsToScrolling(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []float32
	}{
		{"previous row", []float32{-240}},
		{"return from below", []float32{140, -200}},
		{"same position again", []float32{-32, 32}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newJumpView(t, 49)
			y := float32(56)
			v.check(t, 49, y)
			for _, dy := range tc.steps {
				v.Scroll(v.state.ScrollBounds().Center(), 0, dy)
				y -= dy
				v.check(t, 49, y)
			}
			// The reader now owns the position within the previous row.
			previous := v.top(t, 48)
			v.height.Set(1500)
			v.check(t, 48, previous)
			v.check(t, 49, y+300)
			v.height.Set(1200)
			v.check(t, 49, y)
			if !v.state.ScrollToRow(49) {
				t.Fatal("second jump failed")
			}
			v.check(t, 49, 56)
			v.height.Set(1800)
			v.check(t, 49, 56)
		})
	}
}

func TestSessionListCanvasJumpExit(t *testing.T) {
	for _, stage := range []string{"pending", "landed"} {
		t.Run(stage, func(t *testing.T) {
			v := newJumpView(t, 49)
			if stage == "landed" {
				v.check(t, 49, 56)
				v.height.Set(1500)
			}
			v.visible.Set(false)
			v.Frame()
			v.Advance(300 * time.Millisecond)
			if got := v.DisposedMemos(); len(got) > 0 {
				t.Fatalf("read retired list during exit: %v", got)
			}
		})
	}
}

func TestSessionListCanvasJumpNearEnd(t *testing.T) {
	v := newJumpView(t, 99)
	landed := v.top(t, 99)
	if landed <= 56 || landed >= v.state.ScrollBounds().H {
		t.Fatalf("last row did not land at the clamped end: %v", landed)
	}
	v.height.Set(1500)
	v.check(t, 99, landed)
	v.state.FollowLatest()
	v.items.Set(append(slices.Clone(v.items.Peek()), 100))
	v.check(t, 100, landed)
	v.height.Set(2000)
	v.check(t, 100, landed)
}

func TestSessionListCanvasJumpTracksIdentity(t *testing.T) {
	v := newJumpView(t, 49)
	v.check(t, 49, 56)
	initial := v.items.Peek()
	swapped := slices.Clone(initial)
	swapped[49], swapped[50] = swapped[50], swapped[49]
	v.items.Set(swapped)
	v.check(t, 50, 56)
	v.items.Set(initial)
	v.check(t, 49, 56)
	v.height.Set(1500)
	v.check(t, 49, 356)
}

func TestSessionListCanvasJumpYieldsToNewPosition(t *testing.T) {
	for _, name := range []string{"wheel", "scroll state"} {
		t.Run(name, func(t *testing.T) {
			v := newJumpView(t, 49)
			v.check(t, 49, 56)
			if name == "wheel" {
				v.SendScroll(v.state.ScrollBounds().Center(), ui.ScrollEvent{DY: -120})
				v.Advance(time.Second)
			} else {
				scroll := v.state.Scroll
				scroll.ScrollTo(0, scroll.Y()-120)
			}
			y := v.top(t, 49)
			if y < 57 || y > 360 {
				t.Fatalf("did not move up within the previous row: %v", y)
			}
			v.height.Set(1500)
			v.check(t, 49, y+300)
		})
	}
}

func TestSessionListHistoryBeforeLayout(t *testing.T) {
	for _, mode := range []string{"start", "end", "companion", "return"} {
		t.Run(mode, func(t *testing.T) {
			data := make([]int, 100)
			for i := range data {
				data[i] = i
			}
			items := ui.NewSignalFunc(data, slices.Equal[[]int])
			var state sessioncanvas.State
			shown := ui.NewSignal(true)
			o := sessioncanvas.Options{BodyPaddingTop: 56}
			if mode == "companion" {
				o.Companion.Cards = sampleCompanionCards(ui.NewSignal(false), ui.NewSignal(false), nil, nil)
			}
			tt := panelTester(t, func() {
				ui.Show(shown, func() {
					sessioncanvas.ListCanvas(&state, items, func(n int) int { return n }, func(n int) {
						ui.Textf("Prompt %d", n).Style(s.Height(220))
					}, o)
				})
			}, 1160, 680, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			frames := func() {
				for range 4 {
					tt.Frame()
				}
			}
			frames()
			want := float32(0)
			jump := state.ScrollToRow
			switch mode {
			case "companion":
				want = 56
			case "end":
				jump = state.ScrollToRowEnd
				want = state.ScrollBounds().H - 220
			}
			if !jump(49) {
				t.Fatal("jump failed")
			}
			if mode == "return" {
				frames()
				tt.Scroll(state.ScrollBounds().Center(), 0, 72)
				frames()
				b, ok := tt.Find("Prompt 49")
				if !ok || b.Y >= state.ScrollBounds().Y {
					t.Fatal("missing partial row")
				}
				want = b.Y - state.ScrollBounds().Y
				shown.Set(false)
				frames()
			}
			items.Set(append([]int{-3, -2, -1}, data...))
			shown.Set(true)
			tt.Frame()
			if mode == "return" {
				// TrackScroll applies the old numeric row on the first frame.
				if old, ok := tt.Find("Prompt 46"); !ok || !almostEqual(old.Y-state.ScrollBounds().Y, want, 1) {
					t.Errorf("first frame did not restore the numeric row: %v", old)
				}
				tt.Frame()
			}
			b, ok := tt.Find("Prompt 49")
			if got := b.Y - state.ScrollBounds().Y; !ok || !almostEqual(got, want, 1) {
				t.Fatalf("row 49 mounted=%t at %.1f, want %.1f", ok, got, want)
			}
		})
	}
}

func TestSessionListPendingNavigation(t *testing.T) {
	for _, action := range []string{"latest first", "latest last", "external first", "external last", "wheel", "keyboard", "removed", "empty", "refill"} {
		t.Run(action, func(t *testing.T) {
			v := newJumpView(t, 49)
			v.check(t, 49, 56)
			s := &v.state
			data := v.items.Peek()
			if action == "refill" {
				v.items.Set(nil)
				v.Frame()
				v.visible.Set(false)
				v.Advance(time.Second)
				v.items.Set(append([]int{-2, -1}, data...))
				v.visible.Set(true)
				for range 4 {
					v.Frame()
				}
				if s.Scroll.Y() != 0 {
					t.Fatalf("restored stale row after empty list: %v", s.Scroll.Y())
				}
				return
			}
			if action == "latest first" {
				s.FollowLatest()
			}
			if action == "external first" {
				s.Scroll.ScrollTo(0, 0)
			}
			if action == "keyboard" {
				v.MoveTo(s.ScrollBounds().Center())
			}
			s.ScrollToRow(75)
			switch action {
			case "latest first", "external first":
				v.check(t, 75, 56)
				return
			case "latest last":
				s.FollowLatest()
			case "external last":
				s.Scroll.ScrollTo(0, 0)
				v.Resize(1160, 540)
			case "keyboard":
				v.Key(0, ui.KeyDown)
				if got := v.top(t, 49); got >= 56 {
					t.Fatalf("keyboard did not take over %v", got)
				}
				return
			case "wheel":
				v.Scroll(s.ScrollBounds().Center(), 0, 80)
				v.check(t, 49, -24)
				return
			case "removed":
				v.items.Set(slices.Delete(slices.Clone(data), 75, 76))
				v.check(t, 49, 56)
				return
			case "empty":
				v.items.Set(nil)
				v.Frame()
				v.items.Set(data)
			}
			for range 4 {
				v.Frame()
			}
			if action == "latest last" {
				if !s.AtEnd() {
					t.Fatal("newer follow lost")
				}
			} else if s.Scroll.Y() != 0 {
				t.Fatalf("newer position lost: %v", s.Scroll.Y())
			}
		})
	}
}

func TestFollowLatestBeforeUnmount(t *testing.T) {
	v := newJumpView(t, 49)
	v.check(t, 49, 56)
	v.state.FollowLatest()
	v.visible.Set(false)
	v.Advance(time.Second)
	v.visible.Set(true)
	for range 4 {
		v.Frame()
	}
	if !v.state.AtEnd() {
		t.Fatalf("lost follow at %v", v.state.Scroll.Y())
	}
}

func TestRowJumpInterruptsAnimation(t *testing.T) {
	v := newJumpView(t, 49)
	v.check(t, 49, 56)
	scroll := v.state.Scroll
	scroll.ScrollTo(0, scroll.MaxY(), ui.Animation{Duration: time.Second})
	v.Frame()
	v.Advance(400 * time.Millisecond)
	if !scroll.Scrolling() {
		t.Fatal("no animation")
	}
	if !v.state.ScrollToRow(8) {
		t.Fatal("jump failed")
	}
	v.check(t, 8, 56)
	if scroll.Scrolling() {
		t.Error("animation still active")
	}
}

func TestFollowAcrossNavigation(t *testing.T) {
	for _, mode := range []string{"pending", "moving", "external"} {
		t.Run(mode, func(t *testing.T) {
			v := newJumpView(t, 49)
			v.check(t, 49, 56)
			scroll := v.state.Scroll
			switch mode {
			case "pending":
				scroll.ScrollTo(0, 0)
			case "moving":
				scroll.ScrollTo(0, 0, ui.Animation{Duration: time.Second})
				v.Frame()
				v.Advance(200 * time.Millisecond)
			}
			v.state.FollowLatest()
			ui.Flush()
			v.visible.Set(false)
			v.Frame()
			v.Advance(time.Second)
			if mode == "external" {
				scroll.ScrollTo(0, 120)
			}
			v.visible.Set(true)
			for range 4 {
				v.Frame()
			}
			if mode == "external" {
				if !almostEqual(scroll.Y(), 120, 1) {
					t.Fatalf("external position lost: %v", scroll.Y())
				}
			} else if !v.state.AtEnd() {
				t.Fatalf("lost follow at %v/%v", scroll.Y(), scroll.MaxY())
			}
		})
	}
}

func TestCanvasFollowBeforeLayout(t *testing.T) {
	for _, external := range []bool{false, true} {
		var a, b sessioncanvas.State
		active := ui.NewSignal(&a)
		tt := panelTester(t, func() {
			ui.DynamicOn(active.Get, func(st *sessioncanvas.State) {
				sessioncanvas.Canvas(st, sessioncanvas.Options{Body: func() { ui.Text("Body").Style(s.Height(3000)) }})
			})
		}, 800, 600)
		tt.Frame()
		if a.Scroll.MaxY() <= 0 {
			t.Fatal("not scrollable")
		}
		a.FollowLatest()
		active.Set(&b)
		tt.Frame()
		if external {
			a.Scroll.ScrollTo(0, 120)
		}
		active.Set(&a)
		tt.Frame()
		tt.Frame()
		if external {
			if a.Scroll.Y() != 120 {
				t.Errorf("external position lost: %v", a.Scroll.Y())
			}
		} else if !a.AtEnd() {
			t.Errorf("lost follow at %v", a.Scroll.Y())
		}
	}
}

func TestRowJumpSupersedesQueuedAnimation(t *testing.T) {
	v := newJumpView(t, 49)
	v.check(t, 49, 56)
	scroll := v.state.Scroll
	scroll.ScrollTo(0, scroll.MaxY(), ui.Animation{Duration: time.Second})
	if !v.state.ScrollToRow(8) {
		t.Fatal("jump failed")
	}
	v.check(t, 8, 56)
	if scroll.Scrolling() {
		t.Error("old animation still playing")
	}
}

func TestRapidSessionSwitchKeepsLatestRequest(t *testing.T) {
	var a, b sessioncanvas.State
	active := ui.NewSignal(&a)
	data := make([]int, 100)
	for i := range data {
		data[i] = i
	}
	tt := panelTester(t, func() {
		ui.DynamicOn(active.Get, func(st *sessioncanvas.State) {
			sessioncanvas.ListCanvas(st, data, func(n int) int { return n }, func(n int) {
				ui.Textf("Prompt %d", n).Style(s.Height(220))
			}, sessioncanvas.Options{})
		})
	}, 800, 600)
	tt.Frame()
	a.FollowLatest()
	for _, st := range []*sessioncanvas.State{&b, &a, &b, &a} {
		active.Set(st)
		ui.Flush()
	}
	for range 4 {
		tt.Frame()
	}
	if !a.AtEnd() || b.Scroll == nil {
		t.Fatalf("session A at %v/%v after rapid switch", a.Scroll.Y(), a.Scroll.MaxY())
	}
}
