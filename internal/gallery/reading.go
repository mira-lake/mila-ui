package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	mila "github.com/mira-lake/mila-ui"
)

const readingSample = "# 合成阅读材料\n\n**结论。**后文紧邻中文，**“强调”**仍应加粗。\\*转义星号\\*与 `**代码。**后文` 保持字面。\n\n## 阅读顺序\n\n1. 保留原文\n2. 核对来源\n\n> 引用：阅读状态属于当前对象。\n\n[本地链接示例](sample:guide)\n\n| 字段 | 说明 |\n| --- | --- |\n| 甲 | **可靠。**后文 |\n| 乙 | `a_b` |\n\n### 真实语言围栏\n\n```go\nfunc greeting() string { return \"你好\" }\n```\n\n- [x] 合成完成项\n- [ ] 合成未完成项\n\n~~旧。~~新内容\n\n#### 四级标题\n\n第五与第六级如下。\n\n##### 五级标题\n\n###### 六级标题\n\n材料末尾。\n"
const jsonSample = `{"重复":1,"重复":2,"大整数":123456789012345678901234567890,"小数":1.230000000000000000001,"指数":1e+99,"转义":"\u4e2d\n","长行":"` + "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789" + `"}`

type readingObject struct {
	Source               string
	Raw                  bool
	Scroll, SourceScroll ui.ScrollState
	Markdown             markdown.Options
	Code                 editor.State
	Failure              string
}
type readingDemo struct {
	Objects                  [2]readingObject
	Target                   int
	JSONRaw                  bool
	JSON                     string
	JSONScroll               [2]ui.ScrollState
	RawScroll, PartialScroll ui.ScrollState
	Media                    int
	Last                     string
}

