package approval

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	fileListRowHeight      float32 = 28
	fileListMaxVisibleRows float32 = 5.5
	fileListChromeHeight   float32 = 10
	fileDiffMinHeight      float32 = 96
	fileDiffMaxHeight      float32 = 280
	fileCodeMaxHeight      float32 = 280
	fileViewModeDiff               = "diff"
	fileViewModeRaw                = "raw"
)

func fileItemID(index int) string {
	return "file-" + strconv.Itoa(index)
}

func parseFileItemID(id string, count int) (int, bool) {
	raw, ok := strings.CutPrefix(id, "file-")
	if !ok {
		return 0, false
	}
	idx, err := strconv.Atoi(raw)
	if err != nil || idx < 0 || idx >= count {
		return 0, false
	}
	return idx, true
}

func hasUsablePatch(p *editor.FilePatch) bool {
	return p != nil && !p.Binary && (len(p.Hunks) > 0 ||
		(p.OldName != "" && p.NewName != "" && p.OldName != p.NewName) ||
		(p.OldMode != "" && p.NewMode != "" && p.OldMode != p.NewMode))
}

func estimatePatchHeight(p *editor.FilePatch) float32 {
	if p == nil {
		return fileDiffMinHeight
	}
	lines := 0
	for _, h := range p.Hunks {
		lines += 1 + len(h.Lines)
	}
	return min(fileDiffMaxHeight, max(fileDiffMinHeight, float32(lines)*20+24))
}

func fileLanguageName(name string) string {
	if name == "" {
		return ""
	}
	if lang := editor.LanguageFor(name); lang != nil {
		return lang.Name
	}
	return ""
}

func fileRowContext(index int, f File) string {
	parts := make([]string, 0, 3)
	parts = append(parts, "#"+strconv.Itoa(index+1))
	if f.Kind != "" {
		parts = append(parts, f.Kind)
	}
	if sizeText := formatBytes(f.Bytes); sizeText != "" {
		parts = append(parts, sizeText)
	}
	return strings.Join(parts, " · ")
}

func mountFilesSection(c *ui.Context, st *State, files []File, style codeblock.CodeStyle, tokens ui.Reader[*theme.Tokens], failed func() bool, headerNavigation bool) {
	if st.wrap == nil {
		st.wrap = ui.NewSignal(true)
		st.mode = ui.NewSignal(fileViewModeDiff)
	}
	ui.Column().Key("approval-files").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		if len(files) > 1 {
			mountFileListSelector(c, st, files, tokens)
		}
		mount.KeyedInt(func() int { return st.File() }, func(idx int) {
			file := files[idx]
			if headerNavigation || file.Name == "" {
				file.Navigation = nil
			}
			mountFileDetail(c, st, file, idx, len(files), style, tokens, failed)
		})
	})
}

func fileListItem(i int, f File, tokens ui.Reader[*theme.Tokens]) list.Item {
	title := f.Name
	if title == "" {
		title = "#" + strconv.Itoa(i+1)
	}
	item := list.Item{
		ID: fileItemID(i), Title: title, Context: fileRowContext(i, f),
		Leading: func() {
			if f.Name != "" {
				icons.DrawFileType(f.Name, theme.IconSmall, theme.Tint{})
				return
			}
			glyph := icons.FileText()
			if f.Patch != nil {
				glyph = icons.FileDiff()
			}
			ui.Icon(glyph).AccessHidden(true).Style(s.Size(theme.IconSmall), s.NoShrink(true), paintutil.MutedText(tokens))
		},
	}
	if f.Added > 0 || f.Deleted > 0 {
		item.Trailing = func() { fileStats(f) }
	}
	return item
}

func fileStats(f File) {
	counts := diffviewer.DiffCounts{
		Added: uint64(max(0, f.Added)), Deleted: uint64(max(0, f.Deleted)), Status: diffviewer.StatsComplete,
	}
	diffviewer.DiffStats(counts, diffviewer.DiffStatsOptions{
		Variant: diffviewer.StatsNumbers, OmitZero: true,
	}).Style(s.NoShrink(true))
}

func fileCaption(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Of(paintutil.MutedCaption(tokens), s.Font(func() string { return tokens.Get().Typography.MonoFont }),
		s.NoShrink(true), s.SingleLine(true))
}

