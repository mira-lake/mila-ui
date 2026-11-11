package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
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
	Field                            mila.PreferenceField[bool]
	pending                          mila.PreferenceRequest
	due                              time.Time
	outcome                          mila.SaveState
	code                             exampleCodeCache[switchCodeKey]
}
type switchFamily struct{ Forms, Previews [10]switchDemo }

func newSwitchFamily() switchFamily {
	var f switchFamily
	for i := range f.Forms {
		d := switchDemo{Values: [5]bool{true, false, true, true, true}, Field: mila.PreferenceField[bool]{
			Ref: mila.PreferenceRef{Target: "demo-settings", Window: "switch-gallery", Scope: "memory", Source: "local-example"}, ID: "notifications", Known: true, StoredKnown: true,
		}}
		if i == 1 {
			d.Values = [5]bool{true, true, true, true, true}
		}
		if i == 2 || i == 3 || i == 8 || i == 9 {
			d.Values[0] = false
		}
		f.Forms[i] = d
		d.Field.Ref.Window = "switch-preview"
		f.Previews[i] = d
	}
	return f
}
func (f *switchFamily) close() {
	for i := range f.Forms {
		f.Forms[i].Field.Close()
		f.Previews[i].Field.Close()
		f.Forms[i].pending = mila.PreferenceRequest{}
		f.Previews[i].pending = mila.PreferenceRequest{}
	}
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
	d.Field.Receive(d.pending, d.outcome, galleryText(c.Locale(), "switchMockReceipt"), "")
	d.pending = mila.PreferenceRequest{}
}
func switchAutoOptions(d *switchDemo, c *ui.Context) mila.AutoSaveSwitchOptions {
	checkedDetail := galleryText(c.Locale(), "switchMockChecked")
	return mila.AutoSaveSwitchOptions{Title: galleryText(c.Locale(), "switchNotifications"), Description: galleryText(c.Locale(), "switchAutoDescription"), Card: true, Disabled: d.Disabled, ReduceMotion: d.Reduced,
		OnSave: func(change mila.PreferenceChange) {
			d.pending = change.PreferenceRequest
			d.due = time.Time{}
			d.outcome = mila.Confirmed
			if d.Fail {
				d.outcome = mila.SaveFailed
			}
			if d.Unknown {
				d.outcome = mila.SaveUnknown
			}
		},
		OnCheck: func(request mila.PreferenceRequest) {
			// The mock host verifies its original request in memory; no write is replayed.
			d.Field.Receive(request, mila.Confirmed, checkedDetail, "")
		},
	}
}

