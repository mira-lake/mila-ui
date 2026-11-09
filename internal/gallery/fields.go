package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type fieldState struct {
	NameComposing                                      bool
	Name, Notes, Body, SavedBody, NameError            string
	ReadOnly, Disabled                                 bool
	NameHandle                                         ui.Handle
	NameFocused                                        bool
	NameSave, BodySave, SwitchSave, SecretSave         mila.SaveState
	Number, Duration, Unit, NumberError, DurationError string
	Secret                                             mila.SecretEdit
	SecretSet, Reveal                                  bool
	SecretSession                                      int
	Enabled, ConfirmedEnabled, Known                   bool
	Checks                                             [3]bool
	Radio, Selected                                    string
	SelectDisabled, SelectFailed                       bool
}

func newFields() fieldState {
	return fieldState{
		Name: "本地示例", Notes: "普通多行字段，不自动等同正文保存。", Body: "这是一份本地正文。\n编辑后使用保存或取消。", SavedBody: "这是一份本地正文。\n编辑后使用保存或取消。",
		Number: "180", Duration: "1.25", Unit: "秒", SecretSet: true, Known: true, Checks: [3]bool{true, false, false}, Radio: "普通", Selected: "目录外合法值",
	}
}
func (f *fieldState) validateName() bool {
	f.NameError = ""
	if strings.TrimSpace(f.Name) == "" {
		f.NameError = "名称不能为空，当前输入已保留。"
	}
	if len([]rune(f.Name)) > 24 {
		f.NameError = "最多24个字符，当前输入已保留。"
	}
	return f.NameError == ""
}
func (f *fieldState) requestName() {
	if f.validateName() {
		f.NameSave = mila.Saving
	}
}

