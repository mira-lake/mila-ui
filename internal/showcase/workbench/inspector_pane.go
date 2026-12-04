package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func (s *State) renderInspectorSwitch(c *ui.Context, locale string, compact bool) {
	tok := theme.TokensOf(c)
	quiet := button.Style{Variant: button.Quiet, Size: button.Small}
	choices := []struct {
		pane  inspectorPane
		id    string
		label string
		icon  *ui.SVG
		count int
	}{
		{inspectorInfo, "info", wbText(locale, "详情", "Info"), icons.Info(), 0},
		{inspectorFiles, "files", wbText(locale, "文件", "Files"), icons.Folder(), 0},
		{inspectorDiff, "diff", wbText(locale, "变更", "Diff"), icons.Diff(), len(s.diffFiles)},
	}

	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		ui.RadioGroup(c, func() {
			for _, ch := range choices {
				item := ch
				c.Key("insp-tab:" + item.id)
				active := s.activeInspector == item.pane && !s.toolClosed
				activate := func() {
					s.activeInspector = item.pane
					s.toolClosed = false
					if compact {
						s.narrowPane = split.WorkbenchTool
					}
				}
				btn := button.StyleButton(c, ui.RadioBase(c, &s.activeInspector, item.pane), quiet).Label(item.label)
				if active {
					btn.Background(tok.Brand.Surface).TextColor(tok.Brand.Primary)
				}
				btn.OnChange(activate).OnClick(activate).Children(func() {
					ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, item.icon).Size(13, 13)
						ui.Text(c, item.label).FontSize(tok.Typography.Caption).SingleLine()
						if item.count > 0 {
							badge.Badge(c, badge.Options{
								Count: item.count,
								Tone:  badge.BadgeNeutral,
								Size:  badge.BadgeSmall,
							})
						}
					})
				})
			}
		}).Row().Gap(2).Label(wbText(locale, "检查面板视图", "Inspector Views"))

		c.Key("insp-collapse")
		button.IconButton(c, wbText(locale, "收起检查面板", "Toggle Inspector"), icons.PanelRight(), quiet).OnClick(func() {
			if compact {
				if s.narrowPane == split.WorkbenchTool {
					s.narrowPane = split.WorkbenchConversation
				} else {
					s.narrowPane = split.WorkbenchTool
				}
			} else {
				s.toolClosed = !s.toolClosed
			}
		})
	})
}

func (s *State) renderInspectorBody(c *ui.Context, host Host, locale string, reduced bool) {
	tok := theme.TokensOf(c)
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(tok.Surface.Canvas).Children(func() {
		switch s.activeInspector {
		case inspectorInfo:
			s.renderInspectorInfo(c, locale, reduced)
		case inspectorFiles:
			s.renderInspectorFiles(c, locale)
		default:
			s.renderInspectorDiff(c, host, locale, reduced)
		}
	})
}

