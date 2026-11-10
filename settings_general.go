package mila

import (
	"github.com/egoist/mygo/ui"
)

// PreferenceRef is the original preference owner and window incarnation. Scope
// describes storage, not the session which happened to open settings.
type PreferenceRef struct{ Target, Window, Scope, Source string }

// PreferenceRequest is a detached operation identity. Never log secret payloads.
type PreferenceRequest struct {
	Ref              PreferenceRef
	Field, Operation string
	Version, Request uint64
}

// PreferenceChange is an intent only; the host owns I/O and actual adoption.
type PreferenceChange struct {
	PreferenceRequest
	Value any
}

// PreferenceField retains one field's draft and receipts. Initialize once from
// the responsible host, outside rendering. Unknown is not a default value.
type PreferenceField[T comparable] struct {
	closed          bool
	Ref             PreferenceRef
	ID              string
	Value           T
	Stored          T
	StoredKnown     bool
	StoredVersion   uint64
	Known, ReadOnly bool
	Version         uint64
	State           SaveState
	Detail, Applied string
	request         uint64
	secretEpoch     uint64
	editor          ui.Handle
	pending         PreferenceRequest
	pendingValue    T
}

// Edit invalidates older receipts, including when the user returns to an old value.
func (f *PreferenceField[T]) Edit(v T) {
	if f.closed {
		return
	}
	uncertain := f.State == SaveUnknown
	f.Value = v
	f.Version++
	f.State = Unsaved
	if uncertain {
		f.State = SaveUnknown
	}
}

// Begin captures this exact draft version; unknown results must be reconciled by
// the host with this original token rather than automatically dispatched again.
func (f *PreferenceField[T]) Begin(op string) PreferenceChange {
	if f.closed || f.State == SaveUnknown {
		return PreferenceChange{}
	}
	f.request++
	f.pending = PreferenceRequest{f.Ref, f.ID, op, f.Version, f.request}
	f.pendingValue = f.Value
	f.State = Saving
	return PreferenceChange{f.pending, f.Value}
}

// Receive runs on the original Window.Update. A newer edit or different owner
// cannot be marked saved. Applied is independent evidence supplied by the host.
func (f *PreferenceField[T]) Receive(r PreferenceRequest, state SaveState, detail, applied string) bool {
	if f.closed || r != f.pending || r.Ref != f.Ref || r.Field != f.ID || r.Request == 0 {
		return false
	}
	if state != Confirmed && state != SaveFailed && state != SaveUnknown {
		return false
	}
	current := r.Version == f.Version
	f.State, f.Detail, f.Applied = state, detail, applied
	if state == Confirmed {
		f.StoredKnown = true
		f.StoredVersion = r.Version
		if _, secret := any(f.pendingValue).(SecretEdit); secret {
			if current {
				f.Value = any(SecretEdit{}).(T)
				f.secretEpoch++
			}
		} else {
			f.Stored = f.pendingValue
		}
	}
	if state == Confirmed || state == SaveFailed {
		f.pending = PreferenceRequest{}
		var empty T
		f.pendingValue = empty
		if !current {
			f.State = Unsaved
			f.Detail = "原版本回执已核对；当前稿未保存 · " + detail
			f.Applied = ""
		}
	}
	return current
}

// PreferencePageOptions carries no persistence engine. OnAction expresses reads,
// resets and navigation separately from individual field write intents.
// Close permanently disposes a field and rejects late receipts. Temporary
// hiding keeps the field open. The host separately owns its original operation.
func (f *PreferenceField[T]) Close() {
	f.closed = true
	f.pending = PreferenceRequest{}
	var zero T
	f.pendingValue = zero
	if _, secret := any(f.Value).(SecretEdit); secret {
		f.Value = zero
		f.secretEpoch++
	}
}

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

// GeneralSettingsState contains no inferred program/Agent defaults or secret readback.
type GeneralSettingsState struct {
	Language, Time, Home, Program, Agent PreferenceField[string]
	Address, Model, Prompt               PreferenceField[string]
	Key                                  PreferenceField[SecretEdit]
	NamingOpen                           bool
}

// GeneralSettings renders SET01–02; reset and default-home changes never navigate.
func GeneralSettings(c *ui.Context, s *GeneralSettingsState, o PreferencePageOptions, programs, agents []string) {
	settingsPreferenceGroup(c, o, "general/basic", "基本设置", "语言由宿主翻译；选择英语不代表整库已翻译。", func() {
		settingsCoreSelect(c, "界面语言", &s.Language, []string{"简体中文", "English"}, o)
		settingsCoreSelect(c, "时间格式", &s.Time, []string{"跟随系统", "12小时", "24小时"}, o)
		settingsCoreSelect(c, "默认首页", &s.Home, []string{"欢迎页", "新建会话"}, o)
	})
	settingsPreferenceGroup(c, o, "general/new-session", "新会话默认", "仅预填以后新建，不改变旧会话或当前页面。", func() {
		settingsCoreSelect(c, "默认执行程序", &s.Program, programs, o)
		settingsCoreSelect(c, "默认Agent", &s.Agent, agents, o)
	})
	settingsPreferenceGroup(c, o, "general/naming", "辅助命名", "只保存配置，不请求模型，不自动改名。", func() {
		AdvancedSettings(c, "接口与提示词", &s.NamingOpen, func() {
			settingsCoreText(c, "服务地址", &s.Address, o, nil, false)
			settingsCoreText(c, "模型", &s.Model, o, nil, false)
			settingsGeneralSecret(c, "独立密钥", &s.Key, o)
			settingsCoreText(c, "命名提示词", &s.Prompt, o, nil, true)
			settingsCoreAction(c, "恢复默认提示词", settingsCoreIntent(o, "restore-naming-prompt"))
			settingsCoreAction(c, "读取当前设置", settingsCoreIntent(o, "reload-naming"))
		})
	})
	settingsPreferenceGroup(c, o, "general/local-defaults", "本机界面默认", "只恢复本机界面偏好，保留当前页面与草稿。", func() { settingsCoreAction(c, "恢复界面默认", settingsCoreIntent(o, "restore-interface")) })
}
func settingsGeneralSecret(c *ui.Context, label string, f *PreferenceField[SecretEdit], o PreferencePageOptions) {
	if f.ID != "" {
		c.Key(f.ID)
	} else {
		c.Key(label)
	}
	ui.Column(c).Gap(SpaceInline).Children(func() {
		SettingRow(c, FieldOptions{Label: label, Help: "只写新密钥；留空保留已有密钥。", Stacked: o.Width < 640}, func() ui.Element {
			c.Key(f.secretEpoch)
			input := StyleInput(c, ui.TextInput(c, &f.Value.NewValue)).Password().Disabled(!f.Known || f.ReadOnly).OnChange(func() { f.Edit(f.Value) })
			return settingsPreferenceAnchor(o, SettingsTarget{Field: f.ID}, input)
		})
		ActionGroup(c).Disabled(f.State == SaveUnknown).Children(func() {
			settingsCoreAction(c, "保存 · "+label, func() { settingsCoreSend(f, o) })
			settingsCoreAction(c, "清除 · "+label, func() {
				if f.Known && !f.ReadOnly {
					f.Edit(SecretEdit{Clear: true})
					settingsCoreSend(f, o)
				}
			})
		})
		settingsCoreFeedback(c, f, o)
	})
}
