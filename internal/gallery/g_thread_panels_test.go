package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/changespanel"
	"github.com/mira-lake/mila-ui/x/filepanel"
	"github.com/mira-lake/mila-ui/x/session"
)

// Mount the actual settings, preview and feedback with a live source reader.
// Changing a setting must not rebuild the containing document.
func threadInfoStageTester(t *testing.T, detail documentDetail) (*ui.Tester, func() string) {
	t.Helper()
	stage := detail.Stages[0]
	builds := 0
	var source *ui.Memo[string]
	tt := newGalleryTester(t, func() {
		builds++
		source = ui.NewMemo(detail.resolveCode)
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			stage.Preview(940)
			stage.Settings()
			stage.Feedback()
		})
	}, 980, 1140, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Frame()
	initial := builds
	t.Cleanup(func() {
		if builds != initial {
			t.Errorf("document rebuilt %d times during interaction", builds-initial)
		}
	})
	return tt, func() string { return source.Peek() }
}

func TestThreadInfoStageOverviewRequests(t *testing.T) {
	var m threadInfoModel
	detail := m.detail("en")
	tt, source := threadInfoStageTester(t, detail)
	if detail.BuildCode != nil || source() != compiledExample("ThreadPanel-01") {
		t.Fatalf("ThreadPanel-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "Narrow panel")
	if !m.Narrow.Peek() || source() != compiledExample("ThreadPanel-01") {
		t.Fatal("narrow setting did not update model or drifted static example")
	}
	mustClick(t, tt, "Show related sections")
	if !tt.HasText("Forks") || !m.Extras.Peek() {
		t.Fatal("overview did not publish related sections")
	}
	title := threadInfoText("en", "ChildKeyboard")
	mustClick(t, tt, title)
	if m.CollaborationRequested != "keyboard" || m.CurrentID != "" || !tt.HasText("Session navigation request: "+title) {
		t.Fatalf("request not reflected independently of current session: %q, %q", m.CollaborationRequested, m.CurrentID)
	}
}

func TestThreadInfoStageGitActions(t *testing.T) {
	var m threadInfoGitModel
	detail := m.detail("en")
	tt, source := threadInfoStageTester(t, detail)
	before := source()
	if detail.BuildCode != nil || before != compiledExample("ThreadPanel-02") ||
		!strings.Contains(before, "ValidateCommitMessage:") || !strings.Contains(before, threadInfoText("en", "GitDisabledHint")) {
		t.Fatal("commit validation missing from compiled example")
	}
	mustClick(t, tt, "Ahead")
	if !tt.HasText("Push branch") || source() != before {
		t.Fatalf("stage did not update or static example drifted: %v", tt.Texts())
	}
	mustClick(t, tt, "Push branch")
	if !tt.HasText("Git action: push") {
		t.Fatal("primary action receipt missing")
	}
	mustClick(t, tt, "Uncommitted")
	mustClick(t, tt, "AI Generate")
	generated := threadInfoText("en", "GitGeneratedMessage")
	if m.State.CommitMessage != generated || !tt.HasText("Git action: generate-message") {
		t.Fatal("missing generated draft")
	}
	mustClick(t, tt, "Commit")
	if m.State.CommitMessage != "" || !tt.HasText("Git action: commit: "+generated) || !tt.HasText("Enter a commit message first") {
		t.Fatal("commit did not clear the draft and reset validation")
	}
}

func TestThreadInfoStageGitTypedCommit(t *testing.T) {
	var m threadInfoGitModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing commit editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Compose("ni", 2)
	btn, ok := tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || !btn.Disabled || m.State.CommitMessage != "" {
		t.Fatal("composition enabled an empty commit")
	}
	tt.Type("你")
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || btn.Disabled || m.State.CommitMessage != "你" || !tt.Focused("Commit message") {
		t.Fatalf("committed text %q, disabled=%t, focused=%t", m.State.CommitMessage, btn.Disabled, tt.Focused("Commit message"))
	}
	tt.Type("好")
	mustClick(t, tt, "Commit")
	if !tt.HasText("Git action: commit: 你好") {
		t.Fatal("commit did not receive the typed message")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("  ")
	btn, ok = tt.AccessByRole(ui.RoleButton, "Commit")
	if !ok || !btn.Disabled || m.State.CommitMessage != "  " || !tt.HasText("Enter a commit message first") {
		t.Fatal("whitespace alone did not keep the primary action disabled")
	}
}

func TestThreadInfoStageGitRetainsPrivateDraft(t *testing.T) {
	var m threadInfoGitModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message")
	if !ok {
		t.Fatal("missing commit editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Type("draft")
	for _, action := range []struct{ scenario, label, id string }{
		{"Ahead", "Push branch", "push"},
		{"Behind", "Pull", "pull"},
	} {
		mustClick(t, tt, action.scenario)
		mustClick(t, tt, action.label)
		if !slices.Contains(tt.Texts(), "Git action: "+action.id) || m.Feedback.Peek() != action.id {
			t.Errorf("unexpected %s receipt %q", action.id, m.Feedback.Peek())
		}
		mustClick(t, tt, "Uncommitted")
		if field, ok := tt.AccessByRole(ui.RoleTextField, "Commit message"); !ok || field.Value != "draft" || m.State.CommitMessage != "draft" {
			t.Fatalf("lost the commit draft after %s: %q", action.id, field.Value)
		}
	}
}

func TestThreadInfoStageArtifactRevision(t *testing.T) {
	var m threadInfoArtifactsModel
	detail := m.detail("en")
	tt, source := threadInfoStageTester(t, detail)
	if detail.BuildCode != nil || source() != compiledExample("ThreadPanel-03") {
		t.Fatalf("ThreadPanel-03 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "Wide split layout")
	if !m.Wide.Peek() || !tt.HasText("Review Markers v2") || source() != compiledExample("ThreadPanel-03") {
		t.Fatalf("missing wide detail: %v", tt.Texts())
	}
	mustClick(t, tt, "Version")
	mustClick(t, tt, "v1")
	if !tt.HasText("Viewing v1 of 2") || !tt.HasText("Artifact action: specification -> v1") {
		t.Fatalf("older revision missing: %v", tt.Texts())
	}
	mustClick(t, tt, "Latest")
	if !tt.HasText("Artifact action: specification -> v2") || tt.HasText("Viewing v1 of 2") {
		t.Fatal("latest revision did not replace the selection")
	}
}

func TestThreadInfoStageCollaboration(t *testing.T) {
	var m threadInfoCollaborationModel
	detail := m.detail("en")
	tt, source := threadInfoStageTester(t, detail)
	before := source()
	if detail.BuildCode != nil || before != compiledExample("ThreadPanel-04") {
		t.Fatalf("ThreadPanel-04 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "Simulate collapsed waiting approval")
	if source() != before || *m.State.Expanded["wt-files"] || !tt.HasText("Clear waiting simulation") || !tt.HasText(fmt.Sprintf(threadInfoText("en", "CollabFeedback"), threadInfoText("en", "CollabFeedbackSimulated"))) {
		t.Fatal("simulation did not collapse the group or publish its receipt")
	}
	mustClick(t, tt, "Reset sample")
	if source() != before || !*m.State.Expanded["wt-files"] || tt.HasText("Reset sample") {
		t.Fatal("reset left a simulated state")
	}
	if err := tt.Hover("files-and-tabs"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "Unsubscribe: files-and-tabs")
	if m.Subscriptions["wt-files"] != session.CollabSubscriptionUnwatched || !tt.HasExactText("Collaboration action: unwatched files-and-tabs") {
		t.Fatal("subscription did not reach the host")
	}
	mustClick(t, tt, "Reset sample")
	if len(m.Subscriptions) != 0 || tt.HasText("Reset sample") {
		t.Fatal("reset retained a subscription override")
	}
}

func TestThreadInfoStageChangesAndDiscard(t *testing.T) {
	var m threadInfoChangesModel
	tt, source := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[changespanel.ScopeUncommitted]
	file := worktree.files[0]
	before := source()
	threadInfoClick(t, tt, "Mark as viewed: "+file.Path)
	if !m.State.IsViewed(file.Path, file.Revision) {
		t.Fatal("viewed intent lost its file")
	}
	mustClick(t, tt, "Simulate file edit (bump revision)")
	if m.State.IsViewed(file.Path, worktree.files[0].Revision) || source() != before || !tt.HasText("Changes action: revision -> rev-2") {
		t.Fatal("revision did not invalidate the marker")
	}
	open := func() {
		t.Helper()
		if err := tt.Hover(file.Path); err != nil {
			t.Fatal(err)
		}
		threadInfoClick(t, tt, "File actions: "+file.Path)
		mustClick(t, tt, "Revert file")
		if !tt.HasText(fmt.Sprintf(threadInfoText("en", "ChangesDiscardDesc"), file.Path)) {
			t.Fatal("confirmation lost its file")
		}
	}
	open()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if len(worktree.files) != 6 || tt.HasText("Discard file changes?") {
		t.Fatal("escape did not cancel discard")
	}
	open()
	m.bumpRevision()
	tt.Frame()
	mustClick(t, tt, "Discard changes")
	tt.Advance(time.Second)
	if len(worktree.files) != 6 {
		t.Fatal("confirmed a replacement revision")
	}
	open()
	mustClick(t, tt, "Discard changes")
	tt.Advance(time.Second)
	if _, exists := tt.AccessByRole(ui.RoleButton, file.Path); len(worktree.files) != 5 || m.State.SelectedPath == file.Path || exists || !tt.HasText("Changes action: discarded "+file.Path) {
		t.Fatal("confirmation did not update selection and file list")
	}
}

func TestThreadInfoStageFilesInputAndReadOnly(t *testing.T) {
	var m threadInfoFilesModel
	tt, source := threadInfoStageTester(t, m.detail("en"))
	before := source()
	path := "internal/review/view.go"
	mustClick(t, tt, "view.go")
	tt.Frame()
	if m.ActivePath != path || m.State.Code.Buffer == nil {
		t.Fatalf("wrong document %q", m.ActivePath)
	}
	editor, ok := tt.AccessByRole(ui.RoleTextField, path)
	if !ok {
		t.Fatalf("missing code editor: %v", tt.Texts())
	}
	tt.ClickAt(editor.Bounds.Center())
	tt.Compose("pin", 3)
	rec := m.files[path]
	if rec.draft != nil {
		t.Fatal("composition leaked into host draft")
	}
	buf := m.State.Code.Buffer
	tt.Type("拼")
	tt.Type("写")
	if rec.draft == nil || !strings.Contains(*rec.draft, "拼写") || m.State.Code.Buffer != buf || !tt.Focused(path) {
		t.Fatal("editing reloaded the buffer or dropped typed text")
	}
	mustClick(t, tt, "Save")
	if rec.revision != 2 || !strings.Contains(rec.content, "拼写") || !tt.HasText("Files action: saved "+path+" (r2)") {
		t.Fatal("save did not publish the new revision")
	}
	if m.State.Code.Buffer != buf || buf.Modified() || !buf.CanUndo() || m.document.Revision != "r2" || m.document.Draft != nil {
		t.Fatal("save did not confirm the active buffer and preserve undo")
	}
	for _, size := range []struct{ available, frame float32 }{{514, 490}, {980, 760}} {
		tt.Resize(size.available, 1140)
		tt.Frame()
		panel, ok := tt.AccessByRole(ui.RoleGroup, "Files")
		if !ok || panel.Bounds.W != size.frame-2*theme.BorderWidthBase || m.ActivePath != path {
			t.Fatalf("resizing to %v left the file panel at %v with document %q", size.available, panel.Bounds.W, m.ActivePath)
		}
		if strings.Contains(source(), "Width: 760") {
			t.Fatalf("copied source overrides the measured width %v", size.frame)
		}
	}
	mustClick(t, tt, "Read-only")
	if !m.State.Code.ReadOnly || source() != before {
		t.Fatal("read-only setting not reflected or static example drifted")
	}
	tt.ClickAt(editor.Bounds.Center())
	tt.Type("blocked")
	tt.Key(ui.Ctrl, ui.KeyS)
	if rec.revision != 2 || strings.Contains(m.State.Code.Buffer.String(), "blocked") || rec.draft != nil {
		t.Fatal("read-only edit reached the file")
	}
	mustClick(t, tt, "Narrow 380")
	if m.WidthMode.Peek() != "narrow" || m.ActivePath != path {
		t.Fatal("width switch lost the document")
	}
}

func TestThreadInfoStageReviewNoteIdentity(t *testing.T) {
	var m threadInfoChangesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[changespanel.ScopeUncommitted]
	path := worktree.files[0].Path
	mustClick(t, tt, path)
	tt.Frame()
	selectLine := func() {
		t.Helper()
		line, ok := tt.AccessNamed("func MarkViewed(path string) bool {")
		if !ok || line.Bounds.H <= 0 {
			t.Fatalf("missing deleted line: %v", tt.Texts())
		}
		tt.MoveTo(line.Bounds.Center())
		tt.ClickAt(ui.Point{X: line.Bounds.X - 12, Y: line.Bounds.Center().Y})
		tt.Frame()
		if !tt.HasText("old L3") {
			t.Fatalf("old line not selected: %v", tt.Texts())
		}
	}
	selectLine()
	mustClick(t, tt, "Attach to chat")
	if !tt.HasText("Changes action: attach " + path + ":L3-L3") {
		t.Fatal("attachment lost the original line range")
	}
	selectLine()
	mustClick(t, tt, "Add note")
	tt.Frame()
	tt.Compose("ping", 4)
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(worktree.notes) != 0 {
		t.Fatal("composition was queued as a note")
	}
	tt.Type("评注")
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	notes := worktree.notes
	if len(notes) != 1 || notes[0].Path != path || notes[0].Staged == nil || !*notes[0].Staged || !notes[0].OldSide || notes[0].Line != 3 || notes[0].Body != "评注" || !tt.HasText("Review notes (1)") {
		t.Fatalf("missing staged note: %+v, %v", notes, tt.Texts())
	}
	m.Scope.Set(string(changespanel.ScopeBranch))
	tt.Frame()
	if tt.HasText("Review notes (1)") {
		t.Fatal("note appeared in a different comparison scope")
	}
	m.Scope.Set(string(changespanel.ScopeUncommitted))
	tt.Frame()
	mustClick(t, tt, "Send to chat (1)")
	if tt.HasText("Review notes (1)") || !tt.HasText("Changes action: sent 1 notes") {
		t.Fatal("sending the queue did not update the review tray")
	}
}

func TestThreadInfoStageFileSwitchAndHiddenSave(t *testing.T) {
	var m threadInfoFilesModel
	m.Prefs.AutoSave = true
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	path := "internal/review/view.go"
	mustClick(t, tt, "view.go")
	tt.Frame()
	edit := func(text string) {
		t.Helper()
		field, ok := tt.AccessByRole(ui.RoleTextField, path)
		if !ok {
			t.Fatal("code editor missing")
		}
		tt.ClickAt(field.Bounds.Center())
		tt.Type(text)
		if m.files[path].draft == nil || !strings.Contains(*m.files[path].draft, text) {
			t.Fatal("edit was not retained by its owner")
		}
	}
	edit("flush")
	mustClick(t, tt, "matrix.md")
	tt.Frame()
	if m.ActivePath != "docs/matrix.md" || !strings.Contains(m.files[path].content, "flush") || m.files[path].revision != 2 || m.files[m.ActivePath].revision != 1 {
		t.Fatal("switch did not flush the original file alone")
	}
	m.selectFile(path)
	tt.Frame()
	edit("cancel")
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden file panel kept %d timers", tt.Timers())
	}
	tt.Advance(2 * time.Second)
	if m.files[path].revision != 2 {
		t.Fatal("hidden panel saved an abandoned revision")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if !strings.Contains(m.State.Code.Buffer.String(), "cancel") {
		t.Fatal("showing the panel discarded the draft")
	}
}

func TestThreadInfoStageFilesUndoMarkedAndSave(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	const path = "internal/review/view.go"
	mustClick(t, tt, "view.go")
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, path)
	if !ok {
		t.Fatal("missing source editor")
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("saved")
	tt.Compose("u6587", 5)
	undo, ok := tt.AccessByRole(ui.RoleButton, "Undo")
	if !ok || undo.Disabled {
		t.Fatal("missing undo action")
	}
	tt.MoveTo(undo.Bounds.Center())
	tt.ClickAt(undo.Bounds.Center())
	if !tt.Focused(path) || m.State.Code.Buffer.String() != "saved" {
		t.Fatal("undo did not restore the focused draft")
	}
	tt.Type("!")
	// Save with the pointer over a warm toolbar tooltip. The file tree
	// updates its change indicators while the header actions move.
	tt.MoveTo(undo.Bounds.Center())
	tt.Advance(time.Second)
	redo, ok := tt.AccessByRole(ui.RoleButton, "Redo")
	if !ok {
		t.Fatal("missing redo action")
	}
	tt.MoveTo(redo.Bounds.Center())
	tt.Advance(time.Second)
	tt.Key(ui.Cmd, ui.KeyS)
	tt.Frame()
	rec := m.files[path]
	if rec.content != "saved!" || rec.revision != 2 || rec.draft != nil || !tt.Focused(path) {
		t.Fatalf("save after undo: %q rev %d draft %v focused %v", rec.content, rec.revision, rec.draft != nil, tt.Focused(path))
	}
}

func threadInfoEditSource(t *testing.T, tt *ui.Tester, path, text string) {
	t.Helper()
	field, ok := tt.AccessByRole(ui.RoleTextField, path)
	if !ok {
		t.Fatalf("missing editor for %s", path)
	}
	tt.ClickAt(field.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	if text == "" {
		tt.Key(0, ui.KeyBackspace)
	} else {
		tt.Type(text)
	}
}

func threadInfoReturnToTab(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	mustClick(t, tt, "matrix.md")
	tab, ok := tt.AccessByRole(ui.RoleTab, name)
	if !ok {
		t.Fatalf("missing tab for %s", name)
	}
	tt.ClickAt(tab.Bounds.Center())
	tt.Frame()
}

func TestThreadInfoStageFilesManualDraft(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"README.md", "README.md"},
		{"view.go", "internal/review/view.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m threadInfoFilesModel
			tt, _ := threadInfoStageTester(t, m.detail("en"))
			md := tc.name == "README.md"
			if md {
				mustClick(t, tt, "Source")
			} else {
				mustClick(t, tt, tc.name)
			}
			rec := m.files[tc.path]
			saved := rec.content
			const draft = "Working copy"
			threadInfoEditSource(t, tt, tc.path, draft)
			if rec.draft == nil || *rec.draft != draft || rec.content != saved || rec.revision != 1 {
				t.Fatal("edit was not recorded as a separate draft")
			}
			threadInfoReturnToTab(t, tt, tc.name)
			if m.ActivePath != tc.path || rec.content != saved || rec.revision != 1 {
				t.Fatal("switching tabs saved or replaced the draft")
			}
			if m.document.Content != saved || m.document.Revision != "r1" || m.document.Draft == nil || *m.document.Draft != draft {
				t.Fatal("draft replaced the saved baseline")
			}
			if md {
				if !m.State.Markdown.Dirty() || m.State.Markdown.Markdown() != draft {
					t.Errorf("restored Markdown = %q, dirty = %t", m.State.Markdown.Markdown(), m.State.Markdown.Dirty())
				}
			} else if buf := m.State.Code.Buffer; !buf.Modified() || buf.String() != draft {
				t.Errorf("restored code = %q, dirty = %t", buf.String(), buf.Modified())
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); !ok {
				t.Error("restored draft has no save button")
			}
			if md {
				field, ok := tt.AccessByRole(ui.RoleTextField, tc.path)
				if !ok {
					t.Fatal("missing Markdown source")
				}
				tt.ClickAt(field.Bounds.Center())
				tt.Key(ui.Cmd, ui.KeyS)
			} else {
				mustClick(t, tt, "Save")
			}
			if rec.content != draft || rec.revision != 2 || rec.draft != nil || m.document.Revision != "r2" || m.document.Content != draft || m.document.Draft != nil {
				t.Fatalf("save failed, revision = %q", m.document.Revision)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok {
				t.Fatal("confirmed revision still marked dirty")
			}
		})
	}
}

func TestThreadInfoStageFilesTreeTracksDraft(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	mustClick(t, tt, "Source")
	const path = "README.md"
	buf := m.State.Markdown.SourceState().Buffer
	doc := m.document
	if !tt.HasText("Changed (2)") {
		t.Fatal("initial file count missing")
	}
	threadInfoEditSource(t, tt, path, "Working copy")
	if !tt.HasText("Changed (3)") || !m.tree[0].Modified {
		t.Error("first edit did not update the tree")
	}
	if !tt.Focused(path) || m.State.Markdown.SourceState().Buffer != buf || m.document != doc {
		t.Fatal("tree update replaced the active document or its input")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if !tt.HasText("Changed (2)") || m.tree[0].Modified || m.files[path].draft != nil || !tt.Focused(path) || m.State.Markdown.SourceState().Buffer != buf {
		t.Fatal("undo did not restore the file count and editor")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	// Switching to another file retains the unsaved draft and tree marker without prompting.
	mustClick(t, tt, "matrix.md")
	if m.ActivePath != "docs/matrix.md" || !tt.HasText("Changed (3)") || !m.tree[0].Modified {
		t.Fatal("switching tabs lost the unsaved tree marker")
	}
	if _, open := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); open {
		t.Fatal("switching tabs unexpectedly opened close confirmation")
	}
	mustClick(t, tt, path)
	if !m.State.Markdown.Dirty() || m.State.Markdown.Markdown() != "Working copy" {
		t.Fatal("returning from another tab lost the draft")
	}
	// Closing the dirty last view asks for confirmation instead of silently discarding or hiding the draft.
	tt.Key(ui.Cmd, ui.KeyW)
	if _, open := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !open {
		t.Fatal("closing unsaved file did not prompt")
	}
	mustClick(t, tt, "Cancel")
	if m.ActivePath != path || !tt.HasText("Changed (3)") || !m.tree[0].Modified {
		t.Fatal("canceling close lost the active dirty tab or tree marker")
	}
}

func TestThreadInfoStageRichDraft(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	const path = "README.md"
	field, ok := tt.AccessByRole(ui.RoleTextField, path)
	if !ok {
		t.Fatal("missing rich Markdown editor")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + 24, Y: field.Bounds.Y + 20})
	tt.Type("Review ")
	tt.Type("draft ")
	rec := m.files[path]
	if rec.draft == nil || !strings.Contains(*rec.draft, "Review draft ") || !tt.Focused(path) {
		t.Fatal("editing the rich draft lost focus or text")
	}
	draft := *rec.draft
	threadInfoReturnToTab(t, tt, path)
	if !m.State.Markdown.Dirty() || m.State.Markdown.Markdown() != draft || m.document.Content != rec.content || m.document.Revision != "r1" {
		t.Fatal("rich draft or saved baseline lost after tab switch")
	}
	mustClick(t, tt, "Save")
	if rec.content != draft || rec.revision != 2 || rec.draft != nil || m.State.Markdown.Dirty() {
		t.Fatal("save did not acknowledge the restored rich draft")
	}
}

func threadInfoFileActions(t *testing.T, tt *ui.Tester, path string) {
	t.Helper()
	row, ok := tt.AccessByRole(ui.RoleButton, path)
	if !ok {
		t.Fatalf("missing header for %s", path)
	}
	tt.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W - 8, Y: row.Bounds.Center().Y})
	threadInfoClick(t, tt, "File actions: "+path)
}

func TestThreadInfoStageChangesIndexSelection(t *testing.T) {
	for _, action := range []string{"Unstage file", "Revert file"} {
		t.Run(action, func(t *testing.T) {
			var m threadInfoChangesModel
			m.init()
			worktree := m.changes[changespanel.ScopeUncommitted]
			m.State.SelectedPath = worktree.files[1].Path
			m.Wide.Set(true)
			tt, _ := threadInfoStageTester(t, m.detail("en"))
			file := worktree.files[0]
			name := "view.go · +14 −4"
			row, ok := tt.AccessByRole(ui.RoleTreeItem, name)
			if !ok {
				t.Fatal("staged file missing from the index")
			}
			tt.ClickAt(row.Bounds.Center())
			if m.Feedback.Peek() != "select "+file.Path || !m.State.IsExpanded(file.Path) {
				t.Fatalf("index selection did not reach the stream: feedback=%q expanded=%v", m.Feedback.Peek(), m.State.IsExpanded(file.Path))
			}
			if row, ok := tt.AccessByRole(ui.RoleTreeItem, name); !ok || !row.Selected {
				t.Fatal("index did not mark the selected staged file")
			}
			threadInfoFileActions(t, tt, file.Path)
			mustClick(t, tt, action)
			if action == "Revert file" {
				mustClick(t, tt, "Discard changes")
				if len(worktree.files) != 5 || worktree.files[0].Path != "internal/review/scope.go" {
					t.Fatal("revert did not remove the selected staged file")
				}
				file = worktree.files[0]
				name = "scope.go · +11 −0"
			} else if worktree.files[0].Staged || m.Feedback.Peek() != "unstage "+file.Path {
				t.Fatal("unstage did not move the selected file")
			}
			row, ok = tt.AccessByRole(ui.RoleTreeItem, name)
			if !ok || !row.Selected || m.State.SelectedPath != file.Path {
				t.Fatalf("after %s, path %q, row %q present=%v selected=%v", action, m.State.SelectedPath, name, ok, row.Selected)
			}
			mustClick(t, tt, "List view")
			name, _, _ = strings.Cut(name, " · ")
			if item, ok := tt.AccessByRole(ui.RoleListItem, name); !ok || !item.Selected {
				t.Fatalf("list lost the selected file %s after %s", name, action)
			}
		})
	}
}

func TestThreadInfoStageFilesEmptySource(t *testing.T) {
	for _, tc := range []struct{ name, path, content string }{
		{"diagram.svg", "assets/diagram.svg", galleryFilesSampleSVG},
		{"summary.html", "preview/summary.html", galleryFilesSampleHTML},
	} {
		for _, save := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/save=%t", tc.name, save), func(t *testing.T) {
				var m threadInfoFilesModel
				tt, _ := threadInfoStageTester(t, m.detail("en"))
				mustClick(t, tt, tc.name)
				mustClick(t, tt, "Source")
				threadInfoEditSource(t, tt, tc.path, "")
				rec := m.files[tc.path]
				if rec.draft == nil || *rec.draft != "" {
					t.Fatal("empty edit was lost")
				}
				if save {
					mustClick(t, tt, "Save")
					if rec.content != "" || rec.revision != 2 || rec.draft != nil {
						t.Fatal("empty source was not saved")
					}
				}
				threadInfoReturnToTab(t, tt, tc.name)
				if _, ok := tt.AccessByRole(ui.RoleTextField, tc.path); !ok || m.State.Code.Buffer.String() != "" {
					t.Fatal("empty source lost the editor")
				}
				if !save && (m.document.Draft == nil || *m.document.Draft != "" || !m.State.Code.Buffer.Modified() || m.document.Content != tc.content || m.document.Revision != "r1") {
					t.Fatal("empty draft replaced the saved source")
				}
				threadInfoEditSource(t, tt, tc.path, tc.content+"\n")
				mustClick(t, tt, "Save")
				mustClick(t, tt, "Preview")
				preview := tt.HasText(threadInfoText("en", "FilesPreviewHeading"))
				if rec.kind == filepanel.KindImage {
					preview = rec.image != nil && tt.HasText(rec.imageCaption)
				}
				if rec.content != tc.content+"\n" || !preview {
					t.Fatal("nonempty source did not restore the preview")
				}
			})
		}
	}
}

func TestThreadInfoStageFilesInvalidImage(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	mustClick(t, tt, "diagram.svg")
	mustClick(t, tt, "Source")
	threadInfoEditSource(t, tt, "assets/diagram.svg", "<foo/>")
	mustClick(t, tt, "Save")
	mustClick(t, tt, "Preview")
	if !tt.HasText("Image preview unavailable") || m.document.Image != nil || tt.HasText("Responsive panel layout diagram") {
		t.Fatal("invalid source displayed the previous revision")
	}
}

func TestThreadInfoStageFilesUnsavedCloseSingleAndClean(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))

	// Clean files (including workspace-modified docs/matrix.md with no unsaved draft) close directly.
	mustClick(t, tt, "matrix.md")
	mustClick(t, tt, "diagram.svg")
	mustClick(t, tt, "Close: diagram.svg")
	if tt.HasText("Save changes to") || stringContains(m.openFiles, "assets/diagram.svg") {
		t.Fatal("clean file triggered close confirmation or stayed open")
	}
	mustClick(t, tt, "Close: matrix.md")
	if tt.HasText("Save changes to") || stringContains(m.openFiles, "docs/matrix.md") || !m.files["docs/matrix.md"].modified {
		t.Fatal("clean modified file triggered confirmation or lost its workspace modified marker")
	}

	// Edit active internal/review/view.go (which starts with modified=true) and verify Cancel / Esc / Backdrop / Discard.
	const viewPath = "internal/review/view.go"
	viewOriginal := m.files[viewPath].content
	mustClick(t, tt, "view.go")
	threadInfoEditSource(t, tt, viewPath, "package review\n// unsaved draft\n")

	// Collapsing tree, toggling width, or switching tabs must never prompt.
	mustClick(t, tt, "Show or hide file tree")
	mustClick(t, tt, "Show or hide file tree")
	mustClick(t, tt, "Narrow 380")
	mustClick(t, tt, "Wide 760")
	if _, open := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); open {
		t.Fatal("tree toggle or layout switch opened close confirmation")
	}

	mustClick(t, tt, "Close: view.go")
	alert, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?")
	if !ok {
		t.Fatal("closing dirty view.go did not open AlertDialog")
	}
	if !tt.HasText(viewPath) {
		t.Fatal("AlertDialog did not show actual file path")
	}
	if !tt.Focused("Cancel") {
		t.Fatal("safe Cancel button did not receive initial focus")
	}
	cancelBtn, okC := tt.AccessByRole(ui.RoleButton, "Cancel")
	discardBtn, okD := tt.AccessByRole(ui.RoleButton, "Discard changes")
	saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save and close")
	if !okC || !okD || !okS || !(cancelBtn.Bounds.X < discardBtn.Bounds.X && discardBtn.Bounds.X < saveBtn.Bounds.X) {
		t.Fatalf("expected left-to-right order Cancel < Discard changes < Save and close, got cancel=%+v discard=%+v save=%+v",
			cancelBtn.Bounds, discardBtn.Bounds, saveBtn.Bounds)
	}
	// Backdrop press leaves AlertDialog open.
	tt.ClickAt(ui.Point{X: max(float32(2), alert.Bounds.X-10), Y: max(float32(2), alert.Bounds.Y-10)})
	if _, stillOpen := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !stillOpen {
		t.Fatal("backdrop press dismissed AlertDialog")
	}
	// Pressing Enter activates focused Cancel (never Discard).
	tt.Key(0, ui.KeyEnter)
	if _, stillOpen := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); stillOpen {
		t.Fatal("Enter on Cancel did not close AlertDialog")
	}
	if m.ActivePath != viewPath || m.files[viewPath].draft == nil {
		t.Fatal("Enter on Cancel closed or discarded the file")
	}

	// Live locale switch while dialog is open, then Escape cancels safely.
	mustClick(t, tt, "Close: view.go")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "保存对 view.go 的修改？"); !ok {
		t.Fatal("AlertDialog title did not localize to zh-Hans")
	}
	if !tt.HasText("取消") || !tt.HasText("放弃修改") || !tt.HasText("保存并关闭") || !tt.HasText(viewPath) {
		t.Fatal("AlertDialog actions or path missing in zh-Hans")
	}
	zhCancel, okZC := tt.AccessByRole(ui.RoleButton, "取消")
	zhDiscard, okZD := tt.AccessByRole(ui.RoleButton, "放弃修改")
	zhSave, okZS := tt.AccessByRole(ui.RoleButton, "保存并关闭")
	if !okZC || !okZD || !okZS || !(zhCancel.Bounds.X < zhDiscard.Bounds.X && zhDiscard.Bounds.X < zhSave.Bounds.X) {
		t.Fatalf("expected zh-Hans order 取消 < 放弃修改 < 保存并关闭, got cancel=%+v discard=%+v save=%+v",
			zhCancel.Bounds, zhDiscard.Bounds, zhSave.Bounds)
	}
	tt.Key(0, ui.KeyEscape)
	if _, stillOpen := tt.AccessByRole(ui.RoleAlertDialog, "保存对 view.go 的修改？"); stillOpen {
		t.Fatal("Escape did not dismiss AlertDialog")
	}
	if m.ActivePath != viewPath || m.files[viewPath].draft == nil {
		t.Fatal("Escape discarded or closed the file")
	}

	// Read-only disables Save and close without silently dropping the draft.
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "Read-only")
	mustClick(t, tt, "Close: view.go")
	if saveBtn, ok := tt.AccessByRole(ui.RoleButton, "Save and close"); !ok || !saveBtn.Disabled {
		t.Fatalf("expected Save and close disabled in read-only mode, got %+v", saveBtn)
	}
	mustClick(t, tt, "Cancel")
	mustClick(t, tt, "Read-only")

	// Discard restores original sample content AND preserves original modified=true marker.
	mustClick(t, tt, "Close: view.go")
	mustClick(t, tt, "Discard changes")
	if stringContains(m.openFiles, viewPath) || m.files[viewPath].draft != nil || m.files[viewPath].content != viewOriginal || !m.files[viewPath].modified {
		t.Fatalf("discard did not restore view.go cleanly: open=%v draft=%v modified=%v", m.openFiles, m.files[viewPath].draft != nil, m.files[viewPath].modified)
	}
	mustClick(t, tt, "view.go")
	if m.State.Code.Buffer.String() != viewOriginal || m.State.Code.Buffer.Modified() {
		t.Fatalf("reopened discarded view.go did not load clean original content: %q", m.State.Code.Buffer.String())
	}

	// Edit README.md (modified=false initially), switch to view.go so README.md is INACTIVE,
	// then test Save and close on inactive dirty tab.
	mustClick(t, tt, "README.md")
	mustClick(t, tt, "Source")
	const readmeSaved = "# Saved via dialog\n"
	threadInfoEditSource(t, tt, "README.md", readmeSaved)
	mustClick(t, tt, "view.go")
	if m.ActivePath != viewPath || m.files["README.md"].draft == nil {
		t.Fatal("README.md did not remain an inactive dirty tab")
	}
	mustClick(t, tt, "Close: README.md")
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok || !tt.HasText("README.md") {
		t.Fatal("closing inactive dirty README.md did not open AlertDialog")
	}
	mustClick(t, tt, "Save and close")
	rec := m.files["README.md"]
	if stringContains(m.openFiles, "README.md") || rec.draft != nil || rec.content != readmeSaved || rec.revision != 2 || !rec.modified {
		t.Fatalf("Save and close on inactive README.md failed: open=%v rev=%d draft=%v modified=%v", m.openFiles, rec.revision, rec.draft != nil, rec.modified)
	}
	if m.ActivePath != viewPath {
		t.Fatalf("closing inactive tab changed active file to %q", m.ActivePath)
	}
	mustClick(t, tt, "README.md")
	if m.State.Markdown.Dirty() || m.State.Markdown.Markdown() != readmeSaved {
		t.Fatalf("reopened saved README.md had dirty=%v text=%q", m.State.Markdown.Dirty(), m.State.Markdown.Markdown())
	}
}

