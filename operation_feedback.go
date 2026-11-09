package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
)

// OperationRef identifies the original business operation, including a global
// operation with no session. Never replace it with the current selection.
type OperationRef struct{ Program, Session, Window, Source, Version, Operation string }

// OperationFeedback is an authoritative projection, not a second operation log.
// State is failed/unknown for the directory; current dialogs may watch running.
type OperationFeedback struct {
	Ref                                                         OperationRef
	Title, State, Stage, Reason, Body                           string
	Local, FormalTakenOver, CanClear, CanCancelUnsent, CanRetry bool
}

// OperationRead binds list or original-operation reading to one source/window.
type OperationRead struct {
	Ref        OperationRef
	Request    string
	Generation uint64
}

// OperationIntent captures the exact original action; check is always read-only.
type OperationIntent struct {
	Ref        OperationRef
	Action     string
	Targets    []OperationRef
	Generation uint64
}

// OperationFeedbackState belongs to one global panel window or original dialog.
// Host source changes require Close and a separate state; never rebind in render.
type OperationFeedbackState struct {
	Ref                   OperationRef
	Rows                  []OperationFeedback
	Selected              OperationRef
	Details               map[OperationRef]OperationFeedback
	Error                 string
	Loaded, Loading, Open bool
	DetailScroll          map[OperationRef]*ui.ScrollState
	Scroll                ui.ScrollState
	Raw                   map[OperationRef]*ui.ScrollState
	// ClearCandidates is supplied only after the host has read all history pages.
	// ClearTotal -1 means unknown; Scope describes the actual session/range.
	ClearCandidates        []OperationRef
	ClearTotal             int
	ClearComplete          bool
	ClearScope, ClearError string
	BusyAction             string
	pending                OperationRead
	detailReads            map[OperationRef]OperationRead
	generation             uint64
	batch                  OperationIntent
}

func (s *OperationFeedbackState) Begin(request string) OperationRead {
	s.generation++
	s.Open = true
	s.Loading = true
	s.pending = OperationRead{s.Ref, request, s.generation}
	return s.pending
}
func (s *OperationFeedbackState) Apply(r OperationRead, rows []OperationFeedback, readError string) bool {
	if !s.Open || !s.Loading || r != s.pending || r.Ref != s.Ref {
		return false
	}
	s.Loading = false
	s.Error = readError
	if readError != "" {
		return true
	}
	s.Loaded = true
	s.Rows = nil
	for _, v := range rows {
		if v.Local && v.FormalTakenOver {
			delete(s.Details, v.Ref)
			if s.Selected == v.Ref {
				s.Selected = OperationRef{}
			}
		}
		if (v.State == "failed" || v.State == "unknown") && !(v.Local && v.FormalTakenOver) {
			s.Rows = append(s.Rows, v)
		}
	}
	return true
}
func (s *OperationFeedbackState) BeginDetail(ref OperationRef, request string) OperationRead {
	s.generation++
	s.Open = true
	if s.detailReads == nil {
		s.detailReads = map[OperationRef]OperationRead{}
	}
	r := OperationRead{ref, request, s.generation}
	s.detailReads[ref] = r
	return r
}
func (s *OperationFeedbackState) ApplyDetail(r OperationRead, v OperationFeedback, readError string) bool {
	if !s.Open || r.Ref != v.Ref || s.detailReads[v.Ref] != r || (s.Ref.Session != "" && r.Ref.Session != s.Ref.Session) || r.Ref.Program != s.Ref.Program || r.Ref.Window != s.Ref.Window || r.Ref.Source != s.Ref.Source || r.Ref.Version != s.Ref.Version {
		return false
	}
	delete(s.detailReads, v.Ref)
	s.Error = readError
	if readError == "" {
		if s.Details == nil {
			s.Details = map[OperationRef]OperationFeedback{}
		}
		s.Details[v.Ref] = v
	}
	return true
}

// Close ends observation only. A source switch also invalidates a batch receipt.
func (s *OperationFeedbackState) Close() {
	s.Open = false
	s.Loading = false
	s.generation++
	clear(s.detailReads)
	s.BusyAction = ""
	s.batch = OperationIntent{}
}

// StartClear creates a detached exact batch snapshot. Unknown/incomplete history
// cannot be presented as zero. Host executes each item with source-change checks.
func (s *OperationFeedbackState) StartClear() (OperationIntent, bool) {
	if !s.Open || s.BusyAction != "" || !s.ClearComplete || s.ClearTotal < 0 || s.ClearTotal != len(s.ClearCandidates) || len(s.ClearCandidates) == 0 {
		return OperationIntent{}, false
	}
	for _, r := range s.ClearCandidates {
		if r.Source != s.Ref.Source || r.Version != s.Ref.Version || r.Window != s.Ref.Window || r.Session != s.Ref.Session || r.Program != s.Ref.Program {
			return OperationIntent{}, false
		}
	}
	s.generation++
	s.batch = OperationIntent{Ref: s.Ref, Action: "clear-local-batch", Targets: slices.Clone(s.ClearCandidates), Generation: s.generation}
	s.BusyAction = "clear-local-batch"
	out := s.batch
	out.Targets = slices.Clone(out.Targets)
	return out, true
}

