package mila

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

var testDateLabels = DateFilterLabels{
	Unknown: "日期未知", Unfiltered: "不限日期", Open: "选择筛选日期",
	Browsing: "浏览日期 · 尚未采用", BrowseHelp: "候选不是已采用日期",
	Adopt: "采用此日期", Cancel: "取消浏览", Clear: "清除日期筛选", NoSeed: "缺少可用浏览日期",
}

func TestDateFilterExplicitIntent(t *testing.T) {
	zone := time.FixedZone("UTC+08", 8*3600)
	seed := time.Date(2024, 1, 31, 9, 15, 37, 123, zone)
	value := DateFilterValue{Mode: DateUnknown}
	state := DatePickerState{}
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Padding(12).Children(func() {
			c.Key("filter")
			if v, ok := DateFilter(c, &state, value, seed, testDateLabels); ok {
				value = v
				events++
			}
		})
	}, 390, 844)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("选择筛选日期")
	tt.Key(0, ui.KeyPageDown)
	if !tt.HasText("February 2024") || events != 0 || value.Mode != DateUnknown {
		t.Fatal("browsing adopted", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if state.Open || !tt.Focused("选择筛选日期") {
		t.Fatalf("escape/focus open=%v focused=%v texts=%v", state.Open, tt.Focused("选择筛选日期"), tt.Texts())
	}
	click("选择筛选日期")
	tt.Key(0, ui.KeyPageDown)
	tt.Key(0, ui.KeyEnter)
	if state.Draft.Day() != 29 || value.Mode != DateUnknown {
		t.Fatal("leap browsing candidate", state.Draft)
	}
	click("采用此日期")
	if value.Mode != DateSelected || value.Day.Day() != 29 || value.Day.Location() != zone || value.Day.Hour() != 9 || value.Day.Second() != 37 || value.Day.Nanosecond() != 123 || events != 1 {
		t.Fatal("adopt lost date or precision", value, events)
	}
	click("选择筛选日期")
	tt.Key(0, ui.KeyPageDown)
	tt.ClickAt(385, 5)
	if state.Open || events != 1 || value.Day.Day() != 29 {
		t.Fatal("outside adopted")
	}
	click("选择筛选日期")
	click("取消浏览")
	if events != 1 {
		t.Fatal("cancel adopted")
	}
	click("清除日期筛选")
	if value.Mode != DateUnfiltered || events != 2 || !tt.HasText("不限日期") {
		t.Fatal("clear intent", value, tt.Texts())
	}
	click("选择筛选日期")
	click("采用此日期") // same browsing seed needs no Changed event.
	if events != 3 || value.Day != seed {
		t.Fatal("same-day adoption unavailable")
	}
}

func TestNativeDateBoundariesAndTime(t *testing.T) {
	zone := time.FixedZone("UTC+08", 8*3600)
	for _, tc := range []struct {
		from time.Time
		want string
		key  ui.Key
	}{
		{time.Date(2024, 1, 31, 9, 15, 37, 123, zone), "2024-02-29", ui.KeyPageDown},
		{time.Date(2024, 12, 31, 9, 15, 37, 123, zone), "2025-01-31", ui.KeyPageDown},
		{time.Date(2024, 1, 31, 9, 15, 37, 123, zone), "2023-12-31", ui.KeyPageUp},
	} {
		t.Run(tc.want, func(t *testing.T) {
			value := tc.from
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(Theme(true))
				if ui.DateInput(c, &value).Label("日期").Changed() {
					changes++
				}
			}, 390, 844)
			if err := tt.Click("日期"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, tc.key)
			if value != tc.from || changes != 0 {
				t.Fatal("browsing committed")
			}
			tt.Key(0, ui.KeyEnter)
			if value.Format("2006-01-02") != tc.want || value.Location() != zone || value.Hour() != 9 || value.Minute() != 15 || value.Second() != 37 || value.Nanosecond() != 123 || changes != 1 {
				t.Fatal("native precision", value, changes)
			}
		})
	}
}

func TestDateFilterShortPopover(t *testing.T) {
	seed := time.Date(2024, 2, 28, 9, 15, 37, 123, time.FixedZone("UTC+08", 8*3600))
	state := DatePickerState{}
	value := DateFilterValue{Mode: DateUnknown}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(12).Justify(ui.End).Children(func() {
			c.Key("filter")
			if v, ok := DateFilter(c, &state, value, seed, testDateLabels); ok {
				value = v
			}
		})
	}, 390, 260)
	if err := tt.Click("选择筛选日期"); err != nil {
		t.Fatal(err)
	}
	// The native calendar is focused. Tab traverses its month controls then footer.
	for range 3 {
		tt.Key(0, ui.KeyTab)
	}
	r, ok := tt.Find("采用此日期")
	if !ok || r.Y < 0 || r.Y+r.H > 260 || r.X < 0 || r.X+r.W > 390 {
		t.Fatalf("adoption not reachable %+v; %v", r, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if state.Open || !tt.Focused("选择筛选日期") {
		t.Fatal("short popup escape/focus")
	}
}

func TestDateFilterMissingSeed(t *testing.T) {
	state := DatePickerState{}
	events := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if _, ok := DateFilter(c, &state, DateFilterValue{Mode: DateUnknown}, time.Time{}, testDateLabels); ok {
			events++
		}
	}, 390, 844)
	_ = tt.Click("选择筛选日期")
	if state.Open || events != 0 || !tt.HasText("缺少可用浏览日期") {
		t.Fatal("missing seed became date")
	}
}

func TestNativeTimeEditingAndDST(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	value := time.Date(2024, 3, 9, 9, 15, 37, 123, zone)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() { ui.DateInput(c, &value).Label("日期"); ui.TimeInput(c, &value).Label("时间") })
	}, 390, 844)
	if err := tt.Click("日期"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	_, offset := value.Zone()
	if value.Day() != 10 || value.Hour() != 9 || offset != -4*3600 || value.Location() != zone {
		t.Fatal("calendar treated as fixed 24h", value)
	}
	if err := tt.Click("9"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	if value.Hour() != 10 || value.Second() != 37 || value.Nanosecond() != 123 || value.Location() != zone || value.Day() != 10 {
		t.Fatal("time segment lost precision", value)
	}
}