func TestThreadInfoStageFilesUnsavedBatchCloseAndUnmount(t *testing.T) {
	openTabContextMenu := func(tt *ui.Tester, tabLabel string) {
		t.Helper()
		tab, ok := tt.AccessByRole(ui.RoleTab, tabLabel)
		if !ok {
			t.Fatalf("missing tab %q", tabLabel)
		}
		tt.RightClickAt(tab.Bounds.Center())
		tt.Frame()
	}

	t.Run("close-all-batch-cancel-and-discard", func(t *testing.T) {
		var m threadInfoFilesModel
		tt, _ := threadInfoStageTester(t, m.detail("en"))
		readmeOrig := m.files["README.md"].content
		viewOrig := m.files["internal/review/view.go"].content

		// Open 4 files: README.md (dirty), docs/matrix.md (clean, modified=true),
		// internal/review/view.go (dirty, modified=true), assets/diagram.svg (clean).
		mustClick(t, tt, "Source")
		threadInfoEditSource(t, tt, "README.md", "# Draft README\n")
		mustClick(t, tt, "matrix.md")
		mustClick(t, tt, "view.go")
		threadInfoEditSource(t, tt, "internal/review/view.go", "package review\n// draft\n")
		mustClick(t, tt, "diagram.svg")

		if len(m.openFiles) != 4 {
			t.Fatalf("expected 4 open tabs, got %v", m.openFiles)
		}

		openTabContextMenu(tt, "README.md")
		mustClick(t, tt, "Close All")
		alert, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to 2 files?")
		if !ok {
			t.Fatal("Close All did not open single consolidated AlertDialog for 2 dirty files")
		}
		dialogHasExactText := func(want string) bool {
			for _, n := range tt.AccessAll() {
				if n.Name == want && alert.Bounds.Contains(n.Bounds.Center()) {
					return true
				}
			}
			return false
		}
		if !dialogHasExactText("README.md") || !dialogHasExactText("internal/review/view.go") {
			t.Fatal("batch AlertDialog missed dirty file paths")
		}
		// Clean files must not be listed inside the unsaved list, and Cancel must keep ALL 4 tabs open.
		if dialogHasExactText("docs/matrix.md") || dialogHasExactText("assets/diagram.svg") {
			t.Fatal("batch AlertDialog listed clean files")
		}
		mustClick(t, tt, "Cancel")
		if len(m.openFiles) != 4 || m.files["README.md"].draft == nil || m.files["internal/review/view.go"].draft == nil {
			t.Fatalf("Cancel closed part of the batch or lost drafts: open=%v", m.openFiles)
		}

		// Close All -> Discard changes discards both drafts, preserves original modified flags, and closes all 4 tabs.
		openTabContextMenu(tt, "README.md")
		mustClick(t, tt, "Close All")
		mustClick(t, tt, "Discard changes")
		if len(m.openFiles) != 0 || m.ActivePath != "" {
			t.Fatalf("Discard changes did not close entire batch: open=%v active=%q", m.openFiles, m.ActivePath)
		}
		if m.files["README.md"].draft != nil || m.files["README.md"].content != readmeOrig || m.files["README.md"].modified {
			t.Fatal("README.md discard did not revert content or clean flag")
		}
		if m.files["internal/review/view.go"].draft != nil || m.files["internal/review/view.go"].content != viewOrig || !m.files["internal/review/view.go"].modified {
			t.Fatal("view.go discard did not revert content or preserve modified marker")
		}
		if !tt.HasText("Changed (2)") {
			t.Fatal("tree Changed count did not return to 2 after discarding both drafts")
		}
	})

	t.Run("close-others-and-close-right-save-and-close", func(t *testing.T) {
		var m threadInfoFilesModel
		tt, _ := threadInfoStageTester(t, m.detail("en"))

		mustClick(t, tt, "Source")
		threadInfoEditSource(t, tt, "README.md", "# Keep open draft\n")
		mustClick(t, tt, "view.go")
		const viewSaved = "package review\n// saved batch\n"
		threadInfoEditSource(t, tt, "internal/review/view.go", viewSaved)
		mustClick(t, tt, "diagram.svg")

		// Close to Right of README.md targets [view.go, diagram.svg]; only view.go is dirty.
		openTabContextMenu(tt, "README.md")
		mustClick(t, tt, "Close to Right")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !ok {
			t.Fatal("Close to Right with 1 dirty file did not prompt for view.go")
		}
		mustClick(t, tt, "Save and close")
		if !slices.Equal(m.openFiles, []string{"README.md"}) || m.ActivePath != "README.md" {
			t.Fatalf("Close to Right left unexpected tabs: open=%v active=%q", m.openFiles, m.ActivePath)
		}
		if m.files["internal/review/view.go"].content != viewSaved || m.files["internal/review/view.go"].draft != nil || m.files["internal/review/view.go"].revision != 2 {
			t.Fatal("Save and close did not save view.go")
		}
		if m.files["README.md"].draft == nil || *m.files["README.md"].draft != "# Keep open draft\n" {
			t.Fatal("Close to Right disturbed README.md draft")
		}

		// Open matrix.md (clean) and view.go (dirty again), then Close Others from diagram.svg.
		mustClick(t, tt, "diagram.svg")
		mustClick(t, tt, "matrix.md")
		openTabContextMenu(tt, "diagram.svg")
		mustClick(t, tt, "Close Others")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok {
			t.Fatal("Close Others did not prompt for dirty README.md")
		}
		mustClick(t, tt, "Cancel")
		if len(m.openFiles) != 3 {
			t.Fatalf("Cancel on Close Others closed clean tabs early: %v", m.openFiles)
		}
	})

	t.Run("unmount-dismisses-without-discarding", func(t *testing.T) {
		var m threadInfoFilesModel
		mounted := ui.NewSignal(true)
		tt := newGalleryTester(t, func() {
			ui.Show(mounted.Get, func() {
				renderThreadInfoFilesPanel(&m, 940, 580)
			})
		}, 980, 720, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		mustClick(t, tt, "Source")
		threadInfoEditSource(t, tt, "README.md", "# Unmount test\n")
		mustClick(t, tt, "Close: README.md")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok {
			t.Fatal("missing AlertDialog before unmount")
		}
		mounted.Set(false)
		tt.Frame()
		mounted.Set(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); ok {
			t.Fatal("remount reopened retired AlertDialog")
		}
		if m.ActivePath != "README.md" || m.files["README.md"].draft == nil || *m.files["README.md"].draft != "# Unmount test\n" {
			t.Fatal("temporary unmount discarded draft or closed file")
		}
	})

	t.Run("detail-module-isolation-and-reset", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/FilePanel-01")
		tt := newGalleryTester(t, s.View, 1440, 1000, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		mustClick(t, tt, "Source")
		threadInfoEditSource(t, tt, "README.md", "# Detail draft\n")
		mustClick(t, tt, "Close: README.md")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok {
			t.Fatal("detail page did not open close confirmation")
		}
		// Switching to module stage retires detail dialog and uses an isolated model.
		s.RestoreBrowserLocation("#components/module/session-info-panel")
		tt.Frame()
		if s.Mode != "module" {
			t.Fatalf("failed to navigate to session-info-panel module stage, mode=%q", s.Mode)
		}
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); ok {
			t.Fatal("detail close confirmation leaked into module stage")
		}
		if s.ThreadInfoFiles[1].inited && s.ThreadInfoFiles[1].files["README.md"].draft != nil {
			t.Fatal("detail draft leaked into module model")
		}
		// Returning to detail page preserves its draft without reviving the retired dialog,
		// and State.Reset() does not corrupt open files or trigger a prompt.
		s.RestoreBrowserLocation("#components/FilePanel-01")
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); ok {
			t.Fatal("retired AlertDialog revived on return to detail page")
		}
		s.ThreadInfoFiles[0].State.Reset()
		tt.Frame()
		if s.ThreadInfoFiles[0].files["README.md"].draft == nil || *s.ThreadInfoFiles[0].files["README.md"].draft != "# Detail draft\n" {
			t.Fatal("State.Reset corrupted host draft")
		}
	})
}

