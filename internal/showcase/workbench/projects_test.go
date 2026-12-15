package workbench

import (
	"slices"
	"strings"
	"testing"

	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestSuggestProjectPrefix(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{name: "studio-app", want: "sa"},
		{name: "docs-site", want: "ds"},
		{name: "atlas-api", want: "aa"},
		{name: "my-cool-tool", want: "mct"},
		{name: "StudioApp", want: "sa"},
		{name: "orbit", want: "orbit"},
		{name: "workbench", want: "work"},
		{name: "日常笔记", want: "proj"},
		{name: "   ", want: ""},
	}
	for _, tc := range cases {
		if got := suggestProjectPrefix(tc.name); got != tc.want {
			t.Errorf("suggestProjectPrefix(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestWorkbenchNodeFS(t *testing.T) {
	fs := newWorkbenchNodeFS()

	// POSIX nodes expose POSIX style and expected directories; workstation-a exposes Windows style.
	for _, id := range []string{"node-west", "node-east", "node-b"} {
		if got := fs.styleForNode(id); got != pathpicker.PathStylePOSIX {
			t.Fatalf("styleForNode(%q) = %v, want POSIX", id, got)
		}
	}
	if got := fs.styleForNode("workstation-a"); got != pathpicker.PathStyleWindows {
		t.Fatalf("styleForNode(workstation-a) = %v, want Windows", got)
	}

	// Path joining respects OS style cleanly.
	if got := joinNodeWorkspacePath(`C:\workspaces`, "studio-app"); got != `C:\workspaces\studio-app` {
		t.Fatalf("joinNodeWorkspacePath(Windows) = %q, want C:\\workspaces\\studio-app", got)
	}
	if got := joinNodeWorkspacePath("~/workspaces", "studio-app"); got != "~/workspaces/studio-app" {
		t.Fatalf("joinNodeWorkspacePath(POSIX) = %q, want ~/workspaces/studio-app", got)
	}

	res := fs.loadDirectory("node-west", pathpicker.LoadRequest{RequestID: 42, Path: "~/workspaces"})
	if res.RequestID != 42 || res.Status != pathpicker.LoadReady {
		t.Fatalf("node-west ~/workspaces load = %+v", res)
	}
	names := make([]string, len(res.Entries))
	for i, e := range res.Entries {
		names[i] = e.Name
	}
	wantNodeWest := []string{"archive.git", "docs-site", "empty-lab", "local-proto", "orbit-cli", "studio-app", "studio-app-wt-nav"}
	if !slices.Equal(names, wantNodeWest) {
		t.Fatalf("node-west ~/workspaces entries = %v, want %v", names, wantNodeWest)
	}

	// Structured directory inspection covers every state without fabricating remotes or false .git matches.
	if insp := fs.inspectDirOnNode("node-west", "   "); insp.Kind != dirInspectEmpty {
		t.Fatalf("empty inspect = %+v, want dirInspectEmpty", insp)
	}
	for _, unsafePath := range []string{"/", "~", "~/Downloads", "/etc", "/etc/hosts"} {
		if insp := fs.inspectDirOnNode("node-west", unsafePath); insp.Kind != dirInspectUnsafe || insp.errorMessage("en") == "" || insp.errorMessage("zh-Hans") == "" {
			t.Fatalf("unsafe POSIX inspect(%q) = %+v, want dirInspectUnsafe with bilingual reason", unsafePath, insp)
		}
	}
	for _, unsafeWin := range []string{`C:\`, "~", `~\Downloads`, `C:\Windows\System32`} {
		if insp := fs.inspectDirOnNode("workstation-a", unsafeWin); insp.Kind != dirInspectUnsafe {
			t.Fatalf("unsafe Windows inspect(%q) = %+v, want dirInspectUnsafe", unsafeWin, insp)
		}
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/missing-repo"); insp.Kind != dirInspectNotFound || insp.isGit() {
		t.Fatalf("missing path must report dirInspectNotFound and never .git: %+v", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/archive.git"); insp.Kind != dirInspectBareRepo || insp.errorMessage("en") == "" {
		t.Fatalf("archive.git inspect = %+v, want dirInspectBareRepo", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/orbit-cli"); insp.Kind != dirInspectGitRepo || insp.GitBranch != "main" || insp.RemoteURL != "https://github.com/acme/orbit-cli.git" || insp.Unborn {
		t.Fatalf("orbit-cli inspect = %+v", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/local-proto"); insp.Kind != dirInspectGitRepo || insp.GitBranch != "main" || insp.RemoteURL != "" || insp.Unborn {
		t.Fatalf("local-proto inspect must keep empty remote without fabricating one: %+v", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/empty-lab"); insp.Kind != dirInspectGitRepo || !insp.Unborn || insp.RemoteURL != "" {
		t.Fatalf("empty-lab inspect = %+v, want unborn local-only Git repo", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/studio-app/packages/web"); insp.Kind != dirInspectGitSubdir || insp.RepoRoot != "~/workspaces/studio-app" || insp.RelativeSubdir != "packages/web" {
		t.Fatalf("studio-app subdir inspect = %+v", insp)
	}
	if insp := fs.inspectDirOnNode("node-west", "~/workspaces/studio-app-wt-nav"); insp.Kind != dirInspectLinkedWorktree || insp.MainRepoRoot != "~/workspaces/studio-app" || insp.RemoteURL != "git@github.com:acme/studio-app.git" {
		t.Fatalf("linked worktree inspect = %+v", insp)
	}
	if insp := fs.inspectDirOnNode("node-east", "~/workspaces/render-lab"); insp.Kind != dirInspectGitRepo || insp.GitBranch != "develop" || insp.RemoteURL != "git@github.com:acme/render-lab.git" {
		t.Fatalf("node-east render-lab inspect = %+v, want branch develop", insp)
	}
	if insp := fs.inspectDirOnNode("node-east", "~/workspaces/studio-app"); insp.Kind != dirInspectGitRepo || insp.RemoteURL != "https://github.com/acme/studio-app.git" {
		t.Fatalf("node-east studio-app inspect = %+v, want HTTPS remote", insp)
	}
	if insp := fs.inspectDirOnNode("node-b", "~/workspaces/bench-suite"); insp.Kind != dirInspectGitRepo || insp.RemoteURL != "" {
		t.Fatalf("node-b bench-suite inspect = %+v, want empty remote", insp)
	}

	// Windows node workstation-a accepts both forward and backward slashes and case-insensitive paths.
	winRes := fs.loadDirectory("workstation-a", pathpicker.LoadRequest{RequestID: 7, Path: "C:/workspaces"})
	if winRes.RequestID != 7 || winRes.Status != pathpicker.LoadReady || len(winRes.Entries) != 2 {
		t.Fatalf("workstation-a C:/workspaces load = %+v", winRes)
	}
	if !fs.detectGitOnNode("workstation-a", "C:/workspaces/studio-app") || !fs.detectGitOnNode("workstation-a", `c:\workspaces\desktop-tools`) {
		t.Fatal("expected workstation-a git repos to detect .git with either slash style")
	}
	if insp := fs.inspectDirOnNode("workstation-a", `~\notes\daily`); insp.Kind != dirInspectPlainFolder {
		t.Fatalf("workstation-a daily notes inspect = %+v, want dirInspectPlainFolder", insp)
	}
	if !fs.samePathOnNode("workstation-a", "C:/workspaces/studio-app", `C:\Workspaces\studio-app`) {
		t.Fatal("expected Windows paths to compare equal regardless of slash or case")
	}

	// In-memory folder creation echoes RequestID, starts plain, and supports real initGitOnNode.
	createRes := fs.createDirectory("node-east", pathpicker.CreateRequest{
		RequestID:  99,
		ParentPath: "~/workspaces",
		Name:       "new-service",
		FullPath:   "~/workspaces/new-service",
	}, "en")
	if createRes.RequestID != 99 || createRes.ErrorMessage != "" || createRes.CreatedPath != "~/workspaces/new-service" {
		t.Fatalf("createDirectory failed: %+v", createRes)
	}
	if insp := fs.inspectDirOnNode("node-east", "~/workspaces/new-service"); insp.Kind != dirInspectPlainFolder {
		t.Fatalf("newly created folder inspect = %+v, want dirInspectPlainFolder", insp)
	}
	if err := fs.initGitOnNode("node-east", "~/workspaces/missing"); err == nil {
		t.Fatal("initGitOnNode should fail on missing directory")
	}
	if err := fs.initGitOnNode("node-west", "~/workspaces/orbit-cli"); err == nil || !strings.Contains(err.Error(), "already a git repository") {
		t.Fatalf("initGitOnNode on existing git repo = %v, want already a git repository", err)
	}
	if err := fs.initGitOnNode("node-east", "~/workspaces/new-service"); err != nil {
		t.Fatalf("initGitOnNode on plain folder failed: %v", err)
	}
	if insp := fs.inspectDirOnNode("node-east", "~/workspaces/new-service"); insp.Kind != dirInspectGitRepo || insp.GitBranch != "main" || insp.RemoteURL != "" || insp.Unborn {
		t.Fatalf("post-init inspect = %+v, want clean local Git repo on main", insp)
	}

	// cloneRepoOnNode validates remote/target and creates a real browsable Git repo in memory.
	if err := fs.cloneRepoOnNode("node-east", "~/workspaces/bad-clone", "file:///tmp/repo.git", "main"); err == nil {
		t.Fatal("cloneRepoOnNode should reject file:// remote")
	}
	if err := fs.cloneRepoOnNode("node-west", "~/workspaces/orbit-cli", "git@github.com:acme/orbit-cli.git", "main"); err == nil {
		t.Fatal("cloneRepoOnNode should reject existing non-empty git repo target")
	}
	if err := fs.cloneRepoOnNode("node-east", "~/workspaces/cloned-api", "git@github.com:acme/cloned-api.git", ""); err != nil {
		t.Fatalf("cloneRepoOnNode failed: %v", err)
	}
	if insp := fs.inspectDirOnNode("node-east", "~/workspaces/cloned-api"); insp.Kind != dirInspectGitRepo || insp.GitBranch != "main" || insp.RemoteURL != "git@github.com:acme/cloned-api.git" || insp.Unborn {
		t.Fatalf("cloned repo inspect = %+v", insp)
	}
	// Duplicate folder creation reports an error while echoing RequestID.
	dupRes := fs.createDirectory("node-east", pathpicker.CreateRequest{
		RequestID:  101,
		ParentPath: "~/workspaces",
		Name:       "new-service",
	}, "en")
	if dupRes.RequestID != 101 || dupRes.ErrorMessage == "" {
		t.Fatalf("expected duplicate folder creation error, got %+v", dupRes)
	}
}

func TestParseCanonicalGitRemoteAndProjectSlug(t *testing.T) {
	validCases := []struct {
		raw      string
		wantID   string
		wantSlug string
	}{
		{"git@github.com:acme/studio-app.git", "github.com/acme/studio-app", "studio-app"},
		{"https://github.com/Acme/Studio-App.git", "github.com/acme/studio-app", "studio-app"},
		{"https://www.github.com:443/acme/studio-app/", "github.com/acme/studio-app", "studio-app"},
		{"ssh://git@ssh.github.com:443/acme/studio-app.git", "github.com/acme/studio-app", "studio-app"},
		{"git://github.com:9418/acme/studio-app.git", "github.com/acme/studio-app", "studio-app"},
		{"http://example.com:80/org/repo.git", "example.com/org/repo", "repo"},
		{"ssh://git@gitlab.example.com:22/group/sub/repo.git", "gitlab.example.com/group/sub/repo", "repo"},
		{"ssh://git@gitlab.example.com:2222/Group/Sub/Repo.git", "gitlab.example.com:2222/Group/Sub/Repo", "Repo"},
		{"git@gitlab.com:org/team/sub/service.git", "gitlab.com/org/team/sub/service", "service"},
		// Splitting authority at last '@' prevents host spoofing.
		{"https://github.com@evil.example/acme/studio-app.git", "evil.example/acme/studio-app", "studio-app"},
	}
	for _, tc := range validCases {
		gotID, gotSlug, ok := parseCanonicalGitRemote(tc.raw)
		if !ok || gotID != tc.wantID || gotSlug != tc.wantSlug {
			t.Errorf("parseCanonicalGitRemote(%q) = (%q, %q, %v), want (%q, %q, true)",
				tc.raw, gotID, gotSlug, ok, tc.wantID, tc.wantSlug)
		}
	}

	invalidCases := []string{
		"",
		"   ",
		"https://github.com/acme/my repo.git",
		"file:///tmp/repo.git",
		"ext::sh -c id",
		"ftp://example.com/acme/repo.git",
		"github.com:acme/repo.git",
		"github.com/acme/repo",
		"ssh://git@-evil.com/acme/repo.git",
		"git@-evil.com:acme/repo.git",
		"https://user:pass@github.com/acme/repo.git",
		"https://github.com/acme/repo.git?token=abc",
		"https://github.com/acme/repo.git?api_key=xyz",
		"https://github.com/acme/repo.git?client_secret=123",
		"https://github.com/acme/repo.git?password=123",
		"https://github.com/acme/repo.git?auth=bearer",
		"https://github.com/only-owner",
		"https://github.com/acme/.git",
		"https://github.com/acme/../evil/repo.git",
	}
	for _, raw := range invalidCases {
		if id, slug, ok := parseCanonicalGitRemote(raw); ok {
			t.Errorf("parseCanonicalGitRemote(%q) unexpectedly succeeded: (%q, %q)", raw, id, slug)
		}
	}

	// Slug separation keeps filesystem paths ASCII even when Display Name is CJK or spaced.
	cjkProj := projectRecord{
		Name:      "设计系统工作台",
		RemoteURL: "git@github.com:acme/design-studio.git",
	}
	if got := cjkProj.effectiveSlug(); got != "design-studio" {
		t.Fatalf("effectiveSlug from remote = %q, want design-studio", got)
	}
	notesProj := defaultWorkbenchProjects("zh-Hans")[2]
	if got := notesProj.effectiveSlug(); got != "daily-notes" {
		t.Fatalf("seeded daily notes effectiveSlug = %q, want daily-notes", got)
	}
}

func TestProjectAvailableNodes(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("en")

	nodeIDs := func(list []nodeHostInfo) []string {
		out := make([]string, len(list))
		for i, n := range list {
			out[i] = n.ID
		}
		return out
	}

	// Global project studio-app: node-west, node-east, workstation-a ready; node-b on-demand.
	ready, onDemand := projects[0].availableNodes(nodes)
	if !slices.Equal(nodeIDs(ready), []string{"node-west", "node-east", "workstation-a"}) {
		t.Fatalf("studio-app ready = %v, want [node-west node-east workstation-a]", nodeIDs(ready))
	}
	if !slices.Equal(nodeIDs(onDemand), []string{"node-b"}) {
		t.Fatalf("studio-app onDemand = %v, want [node-b]", nodeIDs(onDemand))
	}

	// Global project docs-site: node-west ready; node-east, workstation-a, node-b on-demand.
	ready, onDemand = projects[1].availableNodes(nodes)
	if !slices.Equal(nodeIDs(ready), []string{"node-west"}) {
		t.Fatalf("docs-site ready = %v, want [node-west]", nodeIDs(ready))
	}
	if !slices.Equal(nodeIDs(onDemand), []string{"node-east", "workstation-a", "node-b"}) {
		t.Fatalf("docs-site onDemand = %v, want [node-east workstation-a node-b]", nodeIDs(onDemand))
	}

	// Single-node project Daily notes: strictly pinned to workstation-a with zero on-demand nodes.
	ready, onDemand = projects[2].availableNodes(nodes)
	if !slices.Equal(nodeIDs(ready), []string{"workstation-a"}) {
		t.Fatalf("notes ready = %v, want [workstation-a]", nodeIDs(ready))
	}
	if len(onDemand) != 0 {
		t.Fatalf("notes onDemand = %v, want empty", nodeIDs(onDemand))
	}

	// Offline hosts are excluded from both global onDemand and single-node ready.
	offlineNodes := slices.Clone(nodes)
	offlineNodes[2].Online = false // workstation-a offline
	offlineNodes[3].Online = false // node-b offline
	ready, onDemand = projects[0].availableNodes(offlineNodes)
	if !slices.Equal(nodeIDs(ready), []string{"node-west", "node-east"}) || len(onDemand) != 0 {
		t.Fatalf("studio-app with offline hosts: ready=%v onDemand=%v", nodeIDs(ready), nodeIDs(onDemand))
	}
	ready, onDemand = projects[2].availableNodes(offlineNodes)
	if len(ready) != 0 || len(onDemand) != 0 {
		t.Fatalf("single-node pinned to offline workstation-a should have no available nodes: ready=%v onDemand=%v", nodeIDs(ready), nodeIDs(onDemand))
	}
}

func TestProjectVersionDriftSummary(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("en")

	// Single-node Git project NEVER shows cross-node drift even when ahead or dirty.
	singleGit := projectRecord{
		ID:           "p-single-git",
		Name:         "local-proto",
		Kind:         projectKindGit,
		Scope:        projectScopeSingleNode,
		PinnedNodeID: "node-west",
		Nodes: []projectNodeBinding{
			{NodeID: "node-west", Path: "~/workspaces/local-proto", Materialized: true, DefaultBranch: "main", AheadOfRemote: 3, DirtyFiles: 2},
		},
	}
	if hasDrift, sources := singleGit.versionDriftSummary("node-west", "en"); hasDrift || len(sources) != 0 {
		t.Fatalf("single-node Git project must never report cross-node drift: drift=%v sources=%+v", hasDrift, sources)
	}
	if banner := formatProjectDriftBannerText(singleGit, "en"); banner != "" {
		t.Fatalf("single-node Git drift banner = %q, want empty", banner)
	}

	// Synced global Git project -> zero noise.
	if hasDrift, sources := projects[1].versionDriftSummary("node-east", "en"); hasDrift || len(sources) != 0 {
		t.Fatalf("synced docs-site reported drift=%v sources=%+v, want false/nil", hasDrift, sources)
	}

	// Plain folder -> zero drift.
	if hasDrift, sources := projects[2].versionDriftSummary("workstation-a", "en"); hasDrift || len(sources) != 0 {
		t.Fatalf("plain folder reported drift=%v sources=%+v, want false/nil", hasDrift, sources)
	}

	// Diverged studio-app (node-west +2 ahead of remote):
	// Launching on node-east ONLY offers physically reachable Remote baseline (never node-west's unpushed commits),
	// while surfacing node-west as an online node to switch to.
	hasDrift, sources := projects[0].versionDriftSummary("node-east", "en")
	if !hasDrift || len(sources) != 1 || !sources[0].IsRemote || !sources[0].Recommended || sources[0].Label != "Remote · main" {
		t.Fatalf("studio-app on node-east drift = (%v, %+v), want ONLY Remote · main", hasDrift, sources)
	}
	aheadOther := projects[0].otherOnlineAheadNodes("node-east", nodes)
	if len(aheadOther) != 1 || aheadOther[0].NodeID != "node-west" {
		t.Fatalf("otherOnlineAheadNodes(node-east) = %+v, want [node-west]", aheadOther)
	}

	// Launching on node-west itself offers BOTH its own ahead local branch (recommended) and Remote.
	hasDrift, sources = projects[0].versionDriftSummary("node-west", "en")
	if !hasDrift || len(sources) != 2 {
		t.Fatalf("studio-app on node-west drift = (%v, %+v), want 2 reachable baselines", hasDrift, sources)
	}
	if sources[0].NodeID != "node-west" || sources[0].Ahead != 2 || sources[0].Label != "node-west · main (+2)" || !sources[0].Recommended {
		t.Fatalf("first baseline on node-west = %+v, want recommended node-west · main (+2)", sources[0])
	}
	if !sources[1].IsRemote || sources[1].Label != "Remote · main" {
		t.Fatalf("second baseline on node-west = %+v, want Remote · main", sources[1])
	}

	// Unmaterialized node-b in zh-Hans ONLY offers localized Remote baseline.
	hasDriftZH, sourcesZH := projects[0].versionDriftSummary("node-b", "zh-Hans")
	if !hasDriftZH || len(sourcesZH) != 1 || !sourcesZH[0].IsRemote || sourcesZH[0].Label != "远端 · main" {
		t.Fatalf("zh-Hans drift on node-b = (%v, %+v), want ONLY 远端 · main", hasDriftZH, sourcesZH)
	}

	// Behind-only node only offers Remote baseline (never stale local behind branch).
	behindProj := projectRecord{
		ID:        "p-behind",
		Name:      "orbit-cli",
		Kind:      projectKindGit,
		Scope:     projectScopeGlobal,
		RemoteURL: "https://github.com/acme/orbit-cli.git",
		Nodes: []projectNodeBinding{
			{NodeID: "node-east", Path: "~/workspaces/orbit-cli", Materialized: true, DefaultBranch: "main", BehindRemote: 3},
		},
	}
	hasDrift, sources = behindProj.versionDriftSummary("node-east", "en")
	if !hasDrift || len(sources) != 1 || !sources[0].IsRemote || !sources[0].Recommended {
		t.Fatalf("behind-only drift = (%v, %+v), want ONLY Remote", hasDrift, sources)
	}

	// Dirty uncommitted files on workstation-a: NOT offered as baseline on node-west, offered alongside Remote on workstation-a itself.
	dirtyProj := projectRecord{
		ID:        "p-dirty",
		Name:      "orbit-web",
		Kind:      projectKindGit,
		Scope:     projectScopeGlobal,
		RemoteURL: "git@github.com:acme/orbit-web.git",
		Nodes: []projectNodeBinding{
			{NodeID: "workstation-a", Path: `C:\workspaces\orbit-web`, Materialized: true, DefaultBranch: "main", DirtyFiles: 2},
		},
	}
	hasDrift, sources = dirtyProj.versionDriftSummary("node-west", "en")
	if !hasDrift || len(sources) != 1 || !sources[0].IsRemote {
		t.Fatalf("dirty workstation-a viewed from node-west = (%v, %+v), want ONLY Remote", hasDrift, sources)
	}
	hasDrift, sources = dirtyProj.versionDriftSummary("workstation-a", "en")
	if !hasDrift || len(sources) != 2 || !sources[0].IsRemote || !sources[0].Recommended || sources[1].NodeID != "workstation-a" || sources[1].DirtyFiles != 2 {
		t.Fatalf("dirty workstation-a viewed from workstation-a = (%v, %+v), want [Remote, workstation-a dirty]", hasDrift, sources)
	}
}
