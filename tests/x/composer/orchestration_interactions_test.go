package composer_test

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestQueueSendImmediatelyDeliversMessageAndAttachment(t *testing.T) {
	const title = "Review the plan"
	var queued composer.TurnBlock
	f, h := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		queued = f.state.EnqueueBlock(title, nil, []composer.QueuedAttachment{{ID: "doc", Kind: "file", Name: "plan.md"}})
	})
	h.MoveTo(h.MustAccessByRole(ui.RoleText, title).Bounds.Center())
	h.Advance(200 * time.Millisecond)
	h.MustClick("Send immediately")
	if f.state.OrchestrationTurnCount() != 0 || len(f.steers) != 1 || f.steers[0].ID != queued.ID || len(f.steers[0].Messages) != 1 {
		t.Fatalf("remaining turns=%d, steered=%+v", f.state.OrchestrationTurnCount(), f.steers)
	}
	msg := f.steers[0].Messages[0]
	if msg.Text != title || len(msg.Attachments) != 1 || msg.Attachments[0].ID != "doc" || msg.Attachments[0].Name != "plan.md" {
		t.Fatalf("steered message = %+v", msg)
	}
}

func TestQueueHoverFitsTitleAndHighlightsWithdraw(t *testing.T) {
	const title = "Review the attachment and verify the full queue title"
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.dark = true
		f.state.EnqueueBlock(title, nil, nil)
	})
	node, ok := tt.AccessByRole(ui.RoleText, title)
	text := node.Bounds
	if !ok {
		t.Fatal("missing resting queue title")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Withdraw to edit"); ok {
		t.Fatal("the resting block should not expose actions")
	}
	resting := tt.Image()
	tt.MoveTo(ui.Point{X: text.X + 4, Y: text.Y + text.H/2})
	tt.Advance(200 * time.Millisecond)
	remove, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
	if !ok || text.X+text.W <= remove.Bounds.X {
		t.Fatalf("the resting title should extend underneath the action layer: title=%v remove=%v", text, remove.Bounds)
	}
	steer, ok := tt.AccessByRole(ui.RoleButton, "Send immediately")
	if !ok {
		t.Fatal("missing first action on hover")
	}
	titleInk := func(img *image.RGBA, start, end float32) int {
		var count int
		for y := int(text.Y); y < int(text.Y+text.H); y++ {
			for x := int(start); x < int(end); x++ {
				p := img.RGBAAt(x, y)
				// The title is brighter than the unhovered action glyphs.
				if p.R >= 190 && p.G >= 190 && p.B >= 190 {
					count++
				}
			}
		}
		return count
	}
	edge := steer.Bounds.X
	got := tt.MustAccessByRole(ui.RoleText, title).Bounds
	if got.X != text.X || got.Y != text.Y || got.H != text.H || got.W <= 0 || got.X+got.W > edge {
		t.Errorf("title must keep its origin and fit before the first action: resting=%v revealed=%v edge=%g", text, got, edge)
	}
	if titleInk(resting, text.X, edge-8) == 0 || titleInk(resting, edge, text.X+text.W) == 0 {
		t.Fatal("test title should paint on both sides of the action boundary")
	}
	revealed := tt.Image()
	if titleInk(revealed, text.X, edge-8) == 0 {
		t.Error("revealing actions erased the leading title")
	}
	if titleInk(revealed, edge, text.X+text.W) != 0 {
		t.Error("title ink remains underneath the action buttons")
	}
	withdraw, ok := tt.AccessByRole(ui.RoleButton, "Withdraw to edit")
	if !ok {
		t.Fatal("missing withdraw action on hover")
	}
	r := withdraw.Bounds
	x, y := r.X+r.W/2, r.Y+r.H/2
	// Sample beside the glyph to see the control's face under the pointer.
	before := tt.Image().RGBAAt(int(r.X+2), int(y))
	tt.MoveTo(ui.Point{X: x, Y: y})
	after := tt.Image().RGBAAt(int(r.X+2), int(y))
	want := theme.TokensFor(theme.Theme(true)).Surface.Pressed
	if after == before || after.R != want.R || after.G != want.G || after.B != want.B {
		t.Errorf("withdraw face on hover = %v from %v, want %v", after, before, want)
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !f.state.HasActiveCheckout() || f.state.Text != title || f.changes != 1 {
		t.Fatal("clicking the overlaid arrow should withdraw the block to the editor")
	}
}

func TestQueueNarrowMergedPillFitsTitleWithFourActions(t *testing.T) {
	const title = "补全输入框测试"
	_, tt := setupOrchestration(t, 420, 480, func(f *orchFixture) {
		first := f.state.EnqueueBlock(title, nil, nil)
		f.state.MergeBlocks(f.state.EnqueueBlock("extra", nil, nil).ID, first.ID)
	})
	const label = "#1 " + title
	pill := queuePillBounds(t, tt, label)
	resting := tt.MustAccessByRole(ui.RoleText, title).Bounds
	minTitle := ui.ShapeRichText([]ui.Span{{Text: "补…"}}, s.Of(
		s.FontSize(theme.TokensFor(theme.Theme(false)).Typography.Caption), s.FontWeight(500)), 0).Width
	assertExpanded := func() {
		t.Helper()
		if got := queuePillBounds(t, tt, label); got != pill {
			t.Fatalf("opening actions changed pill from %v to %v", pill, got)
		}
		got := tt.MustAccessByRole(ui.RoleText, title).Bounds
		for _, action := range []string{"Send immediately", "Withdraw to edit", "Split merged turn", "Remove block"} {
			button := tt.MustAccessByRole(ui.RoleButton, action)
			if button.Offscreen || button.Bounds.X < got.X+got.W || button.Bounds.X+button.Bounds.W > pill.X+pill.W {
				t.Errorf("action %q at %v must fit after title %v inside pill %v", action, button.Bounds, got, pill)
			}
		}
		if got.W < minTitle {
			t.Errorf("title width %g cannot fit first character and ellipsis (%g)", got.W, minTitle)
		}
	}
	tt.MoveTo(pill.Center())
	tt.Advance(200 * time.Millisecond)
	assertExpanded()
	tt.MoveTo(ui.Point{Y: 400})
	tt.Advance(200 * time.Millisecond)
	if got := tt.MustAccessByRole(ui.RoleText, title).Bounds; got != resting {
		t.Fatalf("leaving the pill did not restore its title: got %v, want %v", got, resting)
	}
	tt.MustFocus(label)
	tt.Advance(200 * time.Millisecond)
	assertExpanded()
}

