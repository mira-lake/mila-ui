package quotapool_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestPreviewGraceFollowsSelection(t *testing.T) {
	for _, id := range []string{"aurora", "beacon"} {
		t.Run(id, func(t *testing.T) {
			f := newRailFixtureWith(t, true, samplePools()...)
			f.tt.MoveTo(ui.Point{X: 600, Y: 400})
			f.state.SetOpen("aurora", false)
			f.tt.SettleFrames(2)
			f.tt.Advance(90 * time.Millisecond)
			f.state.SetOpen(id, false)
			f.tt.SettleFrames(2)
			f.tt.Advance(80 * time.Millisecond)
			if f.state.OpenID() != id {
				t.Fatal("new preview inherited the previous deadline")
			}
			f.tt.Advance(time.Second)
			if f.state.OpenID() != "" {
				t.Fatal("preview did not expire")
			}
		})
	}
	f := newRailFixtureWith(t, true, samplePools()...)
	f.tt.MoveTo(ui.Point{X: 600, Y: 400})
	for _, id := range []string{"aurora", "beacon"} {
		f.state.SetOpen(id, false)
		f.tt.SettleFrames(2)
	}
	f.enterCard(t, "Beacon")
	f.tt.Advance(time.Second)
	if f.state.OpenID() != "beacon" {
		t.Fatal("preview expired under pointer")
	}
}

func TestPreviewKeyboardPinFocus(t *testing.T) {
	f := newRailFixtureWith(t, true, samplePools()...)
	tt := f.tt
	tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Aurora").Bounds.Center())
	tt.Advance(time.Second)
	if f.state.OpenID() != "aurora" || f.state.Pinned() {
		t.Fatal("expected hover preview")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Aurora") {
		t.Fatal("trigger not focused")
	}
	tt.Key(0, ui.KeyEnter)
	tt.SettleFrames(2)
	if !f.state.Pinned() {
		t.Fatal("preview not pinned")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Refresh quota") {
		t.Error("Tab did not reach the pinned card")
	}
	tt.Key(0, ui.KeyEscape)
	tt.SettleFrames(2)
	if !tt.Focused("Aurora") {
		t.Fatal("Escape did not return focus")
	}
	f.state.Open("beacon")
	tt.SettleFrames(2)
	if !tt.Focused("Aurora") {
		t.Error("programmatic selection stole focus")
	}
}

