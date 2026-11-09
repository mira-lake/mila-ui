package mila

import (
	"github.com/egoist/mygo/ui"
	"reflect"
	"slices"
)

// ApprovalRef identifies one original native definition and window incarnation.
type ApprovalRef struct{ Session, Thread, Round, Request, Version, Window string }

func (r ApprovalRef) valid() bool {
	return r.Session != "" && r.Thread != "" && r.Round != "" && r.Request != "" && r.Version != "" && r.Window != ""
}

// ApprovalKind selects the three supported presentations, never protocol values.
type ApprovalKind uint8

const (
	ApprovalCommand ApprovalKind = iota
	ApprovalFile
	ApprovalPermissions
)

// ApprovalScope is a caller-supported exact native scope payload. Value is opaque
// JSON/text, never parsed or expanded by this library. Labels must describe it.
type ApprovalScope struct{ ID, Label, Value string }

// ApprovalAction retains an exact native decision. ScopeIDs lists the supported
// explicit choices; empty means no scope parameter. DisabledReason is visible.
type ApprovalAction struct {
	ID, Label, Value, DisabledReason string
	ScopeIDs                         []string
}

// ApprovalRequest is original caller evidence. Empty field values display as
// unknown. Network/Read/Write are native descriptions, not inferred from CWD.
// Raw is a locally stored request snapshot; it needs no remote reader.
type ApprovalRequest struct {
	Ref                                                               ApprovalRef
	Kind                                                              ApprovalKind
	NativeType, Reason, Command, CWD, Directory, Network, Read, Write string
	Actions                                                           []ApprovalAction
	Scopes                                                            []ApprovalScope
	Raw                                                               string
	Coverage                                                          ApprovalCoverage
}

func cloneApproval(r ApprovalRequest) ApprovalRequest {
	r.Actions = slices.Clone(r.Actions)
	for i := range r.Actions {
		r.Actions[i].ScopeIDs = slices.Clone(r.Actions[i].ScopeIDs)
	}
	r.Scopes = slices.Clone(r.Scopes)
	return r
}

// ApprovalStatus separates submission evidence from tool execution.
type ApprovalStatus uint8

const (
	ApprovalWaiting ApprovalStatus = iota
	ApprovalSubmitting
	ApprovalResolved
	ApprovalInvalid
	ApprovalUnknown
	ApprovalFailed // Explicitly confirmed not submitted; retry needs capability.
)

// ApprovalSnapshot is a detached immutable-intent value. Return it unchanged to
// Accept; retain Intent for durable retry/reconciliation in the host.
type ApprovalSnapshot struct {
	Request                            ApprovalRequest
	Intent                             uint64
	ActionID, Decision, ScopeID, Scope string
}

func cloneApprovalSnapshot(s ApprovalSnapshot) ApprovalSnapshot {
	s.Request = cloneApproval(s.Request)
	return s
}

// ApprovalResult contains actual evidence. Decision/Scope are actual history,
// never filled from the proposed action. Missing history stays unknown.
type ApprovalResult struct {
	Status                  ApprovalStatus
	Detail, Decision, Scope string
	HasDecision, Retryable  bool
}

// ApprovalState belongs to one original request/window. Use NewApprovalState,
// retain it while hidden, and Close on disposal. Methods run on the UI thread;
// asynchronous callers publish through the owning Window.Update. Do not copy.
type ApprovalState struct {
	request       ApprovalRequest
	result        ApprovalResult
	sent          ApprovalSnapshot
	serial        uint64
	closed        bool
	SelectedScope string
	CommandScroll ui.ScrollState
}

// NewApprovalState detaches the original fields and supported native values.
func NewApprovalState(r ApprovalRequest) *ApprovalState {
	return &ApprovalState{request: cloneApproval(r)}
}

// Request returns a detached original definition.
func (s *ApprovalState) Request() ApprovalRequest { return cloneApproval(s.request) }

// Result returns current caller evidence.
func (s *ApprovalState) Result() ApprovalResult { return s.result }

// Pending returns the original submitted snapshot, not the current selection.
func (s *ApprovalState) Pending() ApprovalSnapshot { return cloneApprovalSnapshot(s.sent) }
func (s *ApprovalState) choice(id string) (ApprovalAction, string, bool) {
	for _, a := range s.request.Actions {
		if a.ID == id && a.Value != "" && a.DisabledReason == "" {
			if len(a.ScopeIDs) == 0 {
				return a, "", true
			}
			for _, scope := range s.request.Scopes {
				if scope.ID == s.SelectedScope && slices.Contains(a.ScopeIDs, scope.ID) {
					return a, scope.Value, true
				}
			}
		}
	}
	return ApprovalAction{}, "", false
}

