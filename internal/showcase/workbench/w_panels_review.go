package workbench

import (
	"slices"
	"strings"

	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (p *c1PanelsState) changeFiles() []threadpanel.ChangeFile {
	if p.worktree == nil {
		return nil
	}
	return p.worktree.changes
}

func (p *c1PanelsState) findChangeFileForScope(locale string, scope threadpanel.ChangeScope, sha, filePath string) (threadpanel.ChangeFile, bool) {
	if scope == threadpanel.ChangeScopeCommit {
		for _, f := range p.commitChangeFiles(locale, sha) {
			if f.Path == filePath {
				return f, true
			}
		}
		return threadpanel.ChangeFile{}, false
	}
	for _, f := range p.changeFiles() {
		if f.Path == filePath {
			return f, true
		}
	}
	return threadpanel.ChangeFile{}, false
}

func (p *c1PanelsState) setFileStaged(path string, staged bool) {
	files := p.changeFiles()
	for i := range files {
		if files[i].Path == path && files[i].Staged != staged {
			files[i].Staged = staged
			p.publishWorkingChanges()
			return
		}
	}
}

func (p *c1PanelsState) replaceChanges(files []threadpanel.ChangeFile) {
	if p.worktree == nil {
		return
	}
	p.worktree.changes = files
	p.syncWorkingFiles()
}

func (p *c1PanelsState) syncWorkingFiles() {
	files := p.changeFiles()
	if !slices.ContainsFunc(files, func(file threadpanel.ChangeFile) bool { return file.Path == p.changes.SelectedPath }) {
		p.changes.SelectedPath = ""
	}
	p.rebuildFilesTree()
	p.filesChanged()
	p.publishWorkingChanges()
}

// The review and Git panels both project the same working changes. Publish
// from the edit itself, regardless of which view initiated it.
func (p *c1PanelsState) publishWorkingChanges() {
	p.changesChanged()
	p.gitChanged()
}

func (p *c1PanelsState) restoreFile(f threadpanel.ChangeFile) {
	if rec := p.files[f.Path]; rec != nil {
		rec.setContent(f.OldText)
	}
}

func (p *c1PanelsState) discardFileMatching(path, revision string, staged bool) bool {
	if p.changesScope != threadpanel.ChangeScopeUncommitted || p.hasFileDraft(path) {
		return false
	}
	files := p.changeFiles()
	for i, file := range files {
		if file.Path == path && file.Revision == revision && file.Staged == staged {
			p.restoreFile(file)
			p.replaceChanges(slices.Delete(files, i, i+1))
			return true
		}
	}
	return false
}

func (p *c1PanelsState) commitChangeFiles(locale, sha string) []threadpanel.ChangeFile {
	commits := p.worktree.commits(locale)
	var target *threadpanel.GitCommit
	for i := range commits {
		if commits[i].SHA == sha {
			target = &commits[i]
			break
		}
	}
	if target == nil && len(commits) > 0 {
		target = &commits[0]
	}
	if target == nil {
		return nil
	}
	rev := target.SHA
	if len(rev) > 7 {
		rev = rev[:7]
	}
	out := make([]threadpanel.ChangeFile, 0, len(target.Files))
	for _, f := range target.Files {
		oldText, newText := f.OldText, f.NewText
		if oldText == "" && newText == "" {
			oldText, newText = commitFilePreviewText(rev, f.Path)
		}
		out = append(out, threadpanel.ChangeFile{
			Path:     f.Path,
			Revision: "commit-" + rev,
			Staged:   false,
			IsTest:   strings.HasSuffix(f.Path, "_test.go"),
			Added:    f.Added,
			Deleted:  f.Deleted,
			OldText:  oldText,
			NewText:  newText,
			Language: f.Language,
		})
	}
	return out
}

func commitFilePreviewText(shortSHA, filePath string) (string, string) {
	switch filePath {
	case "internal/review/view.go":
		return "package review\n\n// Commit " + shortSHA + " baseline\nfunc PreserveLayout(open bool) bool {\n\treturn open\n}\n",
			"package review\n\n// Commit " + shortSHA + " snapshot (historical commit diff)\nfunc PreserveLayout(open bool, width float32) bool {\n\treturn open && width > 0\n}\n"
	case "internal/review/legacy.go":
		return "package review\n\n// Removed in commit " + shortSHA + "\nfunc legacyFlag() bool { return false }\n", ""
	default:
		return "// Baseline before commit " + shortSHA + ": " + filePath + "\n",
			"// Snapshot at commit " + shortSHA + ": " + filePath + "\n"
	}
}

func (p *c1PanelsState) changesData(locale string) threadpanel.ChangesData {
	if p.worktree == nil {
		return threadpanel.ChangesData{Scope: p.changesScope}
	}
	if p.changesScope == threadpanel.ChangeScopeCommit {
		sha := p.selectedCommitSHA
		if sha == "" {
			sha = p.git.SelectedSHA
		}
		return threadpanel.ChangesData{
			Scope:        threadpanel.ChangeScopeCommit,
			BaseLabel:    p.overview.Base,
			RootPath:     p.location.directory,
			Files:        p.commitChangeFiles(locale, sha),
			AllowStaging: false,
		}
	}
	return threadpanel.ChangesData{
		Scope:        p.changesScope,
		BaseLabel:    p.overview.Base,
		HeadLabel:    wbText(locale, "Worktree", "worktree"),
		RootPath:     p.location.directory,
		Files:        append([]threadpanel.ChangeFile(nil), p.changeFiles()...),
		AllowStaging: p.changesScope == threadpanel.ChangeScopeUncommitted,
		Notes:        append([]threadpanel.ChangeReviewNote(nil), p.changeNotes...),
	}
}