// FinishClear removes only confirmed cleared items; failures stay actionable.
func (s *OperationFeedbackState) FinishClear(sent OperationIntent, cleared []OperationRef, clearError string) bool {
	if !s.Open || s.Ref != sent.Ref || s.batch.Ref != sent.Ref || s.batch.Generation != sent.Generation || s.BusyAction != "clear-local-batch" || !slices.Equal(s.batch.Targets, sent.Targets) {
		return false
	}
	s.BusyAction = ""
	s.ClearError = clearError
	for _, r := range cleared {
		if !slices.Contains(sent.Targets, r) {
			continue
		}
		s.ClearCandidates = slices.DeleteFunc(s.ClearCandidates, func(v OperationRef) bool { return v == r })
		s.Rows = slices.DeleteFunc(s.Rows, func(v OperationFeedback) bool { return v.Ref == r && v.Local })
		delete(s.Details, r)
	}
	s.ClearTotal = len(s.ClearCandidates)
	s.batch = OperationIntent{}
	return true
}

// OperationFeedbackOptions separates read/observe events from explicit actions.
// The host owns short original-operation subscriptions and stops them on
// terminal/close. No polling or execution happens in this component.
type OperationFeedbackOptions struct {
	Header     PanelHeaderOptions
	Page       *PageOptions
	Refresh    func()
	ReadDetail func(OperationRef)
	Intent     func(OperationIntent)
}

func OperationFeedbackPanel(c *ui.Context, s *OperationFeedbackState, o OperationFeedbackOptions) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		h := o.Header
		if h.Title == "" {
			h.Title = "后台操作与本窗反馈"
		}
		closeHost := h.Close
		h.Close = func() {
			s.Close()
			if closeHost != nil {
				closeHost()
			}
		}
		PanelHeader(c, h)
		scroll := &s.Scroll
		if s.Selected != (OperationRef{}) {
			if s.DetailScroll == nil {
				s.DetailScroll = map[OperationRef]*ui.ScrollState{}
			}
			if s.DetailScroll[s.Selected] == nil {
				s.DetailScroll[s.Selected] = &ui.ScrollState{}
			}
			scroll = s.DetailScroll[s.Selected]
		}
		ui.Scroll(c).TrackScroll(scroll).FillWidth().Grow(1).MinHeight(0).Padding(SpaceControl).Gap(SpaceControl).Children(func() {
			StyleButton(c, ui.Button(c, "刷新原操作"), ButtonStyle{}).Disabled(s.Loading || o.Refresh == nil).OnClick(o.Refresh)
			CollectionNotice(c, CollectionStatus{Count: len(s.Rows), Unknown: !s.Loaded, Loading: s.Loading, Error: s.Error})
			if s.Selected == (OperationRef{}) {
				for _, v := range s.Rows {
					if v.Local && v.FormalTakenOver {
						continue
					}
					c.Key(v.Ref)
					StyleButton(c, ui.Button(c, v.Title+" · "+v.State), ButtonStyle{Variant: Quiet}).FillWidth().OnClick(func() {
						s.Selected = v.Ref
						if o.ReadDetail != nil {
							o.ReadDetail(v.Ref)
						}
					})
					ui.Text(c, v.Reason).Selectable()
				}
				if o.Page != nil {
					Pagination(c, *o.Page)
				}
				label := "全历史可清数量未知"
				if s.ClearComplete && s.ClearTotal >= 0 {
					label = fmt.Sprintf("%s · 全历史可清 %d 项", s.ClearScope, s.ClearTotal)
				}
				ui.Text(c, label).FontSize(FontCaption)
				StyleButton(c, ui.Button(c, "清除本机历史提示"), ButtonStyle{}).Disabled(o.Intent == nil || s.BusyAction != "" || !s.ClearComplete || s.ClearTotal <= 0 || s.ClearTotal != len(s.ClearCandidates)).OnClick(func() {
					if snap, ok := s.StartClear(); ok {
						o.Intent(snap)
					}
				})
				if s.ClearError != "" {
					ui.Text(c, s.ClearError).TextColor(c.Theme().Danger)
				}
				return
			}
			StyleButton(c, ui.Button(c, "返回操作列表"), ButtonStyle{Variant: Quiet}).OnClick(func() { s.Selected = OperationRef{} })
			v, ok := s.Details[s.Selected]
			if !ok {
				ui.Text(c, "原操作详情尚未取得").Role(ui.RoleStatus)
				return
			}
			if v.Local && v.FormalTakenOver {
				ui.Text(c, "已由正式异常接管")
				return
			}
			ui.Text(c, v.Title).FontSize(FontSection).FontWeight(600).Selectable()
			ui.Text(c, v.State+" · "+v.Stage).Role(ui.RoleStatus)
			ui.Text(c, v.Reason).Selectable()
			if s.Raw == nil {
				s.Raw = map[OperationRef]*ui.ScrollState{}
			}
			if s.Raw[s.Selected] == nil {
				s.Raw[s.Selected] = &ui.ScrollState{}
			}
			RawBlock(c, v.Body, s.Raw[s.Selected], 220)
			QueryBar(c, func() {
				StyleButton(c, ui.Button(c, "重读原操作"), ButtonStyle{Variant: Quiet}).Disabled(o.ReadDetail == nil).OnClick(func() { o.ReadDetail(v.Ref) })
				for _, a := range []struct {
					id, label string
					enabled   bool
				}{{"check", "核对原号（只读）", true}, {"clear-local", "清除此本机提示", v.Local && v.CanClear}, {"cancel-unsent", "取消确认未发", v.CanCancelUnsent && v.State != "unknown"}, {"retry", "明确重试原操作", v.CanRetry && v.State == "failed"}} {
					if !a.enabled {
						continue
					}
					c.Key(a.id)
					snap := OperationIntent{Ref: v.Ref, Action: a.id}
					StyleButton(c, ui.Button(c, a.label), ButtonStyle{Variant: Quiet}).Disabled(o.Intent == nil || s.BusyAction != "").OnClick(func() { s.BusyAction = a.id; o.Intent(snap) })
				}
			})
		})
	})
}
