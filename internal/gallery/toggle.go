package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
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
	Values                           [5]*ui.Signal[bool]
	Disabled, Reduced, Fail, Unknown *ui.Signal[bool]
	cancelReply                      func()
	Field                            status.PreferenceField[bool]
	pending                          status.PreferenceRequest
	unacknowledged                   status.PreferenceRequest
	due                              time.Time
	outcome                          status.SaveState
	code, iconCode                   exampleCodeCache
}

type switchFamily struct {
	Forms, Previews [10]switchDemo
	Modules         [10]*switchDemo
}

func newSwitchDemo(index int, window string) switchDemo {
	values := [5]bool{true, false, true, true, true}
	d := switchDemo{
		Disabled: ui.NewSignal(false),
		Reduced:  ui.NewSignal(false),
		Fail:     ui.NewSignal(false),
		Unknown:  ui.NewSignal(false),
		Field: status.PreferenceField[bool]{
			Ref: status.PreferenceRef{Target: "demo-settings", Window: window, Scope: "memory", Source: "local-example"},
			ID:  "notifications", Known: true, StoredKnown: true,
		},
	}
	switch index {
	case 1:
		values = [5]bool{true, true, true, true, true}
	case 2, 3, 8, 9:
		values[0] = false
	}
	for i, v := range values {
		d.Values[i] = ui.NewSignal(v)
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
				d.stopReply()
				d.Field.Close()
				d.pending, d.unacknowledged = status.PreferenceRequest{}, status.PreferenceRequest{}
			}
		}
	}
	clear(f.Modules[:])
}

func (d *switchDemo) stopReply() {
	if d.cancelReply != nil {
		d.cancelReply()
		d.cancelReply = nil
	}
}

// A hidden example keeps its original request and deadline without running a timer.
func renderAutoSaveSwitch(d *switchDemo) {
	c := ui.Current()
	field := ui.NewSignal(&d.Field)
	var visible ui.Reader[bool]
	schedule := func() {
		d.stopReply()
		request := d.pending
		if request.Request == 0 || d.Field.Closed() || !visible.Peek() {
			return
		}
		d.cancelReply = c.After(max(0, d.due.Sub(c.Now())), func() {
			if request != d.pending || d.Field.Closed() {
				return
			}
			d.cancelReply = nil
			d.pending = status.PreferenceRequest{}
			if d.Field.Receive(request, d.outcome, galleryText(c.Locale(), "switchMockReceipt"), "") && d.outcome == status.SaveUnknown {
				// The write applied, but its acknowledgement was lost.
				d.unacknowledged = request
			}
			field.Notify()
		})
	}
	row := toggle.AutoSaveSwitch(&d.Field, toggle.AutoSaveSwitchOptions{
		FieldFunc: field.Get,
		TitleFunc: browserLabel("switchNotifications"), DescriptionFunc: browserLabel("switchAutoDescription"),
		Card: true, DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get,
		OnSave: func(change status.PreferenceChange) {
			d.pending = change.PreferenceRequest
			d.due = c.Now().Add(700 * time.Millisecond)
			d.outcome = status.Confirmed
			if d.Fail.Peek() {
				d.outcome = status.SaveFailed
			}
			if d.Unknown.Peek() {
				d.outcome = status.SaveUnknown
			}
			d.Fail.Set(false)
			d.Unknown.Set(false)
			schedule()
		},
		OnCheck: func(request status.PreferenceRequest) {
			if request.Request == 0 || request != d.unacknowledged {
				return
			}
			if d.Field.Receive(request, status.Confirmed, galleryText(c.Locale(), "switchMockChecked"), "") {
				d.unacknowledged = status.PreferenceRequest{}
			}
		},
	})
	inView, hidden := row.InView(ui.InViewOptions{}), c.WindowHidden()
	visible = ui.NewMemo(func() bool { return inView.Get() && !hidden.Get() })
	ui.Watch(visible.Get, func(shown, _ bool) {
		if shown {
			schedule()
			ui.OnCleanup(d.stopReply)
		}
	})
}

func switchLabelKey(index int) string {
	if index == 3 {
		return "switchDarkMode"
	}
	return "switchLabel"
}

func switchOptions(index int, d *switchDemo) toggle.SwitchOptions {
	o := toggle.SwitchOptions{DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get}
	switch index {
	case 2:
		o.OnIcon = icons.Check()
		o.OffIcon = icons.Minus()
		o.TrackIcon = true
	case 3:
		o.OnIcon = icons.Moon()
		o.OffIcon = icons.Sun()
	case 4:
		o.OnText = "On"
		o.OffText = "Off"
	case 5:
		o.OnIcon = icons.Smile()
		o.OffIcon = icons.Frown()
		o.TrackIcon = true
	}
	return o
}

