package mila

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// ContextEntry is one original input occurrence. ID is stable across revisions,
// never a title or index. Category is a non-overlapping host classification;
// Role and Kind preserve native names. Text, media and opaque facts are independent.
// Continuation is a host cursor, not a local disclosure limit.
type ContextEntry struct {
	ID, Title, Category, Role, Kind, Source, Detail, Continuation string
	Text                                                          ActivityText
	Media                                                         *MediaItem
	Opaque                                                        bool
}

// ContextDocument is a replacement reading window in original input order.
// Entry IDs must be nonempty and unique within this original document.
// Statistics and body availability are independent. Accounting describes the
// host's deduplication of instruction/skill categories; no content is reclassified.
type ContextDocument struct {
	Snapshot                       ContextSnapshot
	Entries                        []ContextEntry
	Body, Accounting, Continuation string
	Partial                        bool
}

// ContextLoad binds a read to the original snapshot, window and generation.
// Entry is empty for document reads; Cursor is empty for initial/refresh reads.
type ContextLoad struct {
	Read          ContextRead
	Generation    uint64
	Entry, Cursor string
	Refresh       bool
}

// ContextReaderOptions supplies actual capabilities. Reads must publish a full
// replacement document through the original Window.Update and Apply. Compress
// emits only an intent; its execution and confirmation belong to the host.
type ContextReaderOptions struct {
	Load     func(ContextLoad)
	Refresh  func(ContextLoad)
	Compress func(ContextRead)
}

type contextEntryState struct {
	open   bool
	reader activityReader
	handle ui.Handle
}

// ContextReaderState belongs to one program/session/window incarnation. Keep it
// while hidden or switching objects; do not copy after use. Close rejects pending
// reads, but retains loaded content, filters, disclosure and scroll.
type ContextReaderState struct {
	Query, Category, Role string
	Scroll                ui.ScrollState
	document              ContextDocument
	entries               map[string]*contextEntryState
	pending               ContextLoad
	generation            uint64
	loading, closed       bool
	failure, locate       string
	directory             bool
	anchor                string
	anchorOffset          float32
	restore               int
	restoreAt             time.Time
}

// NewContextReaderState initializes outside rendering. Supply an empty document
// with accurate provenance/body copy when initial reading has not succeeded.
func NewContextReaderState(d ContextDocument) *ContextReaderState {
	s := &ContextReaderState{entries: make(map[string]*contextEntryState)}
	s.document = contextReaderClone(d)
	return s
}

func contextReaderClone(d ContextDocument) ContextDocument {
	d.Snapshot.Categories = slices.Clone(d.Snapshot.Categories)
	d.Entries = slices.Clone(d.Entries)
	for i := range d.Entries {
		if d.Entries[i].Media != nil {
			m := *d.Entries[i].Media
			d.Entries[i].Media = &m
		}
	}
	return d
}

// Document returns detached slice/metadata values; bitmap resources remain shared.
func (s *ContextReaderState) Document() ContextDocument { return contextReaderClone(s.document) }

// Begin starts or supersedes an explicit read. Nonempty entry must name a loaded
// occurrence with a continuation cursor. refresh and continuation are distinct.
func (s *ContextReaderState) Begin(entry string, refresh bool) (ContextLoad, bool) {
	if s.closed {
		return ContextLoad{}, false
	}
	cursor := ""
	if !refresh {
		cursor = s.document.Continuation
		if entry != "" {
			found := false
			for _, e := range s.document.Entries {
				if e.ID == entry {
					cursor = e.Continuation
					found = true
					break
				}
			}
			if !found || cursor == "" {
				return ContextLoad{}, false
			}
		}
	}
	if refresh && entry != "" {
		return ContextLoad{}, false
	}
	s.generation++
	s.pending = ContextLoad{Read: ContextRead{Ref: s.document.Snapshot.Ref}, Generation: s.generation, Entry: entry, Cursor: cursor, Refresh: refresh}
	s.loading = true
	s.failure = ""
	return s.pending, true
}

// Apply accepts only the captured current read and original object/window. New
// snapshots may replace the same object's document. Failure retains all old data.
// A continuation must remain in its original snapshot/source/request.
func (s *ContextReaderState) Apply(r ContextLoad, d ContextDocument, failure string) bool {
	old, next := s.document.Snapshot.Ref, d.Snapshot.Ref
	if s.closed || !s.loading || r != s.pending || r.Read.Ref != old {
		return false
	}
	if failure == "" {
		if next.Program != old.Program || next.Session != old.Session || next.Window != old.Window {
			return false
		}
		if r.Cursor != "" && next != old {
			return false
		}
		seen := make(map[string]bool, len(d.Entries))
		for _, e := range d.Entries {
			if e.ID == "" || seen[e.ID] {
				return false
			}
			seen[e.ID] = true
		}
		s.document = contextReaderClone(d)
		if s.anchor != "" {
			s.restore = 1
		}
	}
	s.loading = false
	s.failure = failure
	return true
}

