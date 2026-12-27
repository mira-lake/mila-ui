package changespanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	diffViewDefaultSplitThreshold float32 = 720
)

type diffViewKey struct {
	scope  string
	staged bool
	diff   threadcore.ChangesDiffKey
}

// DiffViewState holds caller-owned diff buffer and viewport observation state
// for one mounted standalone DiffView tab. Its zero value is ready to use and
// requires no Close call.
type DiffViewState struct {
	updates panelchrome.Updates
	// Diff retains the underlying DiffViewer buffer and scroll position.
	// DiffView manages the buffers, layout and read-only mode.
	Diff editor.DiffState

	diffKey    diffViewKey
	hasDiffKey bool
	diffGen    uint64
	bodyHandle ui.Element
	lastBodyW  float32
	lastBodyH  float32
}

// Refresh publishes direct edits to retained DiffViewState fields. Call
// Refresh on the UI thread.
func (s *DiffViewState) Refresh() {
	if s == nil {
		return
	}
	s.updates.Refresh()
}

func (s *DiffViewState) syncFile(file *File, scopeKey string) bool {
	if file == nil || file.Kind == FileBinary {
		if !s.hasDiffKey {
			return false
		}
		s.diffKey = diffViewKey{}
		s.hasDiffKey = false
		s.Diff.SetSelectedLines(editor.DiffLineRange{}, false)
		// Let the outgoing native viewer finish detaching before retiring its buffers.
		mount.ScheduleAction(func() {
			if !s.hasDiffKey {
				s.Diff.Old, s.Diff.New = nil, nil
			}
		})
		s.diffGen++
		return true
	}
	key := diffViewKey{
		scope:  scopeKey,
		staged: file.Staged,
		diff:   makeChangesDiffKey(*file, false),
	}
	// Highlighting changes in place without replacing the selected text.
	prev := s.diffKey
	prev.diff.Language = key.diff.Language
	if !s.hasDiffKey || prev != key || s.Diff.Old == nil || s.Diff.New == nil {
		s.Diff.Old, s.Diff.New = panelchrome.NewDiffBuffers(file.OldText, file.NewText)
		setDiffLanguage(&s.Diff, file.Path, file.Language)
		s.Diff.Editable = false
		s.Diff.SetSelectedLines(editor.DiffLineRange{}, false)
		s.Diff.SetScrollY(0)
		s.diffKey = key
		s.hasDiffKey = true
		s.diffGen++
		return true
	}
	if s.diffKey.diff.Language != file.Language {
		setDiffLanguage(&s.Diff, file.Path, file.Language)
		s.diffKey = key
		s.Diff.Refresh()
	}
	return false
}

func setDiffLanguage(diff *editor.DiffState, path, language string) {
	lang := panelchrome.ResolveCodeLanguage(path, language)
	diff.Old.SetLanguage(lang)
	diff.New.SetLanguage(lang)
}

// DiffViewOptions configures layout thresholds and metadata for DiffView.
// Configure reduced motion via theme.WithReducedMotion or motion.Adopt.
type DiffViewOptions struct {
	// ScopeKey optionally disambiguates snapshots of the same path across scopes
	// (such as uncommitted vs a specific commit SHA).
	ScopeKey string
	// MissingPath is shown as secondary context when file is nil.
	MissingPath prop.Text
	// SplitThreshold is the minimum body width in DIPs for side-by-side split
	// layout (defaults to 720 when <= 0).
	SplitThreshold float32
}

