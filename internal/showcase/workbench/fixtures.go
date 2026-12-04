package workbench

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/working"
)

type inspectorPane int

const (
	inspectorInfo inspectorPane = iota
	inspectorFiles
	inspectorDiff
)

type centerTabKind uint8

const (
	tabSession centerTabKind = iota
	tabFile
)

type centerTab struct {
	ID        string
	Kind      centerTabKind
	SessionID string
	FilePath  string
	Title     string
	CodeState *codeblock.State
}

type toolStepData struct {
	ID         string
	Category   string
	NameZh     string
	NameEn     string
	SummaryZh  string
	SummaryEn  string
	DetailZh   string
	DetailEn   string
	StatusZh   string
	StatusEn   string
	Elapsed    string
	Added      int
	Deleted    int
	DiffFileID string
	FilePath   string
	Succeeded  bool
	Busy       bool
	Attention  bool
	Failed     bool
	Icon       *ui.SVG
}

type approvalData struct {
	ID       string
	Command  string
	ReasonZh string
	ReasonEn string
	Resolved bool
	Approved bool
	Expanded bool
}

type toolStepKey struct {
	id      string
	ordinal int
}

type conversationTurn struct {
	ID              string
	UserTextZh      string
	UserTextEn      string
	UserInlineFile  string
	UserMeta        string
	Queued          bool
	AssistantMdZh   string
	AssistantMdEn   string
	AssistantMeta   string
	MdState         *markdown.State
	ToolGroupState  *card.ToolGroupState
	ToolTitleZh     string
	ToolTitleEn     string
	ToolSummaryZh   string
	ToolSummaryEn   string
	Tools           []toolStepData
	ToolOpen        map[toolStepKey]*bool
	Approval        *approvalData
	TurnChanges     *diffviewer.TurnChangesState
	ChangedFileIDs  []string
	MetricsSnapshot working.MetricsSnapshot
}

type workerEntry struct {
	ID        string
	Name      string
	RoleZh    string
	RoleEn    string
	Tone      status.SessionTone
	Elapsed   time.Duration
	SummaryZh string
	SummaryEn string
	Paused    bool
}

type sessionMeta struct {
	ID             string
	ProjectID      string
	WorktreeID     string
	Branch         string
	Node           string
	WorkDir        string
	ProviderName   string
	ProviderIcon   *ui.SVG
	Runtime        status.SessionRuntimeKind
	ModelID        string
	ModelLabel     string
	Effort         string
	UpdatedAgo     time.Duration
	Execution      working.ExecutionState
	WorkingStatusZ string
	WorkingStatusE string
	TokensUsed     int
	ContextWindow  int
	ContextPct     string
	Turns          []*conversationTurn
	Workers        []workerEntry
	Scroll         ui.ScrollState
	Composer       *composer.State
	ExecutionUI    composer.ExecutionState
	ContextCap     *meter.ContextCapacityState
	ContextCapKey  string
}

type worktreeMeta struct {
	ID              string
	ProjectID       string
	Branch          string
	BaseBranch      string
	Node            string
	Path            string
	Primary         bool
	DirtyFiles      int
	UnmergedCommits int
	HasRemote       bool
	HasUpstream     bool
	PRLabel         string
	SyncSummaryZh   string
	SyncSummaryEn   string
	ChangeSummaryZh string
	ChangeSummaryEn string
	ActiveShells    []string
}

type diffAnnotationEntry struct {
	ID     string
	Side   editor.DiffSide
	Line   int
	Author string
	Body   string
}

type diffFileEntry struct {
	ID             string
	Path           string
	Kind           diffviewer.FileChangeKind
	Added          uint64
	Deleted        uint64
	OldText        string
	NewText        string
	State          *editor.DiffState
	PreviewDiff    *editor.DiffState
	Viewed         bool
	Annotations    []diffAnnotationEntry
	AnnByID        map[string]*diffAnnotationEntry
	PendingComment *editor.DiffLineRange
	InlineDraft    string
	ReviewDraft    string
}

