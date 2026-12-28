// Package threadinfoexamples contains canonical, compilable Mila UI thread panel usage examples.
package threadinfoexamples

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// PanelState groups caller-owned per-panel states for thread info examples.
type PanelState struct {
	Overview      threadpanel.OverviewState
	Git           threadpanel.GitState
	Artifacts     threadpanel.ArtifactsState
	Collaboration threadpanel.CollaborationState
}

// PanelPrefs groups caller-owned persistent panel preferences.
type PanelPrefs struct {
	Collaboration threadpanel.CollaborationPrefs
}

// ThreadInfo01 demonstrates the thread overview panel with viewport-fitted sections
// and drill-down callbacks.
//
//mila:example ThreadPanel-01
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
//mila:example ThreadPanel-02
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
	// Retain state.Git per panel and call Reset on cleanup.
	ui.OnCleanup(state.Git.Reset)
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

// ThreadInfo04 demonstrates the multi-version deliverables browser panel.
//
//mila:example ThreadPanel-03
func ThreadInfo04(
	state *PanelState,
	data *ui.Signal[*threadpanel.ArtifactsData],
	selectArtifact func(string),
	openArtifactFile func(id, path string),
	jumpToTurn func(id, turnID string),
	selectArtifactVersion func(id, revID string),
) {
	// Retain state.Artifacts per panel and call Reset on cleanup.
	ui.OnCleanup(state.Artifacts.Reset)
	threadpanel.ArtifactsPanel(&state.Artifacts, data, threadpanel.ArtifactsOptions{
		Width:             360,
		OnSelect:          selectArtifact,
		OnOpenInWorkspace: openArtifactFile,
		OnJumpToTurn:      jumpToTurn,
		OnSelectVersion:   selectArtifactVersion,
	}).Key("thread-artifacts").Style(style.Width(360))
}

// ThreadInfo06 demonstrates the three-layer session collaboration lineage and subscription panel.
//
//mila:example ThreadPanel-04
func ThreadInfo06(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*threadpanel.CollaborationData],
	saveCollabPrefs func(threadpanel.CollaborationPrefs),
	focusMember, openMemberInMainTab func(string),
	toggleMemberSubscription func(id string, subscribed bool),
	stopSubscribedWorker func(string),
) {
	// Retain state.Collaboration per panel and call Reset on cleanup.
	ui.OnCleanup(state.Collaboration.Reset)
	threadpanel.CollaborationPanel(&state.Collaboration, data, threadpanel.CollaborationOptions{
		Prefs:                &prefs.Collaboration,
		OnPrefsChange:        saveCollabPrefs,
		OnOpen:               focusMember,
		OnOpenInTab:          openMemberInMainTab,
		OnToggleSubscription: toggleMemberSubscription,
		OnStop:               stopSubscribedWorker,
	}).Key("thread-collaboration").Style(style.Width(380))
}
