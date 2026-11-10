package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

// CommandOutputDemo is independently composable; the host registers its View.
// Update must enqueue on the original Window.Update, not the current window.
type CommandOutputDemo struct {
	Output  mila.CommandOutputState
	Pending mila.CommandOutputRead
	Scene   string
	Update  func(func())
}

func NewCommandOutputDemo(update func(func())) *CommandOutputDemo {
	d := &CommandOutputDemo{Update: update, Scene: "完整"}
	d.Output.Ref = mila.CommandOutputRef{Server: "synthetic-node", Session: "original", Command: "command-1", Request: "request-1", Source: "saved-output", Version: "1", Window: "demo-window"}
	d.setScene("完整")
	return d
}
func (d *CommandOutputDemo) setScene(scene string) {
	d.Scene = scene
	v := mila.CommandOutputData{Command: "synthetic-build --check", Cwd: "/sample/original", Text: "stdout 原文 **not Markdown**\r\n中文 👩‍💻\rprogress 100%\nEND", Coverage: mila.CommandComplete, ExitKnown: true}
	switch scene {
	case "长输出":
		v.Text = strings.Repeat("原始输出 / retained exact output 中文\r\n", 100) + "END-LONG"
	case "运行":
		v.Running = true
		v.ExitKnown = false
		v.Coverage = mila.CommandPartial
	case "未知":
		v.Text = ""
		v.Coverage = mila.CommandUnknown
		v.ExitKnown = false
	case "真空":
		v.Text = ""
		v.Coverage = mila.CommandEmpty
	case "失败":
		v.ExitCode = 7
		v.Error = "合成命令失败；原输出保留"
	case "截断":
		v.Coverage = mila.CommandTruncated
		v.Range = "前 4096 bytes；余量未知"
	}
	d.Output.Data = v
}
func (d *CommandOutputDemo) View(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		mila.PanelHeader(c, mila.PanelHeaderOptions{Title: "命令结果 · 独立原文阅读"})
		mila.QueryBar(c, func() {
			for _, scene := range []string{"完整", "长输出", "运行", "未知", "真空", "失败", "截断"} {
				c.Key(scene)
				mila.StyleButton(c, ui.Button(c, scene), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).OnClick(func() { d.setScene(scene) })
			}
		})
		c.Key(d.Output.Ref)
		mila.CommandOutput(c, &d.Output, mila.CommandOutputOptions{Ref: d.Output.Ref, Height: 360, ReadFull: func(q mila.CommandOutputRead) { d.Pending = q }})
		mila.QueryBar(c, func() {
			for _, kind := range []string{"完整回包", "失败回包", "错窗回包"} {
				c.Key(kind)
				mila.StyleButton(c, ui.Button(c, kind), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}).Disabled(d.Pending.Sequence == 0 || d.Update == nil).OnClick(func() {
					q := d.Pending
					data := d.Output.Data
					data.Text += "\nFULL-ORIGINAL-END"
					data.Coverage = mila.CommandComplete
					failure := ""
					if kind == "错窗回包" {
						q.Ref.Window = "other-window"
					}
					if kind == "失败回包" {
						failure = "合成完整读取失败"
					}
					d.Update(func() { ok := d.Output.Apply(q, data, failure); d.Scene = fmt.Sprintf("%s · 接受 %t", kind, ok) })
				})
			}
		})
		ui.Text(c, d.Scene).Role(ui.RoleStatus)
	})
}
func (d *CommandOutputDemo) Close() { d.Output.Close() }