func TestThreadInfoStageFilesPreviewDirtyIsolation(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	const viewPath = "internal/review/view.go"
	const svgPath = "assets/diagram.svg"

	// File tree rows use the same English label for unsaved drafts;
	// check whether any unsaved dot renders in the Row 1 tab bar or Row 2 document header above the tree.
	hasHeaderDirtyDot := func() bool {
		t.Helper()
		tree, ok := tt.AccessByRole(ui.RoleTree, "File tree")
		if !ok {
			t.Fatal("missing File tree")
		}
		r, found := tt.Find("Unsaved changes")
		return found && r.Y < tree.Bounds.Y
	}

	mustClick(t, tt, "view.go")
	mustClick(t, tt, "diagram.svg")
	svgBefore, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg")
	if !ok {
		t.Fatal("missing SVG tab")
	}
	mustClick(t, tt, "summary.html")
	htmlBefore, ok := tt.AccessByRole(ui.RoleTab, "summary.html")
	if !ok {
		t.Fatal("missing HTML tab")
	}

	vtab, ok := tt.AccessByRole(ui.RoleTab, "view.go")
	if !ok {
		t.Fatal("missing view.go tab")
	}
	tt.ClickAt(vtab.Bounds.Center())
	tt.Frame()
	threadInfoEditSource(t, tt, viewPath, "package review\n// unsaved\n")
	tt.Frame()
	if m.files[viewPath].draft == nil || !hasHeaderDirtyDot() {
		t.Fatal("missing view.go draft or header dirty indicator")
	}

	// Switching from dirty view.go to clean SVG preview must keep clean tab width and retain the other tab’s badge.
	stab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg")
	if !ok {
		t.Fatal("missing diagram.svg tab")
	}
	tt.ClickAt(stab.Bounds.Center())
	tt.Frame()
	svgAfter, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg")
	if !ok || svgBefore.Bounds.W != svgAfter.Bounds.W || !hasHeaderDirtyDot() {
		t.Fatalf("clean SVG tab leaked dirty state: before=%.1f after=%.1f headerDot=%v", svgBefore.Bounds.W, svgAfter.Bounds.W, hasHeaderDirtyDot())
	}
	// Also verify zh-Hans where the header dirty label ("有未保存的更改") is distinct from the tree marker ("未保存修改").
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if r, found := tt.Find("有未保存的更改"); !found || r.X >= svgAfter.Bounds.X {
		t.Fatal("missing unsaved badge on the preceding tab")
	}
	tt.SetLocale("en")
	tt.Frame()

	// Switching from dirty view.go to clean HTML preview must also stay clean.
	vtab, _ = tt.AccessByRole(ui.RoleTab, "view.go")
	tt.ClickAt(vtab.Bounds.Center())
	tt.Frame()
	htab, ok := tt.AccessByRole(ui.RoleTab, "summary.html")
	if !ok {
		t.Fatal("missing summary.html tab")
	}
	tt.ClickAt(htab.Bounds.Center())
	tt.Frame()
	htmlAfter, ok := tt.AccessByRole(ui.RoleTab, "summary.html")
	if !ok || htmlBefore.Bounds.W != htmlAfter.Bounds.W || !hasHeaderDirtyDot() {
		t.Fatalf("clean HTML tab leaked dirty state: before=%.1f after=%.1f headerDot=%v", htmlBefore.Bounds.W, htmlAfter.Bounds.W, hasHeaderDirtyDot())
	}

	// Editing diagram.svg in Source then toggling back to Preview retains its real draft and dirty indicator.
	stab, _ = tt.AccessByRole(ui.RoleTab, "diagram.svg")
	tt.ClickAt(stab.Bounds.Center())
	tt.Frame()
	mustClick(t, tt, "Source")
	const svgEdited = "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 320 160\"><rect width=\"100\" height=\"60\"/></svg>"
	threadInfoEditSource(t, tt, svgPath, svgEdited)
	tt.Frame()
	mustClick(t, tt, "Preview")
	if m.files[svgPath].draft == nil || *m.files[svgPath].draft != svgEdited {
		t.Fatal("toggling SVG back to Preview lost host draft")
	}
	if !hasHeaderDirtyDot() {
		t.Fatal("toggling edited SVG back to Preview lost header dirty indicator")
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if _, found := tt.Find("有未保存的更改"); !found {
		t.Fatal("toggling edited SVG back to Preview lost zh-Hans unsaved header badge")
	}
	tt.SetLocale("en")
	tt.Frame()
	mustClick(t, tt, "Close: diagram.svg")
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to diagram.svg?"); !ok {
		t.Fatal("closing edited SVG in Preview did not prompt confirmation")
	}
	mustClick(t, tt, "Cancel")
}

