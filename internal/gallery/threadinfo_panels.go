package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

type threadInfoGitModel struct {
	State      threadpanel.GitState
	BaseBranch string
	Scenario   *ui.Signal[string]
	Files      []threadpanel.GitFileSelection
	Wide       *ui.Signal[bool]
	Feedback   *ui.Signal[string]
	rev        *ui.Signal[uint64]
	Now        time.Time
	inited     bool
}

func (m *threadInfoGitModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.BaseBranch = "main"
	m.Scenario = ui.NewSignal("uncommitted")
	m.Wide = ui.NewSignal(false)
	m.Feedback = ui.NewSignal("")
	m.rev = ui.NewSignal(uint64(0))
	m.Now = threadInfoSampleNow()
	m.Files = []threadpanel.GitFileSelection{
		{Path: "internal/review/view.go", Staged: true, Added: 14, Deleted: 4},
		{Path: "internal/review/scope.go", Staged: false, Added: 11, Deleted: 0},
		{Path: "internal/review/state/store.go", Staged: false, Added: 9, Deleted: 2},
		{Path: "docs/review.md", Staged: false, Added: 8, Deleted: 3},
	}
	if m.State.SelectedSHA == "" && len(threadInfoCommits) > 0 {
		m.State.SelectedSHA = threadInfoCommits[0].SHA
	}
}

func (m *threadInfoGitModel) toggleCommitFile(filePath string, included bool) {
	for i := range m.Files {
		if m.Files[i].Path == filePath {
			m.Files[i].Staged = included
		}
	}
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
}

func (m *threadInfoGitModel) data(locale string) threadpanel.GitData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }

	commits := make([]threadpanel.GitCommit, 0, len(threadInfoCommits))
	for i, cm := range threadInfoCommits {
		var files []threadpanel.GitCommitFile
		if i < len(threadInfoCommittedFiles) {
			f := threadInfoCommittedFiles[i]
			cf := threadpanel.GitCommitFile{Path: f.Path, Added: f.Added, Deleted: f.Deleted}
			if i == 0 {
				cf.Language = "go"
				cf.OldText = "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n"
				cf.NewText = "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n"
			}
			files = append(files, cf)
		}
		if i == 0 {
			files = append(files,
				threadpanel.GitCommitFile{
					Path: "internal/review/state/store.go", Added: 46, Deleted: 8, Language: "go",
					OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n",
					NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n",
				},
				threadpanel.GitCommitFile{
					Path: "docs/review.md", Added: 58, Deleted: 12, Language: "markdown",
					OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
					NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\n",
				},
			)
		}
		commits = append(commits, threadpanel.GitCommit{
			SHA:       cm.SHA,
			Subject:   t(cm.Title),
			Author:    "Dev-01",
			Timestamp: m.Now.Add(-time.Duration(cm.Minutes) * time.Minute),
			Files:     files,
		})
	}

	var addedTotal, deletedTotal uint64
	for _, f := range m.Files {
		addedTotal += f.Added
		deletedTotal += f.Deleted
	}

	data := threadpanel.GitData{
		Branch:     "feature/review-markers",
		BaseBranch: m.BaseBranch,
		BaseOptions: []threadpanel.GitBranchOption{
			{ID: "main", Label: "main", Meta: threadInfoComparison.Revision},
			{ID: "origin/main", Label: "origin/main", Meta: threadInfoComparison.Revision},
		},
		Commits: commits,
		Now:     m.Now,
	}

	pushAction := threadpanel.GitMenuAction{ID: "push", Label: t("GitActionPush"), Command: "git push", Icon: icons.Upload()}
	fetchAction := threadpanel.GitMenuAction{ID: "fetch", Label: t("GitActionFetch"), Command: "git fetch", Icon: icons.RefreshCw()}
	pullAction := threadpanel.GitMenuAction{ID: "pull", Label: t("GitActionPull"), Command: "git pull", Icon: icons.Download()}
	stashAction := threadpanel.GitMenuAction{ID: "stash", Label: t("GitActionStash"), Command: "git stash", Icon: icons.Archive(), Section: 1}
	discardAction := threadpanel.GitMenuAction{
		ID:           "discard",
		Label:        t("GitActionDiscard"),
		Command:      "git checkout -- .",
		Icon:         icons.Trash2(),
		Danger:       true,
		Section:      2,
		HoldDuration: 600 * time.Millisecond,
	}

	switch m.Scenario.Get() {
	case "ahead":
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = len(commits)
		data.Behind = 0
		data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "push", Label: t("GitActionPush")}
		data.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "create-pr", Label: t("GitActionCreatePR")}
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonNoRemoteUpdates")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	case "behind":
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = 0
		data.Behind = 3
		data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "pull", Label: t("GitActionPull")}
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonNoLocalCommits")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	case "conflict":
		data.SyncState = threadpanel.GitSyncConflict
		data.Ahead = len(commits)
		data.Behind = 2
		data.SyncWarning = t("GitConflictWarning")
		data.PrimaryAction = threadpanel.GitPrimaryAction{
			ID:             "continue-rebase",
			Label:          t("GitActionContinueRebase"),
			Disabled:       true,
			DisabledReason: t("GitConflictReason"),
		}
		data.SecondaryAction = &threadpanel.GitPrimaryAction{ID: "resolve-ai", Label: t("GitActionAskAIResolve")}
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonResolveConflict")
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonResolveConflict")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonResolveConflict")
	case "synced":
		data.SyncState = threadpanel.GitSyncEven
		data.Ahead = 0
		data.Behind = 0
		data.Commits = nil
		pushAction.Disabled = true
		pushAction.Reason = t("GitReasonNoLocalCommits")
		pullAction.Disabled = true
		pullAction.Reason = t("GitReasonNoRemoteUpdates")
		stashAction.Disabled = true
		stashAction.Reason = t("GitReasonCleanTree")
		discardAction.Disabled = true
		discardAction.Reason = t("GitReasonCleanTree")
	default: // "uncommitted"
		data.SyncState = threadpanel.GitSyncAheadBehind
		data.Ahead = len(commits)
		data.Behind = threadInfoComparison.Behind
		data.ChangedCount = len(m.Files)
		data.AddedLines = addedTotal
		data.DeletedLines = deletedTotal
		data.ShowCommitBox = true
		if m.Files != nil {
			data.CommitFiles = make([]threadpanel.GitFileSelection, len(m.Files))
			copy(data.CommitFiles, m.Files)
		}
		data.PrimaryAction = threadpanel.GitPrimaryAction{ID: "commit", Label: t("GitActionCommit")}
	}
	data.MenuActions = []threadpanel.GitMenuAction{pushAction, fetchAction, pullAction, stashAction, discardAction}
	return data
}