func TestQueuePillBoundsStayFixedOnHoverAndFocus(t *testing.T) {
	for _, tc := range []struct {
		name      string
		placement composer.OrchestrationPlacement
	}{
		{"above top tray", composer.OrchestrationAboveTopTray},
		{"inside card", composer.OrchestrationInsideCardTop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, tt := setupOrchestration(t, 900, 480, func(f *orchFixture) {
				f.placement = tc.placement
				alpha := f.state.EnqueueBlock("alpha", nil, nil)
				extra := f.state.EnqueueBlock("extra", nil, nil)
				f.state.MergeBlocks(extra.ID, alpha.ID)
				f.state.EnqueueBlock("beta", nil, nil)
				f.state.EnqueueBarrier("/compact")
			})
			pillBounds := func(name string) ui.Rect {
				t.Helper()
				node, ok := tt.AccessByRole(ui.RoleGroup, name)
				if !ok || node.Offscreen {
					t.Fatalf("missing visible queue pill %q: %+v", name, node)
				}
				return node.Bounds
			}
			first := pillBounds("#1 alpha")
			second := pillBounds("#2 beta")
			barrier := pillBounds("/compact · Hard barrier")
			if first.W != second.W || second.W != barrier.W {
				t.Fatalf("pill widths differ: merged=%g ordinary=%g barrier=%g", first.W, second.W, barrier.W)
			}
			assertBounds := func(phase string) {
				t.Helper()
				if got := pillBounds("#1 alpha"); got != first {
					t.Errorf("%s changed first pill bounds from %v to %v", phase, first, got)
				}
				if got := pillBounds("#2 beta"); got != second {
					t.Errorf("%s changed second pill bounds from %v to %v", phase, second, got)
				}
				if got := pillBounds("/compact · Hard barrier"); got != barrier {
					t.Errorf("%s changed barrier pill bounds from %v to %v", phase, barrier, got)
				}
			}
			tt.MoveTo(ui.Point{X: first.X + first.W/4, Y: first.Y + first.H/2})
			tt.Advance(70 * time.Millisecond)
			assertBounds("hover transition")
			tt.Advance(200 * time.Millisecond)
			assertBounds("hover")
			if !tt.HasText("Split") {
				t.Fatal("hover did not reveal the merged pill actions")
			}
			tt.MoveTo(ui.Point{X: 0, Y: 400})
			tt.Advance(200 * time.Millisecond)
			assertBounds("hover exit")
			for i := 0; i < 30 && !tt.Focused("#1 alpha"); i++ {
				tt.Key(0, ui.KeyTab)
			}
			if !tt.Focused("#1 alpha") {
				t.Fatal("could not focus first queue pill")
			}
			tt.Advance(70 * time.Millisecond)
			assertBounds("focus transition")
			tt.Advance(200 * time.Millisecond)
			assertBounds("focus")
			if !tt.HasText("Split") {
				t.Fatal("keyboard focus did not reveal the merged pill actions")
			}
			// Move the preview shadow away from the bottom edge without
			// moving keyboard focus, then sample the unobscured ring.
			tt.MoveTo(barrier.Center())
			tt.Advance(200 * time.Millisecond)
			assertBounds("focus with neighbor hovered")
			if !tt.Focused("#1 alpha") {
				t.Fatal("hover moved keyboard focus")
			}
			img := tt.Image()
			ink := theme.Theme(false).Focus
			edge := pillPixelBounds(first)
			for _, pt := range []ui.Point{
				{X: edge.Center().X, Y: edge.Y},
				{X: edge.Center().X, Y: edge.Y + edge.H - 1},
				{X: edge.X, Y: edge.Center().Y},
				{X: edge.X + edge.W - 1, Y: edge.Center().Y},
			} {
				pixel := img.RGBAAt(int(pt.X), int(pt.Y))
				if pixel.R != ink.R || pixel.G != ink.G || pixel.B != ink.B {
					t.Errorf("missing focus ring at %v: got %v, want %v", pt, pixel, ink)
				}
			}
			tt.MoveTo(ui.Point{Y: 400})
			tt.Advance(200 * time.Millisecond)

			// The neighbor's original center must still be its drop target
			// when the source starts a drag with an open tray.
			tt.Press(ui.Point{X: first.X + first.W/4, Y: first.Y + first.H/2}, 0)
			x, y := second.X+second.W/2, second.Y+second.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			blocks := f.state.OrchestrationBlocks()
			if f.changes != 1 || len(blocks) != 2 || len(blocks[0].Messages) != 3 {
				t.Fatalf("drop at the original neighbor center did not merge the turns: changes=%d blocks=%+v", f.changes, blocks)
			}
		})
	}
}

func TestQueueScrollResetsOnlyOnFullClear(t *testing.T) {
	seed := func(f *orchFixture) {
		for range 6 {
			f.state.EnqueueBlock("turn", nil, nil)
		}
	}
	f, tt := setupOrchestration(t, 490, 480, seed)
	first := queuePillBounds(t, tt, "#1 turn")
	tt.Scroll(first.Center(), 2000, 0)
	tt.Frame()
	last := queuePillBounds(t, tt, "#6 turn")
	if !tt.MustAccessNamed("#1 turn").Offscreen {
		t.Fatal("expected the first turn outside the scrolled viewport")
	}
	added := f.state.EnqueueBlock("extra", nil, nil)
	tt.Frame()
	if got := queuePillBounds(t, tt, "#6 turn"); got != last {
		t.Errorf("host append moved the last visible turn from %v to %v", last, got)
	}
	if _, ok := f.state.RemoveBlock(added.ID); !ok {
		t.Fatal("could not remove appended turn")
	}
	tt.Frame()
	if got := queuePillBounds(t, tt, "#6 turn"); got != last {
		t.Errorf("partial removal moved the last visible turn from %v to %v", last, got)
	}
	f.state.ClearOrchestration()
	seed(f)
	tt.Frame()
	tt.Frame()
	if got := queuePillBounds(t, tt, "#1 turn"); got != first {
		t.Errorf("same-frame clear and refill left the first turn at %v, want %v", got, first)
	}
}

