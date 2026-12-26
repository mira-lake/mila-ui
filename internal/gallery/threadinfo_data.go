package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

type threadInfoCommit struct {
	SHA, Title string
	Minutes    int
}

var threadInfoCommits = []threadInfoCommit{
	{"b74e91a463197e9cc8f422b32ac083beb62cc841", "CommitLayout", 3},
	{"c31d7f29b70df5015a1cffde3963cb9169ed4d02", "CommitKeyboard", 12},
	{"a81e965d578adbf7933f6a259c59d98dbe3e6b5e", "CommitFilter", 28},
	{"8d9f1030ba725b94f9aefed869ca1e3802868f0e", "CommitRevision", 44},
	{"5c4602fe654b54ad3e3a1c1c5c788c24ae80a221", "CommitPersist", 63},
	{"31c92a7b9acb048f36a263dff19a22217c23a730", "CommitTests", 98},
	{"f209acd40132ae6ceded123ba90bd91c3fc3c118", "CommitModel", 143},
}

type threadInfoFile struct {
	Path           string
	Added, Deleted uint64
}

var threadInfoCommittedFiles = []threadInfoFile{
	{"internal/review/view.go", 88, 20},
	{"internal/review/state/store.go", 46, 8},
	{"internal/review/state/revision.go", 39, 6},
	{"internal/review/state/cache/filter.go", 22, 10},
	{"internal/review/tests/review_test.go", 65, 0},
	{"internal/review/legacy.go", 0, 18},
	{"docs/review.md", 58, 12},
}

var threadInfoWorkingFiles = []threadInfoFile{
	{"internal/review/view.go", 18, 4},
	{"internal/review/tests/keyboard_test.go", 21, 0},
	{"docs/review.md", 3, 5},
}

func threadInfoFileTotals(files []threadInfoFile) (added, deleted uint64) {
	for _, file := range files {
		added += file.Added
		deleted += file.Deleted
	}
	return added, deleted
}

type threadInfoCollaborator struct {
	ID, Parent, Title string
	Provider          func() *ui.SVG
	Tone              session.Tone
	Completed         bool
	Seconds           int
	TotalDuration     string
	Relation          session.CollabRelation
	Subscription      session.CollabSubscription
	DeliveryMode      session.CollabDeliveryMode
	Origin            session.CollabOrigin
	Runtime           session.RuntimeKind
	Worktree          string
}

func (item threadInfoCollaborator) elapsed(ticks int) string {
	if item.Completed || item.Seconds == 0 {
		return ""
	}
	return formatTurnElapsed(item.Seconds + ticks)
}

var threadInfoCollaborators = []threadInfoCollaborator{
	{
		ID: "revision", Title: "ChildRevision", Provider: brands.OpenAI,
		Tone: session.Running, Seconds: 72,
		Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionSubscribed,
		DeliveryMode: session.CollabDeliveryQueued, Runtime: session.RuntimeAgent, Worktree: "feat/review-markers",
	},
	{
		ID: "visual", Parent: "revision", Title: "TreeVisual", Provider: brands.Gemini,
		Tone: session.Idle, Completed: true, TotalDuration: "46s",
		Relation: session.CollabRelationSubagent, Subscription: session.CollabSubscriptionSubscribed,
		DeliveryMode: session.CollabDeliveryImmediate,
	},
	{
		ID: "keyboard", Parent: "revision", Title: "ChildKeyboard", Provider: brands.Claude,
		Tone: session.Running, Seconds: 54,
		Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionSubscribed,
		DeliveryMode: session.CollabDeliveryQueued, Runtime: session.RuntimeCLI,
	},
	{
		ID: "regression", Parent: "keyboard", Title: "TreeRegression", Provider: brands.OpenAI,
		Tone: session.Running, Seconds: 22,
		Relation: session.CollabRelationSubagent, Subscription: session.CollabSubscriptionSubscribed,
		DeliveryMode: session.CollabDeliveryImmediate,
	},
	{
		ID: "architecture", Title: "TreeArchitecture", Provider: brands.Claude,
		Tone: session.Waiting, Seconds: 38,
		Relation: session.CollabRelationSubagent, Subscription: session.CollabSubscriptionSubscribed,
		DeliveryMode: session.CollabDeliveryImmediate,
	},
	{
		ID: "terminology", Title: "TreeTerminology", Provider: brands.Kimi,
		Tone: session.Idle, Completed: true, TotalDuration: "31s",
		Relation: session.CollabRelationChildSession, Subscription: session.CollabSubscriptionUnwatched,
		Origin: session.CollabOriginFork, Runtime: session.RuntimeAgent,
	},
}

