package i18n_test

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	if got := i18nui.ResolveLocale(nil); got != "zh-Hans" {
		t.Fatalf("nil context locale = %q", got)
	}
	for _, tc := range []struct {
		locale, want string
	}{
		{"en", "en"},
		{"", "zh-Hans"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var raw, resolved string
			called := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Text(c, "locale")
				raw = c.Locale()
				resolved = i18nui.ResolveLocale(c)
				called = true
			}, 20, 20)
			tt.SetLocale(tc.locale)
			tt.Frame()
			if !called {
				t.Fatal("ResolveLocale was not called")
			}
			if resolved != tc.want {
				t.Errorf("ResolveLocale(%q) = %q (raw %q), want %q", tc.locale, resolved, raw, tc.want)
			}
		})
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