func mountFileListSelector(c *ui.Context, st *State, files []File, tokens ui.Reader[*theme.Tokens]) {
	count := len(files)
	items := make([]list.Item, count)
	for i, f := range files {
		items[i] = fileListItem(i, f, tokens)
	}
	height := min(float32(count), fileListMaxVisibleRows)*fileListRowHeight + fileListChromeHeight
	list.List(&st.fileListState, items, list.Options{
		Label: func() string { return copyFilesRegionLabel(c) }, Bordered: true, TruncateMiddle: true, FitTrailing: true,
		SelectedID: func() string { return fileItemID(st.File()) },
		OnSelect: func(id string) {
			if idx, ok := parseFileItemID(id, count); ok {
				st.SelectFile(idx)
			}
		},
	}).Key("approval-file-list").Style(s.Width(s.Fill), s.MinWidth(0), s.Height(height))
}

func mountFileDetail(c *ui.Context, st *State, f File, idx, total int, style codeblock.CodeStyle, tokens ui.Reader[*theme.Tokens], failed func() bool) {
	hasDiff := hasUsablePatch(f.Patch)
	binary := f.Patch != nil && f.Patch.Binary
	showingRaw := func() bool { return f.Text != "" && (!hasDiff || st.mode.Get() == fileViewModeRaw) }
	displayName := func() string {
		if f.Name != "" {
			return f.Name
		}
		return copyUnnamedFile(c)
	}
	ordinal := "#" + strconv.Itoa(idx+1)
	if total > 1 {
		ordinal += " / " + strconv.Itoa(total)
	}

	ui.Column().Key("approval-file-detail").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline)).Children(func() {
		ui.Column().Key("approval-file-header").Style(
			s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight, theme.SpaceControl),
			s.Gap(theme.SpaceMicro), paintutil.SubtleCardSurface(tokens),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceInline)).Children(func() {
				fileMetadata(f, ordinal, tokens)
				ui.Box().Style(s.Grow(1), s.MinWidth(0))
				fileTools(c, st, f, showingRaw)
			})
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				path := ui.Text(displayName).Selectable().Key("approval-file-path").Style(
					pathStyle(tokens), s.SingleLine(true), s.Ellipsis("…"), s.Shrink(1),
				)
				if f.Name != "" {
					cut := path.Truncated()
					path.Tooltip(func() string {
						if cut.Get() {
							return f.Name
						}
						return ""
					})
					copyPath := button.CopyButton(func() string { return sharedText(c, "fileTreeCopyPath") }, f.Name, copyOptions()).
						Key("approval-file-copy-path").Style(s.AlignSelf(s.Center), s.NoShrink(true))
					// A patch without a source switch has a shorter toolbar.
					// Preserve the full gap above the path button in that case.
					if !hasDiff || f.Text != "" {
						copyPath.Style(s.Margin(-theme.SpaceMicro, 0))
					}
				}
			})
		})
		if binary {
			mountBinaryFileNotice(c, tokens)
		}
		switch {
		case hasDiff || f.Text != "":
			mount.KeyedBool(showingRaw, func(raw bool) {
				switch {
				case raw:
					mountFileCodeView(f.Text, fileLanguageName(f.Name), displayName, st.wrap, style)
				case len(f.Patch.Hunks) == 0:
					mountFileCodeView(formatFilePatch(*f.Patch, f.Name), "", displayName, st.wrap, style)
				default:
					mountFileDiffView(f, displayName, st.wrap, style)
				}
			})
		case !binary:
			mountAlertBanner(func() string { return copyMissingFileContent(c) }, failed)
		}
	})
}

func fileMetadata(f File, ordinal string, tokens ui.Reader[*theme.Tokens]) {
	ui.Text(ordinal).Style(fileCaption(tokens))
	if f.Kind != "" {
		tag.Tag(f.Kind, tag.Options{
			Tone: func() tag.Tone { return tag.Neutral }, Variant: tag.Subtle, Size: tag.Micro,
		}).Style(s.NoShrink(true))
	}
	if size := formatBytes(f.Bytes); size != "" {
		ui.Text(size).Style(fileCaption(tokens))
	}
	if f.Added > 0 || f.Deleted > 0 {
		fileStats(f)
	}
}

func fileActionLabel(c *ui.Context, key, name string) prop.Text {
	return func() string { return sharedText(c, key) + " · " + name }
}

