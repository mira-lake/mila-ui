package timer_test

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	_ "time/tzdata"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func TestRelativeTimeCopyReceiptFollowsDateSnapshot(t *testing.T) {
	event := ui.NewSignalFunc(time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC), nil)
	tt := testkit.New(t, func() {
		timer.RelativeTime(event.Get, event.Get, timer.RelativeTimeOptions{
			Label: prop.Str("Updated"),
		})
	}, testkit.WithSize(360, 200))
	tt.SetLocale("en")
	tt.SetClipboard("previous")
	tt.FailClipboard(errors.New("write refused"))
	for _, label := range []string{"Updated", "Copy full date"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	if copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date"); !ok || copyBtn.Description != "Copy failed" || tt.Clipboard() != "previous" {
		t.Fatalf("refused copy: button %+v, clipboard %q", copyBtn, tt.Clipboard())
	}
	tt.FailClipboard(nil)
	if err := tt.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date"); !ok || copyBtn.Description != "Copied" || tt.Clipboard() != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("retried copy: button %+v, clipboard %q", copyBtn, tt.Clipboard())
	}
	event.Set(event.Peek().Add(time.Second))
	tt.Frame()
	if copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date"); !ok || copyBtn.Description != "" {
		t.Fatalf("changed date inherited the previous receipt: %+v", copyBtn)
	}
}

func TestRelativeTimeBoundaries(t *testing.T) {
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		age    time.Duration
		en, zh string
	}{
		{0, "now", "刚刚"}, {time.Minute - time.Nanosecond, "now", "刚刚"},
		{time.Minute, "1m", "1m"}, {time.Hour - time.Nanosecond, "59m", "59m"},
		{time.Minute + time.Nanosecond, "1m", "1m"},
		{time.Hour, "1h", "1h"}, {24*time.Hour - time.Nanosecond, "23h", "23h"},
		{time.Hour + time.Nanosecond, "1h", "1h"},
		{24 * time.Hour, "1d", "1d"}, {7*24*time.Hour - time.Nanosecond, "6d", "6d"},
		{24*time.Hour + time.Nanosecond, "1d", "1d"},
		{7 * time.Hour * 24, "1w", "1w"}, {35*24*time.Hour - time.Nanosecond, "4w", "4w"},
		{7*24*time.Hour + time.Nanosecond, "1w", "1w"},
		{35 * 24 * time.Hour, "5/14", "5月14日"},
		{35*24*time.Hour + time.Nanosecond, "5/14", "5月14日"},
		{-time.Nanosecond, "in <1m", "<1m 后"}, {-time.Minute, "in 1m", "1m 后"},
		{-time.Minute + time.Nanosecond, "in <1m", "<1m 后"},
		{-time.Minute - time.Nanosecond, "in 1m", "1m 后"},
		{-time.Hour + time.Nanosecond, "in 59m", "59m 后"},
		{-time.Hour, "in 1h", "1h 后"}, {-35 * 24 * time.Hour, "7/23 (future)", "7月23日（未来）"},
		{-time.Hour - time.Nanosecond, "in 1h", "1h 后"},
		{-24*time.Hour + time.Nanosecond, "in 23h", "23h 后"},
		{-24 * time.Hour, "in 1d", "1d 后"},
		{-24*time.Hour - time.Nanosecond, "in 1d", "1d 后"},
		{-7*24*time.Hour + time.Nanosecond, "in 6d", "6d 后"},
		{-7 * 24 * time.Hour, "in 1w", "1w 后"},
		{-7*24*time.Hour - time.Nanosecond, "in 1w", "1w 后"},
		{-35*24*time.Hour + time.Nanosecond, "in 4w", "4w 后"},
		{-35*24*time.Hour - time.Nanosecond, "7/23 (future)", "7月23日（未来）"},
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
	for _, language := range []string{"", "fr"} {
		if got := timer.FormatRelativeTime(now.Add(-time.Minute), now, language); got != "1m" {
			t.Errorf("Chinese fallback for %q = %q, want 1m", language, got)
		}
	}
}

