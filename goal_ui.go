package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
)

// GoalRef is the original goal observation, including source/version and window incarnation.
type GoalRef struct{ Program, Session, Goal, Window, Source, Version string }

// GoalPhase preserves the thirteen observed goal presentations. Unlimited is a
// native presentation; it must not be inferred from an unknown limit.
type GoalPhase string

const (
	GoalActive        GoalPhase = "active"
	GoalPausedRunning GoalPhase = "pausedRunning"
	GoalPaused        GoalPhase = "paused"
	GoalBlocked       GoalPhase = "blocked"
	GoalComplete      GoalPhase = "complete"
	GoalUnlimited     GoalPhase = "unlimited"
	GoalUsageLimited  GoalPhase = "usageLimited"
	GoalBudgetLimited GoalPhase = "budgetLimited"
	GoalEmpty         GoalPhase = "empty"
	GoalUnread        GoalPhase = "unread"
	GoalDisabled      GoalPhase = "disabled"
	GoalPending       GoalPhase = "pending"
	GoalUnknown       GoalPhase = "unknown"
)

// GoalDraft holds the one current unsubmitted edit. Limits stay exact native text.
type GoalDraft struct {
	Body, TokenLimit, TimeLimit string
	NoLimit                     bool
}

// GoalAction is a host-declared independent capability; pause does not stop a round.
type GoalAction struct{ ID, Label string }

// GoalIntent freezes the edit and original identity at explicit activation.
type GoalIntent struct {
	Ref     GoalRef
	Request uint64
	Action  string
	Draft   GoalDraft
}

// GoalSnapshot contains authoritative copy and exact values, never a UI timer.
// Notice is empty for ordinary continuation. WaitText may become “等待重试结果”
// only from a host update; rendering never sends, resumes or changes counts.
type GoalSnapshot struct {
	Ref                                                    GoalRef
	Phase                                                  GoalPhase
	Body, Status, Notice, WaitText, RoundModel, EditImpact string
	Used, Limit, Elapsed, Excess                           ValueOptions
	Operation                                              GoalIntent
	Actions                                                []GoalAction
}

// GoalState belongs to one original goal/window. Hide/close preserves draft;
// Dispose on permanent removal rejects pending receipts and releases host references.
type GoalState struct {
	Ref      GoalRef
	Draft    GoalDraft
	Editing  bool
	Feedback string
	pending  GoalIntent
	serial   uint64
	disposed bool
}

func NewGoalState(ref GoalRef, draft GoalDraft) *GoalState { return &GoalState{Ref: ref, Draft: draft} }

// Begin captures an intent without changing the observed goal state.
func (s *GoalState) Begin(action string) (GoalIntent, bool) {
	if s.disposed || s.pending.Request != 0 || action == "" || s.Ref.Window == "" {
		return GoalIntent{}, false
	}
	if action == "save" && strings.TrimSpace(s.Draft.Body) == "" {
		s.Feedback = "请填写目标"
		return GoalIntent{}, false
	}
	s.serial++
	s.pending = GoalIntent{s.Ref, s.serial, action, s.Draft}
	s.Feedback = "等待确认"
	return s.pending, true
}

// Resolve leaves edits intact on failure or unknown. Unknown keeps the original
// pending intent blocked; the host reconciles it through that same request.
func (s *GoalState) Resolve(i GoalIntent, unknown bool, failure string) bool {
	if s.disposed || i != s.pending || i.Ref != s.Ref || i.Request == 0 {
		return false
	}
	if unknown {
		s.Feedback = "结果未知，请核对原状态"
		return true
	}
	s.pending = GoalIntent{}
	s.Feedback = failure
	if failure == "" && i.Action == "save" {
		if s.Draft == i.Draft {
			s.Editing = false
		} else {
			s.Feedback = "较早修改已提交，当前稿尚未提交"
		}
	}
	return true
}
func (s *GoalState) Dispose() { s.disposed = true; s.pending = GoalIntent{} }

// GoalNotice is the compact original-observation stop/wait entry, independent of Working.
func GoalNotice(c *ui.Context, snapshot GoalSnapshot, open func(GoalRef)) ui.Element {
	if snapshot.Notice == "" {
		return ui.Element{}
	}
	return StyleButton(c, ui.Button(c, snapshot.Notice), ButtonStyle{Variant: Quiet, Size: Small, Disabled: open == nil}).FillWidth().OnClick(func() {
		if open != nil {
			open(snapshot.Ref)
		}
	})
}

// GoalDetails composes the common surface/fields. Host supplies legal actions
// (including clear only for complete), cancellation scope and native reset copy.
func GoalDetails(c *ui.Context, s *GoalState, o GoalSnapshot, send func(GoalIntent), check func(GoalIntent)) ui.Element {
	if s == nil || s.disposed || s.Ref != o.Ref {
		return ui.Element{}
	}
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		ui.Text(c, "/goal · 持续目标").FontWeight(600)
		ui.Text(c, o.Status).Role(ui.RoleStatus).Selectable()
		if s.Editing {
			c.Key("goal-body")
			SettingRow(c, FieldOptions{Label: "目标", FullWidth: true}, func() ui.Element { return StyleInput(c, ui.TextArea(c, &s.Draft.Body)).Height(120) })
			ui.Checkbox(c, &s.Draft.NoLimit, "不设上限")
			if !s.Draft.NoLimit {
				c.Key("goal-token")
				SettingRow(c, FieldOptions{Label: "任务 Token 上限", Stacked: true}, func() ui.Element { return StyleInput(c, ui.TextInput(c, &s.Draft.TokenLimit)) })
				c.Key("goal-time")
				SettingRow(c, FieldOptions{Label: "任务时限", Stacked: true}, func() ui.Element { return StyleInput(c, ui.TextInput(c, &s.Draft.TimeLimit)) })
			}
			ui.Text(c, o.EditImpact).FontSize(FontCaption).Selectable()
		} else {
			ui.Text(c, o.Body).LineHeight(1.55).Selectable()
			for n, v := range []ValueOptions{o.Used, o.Limit, o.Elapsed, o.Excess} {
				if v.Label != "" {
					c.Key(n)
					StableValue(c, v)
				}
			}
		}
		if o.WaitText != "" {
			ui.Text(c, o.WaitText).Role(ui.RoleStatus)
		}
		if o.RoundModel != "" {
			ui.Text(c, o.RoundModel).FontSize(FontCaption).Selectable()
		}
		if s.Feedback != "" {
			ui.Text(c, s.Feedback).Role(ui.RoleStatus)
		}
		ActionGroup(c).Children(func() {
			if s.Editing {
				c.Key("goal-return")
				StyleButton(c, ui.Button(c, "返回详情"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { s.Editing = false })
			}
			for _, a := range o.Actions {
				if o.Phase == GoalDisabled {
					continue
				}
				if a.ID == "clear" && o.Phase != GoalComplete {
					continue
				}
				c.Key(a.ID)
				StyleButton(c, ui.Button(c, a.Label), ButtonStyle{Size: Small, Disabled: send == nil || s.pending.Request != 0 || o.Phase == GoalUnknown || o.Phase == GoalPending}).OnClick(func() {
					if i, ok := s.Begin(a.ID); ok {
						send(i)
					}
				})
			}
			pending := s.pending
			if pending.Request == 0 && o.Operation.Ref == s.Ref {
				pending = o.Operation
			}
			if pending.Request != 0 && check != nil {
				c.Key("goal-check")
				StyleButton(c, ui.Button(c, "核对原状态"), ButtonStyle{Variant: Quiet, Size: Small}).OnClick(func() { check(pending) })
			}
		})
	})
}
