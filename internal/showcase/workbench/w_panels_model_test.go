package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func testCheckoutPanels(t *testing.T) *c1PanelsState {
	t.Helper()
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	s.selectPanels(s.resolveActiveB1View())
	return s.panels()
}

func TestInspectorGitRemoteActions(t *testing.T) {
	p := testCheckoutPanels(t)
	p.replaceChanges(nil)
	p.worktree.hasRemote, p.worktree.hasUpstream = false, false
	p.worktree.ahead, p.worktree.behind = 2, 1
	local := p.gitData("en")
	if local.PrimaryAction.ID != "" {
		t.Errorf("unexpected local action %q", local.PrimaryAction.ID)
	}
	for _, a := range local.MenuActions {
		switch a.ID {
		case "publish", "push", "pull", "fetch":
			t.Errorf("offered %q without a remote", a.ID)
		}
	}
	p.worktree.hasRemote = true
	p.worktree.hasUpstream = true
	p.gitAction("fetch")
	if p.worktree.behind != 1 {
		t.Fatal("fetch applied incoming commits without pulling")
	}
	p.gitAction("pull")
	if p.worktree.behind != 0 {
		t.Fatal("pull did not synchronize incoming commits")
	}
}

func TestInspectorRetainsPublishedSnapshots(t *testing.T) {
	p := testCheckoutPanels(t)

	p.changeNotes = []threadpanel.ChangeReviewNote{{ID: "first", Body: "initial"}}
	before := p.changesData("en")
	history := p.gitData("en")
	subject := history.Commits[0].Subject
	files := p.filesData("en")
	p.setFileStaged(before.Files[0].Path, false)
	discard := before.Files[1]
	p.discardFileMatching(discard.Path, discard.Revision, discard.Staged)
	p.changeNotes[0].Body = "edited"
	p.worktree.commits("zh-Hans")
	p.saveFile("README.md", "changed")
	p.closeFile("README.md")
	if !before.Files[0].Staged || before.Files[1].Path != "internal/review/state/store.go" || before.Notes[0].Body != "initial" {
		t.Fatalf("previous review changed in place: %+v", before)
	}
	if history.Commits[0].Subject != subject || history.Commits[0].Subject == p.worktree.commits("zh-Hans")[0].Subject {
		t.Fatal("changing locale must only relabel the new snapshot")
	}
	if files.OpenFiles[0] != "README.md" || files.Document.Content == "changed" || files.Tree[0].ContainsChanges || files.Tree[0].Status != "" {
		t.Fatal("saving and closing a document mutated the previously published snapshot")
	}
}

