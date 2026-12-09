package status_test

import (
	"github.com/egoist/mygo/ui"
	statusui "github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/table"
	"math"
	"testing"
)

func TestCompositionInvalidInputsAndKnownZero(t *testing.T) {
	for _, total := range []float64{-1, 0, math.NaN(), math.Inf(1), 10} {
		tt := ui.NewTester(func(c *ui.Context) {
			statusui.CompositionBar(c, total, []statusui.CompositionPart{{Text: "資料 20 MiB", Amount: 20, Color: c.Theme().Accent}}, "ratio unavailable")
		}, 390, 200)
		if _, ok := tt.Find("ratio unavailable"); !ok {
			t.Errorf("total %v fabricated ratio", total)
		}
		if _, ok := tt.Find("資料 20 MiB"); !ok {
			t.Errorf("total %v lost legend", total)
		}
	}
	known := false
	tt := ui.NewTester(func(c *ui.Context) {
		statusui.StableValue(c, statusui.ValueOptions{Label: "Count", Known: known, Value: "0", Missing: "Unknown"})
	}, 390, 200)
	if _, ok := tt.Find("Unknown"); !ok {
		t.Fatal("missing lost")
	}
	known = true
	tt.Frame()
	if _, ok := tt.Find("0"); !ok {
		t.Fatal("known zero lost")
	}
}

func TestLocalRecoveryNeedsCallback(t *testing.T) {
	calls := 0
	var action func()
	tt := ui.NewTester(func(c *ui.Context) {
		statusui.LocalFeedback(c, statusui.LocalFeedbackOptions{Message: "Unavailable", ActionLabel: "Retry", OnAction: action})
	}, 390, 200)
	_ = tt.Click("Retry")
	if calls != 0 {
		t.Fatal("nil callback action")
	}
	action = func() { calls++ }
	tt.Frame()
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("recovery intent was not delivered")
	}
}

func TestCollectionNoticeDoesNotInventRetainedRows(t *testing.T) {
	status := table.CollectionStatus{Unknown: true, Loading: true}
	tt := ui.NewTester(func(c *ui.Context) { table.CollectionNotice(c, status) }, 390, 200)
	if _, ok := tt.Find("正在读取；等待内容"); !ok {
		t.Fatal("first read claimed cached content")
	}
	status.Loading = false
	status.Error = "offline"
	tt.Frame()
	if _, ok := tt.Find("读取失败：offline；尚无可显示内容"); !ok {
		t.Fatal("empty error claimed cached content")
	}
	status.Count = 1
	tt.Frame()
	if _, ok := tt.Find("读取失败：offline；保留已有内容"); !ok {
		t.Fatal("retained error lost existing semantics")
	}
}

func TestCompositionTrackRejectsInvalidWithoutLosingBarLegends(t *testing.T) {
	for _, tc := range []struct {
		total, amount float64
		valid         bool
	}{{100, 46.4, true}, {100, 0, true}, {0, 0, false}, {math.NaN(), 1, false}, {math.Inf(1), 1, false}, {100, -1, false}, {100, math.NaN(), false}, {100, math.Inf(1), false}, {100, 101, false}} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Children(func() {
				statusui.CompositionTrack(c, tc.total, []statusui.CompositionPart{{Text: "track legend", Amount: tc.amount, Color: c.Theme().Accent}}, "invalid track")
				statusui.CompositionBar(c, tc.total, []statusui.CompositionPart{{Text: "bar legend", Amount: tc.amount, Color: c.Theme().Accent}}, "invalid bar")
			})
		}, 390, 300)
		if tt.HasText("invalid track") == tc.valid || tt.HasText("invalid bar") == tc.valid {
			t.Fatalf("validation differs: %+v", tc)
		}
		if tt.HasText("track legend") || !tt.HasText("bar legend") {
			t.Fatal("legend responsibility changed")
		}
	}
}