type workspaceFileDoc struct {
	Path    string
	Lang    string
	Content string
}

func newDiffState(oldText, newText string, layout editor.DiffLayout) *editor.DiffState {
	return &editor.DiffState{
		Old:           editor.NewBuffer(oldText),
		New:           editor.NewBuffer(newText),
		Layout:        layout,
		Indicators:    editor.DiffBars,
		ContextLines:  3,
		HunkActions:   true,
		LineSelection: true,
		ScrollPastEnd: false,
	}
}

func buildInitialDiffFiles() []*diffFileEntry {
	parserOld := `package stream

import (
	"bufio"
	"io"
)

type Frame struct {
	Event string
	Data  []byte
}

func ReadFrame(r *bufio.Reader) (Frame, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return Frame{}, err
	}
	return Frame{Event: "message", Data: line}, nil
}
`
	parserNew := `package stream

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

const maxFrameBytes = 1 << 20

var ErrFrameTooLarge = errors.New("stream: frame exceeds 1 MiB limit")

type Frame struct {
	Event string
	Data  []byte
}

func ReadFrame(r *bufio.Reader) (Frame, error) {
	var frame Frame
	var payload bytes.Buffer
	for {
		line, err := r.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return Frame{}, err
		}
		trimmed := bytes.TrimRight(line, "\r\n")
		if len(trimmed) == 0 {
			if payload.Len() > 0 || frame.Event != "" {
				frame.Data = payload.Bytes()
				return frame, nil
			}
			if errors.Is(err, io.EOF) {
				return Frame{}, io.EOF
			}
			continue
		}
		if bytes.HasPrefix(trimmed, []byte("event:")) {
			frame.Event = string(bytes.TrimSpace(trimmed[6:]))
		} else if bytes.HasPrefix(trimmed, []byte("data:")) {
			if payload.Len() > 0 {
				payload.WriteByte('\n')
			}
			chunk := bytes.TrimPrefix(trimmed[5:], []byte(" "))
			if payload.Len()+len(chunk) > maxFrameBytes {
				return Frame{}, ErrFrameTooLarge
			}
			payload.Write(chunk)
		}
		if errors.Is(err, io.EOF) {
			frame.Data = payload.Bytes()
			return frame, nil
		}
	}
}
`

	testOld := `package stream

import (
	"bufio"
	"strings"
	"testing"
)

func TestReadFrameBasic(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("hello\n"))
	got, err := ReadFrame(r)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Data) == 0 {
		t.Fatal("empty frame")
	}
}
`
	testNew := `package stream

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestReadFrameMultilineSSE(t *testing.T) {
	raw := "event: delta\ndata: {\"token\":\"hi\"}\ndata: {\"done\":true}\n\n"
	r := bufio.NewReader(strings.NewReader(raw))
	got, err := ReadFrame(r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Event != "delta" {
		t.Fatalf("event = %q, want delta", got.Event)
	}
	want := "{\"token\":\"hi\"}\n{\"done\":true}"
	if string(got.Data) != want {
		t.Fatalf("data = %q, want %q", got.Data, want)
	}
}

func TestReadFrameRejectsOversizedPayload(t *testing.T) {
	raw := "data: " + strings.Repeat("x", maxFrameBytes+32) + "\n\n"
	_, err := ReadFrame(bufio.NewReader(strings.NewReader(raw)))
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("err = %v, want ErrFrameTooLarge", err)
	}
}
`

	backoffOld := `package retry

import "time"

func Delay(attempt int) time.Duration {
	if attempt <= 0 {
		return 200 * time.Millisecond
	}
	return time.Duration(attempt) * time.Second
}
`
	backoffNew := `package retry

import (
	"math/rand/v2"
	"time"
)

const (
	baseDelay = 250 * time.Millisecond
	maxDelay  = 16 * time.Second
)

// Delay computes full-jitter exponential backoff capped at maxDelay.
func Delay(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	shift := min(attempt, 6)
	capWindow := min(baseDelay<<shift, maxDelay)
	half := capWindow / 2
	if half <= 0 {
		return capWindow
	}
	return half + rand.N(half)
}
`

	return []*diffFileEntry{
		{
			ID:          "diff-parser",
			Path:        "internal/stream/parser.go",
			Kind:        diffviewer.FileModified,
			Added:       42,
			Deleted:     5,
			OldText:     parserOld,
			NewText:     parserNew,
			State:       newDiffState(parserOld, parserNew, editor.DiffUnified),
			PreviewDiff: newDiffState(parserOld, parserNew, editor.DiffUnified),
			Annotations: []diffAnnotationEntry{
				{
					ID:     "ann-1",
					Side:   editor.DiffNew,
					Line:   44,
					Author: "Review",
					Body:   "Consider reusing a pooled bytes.Buffer when frames arrive at high frequency.",
				},
			},
		},
		{
			ID:          "diff-parser-test",
			Path:        "internal/stream/parser_test.go",
			Kind:        diffviewer.FileModified,
			Added:       26,
			Deleted:     9,
			OldText:     testOld,
			NewText:     testNew,
			State:       newDiffState(testOld, testNew, editor.DiffUnified),
			PreviewDiff: newDiffState(testOld, testNew, editor.DiffUnified),
		},
		{
			ID:          "diff-backoff",
			Path:        "internal/retry/backoff.go",
			Kind:        diffviewer.FileModified,
			Added:       18,
			Deleted:     4,
			OldText:     backoffOld,
			NewText:     backoffNew,
			State:       newDiffState(backoffOld, backoffNew, editor.DiffUnified),
			PreviewDiff: newDiffState(backoffOld, backoffNew, editor.DiffUnified),
		},
	}
}

