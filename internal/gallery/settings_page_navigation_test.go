package gallery

import (
	mila "github.com/mira-lake/mila-ui"
	"testing"
)

func TestSettingsPagesNavigation(t *testing.T) {
	sections := settingsPagesSections()
	if len(sections) != 6 {
		t.Fatal(len(sections))
	}
	seen := map[string]bool{}
	for _, g := range sections {
		for _, e := range g.Entries {
			if seen[e.ID] {
				t.Fatal(e.ID)
			}
			seen[e.ID] = true
		}
	}
	if len(seen) != 20 {
		t.Fatal(len(seen))
	}
	d := NewSettingsPagesDemo()
	for id := range seen {
		if !d.Select(mila.SettingsTarget{Page: id}) {
			t.Fatal(id)
		}
	}
	for _, bad := range []mila.SettingsTarget{{Page: "missing"}, {Page: "N02", Field: "not-a-real-target"}, {Page: "N02", Group: "font"}} {
		if d.Select(bad) {
			t.Fatal("invented arrival", bad)
		}
	}
	hits := settingsPagesMatches("字体")
	if len(hits) < 2 || hits[0].Target.Page != "N02" {
		t.Fatal(hits)
	}
	if len(settingsPagesMatches("Agent与资源")) != 2 {
		t.Fatal("group/page search")
	}
	d.Close()
	if d.Select(mila.SettingsTarget{Page: "N01"}) {
		t.Fatal("closed navigation")
	}
}

func TestSettingsPagesUnsupportedFastUsesActualGroup(t *testing.T) {
	d := NewSettingsPagesDemo()
	defer d.Close()
	if d.Select(mila.SettingsTarget{Page: "N18", Field: "default-fast"}) {
		t.Fatal("unsupported fixture has no exact field anchor")
	}
	hits := settingsPagesMatches("默认Fast")
	if len(hits) != 1 || hits[0].Target.Group != "native/defaults" || hits[0].Target.Field != "" {
		t.Fatal("unsupported Fast must route to its actual defaults group")
	}
}
