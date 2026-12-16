package workbench_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchProjectManagementWiringAndBidirectionalSync(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.AdoptAppearance(app)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Collapse right tool panel, then hover the Projects section header and click 管理项目 (OnManage).
	if err := tt.Click("收起右侧面板"); err != nil {
		t.Fatalf("collapse tool panel: %v", err)
	}
	tt.Frame()
	projHeader, ok := tt.AccessByRole(ui.RoleButton, "项目")
	if !ok {
		t.Fatal("missing 项目 section header button")
	}
	tt.MoveTo(ui.Point{X: projHeader.Bounds.X + 16, Y: projHeader.Bounds.Y + projHeader.Bounds.H/2})
	tt.Frame()
	manageBtn, ok := tt.AccessByRole(ui.RoleButton, "管理项目")
	if !ok {
		t.Fatal("hovering 项目 section header did not reveal 管理项目 button")
	}
	tt.ClickAt(manageBtn.Bounds.Center())
	tt.Frame()
	if !tt.HasText("项目管理") || !tt.HasText("node-west +2") || !tt.HasText("全局 · 3 节点") {
		t.Fatalf("clicking 管理项目 did not open CollectionView Project Management view; texts=%v", tt.Texts())
	}
	// Expand right panel button must remain reachable on the Project Management header when tool panel is collapsed.
	if err := tt.Click("展开右侧面板"); err != nil {
		t.Fatalf("expand tool panel from Project Management header: %v", err)
	}
	tt.Frame()
	if _, visible := tt.Find("右侧面板"); !visible {
		t.Fatal("expand tool panel button in Project Management header did not reopen tool panel")
	}

	// 2. Close Project Management, open Create Project modal via sidebar 新建项目 (OnNewProject),
	//    use pathpicker.PathInput to auto-fill Name, Prefix, and Git remote, then save.
	clickEnabledButton(t, tt, "关闭")
	if tt.HasText("项目管理") {
		t.Fatal("closing Project Management left 项目管理 mounted")
	}
	if err := tt.Click("新建项目"); err != nil {
		t.Fatalf("click sidebar 新建项目: %v", err)
	}
	tt.Frame()
	if !tt.HasText("创建项目") {
		t.Fatalf("clicking sidebar 新建项目 did not open Create Project dialog; texts=%v", tt.Texts())
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus pathpicker directory input: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 已识别远端 (github.com/acme/orbit-cli)") {
		t.Fatalf("pathpicker input did not detect simulated .git repo; texts=%v", tt.Texts())
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit create project: %v", err)
	}
	tt.Frame()
	if tt.HasText("创建项目") {
		t.Fatalf("Create Project dialog did not close after valid save; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "orbit-cli"); !ok {
		t.Fatal("newly created project orbit-cli did not sync into left sidebar tree")
	}

	// 3. Open Project Management via Command Palette (act:manage-projects), edit orbit-cli -> orbit-core, and verify sidebar sync.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("管理项目")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("项目管理") || !tt.HasText("orbit-cli") {
		t.Fatalf("Command Palette 管理项目 did not open Project Management with orbit-cli; texts=%v", tt.Texts())
	}
	if err := tt.Click("配置项目 · orbit-cli"); err != nil {
		t.Fatalf("open config view for orbit-cli: %v", err)
	}
	tt.Frame()
	editName, okEditName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okEditName {
		t.Fatal("missing 项目名称 text field in Project Config view")
	}
	tt.ClickAt(editName.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("orbit-core")
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save edited project: %v", err)
	}
	tt.Frame()
	if !tt.HasText("orbit-core") {
		t.Fatal("edited project name orbit-core did not sync to Project Management and sidebar")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "orbit-core"); !ok {
		t.Fatal("sidebar tree did not reflect renamed project orbit-core")
	}

	hasSidebarTreeItem := func(name string) bool {
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleTreeItem && n.Name == name && n.Bounds.X < 310 {
				return true
			}
		}
		return false
	}

	// 4. Undoable soft-hide orbit-core from left sidebar without losing config, then restore it from Hidden filter.
	if err := tt.Click("在侧栏隐藏 · orbit-core"); err != nil {
		t.Fatalf("start hide undo for orbit-core: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if hasSidebarTreeItem("orbit-core") {
		t.Fatalf("soft-hidden project orbit-core remained visible in left sidebar tree; texts=%v", tt.Texts())
	}
	if _, ok := tt.Find("已隐藏 · orbit-core"); !ok {
		t.Fatalf("expected UndoSucceeded receipt for orbit-core during feedback window; texts=%v", tt.Texts())
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("switch to Hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("orbit-core") {
		t.Fatal("soft-hidden project orbit-core missing under Hidden filter")
	}
	if err := tt.Click("恢复到侧栏 · orbit-core"); err != nil {
		t.Fatalf("start restore undo for orbit-core: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if !hasSidebarTreeItem("orbit-core") {
		t.Fatal("restoring hidden project orbit-core did not return it to left sidebar tree")
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("return to All filter: %v", err)
	}
	tt.Frame()

	// 5. Search a node ID to auto-expand studio-app and relink node-east path via pathpicker modal:
	// wrong-remote directory is rejected, matching-remote mirror succeeds.
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus project search: %v", err)
	}
	tt.Type("node-east")
	tt.Frame()
	if err := tt.Click("修改目录路径 · node-east"); err != nil {
		t.Fatalf("open relink dialog for studio-app/node-east: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt wrong-remote relink path: %v", err)
	}
	tt.Frame()
	if !tt.HasText("该目录指向其他仓库") {
		t.Fatalf("wrong-remote relink did not show mismatch error; texts=%v", tt.Texts())
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink path input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save valid relink path: %v", err)
	}
	tt.Frame()
	if !tt.HasText("~/workspaces/studio-app-mirror") {
		t.Fatalf("relinked node-east path missing from Project Management tree; texts=%v", tt.Texts())
	}
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("refocus project search to clear: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()

	// 6. Hold-to-remove orbit-core inside Configure dialog Danger Zone -> removed from both Project Management and sidebar.
	if err := tt.Click("配置项目 · orbit-core"); err != nil {
		t.Fatalf("open configure dialog for orbit-core: %v", err)
	}
	tt.Frame()
	remRect, ok := tt.Find("移出工作台列表")
	if !ok {
		t.Fatal("missing Danger Zone hold-to-remove button for orbit-core")
	}
	removePoint := remRect.Center()
	tt.Press(removePoint, 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(removePoint)
	tt.Frame()
	if tt.HasText("orbit-core") {
		t.Fatal("hold-to-remove did not remove orbit-core from Project Management and sidebar")
	}

	// 7. Clicking any sidebar session immediately closes Project Management and reveals that session.
	if err := tt.Click("桌面壳层与侧栏装配"); err != nil {
		t.Fatalf("click sidebar session while Project Management open: %v", err)
	}
	tt.Frame()
	if tt.HasText("项目管理") {
		t.Fatal("clicking sidebar session did not close Project Management")
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, "桌面壳层与侧栏装配"); !ok {
		t.Fatal("clicking sidebar session did not return to session tab workspace")
	}

	// 8. Command Palette 新建项目 (act:new-project) opens Create Project dialog for a plain folder project.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	tt.Type("新建项目")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("创建项目") {
		t.Fatal("Command Palette 新建项目 did not open Create Project dialog")
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus plain folder path: %v", err)
	}
	tt.Type("~/notes/scratch")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("项目名称"); err != nil {
		t.Fatalf("focus plain folder name: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("scratch-notes")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("create plain folder project: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "scratch-notes"); !ok {
		t.Fatal("newly created plain folder project scratch-notes did not appear in sidebar")
	}
}

func TestWorkbenchNewSessionCreateProjectAutoSelects(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.AdoptAppearance(app)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "+ 新增项目")
	if !tt.HasText("创建项目") {
		t.Fatal("selecting + 新增项目 in launch project picker did not open Create Project dialog")
	}
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus project dir: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit create project: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("新会话输入框"); !ok {
		t.Fatal("creating project from New Session unexpectedly closed New Session")
	}
	projPicker, ok := tt.AccessByRole(ui.RolePopUpButton, "项目")
	if !ok || projPicker.Value != "orbit-cli" {
		t.Fatalf("New Session project picker did not auto-select newly created orbit-cli: ok=%v value=%q", ok, projPicker.Value)
	}
}

func TestWorkbenchNewSessionHonestDriftAutoWorktreeAndUnborn(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.AdoptAppearance(app)
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// 1. Open New Session on studio-app and switch node to node-east.
	if err := tt.Click("新建会话"); err != nil {
		t.Fatalf("open new session: %v", err)
	}
	tt.Frame()
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "node-east")

	// The drift banner reports the unpushed commits and offers to switch to node-west.
	if !tt.HasText("node-west 领先远端 2 个提交（未推送）") {
		t.Fatalf("missing honest unpushed drift summary on node-east; texts=%v", tt.Texts())
	}
	if _, hasDishonestPicker := tt.AccessByRole(ui.RolePopUpButton, "拉取基准"); hasDishonestPicker {
		t.Fatal("node-east has only 1 reachable baseline (origin/main) and must not offer another node's unpushed branch")
	}
	if err := tt.Click("切换到 node-west"); err != nil {
		t.Fatalf("click inline switch button 切换到 node-west: %v", err)
	}
	tt.Frame()

	// Now on node-west, both local ahead branch and Remote are physically reachable in 拉取基准 picker!
	nodePop, ok := tt.AccessByRole(ui.RolePopUpButton, "服务器")
	if !ok || nodePop.Value != "node-west" {
		t.Fatalf("clicking 切换到 node-west did not switch node to node-west: ok=%v value=%q", ok, nodePop.Value)
	}
	clickPopUpButton(t, tt, "拉取基准")
	clickOptionMatching(t, tt, "远端 · main")

	// 2. Unmaterialized Global node workstation-a on docs-site defaults to launchWorktreeNew and uses Windows path style.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "docs-site")
	clickPopUpButton(t, tt, "服务器")
	clickOptionMatching(t, tt, "workstation-a")
	if !tt.HasText(`首次在 workstation-a 启动时将自动拉取至 C:\workspaces\docs-site`) {
		t.Fatalf("expected Windows auto-clone path on workstation-a; texts=%v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "分支名"); !ok {
		t.Fatalf("unmaterialized Global node must default to launchWorktreeNew with inline branch input; texts=%v", tt.Texts())
	}

	// 3. Adding an unborn 0-commit repo (~/workspaces/empty-lab) disables Worktree switching and shows quiet unborn caption.
	clickPopUpButton(t, tt, "项目")
	clickOptionMatching(t, tt, "+ 新增项目")
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for empty-lab: %v", err)
	}
	tt.Type("~/workspaces/empty-lab")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit empty-lab: %v", err)
	}
	tt.Frame()
	wtPop, ok := tt.AccessByRole(ui.RolePopUpButton, "Worktree")
	if !ok || !wtPop.Disabled {
		t.Fatalf("Worktree picker must be disabled for unborn 0-commit repo: ok=%v disabled=%v", ok, wtPop.Disabled)
	}
	if !tt.HasText("仓库尚无提交，首次提交后可建 Worktree") {
		t.Fatalf("missing unborn repo caption in New Session; texts=%v", tt.Texts())
	}
}