func buildFileTreeNodes() []*filetree.FileNode {
	return []*filetree.FileNode{
		{
			ID: "dir-cmd", Name: "cmd", Path: "cmd", Directory: true, Expanded: true, Loaded: true,
			Children: []*filetree.FileNode{
				{ID: "file-main", Name: "main.go", Path: "cmd/atlas/main.go"},
			},
		},
		{
			ID: "dir-internal", Name: "internal", Path: "internal", Directory: true, Expanded: true, Loaded: true, ContainsChanges: true,
			Children: []*filetree.FileNode{
				{
					ID: "dir-stream", Name: "stream", Path: "internal/stream", Directory: true, Expanded: true, Loaded: true, ContainsChanges: true,
					Children: []*filetree.FileNode{
						{ID: "file-parser", Name: "parser.go", Path: "internal/stream/parser.go", Modified: true, Status: "M", StatusLabel: "Modified", StatusTone: filetree.FileTreeStatusWarning},
						{ID: "file-parser-test", Name: "parser_test.go", Path: "internal/stream/parser_test.go", Modified: true, Status: "M", StatusLabel: "Modified", StatusTone: filetree.FileTreeStatusWarning},
						{ID: "file-frame", Name: "decoder.go", Path: "internal/stream/decoder.go"},
					},
				},
				{
					ID: "dir-retry", Name: "retry", Path: "internal/retry", Directory: true, Expanded: true, Loaded: true, ContainsChanges: true,
					Children: []*filetree.FileNode{
						{ID: "file-backoff", Name: "backoff.go", Path: "internal/retry/backoff.go", Modified: true, Status: "M", StatusLabel: "Modified", StatusTone: filetree.FileTreeStatusWarning},
					},
				},
			},
		},
		{ID: "file-gomod", Name: "go.mod", Path: "go.mod"},
		{ID: "file-readme", Name: "README.md", Path: "README.md"},
	}
}

