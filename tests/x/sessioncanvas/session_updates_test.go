package sessioncanvas_test

import (
	"fmt"
	"image"
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestEnvFooterPressAcrossEmpty(t *testing.T) {
	node := ui.NewSignal("a")
	calls := 0
	tt := panelTester(t, func() {
		sessioncanvas.EnvFooter(sessioncanvas.EnvFooterOptions{Node: node.Get, OnHide: func() { calls++ }})
	}, 320, 120)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Hide environment bar")
	if !ok {
		t.Fatal("missing hide")
	}
	pt := btn.Bounds.Center()
	tt.Press(pt, 0)
	node.Set("")
	tt.Frame()
	node.Set("b")
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if calls != 0 {
		t.Error("stale release")
	}
	clickNamed(t, tt, "Hide environment bar")
	if calls != 1 {
		t.Errorf("calls=%d", calls)
	}
}

func TestCachePolicyHostSelection(t *testing.T) {
	for _, callback := range []bool{false, true} {
		var st sessioncanvas.CachePolicyState
		mode := ui.NewSignal(sessioncanvas.CachePolicyAutoCompact)
		var request func(sessioncanvas.CachePolicyMode)
		if callback {
			request = func(sessioncanvas.CachePolicyMode) {}
		}
		tt := panelTester(t, func() {
			sessioncanvas.CachePolicyControl(&st, sessioncanvas.CachePolicyOptions{Mode: mode.Get, OnChange: request})
		}, 400, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		clickNamed(t, tt, "Choose cache policy")
		clickNamed(t, tt, "Keep warm")
		st.Refresh()
		tt.Frame()
		clickNamed(t, tt, "Choose cache policy")
		check := func(want string) {
			t.Helper()
			for _, a := range tt.AccessAll() {
				if a.Name == want && a.Checked {
					return
				}
			}
			t.Errorf("expected checked %s", want)
		}
		check("Auto compact")
		mode.Set(sessioncanvas.CachePolicyKeepWarm)
		tt.Frame()
		check("Keep warm")
	}
}

func TestSessionCardUpdates(t *testing.T) {
	workers := ui.NewSignal(2)
	duration := strings.Repeat("1", 100)
	var wc, pc int
	tt := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			sessioncanvas.CompanionCollabCard(ui.NewSignal(true), func() []sessioncanvas.WorkerItem {
				wc++
				n := workers.Get()
				return []sessioncanvas.WorkerItem{
					{ID: "a", Title: "Title", Duration: duration, Completed: n < 1},
					{ID: "a"},
					{ID: "b", Title: "Other", Completed: n < 2},
				}
			}, sessioncanvas.CompanionCollabCardOptions{Labels: sessioncanvas.CompanionCollabCardLabels{ActiveCount: prop.Str("running")}})
			sessioncanvas.CompanionPlanCard(ui.NewSignal(true), func() []todo.Item {
				pc++
				return []todo.Item{{ID: "a", Title: fmt.Sprint("Plan ", workers.Get())}}
			}, sessioncanvas.CompanionPlanCardOptions{})
		})
	}, 340, 560)
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RoleButton, "Title")
	d, found := tt.Find(duration)
	if !ok || !found || d.X+d.W > b.Bounds.X+b.Bounds.W-14 {
		t.Errorf("duration=%v row=%v", d, b.Bounds)
	}
	for n, want := range []string{"2 running", "1 running", "2"} {
		if n > 0 {
			wc, pc = 0, 0
			workers.Set(2 - n)
			tt.Frame()
		}
		t.Logf("worker reads=%d plan reads=%d", wc, pc)
		if wc != 1 || pc != 1 {
			t.Error("duplicate reads")
		}
		if !tt.HasText(want) || !tt.HasText(fmt.Sprint("Plan ", 2-n)) {
			t.Errorf("want %s, texts=%v", want, tt.Texts())
		}
	}
}

