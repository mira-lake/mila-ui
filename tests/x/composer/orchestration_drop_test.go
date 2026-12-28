package composer_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueDropOutside(t *testing.T) {
	for _, vertical := range []bool{true, false} {
		f, tt := setupOrchestration(t, 800, 480, func(f *orchFixture) {
			f.state.EnqueueBlock("write the announcement", nil, nil)
			f.state.EnqueueBlock("avoid prices", nil, nil)
		})
		t.Cleanup(f.state.Close)
		a, b := queuePillBounds(t, tt, "#1 write the announcement"), queuePillBounds(t, tt, "#2 avoid prices")
		to := a.Center()
		tt.Press(ui.Point{X: b.X + 12, Y: to.Y}, 0)
		tt.MoveTo(to)
		if !tt.HasText("Merge into one turn") {
			t.Fatal("no preview on entering the target")
		}
		if vertical {
			to.Y += 60
		} else {
			to.X = 1
		}
		tt.MoveTo(to)
		if tt.HasText("Merge into one turn") || tt.HasText("Send separately") {
			t.Fatal("drop preview survived leaving the queue")
		}
		tt.Release(to)
		blocks := f.state.OrchestrationBlocks()
		if f.changes != 0 || len(f.rejects) != 0 || len(blocks) != 2 || blocks[0].Messages[0].Text != "write the announcement" {
			t.Errorf("vertical=%t: outside release changed queue: changes=%d rejects=%v blocks=%v", vertical, f.changes, f.rejects, blocks)
		}
	}
}

func TestQueueDropOrder(t *testing.T) {
	for _, tc := range []struct {
		name           string
		reverse, merge bool
		first, second  string
	}{
		{"earlier", false, false, "limit", "task"},
		{"later", true, false, "limit", "task"},
		{"merge", false, true, "task", "limit"},
		{"reverse merge", true, true, "limit", "task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setupOrchestration(t, 800, 480, func(f *orchFixture) {
				f.state.EnqueueBlock("task", nil, nil)
				f.state.EnqueueBlock("limit", nil, nil)
			})
			t.Cleanup(f.state.Close)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			dst, src := queuePillBounds(t, tt, "#1 task"), queuePillBounds(t, tt, "#2 limit")
			if tc.reverse {
				dst, src = src, dst
			}
			tt.Press(ui.Point{X: src.X + 12, Y: src.Center().Y}, 0)
			at := dst.Center()
			for _, merge := range []bool{!tc.merge, tc.merge} {
				edge := dst.W*.18 - 1
				title, other := "Send separately", "Merge into one turn"
				if merge {
					edge += 2
					title, other = other, title
				}
				at.X = dst.X + edge
				if tc.reverse {
					at.X = dst.X + dst.W - edge
				}
				tt.MoveTo(at)
				order := "limit · task"
				if merge && !tc.reverse {
					order = "task · limit"
				}
				name := title + " · " + order
				hint, ok := tt.AccessByRole(ui.RoleTooltip, name)
				if !ok || !tt.HasText(title) || tt.HasText(other) || hint.Bounds.Y < dst.Y+dst.H && hint.Bounds.Y+hint.Bounds.H > dst.Y {
					t.Fatalf("at %v expected %q clear of %v, hint=%v texts=%q", at, name, dst, hint.Bounds, tt.Texts())
				}
				made := tt.Stats().Made
				tt.MoveTo(ui.Point{X: at.X + .2, Y: at.Y})
				if made != tt.Stats().Made || f.changes != 0 || len(f.rejects) != 0 {
					t.Fatal("movement inside a target rebuilt the preview or changed the queue")
				}
			}
			tt.Release(at)
			if f.changes != 1 || len(f.rejects) != 0 || tt.HasText("Send separately") || tt.HasText("Merge into one turn") {
				t.Fatalf("after drop changes=%d rejects=%v texts=%q", f.changes, f.rejects, tt.Texts())
			}
			first, ok := f.state.PopNextBlock()
			if !ok || first.Messages[0].Text != tc.first {
				t.Fatalf("first dispatch=%+v", first)
			}
			if tc.merge {
				if len(first.Messages) != 2 || first.Messages[1].Text != tc.second || len(f.state.OrchestrationBlocks()) != 0 {
					t.Fatalf("merged dispatch=%+v", first)
				}
			} else if second, ok := f.state.NextDispatchableBlock(); !ok || len(first.Messages) != 1 || second.Messages[0].Text != tc.second {
				t.Fatalf("second dispatch=%+v", second)
			}
		})
	}
}

