package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type settingsDemo struct {
	Layout                                                                  mila.SettingsLayoutState
	Location                                                                mila.SettingsLocation
	Query, Page, Intent                                                     string
	Scroll                                                                  [3]ui.ScrollState
	Name, Body, Saved, Child, Font                                          string
	Advanced, Enabled, Known, ReadOnly, Available, Deferred, Ready, Compact bool
	NameSave, BodySave                                                      mila.SaveState
	Arrivals                                                                int
	NameHandle                                                              ui.Handle
	NameComposing                                                           bool
}

func newSettings() *settingsDemo {
	return &settingsDemo{Page: "appearance", Name: "个人偏好", Body: "独立正文\n保留当前编辑与撤销历史。", Saved: "独立正文\n保留当前编辑与撤销历史。", Child: "保留的子字段", Font: "继承基础字体", Enabled: true, Known: true, Available: true}
}

var settingsSections = []mila.SettingsSection{
	{ID: "workspace", Label: "工作台 · 合成示例", Entries: []mila.SettingsEntry{
		{ID: "appearance", Label: "外观小页", Target: mila.SettingsTarget{Page: "appearance"}},
		{ID: "document", Label: "独立正文小页", Target: mila.SettingsTarget{Page: "document"}},
	}},
	{ID: "local", Label: "本地依赖 · 合成示例", Entries: []mila.SettingsEntry{{ID: "dependency", Label: "条件小页", Target: mila.SettingsTarget{Page: "dependency"}}}},
}
var settingsHits = []mila.SettingsEntry{
	{ID: "name-hit", Label: "示例名称", Detail: "外观小页 / 基本字段", Target: mila.SettingsTarget{Page: "appearance", Group: "basic", Field: "name"}},
	{ID: "font-hit", Label: "代码与差异字体", Detail: "外观小页 / 高级选项", Target: mila.SettingsTarget{Page: "appearance", Group: "font", Field: "font"}},
	{ID: "body-hit", Label: "正文", Detail: "独立正文小页 / 编辑器", Target: mila.SettingsTarget{Page: "document", Group: "editor", Field: "body"}},
	{ID: "child-hit", Label: "子字段", Detail: "条件小页 / 从属区", Target: mila.SettingsTarget{Page: "dependency", Group: "children", Field: "child"}},
}

