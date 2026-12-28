package quotapool_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/quotapool"
)

func TestResetClockBoundariesAndLifetime(t *testing.T) {
	start := time.Date(2026, 12, 22, 14, 18, 0, 0, time.Local)
	at := ui.NewSignal(start.Add(24*time.Hour + 30*time.Minute))
	mounted := ui.NewSignal(true)
	refresh := 0
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			quotapool.DetailCard(func() quotapool.Pool {
				return quotapool.Pool{ID: "p", Groups: []quotapool.Group{{Windows: []quotapool.Window{{ID: "a", Label: "Day", Remaining: 24, ResetsAt: at.Get()}}}}}
			}, quotapool.DetailCardOptions{OnRefresh: func() { refresh++ }})
		})
	}, testkit.WithNow(start), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	check := func(value string, timers int) {
		t.Helper()
		if !tt.HasText(value) || !tt.HasText("76%") || tt.Timers() != timers || refresh != 0 {
			t.Fatalf("want %q with %d timers and unchanged quota, got %v, timers=%d refresh=%d", value, timers, tt.Texts(), tt.Timers(), refresh)
		}
	}
	check("1d", 1)
	wait, ok := tt.NextTimer()
	if !ok || !tt.Now().Add(wait).Equal(start.Add(31*time.Minute)) {
		t.Fatalf("first boundary in %v at %v", wait, tt.Now())
	}
	tt.Advance(wait)
	check("23h 59m", 1)
	at.Set(tt.Now().Add(61 * time.Second))
	tt.Frame()
	check("2m", 1)
	tt.Advance(time.Second)
	check("1m", 1)
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("hidden card retained timer")
	}
	tt.Advance(time.Minute)
	tt.SetWindowHidden(false)
	tt.Frame()
	check("—", 0)
	if _, ok := tt.AccessByRole(ui.RoleButton, "— · Resets 12/22 at 14:50"); !ok {
		t.Fatal("expired reset lost exact time")
	}
	at.Set(time.Time{})
	tt.Frame()
	if tt.HasText("—") || tt.Timers() != 0 {
		t.Fatal("empty column remained")
	}
	at.Set(tt.Now().Add(time.Hour))
	tt.Frame()
	check("1h", 1)
	mounted.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatal("unmounted card retained timer")
	}
}

func TestRailResetHintsAndScale(t *testing.T) {
	start := time.Date(2026, 12, 22, 14, 18, 0, 0, time.Local)
	deadline := ui.NewSignal(start.Add(102 * time.Minute))
	elapsed := 42.0
	mode := ui.NewSignal(quotapool.DisplayUsed)
	var state quotapool.RailState
	defer state.Reset()
	refresh := 0
	tt := testkit.New(t, func() {
		quotapool.Rail(&state, func() []quotapool.Pool {
			return []quotapool.Pool{{ID: "p", Label: "Plan", Account: strings.Repeat("account", 10), Updated: "Updated 1m ago", Groups: []quotapool.Group{
				{ID: "g1", Windows: []quotapool.Window{{ID: "a", Label: "Model A", Detail: "5h", Remaining: 20.1, Elapsed: &elapsed, ResetsAt: deadline.Get().UTC()}}},
				{ID: "g2", Windows: []quotapool.Window{{ID: "b", Label: "Model B", Remaining: 50.2, ResetsAt: start.Add(110 * time.Hour)}, {ID: "c", Label: "Other", Unknown: true, ValueText: "N/A"}}},
			}}}
		}, quotapool.RailOptions{DisplayMode: mode.Get, OnDisplayModeChange: mode.Set, OnRefresh: func(quotapool.Pool) { refresh++ }})
	}, testkit.WithNow(start), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Plan"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	opened := refresh
	const first = "Resets 12/22 at 16:00"
	const second = "Resets 12/27 at 04:18"
	a := tt.MustAccessByRole(ui.RoleButton, "1h 42m · "+first).Bounds
	b := tt.MustAccessByRole(ui.RoleButton, "4d 14h · "+second).Bounds
	if a.X != b.X || a.W != b.W || !tt.HasText("—") || !tt.HasText("Updated 1m ago") {
		t.Fatalf("mixed reset layout %v %v %v", a, b, tt.Texts())
	}
	checkColumns := func(first, second string) {
		t.Helper()
		x, ok := tt.Find(first)
		y, found := tt.Find(second)
		if !ok || !found || x.X+x.W != y.X+y.W || x.X+x.W > a.X {
			t.Fatalf("percent columns %v %v before %v", x, y, a)
		}
	}
	checkColumns("79.9%", "49.8%")
	check := func(want string) {
		t.Helper()
		tt.Frame()
		var tips []string
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleTooltip {
				tips = append(tips, n.Name)
			}
		}
		if strings.Join(tips, "|") != want || state.OpenID() != "p" || refresh != opened {
			t.Fatalf("tips=%v want %q open=%q refresh=%d/%d", tips, want, state.OpenID(), refresh, opened)
		}
	}
	p := ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}
	tt.MoveTo(p)
	check(first)
	tt.Key(0, ui.KeyEscape)
	check("")
	tt.ClickAt(p)
	check(first)
	meter := tt.MustAccessByRole(ui.RoleMeter, "").Bounds
	tt.MoveTo(ui.Point{X: meter.X + meter.W*0.42, Y: meter.Y + meter.H/2})
	tt.Advance(time.Second)
	check("42% elapsed")
	tt.ClickAt(b.Center())
	check(second)
	mode.Set(quotapool.DisplayRemaining)
	check("")
	checkColumns("20.1%", "50.2%")
	deadline.Set(start.Add(42 * time.Minute))
	tt.Frame()
	if !tt.HasText("42m") {
		t.Fatalf("deadline only change ignored %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if state.OpenID() != "" {
		t.Fatal("Escape did not close card")
	}
}

