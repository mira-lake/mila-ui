package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
)

// ManagedResourceDemo retains all three editors and their native input subtrees.
type ManagedResourceDemo struct {
	Composed, Active, TestOpen bool
	Update                     func(func())
	Selected                   map[mila.ManagedKind]string
	Failed, Loading, Unknown   bool
	List                       mila.ManagedResourceListState
	Editors                    []*mila.ManagedResourceEditorState
	Scroll                     ui.ScrollState
	Extract                    mila.ManagedExtractionState
	Pending                    []mila.ManagedResourceChange
	Extraction                 []mila.ManagedExtractionChange
	Page                       int
	Intent                     string
}

func NewManagedResourceDemo() *ManagedResourceDemo {
	d := &ManagedResourceDemo{List: mila.ManagedResourceListState{Kind: mila.ManagedRole}, Page: 1, Selected: map[mila.ManagedKind]string{mila.ManagedRole: "resource-0", mila.ManagedSkill: "resource-1", mila.ManagedMCP: "resource-2"}}
	for i, k := range []mila.ManagedKind{mila.ManagedRole, mila.ManagedSkill, mila.ManagedMCP} {
		s := &mila.ManagedResourceEditorState{Kind: k, Operation: mila.ManagedOperation{Ref: mila.ManagedRef{ID: fmt.Sprintf("resource-%d", i), Source: "synthetic-managed", Window: "resource-demo"}, Version: 4}, Writable: true, PublicBody: true, BodyFact: "完整公开合成正文", Stored: "版本 4", Synced: "未同步", Loaded: "未知"}
		s.Draft = mila.ManagedResourceDraft{Name: "合成资源", Source: "合成来源 · 不读取真实 CLI", License: "合成许可事实", Body: "# 公共角色\n\n" + strings.Repeat("保持准确来源与原对象。\n\n", 30) + "正文尾：合成 END", Entry: "SKILL.md", Files: []mila.ManagedFile{{Path: "SKILL.md", Body: "# 合成技能\n\n按需阅读 references/guide.md。", Fact: "完整公开 · 合成", Editable: true}, {Path: "references/guide.md", Body: strings.Repeat("合成多文件说明。\n", 40) + "文件尾 END", Fact: "完整公开 · 合成", Editable: true}}, MCP: mila.ManagedMCPDraft{Transport: "stdio", Command: "synthetic-command", Arguments: []string{"--read-only", "--example"}, URL: "https://example.invalid/mcp", Env: []mila.ManagedEnv{{ID: "public", Name: "MODE", Public: true, PublicValue: "synthetic"}, {ID: "secret", Name: "DEMO_TOKEN"}}}}
		s.Connections = []mila.ManagedMCPConnection{{ID: "stdio", Command: true}, {ID: "http", URL: true}}
		s.File = "SKILL.md"
		d.Editors = append(d.Editors, s)
	}
	for i := 0; i < 12; i++ {
		s := *d.Editors[1]
		s.Operation = mila.ManagedOperation{Ref: mila.ManagedRef{ID: fmt.Sprintf("skill-extra-%d", i), Source: "synthetic-managed", Window: "resource-demo"}, Version: 4}
		s.Draft = s.Draft.Clone()
		d.Editors = append(d.Editors, &s)
	}

	d.Extract = mila.ManagedExtractionState{Operation: mila.ManagedOperation{Ref: mila.ManagedRef{ID: "synthetic-extraction", Source: "synthetic-cli", Window: "resource-demo"}}, Candidates: []mila.ManagedExtractionCandidate{{ID: "candidate-a", Family: "Codex（合成）", Machine: "合成机器", Path: "synthetic/skills/example/SKILL.md", Summary: "合成配置摘要：1 个公开技能", Difference: "与选定资源比较：正文不同；不含认证和记忆", Draft: d.Editors[1].Draft.Clone()}}, Selected: "candidate-a"}
	return d
}
func (d *ManagedResourceDemo) View(c *ui.Context) {
	mila.SettingsPage(c, true, &d.Scroll, func() { d.content(c) })
}

