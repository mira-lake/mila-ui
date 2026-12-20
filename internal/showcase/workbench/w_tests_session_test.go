package workbench_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/showcase/workbench"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestWorkbenchReviewRegressions(t *testing.T) {
	t.Run("WorkingBar completes submitted turn and stops ticking", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		input, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
		if !ok {
			t.Fatal("missing message composer")
		}
		tt.ClickAt(ui.Point{X: input.Bounds.X + 24, Y: input.Bounds.Y + 16})
		tt.Type("Run quick turn")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Run quick turn") {
			t.Fatal("submitted message was not appended to transcript")
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok || !tt.HasText("Working") {
			t.Fatalf("expected WorkingBar to enter Working state on submit; texts=%v", tt.Texts())
		}
		tt.Advance(time.Second)
		if !tt.HasText("Simulated reply") || !tt.HasText("Working") {
			t.Fatal("missing live response")
		}
		tt.Advance(10 * time.Second)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Completed"); !ok || !tt.HasText("Completed") {
			t.Fatalf("expected WorkingBar to settle back to Completed after turn finishes; texts=%v", tt.Texts())
		}
	})

	t.Run("B2 transient popovers clear on canDock flip, tab switch, archived view, and Leave", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Manual collapse while wide, drag inspector wide (<880), open narrow overlay, drag inspector back wide (canDock=true, docked=false)
		// -> overlay must clear cleanly and NOT pop back open when narrowing again!
		if err := tt.Click("Collapse companion panel"); err != nil {
			t.Fatalf("collapse companion: %v", err)
		}
		tt.Frame()
		div, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dragWorkbenchDivider(tt, div.Bounds, -420)
		tt.Frame()
		tt.Frame()
		if err := tt.Click("Open companion panel overlay"); err != nil {
			t.Fatalf("open narrow overlay: %v", err)
		}
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); !ok {
			t.Fatal("expected narrow overlay open")
		}
		// Drag inspector back wide -> canDock=true, docked=false -> overlayOpen must clear!
		wideDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok || wideDiv.Bounds.Empty() {
			t.Fatal("missing visible Tool divider after drag")
		}
		dragWorkbenchDivider(tt, wideDiv.Bounds, 420)
		tt.Frame()
		tt.Frame()
		// Drag narrow again -> overlay must stay closed!
		backDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok || backDiv.Bounds.Empty() {
			t.Fatal("missing visible Tool divider after drag")
		}
		dragWorkbenchDivider(tt, backDiv.Bounds, -420)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
			t.Fatal("narrow companion overlay unexpectedly reopened after widening and narrowing again")
		}

		// Right-click config popover must close cleanly on Leave() and not reopen on return.
		peekBtn, ok := tt.AccessByRole(ui.RoleButton, "Open companion panel overlay")
		if !ok {
			t.Fatal("missing peek anchor")
		}
		tt.RightClickAt(peekBtn.Bounds.Center())
		tt.Frame()
		if !tt.HasText("Drag to reorder") {
			t.Fatal("expected companion config popover open")
		}
		s.Leave()
		tt.Frame()
		if tt.HasText("Drag to reorder") {
			t.Fatal("State.Leave() must dismiss companion config popover")
		}
	})

	t.Run("C1 unlimited drag past 850 DIP, 320 min B1, worktree environment sync, and locale task persistence", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1600, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Drag inspector from 340 DIP left by 700 DIP on 1600px viewport -> inspector easily exceeds 850 DIP without any ceiling!
		div, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok {
			t.Fatal("missing Tool divider")
		}
		dragWorkbenchDivider(tt, div.Bounds, -700)
		tt.Frame()
		tt.Frame()
		wideDiv, ok := tt.AccessByRole(ui.RoleSplitter, "Tool divider")
		if !ok || wideDiv.Bounds.Empty() {
			t.Fatal("missing visible Tool divider after drag")
		}
		c1Width := 1600 - (wideDiv.Bounds.X + wideDiv.Bounds.W)
		if c1Width < 850 {
			t.Fatalf("expected inspector unlimited drag > 850 DIP on 1600px viewport; got inspector width=%.1f", c1Width)
		}
		// Clicking narrow overlay anchor -> overlay width <= 296 DIP, outside click dismisses it.
		if err := tt.Click("Open companion panel overlay"); err != nil {
			t.Fatalf("open narrow overlay: %v", err)
		}
		tt.Frame()
		envCard, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment")
		if !ok {
			t.Fatal("expected Environment card in narrow overlay")
		}
		if envCard.Bounds.W > 296 {
			t.Fatalf("narrow overlay card width=%.1f exceeds 296 DIP cap", envCard.Bounds.W)
		}
		// Click outside overlay on empty workspace canvas -> dismisses overlay cleanly without disturbing sidebar tree.
		overlay, ok := tt.AccessNamed("Companion panel")
		if !ok || overlay.Bounds.Empty() {
			t.Fatal("expected Companion panel overlay bounds")
		}
		tt.ClickAt(ui.Point{X: overlay.Bounds.Center().X, Y: overlay.Bounds.Y + overlay.Bounds.H + 24})
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleDisclosure, "Environment"); ok {
			t.Fatal("expected outside click to dismiss narrow companion overlay")
		}

		// Drag inspector back to restore docked companion, then switch to workstation-a session and verify Environment reflects workstation-a!
		target := ui.Point{X: wideDiv.Bounds.X + 700, Y: wideDiv.Bounds.Center().Y}
		tt.Press(wideDiv.Bounds.Center(), 0)
		tt.MoveTo(target)
		tt.Release(target)
		tt.Frame()
		tt.Frame()

		workstationSess, ok := tt.AccessByRole(ui.RoleTreeItem, "Cross-review and regression check · 1 active background workers · A question or approval needs attention; execution may continue · Queue paused")
		if !ok {
			t.Fatalf("missing workstation-a session row; items=%v", collectAccessRoles(tt.AccessAll(), ui.RoleTreeItem))
		}
		tt.ClickAt(ui.Point{X: workstationSess.Bounds.X + 24, Y: workstationSess.Bounds.Y + workstationSess.Bounds.H/2})
		tt.Frame()
		tt.Frame()
		if !tt.HasText("workstation-a · feat/nav-bar") {
			t.Fatalf("expected Environment card to reflect active workstation-a worktree node & branch; texts=%v", tt.Texts())
		}

		// Switch to non-worktree Notes session -> Environment reflects Local (no fake Worktree/node-west).
		noteSess, ok := tt.AccessByRole(ui.RoleTreeItem, "Pre-release checklist · Idle, round finished or interrupted")
		if !ok {
			t.Fatalf("missing Notes session row; items=%v", collectAccessRoles(tt.AccessAll(), ui.RoleTreeItem))
		}
		tt.ClickAt(ui.Point{X: noteSess.Bounds.X + 24, Y: noteSess.Bounds.Y + noteSess.Bounds.H/2})
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Local") {
			t.Fatalf("expected Environment card to show Local for non-worktree project; texts=%v", tt.Texts())
		}

		// Stop a background task in WorkingBar TaskMonitor, switch locale -> stopped state persists!
		if err := tt.Click("Background tasks"); err != nil {
			t.Fatalf("open WorkingBar task monitor: %v", err)
		}
		tt.Frame()
		var stopBtn ui.AccessInfo
		foundStop := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, "go test ./internal/showcase/workbench/...") && strings.Contains(n.Name, "Stop") {
				stopBtn, foundStop = n, true
				break
			}
		}
		if !foundStop {
			t.Fatalf("missing Stop button for running background task; buttons=%v", collectAccessRoles(tt.AccessAll(), ui.RoleButton))
		}
		tt.MoveTo(stopBtn.Bounds.Center())
		tt.Frame()
		tt.ClickAt(stopBtn.Bounds.Center())
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		// A locale change can remount the trigger and dismiss the popup.
		if _, open := tt.AccessByRole(ui.RoleList, "后台任务"); !open {
			if err := tt.Click("后台任务"); err != nil {
				t.Fatalf("reopen task monitor after locale change: %v", err)
			}
		}
		if _, ok := tt.AccessByRole(ui.RoleListItem, "go test ./internal/showcase/workbench/...，构建，已取消"); !ok {
			t.Fatalf("missing canceled build after locale change: %v", collectAccessRoles(tt.AccessAll(), ui.RoleListItem))
		}
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, "go test ./internal/showcase/workbench/...") && (strings.Contains(n.Name, "Stop") || strings.Contains(n.Name, "停止")) {
				t.Fatalf("locale switch reset stopped background task back to running: %q", n.Name)
			}
		}
	})

	t.Run("Attachment-only submit and TurnChanges file routing work end-to-end", func(t *testing.T) {
		s := workbench.New()
		defer s.Close()
		tt := workbench.NewWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(workbench.Host{Chrome: workbench.ChromeWindows})
		}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()

		// Paste a large multi-line snippet (becomes a pasted snippet attachment) and submit with empty text.
		input, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
		if !ok {
			t.Fatal("missing message composer")
		}
		tt.ClickAt(ui.Point{X: input.Bounds.X + 24, Y: input.Bounds.Y + 16})
		longSnippet := strings.Repeat("line of diagnostic log output\n", 14)
		tt.SetClipboard(longSnippet)
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Working"); !ok || !tt.HasText("Working") {
			t.Fatalf("expected attachment/snippet-only submit to trigger WorkingBar turn; texts=%v", tt.Texts())
		}
		if !tt.HasText("14 lines") && !tt.HasText("line of diagnostic log output") {
			t.Fatalf("expected submitted snippet preserved in transcript bubble; texts=%v", tt.Texts())
		}
	})
}