func TestQueueDropGroups(t *testing.T) {
	f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
		a := f.state.EnqueueBlock("task", nil, nil)
		b := f.state.EnqueueBlock("first\nsecond", nil, nil)
		if !f.state.MergeBlocks(b.ID, a.ID) {
			t.Fatal("merge failed")
		}
		f.state.EnqueueBlock("", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "spec.txt"}})
	})
	t.Cleanup(f.state.Close)
	a := queuePillBounds(t, tt, "#1 task")
	b := queuePillBounds(t, tt, "#2 spec.txt")
	tt.Press(ui.Point{X: b.X + 10, Y: b.Center().Y}, 0)
	tt.MoveTo(a.Center())
	tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · task · spec.txt")
	if !tt.HasText("Merge into one turn") || !tt.HasText("3 msg") || !tt.HasText("spec.txt") {
		t.Fatalf("group preview missing the combined count or file name: %q", tt.Texts())
	}
	tt.Release(a.Center())
	next, ok := f.state.NextDispatchableBlock()
	if !ok || len(next.Messages) != 3 || next.Messages[0].Text != "task" || next.Messages[1].Text != "first\nsecond" || len(next.Messages[2].Attachments) != 1 || next.Messages[2].Attachments[0].Name != "spec.txt" {
		t.Fatalf("drop=%+v", next)
	}
}

func TestQueueDropRetargetAndCancel(t *testing.T) {
	for _, end := range []string{"return", "escape", "cancel", "inactive", "blur", "queue", "outside release", "no change"} {
		t.Run(end, func(t *testing.T) {
			f, tt := setupOrchestration(t, 800, 480, func(f *orchFixture) {
				f.state.EnqueueBlock("one", nil, nil)
				f.state.EnqueueBlock("two", nil, nil)
			})
			t.Cleanup(f.state.Close)
			src, dst := queuePillBounds(t, tt, "#1 one"), queuePillBounds(t, tt, "#2 two")
			start := ui.Point{X: src.X + 12, Y: src.Center().Y}
			target := dst.Center()
			tt.Press(start, 0)
			tt.MoveTo(ui.Point{X: start.X + 10, Y: start.Y})
			if !tt.HasText("Keep position") {
				t.Fatalf("no-op: %q", tt.Texts())
			}
			tt.MoveTo(target)
			outside := ui.Point{X: target.X, Y: target.Y + 50}
			tt.MoveTo(outside)
			if tt.HasText("Merge into one turn") || tt.HasText("Keep position") {
				t.Fatal("dragging out left feedback")
			}
			tt.MoveTo(target)
			if !tt.HasText("Merge into one turn") {
				t.Fatalf("did not resume on reentry: %q", tt.Texts())
			}
			n, changes := 2, 0
			switch end {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "blur":
				tt.MustFocus("Message composer")
			case "inactive":
				tt.SetWindowActive(false)
				tt.SetWindowActive(true)
			case "cancel":
				tt.CancelPress()
			case "queue":
				f.state.EnqueueBlock("three", nil, nil)
				tt.Frame()
				n++
			case "outside release":
				target = outside
			case "no change":
				target = start
				tt.MoveTo(target)
			case "return":
				n, changes = 1, 1
			}
			tt.Release(target)
			if tt.HasText("Merge into one turn") || tt.HasText("Keep position") || f.changes != changes || len(f.rejects) != 0 || len(f.state.OrchestrationBlocks()) != n {
				t.Fatalf("%s changes=%d rejects=%v blocks=%v texts=%q", end, f.changes, f.rejects, f.state.OrchestrationBlocks(), tt.Texts())
			}
			if end == "escape" || end == "outside release" {
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				// Let the hover grace period and the exit transition finish.
				tt.Advance(250 * time.Millisecond)
				tt.Advance(250 * time.Millisecond)
				if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
					t.Errorf("preview stayed after cancel and pointer exit: %q", tip.Name)
				}
				tt.MoveTo(start)
				tt.Advance(200 * time.Millisecond)
				if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || !strings.Contains(tip.Name, "one") {
					t.Errorf("hover did not restore preview: %q", tip.Name)
				}
			}
		})
	}
}

