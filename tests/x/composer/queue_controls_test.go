package composer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueHiddenTail(t *testing.T) {
	for _, input := range []string{"keyboard", "rtl", "drag"} {
		t.Run(input, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			a, b := st.EnqueueBlock("A", nil, nil), st.EnqueueBlock("B", nil, nil)
			ready := composer.BatchProgress{Status: composer.BatchReady}
			h, j := st.EnqueueBatch("H", ready), st.EnqueueBatch("J", ready)
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, HideBatchCards: true}})
			})
			key := ui.KeyRight
			if input == "rtl" {
				tt.SetDirection(ui.RightToLeft)
				tt.Frame()
				key = ui.KeyLeft
			}
			src, dst := queuePillBounds(t, tt, "#1 A"), queuePillBounds(t, tt, "#2 B")
			at := ui.Point{X: src.X + 12, Y: src.Y + src.H/2}
			if input == "drag" {
				tt.Press(at, 0)
				to := ui.Point{X: dst.X + dst.W - 2, Y: at.Y}
				tt.MoveTo(to)
				made := tt.Stats().Made
				st.UpdateBatch(h.ID, composer.BatchProgress{Status: composer.BatchReady, Summary: "changed"})
				tt.Frame()
				if n := tt.Stats().Made - made; n > 0 {
					t.Errorf("hidden batch created %d nodes", n)
				}
				tt.Release(to)
			} else {
				tt.ClickAt(at)
				tt.Key(ui.Alt, key)
			}
			blocks := st.OrchestrationBlocks()
			for i, id := range []string{b.ID, a.ID, h.ID, j.ID} {
				if blocks[i].ID != id {
					t.Fatalf("order=%v", blocks)
				}
			}
			st.PopNextBlock()
			if next, _ := st.NextDispatchableBlock(); next.ID != a.ID {
				t.Fatal("hidden batch dispatched too soon")
			}
		})
	}
}

func TestQueueSavePress(t *testing.T) {
	for _, toolbar := range []bool{true, false} {
		f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) { f.state.CheckoutBlock(f.state.EnqueueBlock("first", nil, nil).ID) })
		t.Cleanup(f.state.Close)
		var at ui.Point
		for _, n := range tt.AccessAll() {
			if n.Name == "Enter · Save" && n.Role == ui.RoleButton && (n.Bounds.W == n.Bounds.H) == toolbar {
				at = testkit.AccessCenter(n)
			}
		}
		if at.X == 0 {
			t.Fatal("missing save control")
		}
		tt.Press(at, 0)
		f.state.ReplaceDraft("replacement")
		tt.Frame()
		tt.Release(at)
		if !f.state.HasActiveCheckout() || f.state.OrchestrationBlocks()[0].Messages[0].Text != "first" {
			t.Errorf("stale save, toolbar=%v", toolbar)
			continue
		}
		tt.ClickAt(at)
		if f.state.HasActiveCheckout() {
			t.Error("fresh click failed")
		}
	}
}

func TestQueueCheckedSelection(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) { f.state.EnqueueBlock("a", nil, nil); f.state.EnqueueBlock("b", nil, nil) })
	t.Cleanup(f.state.Close)
	const manage = "Manage queue and batch merge"
	click(t, tt, manage)
	tt.MustClickRole(ui.RoleCheckBox, "#1 a")
	tt.MustClickRole(ui.RoleCheckBox, "#2 b")
	tt.Key(0, ui.KeyEscape)
	f.state.CheckoutBlock(f.state.OrchestrationBlocks()[0].ID)
	tt.Frame()
	click(t, tt, manage)
	if tt.MustAccessByRole(ui.RoleCheckBox, "#1 a").Checked || !tt.MustAccessByRole(ui.RoleCheckBox, "#2 b").Checked {
		t.Fatal("checkout did not retire just its selection")
	}
}

