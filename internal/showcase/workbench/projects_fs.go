package workbench

import (
	"errors"
	"sort"
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type nodeDirInspectKind uint8

const (
	dirInspectEmpty nodeDirInspectKind = iota
	dirInspectUnsafe
	dirInspectNotFound
	dirInspectBareRepo
	dirInspectPlainFolder
	dirInspectGitRepo
	dirInspectGitSubdir
	dirInspectLinkedWorktree
)

type nodeDirInspection struct {
	Kind           nodeDirInspectKind
	NodeID         string
	NormalizedPath string
	RepoRoot       string
	RelativeSubdir string
	MainRepoRoot   string
	GitBranch      string
	RemoteURL      string
	Unborn         bool
}

func (in nodeDirInspection) isGit() bool {
	switch in.Kind {
	case dirInspectGitRepo, dirInspectGitSubdir, dirInspectLinkedWorktree:
		return true
	default:
		return false
	}
}

func (in nodeDirInspection) isSelectable() bool {
	switch in.Kind {
	case dirInspectPlainFolder, dirInspectGitRepo, dirInspectGitSubdir, dirInspectLinkedWorktree:
		return true
	default:
		return false
	}
}

func (in nodeDirInspection) effectivePath() string {
	switch in.Kind {
	case dirInspectGitSubdir:
		if in.RepoRoot != "" {
			return in.RepoRoot
		}
	case dirInspectLinkedWorktree:
		if in.MainRepoRoot != "" {
			return in.MainRepoRoot
		}
	}
	return in.NormalizedPath
}

func (in nodeDirInspection) errorMessage(locale string) string {
	switch in.Kind {
	case dirInspectUnsafe:
		return wbText(locale,
			"系统目录、用户主目录或根目录不能直接注册为项目",
			"System, home, or root directories cannot be registered as a project")
	case dirInspectBareRepo:
		return wbText(locale,
			"Bare 仓库不含工作目录，不能直接注册为项目",
			"Bare repositories have no working tree and cannot be registered as a project")
	case dirInspectNotFound:
		return wbText(locale,
			"目标节点上未找到该目录，请检查路径或先创建目录",
			"Directory not found on this node; check the path or create it first")
	default:
		return ""
	}
}

type simDirNode struct {
	path           string
	name           string
	gitRepo        bool
	bareRepo       bool
	unborn         bool
	linkedMainRoot string
	gitBranch      string
	remoteURL      string
	hidden         bool
	children       []string
}

type simNodeFS struct {
	nodeID      string
	style       pathpicker.PathStyle
	homePath    string
	defaultRoot string
	places      []pathpicker.Place
	dirs        map[string]*simDirNode
}

// workbenchNodeFS provides a deterministic, zero-disk-I/O multi-node simulated
// filesystem backing ui/pathpicker in the workbench Project Management flows.
type workbenchNodeFS struct {
	nodes        map[string]*simNodeFS
	inspectCount int
}

func newWorkbenchNodeFS() *workbenchNodeFS {
	fs := &workbenchNodeFS{
		nodes: make(map[string]*simNodeFS, 4),
	}

	nodeWest := newSimPOSIXNode("node-west")
	nodeWest.addDir("~/workspaces/studio-app", true, "main", "git@github.com:acme/studio-app.git")
	nodeWest.ensureDir("~/workspaces/studio-app/packages/web")
	nodeWest.addLinkedWorktree("~/workspaces/studio-app-wt-nav", "~/workspaces/studio-app", "feat/nav-bar")
	nodeWest.addDir("~/workspaces/docs-site", true, "main", "git@github.com:acme/docs-site.git")
	nodeWest.addDir("~/workspaces/orbit-cli", true, "main", "https://github.com/acme/orbit-cli.git")
	nodeWest.addDir("~/workspaces/local-proto", true, "main", "")
	emptyLab := nodeWest.addDir("~/workspaces/empty-lab", true, "main", "")
	if emptyLab != nil {
		emptyLab.unborn = true
	}
	nodeWest.addBareRepo("~/workspaces/archive.git")
	nodeWest.addDir("~/notes/scratch", false, "", "")
	fs.nodes["node-west"] = nodeWest

	nodeEast := newSimPOSIXNode("node-east")
	nodeEast.addDir("~/workspaces/studio-app", true, "main", "https://github.com/acme/studio-app.git")
	nodeEast.addDir("~/workspaces/studio-app-mirror", true, "develop", "git@github.com:acme/studio-app.git")
	nodeEast.addDir("~/workspaces/render-lab", true, "develop", "git@github.com:acme/render-lab.git")
	fs.nodes["node-east"] = nodeEast

	nodeB := newSimPOSIXNode("node-b")
	nodeB.addDir("~/workspaces/orbit-web", true, "main", "git@github.com:acme/orbit-web.git")
	nodeB.addDir("~/workspaces/bench-suite", true, "main", "")
	fs.nodes["node-b"] = nodeB

	workstationA := newSimWindowsNode("workstation-a")
	workstationA.addDir(`C:\workspaces\studio-app`, true, "main", "git@github.com:acme/studio-app.git")
	workstationA.addDir(`C:\workspaces\desktop-tools`, true, "main", "https://github.com/acme/desktop-tools.git")
	workstationA.addDir(`~\notes\daily`, false, "", "")
	fs.nodes["workstation-a"] = workstationA

	return fs
}

func newSimPOSIXNode(nodeID string) *simNodeFS {
	n := &simNodeFS{
		nodeID:      nodeID,
		style:       pathpicker.PathStylePOSIX,
		homePath:    "~",
		defaultRoot: "~/workspaces",
		places: []pathpicker.Place{
			{Label: "workspaces", Path: "~/workspaces", Icon: icons.FolderGit2()},
			{Label: "notes", Path: "~/notes", Icon: icons.Folder()},
		},
		dirs: make(map[string]*simDirNode),
	}
	n.ensureDir("~")
	n.ensureDir("~/workspaces")
	n.ensureDir("~/notes")
	return n
}

func newSimWindowsNode(nodeID string) *simNodeFS {
	n := &simNodeFS{
		nodeID:      nodeID,
		style:       pathpicker.PathStyleWindows,
		homePath:    "~",
		defaultRoot: `C:\workspaces`,
		places: []pathpicker.Place{
			{Label: "workspaces", Path: `C:\workspaces`, Icon: icons.FolderGit2()},
			{Label: "notes", Path: `~\notes`, Icon: icons.Folder()},
		},
		dirs: make(map[string]*simDirNode),
	}
	n.ensureDir(`C:\`)
	n.ensureDir(`C:\workspaces`)
	n.ensureDir("~")
	n.ensureDir(`~\notes`)
	return n
}

func (n *simNodeFS) lookupKey(raw string) string {
	norm := normalizeNodePath(raw, n.style)
	if n.style == pathpicker.PathStyleWindows {
		return strings.ToLower(norm)
	}
	return norm
}

func (n *simNodeFS) ensureDir(raw string) *simDirNode {
	norm := normalizeNodePath(raw, n.style)
	if norm == "" {
		return nil
	}
	key := n.lookupKey(norm)
	if existing, ok := n.dirs[key]; ok {
		return existing
	}
	base := nodePathBaseName(norm, n.style)
	node := &simDirNode{
		path:   norm,
		name:   base,
		hidden: strings.HasPrefix(base, "."),
	}
	n.dirs[key] = node

	if parent, ok := nodePathParent(norm, n.style); ok && parent != "" {
		parentNode := n.ensureDir(parent)
		if parentNode != nil && !stringSliceContains(parentNode.children, key) {
			parentNode.children = append(parentNode.children, key)
		}
	}
	return node
}

func (n *simNodeFS) addDir(raw string, gitRepo bool, branch, remoteURL string) *simDirNode {
	dir := n.ensureDir(raw)
	if dir == nil {
		return nil
	}
	dir.gitRepo = gitRepo
	dir.bareRepo = false
	dir.linkedMainRoot = ""
	dir.unborn = false
	dir.gitBranch = branch
	dir.remoteURL = remoteURL
	return dir
}

func (n *simNodeFS) addBareRepo(raw string) *simDirNode {
	dir := n.ensureDir(raw)
	if dir == nil {
		return nil
	}
	dir.gitRepo = false
	dir.bareRepo = true
	dir.linkedMainRoot = ""
	dir.unborn = false
	dir.gitBranch = ""
	dir.remoteURL = ""
	return dir
}

func (n *simNodeFS) addLinkedWorktree(raw, mainRoot, branch string) *simDirNode {
	dir := n.ensureDir(raw)
	if dir == nil {
		return nil
	}
	dir.gitRepo = false
	dir.bareRepo = false
	dir.unborn = false
	dir.linkedMainRoot = normalizeNodePath(mainRoot, n.style)
	dir.gitBranch = branch
	dir.remoteURL = ""
	return dir
}

func (f *workbenchNodeFS) nodeFS(nodeID string) *simNodeFS {
	if f == nil {
		return nil
	}
	if nodeID == "" {
		return f.nodes["node-west"]
	}
	if n, ok := f.nodes[nodeID]; ok {
		return n
	}
	return nil
}

func (f *workbenchNodeFS) styleForNode(nodeID string) pathpicker.PathStyle {
	if n := f.nodeFS(nodeID); n != nil {
		return n.style
	}
	return pathpicker.PathStylePOSIX
}

func (f *workbenchNodeFS) homePathForNode(nodeID string) string {
	if n := f.nodeFS(nodeID); n != nil {
		return n.homePath
	}
	return "~"
}

func (f *workbenchNodeFS) defaultStartPath(nodeID string) string {
	if n := f.nodeFS(nodeID); n != nil {
		return n.defaultRoot
	}
	return "~/workspaces"
}

func (f *workbenchNodeFS) placesForNode(nodeID string) []pathpicker.Place {
	if n := f.nodeFS(nodeID); n != nil {
		return append([]pathpicker.Place(nil), n.places...)
	}
	return nil
}

func (f *workbenchNodeFS) loadDirectory(nodeID string, req pathpicker.LoadRequest) pathpicker.DirectoryResult {
	n := f.nodeFS(nodeID)
	if n == nil {
		return pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    pathpicker.LoadNotFound,
		}
	}
	norm := normalizeNodePath(req.Path, n.style)
	if norm == "" {
		norm = n.defaultRoot
	}
	dir, ok := n.dirs[n.lookupKey(norm)]
	if !ok {
		return pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      norm,
			Status:    pathpicker.LoadNotFound,
		}
	}
	entries := make([]pathpicker.Entry, 0, len(dir.children))
	for _, childKey := range dir.children {
		child := n.dirs[childKey]
		if child == nil {
			continue
		}
		if child.hidden && !req.IncludeHidden {
			continue
		}
		entries = append(entries, pathpicker.Entry{
			Name:      child.name,
			Path:      child.path,
			IsDir:     true,
			Hidden:    child.hidden,
			GitRepo:   (child.gitRepo && !child.bareRepo) || child.linkedMainRoot != "",
			GitBranch: child.gitBranch,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return pathpicker.DirectoryResult{
		RequestID: req.RequestID,
		Path:      dir.path,
		Status:    pathpicker.LoadReady,
		Entries:   entries,
	}
}

func (f *workbenchNodeFS) createDirectory(nodeID string, req pathpicker.CreateRequest, locale string) pathpicker.CreateResult {
	n := f.nodeFS(nodeID)
	if n == nil {
		return pathpicker.CreateResult{
			RequestID:    req.RequestID,
			ParentPath:   req.ParentPath,
			ErrorMessage: wbText(locale, "未找到目标节点", "Target node unavailable"),
		}
	}
	parentNorm := normalizeNodePath(req.ParentPath, n.style)
	name := strings.TrimSpace(req.Name)
	fullNorm := normalizeNodePath(req.FullPath, n.style)
	if fullNorm == "" && parentNorm != "" && name != "" {
		fullNorm = joinNodeStylePath(parentNorm, name, n.style)
	}
	if parentNorm == "" && fullNorm != "" {
		parentNorm, _ = nodePathParent(fullNorm, n.style)
	}
	if name == "" && fullNorm != "" {
		name = nodePathBaseName(fullNorm, n.style)
	}
	if name == "" || parentNorm == "" || fullNorm == "" || strings.ContainsAny(name, `/\`) {
		return pathpicker.CreateResult{
			RequestID:    req.RequestID,
			ParentPath:   parentNorm,
			ErrorMessage: wbText(locale, "目录名称无效", "Invalid folder name"),
		}
	}
	if _, ok := n.dirs[n.lookupKey(parentNorm)]; !ok {
		return pathpicker.CreateResult{
			RequestID:    req.RequestID,
			ParentPath:   parentNorm,
			ErrorMessage: wbText(locale, "父目录不存在", "Parent directory does not exist"),
		}
	}
	if _, exists := n.dirs[n.lookupKey(fullNorm)]; exists {
		return pathpicker.CreateResult{
			RequestID:    req.RequestID,
			ParentPath:   parentNorm,
			ErrorMessage: wbText(locale, "同名目录已存在", "Folder already exists"),
		}
	}
	created := n.addDir(fullNorm, false, "", "")
	return pathpicker.CreateResult{
		RequestID:   req.RequestID,
		ParentPath:  parentNorm,
		CreatedPath: created.path,
		Entry: &pathpicker.Entry{
			Name:   created.name,
			Path:   created.path,
			IsDir:  true,
			Hidden: created.hidden,
		},
	}
}

func isUnsafeNodePath(norm string, style pathpicker.PathStyle) bool {
	if norm == "" || isNodePathRoot(norm, style) {
		return true
	}
	lower := strings.ToLower(norm)
	if style == pathpicker.PathStyleWindows {
		for _, exact := range []string{
			`~\downloads`,
			`~\desktop`,
			`~\documents`,
			`~\pictures`,
			`~\videos`,
			`~\music`,
			`~\appdata`,
			`c:\users`,
		} {
			if lower == exact {
				return true
			}
		}
		for _, prefix := range []string{
			`c:\windows`,
			`c:\program files`,
			`c:\program files (x86)`,
			`c:\programdata`,
			`c:\system volume information`,
		} {
			if lower == prefix || strings.HasPrefix(lower, prefix+`\`) {
				return true
			}
		}
		if rest, ok := strings.CutPrefix(lower, `c:\users\`); ok {
			segs := strings.Split(rest, `\`)
			if len(segs) == 1 && segs[0] != "" {
				return true
			}
			if len(segs) == 2 {
				switch segs[1] {
				case "downloads", "desktop", "documents", "pictures", "videos", "music", "appdata":
					return true
				}
			}
		}
		return false
	}

	for _, exact := range []string{
		"~/downloads",
		"~/desktop",
		"~/documents",
		"~/pictures",
		"~/movies",
		"~/music",
		"~/library",
		"/tmp",
		"/home",
		"/users",
	} {
		if lower == exact {
			return true
		}
	}
	for _, prefix := range []string{
		"/etc",
		"/usr",
		"/var",
		"/bin",
		"/sbin",
		"/lib",
		"/lib64",
		"/boot",
		"/dev",
		"/proc",
		"/sys",
		"/root",
		"/system",
		"/library",
		"/applications",
		"/private",
	} {
		if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
			return true
		}
	}
	for _, homeBase := range []string{"/home/", "/users/"} {
		if rest, ok := strings.CutPrefix(lower, homeBase); ok {
			segs := strings.Split(rest, "/")
			if len(segs) == 1 && segs[0] != "" {
				return true
			}
			if len(segs) == 2 {
				switch segs[1] {
				case "downloads", "desktop", "documents", "pictures", "movies", "music", "library":
					return true
				}
			}
		}
	}
	return false
}

func isAbsoluteOrHomeNodePath(norm string, style pathpicker.PathStyle) bool {
	if norm == "" {
		return false
	}
	if style == pathpicker.PathStyleWindows {
		return hasWindowsDrivePrefix(norm) || norm == "~" || strings.HasPrefix(norm, `~\`)
	}
	return strings.HasPrefix(norm, "/") || norm == "~" || strings.HasPrefix(norm, "~/")
}

func (f *workbenchNodeFS) inspectDirOnNode(nodeID, rawPath string) nodeDirInspection {
	if f != nil {
		f.inspectCount++
	}
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return nodeDirInspection{Kind: dirInspectEmpty, NodeID: nodeID}
	}
	n := f.nodeFS(nodeID)
	if n == nil {
		return nodeDirInspection{Kind: dirInspectNotFound, NodeID: nodeID, NormalizedPath: trimmed}
	}
	norm := normalizeNodePath(trimmed, n.style)
	if norm == "" {
		return nodeDirInspection{Kind: dirInspectEmpty, NodeID: n.nodeID}
	}
	if isUnsafeNodePath(norm, n.style) {
		return nodeDirInspection{
			Kind:           dirInspectUnsafe,
			NodeID:         n.nodeID,
			NormalizedPath: norm,
		}
	}
	dir, ok := n.dirs[n.lookupKey(norm)]
	if !ok {
		return nodeDirInspection{
			Kind:           dirInspectNotFound,
			NodeID:         n.nodeID,
			NormalizedPath: norm,
		}
	}
	if dir.bareRepo {
		return nodeDirInspection{
			Kind:           dirInspectBareRepo,
			NodeID:         n.nodeID,
			NormalizedPath: dir.path,
			RepoRoot:       dir.path,
			RemoteURL:      dir.remoteURL,
		}
	}
	if dir.linkedMainRoot != "" {
		mainRoot := dir.linkedMainRoot
		branch := dir.gitBranch
		remoteURL := dir.remoteURL
		unborn := false
		if mainDir, found := n.dirs[n.lookupKey(mainRoot)]; found {
			mainRoot = mainDir.path
			if mainDir.gitBranch != "" {
				branch = mainDir.gitBranch
			}
			remoteURL = mainDir.remoteURL
			unborn = mainDir.unborn
		}
		return nodeDirInspection{
			Kind:           dirInspectLinkedWorktree,
			NodeID:         n.nodeID,
			NormalizedPath: dir.path,
			RepoRoot:       mainRoot,
			MainRepoRoot:   mainRoot,
			GitBranch:      branch,
			RemoteURL:      remoteURL,
			Unborn:         unborn,
		}
	}
	if dir.gitRepo {
		return nodeDirInspection{
			Kind:           dirInspectGitRepo,
			NodeID:         n.nodeID,
			NormalizedPath: dir.path,
			RepoRoot:       dir.path,
			GitBranch:      dir.gitBranch,
			RemoteURL:      dir.remoteURL,
			Unborn:         dir.unborn,
		}
	}

	// Walk parent chain to detect subdirectories inside an existing Git repo or linked worktree.
	var relParts []string
	cur := dir.path
	for {
		parent, hasParent := nodePathParent(cur, n.style)
		if !hasParent || parent == "" || parent == cur {
			break
		}
		relParts = append(relParts, nodePathBaseName(cur, n.style))
		if anc, found := n.dirs[n.lookupKey(parent)]; found {
			if anc.bareRepo || anc.linkedMainRoot != "" || anc.gitRepo {
				rel := reverseJoinPOSIX(relParts)
				if anc.bareRepo {
					return nodeDirInspection{
						Kind:           dirInspectBareRepo,
						NodeID:         n.nodeID,
						NormalizedPath: dir.path,
						RepoRoot:       anc.path,
						RelativeSubdir: rel,
						RemoteURL:      anc.remoteURL,
					}
				}
				if anc.linkedMainRoot != "" {
					mainRoot := anc.linkedMainRoot
					branch := anc.gitBranch
					remoteURL := anc.remoteURL
					unborn := false
					if mainDir, okMain := n.dirs[n.lookupKey(mainRoot)]; okMain {
						mainRoot = mainDir.path
						if mainDir.gitBranch != "" {
							branch = mainDir.gitBranch
						}
						remoteURL = mainDir.remoteURL
						unborn = mainDir.unborn
					}
					return nodeDirInspection{
						Kind:           dirInspectLinkedWorktree,
						NodeID:         n.nodeID,
						NormalizedPath: dir.path,
						RepoRoot:       mainRoot,
						MainRepoRoot:   mainRoot,
						RelativeSubdir: rel,
						GitBranch:      branch,
						RemoteURL:      remoteURL,
						Unborn:         unborn,
					}
				}
				return nodeDirInspection{
					Kind:           dirInspectGitSubdir,
					NodeID:         n.nodeID,
					NormalizedPath: dir.path,
					RepoRoot:       anc.path,
					RelativeSubdir: rel,
					GitBranch:      anc.gitBranch,
					RemoteURL:      anc.remoteURL,
					Unborn:         anc.unborn,
				}
			}
		}
		cur = parent
	}

	return nodeDirInspection{
		Kind:           dirInspectPlainFolder,
		NodeID:         n.nodeID,
		NormalizedPath: dir.path,
	}
}

func reverseJoinPOSIX(parts []string) string {
	n := len(parts)
	if n == 0 {
		return ""
	}
	rev := make([]string, n)
	for i := range parts {
		rev[n-1-i] = parts[i]
	}
	return strings.Join(rev, "/")
}

func (f *workbenchNodeFS) initGitOnNode(nodeID, rawPath string) error {
	insp := f.inspectDirOnNode(nodeID, rawPath)
	switch insp.Kind {
	case dirInspectEmpty, dirInspectNotFound:
		return errors.New("directory does not exist")
	case dirInspectUnsafe:
		return errors.New("unsafe directory path")
	case dirInspectGitRepo, dirInspectGitSubdir, dirInspectLinkedWorktree, dirInspectBareRepo:
		return errors.New("already a git repository")
	case dirInspectPlainFolder:
		n := f.nodeFS(nodeID)
		if n == nil {
			return errors.New("target node unavailable")
		}
		dir := n.dirs[n.lookupKey(insp.NormalizedPath)]
		if dir == nil {
			return errors.New("directory does not exist")
		}
		dir.gitRepo = true
		dir.bareRepo = false
		dir.linkedMainRoot = ""
		dir.unborn = false
		dir.gitBranch = "main"
		dir.remoteURL = ""
		return nil
	default:
		return errors.New("directory cannot be initialized")
	}
}

func (f *workbenchNodeFS) cloneRepoOnNode(nodeID, targetPath, remoteURL, branch string) error {
	n := f.nodeFS(nodeID)
	if n == nil {
		return errors.New("target node unavailable")
	}
	trimmedRemote := strings.TrimSpace(remoteURL)
	if _, _, ok := parseCanonicalGitRemote(trimmedRemote); !ok {
		return errors.New("invalid git remote url")
	}
	norm := normalizeNodePath(targetPath, n.style)
	if norm == "" || !isAbsoluteOrHomeNodePath(norm, n.style) || isUnsafeNodePath(norm, n.style) {
		return errors.New("invalid target directory path")
	}
	parent, hasParent := nodePathParent(norm, n.style)
	if !hasParent || parent == "" {
		return errors.New("invalid parent directory")
	}
	if !isNodePathRoot(parent, n.style) && isUnsafeNodePath(parent, n.style) {
		return errors.New("unsafe parent directory")
	}
	if existing, exists := n.dirs[n.lookupKey(norm)]; exists {
		if existing.gitRepo || existing.bareRepo || existing.linkedMainRoot != "" || len(existing.children) > 0 {
			return errors.New("target directory already exists and is not empty")
		}
	}
	// Do not allow cloning inside an existing repository or bare repository.
	cur := parent
	for {
		if anc, found := n.dirs[n.lookupKey(cur)]; found {
			if anc.gitRepo || anc.bareRepo || anc.linkedMainRoot != "" {
				return errors.New("cannot clone inside an existing git repository")
			}
		}
		next, ok := nodePathParent(cur, n.style)
		if !ok || next == "" || next == cur {
			break
		}
		cur = next
	}

	b := strings.TrimSpace(branch)
	if b == "" {
		b = "main"
	}
	dir := n.ensureDir(norm)
	if dir == nil {
		return errors.New("could not create target directory")
	}
	dir.gitRepo = true
	dir.bareRepo = false
	dir.linkedMainRoot = ""
	dir.unborn = false
	dir.gitBranch = b
	dir.remoteURL = trimmedRemote
	return nil
}

func (f *workbenchNodeFS) resolveCloneDestination(nodeID, rawPath, repoSlug string) string {
	n := f.nodeFS(nodeID)
	trimmed := strings.TrimSpace(rawPath)
	slug := strings.TrimSpace(repoSlug)
	if n == nil {
		return trimmed
	}
	norm := normalizeNodePath(trimmed, n.style)
	if norm == "" {
		if slug != "" {
			return joinNodeStylePath(n.defaultRoot, slug, n.style)
		}
		return ""
	}
	if slug == "" {
		return norm
	}
	// If the user selected or typed an existing container folder (default root,
	// quick place, or non-empty plain folder), append the repository slug cleanly.
	if existing, ok := n.dirs[n.lookupKey(norm)]; ok && !existing.gitRepo && !existing.bareRepo && existing.linkedMainRoot == "" {
		isPlace := f.samePathOnNode(nodeID, norm, n.defaultRoot)
		if !isPlace {
			for _, pl := range n.places {
				if f.samePathOnNode(nodeID, norm, pl.Path) {
					isPlace = true
					break
				}
			}
		}
		if isPlace || len(existing.children) > 0 {
			return joinNodeStylePath(existing.path, slug, n.style)
		}
	}
	return norm
}

func (f *workbenchNodeFS) detectGitOnNode(nodeID, rawPath string) bool {
	return f.inspectDirOnNode(nodeID, rawPath).isGit()
}

func (f *workbenchNodeFS) detectRemoteOnNode(nodeID, rawPath string) string {
	insp := f.inspectDirOnNode(nodeID, rawPath)
	if !insp.isGit() {
		return ""
	}
	return insp.RemoteURL
}

func (f *workbenchNodeFS) samePathOnNode(nodeID, a, b string) bool {
	style := f.styleForNode(nodeID)
	na := normalizeNodePath(a, style)
	nb := normalizeNodePath(b, style)
	if style == pathpicker.PathStyleWindows {
		return strings.EqualFold(na, nb)
	}
	return na == nb
}

func (f *workbenchNodeFS) pickerOptions(
	nodeID string,
	state *pathpicker.State,
	locale string,
	reduced bool,
	placeholder string,
	onConfirm func(pathpicker.ConfirmEvent),
) pathpicker.Options {
	return f.pickerOptionsWithPolicy(nodeID, state, locale, reduced, placeholder, pathpicker.CreateExplicit, onConfirm)
}

func (f *workbenchNodeFS) pickerOptionsWithPolicy(
	nodeID string,
	state *pathpicker.State,
	locale string,
	reduced bool,
	placeholder string,
	policy pathpicker.CreatePolicy,
	onConfirm func(pathpicker.ConfirmEvent),
) pathpicker.Options {
	start := f.defaultStartPath(nodeID)
	return pathpicker.Options{
		Mode:            pathpicker.ModeDirectory,
		CreatePolicy:    policy,
		PathStyle:       f.styleForNode(nodeID),
		ContextSubtitle: prop.Str(nodeID + " · " + start),
		Placeholder:     prop.Str(placeholder),
		HomePath:        prop.Str(f.homePathForNode(nodeID)),
		Shortcuts:       func() []pathpicker.Place { return f.placesForNode(nodeID) },
		OnLoadDirectory: func(req pathpicker.LoadRequest) {
			state.ApplyDirectoryResult(f.loadDirectory(nodeID, req))
		},
		OnCreateDirectory: func(req pathpicker.CreateRequest) {
			state.ApplyCreateResult(f.createDirectory(nodeID, req, locale))
		},
		OnConfirm: onConfirm,
	}
}

func nodePathExplicitStyle(style pathpicker.PathStyle) pathpicker.PathStyle {
	if style == pathpicker.PathStyleWindows {
		return pathpicker.PathStyleWindows
	}
	return pathpicker.PathStylePOSIX
}

func hasWindowsDrivePrefix(s string) bool {
	if len(s) < 2 || s[1] != ':' {
		return false
	}
	c := s[0]
	if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
		return false
	}
	return len(s) == 2 || s[2] == '\\' || s[2] == '/'
}

func normalizeNodePath(raw string, style pathpicker.PathStyle) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if style != pathpicker.PathStyleWindows {
		s = strings.ReplaceAll(s, `\`, "/")
	}
	return pathpicker.NormalizePath(s, nodePathExplicitStyle(style))
}

func isNodePathRoot(raw string, style pathpicker.PathStyle) bool {
	return pathpicker.IsRootPath(normalizeNodePath(raw, style), nodePathExplicitStyle(style))
}

func nodePathParent(raw string, style pathpicker.PathStyle) (string, bool) {
	return pathpicker.ParentPath(normalizeNodePath(raw, style), nodePathExplicitStyle(style))
}

func nodePathBaseName(raw string, style pathpicker.PathStyle) string {
	return pathpicker.BaseName(normalizeNodePath(raw, style), nodePathExplicitStyle(style))
}

func joinNodeStylePath(dir, name string, style pathpicker.PathStyle) string {
	normDir := normalizeNodePath(dir, style)
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return normDir
	}
	if style != pathpicker.PathStyleWindows {
		trimmed = strings.ReplaceAll(trimmed, `\`, "/")
	}
	return pathpicker.JoinPath(normDir, trimmed, nodePathExplicitStyle(style))
}