func TestQueueDropBarrier(t *testing.T) {
	f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("one", nil, nil)
		f.state.EnqueueBarrier("/compact")
		f.state.EnqueueBlock("two", nil, nil)
	})
	t.Cleanup(f.state.Close)
	a, b := queuePillBounds(t, tt, "#1 one"), queuePillBounds(t, tt, "#2 two")
	tt.Press(ui.Point{X: a.X + 12, Y: a.Center().Y}, 0)
	tt.MoveTo(b.Center())
	if !tt.HasText("Cannot merge across a barrier") || tt.HasText("Merge into one turn") || len(f.rejects) > 0 {
		t.Fatalf("invalid drop: %q", tt.Texts())
	}
	tt.Release(b.Center())
	if f.changes != 0 || len(f.rejects) != 1 || f.rejects[0] != "crosses_barrier" || tt.HasText("Cannot merge across a barrier") {
		t.Fatalf("rejected drop changes=%d rejects=%v texts=%q", f.changes, f.rejects, tt.Texts())
	}
}

func TestQueueDropRetiresOnReleaseUpdate(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	a := st.EnqueueBlock("one", nil, nil)
	b := st.EnqueueBlock("two", nil, nil)
	changes, rejects := 0, 0
	checkout := false
	tt := testkit.NewToolbar(t, 800, 480, false, func() {
		composer.Composer(st, composer.Options{
			Orchestration: composer.OrchestrationOptions{
				Enabled:  true,
				OnChange: func() { changes++ },
				OnReject: func(string) { rejects++ },
			},
		})
		ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
			if checkout && ev.Kind == ui.InputPointerUp {
				checkout = false
				st.CheckoutBlock(b.ID)
			}
		})
	})
	start := queuePillBounds(t, tt, "#1 one").Center()
	target := queuePillBounds(t, tt, "#2 two").Center()
	tt.Press(start, 0)
	tt.MoveTo(target)
	tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · two · one")
	checkout = true
	tt.Release(target)
	q := st.OrchestrationBlocks()
	if st.CheckedOutBlockID() != b.ID || len(q) != 2 || q[0].ID != a.ID || changes != 0 || rejects != 0 || tt.HasText("Merge into one turn") {
		t.Fatalf("stale release after checkout: changes=%d rejects=%d queue=%v", changes, rejects, q)
	}
	// A fresh drag over a checked-out turn is a deliberate rejected drop.
	start = queuePillBounds(t, tt, "#1 one").Center()
	target = queuePillBounds(t, tt, "#2 two").Center()
	tt.Press(start, 0)
	tt.MoveTo(target)
	tt.MustAccessByRole(ui.RoleTooltip, "Cannot merge these items")
	tt.Release(target)
	if changes != 0 || rejects != 1 || !st.HasActiveCheckout() {
		t.Fatalf("fresh drop: changes=%d rejects=%d", changes, rejects)
	}
}

func TestQueueDropScrolledTrack(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		f, tt := setupOrchestration(t, 620, 480, func(f *orchFixture) {
			for _, name := range []string{"one", "two", "three", "four", "five", "six"} {
				f.state.EnqueueBlock(name, nil, nil)
			}
		})
		t.Cleanup(f.state.Close)
		tt.SetPreferences(ui.Preferences{ReduceMotion: true})
		tt.SetDirection(dir)
		tt.Frame()
		a, b := queuePillBounds(t, tt, "#1 one"), queuePillBounds(t, tt, "#2 two")
		start := a.Center()
		at := b.Center()
		tt.Press(start, 0)
		tt.MoveTo(at)
		tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · two · one")
		dx := float32(2000)
		if dir == ui.RightToLeft {
			dx = -dx
		}
		tt.Scroll(at, dx, 0)
		tt.Frame()
		tt.MustAccessByRole(ui.RoleTooltip, "Send separately · five · one")
		target := queuePillBounds(t, tt, "#6 six")
		if target == b {
			t.Fatalf("unchanged scroll position in %v", dir)
		}
		at = target.Center()
		tt.MoveTo(at)
		tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · six · one")
		tt.Release(at)
		q := f.state.OrchestrationBlocks()
		if len(q) != 5 || f.changes != 1 || len(q[4].Messages) != 2 || q[4].Messages[0].Text != "six" || q[4].Messages[1].Text != "one" {
			t.Fatalf("scrolled drop in %v: %+v", dir, q)
		}
	}
}

