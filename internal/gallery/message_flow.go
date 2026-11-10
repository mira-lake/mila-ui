package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"slices"
)

// messageFlowDemo owns synthetic objects; State/registration remain root-owned.
type messageFlowDemo struct {
	Flows        [2]*mila.MessageFlowState
	Target       int
	Question     questionDemo
	Media        activityDemo
	Last         string
	AppendSerial uint64
	Reduced      bool
}

func newMessageFlow() *messageFlowDemo {
	d := &messageFlowDemo{Question: newQuestions(), Media: newActivity()}
	for target := range d.Flows {
		ref := mila.MessageFlowRef{Program: "synthetic", Session: fmt.Sprint("flow-", target), Window: "gallery-1", Source: "saved", Version: "1"}
		f := mila.NewMessageFlow(ref)
		var rounds []mila.MessageRound
		for n := 1; n <= 9; n++ {
			id := fmt.Sprint("round-", n)
			records := []mila.MessageRecord{{Key: "user", Kind: mila.MessageUser, Text: fmt.Sprintf("第 %d 轮：检查消息过程与阅读位置。", n)}}
			count := 3
			if n == 9 {
				count = 54
			}
			for i := 0; i < count; i++ {
				ar := mila.ActivityRef{Session: ref.Session, Turn: id, Call: fmt.Sprint("call-", i), Window: ref.Window}
				card := &mila.ActivityState{Ref: ar, Source: "saved", Detail: mila.ActivityDetail{Complete: true, Result: mila.ActivityText{Text: "同名调用仍是独立原记录。", Coverage: mila.ActivityComplete}}}
				o := mila.ActivityOptions{Ref: ar, Source: card.Source, Name: "synthetic.inspect", Overview: fmt.Sprint("原记录 ", i+1), Status: "完成"}
				if i == 0 {
					o.PublicSummary = true
					o.Name = "官方公开摘要"
					card.Detail = mila.ActivityDetail{Complete: true, Summary: mila.ActivityText{Text: "先检查原顺序，再确认状态。", Coverage: mila.ActivityComplete}}
				}
				phase := mila.ProcessSucceeded
				if n == 9 && i == count-1 {
					phase = mila.ProcessRunning
					o.Status = "运行中"
				}
				if n == 9 && i == count-2 {
					phase = mila.ProcessWaiting
					o.Status = "等待回答"
				}
				if i == 1 && n == 3 {
					phase = mila.ProcessFailed
					o.Status = "工具失败"
				}
				records = append(records, mila.MessageRecord{Key: ar.Call, Kind: mila.MessageProcess, Phase: phase, Activity: card, ActivityOptions: o})
			}
			if n == 2 {
				media := d.Media.Cards[4].Detail.Parts[1].Media
				records = append(records, mila.MessageRecord{Key: "image", Kind: mila.MessageMedia, Media: media})
			}
			if n == 4 {
				records = append(records, mila.MessageRecord{Key: "question", Kind: mila.MessageSlot, Slot: func(c *ui.Context) {
					q := d.Question.model()
					mila.QuestionCard(c, &q.Draft, &q.State, mila.QuestionCardOptions{Ref: q.Draft.Ref, Title: "需要你的回答", Questions: questionItems(), CanAnswer: true, Answer: func(s mila.QuestionSnapshot) { d.Question.Sent = s; d.Last = "记录原问题回答意图" }})
				}})
			}
			if n == 5 {
				cs := &mila.CompressionState{Ref: mila.CompressionRef{Session: ref.Session, Round: id, Operation: "compression-1", Window: ref.Window}, Snapshot: mila.CompressionSnapshot{Phase: mila.CompressionComplete, Before: "128000 token", After: "24000 token", Elapsed: "2.4 秒", Detail: "已完成，正式记录待读取"}}
				records = append(records, mila.MessageRecord{Key: "compression", Kind: mila.MessageSlot, Slot: func(c *ui.Context) { mila.CompressionCard(c, cs, false) }})
			}
			records = append(records, mila.MessageRecord{Key: "body", Kind: mila.MessageAssistant, Text: "已核对原记录。**正文保持可读。**后续文字不改变前面的手动选择。", Reveal: mila.MessageReveal{Revision: "initial", Historical: true}, Copy: func() { d.Last = "单条正文复制意图" }})
			originalRound := id
			originalSession := ref.Session
			records[0].Revert = func() {
				d.Last = "回退意图：" + originalSession + "/" + originalRound + "；宿主确认原范围后执行"
			}
			records[len(records)-1].Fork = func() {
				d.Last = "分叉意图：" + originalSession + "/" + originalRound + "；保持原会话阅读"
			}
			r := mila.MessageRound{ID: id, Program: "Synthetic Program", Agent: "Agent A", Records: records, Terminal: n < 9, EndLoaded: n < 9, Live: n == 9}
			if n == 7 {
				er := mila.RoundErrorRef{Session: ref.Session, Thread: "thread", Round: id, Error: "error", Window: ref.Window}
				r.Error = &mila.RoundErrorState{Ref: er, Source: "native"}
				r.ErrorOptions = mila.RoundErrorOptions{Ref: er, Slot: er, Source: "native", SlotLoaded: true, Terminated: true, Summary: "原生确认：本轮终止；后续轮不移动此卡。"}
			}
			if r.Terminal {
				mr := mila.MetricsRef{Session: ref.Session, Thread: "thread", Round: id, Window: ref.Window}
				r.Metrics = &mila.MetricsOptions{Slot: mr, Snapshot: mila.MetricsSnapshot{Ref: mr, Terminal: true, Source: "合成原轮", Metrics: []mila.Metric{{ID: "model", Label: "模型", Known: true, Value: "合成"}, {ID: "total", Label: "Token", Known: true, Value: "0"}}}}
			}
			rounds = append(rounds, r)
		}
		f.Sync(ref, rounds)
		d.Flows[target] = f
	}
	return d
}
func (d *messageFlowDemo) View(c *ui.Context) {
	services := c.Services()
	for _, flow := range d.Flows {
		for i := range flow.Rounds {
			r := &flow.Rounds[i]
			for j := range r.Records {
				p := &r.Records[j]
				if p.Kind == mila.MessageAssistant && p.Copy != nil {
					text := p.Text
					p.Copy = func() { services.WriteClipboard(text); d.Last = "已复制单条原正文" }
				}
			}
		}
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		ui.Text(c, "消息、过程与原轮末").FontSize(mila.FontTitle).FontWeight(600)
		ui.Text(c, "九轮合成记录 · 完整原顺序 · 不执行真实业务").FontSize(mila.FontCaption)
		f := d.Flows[d.Target]
		mila.ActionGroup(c).Children(func() {
			for _, m := range []struct {
				label string
				mode  mila.MessageMode
			}{{"normal", mila.MessageNormal}, {"thinking", mila.MessageThinking}, {"verbose", mila.MessageVerbose}} {
				action(c, "flow-"+m.label, m.label, mila.ButtonStyle{Variant: mila.Quiet}, func() { f.SetMode(m.mode) })
			}
			action(c, "flow-target", "切换对象", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.Target = 1 - d.Target })
			action(c, "flow-append", "追加合成正文", mila.ButtonStyle{Variant: mila.Quiet}, func() { d.appendBody(f) })
			ui.Checkbox(c, &d.Reduced, "减少动画")
		})
		mila.ActionGroup(c).Children(func() {
			for _, v := range []struct {
				label string
				fold  mila.ProcessFold
			}{{"不自动收起", mila.ProcessKeep}, {"每项结束归组", mila.ProcessOnFinish}, {"下一正文归组", mila.ProcessOnBody}} {
				action(c, "flow-fold-"+v.label, v.label, mila.ButtonStyle{Variant: mila.Quiet}, func() { f.SetFold(v.fold) })
			}
		})
		for target, flow := range d.Flows {
			c.Key(flow.Ref)
			ui.Column(c).FillWidth().MinWidth(0).Hidden(target != d.Target).Children(func() {
				mila.MessageFlow(c, flow, mila.MessageFlowOptions{BodyRenderer: mila.RevealMessageBody, ReduceMotion: d.Reduced})
			})
		}
		ui.Text(c, d.Last).FontSize(mila.FontCaption)
	})
}

// appendBody is an explicit accepted synthetic event, not a rendering heuristic.
func (d *messageFlowDemo) appendBody(f *mila.MessageFlowState) {
	if len(f.Rounds) == 0 {
		return
	}
	rounds := slices.Clone(f.Rounds)
	last := &rounds[len(rounds)-1]
	last.Records = slices.Clone(last.Records)
	for i := len(last.Records) - 1; i >= 0; i-- {
		p := &last.Records[i]
		if p.Kind != mila.MessageAssistant {
			continue
		}
		d.AppendSerial++
		p.Text += " 本次接受的新尾文字，原正文和原选择保留。"
		p.Reveal.Revision = fmt.Sprint("accepted-", d.AppendSerial)
		p.Reveal.AppendTail, p.Reveal.Historical, p.Reveal.Flush = true, false, false
		if f.Sync(f.Ref, rounds) {
			d.Last = "已接受合成追加 " + p.Reveal.Revision
		}
		return
	}
}
