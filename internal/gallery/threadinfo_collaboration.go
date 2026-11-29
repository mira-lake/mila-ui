package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

type threadInfoCollaboration struct {
	Open, FilterOpen                    map[string]*bool
	Search                              bool
	Query, filterKey, Selected, Current string
	Requested, reveal                   string
	queryField                          ui.Handle
	searchButton                        ui.Handle
}

func (m *threadInfoCollaboration) disclosure(id string, filtered bool) *bool {
	flags := m.Open
	if filtered {
		flags = m.FilterOpen
	}
	if flags[id] == nil {
		flags[id] = new(bool)
	}
	return flags[id]
}

func (d *threadInfoModel) openCollaborator(id string) {
	d.Collaboration.Requested = id
	if d.OpenSession != nil {
		d.OpenSession(id)
	}
}

func threadInfoCollaboratorByID(id string) threadInfoCollaborator {
	for _, item := range threadInfoCollaborators {
		if item.ID == id {
			return item
		}
	}
	return threadInfoCollaborator{}
}

func threadInfoChildren(id string) []string {
	var children []string
	for _, item := range threadInfoCollaborators {
		if item.Parent == id {
			children = append(children, item.ID)
		}
	}
	return children
}

func threadInfoDescendants(id string) int {
	total := 0
	for _, child := range threadInfoChildren(id) {
		total += 1 + threadInfoDescendants(child)
	}
	return total
}

func threadInfoSearchAction(c *ui.Context, sectionOpen, open *bool, query *string, target, trigger *ui.Handle, label, closeLabel string) {
	glyph := icons.Search()
	if *open {
		glyph, label = icons.X(), closeLabel
	}
	button.IconButton(c, label, glyph, button.Style{Variant: button.Quiet, Size: button.Small}).Bind(trigger).Size(24, 24).OnClick(func() {
		*open = !*open
		if !*open {
			*query = ""
		} else {
			*sectionOpen = true
			target.Focus(c)
		}
	})
}

func (d *threadInfoModel) revealCollaborator(id string) {
	m := &d.Collaboration
	m.Query, m.Search, m.reveal = "", false, id
	for parent := threadInfoCollaboratorByID(id).Parent; parent != ""; parent = threadInfoCollaboratorByID(parent).Parent {
		*m.disclosure(parent, false) = true
	}
	*d.Open["collaboration"] = true
}

