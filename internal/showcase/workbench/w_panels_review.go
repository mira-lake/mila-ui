package workbench

import (
	"strings"

	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (p *c1PanelsState) findChangeFileForScope(locale string, scope threadpanel.ChangeScope, sha, filePath string) (threadpanel.ChangeFile, bool) {
	if scope == threadpanel.ChangeScopeCommit {
		for _, f := range p.commitChangeFiles(locale, sha) {
			if f.Path == filePath {
				return f, true
			}
		}
		return threadpanel.ChangeFile{}, false
	}
	for _, f := range p.changeFiles {
		if f.Path == filePath {
			return f, true
		}
	}
	return threadpanel.ChangeFile{}, false
}

func (p *c1PanelsState) setFileStaged(path string, staged bool) {
	for i := range p.changeFiles {
		if p.changeFiles[i].Path == path {
			p.changeFiles[i].Staged = staged
		}
	}
}

func (p *c1PanelsState) replaceChanges(files []threadpanel.ChangeFile) {
	p.changeFiles = files
	if p.worktree != nil {
		p.worktree.dirtyFiles = len(files)
	}
	for _, file := range files {
		if file.Path == p.changes.SelectedPath {
			return
		}
	}
	p.changes.SelectedPath = ""
}

func (p *c1PanelsState) discardFile(path string) {
	if p.changesScope != threadpanel.ChangeScopeUncommitted {
		return
	}
	kept := make([]threadpanel.ChangeFile, 0, len(p.changeFiles))
	for _, f := range p.changeFiles {
		if f.Path != path {
			kept = append(kept, f)
		}
	}
	p.replaceChanges(kept)
}

func (p *c1PanelsState) discardFileMatching(path, revision string, staged bool) bool {
	if p.changesScope != threadpanel.ChangeScopeUncommitted {
		return false
	}
	removed := false
	kept := make([]threadpanel.ChangeFile, 0, len(p.changeFiles))
	for _, f := range p.changeFiles {
		if !removed && f.Path == path && f.Revision == revision && f.Staged == staged {
			removed = true
			continue
		}
		kept = append(kept, f)
	}
	if !removed {
		return false
	}
	p.replaceChanges(kept)
	return true
}

func (p *c1PanelsState) commitChangeFiles(locale, sha string) []threadpanel.ChangeFile {
	commits := p.commits(locale)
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
		Files:        append([]threadpanel.ChangeFile(nil), p.changeFiles...),
		AllowStaging: p.changesScope == threadpanel.ChangeScopeUncommitted,
		Notes:        append([]threadpanel.ChangeReviewNote(nil), p.changeNotes...),
	}
}