func (s *ApprovalState) valid() bool {
	r := s.request
	if !r.Ref.valid() || r.NativeType == "" || r.Kind > ApprovalPermissions {
		return false
	}
	actions := make(map[string]bool)
	scopes := make(map[string]bool)
	for _, scope := range r.Scopes {
		if scope.ID == "" || scope.Value == "" || scopes[scope.ID] {
			return false
		}
		scopes[scope.ID] = true
	}
	for _, a := range r.Actions {
		if a.ID == "" || a.Value == "" || actions[a.ID] {
			return false
		}
		actions[a.ID] = true
		for _, id := range a.ScopeIDs {
			if !scopes[id] {
				return false
			}
		}
	}
	return true
}

// Begin captures only a supported explicit action and selected scope.
func (s *ApprovalState) Begin(ref ApprovalRef, id string) (ApprovalSnapshot, bool) {
	if s.closed || !s.valid() || ref != s.request.Ref || s.result.Status != ApprovalWaiting {
		return ApprovalSnapshot{}, false
	}
	a, scope, ok := s.choice(id)
	if !ok {
		return ApprovalSnapshot{}, false
	}
	s.serial++
	scopeID := ""
	if len(a.ScopeIDs) > 0 {
		scopeID = s.SelectedScope
	}
	s.sent = ApprovalSnapshot{cloneApproval(s.request), s.serial, a.ID, a.Value, scopeID, scope}
	s.result = ApprovalResult{Status: ApprovalSubmitting}
	return s.Pending(), true
}

// Retry reuses the same native decision, request, scope and intent after explicit
// non-submission evidence. The host must still authorize the original operation.
func (s *ApprovalState) Retry() (ApprovalSnapshot, bool) {
	if s.closed || s.result.Status != ApprovalFailed || !s.result.Retryable || s.sent.Intent == 0 {
		return ApprovalSnapshot{}, false
	}
	s.result = ApprovalResult{Status: ApprovalSubmitting}
	return s.Pending(), true
}

// Observe accepts authoritative lifecycle evidence for the original ref, including
// another endpoint's resolution. Resolved/invalid instances never become active.
func (s *ApprovalState) Observe(ref ApprovalRef, r ApprovalResult) bool {
	if s.closed || ref != s.request.Ref || r.Status > ApprovalFailed || s.result.Status == ApprovalResolved || s.result.Status == ApprovalInvalid {
		return false
	}
	if r.Status == ApprovalWaiting && s.sent.Intent != 0 {
		return false
	}
	if r.Status == ApprovalFailed && s.sent.Intent == 0 {
		return false
	}
	s.result = r
	return true
}

// Accept rejects modified snapshots and late/wrong-target/duplicate receipts.
func (s *ApprovalState) Accept(sent ApprovalSnapshot, r ApprovalResult) bool {
	if sent.Intent == 0 || !approvalSnapshotEqual(sent, s.sent) || s.result.Status != ApprovalSubmitting && s.result.Status != ApprovalUnknown {
		return false
	}
	return s.Observe(sent.Request.Ref, r)
}
func approvalSnapshotEqual(a, b ApprovalSnapshot) bool {
	// The original definition is also part of the receipt identity.
	return a.Intent == b.Intent && a.ActionID == b.ActionID && a.Decision == b.Decision && a.ScopeID == b.ScopeID && a.Scope == b.Scope && reflect.DeepEqual(a.Request, b.Request)
}

// Close stops this window's acceptance, never cancels the native request.
func (s *ApprovalState) Close() { s.closed = true }

// ApprovalOptions supplies current original-request capabilities. Nil Submit
// renders no decision controls. CanSubmit must be revalidated by the host.
type ApprovalOptions struct {
	Ref         ApprovalRef
	CanSubmit   bool
	Unavailable string
	Submit      func(ApprovalSnapshot)
	Check       func(ApprovalRef, ApprovalSnapshot)
	Details     *ApprovalDetails
	Read        func(ApprovalRead)
}