type threadInfoArtifactRevision struct {
	ID, Path string
	Minutes  int
}

type threadInfoArtifact struct {
	ID, Title, Kind, Source string
	Revisions               []threadInfoArtifactRevision
}

var threadInfoArtifacts = []threadInfoArtifact{
	{ID: "specification", Title: "ArtifactSpecification", Kind: "document", Source: "revision", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-spec-v1.md", Minutes: 52},
		{ID: "2", Path: "/workspace/atlas/deliverables/review-spec-v2.md", Minutes: 12},
	}},
	{ID: "keyboard-report", Title: "ArtifactKeyboard", Kind: "document", Source: "keyboard", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/keyboard-checklist.md", Minutes: 18},
	}},
	{ID: "screenshots", Title: "ArtifactScreenshots", Kind: "image", Source: "visual", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-screenshots.png", Minutes: 24},
	}},
	{ID: "preview", Title: "ArtifactPreview", Kind: "page", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-markers.html", Minutes: 8},
	}},
	{ID: "verification", Title: "ArtifactVerification", Kind: "data", Source: "regression", Revisions: []threadInfoArtifactRevision{
		{ID: "1", Path: "/workspace/atlas/deliverables/review-verification.json", Minutes: 3},
	}},
}

// Both supplied refs resolve to the same revision; the panel does no Git I/O.
var threadInfoComparison = struct {
	Revision string
	Behind   int
}{Revision: "a71c9e2", Behind: 2}

