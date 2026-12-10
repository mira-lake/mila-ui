package status_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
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

func TestEarlierReceiptWithEmptyDetail(t *testing.T) {
	f := status.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "", "")
	if f.Detail != f.ReceiptDetail(nil) {
		t.Fatalf("stored detail = %q, want %q", f.Detail, f.ReceiptDetail(nil))
	}
	var got string
	view := ui.NewTester(func(c *ui.Context) { got = f.ReceiptDetail(c); ui.Text(c, got) }, 700, 100)
	for _, tc := range []struct{ locale, want string }{
		{"zh-Hans", "原版本回执已核对；当前稿未保存"},
		{"en", "The previous version’s save result was checked. Your current changes are unsaved."},
	} {
		view.SetLocale(tc.locale)
		if got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.locale, got, tc.want)
		}
	}
	f.Detail = ""
	for _, locale := range []string{"zh-Hans", "en"} {
		view.SetLocale(locale)
		if got != "" {
			t.Fatalf("%s: cleared host detail rendered as %q", locale, got)
		}
	}
}

func TestConfirmedSecretRetainsDraftType(t *testing.T) {
	f := status.PreferenceField[any]{Value: input.SecretEdit{Clear: true}}
	change := f.Begin("save")
	if !f.Receive(change.PreferenceRequest, status.Confirmed, "", "") {
		t.Fatal("current secret receipt was rejected")
	}
	if f.Value != (input.SecretEdit{}) || f.Stored != nil || !f.StoredKnown {
		t.Fatalf("confirmed draft = %#v, stored = %#v, known = %t", f.Value, f.Stored, f.StoredKnown)
	}
	f.Close()
	if f.Value != nil {
		t.Fatalf("closed field retained %#v", f.Value)
	}
}
