package gallery

import (
	"embed"
	"fmt"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

//go:embed preview-assets
var browserPreviewFiles embed.FS

func liveBrowserPreview(page int) bool { return catalogEntry(page).LivePreview }

// retainsHiddenCatalogPreview reports whether a directory card mounts native
// widget state (editors, local scrollbars or open searchable popups) that must
// stay in the hidden tree across detail visits. Model-bound controls already
// persist on State.
func (s *State) retainsHiddenCatalogPreview(e CatalogEntry) bool {
	if !e.LivePreview {
		return false
	}
	if e.Index == 2 || e.ID == "slider-input" {
		return true
	}
	if !e.Legacy && (e.Doc == "docs/inputs.md" || e.Doc == "docs/textarea.md") {
		return true
	}
	if index := markdownReaderIndex(e.ID); index >= 0 {
		return s.MarkdownReaders.Previews[index] != nil
	}
	if index := diffViewerIndex(e.ID); index >= 0 {
		return s.DiffViewers.Previews[index] != nil
	}
	if index := codeEditorIndex(e.ID); index >= 0 {
		return s.CodeEditors.Previews[index] != nil
	}
	if index := codeBlockIndex(e.ID); index >= 0 {
		return s.CodeBlocks.Previews[index] != nil
	}
	if index := fileTreeIndex(e.ID); index >= 0 {
		return s.FileTrees.Previews[index] != nil
	}
	if e.ID == sessionStatusID || e.ID == contextPercentID || contextWindowIndex(e.ID) >= 0 || expandableCardIndex(e.ID) >= 0 || usageMeterIndex(e.ID) >= 0 || calendarIndex(e.ID) >= 0 || sidebarIndex(e.ID) >= 0 || tabsIndex(e.ID) >= 0 || stepperIndex(e.ID) >= 0 || workingIndex(e.ID) >= 0 {
		return true
	}
	if e.ID == "select-search" || e.ID == "select-multiple-search" || e.ID == "tag-editable" {
		return true
	}
	return false
}

// Only small primitives run in directory cards. Complex consumers are rendered
// once as explicit static excerpts; their original body runs on selection only.
func (s *State) browserPreview(c *ui.Context, e CatalogEntry) {
	b := &s.Browser
	if !e.LivePreview {
		if b.Images == nil || b.ImageDark != s.Dark {
			b.Images = make(map[int]ui.ImageSource)
			b.ImageDark = s.Dark
		}
		src := b.Images[e.Index]
		if src == nil {
			mode := "light"
			if s.Dark {
				mode = "dark"
			}
			data, err := browserPreviewFiles.ReadFile(fmt.Sprintf("preview-assets/%s-%02d.png", mode, e.Index))
			if err == nil {
				src, err = ui.DecodeImage(data)
				if err == nil {
					b.Images[e.Index] = src
				}
			}
		}
		if src != nil {
			ui.Image(c, src).FillWidth().Height(152)
		} else {
			ui.Text(c, galleryText(c.Locale(), "previewOpenExample")).FontSize(14).TextColor(c.Theme().TextMuted)
		}
		return
	}
	if index := treeTableIndex(e.ID); index >= 0 {
		renderTreeTable(c, index, s.TreeTables.demo(index, true, false), true)
		return
	}
	if e.ID == "table-sortable" {
		renderTable(c, s.Tables.demo(true), true)
		return
	}
	if index := sidebarIndex(e.ID); index >= 0 {
		renderSidebarForm(c, index, &s.Sidebar.Previews[index], true)
		return
	}
	if index := stepperIndex(e.ID); index >= 0 {
		renderStepper(c, index, &s.Steppers.Previews[index])
		return
	}
	if index := tabsIndex(e.ID); index >= 0 {
		renderTabs(c, index, &s.Tabs.Previews[index], true)
		return
	}
	if index := breadcrumbIndex(e.ID); index >= 0 {
		renderBreadcrumb(c, index, &s.Breadcrumbs.Previews[index])
		return
	}
	if index := segmentedIndex(e.ID); index >= 0 {
		renderSegmented(c, index, &s.Segmented.Previews[index])
		return
	}
	if index := radioCardIndex(e.ID); index >= 0 {
		s.renderRadioCards(c, index, &s.RadioCards.Previews[index], false)
		return
	}
	if index := tagIndex(e.ID); index >= 0 {
		renderTag(c, index, &s.Tags.Previews[index], true)
		return
	}
	if index := descriptionsIndex(e.ID); index >= 0 {
		renderDescriptions(c, index)
		return
	}
	if index := pieChartIndex(e.ID); index >= 0 {
		renderPieChart(c, index, &s.PieCharts.Previews[index], true)
		return
	}
	if index := barChartIndex(e.ID); index >= 0 {
		renderBarChart(c, index, &s.BarCharts.Previews[index], true)
		return
	}
	if index := areaChartIndex(e.ID); index >= 0 {
		renderAreaChart(c, index, &s.AreaCharts.Previews[index], true)
		return
	}
	if index := lineChartIndex(e.ID); index >= 0 {
		renderLineChart(c, index, &s.LineCharts.Previews[index], true)
		return
	}
	if index := workingIndex(e.ID); index >= 0 {
		if index == 10 || index == 12 {
			ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
				opts := mila.ParticleOrbOptions{Size: 72, Phase: mila.OrbResting}
				if index == 12 {
					mila.ParticleRing(c, opts)
				} else {
					mila.ParticleOrb(c, opts)
				}
			})
			return
		}
		renderWorkingBar(c, index, &s.WorkingBars.Previews[index])
		return
	}
	if e.ID == workingStateID {
		renderWorkingDefinitions(c)
		return
	}
	if index := contextWindowIndex(e.ID); index >= 0 {
		renderContextWindow(c, index, &s.ContextWindows.Previews[index])
		return
	}
	if e.ID == sessionStatusID {
		renderSessionStatus(c, &s.SessionStatuses.Preview)
		return
	}
	if e.ID == contextPercentID {
		renderContextPercent(c, &s.ContextPercents.Preview, "percent-preview")
		return
	}
	if index := expandableCardIndex(e.ID); index >= 0 {
		renderExpandableCard(c, index, &s.ExpandableCards.Previews[index])
		return
	}
	if index := usageMeterIndex(e.ID); index >= 0 {
		renderUsageMeter(c, index, &s.UsageMeters.Previews[index])
		return
	}
	if index := calendarIndex(e.ID); index >= 0 {
		renderCalendarForm(c, index, &s.Calendars.Previews[index])
		return
	}
	if index := gaugeIndex(e.ID); index >= 0 {
		renderGauge(c, index, &s.Gauges.Previews[index])
		return
	}
	if index := notificationIndex(e.ID); index >= 0 {
		s.renderNotification(c, index)
		return
	}
	if index := markdownReaderIndex(e.ID); index >= 0 {
		renderMarkdownReader(c, index, s.MarkdownReaders.form(index, true), s.Mode == "catalog")
		return
	}
	if index := diffViewerIndex(e.ID); index >= 0 {
		renderDiffViewer(c, index, s.DiffViewers.form(index, true))
		return
	}
	if index := codeEditorIndex(e.ID); index >= 0 {
		renderCodeEditor(c, index, s.CodeEditors.form(index, true))
		return
	}
	if index := codeBlockIndex(e.ID); index >= 0 {
		renderCodeBlock(c, index, s.CodeBlocks.form(index, true))
		return
	}
	if index := fileTreeIndex(e.ID); index >= 0 {
		renderFileTree(c, index, s.FileTrees.form(index, true))
		return
	}
	if index := badgeIndex(e.ID); index >= 0 {
		renderBadge(c, index, &s.Badges.Previews[index], true)
		return
	}
	if index := linkIndex(e.ID); index >= 0 {
		renderLink(c, index, &s.Links.Previews[index])
		return
	}
	if e.ID == holdMenuID {
		renderHoldMenu(c, &s.HoldMenus.Preview)
		return
	}
	if index := menuIndex(e.ID); index >= 0 {
		renderMenu(c, index, &s.Menus.Previews[index])
		return
	}
	if index := sliderIndex(e.ID); index >= 0 {
		renderSlider(c, index, &s.Sliders.Previews[index])
		return
	}
	if index := selectIndex(e.ID); index >= 0 {
		renderSelect(c, index, &s.Selects.Previews[index])
		return
	}
	if index := switchIndex(e.ID); index >= 0 {
		renderSwitch(c, index, &s.Switches.Previews[index], true)
		return
	}
	if index := checkboxIndex(e.ID); index >= 0 {
		s.checkboxPreview(c, index)
		return
	}
	if e.ID == "task-checklist" {
		mila.TaskChecklist(c, mila.TaskChecklistOptions{Title: galleryText(c.Locale(), "checklistPreviewTitle"), Items: []mila.TaskChecklistItem{
			{ID: "first", Title: galleryText(c.Locale(), "checklistTaskcopy"), State: mila.StatusDone},
			{ID: "second", Title: galleryText(c.Locale(), "checklistTaskspacing"), State: mila.StatusPending},
		}})
		return
	}
	if e.ID == "status-indicator" {
		mila.StatusIndicator(c, mila.StatusIndicatorOptions{State: mila.StatusDone, Label: galleryText(c.Locale(), "indicatorPreview")})
		return
	}
	if !e.Legacy && (e.Doc == "docs/inputs.md" || e.Doc == "docs/textarea.md") {
		s.inputPreview(c, e)
		return
	}
	if !e.Legacy && e.NavigationModule == "按钮" {
		s.buttonFamilyPreview(c, e.ID)
		return
	}
	ui.Column(c).FillWidth().Gap(14).Children(func() {
		switch e.Index {
		case 0:
			ui.Text(c, "Aa  清楚的层级").FontSize(22).FontWeight(600)
			ui.Row(c).Gap(8).Children(func() {
				for _, color := range []ui.Color{c.Theme().Text, mila.Colors(s.Dark).Secondary, mila.Colors(s.Dark).Brand, c.Theme().Accent} {
					ui.Box(c).Size(38, 26).Radius(6).Background(color)
				}
			})
			ui.Text(c, "标题 / 正文 / 辅助").FontSize(12).TextColor(c.Theme().TextMuted)
		case 1:
			mila.ActionGroup(c).Gap(8).Children(func() {
				action(c, "preview-primary", "主要动作", mila.ButtonStyle{Variant: mila.Primary}, func() { b.PreviewCount++ })
				action(c, "preview-secondary", "普通动作", mila.ButtonStyle{}, func() { b.PreviewCount++ })
			})
			ui.Text(c, fmt.Sprintf("已操作 %d 次", b.PreviewCount)).FontSize(12).TextColor(c.Theme().TextMuted)
		case 2:
			ui.Text(c, "项目名称").FontSize(12).TextColor(mila.Colors(s.Dark).Secondary)
			c.Key("preview-draft")
			mila.StyleInput(c, ui.TextInput(c, &b.PreviewDraft)).Label("预览项目名称").Placeholder("写下一个名字…").FillWidth()
		case 4:
			c.Key("preview-checkbox")
			ui.Checkbox(c, &b.PreviewChecked, "接收更新提醒")
			c.Key("preview-toggle")
			ui.Switch(c, &b.PreviewChecked).Label("更新提醒")
		case 6:
			ui.Text(c, "显示方式").FontSize(12).TextColor(c.Theme().TextMuted)
			c.Key("preview-segment")
			seg := ui.SegmentedBase(c, &b.PreviewSegment, 2)
			seg.Track.Gap(4).Children(func() {
				for i, label := range []string{"列表", "详情"} {
					mila.StyleChoice(c, seg.Segment(i), b.PreviewSegment == i).Label(label).Children(func() { ui.Text(c, label) })
				}
			})
		case 16:
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() { ui.Badge(c, "已观测"); ui.Badge(c, "数量未知") })
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() { ui.Text(c, "搜索").FontSize(12); mila.Kbd(c, "⌘ K") })
		case 17:
			ui.Row(c).FillWidth().Children(func() {
				ui.Text(c, "完成进度").FontSize(12)
				ui.Box(c).Grow(1)
				ui.Text(c, "64%").FontSize(12).TextColor(c.Theme().TextMuted)
			})
			ui.Progress(c, .64).FillWidth().Label("示例完成进度")

		}
	})
}
