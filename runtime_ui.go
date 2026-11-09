package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
)

// RuntimeRef identifies a global resource source and original window incarnation.
type RuntimeRef struct{ Program, Window, Source, Version string }

// RuntimeRead identifies one sample request, not a process operation.
type RuntimeRead struct {
	Ref        RuntimeRef
	Request    string
	Generation uint64
}

// RuntimeTask retains task ownership even when process mapping/metrics are absent.
type RuntimeTask struct {
	Ref                             TaskRef
	Program, Session, Title, Status string
}

// RuntimeResource is one shared resource, counted once. PSS is never RSS.
// Numeric values are caller observations; Known distinguishes zero from missing.
type RuntimeResource struct {
	ID, Title, Process, Purpose, StartedBy, Users, SharedScope string
	PSSBytes, CPU                                              float64
	PSSKnown, CPUKnown                                         bool
	Tasks                                                      []RuntimeTask
	CanEnd                                                     bool
	EndRequest, EndStatus                                      string // unknown only exposes original-request checking
}

// RuntimeState retains the last successful sample through refresh and failure.
type RuntimeState struct {
	Ref                                   RuntimeRef
	Rows                                  []RuntimeResource
	SampledAt, Error                      string
	Loaded, Loading, SortCPU, MetricsOpen bool
	Expanded                              map[string]bool
	Scroll                                ui.ScrollState
	pending                               RuntimeRead
	generation                            uint64
	active                                bool
}

func (s *RuntimeState) Begin(request string) RuntimeRead {
	s.generation++
	s.active = true
	s.Loading = true
	s.Error = ""
	s.pending = RuntimeRead{s.Ref, request, s.generation}
	return s.pending
}

// Apply accepts real successful empty samples. Failure preserves rows and time.
func (s *RuntimeState) Apply(r RuntimeRead, rows []RuntimeResource, at, readError string) bool {
	if !s.active || r != s.pending || r.Ref != s.Ref || !s.Loading {
		return false
	}
	s.Loading = false
	s.Error = readError
	if readError == "" {
		s.Rows = slices.Clone(rows)
		s.SampledAt = at
		s.Loaded = true
	}
	return true
}

// Close invalidates sampling reads; it never terminates a resource.
func (s *RuntimeState) Close() { s.active = false; s.generation++; s.Loading = false }

// RuntimeIntent captures the single original resource or task at activation.
type RuntimeIntent struct {
	Ref                                RuntimeRef
	Resource, Process, Action, Request string
	Task                               RuntimeTask
}
type RuntimeOptions struct {
	Header  PanelHeaderOptions
	Refresh func()
	Intent  func(RuntimeIntent)
}