func TestRelativeTimeExtremeDatesAndElapsedZones(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	early := time.Date(-10000, 1, 2, 0, 0, 0, 0, time.UTC)
	late := time.Date(10000, 12, 31, 0, 0, 0, 0, time.UTC)
	spring := time.Date(2032, 3, 13, 12, 0, 0, 0, ny)
	fall := time.Date(2032, 11, 6, 12, 0, 0, 0, ny)
	for _, tc := range []struct {
		name       string
		event, now time.Time
		want       string
	}{
		{"saturated past", early, late, "-10000/1/2"},
		{"saturated future", late, early, "10000/12/31 (future)"},
		{"minimum duration", late.Add(time.Duration(-1 << 63)), late, "9708/9/21"},
		{"maximum duration future", early.Add(time.Duration(1<<63 - 1)), early, "-9708/4/11 (future)"},
		{"spring calendar day is 23 hours", spring, spring.AddDate(0, 0, 1), "23h"},
		{"fall calendar day is 25 hours", fall, fall.AddDate(0, 0, 1), "1d"},
		{"spring calendar week is short", spring, spring.AddDate(0, 0, 7), "6d"},
		{"spring calendar 35 days is short", spring, spring.AddDate(0, 0, 35), "4w"},
		{"future spring day", spring.AddDate(0, 0, 1), spring, "in 23h"},
		{"equal instant in another zone", spring.UTC(), spring, "now"},
		{"unknown in another zone", time.Time{}.In(ny), spring, "—"},
		{"unknown observation in another zone", spring, time.Time{}.In(ny), "—"},
		{"both unknown", time.Time{}, time.Time{}, "—"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := timer.FormatRelativeTime(tc.event, tc.now, "en"); got != tc.want {
				t.Errorf("FormatRelativeTime(%v, %v) = %q, want %q", tc.event, tc.now, got, tc.want)
			}
		})
	}
	event := time.Date(2032, 12, 1, 23, 0, 0, 0, time.FixedZone("VIEW", -7*3600))
	now := time.Date(2033, 1, 1, 1, 0, 0, 0, time.UTC)
	if got := timer.FormatRelativeTime(event, now.Add(7*24*time.Hour), "en"); got != "2032/12/1" {
		t.Fatalf("year must be compared in the event zone: %q", got)
	}
}

func TestRelativeTimeLiveDetailReplacement(t *testing.T) {
	event := time.Date(2032, 11, 7, 1, 30, 0, 0, time.FixedZone("EST", -5*3600))
	timeSig := ui.NewSignalFunc(event, nil)
	nowSig := ui.NewSignalFunc(event.Add(time.Hour), nil)
	labelSig := ui.NewSignal("Updated")

	tt := testkit.New(t, func() {
		timer.RelativeTime(timeSig.Get, nowSig.Get, timer.RelativeTimeOptions{
			Label: labelSig.Get,
		})
	}, testkit.WithSize(340, 240))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("open inspection scheduled a clock refresh: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	tt.Advance(time.Hour)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("open inspection scheduled a clock refresh after hour: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	for _, tc := range []struct {
		name, value, detail, copy string
		event, now                time.Time
	}{
		{"initial", "1h", "2032-11-07 01:30:00 -05:00 EST", "2032-11-07 01:30:00 -05:00 EST", event, event.Add(time.Hour)},
		{"future replacement", "in <1m", "2032-11-07 15:15:00 +05:45 NPT · Future event", "2032-11-07 15:15:00 +05:45 NPT", event.Add(3 * time.Hour).In(time.FixedZone("NPT", 5*3600+45*60)), event.Add(3*time.Hour - time.Nanosecond)},
		{"unknown observation", "—", "2032-11-07 01:30:00 -05:00 EST · Observation time unknown", "2032-11-07 01:30:00 -05:00 EST", event, time.Time{}},
		{"unknown event", "—", "Event time unknown", "", time.Time{}, event},
		{"known again", "now", "2032-11-07 06:30:00 +00:00 UTC", "2032-11-07 06:30:00 +00:00 UTC", event.UTC(), event},
	} {
		t.Run(tc.name, func(t *testing.T) {
			timeSig.Set(tc.event)
			nowSig.Set(tc.now)
			tt.Frame()
			a, ok := tt.AccessByRole(ui.RoleButton, "Updated")
			if !ok || !a.Expanded || a.Value != tc.value || a.Description != tc.detail || !tt.HasText(strings.Split(tc.detail, " · ")[0]) {
				t.Fatalf("stale live disclosure: %+v, want %q / %q", a, tc.value, tc.detail)
			}
			copyBtn, ok := tt.AccessByRole(ui.RoleButton, "Copy full date")
			if !ok || copyBtn.Disabled != tc.event.IsZero() {
				t.Fatalf("incorrect copy availability: %+v", copyBtn)
			}
			before := tt.Clipboard()
			if err := tt.Click("Copy full date"); err != nil {
				t.Fatal(err)
			}
			want := tc.copy
			if tc.event.IsZero() {
				want = before
			}
			if got := tt.Clipboard(); got != want {
				t.Fatalf("clipboard = %q, want %q", got, want)
			}
		})
	}
	tt.SetLocale("zh-Hans")
	labelSig.Set("已更新")
	nowSig.Set(time.Time{})
	tt.Frame()
	a, _ := tt.AccessByRole(ui.RoleButton, "已更新")
	if !a.Expanded || a.Description != "2032-11-07 06:30:00 +00:00 UTC · 观测时间未知" || !tt.HasText("复制完整日期") {
		t.Fatalf("open locale/label replacement stale: %+v", a)
	}
	tt.Key(0, ui.KeyEscape)
	a, _ = tt.AccessByRole(ui.RoleButton, "已更新")
	if a.Expanded || !a.Focused {
		t.Fatalf("Escape did not restore native trigger focus: %+v", a)
	}
}

func TestRelativeTimeSelectableDSTDetails(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// Both events read 01:30 locally, on opposite sides of the DST fallback.
	first := time.Date(2032, 11, 7, 5, 30, 0, 0, time.UTC).In(ny)
	timeSig := ui.NewSignalFunc(first, nil)
	nowSig := ui.NewSignalFunc(first.Add(2*time.Hour), nil)
	tt := testkit.New(t, func() {
		timer.RelativeTime(timeSig.Get, nowSig.Get, timer.RelativeTimeOptions{
			Label: prop.Str("Updated"),
		})
	}, testkit.WithSize(340, 240))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	for i, want := range []string{"2032-11-07 01:30:00 -04:00 EDT", "2032-11-07 01:30:00 -05:00 EST"} {
		curTime := first.Add(time.Duration(i) * time.Hour)
		timeSig.Set(curTime)
		tt.Frame()
		a, _ := tt.AccessByRole(ui.RoleButton, "Updated")
		if a.Description != want {
			t.Fatalf("DST detail = %q, want %q", a.Description, want)
		}
		r, ok := tt.Find(want)
		if !ok {
			t.Fatalf("detail missing: %q", want)
		}
		tt.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + r.H/2})
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Key(ui.Cmd, ui.KeyC)
		if tt.Clipboard() != want {
			t.Fatalf("selectable date copy = %q, want %q", tt.Clipboard(), want)
		}
		tt.Type("replacement")
		if !tt.HasText(want) || !timeSig.Peek().Equal(curTime) {
			t.Fatal("inspection edited the date or host inputs")
		}
	}
	popoverRect := tt.MustFind("2032-11-07 01:30:00 -05:00 EST")
	tt.ClickOutside(popoverRect)
	if a, _ := tt.AccessByRole(ui.RoleButton, "Updated"); a.Expanded {
		t.Fatal("outside press did not dismiss")
	}
}

