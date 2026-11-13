package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func workbenchEdit(t *testing.T, tt *ui.Tester, label, text string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type(text)
}

func TestWorkbenchNameReceiptPreservesNewerDraftStatus(t *testing.T) {
	var updates []func()
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { updates = append(updates, fn) })
	defer d.Close()
	d.SetAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceDark}))
	d.openTool("name")
	tt := ui.NewTester(d.View, 1280, 900)
	workbenchEdit(t, tt, "会话名称", "sent-original")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if len(updates) != 1 {
		t.Fatalf("save emitted %d updates", len(updates))
	}
	workbenchEdit(t, tt, "会话名称", "newer-local-draft")
	updates[0]()
	v := &d.Sessions[0].Names.Objects[0].Name
	if v.Saved != "sent-original" || v.Draft != "newer-local-draft" || v.State != mila.Unsaved {
		t.Fatalf("old receipt misrepresented current draft: %+v", v)
	}
}

func TestWorkbenchWithdrawCannotUndoOldCurrentDraft(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.openTool("attachments")
	tt := ui.NewTester(d.View, 1280, 900)
	label := "合成当前稿 · 非正式主输入"
	workbenchEdit(t, tt, label, "old-current-draft")
	s := d.Sessions[0]
	group := s.Pending.Options.Groups[0]
	s.pendingIntent(mila.PendingIntent{Ref: s.Pending.Options.Ref, Action: mila.PendingWithdraw, Group: group, Entry: group.Entries[0].ID})
	expected := s.Recap.Input
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Recap.Input != expected {
		t.Fatalf("old current draft returned after replacement: %q", s.Recap.Input)
	}
}

func TestWorkbenchSessionToolRestoresWhileGlobalScopeStays(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.openTool("files")
	d.selectSession(1)
	d.openTool("tasks")
	d.selectSession(0)
	if d.Tool != "files" {
		t.Fatal("session A did not restore its own tool", d.Tool)
	}
	d.openTool("inbox")
	d.selectSession(1)
	if d.Tool != "inbox" {
		t.Fatal("global scope changed with session")
	}
}

func TestWorkbenchTerminalActionsKeepOriginalScope(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.SetAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceLight}))
	a, b, shell := d.Sessions[0].Core, d.Sessions[1].Core, d.Shell
	original := a.surface.Session.Ref
	a.conn.mu.Lock()
	a.conn.known = false
	a.conn.packets = []string{"already-sent"}
	a.conn.mu.Unlock()
	d.selectSession(1)
	d.reconnectTerminal(original)
	fresh := d.Sessions[0].Core
	if fresh == a || fresh.surface.Session.Ref == original || fresh.surface.Session.Ref.Session != original.Session || d.Sessions[1].Core != b || d.Shell != shell {
		t.Fatal("reconnect rebound current session or shell")
	}
	a.conn.mu.Lock()
	closed := a.conn.closed
	a.conn.mu.Unlock()
	if !closed {
		t.Fatal("old source was left open")
	}
	fresh.conn.mu.Lock()
	replayed := len(fresh.conn.packets) > 0
	size := fresh.conn.ack
	fresh.conn.mu.Unlock()
	if replayed || size.Sequence != 0 {
		t.Fatal("reconnect replayed input or invented a size receipt")
	}
	d.reconnectTerminal(original)
	if d.Sessions[0].Core != fresh {
		t.Fatal("stale source reconnected successor")
	}
	d.openTool("shell")
	d.NavigationClosed = true
	tt := ui.NewTester(d.View, 1280, 900)
	if err := tt.Click("关闭面板"); err != nil {
		t.Fatal(err)
	}
	shell.conn.mu.Lock()
	shellClosed := shell.conn.closed
	shell.conn.mu.Unlock()
	if !d.ToolClosed || shellClosed {
		t.Fatal("presentation close released shell")
	}
	d.openTool("shell")
	tt.Frame()
	if err := tt.Click("释放连接"); err != nil {
		t.Fatal(err)
	}
	shell.conn.mu.Lock()
	shellClosed = shell.conn.closed
	shell.conn.mu.Unlock()
	if !shellClosed || d.Shell != shell {
		t.Fatal("explicit release replaced shell identity")
	}
	if err := tt.Click("重连"); err != nil {
		t.Fatal(err)
	}
	if d.Shell == shell || d.Sessions[0].Core != fresh || d.Sessions[1].Core != b {
		t.Fatal("shell reconnect replaced a core")
	}
}

