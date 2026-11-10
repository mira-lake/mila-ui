package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsGeneralHost struct {
	Locate                     func(mila.SettingsTarget, ui.Element, bool)
	Window                     string
	bindWindow                 []func(string)
	Closers                    []func()
	Width                      float32
	Composed, Active, TestOpen bool
	// Inactive is set by a retaining host without changing the demo's layout.
	Inactive   bool
	Update     func(func())
	Route      func(string)
	Adopt      func(mila.PreferenceChange)
	Pending    []mila.PreferenceChange
	Fields     map[string]func(mila.PreferenceRequest, mila.SaveState, string, string) bool
	LastAction string
	Scroll     ui.ScrollState
}

func settingsGeneralInit[T comparable](h *settingsGeneralHost, f *mila.PreferenceField[T], id string, v T, scope string) {
	if h.Fields == nil {
		h.Fields = make(map[string]func(mila.PreferenceRequest, mila.SaveState, string, string) bool)
	}
	*f = mila.PreferenceField[T]{Ref: mila.PreferenceRef{Target: "synthetic-settings", Window: "settings-demo-window", Scope: scope, Source: "合成宿主"}, ID: id, Value: v, Known: true, Stored: v, StoredKnown: true}
	if _, ok := any(v).(mila.SecretEdit); ok {
		f.Stored = any(mila.SecretEdit{}).(T)
	}
	h.Fields[id] = f.Receive
	h.Closers = append(h.Closers, f.Close)
	h.bindWindow = append(h.bindWindow, func(window string) { f.Ref.Window = window })
}
func (h *settingsGeneralHost) options(c *ui.Context) mila.PreferencePageOptions {
	w, _ := c.Size()
	o := mila.PreferencePageOptions{Width: func() float32 {
		if h.Width > 0 {
			return h.Width
		}
		return w - 80
	}(), Change: func(x mila.PreferenceChange) { h.Pending = append(h.Pending, x) }, Action: func(id string) {
		h.LastAction = id
		if h.Route != nil {
			h.Route(id)
		}
	}}
	o.Locate = h.Locate
	if h.Inactive || (h.Composed && !h.Active) {
		o.Change = nil
		o.Action = nil
		o.Locate = nil
	}
	return o
}
func (h *settingsGeneralHost) controls(c *ui.Context) {
	h.test(c, func() { h.receipts(c) })
}
func (h *settingsGeneralHost) test(c *ui.Context, body func()) {
	if !h.Composed {
		body()
		return
	}
	c.Key("synthetic-test-controls")
	mila.AdvancedSettings(c, "演示与回执测试", &h.TestOpen, body)
}
func (h *settingsGeneralHost) receipts(c *ui.Context) {
	mila.SettingsGroup(c, "合成宿主回执", "手动回原请求；保存不代表系统已采用。", func() {
		for _, x := range []struct {
			label string
			state mila.SaveState
		}{{"确认最新请求", mila.Confirmed}, {"失败并保稿", mila.SaveFailed}, {"结果未知", mila.SaveUnknown}} {
			x := x
			action(c, x.label, x.label, mila.ButtonStyle{Size: mila.Small}, func() {
				if len(h.Pending) > 0 {
					r := h.Pending[len(h.Pending)-1]
					apply := func() {
						if h.Fields[r.Field](r.PreferenceRequest, x.state, "合成回执 · 原号", "未验证系统作用") && x.state == mila.Confirmed && h.Adopt != nil {
							h.Adopt(r)
						}
					}
					if h.Update != nil {
						h.Update(apply)
					} else {
						apply()
					}
				}
			})
		}
		action(c, "stale", "注入最早回执", mila.ButtonStyle{Size: mila.Small}, func() {
			if len(h.Pending) > 0 {
				r := h.Pending[0]
				reply := h.Fields[r.Field]
				h.publish(func() { reply(r.PreferenceRequest, mila.Confirmed, "旧回执", "") })
			}
		})
		text(c, "最近意图："+h.LastAction, mila.FontCaption, c.Theme().TextMuted)
	})
}

type settingsGeneralDemo struct {
	Host  settingsGeneralHost
	Model mila.GeneralSettingsState
}

func newSettingsGeneralDemo() *settingsGeneralDemo {
	d := &settingsGeneralDemo{}
	settingsGeneralInit(&d.Host, &d.Model.Language, "d.Model.Language", "简体中文", "本设备界面偏好")
	settingsGeneralInit(&d.Host, &d.Model.Time, "d.Model.Time", "跟随系统", "本设备界面偏好")
	settingsGeneralInit(&d.Host, &d.Model.Home, "d.Model.Home", "欢迎页", "本设备界面偏好")
	settingsGeneralInit(&d.Host, &d.Model.Program, "d.Model.Program", "Codex", "后台新建默认")
	settingsGeneralInit(&d.Host, &d.Model.Agent, "d.Model.Agent", "示例Agent", "后台新建默认")
	settingsGeneralInit(&d.Host, &d.Model.Address, "d.Model.Address", "https://example.invalid/v1", "后台私有命名配置")
	settingsGeneralInit(&d.Host, &d.Model.Model, "d.Model.Model", "示例模型", "后台私有命名配置")
	settingsGeneralInit(&d.Host, &d.Model.Prompt, "d.Model.Prompt", "仅使用合成上下文生成简短名称。", "后台私有命名配置")
	settingsGeneralInit(&d.Host, &d.Model.Key, "d.Model.Key", mila.SecretEdit{}, "后台私有命名配置")
	return d
}
func (d *settingsGeneralDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsGeneralDemo) content(c *ui.Context) {

	mila.GeneralSettings(c, &d.Model, d.Host.options(c), []string{"Codex", "示例程序"}, []string{"示例Agent", "不使用Agent"})
	d.Host.controls(c)
}

func (h *settingsGeneralHost) close() {
	for _, close := range h.Closers {
		close()
	}
	h.Closers = nil
	h.bindWindow = nil
	h.Locate = nil
	h.Fields = nil
	h.Locate = nil
	h.Pending = nil
	h.Update = nil
	h.Adopt = nil
	h.Route = nil
}

func (h *settingsGeneralHost) attach(window string) {
	if h.Window == window {
		return
	}
	h.Window = window
	for _, bind := range h.bindWindow {
		bind(window)
	}
}

func (h *settingsGeneralHost) publish(fn func()) {
	if h.Update != nil {
		h.Update(fn)
	} else {
		fn()
	}
}
