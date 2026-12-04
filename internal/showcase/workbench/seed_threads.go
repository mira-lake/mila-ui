package workbench

import (
	"time"

	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/working"
)

func boolPtr(v bool) *bool { return &v }

func buildInitialWorkspace() ([]sidebar.WorkspaceProject, map[string]*worktreeMeta, map[string]*sessionMeta) {
	projects := []sidebar.WorkspaceProject{
		{
			ID:    "proj-atlas",
			Label: "atlas-engine",
			Icon:  icons.Cpu(),
			Open:  boolPtr(true),
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID:           "wt-atlas-main",
					Branch:       "main",
					Node:         "west1",
					Primary:      true,
					Open:         boolPtr(true),
					ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID:            "sess-stream-sse",
							Title:         "SSE 多行帧解析与上限保护",
							ProviderIcon:  brands.Codex(),
							Runtime:       status.RuntimeAgent,
							Status:        status.SessionStatusOptions{Tone: status.SessionRunning},
							ActiveWorkers: 2,
						},
						{
							ID:           "sess-backoff",
							Title:        "指数退避全抖动改造",
							ProviderIcon: brands.Claude(),
							Runtime:      status.RuntimeAgent,
							Status:       status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID:           "wt-atlas-feat",
					Branch:       "feat/stream-parser",
					Node:         "west1",
					Open:         boolPtr(true),
					ActiveShells: 2,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID:           "sess-bench-approval",
							Title:        "高并发帧解码基准压测",
							ProviderIcon: brands.Codex(),
							Runtime:      status.RuntimeCLI,
							Status:       status.SessionStatusOptions{Tone: status.SessionWaiting},
						},
					},
				},
			},
		},
		{
			ID:    "proj-nova",
			Label: "nova-cli",
			Icon:  icons.Terminal(),
			Open:  boolPtr(true),
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID:      "wt-nova-main",
					Branch:  "main",
					Node:    "local",
					Primary: true,
					Open:    boolPtr(true),
					Sessions: []sidebar.WorkspaceSession{
						{
							ID:           "sess-cli-help",
							Title:        "子命令帮助输出对齐",
							ProviderIcon: brands.Gemini(),
							Runtime:      status.RuntimeAgent,
							Status:       status.SessionStatusOptions{Tone: status.SessionIdle},
						},
					},
				},
				{
					ID:     "wt-nova-fix",
					Branch: "fix/reconnect-backoff",
					Node:   "local",
					Open:   boolPtr(true),
					Sessions: []sidebar.WorkspaceSession{
						{
							ID:           "sess-reconnect-err",
							Title:        "断线重连抖动边界修复",
							ProviderIcon: brands.Claude(),
							Runtime:      status.RuntimeAgent,
							Status:       status.SessionStatusOptions{Tone: status.SessionError},
						},
					},
				},
			},
		},
		{
			ID:    "proj-notes",
			Label: "design-notes",
			Icon:  icons.Folder(),
			Open:  boolPtr(true),
			Sessions: []sidebar.WorkspaceSession{
				{
					ID:           "sess-notes-spec",
					Title:        "桌面快捷键矩阵梳理",
					ProviderIcon: brands.Gemini(),
					Runtime:      status.RuntimeAgent,
					Status:       status.SessionStatusOptions{Tone: status.SessionIdle},
				},
			},
		},
	}

	worktrees := map[string]*worktreeMeta{
		"wt-atlas-main": {
			ID:              "wt-atlas-main",
			ProjectID:       "proj-atlas",
			Branch:          "main",
			BaseBranch:      "origin/main",
			Node:            "west1",
			Path:            "atlas-engine/main",
			Primary:         true,
			DirtyFiles:      3,
			UnmergedCommits: 2,
			HasRemote:       true,
			HasUpstream:     true,
			PRLabel:         "PR #418",
			SyncSummaryZh:   "领先 origin/main 2 个提交",
			SyncSummaryEn:   "2 commits ahead of origin/main",
			ChangeSummaryZh: "3 个已修改文件 (+86 -18)",
			ChangeSummaryEn: "3 modified files (+86 -18)",
			ActiveShells:    []string{"go test -race ./internal/stream/..."},
		},
		"wt-atlas-feat": {
			ID:              "wt-atlas-feat",
			ProjectID:       "proj-atlas",
			Branch:          "feat/stream-parser",
			BaseBranch:      "main",
			Node:            "west1",
			Path:            "atlas-engine/feat-stream-parser",
			DirtyFiles:      1,
			UnmergedCommits: 4,
			HasRemote:       true,
			HasUpstream:     false,
			SyncSummaryZh:   "领先 main 4 个提交（未推送远端）",
			SyncSummaryEn:   "4 commits ahead of main (unpublished)",
			ChangeSummaryZh: "1 个基准脚本待运行",
			ChangeSummaryEn: "1 benchmark script pending",
			ActiveShells:    []string{"zsh · west1", "pprof :6060"},
		},
		"wt-nova-main": {
			ID:              "wt-nova-main",
			ProjectID:       "proj-nova",
			Branch:          "main",
			BaseBranch:      "origin/main",
			Node:            "local",
			Path:            "nova-cli/main",
			Primary:         true,
			HasRemote:       true,
			HasUpstream:     true,
			SyncSummaryZh:   "与 origin/main 同步",
			SyncSummaryEn:   "Up to date with origin/main",
			ChangeSummaryZh: "工作树干净",
			ChangeSummaryEn: "Working tree clean",
		},
		"wt-nova-fix": {
			ID:              "wt-nova-fix",
			ProjectID:       "proj-nova",
			Branch:          "fix/reconnect-backoff",
			BaseBranch:      "main",
			Node:            "local",
			Path:            "nova-cli/fix-backoff",
			DirtyFiles:      1,
			UnmergedCommits: 1,
			HasRemote:       true,
			HasUpstream:     true,
			PRLabel:         "PR #92",
			SyncSummaryZh:   "领先 main 1 个提交",
			SyncSummaryEn:   "1 commit ahead of main",
			ChangeSummaryZh: "1 个测试文件存在失败断言",
			ChangeSummaryEn: "1 test file with failing assertion",
		},
	}

	sessions := map[string]*sessionMeta{
		"sess-stream-sse": {
			ID:             "sess-stream-sse",
			ProjectID:      "proj-atlas",
			WorktreeID:     "wt-atlas-main",
			Branch:         "main",
			Node:           "west1",
			WorkDir:        "atlas-engine/main",
			ProviderName:   "Codex",
			ProviderIcon:   brands.Codex(),
			Runtime:        status.RuntimeAgent,
			ModelID:        "codex-5.4",
			ModelLabel:     "Codex 5.4",
			Effort:         "high",
			UpdatedAgo:     45 * time.Second,
			Execution:      working.ExecutionWorking,
			WorkingStatusZ: "正在复核边界测试与内存分配…",
			WorkingStatusE: "Verifying edge-case tests & allocations…",
			TokensUsed:     84200,
			ContextWindow:  256000,
			ContextPct:     "33%",
			Workers: []workerEntry{
				{
					ID:        "wk-fuzz",
					Name:      "stream-fuzzer",
					RoleZh:    "边界输入测试",
					RoleEn:    "Fuzz & edge cases",
					Tone:      status.SessionRunning,
					Elapsed:   38 * time.Second,
					SummaryZh: "正在校验 CRLF 与分段 EOF 拼接",
					SummaryEn: "Checking CRLF and split-EOF boundaries",
				},
				{
					ID:        "wk-review",
					Name:      "diff-auditor",
					RoleZh:    "只读代码复核",
					RoleEn:    "Read-only review",
					Tone:      status.SessionRunning,
					Elapsed:   19 * time.Second,
					SummaryZh: "检查 maxFrameBytes 边界与零拷贝路径",
					SummaryEn: "Auditing maxFrameBytes bound and allocations",
				},
			},
			Turns: []*conversationTurn{
				{
					ID:             "turn-sse-1",
					UserTextZh:     "改造 @internal/stream/parser.go 支持多行 SSE `data:` 帧聚合，并给单帧加上 1 MiB 上限保护，顺便补全单元测试。",
					UserTextEn:     "Update @internal/stream/parser.go to assemble multiline SSE `data:` frames with a 1 MiB frame size cap and add unit tests.",
					UserInlineFile: "internal/stream/parser.go",
					UserMeta:       "14:22",
					ToolGroupState: &card.ToolGroupState{},
					ToolTitleZh:    "代码探索、修改与验证",
					ToolTitleEn:    "Inspect, edit, and verify",
					ToolSummaryZh:  "4 步工具调用 · 全部通过",
					ToolSummaryEn:  "4 tool calls · all passed",
					ToolOpen:       []bool{false, false, false, false},
					Tools: []toolStepData{
						{
							ID: "tc-read-parser", Category: "read",
							NameZh: "读取文件", NameEn: "Read file",
							SummaryZh: "internal/stream/parser.go (22 行)", SummaryEn: "internal/stream/parser.go (22 lines)",
							DetailZh: "读取现有 ReadFrame 实现：当前按单行读取并直接返回，未处理多行 data: 续行与 EOF 截断。",
							DetailEn: "Loaded ReadFrame: currently returns on first newline without aggregating multiline data: fields.",
							StatusZh: "已完成", StatusEn: "Done", Elapsed: "0.2s",
							FilePath: "internal/stream/parser.go", Succeeded: true, Icon: icons.File(),
						},
						{
							ID: "tc-edit-parser", Category: "edit",
							NameZh: "编辑文件", NameEn: "Edit file",
							SummaryZh: "internal/stream/parser.go", SummaryEn: "internal/stream/parser.go",
							DetailZh: "新增 maxFrameBytes = 1<<20 与 ErrFrameTooLarge，循环拼接 event:/data: 行并在空行提交帧。",
							DetailEn: "Added maxFrameBytes = 1<<20 and ErrFrameTooLarge; accumulates event:/data: lines until blank separator.",
							StatusZh: "已写入", StatusEn: "Applied", Elapsed: "1.1s",
							Added: 42, Deleted: 5, DiffFileID: "diff-parser", FilePath: "internal/stream/parser.go",
							Succeeded: true, Icon: icons.Diff(),
						},
						{
							ID: "tc-edit-test", Category: "edit",
							NameZh: "编辑测试", NameEn: "Edit test",
							SummaryZh: "internal/stream/parser_test.go", SummaryEn: "internal/stream/parser_test.go",
							DetailZh: "补充多行 SSE 帧聚合测试与超大载荷拒绝断言。",
							DetailEn: "Added multiline SSE aggregation test and oversized frame rejection check.",
							StatusZh: "已写入", StatusEn: "Applied", Elapsed: "0.8s",
							Added: 26, Deleted: 9, DiffFileID: "diff-parser-test", FilePath: "internal/stream/parser_test.go",
							Succeeded: true, Icon: icons.Diff(),
						},
						{
							ID: "tc-go-test", Category: "shell",
							NameZh: "运行测试", NameEn: "Run tests",
							SummaryZh: "go test -race ./internal/stream/...", SummaryEn: "go test -race ./internal/stream/...",
							DetailZh: "ok  atlas-engine/internal/stream  0.14s (2 passed, 0 failed)",
							DetailEn: "ok  atlas-engine/internal/stream  0.14s (2 passed, 0 failed)",
							StatusZh: "通过", StatusEn: "Passed", Elapsed: "1.4s",
							Succeeded: true, Icon: icons.Terminal(),
						},
					},
					MdState: &markdown.State{},
					AssistantMdZh: `已完成多行 SSE 帧解析与上限保护，主要改动如下：

- **帧聚合逻辑**：` + "`ReadFrame`" + ` 持续读取 ` + "`event:`" + ` 与多行 ` + "`data:`" + `，遇到空行或 ` + "`io.EOF`" + ` 时封装完整载荷。
- **上限守卫**：新增 ` + "`maxFrameBytes = 1 << 20`" + ` 与导出错误 ` + "`ErrFrameTooLarge`" + `，在写入缓冲区前即拦截超限分片。
- **测试覆盖**：已补充多行拼接与超限拒绝用例，并打开 ` + "`-race`" + ` 验证通过。

` + "```go\n" + `if payload.Len()+len(chunk) > maxFrameBytes {
    return Frame{}, ErrFrameTooLarge
}
` + "```" + `

右侧 **变更** 面板已同步完整差异，你可以直接在行号旁添加批注或继续验证边界条件。`,
					AssistantMdEn: `Multiline SSE frame parsing and size-cap protection are in place:

- **Frame aggregation**: ` + "`ReadFrame`" + ` accumulates ` + "`event:`" + ` and multiple ` + "`data:`" + ` lines until a blank separator or ` + "`io.EOF`" + `.
- **Memory guard**: Added ` + "`maxFrameBytes = 1 << 20`" + ` and ` + "`ErrFrameTooLarge`" + `, rejecting oversized chunks before buffering.
- **Verification**: Added multiline and oversized payload unit tests and verified under ` + "`-race`" + `.

` + "```go\n" + `if payload.Len()+len(chunk) > maxFrameBytes {
    return Frame{}, ErrFrameTooLarge
}
` + "```" + `

Full diffs are synced in the **Diff** pane on the right; click any gutter line to add review comments.`,
					AssistantMeta:  "Codex 5.4 · 14:23",
					TurnChanges:    &diffviewer.TurnChangesState{Expanded: true},
					ChangedFileIDs: []string{"diff-parser", "diff-parser-test"},
					MetricsSnapshot: working.MetricsSnapshot{
						Ref:      working.MetricsRef{Session: "sess-stream-sse", Round: "turn-sse-1", Window: "workbench"},
						Terminal: true,
						Outcome:  "Completed",
						Metrics: []working.Metric{
							{ID: working.MetricIDModel, Label: "Model", Value: "Codex 5.4", Compact: "Codex 5.4", Known: true},
							{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "4.2s", Compact: "4.2s", Known: true},
							{ID: working.MetricIDTotal, Label: "Tokens", Value: "18.4K", Compact: "18.4K", Known: true},
							{ID: working.MetricIDSpeed, Label: "Speed", Value: "94 tok/s", Compact: "94 t/s", Known: true},
							{ID: working.MetricIDHit, Label: "Cache", Value: "81%", Compact: "81%", Known: true},
						},
					},
				},
			},
		},

		"sess-backoff": {
			ID:             "sess-backoff",
			ProjectID:      "proj-atlas",
			WorktreeID:     "wt-atlas-main",
			Branch:         "main",
			Node:           "west1",
			WorkDir:        "atlas-engine/main",
			ProviderName:   "Claude",
			ProviderIcon:   brands.Claude(),
			Runtime:        status.RuntimeAgent,
			ModelID:        "claude-opus",
			ModelLabel:     "Claude Opus 4.6",
			Effort:         "medium",
			UpdatedAgo:     6 * time.Minute,
			Execution:      working.ExecutionCompleted,
			WorkingStatusZ: "上一轮已完成",
			WorkingStatusE: "Last turn completed",
			TokensUsed:     41600,
			ContextWindow:  200000,
			ContextPct:     "21%",
			Turns: []*conversationTurn{
				{
					ID:             "turn-backoff-1",
					UserTextZh:     "把 @internal/retry/backoff.go 改成带封顶的全抖动指数退避，上限 16s。",
					UserTextEn:     "Switch @internal/retry/backoff.go to capped full-jitter exponential backoff with a 16s ceiling.",
					UserInlineFile: "internal/retry/backoff.go",
					UserMeta:       "14:15",
					MdState:        &markdown.State{},
					AssistantMdZh:  "已将 `Delay(attempt)` 切换为 `math/rand/v2` 驱动的半窗随机全抖动退避（基准 250ms、上限 16s），避免多客户端在节点重启后同时惊群重试。",
					AssistantMdEn:  "Updated `Delay(attempt)` to `math/rand/v2` half-window jittered exponential backoff (250ms base, 16s cap) to prevent synchronized retry storms.",
					AssistantMeta:  "Claude Opus 4.6 · 14:16",
					TurnChanges:    &diffviewer.TurnChangesState{},
					ChangedFileIDs: []string{"diff-backoff"},
					MetricsSnapshot: working.MetricsSnapshot{
						Ref:      working.MetricsRef{Session: "sess-backoff", Round: "turn-backoff-1", Window: "workbench"},
						Terminal: true,
						Outcome:  "Completed",
						Metrics: []working.Metric{
							{ID: working.MetricIDModel, Label: "Model", Value: "Opus 4.6", Compact: "Opus 4.6", Known: true},
							{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "3.1s", Compact: "3.1s", Known: true},
							{ID: working.MetricIDTotal, Label: "Tokens", Value: "9.2K", Compact: "9.2K", Known: true},
						},
					},
				},
			},
		},

		"sess-bench-approval": {
			ID:             "sess-bench-approval",
			ProjectID:      "proj-atlas",
			WorktreeID:     "wt-atlas-feat",
			Branch:         "feat/stream-parser",
			Node:           "west1",
			WorkDir:        "atlas-engine/feat-stream-parser",
			ProviderName:   "Codex",
			ProviderIcon:   brands.Codex(),
			Runtime:        status.RuntimeCLI,
			ModelID:        "codex-5.4",
			ModelLabel:     "Codex 5.4",
			Effort:         "high",
			UpdatedAgo:     2 * time.Minute,
			Execution:      working.ExecutionWaiting,
			WorkingStatusZ: "等待审批 Shell 压测命令",
			WorkingStatusE: "Waiting for shell command approval",
			TokensUsed:     62800,
			ContextWindow:  256000,
			ContextPct:     "25%",
			Turns: []*conversationTurn{
				{
					ID:            "turn-bench-1",
					UserTextZh:    "在 feat/stream-parser 分支跑一轮内存分配基准，看看 `bytes.Buffer` 是否需要对象池。",
					UserTextEn:    "Run an allocation benchmark on feat/stream-parser to check whether `bytes.Buffer` needs pooling.",
					UserMeta:      "14:20",
					MdState:       &markdown.State{},
					AssistantMdZh: "已准备好流式解析基准命令。当前工作树权限策略为 **Shell 需审批**，确认后将在 `west1` 上执行 10 秒基准采样。",
					AssistantMdEn: "Benchmark command is ready. Under the **Ask on shell** permission policy, please approve executing the 10-second profile run on `west1`.",
					AssistantMeta: "Codex 5.4 · 14:20",
					Approval: &approvalData{
						ID:       "appr-bench",
						Command:  "go test -run=^$ -bench=BenchmarkReadFrame -benchmem -benchtime=3s ./internal/stream/...",
						ReasonZh: "在工作树内执行只读性能基准测试，不修改磁盘代码。",
						ReasonEn: "Runs read-only allocation benchmark inside the worktree without mutating files.",
						Expanded: true,
					},
				},
			},
		},

		"sess-cli-help": {
			ID:             "sess-cli-help",
			ProjectID:      "proj-nova",
			WorktreeID:     "wt-nova-main",
			Branch:         "main",
			Node:           "local",
			WorkDir:        "nova-cli/main",
			ProviderName:   "Gemini",
			ProviderIcon:   brands.Gemini(),
			Runtime:        status.RuntimeAgent,
			ModelID:        "gemini-pro",
			ModelLabel:     "Gemini 3.1 Pro",
			Effort:         "medium",
			UpdatedAgo:     35 * time.Minute,
			Execution:      working.ExecutionReady,
			WorkingStatusZ: "空闲就绪",
			WorkingStatusE: "Ready",
			TokensUsed:     28000,
			ContextWindow:  1000000,
			ContextPct:     "3%",
			Turns: []*conversationTurn{
				{
					ID:            "turn-cli-1",
					UserTextZh:    "统一 `nova deploy` 与 `nova logs` 的 `--help` 列宽为 88 列，并保持中英文对齐。",
					UserTextEn:    "Align `--help` column widths for `nova deploy` and `nova logs` at 88 columns.",
					UserMeta:      "13:45",
					MdState:       &markdown.State{},
					AssistantMdZh: "已检查两个子命令的模板渲染器，统一切换到 `tabwriter` 最小列宽 24、行宽 88，所有快照测试均已绿灯。",
					AssistantMdEn: "Aligned both subcommand help templates on `tabwriter` (min col 24, max width 88); snapshot tests are green.",
					AssistantMeta: "Gemini 3.1 Pro · 13:46",
				},
			},
		},

		"sess-reconnect-err": {
			ID:             "sess-reconnect-err",
			ProjectID:      "proj-nova",
			WorktreeID:     "wt-nova-fix",
			Branch:         "fix/reconnect-backoff",
			Node:           "local",
			WorkDir:        "nova-cli/fix-backoff",
			ProviderName:   "Claude",
			ProviderIcon:   brands.Claude(),
			Runtime:        status.RuntimeAgent,
			ModelID:        "claude-opus",
			ModelLabel:     "Claude Opus 4.6",
			Effort:         "high",
			UpdatedAgo:     18 * time.Minute,
			Execution:      working.ExecutionFailed,
			WorkingStatusZ: "测试断言失败 · 等待进一步指示",
			WorkingStatusE: "Test assertion failed · awaiting input",
			TokensUsed:     71000,
			ContextWindow:  200000,
			ContextPct:     "36%",
			Turns: []*conversationTurn{
				{
					ID:            "turn-err-1",
					UserTextZh:    "核对 `TestReconnectJitterBounds` 在 attempt=7 时为何超出上限。",
					UserTextEn:    "Investigate why `TestReconnectJitterBounds` exceeds its upper bound at attempt=7.",
					UserMeta:      "14:02",
					MdState:       &markdown.State{},
					AssistantMdZh: "复现结果：旧代码按 `attempt * time.Second` 线性增长，在 `attempt=7` 时触发了旧断言的 5s 阈值。建议先同步 `atlas-engine` 的 `Delay` 上限策略再重跑测试。",
					AssistantMdEn: "Reproduced: legacy linear backoff exceeds the 5s test ceiling at `attempt=7`. Syncing the capped jitter strategy from `atlas-engine` resolves the bound failure.",
					AssistantMeta: "Claude Opus 4.6 · 14:04",
				},
			},
		},

		"sess-notes-spec": {
			ID:             "sess-notes-spec",
			ProjectID:      "proj-notes",
			WorktreeID:     "",
			Branch:         "",
			Node:           "local",
			WorkDir:        "design-notes",
			ProviderName:   "Gemini",
			ProviderIcon:   brands.Gemini(),
			Runtime:        status.RuntimeAgent,
			ModelID:        "gemini-pro",
			ModelLabel:     "Gemini 3.1 Pro",
			Effort:         "low",
			UpdatedAgo:     2 * time.Hour,
			Execution:      working.ExecutionReady,
			WorkingStatusZ: "空闲就绪",
			WorkingStatusE: "Ready",
			TokensUsed:     16400,
			ContextWindow:  1000000,
			ContextPct:     "2%",
			Turns: []*conversationTurn{
				{
					ID:            "turn-notes-1",
					UserTextZh:    "整理桌面工作台的快捷键清单，避免和编辑器原生快捷键冲突。",
					UserTextEn:    "Outline desktop workbench shortcuts without conflicting with native editor bindings.",
					UserMeta:      "12:10",
					MdState:       &markdown.State{},
					AssistantMdZh: "已梳理核心无冲突快捷键：\n- `⌘/Ctrl + K`：全局命令面板\n- `⌘/Ctrl + B`：切换左侧工作区树\n- `⌘/Ctrl + J`：切换右侧检查面板\n- `Alt + 1..9`：快速跳转会话\n- `Alt + Shift`：按住透视工作树汇总",
					AssistantMdEn: "Core non-conflicting shortcuts:\n- `⌘/Ctrl + K`: Global Command Palette\n- `⌘/Ctrl + B`: Toggle Workspace Sidebar\n- `⌘/Ctrl + J`: Toggle Inspector Pane\n- `Alt + 1..9`: Jump to Session\n- `Alt + Shift`: Hold for Worktree Peek",
					AssistantMeta: "Gemini 3.1 Pro · 12:11",
				},
			},
		},
	}

	return projects, worktrees, sessions
}