var switchDemoColors = []string{"#2d74a8", "#7d51a0", "#327c55", "#ab6b1b", "#be4774"}

func renderSwitch(index int, d *switchDemo, preview bool) {
	c := ui.Current()
	o := switchOptions(index, d)
	o.LabelFunc = browserLabel(switchLabelKey(index))
	if index == 5 {
		o.OnTextFunc = browserLabel("switchHappy")
		o.OffTextFunc = browserLabel("switchSad")
	}
	switch index {
	case 1:
		ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
			for i, color := range switchDemoColors {
				colored := o
				colored.OnColor = style.Hex(color)
				colored.LabelFunc = browserLabel(fmt.Sprint("checkColor", i))
				toggle.Switch(d.Values[i], colored)
			}
		})
	case 2, 3, 5:
		toggle.Switch(d.Values[0], o)
	case 4:
		ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
			toggle.Switch(d.Values[0], o)
			o.LabelFunc = browserLabel("switchNumeric")
			o.OnText = "1"
			o.OffText = "0"

			toggle.Switch(d.Values[1], o)
		})
	case 7:
		if preview {
			// The bounded catalog specimen shows the same busy thumb; the full entry owns receipts.
			o.Busy = true
			toggle.SwitchRow(d.Values[0], toggle.SwitchRowOptions{TitleFunc: browserLabel("switchNotifications"), Switch: o})
		} else {
			renderAutoSaveSwitch(d)
		}
	default:
		row := toggle.SwitchRowOptions{TitleFunc: browserLabel("switchLabel"), Switch: o}
		switch index {
		case 6:
			row.TitleFunc = browserLabel("switchNotifications")
			row.DescriptionFunc = browserLabel("switchDescription")
		case 8:
			row.TitleFunc = browserLabel("switchAcrossDevices")
			row.DescriptionFunc = browserLabel("switchAcrossDescription")
			row.Card = true
		case 9:
			row.TitleFunc = browserLabel("switchRequired")
			row.ErrorFunc = func() string {
				if d.Values[0].Get() {
					return ""
				}
				return galleryText(c.Locale(), "switchRequiredError")
			}
		}
		toggle.SwitchRow(d.Values[0], row)
	}
}

func switchCode(index int, d *switchDemo, language string) string {
	key := switchCodeKey{index: index, language: language, disabled: d.Disabled.Get(), reduced: d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildSwitchCode(index, d, language))
}

func buildSwitchCode(index int, d *switchDemo, language string) string {
	var b strings.Builder
	if index == 7 {
		fmt.Fprintf(&b, `// Keep model.Preference as a signal holding the original *status.PreferenceField[bool].
// Initialize the field with its owner, ID and known value. Close it on window disposal.
toggle.AutoSaveSwitch(model.Preference.Peek(), toggle.AutoSaveSwitchOptions{
    FieldFunc: model.Preference.Get,
    Title: %q, Description: %q, Card: true,
    Disabled: %t, ReduceMotion: %t,
    OnSave: host.SavePreference,
    OnCheck: host.CheckPreference,
})
// On the original UI thread, reconcile the request without replaying the write.
// field.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)
// model.Preference.Notify()`, galleryText(language, "switchNotifications"), galleryText(language, "switchAutoDescription"), d.Disabled.Get(), d.Reduced.Get())
		return b.String()
	}
	b.WriteString("// Initialize each model.Values entry with ui.NewSignal on the window model.\n")
	o := switchOptions(index, d)
	o.Label = galleryText(language, switchLabelKey(index))
	if index == 5 {
		o.OnText = galleryText(language, "switchHappy")
		o.OffText = galleryText(language, "switchSad")
	}
	if index == 0 || index >= 6 {
		title, description, errorExpr := galleryText(language, "switchLabel"), "", "nil"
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
			fmt.Fprintf(&b, "validationError := func() string {\n    if model.Values[0].Get() { return \"\" }\n    return %q\n}\n", galleryText(language, "switchRequiredError"))
			errorExpr = "validationError"
		}
		fmt.Fprintf(&b, "toggle.SwitchRow(model.Values[0], toggle.SwitchRowOptions{\n    Title: %q, Description: %q, ErrorFunc: %s, Card: %t,\n    Switch: toggle.SwitchOptions{Disabled: %t, ReduceMotion: %t},\n})", title, description, errorExpr, index == 8, d.Disabled.Get(), d.Reduced.Get())
		return b.String()
	}
	write := func(i int, color string, opts toggle.SwitchOptions) {
		fmt.Fprintf(&b, "toggle.Switch(model.Values[%d], toggle.SwitchOptions{\n    Label: %q, OnText: %q, OffText: %q,\n    Disabled: %t, ReduceMotion: %t, TrackIcon: %t,\n", i, opts.Label, opts.OnText, opts.OffText, d.Disabled.Get(), d.Reduced.Get(), opts.TrackIcon)
		if color != "" {
			fmt.Fprintf(&b, "    OnColor: style.Hex(%q),\n", color)
		}
		if opts.OnIcon != nil || opts.OffIcon != nil {
			fmt.Fprintf(&b, "    OnIcon: %s, OffIcon: %s,\n", iconSource(opts.OnIcon), iconSource(opts.OffIcon))
		}
		b.WriteString("})\n")
	}
	if index == 1 {
		b.WriteString("ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {\n")
		for i, color := range switchDemoColors {
			o.Label = galleryText(language, fmt.Sprint("checkColor", i))
			write(i, color, o)
		}
		b.WriteString("})")
	} else if index == 4 {
		b.WriteString("ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {\n")
		write(0, "", o)
		o.Label = galleryText(language, "switchNumeric")
		o.OnText = "1"
		o.OffText = "0"
		write(1, "", o)
		b.WriteString("})")
	} else {
		write(0, "", o)
	}
	return b.String()
}

