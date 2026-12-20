package workbench

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectFormDialogPathPickerAutoFillSegmentedAndSave(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)
	state.openNewDialog(nodes)

	// Server dropdown options show only node ID for online nodes and Offline meta for offline nodes.
	nodeOpts := projectNodeSelectOptions([]nodeHostInfo{
		{ID: "node-west", Label: "node-west", DefaultRoot: "~/workspaces", Online: true},
		{ID: "node-b", Label: "node-b", DefaultRoot: "~/workspaces", Online: false},
	}, "zh-Hans")
	if nodeOpts[0].Meta != "" || nodeOpts[1].Meta != "离线" || !nodeOpts[1].Disabled {
		t.Fatalf("unexpected projectNodeSelectOptions: %+v", nodeOpts)
	}

	var saved []projectRecord
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(style.Size(style.Fill, style.Fill)).Children(func() {
			renderProjectFormDialog(&state, &projects, nodes, ui.Current().Locale(), true, func(rec projectRecord) {
				saved = append(saved, rec)
			}, nil)
		})
	}, 900, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Add modal exposes 2-mode switcher (目录 / 克隆仓库), removes manual Git/Folder toggle, and never renders Config sections.
	if tt.HasText("随树带入") || tt.HasText("脚本命令") || tt.HasText("危险区") {
		t.Fatalf("Add modal rendered forbidden config sections; texts=%v", tt.Texts())
	}
	if _, hasManualKind := tt.AccessByRole(ui.RoleRadio, "Git 仓库"); hasManualKind {
		t.Fatal("Add modal must remove manual [Git 仓库 | 普通文件夹] toggle")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "目录"); !ok {
		t.Fatal("missing 目录 mode segment")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "克隆仓库"); !ok {
		t.Fatal("missing 克隆仓库 mode segment")
	}

	// Verify compact 520-DIP dialog geometry and Section 1 (Node + PathInput) above Section 2 (Name + Prefix).
	dlg, okDlg := tt.AccessByRole(ui.RoleDialog, "新增项目")
	nodeField, okNode := tt.AccessByRole(ui.RolePopUpButton, "所在节点")
	pathField, okPath := tt.AccessByRole(ui.RoleComboBox, "项目目录")
	nameField, okName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	prefixField, okPrefix := tt.AccessByRole(ui.RoleTextField, "前缀")
	if !okDlg || !okNode || !okPath || !okName || !okPrefix {
		t.Fatalf("missing dialog controls: dlg=%v node=%v path=%v name=%v prefix=%v", okDlg, okNode, okPath, okName, okPrefix)
	}
	if dlg.Bounds.W < 480 || dlg.Bounds.W > 522 || dlg.Bounds.X+dlg.Bounds.W > 900 || dlg.Bounds.Y+dlg.Bounds.H > 760 {
		t.Fatalf("dialog bounds unexpected: %+v", dlg.Bounds)
	}
	if pathField.Bounds.Y >= nameField.Bounds.Y {
		t.Fatalf("expected hero PathInput above Name field: path=%+v name=%+v", pathField.Bounds, nameField.Bounds)
	}
	if nodeField.Bounds.X+nodeField.Bounds.W > pathField.Bounds.X+1 {
		t.Fatalf("node picker overlapped pathpicker input: node=%+v path=%+v", nodeField.Bounds, pathField.Bounds)
	}
	if nameField.Bounds.X+nameField.Bounds.W > prefixField.Bounds.X+1 {
		t.Fatalf("name and prefix inputs overlapped: name=%+v prefix=%+v", nameField.Bounds, prefixField.Bounds)
	}

	// Typing a real Git repo with remote shows canonical remote badge and quiet read-only remote line.
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus pathpicker input: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if state.Draft.Name != "orbit-cli" || state.Draft.Prefix != "oc" || !state.Draft.DetectedGit || state.Draft.RemoteURL != "https://github.com/acme/orbit-cli.git" {
		t.Fatalf("path auto-fill mismatch: draft=%+v", state.Draft)
	}
	if !tt.HasText("Git 仓库 · 已识别远端 (github.com/acme/orbit-cli)") {
		t.Fatalf("expected canonical remote badge; texts=%v", tt.Texts())
	}
	if !tt.HasText("远端：https://github.com/acme/orbit-cli.git") {
		t.Fatalf("expected quiet read-only remote line; texts=%v", tt.Texts())
	}

	// Switching POSIX -> POSIX (node-west -> node-east) clears stale path that does not exist on node-east.
	selectNode := func(target string) {
		nf, ok := tt.AccessByRole(ui.RolePopUpButton, "所在节点")
		if !ok {
			nf, ok = tt.AccessByRole(ui.RolePopUpButton, "落地节点")
		}
		if !ok {
			t.Fatalf("missing node picker before selecting %s", target)
		}
		tt.ClickAt(nf.Bounds.Center())
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, target) {
				tt.ClickAt(n.Bounds.Center())
				tt.Frame()
				return
			}
		}
		t.Fatalf("node option %q not found", target)
	}
	selectNode("node-east")
	if state.Draft.NodeID != "node-east" || state.Draft.Path != "" || state.Draft.DetectedGit || state.Draft.Name != "" {
		t.Fatalf("POSIX->POSIX node switch did not clear stale path: node=%q path=%q git=%v name=%q",
			state.Draft.NodeID, state.Draft.Path, state.Draft.DetectedGit, state.Draft.Name)
	}

	// On node-east, picking ~/workspaces/render-lab detects non-main branch "develop" and saves it faithfully.
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus node-east path input: %v", err)
	}
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit render-lab: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 1 {
		t.Fatalf("render-lab save failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	if saved[0].DefaultBaseBranch != "develop" || saved[0].Nodes[0].DefaultBranch != "develop" || saved[0].RemoteURL != "git@github.com:acme/render-lab.git" {
		t.Fatalf("render-lab did not preserve detected develop branch/remote: %+v", saved[0])
	}

	// Local-only Git repo (~/workspaces/local-proto on node-west): auto-locks Single-node, requires NO remote!
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus local-proto path: %v", err)
	}
	tt.Type("~/workspaces/local-proto")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 仅本地（支持本地 Worktree）") {
		t.Fatalf("missing local-only git status badge; texts=%v", tt.Texts())
	}
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || !globalOpt.Disabled {
		t.Fatalf("expected 全局节点 disabled for local-only git repo: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit local-proto without remote: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 2 {
		t.Fatalf("local-only git repo should save cleanly without remote: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	if saved[1].Kind != projectKindGit || saved[1].Scope != projectScopeSingleNode || saved[1].RemoteURL != "" {
		t.Fatalf("unexpected local-only git record: %+v", saved[1])
	}

	// Unborn 0-commit repo (~/workspaces/empty-lab), bare repo, unsafe path, missing path, subdir & linked worktree.
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for error probes: %v", err)
	}
	for _, blocked := range []struct {
		path string
		want string
	}{
		{"~/workspaces/archive.git", "Bare 仓库"},
		{"~/Downloads", "系统目录"},
		{"~/workspaces/does-not-exist", "未找到该目录"},
		{"~/workspaces/studio-app/packages/web", "该节点路径已注册为项目「studio-app」"},
		{"~/workspaces/studio-app-wt-nav", "该节点路径已注册为项目「studio-app」"},
	} {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(blocked.path)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !tt.HasText(blocked.want) {
			t.Fatalf("path %q missing expected notice %q; texts=%v", blocked.path, blocked.want, tt.Texts())
		}
		if err := tt.Click("创建项目"); err != nil {
			t.Fatalf("click submit for blocked path %q: %v", blocked.path, err)
		}
		tt.Frame()
		if !state.DialogOpen || len(saved) != 2 {
			t.Fatalf("blocked path %q unexpectedly saved: open=%v saved=%d", blocked.path, state.DialogOpen, len(saved))
		}
		if err := tt.Click("项目目录"); err != nil {
			t.Fatalf("refocus path input: %v", err)
		}
	}

	// Save unborn 0-commit repo empty-lab -> records Unborn: true cleanly.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/empty-lab")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 尚无提交") {
		t.Fatalf("missing unborn repo warning badge; texts=%v", tt.Texts())
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit empty-lab: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 3 || !saved[2].Nodes[0].Unborn {
		t.Fatalf("empty-lab did not save with Unborn=true: open=%v saved=%d last=%+v", state.DialogOpen, len(saved), saved[len(saved)-1])
	}

	// Canonical Remote Deduplication in Existing mode:
	// Unbind node-east from studio-app (which uses SSH on node-west), then add node-east -> ~/workspaces/studio-app (HTTPS).
	state.unbindProjectNode(&projects, "wb-proj-ui", "node-east")
	beforeCount := len(projects)
	state.openNewDialog(nodes)
	tt.Frame()
	selectNode("node-east")
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for dedup: %v", err)
	}
	tt.Type("~/workspaces/studio-app")
	tt.Frame()
	if !tt.HasText("已存在全局项目「studio-app」，确认后将直接把 node-east 绑定到该项目（不重复创建）") {
		t.Fatalf("missing canonical remote dedup notice banner; texts=%v", tt.Texts())
	}
	if err := tt.Click("绑定到已有项目"); err != nil {
		t.Fatalf("click 绑定到已有项目: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(projects) != beforeCount {
		t.Fatalf("dedup bind created duplicate or stayed open: open=%v len=%d want=%d", state.DialogOpen, len(projects), beforeCount)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("dedup did not bind node-east onto studio-app: ok=%v b=%+v", ok, b)
	}

	// Plain folder with InitGit=true (via pathpicker mkdir) actually initializes .git in fs and creates Single-node Git repo.
	state.openNewDialog(nodes)
	tt.Frame()
	if tt.FrameRequested() {
		tt.Frame() // The path input has measured its trailing browse action.
	}
	if err := tt.Click("浏览目录"); err != nil {
		t.Fatalf("open PathPickerDialog: %v", err)
	}
	tt.Frame()
	if err := tt.Click("notes"); err != nil {
		t.Fatalf("click notes quick place: %v", err)
	}
	tt.Frame()
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("click New Folder inside PathPickerDialog: %v", err)
	}
	tt.Frame()
	tt.MoveTo(ui.Point{}) // Leave the toolbar tooltip before dismissing the picker with Escape.
	tt.Type("field-log")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for new folder: %v", err)
	}
	tt.Type("~/notes/field-log")
	tt.Frame()
	if !tt.HasText("普通文件夹") {
		t.Fatalf("expected plain folder badge for newly created folder; texts=%v", tt.Texts())
	}
	if err := tt.Click("初始化为 Git 仓库（自动创建初始提交以启用 Worktree）"); err != nil {
		t.Fatalf("toggle InitGit checkbox: %v", err)
	}
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit plain folder with InitGit=true: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 5 {
		t.Fatalf("InitGit plain folder save failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	initRec := saved[4]
	if initRec.Kind != projectKindGit || initRec.Scope != projectScopeSingleNode || initRec.DefaultBaseBranch != "main" || initRec.Nodes[0].Unborn {
		t.Fatalf("unexpected InitGit saved project: %+v", initRec)
	}
	if insp := state.ensureFS().inspectDirOnNode("node-west", "~/notes/field-log"); insp.Kind != dirInspectGitRepo {
		t.Fatalf("InitGit did not mutate simulated FS: insp=%+v", insp)
	}

	// Mode 2 (克隆仓库): validates URL, shows SSH/credentials caption, auto-fills destination & clones into fs, plus canonical dedup.
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("克隆仓库"); err != nil {
		t.Fatalf("switch to Clone mode: %v", err)
	}
	tt.Frame()
	if !tt.HasText("使用目标节点已配置的 SSH 密钥或 Git 凭据，无需在此登录") {
		t.Fatalf("Clone mode missing auth caption; texts=%v", tt.Texts())
	}
	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("focus clone URL input: %v", err)
	}
	tt.Type("file:///tmp/bad.git")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit invalid clone URL: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "remote" {
		t.Fatalf("invalid clone URL should fail remote validation: open=%v field=%q err=%q", state.DialogOpen, state.Draft.ErrorField, state.Draft.Error)
	}

	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("refocus clone URL input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("git@github.com:acme/new-service.git")
	tt.Frame()
	if state.Draft.Name != "new-service" || state.Draft.Prefix != "ns" || state.Draft.Path != "~/workspaces/new-service" {
		t.Fatalf("clone URL auto-fill mismatch: name=%q prefix=%q path=%q", state.Draft.Name, state.Draft.Prefix, state.Draft.Path)
	}
	// Switching node to workstation-a recomputes Windows target path cleanly.
	selectNode("workstation-a")
	if state.Draft.Path != `C:\workspaces\new-service` {
		t.Fatalf("clone path on workstation-a = %q, want C:\\workspaces\\new-service", state.Draft.Path)
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit valid clone on workstation-a: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 6 {
		t.Fatalf("clone submit failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	clonedRec := saved[5]
	if clonedRec.Kind != projectKindGit || clonedRec.Scope != projectScopeGlobal || clonedRec.Slug != "new-service" ||
		clonedRec.Nodes[0].NodeID != "workstation-a" || clonedRec.Nodes[0].Path != `C:\workspaces\new-service` {
		t.Fatalf("unexpected cloned project record: %+v", clonedRec)
	}
	if insp := state.ensureFS().inspectDirOnNode("workstation-a", `C:\workspaces\new-service`); insp.Kind != dirInspectGitRepo {
		t.Fatalf("cloneRepoOnNode did not materialize dir on workstation-a fs: %+v", insp)
	}

	// Clone mode canonical dedup: cloning HTTPS docs-site onto node-east binds node-east into existing SSH docs-site!
	beforeCloneDedup := len(projects)
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("克隆仓库"); err != nil {
		t.Fatalf("switch to Clone mode for dedup: %v", err)
	}
	tt.Frame()
	selectNode("node-east")
	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("focus clone URL for dedup: %v", err)
	}
	tt.Type("https://github.com/acme/docs-site.git")
	tt.Frame()
	if !tt.HasText("已存在全局项目「docs-site」，确认后将直接把 node-east 绑定到该项目（不重复创建）") {
		t.Fatalf("missing clone dedup notice banner; texts=%v", tt.Texts())
	}
	if err := tt.Click("绑定到已有项目"); err != nil {
		t.Fatalf("click bind to existing docs-site in clone mode: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(projects) != beforeCloneDedup {
		t.Fatalf("clone dedup should bind without adding duplicate project: open=%v len=%d want=%d", state.DialogOpen, len(projects), beforeCloneDedup)
	}
	if b, ok := projects[1].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/docs-site" {
		t.Fatalf("clone dedup did not bind node-east onto docs-site: ok=%v b=%+v", ok, b)
	}

	// Also verify creating a Single-node Plain Folder project in English locale.
	tt.SetLocale("en")
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("Directory path"); err != nil {
		t.Fatalf("focus en path field: %v", err)
	}
	tt.Type("~/notes/scratch")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Draft.Name != "scratch" {
		t.Fatalf("expected auto-filled name scratch from ~/notes/scratch, got %q", state.Draft.Name)
	}
	if err := tt.Click("Project name"); err != nil {
		t.Fatalf("focus en name field: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Scratch Notes")
	tt.Frame()
	if err := tt.Click("Create project"); err != nil {
		t.Fatalf("submit en single-node folder: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 8 {
		t.Fatalf("single-node folder create failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	folderRec := saved[7]
	if folderRec.Kind != projectKindFolder || folderRec.Scope != projectScopeSingleNode ||
		folderRec.PinnedNodeID != "node-west" || folderRec.RemoteURL != "" || folderRec.Prefix != "sn" {
		t.Fatalf("unexpected saved folder record: %+v", folderRec)
	}
	if !strings.HasPrefix(folderRec.ID, "wb-proj-custom-") {
		t.Fatalf("unexpected generated project ID: %q", folderRec.ID)
	}
}

func TestProjectConfigDialogUpgradeRemoteUnlockAndStateFixes(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)

	var saved []projectRecord
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(style.Size(style.Fill, style.Fill)).Children(func() {
			renderProjectFormDialog(&state, &projects, nodes, ui.Current().Locale(), true, func(rec projectRecord) {
				saved = append(saved, rec)
			}, nil)
		})
	}, 1000, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	// 1. Plain folder project (wb-proj-notes): no manual Kind switch; one-way "初始化为 Git 仓库" upgrades and unlocks tabs + remote!
	state.openEditDialog(projects[2], nodes)
	tt.Frame()
	if _, hasManualKind := tt.AccessByRole(ui.RoleRadio, "普通文件夹"); hasManualKind {
		t.Fatal("Project Config Tab 1 must remove manual [Git 仓库 | 普通文件夹] switch")
	}
	if !tt.HasText("普通文件夹") || !tt.HasText("初始化为 Git 仓库") {
		t.Fatalf("plain folder config missing read-only status or one-way Git upgrade button; texts=%v", tt.Texts())
	}
	if err := tt.Click("初始化为 Git 仓库"); err != nil {
		t.Fatalf("click one-way upgrade to Git: %v", err)
	}
	tt.Frame()
	if state.Draft.Kind != projectKindGit || state.Draft.DefaultBaseBranch != "main" {
		t.Fatalf("upgrade to Git did not update draft: kind=%v branch=%q", state.Draft.Kind, state.Draft.DefaultBaseBranch)
	}
	if insp := state.ensureFS().inspectDirOnNode("workstation-a", `~\notes\daily`); insp.Kind != dirInspectGitRepo {
		t.Fatalf("upgrade to Git did not call initGitOnNode on fs: %+v", insp)
	}
	if _, stillHasUpgrade := tt.AccessByRole(ui.RoleButton, "初始化为 Git 仓库"); stillHasUpgrade {
		t.Fatal("upgrade button must disappear after switching to Git (no downgrade allowed)")
	}
	// Single-node Git project ALWAYS shows Git 远端 input, and Global unlocks once a valid remote URL is entered!
	remoteField, ok := tt.AccessByRole(ui.RoleTextField, "Git 远端")
	if !ok {
		t.Fatal("Single-node Git project must show Git 远端 input in General section")
	}
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || !globalOpt.Disabled {
		t.Fatalf("Global should be disabled until valid remote URL is entered: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	if !tt.HasText("填写合法 Git 远端地址后即可升级为全局节点项目") {
		t.Fatalf("missing remote-to-global unlock caption; texts=%v", tt.Texts())
	}
	tt.ClickAt(remoteField.Bounds.Center())
	tt.Frame()
	tt.Type("git@github.com:acme/daily-notes.git")
	tt.Frame()
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || globalOpt.Disabled {
		t.Fatalf("Global did not unlock after entering valid remote URL: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	// Carry-Over tab is now unlocked (no plain-folder-only restriction).
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to unlocked Carry-Over tab: %v", err)
	}
	tt.Frame()
	if tt.HasText("Worktree 随树带入仅适用于 Git 仓库项目。") || !tt.HasText("软链共享") {
		t.Fatalf("Carry-Over tab did not unlock after Git upgrade; texts=%v", tt.Texts())
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save upgraded project: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || projects[2].Kind != projectKindGit || projects[2].RemoteURL != "git@github.com:acme/daily-notes.git" {
		t.Fatalf("upgraded project save mismatch: open=%v proj=%+v", state.DialogOpen, projects[2])
	}

	// 2. Relink inside Edit Config is staged in Draft.PendingBindings: Cancel leaves *projects untouched, Save persists without clobber.
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	state.DialogScroll.ScrollTo(0, 260)
	tt.Frame()
	if err := tt.Click("修改目录 · node-east"); err != nil {
		t.Fatalf("open relink node-east inside Edit Config: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("stage relink path: %v", err)
	}
	tt.Frame()
	// *projects must NOT be mutated while Edit Config is still open!
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("relink inside Edit Config mutated *projects behind Cancel's back: ok=%v b=%+v", ok, b)
	}
	// Clicking Cancel discards staged relink completely.
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("cancel Edit Config after staged relink: %v", err)
	}
	tt.Frame()
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("Cancel did not preserve original node-east path: ok=%v b=%+v", ok, b)
	}

	// Reopen Edit Config, verify nonexistent dir is rejected, then relink node-east -> ~/workspaces/studio-app-mirror, and Save -> persists cleanly without clobber.
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	state.DialogScroll.ScrollTo(0, 260)
	tt.Frame()
	if err := tt.Click("修改目录 · node-east"); err != nil {
		t.Fatalf("reopen relink node-east inside Edit Config: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path second time: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/does-not-exist")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt nonexistent relink path: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkError == "" {
		t.Fatalf("nonexistent relink path should be rejected: open=%v err=%q", state.relinkOpen, state.relinkError)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink path second time: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("stage relink path second time: %v", err)
	}
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save Edit Config with staged relink: %v", err)
	}
	tt.Frame()
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" || b.DefaultBranch != "develop" {
		t.Fatalf("Save did not persist staged relink and inspected branch: ok=%v b=%+v", ok, b)
	}

	// 3. Global -> Single-node explicit "保留节点" keeper keeps the user-chosen node (workstation-a).
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	if err := tt.Click("单节点"); err != nil {
		t.Fatalf("switch studio-app scope to Single-node: %v", err)
	}
	tt.Frame()
	if !tt.HasText("仅保留所选节点，其余节点将移出此项目（不删磁盘文件）") {
		t.Fatalf("missing keep-node caption when switching Global->Single-node; texts=%v", tt.Texts())
	}
	keepPicker, ok := tt.AccessByRole(ui.RolePopUpButton, "保留节点")
	if !ok {
		t.Fatal("missing 保留节点 picker when downgrading multi-node Global project")
	}
	tt.ClickAt(keepPicker.Bounds.Center())
	tt.Frame()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, "workstation-a") {
			tt.ClickAt(n.Bounds.Center())
			tt.Frame()
			break
		}
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save Global->Single-node with workstation-a kept: %v", err)
	}
	tt.Frame()
	if projects[0].Scope != projectScopeSingleNode || projects[0].PinnedNodeID != "workstation-a" || len(projects[0].Nodes) != 1 || projects[0].Nodes[0].NodeID != "workstation-a" {
		t.Fatalf("Global->Single-node did not keep explicitly selected workstation-a: %+v", projects[0])
	}

	// 4. Cross-tab validation jump: invalid name/remote while on Tab 2 or Tab 3 automatically jumps back to Tab 1!
	state.openEditDialog(projects[1], nodes)
	tt.Frame()
	nameField, okName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okName {
		t.Fatal("missing 项目名称 field on docs-site")
	}
	tt.ClickAt(nameField.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if err := tt.Click("脚本命令"); err != nil {
		t.Fatalf("switch to Hooks tab before saving empty name: %v", err)
	}
	tt.Frame()
	if state.Draft.ConfigTab != projectConfigTabHooks {
		t.Fatalf("expected ConfigTab=%q, got %q", projectConfigTabHooks, state.Draft.ConfigTab)
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click Save while on Hooks tab with empty name: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "name" || state.Draft.ConfigTab != projectConfigTabGeneral {
		t.Fatalf("cross-tab name error did not jump back to General tab: open=%v field=%q tab=%q",
			state.DialogOpen, state.Draft.ErrorField, state.Draft.ConfigTab)
	}

	// Restore name, enter invalid remote URL, switch to Tab 2 (Carry-Over), click Save -> jumps back to Tab 1 with ErrorField="remote".
	nameField, okName = tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okName {
		t.Fatal("missing 项目名称 field after cross-tab jump")
	}
	tt.ClickAt(nameField.Bounds.Center())
	tt.Frame()
	tt.Type("docs-site")
	tt.Frame()
	remoteField, ok = tt.AccessByRole(ui.RoleTextField, "Git 远端")
	if !ok {
		t.Fatal("missing Git 远端 field on docs-site")
	}
	tt.ClickAt(remoteField.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("file:///not-allowed")
	tt.Frame()
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over tab before saving invalid remote: %v", err)
	}
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click Save while on Carry-Over tab with invalid remote: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "remote" || state.Draft.ConfigTab != projectConfigTabGeneral {
		t.Fatalf("cross-tab remote error did not jump back to General tab: open=%v field=%q tab=%q",
			state.DialogOpen, state.Draft.ErrorField, state.Draft.ConfigTab)
	}
	if len(saved) != 3 {
		t.Fatalf("expected 3 successful saves across config tests, got %d", len(saved))
	}
}
