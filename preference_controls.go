package mila

import (
	"github.com/egoist/mygo/ui"
)

type PreferencePageOptions struct {
	Width           float32
	Change          func(PreferenceChange)
	Action          func(string)
	Connection      func(SettingsConnectionChange)
	CheckConnection func(SettingsConnectionChange)
	// Locate runs synchronously for a current-build field or semantic group.
	// Target.Page is empty: the containing host supplies its original page ID.
	// enabled includes disabled ancestors, not visibility. Reveal the target and
	// gate on the active page before calling SettingsLocation.Arrive. Never retain
	// the supplied Element or schedule focus from a hidden/inactive page.
	Locate func(target SettingsTarget, element ui.Element, enabled bool)
}

func settingsCoreAction(c *ui.Context, label string, fn func()) {
	StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet, Size: Small, Disabled: fn == nil}).OnClick(func() {
		if fn != nil {
			fn()
		}
	})
}

func settingsCoreIntent(o PreferencePageOptions, id string) func() {
	if o.Action == nil {
		return nil
	}
	return func() { o.Action(id) }
}

func settingsCoreSend[T comparable](f *PreferenceField[T], o PreferencePageOptions) {
	if o.Change != nil && f.Known && !f.ReadOnly && f.State != SaveUnknown {
		o.Change(f.Begin("save"))
	}
}

func settingsCoreFeedback[T comparable](c *ui.Context, f *PreferenceField[T], o PreferencePageOptions) {
	if f.Known && f.StoredKnown && f.State == Unchanged && f.Detail == "" && f.Applied == "" {
		return
	}
	detail := f.Detail
	if !f.Known {
		detail = "尚未读取"
	} else if !f.StoredKnown {
		if detail != "" {
			detail += " · "
		}
		detail += "已保存值尚未确认"
	}
	if f.Applied != "" {
		if detail != "" {
			detail += " · "
		}
		detail += f.Applied
	}
	SaveFeedback(c, f.State, detail)

	if f.State == SaveFailed {
		settingsCoreAction(c, "重试此项", func() { settingsCoreSend(f, o) })
	}
	if f.State == SaveUnknown {
		settingsCoreAction(c, "核对此项原请求", settingsCoreIntent(o, "check:"+f.ID))
	}
}

func settingsCoreSelect(c *ui.Context, label string, f *PreferenceField[string], choices []string, o PreferencePageOptions) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	ui.Column(c).Gap(SpaceInline).Children(func() {
		SettingRow(c, FieldOptions{Label: label, Stacked: o.Width < 640}, func() ui.Element {
			input := StyleInput(c, ui.Select(c, &f.Value, choices)).Disabled(!f.Known || f.ReadOnly || f.State == SaveUnknown).OnChange(func() { f.Edit(f.Value); settingsCoreSend(f, o) })
			return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, input)
		})
		settingsCoreFeedback(c, f, o)
	})
}

func settingsCoreBool(c *ui.Context, label string, f *PreferenceField[bool], o PreferencePageOptions) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	ui.Column(c).Gap(SpaceInline).Children(func() {
		SettingRow(c, FieldOptions{Label: label, Stacked: o.Width < 640}, func() ui.Element {
			if !f.Known {
				status := ui.Text(c, "未知 · 尚未读取").Role(ui.RoleStatus)
				if o.Locate != nil && f.ID != "" {
					o.Locate(SettingsTarget{Field: f.ID}, status, false)
				}
				return status
			}
			input := ui.Switch(c, &f.Value).Disabled(!f.Known || f.ReadOnly || f.State == SaveUnknown).OnChange(func() { f.Edit(f.Value); settingsCoreSend(f, o) })
			return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, input)
		})
		settingsCoreFeedback(c, f, o)
	})
}

func settingsCoreText(c *ui.Context, label string, f *PreferenceField[string], o PreferencePageOptions, validate func(string) string, body bool) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	ui.Column(c).Gap(SpaceInline).Children(func() {
		err := ""
		if validate != nil {
			err = validate(f.Value)
		}
		SettingRow(c, FieldOptions{Label: label, Help: "短文本离开字段或按 Enter 保存；正文使用下方结束编辑。", Error: err, Stacked: o.Width < 640, FullWidth: body}, func() ui.Element {
			before := f.Value
			var in ui.Element
			if body {
				in = StyleInput(c, ui.TextArea(c, &f.Value)).Height(120)
			} else {
				in = StyleInput(c, ui.TextInput(c, &f.Value))
			}
			in.Disabled(!f.Known || f.ReadOnly).Bind(&f.editor)
			// Native binding updates Value before the input notices are read.
			// A repeated build of the same notice cannot increment the draft twice.
			if in.Changed() && before != f.Value {
				f.Edit(f.Value)
			}
			if !body && in.FocusLeft() && !in.IsDisabled() && !in.Composing() {
				settingsCoreEndText(f, o, validate)
			}
			if !body {
				in.OnSubmit(func() {
					settingsCoreEndText(f, o, validate)
				})
			}
			return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, in)
		})
		if body {
			settingsCoreAction(c, "结束编辑 · "+label, func() {
				settingsCoreEndText(f, o, validate)
			})
		}
		settingsCoreFeedback(c, f, o)
	})
}

// End editing consumes a native notice or explicit action, never an idle build.
func settingsCoreEndText(f *PreferenceField[string], o PreferencePageOptions, validate func(string) string) {
	if f.State == Unsaved && f.Known && !f.ReadOnly && (validate == nil || validate(f.Value) == "") {
		settingsCoreSend(f, o)
	}
}