func TestThreadInfoStageFilesAutoSaveCloseConfirmation(t *testing.T) {
	openTabContextMenu := func(tt *ui.Tester, tabLabel string) {
		t.Helper()
		tab, ok := tt.AccessByRole(ui.RoleTab, tabLabel)
		if !ok {
			t.Fatalf("missing tab %q", tabLabel)
		}
		tt.RightClickAt(tab.Bounds.Center())
		tt.Frame()
	}

	for _, action := range []string{"Cancel", "Escape", "Discard changes", "Save and close"} {
		t.Run("single-"+action, func(t *testing.T) {
			var m threadInfoFilesModel
			tt, _ := threadInfoStageTester(t, m.detail("en"))
			const name = "internal/review/view.go"
			mustClick(t, tt, "view.go")
			m.Prefs.AutoSave = true
			m.State.Refresh()
			tt.Frame()
			rec := m.files[name]
			before := rec.content
			const next = "package review\n// wait confirmation\n"
			threadInfoEditSource(t, tt, name, next)
			tt.Frame()

			mustClick(t, tt, "Close: view.go")
			if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !ok {
				t.Fatal("missing close confirmation AlertDialog")
			}
			if !tt.Focused("Cancel") {
				t.Fatal("safe Cancel button did not keep initial focus")
			}
			cancelBtn, okC := tt.AccessByRole(ui.RoleButton, "Cancel")
			discardBtn, okD := tt.AccessByRole(ui.RoleButton, "Discard changes")
			saveBtn, okS := tt.AccessByRole(ui.RoleButton, "Save and close")
			if !okC || !okD || !okS || !(cancelBtn.Bounds.X < discardBtn.Bounds.X && discardBtn.Bounds.X < saveBtn.Bounds.X) {
				t.Fatalf("unexpected button order: cancel=%+v discard=%+v save=%+v", cancelBtn.Bounds, discardBtn.Bounds, saveBtn.Bounds)
			}

			// Waiting past the auto-save delay while dialog is open must not auto-write or mutate user preference.
			tt.Advance(2 * time.Second)
			tt.Frame()
			if rec.content != before || rec.revision != 1 || rec.draft == nil || *rec.draft != next {
				t.Fatalf("confirmation allowed auto-save while open: rev=%d draft=%v", rec.revision, rec.draft != nil)
			}
			if !m.Prefs.AutoSave {
				t.Fatal("opening confirmation mutated user AutoSave preference")
			}

			if action == "Escape" {
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
			} else {
				mustClick(t, tt, action)
			}
			if _, stillOpen := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); stillOpen {
				t.Fatalf("%s did not close AlertDialog", action)
			}
			if !m.Prefs.AutoSave {
				t.Fatalf("%s lost user AutoSave preference", action)
			}

			tt.Advance(2 * time.Second)
			tt.Frame()
			switch action {
			case "Cancel", "Escape":
				if rec.content != next || rec.revision != 2 || rec.draft != nil {
					t.Fatalf("%s failed to resume auto-save: rev=%d draft=%v", action, rec.revision, rec.draft != nil)
				}
				if !stringContains(m.openFiles, name) || m.Feedback.Peek() != "saved internal/review/view.go (r2)" {
					t.Fatalf("%s unexpected post-resume state: open=%v feedback=%q", action, m.openFiles, m.Feedback.Peek())
				}
			case "Discard changes":
				if rec.content != before || rec.revision != 1 || rec.draft != nil || !rec.modified {
					t.Fatalf("Discard wrote file or lost M marker: rev=%d draft=%v modified=%v", rec.revision, rec.draft != nil, rec.modified)
				}
				if stringContains(m.openFiles, name) || m.Feedback.Peek() != "discarded internal/review/view.go" {
					t.Fatalf("Discard unexpected state: open=%v feedback=%q", m.openFiles, m.Feedback.Peek())
				}
				mustClick(t, tt, "view.go")
				if m.State.Code.Buffer.String() != before || m.State.Code.Buffer.Modified() {
					t.Fatalf("reopened discarded view.go had unexpected content: %q", m.State.Code.Buffer.String())
				}
			case "Save and close":
				if rec.content != next || rec.revision != 2 || rec.draft != nil || !rec.modified {
					t.Fatalf("Save and close wrote wrong count or content: rev=%d draft=%v", rec.revision, rec.draft != nil)
				}
				if stringContains(m.openFiles, name) || m.Feedback.Peek() != "saved internal/review/view.go (r2)" {
					t.Fatalf("Save and close unexpected state: open=%v feedback=%q", m.openFiles, m.Feedback.Peek())
				}
			}
		})
	}

	t.Run("unselected-active-file-keeps-autosave", func(t *testing.T) {
		var m threadInfoFilesModel
		tt, _ := threadInfoStageTester(t, m.detail("en"))
		const viewPath = "internal/review/view.go"
		viewOrig := m.files[viewPath].content

		// Edit view.go before enabling AutoSave so it stays an inactive dirty target.
		mustClick(t, tt, "view.go")
		threadInfoEditSource(t, tt, viewPath, "package review\n// inactive target\n")
		mustClick(t, tt, "README.md")
		mustClick(t, tt, "Source")

		m.Prefs.AutoSave = true
		m.State.Refresh()
		tt.Frame()
		const readmeNext = "# Active file keeps auto-save\n"
		threadInfoEditSource(t, tt, "README.md", readmeNext)
		tt.Frame()

		// Prompt to close inactive view.go; active README.md is unselected and must keep auto-saving.
		mustClick(t, tt, "Close: view.go")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !ok {
			t.Fatal("missing AlertDialog for inactive view.go")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files["README.md"].content != readmeNext || m.files["README.md"].revision != 2 || m.files["README.md"].draft != nil {
			t.Fatalf("unselected active README.md lost auto-save while closing view.go: rev=%d draft=%v",
				m.files["README.md"].revision, m.files["README.md"].draft != nil)
		}
		if m.files[viewPath].content != viewOrig || m.files[viewPath].revision != 1 || m.files[viewPath].draft == nil {
			t.Fatalf("inactive target view.go unexpectedly wrote while dialog open: rev=%d", m.files[viewPath].revision)
		}
		mustClick(t, tt, "Discard changes")
		if stringContains(m.openFiles, viewPath) || m.files[viewPath].revision != 1 || !m.files[viewPath].modified {
			t.Fatal("discarding inactive view.go failed")
		}
		if m.ActivePath != "README.md" || m.files["README.md"].content != readmeNext {
			t.Fatal("closing view.go disturbed active README.md")
		}
	})

	t.Run("batch-close-autosave-cancel-discard-save", func(t *testing.T) {
		var m threadInfoFilesModel
		tt, _ := threadInfoStageTester(t, m.detail("en"))
		const viewPath = "internal/review/view.go"
		readmeOrig := m.files["README.md"].content
		viewOrig := m.files[viewPath].content

		// Make README.md dirty while AutoSave is off, then open diagram.svg (clean) and view.go.
		mustClick(t, tt, "Source")
		const readmeNext = "# Batch README draft\n"
		threadInfoEditSource(t, tt, "README.md", readmeNext)
		mustClick(t, tt, "diagram.svg")
		mustClick(t, tt, "view.go")

		m.Prefs.AutoSave = true
		m.State.Refresh()
		tt.Frame()
		const viewNext = "package review\n// batch active draft\n"
		threadInfoEditSource(t, tt, viewPath, viewNext)
		tt.Frame()

		openTabContextMenu(tt, "view.go")
		mustClick(t, tt, "Close All")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to 2 files?"); !ok {
			t.Fatal("missing consolidated batch AlertDialog")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[viewPath].revision != 1 || m.files[viewPath].content != viewOrig || m.files["README.md"].revision != 1 || m.files["README.md"].content != readmeOrig {
			t.Fatalf("batch dialog allowed auto-save: view=%d readme=%d", m.files[viewPath].revision, m.files["README.md"].revision)
		}

		// Cancel preserves all 3 tabs and resumes auto-save on active view.go.
		mustClick(t, tt, "Cancel")
		if len(m.openFiles) != 3 || !m.Prefs.AutoSave {
			t.Fatalf("batch Cancel disturbed tabs or prefs: open=%v autoSave=%v", m.openFiles, m.Prefs.AutoSave)
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[viewPath].content != viewNext || m.files[viewPath].revision != 2 || m.files[viewPath].draft != nil {
			t.Fatalf("batch Cancel failed to resume auto-save on view.go: rev=%d draft=%v", m.files[viewPath].revision, m.files[viewPath].draft != nil)
		}

		// Re-edit view.go and Save and close the whole batch once.
		const viewSaved = "package review\n// batch saved once\n"
		threadInfoEditSource(t, tt, viewPath, viewSaved)
		tt.Frame()
		openTabContextMenu(tt, "view.go")
		mustClick(t, tt, "Close All")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to 2 files?"); !ok {
			t.Fatal("missing second batch AlertDialog")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[viewPath].revision != 2 {
			t.Fatalf("second batch dialog auto-saved view.go to rev %d", m.files[viewPath].revision)
		}
		mustClick(t, tt, "Save and close")
		tt.Advance(2 * time.Second)
		tt.Frame()
		if len(m.openFiles) != 0 || m.files[viewPath].revision != 3 || m.files[viewPath].content != viewSaved ||
			m.files["README.md"].revision != 2 || m.files["README.md"].content != readmeNext || !m.Prefs.AutoSave {
			t.Fatalf("batch Save and close wrote unexpected state: open=%v viewRev=%d readmeRev=%d autoSave=%v",
				m.openFiles, m.files[viewPath].revision, m.files["README.md"].revision, m.Prefs.AutoSave)
		}
		if m.Feedback.Peek() != "saved 2 files" {
			t.Fatalf("unexpected batch save feedback %q", m.Feedback.Peek())
		}

		// Reopen both files and verify batch Discard with AutoSave enabled writes neither file and preserves M.
		mustClick(t, tt, "README.md")
		mustClick(t, tt, "view.go")
		readmeSavedBefore := m.files["README.md"].content
		viewSavedBefore := m.files[viewPath].content
		m.files["README.md"].modified = false
		m.rebuildTree()
		m.Prefs.AutoSave = false
		m.State.Refresh()
		tt.Frame()
		mustClick(t, tt, "README.md")
		threadInfoEditSource(t, tt, "README.md", "# Discard batch readme\n")
		mustClick(t, tt, "view.go")
		m.Prefs.AutoSave = true
		m.State.Refresh()
		tt.Frame()
		threadInfoEditSource(t, tt, viewPath, "package review\n// discard batch view\n")
		tt.Frame()
		openTabContextMenu(tt, "view.go")
		mustClick(t, tt, "Close All")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to 2 files?"); !ok {
			t.Fatal("missing batch discard AlertDialog")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[viewPath].revision != 3 || m.files["README.md"].revision != 2 {
			t.Fatalf("batch discard dialog allowed auto-save: view=%d readme=%d", m.files[viewPath].revision, m.files["README.md"].revision)
		}
		mustClick(t, tt, "Discard changes")
		tt.Advance(2 * time.Second)
		tt.Frame()
		if len(m.openFiles) != 0 || m.files[viewPath].content != viewSavedBefore || m.files[viewPath].revision != 3 || !m.files[viewPath].modified ||
			m.files["README.md"].content != readmeSavedBefore || m.files["README.md"].revision != 2 || m.files["README.md"].modified || !m.Prefs.AutoSave {
			t.Fatalf("batch Discard corrupted files or prefs: open=%v viewRev=%d readmeRev=%d autoSave=%v",
				m.openFiles, m.files[viewPath].revision, m.files["README.md"].revision, m.Prefs.AutoSave)
		}
		if m.Feedback.Peek() != "discarded 2 files" {
			t.Fatalf("unexpected batch discard feedback %q", m.Feedback.Peek())
		}
	})

	t.Run("hidden-and-unmount-restore-autosave", func(t *testing.T) {
		var m threadInfoFilesModel
		mounted := ui.NewSignal(true)
		tt := newGalleryTester(t, func() {
			ui.Show(mounted.Get, func() {
				renderThreadInfoFilesPanel(&m, 940, 580)
			})
		}, 980, 720, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()

		const name = "internal/review/view.go"
		mustClick(t, tt, "view.go")
		m.Prefs.AutoSave = true
		m.State.Refresh()
		tt.Frame()
		before := m.files[name].content
		const next = "package review\n// hidden then resume\n"
		threadInfoEditSource(t, tt, name, next)
		tt.Frame()

		// Window hide dismisses dialog without writing, restores preference, and resumes on show.
		mustClick(t, tt, "Close: view.go")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !ok {
			t.Fatal("missing dialog before window hide")
		}
		tt.SetWindowHidden(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); ok {
			t.Fatal("hidden window kept AlertDialog open")
		}
		if !m.Prefs.AutoSave {
			t.Fatal("hidden window mutated user AutoSave preference")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[name].content != before || m.files[name].revision != 1 || m.files[name].draft == nil {
			t.Fatalf("hidden window wrote draft: rev=%d", m.files[name].revision)
		}
		if tt.Timers() != 0 {
			t.Fatalf("hidden window kept %d timers after settling", tt.Timers())
		}
		tt.SetWindowHidden(false)
		tt.Frame()
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[name].content != next || m.files[name].revision != 2 || m.files[name].draft != nil {
			t.Fatalf("showing window failed to resume auto-save: rev=%d draft=%v", m.files[name].revision, m.files[name].draft != nil)
		}

		// Unmount while dialog open dismisses dialog, preserves draft & preference, and resumes after remount.
		const next2 = "package review\n// unmount then resume\n"
		threadInfoEditSource(t, tt, name, next2)
		tt.Frame()
		mustClick(t, tt, "Close: view.go")
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); !ok {
			t.Fatal("missing dialog before unmount")
		}
		mounted.Set(false)
		tt.Frame()
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[name].revision != 2 || m.files[name].draft == nil || !m.Prefs.AutoSave {
			t.Fatalf("unmount wrote file or dropped draft/prefs: rev=%d draft=%v autoSave=%v",
				m.files[name].revision, m.files[name].draft != nil, m.Prefs.AutoSave)
		}
		mounted.Set(true)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to view.go?"); ok {
			t.Fatal("remount revived retired AlertDialog")
		}
		tt.Advance(2 * time.Second)
		tt.Frame()
		if m.files[name].content != next2 || m.files[name].revision != 3 || m.files[name].draft != nil {
			t.Fatalf("remount failed to resume auto-save: rev=%d draft=%v", m.files[name].revision, m.files[name].draft != nil)
		}
	})
}

func TestThreadInfoStageFilesPreviewTabBatchCloseCancelAndAccept(t *testing.T) {
	openTabContextMenu := func(tt *ui.Tester, tabLabel string) {
		t.Helper()
		tab, ok := tt.AccessByRole(ui.RoleTab, tabLabel)
		if !ok {
			t.Fatalf("missing tab %q", tabLabel)
		}
		tt.RightClickAt(tab.Bounds.Center())
		tt.Frame()
	}

	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))

	// Enable Preview tab via the real File view options menu.
	mustClick(t, tt, "File view options")
	mustClick(t, tt, "Preview tab")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !m.State.PreviewTab {
		t.Fatal("Preview tab did not toggle ON")
	}

	// Edit README.md so it is dirty and pinned, then single-click matrix.md into the preview slot.
	mustClick(t, tt, "Source")
	threadInfoEditSource(t, tt, "README.md", "# Dirty readme\n")
	mustClick(t, tt, "matrix.md")
	if m.State.PreviewPath != "docs/matrix.md" || !slices.Equal(m.openFiles, []string{"README.md", "docs/matrix.md"}) {
		t.Fatalf("expected docs/matrix.md in preview slot, got preview=%q open=%v", m.State.PreviewPath, m.openFiles)
	}

	// Open real tab context menu -> Close All -> Cancel: matrix.md must stay the unpinned preview tab.
	openTabContextMenu(tt, "matrix.md")
	mustClick(t, tt, "Close All")
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok {
		t.Fatal("Close All did not open confirmation dialog")
	}
	mustClick(t, tt, "Cancel")
	if m.State.PreviewPath != "docs/matrix.md" {
		t.Fatalf("canceling Close All cleared PreviewPath: got %q, want docs/matrix.md", m.State.PreviewPath)
	}
	if !slices.Equal(m.openFiles, []string{"README.md", "docs/matrix.md"}) {
		t.Fatalf("canceling Close All altered openFiles: %v", m.openFiles)
	}

	// Next single-click on diagram.svg must replace matrix.md in the preview slot instead of opening a 3rd tab.
	mustClick(t, tt, "diagram.svg")
	if m.State.PreviewPath != "assets/diagram.svg" || !slices.Equal(m.openFiles, []string{"README.md", "assets/diagram.svg"}) {
		t.Fatalf("after canceled Close All, single-click did not replace matrix.md: preview=%q open=%v", m.State.PreviewPath, m.openFiles)
	}

	// Accepting Close All via Discard changes must close everything and clear PreviewPath.
	openTabContextMenu(tt, "diagram.svg")
	mustClick(t, tt, "Close All")
	if _, ok := tt.AccessByRole(ui.RoleAlertDialog, "Save changes to README.md?"); !ok {
		t.Fatal("second Close All did not open confirmation dialog")
	}
	mustClick(t, tt, "Discard changes")
	if len(m.openFiles) != 0 || m.State.PreviewPath != "" {
		t.Fatalf("accepting Close All (Discard) left open=%v preview=%q", m.openFiles, m.State.PreviewPath)
	}

	// Repeat with Save and close accepting the batch: PreviewPath must also clear cleanly.
	mustClick(t, tt, "README.md")
	threadInfoEditSource(t, tt, "README.md", "# Saved with preview\n")
	mustClick(t, tt, "matrix.md")
	if m.State.PreviewPath != "docs/matrix.md" {
		t.Fatalf("expected docs/matrix.md in preview slot before Save and close, got %q", m.State.PreviewPath)
	}
	openTabContextMenu(tt, "matrix.md")
	mustClick(t, tt, "Close All")
	mustClick(t, tt, "Save and close")
	if len(m.openFiles) != 0 || m.State.PreviewPath != "" {
		t.Fatalf("accepting Close All (Save and close) left open=%v preview=%q", m.openFiles, m.State.PreviewPath)
	}
}

