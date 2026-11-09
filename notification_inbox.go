package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// InboxRef is global, independent of the currently selected session.
type InboxRef struct{ Program, Window, Source, Version string }

// InboxRead binds one list/detail read to its original notification and generation.
type InboxRead struct {
	Ref                   InboxRef
	Notification, Request string
	Generation            uint64
}

// NotificationExit preserves actual independent delivery outcomes.
// State is success, skipped, failed, unknown or running; only failed is retryable.
type NotificationExit struct{ ID, Label, State, Detail string }

// Notification contains only original facts. Kind is failed, unknown,
// persistent or read-error for inbox eligibility; normal notifications are excluded.
type Notification struct {
	ID, Kind, Title, Time, Source, Operation, BusinessStatus, Body string
	Read                                                           bool
	Exits                                                          []NotificationExit
}

func (n Notification) Exceptional() bool {
	return n.Kind == "failed" || n.Kind == "unknown" || n.Kind == "persistent" || n.Kind == "read-error"
}

// InboxState retains independent global query, list and original detail caches.
type InboxState struct {
	Ref                        InboxRef
	Query, Kind, Tab, Selected string
	Rows                       []Notification
	Total                      int
	Loaded, Loading, Open      bool
	Error                      string
	Details                    map[string]Notification
	DetailErrors               map[string]string
	DeliveryOpen               map[string]bool
	DetailScroll               map[string]*ui.ScrollState
	Scroll                     ui.ScrollState
	Raw                        map[string]*ui.ScrollState
	generation                 uint64
	list                       InboxRead
	reads                      map[string]InboxRead
}

// BeginList is called once on entry or explicit refresh/query/page intent.
func (s *InboxState) BeginList(request string) InboxRead {
	s.generation++
	s.Open = true
	s.Loading = true
	s.list = InboxRead{Ref: s.Ref, Request: request, Generation: s.generation}
	return s.list
}
func (s *InboxState) ApplyList(r InboxRead, rows []Notification, total int, readError string) bool {
	if !s.Open || !s.Loading || s.list != r || s.Ref != r.Ref {
		return false
	}
	s.Loading = false
	s.Error = readError
	if readError != "" {
		return true
	}
	s.Rows = nil
	for _, n := range rows {
		if n.Exceptional() {
			s.Rows = append(s.Rows, n)
		}
	}
	s.Total = total
	s.Loaded = true
	return true
}
func (s *InboxState) BeginDetail(id, request string) InboxRead {
	s.generation++
	s.Open = true
	if s.reads == nil {
		s.reads = map[string]InboxRead{}
	}
	r := InboxRead{s.Ref, id, request, s.generation}
	s.reads[id] = r
	return r
}
func (s *InboxState) ApplyDetail(r InboxRead, n Notification, readError string) bool {
	if !s.Open || r.Ref != s.Ref || s.reads[r.Notification] != r || r.Notification != n.ID {
		return false
	}
	delete(s.reads, r.Notification)
	if s.DetailErrors == nil {
		s.DetailErrors = map[string]string{}
	}
	s.DetailErrors[n.ID] = readError
	if readError == "" {
		if !n.Exceptional() {
			return false
		}
		if s.Details == nil {
			s.Details = map[string]Notification{}
		}
		n.Exits = slices.Clone(n.Exits)
		s.Details[n.ID] = n
	}
	return true
}

// Close stops reading and rejects late results, retaining filters and content.
func (s *InboxState) Close() { s.Open = false; s.Loading = false; s.generation++; clear(s.reads) }

// InboxIntent never executes automatically. Retry-exits contains only failed IDs.
type InboxIntent struct {
	Ref                             InboxRef
	Notification, Operation, Action string
	Exits                           []string
}
type InboxOptions struct {
	Header       PanelHeaderOptions
	Page         *PageOptions
	QueryChanged func(query, kind, tab string)
	Refresh      func()
	ReadDetail   func(string)
	Intent       func(InboxIntent)
}

