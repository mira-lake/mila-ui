package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
)

// ManagedRef identifies the authoritative definition, not its display name.
type ManagedRef struct{ ID, Source, Window string }

// ManagedRequest must return through the original window's Update callback.
type ManagedRequest struct {
	Ref                     ManagedRef
	Version, Draft, Request uint64
	Operation               string
}

// ManagedOperation serializes every mutation of one original object, including
// deletion and association changes. Unknown retains the exact pending request.
type ManagedOperation struct {
	Ref               ManagedRef
	Version, Revision uint64
	State             SaveState
	Detail            string
	pending           ManagedRequest
	sequence          uint64
	closed            bool
}

func (s *ManagedOperation) Edited() {
	s.Revision++
	if s.pending.Request == 0 {
		s.State = Unsaved
	}
}
func (s *ManagedOperation) Busy() bool              { return s.closed || s.pending.Request != 0 }
func (s *ManagedOperation) Pending() ManagedRequest { return s.pending }
func (s *ManagedOperation) Begin(op string) (ManagedRequest, bool) {
	if s.Busy() || s.Ref.ID == "" || s.Ref.Source == "" || s.Ref.Window == "" {
		return ManagedRequest{}, false
	}
	s.sequence++
	s.pending = ManagedRequest{s.Ref, s.Version, s.Revision, s.sequence, op}
	s.State = Saving
	s.Detail = ""
	return s.pending, true
}

// Receive records authoritative success separately from newer unsent edits.
// Failure and conflict preserve the draft. An unknown reply never permits retry.
func (s *ManagedOperation) Receive(r ManagedRequest, state SaveState, version uint64, detail string) bool {
	if s.closed || r.Request == 0 || r != s.pending || r.Ref != s.Ref || r.Version != s.Version || (state != Confirmed && state != SaveFailed && state != SaveUnknown) {
		return false
	}
	s.State, s.Detail = state, detail
	if state == SaveUnknown {
		return true
	}
	if state == Confirmed {
		s.Version = version
	}
	s.pending = ManagedRequest{}
	if r.Draft != s.Revision {
		s.State = Unsaved
	}
	return true
}

// Close is permanent disposal, never temporary hiding or filtering.
func (s *ManagedOperation) Close() { s.closed = true; s.pending = ManagedRequest{} }

// CanLeave lets the host preserve a dirty editor before navigation/disposal.
func (s *ManagedOperation) CanLeave() bool {
	return !s.Busy() && s.State != Unsaved && s.State != SaveFailed
}

type ManagedKind string

const (
	ManagedRole  ManagedKind = "Role"
	ManagedSkill ManagedKind = "Skill"
	ManagedMCP   ManagedKind = "MCP"
)

// ManagedResourceRow is host-windowed data. Users and totals cover the host scope.
type ManagedResourceRow struct {
	Operation                             *ManagedOperation
	Ref                                   ManagedRef
	Version                               uint64
	Kind                                  ManagedKind
	Name, SourceText, Users, Availability string
}
type ManagedResourceListState struct {
	Kind  ManagedKind
	Query string
	List  ui.ListState
}
type ManagedResourceListOptions struct {
	Rows   []ManagedResourceRow
	Status CollectionStatus
	Page   PageOptions
	// Counts are host-wide; a missing kind is unknown, not zero.
	Counts               map[ManagedKind]int
	QueryChanged         func(ManagedKind, string)
	Open, Remove         func(ManagedResourceRow)
	New, Reload, Extract func()
}

func managedButton(c *ui.Context, key, label string, fn func(), disabled bool) {
	c.Key(key)
	StyleButton(c, ui.Button(c, label), ButtonStyle{Size: Small, Disabled: disabled || fn == nil}).OnClick(fn)
}
func ManagedResourceList(c *ui.Context, s *ManagedResourceListState, o ManagedResourceListOptions) {
	QueryBar(c, func() {
		for _, kind := range []ManagedKind{ManagedRole, ManagedSkill, ManagedMCP} {
			label := string(kind) + " · 未知"
			if n, ok := o.Counts[kind]; ok {
				label = fmt.Sprintf("%s · %d", kind, n)
			}
			k := kind
			selected := s.Kind == k
			c.Key(k)
			ui.Toggle(c, &selected, label).OnClick(func() {
				s.Kind = k
				if o.QueryChanged != nil {
					o.QueryChanged(k, s.Query)
				}
			})
		}
		c.Key("resource-query")
		StyleInput(c, ui.TextInput(c, &s.Query)).Label("搜索当前分类资源").Placeholder("搜索当前分类资源…").OnChange(func() {
			if o.QueryChanged != nil {
				o.QueryChanged(s.Kind, s.Query)
			}
		})
		managedButton(c, "new", "新建资源", o.New, false)
		managedButton(c, "reload", "刷新目录", o.Reload, false)
		managedButton(c, "extract", "从 CLI 提取", o.Extract, false)
	})
	status := o.Status
	status.Count = len(o.Rows)
	CollectionNotice(c, status)
	c.Key("resources")
	ui.List(c, &s.List, len(o.Rows)).Height(min(float32(300), max(float32(120), float32(len(o.Rows))*126))).ItemKey(func(i int) any { return o.Rows[i].Ref }).Label("受管资源").Rows(func(row ui.ListRow) {
		r := o.Rows[row.Index]
		ui.Column(c).Padding(SpaceControl).Gap(SpaceInline).FillWidth().Children(func() {
			ui.Text(c, r.Name).FontWeight(600)
			ui.Text(c, r.SourceText).Selectable().TextColor(c.Theme().TextMuted)
			ui.Text(c, "引用："+r.Users+" · "+r.Availability).Selectable()
			ActionGroup(c).Children(func() {
				managedButton(c, "open", "编辑", func() {
					if o.Open != nil {
						o.Open(r)
					}
				}, o.Open == nil)
				managedButton(c, "remove", "移除", func() {
					if o.Remove != nil && r.Operation != nil && r.Operation.Ref == r.Ref && r.Operation.Version == r.Version && !r.Operation.Busy() {
						o.Remove(r)
					}
				}, o.Remove == nil || r.Operation == nil || r.Operation.Ref != r.Ref || r.Operation.Version != r.Version || r.Operation.Busy())
			})
		})
	})
	Pagination(c, o.Page)
}
