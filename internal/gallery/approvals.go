package gallery

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

type approvalModel struct {
	Card    *mila.ApprovalState
	Details mila.ApprovalDetails
}
type approvalDemo struct {
	Kind                           int
	Target, Window                 int
	NoCapability, Mismatch         bool
	Models                         map[mila.ApprovalRef]*approvalModel
	Sent                           mila.ApprovalSnapshot
	Read                           mila.ApprovalRead
	Sends, Checks, Reads, Rejected int
}

func (d *approvalDemo) ref() mila.ApprovalRef {
	return mila.ApprovalRef{Session: "synthetic", Thread: fmt.Sprint("thread-", d.Target), Round: fmt.Sprint("round-", d.Target), Request: fmt.Sprintf("request-%d-%d", d.Kind, d.Target), Version: "1", Window: fmt.Sprint("window-", d.Window)}
}
func (d *approvalDemo) model() *approvalModel { return d.Models[d.ref()] }
func newApprovals() approvalDemo {
	d := approvalDemo{Models: make(map[mila.ApprovalRef]*approvalModel)}
	for k := 0; k < 3; k++ {
		for t := 0; t < 2; t++ {
			for w := 0; w < 2; w++ {
				d.Kind, d.Target, d.Window = k, t, w
				ref := d.ref()
				r := mila.ApprovalRequest{Ref: ref, Kind: mila.ApprovalKind(k), CWD: "/workspace/mila-workbench", Reason: "检查改动并整理说明。此处为合成请求，不执行真实业务。", NativeType: []string{"item/commandExecution/requestApproval", "item/fileChange/requestApproval", "item/permissions/requestApproval"}[k], Command: "npm run check && npm run build:workbench", Directory: "/workspace/mila-workbench/docs", Network: "允许访问网络", Read: "/workspace/mila-workbench", Write: "/workspace/mila-workbench/docs"}
				labels := []string{"允许本次", "允许本会话", "拒绝", "取消本轮"}
				values := []string{`"accept"`, `"acceptForSession"`, `"decline"`, `"cancel"`}
				if k == 2 {
					labels = []string{"仅本轮允许", "本会话允许", "不授予权限"}
					values = []string{`"turn"`, `"session"`, `"deny"`}
					r.Scopes = []mila.ApprovalScope{{ID: "read", Label: "仅文件只读 · /workspace/mila-workbench", Value: `{"read":["/workspace/mila-workbench"]}`}, {ID: "all", Label: "网络、项目只读及 docs 写入（原请求全部）", Value: `{"network":true,"read":["/workspace/mila-workbench"],"write":["/workspace/mila-workbench/docs"]}`}}
				}
				for i, l := range labels {
					a := mila.ApprovalAction{ID: fmt.Sprint("decision-", i), Label: l, Value: values[i]}
					if k == 2 && i < 2 {
						a.ScopeIDs = []string{"read", "all"}
					}
					r.Actions = append(r.Actions, a)
				}
				switch r.Kind {
				case mila.ApprovalCommand:
					r.Directory, r.Network, r.Read, r.Write = "", "", "", ""
				case mila.ApprovalFile:
					r.Command, r.CWD, r.Network, r.Read, r.Write = "", "", "", "", ""
				case mila.ApprovalPermissions:
					r.Command, r.Directory = "", ""
				}
				payload, _ := json.MarshalIndent(struct {
					Type      string                `json:"type"`
					Ref       mila.ApprovalRef      `json:"ref"`
					Command   string                `json:"command,omitempty"`
					CWD       string                `json:"cwd,omitempty"`
					Directory string                `json:"directory,omitempty"`
					Network   string                `json:"network,omitempty"`
					Read      string                `json:"read,omitempty"`
					Write     string                `json:"write,omitempty"`
					Reason    string                `json:"reason"`
					Actions   []mila.ApprovalAction `json:"availableDecisions"`
					Scopes    []mila.ApprovalScope  `json:"supportedScopes,omitempty"`
					Note      string                `json:"note"`
				}{r.NativeType, ref, r.Command, r.CWD, r.Directory, r.Network, r.Read, r.Write, r.Reason, r.Actions, r.Scopes, strings.Repeat("原请求内容 ", 35)}, "", "  ")
				r.Raw = string(payload)
				r.Coverage = mila.ApprovalComplete
				d.Models[ref] = &approvalModel{Card: mila.NewApprovalState(r), Details: mila.ApprovalDetails{Ref: ref, Source: "saved-original", Raw: r.Raw, Coverage: r.Coverage}}
			}
		}
	}
	d.Kind, d.Target, d.Window = 0, 0, 0
	return d
}
func (s *State) approvals(c *ui.Context) {
	d := &s.Approvals
	m := d.model()
	ui.Text(c, "命令、文件与权限审批").FontSize(mila.FontTitle).FontWeight(600)
	ui.Text(c, "原生同步回包 · 合成请求位于原轮次；同名不代表同一个请求。").TextColor(c.Theme().TextMuted)
	mila.ActionGroup(c).Children(func() {
		for k, l := range []string{"命令", "文件", "权限"} {
			action(c, fmt.Sprint("approval-kind-", k), l, mila.ButtonStyle{}, func() { d.Kind = k })
		}
		action(c, "approval-target", "切同名请求", mila.ButtonStyle{}, func() { d.Target = 1 - d.Target })
		action(c, "approval-window", "切窗口", mila.ButtonStyle{}, func() { d.Window = 1 - d.Window })
		action(c, "approval-no-cap", "切无能力", mila.ButtonStyle{}, func() { d.NoCapability = !d.NoCapability })
		action(c, "approval-mismatch", "切错误身份", mila.ButtonStyle{}, func() { d.Mismatch = !d.Mismatch })
	})
	ref := d.ref()
	if d.Mismatch {
		ref.Request = "wrong-original"
	}
	o := mila.ApprovalOptions{Ref: ref, CanSubmit: true, Details: &m.Details, Submit: func(snap mila.ApprovalSnapshot) { d.Sent = snap; d.Sends++ }, Check: func(mila.ApprovalRef, mila.ApprovalSnapshot) { d.Checks++ }, Read: func(token mila.ApprovalRead) { d.Read = token; d.Reads++ }}
	if d.NoCapability {
		o.Submit = nil
	}
	c.Key(d.ref())
	mila.ApprovalCard(c, m.Card, o)
	ui.Text(c, fmt.Sprintf("原请求 %s · %s · %s · %s", d.ref().Request, d.ref().Round, d.ref().Thread, d.ref().Window)).FontSize(mila.FontCaption)
	ui.Text(c, fmt.Sprintf("提交 %d · 核对 %d · 读取 %d · 拒绝旧回包 %d", d.Sends, d.Checks, d.Reads, d.Rejected)).FontSize(mila.FontCaption)
	mila.ActionGroup(c).Children(func() {
		for _, x := range []struct {
			label  string
			status mila.ApprovalStatus
		}{{"明确未提交", mila.ApprovalFailed}, {"未知", mila.ApprovalUnknown}, {"完成", mila.ApprovalResolved}, {"失效", mila.ApprovalInvalid}} {
			action(c, "approval-reply-"+x.label, "合成回包："+x.label, mila.ButtonStyle{}, func() {
				r := mila.ApprovalResult{Status: x.status, Retryable: x.status == mila.ApprovalFailed, HasDecision: x.status == mila.ApprovalResolved, Decision: d.Sent.Decision, Scope: d.Sent.Scope}
				if !m.Card.Accept(d.Sent, r) {
					d.Rejected++
				}
			})
		}
		action(c, "approval-other", "另一端已处理（缺实际决定）", mila.ButtonStyle{}, func() { m.Card.Observe(d.ref(), mila.ApprovalResult{Status: mila.ApprovalResolved}) })
		action(c, "approval-new-body", "同源新版详情", mila.ButtonStyle{}, func() { m.Details.Revise(m.Details.Revision + "+") })
		action(c, "approval-read-success", "详情完整回包", mila.ButtonStyle{}, func() {
			if !m.Details.Apply(d.Read, m.Card.Request().Raw, mila.ApprovalComplete, "") {
				d.Rejected++
			}
		})
		action(c, "approval-read-failure", "详情失败保旧", mila.ButtonStyle{}, func() {
			if !m.Details.Apply(d.Read, "", mila.ApprovalMissing, "合成读取失败 · 保留原内容") {
				d.Rejected++
			}
		})
	})
}
