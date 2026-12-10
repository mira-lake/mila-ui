package threadpanel

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	// Diff retains the underlying DiffViewer buffer and scroll position.
	Diff editor.DiffState

	diffKey    diffViewKey
	hasDiffKey bool
	bodyHandle ui.Handle
	lastBodyW  float32
	lastBodyH  float32
}

// DiffViewOptions configures layout thresholds and metadata for DiffView.
type DiffViewOptions struct {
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
func DiffView(c *ui.Context, state *DiffViewState, file *ChangeFile, o DiffViewOptions) ui.Element {
	if state == nil {
		panic("threadpanel: DiffView requires a non-nil *DiffViewState")
	}
	tok := theme.TokensOf(c)

	if file == nil {
		return ui.Column(c.Key("diff-view-missing")).Fill().Center().
			Padding(theme.SpaceSection).Gap(theme.SpaceMicro).Children(func() {
			ui.Icon(c, icons.FileDiff()).Size(theme.IconDefault, theme.IconDefault).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, panelText(c, "threadPanelDiffNotFound", nil)).
				FontSize(tok.Typography.Body).TextColor(tok.Text.Secondary)
			if o.MissingPath != "" {
				ui.Text(c, o.MissingPath).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted)
			}
		})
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

	splitMinW := o.SplitThreshold
	if !isFinitePositive(splitMinW) {
		splitMinW = diffViewDefaultSplitThreshold
	}
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	return ui.Column(c.Key("diff-view")).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Row(c.Key("diff-view-bar")).FillWidth().Height(fileViewSubHeaderHeight).Shrink(0).MinWidth(0).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceMicro).AlignItems(ui.Center).
			Background(tok.Surface.Subtle).
			BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
			palette.DrawFile(c, file.Path, theme.IconSmall, theme.Tint{})
			ui.Text(c, file.Path).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).
				SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Tooltip(file.Path)
			diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
				Added:    file.Added,
				Deleted:  file.Deleted,
				Status:   diffviewer.StatsComplete,
				Variant:  diffviewer.StatsNumbers,
				OmitZero: true,
			}).Shrink(0)
		})

		body := ui.Column(c.Key("diff-view-body")).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip().Bind(&state.bodyHandle)
		services := c.Services()
		body.Draw(func(_ *ui.Painter, r ui.Rect) {
			hChanged := isFinitePositive(r.H) && math.Abs(float64(r.H-state.lastBodyH)) > 0.5
			wChanged := isFinitePositive(r.W) && math.Abs(float64(r.W-state.lastBodyW)) > 0.5
			if hChanged || wChanged {
				if isFinitePositive(r.H) {
					state.lastBodyH = r.H
				}
				if isFinitePositive(r.W) {
					state.lastBodyW = r.W
				}
				services.Invalidate()
			}
		})

		bodyH := state.bodyHandle.Bounds(c).H
		bodyW := state.bodyHandle.Bounds(c).W
		if !isFinitePositive(bodyH) {
			bodyH = state.lastBodyH
		}
		if !isFinitePositive(bodyH) {
			_, winH := c.Size()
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
			bodyW, _ = c.Size()
		}
		if bodyW >= splitMinW {
			state.Diff.Layout = editor.DiffSplit
		} else {
			state.Diff.Layout = editor.DiffUnified
		}
		reduced := motion.Reduced(c, o.ReduceMotion)
		body.Children(func() {
			diffviewer.DiffViewer(c.Key("diff-viewer"), &state.Diff, diffviewer.Options{
				Title:            file.Path,
				Height:           max(fileViewMinBodyH, bodyH),
				HideHeader:       true,
				HideStatus:       true,
				Frameless:        true,
				ShowScopeContext: true,
				ReduceMotion:     reduced,
			})
		})
	})
}