func renderThreadInfoCollaboration(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	m := &d.Collaboration
	d.section(c, "collaboration", t("Collaboration"), len(threadInfoCollaborators), func() {
		threadInfoSearchAction(c, d.Open["collaboration"], &m.Search, &m.Query, &m.queryField, &m.searchButton, t("SearchCollaboration"), t("CloseCollaborationSearch"))
	}, func() {
		if m.Search {
			input.StyleInput(c, ui.SearchField(c.Key("collaboration-query"), &m.Query)).
				Bind(&m.queryField).Label(t("SearchCollaboration")).Placeholder(t("SearchCollaboration")).FillWidth().
				OnShortcut(0, ui.KeyEscape, func() {
					m.Search, m.Query = false, ""
					m.searchButton.Focus(c)
				})
		}
		roots, children := threadInfoChildren(""), threadInfoChildren
		filtered := strings.TrimSpace(m.Query) != ""
		if filtered {
			projection := make(map[string][]string)
			needle := strings.ToLower(strings.TrimSpace(m.Query))
			var project func(string) bool
			project = func(id string) bool {
				item := threadInfoCollaboratorByID(id)
				for _, child := range threadInfoChildren(id) {
					if project(child) {
						projection[id] = append(projection[id], child)
					}
				}
				return strings.Contains(strings.ToLower(t(item.Title)), needle) || len(projection[id]) > 0
			}
			roots = nil
			for _, root := range threadInfoChildren("") {
				if project(root) {
					roots = append(roots, root)
				}
			}
			children = func(id string) []string { return projection[id] }
			key := c.Locale() + ":" + needle
			if m.filterKey != key {
				m.filterKey = key
				m.FilterOpen = make(map[string]*bool)
				for id := range projection {
					*m.disclosure(id, true) = true
				}
			}
		} else {
			m.filterKey = ""
		}
		if len(roots) == 0 {
			ui.Text(c, t("NoCollaborators")).FontSize(13).TextColor(c.Theme().TextMuted).Padding(6, 0)
			return
		}
		key := "collaboration-tree"
		if filtered {
			key += "-search"
		}
		tree := ui.TreeBase(c.Key(key))
		tree.Root.Label(t("Collaboration")).FillWidth().MinWidth(0).Gap(2).Children(func() {
			var build func(string)
			build = func(id string) {
				item := threadInfoCollaboratorByID(id)
				kids := children(id)
				var open *bool
				if len(kids) > 0 {
					open = m.disclosure(id, filtered)
				}
				part := tree.Item(open)
				row := sidebar.StyleNavigationRow(c, part.Row, 0, m.Current == id).
					Height(28).Padding(0).PaddingStart(float32(part.Depth()) * 16).
					Gap(6).Label(t(item.Title)).TextColor(c.Theme().Text).FontWeight(400).
					OnClick(func() { d.openCollaborator(id) })
				count := threadInfoDescendants(id)
				label := status.SessionStatusText(c, item.Tone)
				row.Description(label)
				if m.Current == id {
					row.Background(c.Theme().Text.Alpha(.055))
				}
				if row.Focused() {
					m.Selected = id
					// Source location also needs a visible focus cue after a
					// pointer action, without asserting the host's current session.
					if !row.FocusVisible() {
						ink, radius := c.Theme().Border, c.Theme().Radius
						row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, ink, radius, 1) })
					}
				}
				row.Children(func() {
					arrow := ui.Box(c.Key("disclosure")).Size(14, 28).Shrink(0).Center().AccessHidden(true)
					if open != nil {
						arrow.Cursor(ui.CursorPointer).OnClick(func() { *open = !*open })
						glyph := icons.ChevronRight()
						if c.Direction() == ui.RightToLeft {
							glyph = icons.ChevronLeft()
						}
						if *open {
							glyph = icons.ChevronDown()
						}
						arrow.Children(func() { ui.Icon(c, glyph).Size(12, 12).TextColor(c.Theme().TextMuted) })
					}
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: item.Tone})
					title := ui.Text(c, t(item.Title)).FontSize(13).FontWeight(400).SingleLine().Ellipsis("…").MinWidth(0).Grow(1)
					width, _ := c.MeasureText(0, ui.Span{Text: t(item.Title), Font: c.Theme().Font, Size: 13, Weight: 400})
					if bounds := title.Bounds(); bounds.W > 0 && bounds.W < width {
						title.Tooltip(t(item.Title))
					}
					if count > 0 {
						// Add 5 DIP trailing padding to match RelativeTime's button inset so
						// Collaboration counts, Commit timestamps, and File stats share one right edge.
						ui.Text(c, fmt.Sprint(count)).FontSize(12).FontFeatures("tnum").TextColor(c.Theme().TextMuted).Width(21).PaddingEnd(5).TextAlign(ui.End).Shrink(0).
							Tooltip(fmt.Sprintf(t("TreeCounts"), len(threadInfoChildren(id)), count))
					}
					sidebar.RowAction(c.Key("open-session"), row, t("OpenSession")+": "+t(item.Title), icons.ArrowUpRight()).
						Size(24, 24).OnClick(func() { d.openCollaborator(id) })
				})
				if m.reveal == id && !filtered {
					row.Focus().ScrollIntoView()
					m.Selected, m.reveal = id, ""
				}
				part.Group(func() {
					for _, child := range kids {
						c.Key(child)
						build(child)
					}
				}).Gap(2)
			}
			for _, root := range roots {
				c.Key(root)
				build(root)
			}
		})
	})
}