func TestThreadInfoStageChangesScopeIsolation(t *testing.T) {
	var m threadInfoChangesModel
	m.init()
	m.Wide.Set(true)
	tt, source := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[changespanel.ScopeUncommitted]
	commit := m.changes[changespanel.ScopeCommit]
	path := worktree.files[0].Path
	m.addNote(changespanel.ReviewNote{Path: path, Line: 3, Body: "local"})
	tt.Frame()
	if !tt.HasText("Review notes (1)") {
		t.Fatal("missing local review queue")
	}
	mustClick(t, tt, "main → worktree")
	mustClick(t, tt, "Selected commit")
	if changespanel.Scope(m.Scope.Peek()) != changespanel.ScopeCommit || tt.HasText("Review notes (1)") {
		t.Fatal("commit inherited the local review queue")
	}
	threadInfoFileActions(t, tt, path)
	if tt.HasText("Revert file") {
		t.Error("commit exposed a worktree discard action")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Simulate file edit (bump revision)")
	m.addNote(changespanel.ReviewNote{Path: path, Line: 3, Body: "commit"})
	tt.Frame()
	if !tt.HasText("Review notes (1)") || commit.files[0].Revision != "rev-2" {
		t.Fatal("commit update missing")
	}
	mustClick(t, tt, "Selected commit")
	mustClick(t, tt, "Uncommitted")
	if !tt.HasText("Review notes (1)") || worktree.files[0].Revision != "rev-1" || len(worktree.notes) != 1 || worktree.notes[0].Body != "local" {
		t.Error("commit revision invalidated local changes")
	}
	threadInfoFileActions(t, tt, path)
	mustClick(t, tt, "Revert file")
	mustClick(t, tt, "Discard changes")
	if tt.HasText("Review notes (1)") {
		t.Fatal("discard did not retire the local review note")
	}
	mustClick(t, tt, "main → worktree")
	mustClick(t, tt, "Selected commit")
	if _, ok := tt.AccessByRole(ui.RoleButton, path); !ok || !tt.HasText("Review notes (1)") || len(commit.notes) != 1 || commit.notes[0].Body != "commit" {
		t.Fatal("discard crossed the comparison boundary")
	}
	if source() != compiledExample("ChangesPanel-01") {
		t.Fatal("ChangesPanel-01 static example drifted across scope switches")
	}
}

func TestThreadInfoStageChangesOpenFile(t *testing.T) {
	var m threadInfoChangesModel
	tt, source := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[changespanel.ScopeUncommitted]
	path := worktree.files[0].Path
	threadInfoFileActions(t, tt, path)
	mustClick(t, tt, "Open in main tab")
	if m.Feedback.Peek() != "open "+path || !tt.HasText("Changes action: open "+path) {
		t.Errorf("unexpected menu receipt %q", m.Feedback.Peek())
	}
	path = worktree.files[1].Path
	if err := tt.Hover(path); err != nil {
		t.Fatal(err)
	}
	threadInfoClick(t, tt, "Open in main tab: "+path)
	if m.Feedback.Peek() != "open "+path || !tt.HasText("Changes action: open "+path) {
		t.Errorf("unexpected header receipt %q", m.Feedback.Peek())
	}
	if strings.Contains(source(), "OnOpenFileInTab:") || !strings.Contains(source(), "OnOpenInWorkspace: openFile") {
		t.Fatal("example masks the workspace callback")
	}
}

func TestThreadInfoStageResponsiveExamples(t *testing.T) {
	var git threadInfoGitModel
	var changes threadInfoChangesModel
	var artifacts threadInfoArtifactsModel
	var files threadInfoFilesModel
	var collaboration threadInfoCollaborationModel
	for _, tc := range []struct {
		code   string
		detail documentDetail
		want   string
	}{
		{"ThreadPanel-02", git.detail("en"), "style.Width(360)"},
		{"ChangesPanel-01", changes.detail("en"), "style.Width(360)"},
		{"ThreadPanel-03", artifacts.detail("en"), "style.Width(360)"},
		{"FilePanel-01", files.detail("en"), "style.Width(width.Get)"},
		{"ThreadPanel-04", collaboration.detail("en"), "style.Width(380)"},
	} {
		stage := tc.detail.Stages[0]
		t.Run(stage.ID, func(t *testing.T) {
			tt, source := threadInfoStageTester(t, tc.detail)
			if tc.detail.BuildCode != nil {
				t.Fatalf("%s unexpectedly uses dynamic BuildCode", tc.code)
			}
			wantCode := compiledExample(tc.code)
			if stage.ID == "files-panel" {
				mustClick(t, tt, "Narrow 380")
				mustClick(t, tt, "Wide 760")
			} else {
				mustClick(t, tt, "Wide split layout")
			}
			snippet := source()
			if snippet != wantCode || !strings.Contains(snippet, tc.want) {
				t.Fatalf("%s static compiled example mismatch or missing %q:\n%s", tc.code, tc.want, snippet)
			}
			if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package example\nfunc view() {\n"+snippet+"\n}", 0); err != nil {
				t.Fatalf("invalid example: %v\n%s", err, snippet)
			}
		})
	}
}

