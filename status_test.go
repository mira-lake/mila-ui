package mila_test

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestCompositionInvalidInputsAndKnownZero(t *testing.T) {
	for _, total := range []float64{-1, 0, math.NaN(), math.Inf(1), 10} {
		tt := ui.NewTester(func(c *ui.Context) {
			mila.CompositionBar(c, total, []mila.CompositionPart{{Text: "資料 20 MiB", Amount: 20, Color: c.Theme().Accent}}, "ratio unavailable")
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
		mila.StableValue(c, mila.ValueOptions{Label: "Count", Known: known, Value: "0", Missing: "Unknown"})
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
		mila.LocalFeedback(c, mila.LocalFeedbackOptions{Message: "Unavailable", ActionLabel: "Retry", Action: action})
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
	status := mila.CollectionStatus{Unknown: true, Loading: true}
	tt := ui.NewTester(func(c *ui.Context) { mila.CollectionNotice(c, status) }, 390, 200)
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
