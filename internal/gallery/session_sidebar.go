package gallery

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/menu"

	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

//go:embed assets/brand-bird.png
var brandBirdPNG []byte

var loadBrandBird = sync.OnceValue(func() ui.ImageSource {
	decoded, err := png.Decode(bytes.NewReader(brandBirdPNG))
	if err != nil {
		return nil
	}
	if rgba, ok := decoded.(*image.RGBA); ok {
		return ui.NewBitmap(rgba)
	}
	b := decoded.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), decoded, b.Min, draw.Src)
	return ui.NewBitmap(rgba)
})

func newSessionSidebarProjects() []sidebar.SessionProject {
	return []sidebar.SessionProject{
		{
			ID: "project-workbench", Directory: "/workspace/studio-app", Expanded: true,
			Sessions: []sidebar.SessionItem{
				{ID: "session-tree", Program: "Codex", Icon: brands.OpenAI(), Tone: status.SessionWaiting},
				{ID: "session-status", Program: "Claude", Icon: brands.Claude(), Tone: status.SessionIdle},
				{ID: "session-review", Program: "Claude", Icon: brands.Claude(), Tone: status.SessionUnread, Unread: true},
				{ID: "session-ui", Program: "Codex", Icon: brands.OpenAI(), Tone: status.SessionRunning},
				{ID: "session-switch", Program: "Assistant", Icon: icons.Sparkles(), Tone: status.SessionIdle},
				{ID: "session-archive", Program: "Kimi", Icon: brands.Kimi(), Tone: status.SessionIdle},
			},
		},
		{
			ID: "project-backup", Directory: "/workspace/backup-service", Expanded: true,
			Sessions: []sidebar.SessionItem{
				{ID: "backup-copy", Program: "Codex", Icon: brands.OpenAI(), Tone: status.SessionIdle},
				{ID: "backup-reply", Program: "Claude", Icon: brands.Claude(), Tone: status.SessionUnread, Unread: true},
			},
		},
		{
			ID: "project-integration", Directory: "/workspace/integration-tests", Expanded: true,
			Sessions: []sidebar.SessionItem{
				{ID: "integration-runtime", Program: "Codex", Icon: brands.OpenAI(), Tone: status.SessionRunning},
				{ID: "integration-approval", Program: "Codex", Icon: brands.OpenAI(), Tone: status.SessionAgents},
				{ID: "integration-context", Program: "Assistant", Icon: icons.Sparkles(), Tone: status.SessionIdle},
				{ID: "integration-ping", Program: "Kimi", Icon: brands.Kimi(), Tone: status.SessionIdle},
				{ID: "integration-todo", Program: "Claude", Icon: brands.Claude(), Tone: status.SessionOffline},
				{ID: "integration-draft", Program: "Claude", Icon: brands.Claude(), Tone: status.SessionIdle},
			},
		},
		{
			ID: "project-empty", Directory: "/workspace/infra-platform", Expanded: false,
			Sessions: []sidebar.SessionItem{},
		},
	}
}

