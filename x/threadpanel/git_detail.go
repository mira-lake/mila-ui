package threadpanel

import (
	"fmt"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

func renderGitCommitDetailScroll(state *GitState, commit GitCommit, now func() time.Time, locale string, o GitOptions, showEyebrow bool) {
	c := ui.Current()
	detailLabel := i18n.Live(c, "threadPanelGitCommitDetail")
	ui.ScrollView().Key("detail-scroll").TrackScroll(scrollState(&state.DetailScroll)).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, theme.SpaceGroup)).Children(func() {
			renderGitCommitHeader(commit, detailLabel, o.OnOpenCommitDiff, showEyebrow)
			renderGitCommitMeta(commit, now, locale, detailLabel)
			renderGitCommitFiles(state, commit, locale, o)
		})
	})
}

func renderGitCommitHeader(commit GitCommit, detailLabel prop.Text, onOpenDiff func(string), showEyebrow bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	subject := commitSubject(commit)
	ui.Column().Key("detail-header").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Padding(theme.SpaceControl, theme.SpaceGroup, theme.SpaceTight)).
		Children(func() {
			if showEyebrow {
				ui.Text(detailLabel).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.SingleLine(true))
			}
			ui.Text(subject).Style(
				s.FontSize(func() float32 { return tokens.Get().Typography.Subheading }),
				s.FontWeight(600),
				s.LineHeight(theme.LineHeightHeading),
				paintutil.PrimaryText(tokens),
				s.MinWidth(0),
			).Selectable()
			if onOpenDiff != nil && commit.SHA != "" {
				sha := commit.SHA
				bindPanelClick(button.Button(i18n.Live(c, "threadPanelGitOpenCommitDiff"), button.Options{
					Icon: icons.FileDiff,
					Style: button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
					},
				}).Key("open-commit-diff").Style(s.AlignSelf(s.Start)), func() {
					onOpenDiff(sha)
				})
			}
		})
}

func renderGitCommitMeta(commit GitCommit, now func() time.Time, locale string, detailLabel prop.Text) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	monoFont := func() string { return tokens.Get().Typography.MonoFont }

	authorLabel := panelTextFor(locale, "threadPanelGitAuthor", nil)
	dateLabel := panelTextFor(locale, "threadPanelGitDate", nil)
	shaLabel := panelTextFor(locale, "threadPanelGitSHA", nil)
	copySHALabel := i18n.Live(c, "threadPanelCopySHA")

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

	labelWidth := measureDescriptionLabelWidth(tok, []string{authorLabel, dateLabel, shaLabel})
	metaItems := []descriptions.DescriptionItem{
		{
			ID:         "author",
			Label:      prop.Str(authorLabel),
			Value:      prop.Str(author),
			SingleLine: true,
		},
		{
			ID:         "date",
			Label:      prop.Str(dateLabel),
			SingleLine: true,
			Content: func() {
				if commit.Timestamp.IsZero() {
					ui.Text("—").Style(paintutil.LabelSize(tokens), s.LineHeight(theme.LineHeightCompact), paintutil.MutedText(tokens))
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text(commit.Timestamp.Format("2006-01-02 15:04")).
						Style(paintutil.LabelSize(tokens), s.LineHeight(theme.LineHeightCompact), s.FontFeatures("tnum"), paintutil.PrimaryText(tokens)).Selectable()
					ui.Show(func() bool { return !now().IsZero() }, func() {
						timer.RelativeTime(
							func() time.Time { return commit.Timestamp },
							now,
							timer.RelativeTimeOptions{
								Label: prop.Str(dateLabel),
							},
						).Key("detail-time")
					})
				})
			},
		},
		{
			ID:         "sha",
			Label:      prop.Str(shaLabel),
			SingleLine: true,
			Content: func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
					shaText := ui.Text(displaySHA).Style(
						s.Font(monoFont),
						paintutil.LabelSize(tokens),
						s.LineHeight(theme.LineHeightCompact),
						s.FontFeatures("tnum"),
						paintutil.PrimaryText(tokens),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.Grow(1),
						s.MinWidth(0),
					).Selectable()
					if copySHA != "" {
						shaText.Tooltip(copySHA)
						gitCopyButton(copySHALabel, copySHA)
					} else {
						shaText.Style(paintutil.MutedText(tokens))
					}
				})
			},
		},
	}

	descriptions.Descriptions(metaItems, descriptions.Options{
		Label:      detailLabel,
		Compact:    true,
		LabelWidth: labelWidth,
	}).Key("detail-meta").Style(
		s.Padding(0, theme.SpaceGroup, theme.SpaceControl),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		seamBorderColor(tokens),
	)
}

