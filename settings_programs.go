package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
)

// ProgramIntent captures an original row, not the later selected program.
type ProgramIntent struct {
	Request ManagedRequest
	Value   string
	Picture *ui.Bitmap
}

// programBatchTarget freezes an original record before host callbacks can change
// the other displayed or selected row objects in the same batch.
type programBatchTarget struct {
	ref       ManagedRef
	version   uint64
	operation *ManagedOperation
}

type ProgramRow struct {
	Ref                                                                        ManagedRef
	Version                                                                    uint64
	Operation                                                                  *ManagedOperation
	Name, VersionText, Status, Path, Method, Checked, Running, History, Output string
	Installed, Missing, Supported, Managed, Favorite                           bool
	PathDraft                                                                  string
	OutputOpen                                                                 bool
	OutputScroll                                                               ui.ScrollState
}
type ProgramIconAsset struct {
	Ref               ManagedRef
	Version           uint64
	Operation         *ManagedOperation
	Name              string
	Bitmap, Candidate *ui.Bitmap
	Custom            bool
	Fact              string
}
type ProgramsState struct {
	Query, Selected string
	Preview         ImagePreview
	Icons           bool
	Rows            []*ProgramRow
	Assets          []*ProgramIconAsset
	List            ui.ListState
	NarrowList      ui.ListState
}
type ProgramsOptions struct {
	Width   float32
	Intent  func(ProgramIntent)
	Read    func(ManagedRequest)
	Cancel  func(ManagedRequest)
	Refresh func()
}

func programWritable(op *ManagedOperation, ref ManagedRef, version uint64) bool {
	return op != nil && op.Ref == ref && op.Version == version && !op.Busy()
}
func programSend(op *ManagedOperation, ref ManagedRef, version uint64, kind, value string, send func(ProgramIntent)) {
	if send == nil || !programWritable(op, ref, version) {
		return
	}
	if r, ok := op.Begin(kind); ok {
		send(ProgramIntent{Request: r, Value: value})
	}
}
func programRead(o ProgramsOptions, ref ManagedRef, version uint64, kind string) func() {
	if o.Read == nil {
		return nil
	}
	return func() { o.Read(ManagedRequest{Ref: ref, Version: version, Operation: kind}) }
}
func programFeedback(c *ui.Context, op *ManagedOperation, check func()) {
	if op == nil {
		return
	}
	if op.State != Unchanged || op.Detail != "" {
		SaveFeedback(c, op.State, op.Detail)
	}
	if op.State == SaveUnknown {
		settingsCoreAction(c, "核对原请求", check)
	}
}