func sessionCopy(language, key string) string {
	if strings.HasPrefix(key, "agent-") {
		return galleryText(language, "agentSession"+strings.ReplaceAll(strings.TrimPrefix(key, "agent-"), "-", "_"))
	}
	en := strings.HasPrefix(exampleLocale([]string{language}), "en")
	switch key {
	case "project-workbench":
		return "studio-app"
	case "project-backup":
		return "backup-service"
	case "project-integration":
		if en {
			return "integration-tests"
		}
		return "integration-tests"
	case "project-empty":
		return "infra-platform"
	case "session-tree":
		if en {
			return "studio-app-session list and project tree"
		}
		return "studio-app-会话列表与项目树交互"
	case "session-status":
		if en {
			return "studio-app-frontend and backend perf survey"
		}
		return "studio-app-前端后端性能调研及优化"
	case "session-review":
		if en {
			return "studio-app-context menu convergence"
		}
		return "studio-app-右键对象菜单收敛"
	case "session-ui":
		if en {
			return "studio-app-ui design"
		}
		return "studio-app-ui设计"
	case "session-switch":
		if en {
			return "studio-app-session switch loading"
		}
		return "studio-app-工作台切换会话加载优化"
	case "session-archive":
		if en {
			return "studio-app-archive and shortcut checks"
		}
		return "studio-app-归档与快捷键回归验证"
	case "backup-copy":
		if en {
			return "Backup replication update"
		}
		return "备份复制逻辑调整"
	case "backup-reply":
		if en {
			return "Test session reply 1"
		}
		return "测试会话回复 1"
	case "integration-runtime":
		if en {
			return "Check current runtime status"
		}
		return "服务当前运行态联调检查"
	case "integration-approval":
		if en {
			return "Codex auto and manual approval test"
		}
		return "Codex 权限自动与人工审批测试"
	case "integration-context":
		if en {
			return "Review shared context"
		}
		return "检查共享上下文"
	case "integration-ping":
		if en {
			return "Check response delivery"
		}
		return "检查消息返回"
	case "integration-todo":
		if en {
			return "Review task capabilities"
		}
		return "检查任务能力"
	case "integration-draft":
		if en {
			return "Cross-window draft and queue cancel"
		}
		return "跨窗口草稿与队列取消验证"
	case "ToggleSidebar":
		if en {
			return "Collapse sidebar"
		}
		return "收起侧栏"
	case "ScopeAll":
		if en {
			return "All"
		}
		return "全部"
	case "ScopeActive":
		if en {
			return "Active"
		}
		return "有动态"
	case "ScopeUnread":
		if en {
			return "Unread"
		}
		return "未读"
	case "NewSession":
		if en {
			return "New session"
		}
		return "新建会话"
	case "SearchPlaceholder":
		if en {
			return "Filter sessions…"
		}
		return "搜索会话…"
	case "ClearSearch":
		if en {
			return "Clear search"
		}
		return "清除搜索"
	case "Projects":
		if en {
			return "Projects"
		}
		return "项目"
	case "ProjectLibrary":
		if en {
			return "Project library"
		}
		return "项目库"
	case "AddProject":
		if en {
			return "Add project"
		}
		return "添加项目"
	case "AllSessions":
		if en {
			return "All sessions"
		}
		return "全部会话"
	case "Archived":
		if en {
			return "Archived"
		}
		return "已归档"
	case "StatusRunning":
		if en {
			return "Running"
		}
		return "运行中"
	case "StatusWaiting":
		if en {
			return "Waiting"
		}
		return "等待输入"
	case "StatusAgents":
		if en {
			return "Subagents active"
		}
		return "子代理运行中"
	case "StatusUnread":
		if en {
			return "Unread"
		}
		return "未读"
	case "StatusOffline":
		if en {
			return "Released"
		}
		return "已释放"
	}
	return key
}

func sessionStatusText(language string, item sidebar.SessionItem) string {
	switch item.Tone {
	case status.SessionRunning:
		return sessionCopy(language, "StatusRunning")
	case status.SessionWaiting, status.SessionInterrupting:
		return sessionCopy(language, "StatusWaiting")
	case status.SessionAgents:
		return sessionCopy(language, "StatusAgents")
	case status.SessionUnread:
		return sessionCopy(language, "StatusUnread")
	case status.SessionOffline:
		return sessionCopy(language, "StatusOffline")
	default:
		if item.Unread {
			return sessionCopy(language, "StatusUnread")
		}
		return ""
	}
}

func (d *sidebarForm) localizeSessionSidebar(language string) {
	for pi := range d.Projects {
		p := &d.Projects[pi]
		p.Name = sessionCopy(language, p.ID)
		d.labels[p.ID] = p.Name
		var walk func([]sidebar.SessionItem)
		walk = func(items []sidebar.SessionItem) {
			for i := range items {
				it := &items[i]
				it.Title = sessionCopy(language, it.ID)
				it.StatusText = sessionStatusText(language, *it)
				d.labels[it.ID] = it.Title
				walk(it.Children)
			}
		}
		walk(p.Sessions)
	}
}

func (d *sidebarForm) sessionActionMenu(c *ui.Context, id string, row ui.Element) {
	language := c.Locale()
	if d.Menus[id] == nil {
		d.Menus[id] = new(menu.ActionMenuState)
	}
	c.Key("actions")
	actions := []menu.ActionItem{
		{ID: "rename", Label: navCopy(language, "Rename"), Invoke: func(original string) { d.Last = "rename · " + original }},
		{ID: "pin", Label: navCopy(language, "Pin"), Invoke: func(original string) { d.Last = "pin · " + original }},
		{ID: "delete", Label: navCopy(language, "Delete"), Section: 1, Danger: true, ConfirmLabel: navCopy(language, "ConfirmDelete"), Invoke: func(original string) { d.Last = "delete · " + original }},
	}
	menu.ActionMenu(c, d.Menus[id], menu.ActionMenuOptions{
		ObjectID:     id,
		Title:        d.labels[id],
		TriggerLabel: navCopy(language, "Actions") + " · " + d.labels[id],
		CancelLabel:  navCopy(language, "Cancel"),
		Actions:      actions,
		ContextOnly:  true,
	}, row)
}

