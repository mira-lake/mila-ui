package threadpanel

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func renderGitCommitDetailScroll(c *ui.Context, state *GitState, commit GitCommit, now time.Time, o GitOptions, reduced, showEyebrow bool) {
	detailLabel := panelText(c, "threadPanelGitCommitDetail", nil)
	ui.Scroll(c.Key("detail-scroll")).TrackScroll(&state.DetailScroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(0, 0, theme.SpaceGroup).Children(func() {
			renderGitCommitHeader(c, commit, detailLabel, o.OnOpenCommitDiff, reduced, showEyebrow)
			renderGitCommitMeta(c, commit, now, detailLabel, reduced)
			renderGitCommitFiles(c, state, commit, o, reduced)
		})
	})
}

func renderGitCommitHeader(c *ui.Context, commit GitCommit, detailLabel string, onOpenDiff func(string), reduced, showEyebrow bool) {
	tok := theme.TokensOf(c)
	subject := commitSubject(commit)
	ui.Column(c.Key("detail-header")).FillWidth().MinWidth(0).
		Padding(theme.SpaceControl, theme.SpaceGroup, theme.SpaceTight).
		Gap(theme.SpaceMicro).Children(func() {
		if showEyebrow {
			ui.Text(c, detailLabel).FontSize(tok.Typography.Caption).FontWeight(600).
				TextColor(tok.Text.Muted).SingleLine()
		}
		ui.Text(c, subject).FontSize(tok.Typography.Subheading).FontWeight(600).
			LineHeight(theme.LineHeightHeading).TextColor(tok.Text.Primary).MinWidth(0).Selectable()
		if onOpenDiff != nil && commit.SHA != "" {
			sha := commit.SHA
			button.Button(c.Key("open-commit-diff"), panelText(c, "threadPanelGitOpenCommitDiff", nil), button.Options{
				Icon: icons.FileDiff(),
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
			}).AlignSelf(ui.Start).OnClick(func() {
				onOpenDiff(sha)
			})
		}
	})
}

func renderGitCommitMeta(c *ui.Context, commit GitCommit, now time.Time, detailLabel string, reduced bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	monoFont := tok.Typography.MonoFont
	labelSize := tok.Typography.Label
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted

	authorLabel := panelText(c, "threadPanelGitAuthor", nil)
	dateLabel := panelText(c, "threadPanelGitDate", nil)
	shaLabel := panelText(c, "threadPanelGitSHA", nil)
	copySHALabel := panelText(c, "threadPanelCopySHA", nil)

	author := commit.Author
	if author == "" {
		author = "—"
	}
	copySHA := commit.SHA
	if copySHA == "" {
		copySHA = commit.ShortSHA
	}
	displaySHA := copySHA
	if displaySHA == "" {
		displaySHA = "—"
	}

	labelWidth := measureDescriptionLabelWidth(c, tok, []string{authorLabel, dateLabel, shaLabel})
	metaItems := []descriptions.DescriptionItem{
		{
			ID:         "author",
			Label:      authorLabel,
			Value:      author,
			SingleLine: true,
		},
		{
			ID:         "date",
			Label:      dateLabel,
			SingleLine: true,
			Content: func() {
				if commit.Timestamp.IsZero() {
					ui.Text(c, "—").FontSize(labelSize).LineHeight(theme.LineHeightCompact).TextColor(mutedInk)
					return
				}
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, commit.Timestamp.Format("2006-01-02 15:04")).
						FontSize(labelSize).LineHeight(theme.LineHeightCompact).
						FontFeatures("tnum").TextColor(primaryInk).Selectable()
					if !now.IsZero() {
						timer.RelativeTime(c.Key("detail-time"), timer.RelativeTimeOptions{
							Time:  commit.Timestamp,
							Now:   now,
							Label: dateLabel,
						})
					}
				})
			},
		},
		{
			ID:         "sha",
			Label:      shaLabel,
			SingleLine: true,
			Content: func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
					shaText := ui.Text(c, displaySHA).Font(monoFont).FontSize(labelSize).
						LineHeight(theme.LineHeightCompact).FontFeatures("tnum").
						TextColor(primaryInk).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Selectable()
					if copySHA != "" {
						shaText.Tooltip(copySHA)
						gitCopyButton(c.Key("detail-copy-sha"), copySHALabel, copySHA, reduced)
					} else {
						shaText.TextColor(mutedInk)
					}
				})
			},
		},
	}

	descriptions.Descriptions(c.Key("detail-meta"), descriptions.Options{
		Label:      detailLabel,
		Compact:    true,
		LabelWidth: labelWidth,
		Items:      metaItems,
	}).Padding(0, theme.SpaceGroup, theme.SpaceControl).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam)
}