func TestQueueRemovalAtScrollEndKeepsPointerTarget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		direction ui.Direction
		zoom      float32
		scroll    float32
		reduced   bool
		placement composer.OrchestrationPlacement
	}{
		{"left-to-right", ui.LeftToRight, 1, 2000, false, composer.OrchestrationAboveTopTray},
		{"right-to-left", ui.RightToLeft, 1, -2000, false, composer.OrchestrationAboveTopTray},
		{"zoomed", ui.LeftToRight, 1.25, 2000, false, composer.OrchestrationAboveTopTray},
		{"reduced motion", ui.LeftToRight, 1, 2000, true, composer.OrchestrationAboveTopTray},
		{"inside card", ui.LeftToRight, 1, 2000, false, composer.OrchestrationInsideCardTop},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ids []string
			f, tt := setupOrchestration(t, int(490*tc.zoom), 480, func(f *orchFixture) {
				f.placement = tc.placement
				for _, title := range []string{"alpha", "beta", "gamma", "delta", "epsilon"} {
					ids = append(ids, f.state.EnqueueBlock(title, nil, nil).ID)
				}
			})
			tt.SetDirection(tc.direction)
			tt.SetZoom(tc.zoom)
			tt.SetPreferences(ui.Preferences{ReduceMotion: tc.reduced})
			bounds := func(role ui.AccessRole, name string) ui.Rect {
				t.Helper()
				item, ok := tt.AccessByRole(role, name)
				if !ok || item.Offscreen {
					t.Fatalf("missing visible %q", name)
				}
				return item.Bounds
			}
			assertQueue := func(wantIDs []string, wantChanges int) {
				t.Helper()
				var gotIDs []string
				for _, block := range f.state.OrchestrationBlocks() {
					gotIDs = append(gotIDs, block.ID)
				}
				if !slices.Equal(gotIDs, wantIDs) || f.changes != wantChanges {
					t.Fatalf("queue IDs %v, changes %d; want %v, changes %d", gotIDs, f.changes, wantIDs, wantChanges)
				}
			}
			first := bounds(ui.RoleGroup, "#1 alpha")
			tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, tc.scroll, 0)
			last := bounds(ui.RoleGroup, "#5 epsilon")
			penultimate := bounds(ui.RoleGroup, "#4 delta")
			tt.MoveTo(ui.Point{X: penultimate.X + penultimate.W/2, Y: penultimate.Y + penultimate.H/2})
			tt.Advance(200 * time.Millisecond)
			remove := bounds(ui.RoleButton, "Remove block")
			x, y := remove.X+remove.W/2, remove.Y+remove.H/2
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(append(slices.Clone(ids[:3]), ids[4]), 1)
			tt.Advance(250 * time.Millisecond)
			if got := bounds(ui.RoleGroup, "#4 epsilon"); got != penultimate {
				t.Errorf("scrolled successor moved from %v to %v", penultimate, got)
			}
			if got := bounds(ui.RoleButton, "Remove block"); got != remove {
				t.Errorf("scrolled Remove moved from %v to %v", remove, got)
			}
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(ids[:3], 2)

			// There is no successor. A third click must leave the predecessor alone.
			tt.ClickAt(ui.Point{X: x, Y: y})
			assertQueue(ids[:3], 2)

			tt.MoveTo(ui.Point{X: 0, Y: 470})
			tt.Advance(250 * time.Millisecond)
			if got := bounds(ui.RoleGroup, "#3 gamma"); got != last {
				t.Errorf("leaving the rail should restore its natural scroll end: %v, want %v", got, last)
			}
		})
	}
}

func TestQueuePointerOwnsPreviewWithKeyboardFocusElsewhere(t *testing.T) {
	_, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
		f.state.EnqueueBlock("beta", nil, []composer.QueuedAttachment{{ID: "b", Kind: "file", Name: "beta.pdf"}})
	})
	tabTo := func(role ui.AccessRole, name string) {
		t.Helper()
		for range 30 {
			if item, ok := tt.AccessByRole(role, name); ok && item.Focused {
				return
			}
			tt.Key(0, ui.KeyTab)
		}
		t.Fatalf("Tab did not reach %q", name)
	}
	center := func(role ui.AccessRole, name string) ui.Point {
		t.Helper()
		item, ok := tt.AccessByRole(role, name)
		if !ok || item.Offscreen {
			t.Fatalf("missing visible %q", name)
		}
		return ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2}
	}
	preview := func(want string) {
		t.Helper()
		tt.Advance(200 * time.Millisecond)
		item, _ := tt.AccessByRole(ui.RoleTooltip, "")
		if !strings.Contains(item.Name, want) {
			t.Fatalf("preview = %q, want %q", item.Name, want)
		}
	}

	tabTo(ui.RoleGroup, "#2 beta")
	preview("beta.pdf")
	tt.MoveTo(center(ui.RoleGroup, "#1 alpha"))
	preview("alpha.pdf")
	tt.MoveTo(ui.Point{X: 0, Y: 460})
	preview("beta.pdf")

	tabTo(ui.RoleButton, "Remove block")
	preview("Remove block")
	tt.MoveTo(center(ui.RoleButton, "Send immediately"))
	preview("Send immediately")
}

func TestQueuePresentationEndsWhenRailBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"queue disabled", "filtered queue disabled", "hidden route", "window hidden", "disabled ancestor"} {
		t.Run(mode, func(t *testing.T) {
			state := composer.NewState()
			state.EnqueueBlock("alpha", nil, []composer.QueuedAttachment{{ID: "a", Kind: "file", Name: "alpha.pdf"}})
			unavailable := ui.NewSignal(false)
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).
					Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).Children(func() {
					ui.DynamicOn(func() bool {
						return !(unavailable.Get() && (mode == "queue disabled" || mode == "filtered queue disabled"))
					}, func(en bool) {
						composer.Composer(state, composer.Options{
							TopTray: func() { ui.Text("Top tray") },
							Orchestration: composer.OrchestrationOptions{
								Enabled:        en,
								HideBatchCards: mode == "filtered queue disabled",
							},
						})
					})
				})
			}, 760, 480)
			tt.SetLocale("en")
			tt.Frame()

			setUnavailable := func(value bool) {
				if mode == "window hidden" {
					tt.SetWindowHidden(value)
				} else {
					unavailable.Set(value)
					tt.SettleFrames(2)
				}
			}
			hoverFirst := func() {
				t.Helper()
				first, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
				if !ok || first.Offscreen {
					t.Fatal("queue block must be visible")
				}
				r := first.Bounds
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(200 * time.Millisecond)
				if !tt.HasText("alpha.pdf") {
					t.Fatal("queue preview must be visible before hiding")
				}
			}

			hoverFirst()
			setUnavailable(true)
			if item, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok && !item.Offscreen {
				t.Errorf("unavailable queue kept its preview: %q", item.Name)
			}
			setUnavailable(false)
			hoverFirst()

			remove, ok := tt.AccessByRole(ui.RoleButton, "Remove block")
			if !ok || remove.Offscreen {
				t.Fatal("missing visible Remove")
			}
			r := remove.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			setUnavailable(true)
			setUnavailable(false)
			reopened, open := tt.AccessByRole(ui.RoleTextField, "Message composer")
			tt.Advance(250 * time.Millisecond)
			settled, done := tt.AccessByRole(ui.RoleTextField, "Message composer")
			if !open || !done || reopened.Bounds != settled.Bounds {
				t.Errorf("empty rail resumed closing after it became available: %v, settled %v", reopened.Bounds, settled.Bounds)
			}
		})
	}
}

func TestQueueOverviewClosesWhenMutationBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "read-only", "disabled ancestor", "late disabled ancestor"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			state.EnqueueBlock("alpha", nil, nil)
			state.EnqueueBlock("beta", nil, nil)
			unavailable := ui.NewSignal(false)
			changes, rejects := 0, 0
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				parent := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End)).
					Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" })
				parent.Children(func() {
					comp := composer.Composer(&state, composer.Options{
						ReadOnly: func() bool { return unavailable.Get() && mode == "read-only" },
						Orchestration: composer.OrchestrationOptions{
							Enabled:  true,
							OnChange: func() { changes++ },
							OnReject: func(string) { rejects++ },
						},
					})
					if mode == "disabled" {
						comp.Disabled(unavailable)
					}
				})
				if mode == "late disabled ancestor" {
					parent.Disabled(unavailable)
				}
			})
			const trigger = "Manage queue and batch merge"
			click(t, tt, trigger)
			for _, label := range []string{"#1 alpha", "#2 beta"} {
				row, ok := tt.AccessByRole(ui.RoleCheckBox, label)
				if !ok {
					t.Fatalf("missing queue selection row %q", label)
				}
				r := row.Bounds
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				row, ok = tt.AccessByRole(ui.RoleCheckBox, label)
				if !ok || !row.Checked {
					t.Fatalf("queue row %q did not select", label)
				}
			}
			action := "Merge selected"
			if mode == "disabled" {
				action = "Clear all"
			}
			r, ok := tt.Find(action)
			if !ok {
				t.Fatalf("missing queue action %q", action)
			}

			// Release a press on the old popup in the frame that availability changes.
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			unavailable.Set(true)
			tt.Release(ui.Point{X: x, Y: y})
			tt.Frame()
			if btn, ok := tt.AccessByRole(ui.RoleButton, trigger); !ok || !btn.Disabled || btn.Expanded {
				t.Fatalf("unavailable overflow trigger = %+v (found %v)", btn, ok)
			}
			if tt.HasText("Merge selected") || tt.HasText("Clear all") {
				t.Fatal("queue overview stayed open while unavailable")
			}
			if len(state.OrchestrationBlocks()) != 2 || changes != 0 || rejects != 0 {
				t.Fatalf("unavailable overflow action mutated the queue or called the host: blocks=%v change=%d reject=%d", state.OrchestrationBlocks(), changes, rejects)
			}
			unavailable.Set(false)
			tt.SettleFrames(2)
			if tt.HasText("Clear all") {
				t.Fatal("the unavailable overview reopened")
			}
			click(t, tt, trigger)
			if !tt.HasText("Clear all") {
				t.Fatal("queue overview could not reopen on demand")
			}
		})
	}
}

func TestQueueReorderRTL(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source int
		target func([]ui.Rect) float32
		want   []string
	}{
		{"visual right end", 2, func(r []ui.Rect) float32 { return r[0].X + r[0].W + 3 }, []string{"gamma", "alpha", "beta"}},
		{"middle gap", 0, func(r []ui.Rect) float32 { return (r[1].X + r[2].X + r[2].W) / 2 }, []string{"beta", "alpha", "gamma"}},
		{"visual left end", 0, func(r []ui.Rect) float32 { return r[2].X - 3 }, []string{"beta", "gamma", "alpha"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state composer.State
			names := []string{"alpha", "beta", "gamma"}
			for _, name := range names {
				state.EnqueueBlock(name, nil, nil)
			}
			changes := 0
			tt := testkit.NewToolbar(t, 850, 480, false, func() {
				ui.Column().Style(s.Width(s.Fill)).Style(s.Pose(s.Transform{ScaleX: .9, ScaleY: .9})).Children(func() {
					testkit.WithReducedMotion(func() {
						composer.Composer(&state, composer.Options{
							Orchestration: composer.OrchestrationOptions{
								Enabled: true, OnChange: func() { changes++ },
							},
						})
					})
				})
			})
			tt.SetDirection(ui.RightToLeft)
			tt.SetScale(1.25)
			tt.Frame()
			var bounds []ui.Rect
			for _, label := range []string{"#1 alpha", "#2 beta", "#3 gamma"} {
				pill, ok := tt.AccessByRole(ui.RoleGroup, label)
				if !ok || pill.Offscreen {
					t.Fatalf("missing visible pill %q", label)
				}
				bounds = append(bounds, pill.Bounds)
			}
			if !(bounds[0].X > bounds[1].X && bounds[1].X > bounds[2].X) {
				t.Fatalf("RTL queue bounds = %v", bounds)
			}
			from := bounds[tc.source]
			x, y := tc.target(bounds), from.Y+from.H/2
			tt.Press(ui.Point{X: from.X + from.W/2, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			var got []string
			for _, block := range state.OrchestrationBlocks() {
				got = append(got, block.Messages[0].Text)
			}
			if changes != 1 || !slices.Equal(got, tc.want) {
				t.Fatalf("drag produced %v in %d changes, want %v", got, changes, tc.want)
			}
		})
	}
}

func TestQueueKeyboardReorderRTL(t *testing.T) {
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("alpha", nil, nil)
		f.state.EnqueueBlock("beta", nil, nil)
	})
	tt.SetDirection(ui.RightToLeft)
	for i := 0; i < 30 && !tt.Focused("#1 alpha"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("#1 alpha") {
		t.Fatal("could not focus first RTL queue block")
	}
	tt.Key(ui.Alt, ui.KeyLeft)
	if !tt.Focused("#2 alpha") || f.state.OrchestrationBlocks()[1].Messages[0].Text != "alpha" {
		t.Fatalf("Alt+Left did not move the focused block visually left: %+v", f.state.OrchestrationBlocks())
	}
	tt.Key(ui.Alt, ui.KeyRight)
	if !tt.Focused("#1 alpha") || f.state.OrchestrationBlocks()[0].Messages[0].Text != "alpha" || f.changes != 2 {
		t.Fatalf("Alt+Right did not move it back: %+v (%d changes)", f.state.OrchestrationBlocks(), f.changes)
	}
}

