package mila

import "github.com/egoist/mygo/ui"

// settingsPreferenceAnchor publishes a current-build control or group. Page is
// supplied by the containing host. Callers must reveal conditional content and
// restrict location to the active page; enabled includes disabled ancestors,
// but does not establish visibility. The Element must never be retained.
func settingsPreferenceAnchor(o PreferencePageOptions, target SettingsTarget, element ui.Element) ui.Element {
	if o.Locate != nil && (target.Group != "" || target.Field != "") {
		o.Locate(target, element, !element.IsDisabled())
	}
	return element
}

// This adds metadata to the existing group without another parent, key or face.
func settingsPreferenceGroup(c *ui.Context, o PreferencePageOptions, id, title, description string, build func()) ui.Element {
	return settingsPreferenceAnchor(o, SettingsTarget{Group: id}, SettingsGroup(c, title, description, build))
}
