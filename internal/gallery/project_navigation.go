package gallery

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

const projectNavigationFormIndex = 8

func projectNavigationNodes() []sidebar.SidebarNode {
	return []sidebar.SidebarNode{
		{ID: "project-studio", Expanded: true, Children: []sidebar.SidebarNode{
			{ID: "conversation-spacing", Icon: brands.Codex()},
			{ID: "conversation-review", Icon: brands.Gemini()},
			{ID: "conversation-notes", Icon: brands.Claude()},
		}},
		{ID: "project-docs", Children: []sidebar.SidebarNode{
			{ID: "conversation-guide", Icon: brands.Codex()},
		}},
	}
}

func projectNavigationObservations() map[string]status.SessionStatusOptions {
	return map[string]status.SessionStatusOptions{
		"conversation-spacing": {Tone: status.SessionRunning},
		"conversation-review":  {Tone: status.SessionWaiting},
		"conversation-notes":   {Tone: status.SessionIdle, Unread: true},
		"conversation-guide":   {Tone: status.SessionOffline},
	}
}

func projectNavigationText(language, id string) string {
	switch id {
	case "project-studio":
		return "studio-app"
	case "project-docs":
		return "docs-site"
	default:
		return galleryText(language, "projectNavigation"+strings.ReplaceAll(id, "-", "_"))
	}
}

func (d *sidebarForm) projectNavigationTrailing(c *ui.Context, id string, row ui.Element) {
	label := d.ItemLabels[id]
	observation := d.Observations[id]
	conversation := true
	for _, project := range d.Nodes {
		if project.ID == id {
			conversation = false
			break
		}
	}
	action, icon := "new", icons.Plus()
	if conversation {
		action, icon = "archive", icons.Archive()
		rowLabel := label + " · " + status.SessionStatusText(c, observation.Tone)
		if status.SessionHasUnread(observation.Tone, observation.Unread) {
			rowLabel += " · " + projectNavigationText(c.Locale(), "unread")
		}
		row.Label(rowLabel)
	}
	primary := projectNavigationText(c.Locale(), action)
	ui.Row(c).Width(48).Height(28).Shrink(0).Gap(8).AlignItems(ui.Center).Justify(ui.End).Children(func() {
		if conversation {
			c.Key("observation")
			status.SessionStatusDot(c, observation)
		}
		c.Key("primary-action")
		sidebar.RowAction(c, row, primary+" · "+label, icon).OnClick(func() { d.Last = action + " · " + id })
	})
	if d.RowMenus[id] == nil {
		d.RowMenus[id] = new(menu.ActionMenuState)
	}
	c.Key("object-menu")
	menu.ActionMenu(c, d.RowMenus[id], menu.ActionMenuOptions{
		ObjectID: id, Title: label, ContextOnly: true, TriggerLabel: projectNavigationText(c.Locale(), "actions") + " · " + label,
		Actions: []menu.ActionItem{
			{ID: "rename", Label: projectNavigationText(c.Locale(), "rename"), Invoke: func(original string) { d.Last = "rename · " + original }},
			{ID: action, Label: primary, Invoke: func(original string) { d.Last = action + " · " + original }},
		},
	}, row)
}

// The copied form keeps observations, menu states and labels with its caller.
// Pointer actions and context menus dispatch the original row ID independently.
func projectNavigationStateCode(d *sidebarForm) string {
	var b strings.Builder
	b.WriteString("    model.Observations = map[string]status.SessionStatusOptions{\n")
	for _, item := range []struct {
		id, tone string
		unread   bool
	}{
		{"conversation-spacing", "SessionRunning", false}, {"conversation-review", "SessionWaiting", false},
		{"conversation-notes", "SessionIdle", true}, {"conversation-guide", "SessionOffline", false},
	} {
		fmt.Fprintf(&b, "        %q: {Tone: status.%s, Unread: %t},\n", item.id, item.tone, item.unread)
	}
	b.WriteString("    }\n    model.RowMenus = map[string]*menu.ActionMenuState{}\n    model.Labels = map[string]string{\n")
	keys := make([]string, 0, len(d.ItemLabels))
	for key := range d.ItemLabels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "        %q: %q,\n", key, d.ItemLabels[key])
	}
	b.WriteString("    }\n")
	return b.String()
}

func projectNavigationTrailingCode(language string) string {
	code := `buildTrailing := func(c *ui.Context, id string, row ui.Element) {
    label := model.Labels[id]
    observation := model.Observations[id]
    conversation := true
    for _, project := range model.Nodes {
        if project.ID == id { conversation = false; break }
    }
    action, icon, primary := "new", icons.Plus(), NEW_LABEL
    if conversation {
        action, icon, primary = "archive", icons.Archive(), ARCHIVE_LABEL
        rowLabel := label + " · " + status.SessionStatusText(c, observation.Tone)
        if status.SessionHasUnread(observation.Tone, observation.Unread) { rowLabel += " · " + UNREAD_LABEL }
        row.Label(rowLabel)
    }
    ui.Row(c).Width(48).Height(28).Shrink(0).Gap(8).AlignItems(ui.Center).Justify(ui.End).Children(func() {
        if conversation {
            c.Key("observation")
            status.SessionStatusDot(c, observation)
        }
        c.Key("primary-action")
        sidebar.RowAction(c, row, primary + " · " + label, icon).OnClick(func() {
            requestOriginalObject(id, action)
        })
    })
    if model.RowMenus[id] == nil { model.RowMenus[id] = new(menu.ActionMenuState) }
    c.Key("object-menu")
    menu.ActionMenu(c, model.RowMenus[id], menu.ActionMenuOptions{
        ObjectID: id, Title: label, ContextOnly: true, TriggerLabel: ACTIONS_LABEL + " · " + label,
        Actions: []menu.ActionItem{
            {ID: "rename", Label: RENAME_LABEL, Invoke: func(original string) { requestOriginalObject(original, "rename") }},
            {ID: action, Label: primary, Invoke: func(original string) { requestOriginalObject(original, action) }},
        },
    }, row)
}

`
	return strings.NewReplacer("NEW_LABEL", strconv.Quote(projectNavigationText(language, "new")),
		"ARCHIVE_LABEL", strconv.Quote(projectNavigationText(language, "archive")),
		"RENAME_LABEL", strconv.Quote(projectNavigationText(language, "rename")),
		"UNREAD_LABEL", strconv.Quote(projectNavigationText(language, "unread")),
		"ACTIONS_LABEL", strconv.Quote(projectNavigationText(language, "actions"))).Replace(code)
}