func renderThreadInfoGitPanel(m *threadInfoGitModel, available, height float32) ui.Element {
	m.init()
	locale := ui.Current().Locale
	return threadInfoFrame(available, height, false, threadInfoWidth(m.Wide, 780), func(width func() float32) {
		var dataSig *ui.Signal[*threadpanel.GitData]
		type gitKey struct {
			locale   string
			scenario string
			rev      uint64
		}
		ui.Watch(func() gitKey {
			return gitKey{locale(), m.Scenario.Get(), m.rev.Get()}
		}, func(k, _ gitKey) {
			next := new(m.data(k.locale))
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		isWide := ui.NewMemo(func() bool { return width() >= threadpanel.WideSplitThreshold })
		ui.DynamicOn(isWide.Get, func(wide bool) {
			var w float32
			if wide {
				w = threadpanel.WideSplitThreshold
			}
			threadpanel.GitPanel(&m.State, dataSig, threadpanel.GitOptions{
				Width: w,
				OnSelectBase: func(ref string) {
					m.BaseBranch = ref
					m.rev.Set(m.rev.Peek() + 1)
					m.Feedback.Set("base -> " + ref)
				},
				ValidateCommitMessage: func(message string) string {
					if strings.TrimSpace(message) == "" {
						return threadInfoText(locale(), "GitDisabledHint")
					}
					return ""
				},
				OnPrimaryAction: func(id, message string) {
					if id == "commit" {
						trimmed := strings.TrimSpace(message)
						if trimmed == "" {
							return
						}
						m.State.CommitMessage = ""
						id += ": " + trimmed
					}
					m.Feedback.Set(id)
				},
				OnSecondaryAction: m.Feedback.Set,
				OnGenerateCommitMessage: func() {
					m.State.CommitMessage = threadInfoText(locale(), "GitGeneratedMessage")
					m.Feedback.Set("generate-message")
					m.State.Refresh()
				},
				OnToggleCommitFile: func(path string, included bool) {
					m.toggleCommitFile(path, included)
					m.Feedback.Set(fmt.Sprintf("toggle %s=%v", path, included))
				},
				OnMenuAction:   m.Feedback.Set,
				OnOpenChanges:  setText(m.Feedback, "open-changes"),
				OnSelectCommit: func(sha string) { m.Feedback.Set("select " + sha) },
				OnOpenCommitFile: func(sha, path string) {
					m.Feedback.Set(sha[:min(7, len(sha))] + " · " + path)
				},
				OnOpenCommitDiff: func(sha string) {
					m.Feedback.Set("open-diff · " + sha[:min(7, len(sha))])
				},
			}).Key("thread-git")
		})
	})
}

type threadInfoChangeSet struct {
	files    []threadpanel.ChangeFile
	notes    []threadpanel.ChangeReviewNote
	revision *ui.Signal[int]
}

type threadInfoChangesModel struct {
	State    threadpanel.ChangesState
	Prefs    threadpanel.ChangesPrefs
	Scope    *ui.Signal[string]
	changes  map[threadpanel.ChangeScope]*threadInfoChangeSet
	NoteSeq  int
	Wide     *ui.Signal[bool]
	Feedback *ui.Signal[string]
	rev      *ui.Signal[uint64]
	inited   bool
}

func (m *threadInfoChangesModel) init() {
	if m.inited {
		return
	}
	m.inited = true
	m.Scope = ui.NewSignal(string(threadpanel.ChangeScopeUncommitted))
	m.Wide = ui.NewSignal(false)
	m.Feedback = ui.NewSignal("")
	m.rev = ui.NewSignal(uint64(0))
	files := []threadpanel.ChangeFile{
		{
			Path: "internal/review/view.go", Revision: "rev-1", Staged: true, Added: 14, Deleted: 4, Language: "go",
			OldText: "package review\n\nfunc MarkViewed(path string) bool {\n\tif path == \"\" {\n\t\treturn false\n\t}\n\treturn store.Set(path, true)\n}\n",
			NewText: "package review\n\n// MarkViewed binds viewed status to the file's content revision.\nfunc MarkViewed(path, rev string) bool {\n\tif path == \"\" || rev == \"\" {\n\t\treturn false\n\t}\n\treturn store.SetRevision(path, rev)\n}\n",
		},
		{
			Path: "internal/review/scope.go", Kind: threadpanel.ChangeFileAdded, Revision: "rev-1", Staged: false, Added: 11, Deleted: 0, Language: "go",
			OldText: "",
			NewText: "package review\n\n// ScopeSummary returns a concise comparison header for the active range.\nfunc ScopeSummary(base, head string) string {\n\tif base == \"\" || head == \"\" {\n\t\treturn base + head\n\t}\n\treturn base + \" → \" + head\n}\n",
		},
		{
			Path: "internal/review/state/store.go", Revision: "rev-1", Staged: false, Added: 9, Deleted: 2, Language: "go",
			OldText: "package state\n\ntype Store struct {\n\tviewed map[string]bool\n}\n\nfunc (s *Store) IsViewed(path string) bool {\n\treturn s.viewed[path]\n}\n",
			NewText: "package state\n\ntype Store struct {\n\tviewed map[string]string\n}\n\n// IsViewed returns true only while the recorded revision still matches.\nfunc (s *Store) IsViewed(path, rev string) bool {\n\tif rev == \"\" {\n\t\treturn false\n\t}\n\treturn s.viewed[path] == rev\n}\n",
		},
		{
			Path: "internal/review/tests/keyboard_test.go", Revision: "rev-1", Staged: false, IsTest: true, Added: 16, Deleted: 0, Language: "go",
			OldText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {}\n",
			NewText: "package review_test\n\nimport \"testing\"\n\nfunc TestFocusOrder(t *testing.T) {\n\t// Verify Viewed toggle preserves focus order.\n\tstate := newFixture()\n\tstate.ToggleViewed(\"internal/review/view.go\", \"rev-1\")\n\tif !state.TreeFocused() {\n\t\tt.Fatal(\"tree lost focus after toggle\")\n\t}\n}\n",
		},
		{
			Path: "docs/review.md", Revision: "rev-1", Staged: false, Added: 8, Deleted: 3, Language: "markdown",
			OldText: "# Review Workflow\n\nViewed markers stay checked across edits.\n",
			NewText: "# Review Workflow\n\nViewed markers bind to each file's revision token.\nWhen the working tree updates a file, its marker resets automatically.\n",
		},
		{
			Path: "go.sum", Revision: "rev-1", Staged: false, IsGenerated: true, Added: 2, Deleted: 1,
			OldText: "example.com/mod v1.0.0 h1:oldhash=\n",
			NewText: "example.com/mod v1.1.0 h1:newhash=\nexample.com/mod v1.1.0/go.mod h1:modhash=\n",
		},
	}
	m.changes = make(map[threadpanel.ChangeScope]*threadInfoChangeSet)
	for _, scope := range []threadpanel.ChangeScope{
		threadpanel.ChangeScopeUncommitted, threadpanel.ChangeScopeBranch,
		threadpanel.ChangeScopeTurn, threadpanel.ChangeScopeCommit,
	} {
		m.changes[scope] = &threadInfoChangeSet{files: cloneChangeFiles(files), revision: ui.NewSignal(1)}
	}
	m.State.SelectedPath = files[0].Path
}

func cloneChangeFiles(files []threadpanel.ChangeFile) []threadpanel.ChangeFile {
	if files == nil {
		return nil
	}
	out := make([]threadpanel.ChangeFile, len(files))
	copy(out, files)
	return out
}

func cloneChangeReviewNotes(notes []threadpanel.ChangeReviewNote) []threadpanel.ChangeReviewNote {
	if notes == nil {
		return nil
	}
	out := make([]threadpanel.ChangeReviewNote, len(notes))
	copy(out, notes)
	return out
}

func (m *threadInfoChangesModel) bumpRevision() {
	m.init()
	set := m.changes[threadpanel.ChangeScope(m.Scope.Peek())]
	if len(set.files) == 0 {
		return
	}
	next := set.revision.Peek() + 1
	rev := fmt.Sprintf("rev-%d", next)
	set.dropFileNotes(set.files[0])
	set.files[0].Revision = rev
	set.revision.Set(next)
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
	m.Feedback.Set("revision -> " + rev)
}

func (set *threadInfoChangeSet) dropFileNotes(file threadpanel.ChangeFile) {
	kept := set.notes[:0]
	for _, note := range set.notes {
		if note.Path == file.Path && (note.Staged == nil || *note.Staged == file.Staged) {
			continue
		}
		kept = append(kept, note)
	}
	clear(set.notes[len(kept):])
	set.notes = kept
}

func (m *threadInfoChangesModel) setStaged(path string, staged bool) {
	if threadpanel.ChangeScope(m.Scope.Peek()) != threadpanel.ChangeScopeUncommitted {
		return
	}
	set := m.changes[threadpanel.ChangeScopeUncommitted]
	for i, f := range set.files {
		if f.Path != path || f.Staged == staged {
			continue
		}
		set.files[i].Staged = staged
		for i, note := range set.notes {
			if note.Path == path && note.Staged != nil && *note.Staged == f.Staged {
				set.notes[i].Staged = &staged
			}
		}
		action := "unstage "
		if staged {
			action = "stage "
		}
		m.Feedback.Set(action + path)
		if m.rev != nil {
			m.rev.Set(m.rev.Peek() + 1)
		}
		m.State.Refresh()
		return
	}
}

func (m *threadInfoChangesModel) addNote(note threadpanel.ChangeReviewNote) {
	m.NoteSeq++
	if note.ID == "" {
		note.ID = fmt.Sprintf("note-%d", m.NoteSeq)
	}
	set := m.changes[threadpanel.ChangeScope(m.Scope.Peek())]
	set.notes = append(set.notes, note)
	m.Feedback.Set(fmt.Sprintf("added note %s (%s:%d)", note.ID, note.Path, note.Line))
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoChangesModel) deleteNote(id string) {
	set := m.changes[threadpanel.ChangeScope(m.Scope.Peek())]
	kept := set.notes[:0]
	for _, n := range set.notes {
		if n.ID != id {
			kept = append(kept, n)
		}
	}
	clear(set.notes[len(kept):])
	set.notes = kept
	m.Feedback.Set("deleted note " + id)
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoChangesModel) sendNotes(notes []threadpanel.ChangeReviewNote) {
	sent := make(map[string]bool, len(notes))
	for _, note := range notes {
		sent[note.ID] = true
	}
	set := m.changes[threadpanel.ChangeScope(m.Scope.Peek())]
	kept := set.notes[:0]
	for _, n := range set.notes {
		if !sent[n.ID] {
			kept = append(kept, n)
		}
	}
	clear(set.notes[len(kept):])
	set.notes = kept
	m.Feedback.Set(fmt.Sprintf("sent %d notes", len(notes)))
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoChangesModel) discardFile(target threadpanel.ChangeFile) {
	if threadpanel.ChangeScope(m.Scope.Peek()) != threadpanel.ChangeScopeUncommitted {
		return
	}
	set := m.changes[threadpanel.ChangeScopeUncommitted]
	i := -1
	for idx, f := range set.files {
		if f == target {
			i = idx
			break
		}
	}
	if i < 0 {
		return
	}
	set.dropFileNotes(target)
	copy(set.files[i:], set.files[i+1:])
	clear(set.files[len(set.files)-1:])
	set.files = set.files[:len(set.files)-1]
	if m.State.SelectedPath == target.Path {
		m.State.SelectedPath = ""
		if len(set.files) > 0 {
			m.State.SelectedPath = set.files[0].Path
		}
	}
	m.Feedback.Set("discarded " + target.Path)
	if m.rev != nil {
		m.rev.Set(m.rev.Peek() + 1)
	}
	m.State.Refresh()
}

func (m *threadInfoChangesModel) data(locale string) threadpanel.ChangesData {
	scope := threadpanel.ChangeScope(m.Scope.Get())
	set := m.changes[scope]
	headLabel := ""
	if scope != threadpanel.ChangeScopeCommit {
		headLabel = threadInfoText(locale, "ChangesHeadWorktree")
	}
	return threadpanel.ChangesData{
		Scope: scope, BaseLabel: "main", HeadLabel: headLabel, RootPath: "/workspace/atlas",
		Files: cloneChangeFiles(set.files), Notes: cloneChangeReviewNotes(set.notes),
		AllowStaging: scope == threadpanel.ChangeScopeUncommitted,
	}
}

func renderThreadInfoChangesPanel(m *threadInfoChangesModel, available, height float32) ui.Element {
	m.init()
	locale := ui.Current().Locale
	return threadInfoFrame(available, height, false, threadInfoWidth(m.Wide, 880), func(_ func() float32) {
		confirmDiscard := m.discardDialog()
		var dataSig *ui.Signal[*threadpanel.ChangesData]
		type changesKey struct {
			locale string
			scope  string
			rev    uint64
		}
		ui.Watch(func() changesKey {
			return changesKey{locale(), m.Scope.Get(), m.rev.Get()}
		}, func(k, _ changesKey) {
			next := new(m.data(k.locale))
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		ui.DynamicOn(func() bool {
			return threadpanel.ChangeScope(m.Scope.Get()) == threadpanel.ChangeScopeUncommitted
		}, func(allowStaging bool) {
			opts := threadpanel.ChangesOptions{
				Prefs:         &m.Prefs,
				OnPrefsChange: func(next threadpanel.ChangesPrefs) { m.Prefs = next },
				OnScopeChange: func(scope threadpanel.ChangeScope) {
					m.Scope.Set(string(scope))
					m.Feedback.Set("scope -> " + string(scope))
				},
				OnSelectFile: func(path string) { m.Feedback.Set("select " + path) },
				OnViewedChange: func(path, rev string, viewed bool) {
					m.Feedback.Set(fmt.Sprintf("viewed=%v (%s@%s)", viewed, path, rev))
				},
				OnAttachToChat: func(ref threadpanel.ChangeSelectionRef) {
					if ref.StartLine > 0 {
						m.Feedback.Set(fmt.Sprintf("attach %s:L%d-L%d", ref.Path, ref.StartLine, ref.EndLine))
					} else {
						m.Feedback.Set("attach " + ref.Path)
					}
				},
				OnAddNote: m.addNote,
				OnSendNoteNow: func(note threadpanel.ChangeReviewNote) {
					m.Feedback.Set(fmt.Sprintf("sent note (%s:%d): %s", note.Path, note.Line, note.Body))
				},
				OnDeleteNote:      m.deleteNote,
				OnSendNotes:       m.sendNotes,
				OnOpenInWorkspace: func(path string) { m.Feedback.Set("open " + path) },
				OnOpenExternal:    func(path string) { m.Feedback.Set("external " + path) },
			}
			if allowStaging {
				opts.OnStageFile = func(path string) { m.setStaged(path, true) }
				opts.OnUnstageFile = func(path string) { m.setStaged(path, false) }
				opts.OnRevertFile = func(path string) {
					cur := dataSig.Peek()
					if cur == nil || !cur.AllowStaging {
						return
					}
					for _, file := range cur.Files {
						if file.Path == path {
							confirmDiscard(cur.Scope, file)
							return
						}
					}
				}
			}
			threadpanel.ChangesPanel(&m.State, dataSig, opts).Key("thread-changes")
		})
	})
}

// A confirmation belongs to one mounted panel and one revision of its file.
func (m *threadInfoChangesModel) discardDialog() func(threadpanel.ChangeScope, threadpanel.ChangeFile) {
	open := ui.NewSignal(false)
	pending := ui.NewSignalFunc(&threadpanel.ChangeFile{}, func(a, b *threadpanel.ChangeFile) bool { return *a == *b })
	var scope threadpanel.ChangeScope
	hidden := ui.Current().WindowHidden()
	ui.Watch(hidden.Get, func(hide, _ bool) {
		if hide {
			open.Set(false)
		}
	})
	description := threadInfoLabel("ChangesDiscardDesc")
	surface.AlertDialog(open, surface.DialogOptions{
		Title:       threadInfoLabel("ChangesDiscardTitle"),
		Description: func() string { return fmt.Sprintf(description(), pending.Get().Path) },
		Icon:        icons.TriangleAlert(), Width: 420,
	}, nil, func() {
		button.ActionGroup().Children(func() {
			button.Button(threadInfoLabel("ChangesDiscardCancel"), button.Options{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("cancel").AutoFocus().OnClick(setFlag(open, false))
			button.Button(threadInfoLabel("ChangesDiscardConfirm"), button.Options{
				Style: button.Style{Variant: button.Danger, Size: button.Small},
			}).Key("confirm").OnClick(func() {
				if open.Peek() && !hidden.Peek() && scope == threadpanel.ChangeScope(m.Scope.Peek()) {
					m.discardFile(*pending.Peek())
				}
				open.Set(false)
			})
		})
	}, ui.NewScrollState())
	return func(current threadpanel.ChangeScope, file threadpanel.ChangeFile) {
		scope = current
		pending.Set(new(file))
		open.Set(true)
	}
}

type threadInfoArtifactsModel struct {
	State    threadpanel.ArtifactsState
	Wide     *ui.Signal[bool]
	Feedback *ui.Signal[string]
	Now      time.Time
}

func (m *threadInfoArtifactsModel) init() {
	if m.Wide != nil {
		return
	}
	m.Wide = ui.NewSignal(false)
	m.Feedback = ui.NewSignal("")
	if m.Now.IsZero() {
		m.Now = threadInfoSampleNow()
	}
	if m.State.SelectedID == "" {
		m.State.SelectedID = "specification"
	}
}

func (m *threadInfoArtifactsModel) data(locale string) threadpanel.ArtifactsData {
	m.init()
	t := func(key string) string { return threadInfoText(locale, key) }
	return threadpanel.ArtifactsData{
		Now: m.Now,
		Items: []threadpanel.Artifact{
			{
				ID:           "specification",
				Title:        t("ArtifactSpecification"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  t("ChildRevision"),
				SourceTurnID: "turn-14",
				TurnExcerpt:  t("ArtifactsTurnExcerpt"),
				SiblingIDs:   []string{"verification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-spec-v1.md",
						SizeLabel: "4.2 KB",
						UpdatedAt: m.Now.Add(-52 * time.Minute),
						Content:   "# Review Markers v1\n\nInitial draft covering per-file checkboxes.\n\n- Stores viewed state by path only.\n- Resets on branch switch.\n",
					},
					{
						ID:        "2",
						Path:      "/workspace/atlas/deliverables/review-spec-v2.md",
						SizeLabel: "6.8 KB",
						UpdatedAt: m.Now.Add(-12 * time.Minute),
						Content:   "# Review Markers v2\n\nRevision-bound viewed state for desktop review panels.\n\n## Guarantees\n\n- **Revision binding**: marks reset automatically when file content changes.\n- **Keyboard focus**: toggling `Viewed` retains tree selection.\n- **Adaptive layout**: switches to split layout at `>= 520` DIP.\n",
					},
				},
			},
			{
				ID:           "keyboard-report",
				Title:        t("ArtifactKeyboard"),
				Kind:         threadpanel.ArtifactKindDoc,
				SourceAgent:  t("ChildKeyboard"),
				SourceTurnID: "turn-13",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/keyboard-checklist.md",
						SizeLabel: "3.1 KB",
						UpdatedAt: m.Now.Add(-18 * time.Minute),
						Content:   "# Keyboard Checklist\n\n- Arrow keys navigate rows without prematurely opening detail views.\n- `Enter` opens the focused deliverable and `Escape` dismisses popovers.\n",
					},
				},
			},
			{
				ID:           "verification",
				Title:        t("ArtifactVerification"),
				Kind:         threadpanel.ArtifactKindData,
				SourceAgent:  t("TreeRegression"),
				SourceTurnID: "turn-14",
				TurnExcerpt:  t("ArtifactsTurnExcerpt"),
				SiblingIDs:   []string{"specification"},
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-verification.json",
						SizeLabel: "1.9 KB",
						UpdatedAt: m.Now.Add(-3 * time.Minute),
						Language:  "json",
						Content:   "{\n  \"suite\": \"threadpanel\",\n  \"themes\": [\"light\", \"dark\", \"black\"],\n  \"widths\": [340, 760],\n  \"passed\": 24,\n  \"failed\": 0\n}\n",
					},
				},
			},
			{
				ID:           "screenshots",
				Title:        t("ArtifactScreenshots"),
				Kind:         threadpanel.ArtifactKindImage,
				SourceAgent:  t("TreeVisual"),
				SourceTurnID: "turn-11",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-screenshots.png",
						SizeLabel: "312 KB",
						UpdatedAt: m.Now.Add(-24 * time.Minute),
						Summary:   t("ArtifactsImageSummary"),
					},
				},
			},
			{
				ID:           "preview",
				Title:        t("ArtifactPreview"),
				Kind:         threadpanel.ArtifactKindPage,
				SourceTurnID: "turn-12",
				Revisions: []threadpanel.ArtifactRevision{
					{
						ID:        "1",
						Path:      "/workspace/atlas/deliverables/review-markers.html",
						SizeLabel: "48 KB",
						UpdatedAt: m.Now.Add(-8 * time.Minute),
						Summary:   t("ArtifactsPageSummary"),
					},
				},
			},
		},
	}
}