func TestRelativeTimeKeyedOwnersAndIdle(t *testing.T) {
	event := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	order := ui.NewSignalFunc([]string{"first", "second"}, slices.Equal)
	disabled := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.For(order, func(k string) string { return k }, func(key string) {
				timer.RelativeTime(func() time.Time {
					idx := max(0, slices.Index(order.Get(), key))
					return event.Add(time.Duration(idx) * time.Hour)
				}, constTime(event), timer.RelativeTimeOptions{
					Label: prop.Str(key),
				}).Disabled(disabled)
			})
		})
	}, testkit.WithSize(340, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	if err := tt.Click("second"); err != nil {
		t.Fatal(err)
	}
	other := testkit.New(t, func() {
		timer.RelativeTime(constTime(event), constTime(event), timer.RelativeTimeOptions{Label: prop.Str("second")})
	}, testkit.WithSize(340, 240))
	if a, _ := other.AccessByRole(ui.RoleButton, "second"); a.Expanded {
		t.Fatal("open state crossed windows")
	}
	order.Set([]string{"second", "first"})
	tt.Frame()
	for _, key := range []string{"second", "first"} {
		a, ok := tt.AccessByRole(ui.RoleButton, key)
		if !ok || a.Expanded != (key == "second") {
			t.Fatalf("open state followed position instead of key: %+v", a)
		}
	}
	if err := tt.Click("Copy full date"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("reordered owner copied stale data: %q", tt.Clipboard())
	}
	tt.Key(0, ui.KeyEscape)
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("first")
	if a, _ := tt.AccessByRole(ui.RoleButton, "first"); a.Expanded {
		t.Fatal("disabled trigger opened")
	}
	for _, hidden := range []bool{false, true} {
		tt.SetWindowHidden(hidden)
		tt.Advance(3 * time.Second)
		tt.Advance(time.Hour)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("hidden=%t: idle component scheduled frame=%v timers=%d", hidden, tt.FrameRequested(), tt.Timers())
		}
	}
}

