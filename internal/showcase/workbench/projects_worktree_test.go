package workbench

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectChangesProtectOnlyDetachedCheckouts(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	s.ensureProjectsInit("en")
	key := navParentKey{"wb-proj-ui", "wb-wt-ui-empty"}
	s.nav.selectWorktree(key)
	s.syncB1View("en")
	p := s.panels()
	p.saveFile("README.md", "saved")
	p.gitAction("stash")
	manager := &s.projectMgr
	rec, _ := findProjectRecord(s.projectRecords, key.projectID)
	if manager.unbindProjectNode(&s.projectRecords, rec.ID, p.location.node) ||
		!manager.unbindProjectNode(&s.projectRecords, rec.ID, "node-east") {
		t.Fatal("unbind did not distinguish the node holding a stash")
	}
	manager.openEditDialog(*rec, s.nodes)
	manager.Draft.Scope = projectScopeSingleNode
	manager.Draft.KeepNodeID = "workstation-a"
	if _, ok := manager.saveDraft(&s.projectRecords, s.nodes, "en"); ok || manager.Draft.Error == "" {
		t.Fatal("scope change dropped a stash")
	}
	manager.Draft.KeepNodeID = p.location.node
	manager.Draft.Kind = projectKindFolder
	if _, ok := manager.saveDraft(&s.projectRecords, s.nodes, "en"); ok || manager.Draft.Error == "" {
		t.Fatal("changing the project type dropped a stash")
	}
	manager.Draft.Kind = projectKindGit
	saved, ok := manager.saveDraft(&s.projectRecords, s.nodes, "en")
	if !ok {
		t.Fatalf("keeping the affected node failed: %s", manager.Draft.Error)
	}
	s.syncSavedProject("en", saved)
	if s.checkouts[key] != p || len(p.worktree.stashes) != 1 {
		t.Fatal("kept checkout lost its stash")
	}
}

func TestProjectDetachReasonStaysWithFirstBlockedCheckout(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	s.ensureProjectsInit("en")
	const project = "wb-proj-ui"
	visit := func(id string) *c1PanelsState {
		s.nav.selectWorktree(navParentKey{project, id})
		s.syncB1View("en")
		p := s.panels()
		p.editInspectorFile("README.md", func() string { return "draft" })
		return p
	}
	main := visit("wb-wt-ui-main")
	other := visit("wb-wt-ui-empty")
	for range 32 {
		if got := s.projectDetachReason(project, "node-west"); !strings.HasPrefix(got, other.location.branch+" · ") {
			t.Fatalf("inconsistent checkout order: %q", got)
		}
	}
	other.editInspectorFile("README.md", nil)
	if got := s.projectDetachReason(project, ""); !strings.HasPrefix(got, main.location.branch+" · ") {
		t.Fatalf("missing remaining blocker: %q", got)
	}
}

func TestProjectRemovalChecksRetainedFolderTabs(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	step(func() {
		s.nav.selectID("wb-sess-plan")
		s.workspaceChanged()
	})
	step(func() { s.openFileInB1Tab("en", "README.md") })
	clickWorkspaceFileEditor(t, tt, "README.md")
	tt.Type("draft")
	tt.Frame()
	step(func() { s.openProjectsManager("en") })
	step(func() {
		project, _ := findProjectRecord(s.projectRecords, "wb-proj-notes")
		s.projectMgr.openEditDialog(*project, s.nodes)
	})
	button, ok := tt.AccessByRole(ui.RoleButton, "Remove from workbench")
	if !ok || !button.Disabled || !tt.HasText("Save edits to README.md first") {
		t.Fatalf("folder removal did not explain the draft: present=%v disabled=%v", ok, button.Disabled)
	}
	init, ok := tt.AccessByRole(ui.RoleButton, "Initialize as Git repo")
	if !ok || !init.Disabled {
		t.Fatalf("Git initialization ignored the draft: present=%v disabled=%v", ok, init.Disabled)
	}
	tt.ClickAt(init.Bounds.Center())
	tt.Frame()
	manager := &s.projectMgr
	if manager.upgradeDraftPlainFolderToGit(&s.projectRecords, "en") || manager.Draft.Error == "" {
		t.Error("Git initialization did not recheck the draft")
	}
	project, _ := findProjectRecord(s.projectRecords, "wb-proj-notes")
	if project.Kind != projectKindFolder || manager.Draft.Kind != projectKindFolder ||
		manager.ensureFS().inspectDirOnNode("workstation-a", `~\notes\daily`).isGit() ||
		!s.panels().hasFileDraft("README.md") {
		t.Fatal("blocked initialization changed the folder or dropped its draft")
	}
}