func renderThreadInfoArtifactsPanel(m *threadInfoArtifactsModel, available, height float32) ui.Element {
	m.init()
	locale := ui.Current().Locale
	return threadInfoFrame(available, height, false, threadInfoWidth(m.Wide, 780), func(width func() float32) {
		var dataSig *ui.Signal[*threadpanel.ArtifactsData]
		ui.Watch(locale, func(lang, _ string) {
			next := new(m.data(lang))
			if dataSig == nil {
				dataSig = ui.NewSignal(next)
			} else {
				dataSig.Set(next)
			}
		})
		isWide := ui.NewMemo(func() bool { return width() >= threadpanel.WideSplitThreshold })
		ui.DynamicOn(isWide.Get, func(wide bool) {
			w := float32(360)
			if wide {
				w = threadpanel.WideSplitThreshold
			}
			threadpanel.ArtifactsPanel(&m.State, dataSig, threadpanel.ArtifactsOptions{
				Width:             w,
				OnSelect:          func(id string) { m.Feedback.Set("select " + id) },
				OnOpenInWorkspace: func(id, path string) { m.Feedback.Set(fmt.Sprintf("open %s (%s)", id, path)) },
				OnJumpToTurn:      func(id, turnID string) { m.Feedback.Set(fmt.Sprintf("jump %s -> %s", id, turnID)) },
				OnSelectVersion:   func(id, revID string) { m.Feedback.Set(fmt.Sprintf("%s -> v%s", id, revID)) },
			}).Key("thread-artifacts")
		})
	})
}

