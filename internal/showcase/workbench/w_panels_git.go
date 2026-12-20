package workbench

import (
	"fmt"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func (p *c1PanelsState) resolvedCommitSHA(locale, sha string) string {
	if sha == "" {
		sha = p.selectedCommitSHA
	}
	if sha == "" {
		sha = p.git.SelectedSHA
	}
	if sha == "" {
		if commits := p.worktree.commits(locale); len(commits) > 0 {
			sha = commits[0].SHA
		}
	}
	return sha
}

func (p *c1PanelsState) commitChanges(locale, message string) {
	hasStaged := false
	for _, f := range p.changeFiles() {
		if f.Staged {
			hasStaged = true
			break
		}
	}
	if p.worktree.commitFiles(locale, message, hasStaged) {
		p.didCommit()
	}
}

// The sidebar can commit a checkout before its first visit. Only notify an
// inspector if it already exists, and leave the active selection untouched.
func (s *State) commitWorktree(locale string, key navParentKey) {
	m := s.nav.worktreeMeta[key]
	if !m.commitFiles(locale, wbText(locale, "提交当前改动", "Commit changes"), false) {
		return
	}
	if p := s.checkouts[key]; p != nil {
		p.didCommit()
	}
	s.workspaceChanged()
}

func (p *c1PanelsState) selectHead() {
	sha := sampleHeadSHA
	if commits := p.worktree.gitCommits; len(commits) != 0 {
		sha = commits[0].SHA
	}
	p.git.SelectedSHA = sha
	p.selectedCommitSHA = sha
}

func (p *c1PanelsState) didCommit() {
	p.git.CommitMessage = ""
	p.selectHead()
	// A sidebar commit bypasses the panel's own button and its input refresh.
	p.git.Refresh()
	p.syncWorkingFiles()
}

func (m *worktreeMeta) commitFiles(locale, message string, stagedOnly bool) bool {
	subject := strings.TrimSpace(message)
	if subject == "" || m == nil || len(m.changes) == 0 {
		return false
	}
	m.commits(locale)
	var committed []threadpanel.GitCommitFile
	var remaining []threadpanel.ChangeFile
	for _, f := range m.changes {
		if !stagedOnly || f.Staged {
			committed = append(committed, threadpanel.GitCommitFile{
				Path:     f.Path,
				Added:    f.Added,
				Deleted:  f.Deleted,
				OldText:  f.OldText,
				NewText:  f.NewText,
				Language: f.Language,
			})
		} else {
			remaining = append(remaining, f)
		}
	}
	if len(committed) == 0 {
		return false
	}
	m.gitCommitSeq++
	// Keep the first sample ID stable and distinguish later diffs by
	// the seven-character revision shown on tabs.
	sha := fmt.Sprintf("e9%05x%033x", m.gitCommitSeq-1, m.gitCommitSeq)
	entry := threadpanel.GitCommit{
		SHA:       sha,
		ShortSHA:  sha[:7],
		Subject:   subject,
		Author:    "Dev-01",
		Timestamp: sampleWorkspaceTime(),
		Files:     committed,
	}
	m.gitCommits = append([]threadpanel.GitCommit{entry}, m.gitCommits...)
	m.ahead++
	m.unmergedCommits++
	m.changes = remaining
	return true
}

func (m *worktreeMeta) commits(locale string) []threadpanel.GitCommit {
	if m == nil {
		return nil
	}
	if len(m.gitCommits) == 0 {
		m.gitCommits = sampleCommits(locale, sampleWorkspaceTime())
		m.gitCommitLocale = locale
		return m.gitCommits
	}
	if m.gitCommitLocale != locale {
		seeded := sampleCommits(locale, sampleWorkspaceTime())
		bySHA := make(map[string]string, len(seeded))
		for _, cm := range seeded {
			bySHA[cm.SHA] = cm.Subject
		}
		m.gitCommits = append([]threadpanel.GitCommit(nil), m.gitCommits...)
		for i := range m.gitCommits {
			if subj, ok := bySHA[m.gitCommits[i].SHA]; ok {
				m.gitCommits[i].Subject = subj
			}
		}
		m.gitCommitLocale = locale
	}
	return m.gitCommits
}

func (m *worktreeMeta) remoteActions(locale string) (threadpanel.GitPrimaryAction, []threadpanel.GitMenuAction) {
	var primary threadpanel.GitPrimaryAction
	if !m.hasRemote {
		return primary, nil
	}
	fetch := threadpanel.GitMenuAction{ID: "fetch", Label: wbText(locale, "获取远端", "Fetch"), Command: "git fetch", Icon: icons.RefreshCw()}
	if !m.hasUpstream {
		primary = threadpanel.GitPrimaryAction{ID: "publish", Label: wbText(locale, "发布分支", "Publish branch")}
		return primary, []threadpanel.GitMenuAction{
			{ID: primary.ID, Label: primary.Label, Command: "git push -u", Icon: icons.Upload()}, fetch,
		}
	}
	push := threadpanel.GitMenuAction{ID: "push", Label: wbText(locale, "推送分支", "Push branch"), Command: "git push", Icon: icons.Upload()}
	if m.ahead > 0 {
		primary = threadpanel.GitPrimaryAction{
			ID:    "push",
			Label: wbText(locale, fmt.Sprintf("推送到远端 (%d)", m.ahead), fmt.Sprintf("Push to remote (%d)", m.ahead)),
		}
	} else {
		push.Disabled = true
		push.Reason = wbText(locale, "没有待推送的提交", "No commits to push")
		if m.behind > 0 {
			primary = threadpanel.GitPrimaryAction{
				ID:    "pull",
				Label: wbText(locale, fmt.Sprintf("拉取并同步 (%d)", m.behind), fmt.Sprintf("Pull updates (%d)", m.behind)),
			}
		}
	}
	return primary, []threadpanel.GitMenuAction{
		push, fetch,
		{ID: "pull", Label: wbText(locale, "拉取更新", "Pull"), Command: "git pull", Icon: icons.Download()},
	}
}

func (p *c1PanelsState) gitData(locale string) threadpanel.GitData {
	if p.worktree == nil {
		return threadpanel.GitData{}
	}
	commits := p.worktree.commits(locale)
	var added, deleted uint64
	commitFiles := make([]threadpanel.GitFileSelection, 0, len(p.worktree.changes))
	for _, f := range p.worktree.changes {
		added += f.Added
		deleted += f.Deleted
		commitFiles = append(commitFiles, threadpanel.GitFileSelection{
			Path:    f.Path,
			Staged:  f.Staged,
			Added:   f.Added,
			Deleted: f.Deleted,
		})
	}

	primary, actions := p.worktree.remoteActions(locale)
	showCommitBox := len(commitFiles) > 0
	if showCommitBox {
		primary = threadpanel.GitPrimaryAction{
			ID:    "commit",
			Label: wbText(locale, "保存并提交", "Commit changes"),
		}
	}

	syncState := threadpanel.GitSyncAheadBehind
	if p.worktree.ahead == 0 && p.worktree.behind == 0 {
		syncState = threadpanel.GitSyncEven
	}
	noChangesReason := ""
	if !showCommitBox {
		noChangesReason = wbText(locale, "当前没有未提交改动", "No uncommitted changes")
	}

	var options []threadpanel.GitBranchOption
	for _, ref := range p.bases.choices() {
		options = append(options, threadpanel.GitBranchOption{ID: ref, Label: ref, Meta: "a71c9e2"})
	}
	return threadpanel.GitData{
		Branch:        p.location.branch,
		BaseBranch:    p.overview.Base,
		BaseOptions:   options,
		SyncState:     syncState,
		Ahead:         p.worktree.ahead,
		Behind:        p.worktree.behind,
		ChangedCount:  len(commitFiles),
		AddedLines:    added,
		DeletedLines:  deleted,
		ShowCommitBox: showCommitBox,
		CommitFiles:   commitFiles,
		PrimaryAction: primary,
		MenuActions: append(actions,
			threadpanel.GitMenuAction{ID: "stash", Label: wbText(locale, "Stash 变更", "Stash changes"), Command: "git stash", Icon: icons.Archive(), Section: 1, Disabled: !showCommitBox, Reason: noChangesReason},
			threadpanel.GitMenuAction{ID: "discard", Label: wbText(locale, "放弃全部未提交改动", "Discard all changes"), Command: "git checkout -- .", Icon: icons.Trash2(), Section: 2, Danger: true, HoldDuration: 600 * time.Millisecond, Disabled: !showCommitBox, Reason: noChangesReason},
		),
		Commits: commits,
		Now:     p.now,
	}
}

func (p *c1PanelsState) gitAction(id string) {
	if p.worktree == nil {
		return
	}
	// Fetch refreshes the panel without integrating any incoming commits.
	switch id {
	case "pull":
		if p.worktree.hasRemote && p.worktree.hasUpstream {
			p.worktree.behind = 0
		}
	case "publish", "push":
		p.worktree.pushBranch()
	case "stash":
		p.replaceChanges(nil)
		return
	case "discard":
		for _, file := range p.worktree.changes {
			p.restoreFile(file)
		}
		p.replaceChanges(nil)
		return
	}
	p.gitChanged()
}
