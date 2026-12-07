package workbench

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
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
	subject := strings.TrimSpace(message)
	if subject == "" || len(p.changeFiles) == 0 {
		return
	}
	p.ensureCommits(locale)
	hasStaged := false
	for _, f := range p.changeFiles {
		if f.Staged {
			hasStaged = true
			break
		}
	}
	var committed []threadpanel.GitCommitFile
	var remaining []threadpanel.ChangeFile
	for _, f := range p.changeFiles {
		if !hasStaged || f.Staged {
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
	sha := fmt.Sprintf("e9%038x", p.gitCommitSeq)
	entry := threadpanel.GitCommit{
		SHA:       sha,
		ShortSHA:  sha[:7],
		Subject:   subject,
		Author:    "Dev-01",
		Timestamp: p.now,
		Files:     committed,
	}
	p.gitCommits = append([]threadpanel.GitCommit{entry}, p.gitCommits...)
	p.changeFiles = remaining
	p.gitAhead++
	p.git.CommitMessage = ""
	p.git.SelectedSHA = sha
	p.selectedCommitSHA = sha
	if len(p.changeFiles) == 0 {
		p.changes.SelectedPath = ""
	}
}

func (p *c1PanelsState) seedCommits(locale string) []threadpanel.GitCommit {
	return []threadpanel.GitCommit{
		{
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
		},
		{
			SHA:       "c31d7f29b70df5015a1cffde3963cb9169ed4d02",
			Subject:   wbText(locale, "为已读标记增加键盘操作", "Add keyboard controls for review markers"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-12 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/keyboard_test.go", Added: 65, Deleted: 0}},
		},
		{
			SHA:       "a81e965d578adbf7933f6a259c59d98dbe3e6b5e",
			Subject:   wbText(locale, "按当前版本筛选已读文件", "Filter reviewed files by their current revision"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-28 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/cache/filter.go", Added: 22, Deleted: 10}},
		},
		{
			SHA:       "8d9f1030ba725b94f9aefed869ca1e3802868f0e",
			Subject:   wbText(locale, "文件版本变化时重置已读标记", "Reset review markers when file revisions change"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-44 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/revision.go", Added: 39, Deleted: 6}},
		},
		{
			SHA:       "5c4602fe654b54ad3e3a1c1c5c788c24ae80a221",
			Subject:   wbText(locale, "按 Worktree 保存审阅进度", "Save review progress per worktree"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-63 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/state/store.go", Added: 31, Deleted: 4}},
		},
		{
			SHA:       "31c92a7b9acb048f36a263dff19a22217c23a730",
			Subject:   wbText(locale, "覆盖重命名与分支切换的回归场景", "Cover renames and branch switching"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-98 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/tests/review_test.go", Added: 42, Deleted: 0}},
		},
		{
			SHA:       "f209acd40132ae6ceded123ba90bd91c3fc3c118",
			Subject:   wbText(locale, "建立文件审阅状态与版本模型", "Define file review state and revision ownership"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-143 * time.Minute),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/review/legacy.go", Added: 0, Deleted: 18}},
		},
		{
			SHA:       "d4a18c72e9031f6a4bc82e5d7019f4a2b8c30e11",
			Subject:   wbText(locale, "统一右侧面板各标签页左侧内容基线对齐", "Align left content rail across inspector tabs"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-3 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/git.go", Added: 18, Deleted: 12}},
		},
		{
			SHA:       "91e4b30f2c7d85a6104e9b2f6c1d3e5a7f8b2042",
			Subject:   wbText(locale, "文件面板支持多标签平铺与溢出下拉列表", "Add multi-file tabs and overflow menu to Files panel"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-4 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_tabs.go", Added: 164, Deleted: 24}},
		},
		{
			SHA:       "6c72a914d8e5f3b0291a4c6e8f0b2d4a6e8c1039",
			Subject:   wbText(locale, "变更面板默认折叠单行列表并移除窄屏抽屉", "Default Changes panel to collapsed rows without narrow drawer"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-5 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/changes.go", Added: 52, Deleted: 68}},
		},
		{
			SHA:       "4f81c2e7a5b3d9061e4f7a2c8d0e3b5f9a1c4028",
			Subject:   wbText(locale, "协作面板行样式对齐左侧 Workspace 会话列表", "Align Collaboration rows with workspace session list"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-6 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/collaboration.go", Added: 112, Deleted: 84}},
		},
		{
			SHA:       "2b95d4a8c1e6f7039a2b5c8d1e4f7a0b3c6d5017",
			Subject:   wbText(locale, "补充纯黑主题微徽章边框与文字对比度校验", "Verify OLED micro-badge border and foreground contrast"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-8 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/collaboration_test.go", Added: 48, Deleted: 6}},
		},
		{
			SHA:       "7e3a1f9c4b6d8025a7e9c1b3d5f7a9c1e3b56096",
			Subject:   wbText(locale, "统一路径复制子菜单（绝对路径 / 相对路径 / 文件名）", "Unify Copy Path submenu across Files, Changes, and FileTree"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-11 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/filetree/filetree.go", Added: 76, Deleted: 18}},
		},
		{
			SHA:       "5a0c8e2b7d4f1963c5a7e9b1d3f5a7c9e1b37085",
			Subject:   wbText(locale, "为文件树搜索补齐空态自动展开与输入聚焦", "Auto-open tree and focus search when no file is open"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-15 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files.go", Added: 34, Deleted: 9}},
		},
		{
			SHA:       "1d6e9a4c8b2f5073e1d3a5c7b9f1e3d5a7c98074",
			Subject:   wbText(locale, "修复宽窄切换时侧边目录树显隐偏好记忆", "Preserve tree visibility preference across wide-narrow transitions"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-19 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_state.go", Added: 28, Deleted: 11}},
		},
		{
			SHA:       "8f2b4d6e0a9c3157f8b0d2e4a6c8f0b2d4e69063",
			Subject:   wbText(locale, "添加 YAML 头部属性悬停卡片预览", "Add YAML frontmatter HoverCard preview in Files header"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-24 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/files_tabs.go", Added: 94, Deleted: 12}},
		},
		{
			SHA:       "3c7e1a5d9b0f4268c3e5a7d9b1f3c5e7a9d10152",
			Subject:   wbText(locale, "保留隐藏工具栏模式下的选区悬浮格式条", "Keep floating format bar active when HideToolbar is enabled"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-29 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/markdowneditor/markdowneditor.go", Added: 8, Deleted: 4}},
		},
		{
			SHA:       "e94b2d8f6a1c5370b9d1f3a5c7e9b1d3f5a71241",
			Subject:   wbText(locale, "支持文件变更索引栏拖拽调宽与左右停靠", "Add draggable divider and side docking to Changes index"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-34 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/changes_index.go", Added: 68, Deleted: 22}},
		},
		{
			SHA:       "b61d8f3a5c0e9427d6f8a0c2e4b6d8f0a2c42330",
			Subject:   wbText(locale, "为长按停止按钮补充防误触阈值单测", "Cover Hold-to-stop threshold against accidental clicks"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-40 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/collaboration_test.go", Added: 39, Deleted: 0}},
		},
		{
			SHA:       "a28f5c1e7b4d0693f2c4e6b8d0a2f4c6e8b03429",
			Subject:   wbText(locale, "Workspace 标签页拖拽排序与溢出搜索补强", "Polish workspace tab drag reorder and overflow search"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-46 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/b1_tabs.go", Added: 82, Deleted: 31}},
		},
		{
			SHA:       "74e1a9c3f5b82064e4a6c8f0b2d4e6a8c0f24518",
			Subject:   wbText(locale, "修正分组列表展开按钮的键盘焦点顺序", "Fix keyboard focus order on expandable list controls"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-53 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/list/list.go", Added: 14, Deleted: 7}},
		},
		{
			SHA:       "59c3f7a1d8e24056c9f1a3d5e7b9c1f3a5d75607",
			Subject:   wbText(locale, "精简右侧面板默认排序并移除产物标签", "Streamline inspector tab order to five Git-focused panels"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-60 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/c1_panels.go", Added: 24, Deleted: 32}},
		},
		{
			SHA:       "38a7d1e5b9c46208a8d0e2b4c6f8a0d2e4b66796",
			Subject:   wbText(locale, "补测会话概览按可用高度均分展示额度", "Add viewport-fit balanced quota regression tests for Overview"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-68 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/threadpanel/overview_test.go", Added: 54, Deleted: 8}},
		},
		{
			SHA:       "1f5b9d3e7a2c8410f5d7e9a1c3b5f7d9e1a37885",
			Subject:   wbText(locale, "优化大仓库文件树延迟加载与滚动裁切", "Optimize deferred loading and scroll clipping in FileTree"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-75 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "tests/filetree/deferred_test.go", Added: 42, Deleted: 10}},
		},
		{
			SHA:       "c04e8a2d6f1b9537e0a2d4f6b8c0e2a4d6f88974",
			Subject:   wbText(locale, "统一三主题分割线与细线边框对比度 Token", "Unify hairline divider contrast tokens across three themes"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-82 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/chrome.go", Added: 19, Deleted: 14}},
		},
		{
			SHA:       "9d3a7c1f5e0b8624a3c5f7e9b1d3a5c7f9e19063",
			Subject:   wbText(locale, "为协作树补充订阅徽章一键显隐开关", "Add header bell toggle for collaboration subscription pills"),
			Author:    "Dev-02",
			Timestamp: p.now.Add(-90 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/threadpanel/collaboration.go", Added: 31, Deleted: 6}},
		},
		{
			SHA:       "6b1e5a9c3d8f7402e1a3c5d7f9b1e3a5c7d90152",
			Subject:   wbText(locale, "为品牌图标扩展常用模型厂商矢量图元", "Expand brand vector icons for workspace providers"),
			Author:    "Dev-03",
			Timestamp: p.now.Add(-98 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "ui/icons/brands/brands.go", Added: 46, Deleted: 4}},
		},
		{
			SHA:       "48f2c6a0e4b95173f2c4a6e8b0d2f4c6a8e01241",
			Subject:   wbText(locale, "初始化桌面审阅工作台三栏骨架与主题挂载", "Bootstrap three-pane desktop review workbench shell"),
			Author:    "Dev-01",
			Timestamp: p.now.Add(-110 * time.Hour),
			Files:     []threadpanel.GitCommitFile{{Path: "internal/showcase/workbench/workbench.go", Added: 210, Deleted: 0}},
		},
	}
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
		p.gitCommits = slices.Clone(p.gitCommits)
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
	return p.ensureCommits(locale)
}

func (p *c1PanelsState) gitData(locale string) threadpanel.GitData {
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

	var showCommitBox bool
	var primary threadpanel.GitPrimaryAction
	switch {
	case len(p.changeFiles) > 0:
		showCommitBox = true
		primary = threadpanel.GitPrimaryAction{
			ID:    "commit",
			Label: wbText(locale, "保存并提交", "Commit changes"),
		}
	case p.gitAhead > 0:
		primary = threadpanel.GitPrimaryAction{
			ID:    "push",
			Label: wbText(locale, fmt.Sprintf("推送到远端 (%d)", p.gitAhead), fmt.Sprintf("Push to remote (%d)", p.gitAhead)),
		}
	case p.gitBehind > 0:
		primary = threadpanel.GitPrimaryAction{
			ID:    "pull",
			Label: wbText(locale, fmt.Sprintf("拉取并同步 (%d)", p.gitBehind), fmt.Sprintf("Pull updates (%d)", p.gitBehind)),
		}
	}

	syncState := threadpanel.GitSyncAheadBehind
	if p.gitAhead == 0 && p.gitBehind == 0 {
		syncState = threadpanel.GitSyncEven
	}
	noChangesReason := ""
	if len(p.changeFiles) == 0 {
		noChangesReason = wbText(locale, "当前没有未提交改动", "No uncommitted changes")
	}
	noAheadReason := ""
	if p.gitAhead == 0 {
		noAheadReason = wbText(locale, "没有待推送的提交", "No commits to push")
	}

	return threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: p.baseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: "a71c9e2"},
			{ID: "origin/main", Label: "origin/main", Meta: "a71c9e2"},
		},
		SyncState:     syncState,
		SyncWarning:   p.gitSyncNote,
		Ahead:         p.gitAhead,
		Behind:        p.gitBehind,
		ChangedCount:  len(p.changeFiles),
		AddedLines:    added,
		DeletedLines:  deleted,
		ShowCommitBox: showCommitBox,
		CommitFiles:   commitFiles,
		PrimaryAction: primary,
		MenuActions: []threadpanel.GitMenuAction{
			{ID: "push", Label: wbText(locale, "推送分支", "Push branch"), Command: "git push", Icon: icons.Upload(), Disabled: p.gitAhead == 0, Reason: noAheadReason},
			{ID: "fetch", Label: wbText(locale, "获取远端", "Fetch"), Command: "git fetch", Icon: icons.RefreshCw()},
			{ID: "pull", Label: wbText(locale, "拉取更新", "Pull"), Command: "git pull", Icon: icons.Download()},
			{ID: "stash", Label: wbText(locale, "Stash 变更", "Stash changes"), Command: "git stash", Icon: icons.Archive(), Section: 1, Disabled: len(p.changeFiles) == 0, Reason: noChangesReason},
			{ID: "discard", Label: wbText(locale, "放弃全部未提交改动", "Discard all changes"), Command: "git checkout -- .", Icon: icons.Trash2(), Section: 2, Danger: true, HoldDuration: 600 * time.Millisecond, Disabled: len(p.changeFiles) == 0, Reason: noChangesReason},
		},
		Commits: commits,
		Now:     p.now,
	}
}

func (p *c1PanelsState) gitAction(id string) {
	switch id {
	case "fetch", "pull":
		p.gitBehind = 0
		p.gitSyncNote = ""
	case "push":
		p.gitAhead = 0
		p.gitSyncNote = ""
	case "stash", "discard":
		p.changeFiles = nil
		p.changes.SelectedPath = ""
	}
}