func BenchmarkSessionCardUpdate(b *testing.B) {
	rev := ui.NewSignal(0)
	var wc, pc int
	entries := make([]sessioncanvas.WorkerItem, 24)
	for i := range entries {
		entries[i] = sessioncanvas.WorkerItem{ID: fmt.Sprint(i), Title: "Build"}
	}
	tt := panelTester(b, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			sessioncanvas.CompanionCollabCard(ui.NewSignal(true), func() []sessioncanvas.WorkerItem {
				wc++
				rows := append([]sessioncanvas.WorkerItem(nil), entries...)
				rows[0].Duration = fmt.Sprint(rev.Get())
				return rows
			}, sessioncanvas.CompanionCollabCardOptions{})
			sessioncanvas.CompanionPlanCard(ui.NewSignal(true), func() []todo.Item {
				pc++
				return []todo.Item{{ID: "a", Title: fmt.Sprint(rev.Get())}}
			}, sessioncanvas.CompanionPlanCardOptions{})
		})
	}, 340, 1200)
	tt.Frame()
	wc, pc = 0, 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := 1; i <= b.N; i++ {
		rev.Set(i)
		tt.Frame()
	}
	b.ReportMetric(float64(wc)/float64(b.N), "worker-reads/op")
	b.ReportMetric(float64(pc)/float64(b.N), "plan-reads/op")
}

func TestLaunchSettlesAfterMount(t *testing.T) {
	var st sessioncanvas.LaunchState
	active := ui.NewSignal(false)
	var prompt, session bool
	ended := 0
	tt := panelTester(t, func() {
		sessioncanvas.LaunchCanvas(&st, sessioncanvas.LaunchCanvasOptions{Active: active.Get,
			Composer:    func() { prompt = true; ui.OnCleanup(func() { prompt = false }); ui.Text("Prompt") },
			SessionView: func() { session = true; ui.Text("Session") },
			OnTransitionEnd: func() {
				ended++
				if !session || prompt {
					t.Errorf("session=%v prompt=%v", session, prompt)
				}
			}})
	}, 580, 440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	active.Set(true)
	tt.Frame()
	if ended != 1 {
		t.Fatal(ended)
	}
}

func TestLaunchTransparentAndReset(t *testing.T) {
	for _, reset := range []bool{true, false} {
		var st sessioncanvas.LaunchState
		active := ui.NewSignal(false)
		calls, ended := 0, 0
		tt := panelTester(t, func() {
			sessioncanvas.LaunchCanvas(&st, sessioncanvas.LaunchCanvasOptions{Active: active.Get, ExitDuration: 1200 * time.Millisecond, SessionView: func() {
				button.Button("Go", button.Options{}).Style(s.Size(s.Fill)).OnClick(func() { calls++ })
			}, OnTransitionEnd: func() { ended++ }})
		}, 580, 440)
		tt.Frame()
		tt.Frame()
		active.Set(true)
		tt.Frame()
		pt := ui.Point{X: 250, Y: 200}
		tt.ClickAt(pt)
		tt.Key(0, ui.KeyTab)
		if calls != 0 || tt.Focused("Go") {
			t.Error("transparent input")
		}
		tt.Advance(60 * time.Millisecond)
		if reset {
			st.Reset()
		} else {
			tt.SetWindowActive(false)
		}
		tt.Frame()
		tt.Frame()

		if tt.FrameRequested() || tt.Timers() != 0 || reset && ended != 0 || !reset && ended != 1 {
			t.Errorf("reset=%t pending=%v timers=%d ended=%d", reset, tt.FrameRequested(), tt.Timers(), ended)
		}
		tt.SetWindowActive(true)
		tt.Advance(2 * time.Second)
		calls = 0
		tt.ClickAt(pt)
		if calls != 1 {
			t.Errorf("visible clicks=%d", calls)
		}
	}
}

func TestSessionJumpAtLayoutChange(t *testing.T) {
	for _, early := range []bool{true, false} {
		var st sessioncanvas.State
		data := make([]int, 100)
		for i := range data {
			data[i] = i
		}
		height := ui.NewSignal(float32(40))
		tt := panelTester(t, func() {
			sessioncanvas.ListCanvas(&st, data, func(i int) int { return i }, func(i int) { ui.Textf("Row %d", i).Style(s.Height(120)) }, sessioncanvas.Options{
				BodyPaddingTop: 56,
				BottomDock:     func() { ui.Box().Style(s.Height(height)) },
				Companion:      sessioncanvas.CompanionOptions{Cards: companionTestCards(nil)},
			})
			if early && (!st.ScrollToRow(21) || !st.ScrollToRow(49)) {
				t.Error("initial jump rejected")
			}
		}, 1060, 620)
		if !early {
			tt.Frame()
			height.Set(280)
			if !st.ScrollToRow(49) {
				t.Fatal("jump failed")
			}
		}
		for range 4 {
			tt.Frame()
		}
		b, ok := tt.Find("Row 49")
		if !ok || !almostEqual(b.Y-st.ScrollBounds().Y, 56, 1) {
			t.Errorf("early=%v row=%v track=%v", early, b, st.ScrollBounds())
		}
	}
}

func TestSessionCardsReleaseOldSource(t *testing.T) {
	type payload [1024]byte
	makeWorker := func(data *payload) sessioncanvas.WorkerItem {
		return sessioncanvas.WorkerItem{ID: "a", Title: "Title", OnClick: func() { data[0]++ }}
	}
	first := new(payload)
	initial := []sessioncanvas.WorkerItem{makeWorker(first)}
	plan := []todo.Item{{ID: "step", Title: "Step"}}
	oldWorker, oldPlan, oldCallback := weak.Make(&initial[0]), weak.Make(&plan[0]), weak.Make(first)
	rows := ui.NewSignalFunc(initial, nil)
	items := ui.NewSignalFunc(plan, nil)
	first, initial, plan = nil, nil, nil
	tt := panelTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			sessioncanvas.CompanionCollabCard(ui.NewSignal(true), rows, sessioncanvas.CompanionCollabCardOptions{})
			sessioncanvas.CompanionPlanCard(ui.NewSignal(true), items, sessioncanvas.CompanionPlanCardOptions{})
		})
	}, 420, 520)
	tt.Frame()
	current := new(payload)
	rows.Set([]sessioncanvas.WorkerItem{makeWorker(current)})
	items.Set(nil)
	for range 3 {
		tt.Frame()
		runtime.GC()
	}
	if oldWorker.Value() != nil || oldPlan.Value() != nil || oldCallback.Value() != nil {
		t.Errorf("retained worker=%v plan=%v callback=%v", oldWorker.Value() != nil, oldPlan.Value() != nil, oldCallback.Value() != nil)
	}
	clickNamed(t, tt, "Title")
	if current[0] != 1 {
		t.Error("latest callback not called")
	}
}