func TestResetInstantRepresentation(t *testing.T) {
	for _, layout := range []string{"rail", "detail"} {
		t.Run(layout, func(t *testing.T) {
			pools := samplePools()
			at := time.Now().Add(time.Hour)
			w := &pools[0].Groups[0].Windows[0]
			w.ResetsAt = at
			data := ui.NewSignalFunc(pools, nil)
			var st quotapool.RailState
			st.Open("aurora")
			var reader ui.Reader[quotapool.Pool]
			render := func(r ui.Reader[quotapool.Pool]) { reader = r }
			tt := testkit.New(t, func() {
				if layout == "rail" {
					quotapool.Rail(&st, data, quotapool.RailOptions{RenderCardFooter: render})
				} else {
					quotapool.DetailCard(func() quotapool.Pool { return data.Get()[0] }, quotapool.DetailCardOptions{RenderFooter: render})
				}
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			tt.SettleFrames(2)
			for _, next := range []time.Time{at.Round(0), at.In(time.FixedZone("Offset", 3600))} {
				w.ResetsAt = next
				data.Notify()
				tt.SettleFrames(2)
				if got := reader.Peek().Groups[0].Windows[0].ResetsAt; got != next {
					t.Errorf("reset time = %v, want %v", got, next)
				}
			}
		})
	}
}

func TestIndicatorMotionAcrossIDs(t *testing.T) {
	p := quotapool.Pool{ID: "a", Primary: 21}
	data := ui.NewSignalFunc(p, nil)
	tt := testkit.New(t, func() {
		quotapool.Indicator(data.Get, quotapool.IndicatorOptions{Variant: quotapool.VariantCornerBadge})
	}, testkit.WithoutTheme(), testkit.WithReduceMotion(false))
	tt.SettleFrames(2)
	p.ID, p.Primary = "b", 89
	data.Set(p)
	tt.SettleFrames(2)
	if tt.Animating() {
		t.Error("old pool animated into new pool")
	}
	p.Primary = 55
	data.Set(p)
	tt.SettleFrames(2)
	if !tt.Animating() {
		t.Error("same pool did not animate")
	}
}

func TestRailResetDismissMotion(t *testing.T) {
	var st quotapool.RailState
	mounted := ui.NewSignal(true)
	pools := samplePools()
	data := ui.NewSignalFunc(pools, nil)
	tt := testkit.New(t, func() { ui.Show(mounted, func() { quotapool.Rail(&st, data, quotapool.RailOptions{}) }) }, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(false))
	tt.SettleFrames(2)
	st.Reset()
	update := func(want bool) {
		st.Dismiss()
		pools[0].Primary -= 10
		data.Notify()
		tt.SettleFrames(2)
		if tt.Animating() != want {
			t.Errorf("motion after dismiss = %t, want %t", tt.Animating(), want)
		}
	}
	update(false)
	mounted.Set(false)
	tt.SettleFrames(2)
	mounted.Set(true)
	tt.SettleFrames(2)
	update(true)
}

func TestRailFooterSurvivesPlacement(t *testing.T) {
	pools := makeTwelvePools()
	var st quotapool.RailState
	st.Open(pools[1].ID)
	var draft *ui.Signal[string]
	var reader ui.Reader[quotapool.Pool]
	builds := 0
	tt := testkit.New(t, func() {
		quotapool.Rail(&st, pools, quotapool.RailOptions{RenderCardFooter: func(p ui.Reader[quotapool.Pool]) {
			builds++
			reader = p
			draft = ui.NewSignal("")
			input.Input(draft, input.Options{Label: prop.Str("Note")})
		}})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	original := reader
	tt.MustFocus("Note")
	tt.Type("draft")
	for _, size := range [][2]float32{{640, 180}, {160, 480}, {640, 480}} {
		tt.Resize(size[0], size[1])
		if size[0] == 160 {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.SettleFrames(4)
		rect := tt.MustAccessByRole(ui.RoleDialog, pools[1].Label).Bounds
		if rect.X < 11.5 || rect.X+rect.W > size[0]-11.5 || rect.Y < 11.5 || rect.Y+rect.H > size[1]-11.5 {
			t.Errorf("size %v: card outside margins: %v", size, rect)
		}
		if builds != 1 || original.Peek().ID != pools[1].ID || draft.Peek() != "draft" || !tt.Focused("Note") {
			t.Errorf("size %v: builds=%d draft=%q focused=%t", size, builds, draft.Peek(), tt.Focused("Note"))
		}
	}
}

func TestHorizontalRailMovingAnchor(t *testing.T) {
	pools := benchmarkPools(1)
	var st quotapool.RailState
	st.Open(pools[0].ID)
	top := ui.NewSignal(float32(224))
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Height(func() s.Length { return s.Px(top.Get()) }))
			quotapool.Rail(&st, pools, quotapool.RailOptions{Horizontal: true})
		})
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	for _, y := range []float32{224, 0, 224} {
		top.Set(y)
		tt.SettleFrames(4)
		rect := tt.MustAccessByRole(ui.RoleDialog, pools[0].Label).Bounds
		if rect.Y+rect.H != 488 {
			t.Errorf("top %g: card bounds %v, want 12 bottom margin", y, rect)
		}
	}
}

func TestElapsedHintTracksDirection(t *testing.T) {
	elapsed := 84.0
	p := quotapool.Pool{ID: "p", Groups: []quotapool.Group{{Windows: []quotapool.Window{{Label: "W", Remaining: 10, Elapsed: &elapsed}}}}}
	mode := ui.NewSignal(quotapool.DisplayUsed)
	tt := testkit.New(t, func() { quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{DisplayMode: mode.Get}) }, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		tt.SetDirection(dir)
		for _, m := range []quotapool.DisplayMode{quotapool.DisplayUsed, quotapool.DisplayRemaining} {
			tt.MoveTo(ui.Point{X: 400, Y: 240})
			mode.Set(m)
			tt.SettleFrames(3)
			bar := tt.MustAccessByRole(ui.RoleMeter, "").Bounds
			share := float32(0.84)
			if (m == quotapool.DisplayRemaining) != (dir == ui.RightToLeft) {
				share = 1 - share
			}
			tt.MoveTo(ui.Point{X: bar.X + share*bar.W, Y: bar.Center().Y})
			tt.Advance(700 * time.Millisecond)
			if tip := tt.MustAccessByRole(ui.RoleTooltip, ""); tip.Name != "84% elapsed" {
				t.Errorf("dir=%v mode=%v tip=%q", dir, m, tip.Name)
			}
		}
	}
}

func TestSingleWindowProjection(t *testing.T) {
	p := benchmarkPools(1)[0]
	data := ui.NewSignalFunc(p, nil)
	reads := 0
	tt := testkit.New(t, func() {
		quotapool.DetailCard(data.Get, quotapool.DetailCardOptions{MaxHeight: 350, DisplayMode: func() quotapool.DisplayMode {
			reads++
			return quotapool.DisplayUsed
		}})
	}, testkit.WithSize(640, 480), testkit.WithoutTheme(), testkit.WithReduceMotion(true))
	tt.SettleFrames(3)
	reads = 0
	p.Groups[0].Windows[0].Remaining = 11
	data.Notify()
	tt.SettleFrames(2)
	if !tt.HasText("89%") || reads != 1 {
		t.Fatalf("one changed window caused %d mode reads, want one updated reading", reads)
	}
}

func TestRefreshCoalescesUntilHostFinishes(t *testing.T) {
	for _, layout := range []string{"detail", "rail"} {
		t.Run(layout, func(t *testing.T) {
			p := samplePools()[0]
			busy := ui.NewSignal(false)
			calls := 0
			refresh := func() { calls++; busy.Set(true) }
			read := func() quotapool.Pool { q := p; q.Refreshing = busy.Get(); return q }
			var st quotapool.RailState
			st.Open(p.ID)
			tt := testkit.New(t, func() {
				if layout == "rail" {
					quotapool.Rail(&st, func() []quotapool.Pool { return []quotapool.Pool{read()} }, quotapool.RailOptions{OnRefresh: func(quotapool.Pool) { refresh() }})
				} else {
					quotapool.DetailCard(read, quotapool.DetailCardOptions{OnRefresh: refresh})
				}
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.SettleFrames(2)
			tt.MustClick("Refresh quota")
			tt.SettleFrames(2)
			btn := tt.MustAccessByRole(ui.RoleButton, "Refresh quota")
			if !btn.Busy || btn.Description != "Refreshing…" {
				t.Errorf("busy=%t description=%q", btn.Busy, btn.Description)
			}
			tt.MustAccessByRole(ui.RoleStatus, "Refreshing…")
			tt.ClickAt(btn.Bounds.Center())
			tt.MustFocus("Refresh quota")
			tt.Key(0, ui.KeyEnter)
			if layout == "rail" {
				st.Dismiss()
				tt.SettleFrames(2)
				clickPool(t, tt, p.Label)
			}
			if calls != 1 {
				t.Errorf("got %d requests while refreshing, want 1", calls)
			}
			busy.Set(false)
			tt.SettleFrames(2)
			if btn := tt.MustAccessByRole(ui.RoleButton, "Refresh quota"); btn.Busy || btn.Description == "Refreshing…" {
				t.Error("busy indication outlived refresh")
			}
			tt.MustClick("Refresh quota")
			if calls != 2 {
				t.Errorf("got %d requests after completion, want 2", calls)
			}
		})
	}
}

func TestFooterFocusAcrossPoolIDs(t *testing.T) {
	for _, layout := range []string{"detail", "rail"} {
		t.Run(layout, func(t *testing.T) {
			pools := samplePools()
			which := ui.NewSignal(0)
			var st quotapool.RailState
			st.Open(pools[0].ID)
			var draft *ui.Signal[string]
			var card ui.Element
			footer := func(r ui.Reader[quotapool.Pool]) {
				p := r.Peek()
				if p.ID != pools[2].ID {
					draft = ui.NewSignal("")
					input.Input(draft, input.Options{Label: prop.Str("Note")})
				}
			}
			tt := testkit.New(t, func() {
				if layout == "rail" {
					quotapool.Rail(&st, pools, quotapool.RailOptions{RenderCardFooter: footer})
				} else {
					card = quotapool.DetailCard(func() quotapool.Pool { return pools[which.Get()] }, quotapool.DetailCardOptions{RenderFooter: footer})
				}
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			tt.SettleFrames(2)
			selectPool := func(i int) {
				if layout == "rail" {
					st.Open(pools[i].ID)
				} else {
					which.Set(i)
				}
				tt.SettleFrames(3)
			}
			tt.MustFocus("Note")
			tt.Type("first")
			selectPool(1)
			if draft.Peek() != "" {
				t.Error("previous pool's draft reached the new editor")
			}
			assertCard := func(i int) {
				t.Helper()
				role := ui.RoleGroup
				if layout == "rail" {
					role = ui.RoleDialog
				} else if !ui.Untrack(card.Focused) {
					t.Error("card root did not receive focus")
				}
				target, ok := tt.AccessByRole(role, pools[i].Label)
				if !ok || !target.Focused || !target.Focusable {
					t.Fatalf("pool %s focus target missing or unfocused", pools[i].Label)
				}
				focus := tt.Tokens().Peek().Focus
				b := target.Bounds
				x := int(b.X + b.W + focus.Offset)
				if got := tt.Image().RGBAAt(x, int(b.Center().Y)); got != testkit.ColorFromStyle(focus.Ring) {
					t.Errorf("missing theme focus ring at right edge of %s: %v", pools[i].Label, got)
				}
			}
			assertCard(1)
			tt.MustFocus("Note")
			selectPool(2)
			assertCard(2)
		})
	}
}

func TestVerticalScrollKeepsPanelAligned(t *testing.T) {
	pools := makeTwelvePools()
	var st quotapool.RailState
	st.Open(pools[4].ID)
	tt := testkit.New(t, func() {
		quotapool.Rail(&st, pools, quotapool.RailOptions{})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	offset := func() float32 {
		tt.SettleFrames(3)
		panel := tt.MustAccessByRole(ui.RoleDialog, pools[4].Label).Bounds
		anchor := tt.MustAccessByRole(ui.RoleButton, pools[4].Label).Bounds
		return panel.Y - anchor.Y
	}
	before := offset()
	st.Scroll().ScrollTo(0, 80)
	if after := offset(); after != before {
		t.Errorf("panel jumped relative to its trigger during scrolling: %g to %g", before, after)
	}
}