func renderGitCommitFiles(c *ui.Context, state *GitState, commit GitCommit, o GitOptions, reduced bool) {
	tok := theme.TokensOf(c)
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	palette := icons.NewFileTypePalette(tok, mutedInk)
	filesLabel := panelText(c, "threadPanelGitFiles", nil)
	copyPathLabel := panelText(c, "threadPanelCopyPath", nil)

	var totalAdded, totalDeleted uint64
	var fileCountWidth float32
	hasFileCopy := false
	hasFilePreview := false
	for _, f := range commit.Files {
		totalAdded = saturatingAddUint64(totalAdded, f.Added)
		totalDeleted = saturatingAddUint64(totalDeleted, f.Deleted)
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(c, tok, f.Added, f.Deleted))
		if f.Path != "" {
			hasFileCopy = true
		}
		if f.OldText != "" || f.NewText != "" {
			hasFilePreview = true
		}
	}
	fileTrailingWidth := float32(0)
	if len(commit.Files) > 0 {
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(c, tok, totalAdded, totalDeleted))
		fileTrailingWidth = 2*fileCountWidth + gitDiffStatsGap + 2
	}
	actionSlots := 0
	if hasFileCopy {
		actionSlots++
	}
	if hasFilePreview {
		actionSlots++
	}
	fileActionsWidth := float32(0)
	headerStatsPadEnd := float32(0)
	if actionSlots > 0 {
		fileActionsWidth = float32(actionSlots)*theme.ControlHeightCompact + float32(actionSlots-1)*theme.SpaceHairline
		headerStatsPadEnd = fileActionsWidth + theme.SpaceInline
	}

	ui.Column(c.Key("detail-files")).FillWidth().MinWidth(0).
		Padding(theme.SpaceControl, theme.SpaceGroup, 0).
		Gap(theme.SpaceMicro).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, filesLabel).FontSize(captionSize).FontWeight(600).
				TextColor(mutedInk).MinWidth(0).SingleLine()
			if len(commit.Files) > 0 {
				ui.Text(c, strconv.Itoa(len(commit.Files))).FontSize(captionSize).
					FontFeatures("tnum").TextColor(mutedInk).Shrink(0).SingleLine()
			}
			ui.Spacer(c)
			if len(commit.Files) > 0 {
				stats := diffviewer.DiffStats(c.Key("detail-total-stats"), diffviewer.DiffStatsOptions{
					Added:    totalAdded,
					Deleted:  totalDeleted,
					Status:   diffviewer.StatsComplete,
					Variant:  diffviewer.StatsNumbers,
					Label:    filesLabel,
					OmitZero: true,
				})
				if headerStatsPadEnd > 0 {
					stats.PaddingEnd(headerStatsPadEnd)
				}
			}
		})

		if len(commit.Files) == 0 {
			ui.Text(c, "—").FontSize(captionSize).TextColor(mutedInk).Padding(theme.SpaceMicro, 0)
			return
		}

		commitSHA := commit.SHA
		onOpenFile := o.OnOpenCommitFile
		ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
			for i, f := range commit.Files {
				file := f
				filePath := file.Path
				name, dir := pathcore.SplitDisplayPath(filePath)
				if name == "" {
					name = filePath
				}
				canPreview := file.OldText != "" || file.NewText != ""
				previewOpen := canPreview && state.previewSHA == commitSHA && state.previewFile == filePath

				var activate func()
				if onOpenFile != nil {
					activate = func() {
						onOpenFile(commitSHA, filePath)
					}
				}
				var actionsFn func(*ui.Context)
				if filePath != "" || canPreview {
					actionsFn = func(c *ui.Context) {
						ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
							if canPreview {
								tip := panelText(c, "threadPanelGitPreviewDiff", nil)
								glyph := icons.Eye()
								if previewOpen {
									tip = panelText(c, "threadPanelGitHidePreview", nil)
									glyph = icons.ChevronDown()
								}
								togglePreview := func() {
									if previewOpen {
										state.previewSHA = ""
										state.previewFile = ""
									} else {
										state.previewSHA = commitSHA
										state.previewFile = filePath
									}
								}
								btn := button.IconButton(c.Key("preview-diff"), tip+": "+filePath, glyph, button.Style{
									Variant:      button.Quiet,
									Size:         button.Compact,
									Selected:     previewOpen,
									ReduceMotion: reduced,
								}).Tooltip(tip).Expanded(previewOpen).OnClick(togglePreview).OnShortcut(0, ui.KeyEnter, togglePreview)
								if !previewOpen && !btn.Hovered() && !btn.FocusVisible() {
									btn.TextColor(mutedInk)
								}
							}
							if filePath != "" {
								gitCopyButton(c.Key("copy-path"), copyPathLabel, filePath, reduced)
							}
						})
					}
				}

				ui.Column(c.Key(threadPanelSafeKey(fmt.Sprintf("file-%d-", i), filePath))).FillWidth().MinWidth(0).Children(func() {
					list.Row(c.Key("row"), list.Item{
						ID:      filePath,
						Title:   name,
						Context: dir,
						Leading: func(c *ui.Context) {
							palette.DrawFile(c, filePath, theme.IconSmall, theme.Tint{})
						},
						Trailing: func(c *ui.Context) {
							diffviewer.DiffStats(c.Key("file-stats"), diffviewer.DiffStatsOptions{
								Added:    file.Added,
								Deleted:  file.Deleted,
								Status:   diffviewer.StatsComplete,
								Variant:  diffviewer.StatsNumbers,
								Label:    filePath,
								OmitZero: true,
							})
						},
						Actions: actionsFn,
					}, list.RowOptions{
						TrailingWidth:   fileTrailingWidth,
						ActionsWidth:    fileActionsWidth,
						RevealActions:   true,
						ActionsRevealed: previewOpen,
						OnActivate:      activate,
					})

					if previewOpen {
						renderGitCommitFilePreview(c, state, commitSHA, file)
					}
				})
			}
		})
	})
}

