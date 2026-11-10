package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsNotificationsDemo struct {
	Host        settingsGeneralHost
	Model       mila.NotificationsSettingsState
	Connections []mila.SettingsConnectionChange
}

func newSettingsNotificationsDemo() *settingsNotificationsDemo {
	d := &settingsNotificationsDemo{}
	settingsGeneralInit(&d.Host, &d.Model.System, "d.Model.System", false, "后台通知偏好；本机授权另核")
	settingsGeneralInit(&d.Host, &d.Model.Sound, "d.Model.Sound", false, "当前浏览器声音偏好")
	settingsGeneralInit(&d.Host, &d.Model.Tool, "d.Model.Tool", true, "后台通知偏好")
	settingsGeneralInit(&d.Host, &d.Model.Retention, "d.Model.Retention", "1000", "后台通知偏好")
	d.Model.Permission = "未知 · 未申请"
	d.Model.SoundFact = "未知 · 未播放"
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-0", Label: "本轮完成", Normal: true})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-1", Label: "需要回答", Normal: true})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-2", Label: "执行异常", Normal: false})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-3", Label: "插件异常", Normal: false})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-4", Label: "同步异常", Normal: false})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-5", Label: "结果回传异常", Normal: false})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-6", Label: "管理操作异常", Normal: false})
	d.Model.Routes = append(d.Model.Routes, mila.NotificationRouteSettings{ID: "source-7", Label: "页面操作异常", Normal: false})
	for i := range d.Model.Routes {
		r := &d.Model.Routes[i]
		settingsGeneralInit(&d.Host, &r.Enabled, fmt.Sprintf("source-%d-enabled", i), true, "后台通知偏好")
		for j := range r.Outlets {
			settingsGeneralInit(&d.Host, &r.Outlets[j], fmt.Sprintf("source-%d-outlet-%d", i, j), false, "后台通知偏好")
		}
	}
	d.Model.Bark.ID = "bark"
	settingsGeneralInit(&d.Host, &d.Model.Bark.Enabled, "d.Model.Bark.Enabled", true, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Mode, "d.Model.Bark.Mode", "Gmail", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.URL, "d.Model.Bark.URL", "https://example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.User, "d.Model.Bark.User", "synthetic@example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.To, "d.Model.Bark.To", "synthetic@example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Command, "d.Model.Bark.Command", "example-notice", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Account, "d.Model.Bark.Account", "synthetic", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Args, "d.Model.Bark.Args", "[]", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Secret, "d.Model.Bark.Secret", mila.SecretEdit{}, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Environment, "d.Model.Bark.Environment", mila.SecretEdit{}, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Retries, "d.Model.Bark.Retries", "2", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Delay, "d.Model.Bark.Delay", "1000", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Bark.Timeout, "d.Model.Bark.Timeout", "10000", "后台私有通知设置")
	d.Model.Mail.ID = "email"
	settingsGeneralInit(&d.Host, &d.Model.Mail.Enabled, "d.Model.Mail.Enabled", true, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Mode, "d.Model.Mail.Mode", "Gmail", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.URL, "d.Model.Mail.URL", "https://example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.User, "d.Model.Mail.User", "synthetic@example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.To, "d.Model.Mail.To", "synthetic@example.invalid", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Command, "d.Model.Mail.Command", "example-notice", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Account, "d.Model.Mail.Account", "synthetic", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Args, "d.Model.Mail.Args", "[]", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Secret, "d.Model.Mail.Secret", mila.SecretEdit{}, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Environment, "d.Model.Mail.Environment", mila.SecretEdit{}, "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Retries, "d.Model.Mail.Retries", "2", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Delay, "d.Model.Mail.Delay", "1000", "后台私有通知设置")
	settingsGeneralInit(&d.Host, &d.Model.Mail.Timeout, "d.Model.Mail.Timeout", "10000", "后台私有通知设置")
	return d
}
func (d *settingsNotificationsDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsNotificationsDemo) content(c *ui.Context) {

	o := d.Host.options(c)
	o.Connection = func(x mila.SettingsConnectionChange) {
		if x.Request != 0 {
			d.Connections = append(d.Connections, x)
		}
	}
	o.CheckConnection = func(x mila.SettingsConnectionChange) {
		d.Host.LastAction = fmt.Sprintf("只读核对原连接 %s / 请求 %d", x.ID, x.Request)
	}
	mila.NotificationsSettings(c, &d.Model, o)
	d.Host.test(c, func() {
		for _, x := range []struct {
			label string
			state mila.SaveState
		}{{"确认原连接操作", mila.Confirmed}, {"连接操作失败", mila.SaveFailed}, {"连接操作未知", mila.SaveUnknown}} {
			x := x
			action(c, x.label, x.label, mila.ButtonStyle{}, func() {
				if len(d.Connections) > 0 {
					q := d.Connections[len(d.Connections)-1]
					target := &d.Model.Bark
					if q.ID == "email" {
						target = &d.Model.Mail
					}
					d.Host.publish(func() { target.Receive(q, x.state, "合成回执；未实际联网或发送") })
				}
			})
		}
		d.Host.receipts(c)
	})
}
