package timer_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimeBoundaries(t *testing.T) {
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		age    time.Duration
		en, zh string
	}{
		{0, "now", "刚刚"}, {time.Minute - time.Nanosecond, "now", "刚刚"},
		{time.Minute, "1m", "1分钟前"}, {time.Hour - time.Nanosecond, "59m", "59分钟前"},
		{time.Hour, "1h", "1小时前"}, {24*time.Hour - time.Nanosecond, "23h", "23小时前"},
		{24 * time.Hour, "1d", "1天前"}, {7*24*time.Hour - time.Nanosecond, "6d", "6天前"},
		{7 * 24 * time.Hour, "1w", "1周前"}, {35*24*time.Hour - time.Nanosecond, "4w", "4周前"},
		{35 * 24 * time.Hour, "5/14", "5月14日"},
		{-time.Nanosecond, "in <1m", "不到1分钟后"}, {-time.Minute, "in 1m", "1分钟后"},
		{-time.Hour, "in 1h", "1小时后"}, {-35 * 24 * time.Hour, "7/23 (future)", "7月23日（未来）"},
	} {
		for _, lang := range []string{"en", "zh-Hans"} {
			want := tc.en
			if lang == "zh-Hans" {
				want = tc.zh
			}
			if got := timer.FormatRelativeTime(now.Add(-tc.age), now, lang); got != want {
				t.Errorf("%s/%v: got %q want %q", lang, tc.age, got, want)
			}
		}
	}
	if got := timer.FormatRelativeTime(time.Time{}, now, "en"); got != "—" {
		t.Fatal(got)
	}
	if got := timer.FormatRelativeTime(now, time.Time{}, "en"); got != "—" {
		t.Fatal(got)
	}
	if got := timer.FormatRelativeTime(now.AddDate(-1, 0, 0), now, "en"); got != "2031/6/18" {
		t.Fatal(got)
	}
	zone := time.FixedZone("WEST", -8*3600)
	event := time.Date(2031, 11, 1, 0, 0, 0, 0, zone)
	if got := timer.FormatRelativeTime(event, time.Date(2032, 1, 1, 1, 0, 0, 0, time.UTC), "en"); got != "11/1" {
		t.Fatal(got)
	}
}

func TestRelativeTimeCallerClockNativeDetailsAndLifetime(t *testing.T) {
	event := time.Date(2032, 6, 18, 9, 0, 0, 0, time.FixedZone("EAST", 8*3600))
	now, shown, builds := event.Add(time.Minute), true, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if shown {
			timer.RelativeTime(c.Key("original-event"), timer.RelativeTimeOptions{Label: "Updated", Time: event, Now: now})
		}
	}, 280, 180)
	tt.SetLocale("en")
	a, ok := tt.AccessByRole(ui.RoleButton, "Updated")
	if !ok || a.Value != "1m" || a.Description != "2032-06-18 09:00:00 +08:00 EAST" {
		t.Fatalf("incorrect semantics: %+v", a)
	}
	before := builds
	tt.Advance(3 * time.Minute)
	if builds != before || tt.FramePending() {
		t.Fatal("RelativeTime owns a clock")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !tt.HasText(a.Description) {
		t.Fatal("keyboard full date absent")
	}
	tt.Key(0, ui.KeyTab)
	copy, _ := tt.AccessByRole(ui.RoleButton, "Copy full date")
	if !copy.Focused {
		t.Fatalf("date copy is not keyboard reachable: %+v", copy)
	}
	tt.Key(0, ui.KeyEnter)
	if tt.Clipboard() != a.Description {
		t.Fatal("full date copy changed the supplied zone")
	}
	tt.Key(0, ui.KeyEscape)
	closed, _ := tt.AccessByRole(ui.RoleButton, "Updated")
	_, copyStillVisible := tt.AccessByRole(ui.RoleButton, "Copy full date")
	if closed.Expanded || copyStillVisible {
		t.Fatal("Escape failed")
	}
	now = event.Add(time.Hour)
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Updated")
	if a.Value != "1h" || !a.Focused {
		t.Fatalf("caller update lost identity: %+v", a)
	}
	shown = false
	tt.Frame()
	tt.Advance(time.Hour)
	shown = true
	tt.Frame()
	tt.Frame()
	tt.Click("Updated")
	if !tt.HasText(a.Description) {
		t.Fatal("remounted timestamp cannot open details")
	}
}

func TestRelativeTimeDetailSeparatesAnnotationAndCopiesDate(t *testing.T) {
	event := time.Date(2032, 6, 18, 14, 0, 0, 0, time.UTC)
	observed := event.Add(-2 * time.Hour)
	tt := ui.NewTester(func(c *ui.Context) {
		timer.RelativeTime(c.Key("event"), timer.RelativeTimeOptions{Label: "Updated", Time: event, Now: observed})
	}, 360, 260)
	tt.SetLocale("en")
	if err := tt.Click("Updated"); err != nil {
		t.Fatal(err)
	}
	date := event.Format("2006-01-02 15:04:05 -07:00 MST")
	if !tt.HasText(date) || !tt.HasText("Future event") {
		t.Fatal("date and future annotation must remain separately inspectable")
	}
	if err := tt.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != date {
		t.Fatalf("annotation leaked into copied date: %q", tt.Clipboard())
	}
	observed = time.Time{}
	tt.Frame()
	if !tt.HasText(date) || !tt.HasText("Observation time unknown") {
		t.Fatal("unknown observation must preserve date and its own annotation")
	}
}
