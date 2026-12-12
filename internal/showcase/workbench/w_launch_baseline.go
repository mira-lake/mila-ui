package workbench

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
)

const (
	launchWorktreeMain = "__main__"
	launchWorktreeNew  = "__new_wt__"
)

func resolvePreferredProjectNode(proj projectRecord, nodes []nodeHostInfo) string {
	ready, onDemand := proj.availableNodes(nodes)
	if proj.Scope == projectScopeSingleNode {
		if len(ready) > 0 {
			return ready[0].ID
		}
		if proj.PinnedNodeID != "" {
			return proj.PinnedNodeID
		}
	}
	if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
		for _, n := range ready {
			if n.ID == primary.NodeID {
				return n.ID
			}
		}
	}
	if len(ready) > 0 {
		return ready[0].ID
	}
	if len(onDemand) > 0 {
		return onDemand[0].ID
	}
	return defaultPreferredNodeID(nodes)
}

func reconcileNodeForProject(proj projectRecord, currentNodeID string, nodes []nodeHostInfo) string {
	ready, onDemand := proj.availableNodes(nodes)
	if proj.Scope == projectScopeSingleNode {
		if len(ready) > 0 {
			return ready[0].ID
		}
		if proj.PinnedNodeID != "" {
			return proj.PinnedNodeID
		}
		if primary, ok := proj.primaryBinding(); ok {
			return primary.NodeID
		}
		return ""
	}
	if currentNodeID != "" {
		for _, n := range ready {
			if n.ID == currentNodeID {
				return currentNodeID
			}
		}
		for _, n := range onDemand {
			if n.ID == currentNodeID {
				return currentNodeID
			}
		}
	}
	return resolvePreferredProjectNode(proj, nodes)
}

func projectDefaultBranchOnNode(proj projectRecord, nodeID string) string {
	if b, ok := proj.bindingForNode(nodeID); ok && strings.TrimSpace(b.DefaultBranch) != "" {
		return b.DefaultBranch
	}
	if b, ok := proj.primaryBinding(); ok && strings.TrimSpace(b.DefaultBranch) != "" {
		return b.DefaultBranch
	}
	return proj.defaultBranchName()
}

func projectNodeMaterialized(proj projectRecord, nodeID string) bool {
	b, ok := proj.bindingForNode(nodeID)
	return ok && b.Materialized && strings.TrimSpace(b.Path) != ""
}

func projectNodeUnborn(proj projectRecord, nodeID string) bool {
	if proj.Kind != projectKindGit {
		return false
	}
	b, ok := proj.bindingForNode(nodeID)
	return ok && b.Unborn
}

func defaultLaunchWorktreeTarget(proj projectRecord, nodeID string) string {
	if proj.Kind != projectKindGit {
		return ""
	}
	if projectNodeUnborn(proj, nodeID) {
		return launchWorktreeMain
	}
	if proj.Scope == projectScopeGlobal && !projectNodeMaterialized(proj, nodeID) {
		return launchWorktreeNew
	}
	return launchWorktreeMain
}

// Keep a reachable choice when possible. Otherwise prefer the recommended
// drift source for both the launch and a newly created worktree.
func launchBaselineIDs(proj projectRecord, nodeID, locale, drift, base string) (string, string) {
	if proj.Kind != projectKindGit {
		return "", ""
	}
	_, sources := proj.versionDriftSummary(nodeID, locale)
	selected := ""
	for _, source := range sources {
		if source.ID == drift {
			selected = drift
			break
		}
		if source.Recommended || selected == "" {
			selected = source.ID
		}
	}
	options := launchBaselineOptions(proj, nodeID, locale, sources)
	for _, opt := range options {
		if opt.ID == base {
			return selected, base
		}
	}
	if selected != "" {
		return selected, selected
	}
	return "", options[0].ID
}

func launchBaselineOptions(proj projectRecord, nodeID, locale string, sources []projectBaselineOption) []picker.SelectOption {
	defaultBranch := projectDefaultBranchOnNode(proj, nodeID)
	originLabel := "origin/" + defaultBranch
	if len(sources) > 0 {
		opts := make([]picker.SelectOption, 0, len(sources))
		for _, src := range sources {
			if src.IsRemote {
				opts = append(opts, picker.SelectOption{
					ID:    src.ID,
					Label: originLabel,
					Meta:  wbText(locale, "远端基准", "Remote"),
					Icon:  icons.Globe(),
				})
				continue
			}
			opts = append(opts, picker.SelectOption{
				ID:    src.ID,
				Label: src.Label,
				Meta:  src.Detail,
				Icon:  nodeHostIcon(src.NodeID),
			})
		}
		return opts
	}
	if strings.TrimSpace(proj.RemoteURL) == "" {
		return []picker.SelectOption{
			{
				ID:    "local:" + defaultBranch,
				Label: wbText(locale, "本地 "+defaultBranch, "Local "+defaultBranch),
				Icon:  icons.GitBranch(),
			},
		}
	}
	if !projectNodeMaterialized(proj, nodeID) {
		return []picker.SelectOption{
			{
				ID:    "remote",
				Label: originLabel,
				Meta:  wbText(locale, "远端", "Remote"),
				Icon:  icons.Globe(),
			},
		}
	}
	return []picker.SelectOption{
		{
			ID:    "remote",
			Label: originLabel,
			Meta:  wbText(locale, "远端", "Remote"),
			Icon:  icons.Globe(),
		},
		{
			ID:    "local:" + defaultBranch,
			Label: wbText(locale, "本地 "+defaultBranch, "Local "+defaultBranch),
			Icon:  icons.GitBranch(),
		},
	}
}

func resolveWorktreeBaseRef(baseID, defaultBranch string, hasRemote bool) string {
	if nodeID, ok := strings.CutPrefix(baseID, "node:"); ok && nodeID != "" {
		return nodeID + "/" + defaultBranch
	}
	if localBranch, ok := strings.CutPrefix(baseID, "local:"); ok && localBranch != "" {
		return localBranch
	}
	if !hasRemote && baseID != "remote" {
		return defaultBranch
	}
	return "origin/" + defaultBranch
}