func TestThreadInfoStageChangesWrapAndReviewedLabel(t *testing.T) {
	var m threadInfoChangesModel
	tt, source := threadInfoStageTester(t, m.detail("en"))
	before := source()
	if !tt.HasExactText("Reviewed 0/6") || tt.HasExactText("0/6") {
		t.Fatalf("ChangesPanel-01 narrow stage missing full reviewed label or fell back to short form: %v", tt.Texts())
	}
	revEn, ok := tt.AccessNamed("Reviewed 0/6")
	if !ok || revEn.Bounds.W < 45 {
		t.Fatalf("ChangesPanel-01 full reviewed counter bounds too narrow or missing: ok=%v bounds=%+v", ok, revEn.Bounds)
	}
	if m.Prefs.WrapLines {
		t.Fatal("ChangesPanel-01 must not force WrapLines=true by default")
	}
	worktree := m.changes[changespanel.ScopeUncommitted]
	mustClick(t, tt, worktree.files[0].Path)
	tt.Frame()

	findLine := func(needle string) ui.Rect {
		for _, a := range tt.AccessAll() {
			if strings.Contains(a.Name, needle) && a.Bounds.H > 0 {
				return a.Bounds
			}
		}
		t.Fatalf("missing diff line %q in ChangesPanel-01; texts=%v", needle, tt.Texts())
		return ui.Rect{}
	}
	scopeHeader := func() ui.Rect {
		info, ok := tt.AccessByRole(ui.RoleButton, worktree.files[1].Path)
		if !ok {
			t.Fatalf("missing following file header %q", worktree.files[1].Path)
		}
		return info.Bounds
	}

	unwrapped := findLine("fallback-before-revision-binding")
	beforeNext := scopeHeader()
	mustClick(t, tt, "Wrap lines")
	tt.Frame()
	if !m.Prefs.WrapLines || source() != before {
		t.Fatalf("toolbar Wrap lines did not update prefs or drifted example: wrap=%v", m.Prefs.WrapLines)
	}
	tt.Frame()
	wrapped := findLine("fallback-before-revision-binding")
	trailing := findLine("store.SetRevision(path, rev)")
	afterNext := scopeHeader()
	if wrapped.H <= unwrapped.H || afterNext.Y <= beforeNext.Y {
		t.Fatalf("ChangesPanel-01 long deleted line or FitContent container did not expand: line before=%+v after=%+v nextY before=%.1f after=%.1f",
			unwrapped, wrapped, beforeNext.Y, afterNext.Y)
	}
	if trailing.Y+trailing.H > afterNext.Y+0.5 {
		t.Fatalf("ChangesPanel-01 trailing line clipped after wrap: trailing=%+v next=%+v", trailing, afterNext)
	}
	// Collapse and reopen while wrapped keeps trailing line visible and leaves zero idle timers.
	mustClick(t, tt, worktree.files[0].Path)
	tt.Frame()
	mustClick(t, tt, worktree.files[0].Path)
	tt.Frame()
	tt.Frame()
	reopenTrail := findLine("store.SetRevision(path, rev)")
	reopenNext := scopeHeader()
	if reopenTrail.Y+reopenTrail.H > reopenNext.Y+0.5 || tt.Timers() != 0 {
		t.Fatalf("ChangesPanel-01 reopened wrapped diff clipped or spun timers: trail=%+v next=%+v timers=%d", reopenTrail, reopenNext, tt.Timers())
	}

	// Wide mode keeps user's WrapLines selection and full localized label in zh-Hans too.
	mustClick(t, tt, "Wide split layout")
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if !m.Prefs.WrapLines || !tt.HasExactText("已审阅 0/6") || tt.HasExactText("0/6") {
		t.Fatalf("wide zh-Hans lost WrapLines or full reviewed label: wrap=%v texts=%v", m.Prefs.WrapLines, tt.Texts())
	}
}

