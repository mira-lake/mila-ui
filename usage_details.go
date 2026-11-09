package mila

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// UsageDetailQuery describes one original report's day/model/session drilldown.
// IDs are reliable host relations; a row without a relation is read-only.
type UsageDetailQuery struct {
	Day, Model, Session, Search, Sort string
	Page, PageSize                    int
	Descending                        bool
}

// UsageDetailRow carries exact text and an optional reliable next-level relation.
type UsageDetailRow struct {
	ID, Label, Detail, Tokens, ActualCost, Estimate string
	Next                                            UsageDetailQuery
	CanOpen                                         bool
}

// UsageDetailSnapshot is a host page, not the full report or its summary.
type UsageDetailSnapshot struct {
	Rows           []UsageDetailRow
	Total          int
	HasMore        bool
	Scope, Sampled string
}

// UsageDetailRead captures both the report version and original detail query.
type UsageDetailRead struct {
	owner  *UsageDetailsState
	ref    UsageRef
	query  UsageDetailQuery
	serial uint64
}

// UsageDetailsState retains page selection and scrolling per original scope.
type UsageDetailsState struct {
	Ref                                   UsageRef
	Query                                 UsageDetailQuery
	Snapshot                              UsageDetailSnapshot
	Loaded, Loading                       bool
	Error, Selected, SelectedText, Search string
	List                                  ui.ListState
	serial                                uint64
	closed                                bool
}

// Begin starts a page query. A different report or query discards old-scope data.
// The host retains separate states for separate drilldown levels if it needs
// independent scroll restoration in addition to the retained query history.
func (s *UsageDetailsState) Begin(ref UsageRef, q UsageDetailQuery) UsageDetailRead {
	if s.Ref != ref || s.Query != q {
		s.Snapshot = UsageDetailSnapshot{}
		s.Loaded = false
		s.Error = ""
		s.Selected = ""
		s.SelectedText = ""
		s.List = ui.ListState{}
	}
	s.Ref = ref
	s.Query = q
	s.Search = q.Search
	s.serial++
	s.closed = false
	s.Loading = true
	s.Error = ""
	return UsageDetailRead{owner: s, ref: ref, query: q, serial: s.serial}
}

// Apply accepts only the original outstanding read; failures keep same-query data.
func (s *UsageDetailsState) Apply(r UsageDetailRead, d UsageDetailSnapshot, failure string) bool {
	if r.owner != s || s.closed || r.serial == 0 || r.serial != s.serial || r.ref != s.Ref || r.query != s.Query {
		return false
	}
	s.serial++
	s.Loading = false
	s.Error = failure
	if failure == "" {
		d.Rows = slices.Clone(d.Rows)
		s.Snapshot = d
		s.Loaded = true
	}
	return true
}

// Close invalidates pending reads. It never cancels execution or changes filters.
func (s *UsageDetailsState) Close() { s.closed = true; s.serial++; s.Loading = false }

// UsageDetailsOptions emits bound query/navigation intents; the host may publish
// captured results through the original Window.Update, never whichever is active.
type UsageDetailsOptions struct {
	Read func(UsageRef, UsageDetailQuery)
	Open func(UsageRef, UsageDetailRow)
	Back func()
}

// UsageDetails presents exact date/model/session fields with native Table scroll.
func UsageDetails(c *ui.Context, s *UsageDetailsState, o UsageDetailsOptions) ui.Element {
	ref, q, data := s.Ref, s.Query, s.Snapshot
	request := func(next UsageDetailQuery) {
		if o.Read != nil {
			o.Read(ref, next)
		}
	}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		ui.Text(c, "日期 / 模型 / 会话明细").FontSize(FontSection).FontWeight(600)
		ui.Text(c, data.Scope+" · "+data.Sampled).Selectable()
		QueryBar(c, func() {
			StyleInput(c, ui.TextInput(c, &s.Search)).Label("明细搜索").Width(240).MaxWidthPercent(100)
			StyleButton(c, ui.Button(c, "查询明细"), ButtonStyle{}).OnClick(func() { next := q; next.Search = s.Search; next.Page = 1; request(next) })
			StyleButton(c, ui.Button(c, "切换Token排序"), ButtonStyle{}).OnClick(func() { next := q; next.Sort = "tokens"; next.Descending = !q.Descending; next.Page = 1; request(next) })
			StyleButton(c, ui.Button(c, "返回原层"), ButtonStyle{Variant: Quiet}).Disabled(o.Back == nil).OnClick(o.Back)
		})
		CollectionNotice(c, CollectionStatus{Count: len(data.Rows), Unknown: !s.Loaded, Loading: s.Loading, Error: s.Error})
		s.List.Key = func(i int) any { return data.Rows[i].ID }
		c.Key("usage-detail-table")
		ui.Table(c, &s.List, []ui.TableColumn{{ID: "label", Title: "日期 / 模型 / 会话", Width: 260}, {ID: "tokens", Title: "Token（原精度）", Width: 230}, {ID: "cost", Title: "实际费用", Width: 160}, {ID: "estimate", Title: "估算（非账单）", Width: 180}, {ID: "open", Title: "原范围详情", Width: 160}}, len(data.Rows), func(i, col int) {
			r := data.Rows[i]
			switch col {
			case 0:
				ui.Text(c, r.Label).Selectable()
			case 1:
				ui.Text(c, r.Tokens).Selectable()
			case 2:
				ui.Text(c, r.ActualCost).Selectable()
			case 3:
				ui.Text(c, r.Estimate).Selectable()
			case 4:
				StyleButton(c, ui.Button(c, "阅读全文"), ButtonStyle{Variant: Quiet}).OnClick(func() {
					s.Selected = r.ID
					s.SelectedText = r.Label + " · " + r.Detail + " · " + r.Tokens + " · " + r.ActualCost + " · " + r.Estimate
				})
				StyleButton(c, ui.Button(c, "进入明细"), ButtonStyle{}).Disabled(!r.CanOpen || o.Open == nil).OnClick(func() {
					if o.Open != nil {
						o.Open(ref, r)
					}
				})
			}
		}).Height(240).Label("原报告明细表")
		if s.SelectedText != "" {
			ui.Text(c, s.SelectedText).Selectable()
		}
		c.Key("usage-pages")
		Pagination(c, PageOptions{Page: q.Page, PageSize: q.PageSize, Loaded: len(data.Rows), Total: data.Total, HasMore: data.HasMore, Busy: s.Loading, Previous: func() { next := q; next.Page--; request(next) }, Next: func() { next := q; next.Page++; request(next) }})
	})
}
