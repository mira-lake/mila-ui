package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"slices"
	"strconv"
)

// ManagedFile contains only host-approved public content. Path is relative to
// the Skill root; absence, partial reads and unsupported reads remain explicit.
type ManagedFile struct {
	Path, Body, Language, Fact string
	Editable                   bool
}
type ManagedEnv struct {
	ID, Name, PublicValue string
	Public                bool
	Edit                  SecretEdit
}
type ManagedMCPConnection struct {
	ID           string
	Command, URL bool
}

type ManagedMCPDraft struct {
	Transport, Command, URL string
	Arguments               []string
	Env                     []ManagedEnv
}
type ManagedResourceDraft struct {
	Name, Body, Entry, Source, License string
	Files                              []ManagedFile
	MCP                                ManagedMCPDraft
}

func (d ManagedResourceDraft) Clone() ManagedResourceDraft {
	d.Files = slices.Clone(d.Files)
	d.MCP.Env = slices.Clone(d.MCP.Env)
	d.MCP.Arguments = slices.Clone(d.MCP.Arguments)
	return d
}

type ManagedResourceChange struct {
	Request ManagedRequest
	Draft   ManagedResourceDraft
}

// ManagedResourceEditorState is retained for this definition/window even while
// hidden. Do not reinitialize it on switching file tabs or display modes.
type ManagedResourceEditorState struct {
	Connections                   []ManagedMCPConnection
	secretEpoch                   uint64
	Operation                     ManagedOperation
	Kind                          ManagedKind
	Draft                         ManagedResourceDraft
	Stored, Synced, Loaded        string
	BodyFact                      string
	PublicBody, Writable, Preview bool
	File                          string
	bodyScroll                    ui.ScrollState
}

// Receive must be called on the original Window.Update. Confirmed saving clears
// only the matching new secret draft and resets native undo for that input.
func (s *ManagedResourceEditorState) Receive(r ManagedRequest, state SaveState, version uint64, detail string) bool {
	if !s.Operation.Receive(r, state, version, detail) {
		return false
	}
	if state == Confirmed && r.Operation == "save" && r.Draft == s.Operation.Revision {
		for i := range s.Draft.MCP.Env {
			s.Draft.MCP.Env[i].Edit = SecretEdit{}
		}
		s.secretEpoch++
	}
	return true
}

type ManagedResourceEditorOptions struct {
	Change func(ManagedResourceChange)
	Check  func(ManagedRequest)
	Cancel func()
}

func managedText(c *ui.Context, key, label string, value *string, body, readonly bool, edited func()) {
	c.Key(key)
	SettingRow(c, FieldOptions{Label: label, Stacked: true, FullWidth: body}, func() ui.Element {
		c.Key("input")
		var e ui.Element
		if body {
			e = StyleInput(c, ui.TextArea(c, value)).Height(240)
		} else {
			e = StyleInput(c, ui.TextInput(c, value))
		}
		return e.ReadOnly(readonly).OnChange(edited)
	})
}
func managedEditorActions(c *ui.Context, s *ManagedOperation, writable, readable bool, send func(string), check func(ManagedRequest), cancel func()) {
	SaveFeedback(c, s.State, s.Detail)
	ActionGroup(c).Children(func() {
		for _, a := range []struct{ op, label string }{{"save", "保存"}, {"reload", "重读"}, {"delete", "删除"}} {
			a := a
			managedButton(c, a.op, a.label, func() {
				if readable && (a.op == "reload" || writable) && !s.Busy() {
					send(a.op)
				}
			}, s.Busy() || !readable || (a.op != "reload" && !writable))
		}
		if s.State == SaveUnknown {
			managedButton(c, "check", "核对原请求", func() {
				if check != nil {
					check(s.Pending())
				}
			}, check == nil)
		}
		managedButton(c, "cancel", "取消", cancel, s.Busy())
	})
}
func ManagedResourceEditor(c *ui.Context, s *ManagedResourceEditorState, o ManagedResourceEditorOptions) {
	c.Key(s.Operation.Ref)
	ui.Column(c).Gap(SpaceSection).Children(func() {
		managedText(c, "name", "名称", &s.Draft.Name, false, !s.Writable, s.Operation.Edited)
		ui.Text(c, s.Draft.Source+" · "+s.Draft.License).Selectable().TextColor(c.Theme().TextMuted)
		ui.Text(c, "已存："+s.Stored+" · 同步："+s.Synced+" · 实际加载："+s.Loaded).Selectable()
		switch s.Kind {
		case ManagedRole:
			ui.Text(c, s.BodyFact).Selectable()
			if s.PublicBody {
				ui.Checkbox(c, &s.Preview, "阅读 Markdown")
				c.Key("role-editor")
				ui.Column(c).Hidden(s.Preview).Children(func() { managedText(c, "body", "公开正文", &s.Draft.Body, true, !s.Writable, s.Operation.Edited) })
				c.Key("role-preview")
				ui.Scroll(c).Height(280).TrackScroll(&s.bodyScroll).Hidden(!s.Preview).Children(func() { opts := ReadingMarkdown(); markdown.View(c, s.Draft.Body, &opts) })
			}
		case ManagedSkill:
			managedText(c, "entry", "入口相对路径", &s.Draft.Entry, false, !s.Writable, s.Operation.Edited)
			ActionGroup(c).Children(func() {
				for i := range s.Draft.Files {
					f := &s.Draft.Files[i]
					managedButton(c, f.Path, f.Path, func() { s.File = f.Path }, false)
				}
			})
			for i := range s.Draft.Files {
				f := &s.Draft.Files[i]
				c.Key(f.Path)
				ui.Column(c).Hidden(s.File != f.Path).Children(func() {
					ui.Text(c, f.Fact).Selectable()
					managedText(c, "file", "文件 · "+f.Path, &f.Body, true, !s.Writable || !f.Editable, s.Operation.Edited)
				})
			}
		case ManagedMCP:
			c.Key("transport")
			SettingRow(c, FieldOptions{Label: "连接类型", Stacked: true}, func() ui.Element {
				choices := make([]string, 0, len(s.Connections))
				for _, r := range s.Connections {
					choices = append(choices, r.ID)
				}
				return StyleInput(c, ui.Select(c, &s.Draft.MCP.Transport, choices)).Disabled(!s.Writable || len(choices) == 0).OnChange(s.Operation.Edited)
			})
			command, url := false, false
			for _, r := range s.Connections {
				if r.ID == s.Draft.MCP.Transport {
					command, url = r.Command, r.URL
				}
			}
			if !command && !url {
				ui.Text(c, "连接类型尚无对应能力："+s.Draft.MCP.Transport).Selectable()
			}
			c.Key("command-fields")
			ui.Column(c).Gap(SpaceSection).Hidden(!command).Children(func() {
				managedText(c, "command", "命令", &s.Draft.MCP.Command, false, !s.Writable, s.Operation.Edited)
				for i := range s.Draft.MCP.Arguments {
					c.Key(i)
					managedText(c, "argument-"+strconv.Itoa(i), "参数", &s.Draft.MCP.Arguments[i], false, !s.Writable, s.Operation.Edited)
				}
			})
			c.Key("url-fields")
			ui.Column(c).Hidden(!url).Children(func() { managedText(c, "url", "连接 URL", &s.Draft.MCP.URL, false, !s.Writable, s.Operation.Edited) })
			for i := range s.Draft.MCP.Env {
				e := &s.Draft.MCP.Env[i]
				c.Key(e.ID)
				ui.Column(c).Gap(SpaceInline).Children(func() {
					if e.Public {
						managedText(c, "public", e.Name, &e.PublicValue, false, !s.Writable, s.Operation.Edited)
					} else {
						SettingRow(c, FieldOptions{Label: e.Name, Help: "只写新值；留空保留已有值。", Stacked: true}, func() ui.Element {
							c.Key(s.secretEpoch)
							return StyleInput(c, ui.TextInput(c, &e.Edit.NewValue)).Password().ReadOnly(!s.Writable).OnChange(s.Operation.Edited)
						})
						ui.Checkbox(c, &e.Edit.Clear, "明确删除 · "+e.Name).Disabled(!s.Writable).OnChange(s.Operation.Edited)
					}
				})
			}
		}
		managedEditorActions(c, &s.Operation, s.Writable, o.Change != nil, func(op string) {
			if r, ok := s.Operation.Begin(op); ok {
				o.Change(ManagedResourceChange{r, s.Draft.Clone()})
			}
		}, o.Check, o.Cancel)
	})
}