func (s *State) renderInspectorInfo(c *ui.Context, locale string, reduced bool) {
	sess := s.activeSession()
	if sess == nil {
		return
	}
	var totalAdded, totalDeleted uint64
	for _, df := range s.diffFiles {
		totalAdded += df.Added
		totalDeleted += df.Deleted
	}

	c.Key("insp-info-scroll")
	ui.Scroll(c).Fill().TrackScroll(&s.infoScroll).Padding(10, 14, 20, 14).Gap(6).Children(func() {
		// Section 1: Session overview metadata.
		c.Key("info-sec-overview")
		card.ExpandableCard(c, &s.infoOverviewOpen, card.ExpandableCardOptions{
			Title: wbText(locale, "会话概览", "Session Overview"),
			Flat:  true,
		}, func() {
			items := []descriptions.DescriptionItem{
				{ID: "model", Label: wbText(locale, "模型", "Model"), Value: sess.ModelLabel, SingleLine: true},
				{ID: "node", Label: wbText(locale, "节点", "Node"), Value: sess.Node, SingleLine: true},
				{ID: "ctx", Label: wbText(locale, "上下文", "Context"), Value: fmt.Sprintf("%s (%dK / %dK)", sess.ContextPct, sess.TokensUsed/1000, sess.ContextWindow/1000), SingleLine: true},
				{
					ID:    "dir",
					Label: wbText(locale, "工作目录", "Directory"),
					Content: func() {
						descriptions.PathValue(c, sess.WorkDir, descriptions.PathValueOptions{})
					},
				},
				{
					ID:    "updated",
					Label: wbText(locale, "最近活跃", "Updated"),
					Content: func() {
						timer.RelativeTime(c, timer.RelativeTimeOptions{
							Time: s.anchorTime.Add(-sess.UpdatedAgo),
							Now:  s.anchorTime,
						})
					},
				},
			}
			if sess.Branch != "" {
				items = append([]descriptions.DescriptionItem{
					{ID: "branch", Label: wbText(locale, "分支", "Branch"), Value: sess.Branch, SingleLine: true},
				}, items...)
			}
			c.Key("info-descriptions")
			descriptions.Descriptions(c, descriptions.Options{
				Label:      wbText(locale, "会话元数据", "Session Metadata"),
				Items:      items,
				Compact:    true,
				LabelWidth: 76,
			})
		})

		// Section 2: Modified files jumping straight to Diff pane.
		c.Key("info-sec-changes")
		card.ExpandableCard(c, &s.infoChangesOpen, card.ExpandableCardOptions{
			Title: wbText(locale, "工作树变更", "Worktree Changes"),
			Flat:  true,
			Summary: func() {
				diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
					Added:   totalAdded,
					Deleted: totalDeleted,
					Status:  diffviewer.StatsComplete,
				})
			},
		}, func() {
			changeItems := make([]list.Item, 0, len(s.diffFiles))
			for _, df := range s.diffFiles {
				entry := df
				changeItems = append(changeItems, list.Item{
					ID:    entry.ID,
					Title: entry.Path,
					Icon:  icons.Diff(),
					Trailing: func(c *ui.Context) {
						ui.Row(c).Padding(0, 6, 0, 0).AlignItems(ui.Center).Children(func() {
							diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
								Added:   entry.Added,
								Deleted: entry.Deleted,
								Status:  diffviewer.StatsComplete,
							})
						})
					},
				})
			}
			c.Key("info-changes-list")
			list.List(c, &s.infoChangesList, changeItems, list.Options{
				Label:         wbText(locale, "修改文件列表", "Modified Files"),
				SelectedID:    s.activeDiffID,
				Flush:         true,
				TrailingWidth: 96,
				OnSelect:      func(id string) { s.openDiffFile(id) },
				OnActivate:    func(id string) { s.openDiffFile(id) },
			})
		})

		// Section 3: Subagent threads.
		c.Key("info-sec-workers")
		card.ExpandableCard(c, &s.infoWorkersOpen, card.ExpandableCardOptions{
			Title: wbText(locale, "协作子代理", "Subagent Threads"),
			Flat:  true,
			Summary: func() {
				tok := theme.TokensOf(c)
				ui.Text(c, fmt.Sprintf("%d", len(sess.Workers))).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			},
		}, func() {
			if len(sess.Workers) == 0 {
				tok := theme.TokensOf(c)
				ui.Text(c, wbText(locale, "当前会话未派发后台子代理。", "No active subagents.")).
					FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).Padding(4, 0)
				return
			}
			wkItems := make([]list.Item, 0, len(sess.Workers))
			for _, wk := range sess.Workers {
				entry := wk
				wkItems = append(wkItems, list.Item{
					ID:      entry.ID,
					Title:   entry.Name,
					Context: wbText(locale, entry.SummaryZh, entry.SummaryEn),
					Icon:    icons.Layers(),
					Trailing: func(c *ui.Context) {
						status.SessionStatusDot(c, status.SessionStatusOptions{
							Tone:         entry.Tone,
							QueuePaused:  entry.Paused,
							ReduceMotion: reduced,
						})
					},
				})
			}
			c.Key("info-workers-list")
			list.List(c, &s.infoWorkersList, wkItems, list.Options{
				Label:         wbText(locale, "子代理列表", "Subagent List"),
				Flush:         true,
				TrailingWidth: 28,
				OnActivate: func(_ string) {
					s.cardsClosed = false
				},
				OnSelect: func(_ string) {
					s.cardsClosed = false
				},
			})
		})
	})
}

func (s *State) renderInspectorFiles(c *ui.Context, locale string) {
	tok := theme.TokensOf(c)
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Padding(8, 10, 10, 10).Gap(6).Children(func() {
		ui.Text(c, wbText(locale, "双击文件在中间打开代码标签，或直接拖拽到输入框引用。",
			"Double-click to open in a center tab, or drag into the composer.")).
			FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).Padding(0, 4)

		c.Key("insp-file-tree")
		filetree.FileTree(c, &s.fileTreeState, filetree.Options{
			Label:             wbText(locale, "工作区文件树", "Workspace Files"),
			Search:            true,
			ReadOnly:          true,
			AllowExternalDrag: true,
			Activate: func(item filetree.Item, open bool) {
				if open {
					s.openFileTab(item.Ref.Path)
				}
			},
			Open: func(ref filetree.FileRef) {
				s.openFileTab(ref.Path)
			},
		}).FillWidth().Grow(1).MinHeight(0)
	})
}

