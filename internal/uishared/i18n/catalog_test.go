package i18n_test

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestNormalizeLocale(t *testing.T) {
	for _, tc := range []struct {
		locale, want string
	}{
		{"", "zh-Hans"},
		{" \t\n ", "zh-Hans"},
		{" en-US ", "en-US"},
		{"ZH-Hans", "ZH-Hans"},
		{"zh_CN", "zh_CN"},
	} {
		if got := i18nui.NormalizeLocale(tc.locale); got != tc.want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", tc.locale, got, tc.want)
		}
	}
}

func TestResolveLocale(t *testing.T) {
	ui.TakeTurn(t)
	if got := i18nui.ResolveLocaleIn(nil); got != "zh-Hans" {
		t.Fatalf("nil context locale = %q", got)
	}
	var resolved, formatted string
	tt := ui.NewTester(func() {
		ui.Text(func() string {
			resolved = i18nui.ResolveLocale()
			formatted = i18nui.Text("copyCopied", nil)
			return resolved
		})
	}, 40, 20)
	t.Cleanup(tt.Close)

	for _, tc := range []struct {
		locale, want string
	}{
		{"en", "en"},
		{"", "zh-Hans"},
		{"zh-Hans", "zh-Hans"},
	} {
		tt.SetLocale(tc.locale)
		tt.Frame()
		if resolved != tc.want {
			t.Errorf("ResolveLocale(%q) = %q, want %q", tc.locale, resolved, tc.want)
		}
		if wantText := i18nui.TextFor(tc.locale, "copyCopied", nil); formatted != wantText {
			t.Errorf("Text(%q) = %q, want %q", tc.locale, formatted, wantText)
		}
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestIsChineseLocale(t *testing.T) {
	for _, tc := range []struct {
		locale string
		want   bool
	}{
		{"zh", true},
		{"ZH-Hans", true},
		{"zh_CN", true},
		{" Zh-hant ", true},
		{"zhong", false},
		{"en-US", false},
		{"", false},
	} {
		if got := i18nui.IsChineseLocale(tc.locale); got != tc.want {
			t.Errorf("IsChineseLocale(%q) = %t, want %t", tc.locale, got, tc.want)
		}
	}
}

func TestEmbeddedComponentCatalogsParseEveryMessage(t *testing.T) {
	for _, tag := range []string{"zh-Hans", "en"} {
		data, err := i18nui.LocaleFiles.ReadFile("locales/" + tag + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Fatal(err)
		}
		for key := range messages {
			if key[0] == '@' {
				continue
			}
			if _, resolved, ok := i18nui.Catalog.Message(tag, key); !ok || resolved != tag {
				t.Fatalf("%s library message %q resolved as %q", tag, key, resolved)
			}
		}
	}
}

func TestLiveTracksLocaleAndFenceCopyKeys(t *testing.T) {
	ui.TakeTurn(t)
	if got := i18nui.Live(nil, "copyCode")(); got != "复制代码" {
		t.Fatalf("Live(nil, copyCode) = %q, want 复制代码", got)
	}
	var gotCopy, gotCode string
	tt := ui.NewTester(func() {
		c := ui.Current()
		copyLive := i18nui.Live(c, "copy")
		codeLive := i18nui.Live(c, "copyCode")
		ui.Text(func() string {
			gotCopy = copyLive()
			gotCode = codeLive()
			return gotCode
		})
	}, 60, 24)
	t.Cleanup(tt.Close)

	tt.SetLocale("en")
	tt.Frame()
	if gotCopy != "Copy" || gotCode != "Copy code" {
		t.Fatalf("en live copy = (%q, %q), want (Copy, Copy code)", gotCopy, gotCode)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if gotCopy != "复制" || gotCode != "复制代码" {
		t.Fatalf("zh-Hans live copy = (%q, %q), want (复制, 复制代码)", gotCopy, gotCode)
	}
	if len(tt.Untracked()) != 0 || len(tt.OwnedWrites()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestBadgeDotPresenceFallback(t *testing.T) {
	for _, tc := range []struct {
		visible  bool
		presence uint8
		want     string
	}{
		{true, 255, i18nui.TextFor(i18nui.ResolveLocaleIn(nil), "badgeUnread", nil)},
		{true, 1, i18nui.BadgePresenceTextIn(nil, 1)},
		{false, 255, ""},
	} {
		if got := i18nui.BadgeAccessibleSummaryIn(nil, tc.visible, "", "", tc.presence, true); got != tc.want {
			t.Errorf("visible=%t presence=%d: got %q, want %q", tc.visible, tc.presence, got, tc.want)
		}
	}
}

func TestComponentLabelsMatchNamedStates(t *testing.T) {
	locale := i18nui.ResolveLocaleIn(nil)
	for _, tc := range []struct {
		state status.State
		key   string
	}{
		{status.Unknown, "indicatorUnknown"}, {status.Pending, "indicatorPending"},
		{status.Running, "indicatorRunning"}, {status.Done, "indicatorDone"},
		{status.Failed, "indicatorFailed"}, {255, "indicatorUnknown"},
	} {
		if got, want := i18nui.StatusStateTextIn(nil, uint8(tc.state)), i18nui.TextFor(locale, tc.key, nil); got != want || want == "" {
			t.Errorf("state %d: got %q, want %q", tc.state, got, want)
		}
	}
	for _, tc := range []struct {
		presence badge.BadgePresence
		key      string
	}{
		{badge.PresenceNone, ""}, {badge.PresenceOnline, "presenceOnline"}, {badge.PresenceOffline, "presenceOffline"},
		{badge.PresenceBusy, "presenceBusy"}, {badge.PresenceDegraded, "presenceDegraded"}, {badge.PresenceError, "presenceError"}, {255, ""},
	} {
		want := ""
		if tc.key != "" {
			want = i18nui.TextFor(locale, tc.key, nil)
		}
		if got := i18nui.BadgePresenceTextIn(nil, uint8(tc.presence)); got != want || tc.key != "" && want == "" {
			t.Errorf("presence %d: got %q, want %q", tc.presence, got, want)
		}
	}
}