func TestFolderGitInitializationRespectsPendingPath(t *testing.T) {
	projects := defaultWorkbenchProjects("en")
	project, _ := findProjectRecord(projects, "wb-proj-notes")
	var manager projectManagerState
	t.Cleanup(manager.close)
	manager.openEditDialog(*project, defaultWorkbenchNodes())
	manager.ensureFS().nodeFS("workstation-a").ensureDir(`~\notes\pending`)
	manager.Draft.PendingBindings[0].Path = `~\notes\pending`
	manager.onGitInitialized = func(string, projectRecord) {
		t.Fatal("initializing a pending path changed the original checkout")
	}
	if !manager.upgradeDraftPlainFolderToGit(&projects, "en") {
		t.Fatal(manager.Draft.Error)
	}
	manager.closeDialog()
	fs := manager.ensureFS()
	if project.Kind != projectKindFolder || fs.inspectDirOnNode("workstation-a", `~\notes\daily`).isGit() ||
		!fs.inspectDirOnNode("workstation-a", `~\notes\pending`).isGit() {
		t.Fatal("initialization did not stay with the chosen directory")
	}
}

func TestFolderGitInitializationKeepsSavedDocuments(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	tt, step := mountNavWorkspace(t, s, theme.AppearanceDark, "en")
	step(func() {
		s.nav.selectID("wb-sess-plan")
		s.workspaceChanged()
	})
	step(func() {
		s.panels().saveFile("README.md", "saved before initialization")
		s.openProjectsManager("en")
	})
	step(func() {
		project, _ := findProjectRecord(s.projectRecords, "wb-proj-notes")
		s.projectMgr.openEditDialog(*project, s.nodes)
	})
	if err := tt.Click("Initialize as Git repo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step(func() {
		s.leaveProjectsManager()
		s.workspaceChanged()
	})
	p := s.panels()
	if p.worktree == nil || p.location.parent.worktreeID == "" || p.files["README.md"].content != "saved before initialization" {
		t.Fatal("initializing the folder did not attach Git to its saved documents")
	}
	p.saveFile("README.md", "next change")
	if changes := p.changeFiles(); len(changes) != 1 || changes[0].OldText != "saved before initialization" {
		t.Fatal("first Git change lost the original saved text")
	}
}

