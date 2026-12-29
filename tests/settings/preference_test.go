package settings_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestEarlierReceiptFollowsWindowLocale(t *testing.T) {
	f := settings.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "host receipt", "")
	rev := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.Text(func() string {
			_ = rev.Get()
			return f.ReceiptDetail()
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
	f := settings.PreferenceField[bool]{}
	req := f.Begin("save")
	f.Edit(true)
	f.Receive(req.PreferenceRequest, status.Confirmed, "", "")
	if f.Detail != f.ReceiptDetail() {
		t.Fatalf("stored detail = %q, want %q", f.Detail, f.ReceiptDetail())
	}
	var got string
	rev := ui.NewSignal(0)
	view := testkit.New(t, func() {
		ui.Text(func() string {
			_ = rev.Get()
			got = f.ReceiptDetail()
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
	f := settings.PreferenceField[any]{Value: input.SecretEdit{Clear: true}}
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

func TestPreferenceFieldRevisionAndRefresh(t *testing.T) {
	var nilField *settings.PreferenceField[bool]
	if nilField.Revision() != 0 {
		t.Fatalf("nil Revision = %d, want 0", nilField.Revision())
	}
	nilField.Refresh()

	f := &settings.PreferenceField[bool]{ID: "flag", Known: true}
	var observed []uint64
	tt := testkit.New(t, func() {
		ui.Watch(f.Revision, func(rev, _ uint64) {
			observed = append(observed, rev)
		})
	}, testkit.WithSize(120, 40))
	tt.Frame()
	if len(observed) != 1 || observed[0] != 0 {
		t.Fatalf("initial observed = %v", observed)
	}

	f.Edit(true)
	tt.Frame()
	ch := f.Begin("save")
	tt.Frame()
	if !f.Receive(ch.PreferenceRequest, status.Confirmed, "ok", "saved") {
		t.Fatal("expected current receipt")
	}
	tt.Frame()
	f.Detail = "external"
	f.Refresh()
	tt.Frame()
	f.Close()
	tt.Frame()
	f.Close()
	tt.Frame()

	want := []uint64{0, 1, 2, 3, 4, 5}
	if len(observed) != len(want) {
		t.Fatalf("observed revisions = %v, want %v", observed, want)
	}
	for i := range want {
		if observed[i] != want[i] {
			t.Fatalf("observed[%d] = %d, want %d (all=%v)", i, observed[i], want[i], observed)
		}
	}
}

func TestPreferenceFieldCloseNilSafeAndIdempotent(t *testing.T) {
	var nilField *settings.PreferenceField[string]
	nilField.Close()
	nilField.Close()

	f := &settings.PreferenceField[any]{ID: "token", Value: input.SecretEdit{NewValue: "secret"}}
	change := f.Begin("save")
	revBefore := f.Revision()

	f.Close()
	revAfterFirst := f.Revision()
	if !f.Closed() || f.Value != nil {
		t.Fatalf("first Close state: closed=%v value=%#v", f.Closed(), f.Value)
	}
	if revAfterFirst != revBefore+1 {
		t.Fatalf("first Close revision = %d, want %d", revAfterFirst, revBefore+1)
	}
	if f.Receive(change.PreferenceRequest, status.Confirmed, "", "") {
		t.Fatal("closed preference field accepted late receipt")
	}

	f.Close()
	f.Close()
	if !f.Closed() || f.Revision() != revAfterFirst {
		t.Fatalf("repeated Close mutated closed=%v rev=%d want=%d", f.Closed(), f.Revision(), revAfterFirst)
	}
}

func TestPreferenceFieldReadOnlyBlocksEditAndBegin(t *testing.T) {
	f := &settings.PreferenceField[string]{
		ID:       "endpoint",
		Value:    "https://initial.example",
		Known:    true,
		ReadOnly: true,
	}

	f.Edit("https://mutated.example")
	if f.Value != "https://initial.example" || f.Version != 0 || f.State != status.Unchanged {
		t.Fatalf("ReadOnly Edit mutated field: value=%q version=%d state=%v", f.Value, f.Version, f.State)
	}

	ch := f.Begin("save")
	if ch.Request != 0 || ch.Operation != "" || f.State != status.Unchanged {
		t.Fatalf("ReadOnly Begin started save: change=%+v state=%v", ch, f.State)
	}
}

func TestPreferenceFieldReceiptDetailOutsideAndInsideWindow(t *testing.T) {
	var zeroField settings.PreferenceField[string]
	if got := zeroField.ReceiptDetail(); got != "" {
		t.Fatalf("zero field outside window ReceiptDetail = %q, want empty", got)
	}
	var earlierField settings.PreferenceField[string]
	earlierField.Ref = settings.PreferenceRef{Target: "t", Window: "w", Scope: "s", Source: "src"}
	earlierField.ID = "theme"
	earlierField.Edit("dark")
	ch := earlierField.Begin("save")
	earlierField.Edit("light")
	earlierField.Receive(ch.PreferenceRequest, status.Confirmed, "saved dark", "dark")
	if got := earlierField.ReceiptDetail(); got == "" {
		t.Fatal("earlierReceipt outside window returned empty detail")
	}

	var winReceipt string
	h := testkit.New(t, func() {
		ui.Button("ReadLocale").OnClick(func() {
			winReceipt = earlierField.ReceiptDetail()
		})
	}, testkit.WithSize(200, 120))
	h.Tester.SetLocale("en")
	if err := h.Tester.Click("ReadLocale"); err != nil {
		t.Fatal(err)
	}
	if winReceipt == "" {
		t.Fatal("en localized ReceiptDetail returned empty")
	}
}

func TestPreferenceReplacementAndUnknown(t *testing.T) {
	f := settings.PreferenceField[input.SecretEdit]{}
	req := f.Begin("save")
	f.Value = input.SecretEdit{Clear: true}
	f.Refresh()
	if f.Receive(req.PreferenceRequest, status.Confirmed, "", "old") || !f.Value.Clear || f.State != status.Unsaved || f.Applied != "" {
		t.Error("stale confirmation changed the replacement draft")
	}
	req = f.Begin("save")
	f.Receive(req.PreferenceRequest, status.SaveUnknown, "", "")
	f.State = status.Unchanged
	f.Refresh()
	if f.Begin("save").Request != 0 || f.PendingRequest() != req.PreferenceRequest {
		t.Error("overwrote unresolved request")
	}
	f.Close()
	before := f.Revision()
	f.Refresh()
	if f.Revision() != before {
		t.Error("refresh after close")
	}
}

func TestPreferenceReceiptAfterRecreatingField(t *testing.T) {
	makeField := func(value string) *settings.PreferenceField[string] {
		f := &settings.PreferenceField[string]{ID: "appearance", Ref: settings.PreferenceRef{Target: "owner", Window: "window"}}
		f.Edit(value)
		return f
	}
	old := makeField("light")
	first := old.Begin("save")
	old.Close()
	current := makeField("dark")
	second := current.Begin("save")
	if current.Receive(first.PreferenceRequest, status.Confirmed, "", "") || current.StoredKnown || current.PendingRequest() != second.PreferenceRequest {
		t.Fatal("old instance confirmed new draft")
	}
	if !current.Receive(second.PreferenceRequest, status.Confirmed, "", "") || current.Stored != "dark" {
		t.Fatal("current request lost")
	}
}

func TestSecretPointerLifetime(t *testing.T) {
	f := settings.PreferenceField[*input.SecretEdit]{Value: &input.SecretEdit{Clear: true}}
	req := f.Begin("save")
	if !f.Receive(req.PreferenceRequest, status.Confirmed, "", "") || f.Stored != nil || f.Value != nil {
		t.Error("confirmation retained a secret")
	}
	f.Edit(&input.SecretEdit{Clear: true})
	f.Close()
	if f.Value != nil {
		t.Error("close retained a secret")
	}
}

func TestRefreshAfterConfirmation(t *testing.T) {
	f := settings.PreferenceField[bool]{Value: true, Known: true}
	req := f.Begin("save")
	if !f.Receive(req.PreferenceRequest, status.Confirmed, "saved", "") {
		t.Fatal("confirmation rejected")
	}
	f.Value = false
	f.Refresh()
	f.Refresh()
	if f.Version != req.Version+1 || f.State != status.Unsaved || f.ReceiptDetail() != "" || !f.Stored || f.PendingRequest().Request != 0 {
		t.Fatalf("version=%d state=%v detail=%q stored=%t", f.Version, f.State, f.Detail, f.Stored)
	}
}

func TestRefreshConfirmedSecretDraft(t *testing.T) {
	for _, edit := range []input.SecretEdit{{Clear: true}, {NewValue: "replacement"}} {
		f := settings.PreferenceField[any]{Value: input.SecretEdit{Clear: true}}
		req := f.Begin("save")
		if !f.Receive(req.PreferenceRequest, status.Confirmed, "saved", "") {
			t.Fatal("rejected confirmation")
		}
		f.Refresh()
		if f.State != status.Confirmed || f.Version != req.Version || f.Detail != "saved" || f.Stored != nil {
			t.Errorf("unchanged state=%v version=%d detail=%q", f.State, f.Version, f.Detail)
		}
		f.Value = edit
		f.Refresh()
		if f.State != status.Unsaved || f.Version != req.Version+1 || f.Detail != "" {
			t.Errorf("edited state=%v version=%d detail=%q", f.State, f.Version, f.Detail)
		}
	}
}

func TestSecretPointerInPlaceEdit(t *testing.T) {
	for _, edit := range []input.SecretEdit{{NewValue: "second"}, {NewValue: "first", Clear: true}} {
		f := settings.PreferenceField[*input.SecretEdit]{Known: true, Value: &input.SecretEdit{NewValue: "first"}}
		req := f.Begin("save")
		*f.Value = edit
		f.Refresh()
		if f.Receive(req.PreferenceRequest, status.Confirmed, "", "") || f.Value == nil || *f.Value != edit || f.State != status.Unsaved || f.Version != req.Version+1 {
			t.Errorf("old receipt changed draft: nil=%t state=%v version=%d", f.Value == nil, f.State, f.Version)
		}
	}
}

func TestSecretPointerReconciliation(t *testing.T) {
	f := settings.PreferenceField[*input.SecretEdit]{Value: &input.SecretEdit{NewValue: "first"}}
	req := f.Begin("save").PreferenceRequest
	if !f.Receive(req, status.SaveUnknown, "", "") || f.Begin("save").Request != 0 {
		t.Fatal("unresolved request could be replaced")
	}
	f.Value.NewValue = "second"
	if f.Receive(req, status.SaveFailed, "", "") || f.PendingRequest().Request != 0 || f.Value == nil || f.Value.NewValue != "second" {
		t.Fatal("failed reconciliation lost the newer draft or kept its request")
	}
	retry := f.Begin("save").PreferenceRequest
	if !f.Receive(retry, status.Confirmed, "", "") || f.Value != nil || f.Stored != nil || f.PendingRequest().Request != 0 {
		t.Fatal("retry did not confirm and release the current draft")
	}
	f.Edit(&input.SecretEdit{Clear: true})
	req = f.Begin("save").PreferenceRequest
	f.Receive(req, status.SaveUnknown, "", "")
	f.Close()
	if f.PendingRequest().Request != 0 || f.Value != nil || f.Receive(req, status.Confirmed, "", "") {
		t.Fatal("close retained the draft or accepted a late receipt")
	}
}

func TestRefreshSlicePreference(t *testing.T) {
	v := []string{"en", "zh"}
	f := settings.PreferenceField[any]{
		ID:          "languages",
		Known:       true,
		Value:       v,
		Stored:      v,
		StoredKnown: true,
		State:       status.Confirmed,
		Detail:      "saved",
	}
	f.ReadOnly = true
	f.Refresh()
	if f.State != status.Confirmed ||
		f.Detail != "saved" ||
		f.Version != 0 {
		t.Fatalf("state=%v detail=%q version=%d", f.State, f.Detail, f.Version)
	}
	f.ReadOnly = false
	save := f.Begin("save")
	if !f.Receive(save.PreferenceRequest, status.Confirmed, "saved", "") {
		t.Fatal("unchanged slice rejected")
	}
	f.Value = []string{"zh"}
	f.Refresh()
	if f.State != status.Unsaved || f.Version != 1 {
		t.Fatal("changed slice still confirmed")
	}
}