func buildWorkspaceFileDocs(diffs []*diffFileEntry) map[string]workspaceFileDoc {
	docs := map[string]workspaceFileDoc{
		"cmd/atlas/main.go": {
			Path: "cmd/atlas/main.go",
			Lang: "go",
			Content: `package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"atlas-engine/internal/stream"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Printf("atlas-engine ready (max frame %d bytes)", 1<<20)
	_ = stream.ErrFrameTooLarge
	<-ctx.Done()
}
`,
		},
		"internal/stream/decoder.go": {
			Path: "internal/stream/decoder.go",
			Lang: "go",
			Content: `package stream

import "encoding/json"

type Delta struct {
	Token string ` + "`json:\"token\"`" + `
	Done  bool   ` + "`json:\"done\"`" + `
}

func DecodeDelta(data []byte) (Delta, error) {
	var d Delta
	err := json.Unmarshal(data, &d)
	return d, err
}
`,
		},
		"go.mod": {
			Path: "go.mod",
			Lang: "text",
			Content: `module atlas-engine

go 1.24
`,
		},
		"README.md": {
			Path: "README.md",
			Lang: "markdown",
			Content: `# atlas-engine

Streaming SSE frame parser and bounded exponential retry utilities for desktop agent runtimes.
`,
		},
	}
	for _, d := range diffs {
		docs[d.Path] = workspaceFileDoc{
			Path:    d.Path,
			Lang:    "go",
			Content: d.NewText,
		}
	}
	return docs
}

func buildExecutionCatalog() ([]composer.ExecutionProvider, []composer.ExecutionModel, []composer.ExecutionPermission) {
	efforts := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "Low"},
		{ID: "medium", Label: "Medium", ShortLabel: "Med"},
		{ID: "high", Label: "High", ShortLabel: "High"},
		{ID: "max", Label: "Max", ShortLabel: "Max", Ultra: true},
	}
	providers := []composer.ExecutionProvider{
		{ID: "openai", Label: "Codex", Badge: "Pro", Icon: brands.Codex()},
		{ID: "anthropic", Label: "Claude", Badge: "Max", Icon: brands.Claude()},
		{ID: "google", Label: "Gemini", Badge: "Ultra", Icon: brands.Gemini()},
	}
	models := []composer.ExecutionModel{
		{
			ID:               "codex-5.4",
			Label:            "Codex 5.4",
			ShortLabel:       "Codex 5.4",
			ProviderID:       "openai",
			Provider:         "Codex",
			Meta:             "256K",
			Icon:             brands.Codex(),
			Favorite:         true,
			SupportedEfforts: efforts,
			DefaultEffort:    "high",
			SupportsFast:     true,
		},
		{
			ID:               "claude-opus",
			Label:            "Claude Opus 4.6",
			ShortLabel:       "Opus 4.6",
			ProviderID:       "anthropic",
			Provider:         "Claude",
			Meta:             "200K",
			Icon:             brands.Claude(),
			Favorite:         true,
			SupportedEfforts: efforts,
			DefaultEffort:    "high",
		},
		{
			ID:               "gemini-pro",
			Label:            "Gemini 3.1 Pro",
			ShortLabel:       "Gemini 3.1",
			ProviderID:       "google",
			Provider:         "Gemini",
			Meta:             "1M",
			Icon:             brands.Gemini(),
			SupportedEfforts: efforts[:3],
			DefaultEffort:    "medium",
			SupportsFast:     true,
		},
	}
	perms := []composer.ExecutionPermission{
		{
			ID:          "readonly",
			Label:       "Read only",
			ShortLabel:  "Read",
			Description: "Inspect files and propose diffs without writing to disk.",
			Icon:        icons.Eye(),
			Tone:        composer.PermissionToneMuted,
		},
		{
			ID:          "review",
			Label:       "Ask on shell",
			ShortLabel:  "Review",
			Description: "Edit workspace files directly; ask before running shell commands.",
			Icon:        icons.Shield(),
			Tone:        composer.PermissionToneDefault,
		},
		{
			ID:          "full",
			Label:       "Full auto",
			ShortLabel:  "Auto",
			Description: "Run tests, build artifacts, and edit files inside this worktree.",
			Icon:        icons.Sparkles(),
			Tone:        composer.PermissionToneWarning,
		},
	}
	return providers, models, perms
}