// DiffView renders a standalone workspace diff tab for a single File:
// a 36-DIP header showing file icon, path, and DiffStats above a frameless
// DiffViewer that automatically switches between Split and Unified layouts.
func DiffView(state *DiffViewState, file *ui.Signal[*File], o DiffViewOptions) ui.Element {
	if state == nil {
		panic("changespanel: DiffView requires a non-nil *DiffViewState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()

	splitMinW := o.SplitThreshold
	if !isFinitePositive(splitMinW) {
		splitMinW = diffViewDefaultSplitThreshold
	}

	readFile := func() *File {
		state.updates.Changes()
		return panelchrome.ReadPtr(file)
	}

	state.syncFile(panelchrome.PeekPtr(file), o.ScopeKey)
	diffGenSig := ui.NewSignal(state.diffGen).OwnedWrite()
	readers.WatchChange(func() any {
		return struct {
			f   *File
			rev uint64
		}{panelchrome.ReadPtr(file), state.updates.Changes()}
	}, func() {
		if state.syncFile(panelchrome.PeekPtr(file), o.ScopeKey) {
			diffGenSig.Set(state.diffGen)
		}
	})

	hasFile := ui.NewMemo(func() bool { return readFile() != nil })
	readPath := func() string {
		if f := readFile(); f != nil {
			return f.Path
		}
		return ""
	}
	readCounts := func() diffviewer.DiffCounts {
		if f := readFile(); f != nil {
			return changeFileDiffCounts(*f)
		}
		return diffviewer.DiffCounts{Status: diffviewer.StatsComplete}
	}

	root := panelchrome.PanelFrame()
	return root.Children(func() {
		ui.Show(hasFile, func() {
			ui.Column().Key("diff-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				ui.Row().Key("diff-view-bar").Style(
					s.Width(s.Fill),
					s.Height(panelchrome.SubHeaderHeight),
					s.NoShrink(true),
					s.MinWidth(0),
					s.Padding(0, theme.SpaceControl),
					s.Gap(theme.SpaceMicro),
					s.Align(s.Center),
					paintutil.SurfaceSubtle(tokens),
					panelchrome.SeamBorderColor(tokens),
					s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
				).Children(func() {
					mount.KeyedString(readPath, func(p string) {
						icons.DrawFileType(p, theme.IconSmall, theme.Tint{})
					})
					ui.Text(readPath).Style(paintutil.SecondaryCaption(tokens), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Tooltip(readPath)
					diffviewer.DiffStats(readCounts, changeFileStatsOptions()).Key("stats").Style(s.NoShrink(true))
				})

				body := ui.Column().Key("diff-view-body").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Ref(&state.bodyHandle)
				ui.OnCleanup(func() {
					if state.bodyHandle == body {
						state.bodyHandle = ui.Element{}
					}
				})

				bodyWSig := ui.NewSignal(state.lastBodyW).OwnedWrite()
				bodyHSig := ui.NewSignal(state.lastBodyH).OwnedWrite()
				lastSize := ui.Size{Width: state.lastBodyW, Height: state.lastBodyH}
				mount.WatchSize(body, &lastSize, func(wChanged, hChanged bool) {
					if wChanged {
						state.lastBodyW = lastSize.Width
						bodyWSig.Set(lastSize.Width)
					}
					if hChanged {
						state.lastBodyH = lastSize.Height
						bodyHSig.Set(lastSize.Height)
					}
				})

				resolveSize := func() (float32, float32) {
					w := bodyWSig.Get()
					h := bodyHSig.Get()
					if !isFinitePositive(w) || !isFinitePositive(h) {
						winSz := c.Size().Get()
						if !isFinitePositive(w) {
							w = winSz.Width
						}
						if !isFinitePositive(h) {
							if winSz.Height > 108 {
								h = winSz.Height - 108
							} else {
								h = panelchrome.DefaultBodyHeight
							}
						}
					}
					return w, max(panelchrome.MinBodyHeight, h)
				}

				body.Children(func() {
					mount.KeyedUint64(func() uint64 {
						w, h := resolveSize()
						isSplit := uint64(0)
						if w >= splitMinW {
							isSplit = 1
						}
						hBits := uint64(math.Float32bits(h))
						gen := diffGenSig.Get()
						return (gen << 33) | (isSplit << 32) | hBits
					}, func(key uint64) {
						f := panelchrome.PeekPtr(file)
						if f == nil {
							return
						}
						if f.Kind == FileBinary {
							renderFileNoticeRow(i18n.Live(c, "threadPanelChangesBinaryNotice"), f.Path, nil)
							return
						}
						isSplit := (key>>32)&1 != 0
						h := math.Float32frombits(uint32(key))
						if isSplit {
							state.Diff.Layout = editor.DiffSplit
						} else {
							state.Diff.Layout = editor.DiffUnified
						}
						diffviewer.DiffViewer(&state.Diff, diffviewer.Options{
							Title:            readPath,
							Revision:         func() uint64 { return state.updates.Changes() },
							Editable:         prop.False,
							Height:           h,
							HideHeader:       true,
							HideStatus:       true,
							Frameless:        true,
							ShowScopeContext: true,
						}).Key("diff-viewer").Style(s.Width(s.Fill), s.MinWidth(0))
					})
				})
			})
		}, func() {
			ui.Column().Key("diff-view-missing").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.FileDiff()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), paintutil.MutedText(tokens)).AccessHidden(true)
				ui.Text(i18n.Live(c, "threadPanelDiffNotFound")).Style(paintutil.SecondaryBody(tokens))
				mount.OptionalText(o.MissingPath, paintutil.MutedCaption(tokens))
			})
		})
	})
}