func TestQueueDragRetiresWhenComposerBecomesUnavailable(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "hidden route", "window hidden", "read only", "rail disabled"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			alpha := state.EnqueueBlock("alpha", nil, nil)
			beta := state.EnqueueBlock("beta", nil, nil)
			unavailable := ui.NewSignal(false)
			changes, rejects := 0, 0
			tt := testkit.NewToolbar(t, 760, 480, false, func() {
				ui.Column().Style(s.Width(s.Fill)).Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
					Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
					testkit.WithReducedMotion(func() {
						ui.DynamicOn(func() bool {
							return !(unavailable.Get() && mode == "rail disabled")
						}, func(en bool) {
							comp := composer.Composer(&state, composer.Options{
								ReadOnly: func() bool { return unavailable.Get() && mode == "read only" },
								Orchestration: composer.OrchestrationOptions{
									Enabled:  en,
									OnChange: func() { changes++ },
									OnReject: func(string) { rejects++ },
								},
							})
							if mode == "disabled" {
								comp.Disabled(unavailable)
							}
						})
					})
				})
			})
			first, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
			second, ok2 := tt.AccessByRole(ui.RoleGroup, "#2 beta")
			if !ok || !ok2 {
				t.Fatal("missing queue pills")
			}
			a, b := first.Bounds, second.Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(ui.Point{X: a.X + a.W/2, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			lifted, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
			if !ok || lifted.Bounds.X <= a.X {
				t.Fatal("queue drag did not lift the source toward its target")
			}
			unavailable.Set(true)
			if mode == "window hidden" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			unavailable.Set(false)
			if mode == "window hidden" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			// Move the still-held pointer inside the merge target after restoring the rail.
			tt.MoveTo(ui.Point{X: x + 12, Y: y})
			tt.Release(ui.Point{X: x + 12, Y: y})
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != alpha.ID || changes != 0 || rejects != 0 {
				t.Fatalf("retired drag: blocks=%v changes=%d rejects=%d", got, changes, rejects)
			}

			// A fresh press can still move the first block past the second.
			x = b.X + b.W - 2
			tt.Press(ui.Point{X: a.X + 12, Y: y}, 0)
			tt.MoveTo(ui.Point{X: x, Y: y})
			tt.Release(ui.Point{X: x, Y: y})
			if got := state.OrchestrationBlocks(); len(got) != 2 || got[0].ID != beta.ID || changes != 1 || rejects != 0 {
				t.Fatalf("fresh drag: blocks=%v changes=%d rejects=%d", got, changes, rejects)
			}
		})
	}
}

func TestInstanceReducedQueueTracksPointer(t *testing.T) {
	reduced := ui.NewSignal(true)
	var state composer.State
	state.EnqueueBlock("alpha", nil, nil)
	state.EnqueueBlock("beta", nil, nil)
	tt := testkit.NewToolbar(t, 760, 480, false, func() {
		theme.WithReducedMotion(reduced, func() {
			composer.Composer(&state, composer.Options{Orchestration: composer.OrchestrationOptions{Enabled: true}})
		})
	})
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	bounds := func() ui.Rect {
		e, ok := tt.AccessByRole(ui.RoleGroup, "#1 alpha")
		if !ok {
			t.Fatal("missing dragged pill")
		}
		return e.Bounds
	}
	b := bounds()
	x, y := b.X+b.W/2, b.Y+b.H/2
	for _, end := range []string{"escape", "cancel", "release", "toggle"} {
		reduced.Set(end != "toggle")
		tt.Frame()
		tt.Press(ui.Point{X: x, Y: y}, 0)
		for _, dx := range []float32{12, 30, 18} {
			tt.MoveTo(ui.Point{X: x + dx, Y: y})
			if !reduced.Peek() {
				reduced.Set(true)
				tt.Frame()
			}
			if got := bounds().X - b.X; math.Abs(float64(got-dx)) > 1 {
				t.Fatalf("%s: pointer moved %.1f DIP, pill moved %.1f", end, dx, got)
			}
		}
		switch end {
		case "escape":
			tt.Key(0, ui.KeyEscape)
			tt.Release(ui.Point{X: x + 18, Y: y})
		case "cancel":
			tt.CancelPress()
		default:
			tt.Release(ui.Point{X: x + 18, Y: y})
		}
		if bounds().X != b.X {
			t.Fatalf("%s retained translation", end)
		}
	}
}

func TestOrchestrationSummaryMergedMessagesAndBatches(t *testing.T) {
	for _, hide := range []bool{false, true} {
		state := composer.NewState()
		t.Cleanup(state.Close)
		first := state.EnqueueBlock("Release notes", nil, nil)
		extra := state.EnqueueBlock("Include limits", nil, nil)
		tt := testkit.NewDeferred(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			composer.Composer(state, composer.Options{
				Orchestration: composer.OrchestrationOptions{Enabled: true, HideBatchCards: hide},
			})
		}, 760, 320, testkit.WithReduceMotion(true))
		check := func(en, zh string) {
			t.Helper()
			for _, tc := range []struct{ locale, label string }{{"zh-Hans", zh}, {"en", en}} {
				tt.SetLocale(tc.locale)
				tt.Frame()
				if !tt.HasText(tc.label) {
					t.Fatalf("hide=%v: want %q in %q", hide, tc.label, tt.Texts())
				}
			}
		}
		check("2 turns · 2 msgs", "2 次 · 2 条")
		if !state.MergeBlocks(extra.ID, first.ID) {
			t.Fatal("merge failed")
		}
		check("1 turn · 2 msgs", "1 次 · 2 条")
		state.EnqueueBatch("Audit", composer.BatchProgress{})
		state.EnqueueBatch("Review", composer.BatchProgress{})
		if hide {
			check("1 turn · 2 msgs", "1 次 · 2 条")
		} else {
			check("1 turn · 2 batches", "1 次 · 2 批")
		}
	}
}

