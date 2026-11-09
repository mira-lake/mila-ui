package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

// TaskPanelRef is the original owner of a task organization, not its display tree.
type TaskPanelRef struct{ Program, Session, Window, Source, Version string }

// TaskPanelRead is captured before host I/O and returned to the original window.
type TaskPanelRead struct {
	Ref        TaskPanelRef
	Request    string
	Generation uint64
}

// TaskPanelGroup contains a host-filtered page. Total -1 means unknown.
// Attention lists actual organization IDs needing action, never inferred statuses.
type TaskPanelGroup struct {
	Rows      []TaskRow
	Attention []string
	Total     int
	Status    CollectionStatus
	Page      *PageOptions
}

// TaskPanelState belongs to one original session/window. Hidden state is retained.
type TaskPanelState struct {
	Ref                       TaskPanelRef
	Query, Source, Status     string
	History, Detail, Expanded bool
	Selected                  TaskRef
	Limits                    [2]int
	Lists                     [2]ui.ListState
	Groups                    [2]TaskPanelGroup
	SideWidth                 float32
	ListScroll                ui.ScrollState
	DetailScroll              map[TaskRef]*ui.ScrollState
	generation                uint64
	pending                   TaskPanelRead
	active                    bool
}

// Begin starts an explicit host read; rendering never calls it.
func (s *TaskPanelState) Begin(request string) TaskPanelRead {
	s.generation++
	s.active = true
	s.pending = TaskPanelRead{s.Ref, request, s.generation}
	return s.pending
}

// Apply adopts only the current original read, preserving selection and readers.
func (s *TaskPanelState) Apply(r TaskPanelRead, groups [2]TaskPanelGroup) bool {
	if !s.active || r != s.pending || r.Ref != s.Ref {
		return false
	}
	for i := range groups {
		if groups[i].Status.Error != "" {
			groups[i].Rows = s.Groups[i].Rows
			groups[i].Total = s.Groups[i].Total
			groups[i].Status.Count = len(groups[i].Rows)
		}
	}
	s.Groups = groups
	return true
}

// Close invalidates reads without stopping execution or clearing UI state.
func (s *TaskPanelState) Close() { s.active = false; s.generation++ }

// TaskPanelOptions supplies host queries and immediate original-detail slots.
// DetailBody should compose TaskDetail and the original Question/Approval state.
type TaskPanelOptions struct {
	Width         float32
	Sources       []string
	Statuses      []string
	StatusChanged func(string)
	Header        PanelHeaderOptions
	QueryChanged  func(query, source string)
	Read          func()
	Open          func(TaskRef)
	DetailBody    func(*ui.Context, TaskRef)
}