// decimalShift moves a finite decimal point without float conversion or rounding.
// Empty and incomplete/invalid edits are rejected without changing their draft.
func decimalShift(value string, places int) (string, error) {
	if value == "" {
		return "", fmt.Errorf("请填写数值；空白不是零")
	}
	sign := ""
	if value[0] == '-' || value[0] == '+' {
		sign, value = value[:1], value[1:]
	}
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && parts[1] == "") {
		return "", fmt.Errorf("请输入完整十进制数值")
	}
	digits := strings.Join(parts, "")
	for _, r := range digits {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("请输入十进制数值")
		}
	}
	point := len(parts[0]) + places
	if point <= 0 {
		digits = strings.Repeat("0", 1-point) + digits
		point = 1
	}
	if point >= len(digits) {
		digits += strings.Repeat("0", point-len(digits))
		point = len(digits)
	}
	whole := strings.TrimLeft(digits[:point], "0")
	if whole == "" {
		whole = "0"
	}
	fraction := strings.TrimRight(digits[point:], "0")
	if fraction != "" {
		whole += "." + fraction
	}
	if sign == "-" && whole != "0" {
		whole = "-" + whole
	}
	return whole, nil
}
func (s *State) fieldRow(c *ui.Context, narrow bool, label, help, err string, full bool, fn func() ui.Element) {
	c.Key(label)
	mila.SettingRow(c, mila.FieldOptions{Label: label, Help: help, Error: err, Stacked: narrow, FullWidth: full}, fn)
}
func (s *State) receipt(c *ui.Context, key string, state *mila.SaveState, confirm func()) {
	mila.SaveFeedback(c, *state, "本地模拟回执 · 无持久化服务")
	mila.ActionGroup(c).Children(func() {
		for _, x := range []struct {
			label string
			state mila.SaveState
		}{{"模拟确认", mila.Confirmed}, {"模拟失败", mila.SaveFailed}, {"模拟未知", mila.SaveUnknown}} {
			action(c, key+x.label, x.label, mila.ButtonStyle{Size: mila.Small, Disabled: *state != mila.Saving}, func() {
				*state = x.state
				if x.state == mila.Confirmed && confirm != nil {
					confirm()
				}
			})
		}
	})
}
func (s *State) fields(c *ui.Context, narrow bool) {
	f := &s.Fields
	title := []string{"文本与正文", "数字与只写密钥", "选择与保存"}[s.Page-2]
	ui.Text(c, title).FontSize(mila.FontTitle).FontWeight(600)
	text(c, "原生控件 · 本地合成数据 · 保存结果由独立模拟回执提供", 12, c.Theme().TextMuted)
	switch s.Page {
	case 2:
		mila.SettingsGroup(c, "短文本字段", "结束编辑后校验；失败与未知不清空当前值。", func() {
			focused := f.NameHandle.Focused(c)
			s.fieldRow(c, narrow, "示例名称", "必填，最多24字。Enter或离开字段后发起本地模拟提交。", f.NameError, false, func() ui.Element {
				c.Key("name")
				input := mila.StyleInput(c, ui.TextInput(c, &f.Name)).Bind(&f.NameHandle).Placeholder("例如：个人偏好").ReadOnly(f.ReadOnly || f.NameSave == mila.Saving).Disabled(f.Disabled)
				composing := f.NameComposing || input.Composing()
				f.NameComposing = input.Composing()
				input.OnChange(func() { f.NameSave = mila.Unsaved; f.NameError = "" }).OnSubmit(func() {
					if !composing {
						f.requestName()
					}
				})
				if f.NameFocused && !focused && !input.Composing() && f.NameSave == mila.Unsaved {
					f.requestName()
				}
				return input
			})
			f.NameFocused = focused
			mila.ActionGroup(c).Children(func() {
				ui.Checkbox(c, &f.ReadOnly, "只读（仍可选择复制）")
				ui.Checkbox(c, &f.Disabled, "禁用（由本地示例控制）")
			})
			s.receipt(c, "name-", &f.NameSave, nil)
		})
		mila.SettingsGroup(c, "普通多行", "即时编辑本地字段；换行不会提交。", func() {
			s.fieldRow(c, narrow, "补充说明", "此普通字段只绑定本地模型，没有正文保存动作。", "", true, func() ui.Element {
				c.Key("notes")
				return mila.StyleInput(c, ui.TextArea(c, &f.Notes)).Height(100).Placeholder("补充说明")
			})
		})
		mila.SettingsGroup(c, "显式正文编辑", "当前稿属于此编辑器；取消恢复最后一次模拟确认的正文。", func() {
			s.fieldRow(c, narrow, "正文", "原生选择、换行、撤销与区域内滚动。", "", true, func() ui.Element {
				c.Key("body")
				return mila.StyleInput(c, ui.TextArea(c, &f.Body)).ReadOnly(f.BodySave == mila.Saving).Height(180).OnChange(func() { f.BodySave = mila.Unsaved })
			})
			mila.ActionGroup(c).Children(func() {
				action(c, "body-save", "保存正文", mila.ButtonStyle{Variant: mila.Primary, Busy: f.BodySave == mila.Saving, Disabled: f.Body == f.SavedBody}, func() { f.BodySave = mila.Saving })
				action(c, "body-cancel", "取消修改", mila.ButtonStyle{Disabled: f.BodySave == mila.Saving}, func() { f.Body = f.SavedBody; f.BodySave = mila.Unchanged })
			})
			s.receipt(c, "body-", &f.BodySave, func() { f.SavedBody = f.Body })
		})
	case 3:
		mila.SettingsGroup(c, "数值与单位", "保留空值与非法编辑；不使用会在失焦时按步长舍入的NumberInput。", func() {
			s.fieldRow(c, narrow, "动效时长 · ms", "固定单位；范围0—10000，可留空待编辑。", f.NumberError, false, func() ui.Element {
				c.Key("number")
				return mila.StyleInput(c, ui.TextInput(c, &f.Number)).Placeholder("毫秒").OnChange(func() {
					f.NumberError = ""
					if f.Number == "" {
						return
					}
					n, e := strconv.ParseFloat(f.Number, 64)
					if e != nil || n < 0 || n > 10000 || strings.ContainsAny(f.Number, "NnIi") {
						f.NumberError = "请输入0—10000之间的有限数值；原稿已保留。"
					}
				})
			})
			s.fieldRow(c, narrow, "精确时长", "切换秒／毫秒只做十进制移位；非法或未完成稿阻止转换。", f.DurationError, false, func() ui.Element {
				var input ui.Element
				ui.Row(c).Gap(6).Children(func() {
					c.Key("duration")
					input = mila.StyleInput(c, ui.TextInput(c, &f.Duration)).Grow(1).OnChange(func() { f.DurationError = "" })
					action(c, "unit", f.Unit, mila.ButtonStyle{}, func() {
						shift := 3
						if f.Unit == "毫秒" {
							shift = -3
						}
						v, e := decimalShift(f.Duration, shift)
						if e != nil {
							f.DurationError = e.Error()
							return
						}
						f.Duration = v
						if f.Unit == "秒" {
							f.Unit = "毫秒"
						} else {
							f.Unit = "秒"
						}
					})
				})
				return input
			})
			code(c, "ui.TextInput(c, &draft) // 保留空白与非法稿\n// 精确单位转换示例见 internal/gallery/fields.go")
		})
		mila.SettingsGroup(c, "只写密钥", "仅编辑虚构的新输入。没有读取既存密钥的接口。", func() {
			status := "未设置"
			if f.SecretSet {
				status = "已设置 · 空白保留原值"
			}
			text(c, status, 14, c.Theme().TextMuted)
			s.fieldRow(c, narrow, "新密钥", "不记录输入值；失败或未知保留编辑。", "", true, func() ui.Element {
				c.Key(fmt.Sprint("secret-", f.SecretSession))
				in := mila.StyleInput(c, ui.TextInput(c, &f.Secret.NewValue)).Disabled(f.Secret.Clear || f.SecretSave == mila.Saving).Placeholder("留空表示不修改")
				if !f.Reveal {
					in.Password()
				}
				return in
			})
			ui.Checkbox(c, &f.Reveal, "显示本地新输入").Disabled(f.Secret.Clear)
			ui.Checkbox(c, &f.Secret.Clear, "明确移除已设置的密钥").Disabled(f.SecretSave == mila.Saving)
			action(c, "secret-save", "应用密钥修改", mila.ButtonStyle{Variant: mila.Primary, Busy: f.SecretSave == mila.Saving, Disabled: f.Secret.Intent() == mila.KeepSecret}, func() { f.SecretSave = mila.Saving })
			s.receipt(c, "secret-", &f.SecretSave, func() {
				f.SecretSet = f.Secret.Intent() != mila.RemoveSecret
				f.Secret = mila.SecretEdit{}
				f.SecretSession++
				f.Reveal = false
			})
		})
	case 4:
		mila.SettingsGroup(c, "即时开关与受控回执", "修改只发送意图。下方已确认值只随模拟确认改变。", func() {
			confirmed := "关"
			if f.ConfirmedEnabled {
				confirmed = "开"
			}
			if !f.Known {
				confirmed = "未知（本地历史值仍保留）"
			}
			text(c, "已确认状态："+confirmed, 14, c.Theme().TextMuted)
			s.fieldRow(c, narrow, "本地即时设置", "未知时不绘成关；重新读取只演示本地已确认值。", "", false, func() ui.Element {
				if !f.Known {
					return ui.Text(c, "状态未知 · 尚未读取").Role(ui.RoleStatus)
				}
				c.Key("enabled")
				return ui.Switch(c, &f.Enabled).Disabled(f.SwitchSave == mila.Saving).OnChange(func() { f.SwitchSave = mila.Saving })
			})
			s.receipt(c, "switch-", &f.SwitchSave, func() { f.ConfirmedEnabled = f.Enabled })
			mila.ActionGroup(c).Children(func() {
				action(c, "unknown", "模拟读取未知", mila.ButtonStyle{Disabled: f.SwitchSave == mila.Saving}, func() { f.Known = false })
				action(c, "read", "模拟重新读取", mila.ButtonStyle{Disabled: f.SwitchSave == mila.Saving}, func() { f.Known = true; f.Enabled = f.ConfirmedEnabled; f.SwitchSave = mila.Unchanged })
			})
			s.fieldRow(c, narrow, "受管理的设置", "此项由管理员管理，当前不可修改。", "", false, func() ui.Element { c.Key("disabled-switch"); return ui.Switch(c, &f.Disabled).Disabled(true) })
		})
		mila.SettingsGroup(c, "复选与互斥选择", "选择只改本地待选值，不提交。Tab与空格操作复选，方向键在单选组内选择。", func() {
			s.fieldRow(c, narrow, "显示项目", "部分选中用真实混合复选状态。", "", false, func() ui.Element {
				c.Key("checks")
				return ui.CheckboxGroup(c, "全部项目", func() {
					for i, label := range []string{"状态", "时间", "受管理项目（不可改）"} {
						c.Key(label)
						ui.Checkbox(c, &f.Checks[i], label).Disabled(i == 2)
					}
				})
			})
			s.fieldRow(c, narrow, "阅读密度", "三选一；方向键选择，选择不触发保存。", "", false, func() ui.Element {
				c.Key("radios")
				return ui.RadioGroup(c, func() {
					for _, v := range []string{"紧凑", "普通", "宽松"} {
						c.Key(v)
						ui.Radio(c, &f.Radio, v, v)
					}
				})
			})
		})
		mila.SettingsGroup(c, "有限单选", "真实Select；未选和目录外合法当前值保留。Escape取消留旧，选取不提交。", func() {
			err := ""
			if f.SelectFailed {
				err = "本地模拟读取失败；保留当前值，不以空目录覆盖。"
			}
			help := "当前值与首次默认、实际采用分别管理。"
			if f.Selected == "" {
				help = "尚未选择。" + help
			}
			s.fieldRow(c, narrow, "格式偏好", help, err, false, func() ui.Element {
				c.Key("select")
				return mila.StyleInput(c, ui.Select(c, &f.Selected, []string{"跟随仓库", "简洁", "详细"})).Disabled(f.SelectDisabled || f.SelectFailed)
			})
			mila.ActionGroup(c).Children(func() {
				action(c, "unselected", "设为未选", mila.ButtonStyle{}, func() { f.Selected = "" })
				action(c, "external", "目录外合法值", mila.ButtonStyle{}, func() { f.Selected = "目录外合法值" })
			})
			ui.Checkbox(c, &f.SelectDisabled, "禁用选择（本地权限示例）")
			ui.Checkbox(c, &f.SelectFailed, "模拟选项读取失败")
		})
	}
}
