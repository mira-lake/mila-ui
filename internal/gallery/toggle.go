package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var switchIDs = []string{"switch", "switch-color", "switch-icon", "switch-icon-state", "switch-text", "switch-text-icon", "switch-description", "switch-autosave", "switch-card", "switch-error"}

func switchIndex(id string) int { return slices.Index(switchIDs, id) }

type switchCodeKey struct {
	index             int
	language          string
	disabled, reduced bool
}

type switchDemo struct {
	Values                           [5]bool
	Disabled, Reduced, Fail, Unknown bool
	Field                            status.PreferenceField[bool]
	pending                          status.PreferenceRequest
	unacknowledged                   status.PreferenceRequest
	due                              time.Time
	outcome                          status.SaveState
	code, iconCode                   exampleCodeCache[switchCodeKey]
}
type switchFamily struct {
	Forms, Previews [10]switchDemo
	Modules         [10]*switchDemo
}

func newSwitchDemo(index int, window string) switchDemo {
	d := switchDemo{Values: [5]bool{true, false, true, true, true}, Field: status.PreferenceField[bool]{
		Ref: status.PreferenceRef{Target: "demo-settings", Window: window, Scope: "memory", Source: "local-example"}, ID: "notifications", Known: true, StoredKnown: true,
	}}
	switch index {
	case 1:
		d.Values = [5]bool{true, true, true, true, true}
	case 2, 3, 8, 9:
		d.Values[0] = false
	}
	return d
}

func newSwitchFamily() switchFamily {
	var f switchFamily
	for i := range f.Forms {
		f.Forms[i] = newSwitchDemo(i, "switch-gallery")
		f.Previews[i] = newSwitchDemo(i, "switch-preview")
	}
	return f
}

func (f *switchFamily) close() {
	for i := range f.Forms {
		for _, d := range []*switchDemo{&f.Forms[i], &f.Previews[i], f.Modules[i]} {
			if d != nil {
				d.Field.Close()
				d.pending, d.unacknowledged = status.PreferenceRequest{}, status.PreferenceRequest{}
			}
		}
	}
	clear(f.Modules[:])
}

// This is a bounded in-memory host fixture, not a persistence service. Its clock
// follows the current native UI frame so headless tests can advance it exactly.
func (d *switchDemo) advance(c *ui.Context) {
	if d.pending.Request == 0 {
		return
	}
	if d.due.IsZero() {
		d.due = c.Now().Add(700 * time.Millisecond)
	}
	if c.Now().Before(d.due) {
		c.After(d.due.Sub(c.Now()))
		return
	}
	if d.outcome == status.SaveUnknown {
		// The write applied in this fixture, but its acknowledgement was lost.
		d.unacknowledged = d.pending
	}
	d.Field.Receive(d.pending, d.outcome, galleryText(c.Locale(), "switchMockReceipt"), "")
	d.pending = status.PreferenceRequest{}
}
func switchAutoOptions(d *switchDemo, c *ui.Context) toggle.AutoSaveSwitchOptions {
	checkedDetail := galleryText(c.Locale(), "switchMockChecked")
	return toggle.AutoSaveSwitchOptions{Title: galleryText(c.Locale(), "switchNotifications"), Description: galleryText(c.Locale(), "switchAutoDescription"), Card: true, Disabled: d.Disabled, ReduceMotion: d.Reduced,
		OnSave: func(change status.PreferenceChange) {
			d.pending = change.PreferenceRequest
			d.due = time.Time{}
			d.outcome = status.Confirmed
			if d.Fail {
				d.outcome = status.SaveFailed
			}
			if d.Unknown {
				d.outcome = status.SaveUnknown
			}
			d.Fail, d.Unknown = false, false
		},
		OnCheck: func(request status.PreferenceRequest) {
			if request.Request == 0 || request != d.unacknowledged {
				return
			}
			d.Field.Receive(request, status.Confirmed, checkedDetail, "")
			d.unacknowledged = status.PreferenceRequest{}
		},
	}
}

