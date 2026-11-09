package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

// proposalDemo owns local synthetic data. It never runs a model or writes files.
type proposalDemo struct {
	Objects                 [4]*mila.ProposalState
	Target, Version         int
	Sent                    mila.ProposalSnapshot
	Sends, Checks, Rejected int
	Last                    string
}

func newProposalDemo() *proposalDemo {
	d := &proposalDemo{}
	for target := 0; target < 2; target++ {
		for version := 0; version < 2; version++ {
			ref := mila.ProposalRef{Program: "synthetic", Session: fmt.Sprint("session-", target), Window: "window-1", Source: "plan", Request: fmt.Sprint("request-", version), Version: fmt.Sprint(version)}
			body := "# 阅读与审阅\n\n先保留原文，再讨论。\n\n## 重复同文\n\n先保留原文，再讨论。\n\n- **普通**：阅读回复。\n- **详细**：按需查看过程。\n\n```go\nfunc review() {}\n```\n\n[方案文件](sample:plan.md)\n"
			if version == 1 {
				body = "# 新版方案\n\n新版独立决定，旧版意见仍留在原版。\n\n先保留原文，再讨论。\n"
			}
			s := mila.NewProposalState(mila.ProposalDocument{Ref: ref, Title: fmt.Sprintf("阅读与审阅 · 方案 %d", version+1), Markdown: body, File: "sample:plan.md"}, true)
			// Explicit source fixture offsets, not a substitute for pointer selection.
			if version == 0 {
				start := len("# 阅读与审阅\n\n先保留原文，再讨论。\n\n## 重复同文\n\n")
				quote := "先保留原文，再讨论。"
				s.Collect(mila.ProposalRange{Ref: ref, Start: start, End: start + len(quote), Quote: quote}, "合成已收纳批注：这段很好，请保留。")
			}
			d.Objects[target*2+version] = s
		}
	}
	return d
}
func (d *proposalDemo) model() *mila.ProposalState { return d.Objects[d.Target*2+d.Version] }
func (d *proposalDemo) options() mila.ProposalOptions {
	return mila.ProposalOptions{CanModify: true, CanReject: true, CanExecuteCurrent: true, CanExecuteNew: true, Source: "本地合成材料 · 原会话／原版本", OpenLink: func(_ mila.ProposalDocument, url string) { d.Last = "链接意图：" + url }, Submit: func(p mila.ProposalSnapshot) { d.Sent = p; d.Sends++ }, Check: func(p mila.ProposalSnapshot) { d.Checks++; d.Last = fmt.Sprint("核对原操作 ", p.Action) }, OpenFile: func(p mila.ProposalDocument) { d.Last = "文件打开意图：" + p.File }}
}
func (d *proposalDemo) View(c *ui.Context) {
	s := d.model()
	ui.Column(c).Fill().MinWidth(0).Gap(mila.SpaceControl).Children(func() {
		ui.Text(c, "计划阅读与提案审阅").FontSize(mila.FontSection).FontWeight(600)
		ui.Text(c, "本地合成 · 自动选区批注与高亮待共同 reader 扩展").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		mila.ActionGroup(c).Children(func() {
			action(c, "proposal-object", "切换甲 / 乙", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
			action(c, "proposal-version", "旧版 / 新版", mila.ButtonStyle{}, func() { d.Version = 1 - d.Version })
			action(c, "proposal-readonly", "后续原生输入 / 有效提案", mila.ButtonStyle{}, func() { s.Eligible = !s.Eligible })
			for _, x := range []struct {
				label   string
				outcome mila.ProposalOutcome
			}{{"失败", mila.ProposalFailed}, {"unknown", mila.ProposalUnknown}, {"成功", mila.ProposalDone}} {
				action(c, "proposal-reply-"+x.label, "合成回包："+x.label, mila.ButtonStyle{Disabled: d.Sent.Action == 0}, func() {
					if !d.model().Apply(d.Sent, x.outcome, "手动合成回执") {
						d.Rejected++
					}
				})
			}
		})
		ui.Text(c, fmt.Sprintf("提交 %d · 核对 %d · 拒绝旧回包 %d · %s", d.Sends, d.Checks, d.Rejected, d.Last)).FontSize(mila.FontCaption)
		w, _ := c.Size()
		narrow := w < 720
		// Every version retains its keyed native editors and independent scroll.
		for i, state := range d.Objects {
			c.Key(fmt.Sprint("proposal-object-", i))
			ui.Row(c).AlignItems(ui.Stretch).Hidden(state != s).FillWidth().Grow(1).MinHeight(0).MinWidth(0).Gap(mila.SpaceControl).Children(func() {
				c.Key("card")
				ui.Scroll(c).Hidden((narrow || state.Expanded) && state.Open).Width(480).MaxWidth(w).Grow(1).MinWidth(0).Children(func() { mila.ProposalCard(c, state, d.options()) })
				c.Key("reader")
				ui.Column(c).Hidden(!state.Open).Grow(1).MinWidth(0).Children(func() { mila.ProposalReader(c, state, d.options()) })
			})
		}
	})
}