// NotificationInbox is the only exception surface; reading and mark-read never
// resend, restore business, or imply delivery success/user acknowledgement.
func NotificationInbox(c *ui.Context, s *InboxState, o InboxOptions) ui.Element {
	return ui.Column(c).Fill().MinWidth(0).Children(func() {
		h := o.Header
		if h.Title == "" {
			h.Title = "异常收件箱"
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
		if s.Selected != "" {
			if s.DetailScroll == nil {
				s.DetailScroll = map[string]*ui.ScrollState{}
			}
			if s.DetailScroll[s.Selected] == nil {
				s.DetailScroll[s.Selected] = &ui.ScrollState{}
			}
			scroll = s.DetailScroll[s.Selected]
		}
		ui.Scroll(c).TrackScroll(scroll).FillWidth().Grow(1).MinHeight(0).Padding(SpaceControl).Gap(SpaceControl).Children(func() {
			change := func() {
				if o.QueryChanged != nil {
					o.QueryChanged(s.Query, s.Kind, s.Tab)
				}
			}
			if s.Selected == "" {
				QueryBar(c, func() {
					for _, tab := range []string{"未读", "已读"} {
						c.Key(tab)
						StyleButton(c, ui.Button(c, tab), ButtonStyle{Variant: Quiet}).Selected(s.Tab == tab || (s.Tab == "" && tab == "未读")).OnClick(func() { s.Tab = tab; change() })
					}
					StyleInput(c, ui.TextInput(c, &s.Query).Label("搜索异常").Placeholder("搜索异常")).OnChange(change)
					for _, kind := range []string{"全部", "failed", "unknown", "persistent", "read-error"} {
						c.Key(kind)
						StyleButton(c, ui.Button(c, kind), ButtonStyle{Variant: Quiet}).Selected(s.Kind == kind).OnClick(func() { s.Kind = kind; change() })
					}
					StyleButton(c, ui.Button(c, "刷新异常"), ButtonStyle{}).Disabled(s.Loading || o.Refresh == nil).OnClick(o.Refresh)
				})
				CollectionNotice(c, CollectionStatus{Count: len(s.Rows), Loading: s.Loading, Unknown: !s.Loaded, Error: s.Error})
				for _, n := range s.Rows {
					if !n.Exceptional() {
						continue
					}
					c.Key(n.ID)
					StyleButton(c, ui.Button(c, n.Title+" · "+n.Kind), ButtonStyle{Variant: Quiet}).FillWidth().MinWidth(0).OnClick(func() {
						s.Selected = n.ID
						if o.ReadDetail != nil {
							o.ReadDetail(n.ID)
						}
					})
					ui.Text(c, n.Source+" · "+n.Time).FontSize(FontCaption).Selectable()
				}
				if o.Page != nil {
					Pagination(c, *o.Page)
				}
				return
			}
			StyleButton(c, ui.Button(c, "返回异常列表"), ButtonStyle{Variant: Quiet}).OnClick(func() { s.Selected = "" })
			id := s.Selected
			n, loaded := s.Details[id]
			CollectionNotice(c, CollectionStatus{Count: map[bool]int{true: 1, false: 0}[loaded], Unknown: !loaded, Loading: s.reads[id].Request != "", Error: s.DetailErrors[id]})
			StyleButton(c, ui.Button(c, "重读此通知"), ButtonStyle{Variant: Quiet}).Disabled(o.ReadDetail == nil).OnClick(func() { o.ReadDetail(id) })
			if !loaded {
				return
			}
			ui.Text(c, n.Title).FontSize(FontSection).FontWeight(600).Selectable()
			ui.Text(c, n.Source+" · "+n.Time).FontSize(FontCaption).Selectable()
			StableValue(c, ValueOptions{Label: "原业务（通知当时）", Value: n.BusinessStatus, Known: n.BusinessStatus != "", Detail: n.Operation})
			if s.Raw == nil {
				s.Raw = map[string]*ui.ScrollState{}
			}
			if s.Raw[id] == nil {
				s.Raw[id] = &ui.ScrollState{}
			}
			RawBlock(c, n.Body, s.Raw[id], 220)
			emit := func(action string, exits []string) {
				if o.Intent != nil {
					o.Intent(InboxIntent{s.Ref, n.ID, n.Operation, action, exits})
				}
			}
			QueryBar(c, func() {
				for _, a := range []struct{ id, label string }{{"check", "核对原操作（只读）"}, {"mark-read", "标记已读"}, {"hide-local", "本机隐藏提示"}, {"locate", "进入原来源"}} {
					c.Key(a.id)
					StyleButton(c, ui.Button(c, a.label), ButtonStyle{Variant: Quiet}).Disabled(o.Intent == nil).OnClick(func() { emit(a.id, nil) })
				}
			})
			if s.DeliveryOpen == nil {
				s.DeliveryOpen = map[string]bool{}
			}
			open := s.DeliveryOpen[id]
			ui.Collapsible(c, "各出口实际投递结果", &open, func() {
				failed := []string{}
				for _, exit := range n.Exits {
					c.Key(exit.ID)
					ui.Text(c, exit.Label+" · "+exit.State).FontWeight(500)
					ui.Text(c, exit.Detail).Selectable()
					if exit.State == "failed" {
						failed = append(failed, exit.ID)
					}
				}
				StyleButton(c, ui.Button(c, "仅重试失败出口"), ButtonStyle{}).Disabled(o.Intent == nil || len(failed) == 0).OnClick(func() { emit("retry-exits", slices.Clone(failed)) })
			})
			s.DeliveryOpen[id] = open
		})
	})
}
