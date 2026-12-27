package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
)

// resolveViewportFitHeight returns the committed height of handle when positive,
// falling back to the current context window height before layout commits.
func resolveViewportFitHeight(handle ui.Element) float32 {
	c := ui.Current()
	boundsH := handle.Bounds().H
	if threadcore.IsFinitePositive(boundsH) {
		return boundsH
	}
	winH := c.Size().Peek().Height
	return threadcore.ResolvePanelHeight(boundsH, winH)
}

func overviewVisibleTreeRows(files []GitCommitFile) int {
	return threadcore.OverviewVisibleTreeRows(len(files), func(i int) string {
		return files[i].Path
	})
}

func overviewCountVisibleCollaborators(state *OverviewState, idx threadcore.OverviewCollabIndex) int {
	return threadcore.CountVisibleOverviewCollabs(idx, func(id string) bool {
		return state.CollaborationOpen[id] != nil && *state.CollaborationOpen[id]
	})
}

func overviewMetadataRowCount(state *OverviewState, data OverviewData) int {
	return len(data.Metadata) + threadcore.OverviewMetadataRowCount(threadcore.OverviewMetadataCounts{
		HasParentOptions: len(data.ParentOptions) > 0,
		ParentID:         state.Parent,
		HasProject:       data.Project != "",
		HasEnvironment:   data.Environment != "",
		HasMachine:       data.Machine != "",
		HasDirectory:     data.Directory != "",
		HasBranch:        data.Branch != "",
		HasBaseOptions:   len(data.BaseOptions) > 0,
		Ahead:            data.Ahead,
		Behind:           data.Behind,
		HasPullRequest:   data.PullRequest != "",
	})
}

func applyOverviewViewportFit(state *OverviewState, data OverviewData, includeArtifacts bool, getCollabIdx func() threadcore.OverviewCollabIndex, availH float32, artifactSearch bool, artifactCount int, collabSearch bool) {
	if availH <= 0 {
		return
	}

	autoOpen := false
	if len(data.Automations) > 0 {
		autoOpen = *state.ensureOpenFlag("automations", true)
	}
	collabOpen := *state.ensureOpenFlag("collaboration", true)
	collabVisible := 0
	if collabOpen {
		collabVisible = overviewCountVisibleCollaborators(state, getCollabIdx())
	}
	forksOpen := false
	if len(data.Forks) > 0 {
		forksOpen = *state.ensureOpenFlag("forks", true)
	}
	uncommittedOpen := false
	uncommittedRows := 0
	if len(data.UncommittedFiles) > 0 {
		uncommittedOpen = *state.ensureOpenFlag("uncommitted", true)
		if uncommittedOpen {
			uncommittedRows = overviewVisibleTreeRows(data.UncommittedFiles)
		}
	}

	commitsOpen := state.ensureOpenFlag("commits", false)
	filesOpen := state.ensureOpenFlag("files", false)
	var artifactsOpen *bool
	if includeArtifacts {
		artifactsOpen = state.ensureOpenFlag("artifacts", false)
	}

	limits := threadcore.ComputeOverviewViewportFit(threadcore.OverviewViewportFitInput{
		AvailH:              availH,
		MetaRows:            overviewMetadataRowCount(state, data),
		AutomationsCount:    len(data.Automations),
		AutomationsOpen:     autoOpen,
		AutomationsExpanded: state.Expanded["automations"],
		CollabOpen:          collabOpen,
		CollabVisibleRows:   collabVisible,
		CollabSearchOpen:    collabSearch,
		ForksCount:          len(data.Forks),
		ForksOpen:           forksOpen,
		ForksExpanded:       state.Expanded["forks"],
		UncommittedCount:    len(data.UncommittedFiles),
		UncommittedOpen:     uncommittedOpen,
		UncommittedTreeRows: uncommittedRows,
		CommitsCount:        len(data.Commits),
		CommitsOpen:         commitsOpen,
		CommitsManual:       state.userToggled["commits"] || state.Expanded["commits"],
		CommitsExpanded:     state.Expanded["commits"],
		CommitsLimit:        state.autoCommitsLimit,
		FilesCount:          len(data.CommittedFiles),
		FilesOpen:           filesOpen,
		FilesManual:         state.userToggled["files"] || state.FilesExpanded["files"],
		FilesTreeRowsFor: func(shown int) int {
			return overviewVisibleTreeRows(data.CommittedFiles[:shown])
		},
		IncludeArtifacts:  includeArtifacts,
		ArtifactsCount:    artifactCount,
		ArtifactsOpen:     artifactsOpen,
		ArtifactsManual:   state.userToggled["artifacts"] || state.Expanded["artifacts"] || artifactSearch,
		ArtifactsExpanded: state.Expanded["artifacts"],
		ArtifactsLimit:    state.autoArtifactsLimit,
		ArtifactSearch:    artifactSearch,
	})
	// Manual sections have no new quota. Keep the preview size so List can
	// offer its collapse button and restore the same rows after expansion.
	if !state.userToggled["commits"] {
		state.autoCommitsLimit = limits.Commits
	}
	state.autoFilesLimit = limits.Files
	if !state.userToggled["artifacts"] {
		state.autoArtifactsLimit = limits.Artifacts
	}
}
