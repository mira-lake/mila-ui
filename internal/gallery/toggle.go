package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

var switchIDs = []string{"switch", "switch-color", "switch-icon", "switch-icon-state", "switch-text", "switch-text-icon", "switch-description", "switch-autosave", "switch-card", "switch-error"}
var switchCodes = []string{"Switch-01", "Switch-02", "Switch-03", "Switch-04", "Switch-05", "Switch-06", "Switch-07", "SettingSwitch-01", "SettingSwitch-02", "SettingSwitch-03"}

func switchIndex(id string) int { return stringIndex(switchIDs, id) }

type switchDemo struct {
	Values                           [5]*ui.Signal[bool]
	Disabled, Reduced, Fail, Unknown *ui.Signal[bool]
	cancelReply                      func()
	Field                            settings.PreferenceField[bool]
	pending                          settings.PreferenceRequest
	unacknowledged                   settings.PreferenceRequest
	due                              time.Time
	outcome                          status.SaveState
}

type switchFamily struct {
	initialized     bool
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
		Field: settings.PreferenceField[bool]{
			Ref: settings.PreferenceRef{Target: "demo-settings", Window: window, Scope: "memory", Source: "local-example"},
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

func (f *switchFamily) ensure() *switchFamily {
	if f.initialized {
		return f
	}
	for i := range f.Forms {
		f.Forms[i] = newSwitchDemo(i, "switch-gallery")
		f.Previews[i] = newSwitchDemo(i, "switch-preview")
	}
	f.initialized = true
	return f
}

func (f *switchFamily) close() {
	if !f.initialized {
		return
	}
	for i := range f.Forms {
		for _, d := range []*switchDemo{&f.Forms[i], &f.Previews[i], f.Modules[i]} {
			if d != nil {
				d.stopReply()
				d.Field.Close()
				d.pending, d.unacknowledged = settings.PreferenceRequest{}, settings.PreferenceRequest{}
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
	var gate *overlay.AvailabilityGate
	schedule := func() {
		d.stopReply()
		request := d.pending
		if request.Request == 0 || d.Field.Closed() || !stageVisible(gate.Peek()) {
			return
		}
		d.cancelReply = c.After(max(0, d.due.Sub(c.Now())), func() {
			if request != d.pending || d.Field.Closed() {
				return
			}
			d.cancelReply = nil
			d.pending = settings.PreferenceRequest{}
			if d.Field.Receive(request, d.outcome, galleryText(c.Locale(), "switchMockReceipt"), "") && d.outcome == status.SaveUnknown {
				// The write applied, but its acknowledgement was lost.
				d.unacknowledged = request
			}
		})
	}
	var row ui.Element
	galleryWithReduced(d.Reduced, func() {
		row = settings.AutoSaveSwitch(&d.Field, settings.AutoSaveSwitchOptions{
			Title: browserLabel("switchNotifications"), Description: browserLabel("switchAutoDescription"),
			Card: true,
			OnSave: func(change settings.PreferenceChange) {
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
			OnCheck: func(request settings.PreferenceRequest) {
				if request.Request == 0 || request != d.unacknowledged {
					return
				}
				if d.Field.Receive(request, status.Confirmed, galleryText(c.Locale(), "switchMockChecked"), "") {
					d.unacknowledged = settings.PreferenceRequest{}
				}
			},
		}).Disabled(d.Disabled.Get)
	}, style.Width(style.Fill), style.MinWidth(0))
	gate = overlay.TrackAvailability(row, nil, nil)
	ui.Watch(func() bool { return stageVisible(gate.Get()) }, func(shown, _ bool) {
		if shown {
			schedule()
			ui.OnCleanup(d.stopReply)
		}
	})
}

func switchLabelKey(index int) string {
	switch index {
	case 3:
		return "switchDarkMode"
	case 5:
		return "switchHappyMood"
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
		o.OnText = browserLabel("switchTrackOn")
		o.OffText = browserLabel("switchTrackOff")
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

// Match the desktop document stage's inner minimum height (180 - 2*36) so
// dynamic saving and validation feedback grow downward without shifting the
// first row.
const settingSwitchStageMinHeight float32 = 108

// Keep space for the card, a wrapped receipt and one recovery action.
// Neither the busy animation nor a new save changes the measure.
func reserveAutoSaveFeedback(col ui.Element, width func() float32, maxWidth float32) {
	c := ui.Current()
	tokens := theme.TokensOf()
	type metrics struct {
		width, body, caption float32
		font, locale         string
	}
	layout := ui.NewMemo(func() metrics {
		t := tokens.Get()
		font := t.Typography.UIFont
		if t.Native != nil && t.Native.Font != "" {
			font = t.Native.Font
		}
		return metrics{min(width(), maxWidth), t.Typography.Body, t.Typography.Caption, font, c.Locale()}
	})
	col.Style(style.MinHeight(func() float32 {
		m := layout.Get()
		w := m.width
		if w <= 0 {
			return settingSwitchStageMinHeight
		}
		// Match SwitchRow's bordered card, plain track and padded label column.
		const trackWidth, labelPaddingY = 44, 7
		const inset = theme.SpaceControl + theme.BorderWidthBase
		labelWidth := max(1, w-2*inset-theme.SpaceSection-trackWidth)
		title := style.Of(style.Font(m.font), style.FontSize(m.body), style.FontWeight(style.Medium), style.LineHeight(1.5))
		caption := style.Of(style.Font(m.font), style.FontSize(m.caption))
		help := style.Of(caption, style.LineHeight(theme.LineHeightBody))
		card := 2*(inset+labelPaddingY) + theme.SpaceMicro +
			c.ShapeText(galleryText(m.locale, "switchNotifications"), title, labelWidth).Height +
			c.ShapeText(galleryText(m.locale, "switchAutoDescription"), help, labelWidth).Height
		var state, detail float32
		for _, key := range []string{"saveSaving", "saveConfirmed", "saveFailed", "saveUnknown"} {
			state = max(state, c.ShapeText(i18n.TextFor(m.locale, key, nil), caption, w).Height)
		}
		// A retained receipt keeps the language of the original response.
		receipt := style.Of(caption, style.LineHeight(1.55))
		for _, language := range galleryCatalog.Languages() {
			for _, key := range []string{"switchMockReceipt", "switchMockChecked"} {
				detail = max(detail, c.ShapeText(galleryText(language, key), receipt, w).Height)
			}
		}
		height := card + 2*theme.SpaceControl + state + theme.SpaceMicro + detail + theme.ControlHeightSmall
		return float32(math.Ceil(float64(height)))
	}))
}

func (s *State) switchDetail(index int) documentDetail {
	s.Switches.ensure()
	d := &s.Switches.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Switches.Modules[index]
		if *slot == nil {
			value := newSwitchDemo(index, "switch-module")
			*slot = &value
		}
		d = *slot
	}
	autoSaveDetail := index == 7 && !s.Browser.ModuleStageOnly
	stages := []documentStage{{
		ID:          "usage",
		Title:       galleryText(s.locale, "switchUsage"),
		DirectStage: autoSaveDetail,
		Preview: func(width float32) {
			maxWidth := float32(480)
			if index == 0 {
				maxWidth = 320
			}
			col := ui.Column().Style(style.MaxWidth(maxWidth), style.MinWidth(0))
			if index == 0 || index >= 6 {
				col.Style(style.Width(style.Fill))
			}
			if autoSaveDetail {
				col.Style(style.AlignSelf(style.Center), style.MarginTop(theme.SpacePanel))
				reserveAutoSaveFeedback(col, s.previewWidth(width), maxWidth)
			} else if index == 7 || index == 9 {
				col.Style(style.MinHeight(settingSwitchStageMinHeight), style.Justify(style.Start))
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
		detail.Code = compiledExample(switchCodes[index])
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
		sections: func(s *State) documentDetail { return s.switchDetail(index) },
	}
}
