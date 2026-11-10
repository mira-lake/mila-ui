package mila

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPreferenceAnchorsUseOriginalIDAndInheritedAvailability(t *testing.T) {
	field := PreferenceField[string]{ID: "original-field", Value: "draft", Known: true}
	unknown := PreferenceField[bool]{ID: "unknown-flag"}
	secret := PreferenceField[SecretEdit]{ID: "original-secret", Known: true}
	seen := map[string]bool{}
	group := ""
	o := PreferencePageOptions{Width: 390, Locate: func(target SettingsTarget, element ui.Element, enabled bool) {
		if !element.Valid() || target.Page != "" {
			t.Fatal("not a current unscoped anchor")
		}
		if target.Field != "" {
			seen[target.Field] = enabled
		} else {
			group = target.Group
		}
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		settingsPreferenceGroup(c, o, "stable-group", "Translated title", "", func() {
			ui.Column(c).Disabled(true).Children(func() { settingsCoreText(c, "Translated label", &field, o, nil, false) })
			settingsCoreBool(c, "Unknown", &unknown, o)
			settingsGeneralSecret(c, "Secret", &secret, o)
		})
	}, 390, 900)
	tt.Frame()
	if v, ok := seen[field.ID]; !ok || v {
		t.Fatal("ancestor-disabled field missing or focusable")
	}
	if v, ok := seen[unknown.ID]; !ok || v {
		t.Fatal("unknown boolean focusable")
	}
	if !seen[secret.ID] || group != "stable-group" {
		t.Fatal("original field/group IDs lost")
	}
}

func TestPreferenceLocationCallerRevealsAndGatesActivePage(t *testing.T) {
	a := PreferenceField[string]{ID: "advanced-field", Known: true}
	b := PreferenceField[string]{ID: "other-field", Known: true}
	page, advanced := "B", false
	var location SettingsLocation
	var scroll [2]ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		for _, id := range []string{"A", "B"} {
			c.Key(id)
			index := 0
			if id == "B" {
				index = 1
			}
			SettingsPage(c, page == id, &scroll[index], func() {
				o := PreferencePageOptions{Width: 390, Locate: func(target SettingsTarget, element ui.Element, enabled bool) {
					if page != id || !enabled || (id == "A" && !advanced) {
						return
					}
					target.Page = id
					location.Arrive(target, element, true)
				}}
				if id == "A" {
					AdvancedSettings(c, "Advanced", &advanced, func() { settingsCoreText(c, "Advanced field", &a, o, nil, false) })
				} else {
					settingsCoreText(c, "Other field", &b, o, nil, false)
				}
			})
		}
	}, 390, 844)
	if err := tt.Click("Other field"); err != nil {
		t.Fatal(err)
	}
	location.Begin(SettingsTarget{Page: "A", Field: a.ID})
	tt.Frame()
	tt.Type("other")
	if b.Value != "other" || a.Value != "" || !location.Pending {
		t.Fatal("hidden target stole focus")
	}
	page, advanced = "A", true
	tt.Frame()
	tt.Type("exact-target")
	if a.Value != "exact-target" || b.Value != "other" || location.Pending {
		t.Fatal("exact visible field not focused")
	}
	tt.Frame()
	if location.Pending {
		t.Fatal("one-shot location restarted")
	}
}

func TestNotificationMatrixPublishesOriginalDisabledCell(t *testing.T) {
	s := NotificationsSettingsState{Routes: []NotificationRouteSettings{{ID: "route", Label: "Public event", Normal: true}}}
	r := &s.Routes[0]
	r.Enabled = PreferenceField[bool]{ID: "enabled", Known: true, Value: true}
	for i := range r.Outlets {
		r.Outlets[i] = PreferenceField[bool]{ID: string(rune('a' + i)), Known: true}
	}
	seen := map[string]bool{}
	tt := ui.NewTester(func(c *ui.Context) {
		NotificationsSettings(c, &s, PreferencePageOptions{Width: 390, Locate: func(target SettingsTarget, _ ui.Element, enabled bool) {
			if target.Field != "" {
				seen[target.Field] = enabled
			}
		}})
	}, 390, 1500)
	tt.Frame()
	if enabled, ok := seen[r.Outlets[0].ID]; !ok || enabled {
		t.Fatal("normal event inbox target missing or enabled")
	}
	if !seen[r.Outlets[1].ID] {
		t.Fatal("independent known system outlet missing")
	}
}