func (s *State) threadInfoGitModel() *threadInfoGitModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoGits[1]
	}
	return &s.ThreadInfoGits[0]
}

func (s *State) threadInfoChangesModel() *threadInfoChangesModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoChanges[1]
	}
	return &s.ThreadInfoChanges[0]
}

func (s *State) threadInfoArtifactsModel() *threadInfoArtifactsModel {
	if s.Browser.ModuleStageOnly {
		return &s.ThreadInfoArtifacts[1]
	}
	return &s.ThreadInfoArtifacts[0]
}

func (s *State) threadInfoGitDetail() documentDetail {
	return s.threadInfoGitModel().detail(s.locale)
}

func (m *threadInfoGitModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "git-panel", Title: threadInfoText(locale, "GitTitle"),
		Preview: func(available float32) { renderThreadInfoGitPanel(m, available, 620) },
		Settings: func() {
			language := ui.Current().Locale
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				threadInfoWideSetting(m.Wide)
				segmented.Segmented(m.Scenario, func() []segmented.SegmentOption {
					lang := language()
					return []segmented.SegmentOption{
						{ID: "uncommitted", Label: threadInfoText(lang, "GitScenarioUncommitted")},
						{ID: "ahead", Label: threadInfoText(lang, "GitScenarioAhead")},
						{ID: "behind", Label: threadInfoText(lang, "GitScenarioBehind")},
						{ID: "conflict", Label: threadInfoText(lang, "GitScenarioConflict")},
						{ID: "synced", Label: threadInfoText(lang, "GitScenarioSynced")},
					}
				}, segmented.Options{Label: threadInfoLabel("GitScenario"), Size: button.Small}).Key("git-scenario")
			})
		},
		Feedback: threadInfoFeedback("GitFeedback", m.Feedback.Get),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		BuildCode: func() string {
			return threadInfoPanelCode(m.Wide.Get(), 360, 560, 780, func(width string) string {
				return fmt.Sprintf(`snapshot := gitData(%q) // threadpanel.GitData
data := ui.NewSignal[*threadpanel.GitData](&snapshot)
threadpanel.GitPanel(&state.Git, data, threadpanel.GitOptions{
    Width: %s,
    OnSelectBase: selectBase,
    ValidateCommitMessage: func(message string) string {
        if strings.TrimSpace(message) == "" {
            return %q
        }
        return ""
    },
    OnPrimaryAction: runGitAction,
    OnSecondaryAction: runSecondaryAction,
    OnGenerateCommitMessage: generateMessage,
    OnToggleCommitFile: toggleCommitFile,
    OnMenuAction: runMenuAction,
    OnOpenChanges: openChangesPanel,
    OnSelectCommit: selectCommit,
    OnOpenCommitFile: openCommitFile,
    OnOpenCommitDiff: openCommitDiff,
}).Key("thread-git")`, m.Scenario.Get(), width, threadInfoText(locale, "GitDisabledHint"))
			})
		},
	}
}

