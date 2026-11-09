package mila

import "github.com/egoist/mygo/ui"

// ProgramDisplay is a presentation preference only. Its zero value is icon-only.
type ProgramDisplay uint8

const (
	ProgramIcon ProgramDisplay = iota
	ProgramIconName
	ProgramName
	ProgramHidden
)

// ProgramIdentity uses the caller's real artwork. A nil Icon falls back to Name.
// Icon must build only ephemeral UI; it is never called in hidden/name-only mode.
type ProgramIdentity struct {
	Name string
	Icon func(*ui.Context)
}

// ProgramMark draws no placeholder or reserved width when hidden.
func ProgramMark(c *ui.Context, p ProgramIdentity, mode ProgramDisplay) {
	if mode == ProgramHidden {
		return
	}
	ui.Row(c).Gap(SpaceInline).MinWidth(0).Tooltip(p.Name).Children(func() {
		if mode != ProgramName && p.Icon != nil {
			p.Icon(c)
		}
		if mode == ProgramName || mode == ProgramIconName || p.Icon == nil {
			w, _ := c.Size()
			ui.Text(c, p.Name).FontSize(FontCaption).MaxWidth(min(120, w/3)).Shrink(1)
		}
	})
}

// SessionRow is caller-owned navigation metadata. IDs are unique within a group;
// ParentID describes only confirmed navigation ancestry. Status and Unread are
// independent caller copy; Summary describes descendants without implying a new turn.
type SessionRow struct {
	ID, ParentID, Title, Detail, Source, Status, Unread, Summary string
	Program                                                      ProgramIdentity
}

// SessionWindow preserves input order and includes current in a positive limit,
// replacing the last slot if needed. It neither sorts nor changes the input.
// The caller supplies the complete applicable result set, including current if
// it should remain locatable. Negative/zero limit displays all available rows.
func SessionWindow(rows []SessionRow, current string, limit int) []SessionRow {
	if limit <= 0 || len(rows) <= limit {
		return rows
	}
	out := append([]SessionRow(nil), rows[:limit]...)
	for i, r := range rows {
		if r.ID == current && i >= limit {
			out[limit-1] = r
			break
		}
	}
	return out
}

// ProjectNavigationOptions describes one project group, not a full sidebar.
// Rows are already filtered and ordered. Count/MoreLabel/CollapsedLabel come
// from authoritative caller counts (including explicit unknown text).
// Menus builds row-specific actions inside the row without selecting it.
type ProjectNavigationOptions struct {
	DetailLabel                                                   string
	ProjectActions                                                func(*ui.Context, ui.Element)
	ID, Name, Prefix, Directory, Count, CollapsedLabel, MoreLabel string
	Current                                                       string
	Selected                                                      bool
	Rows                                                          []SessionRow
	Display                                                       ProgramDisplay
	Children                                                      bool
	// FlatResults explicitly exposes all supplied matches as roots, preserving ParentID.
	FlatResults         bool
	Select              func(string)
	SelectProject, More func()
	Menus               func(*ui.Context, string, ui.Element)
}

// ProjectNavigationState retains presentation only, per window/project.
// Keep it by project ID, not title or position. Child expansion never executes work.
type ProjectNavigationState struct {
	Collapsed  bool
	DetailOpen bool
	Expanded   map[string]*bool
}

