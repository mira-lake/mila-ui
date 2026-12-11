package diffviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	turnChangesHeaderMinHeight float32 = 38
	turnChangesFooterMinHeight float32 = 36
)

var (
	turnChangesDisclosureMotion = ui.Animation{Duration: theme.DurationNormal, Ease: ui.CubicBezier(.22, .68, .28, 1)}
	turnChangesHoverMotion      = ui.Animation{Duration: theme.DurationFast}
)

// FileChangeKind classifies how a file was affected during a turn.
type FileChangeKind uint8

const (
	// FileModified represents a regular modification to an existing file (zero value).
	// Modified rows leave the trailing status column blank to keep lists quiet.
	FileModified FileChangeKind = iota
	// FileAdded marks a newly created file.
	FileAdded
	// FileDeleted marks a removed file.
	FileDeleted
	// FileRenamed marks a moved or renamed file; PreviousPath carries its prior path.
	FileRenamed
)

// FileChange describes one host-observed file entry in a turn changes summary.
// ID uniquely identifies the entry across updates; when empty, Path is used.
// Duplicate IDs or paths are disambiguated internally so rows do not share
// disclosure state, while anonymous entries (empty ID and Path) fall back to
// positional keys that never collide with caller IDs.
// Entries render in caller order so hosts can place the most recently updated
// files first. Stats supplies caller-observed counts or non-text statuses.
// Diff optionally supplies a caller-retained *editor.DiffState (typically
// configured with Layout: editor.DiffUnified) whose Old and New buffers and
// read-only presentation options are mirrored into an isolated read-only inline
// preview without mutating the caller's DiffState.
type FileChange struct {
	ID           string
	Path         string
	PreviousPath string
	Kind         FileChangeKind
	Stats        DiffStatsOptions
	Diff         *editor.DiffState
}

// TurnChangesState retains one summary card's disclosure choices across updates.
// Keep one state per original turn and window. Its zero value starts collapsed
// as a single-line summary bar with all inline file previews closed.
type TurnChangesState struct {
	Expanded     bool
	ShowAll      bool
	ExpandedFile map[string]bool
}

// FileExpanded reports whether the inline preview for file id is open.
func (s *TurnChangesState) FileExpanded(id string) bool {
	if s == nil {
		return false
	}
	return diffviewercore.FileExpanded(s.ExpandedFile, id)
}

// SetFileExpanded sets the inline preview disclosure state for file id.
func (s *TurnChangesState) SetFileExpanded(id string, open bool) {
	if s == nil {
		return
	}
	diffviewercore.SetFileExpanded(&s.ExpandedFile, id, open)
}

// ToggleFile flips the inline preview disclosure state for file id.
func (s *TurnChangesState) ToggleFile(id string) {
	if s == nil {
		return
	}
	diffviewercore.ToggleFile(&s.ExpandedFile, id)
}

// CollapseFiles closes every open inline file preview in the card.
func (s *TurnChangesState) CollapseFiles() {
	if s != nil {
		diffviewercore.CollapseFiles(s.ExpandedFile)
	}
}

// TurnChangesOptions configures a read-only turn changes summary card.
// Zero values use localized defaults, display file-type icons, and show all
// files when expanded.
//
// VisibleLimit <= 0 shows all files when the card expands; a positive value
// shows the first VisibleLimit rows and adds an inline show-more toggle when
// state is non-nil (a nil state always renders all files open so entries are
// never permanently hidden without a toggle). Clicking a file row expands its
// inline read-only quick-diff preview when FileChange.Diff or RenderPreview is
// supplied; otherwise clicking falls back to OnOpenDiff (or OnOpenFile when
// OnOpenDiff is nil). Callers providing a custom RenderPreview are responsible
// for keeping that preview read-only to match the card's view-only contract.
type TurnChangesOptions struct {
	Title          string
	Total          *DiffStatsOptions
	VisibleLimit   int
	HideFileIcons  bool
	IconTint       theme.Tint
	HideKindBadges bool
	// BadgeTint scales semantic color concentration for trailing A / D / R
	// status markers from 0% monochrome through 100% vivid. Zero value uses
	// theme.DefaultTintAmount (40%).
	BadgeTint     theme.Tint
	PreviewHeight float32
	Style         codeblock.CodeStyle
	ColorMode     codeblock.CodeColorMode
	Theme         *editor.Theme
	ReduceMotion  bool
	OnOpenDiff    func(FileChange)
	OnOpenFile    func(FileChange)
	OnOpenAll     func()
	RenderPreview func(FileChange)
}