func TestOrchestrationSummaryThreeDigitFitsWithoutEllipsis(t *testing.T) {
	for _, tc := range []struct {
		locale        string
		width         float32
		want, batches string
	}{
		{"en", 760, "100T·101 msgs", "100T·100B"},
		{"zh-Hans", 760, "100 次 · 101 条", "100 次 · 100 批"},
		{"en", 380, "100T·101 msgs", "100T·100B"},
		{"zh-Hans", 380, "100次·101条", "100次·100批"},
	} {
		t.Run(fmt.Sprintf("%s/%.0f", tc.locale, tc.width), func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			b1 := state.EnqueueBlock("first turn", nil, nil)
			var ctx *ui.Context
			tt := testkit.New(t, func() {
				ctx = ui.Current()
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{
						Enabled:   true,
						Placement: composer.OrchestrationInsideCardTop,
					},
				})
			}, testkit.WithSize(tc.width, 320), testkit.WithReduceMotion(true))
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			firstBefore, ok := tt.AccessByRole(ui.RoleGroup, "#1 first turn")
			if !ok {
				t.Fatal("missing initial pill #1")
			}

			// Grow queue to 100 turns / 101 messages (first turn merged with 2 messages, plus 99 single turns).
			bExtra := state.EnqueueBlock("merged second", nil, nil)
			if !state.MergeBlocks(bExtra.ID, b1.ID) {
				t.Fatal("failed to merge extra message into first block")
			}
			for i := 2; i <= 100; i++ {
				state.EnqueueBlock("turn item", nil, nil)
			}
			tt.Frame()
			tt.Frame()

			firstAfter, ok := tt.AccessByRole(ui.RoleGroup, "#1 first turn")
			if !ok {
				t.Fatal("missing pill #1 after growing to 100 turns")
			}
			if firstAfter.Bounds.X != firstBefore.Bounds.X {
				t.Fatalf("%s: scroll track start shifted from X=%g to X=%g when counts grew to 3 digits", tc.locale, firstBefore.Bounds.X, firstAfter.Bounds.X)
			}

			checkQueueReadout(t, tt, ctx, 1, tc.want)
			for range 100 {
				state.EnqueueBatch("Audit", composer.BatchProgress{})
			}
			tt.SettleFrames(2)
			checkQueueReadout(t, tt, ctx, 1, tc.batches)
			if got := tt.MustAccessByRole(ui.RoleGroup, "#1 first turn").Bounds.X; got != firstBefore.Bounds.X {
				t.Fatalf("switching to batch count moved first card from %g to %g", firstBefore.Bounds.X, got)
			}
		})
	}
}

func TestOrchestrationUserEnqueueRevealsTailAndSummaryTooltip(t *testing.T) {
	for _, tc := range []struct {
		locale               string
		batchLabel, msgLabel string
		wantBatches          string
		wantMsgs             string
	}{
		{"en", "5 turns · 1 batch", "1 turn · 1 msg", "5 queued turns · 1 work batch", "1 queued turn · 1 message"},
		{"zh-Hans", "5 次 · 1 批", "1 次 · 1 条", "5 个待发 Turn · 1 个工作批次", "1 个待发 Turn · 1 条消息"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			state := composer.NewState()
			for i := 1; i <= 5; i++ {
				state.EnqueueBlock("queued turn", nil, nil)
			}
			state.EnqueueBatch("Audit", composer.BatchProgress{Completed: 5, Total: 8, Status: composer.BatchSilent})
			state.Text = "user submitted tail turn"

			tt := testkit.NewDeferred(t, func() {
				ui.Current().SetTheme(theme.Theme(true))
				composer.Composer(state, composer.Options{
					Status:         func() composer.Status { return composer.StatusStreaming },
					SubmitShortcut: composer.SubmitEnter,
					Orchestration: composer.OrchestrationOptions{
						Enabled: true,
					},
					OnSubmit: func(ev composer.SubmitEvent) {
						state.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityFIFO, false)
						state.ClearDraft()
					},
				})
			}, 560, 260, testkit.WithReduceMotion(true))
			tt.SetLocale(tc.locale)
			tt.Frame()
			tt.Frame()

			// Programmatic enqueues keep the first block anchored.
			first, ok := tt.AccessByRole(ui.RoleGroup, "#1 queued turn")
			if !ok || first.Offscreen {
				t.Fatalf("%s: programmatic seed should keep #1 visible, got %+v", tc.locale, first)
			}

			// Summary pill exposes an explanatory tooltip at regular width.
			summaryRect, ok := tt.Find(tc.batchLabel)
			if !ok {
				t.Fatalf("%s: missing summary pill %q", tc.locale, tc.batchLabel)
			}
			tt.MoveTo(summaryRect.Center())
			tt.Advance(700 * time.Millisecond)
			tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || tip.Name != tc.wantBatches {
				t.Fatalf("%s: summary pill tooltip = %q (ok=%v), want %q", tc.locale, tip.Name, ok, tc.wantBatches)
			}

			// User-initiated enqueue via Enter scrolls the newly appended tail block into view.
			ed, ok := tt.AccessByRole(ui.RoleTextField, "")
			if !ok {
				t.Fatal("missing composer editor")
			}
			tt.ClickAt(ed.Bounds.Center())
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Frame()

			tail, ok := tt.AccessByRole(ui.RoleGroup, "#6 user submitted tail turn")
			if !ok || tail.Offscreen {
				t.Fatalf("%s: user-submitted tail block should be scrolled into viewport, got ok=%v offscreen=%v bounds=%v", tc.locale, ok, tail.Offscreen, tail.Bounds)
			}

			// Also verify non-batch singular summary tooltip copy.
			state.ClearOrchestration()
			state.EnqueueBlock("only turn", nil, nil)
			tt.Frame()
			tt.Frame()
			msgRect, ok := tt.Find(tc.msgLabel)
			if !ok {
				t.Fatalf("%s: missing summary pill %q", tc.locale, tc.msgLabel)
			}
			tt.MoveTo(ui.Point{X: 2, Y: 2})
			tt.Frame()
			tt.MoveTo(msgRect.Center())
			tt.Advance(700 * time.Millisecond)
			tip2, ok := tt.AccessByRole(ui.RoleTooltip, "")
			if !ok || tip2.Name != tc.wantMsgs {
				t.Fatalf("%s: non-batch summary tooltip = %q (ok=%v), want %q", tc.locale, tip2.Name, ok, tc.wantMsgs)
			}
		})
	}
}