// ManagedExtractionCandidate is public host-provided data, never a local file
// read. Selecting one is not extraction, import, saving, syncing or loading.
type ManagedExtractionCandidate struct {
	ID, Family, Machine, Path, Summary, Difference string
	Draft                                          ManagedResourceDraft
}
type ManagedExtractionState struct {
	Operation  ManagedOperation
	Candidates []ManagedExtractionCandidate
	Selected   string
	Open       bool
}
type ManagedExtractionChange struct {
	Request   ManagedRequest
	Candidate ManagedExtractionCandidate
	ReplaceID string
}
type ManagedExtractionOptions struct {
	SourceFact string
	// ReplaceID is the exact selected destination, never matched by display name.
	ReplaceID   string
	Destination *ManagedOperation
	Change      func(ManagedExtractionChange)
	Check       func(ManagedRequest)
}

func ManagedExtraction(c *ui.Context, s *ManagedExtractionState, o ManagedExtractionOptions) {
	active := &s.Operation
	if o.Destination != nil && o.Destination.Pending().Operation == "replace" {
		active = o.Destination
	}
	AdvancedSettings(c, "从 CLI 提取 / 导入替换", &s.Open, func() {
		ui.Text(c, o.SourceFact).Selectable()
		for _, candidate := range s.Candidates {
			r := candidate
			c.Key(r.ID)
			ui.Column(c).Gap(SpaceInline).Children(func() {
				ui.Radio(c, &s.Selected, r.ID, r.Family+" · "+r.Machine).Disabled(s.Operation.Busy())
				ui.Text(c, r.Path).Selectable()
				ui.Text(c, r.Summary).Selectable()
				ui.Text(c, r.Difference).Selectable()
			})
		}
		SaveFeedback(c, active.State, active.Detail)
		ActionGroup(c).Children(func() {
			for _, a := range []struct{ op, label string }{{"extract", "提取所选候选"}, {"import", "导入为新资源"}, {"replace", "替换指定资源"}} {
				a := a
				managedButton(c, a.op, a.label, func() {
					for _, r := range s.Candidates {
						if r.ID == s.Selected {
							guard := &s.Operation
							if a.op == "replace" {
								guard = o.Destination
							}
							if guard == nil {
								return
							}
							if req, ok := guard.Begin(a.op); ok {
								r.Draft = r.Draft.Clone()
								o.Change(ManagedExtractionChange{req, r, o.ReplaceID})
							}
							break
						}
					}
				}, o.Change == nil || active.Busy() || s.Selected == "" || (a.op == "replace" && (o.Destination == nil || o.ReplaceID == "" || o.Destination.Ref.ID != o.ReplaceID || o.Destination.Busy())))
			}
			if active.State == SaveUnknown {
				managedButton(c, "check", "核对原提取请求", func() {
					if o.Check != nil {
						o.Check(active.Pending())
					}
				}, o.Check == nil)
			}
		})
	})
}