// RuntimeOverview uses the shared C header and native scroll/disclosures.
func RuntimeOverview(c *ui.Context, s *RuntimeState, o RuntimeOptions) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		h := o.Header
		if h.Title == "" {
			h.Title = "运行总览"
		}
		closeHost := h.Close
		h.Close = func() {
			s.Close()
			if closeHost != nil {
				closeHost()
			}
		}
		PanelHeader(c, h)
		ui.Scroll(c).TrackScroll(&s.Scroll).FillWidth().Grow(1).MinHeight(0).Padding(SpaceControl).Gap(SpaceControl).Children(func() {
			QueryBar(c, func() {
				StyleButton(c, ui.Button(c, "按 PSS"), ButtonStyle{Variant: Quiet}).Selected(!s.SortCPU).OnClick(func() { s.SortCPU = false })
				StyleButton(c, ui.Button(c, "按 CPU"), ButtonStyle{Variant: Quiet}).Selected(s.SortCPU).OnClick(func() { s.SortCPU = true })
				StyleButton(c, ui.Button(c, "刷新采样"), ButtonStyle{}).Disabled(s.Loading || o.Refresh == nil).OnClick(o.Refresh)
			})
			StableValue(c, ValueOptions{Label: "有效采样时间", Value: s.SampledAt, Known: s.Loaded, Missing: "尚未采样"})
			CollectionNotice(c, CollectionStatus{Count: len(s.Rows), Unknown: !s.Loaded, Loading: s.Loading, Error: s.Error})
			rows := runtimeSorted(s.Rows, s.SortCPU)
			if s.Expanded == nil {
				s.Expanded = map[string]bool{}
			}
			for _, r := range rows {
				c.Key(r.ID)
				open := s.Expanded[r.ID]
				InfoCard(c).FillWidth().MinWidth(0).Children(func() {
					ui.Text(c, r.Title).FontWeight(600).Selectable()
					QueryBar(c, func() {
						StableValue(c, ValueOptions{Label: "内存 · PSS", Value: fmt.Sprintf("%.1f MiB", r.PSSBytes/(1024*1024)), Known: r.PSSKnown, Missing: "未知"})
						StableValue(c, ValueOptions{Label: "CPU · 单核", Value: fmt.Sprintf("%.1f%%", r.CPU), Known: r.CPUKnown, Missing: "未知"})
					})
					ui.Text(c, r.Purpose).FontSize(FontCaption).Selectable()
					ui.Collapsible(c, "资源详情与活任务", &open, func() {
						for _, v := range []struct{ label, value string }{{"用途", r.Purpose}, {"启动来源", r.StartedBy}, {"使用者", r.Users}, {"共享范围", r.SharedScope}, {"原进程", r.Process}} {
							StableValue(c, ValueOptions{Label: v.label, Value: v.value, Known: v.value != "", Missing: "未知／未提供"})
						}
						for _, task := range r.Tasks {
							c.Key(task.Ref)
							ui.Text(c, task.Title+" · "+task.Status).Selectable()
							snap := RuntimeIntent{Ref: s.Ref, Resource: r.ID, Process: r.Process, Action: "locate", Task: task}
							StyleButton(c, ui.Button(c, "进入会话 · "+task.Title), ButtonStyle{Variant: Quiet}).Disabled(o.Intent == nil).OnClick(func() { o.Intent(snap) })
						}
						action, label := "end", "结束此进程"
						if r.EndStatus == "unknown" {
							action, label = "check-end", "核对此原请求"
						}
						snap := RuntimeIntent{Ref: s.Ref, Resource: r.ID, Process: r.Process, Action: action, Request: r.EndRequest}
						disabled := o.Intent == nil || s.Loading || s.Error != "" || !s.Loaded || !s.active || !r.CanEnd || r.Process == ""
						if action == "check-end" {
							disabled = o.Intent == nil || r.EndRequest == ""
						}
						if r.EndStatus == "running" {
							disabled = true
						}
						StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Danger}).Disabled(disabled).OnClick(func() { o.Intent(snap) })
						if r.EndStatus != "" {
							ui.Text(c, "结束请求 · "+r.EndStatus).Role(ui.RoleStatus)
						}
					})
					s.Expanded[r.ID] = open
				})
			}
			ui.Collapsible(c, "计量口径", &s.MetricsOpen, func() {
				ui.Text(c, "PSS 与单核 CPU 来自调用方有效采样；未知不补零，不以 RSS 替代。共享资源仅列一次，任务归属独立于计量。结束进程不等于取消任务或释放会话。").Selectable()
			})
		})
	})
}
func runtimeSorted(rows []RuntimeResource, cpu bool) []RuntimeResource {
	out := slices.Clone(rows)
	slices.SortStableFunc(out, func(a, b RuntimeResource) int {
		av, bv, ak, bk := a.PSSBytes, b.PSSBytes, a.PSSKnown, b.PSSKnown
		if cpu {
			av, bv, ak, bk = a.CPU, b.CPU, a.CPUKnown, b.CPUKnown
		}
		if ak != bk {
			if ak {
				return -1
			}
			return 1
		}
		if !ak {
			return 0
		}
		if av > bv {
			return -1
		}
		if av < bv {
			return 1
		}
		return 0
	})
	return out
}
