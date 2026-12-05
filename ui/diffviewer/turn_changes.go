package diffviewer

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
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
	if s == nil || id == "" || s.ExpandedFile == nil {
		return false
	}
	return s.ExpandedFile[id]
}

// SetFileExpanded sets the inline preview disclosure state for file id.
func (s *TurnChangesState) SetFileExpanded(id string, open bool) {
	if s == nil || id == "" {
		return
	}
	if !open {
		delete(s.ExpandedFile, id)
		return
	}
	if s.ExpandedFile == nil {
		s.ExpandedFile = make(map[string]bool)
	}
	s.ExpandedFile[id] = true
}

// ToggleFile flips the inline preview disclosure state for file id.
func (s *TurnChangesState) ToggleFile(id string) {
	if s == nil || id == "" {
		return
	}
	s.SetFileExpanded(id, !s.FileExpanded(id))
}

// CollapseFiles closes every open inline file preview in the card.
func (s *TurnChangesState) CollapseFiles() {
	if s != nil {
		clear(s.ExpandedFile)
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
	RenderPreview func(*ui.Context, FileChange)
}

type turnChangesIdentitySig struct {
	id           string
	path         string
	previousPath string
	kind         FileChangeKind
}

type turnChangesLocal struct {
	initialized     bool
	listWidth       float32
	focusedRowKey   string
	countFont       turnChangesFontKey
	countMaxAdd     uint64
	countMaxDel     uint64
	countHasNumeric bool
	countWidth      float32
	countValid      bool
	identitySigs    []turnChangesIdentitySig
	identityKeys    []string
	identityValid   bool
}

func cachedTurnChangesIdentities(local *turnChangesLocal, files []FileChange) []string {
	if len(files) == 0 {
		if local != nil {
			clear(local.identitySigs)
			local.identitySigs = nil
			local.identityKeys = nil
			local.identityValid = true
		}
		return nil
	}
	if local != nil && local.identityValid && len(local.identitySigs) == len(files) {
		same := true
		for i, f := range files {
			sig := local.identitySigs[i]
			if sig.id != f.ID || sig.path != f.Path || sig.previousPath != f.PreviousPath || sig.kind != f.Kind {
				same = false
				break
			}
		}
		if same {
			return local.identityKeys
		}
	}
	keys := resolveTurnChangesIdentities(files)
	if local != nil {
		if cap(local.identitySigs) < len(files) {
			local.identitySigs = make([]turnChangesIdentitySig, len(files))
		} else {
			oldLen := len(local.identitySigs)
			if len(files) < oldLen {
				clear(local.identitySigs[len(files):oldLen])
			}
			local.identitySigs = local.identitySigs[:len(files)]
		}
		for i, f := range files {
			local.identitySigs[i] = turnChangesIdentitySig{
				id:           f.ID,
				path:         f.Path,
				previousPath: f.PreviousPath,
				kind:         f.Kind,
			}
		}
		local.identityKeys = keys
		local.identityValid = true
	}
	return keys
}

func saturatingAddUint64(a, b uint64) (sum uint64, overflow bool) {
	if a > math.MaxUint64-b {
		return math.MaxUint64, true
	}
	return a + b, false
}

func resolveTurnChangesTotal(files []FileChange, override *DiffStatsOptions) (DiffStatsOptions, bool) {
	if override != nil {
		return *override, true
	}
	if len(files) == 0 {
		return DiffStatsOptions{}, false
	}
	var added, deleted uint64
	var hasComplete, hasPartial, hasPending, hasBinary, hasUncountable, hasUnknown bool
	for _, f := range files {
		switch normalizeStatsStatus(f.Stats.Status) {
		case StatsComplete:
			hasComplete = true
			var ovAdd, ovDel bool
			added, ovAdd = saturatingAddUint64(added, f.Stats.Added)
			deleted, ovDel = saturatingAddUint64(deleted, f.Stats.Deleted)
			if ovAdd || ovDel {
				hasPartial = true
			}
		case StatsPartial:
			hasPartial = true
			added, _ = saturatingAddUint64(added, f.Stats.Added)
			deleted, _ = saturatingAddUint64(deleted, f.Stats.Deleted)
		case StatsPending:
			hasPending = true
		case StatsBinary:
			hasBinary = true
		case StatsUncountable:
			hasUncountable = true
		default:
			hasUnknown = true
		}
	}
	if hasComplete || hasPartial {
		status := StatsComplete
		if hasPartial || hasPending || hasUncountable || hasUnknown {
			status = StatsPartial
		}
		return DiffStatsOptions{Added: added, Deleted: deleted, Status: status, Variant: StatsNumbers}, true
	}
	switch {
	case hasPending:
		return DiffStatsOptions{Status: StatsPending, Variant: StatsNumbers}, true
	case hasBinary && !hasUncountable && !hasUnknown:
		return DiffStatsOptions{Status: StatsBinary, Variant: StatsNumbers}, true
	case hasUncountable && !hasUnknown:
		return DiffStatsOptions{Status: StatsUncountable, Variant: StatsNumbers}, true
	default:
		return DiffStatsOptions{Status: StatsUnknown, Variant: StatsNumbers}, true
	}
}

// resolveTurnChangesIdentities assigns one unified, collision-free row key for
// both MyGo element identity and TurnChangesState.ExpandedFile storage.
// Unique explicit IDs (or unique Paths when ID is empty and does not collide
// with an explicit ID) keep their exact caller strings; duplicates are
// disambiguated by path/kind first so reordering preserves disclosure state,
// and indistinguishable duplicates or anonymous entries use isolated suffixes.
func resolveTurnChangesIdentities(files []FileChange) []string {
	n := len(files)
	if n == 0 {
		return nil
	}
	explicitIDCount := make(map[string]int, n)
	pathOnlyCount := make(map[string]int, n)
	for _, f := range files {
		if f.ID != "" {
			explicitIDCount[f.ID]++
		} else if f.Path != "" {
			pathOnlyCount[f.Path]++
		}
	}
	keys := make([]string, n)
	keyTotal := make(map[string]int, n)
	for i, f := range files {
		var key string
		switch {
		case f.ID != "":
			if explicitIDCount[f.ID] == 1 {
				key = f.ID
			} else {
				key = "\x00id:" + f.ID + "\x00path:" + f.Path + "\x00prev:" + f.PreviousPath + "\x00kind:" + strconv.Itoa(int(f.Kind))
			}
		case f.Path != "":
			if explicitIDCount[f.Path] == 0 && pathOnlyCount[f.Path] == 1 {
				key = f.Path
			} else {
				key = "\x00path:" + f.Path + "\x00prev:" + f.PreviousPath + "\x00kind:" + strconv.Itoa(int(f.Kind))
			}
		default:
			key = "\x00anon#" + strconv.Itoa(i)
		}
		keys[i] = key
		keyTotal[key]++
	}
	seen := make(map[string]int, n)
	for i, key := range keys {
		if keyTotal[key] > 1 {
			occ := seen[key]
			seen[key] = occ + 1
			keys[i] = key + "\x00occ#" + strconv.Itoa(occ)
		}
	}
	return keys
}

func cachedTurnChangesCountWidth(c *ui.Context, local *turnChangesLocal, fontKey turnChangesFontKey, files []FileChange) float32 {
	var maxAdd, maxDel uint64
	hasNumeric := false
	for _, f := range files {
		st := normalizeStatsStatus(f.Stats.Status)
		if st != StatsComplete && st != StatsPartial {
			continue
		}
		hasNumeric = true
		if f.Stats.Added > maxAdd {
			maxAdd = f.Stats.Added
		}
		if f.Stats.Deleted > maxDel {
			maxDel = f.Stats.Deleted
		}
	}
	if local.countValid &&
		local.countFont == fontKey &&
		local.countHasNumeric == hasNumeric &&
		local.countMaxAdd == maxAdd &&
		local.countMaxDel == maxDel {
		return local.countWidth
	}
	var width float32
	if hasNumeric {
		width = measureCaptionText(c, "+"+strconv.FormatUint(maxAdd, 10), 400, "tnum")
		if delW := measureCaptionText(c, "−"+strconv.FormatUint(maxDel, 10), 400, "tnum"); delW > width {
			width = delW
		}
	}
	local.countFont = fontKey
	local.countMaxAdd = maxAdd
	local.countMaxDel = maxDel
	local.countHasNumeric = hasNumeric
	local.countWidth = width
	local.countValid = true
	return width
}

func turnChangesTitle(c *ui.Context, count int, override string) string {
	if override != "" {
		return override
	}
	if count == 0 {
		return i18n.Text(c, "turnChangesEmpty", nil)
	}
	if count == 1 {
		return i18n.Text(c, "turnChangesTitleSingle", nil)
	}
	return i18n.Text(c, "turnChangesTitle", map[string]any{"count": count})
}

// TurnChanges renders a compact, read-only turn changes summary card for the
// end of a conversation turn. Key each card by its stable turn identity and
// retain state outside View. A nil state renders all files open without a
// card-level collapse or overflow toggle.
func TurnChanges(c *ui.Context, state *TurnChangesState, files []FileChange, o TurnChangesOptions) ui.Element {
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)
	disclosable := state != nil && len(files) > 0
	expanded := len(files) > 0 && (state == nil || state.Expanded)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup)
	tok.ApplyPanel(root)
	if tok.Mode == theme.AppearanceBlack {
		bracketState := theme.CornerBracketRest
		if expanded && !root.IsDisabled() {
			bracketState = theme.CornerBracketFocus
		} else if root.Hovered() && !root.IsDisabled() {
			bracketState = theme.CornerBracketHover
		}
		theme.ApplyCornerBrackets(root, tok.Radius.Card, tok.OLEDCornerSpec(false, bracketState))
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
	if expanded {
		target = 1
	}
	var progress float32
	if !local.initialized || reduced || c.WindowHidden() {
		progress = root.Jump("card-disclosure", target)
		local.initialized = true
	} else {
		progress = root.AnimateTo("card-disclosure", target, turnChangesDisclosureMotion)
	}

	return root.Children(func() {
		disabled := root.IsDisabled()
		var header ui.Element
		if disclosable {
			// The section header discloses the whole group of file rows.
			header = ui.ButtonBase(c.Key("header")).Bind(headerHandle).Expanded(expanded).Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(header, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
			header.OnClick(func() {
				state.Expanded = !state.Expanded
			})
		} else {
			header = ui.Row(c.Key("header")).Role(ui.RoleGroup)
		}
		headerBg := tok.Surface.Base
		if tok.Mode == theme.AppearanceBlack {
			headerBg = tok.Surface.Canvas
		}
		header.FillWidth().MinWidth(0).MinHeight(turnChangesHeaderMinHeight).
			Padding(7, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
			Background(headerBg).Label(title)
		if hasTotal {
			header.Value(summarizeStats(c, totalStats).prefixedValue)
		}

		if disclosable && !disabled && (header.Hovered() || header.Pressed()) {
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
			if disclosable {
				arrow, rot := icons.ChevronRight(), 90*progress
				if c.Direction() == ui.RightToLeft {
					arrow, rot = icons.ChevronLeft(), -90*progress
				}
				chevronInk := tok.Text.Muted
				if header.Hovered() || header.FocusVisible() || expanded {
					chevronInk = tok.Text.Secondary
				}
				ui.Box(c.Key("card-chevron")).Size(14, 14).Shrink(0).Center().AccessHidden(true).Children(func() {
					ui.Icon(c, arrow).Size(12, 12).TextColor(chevronInk).Rotate(rot).AccessHidden(true)
				})
			}
			iconInk := tok.Text.Tertiary
			if expanded || (disclosable && header.Hovered()) {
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
					diffStats(c.Key("stats"), totalStats, tok, tok.Diff)
				})
			}
		})

		bodyVisible := len(files) > 0 && (expanded || progress > 0)
		clip := ui.Column(c.Key("body-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY()
		bodyHadFocus := clip.FocusWithin()
		if !expanded {
			local.focusedRowKey = ""
			if bodyHadFocus && disclosable && !disabled {
				headerHandle.Focus(c)
			}
		}
		if !bodyVisible {
			if len(files) == 0 {
				cachedTurnChangesIdentities(local, files)
			}
			clip.Hidden(true)
			return
		}
		clip.Disabled(!expanded).DimDisabled(false).AccessHidden(!expanded)

		hasOverflow := state != nil && o.VisibleLimit > 0 && len(files) > o.VisibleLimit
		showingAll := state == nil || state.ShowAll
		visibleCount := len(files)
		if hasOverflow && !showingAll {
			visibleCount = o.VisibleLimit
		}
		allKeys := cachedTurnChangesIdentities(local, files)
		visibleFiles := files[:visibleCount]
		visibleKeys := allKeys[:visibleCount]

		focusedVisible, focusedFolded := false, false
		if local.focusedRowKey != "" {
			for i, key := range allKeys {
				if key != local.focusedRowKey {
					continue
				}
				if i < visibleCount {
					focusedVisible = true
				} else {
					focusedFolded = true
				}
				break
			}
		}

		fontKey := currentTurnChangesFontKey(c)
		countWidth := cachedTurnChangesCountWidth(c, local, fontKey, visibleFiles)
		hasKindColumn := false
		if !o.HideKindBadges {
			for _, f := range visibleFiles {
				if f.Kind != FileModified {
					hasKindColumn = true
					break
				}
			}
		}

		var inner ui.Element
		clip.Children(func() {
			if disclosable && expanded {
				c.OnShortcut(0, ui.KeyEscape, func() {
					state.Expanded = false
					headerHandle.Focus(c)
				})
			}
			bodyBg := tok.Surface.Subtle
			if tok.Mode == theme.AppearanceBlack {
				bodyBg = tok.Surface.Canvas
			}
			inner = ui.Column(c.Key("body-inner")).FillWidth().MinWidth(0).Shrink(0).Gap(0).
				Background(bodyBg).BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
			svc := c.Services()
			inner.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if r.W > 0 && math.Abs(float64(r.W-local.listWidth)) > 0.5 {
					local.listWidth = r.W
					svc.Invalidate()
				}
			})
			inner.Children(func() {
				iconPalette := icons.NewFileTypePalette(tok, tok.Text.Muted)
				nextFocusedRow := ""
				for i, f := range visibleFiles {
					rowKey := visibleKeys[i]
					if renderTurnChangesRow(c, state, f, rowKey, i, countWidth, hasKindColumn, local.listWidth, fontKey, o, tok, iconPalette, reduced, disabled || !expanded) {
						nextFocusedRow = rowKey
					}
				}

				footerFocused := false
				if (hasOverflow && state != nil) || o.OnOpenAll != nil {
					footerFocused = renderTurnChangesFooter(c, state, toggleMoreHandle, len(files)-visibleCount, hasOverflow, showingAll, o.OnOpenAll, tok, reduced)
				}

				// If keyboard focus lived inside a row that was externally
				// removed or folded behind VisibleLimit, recover cleanly to
				// the fold toggle (when folded) or card header (when deleted).
				if expanded && !disabled && bodyHadFocus && !footerFocused && local.focusedRowKey != "" && !focusedVisible {
					if focusedFolded && hasOverflow && state != nil {
						toggleMoreHandle.Focus(c)
					} else if disclosable {
						headerHandle.Focus(c)
					}
				}
				local.focusedRowKey = nextFocusedRow
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.2)/.8)))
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
	tok theme.Tokens,
	reduced bool,
) bool {
	footer := ui.Row(c.Key("card-footer")).FillWidth().MinWidth(0).MinHeight(turnChangesFooterMinHeight).
		Padding(theme.SpaceMicro, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	footerFocused := footer.FocusWithin()
	footer.Children(func() {
		style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
		if hasOverflow && state != nil {
			var label string
			var icon *ui.SVG
			if showingAll {
				label = i18n.Text(c, "turnChangesShowLess", nil)
				icon = icons.ChevronUp()
			} else {
				if hiddenCount == 1 {
					label = i18n.Text(c, "turnChangesShowMoreSingle", nil)
				} else {
					label = i18n.Text(c, "turnChangesShowMore", map[string]any{"count": hiddenCount})
				}
				icon = icons.ChevronDown()
			}
			toggle := button.Button(c.Key("toggle-more"), label, button.Options{
				Icon:  icon,
				Style: style,
			}).Bind(toggleMoreHandle).Height(turnChangesRowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption)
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
			}).Height(turnChangesRowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption)
			tok.ConfigureFocusRing(openAll, false).FocusRingOffset(-1)
			openAll.OnClick(onOpenAll)
		}
	})
	return footerFocused
}