func TestQueueDropHiddenBoundary(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	first := st.EnqueueBlock("task", nil, nil)
	batch := st.EnqueueBatch("private", composer.BatchProgress{Status: composer.BatchReady})
	second := st.EnqueueBlock("limit", nil, nil)
	tt := testkit.NewToolbar(t, 800, 480, false, func() {
		composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true, HideBatchCards: true}})
	})
	a, b := queuePillBounds(t, tt, "#1 task"), queuePillBounds(t, tt, "#2 limit")
	at := ui.Point{X: b.X + 2, Y: b.Center().Y}
	tt.Press(ui.Point{X: a.X + 12, Y: at.Y}, 0)
	tt.MoveTo(at)
	tt.MustAccessByRole(ui.RoleTooltip, "Move in queue · Hidden batch · task")
	if tt.HasText("private") {
		t.Fatal("drop exposed a hidden batch")
	}
	tt.Release(at)
	if got := st.OrchestrationBlocks(); len(got) != 3 || got[0].ID != batch.ID || got[1].ID != first.ID || got[2].ID != second.ID {
		t.Fatalf("drop across hidden batch=%+v", got)
	}
}

func TestQueueDropMarkers(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("one", nil, nil)
	st.EnqueueBlock("two", nil, nil)
	tt := testkit.NewToolbar(t, 1200, 500, false, func() {
		testkit.WithReducedMotion(func() {
			ui.Column().Style(s.Width(700), s.Margin(0, 0, 0, 260), s.Opacity(.99)).Children(func() {
				composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
			})
		})
	})
	a, b := queuePillBounds(t, tt, "#1 one"), queuePillBounds(t, tt, "#2 two")
	y := a.Center().Y
	tt.Press(ui.Point{X: b.X + 12, Y: y}, 0)
	check := func(line, frame bool) {
		t.Helper()
		img := tt.Image()
		ink := theme.Resolve(theme.AppearanceLight, false).Action.InlineText
		match := func(x float32) bool { return testkit.ColorNear(img.RGBAAt(int(x), int(y)), ink) }
		if got := match(a.X - 3); got != line {
			t.Errorf("line=%v, want %v at %v (ink=%v)", got, line, a, img.RGBAAt(int(a.X-3), int(y)))
		}
		if got := match(a.X + 1); got != frame {
			t.Errorf("frame=%v, want %v at %v", got, frame, a)
		}
	}
	tt.MoveTo(ui.Point{X: a.X + 5, Y: y})
	check(true, false)
	tt.MoveTo(a.Center())
	check(false, true)
	tt.MoveTo(ui.Point{X: a.Center().X, Y: y - 50})
	check(false, false)
	tt.CancelPress()
}

