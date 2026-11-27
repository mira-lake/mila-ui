package composer_test

import (
	"crypto/sha256"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func TestQueueUserReorderSources(t *testing.T) {
	for _, tc := range []struct {
		name, label string
		add         func(*composer.State) composer.TurnBlock
		movable     bool
	}{
		{"checked out", "#1 draft", func(s *composer.State) composer.TurnBlock {
			b := s.EnqueueBlock("draft", nil, nil)
			s.CheckoutBlock(b.ID)
			return b
		}, false},
		{"silent batch", "batch · 0/2", func(s *composer.State) composer.TurnBlock {
			return s.EnqueueBatch("batch", composer.BatchProgress{Total: 2, Status: composer.BatchSilent})
		}, false},
		{"callback", "Callback · update", func(s *composer.State) composer.TurnBlock {
			return s.EnqueueBlockWithPolicy("update", nil, nil, composer.TurnSourceAgentCallback, composer.QueuePriorityAgentFirst, false)
		}, false},
		{"ready batch", "batch · 2/2", func(s *composer.State) composer.TurnBlock {
			return s.EnqueueBatch("batch", composer.BatchProgress{Completed: 2, Total: 2, Status: composer.BatchReady})
		}, true},
	} {
		for _, input := range []string{"pointer", "keyboard"} {
			t.Run(tc.name+"/"+input, func(t *testing.T) {
				var source composer.TurnBlock
				f, tt := setupOrchestration(900, 480, func(f *orchFixture) {
					source = tc.add(f.state)
					f.state.EnqueueBarrier("/compact")
				})
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				a := queuePillBounds(t, tt, tc.label)
				b := queuePillBounds(t, tt, "/compact · Hard barrier")
				x, y := b.X+b.W-2, a.Y+a.H/2
				switch input {
				case "pointer":
					tt.Press(a.X+12, y)
					tt.Move(x, y)
					tt.Release(x, y)
				case "keyboard":
					tt.ClickAt(a.X+12, y)
					if !tt.Focused(tc.label) {
						t.Fatalf("could not focus %q", tc.label)
					}
					tt.Key(ui.Alt, ui.KeyRight)
				}
				wantIndex := 0
				if tc.movable {
					wantIndex = 1
				}
				if got := f.state.OrchestrationBlocks(); len(got) != 2 || got[wantIndex].ID != source.ID || f.changes != wantIndex || len(f.rejects) > 0 {
					t.Fatalf("after reordering %q: blocks=%v changes=%d rejects=%v", tc.label, got, f.changes, f.rejects)
				}
				if !tc.movable && !f.state.ReorderBlock(source.ID, 2) {
					t.Fatal("host could not reorder a user-locked block")
				}
			})
		}
	}
}

func TestQueueDragLosesSourceEligibility(t *testing.T) {
	var batch composer.TurnBlock
	ready := composer.BatchProgress{Completed: 2, Total: 2, Status: composer.BatchReady}
	f, tt := setupOrchestration(900, 480, func(f *orchFixture) {
		batch = f.state.EnqueueBatch("batch", ready)
		f.state.EnqueueBlock("next", nil, nil)
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "batch · 2/2")
	b := queuePillBounds(t, tt, "#1 next")
	x, y := b.X+b.W-2, a.Y+a.H/2
	tt.Press(a.X+12, y)
	tt.Move(x-10, y)
	f.state.UpdateBatch(batch.ID, composer.BatchProgress{Total: 2, Status: composer.BatchSilent})
	tt.Frame()
	f.state.UpdateBatch(batch.ID, ready)
	tt.Frame()
	tt.Move(x, y)
	tt.Release(x, y)
	if got := f.state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != batch.ID || f.changes != 0 || len(f.rejects) != 0 {
		t.Fatalf("release after batch changed: blocks=%v changes=%d rejects=%v", got, f.changes, f.rejects)
	}
}

func TestQueueRemovalSettlesInInactiveWindow(t *testing.T) {
	var state composer.State
	state.EnqueueBlock("first", nil, nil)
	builds := 0
	tt := newComposerTester(760, 480, false, func(c *ui.Context) {
		builds++
		composer.Composer(c, &state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
	})
	a := queuePillBounds(t, tt, "#1 first")
	tt.Move(a.X+12, a.Y+a.H/2)
	tt.Advance(200 * time.Millisecond)
	click(t, tt, "Remove block")
	if len(state.OrchestrationBlocks()) != 0 {
		t.Fatal("queue removal failed")
	}
	tt.SetWindowActive(false)
	before := builds
	tt.Advance(300 * time.Millisecond)
	if before != builds || tt.FramePending() {
		t.Fatalf("inactive window scheduled %d builds after removal", builds-before)
	}
}

func TestQueueDragRequiresEligiblePillAtPress(t *testing.T) {
	var batch composer.TurnBlock
	f, tt := setupOrchestration(900, 480, func(f *orchFixture) {
		batch = f.state.EnqueueBatch("batch", composer.BatchProgress{Total: 2})
		f.state.EnqueueBlock("next", nil, nil)
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "batch · 0/2")
	b := queuePillBounds(t, tt, "#1 next")
	// The user presses the painted silent batch before its ready update renders.
	f.state.UpdateBatch(batch.ID, composer.BatchProgress{Completed: 2, Total: 2, Status: composer.BatchReady})
	x, y := b.X+b.W-2, a.Y+a.H/2
	tt.Press(a.X+12, y)
	tt.Move(x, y)
	tt.Release(x, y)
	if got := f.state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != batch.ID || f.changes != 0 {
		t.Fatalf("press on silent batch reordered it on becoming ready: blocks=%v changes=%d", got, f.changes)
	}
}

func TestQueueKeyboardReorderRechecksCheckout(t *testing.T) {
	var state composer.State
	a := state.EnqueueBlock("first", nil, nil)
	state.EnqueueBlock("next", nil, nil)
	checkout, changes := false, 0
	tt := newComposerTester(900, 480, false, func(c *ui.Context) {
		composer.Composer(c, &state, composer.Options{
			Orchestration: composer.OrchestrationOptions{Enabled: true, OnChange: func() { changes++ }},
		})
		if checkout {
			checkout = false
			state.CheckoutBlock(a.ID)
		}
	})
	pill := queuePillBounds(t, tt, "#1 first")
	tt.ClickAt(pill.X+12, pill.Y+pill.H/2)
	if !tt.Focused("#1 first") {
		t.Fatal("first block did not receive focus")
	}
	checkout = true
	tt.Key(ui.Alt, ui.KeyRight)
	if got := state.OrchestrationBlocks(); !state.HasActiveCheckout() || got[0].ID != a.ID || changes != 0 {
		t.Fatalf("shortcut moved a block checked out before delivery: blocks=%v changes=%d", got, changes)
	}
}

func TestQueueNewPressIdentifiesItsOwnPill(t *testing.T) {
	f, tt := setupOrchestration(960, 480, func(f *orchFixture) {
		for _, name := range []string{"alpha", "beta", "gamma"} {
			f.state.EnqueueBlock(name, nil, nil)
		}
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "#1 alpha")
	b := queuePillBounds(t, tt, "#2 beta")
	g := queuePillBounds(t, tt, "#3 gamma")
	y := b.Y + b.H/2
	tt.Press(b.X+12, y)
	tt.Move(b.X+24, y)
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	// The previous release did not reach the window. The next press owns alpha.
	tt.Press(a.X+12, y)
	tt.Move(g.X+g.W-2, y)
	tt.Release(g.X+g.W-2, y)
	got := f.state.OrchestrationBlocks()
	if len(got) != 3 || got[2].Messages[0].Text != "alpha" || f.changes != 1 {
		t.Fatalf("fresh press moved the wrong block: blocks=%v changes=%d", got, f.changes)
	}
}

func TestQueueDragFeedbackClearsOnRetirement(t *testing.T) {
	for _, end := range []string{"read only", "escape", "reject"} {
		t.Run(end, func(t *testing.T) {
			var state composer.State
			state.EnqueueBlock("alpha", nil, nil)
			state.EnqueueBarrier("/compact")
			readOnly := false
			tt := newComposerTester(900, 480, false, func(c *ui.Context) {
				composer.Composer(c, &state, composer.Options{
					ReadOnly: readOnly, ReduceMotion: true,
					Orchestration: composer.OrchestrationOptions{Enabled: true},
				})
			})
			a := queuePillBounds(t, tt, "#1 alpha")
			b := queuePillBounds(t, tt, "/compact · Hard barrier")
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(a.X+12, y)
			tt.Move(x, y)
			if queuePillBounds(t, tt, "#1 alpha").X <= a.X {
				t.Fatal("source did not lift")
			}
			switch end {
			case "read only":
				readOnly = true
				tt.Frame()
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "reject":
				tt.Release(x, y)
			}
			// With reduced motion the retirement frame must already be settled.
			retired := sha256.Sum256(tt.Image().Pix)
			tt.Frame()
			if sha256.Sum256(tt.Image().Pix) != retired {
				t.Fatal("the drag feedback needed another external frame to clear")
			}
		})
	}
}
