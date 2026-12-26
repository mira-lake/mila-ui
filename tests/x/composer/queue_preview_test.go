package composer_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func enqueuePreviewReference(state *composer.State) (id string, reference, attachment weak.Pointer[byte]) {
	metadata := strings.Repeat("r", 64<<10)
	// Track the attachment kind's backing storage independently of the text
	// that the native renderer may cache for layout.
	kind := strings.Repeat("file", 32)
	ref := composer.Reference{
		ID: "note", Token: "@note", Trigger: composer.TriggerMention, RuneEnd: 5,
		Meta: map[string]string{"description": metadata},
	}
	block := state.EnqueueBlock("@note", []composer.Reference{ref}, []composer.QueuedAttachment{{Kind: kind[:4], Name: "note.pdf"}})
	return block.ID, weak.Make(unsafe.StringData(metadata)), weak.Make(unsafe.StringData(kind))
}

func queuePillBounds(t *testing.T, tt *testkit.Harness, name string) ui.Rect {
	t.Helper()
	pill, ok := tt.AccessByRole(ui.RoleGroup, name)
	if !ok || pill.Offscreen {
		t.Fatalf("missing visible queue pill %q", name)
	}
	return pill.Bounds
}

func TestQueuePreviewReleasesRemovedReference(t *testing.T) {
	for _, motion := range []string{"animated", "reduced"} {
		for _, stage := range []string{"visible", "grace", "dismissed", "overview", "drag"} {
			t.Run(motion+"/"+stage, func(t *testing.T) {
				var state composer.State
				t.Cleanup(state.Close)
				state.EnqueueBlock("keep", nil, nil)
				id, metadata, attachment := enqueuePreviewReference(&state)
				tt := testkit.NewToolbar(t, 760, 480, false, func() {
					render := func() {
						composer.Composer(&state, composer.Options{
							Orchestration: composer.OrchestrationOptions{Enabled: true},
						})
					}
					if motion == "reduced" {
						testkit.WithReducedMotion(render)
					} else {
						render()
					}
				})
				// Use the last pill so removal cannot open a successor under the pointer.
				r := queuePillBounds(t, tt, "#2 @note")
				x, y := r.X+12, r.Y+r.H/2
				tt.MoveTo(ui.Point{X: x, Y: y})
				tt.Advance(200 * time.Millisecond)
				if !tt.HasText("note.pdf") {
					t.Fatal("preview did not show the attachment")
				}
				switch stage {
				case "grace":
					tt.MoveTo(ui.Point{X: 1, Y: 1})
					tt.Advance(40 * time.Millisecond)
					if !tt.HasText("note.pdf") {
						t.Fatal("preview disappeared during leave grace")
					}
				case "dismissed":
					tt.MoveTo(ui.Point{X: 1, Y: 1})
					tt.Advance(250 * time.Millisecond)
					if tt.HasText("note.pdf") {
						t.Fatal("preview did not finish dismissing")
					}
				case "overview":
					click(t, tt, "Manage queue and batch merge")
					if !tt.HasText("Clear all") || tt.HasText("note.pdf") {
						t.Fatal("opening the overview did not retire the preview")
					}
				case "drag":
					tt.Press(ui.Point{X: x, Y: y}, 0)
					tt.MoveTo(ui.Point{X: x + 30, Y: y})
					tt.Advance(80 * time.Millisecond)
					if queuePillBounds(t, tt, "#2 @note").X <= r.X || tt.HasText("note.pdf") {
						t.Fatal("lifting the pill did not retire the preview")
					}
				}
				if _, ok := state.RemoveBlock(id); !ok {
					t.Fatal("queue source missing")
				}
				tt.Frame()
				if stage == "drag" {
					tt.CancelPress()
				}
				tt.Advance(250 * time.Millisecond)
				tt.Frame()
				if state.OrchestrationTurnCount() != 1 || tt.HasText("note.pdf") {
					t.Fatal("removal did not leave just the other turn")
				}
				runtime.GC()
				if metadata.Value() != nil || attachment.Value() != nil {
					t.Fatal("removed reference or attachment still reachable after preview retirement")
				}
				runtime.KeepAlive(tt)
			})
		}
	}
}

