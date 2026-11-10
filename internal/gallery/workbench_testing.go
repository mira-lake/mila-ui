package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"path"
)

func (d *WorkbenchScenesDemo) testControls(c *ui.Context) {
	ui.Collapsible(c, "合成场景测试", &d.TestControls, func() {
		ui.Scroll(c).Height(140).FillWidth().Children(func() {
			ui.Column(c).Gap(mila.SpaceControl).Children(func() {
				mila.QueryBar(c, func() {
					for _, v := range []string{"W1", "W2", "W3", "W4", "W5", "W6", "W7", "W8"} {
						action(c, "wb-scene-"+v, v, mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}, func() {
							d.Scenario = v
							d.Home = v == "W1"
							d.Expanded = false
							switch v {
							case "W1":
								d.ToolClosed = true
								d.Pane = mila.WorkbenchConversation
							case "W2":
								d.openTool("attachments")
							case "W3":
								d.openTool("request")
							case "W4":
								d.ToolClosed = true
								d.Pane = mila.WorkbenchConversation
							case "W5":
								d.openTool("context")
							case "W6":
								d.openTool("tasks")
							case "W7":
								d.openTool("files")
							case "W8":
								d.openTool("statistics")
							}
						})
					}
				})
				s := d.Sessions[d.Current]
				mila.QueryBar(c, func() {
					action(c, "wb-append", "追加合成正文", mila.ButtonStyle{Size: mila.Small}, func() { s.History.Flow.appendBody(s.History.Flow.Flows[0]) })
					ui.Checkbox(c, &d.Reading.ReduceMotion, "减少动画")
					action(c, "wb-history-reply", "原历史读取回包", mila.ButtonStyle{Size: mila.Small}, func() {
						q := s.History.Pending
						d.publish(func() {
							window := s.History.State.Window
							if q.Kind == mila.HistoryLatest {
								window.Latest = true
								window.After = ""
							}
							s.History.State.Accept(q, mila.HistoryResult{Window: window, ResultAnchor: q.Anchor}, "")
						})
					})
					action(c, "wb-switch", "甲 / 乙", mila.ButtonStyle{Size: mila.Small}, func() { d.selectSession(1 - d.Current) })
					action(c, "wb-file-success", "原文件保存成功", mila.ButtonStyle{Size: mila.Small}, func() {
						q := s.Files.Pending
						d.publish(func() {
							for _, doc := range s.Files.Workspace.Items {
								doc.ApplySave(q, mila.FileSaveReply{State: mila.Confirmed, Version: "saved-2"})
							}
						})
					})
					action(c, "wb-file-unknown", "原文件结果未知", mila.ButtonStyle{Size: mila.Small}, func() {
						q := s.Files.Pending
						d.publish(func() {
							for _, doc := range s.Files.Workspace.Items {
								doc.ApplySave(q, mila.FileSaveReply{State: mila.SaveUnknown})
							}
						})
					})
					action(c, "wb-original-reply", "原请求回执", mila.ButtonStyle{Size: mila.Small}, func() {
						r := s.Requests
						q := r.Answer
						d.publish(func() {
							r.Question.State.Accept(q, mila.QuestionResult{Status: mila.QuestionResolved, Answers: q.Values})
							for i, a := range r.Approvals {
								snap := r.Decisions[i]
								a.Accept(snap, mila.ApprovalResult{Status: mila.ApprovalResolved, HasDecision: true, Decision: snap.Decision, Scope: snap.Scope})
							}
							for i, f := range r.Forms {
								f.Accept(r.Responses[i], mila.ElicitationResult{Status: mila.ElicitationDone})
							}
						})
					})
					action(c, "wb-export-result", "导出完整结束证据", mila.ButtonStyle{Size: mila.Small}, func() { q := s.Export.Sent; d.publish(func() { s.Export.reply("complete", q) }) })
				})
				ui.Text(c, "场景 "+d.Scenario+" · 主输入新设计、订阅新设计、专用代码审查后置").FontSize(mila.FontCaption)
			})
		})
	})
}
func (d *WorkbenchScenesDemo) fileTree(c *ui.Context, s *workbenchSession) {
	ui.Collapsible(c, "工作目录", &s.TreeOpen, func() {
		mila.FileTree(c, s.Files.Tree, mila.FileTreeOptions{Read: func(q mila.FileTreeRead) {
			// Resolve the original directory once at the read action. A later
			// session switch must not change this reply's full child path.
			var directory string
			var find func([]*mila.FileNode)
			find = func(nodes []*mila.FileNode) {
				for _, n := range nodes {
					if n.ID == q.Node && n.Directory {
						directory = n.Path
						return
					}
					find(n.Children)
				}
			}
			find(s.Files.Tree.Nodes)
			if directory == "" {
				return
			}
			childPath := path.Join(directory, "说明.md")
			d.publish(func() {
				s.Files.Tree.Apply(q, []*mila.FileNode{{ID: q.Node + "/readme", Name: "说明.md", Path: childPath}}, "")
			})
		}, Open: func(ref mila.FileRef) { s.Files.Workspace.Open(ref) }})
	})
}
