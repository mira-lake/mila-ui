// Package threadinfoexamples contains canonical, compilable Mila UI thread panel usage examples.
package threadinfoexamples

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

// PanelState groups caller-owned per-panel states for thread info examples.
type PanelState struct {
	Overview      threadpanel.OverviewState
	Git           threadpanel.GitState
	Changes       threadpanel.ChangesState
	Artifacts     threadpanel.ArtifactsState
	Files         threadpanel.FilesState
	Collaboration threadpanel.CollaborationState
}

// PanelPrefs groups caller-owned persistent panel preferences.
type PanelPrefs struct {
	Changes       threadpanel.ChangesPrefs
	Files         threadpanel.FilesPrefs
	Collaboration threadpanel.CollaborationPrefs
}

// ThreadInfo01 demonstrates the thread overview panel with viewport-fitted sections
// and drill-down callbacks.
//
//mila:example ThreadInfo-01
func ThreadInfo01(
	state *PanelState,
	data *ui.Signal[*threadpanel.OverviewData],
	openSession func(string),
	openGitPanel, openChangesPanel, openArtifactsPanel func(),
) {
	// Retain state.Overview per panel and publish host snapshots through data.
	threadpanel.Overview(&state.Overview, data, threadpanel.OverviewOptions{
		FitViewport:     true,
		OnOpenSession:   openSession,
		OnOpenGit:       openGitPanel,
		OnOpenChanges:   openChangesPanel,
		OnOpenArtifacts: openArtifactsPanel,
	}).Key("thread-overview").Style(style.MaxWidth(420))
}

// ThreadInfo02 demonstrates the Git status and commit history panel with commit
// message validation, partial file picking, and overflow actions.
//
//mila:example ThreadInfo-02
func ThreadInfo02(
	state *PanelState,
	data *ui.Signal[*threadpanel.GitData],
	selectBase func(string),
	runGitAction func(id, message string),
	runSecondaryAction func(string),
	generateMessage func(),
	toggleCommitFile func(path string, included bool),
	runMenuAction func(string),
	openChangesPanel func(),
	selectCommit func(string),
	openCommitFile func(sha, path string),
	openCommitDiff func(string),
) {
	// Retain state.Git per panel and call Close on cleanup.
	ui.OnCleanup(state.Git.Close)
	threadpanel.GitPanel(&state.Git, data, threadpanel.GitOptions{
		Width:        360,
		OnSelectBase: selectBase,
		ValidateCommitMessage: func(message string) string {
			if strings.TrimSpace(message) == "" {
				return "Enter a commit message first"
			}
			return ""
		},
		OnPrimaryAction:         runGitAction,
		OnSecondaryAction:       runSecondaryAction,
		OnGenerateCommitMessage: generateMessage,
		OnToggleCommitFile:      toggleCommitFile,
		OnMenuAction:            runMenuAction,
		OnOpenChanges:           openChangesPanel,
		OnSelectCommit:          selectCommit,
		OnOpenCommitFile:        openCommitFile,
		OnOpenCommitDiff:        openCommitDiff,
	}).Key("thread-git").Style(style.Width(360))
}

// ThreadInfo03 demonstrates the revision-bound Changes review panel with staging,
// viewed tracking, and review note workflows.
//
//mila:example ThreadInfo-03
func ThreadInfo03(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*threadpanel.ChangesData],
	saveChangesPrefs func(threadpanel.ChangesPrefs),
	setScope func(threadpanel.ChangeScope),
	selectFile, stageFile, unstageFile, confirmRevert func(string),
	markViewed func(path, revision string, viewed bool),
	attachSelection func(threadpanel.ChangeSelectionRef),
	addNote, sendNote func(threadpanel.ChangeReviewNote),
	deleteNote func(string),
	sendNotesToChat func([]threadpanel.ChangeReviewNote),
	openFile, revealFile func(string),
) {
	// Retain state.Changes per panel and publish revision-stamped snapshots through data.
	threadpanel.ChangesPanel(&state.Changes, data, threadpanel.ChangesOptions{
		Width:             360,
		Prefs:             &prefs.Changes,
		OnPrefsChange:     saveChangesPrefs,
		OnScopeChange:     setScope,
		OnSelectFile:      selectFile,
		OnStageFile:       stageFile,
		OnUnstageFile:     unstageFile,
		OnRevertFile:      confirmRevert,
		OnViewedChange:    markViewed,
		OnAttachToChat:    attachSelection,
		OnAddNote:         addNote,
		OnSendNoteNow:     sendNote,
		OnDeleteNote:      deleteNote,
		OnSendNotes:       sendNotesToChat,
		OnOpenInWorkspace: openFile,
		OnOpenExternal:    revealFile,
	}).Key("thread-changes").Style(style.Width(360))
}

