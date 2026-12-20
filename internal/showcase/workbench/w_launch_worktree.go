package workbench

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func (s *State) launchWorktreePath(proj projectRecord, nodeID, slug string) string {
	projSlug := proj.effectiveSlug()
	nodePath := "~/workspaces/" + projSlug
	if host, ok := findNodeHost(s.nodes, nodeID); ok {
		nodePath = joinNodeWorkspacePath(host.DefaultRoot, projSlug)
	}
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.Path) != "" {
		nodePath = b.Path
	}
	if hasWindowsDrivePrefix(nodePath) || strings.Contains(nodePath, `\`) || s.projectMgr.ensureFS().styleForNode(nodeID) == pathpicker.PathStyleWindows {
		return `~\worktrees\` + projSlug + `\` + slug
	}
	return "~/worktrees/" + projSlug + "/" + slug
}

func (s *State) worktreeBranchExists(proj projectRecord, nodeID, branch string) bool {
	caseInsensitive := s.projectMgr.ensureFS().styleForNode(nodeID) == pathpicker.PathStyleWindows
	match := func(existing string) bool {
		if existing == branch {
			return true
		}
		return caseInsensitive && strings.EqualFold(existing, branch)
	}
	if navProj := s.nav.findProjectByID(proj.ID); navProj != nil {
		for _, wt := range navProj.Worktrees {
			if match(wt.Branch) {
				return true
			}
		}
	}
	for _, b := range proj.Nodes {
		for _, wt := range b.Worktrees {
			if match(wt.Branch) {
				return true
			}
		}
	}
	return false
}

func (s *State) worktreePathOccupiedOnNode(nodeID, wtPath string) bool {
	fs := s.projectMgr.ensureFS()
	for _, p := range s.projectRecords {
		for _, b := range p.Nodes {
			if b.NodeID != nodeID {
				continue
			}
			if strings.TrimSpace(b.Path) != "" && fs.samePathOnNode(nodeID, b.Path, wtPath) {
				return true
			}
			for _, wt := range b.Worktrees {
				if strings.TrimSpace(wt.Path) != "" && fs.samePathOnNode(nodeID, wt.Path, wtPath) {
					return true
				}
			}
		}
	}
	for _, meta := range s.nav.worktreeMeta {
		if meta != nil && meta.node == nodeID && strings.TrimSpace(meta.path) != "" && fs.samePathOnNode(nodeID, meta.path, wtPath) {
			return true
		}
	}
	return false
}

func (s *State) uniqueAutoWorktreeBranch(proj projectRecord, nodeID string) string {
	candidate := s.newSession.autoWorktreeBranch(proj)
	name := candidate
	for n := 2; ; n++ {
		slug := sanitizeWorktreeSlug(name)
		wtPath := s.launchWorktreePath(proj, nodeID, slug)
		if !s.worktreeBranchExists(proj, nodeID, name) && !s.worktreePathOccupiedOnNode(nodeID, wtPath) {
			return name
		}
		name = fmt.Sprintf("%s-%d", candidate, n)
	}
}

func (s *State) resolveLaunchNewWorktreeNameAndPath(proj projectRecord, nodeID, locale string) (name, wtPath, errMsg string) {
	ns := &s.newSession
	prefix := normalizeProjectPrefix(proj.Prefix, proj.Name)
	raw := strings.TrimSpace(ns.newWorktreeName)
	if raw == "" || raw == prefix+"-" {
		name = s.uniqueAutoWorktreeBranch(proj, nodeID)
		slug := sanitizeWorktreeSlug(name)
		return name, s.launchWorktreePath(proj, nodeID, slug), ""
	}
	if s.worktreeBranchExists(proj, nodeID, raw) {
		return "", "", wbText(locale,
			fmt.Sprintf("分支「%s」已存在，请更换分支名", raw),
			fmt.Sprintf("Branch \"%s\" already exists; choose a different name", raw))
	}
	slug := sanitizeWorktreeSlug(raw)
	wtPath = s.launchWorktreePath(proj, nodeID, slug)
	if s.worktreePathOccupiedOnNode(nodeID, wtPath) {
		return "", "", wbText(locale,
			fmt.Sprintf("Worktree 目录「%s」已被占用，请更换分支名", wtPath),
			fmt.Sprintf("Worktree directory \"%s\" is already in use; choose a different name", wtPath))
	}
	return raw, wtPath, ""
}

func (s *State) resolveOrCreateLaunchWorktree(proj projectRecord, nodeID, locale string) (wtID, branch, dir, baseRef, errMsg string) {
	ns := &s.newSession
	navProj := s.nav.findProjectByID(proj.ID)
	if navProj == nil {
		return "", "", "", "", ""
	}
	defaultBranch := projectDefaultBranchOnNode(proj, nodeID)
	projSlug := proj.effectiveSlug()
	nodePath := "~/workspaces/" + projSlug
	if host, ok := findNodeHost(s.nodes, nodeID); ok {
		nodePath = joinNodeWorkspacePath(host.DefaultRoot, projSlug)
	}
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.Path) != "" {
		nodePath = b.Path
	}

	hasRemote := strings.TrimSpace(proj.RemoteURL) != ""
	chosenDriftBase := ns.driftBaselineID

	if !projectNodeUnborn(proj, nodeID) && ns.worktreeTarget == launchWorktreeNew {
		name, wtPath, errText := s.resolveLaunchNewWorktreeNameAndPath(proj, nodeID, locale)
		if errText != "" {
			return "", "", "", "", errText
		}
		slug := sanitizeWorktreeSlug(name)
		s.nav.nextSeq++
		wtID = fmt.Sprintf("%s-wt-%d", proj.ID, s.nav.nextSeq)
		baseChoice := ns.newWorktreeBase
		if baseChoice == "" {
			baseChoice = chosenDriftBase
		}
		baseRef = resolveWorktreeBaseRef(baseChoice, defaultBranch, hasRemote)

		navProj.Worktrees = append(navProj.Worktrees, sidebar.WorkspaceWorktree{
			ID:       wtID,
			Branch:   name,
			Node:     nodeID,
			Primary:  false,
			Expanded: true,
		})
		s.nav.setWorktreeMeta(navParentKey{proj.ID, wtID}, &worktreeMeta{
			baseRef:     baseRef,
			hasRemote:   hasRemote,
			hasUpstream: false,
			node:        nodeID,
			path:        wtPath,
		})
		appendProjectWorktree(&s.projectRecords, proj.ID, nodeID, projectWorktreeEntry{
			ID:     wtID,
			Name:   slug,
			Branch: name,
			Path:   wtPath,
			IsMain: false,
		})
		return wtID, name, wtPath, baseRef, ""
	}

	resolvedBase := ""
	if chosenDriftBase != "" {
		resolvedBase = resolveWorktreeBaseRef(chosenDriftBase, defaultBranch, hasRemote)
	}

	if !projectNodeUnborn(proj, nodeID) && ns.worktreeTarget != "" && ns.worktreeTarget != launchWorktreeMain {
		for _, wt := range navProj.Worktrees {
			if wt.ID == ns.worktreeTarget {
				p := nodePath
				if meta := s.nav.worktreeMeta[navParentKey{proj.ID, wt.ID}]; meta != nil {
					if meta.path != "" {
						p = meta.path
					}
					if resolvedBase != "" {
						meta.baseRef = resolvedBase
					}
				}
				return wt.ID, wt.Branch, p, resolvedBase, ""
			}
		}
	}

	// Main directory on target node: reuse existing primary/main worktree on nodeID, or create one.
	for _, wt := range navProj.Worktrees {
		if wt.Node == nodeID && (wt.Primary || wt.Branch == defaultBranch) {
			p := nodePath
			if meta := s.nav.worktreeMeta[navParentKey{proj.ID, wt.ID}]; meta != nil {
				if meta.path != "" {
					p = meta.path
				}
				if resolvedBase != "" {
					meta.baseRef = resolvedBase
				}
			}
			return wt.ID, wt.Branch, p, resolvedBase, ""
		}
	}

	s.nav.nextSeq++
	wtID = fmt.Sprintf("%s-wt-%s-%d", proj.ID, sanitizeWorktreeSlug(nodeID), s.nav.nextSeq)
	isFirst := len(navProj.Worktrees) == 0
	mainBaseRef := resolveWorktreeBaseRef(chosenDriftBase, defaultBranch, hasRemote)
	navProj.Worktrees = append(navProj.Worktrees, sidebar.WorkspaceWorktree{
		ID:       wtID,
		Branch:   defaultBranch,
		Node:     nodeID,
		Primary:  isFirst,
		Expanded: true,
	})
	s.nav.setWorktreeMeta(navParentKey{proj.ID, wtID}, &worktreeMeta{
		baseRef:     mainBaseRef,
		hasRemote:   hasRemote,
		hasUpstream: hasRemote,
		node:        nodeID,
		path:        nodePath,
	})
	appendProjectWorktree(&s.projectRecords, proj.ID, nodeID, projectWorktreeEntry{
		ID:     wtID,
		Name:   defaultBranch,
		Branch: defaultBranch,
		Path:   nodePath,
		IsMain: true,
	})
	return wtID, defaultBranch, nodePath, mainBaseRef, ""
}

func sanitizeWorktreeSlug(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r == '-' || r == '_' || r == '/' || r == ' ' || r == '.' {
			return '-'
		}
		return -1
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-")
	for strings.Contains(cleaned, "--") {
		cleaned = strings.ReplaceAll(cleaned, "--", "-")
	}
	if cleaned == "" {
		return "wt"
	}
	return cleaned
}