func (s *State) threadInfoChangesDetail() documentDetail {
	return s.threadInfoChangesModel().detail(s.locale)
}

func (m *threadInfoChangesModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "changes-panel", Title: threadInfoText(locale, "ChangesTitle"),
		Preview: func(available float32) { renderThreadInfoChangesPanel(m, available, 620) },
		Settings: func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				threadInfoWideSetting(m.Wide)
				button.Button(threadInfoLabel("ChangesBumpRevision"), button.Options{
					Style: button.Style{Size: button.Small},
				}).Key("bump-rev").OnClick(m.bumpRevision)
			})
		},
		Feedback: threadInfoFeedback("ChangesFeedback", m.Feedback.Get),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		BuildCode: func() string {
			scope := threadpanel.ChangeScope(m.Scope.Get())
			worktree := ""
			if scope == threadpanel.ChangeScopeUncommitted {
				worktree = `
    OnStageFile: stageFile,
    OnUnstageFile: unstageFile,
    OnRevertFile: confirmRevert,`
			}
			return threadInfoPanelCode(m.Wide.Get(), 360, 560, 880, func(width string) string {
				return fmt.Sprintf(`snapshot := changesData(%q, "rev-%d") // threadpanel.ChangesData
data := ui.NewSignal[*threadpanel.ChangesData](&snapshot)
threadpanel.ChangesPanel(&state.Changes, data, threadpanel.ChangesOptions{
    Width: %s,
    Prefs: &prefs.Changes,
    OnPrefsChange: saveChangesPrefs,
    OnScopeChange: setScope,
    OnSelectFile: selectFile,%s
    OnViewedChange: markViewed,
    OnAttachToChat: attachSelection,
    OnAddNote: addNote,
    OnSendNoteNow: sendNote,
    OnDeleteNote: deleteNote,
    OnSendNotes: sendNotesToChat,
    OnOpenInWorkspace: openFile,
    OnOpenExternal: revealFile,
}).Key("thread-changes")`, scope, m.changes[scope].revision.Get(), width, worktree)
			})
		},
	}
}

