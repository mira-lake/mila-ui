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
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
	"github.com/mira-lake/mila-ui/icons/brands"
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

func newSessionSidebarProjects() []mila.SessionProject {
	return []mila.SessionProject{
		{
			ID: "project-workbench", Directory: "/workspace/workspace", Expanded: true,
			Sessions: []mila.SessionItem{
				{ID: "session-tree", Icon: brands.OpenAI(), Tone: mila.SessionRunning},
				{ID: "session-status", Icon: brands.Claude(), Tone: mila.SessionIdle},
				{ID: "session-review", Icon: brands.Claude(), Tone: mila.SessionUnread, Unread: true},
				{ID: "session-ui", Icon: brands.OpenAI(), Tone: mila.SessionIdle},
				{ID: "session-switch", Icon: icons.Sparkles(), Tone: mila.SessionWaiting},
				{ID: "session-archive", Icon: brands.Kimi(), Tone: mila.SessionIdle},
			},
		},
		{
			ID: "project-backup", Directory: "/workspace/studio-backup-recovery", Expanded: true,
			Sessions: []mila.SessionItem{
				{ID: "backup-copy", Icon: brands.OpenAI(), Tone: mila.SessionIdle},
				{ID: "backup-reply", Icon: brands.Claude(), Tone: mila.SessionUnread, Unread: true},
			},
		},
		{
			ID: "project-integration", Directory: "/workspace/integration-tests", Expanded: false,
			Sessions: []mila.SessionItem{
				{ID: "integration-runtime", Icon: brands.OpenAI(), Tone: mila.SessionRunning},
				{ID: "integration-approval", Icon: brands.OpenAI(), Tone: mila.SessionAgents},
				{ID: "integration-context", Icon: icons.Sparkles(), Tone: mila.SessionIdle},
				{ID: "integration-ping", Icon: brands.Kimi(), Tone: mila.SessionIdle},
				{ID: "integration-todo", Icon: brands.Claude(), Tone: mila.SessionOffline},
				{ID: "integration-draft", Icon: brands.Claude(), Tone: mila.SessionIdle},
			},
		},
		{
			ID: "project-empty", Directory: "/workspace/studio-soviet-territory", Expanded: true,
			Sessions: []mila.SessionItem{},
		},
	}
}

func sessionCopy(language, key string) string {
	en := strings.HasPrefix(exampleLocale([]string{language}), "en")
	switch key {
	case "project-workbench":
		return "workspace"
	case "project-backup":
		return "studio-backup-recovery"
	case "project-integration":
		if en {
			return "integration-tests"
		}
		return "integration-tests"
	case "project-empty":
		return "studio-soviet-territory"
	case "session-tree":
		if en {
			return "workspace-session list and project tree"
		}
		return "workspace-会话列表与项目树交互"
	case "session-status":
		if en {
			return "workspace-provider icons and status dots"
		}
		return "workspace-多程序图标与状态点对齐"
	case "session-review":
		if en {
			return "workspace-context menu convergence"
		}
		return "workspace-右键对象菜单收敛"
	case "session-ui":
		if en {
			return "workspace-ui design"
		}
		return "workspace-ui设计"
	case "session-switch":
		if en {
			return "workspace-session switch loading"
		}
		return "workspace-工作台切换会话加载优化"
	case "session-archive":
		if en {
			return "workspace-archive and shortcut checks"
		}
		return "workspace-归档与快捷键回归验证"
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
			return "Check current workspace runtime status"
		}
		return "现在 workspace 运行态联调检查"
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
		return "我们做个测试 随意回我一句"
	case "integration-todo":
		if en {
			return "Review task capabilities"
		}
		return "Workspace 你是否有 todo 工具可用"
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
		return "活跃"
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
	case "EmptyProject":
		if en {
			return "No sessions yet"
		}
		return "暂无会话"
	case "CreateHere":
		if en {
			return "Create session here"
		}
		return "在此新建会话"
	case "EmptyFilter":
		if en {
			return "No matching sessions"
		}
		return "没有匹配的会话"
	case "ResetFilter":
		if en {
			return "Reset filters"
		}
		return "重置筛选"
	case "ProfileMenu":
		if en {
			return "Workspace menu · Alex"
		}
		return "工作区菜单 · Alex"
	case "Usage":
		if en {
			return "Subscription usage"
		}
		return "用量概览"
	case "Search":
		if en {
			return "Search sessions"
		}
		return "搜索会话"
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
			return "Offline"
		}
		return "离线"
	}
	return key
}

