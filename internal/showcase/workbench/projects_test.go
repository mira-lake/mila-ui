package workbench

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func TestProjectsManagerViewCollectionTreeFilterRelinkHideAndHoldRemove(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)

	mode := ui.NewSignal(theme.AppearanceLight)
	closedCount := 0
	var saved []projectRecord
	var removed []string
	var hiddenEvents []string

	tt := newWorkbenchTester(t, func() {
		theme.Adopt(mode)
		renderProjectsManagerView(&state, &projects, nodes, ui.Current().Locale(), true, projectManagerActions{
			OnClose: func() { closedCount++ },
			OnSaved: func(rec projectRecord) { saved = append(saved, rec) },
			OnToggleHidden: func(id string, hidden bool) {
				if hidden {
					hiddenEvents = append(hiddenEvents, "hide:"+id)
				} else {
					hiddenEvents = append(hiddenEvents, "show:"+id)
				}
			},
			OnRemoved: func(id string) {
				removed = append(removed, id)
			},
		})
	}, 1100, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Verify distinct visual rendering across Light, Dark, and Pure Black OLED.
	snapshots := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		snapshots[m] = bytes.Clone(tt.Image().Pix)
		for _, want := range []string{"项目管理", "3 个项目 · 2 全局", "studio-app", "docs-site", "日常笔记", "全局 · 3 节点", "node-west +2", "已同步 · main", "普通目录"} {
			if !tt.HasText(want) {
				t.Fatalf("mode %v missing expected text %q; texts=%v", m, want, tt.Texts())
			}
		}
	}
	if bytes.Equal(snapshots[theme.AppearanceLight], snapshots[theme.AppearanceDark]) ||
		bytes.Equal(snapshots[theme.AppearanceDark], snapshots[theme.AppearanceBlack]) {
		t.Fatal("expected distinct rendered pixels across Light, Dark, and OLED appearances")
	}

	// Global-node branches start collapsed by default; single-node projects are leaf rows.
	if tt.HasText("~/workspaces/studio-app") {
		t.Fatal("global-node project should start collapsed by default")
	}
	if !state.tree.HasChildren("proj:wb-proj-ui") || !state.tree.HasChildren("proj:wb-proj-code") {
		t.Fatal("expected Global-Node projects to be expandable branch rows")
	}
	if state.tree.HasChildren("proj:wb-proj-notes") {
		t.Fatal("expected Single-Node project to be a leaf row without children")
	}

	// Verify CollectionView header controls do not overlap.
	searchField, okSearch := tt.AccessByRole(ui.RoleTextField, "搜索项目")
	newBtn, okNew := tt.AccessByRole(ui.RoleButton, "新增项目")
	closeBtn, okClose := tt.AccessByRole(ui.RoleButton, "关闭")
	if !okSearch || !okNew || !okClose {
		t.Fatalf("missing header controls: search=%v new=%v close=%v", okSearch, okNew, okClose)
	}
	if searchField.Bounds.W < 100 || searchField.Bounds.X+searchField.Bounds.W > newBtn.Bounds.X || newBtn.Bounds.X+newBtn.Bounds.W > closeBtn.Bounds.X {
		t.Fatalf("header controls overlapped or squeezed: search=%+v new=%+v close=%+v", searchField.Bounds, newBtn.Bounds, closeBtn.Bounds)
	}

	// Filter segmented control switches between Global, Single, Hidden, and All.
	if err := tt.Click("全局"); err != nil {
		t.Fatalf("click global filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("studio-app") || !tt.HasText("docs-site") || tt.HasText("日常笔记") {
		t.Fatalf("global filter did not isolate global projects; texts=%v", tt.Texts())
	}
	if err := tt.Click("单节点"); err != nil {
		t.Fatalf("click single filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") || tt.HasText("studio-app") || tt.HasText("docs-site") {
		t.Fatalf("single filter did not isolate single-node project; texts=%v", tt.Texts())
	}
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("click hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("没有已隐藏的项目") {
		t.Fatalf("expected empty hidden state; texts=%v", tt.Texts())
	}
	if err := tt.Click("查看全部"); err != nil {
		t.Fatalf("click show all from empty hidden state: %v", err)
	}
	tt.Frame()
	if state.effectiveFilterScope() != projectFilterAll || !tt.HasText("studio-app") {
		t.Fatalf("show all did not restore all projects; scope=%q", state.filterScope)
	}

	// Searching for a node ID auto-expands matching Global-Node branch rows.
	if err := tt.Click("搜索项目"); err != nil {
		t.Fatalf("focus search input: %v", err)
	}
	tt.Type("node-east")
	tt.Frame()
	if !tt.HasText("studio-app") || !tt.HasText("~/workspaces/studio-app") || tt.HasText("docs-site") {
		t.Fatalf("searching node node-east did not auto-expand studio-app node rows; texts=%v", tt.Texts())
	}

	// Unmatched search shows empty filter state and resets cleanly.
	tt.Type("-missing")
	tt.Frame()
	if !tt.HasText("没有匹配当前筛选条件的项目") {
		t.Fatalf("missing empty search state; texts=%v", tt.Texts())
	}
	if err := tt.Click("重置筛选"); err != nil {
		t.Fatalf("click reset filter: %v", err)
	}
	tt.Frame()
	if state.Query != "" || !tt.HasText("studio-app") || !tt.HasText("docs-site") || !tt.HasText("日常笔记") {
		t.Fatalf("reset filter did not restore all projects; query=%q", state.Query)
	}

	// Expand docs-site alone first: its only materialized node node-west must have Unbind disabled.
	state.tree.SetExpanded("proj:wb-proj-code", true)
	tt.Frame()
	if !tt.HasText("~/workspaces/docs-site") {
		t.Fatalf("expanded docs-site missing node sub-row; texts=%v", tt.Texts())
	}
	if rect, ok := tt.Find("解绑节点 · node-west"); !ok || rect.W <= 0 {
		t.Fatalf("missing Unbind button on docs-site/node-west: ok=%v rect=%+v", ok, rect)
	} else {
		tt.ClickAt(rect.Center())
		tt.Frame()
	}
	if len(projects[1].materializedBindings()) != 1 {
		t.Fatalf("disabled Unbind unexpectedly removed the only binding on docs-site: %+v", projects[1].Nodes)
	}
	state.tree.SetExpanded("proj:wb-proj-code", false)
	tt.Frame()

	// Expand studio-app to test Relink modal (pathpicker) and Unbind on multi-node project.
	state.tree.SetExpanded("proj:wb-proj-ui", true)
	tt.Frame()
	if !tt.HasText("~/workspaces/studio-app") || !tt.HasText("领先 2") {
		t.Fatalf("expanded studio-app missing node sub-row details; texts=%v", tt.Texts())
	}

	// Relink node-east on studio-app via PathInput modal: wrong remote must be rejected, matching remote mirror succeeds.
	if err := tt.Click("修改目录路径 · node-east"); err != nil {
		t.Fatalf("click relink node-east: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkProjectID != "wb-proj-ui" || state.relinkNodeID != "node-east" {
		t.Fatalf("relink modal did not open for studio-app/node-east: open=%v proj=%q node=%q", state.relinkOpen, state.relinkProjectID, state.relinkNodeID)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink pathpicker input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt mismatched-remote relink: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkError == "" {
		t.Fatalf("relink to different remote ~/workspaces/render-lab should be rejected: open=%v err=%q", state.relinkOpen, state.relinkError)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("rejected relink mutated node-east binding: ok=%v binding=%+v", ok, b)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink pathpicker input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save valid relinked path: %v", err)
	}
	tt.Frame()
	if state.relinkOpen || state.relinkPicker != nil {
		t.Fatalf("relink dialog/picker did not close cleanly: open=%v picker=%v err=%q", state.relinkOpen, state.relinkPicker, state.relinkError)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" || !b.CustomPath {
		t.Fatalf("studio-app node-east binding not updated: ok=%v binding=%+v", ok, b)
	}
	if !tt.HasText("~/workspaces/studio-app-mirror") || !tt.HasText("自定义目录") {
		t.Fatalf("relinked path or Custom label not rendered; texts=%v", tt.Texts())
	}

	// Unbind node-east on studio-app (3 -> 2 materialized nodes).
	if err := tt.Click("解绑节点 · node-east"); err != nil {
		t.Fatalf("click unbind node-east: %v", err)
	}
	tt.Frame()
	if _, stillBound := projects[0].bindingForNode("node-east"); stillBound {
		t.Fatal("node-east binding was not removed on unbind")
	}
	if !tt.HasText("全局 · 2 节点") {
		t.Fatalf("expected updated node count 全局 · 2 节点 after unbind; texts=%v", tt.Texts())
	}
	state.tree.SetExpanded("proj:wb-proj-ui", false)
	state.tree.SetExpanded("proj:wb-proj-code", false)
	tt.Frame()

	// Project rows expose 2 spacious actions (Configure + Undoable Hide) with Hold-to-Remove moved into Danger Zone.
	if _, ok := tt.Find("配置项目 · studio-app"); !ok {
		t.Fatal("missing Configure project action on studio-app row")
	}
	if _, staleRowRemove := tt.Find("移出列表 · 日常笔记"); staleRowRemove {
		t.Fatal("row-level hold-to-remove button should be moved into Project Config Danger Zone")
	}

	// Undoable Hide on 日常笔记: clicking starts countdown, clicking Undo cancels immediately without hiding.
	if err := tt.Click("在侧栏隐藏 · 日常笔记"); err != nil {
		t.Fatalf("start hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	if projects[2].Hidden {
		t.Fatal("project must not hide immediately before UndoButton countdown commits")
	}
	if !tt.HasText("日常笔记") {
		t.Fatal("row must stay visible while hide UndoButton is counting down")
	}
	if err := tt.Click("撤销 · 日常笔记"); err != nil {
		t.Fatalf("cancel hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2700 * time.Millisecond)
	tt.Frame()
	if projects[2].Hidden || len(hiddenEvents) != 0 {
		t.Fatalf("canceled hide undo unexpectedly hid project: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}

	// Start hide undo again and let 2.5s window commit + 600ms success receipt settle.
	if err := tt.Click("在侧栏隐藏 · 日常笔记"); err != nil {
		t.Fatalf("restart hide undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if !projects[2].Hidden || !slices.Equal(hiddenEvents, []string{"hide:wb-proj-notes"}) {
		t.Fatalf("hide undo did not commit after countdown: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}
	if !tt.HasText("3 个项目 · 2 全局 · 1 已隐藏") {
		t.Fatalf("subtitle did not include hidden count; texts=%v", tt.Texts())
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if tt.HasText("日常笔记") {
		t.Fatal("hidden project should leave the default All list after UndoButton settles")
	}
	if err := tt.Click("已隐藏"); err != nil {
		t.Fatalf("switch to hidden filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") {
		t.Fatal("hidden project missing under Hidden filter")
	}

	// Undoable Restore on 日常笔记 from Hidden filter.
	if err := tt.Click("恢复到侧栏 · 日常笔记"); err != nil {
		t.Fatalf("start restore undo on 日常笔记: %v", err)
	}
	tt.Frame()
	tt.Advance(2600 * time.Millisecond)
	tt.Frame()
	if projects[2].Hidden || !slices.Equal(hiddenEvents, []string{"hide:wb-proj-notes", "show:wb-proj-notes"}) {
		t.Fatalf("restore undo did not commit: hidden=%v events=%v", projects[2].Hidden, hiddenEvents)
	}
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("return to All filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日常笔记") {
		t.Fatal("restored project did not return to All filter")
	}

	// Configure opens the 3-tab Project Configuration modal (640 DIP) with Multi-Node Scope Bar for Global studio-app.
	if err := tt.Click("配置项目 · studio-app"); err != nil {
		t.Fatalf("click configure studio-app: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.EditingID != "wb-proj-ui" || state.Draft.Name != "studio-app" || state.Draft.Prefix != "sa" {
		t.Fatalf("config dialog did not pre-populate studio-app: open=%v draft=%+v", state.DialogOpen, state.Draft)
	}
	// Full-pane ui/settings Project Configuration view replaces the table in-place:
	// breadcrumb back to 项目管理, vertical SubNav (基础与节点 / 随树带入 / 脚本命令),
	// grouped settings sections, and calm 管理 removal row (no loud Danger Zone card).
	for _, label := range []string{"项目管理", "基础与节点", "随树带入", "脚本命令", "基本信息", "节点目录", "从工作台移除项目"} {
		if !tt.HasText(label) {
			t.Fatalf("Project Config page missing expected label %q; texts=%v", label, tt.Texts())
		}
	}
	if tt.HasText("配置作用域") || tt.HasText("全部节点通用") || tt.HasText("危险区") {
		t.Fatalf("General tab must not render node scope bar or loud Danger Zone card; texts=%v", tt.Texts())
	}

	// Verify full-pane Project Config renders distinctly across Light, Dark, and Pure Black OLED.
	cfgSnaps := make(map[theme.AppearanceMode][]byte, 3)
	for _, m := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		mode.Set(m)
		tt.Frame()
		cfgSnaps[m] = bytes.Clone(tt.Image().Pix)
	}
	if bytes.Equal(cfgSnaps[theme.AppearanceLight], cfgSnaps[theme.AppearanceDark]) ||
		bytes.Equal(cfgSnaps[theme.AppearanceDark], cfgSnaps[theme.AppearanceBlack]) {
		t.Fatal("expected distinct rendered pixels for Project Config view across Light, Dark, and OLED")
	}
	mode.Set(theme.AppearanceDark)
	tt.Frame()

	clickRole := func(role ui.AccessRole, name string) {
		t.Helper()
		node, ok := tt.AccessByRole(role, name)
		if !ok {
			t.Fatalf("missing %v %q", role, name)
		}
		tt.ClickAt(node.Bounds.Center())
		tt.Frame()
	}
	selectConfigScope := func(target string) {
		t.Helper()
		clickRole(ui.RolePopUpButton, "配置作用域")
		found := false
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, target) {
				tt.ClickAt(n.Bounds.Center())
				tt.Frame()
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing scope option %q in 配置作用域 picker", target)
		}
	}

	// Section 1: Bind custom node path via Relink/Bind pathpicker modal and edit Prefix.
	if err := tt.Click("绑定节点路径"); err != nil {
		t.Fatalf("click bind node path from General section: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || !state.relinkAllowNodePick || state.relinkProjectID != "wb-proj-ui" {
		t.Fatalf("bind node modal did not open from General section: open=%v allowPick=%v proj=%q",
			state.relinkOpen, state.relinkAllowNodePick, state.relinkProjectID)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus bind node pathpicker input: %v", err)
	}
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("save bound custom node path: %v", err)
	}
	tt.Frame()
	if state.relinkOpen || state.relinkPicker != nil {
		t.Fatalf("bind modal did not close cleanly: open=%v picker=%v", state.relinkOpen, state.relinkPicker)
	}
	clickRole(ui.RoleTextField, "前缀")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("sapp")
	tt.Frame()

	// Section 2 (Carry-Over): verify seeded copy patterns, add a new pattern, inspect node-west symlink override, and test workstation-a override + reset via scalable scope picker.
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over section: %v", err)
	}
	tt.Frame()
	if !tt.HasText("配置作用域") || !tt.HasText(".env") || !tt.HasText(".env.local") {
		t.Fatalf("Carry-Over section missing scope picker or seeded copy patterns; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "复制路径规则")
	tt.Type(".env.staging")
	tt.Frame()
	if err := tt.Click("添加规则"); err != nil {
		t.Fatalf("click add copy pattern: %v", err)
	}
	tt.Frame()
	if !tt.HasText(".env.staging") {
		t.Fatalf("added copy pattern .env.staging missing; texts=%v", tt.Texts())
	}
	if err := tt.Click("移除复制规则 · .env.local"); err != nil {
		t.Fatalf("remove copy pattern .env.local: %v", err)
	}
	tt.Frame()

	// Switch Scope picker to node-west -> shows 已覆写 + 恢复继承 + seeded docs-local symlink.
	selectConfigScope("node-west")
	if !tt.HasText("已覆写") || !tt.HasText("恢复继承") || !tt.HasText("docs-local") || !tt.HasText("→ ~/notes/studio-docs") {
		t.Fatalf("node-west Carry-Over scope missing expected override or symlink rule; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "Worktree 内路径")
	tt.Type("cache-local")
	tt.Frame()
	clickRole(ui.RoleTextField, "源目录路径")
	tt.Type("~/cache/studio")
	tt.Frame()
	if err := tt.Click("添加软链"); err != nil {
		t.Fatalf("click add symlink: %v", err)
	}
	tt.Frame()
	if !tt.HasText("cache-local") || !tt.HasText("→ ~/cache/studio") {
		t.Fatalf("added node-west symlink missing; texts=%v", tt.Texts())
	}

	// Switch Scope picker to workstation-a -> starts as 继承通用; adding a symlink promotes to 已覆写; 恢复继承 reverts it.
	selectConfigScope("workstation-a")
	if !tt.HasText("继承通用") || tt.HasText("恢复继承") {
		t.Fatalf("workstation-a should start inherited without reset button; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleTextField, "Worktree 内路径")
	tt.Type("assets")
	tt.Frame()
	clickRole(ui.RoleTextField, "源目录路径")
	tt.Type("C:/shared/assets")
	tt.Frame()
	if err := tt.Click("添加软链"); err != nil {
		t.Fatalf("add workstation-a symlink: %v", err)
	}
	tt.Frame()
	if !tt.HasText("已覆写") || !tt.HasText("恢复继承") {
		t.Fatalf("adding workstation-a symlink did not promote node override; texts=%v", tt.Texts())
	}
	if err := tt.Click("恢复继承"); err != nil {
		t.Fatalf("reset workstation-a to inherited: %v", err)
	}
	tt.Frame()
	if !tt.HasText("继承通用") || tt.HasText("C:/shared/assets") {
		t.Fatalf("resetting workstation-a did not clear override; texts=%v", tt.Texts())
	}

	// Section 3 (Hooks & Actions): inspect node-west Append policy, edit shared hooks & quick actions, verify env var reference.
	if err := tt.Click("脚本命令"); err != nil {
		t.Fatalf("switch to Hooks & Actions section: %v", err)
	}
	tt.Frame()
	selectConfigScope("node-west")
	if !tt.HasText("将在通用命令后追加：pnpm install") {
		t.Fatalf("node-west Setup append preview missing; texts=%v", tt.Texts())
	}
	if setupField, ok := tt.AccessByRole(ui.RoleTextField, "建树后脚本"); !ok || setupField.Value != "go mod download" {
		t.Fatalf("node-west Setup command field = (%v, %q), want (true, \"go mod download\")", ok, setupField.Value)
	}
	if !tt.HasText("常用开发或测试入口；自动注入 $MILA_ROOT_PATH、$MILA_WORKTREE_PATH、$MILA_BRANCH 与 $MILA_PORT。") {
		t.Fatalf("Hooks section missing env var reference description; texts=%v", tt.Texts())
	}

	selectConfigScope("全部节点通用")
	if !tt.HasText("开发服") || !tt.HasText("快检测试") {
		t.Fatalf("Shared Hooks & Actions missing seeded quick actions; texts=%v", tt.Texts())
	}
	clickRole(ui.RoleCheckBox, "等前置脚本完成后再启动 Agent")
	clickRole(ui.RoleTextField, "命令名称")
	tt.Type("构建检查")
	tt.Frame()
	clickRole(ui.RoleTextField, "命令内容")
	tt.Type("pnpm build")
	tt.Frame()
	if err := tt.Click("建树后自动跑"); err != nil {
		t.Fatalf("toggle AutoRunOnCreate: %v", err)
	}
	tt.Frame()
	if err := tt.Click("添加命令"); err != nil {
		t.Fatalf("click add quick action: %v", err)
	}
	tt.Frame()
	if !tt.HasText("构建检查") || !tt.HasText("自动运行") {
		t.Fatalf("added quick action missing from list; texts=%v", tt.Texts())
	}

	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click save changes: %v", err)
	}
	tt.Frame()
	if state.DialogOpen {
		t.Fatalf("config view remained open after valid edit save; error=%q", state.Draft.Error)
	}
	if projects[0].Prefix != "sapp" || len(saved) != 3 || saved[len(saved)-1].Prefix != "sapp" {
		t.Fatalf("edit save did not update project prefix (and emit relink/unbind/save callbacks): proj=%+v saved=%+v", projects[0], saved)
	}
	if !slices.Equal(projects[0].Automation.CopyPatterns, []string{".env", ".env.staging"}) {
		t.Fatalf("saved CopyPatterns = %v, want [.env .env.staging]", projects[0].Automation.CopyPatterns)
	}
	if !projects[0].Automation.Hooks.WaitBeforeAgent || len(projects[0].Automation.QuickActions) != 3 {
		t.Fatalf("saved Hooks/QuickActions mismatch: hooks=%+v qa=%+v", projects[0].Automation.Hooks, projects[0].Automation.QuickActions)
	}
	if ov, ok := projects[0].NodeOverrides["node-west"]; !ok || len(ov.Symlinks) != 2 || ov.Hooks.SetupPolicy != hookPolicyAppend {
		t.Fatalf("saved node-west NodeOverride mismatch: ok=%v ov=%+v", ok, ov)
	}
	if _, hasWorkstationA := projects[0].NodeOverrides["workstation-a"]; hasWorkstationA {
		t.Fatalf("reset workstation-a node override should not be saved: %+v", projects[0].NodeOverrides)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" {
		t.Fatalf("edit save did not preserve custom node binding created via General section: ok=%v binding=%+v nodes=%+v", ok, b, projects[0].Nodes)
	}

	// Single-node plain folder project (日常笔记): hides scope selector, shows 1-line note on Carry-Over, and hosts calm Manage Hold-to-Remove.
	if err := tt.Click("配置项目 · 日常笔记"); err != nil {
		t.Fatalf("open configure view for 日常笔记: %v", err)
	}
	tt.Frame()
	if tt.HasText("配置作用域") || tt.HasText("全部节点通用") {
		t.Fatal("Single-Node project must hide the node scope selector")
	}
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over on plain folder: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Worktree 随树带入仅适用于 Git 仓库项目。") {
		t.Fatalf("plain folder Carry-Over missing 1-line git-only note; texts=%v", tt.Texts())
	}
	if err := tt.Click("基础与节点"); err != nil {
		t.Fatalf("return to General tab for Danger Zone test: %v", err)
	}
	tt.Frame()

	// Danger Zone Hold-to-Remove requires continuous hold; quick tap must not remove the project.
	removeRect, ok := tt.Find("移出工作台列表")
	if !ok {
		t.Fatal("missing Danger Zone hold-to-remove button for 日常笔记")
	}
	center := removeRect.Center()
	if err := tt.Click("移出工作台列表"); err != nil {
		t.Fatalf("tap Danger Zone hold-to-remove button: %v", err)
	}
	tt.Frame()
	if len(projects) != 3 || len(removed) != 0 {
		t.Fatalf("quick tap unexpectedly removed project: len=%d removed=%v", len(projects), removed)
	}

	tt.Press(center, 0)
	tt.Advance(650 * time.Millisecond)
	tt.Release(center)
	tt.Frame()
	if len(projects) != 2 || !slices.Equal(removed, []string{"wb-proj-notes"}) || state.DialogOpen {
		t.Fatalf("Danger Zone hold-to-remove did not remove wb-proj-notes and close dialog: len=%d removed=%v open=%v", len(projects), removed, state.DialogOpen)
	}
	if tt.HasText("日常笔记") {
		t.Fatal("removed project row is still rendered")
	}

	// Close button triggers OnClose.
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close button: %v", err)
	}
	tt.Frame()
	if closedCount != 1 {
		t.Fatalf("closedCount = %d, want 1", closedCount)
	}
}

func TestProjectFormDialogPathPickerAutoFillSegmentedAndSave(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)
	state.openNewDialog(nodes)

	// Server dropdown options show only node ID for online nodes and Offline meta for offline nodes.
	nodeOpts := projectNodeSelectOptions([]nodeHostInfo{
		{ID: "node-west", Label: "node-west", DefaultRoot: "~/workspaces", Online: true},
		{ID: "node-b", Label: "node-b", DefaultRoot: "~/workspaces", Online: false},
	}, "zh-Hans")
	if nodeOpts[0].Meta != "" || nodeOpts[1].Meta != "离线" || !nodeOpts[1].Disabled {
		t.Fatalf("unexpected projectNodeSelectOptions: %+v", nodeOpts)
	}

	var saved []projectRecord
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(style.Size(style.Fill, style.Fill)).Children(func() {
			renderProjectFormDialog(&state, &projects, nodes, ui.Current().Locale(), true, func(rec projectRecord) {
				saved = append(saved, rec)
			}, nil)
		})
	}, 900, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	// Add modal exposes 2-mode switcher (目录 / 克隆仓库), removes manual Git/Folder toggle, and never renders Config sections.
	if tt.HasText("随树带入") || tt.HasText("脚本命令") || tt.HasText("危险区") {
		t.Fatalf("Add modal rendered forbidden config sections; texts=%v", tt.Texts())
	}
	if _, hasManualKind := tt.AccessByRole(ui.RoleRadio, "Git 仓库"); hasManualKind {
		t.Fatal("Add modal must remove manual [Git 仓库 | 普通文件夹] toggle")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "目录"); !ok {
		t.Fatal("missing 目录 mode segment")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "克隆仓库"); !ok {
		t.Fatal("missing 克隆仓库 mode segment")
	}

	// Verify compact 520-DIP dialog geometry and Section 1 (Node + PathInput) above Section 2 (Name + Prefix).
	dlg, okDlg := tt.AccessByRole(ui.RoleDialog, "新增项目")
	nodeField, okNode := tt.AccessByRole(ui.RolePopUpButton, "所在节点")
	pathField, okPath := tt.AccessByRole(ui.RoleComboBox, "项目目录")
	nameField, okName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	prefixField, okPrefix := tt.AccessByRole(ui.RoleTextField, "前缀")
	if !okDlg || !okNode || !okPath || !okName || !okPrefix {
		t.Fatalf("missing dialog controls: dlg=%v node=%v path=%v name=%v prefix=%v", okDlg, okNode, okPath, okName, okPrefix)
	}
	if dlg.Bounds.W < 480 || dlg.Bounds.W > 522 || dlg.Bounds.X+dlg.Bounds.W > 900 || dlg.Bounds.Y+dlg.Bounds.H > 760 {
		t.Fatalf("dialog bounds unexpected: %+v", dlg.Bounds)
	}
	if pathField.Bounds.Y >= nameField.Bounds.Y {
		t.Fatalf("expected hero PathInput above Name field: path=%+v name=%+v", pathField.Bounds, nameField.Bounds)
	}
	if nodeField.Bounds.X+nodeField.Bounds.W > pathField.Bounds.X+1 {
		t.Fatalf("node picker overlapped pathpicker input: node=%+v path=%+v", nodeField.Bounds, pathField.Bounds)
	}
	if nameField.Bounds.X+nameField.Bounds.W > prefixField.Bounds.X+1 {
		t.Fatalf("name and prefix inputs overlapped: name=%+v prefix=%+v", nameField.Bounds, prefixField.Bounds)
	}

	// Typing a real Git repo with remote shows canonical remote badge and quiet read-only remote line.
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus pathpicker input: %v", err)
	}
	tt.Type("~/workspaces/orbit-cli")
	tt.Frame()
	if state.Draft.Name != "orbit-cli" || state.Draft.Prefix != "oc" || !state.Draft.DetectedGit || state.Draft.RemoteURL != "https://github.com/acme/orbit-cli.git" {
		t.Fatalf("path auto-fill mismatch: draft=%+v", state.Draft)
	}
	if !tt.HasText("Git 仓库 · 已识别远端 (github.com/acme/orbit-cli)") {
		t.Fatalf("expected canonical remote badge; texts=%v", tt.Texts())
	}
	if !tt.HasText("远端：https://github.com/acme/orbit-cli.git") {
		t.Fatalf("expected quiet read-only remote line; texts=%v", tt.Texts())
	}

	// Switching POSIX -> POSIX (node-west -> node-east) clears stale path that does not exist on node-east.
	selectNode := func(target string) {
		nf, ok := tt.AccessByRole(ui.RolePopUpButton, "所在节点")
		if !ok {
			nf, ok = tt.AccessByRole(ui.RolePopUpButton, "落地节点")
		}
		if !ok {
			t.Fatalf("missing node picker before selecting %s", target)
		}
		tt.ClickAt(nf.Bounds.Center())
		tt.Frame()
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, target) {
				tt.ClickAt(n.Bounds.Center())
				tt.Frame()
				return
			}
		}
		t.Fatalf("node option %q not found", target)
	}
	selectNode("node-east")
	if state.Draft.NodeID != "node-east" || state.Draft.Path != "" || state.Draft.DetectedGit || state.Draft.Name != "" {
		t.Fatalf("POSIX->POSIX node switch did not clear stale path: node=%q path=%q git=%v name=%q",
			state.Draft.NodeID, state.Draft.Path, state.Draft.DetectedGit, state.Draft.Name)
	}

	// On node-east, picking ~/workspaces/render-lab detects non-main branch "develop" and saves it faithfully.
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus node-east path input: %v", err)
	}
	tt.Type("~/workspaces/render-lab")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit render-lab: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 1 {
		t.Fatalf("render-lab save failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	if saved[0].DefaultBaseBranch != "develop" || saved[0].Nodes[0].DefaultBranch != "develop" || saved[0].RemoteURL != "git@github.com:acme/render-lab.git" {
		t.Fatalf("render-lab did not preserve detected develop branch/remote: %+v", saved[0])
	}

	// Local-only Git repo (~/workspaces/local-proto on node-west): auto-locks Single-node, requires NO remote!
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus local-proto path: %v", err)
	}
	tt.Type("~/workspaces/local-proto")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 仅本地（支持本地 Worktree）") {
		t.Fatalf("missing local-only git status badge; texts=%v", tt.Texts())
	}
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || !globalOpt.Disabled {
		t.Fatalf("expected 全局节点 disabled for local-only git repo: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit local-proto without remote: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 2 {
		t.Fatalf("local-only git repo should save cleanly without remote: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	if saved[1].Kind != projectKindGit || saved[1].Scope != projectScopeSingleNode || saved[1].RemoteURL != "" {
		t.Fatalf("unexpected local-only git record: %+v", saved[1])
	}

	// Unborn 0-commit repo (~/workspaces/empty-lab), bare repo, unsafe path, missing path, subdir & linked worktree.
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for error probes: %v", err)
	}
	for _, blocked := range []struct {
		path string
		want string
	}{
		{"~/workspaces/archive.git", "Bare 仓库"},
		{"~/Downloads", "系统目录"},
		{"~/workspaces/does-not-exist", "未找到该目录"},
		{"~/workspaces/studio-app/packages/web", "该节点路径已注册为项目「studio-app」"},
		{"~/workspaces/studio-app-wt-nav", "该节点路径已注册为项目「studio-app」"},
	} {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(blocked.path)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if !tt.HasText(blocked.want) {
			t.Fatalf("path %q missing expected notice %q; texts=%v", blocked.path, blocked.want, tt.Texts())
		}
		if err := tt.Click("创建项目"); err != nil {
			t.Fatalf("click submit for blocked path %q: %v", blocked.path, err)
		}
		tt.Frame()
		if !state.DialogOpen || len(saved) != 2 {
			t.Fatalf("blocked path %q unexpectedly saved: open=%v saved=%d", blocked.path, state.DialogOpen, len(saved))
		}
		if err := tt.Click("项目目录"); err != nil {
			t.Fatalf("refocus path input: %v", err)
		}
	}

	// Save unborn 0-commit repo empty-lab -> records Unborn: true cleanly.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/empty-lab")
	tt.Frame()
	if !tt.HasText("Git 仓库 · 尚无提交") {
		t.Fatalf("missing unborn repo warning badge; texts=%v", tt.Texts())
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit empty-lab: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 3 || !saved[2].Nodes[0].Unborn {
		t.Fatalf("empty-lab did not save with Unborn=true: open=%v saved=%d last=%+v", state.DialogOpen, len(saved), saved[len(saved)-1])
	}

	// Canonical Remote Deduplication in Existing mode:
	// Unbind node-east from studio-app (which uses SSH on node-west), then add node-east -> ~/workspaces/studio-app (HTTPS).
	unbindProjectNode(&projects, "wb-proj-ui", "node-east")
	beforeCount := len(projects)
	state.openNewDialog(nodes)
	tt.Frame()
	selectNode("node-east")
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for dedup: %v", err)
	}
	tt.Type("~/workspaces/studio-app")
	tt.Frame()
	if !tt.HasText("已存在全局项目「studio-app」，确认后将直接把 node-east 绑定到该项目（不重复创建）") {
		t.Fatalf("missing canonical remote dedup notice banner; texts=%v", tt.Texts())
	}
	if err := tt.Click("绑定到已有项目"); err != nil {
		t.Fatalf("click 绑定到已有项目: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(projects) != beforeCount {
		t.Fatalf("dedup bind created duplicate or stayed open: open=%v len=%d want=%d", state.DialogOpen, len(projects), beforeCount)
	}
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("dedup did not bind node-east onto studio-app: ok=%v b=%+v", ok, b)
	}

	// Plain folder with InitGit=true (via pathpicker mkdir) actually initializes .git in fs and creates Single-node Git repo.
	state.openNewDialog(nodes)
	tt.Frame()
	if tt.FrameRequested() {
		tt.Frame() // The path input has measured its trailing browse action.
	}
	if err := tt.Click("浏览目录"); err != nil {
		t.Fatalf("open PathPickerDialog: %v", err)
	}
	tt.Frame()
	if err := tt.Click("notes"); err != nil {
		t.Fatalf("click notes quick place: %v", err)
	}
	tt.Frame()
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("click New Folder inside PathPickerDialog: %v", err)
	}
	tt.Frame()
	tt.MoveTo(ui.Point{}) // Leave the toolbar tooltip before dismissing the picker with Escape.
	tt.Type("field-log")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("项目目录"); err != nil {
		t.Fatalf("focus path for new folder: %v", err)
	}
	tt.Type("~/notes/field-log")
	tt.Frame()
	if !tt.HasText("普通文件夹") {
		t.Fatalf("expected plain folder badge for newly created folder; texts=%v", tt.Texts())
	}
	if err := tt.Click("初始化为 Git 仓库（自动创建初始提交以启用 Worktree）"); err != nil {
		t.Fatalf("toggle InitGit checkbox: %v", err)
	}
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit plain folder with InitGit=true: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 5 {
		t.Fatalf("InitGit plain folder save failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	initRec := saved[4]
	if initRec.Kind != projectKindGit || initRec.Scope != projectScopeSingleNode || initRec.DefaultBaseBranch != "main" || initRec.Nodes[0].Unborn {
		t.Fatalf("unexpected InitGit saved project: %+v", initRec)
	}
	if insp := state.ensureFS().inspectDirOnNode("node-west", "~/notes/field-log"); insp.Kind != dirInspectGitRepo {
		t.Fatalf("InitGit did not mutate simulated FS: insp=%+v", insp)
	}

	// Mode 2 (克隆仓库): validates URL, shows SSH/credentials caption, auto-fills destination & clones into fs, plus canonical dedup.
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("克隆仓库"); err != nil {
		t.Fatalf("switch to Clone mode: %v", err)
	}
	tt.Frame()
	if !tt.HasText("使用目标节点已配置的 SSH 密钥或 Git 凭据，无需在此登录") {
		t.Fatalf("Clone mode missing auth caption; texts=%v", tt.Texts())
	}
	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("focus clone URL input: %v", err)
	}
	tt.Type("file:///tmp/bad.git")
	tt.Frame()
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit invalid clone URL: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "remote" {
		t.Fatalf("invalid clone URL should fail remote validation: open=%v field=%q err=%q", state.DialogOpen, state.Draft.ErrorField, state.Draft.Error)
	}

	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("refocus clone URL input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("git@github.com:acme/new-service.git")
	tt.Frame()
	if state.Draft.Name != "new-service" || state.Draft.Prefix != "ns" || state.Draft.Path != "~/workspaces/new-service" {
		t.Fatalf("clone URL auto-fill mismatch: name=%q prefix=%q path=%q", state.Draft.Name, state.Draft.Prefix, state.Draft.Path)
	}
	// Switching node to workstation-a recomputes Windows target path cleanly.
	selectNode("workstation-a")
	if state.Draft.Path != `C:\workspaces\new-service` {
		t.Fatalf("clone path on workstation-a = %q, want C:\\workspaces\\new-service", state.Draft.Path)
	}
	if err := tt.Click("创建项目"); err != nil {
		t.Fatalf("submit valid clone on workstation-a: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 6 {
		t.Fatalf("clone submit failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	clonedRec := saved[5]
	if clonedRec.Kind != projectKindGit || clonedRec.Scope != projectScopeGlobal || clonedRec.Slug != "new-service" ||
		clonedRec.Nodes[0].NodeID != "workstation-a" || clonedRec.Nodes[0].Path != `C:\workspaces\new-service` {
		t.Fatalf("unexpected cloned project record: %+v", clonedRec)
	}
	if insp := state.ensureFS().inspectDirOnNode("workstation-a", `C:\workspaces\new-service`); insp.Kind != dirInspectGitRepo {
		t.Fatalf("cloneRepoOnNode did not materialize dir on workstation-a fs: %+v", insp)
	}

	// Clone mode canonical dedup: cloning HTTPS docs-site onto node-east binds node-east into existing SSH docs-site!
	beforeCloneDedup := len(projects)
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("克隆仓库"); err != nil {
		t.Fatalf("switch to Clone mode for dedup: %v", err)
	}
	tt.Frame()
	selectNode("node-east")
	if err := tt.Click("Git 仓库地址"); err != nil {
		t.Fatalf("focus clone URL for dedup: %v", err)
	}
	tt.Type("https://github.com/acme/docs-site.git")
	tt.Frame()
	if !tt.HasText("已存在全局项目「docs-site」，确认后将直接把 node-east 绑定到该项目（不重复创建）") {
		t.Fatalf("missing clone dedup notice banner; texts=%v", tt.Texts())
	}
	if err := tt.Click("绑定到已有项目"); err != nil {
		t.Fatalf("click bind to existing docs-site in clone mode: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(projects) != beforeCloneDedup {
		t.Fatalf("clone dedup should bind without adding duplicate project: open=%v len=%d want=%d", state.DialogOpen, len(projects), beforeCloneDedup)
	}
	if b, ok := projects[1].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/docs-site" {
		t.Fatalf("clone dedup did not bind node-east onto docs-site: ok=%v b=%+v", ok, b)
	}

	// Also verify creating a Single-node Plain Folder project in English locale.
	tt.SetLocale("en")
	state.openNewDialog(nodes)
	tt.Frame()
	if err := tt.Click("Directory path"); err != nil {
		t.Fatalf("focus en path field: %v", err)
	}
	tt.Type("~/notes/scratch")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if state.Draft.Name != "scratch" {
		t.Fatalf("expected auto-filled name scratch from ~/notes/scratch, got %q", state.Draft.Name)
	}
	if err := tt.Click("Project name"); err != nil {
		t.Fatalf("focus en name field: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Scratch Notes")
	tt.Frame()
	if err := tt.Click("Create project"); err != nil {
		t.Fatalf("submit en single-node folder: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || len(saved) != 8 {
		t.Fatalf("single-node folder create failed: open=%v saved=%d err=%q", state.DialogOpen, len(saved), state.Draft.Error)
	}
	folderRec := saved[7]
	if folderRec.Kind != projectKindFolder || folderRec.Scope != projectScopeSingleNode ||
		folderRec.PinnedNodeID != "node-west" || folderRec.RemoteURL != "" || folderRec.Prefix != "sn" {
		t.Fatalf("unexpected saved folder record: %+v", folderRec)
	}
	if !strings.HasPrefix(folderRec.ID, "wb-proj-custom-") {
		t.Fatalf("unexpected generated project ID: %q", folderRec.ID)
	}
}

func TestProjectConfigDialogUpgradeRemoteUnlockAndStateFixes(t *testing.T) {
	nodes := defaultWorkbenchNodes()
	projects := defaultWorkbenchProjects("zh-Hans")
	var state projectManagerState
	t.Cleanup(state.close)

	var saved []projectRecord
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Column().Style(style.Size(style.Fill, style.Fill)).Children(func() {
			renderProjectFormDialog(&state, &projects, nodes, ui.Current().Locale(), true, func(rec projectRecord) {
				saved = append(saved, rec)
			}, nil)
		})
	}, 1000, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")

	// 1. Plain folder project (wb-proj-notes): no manual Kind switch; one-way "初始化为 Git 仓库" upgrades and unlocks tabs + remote!
	state.openEditDialog(projects[2], nodes)
	tt.Frame()
	if _, hasManualKind := tt.AccessByRole(ui.RoleRadio, "普通文件夹"); hasManualKind {
		t.Fatal("Project Config Tab 1 must remove manual [Git 仓库 | 普通文件夹] switch")
	}
	if !tt.HasText("普通文件夹") || !tt.HasText("初始化为 Git 仓库") {
		t.Fatalf("plain folder config missing read-only status or one-way Git upgrade button; texts=%v", tt.Texts())
	}
	if err := tt.Click("初始化为 Git 仓库"); err != nil {
		t.Fatalf("click one-way upgrade to Git: %v", err)
	}
	tt.Frame()
	if state.Draft.Kind != projectKindGit || state.Draft.DefaultBaseBranch != "main" {
		t.Fatalf("upgrade to Git did not update draft: kind=%v branch=%q", state.Draft.Kind, state.Draft.DefaultBaseBranch)
	}
	if insp := state.ensureFS().inspectDirOnNode("workstation-a", `~\notes\daily`); insp.Kind != dirInspectGitRepo {
		t.Fatalf("upgrade to Git did not call initGitOnNode on fs: %+v", insp)
	}
	if _, stillHasUpgrade := tt.AccessByRole(ui.RoleButton, "初始化为 Git 仓库"); stillHasUpgrade {
		t.Fatal("upgrade button must disappear after switching to Git (no downgrade allowed)")
	}
	// Single-node Git project ALWAYS shows Git 远端 input, and Global unlocks once a valid remote URL is entered!
	remoteField, ok := tt.AccessByRole(ui.RoleTextField, "Git 远端")
	if !ok {
		t.Fatal("Single-node Git project must show Git 远端 input in General section")
	}
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || !globalOpt.Disabled {
		t.Fatalf("Global should be disabled until valid remote URL is entered: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	if !tt.HasText("填写合法 Git 远端地址后即可升级为全局节点项目") {
		t.Fatalf("missing remote-to-global unlock caption; texts=%v", tt.Texts())
	}
	tt.ClickAt(remoteField.Bounds.Center())
	tt.Frame()
	tt.Type("git@github.com:acme/daily-notes.git")
	tt.Frame()
	if globalOpt, ok := tt.AccessByRole(ui.RoleRadio, "全局节点"); !ok || globalOpt.Disabled {
		t.Fatalf("Global did not unlock after entering valid remote URL: ok=%v disabled=%v", ok, globalOpt.Disabled)
	}
	// Carry-Over tab is now unlocked (no plain-folder-only restriction).
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to unlocked Carry-Over tab: %v", err)
	}
	tt.Frame()
	if tt.HasText("Worktree 随树带入仅适用于 Git 仓库项目。") || !tt.HasText("软链共享") {
		t.Fatalf("Carry-Over tab did not unlock after Git upgrade; texts=%v", tt.Texts())
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save upgraded project: %v", err)
	}
	tt.Frame()
	if state.DialogOpen || projects[2].Kind != projectKindGit || projects[2].RemoteURL != "git@github.com:acme/daily-notes.git" {
		t.Fatalf("upgraded project save mismatch: open=%v proj=%+v", state.DialogOpen, projects[2])
	}

	// 2. Relink inside Edit Config is staged in Draft.PendingBindings: Cancel leaves *projects untouched, Save persists without clobber.
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	state.DialogScroll.ScrollTo(0, 260)
	tt.Frame()
	if err := tt.Click("修改目录 · node-east"); err != nil {
		t.Fatalf("open relink node-east inside Edit Config: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("stage relink path: %v", err)
	}
	tt.Frame()
	// *projects must NOT be mutated while Edit Config is still open!
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("relink inside Edit Config mutated *projects behind Cancel's back: ok=%v b=%+v", ok, b)
	}
	// Clicking Cancel discards staged relink completely.
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("cancel Edit Config after staged relink: %v", err)
	}
	tt.Frame()
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
		t.Fatalf("Cancel did not preserve original node-east path: ok=%v b=%+v", ok, b)
	}

	// Reopen Edit Config, verify nonexistent dir is rejected, then relink node-east -> ~/workspaces/studio-app-mirror, and Save -> persists cleanly without clobber.
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	state.DialogScroll.ScrollTo(0, 260)
	tt.Frame()
	if err := tt.Click("修改目录 · node-east"); err != nil {
		t.Fatalf("reopen relink node-east inside Edit Config: %v", err)
	}
	tt.Frame()
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("focus relink path second time: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/does-not-exist")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("attempt nonexistent relink path: %v", err)
	}
	tt.Frame()
	if !state.relinkOpen || state.relinkError == "" {
		t.Fatalf("nonexistent relink path should be rejected: open=%v err=%q", state.relinkOpen, state.relinkError)
	}
	if err := tt.Click("节点目录路径"); err != nil {
		t.Fatalf("refocus relink path second time: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("~/workspaces/studio-app-mirror")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Click("保存路径"); err != nil {
		t.Fatalf("stage relink path second time: %v", err)
	}
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save Edit Config with staged relink: %v", err)
	}
	tt.Frame()
	if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app-mirror" || b.DefaultBranch != "develop" {
		t.Fatalf("Save did not persist staged relink and inspected branch: ok=%v b=%+v", ok, b)
	}

	// 3. Global -> Single-node explicit "保留节点" keeper keeps the user-chosen node (workstation-a).
	state.openEditDialog(projects[0], nodes)
	tt.Frame()
	if err := tt.Click("单节点"); err != nil {
		t.Fatalf("switch studio-app scope to Single-node: %v", err)
	}
	tt.Frame()
	if !tt.HasText("仅保留所选节点，其余节点将移出此项目（不删磁盘文件）") {
		t.Fatalf("missing keep-node caption when switching Global->Single-node; texts=%v", tt.Texts())
	}
	keepPicker, ok := tt.AccessByRole(ui.RolePopUpButton, "保留节点")
	if !ok {
		t.Fatal("missing 保留节点 picker when downgrading multi-node Global project")
	}
	tt.ClickAt(keepPicker.Bounds.Center())
	tt.Frame()
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleListItem && n.Selectable && strings.Contains(n.Name, "workstation-a") {
			tt.ClickAt(n.Bounds.Center())
			tt.Frame()
			break
		}
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("save Global->Single-node with workstation-a kept: %v", err)
	}
	tt.Frame()
	if projects[0].Scope != projectScopeSingleNode || projects[0].PinnedNodeID != "workstation-a" || len(projects[0].Nodes) != 1 || projects[0].Nodes[0].NodeID != "workstation-a" {
		t.Fatalf("Global->Single-node did not keep explicitly selected workstation-a: %+v", projects[0])
	}

	// 4. Cross-tab validation jump: invalid name/remote while on Tab 2 or Tab 3 automatically jumps back to Tab 1!
	state.openEditDialog(projects[1], nodes)
	tt.Frame()
	nameField, okName := tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okName {
		t.Fatal("missing 项目名称 field on docs-site")
	}
	tt.ClickAt(nameField.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if err := tt.Click("脚本命令"); err != nil {
		t.Fatalf("switch to Hooks tab before saving empty name: %v", err)
	}
	tt.Frame()
	if state.Draft.ConfigTab != projectConfigTabHooks {
		t.Fatalf("expected ConfigTab=%q, got %q", projectConfigTabHooks, state.Draft.ConfigTab)
	}
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click Save while on Hooks tab with empty name: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "name" || state.Draft.ConfigTab != projectConfigTabGeneral {
		t.Fatalf("cross-tab name error did not jump back to General tab: open=%v field=%q tab=%q",
			state.DialogOpen, state.Draft.ErrorField, state.Draft.ConfigTab)
	}

	// Restore name, enter invalid remote URL, switch to Tab 2 (Carry-Over), click Save -> jumps back to Tab 1 with ErrorField="remote".
	nameField, okName = tt.AccessByRole(ui.RoleTextField, "项目名称")
	if !okName {
		t.Fatal("missing 项目名称 field after cross-tab jump")
	}
	tt.ClickAt(nameField.Bounds.Center())
	tt.Frame()
	tt.Type("docs-site")
	tt.Frame()
	remoteField, ok = tt.AccessByRole(ui.RoleTextField, "Git 远端")
	if !ok {
		t.Fatal("missing Git 远端 field on docs-site")
	}
	tt.ClickAt(remoteField.Bounds.Center())
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("file:///not-allowed")
	tt.Frame()
	if err := tt.Click("随树带入"); err != nil {
		t.Fatalf("switch to Carry-Over tab before saving invalid remote: %v", err)
	}
	tt.Frame()
	if err := tt.Click("保存更改"); err != nil {
		t.Fatalf("click Save while on Carry-Over tab with invalid remote: %v", err)
	}
	tt.Frame()
	if !state.DialogOpen || state.Draft.ErrorField != "remote" || state.Draft.ConfigTab != projectConfigTabGeneral {
		t.Fatalf("cross-tab remote error did not jump back to General tab: open=%v field=%q tab=%q",
			state.DialogOpen, state.Draft.ErrorField, state.Draft.ConfigTab)
	}
	if len(saved) != 3 {
		t.Fatalf("expected 3 successful saves across config tests, got %d", len(saved))
	}
}

func TestNavStateSoftHiddenProjectsPreserveStateAndReorder(t *testing.T) {
	var d navState
	d.init("en")

	records := defaultWorkbenchProjects("en")
	// Hide the first project (studio-app) from the sidebar tree.
	records[0].Hidden = true
	d.setHiddenProjects(records)

	visible := d.visibleProjects()
	if len(visible) != 2 || visible[0].ID != "wb-proj-code" || visible[1].ID != "wb-proj-notes" {
		t.Fatalf("visibleProjects with studio-app hidden = %+v, want [wb-proj-code wb-proj-notes]", visible)
	}
	// Authoritative d.projects still retains studio-app and its sessions/worktrees.
	if orig := d.findProjectByID("wb-proj-ui"); orig == nil || len(orig.Worktrees) != 4 {
		t.Fatalf("hidden project lost authoritative sidebar config: %+v", orig)
	}
	// Disclosure pointer binds back directly to authoritative d.projects.
	if visible[0].Open == nil {
		t.Fatal("expected visible project Open pointer bound to authoritative Expanded")
	}
	*visible[0].Open = false
	if d.projects[1].Expanded {
		t.Fatal("toggling visible project Open pointer did not update authoritative Expanded")
	}

	// Reordering visible index 1 (wb-proj-notes) to visible index 0 moves it before wb-proj-code while preserving studio-app.
	d.reorderVisibleProject(visible, "wb-proj-notes", 0)
	if d.projects[0].ID != "wb-proj-ui" || d.projects[1].ID != "wb-proj-notes" || d.projects[2].ID != "wb-proj-code" {
		t.Fatalf("authoritative order after visible reorder = [%s %s %s]", d.projects[0].ID, d.projects[1].ID, d.projects[2].ID)
	}

	// Unhiding studio-app restores all 3 projects cleanly.
	records[0].Hidden = false
	d.setHiddenProjects(records)
	if got := d.visibleProjects(); len(got) != 3 {
		t.Fatalf("visibleProjects after unhide = %d, want 3", len(got))
	}
}

// Launch from the owning window so the working indicator receives the test clock.
// Check the launch result in the same event, before a reduced-motion
// transition can close the form and clear the launched session ID.
func projectLaunchTester(t *testing.T, state *State, height float32) (*ui.Tester, func(func())) {
	t.Helper()
	var post func(func())
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		post = ui.Current().Post
		state.View(Host{Chrome: ChromeWindows})
	}, 1280, height, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	return tt, func(event func()) {
		t.Helper()
		post(event)
		tt.Frame()
	}
}

func TestNewSessionDriftBaselineWiringAndAutoWorktreeSlug(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt, inWindow := projectLaunchTester(t, s, 800)
	tt.SetLocale("en")
	tt.Frame()

	// 1. Drift baseline selection on node-west wires chosen baseline ("node:node-west" vs "remote") into launch worktree/session metadata.
	s.openNewSession("en", "wb-proj-ui", "")
	if s.newSession.nodeID != "node-west" || s.newSession.driftBaselineID != "node:node-west" {
		t.Fatalf("initial studio-app launch state: node=%q drift=%q", s.newSession.nodeID, s.newSession.driftBaselineID)
	}
	s.newSession.driftBaselineID = "remote"
	s.newSession.newWorktreeBase = ""
	s.newSession.worktreeTarget = launchWorktreeNew
	s.newSession.newWorktreeName = "sa-remote-check"
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "check remote baseline"})
		sessID := s.newSession.launchedSessionID
		meta := s.nav.sessionMeta[sessID]
		if meta == nil {
			t.Fatalf("missing sessionMeta for launched session %q", sessID)
		}
		foundBaseline := ""
		for _, f := range meta.fields {
			if f.Label == "Baseline" {
				foundBaseline = f.Value
			}
		}
		if foundBaseline != "origin/main" {
			t.Fatalf("launched session Baseline field = %q, want origin/main", foundBaseline)
		}
	})
	// Verify local node:node-west baseline also wires through cleanly.
	s.openNewSession("en", "wb-proj-ui", "")
	s.newSession.driftBaselineID = "node:node-west"
	s.newSession.newWorktreeBase = "node:node-west"
	s.newSession.worktreeTarget = launchWorktreeNew
	s.newSession.newWorktreeName = "sa-local-check"
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "check local baseline"})
		metaLocal := s.nav.sessionMeta[s.newSession.launchedSessionID]
		foundLocal := ""
		for _, f := range metaLocal.fields {
			if f.Label == "Baseline" {
				foundLocal = f.Value
			}
		}
		if foundLocal != "node-west/main" {
			t.Fatalf("launched session local Baseline field = %q, want node-west/main", foundLocal)
		}
	})

	// 2. Global project with CJK display Name uses ASCII Slug for auto-clone path and defaults unmaterialized node to launchWorktreeNew.
	cjkRec := projectRecord{
		ID:                "wb-proj-cjk",
		Name:              "设计系统",
		Slug:              "design-sys",
		Prefix:            "dsys",
		Kind:              projectKindGit,
		Scope:             projectScopeGlobal,
		RemoteURL:         "git@github.com:acme/design-sys.git",
		DefaultBaseBranch: "main",
		Nodes: []projectNodeBinding{
			{NodeID: "node-west", Path: "~/workspaces/design-sys", Materialized: true, DefaultBranch: "main"},
		},
	}
	s.projectRecords = append(s.projectRecords, cjkRec)
	s.syncSavedProject("en", cjkRec)

	s.openNewSession("en", "wb-proj-cjk", "")
	s.newSession.nodeID = "workstation-a"
	s.onLaunchNodeChanged("en")
	if s.newSession.worktreeTarget != launchWorktreeNew {
		t.Fatalf("unmaterialized Global node workstation-a worktreeTarget = %q, want %q", s.newSession.worktreeTarget, launchWorktreeNew)
	}
	inWindow(func() {
		s.commitNewSessionLaunch("en", composer.SubmitEvent{Text: "launch on windows"})
	})
	updated, ok := findProjectRecord(s.projectRecords, "wb-proj-cjk")
	if !ok {
		t.Fatal("missing wb-proj-cjk after launch")
	}
	if b, found := updated.bindingForNode("workstation-a"); !found || b.Path != `C:\workspaces\design-sys` {
		t.Fatalf("auto-cloned workstation-a binding = (%v, %+v), want C:\\workspaces\\design-sys (ASCII slug, Windows separator)", found, b)
	}

	// 3. Clone mode parent folder resolution appends repoSlug cleanly.
	fs := newWorkbenchNodeFS()
	if got := fs.resolveCloneDestination("node-west", "~/notes", "my-tool"); got != "~/notes/my-tool" {
		t.Fatalf("resolveCloneDestination(~/notes, my-tool) = %q, want ~/notes/my-tool", got)
	}
	if got := fs.resolveCloneDestination("workstation-a", `C:\workspaces`, "win-tool"); got != `C:\workspaces\win-tool` {
		t.Fatalf("resolveCloneDestination(C:\\workspaces, win-tool) = %q, want C:\\workspaces\\win-tool", got)
	}
}

