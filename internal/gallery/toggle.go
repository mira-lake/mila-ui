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
	"github.com/mira-lake/mila-ui/ui/prop"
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
		})
	}
	var row ui.Element
	galleryWithReduced(d.Reduced, func() {
		row = toggle.AutoSaveSwitch(&d.Field, toggle.AutoSaveSwitchOptions{
			Title: browserLabel("switchNotifications"), Description: browserLabel("switchAutoDescription"),
			Card: true,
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
		}).Disabled(d.Disabled.Get)
	}, style.Width(style.Fill), style.MinWidth(0))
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

func switchOptions(index int) toggle.SwitchOptions {
	var o toggle.SwitchOptions
	switch index {
	case 2:
		o.OnIcon = icons.Check
		o.OffIcon = icons.Minus
		o.TrackIcon = true
	case 3:
		o.OnIcon = icons.Moon
		o.OffIcon = icons.Sun
	case 4:
		o.OnText = prop.Str("On")
		o.OffText = prop.Str("Off")
	case 5:
		o.OnIcon = icons.Smile
		o.OffIcon = icons.Frown
		o.TrackIcon = true
	}
	return o
}

var switchDemoColors = []string{"#2d74a8", "#7d51a0", "#327c55", "#ab6b1b", "#be4774"}

func renderSwitch(index int, d *switchDemo, preview bool) {
	c := ui.Current()
	o := switchOptions(index)
	o.Label = browserLabel(switchLabelKey(index))
	if index == 5 {
		o.OnText = browserLabel("switchHappy")
		o.OffText = browserLabel("switchSad")
	}
	switch index {
	case 1:
		galleryWithReduced(d.Reduced, func() {
			ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {
				for i, color := range switchDemoColors {
					hex := color
					colored := o
					colored.OnColor = func() style.Color { return style.Hex(hex) }
					colored.Label = browserLabel(fmt.Sprint("checkColor", i))
					toggle.Switch(d.Values[i], colored).Disabled(d.Disabled.Get)
				}
			})
		})
	case 2, 3, 5:
		galleryWithReduced(d.Reduced, func() {
			toggle.Switch(d.Values[0], o).Disabled(d.Disabled.Get)
		})
	case 4:
		galleryWithReduced(d.Reduced, func() {
			ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {
				toggle.Switch(d.Values[0], o).Disabled(d.Disabled.Get)
				o.Label = browserLabel("switchNumeric")
				o.OnText = prop.Str("1")
				o.OffText = prop.Str("0")
				toggle.Switch(d.Values[1], o).Disabled(d.Disabled.Get)
			})
		})
	case 7:
		if preview {
			// The bounded catalog specimen shows the same busy thumb; the full entry owns receipts.
			o.Busy = prop.True
			galleryWithReduced(d.Reduced, func() {
				toggle.SwitchRow(d.Values[0], toggle.SwitchRowOptions{Title: browserLabel("switchNotifications"), Switch: o}).Disabled(d.Disabled.Get)
			}, style.Width(style.Fill), style.MinWidth(0))
		} else {
			renderAutoSaveSwitch(d)
		}
	default:
		row := toggle.SwitchRowOptions{Title: browserLabel("switchLabel"), Switch: o}
		switch index {
		case 6:
			row.Title = browserLabel("switchNotifications")
			row.Description = browserLabel("switchDescription")
		case 8:
			row.Title = browserLabel("switchAcrossDevices")
			row.Description = browserLabel("switchAcrossDescription")
			row.Card = true
		case 9:
			row.Title = browserLabel("switchRequired")
			row.Error = func() string {
				if d.Values[0].Get() {
					return ""
				}
				return galleryText(c.Locale(), "switchRequiredError")
			}
		}
		galleryWithReduced(d.Reduced, func() {
			toggle.SwitchRow(d.Values[0], row).Disabled(d.Disabled.Get)
		}, style.Width(style.Fill), style.MinWidth(0))
	}
}

func switchCode(index int, d *switchDemo, language string) string {
	key := switchCodeKey{index: index, language: language, disabled: d.Disabled.Get(), reduced: d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildSwitchCode(index, d, language))
}

func wrapSwitchReduced(code string, reduced bool) string {
	if !reduced {
		return code
	}
	return "theme.WithReducedMotion(ui.NewSignal(true), func() {\n" + code + "\n})"
}