func TestLaunchBackdropObservesForegroundInput(t *testing.T) {
	var st sessioncanvas.LaunchState
	clicks := 0
	tt := panelTester(t, func() {
		sessioncanvas.LaunchCanvas(&st, sessioncanvas.LaunchCanvasOptions{
			MaxWidth: 180,
			Composer: func() {
				button.Button("Start", button.Options{}).OnClick(func() { clicks++ })
			},
		})
	}, 600, 400)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Start")
	if !ok {
		t.Fatal("missing launch button")
	}
	rest := testkit.CloneRGBA(tt.Image())
	cell := image.Rect(75, 155, 150, 235)
	tt.MoveTo(ui.Point{X: 112, Y: 195})
	tt.Frame()
	if diffCountInRect(rest, tt.Image(), cell) == 0 {
		t.Fatal("hover over open space did not light the backdrop")
	}
	pt := btn.Bounds.Center()
	tt.MoveTo(pt)
	tt.Frame()
	if diffCountInRect(rest, tt.Image(), cell) == 0 {
		t.Fatal("entering the button should start a fade")
	}
	tt.Press(pt, 0)
	tt.Frame()
	if diffCountInRect(rest, tt.Image(), cell) != 0 {
		t.Error("foreground press did not clear the fading cell")
	}
	tt.Release(pt)
	if clicks != 1 {
		t.Errorf("foreground clicks = %d, want 1", clicks)
	}
}