func renderSessionSidebarForm(c *ui.Context, index int, d *sidebarForm, compact bool) {
	language := c.Locale()
	if d.Scope == "" {
		d.Scope = sidebar.ScopeAll
	}
	o := sidebar.SessionSidebarOptions{
		TreeGuides:          index == 7,
		Label:               sidebarFormLabel(index, language),
		SelectedID:          d.Selected,
		Disabled:            d.Disabled,
		BrandImage:          loadBrandBird(),
		BrandTitle:          "mila",
		BrandSubtitle:       "workbench",
		ToggleSidebarLabel:  sessionCopy(language, "ToggleSidebar"),
		Scope:               &d.Scope,
		ScopeAllLabel:       sessionCopy(language, "ScopeAll"),
		ScopeActiveLabel:    sessionCopy(language, "ScopeActive"),
		ScopeUnreadLabel:    sessionCopy(language, "ScopeUnread"),
		NewSessionLabel:     sessionCopy(language, "NewSession"),
		SearchOpen:          &d.SearchOpen,
		SearchQuery:         &d.SearchQuery,
		SearchPlaceholder:   sessionCopy(language, "SearchPlaceholder"),
		ClearSearchLabel:    sessionCopy(language, "ClearSearch"),
		ProjectsHeading:     sessionCopy(language, "Projects"),
		ProjectLibraryLabel: sessionCopy(language, "ProjectLibrary"),
		AddProjectLabel:     sessionCopy(language, "AddProject"),
		NewInProjectLabel:   sessionCopy(language, "NewSession"),
		AllSessionsLabel:    sessionCopy(language, "AllSessions"),
		ArchiveLabel:        sessionCopy(language, "Archived"),
		ArchiveCount:        78,
		OnHome:              func() { d.Last = "home" },
		OnToggleSidebar:     func() { d.Last = "toggle-sidebar" },
		OnNewSession:        func() { d.Last = "new-session" },
		OnProjectLibrary:    func() { d.Last = "project-library" },
		OnAddProject:        func() { d.Last = "add-project" },
		OnNewInProject:      func(projectID string) { d.Last = "create · " + projectID },
		OnShowAll:           func(projectID string) { d.Last = "show-all · " + projectID },
		OnArchive:           func() { d.Last = "archive" },
		OnSelect: func(id string) {
			d.Selected = id
			d.Changes++
			d.Last = "view · " + id
		},
		Trailing: d.sessionActionMenu,
	}
	height := sidebarFormHeight(index, compact)
	c.Key("sidebar")
	pane := sidebar.SessionSidebar(c, d.Projects, o).Width(340).MaxWidthPercent(100).Height(height)
	if !compact {
		pane.Radius(theme.RadiusPanel).Clip().BorderWidth(1).BorderColor(c.Theme().Border.Alpha(.55))
	}
}

func sessionIconExpr(id string) string {
	switch id {
	case "agent-main", "agent-layout", "agent-runtime", "agent-regression":
		return "brands.OpenAI()"
	case "agent-design", "agent-keyboard", "agent-review", "agent-history":
		return "brands.Claude()"
	case "agent-docs":
		return "brands.Kimi()"
	case "session-tree", "session-ui", "backup-copy", "integration-runtime", "integration-approval":
		return "brands.OpenAI()"
	case "session-status", "session-review", "backup-reply", "integration-todo", "integration-draft":
		return "brands.Claude()"
	case "session-archive", "integration-ping":
		return "brands.Kimi()"
	default:
		return "icons.Sparkles()"
	}
}

func sessionToneExpr(tone status.SessionTone) string {
	switch tone {
	case status.SessionRunning:
		return "status.SessionRunning"
	case status.SessionWaiting:
		return "status.SessionWaiting"
	case status.SessionAgents:
		return "status.SessionAgents"
	case status.SessionUnread:
		return "status.SessionUnread"
	case status.SessionOffline:
		return "status.SessionOffline"
	default:
		return "status.SessionIdle"
	}
}

