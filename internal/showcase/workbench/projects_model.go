package workbench

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

type projectAddMode string

const (
	projectAddModeExisting projectAddMode = "existing"
	projectAddModeClone    projectAddMode = "clone"
)

type projectKind string

const (
	projectKindGit    projectKind = "git"
	projectKindFolder projectKind = "folder"
)

type projectScope string

const (
	projectScopeSingleNode projectScope = "single"
	projectScopeGlobal     projectScope = "global"
)

const (
	projectFilterAll    = "all"
	projectFilterGlobal = "global"
	projectFilterSingle = "single"
	projectFilterHidden = "hidden"

	projectConfigTabGeneral   = "general"
	projectConfigTabCarryOver = "carryover"
	projectConfigTabHooks     = "hooks"

	projectConfigScopeShared = "__shared__"
	defaultTeardownTimeout   = 60
)

type projectSymlinkRule struct {
	ID             string
	TargetPath     string
	SourcePath     string
	AutoGitExclude bool
}

type projectHookPolicy string

const (
	hookPolicyInherit projectHookPolicy = "inherit"
	hookPolicyAppend  projectHookPolicy = "append"
	hookPolicyLocal   projectHookPolicy = "local"
	hookPolicyDisable projectHookPolicy = "disable"
)

type projectHooksConfig struct {
	SetupPolicy        projectHookPolicy
	SetupCommand       string
	WaitBeforeAgent    bool
	TeardownPolicy     projectHookPolicy
	TeardownCommand    string
	TeardownTimeoutSec int
}

func (h projectHooksConfig) effectiveSetupPolicy() projectHookPolicy {
	switch h.SetupPolicy {
	case hookPolicyAppend, hookPolicyLocal, hookPolicyDisable:
		return h.SetupPolicy
	default:
		return hookPolicyInherit
	}
}

func (h projectHooksConfig) effectiveTeardownPolicy() projectHookPolicy {
	switch h.TeardownPolicy {
	case hookPolicyAppend, hookPolicyLocal, hookPolicyDisable:
		return h.TeardownPolicy
	default:
		return hookPolicyInherit
	}
}

func (h projectHooksConfig) effectiveTeardownTimeout() int {
	if h.TeardownTimeoutSec <= 0 {
		return defaultTeardownTimeout
	}
	return h.TeardownTimeoutSec
}

type projectQuickAction struct {
	ID              string
	Name            string
	Command         string
	AutoRunOnCreate bool
	StopOnArchive   bool
}

type projectAutomationConfig struct {
	Symlinks     []projectSymlinkRule
	CopyPatterns []string
	Hooks        projectHooksConfig
	QuickActions []projectQuickAction
}

func (a projectAutomationConfig) clone() projectAutomationConfig {
	cp := a
	cp.Symlinks = slices.Clone(a.Symlinks)
	cp.CopyPatterns = slices.Clone(a.CopyPatterns)
	cp.QuickActions = slices.Clone(a.QuickActions)
	return cp
}

func projectAutomationEqual(a, b projectAutomationConfig) bool {
	return a.Hooks == b.Hooks &&
		slices.Equal(a.Symlinks, b.Symlinks) &&
		slices.Equal(a.CopyPatterns, b.CopyPatterns) &&
		slices.Equal(a.QuickActions, b.QuickActions)
}

func cloneProjectNodeOverrides(src map[string]projectAutomationConfig) map[string]projectAutomationConfig {
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]projectAutomationConfig, len(src))
	for k, v := range src {
		out[k] = v.clone()
	}
	return out
}

func projectNodeOverridesEqual(a, b map[string]projectAutomationConfig) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || !projectAutomationEqual(va, vb) {
			return false
		}
	}
	return true
}

type nodeHostInfo struct {
	ID          string
	Label       string
	DefaultRoot string
	Online      bool
}

type projectWorktreeEntry struct {
	ID     string
	Name   string
	Branch string
	Path   string
	IsMain bool
}

type projectNodeBinding struct {
	NodeID        string
	Path          string
	CustomPath    bool
	Materialized  bool
	Unborn        bool
	DefaultBranch string
	AheadOfRemote int
	BehindRemote  int
	DirtyFiles    int
	Worktrees     []projectWorktreeEntry
}

type projectRecord struct {
	ID                string
	Name              string
	Slug              string
	Prefix            string
	Kind              projectKind
	Scope             projectScope
	RemoteURL         string
	PinnedNodeID      string
	Hidden            bool
	DefaultBaseBranch string
	Automation        projectAutomationConfig
	NodeOverrides     map[string]projectAutomationConfig
	Nodes             []projectNodeBinding
}