func TestInspectorCollaborationUpdates(t *testing.T) {
	p := testCheckoutPanels(t)
	context := threadpanel.CollaborationData{
		Now: p.now, CurrentID: "current",
		Members: []threadpanel.CollabMember{
			{ID: "collab-parent", Title: "Parent", Relation: threadpanel.CollabRelationParent},
			{ID: "current", Title: "Current", ParentID: "collab-parent", Relation: threadpanel.CollabRelationCurrent},
			{ID: "peer", Title: "Peer", ParentID: "collab-parent", Relation: threadpanel.CollabRelationSibling, Subscription: threadpanel.CollabSubscriptionUnwatched},
		},
	}
	current := ui.NewSignal(new(p.collaborationSnapshot("zh-Hans", context)))
	tt := newWorkbenchTester(t, func() {
		threadpanel.CollaborationPanel(&p.collab, current, threadpanel.CollaborationOptions{FitViewport: true})
	}, 420, 780, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	before := *current.Peek()
	if _, ok := tt.AccessByRole(ui.RoleRadio, "活跃 70"); !ok || tt.HasText("未订阅子节点") {
		t.Fatal("unexpected active members before stop")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "全部 78"); !ok {
		t.Fatal("unexpected total member count")
	}
	p.collabSubs["peer"] = threadpanel.CollabSubscriptionSubscribed
	p.collabStopped["collab-sub-focus"] = true
	current.Set(new(p.collaborationSnapshot("zh-Hans", context)))
	p.collab.Refresh()
	tt.Frame()
	after := *current.Peek()
	if _, ok := tt.AccessByRole(ui.RoleRadio, "活跃 69"); !ok || len(after.Members) != len(before.Members) {
		t.Fatalf("unexpected member counts %d and %d", len(before.Members), len(after.Members))
	}
	if before.Members[2].Subscription != threadpanel.CollabSubscriptionUnwatched || after.Members[2].Subscription != threadpanel.CollabSubscriptionSubscribed || context.Members[2] != before.Members[2] {
		t.Fatal("peer subscription leaked into the workspace or a previous snapshot")
	}
	for i, member := range after.Members {
		if member.ID == "collab-sub-focus" {
			if member.ParentID != context.CurrentID || member.CanStop || !member.Completed || member.FinishedAt != p.now || before.Members[i].Completed {
				t.Fatalf("unexpected stop result %+v", member)
			}
			return
		}
	}
	t.Fatal("stopped agent missing from member history")
}

func TestInspectorCommitAndReview(t *testing.T) {
	p := testCheckoutPanels(t)

	var notifications, opened int
	tt := newWorkbenchTester(t, func() {
		p.renderGitPanel("en", ui.NewSignal(float32(760)), ui.NewSignal(true),
			func() { notifications++ }, func() { opened++ })
	}, 760, 860, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	scroll := p.git.Scroll
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("AI Generate")
	click("Commit changes")
	if notifications != 1 || len(p.changeFiles()) != 3 || scroll == nil || p.git.Scroll != scroll {
		t.Fatalf("commit notifications=%d, remaining=%d, scroll changed=%v", notifications, len(p.changeFiles()), p.git.Scroll != scroll)
	}
	click("Open full diff in Changes")
	review := p.changesData("en")
	if opened != 1 || review.Scope != threadpanel.ChangeScopeCommit || len(review.Files) != 1 || !strings.Contains(review.Files[0].NewText, "store.SetRevision") {
		t.Fatalf("opened=%d, review=%+v", opened, review)
	}
}

func TestWorkingChangesNotifyBothPanels(t *testing.T) {
	p := testCheckoutPanels(t)
	check := func(name string, edit func()) {
		t.Helper()
		git, changes := p.gitRev.Peek(), p.changesRev.Peek()
		edit()
		if p.gitRev.Peek() != git+1 || p.changesRev.Peek() != changes+1 {
			t.Fatalf("%s did not update Git and Changes together exactly once", name)
		}
	}
	const path = "README.md"
	check("first save", func() { p.saveFile(path, "one") })
	check("next save", func() { p.saveFile(path, "two") })
	check("stage", func() { p.setFileStaged(path, true) })
	check("stash", func() { p.gitAction("stash") })
	check("restore", func() { p.gitAction("stash-pop") })
	check("unstage", func() { p.setFileStaged(path, false) })
	check("commit staged", func() { p.commitChanges("en", "staged") })
	check("discard file", func() {
		f := p.changeFiles()[0]
		p.discardFileMatching(f.Path, f.Revision, f.Staged)
	})
	check("discard all", func() { p.gitAction("discard") })
}

func TestInspectorCommitMessageValidation(t *testing.T) {
	p := testCheckoutPanels(t)
	width := ui.NewSignal(float32(760))
	var notifications int
	tt := newWorkbenchTester(t, func() {
		p.renderGitPanel("en", width, ui.NewSignal(true),
			func() { notifications++ }, func() { t.Fatal("unexpected navigation") })
	}, 760, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	check := func(message string, disabled bool) {
		t.Helper()
		tt.Frame()
		action, ok := tt.AccessByRole(ui.RoleButton, "Commit changes")
		if !ok || action.Disabled != disabled || tt.HasText("Enter a commit message first") != disabled || p.git.CommitMessage != message {
			t.Fatalf("draft %q, button present=%v disabled=%v, expected %q disabled=%v", p.git.CommitMessage, ok, action.Disabled, message, disabled)
		}
	}
	check("", true)
	input, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing commit message field")
	}
	tt.ClickAt(input.Bounds.Center())
	tt.Type("   ")
	check("   ", true)
	width.Set(820)
	tt.Frame()
	tt.Type("test")
	check("   test", false)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	check("", true)
	tt.Key(ui.Cmd, ui.KeyZ)
	check("   test", false)
	if !tt.Focused("Commit message") || notifications != 0 {
		t.Fatal("draft editing lost focus or notified the workspace")
	}
	if err := tt.Click("Commit changes"); err != nil {
		t.Fatal(err)
	}
	check("", true)
	if notifications != 1 || p.worktree.gitCommitSeq != 1 || p.worktree.commits("en")[0].Subject != "test" {
		t.Fatal("manual commit must publish one trimmed subject")
	}
}

func TestSidebarCommitClearsMountedGitDraft(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)
	s.nav.init("en")
	s.selectPanels(s.resolveActiveB1View())
	p := s.panels()
	tt := newWorkbenchTester(t, func() {
		p.renderGitPanel("en", ui.NewSignal(float32(760)), ui.NewSignal(true),
			s.workspaceChanged, func() { t.Fatal("unexpected navigation") })
	}, 760, 800, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	field := func() ui.AccessInfo {
		t.Helper()
		input, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
		if !ok {
			t.Fatal("missing commit message field")
		}
		return input
	}
	tt.ClickAt(field().Bounds.Center())
	tt.Type("earlier draft")
	tt.Frame()
	if p.git.CommitMessage != "earlier draft" {
		t.Fatal("draft was not published")
	}
	s.commitWorktree("en", p.location.parent)
	tt.Frame()
	if len(p.changeFiles()) != 0 || p.git.CommitMessage != "" {
		t.Fatal("sidebar commit left pending changes or a draft")
	}
	p.saveFile("README.md", "another change")
	tt.Frame()
	action, ok := tt.AccessByRole(ui.RoleButton, "Commit changes")
	if text := field().Value; text != "" || !ok || !action.Disabled || !tt.HasText("Enter a commit message first") {
		t.Fatalf("new changes recovered a stale commit draft %q or enabled an empty commit", text)
	}
	tt.ClickAt(field().Bounds.Center())
	tt.Type("new subject")
	tt.Frame()
	if err := tt.Click("Commit changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(p.changeFiles()) != 0 || p.gitData("en").Commits[0].Subject != "new subject" {
		t.Fatal("the next commit was not submitted with its own message")
	}
}

func TestInspectorDiscardGestureAndKeyboard(t *testing.T) {
	p := testCheckoutPanels(t)
	var ask func(string)
	var notifications int
	disabled := ui.NewSignal(false)
	tt := newWorkbenchTester(t, func() {
		ui.Column().Style(style.Size(style.Fill)).Disabled(disabled).Children(func() {
			ask = p.discardFileDialog("en", func() bool { return true }, func() { notifications++ })
		})
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	path := p.changeFiles()[0].Path
	ask(path)
	tt.Frame()
	cancel, ok := tt.Find("Cancel")
	if !ok {
		t.Fatal("missing cancel action")
	}
	confirm, ok := tt.Find("Discard changes")
	if !ok {
		t.Fatal("missing confirm action")
	}
	for _, secondary := range []int{1, 2} {
		tt.Press(cancel.Center(), 0)
		tt.PressButton(confirm.Center(), secondary, 1)
		tt.Release(confirm.Center())
		tt.ReleaseButton(confirm.Center(), secondary)
		if notifications != 0 || len(p.changeFiles()) != 4 || !tt.HasText("Discard file changes?") {
			t.Fatalf("button %d stole confirmation", secondary)
		}
	}
	tt.Press(confirm.Center(), 0)
	disabled.Set(true)
	tt.Release(confirm.Center())
	if notifications != 0 || len(p.changeFiles()) != 4 {
		t.Fatal("disabled owner accepted confirmation")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Discard file changes?") || notifications != 0 {
		t.Fatal("escape must cancel")
	}

	// Disabling the originating Changes panel while Confirm is pressed must
	// invalidate the open cross-tree dialog even after re-enabling before release.
	ask(path)
	tt.Frame()
	confirm, ok = tt.Find("Discard changes")
	if !ok {
		t.Fatal("missing confirm action after reopen")
	}
	tt.Press(confirm.Center(), 0)
	disabled.Set(true)
	tt.Frame()
	disabled.Set(false)
	tt.Frame()
	tt.Release(confirm.Center())
	tt.Frame()
	if notifications != 0 || len(p.changeFiles()) != 4 || tt.HasText("Discard file changes?") {
		t.Fatalf("disable/re-enable cycle confirmed stale discard: notifications=%d len=%d open=%v", notifications, len(p.changeFiles()), tt.HasText("Discard file changes?"))
	}

	ask(path)
	tt.Frame()
	if err := tt.Focus("Discard changes"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if notifications != 1 || len(p.changeFiles()) != 3 || p.changeFiles()[0].Path == path {
		t.Fatalf("confirmation notifications=%d, remaining=%d", notifications, len(p.changeFiles()))
	}
}

func TestInspectorFileInputAndFeedback(t *testing.T) {
	p := testCheckoutPanels(t)

	const path = "internal/review/view.go"
	p.openFile(path)
	p.filesPrefs.AutoSave = true
	var edits int
	show := ui.NewSignal(true)
	tt := newWorkbenchTester(t, func() {
		ui.Show(show, func() {
			var data *ui.Signal[*threadpanel.FilesData]
			ui.Watch(p.filesRev.Get, func(_, _ uint64) {
				next := new(p.filesData("en"))
				if data == nil {
					data = ui.NewSignal(next)
				} else {
					data.Set(next)
				}
			})
			panelBody("files", 760, func(_ ui.Reader[float32]) {
				threadpanel.FilesPanel(&p.filesPanel, data, threadpanel.FilesOptions{
					Prefs: &p.filesPrefs, OnChange: func(string, string) { edits++ }, OnSave: p.saveFile,
				}).Style(style.Grow(1), style.MinHeight(0))
				panelFeedback("feedback", "en", p.filesFeedback)
			})
		})
	}, 760, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("Search files"); err != nil {
		t.Fatal(err)
	}
	tt.Type("view")
	p.filesFeedback.Set("Copied")
	tt.Frame()
	tt.Type(".go")
	if p.filesPanel.Tree.Query != "view.go" || !tt.HasText("Copied") {
		t.Fatalf("search lost focus during feedback, query=%q", p.filesPanel.Tree.Query)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := tt.TextInputState().Text; got != "view" {
		t.Fatalf("search undo yielded %q, want view", got)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	clickWorkspaceFileEditor(t, tt, path)
	buf := p.filesPanel.Code.Buffer
	content := buf.String()
	tt.Compose("wen", 3)
	tt.Advance(time.Second)
	if edits != 0 || p.files[path].content != content || p.files[path].revision != 1 {
		t.Fatalf("preedit reached host: edits=%d, revision=%d", edits, p.files[path].revision)
	}
	tt.Type("文")
	p.filesFeedback.Set("")
	tt.Frame()
	if edits == 0 || p.filesPanel.Code.Buffer != buf || !buf.CanUndo() || buf.String() == content {
		t.Fatal("feedback reset the edited buffer")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if buf.String() != content {
		t.Fatal("undo failed after feedback")
	}
	tt.Type("draft")
	show.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if p.files[path].revision != 1 || tt.Timers() != 0 {
		t.Fatalf("retired editor saved or leaked timers: revision=%d timers=%d", p.files[path].revision, tt.Timers())
	}
}

func TestInspectorFileSwitchAndExternalSave(t *testing.T) {
	p := testCheckoutPanels(t)

	const first, second = "internal/review/view.go", "internal/review/state/store.go"
	p.openFile(first)
	p.filesPrefs.AutoSave = true
	tt := newWorkbenchTester(t, func() {
		var data *ui.Signal[*threadpanel.FilesData]
		ui.Watch(p.filesRev.Get, func(_, _ uint64) {
			next := new(p.filesData("en"))
			if data == nil {
				data = ui.NewSignal(next)
			} else {
				data.Set(next)
			}
		})
		threadpanel.FilesPanel(&p.filesPanel, data, threadpanel.FilesOptions{
			Width: 760, Prefs: &p.filesPrefs, OnSave: p.saveFile,
		})
	}, 760, 720, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	clickWorkspaceFileEditor(t, tt, first)
	tt.Type("draft")
	draft := p.filesPanel.Code.Buffer.String()
	p.openFile(second)
	p.filesPanel.Refresh()
	tt.Frame()
	if p.files[first].revision != 2 || p.files[first].content != draft || p.filesPanel.Code.Buffer.String() != p.files[second].content {
		t.Fatal("switching away must save the first file exactly once and load the second")
	}
	clickWorkspaceFileEditor(t, tt, second)
	tt.Type("obsolete")
	const replacement = "package state\n"
	p.saveFile(second, replacement)
	tt.Frame()
	tt.Advance(time.Second)
	if p.files[second].revision != 2 || p.files[second].content != replacement || p.filesPanel.Code.Buffer.String() != replacement {
		t.Fatal("pending save overwrote an external revision")
	}
	p.openFile(first)
	p.filesPanel.Refresh()
	tt.Frame()
	if p.filesPanel.Code.Buffer.String() != draft || p.files[first].revision != 2 {
		t.Fatal("returning to the first file lost the saved draft")
	}
}