func (s *State) settings(c *ui.Context, width float32, narrow bool) {
	d := s.Settings[s.Page-24]
	if s.Page == 25 && d.Intent == "" {
		d.Page = "dependency"
		d.Intent = "条件示例"
	}
	ui.Column(c).Fill().MinWidth(0).Children(func() {
		ui.Column(c).Padding(12, 20).Gap(6).Children(func() {
			ui.Text(c, pageNames[s.Page]).FontSize(mila.FontSection).FontWeight(600)
			text(c, "三个合成小页 · 本地模拟回执", 12, c.Theme().TextMuted)
			mila.ActionGroup(c).Children(func() {
				ui.Checkbox(c, &d.Compact, "容器内窄布局")
				ui.Checkbox(c, &d.Deferred, "模拟字段等待")
				action(c, "finish-location", "字段准备完成", mila.ButtonStyle{Size: mila.Small, Disabled: !d.Location.Pending}, func() { d.Ready = true })
				action(c, "cancel-location", "取消定位", mila.ButtonStyle{Size: mila.Small, Disabled: !d.Location.Pending}, func() { d.Location.Cancel() })
			})
			text(c, d.Intent, 12, c.Theme().TextMuted)
		})
		actual := width
		if d.Compact {
			actual = min(actual, 390)
		}
		var hits []mila.SettingsEntry
		for _, e := range settingsHits {
			if strings.Contains(e.Label+e.Detail, d.Query) {
				hits = append(hits, e)
			}
		}
		c.Key("settings-layout")
		mila.SettingsLayout(c, &d.Layout, mila.SettingsLayoutOptions{
			Width: actual, Current: d.Page, Query: &d.Query, Sections: settingsSections, Results: hits,
			SearchLabel: "搜索设置或关键词", EmptyLabel: "没有匹配的设置", DirectoryLabel: "设置目录", ReturnLabel: "返回工作台",
			OnReturn: func() { d.Intent = "返回工作台意图 · 未关闭应用" },
			OnSelect: func(target mila.SettingsTarget) {
				d.Page = target.Page
				d.Location.Begin(target)
				d.Ready = !d.Deferred
				if target.Field == "font" {
					d.Advanced = true
				}
				d.Intent = "选择目标：" + target.Page + " / " + target.Field
			},
		}, func(bodyWidth float32) {
			stacked := bodyWidth-40 < 600
			arrive := func(target mila.SettingsTarget, e ui.Element, focus bool) {
				if d.Page == target.Page && (!d.Deferred || d.Ready) && !(actual < 720 && d.Layout.DirectoryOpen) {
					if d.Location.Arrive(target, e, focus) {
						d.Arrivals++
					}
				}
			}
			for i, id := range []string{"appearance", "document", "dependency"} {
				c.Key(id)
				mila.SettingsPage(c, d.Page == id, &d.Scroll[i], func() {
					title := map[string]string{"appearance": "外观小页", "document": "独立正文小页", "dependency": "条件小页"}[id]
					h := ui.Text(c, title).FontSize(mila.FontTitle).FontWeight(600).Focusable()
					arrive(mila.SettingsTarget{Page: id}, h, true)
					switch id {
					case "appearance":
						mila.SettingsGroup(c, "基本字段", "短文本结束编辑后模拟提交；正文独立显式保存。", func() {
							mila.SettingRow(c, mila.FieldOptions{Label: "示例名称", Stacked: stacked}, func() ui.Element {
								c.Key("settings-name")
								e := mila.StyleInput(c, ui.TextInput(c, &d.Name)).ReadOnly(d.NameSave == mila.Saving).Bind(&d.NameHandle)
								composing := d.NameComposing || e.Composing()
								d.NameComposing = e.Composing()
								request := func() {
									if strings.TrimSpace(d.Name) != "" {
										d.NameSave = mila.Saving
									}
								}
								e.OnChange(func() { d.NameSave = mila.Unsaved }).OnSubmit(func() {
									if !composing {
										request()
									}
								})
								if e.FocusLeft() && !composing && d.NameSave == mila.Unsaved && d.Page == id {
									request()
								}
								arrive(mila.SettingsTarget{Page: id, Group: "basic", Field: "name"}, e, true)
								return e
							})
							mila.SettingFeedbackSlot(c, 52, d.NameSave, "")
							mila.ActionGroup(c).Children(func() {
								action(c, "name-fail", "名称失败回执", mila.ButtonStyle{Size: mila.Small, Disabled: d.NameSave != mila.Saving}, func() { d.NameSave = mila.SaveFailed })
								action(c, "name-ok", "名称确认回执", mila.ButtonStyle{Size: mila.Small, Disabled: d.NameSave != mila.Saving}, func() { d.NameSave = mila.Confirmed })
							})
							c.Key("settings-advanced")
							mila.AdvancedSettings(c, "高级选项", &d.Advanced, func() {
								mila.SettingRow(c, mila.FieldOptions{Label: "代码与差异字体", Help: "留空继承基础字体；只调整此处的本地示例。", Stacked: stacked}, func() ui.Element {
									c.Key("settings-font")
									e := mila.StyleInput(c, ui.Select(c, &d.Font, []string{"继承基础字体", "等宽字体", "系统字体"}))
									if d.Advanced {
										arrive(mila.SettingsTarget{Page: id, Group: "font", Field: "font"}, e, true)
									}
									return e
								})
							})
						})
					case "document":
						mila.SettingRow(c, mila.FieldOptions{Label: "正文", FullWidth: true}, func() ui.Element {
							c.Key("settings-body")
							e := mila.StyleInput(c, ui.TextArea(c, &d.Body)).ReadOnly(d.BodySave == mila.Saving).Height(240).OnChange(func() { d.BodySave = mila.Unsaved })
							arrive(mila.SettingsTarget{Page: id, Group: "editor", Field: "body"}, e, true)
							return e
						})
						mila.ActionGroup(c).Children(func() {
							action(c, "settings-save", "保存正文", mila.ButtonStyle{Busy: d.BodySave == mila.Saving}, func() { d.BodySave = mila.Saving })
							action(c, "settings-fail", "正文失败回执", mila.ButtonStyle{Disabled: d.BodySave != mila.Saving}, func() { d.BodySave = mila.SaveFailed })
							action(c, "settings-ok", "正文确认回执", mila.ButtonStyle{Disabled: d.BodySave != mila.Saving}, func() { d.BodySave = mila.Confirmed; d.Saved = d.Body })
						})
						mila.SettingFeedbackSlot(c, 72, d.BodySave, "只代表此正文的本地模拟结果")
						ui.Text(c, strings.Repeat("正文下方的说明仍属于同一对象，不改变编辑稿。\n", 20)).LineHeight(1.55)
					case "dependency":
						mila.ActionGroup(c).Children(func() {
							ui.Checkbox(c, &d.Known, "父项已知")
							ui.Checkbox(c, &d.ReadOnly, "父项只读")
							ui.Checkbox(c, &d.Available, "依赖可用")
						})
						mila.SettingRow(c, mila.FieldOptions{Label: "启用从属设置", Stacked: stacked}, func() ui.Element {
							if !d.Known {
								return ui.Text(c, "状态未知 · 不推定为关闭")
							}
							return ui.Switch(c, &d.Enabled).Disabled(d.ReadOnly || !d.Available)
						})
						reason := "子项保留原值，父项改变不清空输入。"
						if !d.Known {
							reason = "父项状态尚未读取，子项暂不可编辑。"
						} else if d.ReadOnly {
							reason = "此示例父项由调用方标为只读，子项不可编辑。"
						} else if !d.Available {
							reason = "依赖不可用：示例资源尚未就绪；保留已确认的子项。"
						} else if !d.Enabled {
							reason = "父项已关闭，保留子项，重新开启后可继续编辑。"
						}
						c.Key("dependent")
						mila.ConditionalSettings(c, mila.ConditionalOptions{Known: d.Known, Enabled: d.Enabled, Available: d.Available, ReadOnly: d.ReadOnly, Visible: true, Reason: reason}, func() {
							mila.SettingRow(c, mila.FieldOptions{Label: "子字段", Help: "较长中文说明会自然换行；条件状态来自调用方，不推断权限或有效值。", Stacked: stacked}, func() ui.Element {
								c.Key("settings-child")
								e := mila.StyleInput(c, ui.TextInput(c, &d.Child))
								if d.Known && d.Enabled && d.Available && !d.ReadOnly {
									arrive(mila.SettingsTarget{Page: id, Group: "children", Field: "child"}, e, true)
								}
								return e
							})
							c.Key("dependent-advanced")
							mila.AdvancedSettings(c, "从属高级选项", &d.Advanced, func() { ui.Text(c, "高级字段仍属于上方父项，不另造一层进入。").LineHeight(1.55) })
						})
					}
				})
			}
		}).Grow(1).MinHeight(0)
	})
}