func renderGitCommitFilePreview(c *ui.Context, state *GitState, commitSHA string, file GitCommitFile) {
	tok := theme.TokensOf(c)
	syncGitPreviewDiff(state, commitSHA, file)
	ui.Column(c.Key("inline-preview")).FillWidth().MinWidth(0).
		Margin(theme.SpaceHairline, theme.SpaceInline, theme.SpaceTight, theme.SpaceInline).
		Border(theme.BorderWidthBase, seamColor(tok)).Radius(tok.Radius.Control).Clip().Children(func() {
		diffviewer.DiffViewer(c.Key("preview-viewer"), &state.previewDiff, diffviewer.Options{
			Title:            file.Path,
			Height:           gitPreviewDiffHeight,
			HideHeader:       true,
			HideStatus:       true,
			Frameless:        true,
			ShowScopeContext: true,
		})
	})
}

func syncGitPreviewDiff(state *GitState, sha string, file GitCommitFile) {
	key := gitPreviewKey{
		sha:      sha,
		path:     file.Path,
		oldText:  file.OldText,
		newText:  file.NewText,
		language: file.Language,
	}
	if !state.previewSynced || state.previewKey != key {
		syncReadOnlyDiffBuffers(&state.previewDiff, file.Path, file.Language, file.OldText, file.NewText)
		state.previewKey = key
		state.previewSynced = true
	}
	state.previewDiff.Editable = false
	state.previewDiff.Layout = editor.DiffUnified
	state.previewDiff.FitContent = false
}