func TestWorkbenchRecapReplacesBodyAndFocusesWithoutOldUndo(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.openTool("attachments")
	tt := ui.NewTester(d.View, 1280, 900)
	workbenchEdit(t, tt, "合成当前稿 · 非正式主输入", "old-current-body")
	s := d.Sessions[0]
	originalAttachments := append([]string(nil), s.Recap.Attachments...)
	d.openTool("recap")
	tt.Frame()
	if err := tt.Click("↓ 放入输入框"); err != nil {
		t.Fatal(err)
	}
	expected := s.Recap.Snapshot.Suggestion
	if s.Recap.Input != expected || d.Tool != "attachments" {
		t.Fatal("adoption did not return to its original draft", s.Recap.Input, d.Tool)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	if s.Recap.Input != expected {
		t.Fatal("adoption restored old body through undo")
	}
	tt.Type(" added")
	if s.Recap.Input != expected+" added" {
		t.Fatal("adoption did not focus the replacement input", s.Recap.Input)
	}
	if len(s.Recap.Attachments) != len(originalAttachments) || s.Recap.Attachments[0] != originalAttachments[0] {
		t.Fatal("body-only adoption changed attachments")
	}
}

func TestWorkbenchCommitExplanationUsesOriginalCurrentBody(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.openTool("commits")
	tt := ui.NewTester(d.View, 1280, 900)
	if err := tt.Click("00 · 合成提交记录"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("解释这次提交"); err != nil {
		t.Fatal(err)
	}
	a, b := d.Sessions[0], d.Sessions[1]
	if a.Recap.Input == "已有正文" || b.Recap.Input != "已有正文" || d.Tool != "attachments" {
		t.Fatal("explanation did not reach its original body")
	}
	if len(a.Recap.Attachments) != 1 || a.Recap.Attachments[0] != "原附件" {
		t.Fatal("body-only GitAssistance changed attachments")
	}
	original := a.Recap.Input
	tt.Key(ui.Ctrl, ui.KeyZ)
	if a.Recap.Input != original {
		t.Fatal("explanation revived old body")
	}
}

func TestWorkbenchGitAssistanceRemainsAvailable(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, nil)
	defer d.Close()
	d.openTool("git")
	d.Expanded = true
	tt := ui.NewTester(d.View, 1280, 2200)
	for _, label := range []string{"提交协助", "起草提交说明", "冲突帮助"} {
		a, ok := tt.Access(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		if a.Disabled {
			t.Errorf("composed Git capability lost: %s disabled=%v", label, a.Disabled)
		}
	}
}
func TestWorkbenchFileTreeUsesOriginalDirectoryPath(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { fn() })
	defer d.Close()
	d.openTool("files")
	d.Expanded = true
	d.Sessions[0].TreeOpen = true
	tt := ui.NewTester(d.View, 1280, 1600)
	if err := tt.Click("源码"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if err := tt.Click("说明.md"); err != nil {
		t.Fatal(err)
	}
	s := d.Sessions[0]
	t.Logf("selected=%s current=%s items=%d", s.Files.Tree.Selected, s.Files.Workspace.Current.Ref.Path, len(s.Files.Workspace.Items))
	if got := s.Files.Workspace.Current.Ref.Path; got != "/workspace/源码/说明.md" {
		t.Fatalf("source child opened wrong original: %s", got)
	}
}

func TestWorkbenchGitAssistanceReplacesOnlyOriginalBody(t *testing.T) {
	for _, label := range []string{"提交协助", "起草提交说明", "冲突帮助"} {
		t.Run(label, func(t *testing.T) {
			d := NewWorkbenchScenesDemo(nil, nil)
			defer d.Close()
			d.openTool("attachments")
			d.Expanded = true
			tt := ui.NewTester(d.View, 1280, 2200)
			workbenchEdit(t, tt, "合成当前稿 · 非正式主输入", "older body")
			a, b := d.Sessions[0], d.Sessions[1]
			d.openTool("git")
			tt.Frame()
			if err := tt.Click(label); err != nil {
				t.Fatal(err)
			}
			if a.Recap.Input == "older body" || b.Recap.Input != "已有正文" || d.Tool != "attachments" {
				t.Fatal("original assistance was lost")
			}
			if len(a.Recap.Attachments) != 1 || a.Recap.Attachments[0] != "原附件" {
				t.Fatal("body-only assistance changed attachments")
			}
			replacement := a.Recap.Input
			tt.Key(ui.Ctrl, ui.KeyZ)
			if a.Recap.Input != replacement {
				t.Fatal("assistance revived older body")
			}
			tt.Type(" extra")
			if a.Recap.Input != replacement+" extra" {
				t.Fatal("replacement input not focused")
			}
		})
	}
}

func TestWorkbenchCompleteUsageKeepsGlobalScopeAndBounds(t *testing.T) {
	var updates []func()
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { updates = append(updates, fn) })
	defer d.Close()
	d.SetAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mila.AppearanceLight}))
	d.openTool("usage")
	d.Expanded = true
	tt := ui.NewTester(d.View, 390, 844)
	if _, ok := tt.Find("程序 / 账号 / 模型 / 渠道 / 项目筛选"); !ok {
		t.Fatal("full report controls not composed")
	}
	workbenchEdit(t, tt, "程序 / 账号 / 模型 / 渠道 / 项目筛选", "original-query")
	if err := tt.Click("应用同范围筛选"); err != nil {
		t.Fatal(err)
	}
	if len(updates) == 0 {
		t.Fatal("filter did not use original window update")
	}
	original := d.Usage
	d.selectSession(1)
	tt.Frame()
	for _, fn := range updates {
		fn()
	}
	tt.Frame()
	if d.Usage != original || d.Usage.FilterQuery != "original-query" {
		t.Fatal("global usage changed with session")
	}
	if r, ok := tt.Find("程序 / 账号 / 模型 / 渠道 / 项目筛选"); !ok || r.X < 0 || r.X+r.W > 390 {
		t.Fatal("actual C width lost", r)
	}
	tt.Key(ui.Ctrl, ui.KeyZ)
	d.Visible = false
	tt.Frame()
	if d.Usage.HostActive {
		t.Fatal("retained hidden host kept active usage actions")
	}
}