func (s *State) threadInfoArtifactsDetail() documentDetail {
	return s.threadInfoArtifactsModel().detail(s.locale)
}

func (m *threadInfoArtifactsModel) detail(locale string) documentDetail {
	m.init()
	stage := documentStage{
		ID: "artifacts-panel", Title: threadInfoText(locale, "ArtifactsTitle"),
		Preview: func(available float32) { renderThreadInfoArtifactsPanel(m, available, 620) },
		Settings: func() {
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				threadInfoWideSetting(m.Wide)
			})
		},
		Feedback: threadInfoFeedback("ArtifactsFeedback", m.Feedback.Get),
	}
	return documentDetail{
		Stages: []documentStage{stage},
		BuildCode: func() string {
			return threadInfoPanelCode(m.Wide.Get(), 360, 560, 780, func(width string) string {
				return fmt.Sprintf(`snapshot := threadpanel.ArtifactsData{
    Items: []threadpanel.Artifact{{ID: "specification", Title: "Review Markers"}},
}
data := ui.NewSignal(&snapshot)
threadpanel.ArtifactsPanel(&state.Artifacts, data, threadpanel.ArtifactsOptions{
    Width: %s,
    OnSelect: selectArtifact,
    OnOpenInWorkspace: openArtifactFile,
    OnJumpToTurn: jumpToTurn,
    OnSelectVersion: selectArtifactVersion,
}).Key("thread-artifacts")`, width)
			})
		},
	}
}
