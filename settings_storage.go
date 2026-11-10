package mila

import (
	"github.com/egoist/mygo/ui"
	"slices"
)

// StorageFile contains exact host-formatted quantities. Unknown and true zero
// must have distinct strings; no floats or filesystem measurements are used.
type StorageFile struct{ ID, Kind, Path, Logical, Allocated, At, Reason string }
type StorageEndpoint struct {
	ID, Name, At, Status, Database, Attachments, Reusable, NativeDirectory string
	Files                                                                  []StorageFile
}
type StorageCleanupScope struct {
	Range, Project, Retention string
	Sessions                  []string
	ExclusiveAttachments      bool
}
type StorageCleanupIntent struct {
	Token PreferenceRequest
	Scope StorageCleanupScope
}
type StorageSettingsState struct {
	closed                                    bool
	Ref                                       PreferenceRef
	ArchiveClean, Exclusive, Rebuild          PreferenceField[bool]
	Retention                                 PreferenceField[string]
	Endpoints                                 []StorageEndpoint
	ObservedAt, RefreshError                  string
	DetailsOpen, HistoryOpen                  bool
	Archives                                  []ArchiveEntry
	ArchiveList                               ui.ListState
	RebuildSource, RebuildGaps, RebuildStatus string
	Scope                                     StorageCleanupScope
	Pending                                   StorageCleanupIntent
	State                                     SaveState
	Progress, Outcome                         string
	Parts                                     []LifecyclePart
	serial                                    uint64
	readSerial                                uint64
	pendingRead                               StorageRead
	reading                                   bool
}

func (s *StorageSettingsState) BeginCleanup() (StorageCleanupIntent, bool) {
	if s.closed || s.State == Saving || s.State == SaveUnknown {
		return StorageCleanupIntent{}, false
	}
	s.serial++
	scope := s.Scope
	scope.Sessions = slices.Clone(scope.Sessions)
	if scope.Range == "已删除会话及残留" {
		scope.Project = ""
		scope.Sessions = nil
	}
	scope.Retention = s.Retention.Value
	scope.ExclusiveAttachments = s.Exclusive.Value
	s.Pending = StorageCleanupIntent{PreferenceRequest{Ref: s.Ref, Field: "cleanup", Operation: "clean", Request: s.serial}, scope}
	s.State = Saving
	s.Progress, s.Outcome = "", ""
	s.Parts = nil
	x := s.Pending
	x.Scope.Sessions = slices.Clone(x.Scope.Sessions)
	return x, true
}
func (s *StorageSettingsState) ReceiveCleanup(token PreferenceRequest, state SaveState, progress, outcome string, parts []LifecyclePart) bool {
	if s.closed || token != s.Pending.Token || token.Ref != s.Ref || token.Request == 0 || (s.State != Saving && s.State != SaveUnknown) {
		return false
	}
	if state != Saving && state != Confirmed && state != SaveUnknown && state != SaveFailed {
		return false
	}
	s.State, s.Progress, s.Outcome = state, progress, outcome
	s.Parts = slices.Clone(parts)
	return true
}

// Observe retains the prior measurement and timestamp on refresh failure.
func (s *StorageSettingsState) Observe(ref PreferenceRef, endpoints []StorageEndpoint, at, err string) bool {
	if s.closed || ref != s.Ref {
		return false
	}
	s.RefreshError = err
	if err != "" {
		return true
	}
	s.Endpoints = slices.Clone(endpoints)
	for i := range s.Endpoints {
		s.Endpoints[i].Files = slices.Clone(s.Endpoints[i].Files)
	}
	s.ObservedAt = at
	return true
}
func (s *StorageSettingsState) Close() {
	s.closed = true
	s.Ref.Window = ""
	s.ArchiveClean.Close()
	s.Exclusive.Close()
	s.Rebuild.Close()
	s.Retention.Close()
}

type StorageSettingsOptions struct {
	PreferencePageOptions
	Cleanup         func(StorageCleanupIntent)
	Check, Continue func(StorageCleanupIntent)
	CanContinue     bool
	ReadArchive     func(string)
}

