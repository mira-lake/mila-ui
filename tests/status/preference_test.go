package status_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestEarlierReceiptFollowsWindowLocale(t *testing.T) {
	f := status.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "host receipt", "")
	tt := ui.NewTester(func(c *ui.Context) { ui.Text(c, f.ReceiptDetail(c)) }, 700, 100)
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		want := "原版本回执已核对；当前稿未保存 · host receipt"
		if locale == "en" {
			want = "The previous version’s save result was checked. Your current changes are unsaved. · host receipt"
		}
		if !tt.HasText(want) {
			t.Fatal(tt.Texts())
		}
	}
	f.Detail = "replacement"
	tt.SetLocale("en")
	if !tt.HasText(f.Detail) {
		t.Fatal(tt.Texts())
	}
}
