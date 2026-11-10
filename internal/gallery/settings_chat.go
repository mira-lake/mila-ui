package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type settingsChatDemo struct {
	Host    settingsGeneralHost
	Model   mila.ChatSettingsState
	Preview statisticsPreferencesDemo
}

func newSettingsChatDemo() *settingsChatDemo {
	d := &settingsChatDemo{}
	settingsGeneralInit(&d.Host, &d.Model.Reading, "d.Model.Reading", "思考", "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Collapse, "d.Model.Collapse", "不自动收起", "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Streaming, "d.Model.Streaming", "逐步显示", "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Send, "d.Model.Send", "排队", "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Follow, "d.Model.Follow", false, "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Markdown, "d.Model.Markdown", true, "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Shrink, "d.Model.Shrink", false, "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Skills, "d.Model.Skills", true, "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Workspace, "d.Model.Workspace", true, "后台共享阅读与输入偏好")
	settingsGeneralInit(&d.Host, &d.Model.Append, "d.Model.Append", true, "后台共享阅读与输入偏好")
	d.Preview = newStatisticsPreferences()
	d.Model.Statistics = d.Preview.Profiles
	return d
}
func (d *settingsChatDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Host.Scroll, func() { d.content(c) })
}

func (d *settingsChatDemo) content(c *ui.Context) {

	mila.ChatSettings(c, &d.Model, mila.ChatSettingsOptions{PreferencePageOptions: d.Host.options(c), Working: d.Preview.Working, Round: d.Preview.Round, Session: d.Preview.Session, SessionState: d.Preview.SessionState, MetricsScroll: &d.Preview.Scroll, SendKeyHint: "Ctrl / ⌘ + Enter", StatisticsChange: func(x mila.StatisticsPreferenceChange) { d.Preview.Events = append(d.Preview.Events, x) }})
	d.Host.test(c, func() {
		mila.ActionGroup(c).Children(func() {
			for _, x := range []struct {
				label string
				state mila.SaveState
			}{{"确认统计偏好", mila.Confirmed}, {"统计偏好保存失败", mila.SaveFailed}, {"统计偏好结果未知", mila.SaveUnknown}} {
				x := x
				action(c, x.label, x.label, mila.ButtonStyle{Size: mila.Small}, func() {
					p := d.Model.Statistics[d.Model.StatisticsTab]
					for i := len(d.Preview.Events) - 1; i >= 0; i-- {
						r := d.Preview.Events[i]
						if r.Location == p.Snapshot().Location {
							d.Host.publish(func() { p.Receive(r, x.state, "合成原号统计偏好回执") })
							break
						}
					}
				})
			}
		})
		d.Host.receipts(c)
	})
}
