package threadpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	diffViewDefaultSplitThreshold float32 = 720
)

type diffViewKey struct {
	scope string
	diff  threadcore.ChangesDiffKey
}

// DiffViewState holds caller-owned diff buffer and viewport observation state
// for one mounted standalone DiffView tab. Its zero value is ready to use and
// requires no Close call.
type DiffViewState struct {
	panelUpdates
	// Diff retains the underlying DiffViewer buffer and scroll position.
	Diff editor.DiffState

	diffKey    diffViewKey
	hasDiffKey bool
	bodyHandle ui.Element
	lastBodyW  float32
	lastBodyH  float32
}

// DiffViewOptions configures layout thresholds and metadata for DiffView.
type DiffViewOptions struct {
	// Snapshot reads the current document and its display options.
	Snapshot func() (*ChangeFile, DiffViewOptions)

	// ScopeKey optionally disambiguates snapshots of the same path across scopes
	// (such as uncommitted vs a specific commit SHA).
	ScopeKey string
	// MissingPath is shown as secondary context when file is nil.
	MissingPath string
	// SplitThreshold is the minimum body width in DIPs for side-by-side split
	// layout (defaults to 720 when <= 0).
	SplitThreshold float32
	// ReduceMotion additionally disables optional transitions.
	ReduceMotion bool
}

// DiffView renders a standalone workspace diff tab for a single ChangeFile:
// a 36-DIP header showing file icon, path, and DiffStats above a frameless
// DiffViewer that automatically switches between Split and Unified layouts.
func DiffView(state *DiffViewState, file *ChangeFile, o DiffViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: DiffView requires a non-nil *DiffViewState")
	}

	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, ui.Current().Size(), file, o, o.Snapshot, func(d *ChangeFile, options DiffViewOptions) { renderDiffView(state, d, options) }, func(file *ChangeFile, o DiffViewOptions) {
			if file == nil {
				return
			}
			key := diffViewKey{
				scope: o.ScopeKey,
				diff:  makeChangesDiffKey(*file, false),
			}
			if !state.hasDiffKey || state.diffKey != key || state.Diff.Old == nil || state.Diff.New == nil {
				oldBuf := editor.NewBuffer(file.OldText)
				newBuf := editor.NewBuffer(file.NewText)
				if lang := resolveCodeLanguage(file.Path, file.Language); lang != nil {
					oldBuf.SetLanguage(lang)
					newBuf.SetLanguage(lang)
				}
				state.Diff.Old = oldBuf
				state.Diff.New = newBuf
				state.Diff.Editable = false
				state.Diff.SetScrollY(0)
				state.diffKey = key
				state.hasDiffKey = true
			}
		})
	})
}

func renderDiffView(state *DiffViewState, file *ChangeFile, o DiffViewOptions) ui.Element {
	c := ui.Current()

	tok := *theme.TokensOf().Peek()

	if file == nil {
		return ui.Column().Key("diff-view-missing").Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(theme.SpaceSection), s.Gap(theme.SpaceMicro)).Children(func() {
			ui.Icon(icons.FileDiff()).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.TextColor(tok.Text.Muted)).AccessHidden(true)
			ui.Text(panelText("threadPanelDiffNotFound", nil)).
				Style(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Secondary))
			if o.MissingPath != "" {
				ui.Text(o.MissingPath).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}
		})
	}

	splitMinW := o.SplitThreshold
	if !isFinitePositive(splitMinW) {
		splitMinW = diffViewDefaultSplitThreshold
	}
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	return ui.Column().Key("diff-view").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		ui.Row().Key("diff-view-bar").Style(s.Width(s.Fill), s.Height(fileViewSubHeaderHeight), s.NoShrink(true), s.MinWidth(0), s.Padding(0, theme.SpaceControl), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Background(tok.Surface.Subtle), s.BorderColor(seamColor(tok)), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
			palette.DrawFile(file.Path, theme.IconSmall, theme.Tint{})
			ui.Text(file.Path).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1), s.MinWidth(0)).Tooltip(file.Path)
			diffviewer.DiffStats(diffviewer.DiffCounts{
				Added:   file.Added,
				Deleted: file.Deleted,
				Status:  diffviewer.StatsComplete,
			}, diffviewer.DiffStatsOptions{
				Variant:  diffviewer.StatsNumbers,
				OmitZero: true,
			}).Key("stats").Style(s.NoShrink(true))
		})

		body := ui.Column().Key("diff-view-body").Style(s.Width(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Ref(&state.bodyHandle)
		readers.WatchSnapshot(body.Size().Get, func(v, _ ui.Size) {
			hChanged := isFinitePositive(v.Height) && math.Abs(float64(v.Height-state.lastBodyH)) > 0.5
			wChanged := isFinitePositive(v.Width) && math.Abs(float64(v.Width-state.lastBodyW)) > 0.5
			if hChanged || wChanged {
				if isFinitePositive(v.Height) {
					state.lastBodyH = v.Height
				}
				if isFinitePositive(v.Width) {
					state.lastBodyW = v.Width
				}
				state.Refresh()
			}
		})

		bodyH := state.bodyHandle.Bounds().H
		bodyW := state.bodyHandle.Bounds().W
		if !isFinitePositive(bodyH) {
			bodyH = state.lastBodyH
		}
		if !isFinitePositive(bodyH) {
			_, winH := c.Size().Peek().Width, c.Size().Peek().Height
			if winH > 108 {
				bodyH = winH - 108
			} else {
				bodyH = fileViewDefaultBodyH
			}
		}
		if !isFinitePositive(bodyW) {
			bodyW = state.lastBodyW
		}
		if !isFinitePositive(bodyW) {
			bodyW, _ = c.Size().Peek().Width, c.Size().Peek().Height
		}
		if bodyW >= splitMinW {
			state.Diff.Layout = editor.DiffSplit
		} else {
			state.Diff.Layout = editor.DiffUnified
		}
		reduced := motion.Reduced(o.ReduceMotion).Peek()
		body.Children(func() {
			withPanelReduced(reduced, func() {
				diffviewer.DiffViewer(&state.Diff, diffviewer.Options{
					Title:            prop.Str(file.Path),
					Height:           max(fileViewMinBodyH, bodyH),
					HideHeader:       true,
					HideStatus:       true,
					Frameless:        true,
					ShowScopeContext: true,
				}).Key("diff-viewer")
			}, s.Width(s.Fill), s.MinWidth(0))
		})
	})
}