func TestResetKeyboardAndTouch(t *testing.T) {
	start := time.Date(2026, 12, 22, 15, 50, 0, 0, time.Local)
	pool := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: []quotapool.Window{
		{Label: "Limit", ValueText: "8 credits", ValueLabel: "Left", Meta: "5h", ResetsAt: start.Add(10 * time.Minute)},
	}}}}
	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{Width: 228})
	}, testkit.WithNow(start), testkit.WithReduceMotion(true))
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	const label = "12 月 22 日 16:00 重置"
	const name = "10m · " + label
	btn := tt.MustAccessByRole(ui.RoleButton, name)
	hasTip := func() bool { _, ok := tt.AccessByRole(ui.RoleTooltip, label); return ok }
	tt.Key(0, ui.KeyTab)
	if !tt.Focused(name) || !hasTip() {
		t.Fatalf("missing focus tip %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused(name) || hasTip() {
		t.Fatalf("Escape moved focus or left tip open focused=%t texts=%v", tt.Focused(name), tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if !hasTip() {
		t.Fatal("Enter did not reopen tip")
	}
	outside, ok := tt.Find("Plan")
	if !ok {
		t.Fatal("missing plan heading")
	}
	tt.ClickAt(outside.Center())
	if hasTip() {
		t.Fatal("outside press retained tip")
	}
	tt.FingerDown(btn.Bounds.Center())
	tt.FingerUp(btn.Bounds.Center())
	tt.Frame()
	if !hasTip() {
		t.Fatalf("missing touch tip %v", tt.Texts())
	}
}

func TestNarrowResetWithHostReading(t *testing.T) {
	start := time.Date(2026, 12, 22, 12, 0, 0, 0, time.Local)
	pool := quotapool.Pool{Label: "Credits", Groups: []quotapool.Group{{Windows: []quotapool.Window{
		{Label: "Model A", Detail: "5h", Meta: "Burst", ValueLabel: "Available", ValueText: "123456789 credits", ResetsAt: start.Add(23*time.Hour + 59*time.Minute)},
	}}}}
	tt := testkit.New(t, func() { quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{Width: 200}) }, testkit.WithNow(start))
	tt.SetLocale("en")
	tt.Frame()
	tag := tt.MustAccessByRole(ui.RoleButton, "23h 59m · Resets 12/23 at 11:59")
	value := tt.MustAccessByRole(ui.RoleText, "123456789 credits")
	if tag.Bounds.X+tag.Bounds.W > 200 || value.Bounds.X+value.Bounds.W > tag.Bounds.X || value.Bounds.W <= 0 {
		t.Fatalf("host reading %v conflicts with reset %v", value.Bounds, tag.Bounds)
	}
}

func TestResetKeyboardRevealsOffscreenHint(t *testing.T) {
	start := time.Date(2026, 12, 22, 15, 50, 0, 0, time.Local)
	pool := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: []quotapool.Window{
		{ID: "a", Label: "Daily"},
		{ID: "b", Label: "Weekly"},
		{ID: "c", Label: "Monthly"},
		{ID: "d", Label: "Annual", ResetsAt: start.Add(10 * time.Minute)},
	}}}}
	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{MaxHeight: 140})
	}, testkit.WithNow(start), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	const label = "Resets 12/22 at 16:00"
	const name = "10m · " + label
	if !tt.MustAccessByRole(ui.RoleButton, name).Offscreen {
		t.Fatal("reset button should start outside the scroll viewport")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	if !tt.Focused(name) || tt.MustAccessByRole(ui.RoleButton, name).Offscreen {
		t.Fatal("Tab failed to reveal and focus the reset button")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, label); !ok {
		t.Fatal("revealed reset button has focus but no hint")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, label); ok || !tt.Focused(name) {
		t.Fatal("Escape should keep focus without reopening the hint")
	}
}

