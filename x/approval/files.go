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
	return p != nil && !p.Binary && len(p.Hunks) > 0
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
	// The caller mounts this section only for nonempty lists. A restored
	// selection may point beyond the last file in a shorter list.
	selected := st.fileSignal()
	active := ui.NewMemo(func() int { return min(selected.Get(), len(files)-1) })
	if st.wrap == nil {
		st.wrap = ui.NewSignal(true)
		st.mode = ui.NewSignal(fileViewModeDiff)
	}
	ui.Column().Key("approval-files").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
		if len(files) > 1 {
			mountFileListSelector(c, st, files, active, tokens)
		}
		mount.KeyedInt(active.Get, func(idx int) {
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

func mountFileListSelector(c *ui.Context, st *State, files []File, active *ui.Memo[int], tokens ui.Reader[*theme.Tokens]) {
	count := len(files)
	items := make([]list.Item, count)
	for i, f := range files {
		items[i] = fileListItem(i, f, tokens)
	}
	height := min(float32(count), fileListMaxVisibleRows)*fileListRowHeight + fileListChromeHeight
	list.List(&st.fileListState, items, list.Options{
		Label: func() string { return copyFilesRegionLabel(c) }, Bordered: true, TruncateMiddle: true, FitTrailing: true,
		SelectedID: func() string { return fileItemID(active.Get()) },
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
			ui.Text(displayName).Selectable().Key("approval-file-path").Style(pathStyle(tokens))
		})
		if binary {
			mountBinaryFileNotice(c, tokens)
		}
		switch {
		case hasDiff || f.Text != "":
			mount.KeyedBool(showingRaw, func(raw bool) {
				if raw {
					mountFileCodeView(f, displayName, st.wrap, style)
				} else {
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
			button.BindClick(wrap, nil, func() { st.wrap.Set(!st.wrap.Peek()) })
		}
		if f.Name != "" {
			button.CopyButton(func() string { return sharedText(c, "fileTreeCopyPath") }, f.Name, copyOptions()).Key("approval-file-copy-path")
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
		body := ui.NewMemo(func() string {
			if showingRaw() {
				return f.Text
			}
			return formatFilePatch(*f.Patch, f.Name)
		})
		button.CopyButton(label, body, copyOptions()).Key("approval-file-copy-body")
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

func mountFileCodeView(f File, displayName func() string, wrapSig *ui.Signal[bool], style codeblock.CodeStyle) {
	alive := mount.Alive()
	codeState := &codeblock.State{}
	codeState.SetWrap(wrapSig.Peek())
	readers.WatchBool(wrapSig.Get, func(next, _ bool) {
		if !*alive {
			return
		}
		codeState.SetWrap(next)
	})

	codeblock.CodeBlock(codeState, f.Text, codeblock.Options{Style: style,
		HideHeader: true,
		Embedded:   true,
		Compact:    true,
		MaxHeight:  fileCodeMaxHeight,
		Language:   prop.Str(fileLanguageName(f.Name)),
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
