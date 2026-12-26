package composer_test

import (
	"crypto/sha256"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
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
				f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
					source = tc.add(f.state)
					f.state.EnqueueBarrier("/compact")
				})
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				a := queuePillBounds(t, tt, tc.label)
				b := queuePillBounds(t, tt, "/compact · Hard barrier")
				x, y := b.X+b.W-2, a.Y+a.H/2
				switch input {
				case "pointer":
					tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
					tt.MoveTo(ui.Point{X: x, Y: y})
					tt.Release(ui.Point{X: x, Y: y})
				case "keyboard":
					tt.ClickAt(ui.Point{X: a.X + 12, Y: y})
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
	f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
		batch = f.state.EnqueueBatch("batch", ready)
		f.state.EnqueueBlock("next", nil, nil)
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "batch · 2/2")
	b := queuePillBounds(t, tt, "#1 next")
	x, y := b.X+b.W-2, a.Y+a.H/2
	tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x - 10, Y: y})
	f.state.UpdateBatch(batch.ID, composer.BatchProgress{Total: 2, Status: composer.BatchSilent})
	tt.Frame()
	f.state.UpdateBatch(batch.ID, ready)
	tt.Frame()
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Release(ui.Point{X: x, Y: y})
	if got := f.state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != batch.ID || f.changes != 0 || len(f.rejects) != 0 {
		t.Fatalf("release after batch changed: blocks=%v changes=%d rejects=%v", got, f.changes, f.rejects)
	}
}

func TestQueueRemovalSettlesInInactiveWindow(t *testing.T) {
	var state composer.State
	state.EnqueueBlock("first", nil, nil)
	builds := 0
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		builds++
		composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
	})
	a := queuePillBounds(t, tt, "#1 first")
	tt.MoveTo(ui.Point{X: a.X + 12, Y: a.Y + a.H/2})
	tt.Advance(200 * time.Millisecond)
	click(t, tt, "Remove block")
	if len(state.OrchestrationBlocks()) != 0 {
		t.Fatal("queue removal failed")
	}
	tt.SetWindowActive(false)
	if tt.Timers() != 0 {
		t.Fatalf("inactive removal kept %d timers", tt.Timers())
	}
	before := builds
	tt.Advance(300 * time.Millisecond)
	if before != builds || (tt.FrameRequested() || tt.Animating()) {
		t.Fatalf("inactive window scheduled %d builds after removal", builds-before)
	}
}

func TestQueueDragRequiresEligiblePillAtPress(t *testing.T) {
	var batch composer.TurnBlock
	f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
		batch = f.state.EnqueueBatch("batch", composer.BatchProgress{Total: 2})
		f.state.EnqueueBlock("next", nil, nil)
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "batch · 0/2")
	b := queuePillBounds(t, tt, "#1 next")
	// The user presses the painted silent batch before its ready update renders.
	f.state.UpdateBatch(batch.ID, composer.BatchProgress{Completed: 2, Total: 2, Status: composer.BatchReady})
	x, y := b.X+b.W-2, a.Y+a.H/2
	tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Release(ui.Point{X: x, Y: y})
	if got := f.state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != batch.ID || f.changes != 0 {
		t.Fatalf("press on silent batch reordered it on becoming ready: blocks=%v changes=%d", got, f.changes)
	}
}

