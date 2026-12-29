package gallery

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/mira-lake/mila-ui/internal/gallery/locales"
)

func TestCatalogMCPInputs(t *testing.T) {
	// The MCP example file is keyed by code. Routes and purposes come from
	// the registration source and the two message catalogs.
	data, err := os.ReadFile("../../cmd/mila-ui-mcp/gallery-examples.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples map[string][]string
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	for _, entry := range Catalog() {
		got, ok := LookupCatalogCode(entry.Code)
		if !ok || got.key != entry.key || got.Code != entry.Code {
			t.Errorf("LookupCatalogCode(%q) = %q/%q (found %t), want %q/%q", entry.Code, got.Code, got.key, ok, entry.Code, entry.key)
		}
		if _, ok := examples[entry.Code]; !ok {
			t.Errorf("missing MCP entry for %s", entry.Code)
		}
		delete(examples, entry.Code)
	}
	for code := range examples {
		t.Errorf("unknown MCP entry %s", code)
	}
	for _, locale := range []string{"en", "zh-Hans"} {
		data, err := os.ReadFile("locales/" + locale + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Fatal(err)
		}
		for code, key := range map[string]string{"TurnChanges-01": "turnChangesPurpose", "FloatInput-01": "floatInputPurpose"} {
			entry, ok := LookupCatalogCode(code)
			if !ok || entry.PurposeKey != key {
				t.Errorf("%s purpose key = %q, want %q", code, entry.PurposeKey, key)
			}
			var want string
			if err := json.Unmarshal(messages[key], &want); err != nil {
				t.Fatal(err)
			}
			if got := locales.Catalog.Format(locale, key, nil); got != want {
				t.Errorf("%s %s purpose = %q, want %q", locale, code, got, want)
			}
		}
	}
}
