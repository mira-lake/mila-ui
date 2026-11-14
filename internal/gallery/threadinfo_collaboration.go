package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/status"
)

type threadInfoCollaboration struct {
	normal, filtered           ui.OutlineState[string]
	cursor, searchCursor       int
	Search                     bool
	Query, filterKey, Selected string
	reveal                     string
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

func threadInfoSearchAction(c *ui.Context, open *bool, query *string, label, closeLabel string) {
	glyph := icons.Search()
	if *open {
		glyph, label = icons.X(), closeLabel
	}
	button.IconButton(c, label, glyph, button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).OnClick(func() {
		*open = !*open
		if !*open {
			*query = ""
		}
	})
}

func (d *threadInfoModel) revealCollaborator(id string) {
	m := &d.Collaboration
	m.Query, m.Search, m.reveal = "", false, id
	for parent := threadInfoCollaboratorByID(id).Parent; parent != ""; parent = threadInfoCollaboratorByID(parent).Parent {
		m.normal.Open.Add(parent)
	}
	*d.Open["collaboration"] = true
	d.Scroll.Y = 0
}

func renderThreadInfoCollaboration(c *ui.Context, d *threadInfoModel) {
	t := func(key string) string { return threadInfoText(c.Locale(), key) }
	m := &d.Collaboration
	d.section(c, "collaboration", t("Collaboration"), len(threadInfoCollaborators), func() {
		threadInfoSearchAction(c, &m.Search, &m.Query, t("SearchCollaboration"), t("CloseCollaborationSearch"))
	}, func() {
		if m.Search {
			input.StyleInput(c, ui.SearchField(c.Key("collaboration-query"), &m.Query)).Label(t("SearchCollaboration")).Placeholder(t("SearchCollaboration")).FillWidth()
		}
		roots, children := threadInfoChildren(""), threadInfoChildren
		outline, cursor := &m.normal, &m.cursor
		if strings.TrimSpace(m.Query) != "" {
			outline, cursor = &m.filtered, &m.searchCursor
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
				outline.Open.Clear()
				for id := range projection {
					outline.Open.Add(id)
				}
			}
		} else {
			m.filterKey = ""
		}
		if len(roots) == 0 {
			ui.Text(c, t("NoCollaborators")).FontSize(13).TextColor(c.Theme().TextMuted).Padding(6, 0)
			return
		}
		outline.List.Selected = cursor
		labels := make(map[string]string, len(threadInfoCollaborators))
		for _, item := range threadInfoCollaborators {
			label := t(item.Title) + " · " + status.SessionStatusText(c, item.Tone)
			if count := threadInfoDescendants(item.ID); count > 0 {
				label += " · " + fmt.Sprintf(t("TreeCounts"), len(threadInfoChildren(item.ID)), count)
			}
			labels[item.ID] = label
		}
		outline.List.Label = func(i int) string {
			return labels[outline.Item(i)]
		}
		outline.Prefix = func(row ui.OutlineRow) {
			ui.Box(c).Width(float32(row.Depth) * 16).Shrink(0)
			row.Arrow().Size(16, 28).Center().Children(func() {
				if row.Branch {
					glyph := icons.ChevronRight()
					if c.Direction() == ui.RightToLeft {
						glyph = icons.ChevronLeft()
					}
					if row.Open {
						glyph = icons.ChevronDown()
					}
					ui.Icon(c, glyph).Size(12, 12).TextColor(c.Theme().TextMuted).AccessHidden(true)
				}
			})
		}
		quiet := *c.Theme()
		quiet.Accent, quiet.AccentText = c.Theme().Surface.Mix(c.Theme().Accent, .14), c.Theme().Text
		quiet.InactiveAccent = c.Theme().SurfaceHover
		ui.Themed(c, &quiet).Background(ui.Transparent).FillWidth().MinWidth(0).MaxHeight(224).Children(func() {
			key := "collaboration-tree"
			if outline == &m.filtered {
				key += "-search"
			}
			tree := ui.Outline(c.Key(key), outline, roots, children, func(id string) {
				item := threadInfoCollaboratorByID(id)
				count := threadInfoDescendants(id)
				label := status.SessionStatusText(c, item.Tone)
				ui.Row(c).FillWidth().MinWidth(0).Height(28).Gap(6).AlignItems(ui.Center).Children(func() {
					status.SessionStatusDot(c, status.SessionStatusOptions{Tone: item.Tone})
					ui.Text(c, t(item.Title)).FontSize(13).FontWeight(500).SingleLine().Ellipsis("…").MinWidth(0).Grow(1).Tooltip(t(item.Title) + "\n" + label)
					if count > 0 {
						ui.Text(c, fmt.Sprint(count)).FontSize(12).FontFeatures("tnum").TextColor(c.Theme().TextMuted).Shrink(0).
							Tooltip(fmt.Sprintf(t("TreeCounts"), len(threadInfoChildren(id)), count))
					}
				})
			}).FillWidth().MinHeight(0).Grow(1).Label(t("Collaboration"))
			tree.OnChange(func() {
				if *cursor >= 0 && *cursor < outline.Rows() {
					m.Selected = outline.Item(*cursor)
				}
			})
			if m.reveal != "" && outline == &m.normal {
				for i := range outline.Rows() {
					if outline.Item(i) == m.reveal {
						*cursor, m.Selected = i, m.reveal
						outline.List.ScrollIntoView(i)
						tree.Focus()
						break
					}
				}
				m.reveal = ""
			}
		})
	})
}