// ProjectNavigation builds a native small TreeBase using shared row styling.
// A current child hidden by a fold/disabled subtree remains as a root row, with
// caller Source and ParentID accessible through its full detail. No data is removed.
// Parent cycles are invalid input. Rows with an absent parent remain roots.
func ProjectNavigation(c *ui.Context, s *ProjectNavigationState, o ProjectNavigationOptions) {
	if s.Expanded == nil {
		s.Expanded = map[string]*bool{}
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
		header := ui.Row(c).Gap(SpaceInline).AlignItems(ui.Center)
		if o.Selected {
			header.Background(c.Theme().Accent.Alpha(.14)).Radius(c.Theme().Radius)
		}
		header.Children(func() {
			label := "▾"
			if s.Collapsed {
				label = "▸"
			}
			c.Key("project-fold")
			StyleButton(c, ui.Button(c, label), ButtonStyle{Size: Small, Variant: Quiet}).Label(o.Name + " · " + o.CollapsedLabel).OnClick(func() { s.Collapsed = !s.Collapsed })
			c.Key("project-select")
			StyleButton(c, ui.Button(c, o.Prefix+o.Name), ButtonStyle{Size: Small, Variant: Quiet}).Grow(1).MinWidth(0).Selected(o.Selected).Justify(ui.Start).OnClick(o.SelectProject)
			ui.Text(c, o.Count).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			if o.ProjectActions != nil {
				o.ProjectActions(c, header)
			}
		})
		// Native disclosure supplies a full-text route even for long paths/titles.
		c.Key("project-detail")
		ui.Collapsible(c, o.DetailLabel, &s.DetailOpen, func() { ui.Text(c, o.Prefix+o.Name+"\n"+o.Directory).Selectable() })
		visible := map[string]bool{}
		present := map[string]bool{}
		// Rebuild adjacency from this snapshot, preserving source order. Do not
		// rescan the entire directory for every visited (including leaf) row.
		var children map[string][]SessionRow
		if o.Children && !o.FlatResults {
			children = make(map[string][]SessionRow)
		}
		for _, r := range o.Rows {
			present[r.ID] = true
			if children != nil {
				children[r.ParentID] = append(children[r.ParentID], r)
			}
		}
		tree := ui.TreeBase(c)
		tree.Root.FillWidth().Children(func() {
			var node func(SessionRow)
			node = func(r SessionRow) {
				visible[r.ID] = true
				kids := children[r.ID]
				var open *bool
				if len(kids) > 0 {
					if s.Expanded[r.ID] == nil {
						s.Expanded[r.ID] = new(bool)
					}
					open = s.Expanded[r.ID]
				}
				c.Key(r.ID)
				item := tree.Item(open)
				row := StyleTreeRow(c, item.Row, item.Depth(), o.Current == r.ID).Label(r.Title + " · " + r.Program.Name + " · " + r.Detail + " · " + r.Source + " · " + r.Status + " · " + r.Unread + " · " + r.Summary)
				row.OnClick(func() {
					if o.Select != nil {
						o.Select(r.ID)
					}
				})
				row.Children(func() {
					if open != nil {
						glyph := "▸"
						if *open {
							glyph = "▾"
						}
						ui.Text(c, glyph).OnClick(func() { *open = !*open })
					}
					ProgramMark(c, r.Program, o.Display)
					ui.Text(c, r.Title).MinWidth(0).Grow(1)
					if r.Status != "" {
						ui.Text(c, r.Status).FontSize(FontCaption)
					}
					if r.Unread != "" {
						ui.Text(c, r.Unread).FontSize(FontCaption).FontWeight(600)
					}
					if open != nil && !*open && r.Summary != "" {
						ui.Text(c, r.Summary).FontSize(FontCaption)
					}
					if o.Menus != nil {
						o.Menus(c, r.ID, row)
					}
				})
				item.Group(func() {
					for _, kid := range kids {
						node(kid)
					}
				})
			}
			if !s.Collapsed {
				for _, r := range o.Rows {
					if o.FlatResults || (!o.Children && r.ParentID == "") || (o.Children && !present[r.ParentID]) {
						node(r)
					}
				}
			}
			for _, r := range o.Rows {
				if r.ID == o.Current && !visible[r.ID] {
					node(r)
				}
			}
		})
		for _, r := range o.Rows {
			if r.ID == o.Current {
				ui.Text(c, r.Title+" · "+r.Program.Name+"\n"+r.Detail).Selectable().FontSize(FontCaption)
				if r.Source != "" {
					if r.ParentID != "" {
						c.Key("parent-source")
						StyleButton(c, ui.Button(c, r.Source), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(func() {
							if o.Select != nil {
								o.Select(r.ParentID)
							}
						})
					} else {
						ui.Text(c, r.Source).Selectable().FontSize(FontCaption)
					}
				}
			}
		}
		if o.MoreLabel != "" {
			c.Key("project-more")
			StyleButton(c, ui.Button(c, o.MoreLabel), ButtonStyle{Size: Small, Variant: Quiet}).OnClick(o.More)
		}
	})
}
