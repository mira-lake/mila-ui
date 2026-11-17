package gallery

import "github.com/mira-lake/mila-ui/ui/status"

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
	return
}

type threadInfoCollaborator struct {
	ID, Parent, Title string
	Tone              status.SessionTone
}

var threadInfoCollaborators = []threadInfoCollaborator{
	{"revision", "", "ChildRevision", status.SessionAgents},
	{"visual", "revision", "TreeVisual", status.SessionIdle},
	{"keyboard", "revision", "ChildKeyboard", status.SessionAgents},
	{"regression", "keyboard", "TreeRegression", status.SessionRunning},
	{"architecture", "", "TreeArchitecture", status.SessionWaiting},
	{"terminology", "", "TreeTerminology", status.SessionIdle},
}