func TestQueueLiveMotion(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("first", nil, nil)
	reduced := ui.NewSignal(false)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		theme.WithReducedMotion(reduced, func() {
			composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	})
	tt.SetPreferences(ui.Preferences{})
	reduced.Set(true)
	tt.Advance(time.Second)
	r := queuePillBounds(t, tt, "#1 first")
	tt.MoveTo(ui.Point{X: r.X + 12, Y: r.Y + r.H/2})
	if tt.Animating() {
		t.Fatal("hover animated with reduced motion")
	}
}
func TestQueuePreviewDeadline(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("first", nil, nil)
		f.state.EnqueueBatch("work", composer.BatchProgress{})
	})
	t.Cleanup(f.state.Close)
	id := f.state.OrchestrationBlocks()[1].ID
	r := queuePillBounds(t, tt, "#1 first")
	tt.MoveTo(ui.Point{X: r.X + 12, Y: r.Y + r.H/2})
	tt.Advance(200 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(120 * time.Millisecond)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("missing fade")
	}
	for i := 1; i <= 8; i++ {
		tt.Advance(25 * time.Millisecond)
		f.state.UpdateBatch(id, composer.BatchProgress{Completed: i})
		tt.Frame()
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview outlived fade")
	}
}
func TestQueuePreviewResize(t *testing.T) {
	f, tt := setupOrchestration(t, 360, 480, func(f *orchFixture) { f.state.EnqueueBlock("first", nil, nil) })
	t.Cleanup(f.state.Close)
	tt.MustFocus("#1 first")
	tt.Frame()
	tt.Resize(210, 480)
	tt.Frame()
	r := tt.MustAccessByRole(ui.RoleTooltip, "").Bounds
	if r.X < 0 || r.X+r.W > 210 {
		t.Fatalf("preview=%v", r)
	}
}
func TestQueueEmptyOverview(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("first", nil, nil)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, Paused: prop.True}})
	})
	click(t, tt, "Manage queue and batch merge")
	st.PopNextBlock()
	tt.Frame()
	st.EnqueueBlock("again", nil, nil)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.AccessNamed("Clear all"); ok {
		t.Fatal("overview reopened")
	}
}
func TestQueueStreamingMenu(t *testing.T) {
	f, tt := setup(t, 680, 480, func(f *fixture) {
		f.status = composer.StatusStreaming
		f.sendModeVisibility = composer.SendModeWhenStreaming
	})
	t.Cleanup(f.state.Close)
	click(t, tt, "Queue")
	tt.MustAccessNamed("Interrupt")
	f.status = composer.StatusIdle
	f.update()
	tt.Frame()
	f.status = composer.StatusStreaming
	f.update()
	tt.Frame()
	if _, ok := tt.AccessNamed("Interrupt"); ok {
		t.Fatal("menu reopened")
	}
}
func TestQueuePlanDisabled(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.SetPlanMode(true)
	disabled := ui.NewSignal(false)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{Toolbar: composer.ToolbarOptions{Actions: func() []composer.ToolbarAction {
			return []composer.ToolbarAction{{ID: "plan", Label: "Plan", IsPlanMode: true, Disabled: disabled.Get()}}
		}}})
	})
	disabled.Set(true)
	tt.Frame()
	n := tt.MustAccessNamed("Plan mode active")
	tt.ClickAt(testkit.AccessCenter(n))
	if !st.PlanMode || !n.Disabled {
		t.Fatal("disabled plan toggled or enabled")
	}
}
func TestQueueUnknownUsage(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	calls := 0
	unknown := ui.NewSignal(true)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(st, composer.Options{UsageBorder: composer.UsageBorderOptions{Enabled: true, Unknown: unknown.Get, Remaining: func() float64 { calls++; return 11 }}})
	})
	calls = 0
	for range 10 {
		st.Refresh()
		tt.Frame()
	}
	if calls != 0 {
		t.Errorf("unknown reads=%d", calls)
	}
	unknown.Set(false)
	tt.Frame()
	if calls == 0 {
		t.Fatal("known usage not read")
	}
}
func BenchmarkQueueProgress(b *testing.B) {
	for _, hidden := range []bool{false, true} {
		name := "equivalent"
		if hidden {
			name = "hidden"
		}
		b.Run(name, func(b *testing.B) {
			st := composer.NewState()
			b.Cleanup(st.Close)
			p := composer.BatchProgress{Items: make([]string, 10000)}
			id := st.EnqueueBatch("work", p).ID
			var tt *testkit.Harness
			if hidden {
				for range 20 {
					st.EnqueueBlock("message", nil, nil)
				}
				tt = testkit.NewToolbar(b, 760, 480, false, func() {
					composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, HideBatchCards: true}})
				})
			}
			b.ReportAllocs()
			for b.Loop() {
				if hidden {
					p.Completed++
				}
				st.UpdateBatch(id, p)
				if hidden {
					tt.Frame()
				}
			}
		})
	}
}

func TestQueueOffscreenCheckout(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		f, tt := setupOrchestration(t, 490, 480, func(f *orchFixture) {
			f.state.EnqueueBlock("first", nil, nil)
			for range 6 {
				f.state.EnqueueBlock("next", nil, nil)
			}
		})
		t.Cleanup(f.state.Close)
		tt.MustFocus("#1 first")
		r := queuePillBounds(t, tt, "#1 first")
		tt.Scroll(ui.Point{X: r.X + 10, Y: r.Y + 10}, 2000, 0)
		tt.Frame()
		if !tt.MustAccessNamed("#1 first").Offscreen {
			t.Fatal("expected first pill outside viewport")
		}
		tt.Key(0, key)
		if f.state.HasActiveCheckout() {
			t.Errorf("offscreen checkout via %v", key)
		}
	}
}

func BenchmarkQueuePreviewHints(b *testing.B) {
	st := composer.NewState()
	b.Cleanup(st.Close)
	first := st.EnqueueBlock("first", nil, nil)
	for range 40 {
		st.MergeBlocks(st.EnqueueBlock("message", nil, nil).ID, first.ID)
	}
	tt := testkit.NewToolbar(b, 760, 480, false, func() {
		testkit.WithReducedMotion(func() {
			composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, OnSteer: func(composer.TurnBlock) {}}})
		})
	})
	tt.MoveTo(testkit.AccessCenter(tt.MustAccessNamed("#1 first")))
	a := testkit.AccessCenter(tt.MustAccessNamed("Withdraw to edit"))
	c := testkit.AccessCenter(tt.MustAccessNamed("Remove block"))
	b.ReportAllocs()
	for b.Loop() {
		tt.MoveTo(a)
		tt.MoveTo(c)
	}
}

func TestQueueProgressCopies(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	p := composer.BatchProgress{Total: 1, Completed: 2, Items: []string{"task"}}
	id := st.EnqueueBatch("work", p).ID
	for _, n := range []int{2, 1, 0} {
		p.Completed = n
		block, ok := st.UpdateBatch(id, p)
		if !ok || block.Batch.Completed != min(n, 1) {
			t.Fatal("incorrect normalization")
		}
		block.Batch.Items[0] = "result"
		p.Items[0] = "input"
		if st.OrchestrationBlocks()[0].Batch.Items[0] != "task" {
			t.Fatal("batch shares item storage")
		}
		p.Items[0] = "task"
	}
}