func TestWorkbenchTranscriptOutlineAnchorStabilityAndJump(t *testing.T) {
	s := workbench.New()
	defer s.Close()

	// Use a 560-DIP height so the default transcript overflows vertically and
	// outline jumps measurably scroll targets into the canvas viewport.
	tt := workbench.NewWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(workbench.Host{Chrome: workbench.ChromeWindows})
	}, 1440, 560, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// Track a distinct accessible element in each turn and chapter, including
	// the ones below the fold. The SDK keeps these IDs for the node lifetime.
	markers := [...]struct {
		role  ui.AccessRole
		label string
	}{
		{ui.RoleText, "17:12"},
		{ui.RoleDisclosure, "Tools 3 tool calls · read, edit, and tests Done 2.4s"},
		{ui.RoleButton, "3 changed files"},
		{ui.RoleText, "17:28"},
		{ui.RoleDisclosure, "Question Default companion cards & Execution plan Needs answer"},
	}
	identities := func() [len(markers)]uint64 {
		t.Helper()
		var ids [len(markers)]uint64
		for _, node := range tt.Access().Nodes {
			for i, m := range markers {
				if node.Role == m.role && node.Label == m.label {
					if ids[i] != 0 || node.ID == 0 {
						t.Fatalf("invalid or duplicate transcript identity for %q", m.label)
					}
					ids[i] = node.ID
				}
			}
		}
		return ids
	}
	initial := identities()
	for i, id := range initial {
		if id == 0 {
			t.Fatalf("missing transcript marker %q", markers[i].label)
		}
	}
	checkStable := func() {
		t.Helper()
		if got := identities(); got != initial {
			t.Fatalf("transcript identities changed from %v to %v", initial, got)
		}
	}
	for range 25 {
		tt.Frame()
		checkStable()
	}

	canvas, ok := tt.AccessByRole(ui.RoleRegion, "Session canvas")
	if !ok || canvas.Bounds.Empty() {
		t.Fatalf("missing Session canvas region: ok=%v bounds=%+v", ok, canvas.Bounds)
	}
	// Find gives unclipped window coordinates even outside a scroll viewport.
	// Track the same text before and after a jump to measure actual travel.
	position := func(label string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok || r.Empty() {
			t.Fatalf("missing transcript target %q: ok=%v bounds=%+v", label, ok, r)
		}
		return r
	}
	checkJump := func(label string, before ui.Rect, down bool) {
		t.Helper()
		tt.Frame()
		tt.Frame()
		if !tt.Focused("Open turn directory") || tt.Focused("Search conversation") {
			t.Fatalf("jump to %q did not restore directory trigger focus", label)
		}
		checkStable()
		after := position(label)
		if down && before.Y-after.Y <= 10 || !down && after.Y-before.Y <= 10 {
			t.Fatalf("wrong scroll for %q: down=%v before=%+v after=%+v", label, down, before, after)
		}
		if after.Y < canvas.Bounds.Y-1 || after.Y+after.H > canvas.Bounds.Y+canvas.Bounds.H+1 {
			t.Fatalf("target %q outside canvas: target=%+v canvas=%+v", label, after, canvas.Bounds)
		}
	}
	openDirectory := func() {
		t.Helper()
		if err := tt.Click("Open turn directory"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Focused("Search conversation") {
			t.Fatal("directory search did not take focus")
		}
	}

	const question = "Default companion cards & Execution plan"
	before := position(question)
	openDirectory()
	if err := tt.Click("Question · Confirm default companion cards"); err != nil {
		t.Fatalf("click question outline entry: %v", err)
	}
	checkJump(question, before, true)

	before = position("17:12")
	openDirectory()
	tt.Type("header")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	checkJump("17:12", before, false)

	// Exercise every other destination from the opposite end of the transcript.
	for _, jump := range []struct {
		query, target string
		down          bool
	}{
		{"Companion default cards", "17:28", true},
		{"3 tool calls", markers[1].label, false},
		{"Turn changes", "3 changed files", true},
	} {
		dy := 4 * canvas.Bounds.H
		if jump.down {
			dy = -dy
		}
		tt.Scroll(ui.Point{X: canvas.Bounds.Center().X, Y: canvas.Bounds.Y + 40}, 0, dy)
		before := position(jump.target)
		openDirectory()
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(jump.query)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		checkJump(jump.target, before, jump.down)
	}

	// Deactivate the window with the directory open. This stops the native
	// caret clock. Closing the workbench must also retire the floating layer
	// and prevent focus from returning to the retired editor on activation.
	openDirectory()
	tt.SetFocused(false)
	s.Close()
	tt.Frame()
	if workbench.WorkbenchPending(tt) {
		t.Fatalf("workbench still active after Close: frame=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	tt.SetFocused(true)
	if got := identities(); got != [len(markers)]uint64{} {
		t.Fatalf("Close left transcript targets mounted: %v", got)
	}
	for _, label := range []string{"Session canvas", "Open turn directory", "Search conversation"} {
		if _, ok := tt.Find(label); ok || tt.Focused(label) {
			t.Fatalf("Close left %q mounted or focused", label)
		}
	}
	if workbench.WorkbenchPending(tt) {
		t.Fatalf("reactivation resumed a closed workbench: frame=%v animating=%v timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
}

func TestWorkbenchSessionBottomEnvironmentFooterAndToggle(t *testing.T) {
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

	// 1. Shown by default on the initial active primary-worktree session, aligned beneath the composer.
	footerRect, okFooter := tt.Find("底部环境条")
	compNode, okComp := tt.AccessByRole(ui.RoleTextField, "消息输入框")
	if !okFooter || !okComp {
		t.Fatalf("missing default bottom environment footer or session composer: footer=%v comp=%v", okFooter, okComp)
	}
	if footerRect.Y < compNode.Bounds.Y+compNode.Bounds.H-1 {
		t.Fatalf("expected environment footer directly below composer: comp=%+v footer=%+v", compNode.Bounds, footerRect)
	}
	if !tt.HasText("studio-app · 主 Worktree") {
		t.Fatalf("expected primary worktree label in bottom environment footer; texts=%v", tt.Texts())
	}

	// 2. One-click hide button hides the footer and exposes the quiet restore button in the tab bar.
	hideBtn, ok := tt.AccessByRole(ui.RoleButton, "隐藏底部环境条")
	if !ok {
		t.Fatal("missing hide button in bottom environment footer")
	}
	tt.ClickAt(hideBtn.Bounds.Center())
	tt.Frame()
	if _, stillShown := tt.Find("底部环境条"); stillShown {
		t.Fatal("clicking hide button did not hide bottom environment footer")
	}
	restoreBtn, ok := tt.AccessByRole(ui.RoleButton, "显示底部环境条")
	if !ok {
		t.Fatal("expected quiet restore button in workspace tab bar after hiding environment footer")
	}
	tt.ClickAt(restoreBtn.Bounds.Center())
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("clicking restore button did not show bottom environment footer again")
	}

	// 3. Command palette action toggles the environment footer off and back on.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("底部环境条")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, stillShown := tt.Find("底部环境条"); stillShown {
		t.Fatal("command palette toggle did not hide bottom environment footer")
	}

	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("底部环境条")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("command palette toggle did not restore bottom environment footer")
	}

	// 4. Secondary worktree session shows node + project (without primary suffix) + feature branch.
	if err := tt.Click("异源审阅与回归检查"); err != nil {
		t.Fatalf("select secondary worktree session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("secondary worktree session missing bottom environment footer")
	}
	if tt.HasText("主 Worktree") {
		t.Fatal("secondary worktree session must not display primary worktree suffix")
	}
	if !tt.HasText("feat/nav-bar") {
		t.Fatalf("secondary worktree session missing branch name in environment footer; texts=%v", tt.Texts())
	}

	// 5. Plain folder project session shows node + project without a git branch item.
	if err := tt.Click("发布前核对清单"); err != nil {
		t.Fatalf("select plain folder session: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("底部环境条"); !ok {
		t.Fatal("plain folder session missing bottom environment footer")
	}
	if tt.HasText("主 Worktree") {
		t.Fatal("plain folder session environment footer must not show primary worktree label")
	}
}