func buildSwitchCode(index int, d *switchDemo, language string) string {
	disabled := d.Disabled.Get()
	reduced := d.Reduced.Get()
	var b strings.Builder
	if index == 7 {
		fmt.Fprintf(&b, `// Initialize model.Preference (status.PreferenceField[bool]) with its owner, ID and known value. Close it on window disposal.
toggle.AutoSaveSwitch(&model.Preference, toggle.AutoSaveSwitchOptions{
    Title: prop.Str(%q), Description: prop.Str(%q), Card: true,
    OnSave: host.SavePreference,
    OnCheck: host.CheckPreference,
}).Disabled(%t)
// On the original UI thread, reconcile the request without replaying the write.
// model.Preference.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)`, galleryText(language, "switchNotifications"), galleryText(language, "switchAutoDescription"), disabled)
		return wrapSwitchReduced(b.String(), reduced)
	}
	b.WriteString("// Initialize each model.Values entry with ui.NewSignal on the window model.\n")
	o := switchOptions(index)
	label := galleryText(language, switchLabelKey(index))
	onText, offText := prop.ReadText(o.OnText), prop.ReadText(o.OffText)
	if index == 5 {
		onText = galleryText(language, "switchHappy")
		offText = galleryText(language, "switchSad")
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
		fmt.Fprintf(&b, "toggle.SwitchRow(model.Values[0], toggle.SwitchRowOptions{\n    Title: prop.Str(%q), Description: prop.Str(%q), Error: %s, Card: %t,\n}).Disabled(%t)", title, description, errorExpr, index == 8, disabled)
		return wrapSwitchReduced(b.String(), reduced)
	}
	write := func(i int, color, lbl, onStr, offStr string, opts toggle.SwitchOptions) {
		fmt.Fprintf(&b, "toggle.Switch(model.Values[%d], toggle.SwitchOptions{\n    Label: prop.Str(%q), OnText: prop.Str(%q), OffText: prop.Str(%q),\n    TrackIcon: %t,\n", i, lbl, onStr, offStr, opts.TrackIcon)
		if color != "" {
			fmt.Fprintf(&b, "    OnColor: func() style.Color { return style.Hex(%q) },\n", color)
		}
		if opts.OnIcon != nil || opts.OffIcon != nil {
			fmt.Fprintf(&b, "    OnIcon: %s, OffIcon: %s,\n", iconFnSource(opts.OnIcon), iconFnSource(opts.OffIcon))
		}
		fmt.Fprintf(&b, "}).Disabled(%t)\n", disabled)
	}
	if index == 1 {
		b.WriteString("ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl)).Children(func() {\n")
		for i, color := range switchDemoColors {
			write(i, color, galleryText(language, fmt.Sprint("checkColor", i)), onText, offText, o)
		}
		b.WriteString("})")
	} else if index == 4 {
		b.WriteString("ui.Column().Style(style.Gap(theme.SpaceControl)).Children(func() {\n")
		write(0, "", label, onText, offText, o)
		write(1, "", galleryText(language, "switchNumeric"), "1", "0", o)
		b.WriteString("})")
	} else {
		write(0, "", label, onText, offText, o)
	}
	return wrapSwitchReduced(b.String(), reduced)
}

func switchIconCode(d *switchDemo, language string) string {
	key := switchCodeKey{index: 3, language: language, disabled: d.Disabled.Get(), reduced: d.Reduced.Get()}
	if d.iconCode.matches(key) {
		return d.iconCode.text
	}
	code := fmt.Sprintf(`// Initialize each model.Values entry with ui.NewSignal on the window model.
toggle.SwitchRow(model.Values[1], toggle.SwitchRowOptions{
    Icon: icons.Bell,
    Title: prop.Str(%q),
    Description: prop.Str(%q),
    Card: true,
}).Disabled(%t)`, galleryText(language, "switchIconRowTitle"), galleryText(language, "switchIconRowDescription"), key.disabled)
	return d.iconCode.store(key, wrapSwitchReduced(code, key.reduced))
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
				checkbox.Checkbox(d.Disabled, checkbox.Options{Label: browserLabel("switchDisable")})
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: browserLabel("switchReduced")})
				if index == 7 {
					checkbox.Checkbox(d.Fail, checkbox.Options{Label: browserLabel("switchSimulateFailure")})
					checkbox.Checkbox(d.Unknown, checkbox.Options{Label: browserLabel("switchSimulateUnknown")})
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
					galleryWithReduced(d.Reduced, func() {
						toggle.SwitchRow(d.Values[1], toggle.SwitchRowOptions{
							Icon:        icons.Bell,
							Title:       browserLabel("switchIconRowTitle"),
							Description: browserLabel("switchIconRowDescription"),
							Card:        true,
							Switch:      toggle.SwitchOptions{Label: browserLabel("switchIconRowTitle")},
						}).Disabled(d.Disabled.Get)
					}, style.Width(style.Fill), style.MinWidth(0))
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