func TestOrchestrationRevealTargetsSubmittedBlockAcrossSameFrameAppendsAndUserFirst(t *testing.T) {
	t.Run("same-frame host programmatic appends do not scroll past submitted block", func(t *testing.T) {
		state := composer.NewState()
		for i := 1; i <= 3; i++ {
			state.EnqueueBlock("seed turn", nil, nil)
		}
		state.Text = "user focus"

		tt := testkit.NewDeferred(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			composer.Composer(state, composer.Options{
				Status:         func() composer.Status { return composer.StatusStreaming },
				SubmitShortcut: composer.SubmitEnter,
				Orchestration:  composer.OrchestrationOptions{Enabled: true},
				OnSubmit: func(ev composer.SubmitEvent) {
					state.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityFIFO, false)
					state.ClearDraft()
					// Host programmatically appends several blocks in the same frame after user submit.
					for i := 1; i <= 5; i++ {
						state.EnqueueBlock("host follow-up", nil, nil)
					}
				},
			})
		}, 480, 260, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer editor")
		}
		tt.ClickAt(ed.Bounds.Center())
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()

		userBlk, ok := tt.AccessByRole(ui.RoleGroup, "#4 user focus")
		if !ok || userBlk.Offscreen {
			t.Fatalf("submitted block scrolled offscreen after same-frame programmatic appends: ok=%v offscreen=%v bounds=%v", ok, userBlk.Offscreen, userBlk.Bounds)
		}
	})

	t.Run("UserFirst reveals inserted user block ahead of trailing callbacks", func(t *testing.T) {
		state := composer.NewState()
		for i := 1; i <= 6; i++ {
			state.EnqueueBlockWithPolicy("callback item", nil, nil, composer.TurnSourceAgentCallback, composer.QueuePriorityUserFirst, false)
		}
		state.Text = "priority user turn"

		tt := testkit.NewDeferred(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			composer.Composer(state, composer.Options{
				Status:         func() composer.Status { return composer.StatusStreaming },
				SubmitShortcut: composer.SubmitEnter,
				Orchestration:  composer.OrchestrationOptions{Enabled: true},
				OnSubmit: func(ev composer.SubmitEvent) {
					state.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityUserFirst, false)
					state.ClearDraft()
				},
			})
		}, 480, 260, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Scroll far right first so the start of the rail (where UserFirst inserts) is offscreen.
		scroll, ok := tt.AccessByRole(ui.RoleScroll, "")
		if !ok {
			t.Fatal("missing orchestration scroll view")
		}
		tt.Scroll(scroll.Bounds.Center(), 2000, 0)
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer editor")
		}
		tt.ClickAt(ed.Bounds.Center())
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()

		userBlk, ok := tt.AccessByRole(ui.RoleGroup, "#1 priority user turn")
		if !ok || userBlk.Offscreen {
			t.Fatalf("UserFirst submitted block should be revealed in viewport: ok=%v offscreen=%v bounds=%v", ok, userBlk.Offscreen, userBlk.Bounds)
		}
	})

	t.Run("deleted submitted block cancels reveal intent before layout", func(t *testing.T) {
		state := composer.NewState()
		for i := 1; i <= 5; i++ {
			state.EnqueueBlock("seed turn", nil, nil)
		}
		state.Text = "removed before layout"

		tt := testkit.NewDeferred(t, func() {
			ui.Current().SetTheme(theme.Theme(true))
			composer.Composer(state, composer.Options{
				Status:         func() composer.Status { return composer.StatusStreaming },
				SubmitShortcut: composer.SubmitEnter,
				Orchestration:  composer.OrchestrationOptions{Enabled: true},
				OnSubmit: func(ev composer.SubmitEvent) {
					blk := state.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityFIFO, false)
					state.ClearDraft()
					state.RemoveBlock(blk.ID)
					state.EnqueueBlock("later tail", nil, nil)
				},
			})
		}, 480, 260, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		ed, ok := tt.AccessByRole(ui.RoleTextField, "")
		if !ok {
			t.Fatal("missing composer editor")
		}
		tt.ClickAt(ed.Bounds.Center())
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()

		first, ok := tt.AccessByRole(ui.RoleGroup, "#1 seed turn")
		if !ok || first.Offscreen {
			t.Fatalf("deleting submitted block before layout should cancel reveal and keep #1 anchored: ok=%v offscreen=%v", ok, first.Offscreen)
		}
	})
}

func TestQueueSteerDisabledReason(t *testing.T) {
	for _, tc := range []struct {
		pill, action string
		width        int
	}{
		{"#1 first", "Send immediately", 420},
		{"/compact · Hard barrier", "Compact now", 760},
		{"Review · 1/1", "Dispatch batch now", 760},
	} {
		t.Run(tc.action, func(t *testing.T) {
			reason := ui.NewSignal("Waiting for approval")
			var target composer.TurnBlock
			f, tt := setupOrchestration(t, tc.width, 480, func(f *orchFixture) {
				switch tc.action {
				case "Compact now":
					target = f.state.EnqueueBarrier("/compact")
				case "Dispatch batch now":
					target = f.state.EnqueueBatch("Review", composer.BatchProgress{Completed: 1, Total: 1, Status: composer.BatchReady})
				default:
					target = f.state.EnqueueBlock("first", nil, nil)
					f.state.MergeBlocks(f.state.EnqueueBlock("second", nil, nil).ID, target.ID)
				}
				f.steerReason = func(b composer.TurnBlock) string {
					if b.ID != target.ID || b.Kind != target.Kind {
						t.Fatalf("unexpected block %+v", b)
					}
					return reason.Get()
				}
			})
			t.Cleanup(f.state.Close)
			tt.MoveTo(queuePillBounds(t, tt, tc.pill).Center())
			tt.Advance(200 * time.Millisecond)
			button := tt.MustAccessByRole(ui.RoleButton, tc.action)
			at := button.Bounds.Center()
			tt.MoveTo(at)
			check := func(want string) {
				t.Helper()
				tt.Frame()
				b := tt.MustAccessByRole(ui.RoleButton, tc.action)
				if b.ID != button.ID || b.Disabled != (want != "") || b.Description != want {
					t.Fatalf("button = %+v, want same button with reason %q", b, want)
				}
				if want == "" {
					want = tc.action
				}
				if tip := tt.MustAccessByRole(ui.RoleTooltip, ""); !strings.HasSuffix(tip.Name, want) || !tt.HasText(want) {
					t.Fatalf("action hint = %q, want %q", tip.Name, want)
				}
			}
			check(reason.Peek())
			tt.ClickAt(at)
			if len(f.steers) != 0 || f.changes != 0 || len(f.state.OrchestrationBlocks()) != 1 {
				t.Fatal("disabled action removed or dispatched the block")
			}
			reason.Set("Waiting for a connection")
			check(reason.Peek())
			reason.Set("")
			check("")
			x, y := int(button.Bounds.X+2), int(at.Y)
			enabled := tt.Image().RGBAAt(x, y)
			tt.MoveTo(ui.Point{X: button.Bounds.X - 2, Y: at.Y})
			tt.MoveTo(at)
			if hovered := tt.Image().RGBAAt(x, y); enabled != hovered {
				t.Errorf("re-enabled hover face = %v, after pointer re-entry = %v", enabled, hovered)
			}
			tt.ClickAt(at)
			if len(f.steers) != 1 || f.steers[0].ID != target.ID || len(f.state.OrchestrationBlocks()) != 0 {
				t.Fatal("re-enabled action did not dispatch its block")
			}
		})
	}
}

