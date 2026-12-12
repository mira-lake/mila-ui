package workbench

import "testing"

func TestLaunchBaselinesFollowTargetNode(t *testing.T) {
	project := defaultWorkbenchProjects("en")[0]
	local := project.Nodes[0].NodeID
	drift, base := launchBaselineIDs(project, local, "en", "", "")
	if drift != "node:"+local || base != drift || resolveWorktreeBaseRef(base, "main", true) != local+"/main" {
		t.Fatalf("default local choice %q, worktree base %q", drift, base)
	}
	drift, base = launchBaselineIDs(project, local, "en", drift, "remote")
	if drift != "node:"+local || base != "remote" {
		t.Fatalf("independent worktree baseline was overwritten, got %q and %q", drift, base)
	}
	drift, base = launchBaselineIDs(project, project.Nodes[1].NodeID, "en", drift, "node:"+local)
	if drift != "remote" || base != drift || resolveWorktreeBaseRef(base, "main", true) != "origin/main" {
		t.Fatalf("unreachable choice survived node change, got %q and %q", drift, base)
	}
	_, onDemand := project.availableNodes(defaultWorkbenchNodes())
	if len(onDemand) == 0 {
		t.Fatal("missing an on-demand node")
	}
	if target := defaultLaunchWorktreeTarget(project, onDemand[0].ID); target != launchWorktreeNew {
		t.Fatalf("unmaterialized node target %q", target)
	}
	project.Nodes[0].Unborn = true
	if target := defaultLaunchWorktreeTarget(project, local); target != launchWorktreeMain {
		t.Fatalf("unborn repository target %q", target)
	}
	project.Scope = projectScopeSingleNode
	project.RemoteURL = ""
	drift, base = launchBaselineIDs(project, local, "en", drift, base)
	if drift != "" || base != "local:main" || resolveWorktreeBaseRef(base, "main", false) != "main" {
		t.Fatalf("unexpected local-only choice %q and %q", drift, base)
	}
	project.Kind = projectKindFolder
	drift, base = launchBaselineIDs(project, local, "en", drift, base)
	if drift != "" || base != "" || defaultLaunchWorktreeTarget(project, local) != "" {
		t.Fatal("plain folder retained a repository baseline or worktree")
	}
}

func TestLaunchProjectSelectionReconcilesTargetNode(t *testing.T) {
	project := defaultWorkbenchProjects("en")[0]
	primary := project.Nodes[0].NodeID
	other := project.Nodes[1].NodeID
	nodes := []nodeHostInfo{
		{ID: other, Online: true},
		{ID: primary, Online: true},
		{ID: "target", Online: true},
	}
	if got := resolvePreferredProjectNode(project, nodes); got != primary {
		t.Fatalf("preferred primary node %q, got %q", primary, got)
	}
	// Ready and on-demand nodes are both valid choices on a global project.
	for _, n := range nodes {
		if got := reconcileNodeForProject(project, n.ID, nodes); got != n.ID {
			t.Fatalf("changing projects lost online selection %q, got %q", n.ID, got)
		}
	}
	nodes[1].Online = false
	if got := reconcileNodeForProject(project, primary, nodes); got != other {
		t.Fatalf("offline preferred node did not fall back to a ready node, got %q", got)
	}
	project.Scope, project.PinnedNodeID = projectScopeSingleNode, primary
	if got := reconcileNodeForProject(project, other, nodes); got != primary {
		t.Fatalf("single-node project moved from %q to %q", primary, got)
	}
}
