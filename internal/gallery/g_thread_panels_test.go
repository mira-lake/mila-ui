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
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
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
	if detail.BuildCode != nil || source() != compiledExample("ThreadInfo-01") {
		t.Fatalf("ThreadInfo-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "Narrow panel")
	if !m.Narrow.Peek() || source() != compiledExample("ThreadInfo-01") {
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
	if detail.BuildCode != nil || before != compiledExample("ThreadInfo-02") ||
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
	if detail.BuildCode != nil || source() != compiledExample("ThreadInfo-04") {
		t.Fatalf("ThreadInfo-04 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	mustClick(t, tt, "Wide split layout")
	if !m.Wide.Peek() || !tt.HasText("Review Markers v2") || source() != compiledExample("ThreadInfo-04") {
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
	if detail.BuildCode != nil || before != compiledExample("ThreadInfo-06") {
		t.Fatalf("ThreadInfo-06 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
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
	if m.Subscriptions["wt-files"] != threadpanel.CollabSubscriptionUnwatched || !tt.HasText("Collaboration action: unwatched wt-files") {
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
	worktree := m.changes[threadpanel.ChangeScopeUncommitted]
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
	worktree := m.changes[threadpanel.ChangeScopeUncommitted]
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
	m.Scope.Set(string(threadpanel.ChangeScopeBranch))
	tt.Frame()
	if tt.HasText("Review notes (1)") {
		t.Fatal("note appeared in a different comparison scope")
	}
	m.Scope.Set(string(threadpanel.ChangeScopeUncommitted))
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
	tt.Key(ui.Cmd, ui.KeyW)
	if m.ActivePath != "" || !tt.HasText("Changed (3)") || !m.tree[0].Modified {
		t.Fatal("closing the last tab lost the unsaved tree marker")
	}
	mustClick(t, tt, path)
	if !m.State.Markdown.Dirty() || m.State.Markdown.Markdown() != "Working copy" {
		t.Fatal("reopening from the tree lost the draft")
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
			worktree := m.changes[threadpanel.ChangeScopeUncommitted]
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
				if rec.kind == threadpanel.FileKindImage {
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

func TestThreadInfoStageChangesScopeIsolation(t *testing.T) {
	var m threadInfoChangesModel
	m.init()
	m.Wide.Set(true)
	tt, source := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[threadpanel.ChangeScopeUncommitted]
	commit := m.changes[threadpanel.ChangeScopeCommit]
	path := worktree.files[0].Path
	m.addNote(threadpanel.ChangeReviewNote{Path: path, Line: 3, Body: "local"})
	tt.Frame()
	if !tt.HasText("Review notes (1)") {
		t.Fatal("missing local review queue")
	}
	mustClick(t, tt, "main → worktree")
	mustClick(t, tt, "Selected commit")
	if threadpanel.ChangeScope(m.Scope.Peek()) != threadpanel.ChangeScopeCommit || tt.HasText("Review notes (1)") {
		t.Fatal("commit inherited the local review queue")
	}
	threadInfoFileActions(t, tt, path)
	if tt.HasText("Revert file") {
		t.Error("commit exposed a worktree discard action")
	}
	tt.Key(0, ui.KeyEscape)
	mustClick(t, tt, "Simulate file edit (bump revision)")
	m.addNote(threadpanel.ChangeReviewNote{Path: path, Line: 3, Body: "commit"})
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
	if source() != compiledExample("ThreadInfo-03") {
		t.Fatal("ThreadInfo-03 static example drifted across scope switches")
	}
}

func TestThreadInfoStageChangesOpenFile(t *testing.T) {
	var m threadInfoChangesModel
	tt, source := threadInfoStageTester(t, m.detail("en"))
	worktree := m.changes[threadpanel.ChangeScopeUncommitted]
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
		{"ThreadInfo-02", git.detail("en"), "style.Width(360)"},
		{"ThreadInfo-03", changes.detail("en"), "style.Width(360)"},
		{"ThreadInfo-04", artifacts.detail("en"), "style.Width(360)"},
		{"ThreadInfo-05", files.detail("en"), "style.Width(width.Get)"},
		{"ThreadInfo-06", collaboration.detail("en"), "style.Width(380)"},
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
