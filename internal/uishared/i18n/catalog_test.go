package i18n_test

import (
	"encoding/json"
	"testing"

	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
)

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
			if _, _, ok := i18nui.Catalog.Message(tag, key); !ok {
				t.Fatal("invalid library message: " + key)
			}
		}
	}
}