func TestThreadInfoStageFilesRelativePathAndActions(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))

	const deepRel = "internal/review/inspector/reading/path_formatter.go"
	const deepFull = "/workspace/atlas/" + deepRel
	mustClick(t, tt, "path_formatter.go")
	tt.Frame()

	row2Path := func() string {
		texts := tt.Texts()
		idx := slices.Index(texts, deepFull)
		if idx < 0 || idx+1 >= len(texts) {
			t.Fatalf("missing Row 2 full path button %q and adjacent text; texts=%v", deepFull, texts)
		}
		next := texts[idx+1]
		if !strings.ContainsAny(next, `/\.…`) && idx+2 < len(texts) {
			return texts[idx+2]
		}
		return next
	}

	// Wide 760 shows clean relative path and keeps docked tree open.
	if got := row2Path(); got != deepRel || m.Prefs.TreeClosed {
		t.Fatalf("wide FilePanel-01 Row 2 path = %q (want %q), closed=%v", got, deepRel, m.Prefs.TreeClosed)
	}

	// Narrow 380 compacts Row 2 path with ellipsis while preserving path_formatter.go.
	mustClick(t, tt, "Narrow 380")
	tt.Frame()
	narrowShown := row2Path()
	if !strings.Contains(narrowShown, "…") || len(narrowShown) >= len(deepRel) || !strings.HasSuffix(narrowShown, "path_formatter.go") || strings.Contains(narrowShown, "/workspace/atlas") {
		t.Fatalf("narrow FilePanel-01 Row 2 path = %q, want compacted relative path preserving path_formatter.go", narrowShown)
	}
	mustClick(t, tt, deepFull)
	if tt.Clipboard() != deepFull || m.Feedback.Peek() != "copy "+deepFull {
		t.Fatalf("left-click copy lost absolute path: clip=%q feedback=%q", tt.Clipboard(), m.Feedback.Peek())
	}
	if err := tt.RightClick(deepFull); err != nil {
		t.Fatalf("right-click header path: %v", err)
	}
	tt.Frame()
	mustClick(t, tt, "Copy")
	mustClick(t, tt, "Relative Path")
	if tt.Clipboard() != deepRel {
		t.Fatalf("right-click relative path = %q, want %q", tt.Clipboard(), deepRel)
	}
	if err := tt.RightClick(deepFull); err != nil {
		t.Fatalf("right-click header path for open in tab: %v", err)
	}
	tt.Frame()
	mustClick(t, tt, "Open in Tab")
	if m.Feedback.Peek() != "open in tab "+deepRel || m.Prefs.TreeClosed {
		t.Fatalf("Open in Tab failed or collapsed tree: feedback=%q closed=%v", m.Feedback.Peek(), m.Prefs.TreeClosed)
	}

	// Editing path_formatter.go marks every ancestor folder along internal/review/inspector/reading with ContainsChanges.
	m.files["internal/review/view.go"].modified = false
	m.rebuildTree()
	m.State.Code.Buffer.Set(m.State.Code.Buffer.String() + "\n// edited\n")
	tt.Frame()
	var walk func([]*filetree.FileNode, map[string]bool)
	walk = func(nodes []*filetree.FileNode, seen map[string]bool) {
		for _, n := range nodes {
			if n.Directory {
				seen[n.ID] = n.ContainsChanges
				walk(n.Children, seen)
			}
		}
	}
	dirs := map[string]bool{}
	walk(m.tree, dirs)
	for _, id := range []string{"dir-internal", "dir-review", "dir-inspector", "dir-reading"} {
		if !dirs[id] {
			t.Fatalf("editing %s did not propagate ContainsChanges to ancestor %s: dirs=%v", deepRel, id, dirs)
		}
	}
}