func fileTools(c *ui.Context, st *State, f File, showingRaw func() bool) {
	hasDiff := hasUsablePatch(f.Patch)
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
		if nav := f.Navigation; nav != nil {
			action := func(key, label string, icon func() *ui.SVG, open func()) {
				if open == nil {
					return
				}
				b := button.Button(fileActionLabel(c, label, f.Name), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
					Icon:  icon,
				}).Key(key)
				button.BindClick(b, nil, open)
			}
			action("approval-file-open", "turnChangesOpenFile", icons.FileCode, nav.OnOpen)
			action("approval-file-open-diff", "worktreeMenuViewDiff", icons.FileDiff, nav.OnOpenDiff)
		}
		if hasDiff && f.Text != "" {
			segmented.Segmented(st.mode, func() []segmented.SegmentOption {
				return []segmented.SegmentOption{
					{ID: fileViewModeDiff, Label: "Diff"},
					{ID: fileViewModeRaw, Label: copyRawTab(c)},
				}
			}, segmented.Options{
				Label: func() string { return copyViewModeLabel(c) }, Size: theme.ControlCompact,
			}).Key("approval-file-mode")
		}
		if hasDiff || f.Text != "" {
			wrap := button.Button(func() string { return sharedText(c, "codeBlockWrap") }, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true, Selected: st.wrap.Get},
				Icon:  func() *ui.SVG { return icons.WrapText() },
			}).Key("approval-file-wrap")
			wrap.OnKey(mount.RepeatActivation)
			button.BindClick(wrap, nil, func() { st.wrap.Set(!st.wrap.Peek()) })
		}
		if !hasDiff && f.Text == "" {
			return
		}
		label := func() string {
			if showingRaw() {
				return sharedText(c, "codeBlockCopy")
			}
			return copyCopyDiffLabel(c)
		}
		body := func() string {
			if showingRaw() {
				return f.Text
			}
			return formatFilePatch(*f.Patch, f.Name)
		}
		opts := copyOptions()
		opts.SourceVersion = func() int {
			if showingRaw() {
				return 1
			}
			return 0
		}
		button.CopyButton(label, body, opts).Key("approval-file-copy-body").Style(s.AlignSelf(s.Center), s.NoShrink(true))
	})
}

func mountFileDiffView(f File, displayName func() string, wrapSig *ui.Signal[bool], style codeblock.CodeStyle) {
	alive := mount.Alive()
	diffState := &editor.DiffState{}
	diffState.SetPatch(*f.Patch)
	if f.Patch.NewName == "" && f.Patch.OldName == "" && f.Name != "" {
		if lang := editor.LanguageFor(f.Name); lang != nil {
			if diffState.Old != nil {
				diffState.Old.SetLanguage(lang)
			}
			if diffState.New != nil {
				diffState.New.SetLanguage(lang)
			}
		}
	}
	diffState.Layout = editor.DiffUnified
	diffState.Wrap = wrapSig.Peek()
	diffState.Editable = false

	diffRevSig := ui.NewSignal(uint64(0)).OwnedWrite()
	readers.WatchBool(wrapSig.Get, func(next, _ bool) {
		if !*alive {
			return
		}
		if diffState.Wrap != next {
			diffState.Wrap = next
			diffRevSig.Set(diffRevSig.Peek() + 1)
		}
	})

	diffviewer.DiffViewer(diffState, diffviewer.Options{Style: style,
		Title:      displayName,
		Height:     estimatePatchHeight(f.Patch),
		HideHeader: true,
		HideStatus: true,
		Layout:     func() editor.DiffLayout { return editor.DiffUnified },
		Revision:   diffRevSig.Get,
	}).Key("approval-file-diff").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
}

func mountFileCodeView(text, language string, displayName func() string, wrapSig *ui.Signal[bool], style codeblock.CodeStyle) {
	alive := mount.Alive()
	codeState := &codeblock.State{}
	codeState.SetWrap(wrapSig.Peek())
	readers.WatchBool(wrapSig.Get, func(next, _ bool) {
		if !*alive {
			return
		}
		codeState.SetWrap(next)
	})

	codeblock.CodeBlock(codeState, text, codeblock.Options{Style: style,
		HideHeader: true,
		Embedded:   true,
		Compact:    true,
		MaxHeight:  fileCodeMaxHeight,
		Language:   prop.Str(language),
		Label:      displayName,
	}).Key("approval-file-code").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
}

func mountBinaryFileNotice(c *ui.Context, tokens ui.Reader[*theme.Tokens]) {
	ui.Row().Role(ui.RoleStatus).Key("approval-file-binary").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Padding(theme.SpaceTight, theme.SpaceControl),
		s.Gap(theme.SpaceTight),
		paintutil.SubtleCardSurface(tokens),
	).Children(func() {
		ui.Icon(icons.File()).AccessHidden(true).Style(
			s.Width(theme.IconSmall),
			s.Height(theme.IconSmall),
			s.NoShrink(true),
			paintutil.MutedText(tokens),
		)
		ui.Text(func() string {
			return copyBinaryPatchNotice(c)
		}).Style(
			s.Grow(1),
			s.MinWidth(0),
			paintutil.SecondaryCaption(tokens),
		)
	})
}