func (s *State) renderInspectorDiff(c *ui.Context, host Host, locale string, reduced bool) {
	tok := theme.TokensOf(c)
	df := s.activeDiff()
	if df == nil {
		return
	}
	codeStyle := codeblock.CodeStyleAuto
	if host.CodeStyle != nil {
		codeStyle = host.CodeStyle()
	}

	df.State.OnGutterButton = func(rng editor.DiffLineRange) {
		r := rng
		df.PendingComment = &r
		df.InlineDraft = ""
	}
	df.State.RenderAnnotation = func(c *ui.Context, a editor.DiffAnnotation) {
		tok := theme.TokensOf(c)
		keyID, _ := a.Key.(string)
		found := df.AnnByID[keyID]
		if found == nil {
			return
		}
		annID := found.ID
		body := found.Body
		line := found.Line
		ui.Row(c).FillWidth().Padding(8, 10).Gap(8).AlignItems(ui.Center).
			Radius(tok.Radius.Control).Background(tok.Surface.Raised).Border(1, tok.Border.Base).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, fmt.Sprintf("%s · L%d", found.Author, line)).
					Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tok.Brand.Primary)
				ui.Text(c, body).FontSize(tok.Typography.Caption).TextColor(tok.Text.Primary).LineHeight(1.4)
			})
			c.Key("ann-send:" + annID)
			button.IconButton(c, wbText(locale, "发往输入框", "Send to Composer"), icons.Send(),
				button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}).
				Tooltip(wbText(locale, "将此条批注送入输入框", "Push comment into Composer")).
				OnClick(func() {
					s.pushReviewNoteToComposer(fmt.Sprintf("[Review %s:%d] %s", df.Path, line, body))
				})
			c.Key("ann-del:" + annID)
			button.IconButton(c, wbText(locale, "删除批注", "Remove comment"), icons.X(),
				button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}).
				OnClick(func() { s.removeAnnotation(df, annID) })
		})
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Padding(8, 10, 10, 10).Gap(8).Children(func() {
		// File switcher strip across modified files.
		ui.Row(c).FillWidth().Wrap().Gap(4).AlignItems(ui.Center).Children(func() {
			for _, f := range s.diffFiles {
				entry := f
				active := entry.ID == df.ID
				base := entry.Path
				if idx := strings.LastIndexByte(base, '/'); idx >= 0 {
					base = base[idx+1:]
				}
				style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
				if active {
					style.Variant = button.Neutral
				}
				c.Key("diff-pick:" + entry.ID)
				btn := button.StyleButton(c, ui.Button(c, ""), style).OnClick(func() {
					s.activeDiffID = entry.ID
				})
				btn.Children(func() {
					ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
						if entry.Viewed {
							ui.Icon(c, icons.Check()).Size(12, 12).TextColor(tok.Status.Success.Mark)
						}
						ui.Text(c, base).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).SingleLine()
						diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
							Added:   entry.Added,
							Deleted: entry.Deleted,
							Status:  diffviewer.StatsComplete,
						})
					})
				})
			}
		})

		// Inline pending comment composer when user clicks a gutter '+' button.
		if df.PendingComment != nil {
			rng := *df.PendingComment
			ui.Column(c).FillWidth().Padding(8, 10).Gap(6).
				Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(1, tok.Border.Base).Children(func() {
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf(wbText(locale, "添加行内批注 · %s L%d", "Add inline comment · %s L%d"), df.Path, rng.Start)).
						FontSize(tok.Typography.Micro).FontWeight(600).TextColor(tok.Text.Secondary).Grow(1).SingleLine()
					c.Key("ann-cancel:" + df.ID)
					button.IconButton(c, wbText(locale, "取消", "Cancel"), icons.X(),
						button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).
						OnClick(func() { df.PendingComment = nil })
				})
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					c.Key("ann-inline-input:" + df.ID)
					input.StyleInput(c, ui.TextInput(c, &df.InlineDraft)).Grow(1).MinWidth(0).Height(28).
						Placeholder(wbText(locale, "写下对该行的评审意见…", "Write a review comment for this line…")).
						OnSubmit(func() { s.commitInlineAnnotation(df) })
					c.Key("ann-inline-add:" + df.ID)
					button.Button(c, wbText(locale, "保存", "Add"), button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: reduced},
					}).OnClick(func() { s.commitInlineAnnotation(df) })
				})
			})
		}

		// Native DiffViewer (Controls: true natively manages Unified/Split layout switching).
		c.Key("insp-diff-viewer:" + df.ID)
		diffviewer.DiffViewer(c, df.State, diffviewer.Options{
			Title:    df.Path,
			Controls: true,
			CopyNew:  true,
			Style:    codeStyle,
			Actions: func(c *ui.Context) {
				viewedVariant := button.Quiet
				if df.Viewed {
					viewedVariant = button.Neutral
				}
				c.Key("diff-viewed-toggle:" + df.ID)
				button.Button(c, wbText(locale, "已阅", "Viewed"), button.Options{
					Icon:  icons.Check(),
					Style: button.Style{Variant: viewedVariant, Size: button.Small, ReduceMotion: reduced},
				}).OnClick(func() { df.Viewed = !df.Viewed })
			},
		}).FillWidth().Grow(1).MinHeight(0)

		// Bottom review feedback bar -> scoped per file and pushes to active session Composer.
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("diff-review-input:" + df.ID)
			input.StyleInput(c, ui.TextInput(c, &df.ReviewDraft)).Grow(1).MinWidth(0).Height(30).
				Label(wbText(locale, "代码评审意见", "Diff review note")).
				Placeholder(wbText(locale, "写一句代码评审意见发往输入框…", "Send a quick review note to Composer…")).
				OnSubmit(func() { s.sendDiffReviewBar(df) })
			c.Key("diff-send-review:" + df.ID)
			button.Button(c, wbText(locale, "送入输入框", "Send to Composer"), button.Options{
				Icon:  icons.Send(),
				Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: reduced},
			}).Shrink(0).OnClick(func() { s.sendDiffReviewBar(df) })
		})
	})
}