func sessionSidebarCode(index int, d *sidebarForm, language string) string {
	language = exampleLocale([]string{language})
	var b strings.Builder
	initial := newSidebarForm(index)
	initial.localize(index, language)
	var writeItems func([]sidebar.SessionItem, int)
	writeItems = func(items []sidebar.SessionItem, depth int) {
		for _, s := range items {
			pad := strings.Repeat("    ", depth)
			fmt.Fprintf(&b, "%s{ID: %q, Title: %q, Program: %q, Icon: %s, Tone: %s", pad, s.ID, s.Title, s.Program, sessionIconExpr(s.ID), sessionToneExpr(s.Tone))
			if s.StatusText != "" {
				fmt.Fprintf(&b, ", StatusText: %q", s.StatusText)
			}
			if s.Unread {
				b.WriteString(", Unread: true")
			}
			if s.Expanded {
				b.WriteString(", Expanded: true")
			}
			if len(s.Children) > 0 {
				b.WriteString(", Children: []sidebar.SessionItem{\n")
				writeItems(s.Children, depth+1)
				fmt.Fprintf(&b, "%s}", pad)
			}
			b.WriteString("},\n")
		}
	}
	b.WriteString("// Retain model.Projects ([]sidebar.SessionProject) with this window so\n// project folds and ShowAll state persist across builds.\nif model.Projects == nil {\n    model.Projects = []sidebar.SessionProject{\n")
	for _, p := range initial.Projects {
		fmt.Fprintf(&b, "        {\n            ID: %q, Name: %q, Directory: %q, Expanded: %t,\n", p.ID, p.Name, p.Directory, p.Expanded)
		if len(p.Sessions) == 0 {
			b.WriteString("            Sessions: []sidebar.SessionItem{},\n")
		} else {
			b.WriteString("            Sessions: []sidebar.SessionItem{\n")
			writeItems(p.Sessions, 4)
			b.WriteString("            },\n")
		}
		b.WriteString("        },\n")
	}
	b.WriteString("    }\n}\n\n")
	fmt.Fprintf(&b, `if model.Menus == nil {
    model.Menus = map[string]*menu.ActionMenuState{}
    model.Labels = map[string]string{}
    var rememberTitles func([]sidebar.SessionItem)
    rememberTitles = func(items []sidebar.SessionItem) {
        for _, s := range items {
            model.Labels[s.ID] = s.Title
            rememberTitles(s.Children)
        }
    }
    for _, p := range model.Projects {
        rememberTitles(p.Sessions)
    }
}
if model.Scope == "" {
    model.Scope = sidebar.ScopeAll
}
buildOriginalObjectActions := func(c *ui.Context, id string, row ui.Element) {
    if model.Menus[id] == nil {
        model.Menus[id] = new(menu.ActionMenuState)
    }
    c.Key("actions")
    menu.ActionMenu(c, model.Menus[id], menu.ActionMenuOptions{
        ObjectID: id, Title: model.Labels[id], TriggerLabel: %q + " · " + model.Labels[id], CancelLabel: %q,
        ContextOnly: true,
        Actions: []menu.ActionItem{
            {ID: "rename", Label: %q, Invoke: func(original string) { requestOriginalObject(original, "rename") }},
            {ID: "delete", Label: %q, Section: 1, Danger: true, ConfirmLabel: %q, Invoke: func(original string) { requestOriginalObject(original, "delete") }},
        },
    }, row)
}

sidebar.SessionSidebar(c, model.Projects, sidebar.SessionSidebarOptions{
    Label: %q, SelectedID: selectedID, Disabled: %t, TreeGuides: %t,
    Scope: &model.Scope, SearchOpen: &model.SearchOpen, SearchQuery: &model.SearchQuery,
    NewInProjectLabel: %q, ArchiveLabel: %q, ArchiveCount: 78,
    OnSelect: navigateOriginalDestination,
    OnNewInProject: func(projectID string) { requestOriginalObject(projectID, "create") },
    Trailing: buildOriginalObjectActions,
}).Width(340).MaxWidthPercent(100).Height(%d)
`, navCopy(language, "Actions"), navCopy(language, "Cancel"), navCopy(language, "Rename"), navCopy(language, "Delete"), navCopy(language, "ConfirmDelete"), sidebarFormLabel(index, language), d.Disabled, index == 7, sessionCopy(language, "NewSession"), sessionCopy(language, "Archived"), int(sidebarFormHeight(index, false)))
	return b.String()
}