func switchIconCode(d *switchDemo, language string) string {
	key := switchCodeKey{index: 3, language: language, disabled: d.Disabled.Get(), reduced: d.Reduced.Get()}
	if d.iconCode.matches(key) {
		return d.iconCode.text
	}
	return d.iconCode.store(key, fmt.Sprintf(`// Initialize each model.Values entry with ui.NewSignal on the window model.
toggle.SwitchRow(model.Values[1], toggle.SwitchRowOptions{
    Icon: icons.Bell(),
    Title: %q,
    Description: %q,
    Card: true,
    Switch: toggle.SwitchOptions{Disabled: %t, ReduceMotion: %t},
})`, galleryText(language, "switchIconRowTitle"), galleryText(language, "switchIconRowDescription"), d.Disabled.Get(), d.Reduced.Get()))
}

func (s *State) switchDetail(index int) documentDetail {
	d := &s.Switches.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Switches.Modules[index]
		if *slot == nil {
			value := newSwitchDemo(index, "switch-module")
			*slot = &value
		}
		d = *slot
	}
	stages := []documentStage{{
		ID:    "usage",
		Title: galleryText(s.locale, "switchUsage"),
		Preview: func(_ float32) {
			col := ui.Column().Style(style.MaxWidth(480), style.MinWidth(0))
			if index == 0 || index >= 6 {
				col.Style(style.Width(style.Fill))
			}
			col.Children(func() { renderSwitch(index, d, false) })
		},
		Settings: func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: browserLabel("switchDisable")})
				checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: browserLabel("switchReduced")})
				if index == 7 {
					checkbox.Checkbox(d.Fail, checkbox.Options{LabelFunc: browserLabel("switchSimulateFailure")})
					checkbox.Checkbox(d.Unknown, checkbox.Options{LabelFunc: browserLabel("switchSimulateUnknown")})
				}
			})
		},
	}}
	if index == 3 {
		stages = append(stages, documentStage{
			ID:    "icon-row",
			Title: galleryText(s.locale, "switchIconSectionTitle"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(480), style.MinWidth(0)).Children(func() {
					toggle.SwitchRow(d.Values[1], toggle.SwitchRowOptions{
						Icon:            icons.Bell(),
						TitleFunc:       browserLabel("switchIconRowTitle"),
						DescriptionFunc: browserLabel("switchIconRowDescription"),
						Card:            true,
						Switch:          toggle.SwitchOptions{LabelFunc: browserLabel("switchIconRowTitle"), DisabledFunc: d.Disabled.Get, ReduceMotionFunc: d.Reduced.Get},
					})
				})
			},
		})
	}
	detail := documentDetail{Stages: stages}
	if !s.Browser.ModuleStageOnly {
		detail.BuildCode = func() string {
			code := switchCode(index, d, s.locale)
			if index != 3 {
				return code
			}
			iconSnippet := strings.TrimPrefix(switchIconCode(d, s.locale), "// Initialize each model.Values entry with ui.NewSignal on the window model.\n")
			return "// State icon switch\n" + strings.TrimRight(code, "\n") + "\n\n// Icon switch row\n" + iconSnippet
		}
	}
	return detail
}

func switchCatalogEntry(index int, id string) CatalogEntry {
	group, module := "基础控件", "开关"
	if index >= 7 {
		group, module = "工作台与场景", "设置开关"
	}
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{Index: 121 + index, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: group, NavigationModule: module, Category: "输入与选择", Topic: "toggle", Guide: "toggle", sourceFile: "toggle.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.switchDetail(index), d.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.switchDetail(index) },
	}
}