func switchOptions(index int, d *switchDemo, language string) toggle.SwitchOptions {
	o := toggle.SwitchOptions{Label: galleryText(language, "switchLabel"), Disabled: d.Disabled, ReduceMotion: d.Reduced}
	switch index {
	case 2:
		o.OnIcon = icons.Check()
		o.OffIcon = icons.Minus()
		o.TrackIcon = true
	case 3:
		o.Label = galleryText(language, "switchDarkMode")
		o.OnIcon = icons.Moon()
		o.OffIcon = icons.Sun()
	case 4:
		o.OnText = "On"
		o.OffText = "Off"
	case 5:
		o.OnText = galleryText(language, "switchHappy")
		o.OffText = galleryText(language, "switchSad")
		o.OnIcon = icons.Smile()
		o.OffIcon = icons.Frown()
		o.TrackIcon = true
	}
	return o
}
func renderSwitch(c *ui.Context, index int, d *switchDemo, preview bool) {
	o := switchOptions(index, d, c.Locale())
	switch index {
	case 1:
		ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {
			for i, color := range checkboxDemoColors {
				c.Key(i)
				colored := o
				colored.OnColor = ui.Hex(color)
				colored.Label = galleryText(c.Locale(), fmt.Sprint("checkColor", i))
				toggle.Switch(c, &d.Values[i], colored)
			}
		})
	case 2, 3, 5:
		toggle.Switch(c, &d.Values[0], o)
	case 4:
		ui.Column(c).Gap(theme.SpaceControl).Children(func() {
			c.Key("word")
			toggle.Switch(c, &d.Values[0], o)
			o.Label = galleryText(c.Locale(), "switchNumeric")
			o.OnText = "1"
			o.OffText = "0"
			c.Key("number")
			toggle.Switch(c, &d.Values[1], o)
		})
	case 7:
		d.advance(c)
		if preview {
			// The bounded catalog specimen shows the same busy thumb; the full entry owns receipts.
			o.Busy = true
			toggle.SwitchRow(c, &d.Values[0], toggle.SwitchRowOptions{Title: galleryText(c.Locale(), "switchNotifications"), Switch: o})
		} else {
			toggle.AutoSaveSwitch(c, &d.Field, switchAutoOptions(d, c))
		}
	default:
		row := toggle.SwitchRowOptions{Title: galleryText(c.Locale(), "switchLabel"), Switch: o}
		switch index {
		case 6:
			row.Title = galleryText(c.Locale(), "switchNotifications")
			row.Description = galleryText(c.Locale(), "switchDescription")
		case 8:
			row.Title = galleryText(c.Locale(), "switchAcrossDevices")
			row.Description = galleryText(c.Locale(), "switchAcrossDescription")
			row.Card = true
		case 9:
			row.Title = galleryText(c.Locale(), "switchRequired")
			row.Error = galleryText(c.Locale(), "switchRequiredError")
			if d.Values[0] {
				row.Error = ""
			}
		}
		toggle.SwitchRow(c, &d.Values[0], row)
	}
}
func switchCode(index int, d *switchDemo, language string) string {
	key := switchCodeKey{index: index, language: language, disabled: d.Disabled, reduced: d.Reduced}
	return d.code.get(key, func() string { return buildSwitchCode(index, d, language) })
}

func buildSwitchCode(index int, d *switchDemo, language string) string {
	var b strings.Builder
	b.WriteString("// Keep model.Values [5]bool and model.Preference in the caller, outside the view.\nc.Key(\"setting\") // stable instance/window identity\n")
	if index == 7 {
		fmt.Fprintf(&b, "toggle.AutoSaveSwitch(c, &model.Preference, toggle.AutoSaveSwitchOptions{\n    Title: %q, Description: %q, Card: true,\n    Disabled: %t, ReduceMotion: %t,\n    OnSave: host.SavePreference, // persist change.Value for change.PreferenceRequest\n    OnCheck: host.CheckPreference, // reconcile the original request; do not replay\n})\n// On the original Window.Update after the host replies:\n// model.Preference.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)\n// The gallery host simulates a 700 ms in-memory reply; no real setting is written.", galleryText(language, "switchNotifications"), galleryText(language, "switchAutoDescription"), d.Disabled, d.Reduced)
		return b.String()
	}
	o := switchOptions(index, d, language)
	if index == 0 || index >= 6 {
		title, description, errorExpr := galleryText(language, "switchLabel"), "", `""`
		if index == 6 {
			title = galleryText(language, "switchNotifications")
			description = galleryText(language, "switchDescription")
		}
		if index == 8 {
			title = galleryText(language, "switchAcrossDevices")
			description = galleryText(language, "switchAcrossDescription")
		}
		if index == 9 {
			title = galleryText(language, "switchRequired")
			fmt.Fprintf(&b, "validationError := \"\"\nif !model.Values[0] {\n    validationError = %q\n}\n", galleryText(language, "switchRequiredError"))
			errorExpr = "validationError"
		}
		fmt.Fprintf(&b, "toggle.SwitchRow(c, &model.Values[0], toggle.SwitchRowOptions{\n    Title: %q, Description: %q, Error: %s, Card: %t,\n    Switch: toggle.SwitchOptions{Disabled: %t, ReduceMotion: %t},\n})", title, description, errorExpr, index == 8, d.Disabled, d.Reduced)
		return b.String()
	}
	write := func(i int, color, onIcon, offIcon string, opts toggle.SwitchOptions) {
		fmt.Fprintf(&b, "c.Key(%d)\ntoggle.Switch(c, &model.Values[%d], toggle.SwitchOptions{\n    Label: %q, OnText: %q, OffText: %q,\n    Disabled: %t, ReduceMotion: %t, TrackIcon: %t,\n", i, i, opts.Label, opts.OnText, opts.OffText, opts.Disabled, opts.ReduceMotion, opts.TrackIcon)
		if color != "" {
			fmt.Fprintf(&b, "    OnColor: ui.Hex(%q),\n", color)
		}
		if onIcon != "" {
			fmt.Fprintf(&b, "    OnIcon: icons.%s(), OffIcon: icons.%s(),\n", onIcon, offIcon)
		}
		b.WriteString("})\n")
	}
	if index == 1 {
		b.WriteString("ui.Row(c).Wrap().Gap(theme.SpaceControl).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			o.Label = galleryText(language, fmt.Sprint("checkColor", i))
			write(i, color, "", "", o)
		}
		b.WriteString("})")
	} else if index == 4 {
		b.WriteString("ui.Column(c).Gap(theme.SpaceControl).Children(func() {\n")
		write(0, "", "", "", o)
		o.Label = galleryText(language, "switchNumeric")
		o.OnText = "1"
		o.OffText = "0"
		write(1, "", "", "", o)
		b.WriteString("})")
	} else {
		onIcon, offIcon := "", ""
		if index == 2 {
			onIcon, offIcon = "Check", "Minus"
		}
		if index == 3 {
			onIcon, offIcon = "Moon", "Sun"
		}
		if index == 5 {
			onIcon, offIcon = "Smile", "Frown"
		}
		write(0, "", onIcon, offIcon, o)
	}
	return b.String()
}