func TestThreadInfoPendingReview(t *testing.T) {
	var m threadInfoChangesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))
	set := m.changes[changespanel.ScopeUncommitted]
	file := set.files[0]
	m.State.SetExpanded(file.Path, true)
	m.addNote(changespanel.ReviewNote{Path: file.Path, Body: "keep", Line: 5, Staged: new(file.Staged), Revision: file.Revision})
	m.addNote(changespanel.ReviewNote{Path: set.files[1].Path, Body: "other", Line: 1})
	tt.Frame()
	if err := tt.Hover(file.Path); err != nil {
		t.Fatal(err)
	}
	threadInfoClick(t, tt, "File actions: "+file.Path)
	mustClick(t, tt, "Revert file")
	if !strings.Contains(strings.Join(tt.Texts(), " "), "1 unsent annotation") {
		t.Error("discard did not warn about this file's pending annotation")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	m.bumpRevision()
	tt.Frame()
	if len(set.notes) != 2 || !tt.HasExactText("keep") {
		t.Error("bumping revision discarded an unsent annotation")
	}
	m.setStaged(file.Path, !file.Staged)
	tt.Frame()
	if !tt.HasExactText("keep") {
		t.Fatal("staging after a revision refresh lost the comment")
	}
	m.discardFile(set.files[0])
	if len(set.notes) != 1 || set.notes[0].Body != "other" {
		t.Fatal("discard did not remove just the moved comment")
	}
}

func TestThreadInfoDiscardDescription(t *testing.T) {
	for _, lang := range []string{"en", "zh-Hans"} {
		for count := range 3 {
			t.Run(fmt.Sprintf("%s/%d", lang, count), func(t *testing.T) {
				var m threadInfoChangesModel
				var show func(changespanel.Scope, changespanel.File)
				tt := newGalleryTester(t, func() { m.init(); show = m.discardDialog() }, 980, 760, ui.TesterOptions{ReduceMotion: true})
				tt.SetLocale(lang)
				tt.Frame()
				scope := changespanel.ScopeUncommitted
				set := m.changes[scope]
				file := set.files[0]
				set.notes = nil
				for range count {
					m.addNote(changespanel.ReviewNote{Path: file.Path, Body: "keep"})
				}
				show(scope, file)
				tt.Frame()
				tt.Frame()
				want := fmt.Sprintf(threadInfoText(lang, "ChangesDiscardDesc"), file.Path)
				switch lang {
				case "en":
					want += []string{"", " 1 unsent annotation will also be lost.", " 2 unsent annotations will also be lost."}[count]
				case "zh-Hans":
					if count > 0 {
						want += fmt.Sprintf("还会丢失 %d 条未发送的批注。", count)
					}
				}
				if !tt.HasExactText(want) {
					t.Errorf("want %q, got %v", want, tt.Texts())
				}
			})
		}
	}
}

func TestThreadInfoStageFilesCloseSelectsRightThenLeftNeighbor(t *testing.T) {
	var m threadInfoFilesModel
	tt, _ := threadInfoStageTester(t, m.detail("en"))

	// Open README.md, docs/matrix.md, assets/diagram.svg, preview/summary.html.
	mustClick(t, tt, "matrix.md")
	mustClick(t, tt, "diagram.svg")
	mustClick(t, tt, "summary.html")
	tt.Frame()

	// Return to leftmost README.md and close it -> must activate right neighbor docs/matrix.md and focus its tab.
	readmeTab, ok := tt.AccessByRole(ui.RoleTab, "README.md")
	if !ok {
		t.Fatal("missing README.md tab")
	}
	tt.ClickAt(readmeTab.Bounds.Center())
	tt.Frame()
	mustClick(t, tt, "Close: README.md")
	tt.Frame()
	if m.ActivePath != "docs/matrix.md" {
		t.Fatalf("closing README.md activated %q, want docs/matrix.md", m.ActivePath)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "matrix.md"); !ok || !tab.Focused {
		t.Fatalf("matrix.md tab not focused after closing README.md: ok=%v focused=%v", ok, tab.Focused)
	}

	// Close middle matrix.md -> must activate right neighbor assets/diagram.svg and focus its tab.
	mustClick(t, tt, "Close: matrix.md")
	tt.Frame()
	if m.ActivePath != "assets/diagram.svg" {
		t.Fatalf("closing matrix.md activated %q, want assets/diagram.svg", m.ActivePath)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok || !tab.Focused {
		t.Fatalf("diagram.svg tab not focused after closing matrix.md: ok=%v focused=%v", ok, tab.Focused)
	}

	// Switch to rightmost summary.html and close it -> no right neighbor, falls back to left neighbor diagram.svg.
	summaryTab, ok := tt.AccessByRole(ui.RoleTab, "summary.html")
	if !ok {
		t.Fatal("missing summary.html tab")
	}
	tt.ClickAt(summaryTab.Bounds.Center())
	tt.Frame()
	mustClick(t, tt, "Close: summary.html")
	tt.Frame()
	if m.ActivePath != "assets/diagram.svg" {
		t.Fatalf("closing rightmost summary.html activated %q, want assets/diagram.svg", m.ActivePath)
	}
	if tab, ok := tt.AccessByRole(ui.RoleTab, "diagram.svg"); !ok || !tab.Focused {
		t.Fatalf("diagram.svg tab not focused after closing summary.html: ok=%v focused=%v", ok, tab.Focused)
	}
}