type turnChangesLocal struct {
	initialized   bool
	listWidth     float32
	focusedRowKey string
	countWidth    diffviewercore.CountWidthCache
	identities    diffviewercore.IdentityCache
}

type turnChangesRowEnv struct {
	state         *TurnChangesState
	files         []FileChange
	keys          []string
	o             TurnChangesOptions
	tok           theme.Tokens
	iconPalette   icons.FileTypePalette
	countWidth    float32
	listWidth     float32
	fontKey       diffviewercore.FontKey
	hasKindColumn bool
	trailingCount int
	fallbackOpen  func(FileChange)
	reduced       bool
	disabled      bool
}

func resolveTurnChangesTotal(files []FileChange, override *DiffStatsOptions) (DiffStatsOptions, bool) {
	if override != nil {
		return *override, true
	}
	var agg diffviewercore.StatsAggregator
	for i := range files {
		agg.Add(files[i].Stats.Added, files[i].Stats.Deleted, diffviewercore.StatsStatus(files[i].Stats.Status))
	}
	added, deleted, st, ok := agg.Result()
	if !ok {
		return DiffStatsOptions{}, false
	}
	return DiffStatsOptions{Added: added, Deleted: deleted, Status: StatsStatus(st), Variant: StatsNumbers}, true
}

func turnChangesTitle(c *ui.Context, count int, override string) string {
	spec := diffviewercore.ResolveTurnTitle(count, override)
	if spec.Literal != "" {
		return spec.Literal
	}
	if spec.Key == "turnChangesTitle" {
		return i18n.Text(c, spec.Key, map[string]any{"count": count})
	}
	return i18n.Text(c, spec.Key, nil)
}