func buildQuotaPools(locale string) []quotapool.Pool {
	e1 := 48.0
	e2 := 62.0
	e3 := 31.0
	return []quotapool.Pool{
		{
			ID:           "pool-codex",
			Label:        "Codex",
			Account:      "workspace-primary",
			Updated:      wbText(locale, "刚刚同步", "Synced just now"),
			Icon:         brands.Codex(),
			Badge:        "5h",
			Primary:      78,
			HasSecondary: true,
			Secondary:    64,
			Active:       true,
			Groups: []quotapool.Group{
				{
					ID:    "codex-core",
					Title: wbText(locale, "主配额窗口", "Primary Windows"),
					Windows: []quotapool.Window{
						{ID: "w-5h", Label: wbText(locale, "5 小时滚动窗口", "5h Rolling"), Remaining: 78, ValueText: "78%", Elapsed: &e1, Detail: wbText(locale, "2 小时 35 分后重置", "Resets in 2h 35m")},
						{ID: "w-7d", Label: wbText(locale, "7 天周期配额", "7d Cycle"), Remaining: 64, ValueText: "64%", Elapsed: &e2, Detail: wbText(locale, "周日 00:00 重置", "Resets Sun 00:00")},
					},
				},
			},
		},
		{
			ID:           "pool-claude",
			Label:        "Claude",
			Account:      "review-channel",
			Updated:      wbText(locale, "2 分钟前", "2m ago"),
			Icon:         brands.Claude(),
			Badge:        "5h",
			Primary:      24,
			HasSecondary: true,
			Secondary:    58,
			Groups: []quotapool.Group{
				{
					ID:    "claude-core",
					Title: wbText(locale, "评审通道", "Review Pool"),
					Windows: []quotapool.Window{
						{ID: "c-5h", Label: wbText(locale, "5 小时窗口", "5h Window"), Remaining: 24, ValueText: "24%", Elapsed: &e2, Detail: wbText(locale, "余量偏低 · 1 小时后重置", "Running low · resets in 1h")},
						{ID: "c-7d", Label: wbText(locale, "7 天窗口", "7d Window"), Remaining: 58, ValueText: "58%", Elapsed: &e1, Detail: wbText(locale, "剩余充足", "Healthy headroom")},
					},
				},
			},
		},
		{
			ID:           "pool-gemini",
			Label:        "Gemini",
			Account:      "long-context",
			Updated:      wbText(locale, "1 分钟前", "1m ago"),
			Icon:         brands.Gemini(),
			Badge:        "1M",
			Primary:      92,
			HasSecondary: true,
			Secondary:    88,
			Groups: []quotapool.Group{
				{
					ID:    "gemini-core",
					Title: wbText(locale, "长上下文池", "Long-Context Pool"),
					Windows: []quotapool.Window{
						{ID: "g-5h", Label: wbText(locale, "5 小时窗口", "5h Window"), Remaining: 92, ValueText: "92%", Elapsed: &e3, Detail: wbText(locale, "配额充裕", "Ample capacity")},
						{ID: "g-7d", Label: wbText(locale, "7 天窗口", "7d Window"), Remaining: 88, ValueText: "88%", Elapsed: &e3, Detail: wbText(locale, "长文与多模态可用", "Ready for long context")},
					},
				},
			},
		},
	}
}

