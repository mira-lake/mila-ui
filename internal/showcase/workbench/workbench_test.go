package workbench_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func composerValue(tt *ui.Tester, label string) (string, bool) {
	if a, ok := tt.AccessByRole(ui.RoleTextField, label); ok {
		return a.Value, true
	}
	return "", false
}

func TestWorkbenchMountAndCoreFlows(t *testing.T) {
	wb := workbench.New()
	defer wb.Close()

	mode := theme.AppearanceDark
	exited := false
	host := workbench.Host{
		OnExit:         func() { exited = true },
		AppearanceMode: func() theme.AppearanceMode { return mode },
		OnAppearance:   func(m theme.AppearanceMode) { mode = m },
	}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		wb.View(c, host)
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	for _, want := range []string{"atlas-engine", "SSE 多行帧解析与上限保护", "返回组件库", "变更"} {
		if !tt.HasText(want) {
			t.Fatalf("initial workbench missing expected text %q", want)
		}
	}

	// Switch to the approval session tab and approve the pending command.
	if err := tt.Click("高并发帧解码基准压测"); err != nil {
		t.Fatalf("click approval tab: %v", err)
	}
	tt.Frame()
	if !tt.HasText("批准运行") {
		t.Fatal("approval session missing Approve action button")
	}
	if err := tt.Click("批准运行"); err != nil {
		t.Fatalf("click approve: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已批准并完成") {
		t.Fatal("approving command did not transition approval card state")
	}

	// Switch right inspector across Info -> Files -> Diff.
	if err := tt.Click("详情"); err != nil {
		t.Fatalf("switch to Info inspector: %v", err)
	}
	tt.Frame()
	if !tt.HasText("会话概览") {
		t.Fatal("Info inspector missing Session Overview section")
	}

	if err := tt.Click("文件"); err != nil {
		t.Fatalf("switch to Files inspector: %v", err)
	}
	tt.Frame()
	if !tt.HasText("parser.go") {
		t.Fatal("Files inspector missing workspace file tree")
	}

	if err := tt.Click("变更"); err != nil {
		t.Fatalf("switch back to Diff inspector: %v", err)
	}
	tt.Frame()

	// Type a unique review comment on parser.go, verify switching diff files isolates per-file draft.
	reviewField, ok := tt.AccessByRole(ui.RoleTextField, "代码评审意见")
	if !ok {
		t.Fatal("missing diff review note field")
	}
	tt.ClickAt(reviewField.Bounds.X+16, reviewField.Bounds.Y+reviewField.Bounds.H/2)
	tt.Type("UNIQUE-PARSER-NOTE-42")
	tt.Frame()
	if err := tt.Click("backoff.go"); err != nil {
		t.Fatalf("switch diff file to backoff.go: %v", err)
	}
	tt.Frame()
	if f, ok := tt.AccessByRole(ui.RoleTextField, "代码评审意见"); ok && strings.Contains(f.Value, "UNIQUE-PARSER-NOTE-42") {
		t.Fatalf("switching diff files leaked parser.go review draft into backoff.go: %q", f.Value)
	}
	if err := tt.Click("parser.go"); err != nil {
		t.Fatalf("switch back to parser.go: %v", err)
	}
	tt.Frame()

	// Open Claude session ("指数退避全抖动改造") and verify ExecutionPicker reflects its model.
	if err := tt.Click("指数退避全抖动改造"); err != nil {
		t.Fatalf("select Claude session: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Opus 4.6") {
		t.Fatal("switching to Claude session did not update ExecutionPicker to Opus 4.6")
	}

	// Seed a draft with leading spaces in the Claude session, open a code file tab,
	// then send parser.go's review note: it must append to the Claude session (NOT sess-stream-sse)
	// while preserving verbatim whitespace.
	compField, ok := tt.AccessByRole(ui.RoleTextField, "工作台指令输入框")
	if !ok {
		t.Fatal("missing composer text field")
	}
	tt.ClickAt(compField.Bounds.X+24, compField.Bounds.Y+compField.Bounds.H/2)
	tt.Type("  keep-leading-space")
	tt.Frame()

	// Open a file tab via Command Palette (Ctrl+K) so active tab is a file tab.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.HasText("工作台命令面板") {
		t.Fatal("Ctrl+K did not open workbench Command Palette")
	}
	tt.Type("cmd/atlas/main.go")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("cmd/atlas/main.go") || !tt.HasText("main.go") {
		t.Fatal("opening cmd/atlas/main.go from palette did not mount file tab")
	}

	// Send review note while file tab is active -> must return to Claude session and append note verbatim.
	if err := tt.Click("送入输入框"); err != nil {
		t.Fatalf("click send review note from file tab: %v", err)
	}
	tt.Frame()
	val, ok := composerValue(tt, "工作台指令输入框")
	if !ok {
		t.Fatal("composer editor missing after sending review note")
	}
	if !strings.HasPrefix(val, "  keep-leading-space\n") || !strings.Contains(val, "UNIQUE-PARSER-NOTE-42") {
		t.Fatalf("review note did not preserve verbatim draft or target active Claude session: got %q", val)
	}
	if !tt.HasText("Opus 4.6") {
		t.Fatal("sending review note from file tab jumped to wrong session instead of last active Claude session")
	}

	// Verify SSE session's own composer was NOT polluted.
	if err := tt.Click("SSE 多行帧解析与上限保护"); err != nil {
		t.Fatalf("switch back to SSE session: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Codex 5.4") {
		t.Fatal("clicking SSE tab did not synchronize ExecutionPicker back to Codex 5.4")
	}
	if sseVal, ok := composerValue(tt, "工作台指令输入框"); !ok || strings.Contains(sseVal, "UNIQUE-PARSER-NOTE-42") {
		t.Fatalf("SSE session composer was unexpectedly polluted: ok=%v val=%q", ok, sseVal)
	}

	// Escape closes workbench Command Palette cleanly.
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.HasText("工作台命令面板") {
		t.Fatal("Ctrl+K did not open palette")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("工作台命令面板") {
		t.Fatal("Escape did not dismiss workbench Command Palette")
	}

	// Verify all three default appearances & English locale render cleanly.
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode = m
		tt.SetLocale("en")
		tt.Frame()
		if !tt.HasText("Gallery") {
			t.Fatalf("English top bar missing Gallery return button in mode %q", m)
		}
	}

	// Exit callback fires on clicking return button.
	if err := tt.Click("Gallery"); err != nil {
		t.Fatalf("click Gallery return button: %v", err)
	}
	tt.Frame()
	if !exited {
		t.Fatal("clicking Gallery return button did not invoke Host.OnExit")
	}
}