func StorageSettings(c *ui.Context, s *StorageSettingsState, o StorageSettingsOptions) {
	settingsPreferenceGroup(c, o.PreferencePageOptions, "storage/observation", "工作台存储", "库内可复用页供以后写入使用，不等于释放磁盘。原生CLI目录不纳入此清理权限。", func() {
		ui.Text(c, "观察时点 · "+s.ObservedAt).Selectable()
		if s.RefreshError != "" {
			ui.Text(c, "刷新失败，保留旧观察 · "+s.RefreshError).Role(ui.RoleStatus)
		}
		settingsCoreAction(c, "刷新占用", settingsCoreIntent(o.PreferencePageOptions, "refresh-storage"))
		summary := ui.Row(c).Gap(SpaceSection).AlignItems(ui.Stretch).Shrink(0)
		if o.Width < 640 {
			summary.Column()
		}
		summary.Children(func() {
			for _, e := range s.Endpoints {
				c.Key(e.ID)
				card := InfoCard(c).Grow(1).MinWidth(0)
				if o.Width < 640 {
					card.Grow(0).Shrink(0)
				}
				card.Children(func() {
					ui.Text(c, e.Name).FontWeight(600)
					ui.Text(c, e.Status+" · "+e.At)
					ui.Text(c, "记录库 · "+e.Database).Selectable()
					ui.Text(c, "受管附件 · "+e.Attachments).Selectable()
					ui.Text(c, "库内可复用 · "+e.Reusable).Selectable()
					ui.Text(c, "原生CLI目录（不参与清理） · "+e.NativeDirectory).Selectable()
				})
			}
		})
		AdvancedSettings(c, "位置与测量详情", &s.DetailsOpen, func() {
			for _, e := range s.Endpoints {
				c.Key(e.ID)
				ui.Text(c, e.Name+" · "+e.At).FontWeight(600)
				for _, f := range e.Files {
					c.Key(f.ID)
					ui.Column(c).Gap(SpaceMicro).Children(func() {
						ui.Text(c, f.Kind).FontWeight(500)
						ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Children(func() { ui.Text(c, f.Path).NoWrap().Selectable() })
						ui.Text(c, "逻辑大小 · "+f.Logical+"；已分配 · "+f.Allocated).Selectable()
						ui.Text(c, f.At+" "+f.Reason).Selectable()
					})
				}
			}
		})
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "storage/retention", "归档保留", "保存偏好不追清旧档。仅清理工作台副本；原生文件、共享附件、项目文件与主体记忆不在此范围。", func() {
		settingsCoreBool(c, "归档后清理", &s.ArchiveClean, o.PreferencePageOptions)
		settingsCoreSelect(c, "保留内容", &s.Retention, []string{"完整保留", "仅保留对话", "清空会话内容"}, o.PreferencePageOptions)
		settingsCoreBool(c, "清理被弃内容的独占附件", &s.Exclusive, o.PreferencePageOptions)
		settingsCoreBool(c, "恢复归档时重建历史", &s.Rebuild, o.PreferencePageOptions)
		ui.Text(c, "仅对话保留问答原问题、选项、答案、图片引用与顺序来源；清空仍保留归档入口及必要控制记录。附件归属未知则保留。")
		settingsCoreAction(c, "管理归档", settingsCoreIntent(o.PreferencePageOptions, "archive"))
		AdvancedSettings(c, "重建历史与来源", &s.HistoryOpen, func() {
			ui.Text(c, s.RebuildStatus).Role(ui.RoleStatus)
			ui.Text(c, s.RebuildSource).Selectable()
			ui.Text(c, s.RebuildGaps).Selectable()
			ui.Text(c, "重建不发送提示、不重放队列；缺失原件或已删除附件不能伪补。")
			ArchiveList(c, &s.ArchiveList, ArchiveListOptions{Label: "重建原记录", Rows: s.Archives, Height: 180, Menus: func(c *ui.Context, e ArchiveEntry, _ ui.Element) {
				settingsCoreAction(c, "阅读原记录", settingsWorkspaceCallback(o.ReadArchive, e.ID))
			}})
			settingsCoreAction(c, "显式重建历史", settingsCoreIntent(o.PreferencePageOptions, "rebuild-history"))
		})
	})
	settingsPreferenceGroup(c, o.PreferencePageOptions, "storage/cleanup", "立即清理", "直接按本次范围执行。不会删除正常会话；删除残留只补收尾，不重发原生删除。", func() {
		SettingRow(c, FieldOptions{Label: "清理范围", Stacked: o.Width < 640}, func() ui.Element {
			return StyleInput(c, ui.Select(c, &s.Scope.Range, []string{"已删除会话及残留", "已归档", "两者"}))
		})
		// Keep conditional fields mounted so native editing/undo survives range switches.
		ui.Column(c).Hidden(s.Scope.Range == "已删除会话及残留").Gap(SpaceControl).Children(func() {
			SettingRow(c, FieldOptions{Label: "项目", Help: "未指定会话时清理此项目全部归档。", Stacked: o.Width < 640}, func() ui.Element { return StyleInput(c, ui.TextInput(c, &s.Scope.Project)) })
			ui.Text(c, "指定会话由宿主提供的归档列表选择；当前选择：").FontSize(FontCaption)
			for _, id := range s.Scope.Sessions {
				ui.Text(c, id).Selectable()
			}
			settingsCoreAction(c, "选择指定归档", settingsCoreIntent(o.PreferencePageOptions, "choose-archives"))
		})
		StyleButton(c, ui.Button(c, "立即清理 / 重新执行"), ButtonStyle{Disabled: o.Cleanup == nil || s.State == Saving || s.State == SaveUnknown}).OnClick(func() {
			if x, ok := s.BeginCleanup(); ok {
				o.Cleanup(x)
			}
		})
		if s.Pending.Token.Request > 0 {
			p := s.Pending
			ui.Text(c, "原操作范围 · "+p.Scope.Range+" · "+p.Scope.Project+" · "+p.Scope.Retention).Selectable()
			attachmentRule := "保留独占附件"
			if p.Scope.ExclusiveAttachments {
				attachmentRule = "清理已证明独占的被弃附件"
			}
			ui.Text(c, attachmentRule)
			for _, id := range p.Scope.Sessions {
				ui.Text(c, id).Selectable()
			}
			ui.Text(c, s.Progress).Role(ui.RoleStatus)
			label := "当次清理已结算"
			switch s.State {
			case Saving:
				label = "清理进行中"
			case SaveFailed:
				label = "清理未全部完成"
			case SaveUnknown:
				label = "清理结果未知 · 核对原号"
			}
			ui.Text(c, label+" · "+s.Outcome).Role(ui.RoleStatus).Busy(s.State == Saving)
			LifecycleResults(c, "中心、节点分别结算；部分完成保留余项", s.Parts)
		}
		if s.State == SaveUnknown {
			settingsCoreAction(c, "核对原清理结果", settingsWorkspaceCallback(o.Check, s.Pending))
			if o.CanContinue && o.Continue != nil {
				settingsCoreAction(c, "已核查未接管 · 继续原号原范围", func() { s.State = Saving; o.Continue(s.Pending) })
			}
		}
	})
}

// StorageRead preserves source/window and refresh order independently of cleanup.
type StorageRead struct {
	Ref     PreferenceRef
	Request uint64
}

func (s *StorageSettingsState) BeginRead() StorageRead {
	s.readSerial++
	s.reading = true
	s.pendingRead = StorageRead{s.Ref, s.readSerial}
	return s.pendingRead
}
func (s *StorageSettingsState) ApplyRead(r StorageRead, endpoints []StorageEndpoint, at, err string) bool {
	if s.closed || !s.reading || r != s.pendingRead || r.Ref != s.Ref {
		return false
	}
	s.reading = false
	return s.Observe(r.Ref, endpoints, at, err)
}