func TestWorkbenchStateAndLaunchContracts(t *testing.T) {
	nodes := defaultWorkbenchNodes()

	t.Run("Reopen Edit Config assigns unique automation item IDs", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)

		st.openEditDialog(projects[0], nodes)
		st.Draft.NewActionName = "Lint"
		st.Draft.NewActionCommand = "golangci-lint run"
		if !st.Draft.addQuickAction() {
			t.Fatal("first addQuickAction failed")
		}
		st.Draft.NewSymlinkTarget = "cache-a"
		st.Draft.NewSymlinkSource = "~/notes/cache-a"
		if !st.Draft.addSymlink() {
			t.Fatal("first addSymlink failed")
		}
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); !ok {
			t.Fatalf("first saveDraft failed: %q", st.Draft.Error)
		}

		// Reopen Edit Config and add a second action & symlink; IDs must NOT collide with round 1!
		st.openEditDialog(projects[0], nodes)
		st.Draft.NewActionName = "Bench"
		st.Draft.NewActionCommand = "go test -bench=."
		if !st.Draft.addQuickAction() {
			t.Fatal("second addQuickAction failed")
		}
		st.Draft.NewSymlinkTarget = "cache-b"
		st.Draft.NewSymlinkSource = "~/notes/cache-b"
		if !st.Draft.addSymlink() {
			t.Fatal("second addSymlink failed")
		}
		qas := st.Draft.Automation.QuickActions
		if len(qas) < 4 {
			t.Fatalf("expected >=4 quick actions, got %+v", qas)
		}
		id1, id2 := qas[len(qas)-2].ID, qas[len(qas)-1].ID
		if id1 == id2 {
			t.Fatalf("duplicate QuickAction ID across reopen: %q == %q", id1, id2)
		}
		syms := st.Draft.Automation.Symlinks
		if len(syms) < 2 || syms[0].ID == syms[1].ID {
			t.Fatalf("duplicate Symlink ID across reopen: %+v", syms)
		}
		st.Draft.removeQuickAction(id2)
		st.Draft.removeSymlink(syms[1].ID)
		if len(st.Draft.Automation.QuickActions) != len(qas)-1 {
			t.Fatalf("removing second QuickAction deleted more than one item: %+v", st.Draft.Automation.QuickActions)
		}
		if len(st.Draft.Automation.Symlinks) != 1 || st.Draft.Automation.Symlinks[0].TargetPath != "cache-a" {
			t.Fatalf("removing second Symlink did not preserve first: %+v", st.Draft.Automation.Symlinks)
		}
	})

	t.Run("Global same-remote on already-bound node is rejected without clobbering binding or FS", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)

		// Directory mode: node-east already bound to ~/workspaces/studio-app; adding ~/workspaces/studio-app-mirror must fail.
		st.openNewDialog(nodes)
		st.Draft.NodeID = "node-east"
		st.Draft.Path = "~/workspaces/studio-app-mirror"
		if dedup := st.currentAddDedup(projects); dedup.Kind != projectDedupNodeAlreadyBound {
			t.Fatalf("expected projectDedupNodeAlreadyBound, got %+v", dedup)
		}
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); ok {
			t.Fatal("saveExistingDraft should reject second checkout on already-bound node")
		}
		if st.Draft.Error == "" {
			t.Fatal("expected clear error message for already-bound node")
		}
		if b, ok := projects[0].bindingForNode("node-east"); !ok || b.Path != "~/workspaces/studio-app" {
			t.Fatalf("existing node-east binding was clobbered: ok=%v b=%+v", ok, b)
		}

		// Clone mode: HTTPS equivalent of studio-app remote onto already-bound node-west must fail BEFORE cloning to disk.
		st.openNewDialog(nodes)
		st.Draft.AddMode = projectAddModeClone
		st.Draft.NodeID = "node-west"
		st.Draft.CloneURL = "https://github.com/acme/studio-app.git"
		st.Draft.Path = "~/workspaces/studio-app-extra"
		st.Draft.PathEdited = true
		if _, ok := st.saveDraft(&projects, nodes, "zh-Hans"); ok {
			t.Fatal("saveCloneDraft should reject clone of same remote on already-bound node")
		}
		if insp := st.ensureFS().inspectDirOnNode("node-west", "~/workspaces/studio-app-extra"); insp.Kind != dirInspectNotFound {
			t.Fatalf("rejected clone wrote directory to FS: %+v", insp)
		}
		if b, ok := projects[0].bindingForNode("node-west"); !ok || b.Path != "~/workspaces/studio-app" {
			t.Fatalf("existing node-west binding was clobbered: ok=%v b=%+v", ok, b)
		}

		// Unbind cleans up stale NodeOverrides for the removed node.
		if !unbindProjectNode(&projects, "wb-proj-ui", "node-west") {
			t.Fatal("unbindProjectNode(node-west) failed")
		}
		if _, stillHasOverride := projects[0].NodeOverrides["node-west"]; stillHasOverride {
			t.Fatal("unbindProjectNode left stale NodeOverrides for node-west")
		}
	})

	t.Run("Closed Add Project dialog performs zero FS probes across steady frames", func(t *testing.T) {
		projects := defaultWorkbenchProjects("zh-Hans")
		var st projectManagerState
		t.Cleanup(st.close)
		st.DialogOpen = false
		st.Draft.NodeID = "node-west"
		st.Draft.Path = "~/workspaces/studio-app"

		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			renderProjectFormDialog(&st, &projects, nodes, ui.Current().Locale(), true, nil, nil)
		}, 900, 700, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()
		before := st.ensureFS().inspectCount
		for range 30 {
			tt.Frame()
		}
		if after := st.ensureFS().inspectCount; after != before {
			t.Fatalf("closed Add Project dialog probed FS %d times across 30 idle frames", after-before)
		}
	})

	t.Run("On-demand clone failure aborts cleanly while matching-remote directory reuses", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt, inWindow := projectLaunchTester(t, s, 820)
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Conflicting repo already occupies ~/workspaces/render-lab on node-east (acme/render-lab.git != acme/conflict-lab.git).
		conflictProj := projectRecord{
			ID:                "wb-proj-conflict",
			Name:              "conflict-lab",
			Slug:              "render-lab",
			Prefix:            "cl",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/conflict-lab.git",
			DefaultBaseBranch: "main",
			Nodes: []projectNodeBinding{
				{NodeID: "node-west", Path: "~/workspaces/conflict-lab", Materialized: true, DefaultBranch: "main"},
			},
		}
		s.projectRecords = append(s.projectRecords, conflictProj)
		s.syncSavedProject("zh-Hans", conflictProj)

		s.openNewSession("zh-Hans", "wb-proj-conflict", "")
		s.newSession.nodeID = "node-east"
		s.onLaunchNodeChanged("zh-Hans")
		s.newSession.composer.ReplaceDraft("important unsent prompt")
		beforeSessions := len(s.nav.findProjectByID("wb-proj-conflict").Worktrees)

		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "important unsent prompt"})
		})
		if !s.newSession.open || s.newSession.active {
			t.Fatalf("failed on-demand clone must stay on launch form: open=%v active=%v", s.newSession.open, s.newSession.active)
		}
		if s.newSession.launchError == "" {
			t.Fatal("failed on-demand clone must set launchError")
		}
		if got := s.newSession.composer.Text; got != "important unsent prompt" {
			t.Fatalf("failed on-demand clone lost composer draft: got %q", got)
		}
		if updated, _ := findProjectRecord(s.projectRecords, "wb-proj-conflict"); updated != nil {
			if _, bound := updated.bindingForNode("node-east"); bound {
				t.Fatal("failed on-demand clone must not bind node-east")
			}
		}
		if len(s.nav.findProjectByID("wb-proj-conflict").Worktrees) != beforeSessions {
			t.Fatal("failed on-demand clone must not create worktrees or sessions")
		}

		// Matching remote already on node-east at ~/workspaces/render-lab reuses cleanly.
		reuseProj := projectRecord{
			ID:                "wb-proj-reuse",
			Name:              "render-lab-global",
			Slug:              "render-lab",
			Prefix:            "rl",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/render-lab.git",
			DefaultBaseBranch: "develop",
			Nodes: []projectNodeBinding{
				{NodeID: "node-west", Path: "~/workspaces/render-lab-node-west", Materialized: true, DefaultBranch: "develop"},
			},
		}
		s.projectRecords = append(s.projectRecords, reuseProj)
		s.syncSavedProject("zh-Hans", reuseProj)
		s.openNewSession("zh-Hans", "wb-proj-reuse", "")
		s.newSession.nodeID = "node-east"
		s.onLaunchNodeChanged("zh-Hans")
		tt.Frame()
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "reuse existing checkout"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("matching-remote reuse failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
		})
		tt.Frame()
		if s.newSession.open {
			t.Fatal("expected New Session to close after reduced-motion launch transition")
		}
		if updated, _ := findProjectRecord(s.projectRecords, "wb-proj-reuse"); updated != nil {
			if b, ok := updated.bindingForNode("node-east"); !ok || b.Path != "~/workspaces/render-lab" {
				t.Fatalf("matching-remote reuse did not bind ~/workspaces/render-lab: ok=%v b=%+v", ok, b)
			}
		}
	})

	t.Run("Manual branch/path collision rejected and AutoValue preview matches committed branch", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt, inWindow := projectLaunchTester(t, s, 820)
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Launch feat/a on node-west -> succeeds.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "feat/a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "first"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("initial feat/a launch failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
		})
		wtCountAfterFirst := len(s.nav.findProjectByID("wb-proj-ui").Worktrees)

		// Duplicate branch feat/a -> rejected.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "feat/a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "dup"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("duplicate branch feat/a should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}

		// Slug-colliding branch feat-a -> shares same worktree path as feat/a -> rejected.
		s.newSession.newWorktreeName = "feat-a"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "slug collide"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("path-colliding branch feat-a should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}

		// Windows case-insensitive branch collision on workstation-a (existing feat/nav-bar).
		s.newSession.nodeID = "workstation-a"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = "Feat/Nav-Bar"
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "win case collide"})
		})
		if s.newSession.active || !s.newSession.open || s.newSession.launchError == "" {
			t.Fatalf("Windows case-insensitive branch collision Feat/Nav-Bar should be rejected: active=%v open=%v err=%q", s.newSession.active, s.newSession.open, s.newSession.launchError)
		}
		if len(s.nav.findProjectByID("wb-proj-ui").Worktrees) != wtCountAfterFirst {
			t.Fatal("rejected branch collisions created unexpected worktrees")
		}

		// AutoValue preview branch matches committed branch even when base auto name is occupied.
		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = ""
		proj, _ := findProjectRecord(s.projectRecords, "wb-proj-ui")
		firstPreview := s.uniqueAutoWorktreeBranch(*proj, "node-west")
		// Occupy that exact branch first, then compute the new preview and commit with empty manual name.
		s.newSession.newWorktreeName = firstPreview
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "occupy"})
		})

		s.openNewSession("zh-Hans", "wb-proj-ui", "")
		s.newSession.nodeID = "node-west"
		s.newSession.worktreeTarget = launchWorktreeNew
		s.newSession.newWorktreeName = ""
		s.newSession.newWorktreeAutoSeq = 0
		proj, _ = findProjectRecord(s.projectRecords, "wb-proj-ui")
		preview := s.uniqueAutoWorktreeBranch(*proj, "node-west")
		if preview == firstPreview {
			t.Fatalf("uniqueAutoWorktreeBranch returned already-occupied branch %q", preview)
		}
		inWindow(func() {
			s.commitNewSessionLaunch("zh-Hans", composer.SubmitEvent{Text: "auto"})
			if !s.newSession.active || s.newSession.launchError != "" {
				t.Fatalf("auto worktree launch failed: active=%v err=%q", s.newSession.active, s.newSession.launchError)
			}
			var launchedBranch string
			for _, wt := range s.nav.findProjectByID("wb-proj-ui").Worktrees {
				for _, sess := range wt.Sessions {
					if sess.ID == s.newSession.launchedSessionID {
						launchedBranch = wt.Branch
						break
					}
				}
			}
			if launchedBranch != preview {
				t.Fatalf("committed auto worktree branch = %q, want %q", launchedBranch, preview)
			}
		})
	})

	t.Run("Global-to-Single demotion reconciles nav worktrees without re-homing dropped node sessions", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Initially wb-sess-shell (on node-west) is selected.
		if s.nav.selectedID != "wb-sess-shell" {
			t.Fatalf("expected initial selection wb-sess-shell, got %q", s.nav.selectedID)
		}
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		s.projectMgr.Draft.Scope = projectScopeSingleNode
		s.projectMgr.Draft.KeepNodeID = "workstation-a"
		saved, ok := s.projectMgr.saveDraft(&s.projectRecords, s.nodes, "zh-Hans")
		if !ok {
			t.Fatalf("save demotion failed: %q", s.projectMgr.Draft.Error)
		}
		s.syncSavedProject("zh-Hans", saved)

		navProj := s.nav.findProjectByID("wb-proj-ui")
		if navProj == nil {
			t.Fatal("missing wb-proj-ui in nav")
		}
		hasMainWorkstationA, hasNavWorkstationA := false, false
		for _, wt := range navProj.Worktrees {
			if wt.Node != "workstation-a" {
				t.Fatalf("dropped node worktree survived demotion: %+v", wt)
			}
			for _, sess := range wt.Sessions {
				if sess.ID == "wb-sess-shell" || sess.ID == "wb-sess-contrast" || sess.ID == "wb-sess-clip" {
					t.Fatalf("session %q from dropped node was re-homed onto workstation-a", sess.ID)
				}
			}
			if wt.Primary {
				hasMainWorkstationA = true
			}
			if wt.ID == "wb-wt-ui-nav" {
				hasNavWorkstationA = true
			}
		}
		if !hasMainWorkstationA || !hasNavWorkstationA {
			t.Fatalf("expected clean primary workstation-a worktree and surviving feat/nav-bar; got %+v", navProj.Worktrees)
		}
		if s.nav.selectedID == "wb-sess-shell" {
			t.Fatal("selectedID stayed on retired node-west session wb-sess-shell")
		}
	})

	t.Run("Leaving Project Config closes edit state and never pops fallback dialog", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		s.openProjectsManager("zh-Hans")
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		tt.Frame()
		if !s.showProjects || !s.projectMgr.DialogOpen || s.projectMgr.Draft.EditingID != "wb-proj-ui" {
			t.Fatal("expected full-pane Project Config open")
		}
		// Navigate away via Command Palette to Archived.
		s.handlePaletteChoice("zh-Hans", "act:open-archived")
		tt.Frame()
		if s.showProjects || s.projectMgr.DialogOpen || s.projectMgr.Draft.EditingID != "" {
			t.Fatalf("Edit Config stayed open after leaving Projects Manager: show=%v open=%v edit=%q", s.showProjects, s.projectMgr.DialogOpen, s.projectMgr.Draft.EditingID)
		}
		if tt.HasText("保存更改") {
			t.Fatal("fallback Configure Project modal popped up on Archived route")
		}
	})

	t.Run("Restoring archived session of removed project restores projectRecord and New Session target", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Remove docs-site (wb-proj-code), which has archived session wb-arch-stream-eof.
		if snap, ok := findProjectRecord(s.projectRecords, "wb-proj-code"); ok {
			s.projectMgr.rememberRemovedProject(snap.clone())
		}
		removeProjectByID(&s.projectRecords, "wb-proj-code")
		s.syncRemovedProject("wb-proj-code")
		if _, exists := findProjectRecord(s.projectRecords, "wb-proj-code"); exists {
			t.Fatal("wb-proj-code should be removed from projectRecords")
		}

		// Restore archived session -> project returns to BOTH nav AND projectRecords!
		s.restoreArchivedSessions("zh-Hans", []string{"wb-arch-stream-eof"})
		rec, exists := findProjectRecord(s.projectRecords, "wb-proj-code")
		if !exists || rec.Hidden || rec.RemoteURL != "git@github.com:acme/docs-site.git" {
			t.Fatalf("restoring archived session did not restore projectRecord: exists=%v rec=%+v", exists, rec)
		}
		s.openNewSession("zh-Hans", "wb-proj-code", "")
		if s.newSession.projectID != "wb-proj-code" {
			t.Fatalf("New Session projectID = %q, want wb-proj-code", s.newSession.projectID)
		}
	})

	t.Run("Locale switch migrates untouched built-in draft names without clobbering custom edits", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		tt := newWorkbenchTester(t, func() {
			theme.Adopt(ui.NewSignal(theme.AppearanceDark))
			s.View(Host{Chrome: ChromeWindows})
		}, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// Open Edit Config on Daily notes (untouched default name), switch locale to en.
		s.openProjectsManager("zh-Hans")
		s.projectMgr.openEditDialog(s.projectRecords[2], s.nodes)
		tt.SetLocale("en")
		tt.Frame()
		if s.projectMgr.Draft.Name != "Daily notes" {
			t.Fatalf("untouched built-in Draft.Name = %q after locale switch, want Daily notes", s.projectMgr.Draft.Name)
		}

		// Open Edit Config on studio-app in en, customize qa-dev while leaving qa-test untouched, switch to zh-Hans.
		s.projectMgr.openEditDialog(s.projectRecords[0], s.nodes)
		s.projectMgr.Draft.Automation.QuickActions[0].Name = "Custom Vite"
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if s.projectMgr.Draft.Automation.QuickActions[0].Name != "Custom Vite" {
			t.Fatalf("custom qa-dev name clobbered on locale switch: %q", s.projectMgr.Draft.Automation.QuickActions[0].Name)
		}
		if s.projectMgr.Draft.Automation.QuickActions[1].Name != "快检测试" {
			t.Fatalf("untouched qa-test did not migrate to zh-Hans: %q", s.projectMgr.Draft.Automation.QuickActions[1].Name)
		}
	})
}
