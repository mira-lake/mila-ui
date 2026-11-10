package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type environmentDemo struct {
	Expanded          bool
	Session           int
	PreferenceChanges int
}

func newEnvironmentDemo() environmentDemo { return environmentDemo{} }
func (d *environmentDemo) View(c *ui.Context) {
	ui.Text(c, "执行环境").FontSize(mila.FontSection).FontWeight(600)
	action(c, "environment-switch", "切换合成会话", mila.ButtonStyle{Size: mila.Small}, func() { d.Session = 1 - d.Session })
	ref := mila.EnvironmentRef{Session: []string{"a", "b"}[d.Session], Window: "gallery", Source: "synthetic-running-observation", Version: "1"}
	mila.EnvironmentCard(c, mila.EnvironmentOptions{Ref: ref, Summary: "Codex · Builder · node-b", Expanded: &d.Expanded, Preference: func(mila.EnvironmentRef, bool) { d.PreferenceChanges++ }, Values: []mila.ValueOptions{
		{Label: "Agent", Value: "Builder", Known: true, Detail: "运行身份实值 · 合成样本"}, {Label: "实际模型", Value: "claude-sonnet-4", Known: true}, {Label: "服务器", Value: "node-b", Known: true}, {Label: "CLI 版本", Missing: "未知", Detail: "当前运行观察未提供"}, {Label: "目录", Value: "/workspace/example", Known: true},
	}})
}