// TurnChanges renders a compact, read-only turn changes summary card for the
// end of a conversation turn. Key each card by its stable turn identity and
// retain state outside View. A nil state renders all files open without a
// card-level collapse or overflow toggle.
func TurnChanges(c *ui.Context, state *TurnChangesState, files []FileChange, o TurnChangesOptions) ui.Element {
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	hasState := state != nil
	stateExpanded := hasState && state.Expanded
	stateShowAll := hasState && state.ShowAll
	preVis := diffviewercore.ResolveTurnVisibility(len(files), o.VisibleLimit, hasState, stateExpanded, stateShowAll, 0)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup)
	if tok.Traits.StrokeElevation {
		frameState := theme.OLEDFrameRest
		if preVis.Expanded && !root.IsDisabled() {
			frameState = theme.OLEDFrameFocus
		} else if root.Hovered() && !root.IsDisabled() {
			frameState = theme.OLEDFrameHover
		}
		tok.ApplyOLEDFrame(root, tok.Radius.Card, frameState)
	} else {
		tok.ApplyPanel(root)
	}
	if tok.Traits.SuppressShadows {
		root.NoShadow()
	} else {
		tok.Shadow.Subtle.Apply(root)
	}

	local := ui.Local(root, "turn-changes-local", func() turnChangesLocal { return turnChangesLocal{} })
	headerHandle := handlepool.Local(c, root, "header-trigger")
	toggleMoreHandle := handlepool.Local(c, root, "toggle-more")
	title := turnChangesTitle(c, len(files), o.Title)
	totalStats, hasTotal := resolveTurnChangesTotal(files, o.Total)
	totalStats.Variant = StatsNumbers
	if totalStats.Label == "" {
		totalStats.Label = title
	}

	target := float32(0)
	if preVis.Expanded {
		target = 1
	}
	var progress float32
	if !local.initialized || reduced || c.WindowHidden() {
		progress = root.Jump("card-disclosure", target)
		local.initialized = true
	} else {
		progress = root.AnimateTo("card-disclosure", target, turnChangesDisclosureMotion)
	}
	vis := diffviewercore.ResolveTurnVisibility(len(files), o.VisibleLimit, hasState, stateExpanded, stateShowAll, progress)

	return root.Children(func() {
		disabled := root.IsDisabled()
		var header ui.Element
		if vis.Disclosable {
			// The section header discloses the whole group of file rows.
			header = ui.ButtonBase(c.Key("header")).Bind(headerHandle).Expanded(vis.Expanded).Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(header, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
			header.OnClick(func() {
				state.Expanded = !state.Expanded
			})
		} else {
			header = ui.Row(c.Key("header")).Role(ui.RoleGroup)
		}
		headerBg := tok.RestingSurface(tok.Surface.Base)
		header.FillWidth().MinWidth(0).MinHeight(turnChangesHeaderMinHeight).
			Padding(7, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
			Background(headerBg).Label(title)
		var totalStatusText string
		var totalSummary diffviewercore.StatsValue
		if hasTotal {
			totalStatusText, totalSummary = resolveStatsValue(c, totalStats)
			header.Value(totalSummary.PrefixedValue)
		}

		if vis.Disclosable && !disabled && (header.Hovered() || header.Pressed()) {
			fill := tok.Surface.Hover
			if header.Pressed() {
				fill = tok.Surface.Pressed
			}
			header.Background(fill)
		}
		if reduced {
			header.Transition(ui.ElementTransition{Colors: true, Duration: -1})
		} else {
			header.Transition(ui.ElementTransition{Colors: true, Animation: &turnChangesHoverMotion})
		}

		header.Children(func() {
			if vis.Disclosable {
				arrow, rot := icons.ChevronRight(), 90*progress
				if c.Direction() == ui.RightToLeft {
					arrow, rot = icons.ChevronLeft(), -90*progress
				}
				chevronInk := tok.Text.Muted
				if header.Hovered() || header.FocusVisible() || vis.Expanded {
					chevronInk = tok.Text.Secondary
				}
				ui.Box(c.Key("card-chevron")).Size(14, 14).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, arrow).Size(12, 12).TextColor(chevronInk).Rotate(rot).AccessHidden(true)
				})
			}
			iconInk := tok.Text.Tertiary
			if vis.Expanded || (vis.Disclosable && header.Hovered()) {
				iconInk = tok.Text.Secondary
			}
			ui.Icon(c.Key("card-icon"), icons.FileDiff()).Size(theme.IconSmall, theme.IconSmall).
				Shrink(0).TextColor(iconInk).AccessHidden(true)

			titleInk := tok.Text.Primary
			if len(files) == 0 {
				titleInk = tok.Text.Muted
			}
			ui.Text(c.Key("card-title"), title).FontSize(tok.Typography.Body).FontWeight(500).
				TextColor(titleInk).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)

			if hasTotal {
				ui.Row(c.Key("card-total")).Shrink(0).AlignItems(ui.Center).AccessHidden(true).Children(func() {
					diffStatsWithValue(c.Key("stats"), totalStats, totalStatusText, totalSummary, &tok, tok.Diff)
				})
			}
		})

		clip := ui.Column(c.Key("body-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY()
		bodyHadFocus := clip.FocusWithin()
		if !vis.Expanded {
			local.focusedRowKey = ""
			if bodyHadFocus && vis.Disclosable && !disabled {
				headerHandle.Focus(c)
			}
		}
		if !vis.BodyVisible {
			if len(files) == 0 {
				local.identities.Sync(0, nil)
			}
			clip.Hidden(true)
			return
		}
		clip.Disabled(!vis.Expanded).DimDisabled(false).AccessHidden(!vis.Expanded)

		allKeys := local.identities.Sync(len(files), func(i int) diffviewercore.IdentityInput {
			f := &files[i]
			return diffviewercore.IdentityInput{
				ID:           f.ID,
				Path:         f.Path,
				PreviousPath: f.PreviousPath,
				Kind:         diffviewercore.FileChangeKind(f.Kind),
			}
		})
		visibleFiles := files[:vis.VisibleCount]
		visibleKeys := allKeys[:vis.VisibleCount]

		fontKey := currentTurnChangesFontKey(c, &tok)
		var bounds diffviewercore.CountBounds
		for i := range visibleFiles {
			bounds.Observe(visibleFiles[i].Stats.Added, visibleFiles[i].Stats.Deleted, diffviewercore.StatsStatus(visibleFiles[i].Stats.Status))
		}
		countWidth := local.countWidth.Resolve(fontKey, bounds, func(text string) float32 {
			return measureCaptionText(c, &tok, text, 400, "tnum")
		})
		hasKindColumn := false
		if !o.HideKindBadges {
			for i := range visibleFiles {
				if visibleFiles[i].Kind != FileModified {
					hasKindColumn = true
					break
				}
			}
		}
		trailingCount := 0
		if o.OnOpenDiff != nil {
			trailingCount++
		}
		if o.OnOpenFile != nil {
			trailingCount++
		}
		fallbackOpen := o.OnOpenDiff
		if fallbackOpen == nil {
			fallbackOpen = o.OnOpenFile
		}

		// Share one per-frame environment pointer across all rows so row
		// rendering and click closures never copy TurnChangesOptions or Tokens.
		rowEnv := turnChangesRowEnv{
			state:         state,
			files:         visibleFiles,
			keys:          visibleKeys,
			o:             o,
			tok:           tok,
			iconPalette:   icons.NewFileTypePalette(tok, tok.Text.Muted),
			countWidth:    countWidth,
			listWidth:     local.listWidth,
			fontKey:       fontKey,
			hasKindColumn: hasKindColumn,
			trailingCount: trailingCount,
			fallbackOpen:  fallbackOpen,
			reduced:       reduced,
			disabled:      disabled || !vis.Expanded,
		}

		var inner ui.Element
		clip.Children(func() {
			if vis.Disclosable && vis.Expanded {
				c.OnShortcut(0, ui.KeyEscape, func() {
					state.Expanded = false
					headerHandle.Focus(c)
				})
			}
			bodyBg := tok.RestingSurface(tok.Surface.Subtle)
			inner = ui.Column(c.Key("body-inner")).FillWidth().MinWidth(0).Shrink(0).Gap(0).
				Background(bodyBg).BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
			svc := c.Services()
			inner.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if diffviewercore.ListWidthChanged(local.listWidth, r.W) {
					local.listWidth = r.W
					svc.Invalidate()
				}
			})
			inner.Children(func() {
				nextFocusedRow := ""
				for i := range visibleFiles {
					if renderTurnChangesRow(c, &rowEnv, i) {
						nextFocusedRow = visibleKeys[i]
					}
				}

				footerFocused := false
				if (vis.HasOverflow && state != nil) || o.OnOpenAll != nil {
					footerFocused = renderTurnChangesFooter(c, state, toggleMoreHandle, vis.HiddenCount, vis.HasOverflow, vis.ShowingAll, o.OnOpenAll, &tok, reduced)
				}

				switch diffviewercore.ResolveTurnFocusRecovery(
					allKeys,
					vis.VisibleCount,
					local.focusedRowKey,
					vis.Expanded,
					disabled,
					bodyHadFocus,
					footerFocused,
					vis.HasOverflow,
					hasState,
					vis.Disclosable,
				) {
				case diffviewercore.FocusRecoverToggleMore:
					toggleMoreHandle.Focus(c)
				case diffviewercore.FocusRecoverHeader:
					headerHandle.Focus(c)
				}
				local.focusedRowKey = nextFocusedRow
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(vis.BodyOpacity)
	})
}

func renderTurnChangesFooter(
	c *ui.Context,
	state *TurnChangesState,
	toggleMoreHandle *ui.Handle,
	hiddenCount int,
	hasOverflow bool,
	showingAll bool,
	onOpenAll func(),
	tok *theme.Tokens,
	reduced bool,
) bool {
	footer := ui.Row(c.Key("card-footer")).FillWidth().MinWidth(0).MinHeight(turnChangesFooterMinHeight).
		Padding(theme.SpaceMicro, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	footerFocused := footer.FocusWithin()
	footer.Children(func() {
		style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
		if hasOverflow && state != nil {
			key := diffviewercore.ResolveShowMoreKey(showingAll, hiddenCount)
			var label string
			var icon *ui.SVG
			if showingAll {
				label = i18n.Text(c, key, nil)
				icon = icons.ChevronUp()
			} else {
				if key == "turnChangesShowMore" {
					label = i18n.Text(c, key, map[string]any{"count": hiddenCount})
				} else {
					label = i18n.Text(c, key, nil)
				}
				icon = icons.ChevronDown()
			}
			toggle := button.Button(c.Key("toggle-more"), label, button.Options{
				Icon:  icon,
				Style: style,
			}).Bind(toggleMoreHandle).Height(diffviewercore.RowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption)
			tok.ConfigureFocusRing(toggle, false).FocusRingOffset(-1)
			toggle.OnClick(func() {
				state.ShowAll = !state.ShowAll
			})
		}
		ui.Spacer(c)
		if onOpenAll != nil {
			openAll := button.Button(c.Key("open-all"), i18n.Text(c, "turnChangesOpenAll", nil), button.Options{
				Icon:  icons.FileDiff(),
				Style: style,
			}).Height(diffviewercore.RowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption)
			tok.ConfigureFocusRing(openAll, false).FocusRingOffset(-1)
			openAll.OnClick(onOpenAll)
		}
	})
	return footerFocused
}
