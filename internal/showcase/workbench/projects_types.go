package workbench

import (
	"fmt"
	"strconv"
	"strings"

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
	cp.Symlinks = append([]projectSymlinkRule(nil), a.Symlinks...)
	cp.CopyPatterns = append([]string(nil), a.CopyPatterns...)
	cp.QuickActions = append([]projectQuickAction(nil), a.QuickActions...)
	return cp
}

func projectAutomationEqual(a, b projectAutomationConfig) bool {
	if a.Hooks != b.Hooks || len(a.Symlinks) != len(b.Symlinks) ||
		!stringSlicesEqual(a.CopyPatterns, b.CopyPatterns) || len(a.QuickActions) != len(b.QuickActions) {
		return false
	}
	for i := range a.Symlinks {
		if a.Symlinks[i] != b.Symlinks[i] {
			return false
		}
	}
	for i := range a.QuickActions {
		if a.QuickActions[i] != b.QuickActions[i] {
			return false
		}
	}
	return true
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

func (cfg *projectAutomationConfig) eachItemID(visit func(string)) {
	if cfg == nil {
		return
	}
	for _, rule := range cfg.Symlinks {
		visit(rule.ID)
	}
	for _, action := range cfg.QuickActions {
		visit(action.ID)
	}
}

func (d *projectEditorDraft) nextUniqueItemID(prefix string) string {
	used := make(map[string]bool)
	collect := func(id string) { used[id] = true }
	d.Automation.eachItemID(collect)
	for _, ov := range d.NodeOverrides {
		ov.eachItemID(collect)
	}
	for _, sc := range d.NodeScratch {
		sc.eachItemID(collect)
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
	shared.eachItemID(scan)
	for _, ov := range overrides {
		ov.eachItemID(scan)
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
	n := 0
	for _, r := range cfg.Symlinks {
		if r.ID != id {
			cfg.Symlinks[n] = r
			n++
		}
	}
	clear(cfg.Symlinks[n:])
	cfg.Symlinks = cfg.Symlinks[:n]
}

func (d *projectEditorDraft) addCopyPattern() bool {
	pattern := strings.TrimSpace(d.NewCopyPattern)
	if pattern == "" {
		return false
	}
	cfg := d.promoteNodeOverride(d.activeNodeID())
	if !stringSliceContains(cfg.CopyPatterns, pattern) {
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
	n := 0
	for _, p := range cfg.CopyPatterns {
		if p != pattern {
			cfg.CopyPatterns[n] = p
			n++
		}
	}
	clear(cfg.CopyPatterns[n:])
	cfg.CopyPatterns = cfg.CopyPatterns[:n]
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
	n := 0
	for _, a := range cfg.QuickActions {
		if a.ID != id {
			cfg.QuickActions[n] = a
			n++
		}
	}
	clear(cfg.QuickActions[n:])
	cfg.QuickActions = cfg.QuickActions[:n]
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

	dialogs          *ui.Signal[uint64]
	records          *ui.Signal[uint64]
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

func (p projectRecord) clone() projectRecord {
	cp := p
	cp.Automation = p.Automation.clone()
	cp.NodeOverrides = cloneProjectNodeOverrides(p.NodeOverrides)
	if len(p.Nodes) > 0 {
		cp.Nodes = make([]projectNodeBinding, len(p.Nodes))
		for i, b := range p.Nodes {
			b.Worktrees = append([]projectWorktreeEntry(nil), b.Worktrees...)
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
			!projectWorktreesEqual(na.Worktrees, nb.Worktrees) {
			return false
		}
	}
	return true
}

func projectWorktreesEqual(a, b []projectWorktreeEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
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