func renderGitCommitFiles(state *GitState, commit GitCommit, locale string, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	filesLabel := i18n.Live(c, "threadPanelGitFiles")
	copyPathLabel := i18n.Live(c, "threadPanelCopyPath")

	var totalAdded, totalDeleted uint64
	var fileCountWidth float32
	hasFileCopy := false
	hasFilePreview := false
	for _, f := range commit.Files {
		totalAdded = saturatingAddUint64(totalAdded, f.Added)
		totalDeleted = saturatingAddUint64(totalDeleted, f.Deleted)
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(state, tok, f.Added, f.Deleted))
		if f.Path != "" {
			hasFileCopy = true
		}
		if f.OldText != "" || f.NewText != "" {
			hasFilePreview = true
		}
	}
	fileTrailingWidth := float32(0)
	if len(commit.Files) > 0 {
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(state, tok, totalAdded, totalDeleted))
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

	ui.Column().Key("detail-files").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Padding(theme.SpaceControl, theme.SpaceGroup, 0)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(filesLabel).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.MinWidth(0), s.SingleLine(true))
				if len(commit.Files) > 0 {
					ui.Text(strconv.Itoa(len(commit.Files))).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
				}
				ui.Spacer()
				if len(commit.Files) > 0 {
					stats := diffviewer.DiffStats(diffviewer.DiffCounts{
						Added:   totalAdded,
						Deleted: totalDeleted,
						Status:  diffviewer.StatsComplete,
					}, diffviewer.DiffStatsOptions{
						Variant:  diffviewer.StatsNumbers,
						Label:    filesLabel,
						OmitZero: true,
					}).Key("detail-total-stats")
					if headerStatsPadEnd > 0 {
						stats.Style(s.PaddingEnd(headerStatsPadEnd))
					}
				}
			})

			if len(commit.Files) == 0 {
				ui.Text("—").Style(paintutil.MutedCaption(tokens), s.Padding(theme.SpaceMicro, 0))
				return
			}

			commitSHA := commit.SHA
			onOpenFile := o.OnOpenCommitFile
			ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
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
					var actionsFn func()
					if filePath != "" || canPreview {
						actionsFn = func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
								if canPreview {
									tip := panelTextFor(locale, "threadPanelGitPreviewDiff", nil)
									glyph := icons.Eye()
									if previewOpen {
										tip = panelTextFor(locale, "threadPanelGitHidePreview", nil)
										glyph = icons.ChevronDown()
									}
									togglePreview := func() {
										defer state.Refresh()
										if previewOpen {
											state.previewSHA = ""
											state.previewFile = ""
										} else {
											state.previewSHA = commitSHA
											state.previewFile = filePath
										}
									}
									btn := bindPanelClick(button.IconButton(tip+": "+filePath, glyph, button.Style{
										Variant:  button.Quiet,
										Size:     button.Compact,
										Selected: prop.Flag(previewOpen),
									}).Key("preview-diff").Tooltip(tip).Expanded(previewOpen), togglePreview)
									if !previewOpen {
										btn.Style(paintutil.MutedText(tokens))
									}
								}
								if filePath != "" {
									gitCopyButton(copyPathLabel, filePath)
								}
							})
						}
					}

					ui.Column().Key(threadPanelSafeKey(fmt.Sprintf("file-%d-", i), filePath)).Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
						list.Row(list.Item{
							ID:      filePath,
							Title:   name,
							Context: dir,
							Leading: func() {
								icons.DrawFileType(filePath, theme.IconSmall, theme.Tint{})
							},
							Trailing: func() {
								diffviewer.DiffStats(diffviewer.DiffCounts{
									Added:   file.Added,
									Deleted: file.Deleted,
									Status:  diffviewer.StatsComplete,
								}, diffviewer.DiffStatsOptions{
									Variant:  diffviewer.StatsNumbers,
									Label:    prop.Str(filePath),
									OmitZero: true,
								}).Key("file-stats")
							},
							Actions: actionsFn,
						}, list.RowOptions{
							TrailingWidth:   fileTrailingWidth,
							ActionsWidth:    fileActionsWidth,
							RevealActions:   true,
							ActionsRevealed: prop.Flag(previewOpen),
							OnActivate:      activate,
						}).Key("row")

						if previewOpen {
							renderGitCommitFilePreview(state, commitSHA, file)
						}
					})
				}
			})
		})
}

func renderGitCommitFilePreview(state *GitState, commitSHA string, file GitCommitFile) {
	tokens := theme.TokensOf()
	syncGitPreviewDiff(state, commitSHA, file)
	ui.Column().Key("inline-preview").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Margin(theme.SpaceHairline, theme.SpaceInline, theme.SpaceTight, theme.SpaceInline),
		s.BorderWidth(theme.BorderWidthBase),
		seamBorderColor(tokens),
		paintutil.ControlRadius(tokens),
		s.Overflow(s.Clip),
	).Children(func() {
		diffviewer.DiffViewer(&state.previewDiff, diffviewer.Options{
			Title:            prop.Str(file.Path),
			Height:           gitPreviewDiffHeight,
			HideHeader:       true,
			HideStatus:       true,
			Frameless:        true,
			ShowScopeContext: true,
		}).Key("preview-viewer")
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
		panelchrome.SyncReadOnlyDiffBuffers(&state.previewDiff, file.Path, file.Language, file.OldText, file.NewText)
		state.previewKey = key
		state.previewSynced = true
	}
	state.previewDiff.Editable = false
	state.previewDiff.Layout = editor.DiffUnified
	state.previewDiff.FitContent = false
}