func (p projectRecord) effectiveSlug() string {
	if s := sanitizeProjectSlug(p.Slug); s != "" {
		return s
	}
	if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(p.RemoteURL)); ok {
		if s := sanitizeProjectSlug(repoSlug); s != "" {
			return s
		}
	}
	if b, ok := p.primaryBinding(); ok && strings.TrimSpace(b.Path) != "" {
		style := pathpicker.PathStylePOSIX
		if hasWindowsDrivePrefix(b.Path) || strings.Contains(b.Path, `\`) {
			style = pathpicker.PathStyleWindows
		}
		if !isNodePathRoot(b.Path, style) {
			if s := sanitizeProjectSlug(nodePathBaseName(b.Path, style)); s != "" {
				return s
			}
		}
	}
	if s := sanitizeProjectSlug(p.Name); s != "" {
		return s
	}
	if s := sanitizeProjectSlug(p.Prefix); s != "" {
		return s
	}
	return "project"
}

type projectBaselineOption struct {
	ID          string
	Label       string
	Detail      string
	NodeID      string
	Branch      string
	IsRemote    bool
	Ahead       int
	Behind      int
	DirtyFiles  int
	Recommended bool
}

type projectDedupKind uint8

const (
	projectDedupNone projectDedupKind = iota
	projectDedupExactBinding
	projectDedupBindGlobal
	projectDedupNodeAlreadyBound
)

type projectDedupResult struct {
	Kind         projectDedupKind
	ProjectID    string
	ProjectName  string
	ExistingPath string
	CanonicalID  string
}

type projectEditorDraft struct {
	EditingID         string
	AddMode           projectAddMode
	CloneURL          string
	Name              string
	NameEdited        bool
	Prefix            string
	PrefixEdited      bool
	Kind              projectKind
	Scope             projectScope
	ScopeEdited       bool
	NodeID            string
	KeepNodeID        string
	Path              string
	PathEdited        bool
	Inspection        nodeDirInspection
	DetectedGit       bool
	InitGit           bool
	RemoteURL         string
	RemoteEdited      bool
	DefaultBaseBranch string
	Error             string
	ErrorField        string
	PendingBindings   []projectNodeBinding

	ConfigTab       string
	ConfigNodeScope string
	Automation      projectAutomationConfig
	NodeOverrides   map[string]*projectAutomationConfig
	NodeScratch     map[string]*projectAutomationConfig

	NewSymlinkTarget       string
	NewSymlinkSource       string
	NewSymlinkExclude      bool
	NewCopyPattern         string
	NewActionName          string
	NewActionCommand       string
	NewActionAutoRun       bool
	NewActionStopOnArchive bool
	TeardownTimeoutID      string
	DangerRemoveConfirmed  bool
	itemSeq                int
}

func (d *projectEditorDraft) effectiveAddMode() projectAddMode {
	if d != nil && d.AddMode == projectAddModeClone {
		return projectAddModeClone
	}
	return projectAddModeExisting
}

func (d *projectEditorDraft) ensureAddMode() *projectAddMode {
	if d.AddMode != projectAddModeClone {
		d.AddMode = projectAddModeExisting
	}
	return &d.AddMode
}

func (d *projectEditorDraft) pendingBindingForNode(nodeID string) (projectNodeBinding, bool) {
	if d == nil || nodeID == "" {
		return projectNodeBinding{}, false
	}
	for _, b := range d.PendingBindings {
		if b.NodeID == nodeID {
			return b, true
		}
	}
	return projectNodeBinding{}, false
}

func (d *projectEditorDraft) materializedPendingBindings() []projectNodeBinding {
	if d == nil {
		return nil
	}
	out := make([]projectNodeBinding, 0, len(d.PendingBindings))
	for _, b := range d.PendingBindings {
		if b.Materialized && strings.TrimSpace(b.Path) != "" {
			out = append(out, b)
		}
	}
	return out
}

func (d *projectEditorDraft) nextItemSeq() int {
	d.itemSeq++
	return d.itemSeq
}

func (d *projectEditorDraft) nextUniqueItemID(prefix string) string {
	used := make(map[string]bool)
	collect := func(cfg projectAutomationConfig) {
		for _, r := range cfg.Symlinks {
			used[r.ID] = true
		}
		for _, a := range cfg.QuickActions {
			used[a.ID] = true
		}
	}
	collect(d.Automation)
	for _, ov := range d.NodeOverrides {
		if ov != nil {
			collect(*ov)
		}
	}
	for _, sc := range d.NodeScratch {
		if sc != nil {
			collect(*sc)
		}
	}
	for {
		candidate := fmt.Sprintf("%s-%d", prefix, d.nextItemSeq())
		if !used[candidate] {
			return candidate
		}
	}
}

func maxAutomationItemSeq(shared projectAutomationConfig, overrides map[string]*projectAutomationConfig) int {
	best := 0
	scan := func(id string) {
		for _, prefix := range []string{"sym-", "qa-"} {
			if rest, ok := strings.CutPrefix(id, prefix); ok {
				if n, err := strconv.Atoi(rest); err == nil && n > best {
					best = n
				}
			}
		}
	}
	scanCfg := func(cfg projectAutomationConfig) {
		for _, r := range cfg.Symlinks {
			scan(r.ID)
		}
		for _, a := range cfg.QuickActions {
			scan(a.ID)
		}
	}
	scanCfg(shared)
	for _, ov := range overrides {
		if ov != nil {
			scanCfg(*ov)
		}
	}
	return best
}

func (d *projectEditorDraft) activeNodeID() string {
	if d == nil || d.ConfigNodeScope == "" || d.ConfigNodeScope == projectConfigScopeShared {
		return ""
	}
	return d.ConfigNodeScope
}

func (d *projectEditorDraft) ensureConfigTab() *string {
	switch d.ConfigTab {
	case projectConfigTabGeneral, projectConfigTabCarryOver, projectConfigTabHooks:
	default:
		d.ConfigTab = projectConfigTabGeneral
	}
	return &d.ConfigTab
}

func (d *projectEditorDraft) ensureConfigNodeScope() *string {
	if d.ConfigNodeScope == "" {
		d.ConfigNodeScope = projectConfigScopeShared
	}
	return &d.ConfigNodeScope
}

func (d *projectEditorDraft) hasNodeOverride(nodeID string) bool {
	return d != nil && nodeID != "" && d.NodeOverrides[nodeID] != nil
}

func (d *projectEditorDraft) ensureNodeScratch(nodeID string) *projectAutomationConfig {
	if d.NodeScratch == nil {
		d.NodeScratch = make(map[string]*projectAutomationConfig)
	}
	if sc := d.NodeScratch[nodeID]; sc != nil {
		return sc
	}
	sc := &projectAutomationConfig{
		Hooks: projectHooksConfig{
			SetupPolicy:        hookPolicyInherit,
			TeardownPolicy:     hookPolicyInherit,
			TeardownTimeoutSec: d.Automation.Hooks.effectiveTeardownTimeout(),
		},
	}
	d.NodeScratch[nodeID] = sc
	return sc
}

func (d *projectEditorDraft) activeAutomation() *projectAutomationConfig {
	if nodeID := d.activeNodeID(); nodeID != "" {
		if ov := d.NodeOverrides[nodeID]; ov != nil {
			return ov
		}
		return d.ensureNodeScratch(nodeID)
	}
	return &d.Automation
}

func (d *projectEditorDraft) promoteNodeOverride(nodeID string) *projectAutomationConfig {
	if nodeID == "" {
		return &d.Automation
	}
	if d.NodeOverrides == nil {
		d.NodeOverrides = make(map[string]*projectAutomationConfig)
	}
	if ov := d.NodeOverrides[nodeID]; ov != nil {
		return ov
	}
	sc := d.ensureNodeScratch(nodeID)
	d.NodeOverrides[nodeID] = sc
	return sc
}

func (d *projectEditorDraft) resetNodeOverride(nodeID string) {
	if nodeID == "" {
		return
	}
	delete(d.NodeOverrides, nodeID)
	if sc := d.NodeScratch[nodeID]; sc != nil {
		*sc = projectAutomationConfig{
			Hooks: projectHooksConfig{
				SetupPolicy:        hookPolicyInherit,
				TeardownPolicy:     hookPolicyInherit,
				TeardownTimeoutSec: d.Automation.Hooks.effectiveTeardownTimeout(),
			},
		}
	}
}

func (d *projectEditorDraft) clearInlineInputs() {
	d.NewSymlinkTarget = ""
	d.NewSymlinkSource = ""
	d.NewSymlinkExclude = true
	d.NewCopyPattern = ""
	d.NewActionName = ""
	d.NewActionCommand = ""
	d.NewActionAutoRun = false
	d.NewActionStopOnArchive = false
}

func (d *projectEditorDraft) addSymlink() bool {
	target := strings.TrimSpace(d.NewSymlinkTarget)
	source := strings.TrimSpace(d.NewSymlinkSource)
	if target == "" || source == "" {
		return false
	}
	cfg := d.promoteNodeOverride(d.activeNodeID())
	cfg.Symlinks = append(cfg.Symlinks, projectSymlinkRule{
		ID:             d.nextUniqueItemID("sym"),
		TargetPath:     target,
		SourcePath:     source,
		AutoGitExclude: d.NewSymlinkExclude,
	})
	d.NewSymlinkTarget = ""
	d.NewSymlinkSource = ""
	d.NewSymlinkExclude = true
	return true
}

func (d *projectEditorDraft) removeSymlink(id string) {
	if id == "" {
		return
	}
	cfg := d.activeAutomation()
	cfg.Symlinks = slices.DeleteFunc(cfg.Symlinks, func(r projectSymlinkRule) bool {
		return r.ID == id
	})
}

func (d *projectEditorDraft) addCopyPattern() bool {
	pattern := strings.TrimSpace(d.NewCopyPattern)
	if pattern == "" {
		return false
	}
	cfg := d.promoteNodeOverride(d.activeNodeID())
	if !slices.Contains(cfg.CopyPatterns, pattern) {
		cfg.CopyPatterns = append(cfg.CopyPatterns, pattern)
	}
	d.NewCopyPattern = ""
	return true
}

func (d *projectEditorDraft) removeCopyPattern(pattern string) {
	if pattern == "" {
		return
	}
	cfg := d.activeAutomation()
	cfg.CopyPatterns = slices.DeleteFunc(cfg.CopyPatterns, func(p string) bool {
		return p == pattern
	})
}

func (d *projectEditorDraft) addQuickAction() bool {
	name := strings.TrimSpace(d.NewActionName)
	cmd := strings.TrimSpace(d.NewActionCommand)
	if name == "" || cmd == "" {
		return false
	}
	cfg := d.promoteNodeOverride(d.activeNodeID())
	cfg.QuickActions = append(cfg.QuickActions, projectQuickAction{
		ID:              d.nextUniqueItemID("qa"),
		Name:            name,
		Command:         cmd,
		AutoRunOnCreate: d.NewActionAutoRun,
		StopOnArchive:   d.NewActionStopOnArchive,
	})
	d.NewActionName = ""
	d.NewActionCommand = ""
	d.NewActionAutoRun = false
	d.NewActionStopOnArchive = false
	return true
}

func (d *projectEditorDraft) removeQuickAction(id string) {
	if id == "" {
		return
	}
	cfg := d.activeAutomation()
	cfg.QuickActions = slices.DeleteFunc(cfg.QuickActions, func(a projectQuickAction) bool {
		return a.ID == id
	})
}

func normalizeAutomationConfig(cfg projectAutomationConfig, kind projectKind, isNodeOverride bool) projectAutomationConfig {
	out := cfg.clone()
	out.Hooks.SetupCommand = strings.TrimSpace(out.Hooks.SetupCommand)
	out.Hooks.TeardownCommand = strings.TrimSpace(out.Hooks.TeardownCommand)
	if out.Hooks.TeardownTimeoutSec <= 0 {
		out.Hooks.TeardownTimeoutSec = defaultTeardownTimeout
	}
	if isNodeOverride {
		out.Hooks.SetupPolicy = out.Hooks.effectiveSetupPolicy()
		out.Hooks.TeardownPolicy = out.Hooks.effectiveTeardownPolicy()
	} else {
		out.Hooks.SetupPolicy = ""
		out.Hooks.TeardownPolicy = ""
	}
	if kind == projectKindFolder {
		out.Symlinks = nil
		out.CopyPatterns = nil
		out.Hooks = projectHooksConfig{}
	}
	return out
}

func (d *projectEditorDraft) finalizeAutomation(kind projectKind, scope projectScope, nodes []projectNodeBinding) (projectAutomationConfig, map[string]projectAutomationConfig) {
	shared := normalizeAutomationConfig(d.Automation, kind, false)
	if scope != projectScopeGlobal || len(d.NodeOverrides) == 0 {
		return shared, nil
	}
	bound := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.Materialized && strings.TrimSpace(n.Path) != "" {
			bound[n.NodeID] = true
		}
	}
	var overrides map[string]projectAutomationConfig
	for nodeID, ov := range d.NodeOverrides {
		if ov == nil || !bound[nodeID] {
			continue
		}
		if overrides == nil {
			overrides = make(map[string]projectAutomationConfig)
		}
		overrides[nodeID] = normalizeAutomationConfig(*ov, kind, true)
	}
	return shared, overrides
}

type projectManagerActions struct {
	OnClose        func()
	OnSaved        func(projectRecord)
	OnToggleHidden func(projectID string, hidden bool)
	OnRemoved      func(projectID string)
	ExternalDialog bool
	Trailing       func()
}

type projectTreeRowKind uint8

const (
	projectTreeRowProject projectTreeRowKind = iota + 1
	projectTreeRowNode
)

type projectTreeRowMeta struct {
	kind              projectTreeRowKind
	project           *projectRecord
	binding           projectNodeBinding
	materializedCount int
	worktreeCount     int
	syncRank          int
	scopeRank         int
	sortName          string
}

type projectManagerState struct {
	Query      string
	SelectedID string
	DialogOpen bool
	Draft      projectEditorDraft

	dialogs          *ui.Signal[struct{}]
	records          *ui.Signal[struct{}]
	observeWorkspace func()
	workspaceChanged func()

	tree        *treetable.State
	rows        map[string]projectTreeRowMeta
	filterScope string
	batchMode   bool

	pathPicker     *pathpicker.State
	pathPickerNode string

	relinkOpen          bool
	relinkProjectID     string
	relinkNodeID        string
	relinkPath          string
	relinkError         string
	relinkAllowNodePick bool
	relinkPicker        *pathpicker.State
	relinkPickerNode    string
	relinkScroll        *ui.ScrollState

	fs *workbenchNodeFS

	HideUndos        map[string]*button.UndoButtonState
	HideUndoTarget   map[string]bool
	DialogScroll     *ui.ScrollState
	removedSnapshots map[string]projectRecord

	cachedProjects []projectRecord
	cachedQuery    string
	cachedScope    string
	cachedLocale   string
	cachedKeepUndo []string
	autoExpanded   map[string]bool

	nextSeq int
}

// suggestProjectPrefix derives a deterministic 2-5 character lowercase prefix
// for worktree naming and compact path aliases.
func suggestProjectPrefix(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	words := splitASCIIProjectWords(trimmed)
	if len(words) == 0 {
		return "proj"
	}
	if len(words) == 1 {
		w := words[0]
		if len(w) <= 5 {
			return w
		}
		return w[:4]
	}
	var b strings.Builder
	for _, w := range words {
		if b.Len() >= 5 {
			break
		}
		b.WriteByte(w[0])
	}
	return b.String()
}

func splitASCIIProjectWords(s string) []string {
	var words []string
	var cur strings.Builder
	var prev rune
	flush := func() {
		if cur.Len() > 0 {
			words = append(words, cur.String())
			cur.Reset()
		}
	}
	for _, r := range s {
		if r > unicode.MaxASCII || !(unicode.IsLetter(r) || unicode.IsDigit(r)) {
			flush()
			prev = 0
			continue
		}
		if cur.Len() > 0 && unicode.IsUpper(r) && unicode.IsLower(prev) {
			flush()
		}
		cur.WriteRune(unicode.ToLower(r))
		prev = r
	}
	flush()
	return words
}

func normalizeProjectPrefix(raw, fallbackName string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return -1
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-_")
	if cleaned != "" {
		if len(cleaned) > 8 {
			return cleaned[:8]
		}
		return cleaned
	}
	if suggested := suggestProjectPrefix(fallbackName); suggested != "" {
		return suggested
	}
	return "proj"
}

func sanitizeProjectSlug(raw string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return -1
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			return r
		}
		if r == ' ' || r == '/' || r == '\\' {
			return '-'
		}
		return -1
	}, strings.TrimSpace(raw))
	cleaned = strings.Trim(cleaned, "-_.")
	for strings.Contains(cleaned, "..") {
		cleaned = strings.ReplaceAll(cleaned, "..", ".")
	}
	for strings.Contains(cleaned, "--") {
		cleaned = strings.ReplaceAll(cleaned, "--", "-")
	}
	return strings.Trim(cleaned, "-_.")
}

func hasSensitiveGitQuery(q string) bool {
	if q == "" {
		return false
	}
	lower := strings.ToLower(q)
	for _, kw := range []string{"token", "secret", "password", "auth", "key"} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

func isValidGitHostname(host string) bool {
	if host == "" || strings.HasPrefix(host, "-") || strings.HasSuffix(host, "-") ||
		strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return false
	}
	labels := strings.Split(host, ".")
	for _, lbl := range labels {
		if lbl == "" || strings.HasPrefix(lbl, "-") || strings.HasSuffix(lbl, "-") {
			return false
		}
		for i := 0; i < len(lbl); i++ {
			c := lbl[i]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
	}
	return true
}

func parseGitPort(raw string) (string, bool) {
	if raw == "" || len(raw) > 5 {
		return "", false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return "", false
		}
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > 65535 {
		return "", false
	}
	return strconv.Itoa(v), true
}

// parseCanonicalGitRemote validates and normalizes HTTPS, HTTP, SSH, Git, and
// SCP-style repository URLs into a canonical "<host>[:<port>]/<path>" identity
// and trailing repository slug.
func parseCanonicalGitRemote(raw string) (canonicalID, repoSlug string, ok bool) {
	if raw == "" {
		return "", "", false
	}
	for _, r := range raw {
		if unicode.IsSpace(r) || r < 0x20 || r == 0x7f || r == '\\' {
			return "", "", false
		}
	}
	if strings.HasPrefix(strings.ToLower(raw), "ext::") {
		return "", "", false
	}

	var scheme, host, port, rawPathAndQuery string
	if idx := strings.Index(raw, "://"); idx >= 0 {
		scheme = strings.ToLower(raw[:idx])
		switch scheme {
		case "https", "http", "ssh", "git":
		default:
			return "", "", false
		}
		rest := raw[idx+3:]
		slashIdx := strings.IndexByte(rest, '/')
		if slashIdx <= 0 {
			return "", "", false
		}
		authority := rest[:slashIdx]
		rawPathAndQuery = rest[slashIdx+1:]
		if strings.ContainsAny(authority, "?#") {
			return "", "", false
		}

		hostport := authority
		if at := strings.LastIndexByte(authority, '@'); at >= 0 {
			userinfo := authority[:at]
			hostport = authority[at+1:]
			if userinfo == "" || strings.HasPrefix(userinfo, "-") || strings.Contains(userinfo, ":") {
				return "", "", false
			}
		}
		if hostport == "" {
			return "", "", false
		}
		if colon := strings.LastIndexByte(hostport, ':'); colon >= 0 {
			host = hostport[:colon]
			var validPort bool
			port, validPort = parseGitPort(hostport[colon+1:])
			if !validPort {
				return "", "", false
			}
		} else {
			host = hostport
		}
		if !isValidGitHostname(host) {
			return "", "", false
		}
		host = strings.ToLower(host)
		if host == "www.github.com" {
			host = "github.com"
		}
		if host == "ssh.github.com" && port == "443" {
			host = "github.com"
			port = ""
		}
		switch scheme {
		case "https":
			if port == "443" {
				port = ""
			}
		case "http":
			if port == "80" {
				port = ""
			}
		case "ssh":
			if port == "22" {
				port = ""
			}
		case "git":
			if port == "9418" {
				port = ""
			}
		}
	} else {
		// SCP-style remote: user@host:owner/repo[.git]
		colonIdx := strings.IndexByte(raw, ':')
		if colonIdx <= 0 {
			return "", "", false
		}
		left := raw[:colonIdx]
		rawPathAndQuery = raw[colonIdx+1:]
		if strings.ContainsAny(left, "/?#") {
			return "", "", false
		}
		at := strings.LastIndexByte(left, '@')
		if at <= 0 {
			return "", "", false
		}
		user := left[:at]
		host = left[at+1:]
		if user == "" || strings.HasPrefix(user, "-") || strings.Contains(user, ":") {
			return "", "", false
		}
		if !isValidGitHostname(host) {
			return "", "", false
		}
		host = strings.ToLower(host)
		if host == "www.github.com" {
			host = "github.com"
		}
	}

	rawPath := rawPathAndQuery
	if hash := strings.IndexByte(rawPath, '#'); hash >= 0 {
		rawPath = rawPath[:hash]
	}
	if qIdx := strings.IndexByte(rawPath, '?'); qIdx >= 0 {
		if hasSensitiveGitQuery(rawPath[qIdx+1:]) {
			return "", "", false
		}
		rawPath = rawPath[:qIdx]
	}
	if rawPath == "" || strings.Contains(rawPath, ":") {
		return "", "", false
	}
	rawPath = strings.TrimSuffix(rawPath, "/")
	if rawPath == "" {
		return "", "", false
	}

	segs := strings.Split(rawPath, "/")
	if len(segs) < 2 {
		return "", "", false
	}
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			return "", "", false
		}
	}
	last := segs[len(segs)-1]
	if len(last) >= 4 && strings.EqualFold(last[len(last)-4:], ".git") {
		last = last[:len(last)-4]
	}
	if last == "" || last == "." || last == ".." {
		return "", "", false
	}
	segs[len(segs)-1] = last

	if host == "github.com" {
		for i := range segs {
			segs[i] = strings.ToLower(segs[i])
		}
	}
	normPath := strings.Join(segs, "/")
	repoSlug = segs[len(segs)-1]
	hostPart := host
	if port != "" {
		hostPart = host + ":" + port
	}
	return hostPart + "/" + normPath, repoSlug, true
}

func joinNodeWorkspacePath(defaultRoot, name string) string {
	root := strings.TrimSpace(defaultRoot)
	slug := strings.TrimSpace(name)
	if slug == "" {
		slug = "project"
	}
	if root == "" {
		return "~/workspaces/" + slug
	}
	style := pathpicker.PathStylePOSIX
	if hasWindowsDrivePrefix(root) || strings.Contains(root, `\`) {
		style = pathpicker.PathStyleWindows
	}
	return joinNodeStylePath(root, slug, style)
}

func defaultWorkbenchNodes() []nodeHostInfo {
	return []nodeHostInfo{
		{ID: "usw1", Label: "usw1", DefaultRoot: "~/workspaces", Online: true},
		{ID: "sfo3", Label: "sfo3", DefaultRoot: "~/workspaces", Online: true},
		{ID: "L-PC", Label: "L-PC", DefaultRoot: `C:\workspaces`, Online: true},
		{ID: "node-b", Label: "node-b", DefaultRoot: "~/workspaces", Online: true},
	}
}

func defaultWorkbenchProjects(locale string) []projectRecord {
	return []projectRecord{
		{
			ID:                "wb-proj-ui",
			Name:              "studio-app",
			Slug:              "studio-app",
			Prefix:            "sa",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/studio-app.git",
			DefaultBaseBranch: "main",
			Automation: projectAutomationConfig{
				CopyPatterns: []string{".env", ".env.local"},
				Hooks: projectHooksConfig{
					SetupCommand:       "pnpm install",
					TeardownTimeoutSec: defaultTeardownTimeout,
				},
				QuickActions: []projectQuickAction{
					{
						ID:            "qa-dev",
						Name:          wbText(locale, "开发服", "Dev server"),
						Command:       "pnpm dev",
						StopOnArchive: true,
					},
					{
						ID:      "qa-test",
						Name:    wbText(locale, "快检测试", "Quick test"),
						Command: "go test ./...",
					},
				},
			},
			NodeOverrides: map[string]projectAutomationConfig{
				"usw1": {
					Symlinks: []projectSymlinkRule{
						{
							ID:             "sym-usw1-docs",
							TargetPath:     "docs-local",
							SourcePath:     "~/notes/studio-docs",
							AutoGitExclude: true,
						},
					},
					Hooks: projectHooksConfig{
						SetupPolicy:        hookPolicyAppend,
						SetupCommand:       "go mod download",
						TeardownPolicy:     hookPolicyInherit,
						TeardownTimeoutSec: defaultTeardownTimeout,
					},
				},
			},
			Nodes: []projectNodeBinding{
				{
					NodeID:        "usw1",
					Path:          "~/workspaces/studio-app",
					Materialized:  true,
					DefaultBranch: "main",
					AheadOfRemote: 2,
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-main", Name: "main", Branch: "main", Path: "~/workspaces/studio-app", IsMain: true},
						{ID: "wb-wt-ui-empty", Name: "sandbox", Branch: "chore/sandbox", Path: "~/worktrees/studio-app/sandbox"},
					},
				},
				{
					NodeID:        "L-PC",
					Path:          `C:\workspaces\studio-app`,
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-nav", Name: "nav-bar", Branch: "feat/nav-bar", Path: "~/worktrees/studio-app/nav-bar"},
					},
				},
				{
					NodeID:        "sfo3",
					Path:          "~/workspaces/studio-app",
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-ui-scroll", Name: "scroll-clip", Branch: "fix/scroll-clip", Path: "~/worktrees/studio-app/scroll-clip"},
					},
				},
			},
		},
		{
			ID:                "wb-proj-code",
			Name:              "docs-site",
			Slug:              "docs-site",
			Prefix:            "ds",
			Kind:              projectKindGit,
			Scope:             projectScopeGlobal,
			RemoteURL:         "git@github.com:acme/docs-site.git",
			DefaultBaseBranch: "main",
			Nodes: []projectNodeBinding{
				{
					NodeID:        "usw1",
					Path:          "~/workspaces/docs-site",
					Materialized:  true,
					DefaultBranch: "main",
					Worktrees: []projectWorktreeEntry{
						{ID: "wb-wt-code-main", Name: "main", Branch: "main", Path: "~/workspaces/docs-site", IsMain: true},
					},
				},
			},
		},
		{
			ID:           "wb-proj-notes",
			Name:         wbText(locale, "日常笔记", "Daily notes"),
			Slug:         "daily-notes",
			Prefix:       "note",
			Kind:         projectKindFolder,
			Scope:        projectScopeSingleNode,
			PinnedNodeID: "L-PC",
			Nodes: []projectNodeBinding{
				{
					NodeID:       "L-PC",
					Path:         `~\notes\daily`,
					CustomPath:   true,
					Materialized: true,
				},
			},
		},
	}
}

func (p projectRecord) clone() projectRecord {
	cp := p
	cp.Automation = p.Automation.clone()
	cp.NodeOverrides = cloneProjectNodeOverrides(p.NodeOverrides)
	if len(p.Nodes) > 0 {
		cp.Nodes = make([]projectNodeBinding, len(p.Nodes))
		for i, b := range p.Nodes {
			b.Worktrees = slices.Clone(b.Worktrees)
			cp.Nodes[i] = b
		}
	}
	return cp
}

func cloneProjectRecords(list []projectRecord) []projectRecord {
	if len(list) == 0 {
		return nil
	}
	out := make([]projectRecord, len(list))
	for i := range list {
		out[i] = list[i].clone()
	}
	return out
}

func projectRecordEqual(a, b projectRecord) bool {
	if a.ID != b.ID ||
		a.Name != b.Name ||
		a.Slug != b.Slug ||
		a.Prefix != b.Prefix ||
		a.Kind != b.Kind ||
		a.Scope != b.Scope ||
		a.RemoteURL != b.RemoteURL ||
		a.PinnedNodeID != b.PinnedNodeID ||
		a.Hidden != b.Hidden ||
		a.DefaultBaseBranch != b.DefaultBaseBranch ||
		!projectAutomationEqual(a.Automation, b.Automation) ||
		!projectNodeOverridesEqual(a.NodeOverrides, b.NodeOverrides) ||
		len(a.Nodes) != len(b.Nodes) {
		return false
	}
	for i := range a.Nodes {
		na, nb := a.Nodes[i], b.Nodes[i]
		if na.NodeID != nb.NodeID ||
			na.Path != nb.Path ||
			na.CustomPath != nb.CustomPath ||
			na.Materialized != nb.Materialized ||
			na.Unborn != nb.Unborn ||
			na.DefaultBranch != nb.DefaultBranch ||
			na.AheadOfRemote != nb.AheadOfRemote ||
			na.BehindRemote != nb.BehindRemote ||
			na.DirtyFiles != nb.DirtyFiles ||
			!slices.Equal(na.Worktrees, nb.Worktrees) {
			return false
		}
	}
	return true
}

func projectRecordsEqual(a, b []projectRecord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !projectRecordEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func (p projectRecord) bindingForNode(nodeID string) (projectNodeBinding, bool) {
	for _, b := range p.Nodes {
		if b.NodeID == nodeID {
			return b, true
		}
	}
	return projectNodeBinding{}, false
}

func (p projectRecord) materializedBindings() []projectNodeBinding {
	out := make([]projectNodeBinding, 0, len(p.Nodes))
	for _, b := range p.Nodes {
		if b.Materialized && strings.TrimSpace(b.Path) != "" {
			out = append(out, b)
		}
	}
	return out
}

func (p projectRecord) totalWorktreeCount() int {
	total := 0
	for _, b := range p.Nodes {
		if b.Materialized && strings.TrimSpace(b.Path) != "" {
			total += len(b.Worktrees)
		}
	}
	return total
}

func (p projectRecord) defaultBranchName() string {
	if strings.TrimSpace(p.DefaultBaseBranch) != "" {
		return strings.TrimSpace(p.DefaultBaseBranch)
	}
	if b, ok := p.primaryBinding(); ok && strings.TrimSpace(b.DefaultBranch) != "" {
		return strings.TrimSpace(b.DefaultBranch)
	}
	return "main"
}

func (p projectRecord) primaryBinding() (projectNodeBinding, bool) {
	if p.PinnedNodeID != "" {
		if b, ok := p.bindingForNode(p.PinnedNodeID); ok {
			return b, true
		}
	}
	for _, b := range p.Nodes {
		if b.Materialized && strings.TrimSpace(b.Path) != "" {
			return b, true
		}
	}
	if len(p.Nodes) > 0 {
		return p.Nodes[0], true
	}
	return projectNodeBinding{}, false
}

// availableNodes classifies online hosts for this project. Single-node
// projects return only their bound node in ready and nil in onDemand; global
// projects split online hosts into materialized (ready) and on-demand clone
// targets.
func (p projectRecord) availableNodes(allNodes []nodeHostInfo) (ready []nodeHostInfo, onDemand []nodeHostInfo) {
	if p.Scope == projectScopeSingleNode {
		pinned := p.PinnedNodeID
		if pinned == "" {
			if b, ok := p.primaryBinding(); ok {
				pinned = b.NodeID
			}
		}
		for _, n := range allNodes {
			if n.ID == pinned && n.Online {
				ready = append(ready, n)
				break
			}
		}
		return ready, nil
	}

	for _, n := range allNodes {
		if !n.Online {
			continue
		}
		if b, ok := p.bindingForNode(n.ID); ok && b.Materialized && strings.TrimSpace(b.Path) != "" {
			ready = append(ready, n)
		} else {
			onDemand = append(onDemand, n)
		}
	}
	return ready, onDemand
}

func formatNodeDelta(ahead, behind int) string {
	switch {
	case ahead > 0 && behind > 0:
		return fmt.Sprintf("+%d/-%d", ahead, behind)
	case ahead > 0:
		return fmt.Sprintf("+%d", ahead)
	case behind > 0:
		return fmt.Sprintf("-%d", behind)
	default:
		return ""
	}
}

func formatNodeDriftDetail(b projectNodeBinding, locale string) string {
	var parts []string
	if b.AheadOfRemote > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("领先远端 %d 个提交（未推送）", b.AheadOfRemote),
			fmt.Sprintf("%d commits ahead of remote (unpushed)", b.AheadOfRemote)))
	}
	if b.BehindRemote > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("落后远端 %d 个提交", b.BehindRemote),
			fmt.Sprintf("%d commits behind remote", b.BehindRemote)))
	}
	if b.DirtyFiles > 0 {
		parts = append(parts, wbText(locale,
			fmt.Sprintf("有 %d 处未提交改动", b.DirtyFiles),
			fmt.Sprintf("has %d uncommitted changes", b.DirtyFiles)))
	}
	return strings.Join(parts, " · ")
}

// versionDriftSummary reports whether any materialized node on a Global Git
// project has diverged from remote or carries uncommitted edits, and returns
// only the launch baselines physically reachable from targetNodeID.
func (p projectRecord) versionDriftSummary(targetNodeID, locale string) (hasDrift bool, sources []projectBaselineOption) {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return false, nil
	}

	anyDiverged := false
	defaultBranch := ""
	var targetBinding projectNodeBinding
	targetMat := false
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.NodeID == targetNodeID {
			targetBinding = b
			targetMat = true
			if b.DefaultBranch != "" {
				defaultBranch = b.DefaultBranch
			}
		}
		if defaultBranch == "" && b.DefaultBranch != "" {
			defaultBranch = b.DefaultBranch
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			anyDiverged = true
		}
	}
	if !anyDiverged {
		return false, nil
	}
	if defaultBranch == "" {
		defaultBranch = p.defaultBranchName()
	}

	remoteOpt := projectBaselineOption{
		ID:       "remote",
		Label:    fmt.Sprintf("%s · %s", wbText(locale, "远端", "Remote"), defaultBranch),
		Detail:   wbText(locale, "远端基准 · "+p.RemoteURL, "Remote baseline · "+p.RemoteURL),
		Branch:   defaultBranch,
		IsRemote: true,
	}

	// Only physically reachable baselines on targetNodeID are selectable:
	// 1. Remote baseline (origin/<branch>), always reachable for Global Git projects.
	// 2. targetNodeID's own local branch, only if materialized AND ahead or dirty.
	if targetMat && (targetBinding.AheadOfRemote > 0 || targetBinding.DirtyFiles > 0) {
		branch := targetBinding.DefaultBranch
		if branch == "" {
			branch = defaultBranch
		}
		label := fmt.Sprintf("%s · %s", targetBinding.NodeID, branch)
		if delta := formatNodeDelta(targetBinding.AheadOfRemote, targetBinding.BehindRemote); delta != "" {
			label = fmt.Sprintf("%s · %s (%s)", targetBinding.NodeID, branch, delta)
		} else if targetBinding.DirtyFiles > 0 {
			label = wbText(locale,
				fmt.Sprintf("%s · %s (%d 处未提交)", targetBinding.NodeID, branch, targetBinding.DirtyFiles),
				fmt.Sprintf("%s · %s (%d dirty)", targetBinding.NodeID, branch, targetBinding.DirtyFiles))
		}
		localOpt := projectBaselineOption{
			ID:         "node:" + targetBinding.NodeID,
			Label:      label,
			Detail:     formatNodeDriftDetail(targetBinding, locale),
			NodeID:     targetBinding.NodeID,
			Branch:     branch,
			Ahead:      targetBinding.AheadOfRemote,
			Behind:     targetBinding.BehindRemote,
			DirtyFiles: targetBinding.DirtyFiles,
		}
		if targetBinding.AheadOfRemote > 0 {
			localOpt.Recommended = true
			return true, []projectBaselineOption{localOpt, remoteOpt}
		}
		remoteOpt.Recommended = true
		return true, []projectBaselineOption{remoteOpt, localOpt}
	}

	remoteOpt.Recommended = true
	return true, []projectBaselineOption{remoteOpt}
}

// otherOnlineAheadNodes returns materialized nodes other than targetNodeID that
// are online and carry unpushed commits ahead of remote, ordered by commit lead.
func (p projectRecord) otherOnlineAheadNodes(targetNodeID string, nodes []nodeHostInfo) []projectNodeBinding {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return nil
	}
	online := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.Online {
			online[n.ID] = true
		}
	}
	var ahead []projectNodeBinding
	for _, b := range p.Nodes {
		if b.NodeID == targetNodeID || !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 && online[b.NodeID] {
			ahead = append(ahead, b)
		}
	}
	slices.SortStableFunc(ahead, func(a, b projectNodeBinding) int {
		if a.AheadOfRemote != b.AheadOfRemote {
			if a.AheadOfRemote > b.AheadOfRemote {
				return -1
			}
			return 1
		}
		return strings.Compare(a.NodeID, b.NodeID)
	})
	return ahead
}

func (s *projectManagerState) ensureFS() *workbenchNodeFS {
	if s.fs == nil {
		s.fs = newWorkbenchNodeFS()
	}
	return s.fs
}

func (s *projectManagerState) effectiveFilterScope() string {
	switch s.filterScope {
	case projectFilterGlobal, projectFilterSingle, projectFilterHidden:
		return s.filterScope
	default:
		return projectFilterAll
	}
}

func (s *projectManagerState) ensureFilterScope() *string {
	if s.filterScope == "" {
		s.filterScope = projectFilterAll
	}
	return &s.filterScope
}

func (s *projectManagerState) detectGitForNode(nodeID, path string) bool {
	return s.ensureFS().detectGitOnNode(nodeID, path)
}

func (s *projectManagerState) detectRemoteForNode(nodeID, path string) string {
	return s.ensureFS().detectRemoteOnNode(nodeID, path)
}

func (s *projectManagerState) ensurePathPicker(nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "usw1"
	}
	if s.pathPicker != nil && s.pathPickerNode == nodeID {
		return s.pathPicker
	}
	return s.resetPathPickerForNode(nodeID)
}

func (s *projectManagerState) resetPathPickerForNode(nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "usw1"
	}
	if s.pathPicker != nil {
		s.pathPicker.Close()
	}
	fs := s.ensureFS()
	start := fs.defaultStartPath(nodeID)
	st := pathpicker.NewState(start)
	st.ApplyDirectoryResult(fs.loadDirectory(nodeID, pathpicker.LoadRequest{Path: start}))
	s.pathPicker = st
	s.pathPickerNode = nodeID
	return st
}

func (s *projectManagerState) closePathPicker() {
	if s.pathPicker != nil {
		s.pathPicker.Close()
		s.pathPicker = nil
	}
	s.pathPickerNode = ""
}

func (s *projectManagerState) ensureRelinkPicker(nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "usw1"
	}
	if s.relinkPicker != nil && s.relinkPickerNode == nodeID {
		return s.relinkPicker
	}
	return s.resetRelinkPickerForNode(nodeID)
}

func (s *projectManagerState) resetRelinkPickerForNode(nodeID string) *pathpicker.State {
	if nodeID == "" {
		nodeID = "usw1"
	}
	if s.relinkPicker != nil {
		s.relinkPicker.Close()
	}
	fs := s.ensureFS()
	start := fs.defaultStartPath(nodeID)
	st := pathpicker.NewState(start)
	st.ApplyDirectoryResult(fs.loadDirectory(nodeID, pathpicker.LoadRequest{Path: start}))
	s.relinkPicker = st
	s.relinkPickerNode = nodeID
	return st
}

func (s *projectManagerState) closeRelinkPicker() {
	if s.relinkPicker != nil {
		s.relinkPicker.Close()
		s.relinkPicker = nil
	}
	s.relinkPickerNode = ""
}

func (s *projectManagerState) hideUndoState(projectID string) *button.UndoButtonState {
	if s.HideUndos == nil {
		s.HideUndos = make(map[string]*button.UndoButtonState)
	}
	st := s.HideUndos[projectID]
	if st == nil {
		st = new(button.UndoButtonState)
		s.HideUndos[projectID] = st
	}
	return st
}

func (s *projectManagerState) keepRowForHideUndo(projectID string) (keep bool, targetHidden bool) {
	if s == nil {
		return false, false
	}
	st := s.HideUndos[projectID]
	if st == nil || st.Phase() != button.UndoSucceeded || st.Settled() {
		return false, false
	}
	target, ok := s.HideUndoTarget[projectID]
	if !ok {
		return false, false
	}
	return true, target
}

func (s *projectManagerState) pruneHideUndos(projects []projectRecord) {
	if s == nil || len(s.HideUndos) == 0 {
		return
	}
	hidden := make(map[string]bool, len(projects))
	for _, p := range projects {
		hidden[p.ID] = p.Hidden
	}
	for id, st := range s.HideUndos {
		current, live := hidden[id]
		if !live {
			if st != nil {
				st.Close()
			}
			delete(s.HideUndos, id)
			delete(s.HideUndoTarget, id)
			continue
		}
		if st == nil {
			delete(s.HideUndoTarget, id)
			continue
		}
		target, pending := s.HideUndoTarget[id]
		if st.Settled() || pending && st.Phase() == button.UndoPending && current == target {
			st.Reset()
			delete(s.HideUndoTarget, id)
			continue
		}
		if st.Phase() == button.UndoIdle || st.Phase() == button.UndoFailed {
			delete(s.HideUndoTarget, id)
		}
	}
}

func (s *projectManagerState) resetActiveHideUndos() {
	if s == nil {
		return
	}
	for id, st := range s.HideUndos {
		if st != nil && st.Phase() != button.UndoIdle {
			st.Reset()
		}
		delete(s.HideUndoTarget, id)
	}
}

func defaultPreferredNodeID(nodes []nodeHostInfo) string {
	for _, n := range nodes {
		if n.Online {
			return n.ID
		}
	}
	if len(nodes) > 0 {
		return nodes[0].ID
	}
	return ""
}

func (s *projectManagerState) setDraftError(field, msg string) {
	s.Draft.Error = msg
	s.Draft.ErrorField = field
	if s.Draft.EditingID != "" {
		switch field {
		case "name", "remote", "path", "node":
			s.Draft.ConfigTab = projectConfigTabGeneral
		}
	}
}

func cloneNodeBindings(src []projectNodeBinding) []projectNodeBinding {
	if len(src) == 0 {
		return nil
	}
	out := make([]projectNodeBinding, len(src))
	for i, b := range src {
		b.Worktrees = slices.Clone(b.Worktrees)
		out[i] = b
	}
	return out
}

func (s *projectManagerState) openNewDialog(nodes []nodeHostInfo) {
	s.clearRelink()
	nodeID := defaultPreferredNodeID(nodes)
	s.DialogScroll = ui.NewScrollState()
	s.DialogOpen = true
	s.Draft = projectEditorDraft{
		AddMode:           projectAddModeExisting,
		Kind:              projectKindGit,
		Scope:             projectScopeGlobal,
		NodeID:            nodeID,
		NewSymlinkExclude: true,
	}
	s.resetPathPickerForNode(nodeID)
	s.dialogChanged()
}

func (s *projectManagerState) openEditDialog(proj projectRecord, nodes []nodeHostInfo) {
	s.clearRelink()
	primary, hasPrimary := proj.primaryBinding()
	nodeID := primary.NodeID
	if nodeID == "" {
		nodeID = proj.PinnedNodeID
	}
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	pendingBindings := cloneNodeBindings(proj.Nodes)
	keepNodeID := nodeID
	if !primary.Materialized || strings.TrimSpace(primary.Path) == "" {
		for _, b := range pendingBindings {
			if b.Materialized && strings.TrimSpace(b.Path) != "" {
				keepNodeID = b.NodeID
				break
			}
		}
	}
	var insp nodeDirInspection
	detectedGit := proj.Kind == projectKindGit
	if hasPrimary && strings.TrimSpace(primary.Path) != "" {
		insp = s.ensureFS().inspectDirOnNode(nodeID, primary.Path)
		if proj.Kind == projectKindFolder {
			detectedGit = insp.isGit()
		}
	}
	defaultBranch := strings.TrimSpace(proj.DefaultBaseBranch)
	if defaultBranch == "" && proj.Kind == projectKindGit {
		defaultBranch = primary.DefaultBranch
	}
	automation := proj.Automation.clone()
	if automation.Hooks.TeardownTimeoutSec <= 0 {
		automation.Hooks.TeardownTimeoutSec = defaultTeardownTimeout
	}
	var nodeOverrides map[string]*projectAutomationConfig
	if len(proj.NodeOverrides) > 0 {
		nodeOverrides = make(map[string]*projectAutomationConfig, len(proj.NodeOverrides))
		for k, v := range proj.NodeOverrides {
			cp := v.clone()
			cp.Hooks.SetupPolicy = cp.Hooks.effectiveSetupPolicy()
			cp.Hooks.TeardownPolicy = cp.Hooks.effectiveTeardownPolicy()
			if cp.Hooks.TeardownTimeoutSec <= 0 {
				cp.Hooks.TeardownTimeoutSec = automation.Hooks.effectiveTeardownTimeout()
			}
			nodeOverrides[k] = &cp
		}
	}
	s.DialogScroll = ui.NewScrollState()
	s.DialogOpen = true
	s.Draft = projectEditorDraft{
		EditingID:         proj.ID,
		AddMode:           projectAddModeExisting,
		Name:              proj.Name,
		NameEdited:        strings.TrimSpace(proj.Name) != "",
		Prefix:            proj.Prefix,
		PrefixEdited:      strings.TrimSpace(proj.Prefix) != "",
		Kind:              proj.Kind,
		Scope:             proj.Scope,
		ScopeEdited:       true,
		NodeID:            nodeID,
		KeepNodeID:        keepNodeID,
		Path:              primary.Path,
		Inspection:        insp,
		DetectedGit:       detectedGit,
		InitGit:           false,
		RemoteURL:         proj.RemoteURL,
		RemoteEdited:      strings.TrimSpace(proj.RemoteURL) != "",
		DefaultBaseBranch: defaultBranch,
		PendingBindings:   pendingBindings,
		ConfigTab:         projectConfigTabGeneral,
		ConfigNodeScope:   projectConfigScopeShared,
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		NewSymlinkExclude: true,
		itemSeq:           maxAutomationItemSeq(automation, nodeOverrides),
	}
	s.resetPathPickerForNode(nodeID)
	s.dialogChanged()
}

func (s *projectManagerState) closeDialog() {
	wasOpen := s.DialogOpen
	if s.relinkOpen && s.relinkProjectID == s.Draft.EditingID {
		s.clearRelink()
		wasOpen = true
	}
	s.DialogOpen = false
	s.DialogScroll = nil
	s.Draft = projectEditorDraft{NewSymlinkExclude: true}
	s.closePathPicker()
	if wasOpen {
		s.dialogChanged()
	}
}

func (s *projectManagerState) openRelinkDialog(proj projectRecord, nodeID, currentPath string, allowNodePick bool, nodes []nodeHostInfo) {
	inDraft := s.DialogOpen && s.Draft.EditingID != "" && s.Draft.EditingID == proj.ID
	hasBinding := func(nID string) (projectNodeBinding, bool) {
		if inDraft {
			return s.Draft.pendingBindingForNode(nID)
		}
		return proj.bindingForNode(nID)
	}

	targetNode := strings.TrimSpace(nodeID)
	if targetNode == "" {
		for _, n := range nodes {
			if !n.Online {
				continue
			}
			if _, exists := hasBinding(n.ID); !exists {
				targetNode = n.ID
				break
			}
		}
	}
	if targetNode == "" {
		targetNode = defaultPreferredNodeID(nodes)
	}
	path := strings.TrimSpace(currentPath)
	if path == "" {
		if b, ok := hasBinding(targetNode); ok && strings.TrimSpace(b.Path) != "" {
			path = b.Path
		}
	}
	s.relinkScroll = ui.NewScrollState()
	s.relinkOpen = true
	s.relinkProjectID = proj.ID
	s.relinkNodeID = targetNode
	s.relinkPath = path
	s.relinkError = ""
	s.relinkAllowNodePick = allowNodePick
	s.resetRelinkPickerForNode(targetNode)
	s.dialogChanged()
}

func (s *projectManagerState) closeRelink() {
	wasOpen := s.relinkOpen
	s.clearRelink()
	if wasOpen {
		s.dialogChanged()
	}
}

func (s *projectManagerState) clearRelink() {
	s.relinkScroll = nil
	s.relinkOpen = false
	s.relinkProjectID = ""
	s.relinkNodeID = ""
	s.relinkPath = ""
	s.relinkError = ""
	s.relinkAllowNodePick = false
	s.closeRelinkPicker()
}

func validateRelinkTarget(
	projects []projectRecord,
	targetID string,
	kind projectKind,
	scope projectScope,
	remoteURL string,
	nodeID string,
	rawPath string,
	fs *workbenchNodeFS,
	locale string,
) (string, nodeDirInspection, string) {
	insp := fs.inspectDirOnNode(nodeID, rawPath)
	if !insp.isSelectable() {
		return "", insp, insp.errorMessage(locale)
	}
	dirPath := insp.effectivePath()
	if kind == projectKindGit {
		if !insp.isGit() {
			return "", insp, wbText(locale,
				"Git 项目只能绑定到有效的 Git 仓库目录",
				"Git projects can only bind to a valid Git repository directory")
		}
		if scope == projectScopeGlobal && strings.TrimSpace(remoteURL) != "" {
			wantCanon, _, okWant := parseCanonicalGitRemote(strings.TrimSpace(remoteURL))
			gotCanon, _, okGot := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL))
			if okWant && (!okGot || gotCanon != wantCanon) {
				return "", insp, wbText(locale,
					fmt.Sprintf("该目录指向其他仓库，需与当前项目远端（%s）一致", wantCanon),
					fmt.Sprintf("Directory belongs to a different repository; expected remote %s", wantCanon))
			}
		}
	}
	for _, p := range projects {
		if p.ID == targetID {
			continue
		}
		for _, b := range p.Nodes {
			if b.NodeID == nodeID && b.Materialized && strings.TrimSpace(b.Path) != "" &&
				fs.samePathOnNode(nodeID, b.Path, dirPath) {
				return "", insp, formatDuplicateBindingError(p.Name, locale)
			}
		}
	}
	return dirPath, insp, ""
}

func applyNodeBindingUpdate(
	bindings *[]projectNodeBinding,
	kind projectKind,
	slug string,
	defaultBaseBranch string,
	nodeID string,
	dirPath string,
	insp nodeDirInspection,
	nodes []nodeHostInfo,
	fs *workbenchNodeFS,
) {
	defaultPath := ""
	if host, ok := findNodeHost(nodes, nodeID); ok {
		defaultPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
	}
	sameDefault := defaultPath != "" && dirPath == defaultPath
	if fs != nil && defaultPath != "" {
		sameDefault = fs.samePathOnNode(nodeID, dirPath, defaultPath)
	}
	custom := !sameDefault

	branch := strings.TrimSpace(defaultBaseBranch)
	if branch == "" {
		branch = "main"
	}
	unborn := false
	if insp.isGit() {
		if strings.TrimSpace(insp.GitBranch) != "" {
			branch = strings.TrimSpace(insp.GitBranch)
		}
		unborn = insp.Unborn
	}

	for i := range *bindings {
		if (*bindings)[i].NodeID != nodeID {
			continue
		}
		b := &(*bindings)[i]
		b.Path = dirPath
		b.CustomPath = custom
		b.Materialized = true
		if kind == projectKindGit {
			if insp.isGit() {
				if strings.TrimSpace(insp.GitBranch) != "" {
					b.DefaultBranch = strings.TrimSpace(insp.GitBranch)
				}
				b.Unborn = insp.Unborn
			} else if b.DefaultBranch == "" {
				b.DefaultBranch = branch
			}
			activeBranch := b.DefaultBranch
			if activeBranch == "" {
				activeBranch = branch
			}
			for wi := range b.Worktrees {
				if b.Worktrees[wi].IsMain {
					b.Worktrees[wi].Path = dirPath
					b.Worktrees[wi].Branch = activeBranch
					b.Worktrees[wi].Name = activeBranch
				}
			}
		} else {
			b.Unborn = false
		}
		return
	}

	nb := projectNodeBinding{
		NodeID:       nodeID,
		Path:         dirPath,
		CustomPath:   custom,
		Materialized: true,
	}
	if kind == projectKindGit {
		nb.DefaultBranch = branch
		nb.Unborn = unborn
	}
	*bindings = append(*bindings, nb)
}

func (s *projectManagerState) saveRelink(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool, bool) {
	nodeID := strings.TrimSpace(s.relinkNodeID)
	dirPath := strings.TrimSpace(s.relinkPath)
	if nodeID == "" || dirPath == "" {
		s.relinkError = wbText(locale, "请选择节点并填写目录路径", "Select a node and enter a directory path")
		return projectRecord{}, false, false
	}

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	inDraft := s.DialogOpen && s.Draft.EditingID != "" && s.Draft.EditingID == s.relinkProjectID

	kind := projectKindGit
	scope := projectScopeGlobal
	remoteURL := ""
	slug := ""
	defaultBaseBranch := "main"
	if inDraft {
		kind = s.Draft.Kind
		scope = s.Draft.Scope
		remoteURL = s.Draft.RemoteURL
		slug = sanitizeProjectSlug(s.Draft.Name)
		defaultBaseBranch = s.Draft.DefaultBaseBranch
		if p, ok := findProjectRecord(curList, s.relinkProjectID); ok {
			slug = p.effectiveSlug()
		}
	} else if p, ok := findProjectRecord(curList, s.relinkProjectID); ok {
		kind = p.Kind
		scope = p.Scope
		remoteURL = p.RemoteURL
		slug = p.effectiveSlug()
		defaultBaseBranch = p.defaultBranchName()
	} else {
		s.relinkError = wbText(locale, "未找到目标项目", "Target project not found")
		return projectRecord{}, false, false
	}

	fs := s.ensureFS()
	effectivePath, insp, errMsg := validateRelinkTarget(curList, s.relinkProjectID, kind, scope, remoteURL, nodeID, dirPath, fs, locale)
	if errMsg != "" {
		s.relinkError = errMsg
		return projectRecord{}, false, false
	}

	// When opened from inside Edit Config, stage changes in Draft.PendingBindings
	// so Cancel never leaves mutated state in *projects and Save never clobbers them.
	if inDraft {
		applyNodeBindingUpdate(&s.Draft.PendingBindings, kind, slug, defaultBaseBranch, nodeID, effectivePath, insp, nodes, fs)
		if s.Draft.NodeID == nodeID {
			s.Draft.Path = effectivePath
		}
		if s.Draft.KeepNodeID == "" {
			s.Draft.KeepNodeID = nodeID
		}
		s.closeRelink()
		return projectRecord{}, false, true
	}

	if !upsertProjectNodeBindingWithFS(projects, s.relinkProjectID, nodeID, effectivePath, nodes, fs) {
		s.relinkError = wbText(locale, "未能更新节点路径", "Could not update node path")
		return projectRecord{}, false, false
	}
	var updated projectRecord
	if projects != nil {
		if p, ok := findProjectRecord(*projects, s.relinkProjectID); ok {
			updated = p.clone()
		}
	}
	s.closeRelink()
	return updated, true, true
}

func (s *projectManagerState) dismissTransient() {
	if s == nil {
		return
	}
	s.closeDialog()
	s.closeRelink()
	s.resetActiveHideUndos()
}

// close releases retained TreeTable, PathPicker, and UndoButton resources when
// the workbench state is permanently retired.
func (s *projectManagerState) close() {
	if s == nil {
		return
	}
	s.dismissTransient()
	if s.tree != nil {
		s.tree.Close()
		s.tree = nil
	}
	for _, st := range s.HideUndos {
		if st != nil {
			st.Close()
		}
	}
	clear(s.HideUndos)
	clear(s.HideUndoTarget)
	s.rows = nil
	s.cachedProjects = nil
	s.cachedQuery = ""
	s.cachedScope = ""
	s.cachedLocale = ""
	s.cachedKeepUndo = nil
	clear(s.autoExpanded)
	clear(s.removedSnapshots)
}

func (s *projectManagerState) rememberRemovedProject(rec projectRecord) {
	if s == nil || rec.ID == "" {
		return
	}
	if s.removedSnapshots == nil {
		s.removedSnapshots = make(map[string]projectRecord)
	}
	s.removedSnapshots[rec.ID] = rec.clone()
}

func (s *projectManagerState) takeRemovedProject(projectID string) (projectRecord, bool) {
	if s == nil || projectID == "" || len(s.removedSnapshots) == 0 {
		return projectRecord{}, false
	}
	rec, ok := s.removedSnapshots[projectID]
	if !ok {
		return projectRecord{}, false
	}
	delete(s.removedSnapshots, projectID)
	return rec.clone(), true
}

func (s *projectManagerState) syncDraftNameChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.NameEdited = strings.TrimSpace(s.Draft.Name) != ""
	if !s.Draft.PrefixEdited {
		s.Draft.Prefix = suggestProjectPrefix(s.Draft.Name)
	}
}

func (s *projectManagerState) syncDraftPrefixChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.PrefixEdited = strings.TrimSpace(s.Draft.Prefix) != ""
}

func (s *projectManagerState) syncDraftRemoteChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	s.Draft.RemoteEdited = strings.TrimSpace(s.Draft.RemoteURL) != ""
}

func (s *projectManagerState) syncDraftAddModeChange(mode projectAddMode) {
	if mode != projectAddModeClone {
		mode = projectAddModeExisting
	}
	s.Draft.AddMode = mode
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	fs := s.ensureFS()
	if mode == projectAddModeClone {
		if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
			if !s.Draft.PathEdited || strings.TrimSpace(s.Draft.Path) == "" {
				s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
				s.Draft.PathEdited = false
			}
			if !s.Draft.NameEdited {
				s.Draft.Name = repoSlug
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = suggestProjectPrefix(repoSlug)
				}
			}
		} else {
			if !s.Draft.PathEdited {
				s.Draft.Path = ""
			}
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
		}
		if !s.Draft.ScopeEdited {
			s.Draft.Scope = projectScopeGlobal
		}
		return
	}

	// Returning to Existing folder mode: clear auto-filled nonexistent clone path.
	if !s.Draft.PathEdited && strings.TrimSpace(s.Draft.Path) != "" {
		if insp := fs.inspectDirOnNode(s.Draft.NodeID, s.Draft.Path); insp.Kind == dirInspectNotFound {
			s.Draft.Path = ""
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
		}
	}
	s.syncDraftPathChange(false)
}

func (s *projectManagerState) syncDraftCloneURLChange() {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
	trimmed := strings.TrimSpace(s.Draft.CloneURL)
	if trimmed == "" {
		if !s.Draft.PathEdited {
			s.Draft.Path = ""
		}
		if !s.Draft.NameEdited {
			s.Draft.Name = ""
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = ""
			}
		}
		return
	}
	if _, repoSlug, ok := parseCanonicalGitRemote(trimmed); ok {
		if !s.Draft.NameEdited {
			s.Draft.Name = repoSlug
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = suggestProjectPrefix(repoSlug)
			}
		}
		if !s.Draft.PathEdited {
			fs := s.ensureFS()
			s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
		}
	}
}

func (s *projectManagerState) syncDraftNodeChange() {
	prevNode := s.pathPickerNode
	fs := s.ensureFS()
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	if s.Draft.EditingID == "" && s.Draft.effectiveAddMode() == projectAddModeClone {
		styleChanged := prevNode != "" && fs.styleForNode(prevNode) != fs.styleForNode(s.Draft.NodeID)
		if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
			if !s.Draft.PathEdited || styleChanged {
				s.Draft.Path = joinNodeStylePath(fs.defaultStartPath(s.Draft.NodeID), repoSlug, fs.styleForNode(s.Draft.NodeID))
				s.Draft.PathEdited = false
			}
		} else if styleChanged || !s.Draft.PathEdited {
			s.Draft.Path = ""
			s.Draft.PathEdited = false
		}
		s.resetPathPickerForNode(s.Draft.NodeID)
		return
	}

	// Existing folder mode: whenever switching from any node A to any node B,
	// clear Draft.Path (and unedited Name/Prefix/Remote) if the path does not
	// exist on node B or crosses OS path styles so stale badges never linger.
	if prevNode != "" && prevNode != s.Draft.NodeID {
		styleChanged := fs.styleForNode(prevNode) != fs.styleForNode(s.Draft.NodeID)
		insp := fs.inspectDirOnNode(s.Draft.NodeID, s.Draft.Path)
		if styleChanged || insp.Kind == dirInspectNotFound || insp.Kind == dirInspectEmpty {
			s.Draft.Path = ""
			s.Draft.PathEdited = false
			s.Draft.Inspection = nodeDirInspection{Kind: dirInspectEmpty, NodeID: s.Draft.NodeID}
			s.Draft.DetectedGit = false
			s.Draft.InitGit = false
			if !s.Draft.NameEdited {
				s.Draft.Name = ""
				if !s.Draft.PrefixEdited {
					s.Draft.Prefix = ""
				}
			}
			if !s.Draft.RemoteEdited {
				s.Draft.RemoteURL = ""
			}
		}
	}
	s.resetPathPickerForNode(s.Draft.NodeID)
	if strings.TrimSpace(s.Draft.Path) != "" {
		s.syncDraftPathChange(false)
	}
}

func (s *projectManagerState) syncDraftPathChange(confirmed bool) {
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	if s.Draft.EditingID == "" && s.Draft.effectiveAddMode() == projectAddModeClone {
		s.Draft.PathEdited = strings.TrimSpace(s.Draft.Path) != ""
		if confirmed {
			if _, repoSlug, ok := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.CloneURL)); ok {
				s.Draft.Path = s.ensureFS().resolveCloneDestination(s.Draft.NodeID, s.Draft.Path, repoSlug)
			}
		}
		return
	}

	trimmed := strings.TrimSpace(s.Draft.Path)
	if trimmed == "" {
		s.Draft.Inspection = nodeDirInspection{Kind: dirInspectEmpty, NodeID: s.Draft.NodeID}
		s.Draft.DetectedGit = false
		s.Draft.InitGit = false
		s.Draft.RemoteURL = ""
		if !s.Draft.NameEdited {
			s.Draft.Name = ""
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = ""
			}
		}
		return
	}

	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(s.Draft.NodeID, trimmed)
	s.Draft.Inspection = insp
	s.Draft.DetectedGit = insp.isGit()

	style := fs.styleForNode(s.Draft.NodeID)
	if insp.isSelectable() {
		effPath := insp.effectivePath()
		base := nodePathBaseName(effPath, style)
		if base != "" && !isNodePathRoot(effPath, style) && !s.Draft.NameEdited {
			s.Draft.Name = base
			if !s.Draft.PrefixEdited {
				s.Draft.Prefix = suggestProjectPrefix(base)
			}
		}
	}

	if insp.isGit() {
		s.Draft.Kind = projectKindGit
		s.Draft.InitGit = false
		s.Draft.RemoteURL = insp.RemoteURL
		branch := strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		s.Draft.DefaultBaseBranch = branch
		if _, _, validRemote := parseCanonicalGitRemote(strings.TrimSpace(insp.RemoteURL)); validRemote {
			if !s.Draft.ScopeEdited {
				s.Draft.Scope = projectScopeGlobal
			}
		} else {
			s.Draft.Scope = projectScopeSingleNode
		}
		return
	}

	if insp.Kind == dirInspectPlainFolder {
		s.Draft.Kind = projectKindFolder
		s.Draft.Scope = projectScopeSingleNode
		s.Draft.RemoteURL = ""
		s.Draft.DefaultBaseBranch = ""
		return
	}

	// Empty/NotFound/Unsafe/BareRepo: never falsely report .git or remote.
	s.Draft.DetectedGit = false
	s.Draft.InitGit = false
	s.Draft.RemoteURL = ""
}

func (s *projectManagerState) syncDraftScopeChange(scope projectScope) {
	if s.Draft.Kind == projectKindFolder && scope == projectScopeGlobal {
		s.Draft.Scope = projectScopeSingleNode
		s.Draft.ConfigNodeScope = projectConfigScopeShared
		return
	}
	if s.Draft.EditingID != "" && scope == projectScopeGlobal {
		if _, _, validRemote := parseCanonicalGitRemote(strings.TrimSpace(s.Draft.RemoteURL)); !validRemote {
			s.Draft.Scope = projectScopeSingleNode
			s.Draft.ConfigNodeScope = projectConfigScopeShared
			return
		}
	}
	s.Draft.Scope = scope
	s.Draft.ScopeEdited = true
	if scope == projectScopeSingleNode {
		s.Draft.ConfigNodeScope = projectConfigScopeShared
		if s.Draft.KeepNodeID == "" {
			s.Draft.KeepNodeID = s.Draft.NodeID
		}
	}
	s.Draft.Error = ""
	s.Draft.ErrorField = ""
}

func (s *projectManagerState) upgradeDraftPlainFolderToGit(projects *[]projectRecord, locale string) bool {
	if s.Draft.Kind != projectKindFolder {
		return false
	}
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	dirPath := strings.TrimSpace(s.Draft.Path)
	if len(s.Draft.PendingBindings) > 0 {
		for _, b := range s.Draft.PendingBindings {
			if b.NodeID == nodeID && strings.TrimSpace(b.Path) != "" {
				dirPath = b.Path
				break
			}
		}
		if nodeID == "" || dirPath == "" {
			nodeID = s.Draft.PendingBindings[0].NodeID
			dirPath = s.Draft.PendingBindings[0].Path
		}
	}
	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(nodeID, dirPath)
	if !insp.isGit() {
		if err := fs.initGitOnNode(nodeID, dirPath); err != nil {
			s.setDraftError("path", wbText(locale,
				"无法在目标目录初始化 Git 仓库",
				"Could not initialize a Git repository in the target directory"))
			return false
		}
		insp = fs.inspectDirOnNode(nodeID, dirPath)
	}
	branch := strings.TrimSpace(insp.GitBranch)
	if branch == "" {
		branch = "main"
	}

	s.Draft.Kind = projectKindGit
	s.Draft.DetectedGit = true
	s.Draft.Inspection = insp
	s.Draft.DefaultBaseBranch = branch
	s.Draft.Error = ""
	s.Draft.ErrorField = ""

	recID := s.Draft.EditingID
	for i := range s.Draft.PendingBindings {
		if s.Draft.PendingBindings[i].NodeID == nodeID {
			s.Draft.PendingBindings[i].DefaultBranch = branch
			s.Draft.PendingBindings[i].Unborn = insp.Unborn
			if len(s.Draft.PendingBindings[i].Worktrees) == 0 {
				s.Draft.PendingBindings[i].Worktrees = []projectWorktreeEntry{
					{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: s.Draft.PendingBindings[i].Path, IsMain: true},
				}
			}
			break
		}
	}

	// Keep the project record consistent with the real .git initialization on fs.
	if projects != nil && recID != "" {
		if p, ok := findProjectRecord(*projects, recID); ok {
			p.Kind = projectKindGit
			p.DefaultBaseBranch = branch
			for i := range p.Nodes {
				if p.Nodes[i].NodeID == nodeID {
					p.Nodes[i].DefaultBranch = branch
					p.Nodes[i].Unborn = insp.Unborn
					if len(p.Nodes[i].Worktrees) == 0 {
						p.Nodes[i].Worktrees = []projectWorktreeEntry{
							{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: p.Nodes[i].Path, IsMain: true},
						}
					}
					break
				}
			}
		}
	}
	return true
}

func (s *projectManagerState) evaluateAddDedup(projects []projectRecord, nodeID, effectivePath, remoteURL string) projectDedupResult {
	fs := s.ensureFS()
	if nodeID != "" && strings.TrimSpace(effectivePath) != "" {
		for _, p := range projects {
			for _, b := range p.Nodes {
				if b.NodeID == nodeID && b.Materialized && strings.TrimSpace(b.Path) != "" &&
					fs.samePathOnNode(nodeID, b.Path, effectivePath) {
					return projectDedupResult{
						Kind:        projectDedupExactBinding,
						ProjectID:   p.ID,
						ProjectName: p.Name,
					}
				}
			}
		}
	}
	if canonID, _, ok := parseCanonicalGitRemote(strings.TrimSpace(remoteURL)); ok {
		for _, p := range projects {
			if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
				continue
			}
			if existCanon, _, okExist := parseCanonicalGitRemote(strings.TrimSpace(p.RemoteURL)); okExist && existCanon == canonID {
				if existing, hasNode := p.bindingForNode(nodeID); hasNode && existing.Materialized && strings.TrimSpace(existing.Path) != "" {
					return projectDedupResult{
						Kind:         projectDedupNodeAlreadyBound,
						ProjectID:    p.ID,
						ProjectName:  p.Name,
						ExistingPath: existing.Path,
						CanonicalID:  canonID,
					}
				}
				return projectDedupResult{
					Kind:        projectDedupBindGlobal,
					ProjectID:   p.ID,
					ProjectName: p.Name,
					CanonicalID: canonID,
				}
			}
		}
	}
	return projectDedupResult{Kind: projectDedupNone}
}

func (s *projectManagerState) evaluateCloneDedup(projects []projectRecord, nodeID, path, remote string) projectDedupResult {
	remote = strings.TrimSpace(remote)
	_, slug, ok := parseCanonicalGitRemote(remote)
	if !ok {
		return projectDedupResult{}
	}
	target := s.ensureFS().resolveCloneDestination(nodeID, path, slug)
	return s.evaluateAddDedup(projects, nodeID, target, remote)
}

func (s *projectManagerState) currentAddDedupWithInspection(projects []projectRecord) (projectDedupResult, nodeDirInspection) {
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	emptyInsp := nodeDirInspection{Kind: dirInspectEmpty, NodeID: nodeID}
	if s.Draft.EditingID != "" {
		return projectDedupResult{Kind: projectDedupNone}, emptyInsp
	}
	if s.Draft.effectiveAddMode() == projectAddModeClone {
		return s.evaluateCloneDedup(projects, nodeID, s.Draft.Path, s.Draft.CloneURL), emptyInsp
	}
	dirPath := strings.TrimSpace(s.Draft.Path)
	if dirPath == "" {
		return projectDedupResult{Kind: projectDedupNone}, emptyInsp
	}
	insp := s.ensureFS().inspectDirOnNode(nodeID, dirPath)
	if !insp.isSelectable() {
		return projectDedupResult{Kind: projectDedupNone}, insp
	}
	return s.evaluateAddDedup(projects, nodeID, insp.effectivePath(), insp.RemoteURL), insp
}

func (s *projectManagerState) currentAddDedup(projects []projectRecord) projectDedupResult {
	dedup, _ := s.currentAddDedupWithInspection(projects)
	return dedup
}

func findNodeHost(nodes []nodeHostInfo, id string) (nodeHostInfo, bool) {
	for _, n := range nodes {
		if n.ID == id {
			return n, true
		}
	}
	return nodeHostInfo{}, false
}

func (s *projectManagerState) nextProjectID(projects []projectRecord) string {
	used := make(map[string]bool, len(projects))
	for _, p := range projects {
		used[p.ID] = true
	}
	for {
		s.nextSeq++
		candidate := fmt.Sprintf("wb-proj-custom-%d", s.nextSeq)
		if !used[candidate] {
			return candidate
		}
	}
}

func formatDuplicateBindingError(projectName, locale string) string {
	return wbText(locale,
		fmt.Sprintf("该节点路径已注册为项目「%s」", projectName),
		fmt.Sprintf("This node path is already registered as \"%s\"", projectName))
}

func formatNodeAlreadyBoundError(projectName, existingPath, nodeID, locale string) string {
	return wbText(locale,
		fmt.Sprintf("节点 %s 已绑定项目「%s」（%s）；如需切换目录，请到项目管理中使用「修改目录」", nodeID, projectName, existingPath),
		fmt.Sprintf("Node %s is already bound to \"%s\" (%s); use Change directory in Projects to relink", nodeID, projectName, existingPath))
}

func formatCloneFailureError(err error, locale string) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "already exists"):
		return wbText(locale, "目标目录已存在且非空，请更换保存目录", "Target directory already exists and is not empty")
	case strings.Contains(msg, "existing git repository"):
		return wbText(locale, "不能克隆到已有 Git 仓库内部", "Cannot clone inside an existing Git repository")
	case strings.Contains(msg, "unsafe"):
		return wbText(locale, "目标目录位于系统或受限路径，请更换保存目录", "Target path is in a restricted or system directory")
	default:
		return wbText(locale, "克隆目标目录路径无效，请检查路径", "Invalid clone destination directory path")
	}
}

func (s *projectManagerState) bindNodeToExistingGlobal(
	projects *[]projectRecord,
	projectID, nodeID, dirPath, branch string,
	unborn bool,
	nodes []nodeHostInfo,
) (projectRecord, bool) {
	if projects == nil {
		return projectRecord{}, false
	}
	fs := s.ensureFS()
	if !upsertProjectNodeBindingWithFS(projects, projectID, nodeID, dirPath, nodes, fs) {
		return projectRecord{}, false
	}
	p, ok := findProjectRecord(*projects, projectID)
	if !ok {
		return projectRecord{}, false
	}
	for i := range p.Nodes {
		if p.Nodes[i].NodeID == nodeID {
			if strings.TrimSpace(branch) != "" {
				p.Nodes[i].DefaultBranch = strings.TrimSpace(branch)
			}
			p.Nodes[i].Unborn = unborn
			break
		}
	}
	s.SelectedID = p.ID
	s.closeDialog()
	return p.clone(), true
}

func (s *projectManagerState) saveDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	if s.Draft.EditingID != "" {
		return s.saveEditDraft(projects, nodes, locale)
	}
	if s.Draft.effectiveAddMode() == projectAddModeClone {
		return s.saveCloneDraft(projects, nodes, locale)
	}
	return s.saveExistingDraft(projects, nodes, locale)
}

func (s *projectManagerState) saveEditDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	name := strings.TrimSpace(s.Draft.Name)
	if name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	kind := s.Draft.Kind
	if kind == "" {
		kind = projectKindGit
	}
	scope := s.Draft.Scope
	if kind == projectKindFolder {
		scope = projectScopeSingleNode
	} else if scope == "" {
		scope = projectScopeGlobal
	}

	remoteURL := strings.TrimSpace(s.Draft.RemoteURL)
	if kind == projectKindFolder {
		remoteURL = ""
	}
	if kind == projectKindGit {
		if remoteURL != "" {
			if _, _, ok := parseCanonicalGitRemote(remoteURL); !ok {
				s.setDraftError("remote", wbText(locale,
					"请输入合法的 Git 远端地址（支持 HTTPS 或 SSH）",
					"Enter a valid Git remote URL (HTTPS or SSH)"))
				return projectRecord{}, false
			}
		} else if scope == projectScopeGlobal {
			s.setDraftError("remote", wbText(locale,
				"全局节点项目需要填写合法的 Git 远端地址",
				"Global projects require a valid Git remote URL"))
			return projectRecord{}, false
		}
	}

	var existing *projectRecord
	existingIdx := -1
	if projects != nil {
		for i := range *projects {
			if (*projects)[i].ID == s.Draft.EditingID {
				existing = &(*projects)[i]
				existingIdx = i
				break
			}
		}
	}

	pending := cloneNodeBindings(s.Draft.PendingBindings)
	if len(pending) == 0 && existing != nil {
		pending = cloneNodeBindings(existing.Nodes)
	}
	if len(pending) == 0 {
		nodeID := strings.TrimSpace(s.Draft.NodeID)
		if nodeID == "" {
			nodeID = defaultPreferredNodeID(nodes)
		}
		dirPath := strings.TrimSpace(s.Draft.Path)
		if nodeID == "" || dirPath == "" {
			s.setDraftError("path", wbText(locale, "请输入项目目录路径", "Enter a directory path"))
			return projectRecord{}, false
		}
		pending = []projectNodeBinding{{
			NodeID:       nodeID,
			Path:         dirPath,
			Materialized: true,
		}}
	}

	defaultBranch := strings.TrimSpace(s.Draft.DefaultBaseBranch)
	if kind == projectKindFolder {
		defaultBranch = ""
	}

	var nextNodes []projectNodeBinding
	pinnedNodeID := ""
	if scope == projectScopeSingleNode {
		keepID := strings.TrimSpace(s.Draft.KeepNodeID)
		if keepID == "" {
			keepID = strings.TrimSpace(s.Draft.NodeID)
		}
		var chosen projectNodeBinding
		found := false
		for _, b := range pending {
			if b.NodeID == keepID {
				chosen = b
				found = true
				break
			}
		}
		if !found {
			chosen = pending[0]
		}
		if kind == projectKindGit {
			if defaultBranch != "" {
				chosen.DefaultBranch = defaultBranch
			} else if chosen.DefaultBranch == "" {
				chosen.DefaultBranch = "main"
			}
			if len(chosen.Worktrees) == 0 {
				chosen.Worktrees = []projectWorktreeEntry{
					{ID: s.Draft.EditingID + "-wt-main", Name: chosen.DefaultBranch, Branch: chosen.DefaultBranch, Path: chosen.Path, IsMain: true},
				}
			}
		} else {
			chosen.DefaultBranch = ""
			chosen.Worktrees = nil
			chosen.Unborn = false
		}
		nextNodes = []projectNodeBinding{chosen}
		pinnedNodeID = chosen.NodeID
	} else {
		nextNodes = pending
		for i := range nextNodes {
			if kind == projectKindGit && nextNodes[i].DefaultBranch == "" {
				if defaultBranch != "" {
					nextNodes[i].DefaultBranch = defaultBranch
				} else {
					nextNodes[i].DefaultBranch = "main"
				}
			}
		}
	}

	slug := ""
	if existing != nil {
		slug = existing.Slug
	}
	if slug == "" {
		if _, repoSlug, ok := parseCanonicalGitRemote(remoteURL); ok {
			slug = sanitizeProjectSlug(repoSlug)
		}
	}
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	prefix := normalizeProjectPrefix(s.Draft.Prefix, name)
	automation, nodeOverrides := s.Draft.finalizeAutomation(kind, scope, nextNodes)

	rec := projectRecord{
		ID:                s.Draft.EditingID,
		Name:              name,
		Slug:              slug,
		Prefix:            prefix,
		Kind:              kind,
		Scope:             scope,
		RemoteURL:         remoteURL,
		PinnedNodeID:      pinnedNodeID,
		DefaultBaseBranch: defaultBranch,
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		Nodes:             nextNodes,
	}
	if existing != nil {
		rec.Hidden = existing.Hidden
	}

	if projects != nil && existingIdx >= 0 {
		(*projects)[existingIdx] = rec
	}
	s.SelectedID = rec.ID
	s.closeDialog()
	return rec.clone(), true
}

func (s *projectManagerState) saveCloneDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	cloneURL := strings.TrimSpace(s.Draft.CloneURL)
	_, repoSlug, okRemote := parseCanonicalGitRemote(cloneURL)
	if !okRemote {
		s.setDraftError("remote", wbText(locale,
			"请输入合法的 Git 仓库地址（支持 HTTPS 或 SSH）",
			"Enter a valid Git repository URL (HTTPS or SSH)"))
		return projectRecord{}, false
	}

	nodeID := strings.TrimSpace(s.Draft.NodeID)
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	if nodeID == "" {
		s.setDraftError("node", wbText(locale, "请选择落地节点", "Select a target node"))
		return projectRecord{}, false
	}

	fs := s.ensureFS()
	targetPath := fs.resolveCloneDestination(nodeID, s.Draft.Path, repoSlug)
	if targetPath == "" {
		s.setDraftError("path", wbText(locale, "请输入保存目录路径", "Enter a destination directory path"))
		return projectRecord{}, false
	}

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	dedup := s.evaluateAddDedup(curList, nodeID, targetPath, cloneURL)
	if dedup.Kind == projectDedupExactBinding {
		s.setDraftError("path", formatDuplicateBindingError(dedup.ProjectName, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupNodeAlreadyBound {
		s.setDraftError("path", formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale))
		return projectRecord{}, false
	}

	name := strings.TrimSpace(s.Draft.Name)
	if dedup.Kind != projectDedupBindGlobal && name == "" {
		name = repoSlug
	}
	if dedup.Kind != projectDedupBindGlobal && name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	if err := fs.cloneRepoOnNode(nodeID, targetPath, cloneURL, "main"); err != nil {
		s.setDraftError("path", formatCloneFailureError(err, locale))
		return projectRecord{}, false
	}

	if dedup.Kind == projectDedupBindGlobal {
		return s.bindNodeToExistingGlobal(projects, dedup.ProjectID, nodeID, targetPath, "main", false, nodes)
	}

	scope := s.Draft.Scope
	if scope == "" {
		scope = projectScopeGlobal
	}
	slug := sanitizeProjectSlug(repoSlug)
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	prefix := normalizeProjectPrefix(s.Draft.Prefix, name)
	defaultPath := ""
	if host, ok := findNodeHost(nodes, nodeID); ok {
		defaultPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
	}
	isCustomPath := defaultPath == "" || !fs.samePathOnNode(nodeID, targetPath, defaultPath)
	recID := s.nextProjectID(curList)

	primaryBinding := projectNodeBinding{
		NodeID:        nodeID,
		Path:          targetPath,
		CustomPath:    isCustomPath,
		Materialized:  true,
		DefaultBranch: "main",
		Worktrees: []projectWorktreeEntry{
			{ID: recID + "-wt-main", Name: "main", Branch: "main", Path: targetPath, IsMain: true},
		},
	}
	automation, nodeOverrides := s.Draft.finalizeAutomation(projectKindGit, scope, []projectNodeBinding{primaryBinding})
	rec := projectRecord{
		ID:                recID,
		Name:              name,
		Slug:              slug,
		Prefix:            prefix,
		Kind:              projectKindGit,
		Scope:             scope,
		RemoteURL:         cloneURL,
		DefaultBaseBranch: "main",
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		Nodes:             []projectNodeBinding{primaryBinding},
	}
	if scope == projectScopeSingleNode {
		rec.PinnedNodeID = nodeID
	}
	if projects != nil {
		*projects = append(*projects, rec)
	}
	s.SelectedID = rec.ID
	s.closeDialog()
	return rec.clone(), true
}

func (s *projectManagerState) saveExistingDraft(projects *[]projectRecord, nodes []nodeHostInfo, locale string) (projectRecord, bool) {
	nodeID := strings.TrimSpace(s.Draft.NodeID)
	if nodeID == "" {
		nodeID = defaultPreferredNodeID(nodes)
	}
	if nodeID == "" {
		s.setDraftError("node", wbText(locale, "请选择所在节点", "Select a node"))
		return projectRecord{}, false
	}

	rawPath := strings.TrimSpace(s.Draft.Path)
	if rawPath == "" {
		s.setDraftError("path", wbText(locale, "请输入项目目录路径", "Enter a directory path"))
		return projectRecord{}, false
	}

	fs := s.ensureFS()
	insp := fs.inspectDirOnNode(nodeID, rawPath)
	s.Draft.Inspection = insp
	if !insp.isSelectable() {
		s.setDraftError("path", insp.errorMessage(locale))
		return projectRecord{}, false
	}

	effectivePath := insp.effectivePath()
	remoteURL := strings.TrimSpace(insp.RemoteURL)

	var curList []projectRecord
	if projects != nil {
		curList = *projects
	}
	dedup := s.evaluateAddDedup(curList, nodeID, effectivePath, remoteURL)
	if dedup.Kind == projectDedupExactBinding {
		s.setDraftError("path", formatDuplicateBindingError(dedup.ProjectName, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupNodeAlreadyBound {
		s.setDraftError("path", formatNodeAlreadyBoundError(dedup.ProjectName, dedup.ExistingPath, nodeID, locale))
		return projectRecord{}, false
	}
	if dedup.Kind == projectDedupBindGlobal {
		branch := strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		return s.bindNodeToExistingGlobal(projects, dedup.ProjectID, nodeID, effectivePath, branch, insp.Unborn, nodes)
	}

	name := strings.TrimSpace(s.Draft.Name)
	if name == "" {
		s.setDraftError("name", wbText(locale, "请输入项目名称", "Enter a project name"))
		return projectRecord{}, false
	}

	var kind projectKind
	var scope projectScope
	var branch string
	var unborn bool
	var slug string

	switch {
	case insp.Kind == dirInspectPlainFolder:
		if s.Draft.InitGit {
			if err := fs.initGitOnNode(nodeID, effectivePath); err != nil {
				s.setDraftError("path", wbText(locale, "初始化 Git 仓库失败", "Failed to initialize Git repository"))
				return projectRecord{}, false
			}
			kind = projectKindGit
			scope = projectScopeSingleNode
			branch = "main"
			unborn = false
			remoteURL = ""
		} else {
			kind = projectKindFolder
			scope = projectScopeSingleNode
			branch = ""
			unborn = false
			remoteURL = ""
		}
	case insp.isGit():
		kind = projectKindGit
		branch = strings.TrimSpace(insp.GitBranch)
		if branch == "" {
			branch = "main"
		}
		unborn = insp.Unborn
		if _, repoSlug, okRemote := parseCanonicalGitRemote(remoteURL); okRemote {
			slug = sanitizeProjectSlug(repoSlug)
			scope = s.Draft.Scope
			if scope == "" {
				scope = projectScopeGlobal
			}
		} else {
			remoteURL = ""
			scope = projectScopeSingleNode
		}
	}

	if slug == "" {
		slug = sanitizeProjectSlug(nodePathBaseName(effectivePath, fs.styleForNode(nodeID)))
	}
	if slug == "" {
		slug = sanitizeProjectSlug(name)
	}
	if slug == "" {
		slug = "project"
	}

	prefix := normalizeProjectPrefix(s.Draft.Prefix, name)
	defaultPath := ""
	if host, ok := findNodeHost(nodes, nodeID); ok {
		defaultPath = joinNodeWorkspacePath(host.DefaultRoot, slug)
	}
	isCustomPath := defaultPath == "" || !fs.samePathOnNode(nodeID, effectivePath, defaultPath)
	recID := s.nextProjectID(curList)

	primaryBinding := projectNodeBinding{
		NodeID:       nodeID,
		Path:         effectivePath,
		CustomPath:   isCustomPath,
		Materialized: true,
		Unborn:       unborn,
	}
	if kind == projectKindGit {
		primaryBinding.DefaultBranch = branch
		primaryBinding.Worktrees = []projectWorktreeEntry{
			{ID: recID + "-wt-main", Name: branch, Branch: branch, Path: effectivePath, IsMain: true},
		}
	}

	automation, nodeOverrides := s.Draft.finalizeAutomation(kind, scope, []projectNodeBinding{primaryBinding})
	rec := projectRecord{
		ID:                recID,
		Name:              name,
		Slug:              slug,
		Prefix:            prefix,
		Kind:              kind,
		Scope:             scope,
		RemoteURL:         remoteURL,
		DefaultBaseBranch: branch,
		Automation:        automation,
		NodeOverrides:     nodeOverrides,
		Nodes:             []projectNodeBinding{primaryBinding},
	}
	if scope == projectScopeSingleNode {
		rec.PinnedNodeID = nodeID
	}
	if projects != nil {
		*projects = append(*projects, rec)
	}
	s.SelectedID = rec.ID
	s.closeDialog()
	return rec.clone(), true
}

func (s *projectManagerState) filterProjectsByScope(projects []projectRecord, scope, query string) []projectRecord {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]projectRecord, 0, len(projects))
	for _, p := range projects {
		keepUndo, targetHidden := s.keepRowForHideUndo(p.ID)
		keepJustHid := keepUndo && targetHidden
		keepJustRestored := keepUndo && !targetHidden

		switch scope {
		case projectFilterGlobal:
			if p.Scope != projectScopeGlobal || (p.Hidden && !keepJustHid) {
				continue
			}
		case projectFilterSingle:
			if p.Scope != projectScopeSingleNode || (p.Hidden && !keepJustHid) {
				continue
			}
		case projectFilterHidden:
			if !p.Hidden && !keepJustRestored {
				continue
			}
		default:
			if p.Hidden && !keepJustHid && (q == "" || !matchesProjectQuery(p, q)) {
				continue
			}
		}
		if q != "" && !matchesProjectQuery(p, q) {
			continue
		}
		out = append(out, p)
	}
	return out
}

func matchesProjectQuery(p projectRecord, q string) bool {
	if strings.Contains(strings.ToLower(p.Name), q) ||
		strings.Contains(strings.ToLower(p.Prefix), q) ||
		strings.Contains(strings.ToLower(p.RemoteURL), q) ||
		strings.Contains(strings.ToLower(p.PinnedNodeID), q) {
		return true
	}
	return projectNodeMatchesQuery(p, q)
}

func projectNodeMatchesQuery(p projectRecord, q string) bool {
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if strings.Contains(strings.ToLower(b.NodeID), q) ||
			strings.Contains(strings.ToLower(b.Path), q) {
			return true
		}
	}
	return false
}

func projectSyncSortRank(p projectRecord) int {
	if p.Kind != projectKindGit {
		return 3
	}
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			return 0
		}
	}
	return 1
}

func bindingSyncSortRank(b projectNodeBinding) int {
	if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
		return 0
	}
	return 1
}

func (s *projectManagerState) syncTree(projects []projectRecord, locale string) bool {
	scope := s.effectiveFilterScope()
	q := strings.ToLower(strings.TrimSpace(s.Query))
	queryChanged := q != s.cachedQuery
	scopeChanged := scope != s.cachedScope
	localeChanged := locale != s.cachedLocale

	if scopeChanged {
		s.resetActiveHideUndos()
	}

	var keepIDs []string
	for _, p := range projects {
		if keep, _ := s.keepRowForHideUndo(p.ID); keep {
			keepIDs = append(keepIDs, p.ID)
		}
	}

	if s.tree != nil && !queryChanged && !scopeChanged && !localeChanged &&
		slices.Equal(keepIDs, s.cachedKeepUndo) &&
		projectRecordsEqual(projects, s.cachedProjects) {
		return false
	}

	filtered := s.filterProjectsByScope(projects, scope, q)
	rowsMeta := make(map[string]projectTreeRowMeta, len(filtered)*3)
	treeRows := make([]treetable.TreeTableRow, 0, len(filtered))
	autoExpandIDs := make([]string, 0, len(filtered))

	for _, proj := range filtered {
		projRowID := "proj:" + proj.ID
		mat := proj.materializedBindings()
		matCount := len(mat)
		wtCount := proj.totalWorktreeCount()
		scopeRank := 1
		if proj.Scope == projectScopeGlobal {
			scopeRank = 0
		}

		snap := s.rows[projRowID].project
		if snap == nil || !projectRecordEqual(*snap, proj) {
			cp := proj.clone()
			snap = &cp
		}
		rowsMeta[projRowID] = projectTreeRowMeta{
			kind:              projectTreeRowProject,
			project:           snap,
			materializedCount: matCount,
			worktreeCount:     wtCount,
			syncRank:          projectSyncSortRank(proj),
			scopeRank:         scopeRank,
			sortName:          strings.ToLower(proj.Name),
		}

		var children []treetable.TreeTableRow
		if proj.Scope == projectScopeGlobal && matCount > 0 {
			children = make([]treetable.TreeTableRow, 0, matCount)
			for _, b := range mat {
				nodeRowID := "node:" + proj.ID + ":" + b.NodeID
				rowsMeta[nodeRowID] = projectTreeRowMeta{
					kind:              projectTreeRowNode,
					project:           snap,
					binding:           b,
					materializedCount: matCount,
					worktreeCount:     len(b.Worktrees),
					syncRank:          bindingSyncSortRank(b),
					scopeRank:         0,
					sortName:          strings.ToLower(b.NodeID),
				}
				children = append(children, treetable.TreeTableRow{
					ID:    nodeRowID,
					Label: b.NodeID + " · " + b.Path,
				})
			}
			if q != "" && projectNodeMatchesQuery(proj, q) {
				autoExpandIDs = append(autoExpandIDs, projRowID)
			}
		}

		treeRows = append(treeRows, treetable.TreeTableRow{
			ID:       projRowID,
			Label:    proj.Name,
			Children: children,
		})
	}

	if s.tree == nil {
		st, err := treetable.NewTreeTableState(treeRows)
		if err != nil {
			return false
		}
		s.tree = st
	} else {
		if err := s.tree.ReplaceRows(treeRows); err != nil {
			return false
		}
	}

	if queryChanged {
		if q == "" {
			for id := range s.autoExpanded {
				s.tree.SetExpanded(id, false)
			}
			clear(s.autoExpanded)
		} else {
			if s.autoExpanded == nil {
				s.autoExpanded = make(map[string]bool)
			}
			for _, id := range autoExpandIDs {
				if !s.tree.IsExpanded(id) {
					s.tree.SetExpanded(id, true)
					s.autoExpanded[id] = true
				}
			}
		}
	} else if q != "" && len(autoExpandIDs) > 0 {
		for _, id := range autoExpandIDs {
			if s.autoExpanded == nil {
				s.autoExpanded = make(map[string]bool)
			}
			if !s.tree.IsExpanded(id) && !s.autoExpanded[id] {
				s.tree.SetExpanded(id, true)
				s.autoExpanded[id] = true
			}
		}
	}

	s.rows = rowsMeta
	s.cachedProjects = cloneProjectRecords(projects)
	s.cachedQuery = q
	s.cachedScope = scope
	s.cachedLocale = locale
	s.cachedKeepUndo = keepIDs
	return true
}

func setProjectHiddenByID(projects *[]projectRecord, id string, hidden bool) bool {
	if projects == nil || id == "" {
		return false
	}
	for i := range *projects {
		if (*projects)[i].ID == id {
			(*projects)[i].Hidden = hidden
			return true
		}
	}
	return false
}

func unbindProjectNode(projects *[]projectRecord, projectID, nodeID string) bool {
	if projects == nil || projectID == "" || nodeID == "" {
		return false
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		if len(p.materializedBindings()) <= 1 {
			return false
		}
		before := len(p.Nodes)
		p.Nodes = slices.DeleteFunc(p.Nodes, func(b projectNodeBinding) bool {
			return b.NodeID == nodeID
		})
		if len(p.Nodes) == before {
			return false
		}
		delete(p.NodeOverrides, nodeID)
		if p.PinnedNodeID == nodeID {
			if primary, ok := p.primaryBinding(); ok {
				p.PinnedNodeID = primary.NodeID
			} else {
				p.PinnedNodeID = ""
			}
		}
		return true
	}
	return false
}

func removeProjectByID(projects *[]projectRecord, id string) bool {
	if projects == nil || id == "" {
		return false
	}
	before := len(*projects)
	*projects = slices.DeleteFunc(*projects, func(p projectRecord) bool {
		return p.ID == id
	})
	return len(*projects) != before
}

func upsertProjectNodeBindingWithFS(projects *[]projectRecord, projectID, nodeID, rawPath string, nodes []nodeHostInfo, fs *workbenchNodeFS) bool {
	if projects == nil || projectID == "" || nodeID == "" {
		return false
	}
	dirPath := strings.TrimSpace(rawPath)
	if dirPath == "" {
		return false
	}
	var insp nodeDirInspection
	if fs != nil {
		insp = fs.inspectDirOnNode(nodeID, dirPath)
		if insp.Kind == dirInspectUnsafe || insp.Kind == dirInspectBareRepo {
			return false
		}
		if insp.isSelectable() {
			dirPath = insp.effectivePath()
		}
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		applyNodeBindingUpdate(&p.Nodes, p.Kind, p.effectiveSlug(), p.defaultBranchName(), nodeID, dirPath, insp, nodes, fs)
		return true
	}
	return false
}

func findProjectRecord(projects []projectRecord, id string) (*projectRecord, bool) {
	for i := range projects {
		if projects[i].ID == id {
			return &projects[i], true
		}
	}
	return nil, false
}

func appendProjectWorktree(projects *[]projectRecord, projectID, nodeID string, entry projectWorktreeEntry) {
	if projects == nil || projectID == "" || nodeID == "" || entry.ID == "" {
		return
	}
	for i := range *projects {
		p := &(*projects)[i]
		if p.ID != projectID {
			continue
		}
		for j := range p.Nodes {
			if p.Nodes[j].NodeID != nodeID {
				continue
			}
			for k := range p.Nodes[j].Worktrees {
				if p.Nodes[j].Worktrees[k].ID == entry.ID {
					p.Nodes[j].Worktrees[k] = entry
					return
				}
			}
			p.Nodes[j].Worktrees = append(p.Nodes[j].Worktrees, entry)
			return
		}
		return
	}
}

func removeProjectWorktreeByID(projects *[]projectRecord, projectID, wtID string) {
	if projects == nil || wtID == "" {
		return
	}
	for i := range *projects {
		p := &(*projects)[i]
		if projectID != "" && p.ID != projectID {
			continue
		}
		for j := range p.Nodes {
			p.Nodes[j].Worktrees = slices.DeleteFunc(p.Nodes[j].Worktrees, func(wt projectWorktreeEntry) bool {
				return wt.ID == wtID
			})
		}
	}
}

func formatProjectDriftBannerText(p projectRecord, locale string) string {
	if p.Kind != projectKindGit || p.Scope != projectScopeGlobal {
		return ""
	}
	var divergedParts []string
	var syncedNodes []string
	for _, b := range p.Nodes {
		if !b.Materialized || strings.TrimSpace(b.Path) == "" {
			continue
		}
		if b.AheadOfRemote > 0 || b.BehindRemote > 0 || b.DirtyFiles > 0 {
			detail := formatNodeDriftDetail(b, locale)
			if detail != "" {
				divergedParts = append(divergedParts, fmt.Sprintf("%s %s", b.NodeID, detail))
			}
		} else {
			syncedNodes = append(syncedNodes, b.NodeID)
		}
	}
	if len(divergedParts) == 0 {
		return ""
	}
	body := strings.Join(divergedParts, wbText(locale, "；", "; "))
	if len(syncedNodes) > 0 {
		syncedList := strings.Join(syncedNodes, " / ")
		body += wbText(locale,
			fmt.Sprintf("；%s 与远端齐平", syncedList),
			fmt.Sprintf("; %s match remote", syncedList))
	}
	return wbText(locale, "跨节点版本差：", "Version drift: ") + body
}