func sessionStatusText(language string, item mila.SessionItem) string {
	switch item.Tone {
	case mila.SessionRunning:
		return sessionCopy(language, "StatusRunning")
	case mila.SessionWaiting, mila.SessionInterrupting:
		return sessionCopy(language, "StatusWaiting")
	case mila.SessionAgents:
		return sessionCopy(language, "StatusAgents")
	case mila.SessionUnread:
		return sessionCopy(language, "StatusUnread")
	case mila.SessionOffline:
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
		var walk func([]mila.SessionItem)
		walk = func(items []mila.SessionItem) {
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

func (d *sidebarForm) sessionObjectMenu(c *ui.Context, id string, row ui.Element) {
	language := c.Locale()
	if d.Menus[id] == nil {
		d.Menus[id] = new(mila.ObjectMenuState)
	}
	c.Key("actions")
	actions := []mila.ObjectAction{
		{ID: "rename", Label: navCopy(language, "Rename"), Invoke: func(original string) { d.Last = "rename · " + original }},
		{ID: "pin", Label: navCopy(language, "Pin"), Invoke: func(original string) { d.Last = "pin · " + original }},
		{ID: "delete", Label: navCopy(language, "Delete"), Section: 1, Danger: true, ConfirmLabel: navCopy(language, "ConfirmDelete"), Invoke: func(original string) { d.Last = "delete · " + original }},
	}
	mila.ObjectMenu(c, d.Menus[id], mila.ObjectMenuOptions{
		ObjectID:     id,
		Title:        d.labels[id],
		TriggerLabel: navCopy(language, "Actions") + " · " + d.labels[id],
		CancelLabel:  navCopy(language, "Cancel"),
		Actions:      actions,
		ContextOnly:  true,
	}, row)
}

func renderSessionSidebarForm(c *ui.Context, d *sidebarForm, compact bool) {
	language := c.Locale()
	if d.Scope == "" {
		d.Scope = mila.ScopeAll
	}
	o := mila.SessionSidebarOptions{
		Label:               sidebarFormLabel(6, language),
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
		EmptyProjectText:    sessionCopy(language, "EmptyProject"),
		CreateHereLabel:     sessionCopy(language, "CreateHere"),
		EmptyFilterText:     sessionCopy(language, "EmptyFilter"),
		ResetFilterLabel:    sessionCopy(language, "ResetFilter"),
		ProfileInitial:      "L",
		ProfileName:         "Alex",
		ProfileMachine:      "West",
		ProfileLabel:        sessionCopy(language, "ProfileMenu"),
		UsageLabel:          sessionCopy(language, "Usage"),
		SearchLabel:         sessionCopy(language, "Search"),
		OnHome:              func() { d.Last = "home" },
		OnToggleSidebar:     func() { d.Last = "toggle-sidebar" },
		OnNewSession:        func() { d.Last = "new-session" },
		OnProjectLibrary:    func() { d.Last = "project-library" },
		OnAddProject:        func() { d.Last = "add-project" },
		OnNewInProject:      func(projectID string) { d.Last = "create · " + projectID },
		OnShowAll:           func(projectID string) { d.Last = "show-all · " + projectID },
		OnSelect: func(id string) {
			d.Selected = id
			d.Changes++
			d.Last = "view · " + id
		},
		OnProfile: func() { d.Last = "profile-menu" },
		OnUsage:   func() { d.Last = "usage" },
		Trailing:  d.sessionObjectMenu,
	}
	height := sidebarFormHeight(6, compact)
	c.Key("sidebar")
	pane := mila.SessionSidebar(c, d.Projects, o).Width(290).MaxWidthPercent(100).Height(height)
	if !compact {
		pane.Radius(mila.RadiusPanel).Clip().BorderWidth(1).BorderColor(c.Theme().Border.Alpha(.55))
	}
}

func sessionIconExpr(id string) string {
	switch id {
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

func sessionToneExpr(tone mila.SessionTone) string {
	switch tone {
	case mila.SessionRunning:
		return "mila.SessionRunning"
	case mila.SessionWaiting:
		return "mila.SessionWaiting"
	case mila.SessionAgents:
		return "mila.SessionAgents"
	case mila.SessionUnread:
		return "mila.SessionUnread"
	case mila.SessionOffline:
		return "mila.SessionOffline"
	default:
		return "mila.SessionIdle"
	}
}

func sessionSidebarCode(d *sidebarForm, language string) string {
	language = exampleLocale([]string{language})
	var b strings.Builder
	initial := newSidebarForm(6)
	initial.localize(6, language)
	b.WriteString("// Retain model.Projects ([]mila.SessionProject) with this window so\n// project folds and ShowAll state persist across builds.\nif model.Projects == nil {\n    model.Projects = []mila.SessionProject{\n")
	for _, p := range initial.Projects {
		fmt.Fprintf(&b, "        {\n            ID: %q, Name: %q, Directory: %q, Expanded: %t,\n", p.ID, p.Name, p.Directory, p.Expanded)
		if len(p.Sessions) == 0 {
			b.WriteString("            Sessions: []mila.SessionItem{},\n")
		} else {
			b.WriteString("            Sessions: []mila.SessionItem{\n")
			for _, s := range p.Sessions {
				fmt.Fprintf(&b, "                {ID: %q, Title: %q, Icon: %s, Tone: %s", s.ID, s.Title, sessionIconExpr(s.ID), sessionToneExpr(s.Tone))
				if s.StatusText != "" {
					fmt.Fprintf(&b, ", StatusText: %q", s.StatusText)
				}
				if s.Unread {
					b.WriteString(", Unread: true")
				}
				b.WriteString("},\n")
			}
			b.WriteString("            },\n")
		}
		b.WriteString("        },\n")
	}
	b.WriteString("    }\n}\n\n")
	fmt.Fprintf(&b, `if model.Menus == nil {
    model.Menus = map[string]*mila.ObjectMenuState{}
    model.Labels = map[string]string{}
    for _, p := range model.Projects {
        for _, s := range p.Sessions {
            model.Labels[s.ID] = s.Title
        }
    }
}
if model.Scope == "" {
    model.Scope = mila.ScopeAll
}
buildOriginalObjectActions := func(c *ui.Context, id string, row ui.Element) {
    if model.Menus[id] == nil {
        model.Menus[id] = new(mila.ObjectMenuState)
    }
    c.Key("actions")
    mila.ObjectMenu(c, model.Menus[id], mila.ObjectMenuOptions{
        ObjectID: id, Title: model.Labels[id], TriggerLabel: %q + " · " + model.Labels[id], CancelLabel: %q,
        ContextOnly: true,
        Actions: []mila.ObjectAction{
            {ID: "rename", Label: %q, Invoke: func(original string) { requestOriginalObject(original, "rename") }},
            {ID: "delete", Label: %q, Section: 1, Danger: true, ConfirmLabel: %q, Invoke: func(original string) { requestOriginalObject(original, "delete") }},
        },
    }, row)
}

mila.SessionSidebar(c, model.Projects, mila.SessionSidebarOptions{
    Label: %q, SelectedID: selectedID, Disabled: %t,
    Scope: &model.Scope, SearchOpen: &model.SearchOpen, SearchQuery: &model.SearchQuery,
    NewInProjectLabel: %q,
    OnSelect: navigateOriginalDestination,
    OnNewInProject: func(projectID string) { requestOriginalObject(projectID, "create") },
    Trailing: buildOriginalObjectActions,
}).Width(290).MaxWidthPercent(100).Height(%d)
`, navCopy(language, "Actions"), navCopy(language, "Cancel"), navCopy(language, "Rename"), navCopy(language, "Delete"), navCopy(language, "ConfirmDelete"), sidebarFormLabel(6, language), d.Disabled, sessionCopy(language, "NewSession"), int(sidebarFormHeight(6, false)))
	return b.String()
}