// TaskPanel composes the one C-area task surface. Normal widths navigate;
// only explicit expansion or a sufficiently wide container shows both panes.
func TaskPanel(c *ui.Context, s *TaskPanelState, o TaskPanelOptions) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		h := o.Header
		if h.Title == "" {
			h.Title = "任务"
		}
		h.Expanded = s.Expanded
		if h.Expand == nil {
			h.Expand = func() { s.Expanded = !s.Expanded }
		}
		closeHost := h.Close
		h.Close = func() {
			s.Close()
			if closeHost != nil {
				closeHost()
			}
		}
		PanelHeader(c, h)
		mode := SplitMain
		if s.Detail {
			mode = SplitSide
			if o.Width >= 1000 || (s.Expanded && o.Width >= 720) {
				mode = SplitBoth
			}
		}
		if s.SideWidth == 0 {
			s.SideWidth = 420
		}
		SplitLayout(c, SplitOptions{Width: o.Width, SideWidth: &s.SideWidth, Reset: 420, Mode: mode}, func() {
			ui.Scroll(c).TrackScroll(&s.ListScroll).FillWidth().Grow(1).MinHeight(0).Padding(SpaceControl).Gap(SpaceControl).Children(func() {
				QueryBar(c, func() {
					StyleInput(c, ui.TextInput(c, &s.Query).Placeholder("查找任务").Label("查找任务")).OnChange(func() {
						if o.QueryChanged != nil {
							o.QueryChanged(s.Query, s.Source)
						}
					})
					for _, source := range o.Sources {
						c.Key(source)
						StyleButton(c, ui.Button(c, source), ButtonStyle{Variant: Quiet}).Selected(s.Source == source).OnClick(func() {
							s.Source = source
							if o.QueryChanged != nil {
								o.QueryChanged(s.Query, s.Source)
							}
						})
					}
					for _, status := range o.Statuses {
						c.Key("status:" + status)
						StyleButton(c, ui.Button(c, status), ButtonStyle{Variant: Quiet}).Selected(s.Status == status).OnClick(func() {
							s.Status = status
							if o.StatusChanged != nil {
								o.StatusChanged(status)
							}
						})
					}
					StyleButton(c, ui.Button(c, "刷新任务"), ButtonStyle{Variant: Quiet}).Disabled(o.Read == nil).OnClick(o.Read)
				})
				for group := 0; group < 2; group++ {
					g := s.Groups[group]
					c.Key(group)
					title := "当前任务"
					if group == 1 {
						title = "之前的子代理／任务"
					}
					count := "数量未知"
					if g.Total >= 0 {
						count = fmt.Sprintf("%d 个组织", g.Total)
					}
					if group == 1 {
						StyleButton(c, ui.Button(c, title+" · "+count), ButtonStyle{Variant: Quiet}).OnClick(func() { s.History = !s.History })
						if !s.History {
							continue
						}
					} else {
						ui.Text(c, title+" · "+count).FontWeight(600)
					}
					CollectionNotice(c, g.Status)
					limit := s.Limits[group]
					if limit <= 0 {
						limit = 6
					}
					rows := taskPanelOrdered(g)
					visible := rows[:min(limit, len(rows))]
					TaskList(c, &s.Lists[group], TaskListOptions{Label: title, Rows: visible, Selected: s.Selected, Height: float32(min(len(visible), 6)) * 108, Open: func(ref TaskRef) {
						s.Selected = ref
						s.Detail = true
						if o.Open != nil {
							o.Open(ref)
						}
					}})
					if limit < len(rows) {
						StyleButton(c, ui.Button(c, "显示更多任务"), ButtonStyle{Variant: Quiet}).OnClick(func() { s.Limits[group] = limit + 12 })
					}
					if g.Page != nil {
						Pagination(c, *g.Page)
					}
				}
			})
		}, func() {
			if s.DetailScroll == nil {
				s.DetailScroll = map[TaskRef]*ui.ScrollState{}
			}
			if s.DetailScroll[s.Selected] == nil {
				s.DetailScroll[s.Selected] = &ui.ScrollState{}
			}
			ui.Scroll(c).TrackScroll(s.DetailScroll[s.Selected]).FillWidth().Grow(1).MinHeight(0).Padding(SpaceControl).Gap(SpaceControl).Children(func() {
				StyleButton(c, ui.Button(c, "返回任务列表"), ButtonStyle{Variant: Quiet}).OnClick(func() { s.Detail = false })
				if o.DetailBody != nil && s.Selected != (TaskRef{}) {
					c.Key(s.Selected)
					o.DetailBody(c, s.Selected)
				}
			})
		}).Grow(1).MinHeight(0)
	})
}
func taskPanelOrdered(g TaskPanelGroup) []TaskRow {
	wanted := make(map[string]bool, len(g.Attention))
	for _, id := range g.Attention {
		wanted[id] = true
	}
	out := make([]TaskRow, 0, len(g.Rows))
	for _, r := range g.Rows {
		if wanted[r.ID] {
			out = append(out, r)
		}
	}
	for _, r := range g.Rows {
		if !wanted[r.ID] {
			out = append(out, r)
		}
	}
	return out
}