func TestDetailCardAccountAndUpdateSemantics(t *testing.T) {
	refreshing := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		quotapool.DetailCard(func() quotapool.Pool {
			return quotapool.Pool{Label: "Plan", Account: "Work", Updated: "Updated just now", Refreshing: refreshing.Get()}
		}, quotapool.DetailCardOptions{OnRefresh: func() {}})
	}, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, on := range []bool{false, true, false} {
		refreshing.Set(on)
		tt.Frame()
		role, name := ui.RoleText, "Updated just now"
		if on {
			role, name = ui.RoleStatus, "Refreshing…"
		}
		if _, ok := tt.AccessByRole(ui.RoleText, "Work"); !ok {
			t.Errorf("missing independent account text while refreshing=%t", on)
		}
		if _, ok := tt.AccessByRole(role, name); !ok {
			t.Errorf("missing update leaf %q while refreshing=%t", name, on)
		}
		if status, ok := tt.AccessByRole(ui.RoleStatus, ""); ok != on || ok && status.Name != name {
			t.Errorf("unexpected live status %q while refreshing=%t", status.Name, on)
		}
	}
}

func TestNarrowUpdateStaysClearOfRefresh(t *testing.T) {
	pool := quotapool.Pool{Label: "Plan", Account: "Work", Updated: "Updated on December 22 at 16:00"}
	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{Width: 200, OnRefresh: func() {}})
	})
	tt.SetLocale("en")
	tt.Frame()
	update := tt.MustAccessByRole(ui.RoleText, pool.Updated).Bounds
	title := tt.MustAccessByRole(ui.RoleText, pool.Label).Bounds
	refresh := tt.MustAccessByRole(ui.RoleButton, "Refresh quota").Bounds
	if update.X != title.X {
		t.Errorf("a collapsed account still offsets the update: title %v, update %v", title, update)
	}
	if update.W <= 0 || update.X+update.W > refresh.X {
		t.Fatalf("update text %v overlaps refresh button %v", update, refresh)
	}
}

func TestQuotaReadingHintsClearValues(t *testing.T) {
	start := time.Date(2026, 12, 22, 14, 18, 0, 0, time.Local)
	elapsed := 84.0
	pool := quotapool.Pool{Label: "Plan", Groups: []quotapool.Group{{Windows: []quotapool.Window{
		{Label: "Fast", Remaining: 8, Elapsed: &elapsed, ResetsAt: start.Add(48 * time.Minute)},
		{Label: "Slow", Remaining: 41},
	}}}}
	tt := testkit.New(t, func() {
		quotapool.DetailCard(staticPool(pool), quotapool.DetailCardOptions{})
	}, testkit.WithSize(1440, 500), testkit.WithNow(start), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	for _, width := range []float32{1440, 520} {
		tt.Resize(width, 650)
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			tt.SetDirection(dir)
			tt.SetZoom(1)
			if dir == ui.RightToLeft {
				tt.SetZoom(1.25)
			}
			tt.SettleFrames(3)
			meter := tt.MustAccessByRole(ui.RoleMeter, "").Bounds
			check := func(point ui.Point, want string) {
				t.Helper()
				tt.MoveTo(point)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleTooltip, want); !ok {
					if delay, scheduled := tt.NextTimer(); scheduled && delay < time.Second {
						tt.Advance(delay)
					}
				}
				tip := tt.MustAccessByRole(ui.RoleTooltip, "")
				if tip.Name != want {
					t.Errorf("got hint %q want %q (%v)", tip.Name, want, tt.Texts())
				}
				for _, label := range []string{"92%", "48m", "59%", "—"} {
					r, ok := tt.Find(label)
					if !ok || !r.Intersect(tip.Bounds).Empty() {
						t.Errorf("direction %v: %q at %v obscures %s at %v", dir, tip.Name, tip.Bounds, label, r)
					}
				}
			}
			share := float32(.84)
			if dir == ui.RightToLeft {
				share = 1 - share
			}
			check(ui.Point{X: meter.X + share*meter.W, Y: meter.Center().Y}, "84% elapsed")
			check(meter.Center(), "Fast · 92% used · 8% left · 84% elapsed")
			check(tt.MustAccessByRole(ui.RoleButton, "48m · Resets 12/22 at 15:06").Bounds.Center(), "Resets 12/22 at 15:06")
			dash, ok := tt.Find("—")
			if !ok {
				t.Fatal("missing reset placeholder")
			}
			check(dash.Center(), "Reset time not provided")
			tt.MoveTo(ui.Point{X: 400, Y: 360})
		}
	}
}

func TestQuotaRailNameOnlyWhileClosed(t *testing.T) {
	var state quotapool.RailState
	defer state.Reset()
	tt := testkit.New(t, func() {
		quotapool.Rail(&state, []quotapool.Pool{
			{ID: "a", Label: "Studio", Badge: "A", Primary: 85},
			{ID: "b", Label: "Studio", Badge: "B", Primary: 18},
		}, quotapool.RailOptions{})
	}, testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(3)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Studio · A"); !ok {
		t.Error("missing focused name")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok || state.OpenID() != "a" {
		t.Fatal("name tip overlaps keyboard-opened card")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Studio · A") {
		t.Fatal("lost trigger focus")
	}
	tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Studio · B").Bounds.Center())
	tt.Frame()
	if delay, scheduled := tt.NextTimer(); scheduled && delay < time.Second {
		tt.Advance(delay)
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "Studio · B"); !ok {
		t.Error("missing hovered name")
	}
	state.Open("a")
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("name tip overlaps externally opened card %q %v", tip.Name, tt.Texts())
	}
}