func newReading() *readingDemo {
	d := &readingDemo{JSON: jsonSample}
	for i := range d.Objects {
		o := &d.Objects[i]
		o.Source = readingSample
		if i == 1 {
			o.Source = "# 乙对象\n\n乙对象自己的合成正文。\n"
		}
		o.Markdown = mila.ReadingMarkdown()

		b := editor.NewBuffer("// 合成 Go 源码\npackage sample\n\n" + strings.Repeat("// "+strings.Repeat("long_line_", 24)+"\n", 60) + "// END 末尾\n")
		b.SetLanguage(editor.LanguageNamed("go"))
		o.Code = editor.State{Buffer: b, ReadOnly: true, KeepScrollbars: true, NoScrollPastEnd: true, Label: fmt.Sprintf("合成代码%d", i)}
	}
	return d
}
func (s *State) reading(c *ui.Context) {
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() { s.readingContent(c) })
}
func (s *State) readingContent(c *ui.Context) {
	d := s.Reading
	o := &d.Objects[d.Target]
	ui.Text(c, pageNames[s.Page]).FontSize(mila.FontTitle).FontWeight(600)
	text(c, "本地合成材料 · 不读取文件或网络", 12, mila.Colors(s.Dark).Tertiary)
	if s.Page == 23 {
		labels := []string{"可显示文字", "媒体元信息", "未提供正文", "不可读／不支持", "部分正文"}
		c.Key("media-status")
		label := labels[d.Media]
		ui.Select(c, &label, labels).Label("内容状态").OnChange(func() {
			for i, v := range labels {
				if v == label {
					d.Media = i
				}
			}
		})
		switch d.Media {
		case 0:
			ui.Text(c, "调用方提供的合成可读文字。").Selectable()
		case 1:
			ui.Text(c, "合成图片 · image/png · 640 × 480\n仅提供媒体元信息，未提供图像数据。").Selectable()
		case 2:
			ui.Text(c, "未提供正文")
		case 3:
			ui.Text(c, "此不透明对象无法显示正文")
		case 4:
			ui.Text(c, "部分内容 · 已提供第1—3行，后续未提供")
			c.Key("partial")
			mila.RawBlock(c, "首行\n保留已有内容\n第三行", &d.PartialScroll, 200)
		}
		return
	}
	mila.ActionGroup(c).KeepFocus().Children(func() {
		if s.Page != 22 {
			action(c, "reading-target", "切换甲 / 乙材料", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
		}
		if s.Page == 20 {
			action(c, "reading-mode", "渲染 / 源码", mila.ButtonStyle{}, func() { o.Raw = !o.Raw })
			action(c, "reading-append", "追加合成片段", mila.ButtonStyle{}, func() { o.Source += "\n追加中文片段。\n"; o.Failure = "" })
			action(c, "reading-failure", "模拟局部失败", mila.ButtonStyle{}, func() { o.Failure = "本地模拟读取失败；保留已有正文。" })
		}
	})
	if s.Page != 22 {
		ui.Text(c, fmt.Sprintf("当前材料：%s", []string{"甲", "乙"}[d.Target])).TextColor(c.Theme().TextMuted)
	}
	switch s.Page {
	case 20:
		if o.Failure != "" {
			ui.Text(c, o.Failure).TextColor(c.Theme().Danger)
		}
		// Keep both keyed branches mounted. Visibility preserves their native state.
		for i := range d.Objects {
			o := &d.Objects[i]
			c.Key(fmt.Sprintf("material-%d", i))
			ui.Column(c).Hidden(i != d.Target).FillWidth().MinWidth(0).Children(func() {
				c.Key("source")
				ui.Column(c).Hidden(!o.Raw).FillWidth().Children(func() { c.Key("exact-source"); mila.RawBlock(c, o.Source, &o.SourceScroll, 420) })
				c.Key("rendered")
				ui.Scroll(c).Hidden(o.Raw).TrackScroll(&o.Scroll).Height(420).FillWidth().MinWidth(0).Children(func() {
					o.Markdown.OnLink = func(url string) { d.Last = "本地链接意图：" + url }
					markdown.View(c, o.Source, &o.Markdown)
				})
			})
		}
		ui.Text(c, d.Last).TextColor(c.Theme().TextMuted)
	case 21:
		language := "未知（无高亮）"
		if o.Code.Buffer.Language() != nil {
			language = o.Code.Buffer.Language().Name
		}
		text(c, "声明语言："+language+" · 原生只读阅读", 14, c.Theme().TextMuted)
		action(c, "language", "Go / 未知语言", mila.ButtonStyle{}, func() {
			if o.Code.Buffer.Language() != nil {
				o.Code.Buffer.SetLanguage(nil)
			} else {
				o.Code.Buffer.SetLanguage(editor.LanguageNamed("go"))
			}
		})
		services := c.Services()
		action(c, "copy-code-source", "复制独立源码原文", mila.ButtonStyle{}, func() { services.WriteClipboard(o.Code.Buffer.String()); d.Last = "已复制合成源码" })
		c.Key(fmt.Sprintf("code-%d", d.Target))
		editor.View(c, &o.Code).FillWidth().MinWidth(0).Height(360)
		ui.Text(c, d.Last)
	case 22:
		mila.ActionGroup(c).KeepFocus().Children(func() {
			action(c, "json-mode", "格式化 / 原文", mila.ButtonStyle{}, func() { d.JSONRaw = !d.JSONRaw })
			action(c, "json-partial", "完整 / 截断 JSON", mila.ButtonStyle{}, func() {
				if d.JSON == jsonSample {
					d.JSON = jsonSample[:len(jsonSample)-2]
				} else {
					d.JSON = jsonSample
				}
			})
		})
		value, err := mila.FormatJSON(d.JSON)
		if err != nil {
			ui.Text(c, "JSON不完整或无效 · 显示原文").TextColor(c.Theme().Warning)
		}
		mode := 0
		if d.JSONRaw {
			value = d.JSON
			mode = 1
			ui.Text(c, "当前显示：原文")
		} else {
			ui.Text(c, "当前显示：格式化（不改变原文）")
		}
		for i := range 2 {
			c.Key(fmt.Sprintf("json-mode-%d", i))
			ui.Column(c).Hidden(i != mode).FillWidth().MinWidth(0).Children(func() {
				display := value
				if i == 1 {
					display = d.JSON
				} else {
					display, _ = mila.FormatJSON(d.JSON)
				}
				c.Key("json-content")
				mila.RawBlock(c, display, &d.JSONScroll[i], 300)
			})
		}
		c.Key("whitespace")
		mila.RawBlock(c, "任意原文（合成）\r\n\t保留制表符  尾空格  \n\\n 不是换行\nEND", &d.RawScroll, 140)
	}
}