// Close invalidates reads without deleting retained reading state or executing a
// cancellation. Reopen permits new reads; pre-close tokens remain invalid.
func (s *ContextReaderState) Close()  { s.closed = true; s.loading = false; s.generation++ }
func (s *ContextReaderState) Reopen() { s.closed = false }

// Forget releases reader caches for authoritatively removed entries only. A
// partial window/filter/hide is not evidence of permanent deletion.
func (s *ContextReaderState) Forget(ids ...string) {
	for _, id := range ids {
		present := slices.ContainsFunc(s.document.Entries, func(e ContextEntry) bool { return e.ID == id })
		if !present {
			delete(s.entries, id)
		}
	}
}

// Locate reveals an exact loaded occurrence and clears filters only on explicit
// navigation. It never reads, executes, or redirects to another request.
func (s *ContextReaderState) Locate(r ContextRef, id string) bool {
	if r != s.document.Snapshot.Ref {
		return false
	}
	for _, e := range s.document.Entries {
		if e.ID == id {
			s.Query, s.Category, s.Role = "", "", ""
			s.restore = 0
			s.entry(id).open = true
			s.locate = id
			return true
		}
	}
	return false
}
func (s *ContextReaderState) entry(id string) *contextEntryState {
	if s.entries[id] == nil {
		s.entries[id] = &contextEntryState{}
	}
	return s.entries[id]
}