func (d *ManagedResourceDemo) content(c *ui.Context) {
	if !d.Composed {
		ui.Text(c, "受管资源库").FontSize(mila.FontTitle).FontWeight(600)
	}
	rows := []mila.ManagedResourceRow{}
	for _, s := range d.Editors {
		if s.Kind == d.List.Kind && strings.Contains(s.Draft.Name, d.List.Query) {
			rows = append(rows, mila.ManagedResourceRow{Operation: &s.Operation, Ref: s.Operation.Ref, Version: s.Operation.Version, Kind: s.Kind, Name: s.Draft.Name, SourceText: s.Draft.Source, Users: "合成主控、合成审查（全范围）", Availability: "可编辑"})
		}
	}
	total := len(rows)
	start := min(max(0, d.Page-1)*5, total)
	end := min(start+5, total)
	rows = rows[start:end]
	mila.ManagedResourceList(c, &d.List, mila.ManagedResourceListOptions{Rows: rows, Status: mila.CollectionStatus{Loading: d.Loading, Unknown: d.Unknown, Error: func() string {
		if d.Failed {
			return "合成读取失败"
		}
		return ""
	}()}, QueryChanged: func(k mila.ManagedKind, q string) { d.Page = 1 }, Counts: map[mila.ManagedKind]int{mila.ManagedRole: 1, mila.ManagedSkill: 13, mila.ManagedMCP: 1}, Page: mila.PageOptions{Page: d.Page, PageSize: 5, Loaded: len(rows), Total: total, HasMore: end < total, Previous: func() { d.Page-- }, Next: func() { d.Page++ }}, New: func() { d.Intent = "新建意图" }, Reload: func() { d.Intent = "刷新意图" }, Extract: func() { d.Extract.Open = true }, Open: func(r mila.ManagedResourceRow) { d.Intent = "编辑 " + r.Ref.ID; d.Selected[r.Kind] = r.Ref.ID }, Remove: func(r mila.ManagedResourceRow) {
		for _, s := range d.Editors {
			if s.Operation.Ref == r.Ref {
				if req, ok := s.Operation.Begin("delete"); ok {
					d.Pending = append(d.Pending, mila.ManagedResourceChange{Request: req, Draft: s.Draft.Clone()})
				}
			}
		}
	}})
	for _, s := range d.Editors {
		c.Key(s.Operation.Ref)
		ui.Column(c).Hidden(s.Kind != d.List.Kind || s.Operation.Ref.ID != d.Selected[s.Kind]).Gap(mila.SpaceSection).Children(func() {
			mila.ManagedResourceEditor(c, s, mila.ManagedResourceEditorOptions{Change: func(x mila.ManagedResourceChange) {
				if d.Composed && !d.Active {
					return
				}
				d.Pending = append(d.Pending, x)
				d.Intent = x.Request.Operation
			}, Check: func(r mila.ManagedRequest) { d.Intent = "核对原请求" }, Cancel: func() { d.Intent = "取消意图；由宿主负责离开保护" }})
		})
	}
	mila.ManagedExtraction(c, &d.Extract, mila.ManagedExtractionOptions{SourceFact: "全部为合成候选；提取不代表保存、同步或加载。", ReplaceID: "resource-1", Destination: &d.Editors[1].Operation, Change: func(x mila.ManagedExtractionChange) {
		d.Extraction = append(d.Extraction, x)
		d.Intent = x.Request.Operation
	}, Check: func(r mila.ManagedRequest) { d.Intent = "核对原提取请求" }})
	tools := func() {
		mila.ActionGroup(c).Children(func() {
			for _, item := range []struct {
				label string
				state mila.SaveState
			}{{"合成确认", mila.Confirmed}, {"合成失败", mila.SaveFailed}, {"合成未知", mila.SaveUnknown}} {
				v := item
				action(c, v.label, v.label, mila.ButtonStyle{Size: mila.Small}, func() {
					pending := append([]mila.ManagedResourceChange(nil), d.Pending...)
					extraction := append([]mila.ManagedExtractionChange(nil), d.Extraction...)
					apply := func() {
						if len(pending) > 0 {
							x := pending[len(pending)-1]
							for _, s := range d.Editors {
								if s.Operation.Ref == x.Request.Ref {
									if s.Receive(x.Request, v.state, x.Request.Version+1, "合成回包；实际加载未知") && v.state == mila.Confirmed {
										s.Stored = fmt.Sprintf("合成版本 %d", s.Operation.Version)
									}
								}
							}
						}
						if len(extraction) > 0 {
							x := extraction[len(extraction)-1]
							if x.Request.Ref == d.Editors[1].Operation.Ref {
								d.Editors[1].Receive(x.Request, v.state, x.Request.Version+1, "合成替换回包")
							} else {
								d.Extract.Operation.Receive(x.Request, v.state, 1, "仅合成回包")
							}
						}

					}
					if d.Update != nil {
						d.Update(apply)
					} else {
						apply()
					}
				})
			}
		})
		mila.ActionGroup(c).Children(func() {
			ui.Checkbox(c, &d.Failed, "合成读取失败（保旧）")
			ui.Checkbox(c, &d.Loading, "合成加载中")
			ui.Checkbox(c, &d.Unknown, "合成未知目录")
		})
		ui.Text(c, d.Intent).Selectable()
	}
	if d.Composed {
		mila.AdvancedSettings(c, "演示与回执测试", &d.TestOpen, tools)
	} else {
		tools()
	}
}
