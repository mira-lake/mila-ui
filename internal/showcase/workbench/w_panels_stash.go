package workbench

import (
	"path"
	"slices"
	"time"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (p *c1PanelsState) appendWorkingActions(actions []threadpanel.GitMenuAction, locale string) []threadpanel.GitMenuAction {
	_, reason := p.workingFiles(locale, false)
	actions = append(actions, threadpanel.GitMenuAction{
		ID: "stash", Label: wbText(locale, "收起改动（Stash）", "Stash changes"),
		Command: "git stash", Icon: icons.Archive(), Section: 1, Disabled: reason != "", Reason: reason,
	})
	if len(p.worktree.stashes) > 0 {
		_, blocked := p.workingFiles(locale, true)
		actions = append(actions, threadpanel.GitMenuAction{
			ID: "stash-pop", Label: wbText(locale, "恢复上次收起的改动", "Restore stashed changes"),
			Command: "git stash pop --index", Icon: icons.ArchiveRestore(), Section: 1, Disabled: blocked != "", Reason: blocked,
		})
	}
	return append(actions, threadpanel.GitMenuAction{
		ID: "discard", Label: wbText(locale, "放弃全部未提交改动", "Discard all changes"),
		Command: "git checkout -- .", Icon: icons.Trash2(), Section: 2, Disabled: reason != "", Reason: reason,
		Danger: true, HoldDuration: 600 * time.Millisecond,
	})
}

// Validate every target both when building the menu and when executing the
// action. A clean tree can still contain a newer commit to a stashed path.
func (p *c1PanelsState) workingFiles(locale string, restore bool) ([]threadpanel.ChangeFile, string) {
	files := p.changeFiles()
	if restore {
		if len(files) != 0 {
			return nil, wbText(locale, "请先提交或收起当前改动", "Commit or stash current changes first")
		}
		if p.worktree == nil || len(p.worktree.stashes) == 0 {
			return nil, wbText(locale, "没有可恢复的改动", "No stashed changes")
		}
		stack := p.worktree.stashes
		files = stack[len(stack)-1]
	} else if len(files) == 0 {
		return nil, wbText(locale, "当前没有未提交改动", "No uncommitted changes")
	}
	for _, f := range files {
		expected := f.NewText
		if restore {
			expected = f.OldText
		}
		rec := p.files[f.Path]
		if rec == nil || rec.readOnly || rec.content != expected {
			name := path.Base(f.Path)
			return nil, wbText(locale, name+" 已变化，无法直接替换", name+" has changed")
		}
		if reason := p.draftBlockReason(locale, f.Path); reason != "" {
			return nil, reason
		}
	}
	return files, ""
}

func (p *c1PanelsState) draftBlockReason(locale, filePath string) string {
	if p.hasFileDraft(filePath) {
		name := path.Base(filePath)
		return wbText(locale, "请先保存 "+name, "Save edits to "+name+" first")
	}
	return ""
}

func (p *c1PanelsState) clearWorkingChanges(stash bool) {
	files, _ := p.workingFiles("", false)
	if len(files) == 0 {
		return
	}
	if stash {
		// Transfer ownership of this slice. Future edits start a new one.
		p.worktree.stashes = append(p.worktree.stashes, files)
	}
	for _, f := range files {
		p.restoreFile(f)
	}
	p.replaceChanges(nil)
}

func (p *c1PanelsState) restoreStash() {
	files, _ := p.workingFiles("", true)
	if len(files) == 0 {
		return
	}
	for i, f := range files {
		rec := p.files[f.Path]
		rec.setContent(f.NewText)
		files[i].Revision = rec.changeRevision()
	}
	stack := p.worktree.stashes
	p.worktree.stashes = slices.Delete(stack, len(stack)-1, len(stack))
	p.replaceChanges(files)
}