// ThreadInfo04 demonstrates the multi-version deliverables browser panel.
//
//mila:example ThreadInfo-04
func ThreadInfo04(
	state *PanelState,
	data *ui.Signal[*threadpanel.ArtifactsData],
	selectArtifact func(string),
	openArtifactFile func(id, path string),
	jumpToTurn func(id, turnID string),
	selectArtifactVersion func(id, revID string),
) {
	// Retain state.Artifacts per panel and call Close on cleanup.
	ui.OnCleanup(state.Artifacts.Close)
	threadpanel.ArtifactsPanel(&state.Artifacts, data, threadpanel.ArtifactsOptions{
		Width:             360,
		OnSelect:          selectArtifact,
		OnOpenInWorkspace: openArtifactFile,
		OnJumpToTurn:      jumpToTurn,
		OnSelectVersion:   selectArtifactVersion,
	}).Key("thread-artifacts").Style(style.Width(360))
}

// ThreadInfo05 demonstrates a responsive workspace FilesPanel sized to its enclosing slot.
//
//mila:example ThreadInfo-05
func ThreadInfo05(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*threadpanel.FilesData],
	saveFilesPrefs func(threadpanel.FilesPrefs),
	selectFile, closeFile func(string),
	closeFiles func([]string),
	openFileInMainTab, showCopiedPath func(string),
	markDraft, saveFile func(path, content string),
	openLink func(string),
) {
	// Retain state.Files per panel and call Close on cleanup.
	ui.OnCleanup(state.Files.Close)
	slot := ui.Column().Style(style.Size(style.Fill), style.Align(style.Center))
	size := slot.Size()
	slot.Children(func() {
		width := ui.NewMemo(func() float32 {
			return min(float32(760), max(float32(380), size.Get().Width-24))
		})
		threadpanel.FilesPanel(&state.Files, data, threadpanel.FilesOptions{
			Prefs:         &prefs.Files,
			OnPrefsChange: saveFilesPrefs,
			ReadOnly:      prop.False,
			OnSelectFile:  selectFile,
			OnCloseFile:   closeFile,
			OnCloseFiles:  closeFiles,
			OnOpenInTab:   openFileInMainTab,
			OnCopyPath:    showCopiedPath,
			OnChange:      markDraft,
			OnSave:        saveFile,
			OnLink:        openLink,
		}).Key("thread-files").Style(style.Width(width.Get))
	})
}

// ThreadInfo06 demonstrates the three-layer session collaboration lineage and subscription panel.
//
//mila:example ThreadInfo-06
func ThreadInfo06(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*threadpanel.CollaborationData],
	saveCollabPrefs func(threadpanel.CollaborationPrefs),
	focusMember, openMemberInMainTab func(string),
	toggleMemberSubscription func(id string, subscribed bool),
	stopSubscribedWorker func(string),
) {
	// Retain state.Collaboration per panel and call Close on cleanup.
	ui.OnCleanup(state.Collaboration.Close)
	threadpanel.CollaborationPanel(&state.Collaboration, data, threadpanel.CollaborationOptions{
		Prefs:                &prefs.Collaboration,
		OnPrefsChange:        saveCollabPrefs,
		OnOpen:               focusMember,
		OnOpenInTab:          openMemberInMainTab,
		OnToggleSubscription: toggleMemberSubscription,
		OnStop:               stopSubscribedWorker,
	}).Key("thread-collaboration").Style(style.Width(380))
}
