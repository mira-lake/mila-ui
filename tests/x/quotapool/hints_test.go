package quotapool_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func awaitQuotaHint(t *testing.T, h *testkit.Harness) ui.AccessInfo {
	t.Helper()
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		if d, ok := h.NextTimer(); ok && d < time.Second {
			h.Advance(d)
		}
	}
	h.SettleFrames(3)
	return h.MustAccessByRole(ui.RoleTooltip, "")
}

func TestReadingHintLiveTickAndFocus(t *testing.T) {
	start := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
	remaining := ui.NewSignal(8.0)
	mode := ui.NewSignal(quotapool.DisplayUsed)
	elapsed := 50.0
	h := testkit.New(t, func() {
		quotapool.DetailCard(func() quotapool.Pool {
			win := quotapool.Window{Label: "Fast", Remaining: remaining.Get(), Elapsed: &elapsed, ResetsAt: start.Add(time.Hour)}
			return quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: []quotapool.Window{win}}}}
		}, quotapool.DetailCardOptions{DisplayMode: mode.Get})
	}, testkit.WithNow(start))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.MoveTo(h.MustAccessByRole(ui.RoleMeter, "").Bounds.Center())
	check := func() {
		t.Helper()
		tip := awaitQuotaHint(t, h)
		texts := h.Texts()
		if tip.Name != "50% elapsed" || len(texts) == 0 || texts[len(texts)-1] != tip.Name {
			t.Errorf("tick %q, visible %v", tip.Name, h.Texts())
		}
	}
	check()
	remaining.Set(27)
	check()
	mode.Set(quotapool.DisplayRemaining)
	check()
	h.Key(0, ui.KeyTab)
	h.SettleFrames(3)
	var hints []string
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleTooltip {
			hints = append(hints, n.Name)
		}
	}
	if len(hints) != 1 || hints[0] != "Resets 12/22 at 16:00" {
		t.Errorf("Tab left %v", hints)
	}
}

func TestReadingHintKeyboardAfterHeaderHover(t *testing.T) {
	start := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
	elapsed := 50.0
	win := quotapool.Window{Label: "Fast", Remaining: 85, Elapsed: &elapsed, ResetsAt: start.Add(time.Hour)}
	pool := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Title: "Main", Windows: []quotapool.Window{win}}}}
	h := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{
			ShowClose: true, OnClose: func() {}, MaxHeight: 350,
		})
	}, testkit.WithNow(start))
	h.SetLocale("en")
	h.SettleFrames(3)
	bar := h.MustAccessByRole(ui.RoleMeter, "").Bounds
	h.MoveTo(bar.Center())
	check := func(want string) {
		t.Helper()
		h.Advance(time.Second)
		h.SettleFrames(3)
		var tips []string
		for _, n := range h.AccessAll() {
			if n.Role == ui.RoleTooltip {
				tips = append(tips, n.Name)
			}
		}
		if len(tips) != 1 || tips[0] != want {
			t.Fatalf("tips %v, want only %q", tips, want)
		}
	}
	check("50% elapsed")
	// Let the header hint open before moving to the time. The pointer
	// hasn't moved, so an old tick hint must not replace keyboard feedback.
	h.Key(0, ui.KeyTab)
	check("Close quota details")
	h.Key(0, ui.KeyTab)
	const reset = "Resets 12/22 at 16:00"
	if !h.Focused("1h · " + reset) {
		t.Fatal("Tab missed the reset time")
	}
	check(reset)
	point := bar.Center()
	point.X++
	h.MoveTo(point)
	check("50% elapsed")
}

func TestReadingHintRailExitEscape(t *testing.T) {
	var state quotapool.RailState
	defer state.Reset()
	escaped := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escaped++ })
		quotapool.Rail(&state, []quotapool.Pool{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, quotapool.RailOptions{})
	})
	h.SettleFrames(3)
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Beta").Bounds.Center())
	awaitQuotaHint(t, h)
	state.Open("a")
	h.Settle(time.Second)
	h.MustAccessByRole(ui.RoleDialog, "Alpha")
	h.Key(0, ui.KeyEscape)
	if state.OpenID() != "" || escaped != 0 {
		t.Fatal("first Escape did not dismiss only the card")
	}
	h.Frame()
	h.Key(0, ui.KeyEscape)
	if escaped != 1 {
		t.Fatalf("outer Escape fired %d times", escaped)
	}
}

func TestReadingHintBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name        string
		top, height float32
		last        bool
	}{
		{"top", 66, 360, false}, {"short", 8, 254, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wins := []quotapool.Window{{Label: "One", Remaining: 11}, {Label: "Two", Remaining: 22}, {Label: "Three", Remaining: 33}, {Label: "Four", Remaining: 44}}
			i := 0
			if tc.last {
				i = 3
			}
			wins[i].Label = strings.Repeat("window ", 13)
			p := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: wins}}}
			var card ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Padding(tc.top, 0, 0, 0)).Children(func() {
					card = quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{})
				})
			}, testkit.WithSize(520, tc.height), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)
			var bar ui.Rect
			for _, n := range h.AccessAll() {
				if n.Role == ui.RoleMeter && strings.HasPrefix(n.Name, wins[i].Label) {
					bar = n.Bounds
				}
			}
			h.MoveTo(bar.Center())
			tip := awaitQuotaHint(t, h)
			if !tc.last && !tip.Bounds.Intersect(card.Bounds()).Empty() {
				t.Errorf("hint %v overlaps card %v", tip.Bounds, card.Bounds())
			}
			if !tip.Bounds.Intersect(bar).Empty() {
				t.Errorf("hint %v overlaps bar %v", tip.Bounds, bar)
			}
			for j, txt := range []string{"89%", "78%", "67%", "56%"} {
				r, ok := h.Find(txt)
				if !ok || (!tc.last || j == i) && !r.Intersect(tip.Bounds).Empty() {
					t.Errorf("covered %s at %v", txt, r)
				}
			}
		})
	}
}

func TestReadingHintReflow(t *testing.T) {
	start := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
	wins := []quotapool.Window{
		{Label: "First"},
		{Label: "Fast", ResetsAt: start.Add(time.Hour)},
		{Label: "Slow"},
		{Label: "Last"},
	}
	p := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: wins}}}
	h := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{MaxHeight: 185}).Role(ui.RoleGroup).Label("Pool")
	}, testkit.WithSize(1440, 900), testkit.WithNow(start), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.Key(0, ui.KeyTab)
	const label = "Resets 12/22 at 16:00"
	check := func() ui.Rect {
		t.Helper()
		h.SettleFrames(4)
		tip := h.MustAccessByRole(ui.RoleTooltip, label)
		card := h.MustAccessByRole(ui.RoleGroup, "Pool").Bounds
		if tip.Bounds != tip.UnclippedBounds || tip.Bounds.Empty() || !tip.Bounds.Intersect(card).Empty() {
			t.Errorf("misplaced hint %v (full %v), card %v", tip.Bounds, tip.UnclippedBounds, card)
		}
		return tip.Bounds
	}
	check()
	h.Resize(380, 700)
	before := check()
	btn := h.MustAccessByRole(ui.RoleButton, "1h · "+label).Bounds
	h.Scroll(btn.Center(), 0, 16)
	if after := check(); before != after || h.MustAccessByRole(ui.RoleButton, "1h · "+label).Bounds.Y == btn.Y {
		t.Errorf("scroll should move the row but keep hint at card edge: %v -> %v", before, after)
	}
	h.Resize(520, 700)
	h.SetZoom(1.25)
	check()
	h.SetDirection(ui.RightToLeft)
	check()
	h.Resize(1440, 900)
	check()
}

func TestReadingHintScrollAndRehover(t *testing.T) {
	wins := []quotapool.Window{{Label: strings.Repeat("Large ", 10)}, {Label: "Second"}, {Label: "Last"}}
	p := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: wins}}}
	var card ui.Element
	h := testkit.New(t, func() {
		card = quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{MaxHeight: 150})
	}, testkit.WithSize(400, 700), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	bar := h.MustAccessByRole(ui.RoleMeter, "").Bounds
	point := bar.Center()
	h.MoveTo(point)
	before := awaitQuotaHint(t, h)
	h.Scroll(point, 0, 4)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("scroll did not dismiss native hint")
	}
	point.X++
	h.MoveTo(point)
	after := awaitQuotaHint(t, h)
	if bar.Y == h.MustAccessByRole(ui.RoleMeter, "").Bounds.Y || after.Bounds != before.Bounds || !after.Bounds.Intersect(card.Bounds()).Empty() {
		t.Errorf("reopened hint moved off the card edge: %v -> %v", before.Bounds, after.Bounds)
	}
}