func TestProjectsManagerViewCollectionTreeFilterRelinkHideAndHoldRemove(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)

	mode := ui.NewSignal(theme.AppearanceLight)
	closedCount := 0
	var saved []projectRecord
	var removed []string
	var hiddenEvents []string

	tt := newWorkbenchTester(t, func() {
		theme.Adopt(mode)
		renderProjectsManagerView(&state, &projects, nodes, ui.Current().Locale(), true, projectManagerActions{
			OnClose: func() { closedCount++ },
			OnSaved: func(rec projectRecord) { saved = append(saved, rec) },
			OnToggleHidden: func(id string, hidden bool) {
				if hidden {
					hiddenEvents = append(hiddenEvents, "hide:"+id)
				} else {
					hiddenEvents = append(hiddenEvents, "show:"+id)
				}
			},
			OnRemoved: func(id string) {
				removed = append(removed, id)
			},
		})
	}, 1100, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Verify distinct visual rendering across Light, Dark, and Pure Black OLED.
	snapshots := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		snapshots[m] = bytes.Clone(tt.Image().Pix)
		for _, want := range []string{"项目管理", "3 个项目 · 2 全局", "studio-app", "docs-site", "日常笔记", "全局 · 3 节点", "node-west +2", "已同步 · main", "普通目录"} {
			if !tt.HasText(want) {
				t.Fatalf("mode %v missing expected text %q; texts=%v", m, want, tt.Texts())
			}
		}
	}
	if bytes.Equal(snapshots[theme.AppearanceLight], snapshots[theme.AppearanceDark]) ||
		bytes.Equal(snapshots[theme.AppearanceDark], snapshots[theme.AppearanceBlack]) {
		t.Fatal("expected distinct rendered pixels across Light, Dark, and OLED appearances")
	}

	// Global-node branches start collapsed by default; single-node projects are leaf rows.
	if tt.HasText("~/workspaces/studio-app") {
		t.Fatal("global-node project should start collapsed by default")
	}
	if !state.tree.HasChildren("proj:wb-proj-ui") || !state.tree.HasChildren("proj:wb-proj-code") {
		t.Fatal("expected Global-Node projects to be expandable branch rows")
	}
	if state.tree.HasChildren("proj:wb-proj-notes") {
		t.Fatal("expected Single-Node project to be a leaf row without children")
	}

	// Verify CollectionView header controls do not overlap.
	searchField, okSearch := tt.AccessByRole(ui.RoleTextField, "搜索项目")
	newBtn, okNew := tt.AccessByRole(ui.RoleButton, "新增项目")
	closeBtn, okClose := tt.AccessByRole(ui.RoleButton, "关闭")
	if !okSearch || !okNew || !okClose {
		t.Fatalf("missing header controls: search=%v new=%v close=%v", okSearch, okNew, okClose)
	}
	if searchField.Bounds.W < 100 || searchField.Bounds.X+searchField.Bounds.W > newBtn.Bounds.X || newBtn.Bounds.X+newBtn.Bounds.W > closeBtn.Bounds.X {
		t.Fatalf("header controls overlapped or squeezed: search=%+v new=%+v close=%+v", searchField.Bounds, newBtn.Bounds, closeBtn.Bounds)
	}

	// Filter segmented control switches between Global, Single, Hidden, and All.
	if err := tt.Click("全局"); err != nil {
		t.Fatalf("click global filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("studio-app") || !tt.HasText("docs-site") || tt.HasText("日常笔记") {
		t.Fatalf("global filter did not isolate global projects; texts=%v", tt.Texts())
	}
	if err := tt.Click("单节点"); err != nil {
		t.Fatalf("click single filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") || tt.HasText("studio-app") || tt.HasText("docs-site") {
		t.Fatalf("single filter did not isolate single-node project; texts=%v", tt.Texts())
	}
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("click hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("没有已隐藏的项目") {
		t.Fatalf("expected empty hidden state; texts=%v", tt.Texts())
	}
	if err := tt.Click("查看全部"); err != nil {
		t.Fatalf("click show all from empty hidden state: %v", err)
	}
	tt.Frame()
	if state.effectiveFilterScope() != projectFilterAll || !tt.HasText("studio-app") {
		t.Fatalf("show all did not restore all projects; scope=%q", state.filterScope)
	}

	// Searching for a node ID auto-expands matching Global-Node branch rows.
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	tt.Type("node-east")
	tt.Frame()
	if !tt.HasText("studio-app") || !tt.HasText("~/workspaces/studio-app") || tt.HasText("docs-site") {
		t.Fatalf("searching node node-east did not auto-expand studio-app node rows; texts=%v", tt.Texts())
	}

	// Unmatched search shows empty filter state and resets cleanly.
	tt.Type("-missing")
	tt.Frame()
	if !tt.HasText("没有匹配当前筛选条件的项目") {
		t.Fatalf("missing empty search state; texts=%v", tt.Texts())
	}
	if err := tt.Click("重置筛选"); err != nil {
		t.Fatalf("click reset filter: %v", err)
	}
	tt.Frame()
	if state.Query != "" || !tt.HasText("studio-app") || !tt.HasText("docs-site") || !tt.HasText("日常笔记") {
		t.Fatalf("reset filter did not restore all projects; query=%q", state.Query)
	}

	// Expand docs-site alone first: its only materialized node node-west must have Unbind disabled.
	state.tree.SetExpanded("proj:wb-proj-code", true)
	tt.Frame()
	if !tt.HasText("~/workspaces/docs-site") {
		t.Fatalf("expanded docs-site missing node sub-row; texts=%v", tt.Texts())
	}
	if rect, ok := tt.Find("解绑节点 · node-west"); !ok || rect.W <= 0 {
		t.Fatalf("missing Unbind button on docs-site/node-west: ok=%v rect=%+v", ok, rect)
	} else {
		tt.ClickAt(rect.Center())
		tt.Frame()
	}
	if len(projects[1].materializedBindings()) != 1 {
		t.Fatalf("disabled Unbind unexpectedly removed the only binding on docs-site: %+v", projects[1].Nodes)
	}
	state.tree.SetExpanded("proj:wb-proj-code", false)
	tt.Frame()

	// Expand studio-app to test Relink modal (pathpicker) and Unbind on multi-node project.
	state.tree.SetExpanded("proj:wb-proj-ui", true)
	tt.Frame()
	if !tt.HasText("~/workspaces/studio-app") || !tt.HasText("领先 2") {
		t.Fatalf("expanded studio-app missing node sub-row details; texts=%v", tt.Texts())
	}

	// Relink node-east on studio-app via PathInput modal: wrong remote must be rejected, matching remote mirror succeeds.
	if err := tt.Click("修改目录路径 · node-east"); err != nil {
		t.Fatalf("click relink node-east: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkProjectID != "wb-proj-ui" || state.relinkNodeID != "node-east" {
		t.Fatalf("relink modal did not open for studio-app/node-east: open=%v proj=%q node=%q", state.relinkOpen, state.relinkProjectID, state.relinkNodeID)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink pathpicker input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt mismatched-remote relink: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkError == "" {
		t.Fatalf("relink to different remote ~/workspaces/render-lab should be rejected: open=%v err=%q", state.relinkOpen, state.relinkError)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("rejected relink mutated node-east binding: ok=%v binding=%+v", ok, b)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink pathpicker input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save valid relinked path: %v", err)
	}
	tt.Frame()
	if state.relinkOpen || state.relinkPicker != nil {
		t.Fatalf("relink dialog/picker did not close cleanly: open=%v picker=%v err=%q", state.relinkOpen, state.relinkPicker, state.relinkError)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" || !b.CustomPath {
		t.Fatalf("studio-app node-east binding not updated: ok=%v binding=%+v", ok, b)
	}
	if !tt.HasText("~/workspaces/studio-app-mirror") || !tt.HasText("自定义目录") {
		t.Fatalf("relinked path or Custom label not rendered; texts=%v", tt.Texts())
	}

	// Unbind node-east on studio-app (3 -> 2 materialized nodes).
	if err := tt.Click("解绑节点 · node-east"); err != nil {
		t.Fatalf("click unbind node-east: %v", err)
	}
	tt.Frame()
	if _, stillBound := projects[0].bindingForNode("node-east"); stillBound {
		t.Fatal("node-east binding was not removed on unbind")
	}
	if !tt.HasText("全局 · 2 节点") {
		t.Fatalf("expected updated node count 全局 · 2 节点 after unbind; texts=%v", tt.Texts())
	}
	state.tree.SetExpanded("proj:wb-proj-ui", false)
	state.tree.SetExpanded("proj:wb-proj-code", false)
	tt.Frame()

	// Project rows expose 2 spacious actions (Configure + Undoable Hide) with Hold-to-Remove moved into Danger Zone.
	if _, ok := tt.Find("配置项目 · studio-app"); !ok {
		t.Fatal("missing Configure project action on studio-app row")
	}
	if _, staleRowRemove := tt.Find("移出列表 · 日常笔记"); staleRowRemove {
		t.Fatal("row-level hold-to-remove button should be moved into Project Config Danger Zone")
	}

	// Undoable Hide on 日常笔记: clicking starts countdown, clicking Undo cancels immediately without hiding.
	if err := tt.Click("在侧栏隐藏 · 日常笔记"); err != nil {
		t.Fatalf("start hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	if projects[2].Hidden {
		t.Fatal("project must not hide immediately before UndoButton countdown commits")
	}
	if !tt.HasText("日常笔记") {
		t.Fatal("row must stay visible while hide UndoButton is counting down")
	}
	if err := tt.Click("撤销 · 日常笔记"); err != nil {
		t.Fatalf("cancel hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2700 * time.Millisecond)
	tt.Frame()
	if projects[2].Hidden || len(hiddenEvents) != 0 {
		t.Fatalf("canceled hide undo unexpectedly hid project: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}

	// Start hide undo again and let 2.5s window commit + 600ms success receipt settle.
	if err := tt.Click("在侧栏隐藏 · 日常笔记"); err != nil {
		t.Fatalf("restart hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if !projects[2].Hidden || !slices.Equal(hiddenEvents, []string{"hide:wb-proj-notes"}) {
		t.Fatalf("hide undo did not commit after countdown: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}
	if !tt.HasText("3 个项目 · 2 全局 · 1 已隐藏") {
		t.Fatalf("subtitle did not include hidden count; texts=%v", tt.Texts())
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.HasText("日常笔记") {
		t.Fatal("hidden project should leave the default All list after UndoButton settles")
	}
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("switch to hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") {
		t.Fatal("hidden project missing under Hidden filter")
	}

	// Undoable Restore on 日常笔记 from Hidden filter.
	if err := tt.Click("恢复到侧栏 · 日常笔记"); err != nil {
		t.Fatalf("start restore undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if projects[2].Hidden || !slices.Equal(hiddenEvents, []string{"hide:wb-proj-notes", "show:wb-proj-notes"}) {
		t.Fatalf("restore undo did not commit: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("return to All filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") {
		t.Fatal("restored project did not return to All filter")
	}

	// Configure opens the 3-tab Project Configuration modal (640 DIP) with Multi-Node Scope Bar for Global studio-app.
	if err := tt.Click("配置项目 · studio-app"); err != nil {
		t.Fatalf("click configure studio-app: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.EditingID != "wb-proj-ui" || state.Draft.Name != "studio-app" || state.Draft.Prefix != "sa" {
		t.Fatalf("config dialog did not pre-populate studio-app: open=%v draft=%+v", state.DialogOpen, state.Draft)
	}
	// Full-pane ui/settings Project Configuration view replaces the table in-place:
	// breadcrumb back to 项目管理, vertical SubNav (基础与节点 / 随树带入 / 脚本命令),
	// grouped settings sections, and calm 管理 removal row (no loud Danger Zone card).
	for _, label := range []string{"项目管理", "基础与节点", "随树带入", "脚本命令", "基本信息", "节点目录", "从工作台移除项目"} {
		if !tt.HasText(label) {
			t.Fatalf("Project Config page missing expected label %q; texts=%v", label, tt.Texts())
		}
	}
	if tt.HasText("配置作用域") || tt.HasText("全部节点通用") || tt.HasText("危险区") {
		t.Fatalf("General tab must not render node scope bar or loud Danger Zone card; texts=%v", tt.Texts())
	}

	// Verify full-pane Project Config renders distinctly across Light, Dark, and Pure Black OLED.
	cfgSnaps := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		cfgSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(cfgSnaps[theme.AppearanceLight], cfgSnaps[theme.AppearanceDark]) ||
		bytes.Equal(cfgSnaps[theme.AppearanceDark], cfgSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct rendered pixels for Project Config view across Light, Dark, and OLED")
	}
	mode.Set(theme.AppearanceDark)
	tt.Frame()

	clickRole := func(role ui.AccessRole, name string) {
		t.Helper()
		node, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %v %q", role, name)
		}
		tt.ClickAt(node.Bounds.Center())
		tt.Frame()
	}
	selectConfigScope := func(target string) {
		t.Helper()
		clickRole(ui.RolePopUpButton, "配置作用域")
		found := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, target) {
				tt.ClickAt(n.Bounds.Center())
				tt.Frame()
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing scope option %q in 配置作用域 picker", target)
		}
	}

	// Section 1: Bind custom node path via Relink/Bind pathpicker modal and edit Prefix.
	if err := tt.Click("绑定节点路径"); err != nil {
		t.Fatalf("click bind node path from General section: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || !state.relinkAllowNodePick || state.relinkProjectID != "wb-proj-ui" {
		t.Fatalf("bind node modal did not open from General section: open=%v allowPick=%v proj=%q",
			state.relinkOpen, state.relinkAllowNodePick, state.relinkProjectID)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus bind node pathpicker input: %v", err)
	}
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save bound custom node path: %v", err)
	}
	tt.Frame()
	if state.relinkOpen || state.relinkPicker != nil {
		t.Fatalf("bind modal did not close cleanly: open=%v picker=%v", state.relinkOpen, state.relinkPicker)
	}
	clickRole(ui.RoleTextField, "前缀")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("sapp")
	tt.Frame()

	// Section 2 (Carry-Over): verify seeded copy patterns, add a new pattern, inspect node-west symlink override, and test workstation-a override + reset via scalable scope picker.
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over section: %v", err)
	}
	tt.Frame()
	if !tt.HasText("配置作用域") || !tt.HasText(".env") || !tt.HasText(".env.local") {
		t.Fatalf("Carry-Over section missing scope picker or seeded copy patterns; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "复制路径规则")
	tt.Type(".env.staging")
	tt.Frame()
	if err := tt.Click("添加规则"); err != nil {
		t.Fatalf("click add copy pattern: %v", err)
	}
	tt.Frame()
	if !tt.HasText(".env.staging") {
		t.Fatalf("added copy pattern .env.staging missing; texts=%v", tt.Texts())
	}
	if err := tt.Click("移除复制规则 · .env.local"); err != nil {
		t.Fatalf("remove copy pattern .env.local: %v", err)
	}
	tt.Frame()

	// Switch Scope picker to node-west -> shows 已覆写 + 恢复继承 + seeded docs-local symlink.
	selectConfigScope("node-west")
	if !tt.HasText("已覆写") || !tt.HasText("恢复继承") || !tt.HasText("docs-local") || !tt.HasText("→ ~/notes/studio-docs") {
		t.Fatalf("node-west Carry-Over scope missing expected override or symlink rule; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "Worktree 内路径")
	tt.Type("cache-local")
	tt.Frame()
	clickRole(ui.RoleTextField, "源目录路径")
	tt.Type("~/cache/studio")
	tt.Frame()
	if err := tt.Click("添加软链"); err != nil {
		t.Fatalf("click add symlink: %v", err)
	}
	tt.Frame()
	if !tt.HasText("cache-local") || !tt.HasText("→ ~/cache/studio") {
		t.Fatalf("added node-west symlink missing; texts=%v", tt.Texts())
	}

	// Switch Scope picker to workstation-a -> starts as 继承通用; adding a symlink promotes to 已覆写; 恢复继承 reverts it.
	selectConfigScope("workstation-a")
	if !tt.HasText("继承通用") || tt.HasText("恢复继承") {
		t.Fatalf("workstation-a should start inherited without reset button; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "Worktree 内路径")
	tt.Type("assets")
	tt.Frame()
	clickRole(ui.RoleTextField, "源目录路径")
	tt.Type("C:/shared/assets")
	tt.Frame()
	if err := tt.Click("添加软链"); err != nil {
		t.Fatalf("add workstation-a symlink: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已覆写") || !tt.HasText("恢复继承") {
		t.Fatalf("adding workstation-a symlink did not promote node override; texts=%v", tt.Texts())
	}
	if err := tt.Click("恢复继承"); err != nil {
		t.Fatalf("reset workstation-a to inherited: %v", err)
	}
	tt.Frame()
	if !tt.HasText("继承通用") || tt.HasText("C:/shared/assets") {
		t.Fatalf("resetting workstation-a did not clear override; texts=%v", tt.Texts())
	}

	// Section 3 (Hooks & Actions): inspect node-west Append policy, edit shared hooks & quick actions, verify env var reference.
	if err := tt.Click("脚本命令"); err != nil {
		t.Fatalf("switch to Hooks & Actions section: %v", err)
	}
	tt.Frame()
	selectConfigScope("node-west")
	if !tt.HasText("将在通用命令后追加：pnpm install") {
		t.Fatalf("node-west Setup append preview missing; texts=%v", tt.Texts())
	}
	if setupField, ok := tt.AccessByRole(ui.RoleTextField, "建树后脚本"); !ok || setupField.Value != "go mod download" {
		t.Fatalf("node-west Setup command field = (%v, %q), want (true, \"go mod download\")", ok, setupField.Value)
	}
	if !tt.HasText("常用开发或测试入口；自动注入 $MILA_ROOT_PATH、$MILA_WORKTREE_PATH、$MILA_BRANCH 与 $MILA_PORT。") {
		t.Fatalf("Hooks section missing env var reference description; texts=%v", tt.Texts())
	}

	selectConfigScope("全部节点通用")
	if !tt.HasText("开发服") || !tt.HasText("快检测试") {
		t.Fatalf("Shared Hooks & Actions missing seeded quick actions; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleCheckBox, "等前置脚本完成后再启动 Agent")
	clickRole(ui.RoleTextField, "命令名称")
	tt.Type("构建检查")
	tt.Frame()
	clickRole(ui.RoleTextField, "命令内容")
	tt.Type("pnpm build")
	tt.Frame()
	if err := tt.Click("建树后自动跑"); err != nil {
		t.Fatalf("toggle AutoRunOnCreate: %v", err)
	}
	tt.Frame()
	if err := tt.Click("添加命令"); err != nil {
		t.Fatalf("click add quick action: %v", err)
	}
	tt.Frame()
	if !tt.HasText("构建检查") || !tt.HasText("自动运行") {
		t.Fatalf("added quick action missing from list; texts=%v", tt.Texts())
	}

	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click save changes: %v", err)
	}
	tt.Frame()
	if state.DialogOpen {
		t.Fatalf("config view remained open after valid edit save; error=%q", state.Draft.Error)
	}
	if projects[0].Prefix != "sapp" || len(saved) != 3 || saved[len(saved)-1].Prefix != "sapp" {
		t.Fatalf("edit save did not update project prefix (and emit relink/unbind/save callbacks): proj=%+v saved=%+v", projects[0], saved)
	}
	if !slices.Equal(projects[0].Automation.CopyPatterns, []string{".env", ".env.staging"}) {
		t.Fatalf("saved CopyPatterns = %v, want [.env .env.staging]", projects[0].Automation.CopyPatterns)
	}
	if !projects[0].Automation.Hooks.WaitBeforeAgent || len(projects[0].Automation.QuickActions) != 3 {
		t.Fatalf("saved Hooks/QuickActions mismatch: hooks=%+v qa=%+v", projects[0].Automation.Hooks, projects[0].Automation.QuickActions)
	}
	if ov, ok := projects[0].NodeOverrides["node-west"]; !ok || len(ov.Symlinks) != 2 || ov.Hooks.SetupPolicy != hookPolicyAppend {
		t.Fatalf("saved node-west NodeOverride mismatch: ok=%v ov=%+v", ok, ov)
	}
	if _, hasWorkstationA := projects[0].NodeOverrides["workstation-a"]; hasWorkstationA {
		t.Fatalf("reset workstation-a node override should not be saved: %+v", projects[0].NodeOverrides)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" {
		t.Fatalf("edit save did not preserve custom node binding created via General section: ok=%v binding=%+v nodes=%+v", ok, b, projects[0].Nodes)
	}

	// Single-node plain folder project (日常笔记): hides scope selector, shows 1-line note on Carry-Over, and hosts calm Manage Hold-to-Remove.
	if err := tt.Click("配置项目 · 日常笔记"); err != nil {
		t.Fatalf("open configure view for 日常笔记: %v", err)
	}
	tt.Frame()
	if tt.HasText("配置作用域") || tt.HasText("全部节点通用") {
		t.Fatal("Single-Node project must hide the node scope selector")
	}
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over on plain folder: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Worktree 随树带入仅适用于 Git 仓库项目。") {
		t.Fatalf("plain folder Carry-Over missing 1-line git-only note; texts=%v", tt.Texts())
	}
	if err := tt.Click("基础与节点"); err != nil {
		t.Fatalf("return to General tab for Danger Zone test: %v", err)
	}
	tt.Frame()

	// Danger Zone Hold-to-Remove requires continuous hold; quick tap must not remove the project.
	removeRect, ok := tt.Find("移出工作台列表")
	if !ok {
		t.Fatal("missing Danger Zone hold-to-remove button for 日常笔记")
	}
	center := removeRect.Center()
	if err := tt.Click("移出工作台列表"); err != nil {
		t.Fatalf("tap Danger Zone hold-to-remove button: %v", err)
	}
	tt.Frame()
	if len(projects) != 3 || len(removed) != 0 {
		t.Fatalf("quick tap unexpectedly removed project: len=%d removed=%v", len(projects), removed)
	}

	tt.Press(center, 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(center)
	tt.Frame()
	if len(projects) != 2 || !slices.Equal(removed, []string{"wb-proj-notes"}) || state.DialogOpen {
		t.Fatalf("Danger Zone hold-to-remove did not remove wb-proj-notes and close dialog: len=%d removed=%v open=%v", len(projects), removed, state.DialogOpen)
	}
	if tt.HasText("日常笔记") {
		t.Fatal("removed project row is still rendered")
	}

	// Close button triggers OnClose.
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	tt.Frame()
	if closedCount != 1 {
		t.Fatalf("closedCount = %d, want 1", closedCount)
	}
}