// ApprovalCard composes three distinct read-only request bodies with explicit
// native action controls. Key the subtree by the original Ref, never the title.
func ApprovalCard(c *ui.Context, s *ApprovalState, o ApprovalOptions) ui.Element {
	r := s.request
	matched := o.Ref == r.Ref && s.valid() && !s.closed
	return InfoCard(c).FillWidth().MinWidth(0).Padding(20).Gap(SpaceControl).Children(func() {
		titles := []string{"命令执行确认", "文件修改确认", "权限请求"}
		title := "未知审批类型"
		if r.Kind <= ApprovalPermissions {
			title = titles[r.Kind]
		}
		ui.Text(c, title).FontSize(FontSection).FontWeight(600)
		labels := []string{"待审批", "正在提交 · 尚未确认处理", "已处理 · 只读记录", "原请求已失效", "结果未知 · 核对原请求", "明确未提交 · 原决定保留"}
		label := "状态未知"
		if s.result.Status <= ApprovalFailed {
			label = labels[s.result.Status]
		}
		ui.Text(c, label).FontSize(FontCaption).Role(ui.RoleStatus).TextColor(c.Theme().TextMuted)
		if !matched {
			ui.Text(c, "请求定义或窗口不匹配").TextColor(c.Theme().Danger)
		}
		if r.Reason != "" {
			ui.Text(c, r.Reason).Selectable().LineHeight(1.55)
		}
		fact := func(label, value string) {
			StableValue(c, ValueOptions{Label: label, Value: value, Known: value != "", Missing: "未知／未提供"})
		}
		switch r.Kind {
		case ApprovalCommand:
			c.Key("approval-command")
			if r.Command == "" {
				fact("命令", "")
			} else {
				RawBlock(c, r.Command, &s.CommandScroll, 88)
			}
			fact("工作目录", r.CWD)
		case ApprovalFile:
			fact("授权目录", r.Directory)
		case ApprovalPermissions:
			fact("工作目录", r.CWD)
			InfoCard(c).MinWidth(0).Children(func() { fact("访问网络", r.Network); fact("读取文件", r.Read); fact("修改文件", r.Write) })
		}
		if s.result.Status == ApprovalResolved {
			actual := "未提供实际决定"
			if s.result.HasDecision {
				actual = s.result.Decision
			}
			fact("实际决定", actual)
			if s.result.Scope != "" {
				fact("实际范围", s.result.Scope)
			}
		}
		if s.result.Detail != "" {
			ui.Text(c, s.result.Detail).Selectable().LineHeight(1.55)
		}
		if o.Unavailable != "" {
			ui.Text(c, o.Unavailable).TextColor(c.Theme().TextMuted)
		}
		enabled := matched && o.CanSubmit && s.result.Status == ApprovalWaiting && o.Submit != nil
		if len(r.Scopes) > 0 && s.result.Status == ApprovalWaiting && o.Submit != nil {
			ui.Text(c, "选择本次提交范围").FontWeight(500)
			ui.RadioGroup(c, func() {
				for _, scope := range r.Scopes {
					c.Key(scope.ID)
					ui.Radio(c, &s.SelectedScope, scope.ID, scope.Label).Disabled(!enabled)
				}
			}).Label("原生支持的范围")
		}
		ActionGroup(c).Children(func() {
			if o.Submit != nil && s.result.Status == ApprovalWaiting {
				for _, a := range r.Actions {
					_, _, ok := s.choice(a.ID)
					c.Key(a.ID)
					StyleButton(c, ui.Button(c, a.Label), ButtonStyle{Disabled: !enabled || !ok}).OnClick(func() {
						if snap, ok := s.Begin(o.Ref, a.ID); ok {
							o.Submit(snap)
						}
					})
					if a.DisabledReason != "" {
						ui.Text(c, a.DisabledReason).FontSize(FontCaption)
					}
				}
			}
			if o.Submit != nil && matched && s.result.Status == ApprovalFailed && s.result.Retryable {
				c.Key("approval-retry")
				StyleButton(c, ui.Button(c, "重试原决定"), ButtonStyle{Disabled: !o.CanSubmit}).OnClick(func() {
					if snap, ok := s.Retry(); ok {
						o.Submit(snap)
					}
				})
			}
			if o.Check != nil {
				c.Key("approval-check")
				StyleButton(c, ui.Button(c, "核原请求"), ButtonStyle{Disabled: !matched}).OnClick(func() { o.Check(r.Ref, s.Pending()) })
			}
		})
		if o.Details != nil {
			c.Key("approval-details")
			ApprovalRequestDetails(c, o.Details, r, o.Ref, o.Read)
		}
	})
}