func threadInfoSampleNow() time.Time {
	return time.Date(2026, 11, 14, 18, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
}

func threadInfoComparisonLabel(language, ref string) string {
	return fmt.Sprintf(threadInfoText(language, "AheadBehind"), len(threadInfoCommits), threadInfoComparison.Behind, ref+" · "+threadInfoComparison.Revision)
}

func threadInfoCollaboratorByID(id string) threadInfoCollaborator {
	for _, item := range threadInfoCollaborators {
		if item.ID == id {
			return item
		}
	}
	return threadInfoCollaborator{}
}

func threadInfoChildren(id string) []string {
	var children []string
	for _, item := range threadInfoCollaborators {
		if item.Parent == id {
			children = append(children, item.ID)
		}
	}
	return children
}

func threadInfoDescendants(id string) int {
	total := 0
	for _, child := range threadInfoChildren(id) {
		total += 1 + threadInfoDescendants(child)
	}
	return total
}

func threadInfoArtifactKind(kind string) threadpanel.ArtifactKind {
	switch kind {
	case "image":
		return threadpanel.ArtifactKindImage
	case "page":
		return threadpanel.ArtifactKindPage
	case "data":
		return threadpanel.ArtifactKindData
	default:
		return threadpanel.ArtifactKindDoc
	}
}

func threadInfoOverviewData(locale string, now time.Time, extras bool) threadpanel.OverviewData {
	t := func(key string) string { return threadInfoText(locale, key) }

	collabs := make([]threadpanel.OverviewCollaborator, 0, len(threadInfoCollaborators))
	for _, item := range threadInfoCollaborators {
		var icon *ui.SVG
		if item.Provider != nil {
			icon = item.Provider()
		}
		collabs = append(collabs, threadpanel.OverviewCollaborator{
			ID:            item.ID,
			ParentID:      item.Parent,
			Title:         t(item.Title),
			ProviderIcon:  icon,
			Tone:          item.Tone,
			Completed:     item.Completed,
			Duration:      item.elapsed(0),
			TotalDuration: item.TotalDuration,
			Relation:      item.Relation,
			Subscription:  item.Subscription,
			DeliveryMode:  item.DeliveryMode,
			Origin:        item.Origin,
			Runtime:       item.Runtime,
			Worktree:      item.Worktree,
			DefaultOpen:   item.ID == "revision",
		})
	}

	commits := make([]threadpanel.GitCommit, 0, len(threadInfoCommits))
	for _, cm := range threadInfoCommits {
		commits = append(commits, threadpanel.GitCommit{
			SHA:       cm.SHA,
			Subject:   t(cm.Title),
			Author:    "Dev-01",
			Timestamp: now.Add(-time.Duration(cm.Minutes) * time.Minute),
		})
	}

	committedFiles := make([]threadpanel.GitCommitFile, 0, len(threadInfoCommittedFiles))
	for _, f := range threadInfoCommittedFiles {
		committedFiles = append(committedFiles, threadpanel.GitCommitFile{
			Path: f.Path, Added: f.Added, Deleted: f.Deleted,
		})
	}

	artifacts := make([]threadpanel.Artifact, 0, len(threadInfoArtifacts))
	for _, a := range threadInfoArtifacts {
		revs := make([]threadpanel.ArtifactRevision, 0, len(a.Revisions))
		for _, r := range a.Revisions {
			revs = append(revs, threadpanel.ArtifactRevision{
				ID:        r.ID,
				Path:      r.Path,
				UpdatedAt: now.Add(-time.Duration(r.Minutes) * time.Minute),
			})
		}
		artifacts = append(artifacts, threadpanel.Artifact{
			ID:          a.ID,
			Title:       t(a.Title),
			Kind:        threadInfoArtifactKind(a.Kind),
			SourceAgent: a.Source,
			Revisions:   revs,
		})
	}

	data := threadpanel.OverviewData{
		ParentOptions: []threadpanel.OverviewSelectOption{
			{ID: "none", Label: t("NoParent")},
			{ID: "review", Label: t("ParentTitle")},
		},
		NotifyOptions: []threadpanel.OverviewSelectOption{
			{ID: "changes", Label: t("OnChanges")},
			{ID: "off", Label: t("Off")},
		},
		Project:        "atlas-workspace",
		Environment:    "Worktree",
		Machine:        "Dev-01",
		Directory:      "/workspace/atlas/worktrees/review-markers",
		RootPath:       "/workspace/atlas",
		Branch:         "feature/review-markers",
		BaseOptions:    []threadpanel.OverviewSelectOption{{ID: "main", Label: "main"}, {ID: "origin/main", Label: "origin/main"}},
		BaseRevision:   threadInfoComparison.Revision,
		Ahead:          len(commits),
		Behind:         threadInfoComparison.Behind,
		Collaborators:  collabs,
		Commits:        commits,
		CommittedFiles: committedFiles,
		Artifacts:      artifacts,
		Now:            now,
	}

	if extras {
		data.PullRequest = t("PRValue")
		data.Automations = []threadpanel.OverviewAutomation{
			{ID: "nightly-review", Title: t("AutomationTitle"), Schedule: t("AutomationNext")},
		}
		data.Forks = []threadpanel.OverviewFork{
			{ID: "comparison", Title: t("ForkTitle"), UpdatedAt: now.Add(-4 * time.Minute)},
		}
		uncommitted := make([]threadpanel.GitCommitFile, 0, len(threadInfoWorkingFiles))
		for _, f := range threadInfoWorkingFiles {
			uncommitted = append(uncommitted, threadpanel.GitCommitFile{
				Path: f.Path, Added: f.Added, Deleted: f.Deleted,
			})
		}
		data.UncommittedFiles = uncommitted
	}
	return data
}
