package gallery

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type activityDemo struct {
	Cards        [5]*mila.ActivityState
	Options      [5]mila.ActivityOptions
	Pending      []mila.ActivityRead
	Intents      []mila.ActivityRead
	Last         string
	BodyRevision int
}

var syntheticActivityImage = sync.OnceValue(func() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 48, 32))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{217, 119, 87, 255}), image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(24, 0, 48, 32), image.NewUniform(color.RGBA{80, 124, 150, 255}), image.Point{}, draw.Src)
	return img
})

func newActivity() activityDemo {
	d := activityDemo{Last: "仅合成读意图；不执行工具"}
	for i := range d.Cards {
		ref := mila.ActivityRef{Session: "synthetic-session", Turn: "turn-4", Call: fmt.Sprint("call-", i), Window: "gallery-window-1"}
		d.Cards[i] = &mila.ActivityState{Ref: ref, Source: "synthetic-record"}
		d.Options[i] = mila.ActivityOptions{Ref: ref, Source: "synthetic-record", Name: "synthetic.inspect", Title: "synthetic.inspect", Overview: fmt.Sprintf("同名独立调用 %d · 原生名字保留", i+1), Status: "已完成"}
	}
	d.Cards[0].Detail = mila.ActivityDetail{Parameters: mila.ActivityText{Coverage: mila.ActivityComplete, Text: `{"path":"合成对象","same":1,"same":2,"n":123456789012345678901234567890}`, Language: "json", Saved: "全部参数"}, Result: mila.ActivityText{Label: "结果", Coverage: mila.ActivityMissing}, Output: mila.ActivityText{Coverage: mila.ActivityPartial, Range: "1–40 行", Saved: "总量未知", Text: strings.Repeat("合成输出 retained exact bytes **not Markdown** \\n\n", 40) + "PARTIAL-END"}}
	d.Cards[1].Detail = mila.ActivityDetail{Complete: true, Result: mila.ActivityText{Coverage: mila.ActivityEmpty}, Error: mila.ActivityText{Coverage: mila.ActivityComplete, Text: "synthetic error: supplied object unavailable\nexit code 1", Saved: "完整错误"}}
	d.Options[1].Status = "工具失败"
	d.Options[2].PublicSummary = true
	d.Options[2].Name = "官方公开思考摘要"
	d.Options[2].Title = "公开思考摘要"
	d.Options[2].Overview = "先核对正文与操作区，再检查窄屏阅读；这是调用方提供的公开摘要。"
	d.Cards[2].Detail = mila.ActivityDetail{Complete: true, Summary: mila.ActivityText{Coverage: mila.ActivityComplete, Text: d.Options[2].Overview, Saved: "完整公开摘要", Markdown: true}}
	d.Options[3].PublicSummary = true
	d.Options[3].Name = "公开摘要事件"
	d.Options[3].Title = "未提供公开摘要"
	d.Options[3].Overview = ""
	d.Options[3].Status = "无正文"
	d.Cards[3].Detail = mila.ActivityDetail{Complete: true, Summary: mila.ActivityText{Coverage: mila.ActivityEmpty}}
	media := mila.MediaItem{Ref: mila.MediaRef{Window: d.Cards[4].Ref.Window, Target: d.Cards[4].Ref.Call, Message: d.Cards[4].Ref.Turn, Position: "first"}, Name: "合成图.png", Metadata: "48 × 32 · 大小未知", Source: "原引用位置一", Picture: ui.NewBitmap(syntheticActivityImage())}
	repeat := media
	repeat.Ref.Position, repeat.Source = "repeat", "原引用位置二 · 同一图片的另一次引用"
	d.Options[4].Name, d.Options[4].Title, d.Options[4].Overview = "synthetic.capture", "原位图文详情", "文字与重复图片按原顺序显示"
	d.Cards[4].Detail = mila.ActivityDetail{Complete: true, Parts: []mila.ActivityPart{
		{ID: "before", Text: mila.ActivityText{Label: "图片前的原文", Text: "第一段原文在图片之前。", Coverage: mila.ActivityComplete}},
		{ID: "first", Media: &media},
		{ID: "between", Text: mila.ActivityText{Label: "两次引用之间的原文", Text: "这段原文仍在两次图片引用之间。", Coverage: mila.ActivityComplete}},
		{ID: "repeat", Media: &repeat},
		{ID: "after", Text: mila.ActivityText{Label: "图片后的原文", Text: "末段原文没有被图片挤到前面。", Coverage: mila.ActivityComplete}},
	}}
	return d
}
func (d *activityDemo) record(r mila.ActivityRead) {
	d.Pending = append(d.Pending, r)
	d.Intents = append(d.Intents, r)
	d.Last = "已捕获原调用读取意图 · " + r.Ref.Call
}
func (d *activityDemo) reply(kind string) {
	if len(d.Pending) == 0 {
		d.Last = "没有待读请求"
		return
	}
	r := d.Pending[0]
	d.Pending = d.Pending[1:]
	if kind == "wrong" {
		r.Ref.Window = "another-window"
	}
	accepted := false
	for _, s := range d.Cards {
		detail := s.Detail
		failure := ""
		switch kind {
		case "failure":
			failure = "合成读取中断；保留已加载正文"
		case "empty":
			detail.Result = mila.ActivityText{Coverage: mila.ActivityEmpty}
			detail.Output = mila.ActivityText{Coverage: mila.ActivityEmpty}
			detail.Complete = true
		case "partial":
			detail.Output.Text += "\n续读的合成范围"
			detail.Output.Coverage = mila.ActivityPartial
			detail.Output.Range = "1–41 行"
		default:
			detail.Result = mila.ActivityText{Coverage: mila.ActivityComplete, Text: fmt.Sprintf(`{"ok":true,"count":9007199254740993,"revision":%d}`, d.BodyRevision), Language: "json", Saved: "完整结果"}
			detail.Output.Coverage = mila.ActivityComplete
			detail.Output.Range = "完整窗口"
			detail.Output.Saved = "全部合成输出"
			detail.Complete = true
		}
		if s.Apply(r, detail, failure) {
			accepted = true
		}
	}
	d.Last = fmt.Sprintf("手动回包 %s · %s · 接收 %v", kind, r.Ref.Call, accepted)
}
func (s *State) activity(c *ui.Context) {
	d := &s.Activity
	ui.Text(c, "工具与公开思考详情").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "本地合成来源 · 同名各自保留 · 不执行工具或读取文件")
	mila.QueryBar(c, func() {
		for _, x := range []struct{ id, label string }{{"partial", "部分回包"}, {"complete", "完整回包"}, {"empty", "明确空回包"}, {"failure", "读取失败回包"}, {"wrong", "错窗回包"}} {
			x := x
			action(c, "activity-"+x.id, x.label, mila.ButtonStyle{Size: mila.Small}, func() { d.reply(x.id) })
		}
		action(c, "activity-new-body", "同调用新版正文", mila.ButtonStyle{Size: mila.Small}, func() {
			d.BodyRevision++
			d.Cards[0].InvalidateRead()
			d.Last = fmt.Sprintf("同调用正文版本 %d 待显式读取；旧内容及阅读状态保留", d.BodyRevision)
		})
		action(c, "activity-reset", "恢复合成样例", mila.ButtonStyle{Size: mila.Small}, func() { s.Activity = newActivity() })
	})
	ui.Text(c, d.Last).Role(ui.RoleStatus).FontSize(mila.FontCaption)
	for i, st := range d.Cards {
		o := d.Options[i]
		o.Read = d.record
		c.Key(st.Ref)
		mila.ActivityCard(c, st, o)
	}
}
