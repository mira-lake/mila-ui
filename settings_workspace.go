package mila

import "github.com/egoist/mygo/ui"

// WorkspaceTree preserves the original server/root/worktree/ref, independently
// of the currently executing directory and any proposed creation location.
type WorkspaceTree struct {
	ID, Server, Root, Worktree, Ref, Status, Reason string
	CanOpen, CanClean                               bool
}
type WorkspaceIntent struct {
	Token                          PreferenceRequest
	Action                         string
	Tree                           WorkspaceTree
	Location, Baseline, Submodules string
}

// WorkspaceSettingsState belongs to one original settings/window incarnation.
// Picker options and listings are host observations, never client filesystem data.
type WorkspaceSettingsState struct {
	closed                                  bool
	Ref                                     PreferenceRef
	Default, Baseline, Submodules, Location PreferenceField[string]
	ExecutionTarget, ExecutionPath, Status  string
	Trees                                   []WorkspaceTree
	PickerOpen                              bool
	PickerDraft                             string
	Picker                                  DirectoryPickerState
	Request                                 uint64
	Pending                                 WorkspaceIntent
	Result                                  SaveState
	Detail                                  string
}

func (s *WorkspaceSettingsState) Begin(action string, tree WorkspaceTree) (WorkspaceIntent, bool) {
	if s.closed || s.Result == Saving || s.Result == SaveUnknown {
		return WorkspaceIntent{}, false
	}
	s.Request++
	s.Pending = WorkspaceIntent{Token: PreferenceRequest{Ref: s.Ref, Field: tree.ID, Operation: action, Request: s.Request}, Action: action, Tree: tree, Location: s.Location.Value, Baseline: s.Baseline.Value, Submodules: s.Submodules.Value}
	s.Result = Saving
	s.Detail = ""
	return s.Pending, true
}
func (s *WorkspaceSettingsState) Receive(x WorkspaceIntent, result SaveState, detail string) bool {
	if s.closed || x != s.Pending || x.Token.Ref != s.Ref || x.Token.Request == 0 || (s.Result != Saving && s.Result != SaveUnknown) {
		return false
	}
	if result != Confirmed && result != SaveFailed && result != SaveUnknown {
		return false
	}
	s.Result, s.Detail = result, detail
	return true
}
func (s *WorkspaceSettingsState) Close() {
	s.closed = true
	s.Ref.Window = ""
	s.PickerOpen = false
	s.Default.Close()
	s.Baseline.Close()
	s.Submodules.Close()
	s.Location.Close()
}

type WorkspaceSettingsOptions struct {
	PreferencePageOptions
	Directory DirectoryOptions
	Intent    func(WorkspaceIntent)
	Check     func(WorkspaceIntent)
}

func WorkspaceSettings(c *ui.Context, s *WorkspaceSettingsState, o WorkspaceSettingsOptions) {
	send := func(action string, tree WorkspaceTree) {
		if o.Intent != nil {
			if x, ok := s.Begin(action, tree); ok {
				o.Intent(x)
			}
		}
	}
	settingsPreferenceGroup(c, o.PreferencePageOptions, "workspace/default", "新会话工作区", "偏好只用于以后新建；目录选择不代表工作树已创建。", func() {
		settingsCoreSelect(c, "新会话工作区", &s.Default, []string{"当前检出目录", "新工作树"}, o.PreferencePageOptions)
		settingsCoreSelect(c, "基线", &s.Baseline, []string{"本地分支", "远端对应分支"}, o.PreferencePageOptions)
		settingsCoreSelect(c, "子模块", &s.Submodules, []string{"递归", "仅顶层", "跳过"}, o.PreferencePageOptions)
		settingsCoreText(c, "新工作树位置", &s.Location, o.PreferencePageOptions, nil, false)
		settingsCoreAction(c, "选择创建位置", func() { s.PickerDraft = s.Location.Value; s.PickerOpen = true })
		StyleButton(c, ui.Button(c, "创建新工作树"), ButtonStyle{Disabled: o.Intent == nil || s.Location.Value == "" || s.Result == Saving || s.Result == SaveUnknown}).OnClick(func() { send("create", WorkspaceTree{}) })
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "workspace/current", "当前执行位置", "创建候选与实际执行目标独立。", func() { ui.Text(c, s.ExecutionTarget).Selectable(); ui.Text(c, s.ExecutionPath).Selectable() })
	settingsPreferenceGroup(c, o.PreferencePageOptions, "workspace/worktrees", "工作树", s.Status, func() {
		for _, tree := range s.Trees {
			c.Key(tree.ID)
			InfoCard(c).FillWidth().Children(func() {
				ui.Text(c, tree.Ref).FontWeight(600).Selectable()
				ui.Text(c, tree.Server+" · "+tree.Root).Selectable()
				ui.Text(c, tree.Worktree).Selectable()
				ui.Text(c, tree.Status+" "+tree.Reason).Role(ui.RoleStatus)
				ActionGroup(c).Children(func() {
					for _, a := range []struct {
						id, label string
						enabled   bool
					}{{"open", "打开", tree.CanOpen}, {"clean", "清理工作树", tree.CanClean}} {
						StyleButton(c, ui.Button(c, a.label), ButtonStyle{Variant: Quiet, Disabled: !a.enabled || o.Intent == nil || s.Result == Saving || s.Result == SaveUnknown}).OnClick(func() { send(a.id, tree) })
					}
				})
			})
		}
		if len(s.Trees) == 0 {
			ui.Text(c, "暂无已读取的工作树；不代表服务器目录为空")
		}
		if s.Pending.Token.Request > 0 {
			label := "工作树操作已结算"
			switch s.Result {
			case Saving:
				label = "工作树操作进行中"
			case SaveUnknown:
				label = "工作树结果未知 · 核对原请求"
			case SaveFailed:
				label = "工作树操作失败"
			}
			ui.Text(c, label+" · "+s.Pending.Action+" · "+s.Pending.Tree.Worktree+" · "+s.Detail).Role(ui.RoleStatus).Busy(s.Result == Saving)
			if s.Pending.Action == "create" {
				ui.Text(c, s.Pending.Location+" · "+s.Pending.Baseline+" · "+s.Pending.Submodules).Selectable()
			}
		}
		if s.Result == SaveUnknown {
			settingsCoreAction(c, "核对原工作树请求", settingsWorkspaceCallback(o.Check, s.Pending))
		}
	})
	c.Key("workspace-directory")
	DirectoryPicker(c, &s.PickerOpen, &s.PickerDraft, &s.Picker, o.Directory)
}

// settingsWorkspaceCallback preserves absent host capability as a disabled action.
func settingsWorkspaceCallback[T any](fn func(T), value T) func() {
	if fn == nil {
		return nil
	}
	return func() { fn(value) }
}