func buildContextSnapshot(locale string, sess *sessionMeta) meter.ContextSnapshot {
	used := float64(sess.TokensUsed)
	win := float64(sess.ContextWindow)
	if win <= 0 {
		win = 200000
	}
	rem := max(0.0, win-used)
	return meter.ContextSnapshot{
		Readable: true,
		Ref:      meter.ContextRef{Program: sess.ProviderName, Session: sess.ID, Window: "workbench", Snapshot: fmt.Sprintf("%s-%d", sess.ID, sess.TokensUsed)},
		Scope:    sess.ModelLabel,
		Basis:    wbText(locale, "最近一次回合确认快照", "Latest confirmed turn snapshot"),
		At:       wbText(locale, "刚刚", "Just now"),
		Percent:  sess.ContextPct,
		Used:     meter.ContextAmount{Known: true, Amount: used, Text: fmt.Sprintf("%.1fK", used/1000)},
		Window:   meter.ContextAmount{Known: true, Amount: win, Text: fmt.Sprintf("%.0fK", win/1000)},
		Remaining: meter.ContextAmount{
			Known:  true,
			Amount: rem,
			Text:   fmt.Sprintf("%.1fK", rem/1000),
		},
		CategoriesComparable: true,
		Categories: []meter.ContextCategory{
			{ID: "sys", Name: wbText(locale, "系统提示与规则", "System & Rules"), Percent: "6%", Value: meter.ContextAmount{Known: true, Amount: win * 0.06, Text: "12.0K"}, Readable: true},
			{ID: "tools", Name: wbText(locale, "工具定义", "Tool Schemas"), Percent: "5%", Value: meter.ContextAmount{Known: true, Amount: win * 0.05, Text: "10.0K"}, Readable: true},
			{ID: "files", Name: wbText(locale, "工作区代码片段", "Workspace Files"), Percent: "18%", Value: meter.ContextAmount{Known: true, Amount: used * 0.42, Text: fmt.Sprintf("%.1fK", used*0.42/1000)}, Readable: true},
			{ID: "conv", Name: wbText(locale, "对话与工具输出", "Conversation & Tools"), Percent: "22%", Value: meter.ContextAmount{Known: true, Amount: used * 0.48, Text: fmt.Sprintf("%.1fK", used*0.48/1000)}, Readable: true},
			{ID: "memory", Name: wbText(locale, "检索上下文", "Retrieved Context"), Percent: "4%", Value: meter.ContextAmount{Known: true, Amount: used * 0.10, Text: fmt.Sprintf("%.1fK", used*0.10/1000)}, Readable: true},
		},
	}
}

func buildNotifications(locale string) []notificationcenter.Item {
	return []notificationcenter.Item{
		{
			ID:      "notif-approval",
			Title:   wbText(locale, "等待执行审批", "Approval required"),
			Preview: wbText(locale, "feat/stream-parser 请求运行基准压测脚本", "feat/stream-parser wants to run benchmark suite"),
			Detail:  "go test -bench=. -benchmem ./internal/stream/...",
			Time:    wbText(locale, "2 分钟前", "2m ago"),
			Action:  wbText(locale, "前往会话", "Open session"),
			Group:   wbText(locale, "需要处理", "Action Needed"),
			Icon:    icons.Shield(),
			Read:    false,
			Tone:    notificationcenter.Warning,
		},
		{
			ID:      "notif-diff",
			Title:   wbText(locale, "3 个文件差异已就绪", "3 file diffs ready"),
			Preview: wbText(locale, "SSE 多行帧解析与退避测试已全部通过", "Multiline SSE parser & backoff tests passed"),
			Detail:  "internal/stream/parser.go (+42 -5), parser_test.go (+26 -9), backoff.go (+18 -4)",
			Time:    wbText(locale, "5 分钟前", "5m ago"),
			Action:  wbText(locale, "查看变更", "Inspect diff"),
			Group:   wbText(locale, "已完成", "Completed"),
			Icon:    icons.Diff(),
			Read:    false,
			Tone:    notificationcenter.Success,
		},
		{
			ID:      "notif-retry-err",
			Title:   wbText(locale, "重连测试失败", "Reconnect test failed"),
			Preview: wbText(locale, "nova-cli · fix/reconnect-backoff 触发抖动边界断言", "nova-cli · fix/reconnect-backoff hit jitter bound assertion"),
			Time:    wbText(locale, "18 分钟前", "18m ago"),
			Action:  wbText(locale, "定位故障", "Inspect thread"),
			Group:   wbText(locale, "告警", "Alerts"),
			Icon:    icons.Terminal(),
			Read:    true,
			Tone:    notificationcenter.Danger,
		},
	}
}
