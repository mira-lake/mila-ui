package status_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestEarlierReceiptFollowsWindowLocale(t *testing.T) {
	f := status.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "host receipt", "")
	rev := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		c := ui.Current()
		ui.Text(func() string {
			_ = rev.Get()
			return f.ReceiptDetailIn(c)
		})
	}, testkit.WithSize(700, 100))
	for _, locale := range []string{"en", "zh-Hans"} {
		tt.SetLocale(locale)
		tt.Frame()
		want := "原版本回执已核对；当前稿未保存 · host receipt"
		if locale == "en" {
			want = "The previous version’s save result was checked. Your current changes are unsaved. · host receipt"
		}
		if !tt.HasText(want) {
			t.Fatal(tt.Texts())
		}
	}
	f.Detail = "replacement"
	rev.Set(1)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText(f.Detail) {
		t.Fatal(tt.Texts())
	}
}

func TestEarlierReceiptWithEmptyDetail(t *testing.T) {
	f := status.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "", "")
	if f.Detail != f.ReceiptDetailIn(nil) {
		t.Fatalf("stored detail = %q, want %q", f.Detail, f.ReceiptDetailIn(nil))
	}
	var got string
	rev := ui.NewSignal(0)
	view := testkit.New(t, func() {
		c := ui.Current()
		ui.Text(func() string {
			_ = rev.Get()
			got = f.ReceiptDetailIn(c)
			return got
		})
	}, testkit.WithSize(700, 100))
	for _, tc := range []struct{ locale, want string }{
		{"zh-Hans", "原版本回执已核对；当前稿未保存"},
		{"en", "The previous version’s save result was checked. Your current changes are unsaved."},
	} {
		view.SetLocale(tc.locale)
		view.Frame()
		if got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.locale, got, tc.want)
		}
	}
	f.Detail = ""
	rev.Set(1)
	for _, locale := range []string{"zh-Hans", "en"} {
		view.SetLocale(locale)
		view.Frame()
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