// ContextReader composes the accepted capacity track, native choices,
// collapsibles, shared Activity readers and MediaCard. Parent supplies a bounded
// height. Builds do no external reads and never automatically follow new content.
func ContextReader(c *ui.Context, s *ContextReaderState, o ContextReaderOptions) ui.Element {
	d := s.document
	query := strings.ToLower(strings.TrimSpace(s.Query))
	visible := make([]bool, len(d.Entries))
	for i, e := range d.Entries {
		visible[i] = (s.Category == "" || s.Category == "全部分类" || s.Category == e.Category) &&
			(s.Role == "" || s.Role == "全部角色" || s.Role == e.Role) &&
			(query == "" || strings.Contains(strings.ToLower(e.Title+"\n"+e.Role+"\n"+e.Kind+"\n"+e.Text.Text), query))
	}
	// Geometry comes from committed handles, never retained build elements.
	bounds := s.Scroll.Bounds(c)
	if s.restore == 1 {
		s.restore = 2
		s.restoreAt = c.Now()
		c.After(0)
	} else if s.restore == 2 {
		if c.Now().After(s.restoreAt) {
			if r := s.entries[s.anchor]; r != nil {
				b := r.handle.Bounds(c)
				if b.H > 0 && bounds.H > 0 {
					s.Scroll.Y += b.Y - bounds.Y - s.anchorOffset
				}
			}
			s.restore = 0
		} else {
			c.After(0)
		}
	} else if bounds.H > 0 {
		for i, e := range d.Entries {
			if r := s.entries[e.ID]; r != nil && visible[i] {
				b := r.handle.Bounds(c)
				if b.H > 0 && b.Y+b.H > bounds.Y {
					s.anchor = e.ID
					s.anchorOffset = b.Y - bounds.Y
					break
				}
			}
		}
	}
	return ui.Column(c).Fill().MinWidth(0).Gap(SpaceControl).Children(func() {
		// Keep metadata and filters reachable without displacing the reading viewport.
		c.Key("summary-controls")
		ui.Scroll(c).MaxHeightPercent(65).MinHeight(0).Shrink(1).FillWidth().Gap(SpaceControl).Children(func() {
			ui.Text(c, "完整上下文").FontSize(FontSection).FontWeight(600)
			ui.Text(c, d.Snapshot.Scope+" · "+d.Snapshot.Basis+" · "+d.Snapshot.At+" · "+d.Snapshot.SourceLabel).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			ui.Row(c).Wrap().Gap(SpaceControl).Children(func() {
				for _, v := range []struct {
					label  string
					amount ContextAmount
				}{{"占用", d.Snapshot.Used}, {"最大窗口", d.Snapshot.Window}, {"余量", d.Snapshot.Remaining}} {
					c.Key(v.label)
					StableValue(c, ValueOptions{Label: v.label, Known: v.amount.Known, Value: v.amount.Text, Missing: "未知", Quality: v.amount.Quality})
				}
			})
			contextCapacityTrack(c, d.Snapshot)
			ui.Collapsible(c, "分类与统计口径", &s.directory, func() {
				ui.Scroll(c).Height(140).FillWidth().Children(func() {
					ui.Text(c, "快照："+d.Snapshot.Ref.Snapshot+" · 请求："+d.Snapshot.Ref.Request+" · 源："+d.Snapshot.Ref.Source).FontSize(FontCaption).Selectable()
					for _, cat := range d.Snapshot.Categories {
						value := "未知"
						if cat.Value.Known {
							value = cat.Value.Text
						}
						percent := "未知"
						if d.Snapshot.Window.Known && contextFinite(d.Snapshot.Window.Amount) && d.Snapshot.Window.Amount > 0 && cat.Percent != "" {
							percent = cat.Percent
						}
						ui.Text(c, cat.Name+" · "+value+" · "+cat.Value.Quality+" · 占窗 "+percent).Selectable()
					}
					ui.Text(c, d.Accounting).Selectable()
					ui.Text(c, d.Snapshot.Detail).Selectable()
				})
			})
			ui.Row(c).Wrap().Gap(SpaceInline).Children(func() {
				contextReaderAction(c, "read", "读取正文", o.Load != nil && !s.loading && !s.closed, func() {
					if r, ok := s.Begin("", false); ok {
						o.Load(r)
					}
				})
				if o.Refresh != nil {
					contextReaderAction(c, "refresh", "刷新快照", !s.loading && !s.closed, func() {
						if r, ok := s.Begin("", true); ok {
							o.Refresh(r)
						}
					})
				}
				if o.Compress != nil {
					contextReaderAction(c, "compress", "请求原生压缩", !s.closed, func() { o.Compress(ContextRead{Ref: d.Snapshot.Ref}) })
				}
			})
			if s.loading {
				ui.Text(c, "正在读取原快照…").FontSize(FontCaption)
			}
			if s.failure != "" {
				ui.Text(c, "读取失败，保留同范围旧内容："+s.failure).TextColor(c.Theme().Danger).Selectable()
			}
			ui.Text(c, d.Body).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
			if d.Partial {
				ui.Text(c, "部分内容 · 未载入部分不等于不存在").FontSize(FontCaption)
			}
			ui.Column(c).Gap(SpaceInline).Children(func() {
				c.Key("search")
				StyleInput(c, ui.TextInput(c, &s.Query).Placeholder("搜索正文或原生角色").Label("搜索正文或原生角色")).MinWidth(0).FillWidth()
				roles, cats := []string{"全部角色"}, []string{"全部分类"}
				for _, e := range d.Entries {
					if !slices.Contains(roles, e.Role) {
						roles = append(roles, e.Role)
					}
					if !slices.Contains(cats, e.Category) {
						cats = append(cats, e.Category)
					}
				}
				ui.Row(c).Wrap().Gap(SpaceInline).Children(func() {
					if s.Role == "" {
						s.Role = "全部角色"
					}
					if s.Category == "" {
						s.Category = "全部分类"
					}
					c.Key("role")
					ui.Select(c, &s.Role, roles).Label("原生角色")
					c.Key("category")
					ui.Select(c, &s.Category, cats).Label("分类")
				})
			})
			ui.Scroll(c).Height(60).Children(func() {
				ui.Row(c).Wrap().Gap(SpaceMicro).Children(func() {
					for i, e := range d.Entries {
						if visible[i] {
							c.Key(e.ID)
							contextReaderAction(c, "locate-"+e.ID, fmt.Sprintf("%02d %s", i+1, e.Title), true, func() { s.Locate(d.Snapshot.Ref, e.ID) })
						}
					}
				})
			})
		})
		c.Key("body")
		ui.Scroll(c).TrackScroll(&s.Scroll).Grow(1).MinHeight(100).FillWidth().Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceInline).Children(func() {
				count := 0
				for i, e := range d.Entries {
					r := s.entry(e.ID)
					shown := visible[i]
					if shown {
						count++
					}
					c.Key(e.ID)
					row := ui.Column(c).Bind(&r.handle).Hidden(!shown).FillWidth().MinWidth(0).Children(func() {
						ui.Collapsible(c, fmt.Sprintf("%02d %s · %s · %s", i+1, e.Title, e.Role, e.Kind), &r.open, func() {
							ui.Text(c, e.Category+" · "+e.Source).FontSize(FontCaption).TextColor(c.Theme().TextMuted).Selectable()
							if e.Detail != "" {
								ui.Text(c, e.Detail).Selectable()
							}
							if e.Opaque {
								ui.Text(c, "不透明压缩对象 · 无可读正文，不推测内容").Selectable()
							} else if e.Media == nil || e.Text.Coverage != ActivityMissing {
								activityText(c, &r.reader, e.Text, "原文", ActivityOptions{})
							}
							if e.Media != nil {
								c.Key("media")
								MediaCard(c, *e.Media)
							}
							if e.Continuation != "" {
								contextReaderAction(c, "entry-more", "续读此项", o.Load != nil && !s.loading && !s.closed, func() {
									if r, ok := s.Begin(e.ID, false); ok {
										o.Load(r)
									}
								})
							}
						})
					})
					if s.locate == e.ID && shown {
						row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
						s.locate = ""
					}
				}
				if count == 0 {
					message := "未提供正文条目"
					if len(d.Entries) > 0 {
						message = "没有匹配的正文或角色"
					}
					ui.Text(c, message).Selectable()
				}
				if d.Continuation != "" {
					contextReaderAction(c, "more", "继续载入上下文", o.Load != nil && !s.loading && !s.closed, func() {
						if r, ok := s.Begin("", false); ok {
							o.Load(r)
						}
					})
				}
			})
		})
	})
}
func contextReaderAction(c *ui.Context, key, label string, enabled bool, fn func()) {
	c.Key(key)
	StyleButton(c, ui.Button(c, label), ButtonStyle{Variant: Quiet, Size: Small, Disabled: !enabled}).KeepFocus().OnClick(fn)
}
