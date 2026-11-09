package mila

import "github.com/egoist/mygo/ui"

// ArchiveEntry contains caller-formatted metadata. Time includes an explicit
// unknown label when absent; input order is authoritative, never sorted here.
// Detail identifies readable ownership/source, not a substitute for ID.
// Retention explains retained content and missing sources without reading it.
type ArchiveEntry struct {
	ID, Name, Detail, Time, Retention string
}

// ArchiveListOptions supplies already queried/paged rows and row-owned menus.
// Keep ListState and menu states per window/view. Menus must use the supplied
// entry ID, independently of selection. No rendering callback may fetch data.
type ArchiveListOptions struct {
	Label  string
	Rows   []ArchiveEntry
	Height float32
	Menus  func(*ui.Context, ArchiveEntry, ui.Element)
}

// ArchiveList composes a native List with the shared collection appearance.
// Use QueryBar, CollectionNotice and Pagination alongside it. Selection and
// scroll remain on state; browsing never restores, exports or executes a row.
func ArchiveList(c *ui.Context, state *ui.ListState, o ArchiveListOptions) ui.Element {
	state.Key = func(i int) any { return o.Rows[i].ID }
	state.Label = func(i int) string { r := o.Rows[i]; return r.Name + " · " + r.Detail }
	return ui.List(c, state, len(o.Rows)).Height(o.Height).Label(o.Label).
		ItemKey(func(i int) any { return o.Rows[i].ID }).Rows(func(row ui.ListRow) {
		r := o.Rows[row.Index]
		target := ui.Row(c).FillWidth().MinWidth(0).Padding(12).Gap(SpaceControl).AlignItems(ui.Start)
		target.Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(SpaceMicro).Children(func() {
				ui.Text(c, r.Name).FontWeight(600)
				ui.Text(c, r.Detail)
				color := c.Theme().TextMuted
				if row.Selected() {
					color = c.Theme().AccentText
				}
				ui.Text(c, r.Time).FontSize(FontCaption).TextColor(color)
				ui.Text(c, r.Retention).FontSize(FontCaption).TextColor(color)
			})
			if o.Menus != nil {
				o.Menus(c, r, target)
			}
		})
	})
}

// LifecycleState describes one authoritative segment, never an aggregate.
type LifecycleState uint8

const (
	LifecycleUnknown LifecycleState = iota
	LifecycleRunning
	LifecycleSucceeded
	LifecycleFailed
)

// LifecyclePart is one caller-owned result. Status and Detail are caller copy;
// include the responsible segment/range and actual evidence, not just request ID.
// Retry is offered only for explicit failure, Check only for unknown. Successful
// and running segments expose neither. Callbacks must capture the original
// target/rules, reject late replies and guard repeated in-flight activations.
type LifecyclePart struct {
	ID, Name, Status, Detail, RetryLabel, CheckLabel string
	State                                            LifecycleState
	Retry, Check                                     func()
}

// LifecycleResults shows independent results without computing overall success
// or percentages. Snapshot is immutable caller copy identifying original target,
// scope and rules; changing browsing filters must not relabel an old operation.
func LifecycleResults(c *ui.Context, snapshot string, parts []LifecyclePart) ui.Element {
	return InfoCard(c).FillWidth().Children(func() {
		ui.Text(c, snapshot).Selectable().FontWeight(600)
		for _, p := range parts {
			c.Key(p.ID)
			ui.Column(c).Gap(SpaceMicro).Role(ui.RoleStatus).Busy(p.State == LifecycleRunning).Children(func() {
				color := c.Theme().Warning
				switch p.State {
				case LifecycleRunning:
					color = c.Theme().Text
				case LifecycleSucceeded:
					color = c.Theme().Success
				case LifecycleFailed:
					color = c.Theme().Danger
				}
				ui.Text(c, p.Name+" · "+p.Status).TextColor(color).FontWeight(600)
				ui.Text(c, p.Detail).FontSize(FontCaption).Selectable()
				label, fn := "", (func())(nil)
				if p.State == LifecycleFailed {
					label, fn = p.RetryLabel, p.Retry
				}
				if p.State == LifecycleUnknown {
					label, fn = p.CheckLabel, p.Check
				}
				if label != "" {
					StyleButton(c, ui.Button(c, label), ButtonStyle{Size: Small}).Disabled(fn == nil).OnClick(fn)
				}
			})
		}
	})
}