// ProgramsSettings consumes host facts only. Reading a name never installs or switches.
func ProgramsSettings(c *ui.Context, s *ProgramsState, o ProgramsOptions) {
	QueryBar(c, func() {
		StyleInput(c, ui.TextInput(c, &s.Query)).Placeholder("搜索程序或图标")
		settingsCoreAction(c, "重新检测", o.Refresh)
		settingsCoreAction(c, "程序 / 全部图标素材", func() { s.Icons = !s.Icons })
	})
	c.Key("program-list")
	ui.Column(c).Hidden(s.Icons).Children(func() {
		rows := make([]*ProgramRow, 0, len(s.Rows))
		for _, r := range s.Rows {
			if containsFold(r.Name+" "+r.Path, s.Query) {
				rows = append(rows, r)
			}
		}
		if len(rows) == 0 {
			ui.Text(c, "没有匹配的程序")
		}
		cols := []ui.TableColumn{{ID: "program", Title: "程序", Width: 160}, {ID: "version", Title: "版本", Width: 140}, {ID: "status", Title: "维护状态", Width: 160}, {ID: "managed", Title: "管理", Width: 90}, {ID: "favorite", Title: "常用", Width: 90}, {ID: "actions", Title: "操作", Width: 190}}
		s.List.Key = func(i int) any { return rows[i].Ref }
		c.Key("wide-table")
		ui.Column(c).Hidden(o.Width < 640).Children(func() {
			ui.Table(c, &s.List, cols, len(rows), func(i, col int) {
				r := rows[i]
				disabled := o.Intent == nil || !r.Supported || !programWritable(r.Operation, r.Ref, r.Version)
				switch col {
				case 0:
					settingsCoreAction(c, r.Name, programRead(o, r.Ref, r.Version, "settings"))
				case 1:
					ui.Text(c, r.VersionText).Selectable()
				case 2:
					ui.Text(c, r.Status).Selectable()
				case 3:
					v := r.Managed
					ui.Switch(c, &v).Disabled(disabled).OnChange(func() { programSend(r.Operation, r.Ref, r.Version, "managed", boolText(v), o.Intent) })
				case 4:
					v := r.Favorite
					ui.Switch(c, &v).Disabled(disabled || !r.Managed || !r.Installed).OnChange(func() { programSend(r.Operation, r.Ref, r.Version, "favorite", boolText(v), o.Intent) })
				case 5:
					settingsCoreAction(c, "维护详情", func() { s.Selected = r.Ref.ID })
					settingsCoreAction(c, "检查更新", programRead(o, r.Ref, r.Version, "check-update"))
				}
			}).Height(240)

		})
		c.Key("narrow-list")
		ui.Column(c).Hidden(o.Width >= 640).Children(func() {
			ui.List(c, &s.NarrowList, len(rows)).Height(260).ItemKey(func(i int) any { return rows[i].Ref }).Rows(func(row ui.ListRow) {
				r := rows[row.Index]
				c := row.Context
				ui.Column(c).Gap(SpaceInline).Padding(SpaceControl).Children(func() {
					settingsCoreAction(c, r.Name, programRead(o, r.Ref, r.Version, "settings"))
					ui.Text(c, "版本："+r.VersionText+"\n维护状态："+r.Status).Selectable()
					ActionGroup(c).Children(func() {
						disabled := o.Intent == nil || !r.Supported || !programWritable(r.Operation, r.Ref, r.Version)
						managed := r.Managed
						favorite := r.Favorite
						ui.Checkbox(c, &managed, "管理").Disabled(disabled).OnChange(func() { programSend(r.Operation, r.Ref, r.Version, "managed", boolText(managed), o.Intent) })
						ui.Checkbox(c, &favorite, "常用").Disabled(disabled || !r.Managed || !r.Installed).OnChange(func() { programSend(r.Operation, r.Ref, r.Version, "favorite", boolText(favorite), o.Intent) })
						settingsCoreAction(c, "维护详情", func() { s.Selected = r.Ref.ID })
						settingsCoreAction(c, "检查更新", programRead(o, r.Ref, r.Version, "check-update"))
					})
				})
			})
		})

		for _, r := range s.Rows {
			c.Key(r.Ref)
			ui.Column(c).Hidden(s.Selected != r.Ref.ID).Children(func() {
				SettingsGroup(c, r.Name+" · 维护", r.Checked, func() {
					ui.Text(c, "完整版本："+r.VersionText+"\n路径："+r.Path+"\n安装方式："+r.Method+"\n运行位置："+r.Running).Selectable()
					managedText(c, "path", "指定路径", &r.PathDraft, false, false, func() {
						if r.Operation != nil {
							r.Operation.Edited()
						}
					})
					ActionGroup(c).Children(func() {
						for _, a := range []struct {
							k, l    string
							enabled bool
						}{{"save-path", "保存指定路径", r.Supported}, {"install", "安装", r.Missing}, {"repair", "修复", r.Installed}, {"update", "更新", r.Installed}} {
							a := a
							managedButton(c, a.k, a.l, func() { programSend(r.Operation, r.Ref, r.Version, a.k, r.PathDraft, o.Intent) }, o.Intent == nil || !a.enabled || !programWritable(r.Operation, r.Ref, r.Version))
						}
					})
					ui.Text(c, r.History).Selectable()
					ui.Checkbox(c, &r.OutputOpen, "维护输出")
					c.Key("output")
					ui.Column(c).Hidden(!r.OutputOpen).Children(func() { RawBlock(c, r.Output, &r.OutputScroll, 260) })
					programFeedback(c, r.Operation, programCheck(o, r.Operation))
				})
			})
		}
	})
	c.Key("icons")
	ui.Column(c).Hidden(!s.Icons).Children(func() {
		ui.Text(c, "统一图标素材 · PNG / JPG / WebP，最多5MB；宿主保透明比例，最长边128转PNG。")
		for _, r := range s.Assets {
			if !containsFold(r.Name, s.Query) {
				continue
			}
			c.Key(r.Ref)
			SettingsGroup(c, r.Name, r.Fact, func() {
				if r.Bitmap != nil {
					ui.Image(c, r.Bitmap).Width(64).Height(64)
				}
				if r.Candidate != nil {
					ui.Text(c, "上传候选")
					ui.Image(c, r.Candidate).Width(64).Height(64)
				}
				settingsCoreAction(c, "预览原图", func() {
					if r.Bitmap != nil {
						s.Preview.Open(MediaItem{Ref: MediaRef{Window: r.Ref.Window, Target: r.Ref.ID, Message: r.Ref.Source, Position: "icon"}, Name: r.Name, Picture: r.Bitmap, Availability: MediaReady, Metadata: r.Fact})
					}
				})
				settingsCoreAction(c, "选择上传候选", programRead(o, r.Ref, r.Version, "upload-candidate"))
				managedButton(c, "upload", "采用上传候选", func() {
					if o.Intent != nil && programWritable(r.Operation, r.Ref, r.Version) {
						if request, ok := r.Operation.Begin("upload-icon"); ok {
							o.Intent(ProgramIntent{Request: request, Picture: r.Candidate})
						}
					}
				}, o.Intent == nil || r.Candidate == nil || !programWritable(r.Operation, r.Ref, r.Version))
				managedButton(c, "restore", "恢复默认图标", func() { programSend(r.Operation, r.Ref, r.Version, "restore-icon", "", o.Intent) }, o.Intent == nil || !r.Custom || !programWritable(r.Operation, r.Ref, r.Version))
				programFeedback(c, r.Operation, programCheck(o, r.Operation))
			})
		}
	})
	ImagePreviewSurface(c, &s.Preview)
}
func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func containsFold(s, q string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(q)) }

func programCheck(o ProgramsOptions, op *ManagedOperation) func() {
	if o.Read == nil || op == nil {
		return nil
	}
	request := op.Pending()
	return func() { o.Read(request) }
}

func programCancel(o ProgramsOptions, op *ManagedOperation) func() {
	if o.Cancel == nil || op == nil || op.Pending().Request == 0 {
		return nil
	}
	r := op.Pending()
	return func() { o.Cancel(r) }
}