func TestQueueKeyboardReorderRechecksCheckout(t *testing.T) {
	var state composer.State
	a := state.EnqueueBlock("first", nil, nil)
	state.EnqueueBlock("next", nil, nil)
	checkout, changes := false, 0
	tt := testkit.NewToolbar(t, 900, 480, false, func() {
		composer.Composer(&state, composer.Options{
			Orchestration: composer.OrchestrationOptions{Enabled: true, OnChange: func() { changes++ }},
		})
		ui.Current().Root().ObserveInput(func(e ui.InputEvent) {
			if checkout {
				checkout = false
				state.CheckoutBlock(a.ID)
			}
		})
	})
	pill := queuePillBounds(t, tt, "#1 first")
	tt.ClickAt(ui.Point{X: pill.X + 12, Y: pill.Y + pill.H/2})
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
	f, tt := setupOrchestration(t, 960, 480, func(f *orchFixture) {
		for _, name := range []string{"alpha", "beta", "gamma"} {
			f.state.EnqueueBlock(name, nil, nil)
		}
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a := queuePillBounds(t, tt, "#1 alpha")
	b := queuePillBounds(t, tt, "#2 beta")
	g := queuePillBounds(t, tt, "#3 gamma")
	y := b.Y + b.H/2
	tt.Press(ui.Point{X: b.X + 12, Y: y}, 0)
	tt.MoveTo(ui.Point{X: b.X + 24, Y: y})
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	// The previous release did not reach the window. The next press owns alpha.
	tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
	tt.MoveTo(ui.Point{X: g.X + g.W - 2, Y: y})
	tt.Release(ui.Point{X: g.X + g.W - 2, Y: y})
	got := f.state.OrchestrationBlocks()
	if len(got) != 3 || got[2].Messages[0].Text != "alpha" || f.changes != 1 {
		t.Fatalf("fresh press moved the wrong block: blocks=%v changes=%d", got, f.changes)
	}
}

func TestQueueDragFeedbackClearsOnRetirement(t *testing.T) {
	for _, end := range []string{"read only", "read only during insertion", "escape", "reject"} {
		t.Run(end, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			first := state.EnqueueBlock("alpha", nil, nil)
			state.EnqueueBarrier("/compact")
			changes := 0
			readOnly := ui.NewSignal(false)
			tt := testkit.NewToolbar(t, 900, 480, false, func() {
				testkit.WithReducedMotion(func() {
					composer.Composer(&state, composer.Options{
						ReadOnly:      readOnly.Get,
						Orchestration: composer.OrchestrationOptions{Enabled: true, OnChange: func() { changes++ }},
					})
				})
			})
			a := queuePillBounds(t, tt, "#1 alpha")
			b := queuePillBounds(t, tt, "/compact · Hard barrier")
			x, y := b.X+b.W/2, b.Y+b.H/2
			if end == "read only during insertion" {
				x = b.X + b.W - 2
			}
			tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			if queuePillBounds(t, tt, "#1 alpha").X <= a.X {
				t.Fatal("source did not lift")
			}
			switch end {
			case "read only", "read only during insertion":
				line := func() bool {
					img := tt.Image()
					ink := theme.Resolve(theme.AppearanceLight, false).Action.InlineText
					for x := int(b.X + b.W); x <= int(b.X+b.W)+3; x++ {
						if testkit.ColorNear(img.RGBAAt(x, int(y)), ink) {
							return true
						}
					}
					return false
				}
				if end == "read only during insertion" && !line() {
					t.Fatal("no insertion line during drag")
				}
				readOnly.Set(true)
				tt.Frame()
				if line() {
					t.Fatal("insertion line survived read-only transition")
				}
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "reject":
				tt.Release(ui.Point{X: x, Y: y})
			}
			if got := queuePillBounds(t, tt, "#1 alpha"); got != a {
				t.Fatalf("source did not return to its slot: %v, want %v", got, a)
			}
			// With reduced motion the retirement frame must already be settled.
			retired := sha256.Sum256(tt.Image().Pix)
			tt.Frame()
			if sha256.Sum256(tt.Image().Pix) != retired {
				t.Fatal("the drag feedback needed another external frame to clear")
			}
			if end != "reject" {
				tt.Release(ui.Point{X: x, Y: y})
			}
			if blocks := state.OrchestrationBlocks(); len(blocks) != 2 || blocks[0].ID != first.ID || changes != 0 {
				t.Fatalf("retired drag committed: %v changes=%d", blocks, changes)
			}
		})
	}
}

func TestQueueDragCanceledBySiblingPointerPress(t *testing.T) {
	for _, test := range []struct {
		name   string
		button int
	}{{"secondary", 1}, {"middle", 2}} {
		t.Run(test.name, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			first := state.EnqueueBlock("first", nil, nil)
			state.EnqueueBlock("second", nil, nil)
			changes := 0
			tt := testkit.NewToolbar(t, 900, 460, false, func() {
				ui.ButtonBase().Label("Sibling").Style(s.Width(60), s.Height(30)).OnPointer(func(ui.PointerEvent) {})
				testkit.WithReducedMotion(func() {
					composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, OnChange: func() { changes++ }}})
				})
			})
			a := queuePillBounds(t, tt, "#1 first")
			b := queuePillBounds(t, tt, "#2 second")
			sibling, ok := tt.Find("Sibling")
			if !ok {
				t.Fatal("missing sibling")
			}
			start := ui.Point{X: a.X + 12, Y: a.Y + a.H/2}
			end := ui.Point{X: b.X + b.W - 2, Y: start.Y}
			other := ui.Point{X: sibling.X + sibling.W/2, Y: sibling.Y + sibling.H/2}
			tt.Press(start, 0)
			tt.MoveTo(end)
			tt.PressButton(other, test.button, 1)
			tt.Release(end)
			tt.ReleaseButton(other, test.button)
			tt.SettleFrames(2)
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != first.ID || changes != 0 {
				t.Fatalf("captured drag committed: %+v, changes %d", got, changes)
			}
			tt.Press(start, 0)
			tt.MoveTo(end)
			tt.Release(end)
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[1].ID != first.ID || changes != 1 {
				t.Fatalf("next primary drag failed: %+v, changes %d", got, changes)
			}
		})
	}
}