func TestQueueSteerDisabledDuringPress(t *testing.T) {
	for _, input := range []string{"pointer", "space"} {
		t.Run(input, func(t *testing.T) {
			reason := ui.NewSignal("")
			f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
				f.state.EnqueueBlock("first", nil, nil)
				f.steerReason = func(composer.TurnBlock) string { return reason.Get() }
			})
			t.Cleanup(f.state.Close)
			tt.MoveTo(queuePillBounds(t, tt, "#1 first").Center())
			const action = "Send immediately"
			at := tt.MustAccessByRole(ui.RoleButton, action).Bounds.Center()
			tt.MoveTo(at)
			if input == "pointer" {
				tt.Press(at, 0)
			} else {
				tt.MustFocus("#1 first")
				tt.Key(0, ui.KeyTab)
				if !tt.MustAccessByRole(ui.RoleButton, action).Focused {
					t.Fatal("Tab did not reach steer")
				}
				tt.KeyPress(0, ui.KeySpace)
			}
			reason.Set("Busy")
			if input == "pointer" {
				tt.Release(at)
			} else {
				tt.KeyRelease(0, ui.KeySpace)
			}
			if len(f.steers) != 0 || f.changes != 0 || len(f.state.OrchestrationBlocks()) != 1 {
				t.Fatal("late disable did not cancel activation")
			}
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("Busy") {
				t.Fatal("losing keyboard focus cleared the hovered reason")
			}
			tt.MustClick("Withdraw to edit")
			if !f.state.HasActiveCheckout() {
				t.Fatal("disabled steer blocked checkout")
			}
		})
	}
}

func TestQueueSteerKeyboardFocusOnDisable(t *testing.T) {
	const pill, action = "#1 first", "Send immediately"
	reason := ui.NewSignal("")
	f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
		f.state.EnqueueBlock("first", nil, nil)
		f.steerReason = func(composer.TurnBlock) string { return reason.Get() }
	})
	t.Cleanup(f.state.Close)
	tt.MustFocus(pill)
	tt.Key(0, ui.KeyTab)
	if !tt.MustAccessByRole(ui.RoleButton, action).Focused {
		t.Fatal("Tab did not reach steer")
	}
	tt.KeyPress(0, ui.KeySpace)
	reason.Set("Busy")
	tt.Frame()
	tt.KeyRepeat(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	if !tt.Focused(pill) || f.state.HasActiveCheckout() || len(f.steers) != 0 || f.changes != 0 {
		t.Fatal("disabling steer during Space must leave the unchanged pill focused")
	}
	if !tt.MustAccessByRole(ui.RoleButton, action).Disabled {
		t.Fatal("steer should remain visible and disabled")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.MustAccessByRole(ui.RoleButton, "Withdraw to edit").Focused {
		t.Fatal("Tab did not skip disabled steer")
	}
}

func TestQueueSteerRechecksAtActivation(t *testing.T) {
	for _, input := range []string{"pointer", "enter"} {
		t.Run(input, func(t *testing.T) {
			// A host policy can change without invalidating the rendered button.
			reason := ""
			f, tt := setupOrchestration(t, 760, 480, func(f *orchFixture) {
				f.state.EnqueueBlock("first", nil, nil)
				f.steerReason = func(composer.TurnBlock) string { return reason }
			})
			t.Cleanup(f.state.Close)
			tt.MustFocus("#1 first")
			tt.Key(0, ui.KeyTab)
			b := tt.MustAccessByRole(ui.RoleButton, "Send immediately")
			if !b.Focused || b.Disabled {
				t.Fatal("expected a focused, available action")
			}
			if input == "pointer" {
				tt.Press(b.Bounds.Center(), 0)
				reason = "Busy"
				tt.Release(b.Bounds.Center())
			} else {
				reason = "Busy"
				tt.Key(0, ui.KeyEnter)
			}
			if len(f.steers) != 0 || f.changes != 0 || f.state.OrchestrationTurnCount() != 1 {
				t.Fatal("activation ignored current host policy")
			}
		})
	}
}

func TestQueueSteerBatchRefreshAndBlackHover(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	progress := composer.BatchProgress{Completed: 1, Total: 1, Status: composer.BatchReady}
	batch := state.EnqueueBatch("Review", progress)
	reason := ui.NewSignal("")
	calls := 0
	tt := testkit.New(t, func() {
		composer.Composer(state, composer.Options{Orchestration: composer.OrchestrationOptions{
			Enabled: true,
			OnSteer: func(composer.TurnBlock) { t.Fatal("unexpected dispatch") },
			SteerDisabledReason: func(b composer.TurnBlock) string {
				calls++
				return b.Batch.Summary + reason.Get()
			},
		}})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if calls != 0 {
		t.Fatalf("resting queue queried the steer policy %d times", calls)
	}
	const action = "Dispatch batch now"
	tt.MoveTo(queuePillBounds(t, tt, "Review · 1/1").Center())
	b := tt.MustAccessByRole(ui.RoleButton, action)
	at := b.Bounds.Center()
	tt.MoveTo(at)
	checkStroke := func(want bool) {
		t.Helper()
		tt.Frame()
		edge := tt.Tokens().Peek().Border.Strong
		if tt.AreaHasColor(b.Bounds, edge, 2) != want {
			t.Fatalf("hover stroke at %v, want visible=%v, edge=%v", b.Bounds, want, edge)
		}
	}
	checkStroke(true)
	reason.Set("Busy")
	checkStroke(false)
	reason.Set("")
	checkStroke(true)
	progress.Summary = "Awaiting confirmation"
	if _, ok := state.UpdateBatch(batch.ID, progress); !ok {
		t.Fatal("failed to update the hovered batch")
	}
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleButton, action); !got.Disabled || got.Description != progress.Summary {
		t.Fatalf("steer policy missed updated batch, description = %q", got.Description)
	}
}
