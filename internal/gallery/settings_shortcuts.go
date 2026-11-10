package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type settingsShortcutsDemo struct {
	Update             func(func())
	Width              float32
	Composed, TestOpen bool
	Model              mila.ShortcutsSettingsState
	Pending            []mila.SettingsShortcutChange
	Scroll             ui.ScrollState
}

func newSettingsShortcutsDemo() *settingsShortcutsDemo {
	d := &settingsShortcutsDemo{}
	d.Model.Known = true
	d.Model.Ref = mila.PreferenceRef{Target: "synthetic-bindings", Window: "demo", Scope: "本设备", Source: "合成宿主"}
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "newline", Label: "输入换行", Group: "输入", Current: mila.SettingsBinding{Mods: 0, Key: ui.KeyEnter}, Default: mila.SettingsBinding{Mods: 0, Key: ui.KeyEnter}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "send", Label: "发送消息", Group: "输入", Current: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyEnter}, Default: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyEnter}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "cycleSendMode", Label: "切换发送方式", Group: "输入", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "openCommands", Label: "打开命令候选", Group: "输入", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "openSkills", Label: "打开技能与应用选择", Group: "输入", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "searchConversations", Label: "搜索会话", Group: "导航与会话", Current: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyK}, Default: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyK}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "newSession", Label: "准备新会话", Group: "导航与会话", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "previousSession", Label: "切到上一个列表会话", Group: "导航与会话", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "nextSession", Label: "切到下一个列表会话", Group: "导航与会话", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "openTurnDirectory", Label: "打开轮次与章节目录", Group: "导航与会话", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "latest", Label: "回到最新", Group: "导航与会话", Current: mila.SettingsBinding{Mods: ui.Alt, Key: ui.KeyEnd}, Default: mila.SettingsBinding{Mods: ui.Alt, Key: ui.KeyEnd}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "toggleReadingMode", Label: "切换阅读方式", Group: "导航与会话", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "openSettings", Label: "打开或关闭设置", Group: "导航与会话", Current: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyComma}, Default: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyComma}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "emoji", Label: "随机添加或替换会话表情", Group: "导航与会话", Current: mila.SettingsBinding{Mods: ui.Ctrl | ui.Alt, Key: ui.KeyE}, Default: mila.SettingsBinding{Mods: ui.Ctrl | ui.Alt, Key: ui.KeyE}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "removeEmoji", Label: "移除会话表情", Group: "导航与会话", Current: mila.SettingsBinding{Mods: ui.Ctrl | ui.Alt | ui.Shift, Key: ui.KeyE}, Default: mila.SettingsBinding{Mods: ui.Ctrl | ui.Alt | ui.Shift, Key: ui.KeyE}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "saveFile", Label: "保存正在编辑的文件", Group: "文件", Current: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyS}, Default: mila.SettingsBinding{Mods: ui.Ctrl, Key: ui.KeyS}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "toggleFiles", Label: "打开或收起文件", Group: "文件", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	d.Model.Actions = append(d.Model.Actions, mila.SettingsShortcut{ID: "findFile", Label: "查找已加载目录的文件名", Group: "文件", Current: mila.SettingsBinding{}, Default: mila.SettingsBinding{}})
	return d
}
func (d *settingsShortcutsDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Scroll, func() { d.content(c) })
}

func (d *settingsShortcutsDemo) content(c *ui.Context) {
	w, _ := c.Size()

	mila.ShortcutsSettings(c, &d.Model, mila.ShortcutsSettingsOptions{Width: func() float32 {
		if d.Width > 0 {
			return d.Width
		}
		return w - 80
	}(), Format: func(b mila.SettingsBinding) string { return settingsShortcutsLabel(b) }, Change: func(x mila.SettingsShortcutChange) { d.Pending = append(d.Pending, x) }})
	tools := func() {
		for _, x := range []struct {
			label string
			state mila.SaveState
		}{{"确认绑定", mila.Confirmed}, {"绑定保存失败", mila.SaveFailed}, {"绑定结果未知", mila.SaveUnknown}} {
			x := x
			action(c, x.label, x.label, mila.ButtonStyle{}, func() {
				if len(d.Pending) > 0 {
					sent := d.Pending[len(d.Pending)-1]
					apply := func() { d.Model.Receive(sent, x.state, "合成宿主回执") }
					if d.Update != nil {
						d.Update(apply)
					} else {
						apply()
					}
				}
			})
		}
	}
	if d.Composed {
		mila.AdvancedSettings(c, "演示与回执测试", &d.TestOpen, tools)
	} else {
		tools()
	}
}

func settingsShortcutsLabel(b mila.SettingsBinding) string {
	parts := []string{}
	if ui.Cmd != ui.Ctrl && b.Mods&ui.Cmd != 0 {
		parts = append(parts, "⌘")
	}
	for _, p := range []struct {
		mod   ui.Modifiers
		label string
	}{{ui.Ctrl, "Ctrl"}, {ui.Alt, "Alt"}, {ui.Shift, "Shift"}} {
		if b.Mods&p.mod != 0 {
			parts = append(parts, p.label)
		}
	}
	names := map[ui.Key]string{ui.KeyEnter: "Enter", ui.KeyEnd: "End", ui.KeyComma: ",", ui.KeyTab: "Tab", ui.KeyA: "A", ui.KeyB: "B", ui.KeyC: "C", ui.KeyD: "D", ui.KeyE: "E", ui.KeyF: "F", ui.KeyG: "G", ui.KeyH: "H", ui.KeyI: "I", ui.KeyJ: "J", ui.KeyK: "K", ui.KeyL: "L", ui.KeyM: "M", ui.KeyN: "N", ui.KeyO: "O", ui.KeyP: "P", ui.KeyQ: "Q", ui.KeyR: "R", ui.KeyS: "S", ui.KeyT: "T", ui.KeyU: "U", ui.KeyV: "V", ui.KeyW: "W", ui.KeyX: "X", ui.KeyY: "Y", ui.KeyZ: "Z"}
	name := names[b.Key]
	if name == "" {
		name = "其他按键"
	}
	return strings.Join(append(parts, name), " + ")
}