func TestQueuePreviewFadePreservesDisplayAfterSourceRemoval(t *testing.T) {
	for _, end := range []string{"finish", "reduce motion", "disable", "unmount", "close"} {
		t.Run(end, func(t *testing.T) {
			var state composer.State
			t.Cleanup(state.Close)
			state.EnqueueBlock("keep", nil, nil)
			id, metadata, attachment := enqueuePreviewReference(&state)
			mounted := ui.NewSignal(true)
			reduced := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				ui.Show(mounted.Get, func() {
					theme.WithReducedMotion(reduced, func() {
						composer.Composer(&state, composer.Options{
							Orchestration: composer.OrchestrationOptions{Enabled: true},
						}).Disabled(disabled)
					})
				})
			})
			r := queuePillBounds(t, tt, "#2 @note")
			tt.MoveTo(ui.Point{X: r.X + 12, Y: r.Y + r.H/2})
			tt.Advance(200 * time.Millisecond)
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(120 * time.Millisecond)
			if _, ok := state.RemoveBlock(id); !ok {
				t.Fatal("queue source missing")
			}
			// Rebuild after removal without advancing the fade clock.
			tt.Frame()
			tt.Frame()
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || !strings.Contains(tip.Name, "@note") || !strings.Contains(tip.Name, "note.pdf") {
				t.Fatalf("exiting preview lost its displayed content: %q", tip.Name)
			}
			runtime.GC()
			if metadata.Value() != nil {
				t.Fatal("exiting preview kept undisplayed reference metadata")
			}
			switch end {
			case "finish":
				tt.Advance(150 * time.Millisecond)
			case "reduce motion":
				reduced.Set(true)
			case "disable":
				disabled.Set(true)
			case "unmount":
				mounted.Set(false)
			case "close":
				state.Close()
			}
			tt.Frame()
			if tt.HasText("note.pdf") {
				t.Fatal("retired preview still displayed")
			}
			runtime.GC()
			if attachment.Value() != nil {
				t.Fatal("completed fade retained its attachment")
			}
			runtime.KeepAlive(tt)
		})
	}
}

func TestQueuePreviewRefreshesMergedContentDuringGrace(t *testing.T) {
	var state composer.State
	t.Cleanup(state.Close)
	first := state.EnqueueBlock("first", nil, nil)
	second := state.EnqueueBlock("second", nil, []composer.QueuedAttachment{{Kind: "image", Name: "second.png"}})
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
	})
	r := queuePillBounds(t, tt, "#1 first")
	tt.MoveTo(ui.Point{X: r.X + 12, Y: r.Y + r.H/2})
	tt.Advance(200 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(30 * time.Millisecond)
	if !state.MergeBlocks(second.ID, first.ID) {
		t.Fatal("could not merge queue turns")
	}
	tt.Frame()
	if !tt.HasText("second.png") {
		t.Fatal("preview did not include the merged attachment during leave grace")
	}
	if !state.SplitBlock(first.ID) {
		t.Fatal("could not split merged turn")
	}
	tt.Frame()
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(tip.Name, "first") || strings.Contains(tip.Name, "second") {
		t.Fatalf("preview after split = %q", tip.Name)
	}
}

func TestQueuePreviewMotionKeepsKeyboardFocusAcrossPointerHandoff(t *testing.T) {
	var state composer.State
	t.Cleanup(state.Close)
	for _, name := range []string{"first", "second"} {
		state.EnqueueBlock(name, nil, []composer.QueuedAttachment{{Kind: "file", Name: name + ".pdf"}})
	}
	tt := testkit.NewDeferred(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(24), s.Background(s.RGB(32, 48, 64))).Children(func() {
			composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	}, 760, 480)
	tt.SetLocale("en")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	for range 30 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("#1 first") {
			break
		}
	}
	if !tt.Focused("#1 first") {
		t.Fatal("Tab did not focus the first pill")
	}
	preview := func(want string) ui.Rect {
		t.Helper()
		tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
		if !ok || !strings.Contains(tip.Name, want) {
			t.Fatalf("preview = %q, want %q", tip.Name, want)
		}
		return tip.Bounds
	}
	surfaceRed := func(r ui.Rect) uint8 {
		// Sample the surface away from its border, title and attachment label.
		return tt.Image().RGBAAt(int(r.X+r.W-24), int(r.Y+12)).R
	}
	background := tt.Image().RGBAAt(1, 1).R
	tt.Advance(45 * time.Millisecond)
	enter := surfaceRed(preview("first.pdf"))
	tt.Advance(200 * time.Millisecond)
	first := preview("first.pdf")
	full := surfaceRed(first)
	if !(background < enter && enter < full) {
		t.Fatalf("entrance surface red = %d, from %d to %d", enter, background, full)
	}

	second := queuePillBounds(t, tt, "#2 second")
	tt.MoveTo(ui.Point{X: second.X + 12, Y: second.Y + second.H/2})
	tt.Advance(32 * time.Millisecond)
	handoff := preview("second.pdf")
	tt.Advance(200 * time.Millisecond)
	settled := preview("second.pdf")
	if !(first.X < handoff.X && handoff.X < settled.X) || !tt.Focused("#1 first") {
		t.Fatalf("pointer handoff: x = %g, %g, %g, first pill focused = %v",
			first.X, handoff.X, settled.X, tt.Focused("#1 first"))
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	preview("first.pdf")
	click(t, tt, "Message composer")
	tt.Advance(145 * time.Millisecond)
	exit := surfaceRed(preview("first.pdf"))
	if !(background < exit && exit < full) {
		t.Fatalf("exit surface red = %d, from %d to %d", exit, full, background)
	}
	tt.Advance(150 * time.Millisecond)
	if tt.HasText("first.pdf") || !tt.Focused("Message composer") {
		t.Fatal("exiting preview interfered with editor focus")
	}
}