func TestReadingHintBindingCost(t *testing.T) {
	measure := func(n int) (int, int) {
		pools := make([]quotapool.Pool, n)
		wins := make([]quotapool.Window, n)
		for i := range pools {
			id := strconv.Itoa(i)
			pools[i] = quotapool.Pool{ID: id, Label: id}
			wins[i] = quotapool.Window{ID: id, Label: id}
		}
		start := time.Date(2026, 12, 22, 15, 0, 0, 0, time.Local)
		wins[0].ResetsAt = start.Add(time.Hour)
		var state quotapool.RailState
		defer state.Reset()
		h := testkit.New(t, func() {
			quotapool.Rail(&state, pools, quotapool.RailOptions{})
		}, testkit.WithReduceMotion(true))
		h.SettleFrames(3)
		state.Open("0")
		h.SettleFrames(3)
		before := h.Stats().Bindings
		state.Open("1")
		h.SettleFrames(3)
		rail := h.Stats().Bindings - before
		h.AssertZeroIdleRepaints(10)
		p := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: wins}}}
		tt := testkit.New(t, func() {
			quotapool.DetailCard(staticPool(p), quotapool.DetailCardOptions{MaxHeight: 300})
		}, testkit.WithReduceMotion(true), testkit.WithNow(start))
		tt.SetLocale("en")
		tt.SettleFrames(3)
		b := tt.MustAccessByRole(ui.RoleButton, "— · Reset time not provided")
		before = tt.Stats().Bindings
		tt.MoveTo(b.Bounds.Center())
		tt.SettleFrames(3)
		tt.MustAccessByRole(ui.RoleTooltip, "Reset time not provided")
		tt.AssertZeroIdleRepaints(10)
		return rail, tt.Stats().Bindings - before
	}
	a, b := measure(6)
	c, d := measure(100)
	t.Logf("bindings: rail %d/%d, reset %d/%d", a, c, b, d)
	if c > a+24 || d > b+24 {
		t.Error("unrelated rows woke up")
	}
}

func TestReadingHintUnderStationaryPointer(t *testing.T) {
	var state quotapool.RailState
	defer state.Reset()
	p := quotapool.Pool{ID: "a", Label: "Plan", Groups: []quotapool.Group{{Windows: []quotapool.Window{{Label: "Fast"}, {Label: "Slow"}}}}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(250, 0, 0, 0)).Children(func() {
			quotapool.Rail(&state, []quotapool.Pool{p}, quotapool.RailOptions{})
		})
	}, testkit.WithSize(400, 600))
	h.SettleFrames(3)
	state.Open("a")
	h.Settle(time.Second)
	at := h.MustAccessByRole(ui.RoleMeter, "").Bounds.Center()
	state.Dismiss()
	h.SettleFrames(3)
	h.MoveTo(at)
	state.Open("a")
	h.Settle(time.Second)
	tip := awaitQuotaHint(t, h)
	panel := h.MustAccessByRole(ui.RoleDialog, "Plan")
	if !tip.Bounds.Intersect(panel.Bounds).Empty() {
		t.Errorf("hint %v overlaps the settled card %v", tip.Bounds, panel.Bounds)
	}
	h.Key(0, ui.KeyEscape)
	h.Settle(time.Second)
	if state.OpenID() != "" || !h.Focused("Plan") {
		t.Error("Escape failed to return focus to the trigger")
	}
}

func TestReadingHintOffscreenEscape(t *testing.T) {
	var state quotapool.RailState
	defer state.Reset()
	escaped := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escaped++ })
		ui.Box().Style(s.Height(56)).Children(func() {
			quotapool.Rail(&state, []quotapool.Pool{{ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}, {ID: "a", Label: "Alpha"}}, quotapool.RailOptions{})
		})
	})
	h.SettleFrames(3)
	if !h.MustAccessByRole(ui.RoleButton, "Alpha").Offscreen {
		t.Fatal("expected Alpha to be offscreen")
	}
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Beta").Bounds.Center())
	awaitQuotaHint(t, h)
	state.Open("a")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok || state.OpenID() != "a" {
		t.Fatal("offscreen selection should suppress the visible name")
	}
	h.Key(0, ui.KeyEscape)
	if escaped != 1 {
		t.Fatalf("outer Escape fired %d times", escaped)
	}
}

func TestReadingHintUnmount(t *testing.T) {
	var state quotapool.RailState
	defer state.Reset()
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible.Get, func() {
			quotapool.Rail(&state, []quotapool.Pool{{ID: "b", Label: "Beta"}}, quotapool.RailOptions{})
		})
	})
	h.SettleFrames(3)
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Beta").Bounds.Center())
	awaitQuotaHint(t, h)
	visible.Set(false)
	h.SettleFrames(3)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("name hint survived rail removal")
	}
}