func switchOptions(index int, d *switchDemo, language string) mila.SwitchOptions {
	o := mila.SwitchOptions{Label: galleryText(language, "switchLabel"), Disabled: d.Disabled, ReduceMotion: d.Reduced}
	switch index {
	case 2:
		o.OnIcon = icons.Check()
		o.OffIcon = icons.Check()
		o.TrackIcon = true
	case 3:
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
		ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {
			for i, color := range checkboxDemoColors {
				c.Key(i)
				colored := o
				colored.OnColor = ui.Hex(color)
				colored.Label = galleryText(c.Locale(), fmt.Sprint("checkColor", i))
				mila.Switch(c, &d.Values[i], colored)
			}
		})
	case 2, 3, 5:
		mila.Switch(c, &d.Values[0], o)
	case 4:
		ui.Column(c).Gap(mila.SpaceControl).Children(func() {
			c.Key("word")
			mila.Switch(c, &d.Values[0], o)
			o.Label = galleryText(c.Locale(), "switchNumeric")
			o.OnText = "1"
			o.OffText = "0"
			c.Key("number")
			mila.Switch(c, &d.Values[1], o)
		})
	case 7:
		d.advance(c)
		if preview {
			// The bounded catalog specimen shows the same busy thumb; the full entry owns receipts.
			o.Busy = true
			mila.SwitchRow(c, &d.Values[0], mila.SwitchRowOptions{Title: galleryText(c.Locale(), "switchNotifications"), Switch: o})
		} else {
			mila.AutoSaveSwitch(c, &d.Field, switchAutoOptions(d, c))
		}
	default:
		row := mila.SwitchRowOptions{Title: galleryText(c.Locale(), "switchLabel"), Switch: o}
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
		mila.SwitchRow(c, &d.Values[0], row)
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
		fmt.Fprintf(&b, "mila.AutoSaveSwitch(c, &model.Preference, mila.AutoSaveSwitchOptions{\n    Title: %q, Description: %q, Card: true,\n    Disabled: %t, ReduceMotion: %t,\n    OnSave: host.SavePreference, // persist change.Value for change.PreferenceRequest\n    OnCheck: host.CheckPreference, // reconcile the original request; do not replay\n})\n// On the original Window.Update after the host replies:\n// model.Preference.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)\n// The gallery host simulates a 700 ms in-memory reply; no real setting is written.", galleryText(language, "switchNotifications"), galleryText(language, "switchAutoDescription"), d.Disabled, d.Reduced)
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
		fmt.Fprintf(&b, "mila.SwitchRow(c, &model.Values[0], mila.SwitchRowOptions{\n    Title: %q, Description: %q, Error: %s, Card: %t,\n    Switch: mila.SwitchOptions{Disabled: %t, ReduceMotion: %t},\n})", title, description, errorExpr, index == 8, d.Disabled, d.Reduced)
		return b.String()
	}
	write := func(i int, color, onIcon, offIcon string, opts mila.SwitchOptions) {
		fmt.Fprintf(&b, "c.Key(%d)\nmila.Switch(c, &model.Values[%d], mila.SwitchOptions{\n    Label: %q, OnText: %q, OffText: %q,\n    Disabled: %t, ReduceMotion: %t, TrackIcon: %t,\n", i, i, opts.Label, opts.OnText, opts.OffText, opts.Disabled, opts.ReduceMotion, opts.TrackIcon)
		if color != "" {
			fmt.Fprintf(&b, "    OnColor: ui.Hex(%q),\n", color)
		}
		if onIcon != "" {
			fmt.Fprintf(&b, "    OnIcon: icons.%s(), OffIcon: icons.%s(),\n", onIcon, offIcon)
		}
		b.WriteString("})\n")
	}
	if index == 1 {
		b.WriteString("ui.Row(c).Wrap().Gap(mila.SpaceControl).Children(func() {\n")
		for i, color := range checkboxDemoColors {
			o.Label = galleryText(language, fmt.Sprint("checkColor", i))
			write(i, color, "", "", o)
		}
		b.WriteString("})")
	} else if index == 4 {
		b.WriteString("ui.Column(c).Gap(mila.SpaceControl).Children(func() {\n")
		write(0, "", "", "", o)
		o.Label = galleryText(language, "switchNumeric")
		o.OnText = "1"
		o.OffText = "0"
		write(1, "", "", "", o)
		b.WriteString("})")
	} else {
		onIcon, offIcon := "Check", "Check"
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
func (s *State) switchSections(index int) []documentSection {
	d := &s.Switches.Forms[index]
	return []documentSection{
		{ID: "usage", Title: galleryText(s.locale, "switchUsage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "switchUsage"), Code: switchCode(index, d, c.Locale()), Preview: func() {
				ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderSwitch(c, index, d, false) })
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					mila.Checkbox(c, &d.Disabled, mila.CheckboxOptions{Label: galleryText(c.Locale(), "switchDisable")})
					mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: galleryText(c.Locale(), "switchReduced")})
					if index == 7 {
						mila.Checkbox(c, &d.Fail, mila.CheckboxOptions{Label: galleryText(c.Locale(), "switchSimulateFailure")})
						mila.Checkbox(c, &d.Unknown, mila.CheckboxOptions{Label: galleryText(c.Locale(), "switchSimulateUnknown")})
					}
				})
			}})
		}},
		{ID: "contract", Title: galleryText(s.locale, "switchContractTitle"), Body: func(c *ui.Context, width float32) {
			key := "switchContract"
			if index == 7 {
				key = "switchAutoContract"
			}
			ui.Text(c, galleryText(c.Locale(), key)).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}
func switchCatalogEntry(index int, id string) CatalogEntry {
	group, module := "基础控件", "开关"
	if index >= 7 {
		group, module = "场景组合", "设置开关"
	}
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 121 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Doc: "docs/switch.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.switchSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.switchSections(index) },
	}
}