func TestQueueDropAncestorClip(t *testing.T) {
	for _, outer := range []string{"clip", "scroll"} {
		t.Run(outer, func(t *testing.T) {
			st := composer.NewState()
			t.Cleanup(st.Close)
			st.EnqueueBlock("one", nil, nil)
			st.EnqueueBlock("two", nil, nil)
			width := ui.NewSignal(float32(740))
			var clip ui.Element
			changes := 0
			tt := testkit.NewToolbar(t, 900, 480, false, func() {
				if outer == "scroll" {
					clip = ui.ScrollView().Style(s.Overflow(s.ScrollX))
				} else {
					clip = ui.Column().Style(s.Overflow(s.Clip))
				}
				clip.Style(s.Width(width.Get), s.Align(s.Start))
				clip.Children(func() {
					ui.Column().Style(s.Width(740), s.NoShrink(true)).Children(func() {
						composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{
							Enabled: true, OnChange: func() { changes++ },
						}})
					})
				})
			})
			a, b := queuePillBounds(t, tt, "#1 one"), queuePillBounds(t, tt, "#2 two")
			// Cut the destination in half, leaving both test points in its merge zone.
			width.Set(b.Center().X - clip.LayoutBounds().X)
			tt.Frame()
			visible := ui.Point{X: b.X + b.W*.3, Y: b.Center().Y}
			hidden := ui.Point{X: b.X + b.W*.7, Y: b.Center().Y}
			target := tt.MustAccessByRole(ui.RoleGroup, "#2 two")
			if !target.Bounds.Contains(visible) || target.Bounds.Contains(hidden) || !target.UnclippedBounds.Contains(hidden) {
				t.Fatalf("expected a partially clipped destination, got %v inside %v", target.Bounds, target.UnclippedBounds)
			}
			dragAcrossClip := func() {
				t.Helper()
				tt.Press(a.Center(), 0)
				tt.MoveTo(visible)
				tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · two · one")
				tt.MoveTo(hidden)
				if tt.HasText("Merge into one turn") || tt.HasText("Send separately") {
					t.Error("drag preview survived entering the clipped part of the track")
				}
			}
			dragAcrossClip()
			tt.Release(hidden)
			if changes != 0 || len(st.OrchestrationBlocks()) != 2 {
				t.Fatal("release beyond clip changed queue")
			}
			dragAcrossClip()
			tt.MoveTo(visible)
			tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · two · one")
			tt.Release(visible)
			q := st.OrchestrationBlocks()
			if changes != 1 || len(q) != 1 || len(q[0].Messages) != 2 || q[0].Messages[0].Text != "two" || q[0].Messages[1].Text != "one" {
				t.Fatalf("drop after returning to visible area: %v", q)
			}
		})
	}
}

func TestQueueDropPreviewColumns(t *testing.T) {
	st := composer.NewState()
	t.Cleanup(st.Close)
	st.EnqueueBlock("alpha", nil, nil)
	st.EnqueueBlock("beta", nil, nil)
	var want float32
	offset := ui.NewSignal(float32(0))
	tt := testkit.NewDeferred(t, func() {
		tok := theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
			Mode:       theme.AppearanceLight,
			Typography: theme.TypographyOptions{BaseSize: theme.BaseSizeMax, UIFont: "monospace"},
		})).Peek()
		caption := s.Of(s.Font(tok.Typography.UIFont), s.FontSize(tok.Typography.Caption))
		for _, label := range []string{"First", "Then"} {
			want = max(want, ui.Current().ShapeText(label, caption, 0).Width)
		}
		ui.Column().Style(s.Width(760), s.NoShrink(true), s.Dynamic(func() s.Attr { return s.Margin(0, 0, 0, offset.Get()) })).Children(func() {
			composer.Composer(st, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	}, 840, 460)
	a, b := queuePillBounds(t, tt, "#1 alpha"), queuePillBounds(t, tt, "#2 beta")
	tt.Press(b.Center(), 0)
	tt.MoveTo(a.Center())
	hint := tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · alpha · beta")
	first, then := tt.MustFind("First"), tt.MustFind("Then")
	alpha, beta := tt.MustFind("alpha"), tt.MustFind("beta")
	if first.W+0.5 < want || then.W+0.5 < want || alpha.X != beta.X ||
		alpha.X < first.X+first.W || beta.X < then.X+then.W ||
		!hint.Bounds.Contains(alpha.Center()) || !hint.Bounds.Contains(beta.Center()) {
		t.Errorf("prefix needs %.1f: %v / %v, summaries %v / %v, panel %v", want, first, then, alpha, beta, hint.Bounds)
	}
	// Keep the target visible as the window shrinks below both edge margins.
	offset.Set(8 - a.Center().X)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 8, Y: a.Center().Y})
	tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · alpha · beta")
	tt.Resize(16, 460)
	if tt.HasText("Merge into one turn") {
		t.Error("drop panel stayed open below its margins")
	}
	tt.Resize(840, 460)
	tt.MustAccessByRole(ui.RoleTooltip, "Merge into one turn · alpha · beta")
	tt.CancelPress()
}