func TestRelativeTimeEscapeDismissesFocusedDetail(t *testing.T) {
	firstEvent := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Gap(100)).Children(func() {
			for i, label := range []string{"First event", "Second event"} {
				timer.RelativeTime(constTime(firstEvent.Add(time.Duration(i)*time.Hour)), constTime(firstEvent), timer.RelativeTimeOptions{
					Label: prop.Str(label),
				})
			}
			ui.Button("Destination")
		})
	}, testkit.WithSize(560, 240))
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	second, _ := tt.AccessByRole(ui.RoleButton, "Second event")
	if !second.Focused {
		t.Fatalf("Tab did not reach the second timestamp: %+v", second)
	}
	tt.Key(0, ui.KeySpace)
	first, _ := tt.AccessByRole(ui.RoleButton, "First event")
	second, _ = tt.AccessByRole(ui.RoleButton, "Second event")
	if !first.Expanded || !second.Expanded {
		t.Fatalf("Enter and Space must open independent details: first %+v, second %+v", first, second)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != "2032-06-18 12:00:00 +00:00 UTC" {
		t.Fatalf("reverse Tab did not reach the first detail's copy action: %q", got)
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	first, _ = tt.AccessByRole(ui.RoleButton, "First event")
	second, _ = tt.AccessByRole(ui.RoleButton, "Second event")
	if first.Expanded || !first.Focused || !second.Expanded {
		t.Fatalf("Escape should close only the focused detail and restore its trigger: first %+v, second %+v", first, second)
	}
	if err := tt.Click("Destination"); err != nil {
		t.Fatal(err)
	}
	destination, _ := tt.AccessByRole(ui.RoleButton, "Destination")
	second, _ = tt.AccessByRole(ui.RoleButton, "Second event")
	if !destination.Focused || second.Expanded {
		t.Fatalf("outside press should close the remaining detail and focus its destination: destination %+v, second %+v", destination, second)
	}
}

func TestRelativeTimeHostOverrides(t *testing.T) {
	// Catalog registration is process-wide with no unregister API. Keep host
	// overrides out of all other component tests, including repeated test runs.
	if os.Getenv("MILA_RELATIVE_TIME_HOST_TEST") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRelativeTimeHostOverrides$", "-test.count=1")
		cmd.Env = append(os.Environ(), "MILA_RELATIVE_TIME_HOST_TEST=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("host catalog test: %v\n%s", err, output)
		}
		return
	}
	catalog, err := i18n.NewCatalog(fstest.MapFS{
		"en.json": {Data: []byte(`{
			"mila.inlineTimeMinutes": "{n} minutes",
			"mila.inlineTimeFuture": "after {time}",
			"mila.inlineTimeDate": "{month}:{day}",
			"mila.inlineTimeYearDate": "{year}:{month}:{day}",
			"mila.inlineTimeFutureDate": "later {date}",
			"mila.inlineTimeSoon": "soon",
			"mila.inlineTimeLabel": "Timestamp",
			"mila.inlineTimeCopy": "Copy timestamp"
		}`)},
		"en-AU.json": {Data: []byte(`{
			"mila.inlineTimeDate": "{year}-{month}-{day}"
		}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(catalog)
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		language string
		age      time.Duration
		want     string
	}{
		{"en-GB", -time.Minute, "after 1 minutes"},
		{"en", -time.Nanosecond, "soon"},
		{"en", 35 * 24 * time.Hour, "5:14"},
		{"en-AU", 35 * 24 * time.Hour, "2032-5-14"},
		{"en", -35 * 24 * time.Hour, "later 7:23"},
		{"en", 366 * 24 * time.Hour, "2031:6:18"},
		{"fr", time.Minute, "1 minutes"},
		{"", 0, "刚刚"},
		{"zh-Hans", time.Minute, "1m"},
	} {
		if got := timer.FormatRelativeTime(now.Add(-tc.age), now, tc.language); got != tc.want {
			t.Errorf("locale %q / %v: got %q, want %q", tc.language, tc.age, got, tc.want)
		}
	}
	tt := testkit.New(t, func() {
		timer.RelativeTime(constTime(now.Add(-time.Minute)), constTime(now), timer.RelativeTimeOptions{})
	}, testkit.WithSize(340, 240))
	a, ok := tt.AccessByRole(ui.RoleButton, "事件时间")
	if !ok || a.Value != "1m" {
		t.Fatalf("empty native locale differs from fallback labels: %+v", a)
	}
	tt.SetLocale("en-GB")
	a, ok = tt.AccessByRole(ui.RoleButton, "Timestamp")
	if !ok || a.Value != "1 minutes" {
		t.Fatalf("host override absent from native semantics: %+v", a)
	}
	_ = tt.Click("Timestamp")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy timestamp"); !ok {
		t.Fatal("copy label ignored host override")
	}
	tt.SetLocale("zh-Hans")
	a, _ = tt.AccessByRole(ui.RoleButton, "事件时间")
	if a.Value != "1m" || !strings.Contains(a.Description, "+00:00 UTC") {
		t.Fatalf("host override leaked into explicit Chinese: %+v", a)
	}
}

func TestRelativeTimeCallerClockNativeDetailsAndLifetime(t *testing.T) {
	event := time.Date(2032, 6, 18, 9, 0, 0, 0, time.FixedZone("EAST", 8*3600))
	nowSig := ui.NewSignalFunc(event.Add(time.Minute), nil)
	shown := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(shown, func() {
			timer.RelativeTime(constTime(event), nowSig.Get, timer.RelativeTimeOptions{
				Label: prop.Str("Updated"),
			})
		})
	}, testkit.WithSize(280, 180))
	tt.SetLocale("en")
	a, ok := tt.AccessByRole(ui.RoleButton, "Updated")
	if !ok || a.Value != "1m" || a.Description != "2032-06-18 09:00:00 +08:00 EAST" {
		t.Fatalf("incorrect semantics: %+v", a)
	}
	tt.Advance(3 * time.Minute)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("RelativeTime owns a clock: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !tt.HasText(a.Description) {
		t.Fatal("keyboard full date absent")
	}
	tt.Key(0, ui.KeyTab)
	copyBtn, _ := tt.AccessByRole(ui.RoleButton, "Copy full date")
	if !copyBtn.Focused {
		t.Fatalf("date copy is not keyboard reachable: %+v", copyBtn)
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
	nowSig.Set(event.Add(time.Hour))
	tt.Frame()
	a, _ = tt.AccessByRole(ui.RoleButton, "Updated")
	if a.Value != "1h" || !a.Focused {
		t.Fatalf("caller update lost identity: %+v", a)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText(a.Description) {
		t.Fatal("Enter did not reopen the detail before unmounting")
	}
	shown.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy full date"); ok {
		t.Fatal("unmounted timestamp left a copy action")
	}
	tt.Advance(3 * time.Second)
	tt.Advance(time.Hour)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("unmounted timestamp scheduled another frame: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	shown.Set(true)
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Updated"); !ok || a.Expanded {
		t.Fatalf("remount did not start with a closed detail: %+v", a)
	}
	if err := tt.Click("Updated"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText(a.Description) {
		t.Fatal("remounted timestamp cannot open details")
	}
}

func TestRelativeTimeDetailSeparatesAnnotationAndCopiesDate(t *testing.T) {
	event := time.Date(2032, 6, 18, 14, 0, 0, 0, time.UTC)
	observed := ui.NewSignalFunc(event.Add(-2*time.Hour), nil)
	tt := testkit.New(t, func() {
		timer.RelativeTime(constTime(event), observed.Get, timer.RelativeTimeOptions{
			Label: prop.Str("Updated"),
		})
	}, testkit.WithSize(360, 260))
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
	observed.Set(time.Time{})
	tt.Frame()
	if !tt.HasText(date) || !tt.HasText("Observation time unknown") {
		t.Fatal("unknown observation must preserve date and its own annotation")
	}
}

func TestRelativeTimeLocaleNormalization(t *testing.T) {
	now := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)
	if got := timer.FormatRelativeTime(now, now, "   "); got != "刚刚" {
		t.Fatalf("whitespace locale = %q, want 刚刚", got)
	}
	if got := timer.FormatRelativeTime(now, now, " en "); got != "now" {
		t.Fatalf("trimmed English locale = %q, want now", got)
	}
}

func TestRelativeTimeEscapeFromTrigger(t *testing.T) {
	event := constTime(time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC))
	escapes := 0
	h := testkit.New(t, func() {
		ui.Row().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			timer.RelativeTime(event, event, timer.RelativeTimeOptions{Label: prop.Str("Event")})
		})
	}, testkit.WithSize(560, 240))
	h.Key(0, ui.KeyTab)
	for range 2 {
		h.Key(0, ui.KeyEnter)
		if b := h.MustAccessByRole(ui.RoleButton, "Event"); !b.Focused || !b.Expanded {
			t.Fatal("expected an open detail with focus on its trigger")
		}
		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if b := h.MustAccessByRole(ui.RoleButton, "Event"); b.Expanded || !b.Focused || escapes != 0 {
			t.Fatal("held Escape should close only the detail")
		}
	}
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Fatal("fresh Escape did not reach the host")
	}
}