func switchIconCode(d *switchDemo, language string) string {
	key := switchCodeKey{index: 3, language: language, disabled: d.Disabled, reduced: d.Reduced}
	return d.iconCode.get(key, func() string {
		return fmt.Sprintf(`// Keep model.Values [5]bool in the caller, outside the view.
c.Key("notifications") // stable instance/window identity
toggle.SwitchRow(c, &model.Values[1], toggle.SwitchRowOptions{
    Icon: icons.Bell(),
    Title: %q,
    Description: %q,
    Card: true,
    Switch: toggle.SwitchOptions{Disabled: %t, ReduceMotion: %t},
})`, galleryText(language, "switchIconRowTitle"), galleryText(language, "switchIconRowDescription"), d.Disabled, d.Reduced)
	})
}

func (s *State) switchSections(index int) []documentSection {
	d := &s.Switches.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Switches.Modules[index]
		if *slot == nil {
			value := newSwitchDemo(index, "switch-module")
			*slot = &value
		}
		d = *slot
	}
	sections := []documentSection{
		{ID: "usage", Title: galleryText(s.locale, "switchUsage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "switchUsage"), Code: switchCode(index, d, c.Locale()), Preview: func() {
				col := ui.Column(c).MaxWidth(480).MinWidth(0)
				if index == 0 || index >= 6 {
					col.FillWidth()
				}
				col.Children(func() { renderSwitch(c, index, d, false) })
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "switchDisable")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "switchReduced")})
					if index == 7 {
						checkbox.Checkbox(c, &d.Fail, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "switchSimulateFailure")})
						checkbox.Checkbox(c, &d.Unknown, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "switchSimulateUnknown")})
					}
				})
			}})
		}},
	}
	if index == 3 {
		sections = append(sections, documentSection{ID: "icon-row", Title: galleryText(s.locale, "switchIconSectionTitle"), Body: func(c *ui.Context, width float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, galleryText(c.Locale(), "switchIconSectionDescription")).FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: "icon-row", Label: galleryText(c.Locale(), "switchIconSectionTitle"), Code: switchIconCode(d, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() {
					toggle.SwitchRow(c, &d.Values[1], toggle.SwitchRowOptions{
						Icon:        icons.Bell(),
						Title:       galleryText(c.Locale(), "switchIconRowTitle"),
						Description: galleryText(c.Locale(), "switchIconRowDescription"),
						Card:        true,
						Switch:      toggle.SwitchOptions{Label: galleryText(c.Locale(), "switchIconRowTitle"), Disabled: d.Disabled, ReduceMotion: d.Reduced},
					})
				})
			}})
		}})
	}
	return append(sections, documentSection{ID: "contract", Title: galleryText(s.locale, "switchContractTitle"), Body: func(c *ui.Context, width float32) {
		key := "switchContract"
		if index == 7 {
			key = "switchAutoContract"
		}
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(theme.FontBody).LineHeight(1.7)
	}})
}
func switchCatalogEntry(index int, id string) CatalogEntry {
	group, module := "基础控件", "开关"
	if index >= 7 {
		group, module = "工作台与场景", "设置开关"
	}
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 121 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: "docs/components/toggle.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.switchSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.switchSections(index) },
	}
}
