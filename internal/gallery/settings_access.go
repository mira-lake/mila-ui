package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsAccessDemo struct {
	Host   settingsGeneralHost
	Model  mila.AccessSettingsState
	Last   mila.AccessIntent
	Remote bool
}

func newSettingsAccessDemo() *settingsAccessDemo {
	d := &settingsAccessDemo{}
	d.Model.Ref = mila.PreferenceRef{Target: "access", Window: "g12-window", Source: "synthetic", Scope: "workbench"}
	d.Model.Known = true
	d.Model.Configured = true
	d.Model.Draft.Username = "synthetic-user"
	d.Model.Applied = "尚无本次应用证据"
	d.Model.Authentication = "未知 · 未查询任何真实认证"
	settingsGeneralInit(&d.Host, &d.Model.Login, "access-login-preference", false, "工作台登录偏好")
	return d
}
func (d *settingsAccessDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c); mila.RemoteSettings(c) })
}

func (d *settingsAccessDemo) content(c *ui.Context) {

	mila.AccessSettings(c, &d.Model, mila.AccessSettingsOptions{PreferencePageOptions: d.Host.options(c), Apply: func(x mila.AccessIntent) { d.Last = x }, Check: func(mila.PreferenceRequest) { d.Host.LastAction = "核对原凭据号（不含密码）" }, ExportReason: "请先指定记录目标"})
	d.Host.test(c, func() {
		mila.ActionGroup(c).Children(func() {
			for _, r := range []struct {
				label string
				state mila.SaveState
			}{{"合成凭据已应用", mila.Confirmed}, {"合成凭据失败", mila.SaveFailed}, {"合成凭据未知", mila.SaveUnknown}} {
				action(c, r.label, r.label, mila.ButtonStyle{}, func() {
					sent := d.Last
					d.Host.publish(func() {
						d.Model.Receive(sent.Token, r.state, "合成原稿回执", "仅合成应用证据", "实际认证未验证")
						if d.Last.Token == sent.Token && r.state != mila.SaveUnknown {
							d.Last = mila.AccessIntent{}
						}
					})
				})
			}
		})
		d.Host.receipts(c)
	})
}
