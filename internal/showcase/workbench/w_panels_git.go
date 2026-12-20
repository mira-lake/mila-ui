package workbench

import (
	"fmt"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (p *c1PanelsState) resolvedCommitSHA(locale, sha string) string {
	if sha == "" {
		sha = p.selectedCommitSHA
	}
	if sha == "" {
		sha = p.git.SelectedSHA
	}
	if sha == "" {
		if commits := p.commits(locale); len(commits) > 0 {
			sha = commits[0].SHA
		}
	}
	return sha
}

func (p *c1PanelsState) commitChanges(locale, message string) {
	hasStaged := false
	for _, f := range p.changeFiles {
		if f.Staged {
			hasStaged = true
			break
		}
	}
	p.commitFiles(locale, message, hasStaged)
}

func (p *c1PanelsState) commitFiles(locale, message string, stagedOnly bool) {
	subject := strings.TrimSpace(message)
	if subject == "" || p.worktree == nil || len(p.changeFiles) == 0 {
		return
	}
	p.ensureCommits(locale)
	var committed []threadpanel.GitCommitFile
	var remaining []threadpanel.ChangeFile
	for _, f := range p.changeFiles {
		if !stagedOnly || f.Staged {
			committed = append(committed, threadpanel.GitCommitFile{
				Path:     f.Path,
				Added:    f.Added,
				Deleted:  f.Deleted,
				OldText:  f.OldText,
				NewText:  f.NewText,
				Language: f.Language,
			})
		} else {
			remaining = append(remaining, f)
		}
	}
	p.gitCommitSeq++
	// Keep the first sample ID stable and distinguish later diffs by
	// the seven-character revision shown on tabs.
	sha := fmt.Sprintf("e9%05x%033x", p.gitCommitSeq-1, p.gitCommitSeq)
	entry := threadpanel.GitCommit{
		SHA:       sha,
		ShortSHA:  sha[:7],
		Subject:   subject,
		Author:    "Dev-01",
		Timestamp: p.now,
		Files:     committed,
	}
	p.gitCommits = append([]threadpanel.GitCommit{entry}, p.gitCommits...)
	p.replaceChanges(remaining)
	p.worktree.ahead++
	p.worktree.unmergedCommits++
	p.git.CommitMessage = ""
	p.git.SelectedSHA = sha
	p.selectedCommitSHA = sha
}

type seedCommitSpec struct {
	sha    string
	zh, en string
	author string
	ago    time.Duration
	path   string
	add    uint64
	del    uint64
}

var seedCommitSpecs = []seedCommitSpec{
	{"c31d7f29b70df5015a1cffde3963cb9169ed4d02", "为已读标记增加键盘操作", "Add keyboard controls for review markers", "Dev-01", 12 * time.Minute, "internal/review/tests/keyboard_test.go", 65, 0},
	{"a81e965d578adbf7933f6a259c59d98dbe3e6b5e", "按当前版本筛选已读文件", "Filter reviewed files by their current revision", "Dev-01", 28 * time.Minute, "internal/review/state/cache/filter.go", 22, 10},
	{"8d9f1030ba725b94f9aefed869ca1e3802868f0e", "文件版本变化时重置已读标记", "Reset review markers when file revisions change", "Dev-01", 44 * time.Minute, "internal/review/state/revision.go", 39, 6},
	{"5c4602fe654b54ad3e3a1c1c5c788c24ae80a221", "按 Worktree 保存审阅进度", "Save review progress per worktree", "Dev-01", 63 * time.Minute, "internal/review/state/store.go", 31, 4},
	{"31c92a7b9acb048f36a263dff19a22217c23a730", "覆盖重命名与分支切换的回归场景", "Cover renames and branch switching", "Dev-01", 98 * time.Minute, "internal/review/tests/review_test.go", 42, 0},
	{"f209acd40132ae6ceded123ba90bd91c3fc3c118", "建立文件审阅状态与版本模型", "Define file review state and revision ownership", "Dev-01", 143 * time.Minute, "internal/review/legacy.go", 0, 18},
	{"d4a18c72e9031f6a4bc82e5d7019f4a2b8c30e11", "统一右侧面板各标签页左侧内容基线对齐", "Align left content rail across inspector tabs", "Dev-01", 3 * time.Hour, "ui/threadpanel/git.go", 18, 12},
	{"91e4b30f2c7d85a6104e9b2f6c1d3e5a7f8b2042", "文件面板支持多标签平铺与溢出下拉列表", "Add multi-file tabs and overflow menu to Files panel", "Dev-02", 4 * time.Hour, "ui/threadpanel/files_tabs.go", 164, 24},
	{"6c72a914d8e5f3b0291a4c6e8f0b2d4a6e8c1039", "变更面板默认折叠单行列表并移除窄屏抽屉", "Default Changes panel to collapsed rows without narrow drawer", "Dev-01", 5 * time.Hour, "ui/threadpanel/changes.go", 52, 68},
	{"4f81c2e7a5b3d9061e4f7a2c8d0e3b5f9a1c4028", "协作面板行样式对齐左侧 Workspace 会话列表", "Align Collaboration rows with workspace session list", "Dev-02", 6 * time.Hour, "ui/threadpanel/collaboration.go", 112, 84},
	{"2b95d4a8c1e6f7039a2b5c8d1e4f7a0b3c6d5017", "补充纯黑主题微徽章边框与文字对比度校验", "Verify OLED micro-badge border and foreground contrast", "Dev-01", 8 * time.Hour, "tests/threadpanel/collaboration_test.go", 48, 6},
	{"7e3a1f9c4b6d8025a7e9c1b3d5f7a9c1e3b56096", "统一路径复制子菜单（绝对路径 / 相对路径 / 文件名）", "Unify Copy Path submenu across Files, Changes, and FileTree", "Dev-03", 11 * time.Hour, "ui/filetree/filetree.go", 76, 18},
	{"5a0c8e2b7d4f1963c5a7e9b1d3f5a7c9e1b37085", "为文件树搜索补齐空态自动展开与输入聚焦", "Auto-open tree and focus search when no file is open", "Dev-02", 15 * time.Hour, "ui/threadpanel/files.go", 34, 9},
	{"1d6e9a4c8b2f5073e1d3a5c7b9f1e3d5a7c98074", "修复宽窄切换时侧边目录树显隐偏好记忆", "Preserve tree visibility preference across wide-narrow transitions", "Dev-01", 19 * time.Hour, "ui/threadpanel/files_state.go", 28, 11},
	{"8f2b4d6e0a9c3157f8b0d2e4a6c8f0b2d4e69063", "添加 YAML 头部属性悬停卡片预览", "Add YAML frontmatter HoverCard preview in Files header", "Dev-03", 24 * time.Hour, "ui/threadpanel/files_tabs.go", 94, 12},
	{"3c7e1a5d9b0f4268c3e5a7d9b1f3c5e7a9d10152", "保留隐藏工具栏模式下的选区悬浮格式条", "Keep floating format bar active when HideToolbar is enabled", "Dev-02", 29 * time.Hour, "ui/markdowneditor/markdowneditor.go", 8, 4},
	{"e94b2d8f6a1c5370b9d1f3a5c7e9b1d3f5a71241", "支持文件变更索引栏拖拽调宽与左右停靠", "Add draggable divider and side docking to Changes index", "Dev-01", 34 * time.Hour, "ui/threadpanel/changes_index.go", 68, 22},
	{"b61d8f3a5c0e9427d6f8a0c2e4b6d8f0a2c42330", "为长按停止按钮补充防误触阈值单测", "Cover Hold-to-stop threshold against accidental clicks", "Dev-03", 40 * time.Hour, "tests/threadpanel/collaboration_test.go", 39, 0},
	{"a28f5c1e7b4d0693f2c4e6b8d0a2f4c6e8b03429", "Workspace 标签页拖拽排序与溢出搜索补强", "Polish workspace tab drag reorder and overflow search", "Dev-02", 46 * time.Hour, "internal/showcase/workbench/b1_tabs.go", 82, 31},
	{"74e1a9c3f5b82064e4a6c8f0b2d4e6a8c0f24518", "修正分组列表展开按钮的键盘焦点顺序", "Fix keyboard focus order on expandable list controls", "Dev-01", 53 * time.Hour, "ui/list/list.go", 14, 7},
	{"59c3f7a1d8e24056c9f1a3d5e7b9c1f3a5d75607", "精简右侧面板默认排序并移除产物标签", "Streamline inspector tab order to five Git-focused panels", "Dev-01", 60 * time.Hour, "internal/showcase/workbench/c1_panels.go", 24, 32},
	{"38a7d1e5b9c46208a8d0e2b4c6f8a0d2e4b66796", "补测会话概览按可用高度均分展示额度", "Add viewport-fit balanced quota regression tests for Overview", "Dev-03", 68 * time.Hour, "tests/threadpanel/overview_test.go", 54, 8},
	{"1f5b9d3e7a2c8410f5d7e9a1c3b5f7d9e1a37885", "优化大仓库文件树延迟加载与滚动裁切", "Optimize deferred loading and scroll clipping in FileTree", "Dev-02", 75 * time.Hour, "tests/filetree/deferred_test.go", 42, 10},
	{"c04e8a2d6f1b9537e0a2d4f6b8c0e2a4d6f88974", "统一三主题分割线与细线边框对比度 Token", "Unify hairline divider contrast tokens across three themes", "Dev-01", 82 * time.Hour, "ui/threadpanel/chrome.go", 19, 14},
	{"9d3a7c1f5e0b8624a3c5f7e9b1d3a5c7f9e19063", "为协作树补充订阅徽章一键显隐开关", "Add header bell toggle for collaboration subscription pills", "Dev-02", 90 * time.Hour, "ui/threadpanel/collaboration.go", 31, 6},
	{"6b1e5a9c3d8f7402e1a3c5d7f9b1e3a5c7d90152", "为品牌图标扩展常用模型厂商矢量图元", "Expand brand vector icons for workspace providers", "Dev-03", 98 * time.Hour, "ui/icons/brands/brands.go", 46, 4},
	{"48f2c6a0e4b95173f2c4a6e8b0d2f4c6a8e01241", "初始化桌面审阅工作台三栏骨架与主题挂载", "Bootstrap three-pane desktop review workbench shell", "Dev-01", 110 * time.Hour, "internal/showcase/workbench/workbench.go", 210, 0},
}

func (p *c1PanelsState) seedCommits(locale string) []threadpanel.GitCommit {
	commits := make([]threadpanel.GitCommit, 0, 1+len(seedCommitSpecs))
	commits = append(commits, threadpanel.GitCommit{
		SHA:       "b74e91a463197e9cc8f422b32ac083beb62cc841",
		Subject:   wbText(locale, "在布局切换后保留文件审阅状态", "Preserve file review status across layout changes"),
		Author:    "Dev-01",
		Timestamp: p.now.Add(-3 * time.Minute),
		Files: []threadpanel.GitCommitFile{
			{
				Path:     "internal/review/view.go",
				Added:    88,
				Deleted:  20,
				Language: "go",
				OldText:  "package review\n\nfunc PreserveLayout(open bool) bool {\n\treturn open\n}\n",
				NewText:  "package review\n\n// PreserveLayout keeps review state intact across width switches.\nfunc PreserveLayout(open bool, width float32) bool {\n\treturn open && width > 0\n}\n",
			},
			{Path: "internal/review/state/store.go", Added: 46, Deleted: 8},
			{Path: "docs/review.md", Added: 58, Deleted: 12},
		},
	})
	for _, spec := range seedCommitSpecs {
		commits = append(commits, threadpanel.GitCommit{
			SHA:       spec.sha,
			Subject:   wbText(locale, spec.zh, spec.en),
			Author:    spec.author,
			Timestamp: p.now.Add(-spec.ago),
			Files:     []threadpanel.GitCommitFile{{Path: spec.path, Added: spec.add, Deleted: spec.del}},
		})
	}
	return commits
}

func (p *c1PanelsState) ensureCommits(locale string) []threadpanel.GitCommit {
	if len(p.gitCommits) == 0 {
		p.gitCommits = p.seedCommits(locale)
		p.gitCommitLocale = locale
		return p.gitCommits
	}
	if p.gitCommitLocale != locale {
		seeded := p.seedCommits(locale)
		bySHA := make(map[string]string, len(seeded))
		for _, cm := range seeded {
			bySHA[cm.SHA] = cm.Subject
		}
		p.gitCommits = append([]threadpanel.GitCommit(nil), p.gitCommits...)
		for i := range p.gitCommits {
			if subj, ok := bySHA[p.gitCommits[i].SHA]; ok {
				p.gitCommits[i].Subject = subj
			}
		}
		p.gitCommitLocale = locale
	}
	return p.gitCommits
}

func (p *c1PanelsState) commits(locale string) []threadpanel.GitCommit {
	if p.worktree == nil {
		return nil
	}
	return p.ensureCommits(locale)
}

func (m *worktreeMeta) remoteActions(locale string) (threadpanel.GitPrimaryAction, []threadpanel.GitMenuAction) {
	var primary threadpanel.GitPrimaryAction
	if !m.hasRemote {
		return primary, nil
	}
	fetch := threadpanel.GitMenuAction{ID: "fetch", Label: wbText(locale, "获取远端", "Fetch"), Command: "git fetch", Icon: icons.RefreshCw()}
	if !m.hasUpstream {
		primary = threadpanel.GitPrimaryAction{ID: "publish", Label: wbText(locale, "发布分支", "Publish branch")}
		return primary, []threadpanel.GitMenuAction{
			{ID: primary.ID, Label: primary.Label, Command: "git push -u", Icon: icons.Upload()}, fetch,
		}
	}
	push := threadpanel.GitMenuAction{ID: "push", Label: wbText(locale, "推送分支", "Push branch"), Command: "git push", Icon: icons.Upload()}
	if m.ahead > 0 {
		primary = threadpanel.GitPrimaryAction{
			ID:    "push",
			Label: wbText(locale, fmt.Sprintf("推送到远端 (%d)", m.ahead), fmt.Sprintf("Push to remote (%d)", m.ahead)),
		}
	} else {
		push.Disabled = true
		push.Reason = wbText(locale, "没有待推送的提交", "No commits to push")
		if m.behind > 0 {
			primary = threadpanel.GitPrimaryAction{
				ID:    "pull",
				Label: wbText(locale, fmt.Sprintf("拉取并同步 (%d)", m.behind), fmt.Sprintf("Pull updates (%d)", m.behind)),
			}
		}
	}
	return primary, []threadpanel.GitMenuAction{
		push, fetch,
		{ID: "pull", Label: wbText(locale, "拉取更新", "Pull"), Command: "git pull", Icon: icons.Download()},
	}
}

func (p *c1PanelsState) gitData(locale string) threadpanel.GitData {
	if p.worktree == nil {
		return threadpanel.GitData{}
	}
	commits := p.ensureCommits(locale)
	var added, deleted uint64
	commitFiles := make([]threadpanel.GitFileSelection, 0, len(p.changeFiles))
	for _, f := range p.changeFiles {
		added += f.Added
		deleted += f.Deleted
		commitFiles = append(commitFiles, threadpanel.GitFileSelection{
			Path:    f.Path,
			Staged:  f.Staged,
			Added:   f.Added,
			Deleted: f.Deleted,
		})
	}

	primary, actions := p.worktree.remoteActions(locale)
	showCommitBox := len(p.changeFiles) > 0
	if showCommitBox {
		primary = threadpanel.GitPrimaryAction{
			ID:    "commit",
			Label: wbText(locale, "保存并提交", "Commit changes"),
		}
	}

	syncState := threadpanel.GitSyncAheadBehind
	if p.worktree.ahead == 0 && p.worktree.behind == 0 {
		syncState = threadpanel.GitSyncEven
	}
	noChangesReason := ""
	if len(p.changeFiles) == 0 {
		noChangesReason = wbText(locale, "当前没有未提交改动", "No uncommitted changes")
	}

	var options []threadpanel.GitBranchOption
	for _, ref := range p.bases.choices() {
		options = append(options, threadpanel.GitBranchOption{ID: ref, Label: ref, Meta: "a71c9e2"})
	}
	return threadpanel.GitData{
		Branch:        p.location.branch,
		BaseBranch:    p.overview.Base,
		BaseOptions:   options,
		SyncState:     syncState,
		Ahead:         p.worktree.ahead,
		Behind:        p.worktree.behind,
		ChangedCount:  len(p.changeFiles),
		AddedLines:    added,
		DeletedLines:  deleted,
		ShowCommitBox: showCommitBox,
		CommitFiles:   commitFiles,
		PrimaryAction: primary,
		MenuActions: append(actions,
			threadpanel.GitMenuAction{ID: "stash", Label: wbText(locale, "Stash 变更", "Stash changes"), Command: "git stash", Icon: icons.Archive(), Section: 1, Disabled: !showCommitBox, Reason: noChangesReason},
			threadpanel.GitMenuAction{ID: "discard", Label: wbText(locale, "放弃全部未提交改动", "Discard all changes"), Command: "git checkout -- .", Icon: icons.Trash2(), Section: 2, Danger: true, HoldDuration: 600 * time.Millisecond, Disabled: !showCommitBox, Reason: noChangesReason},
		),
		Commits: commits,
		Now:     p.now,
	}
}

func (p *c1PanelsState) gitAction(id string) {
	if p.worktree == nil {
		return
	}
	// Fetch refreshes the panel without integrating any incoming commits.
	switch id {
	case "pull":
		if p.worktree.hasRemote && p.worktree.hasUpstream {
			p.worktree.behind = 0
		}
	case "publish", "push":
		p.worktree.pushBranch()
	case "stash", "discard":
		p.replaceChanges(nil)
	}
}