func (s *State) commitInlineAnnotation(df *diffFileEntry) {
	if df == nil || df.PendingComment == nil {
		return
	}
	body := strings.TrimSpace(df.InlineDraft)
	if body == "" {
		return
	}
	df.Annotations = append(df.Annotations, diffAnnotationEntry{
		ID:     fmt.Sprintf("ann-%d", s.nextAnnSeq),
		Side:   df.PendingComment.Side,
		Line:   df.PendingComment.Start,
		Author: "Review",
		Body:   body,
	})
	s.nextAnnSeq++
	df.PendingComment = nil
	df.InlineDraft = ""
	s.syncFileAnnotations(df)
}

func (s *State) removeAnnotation(df *diffFileEntry, id string) {
	next := make([]diffAnnotationEntry, 0, len(df.Annotations))
	for _, a := range df.Annotations {
		if a.ID != id {
			next = append(next, a)
		}
	}
	df.Annotations = next
	s.syncFileAnnotations(df)
}

func (s *State) sendDiffReviewBar(df *diffFileEntry) {
	if df == nil {
		return
	}
	note := strings.TrimSpace(df.ReviewDraft)
	if note == "" {
		if len(df.Annotations) > 0 {
			var lines []string
			for _, a := range df.Annotations {
				lines = append(lines, fmt.Sprintf("- %s:%d %s", df.Path, a.Line, a.Body))
			}
			s.pushReviewNoteToComposer(strings.Join(lines, "\n"))
			return
		}
		note = fmt.Sprintf("Please double-check edge cases in @%s", df.Path)
	} else {
		note = fmt.Sprintf("[Review @%s] %s", df.Path, note)
		df.ReviewDraft = ""
	}
	s.pushReviewNoteToComposer(note)
}

func (s *State) pushReviewNoteToComposer(snippet string) {
	sess := s.activeSession()
	if sess == nil {
		return
	}
	if sess.Composer == nil {
		sess.Composer = composer.NewState()
	}
	existing := sess.Composer.Text
	refs := sess.Composer.References()
	nextText := snippet
	if existing != "" {
		if strings.HasSuffix(existing, "\n") {
			nextText = existing + snippet
		} else {
			nextText = existing + "\n" + snippet
		}
	}
	sess.Composer.ReplaceDraftWithReferences(nextText, refs)
	// Ensure the target session tab is active so Composer is visible and focused.
	s.openSession(sess.ID)
	s.focusComposer = true
}
