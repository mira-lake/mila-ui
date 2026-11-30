package pathpicker

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type rowActions struct {
	onSelect   func(item rankedItem)
	onDrill    func(item rankedItem)
	onConfirm  func(item rankedItem)
	onFavorite func(item rankedItem)
	available  func() bool
}

func renderEntryRow(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	iconPalette icons.FileTypePalette,
	item rankedItem,
	isActive bool,
	compact bool,
	act rowActions,
) bool {
	entry := item.entry
	disabled := o.Disabled || !item.selectable
	rowKey := "entry-" + entry.Path
	if entry.Path == "" {
		rowKey = "entry-" + entry.Name
	}

	c.Key(rowKey)
	rowH := entryRowHeight
	if compact {
		rowH = compactRowHeight
	}
	row := ui.Row(c).FillWidth().MinWidth(0).Height(rowH).Shrink(0).
		Padding(3, 8, 3, 10).AlignItems(ui.Center).Gap(6).KeepFocus()
	rowHovered := row.Hovered()
	rowPressed := row.Pressed()

	styleSelectableRow(c, tok, row, isActive && item.selectable, rowHovered, rowPressed, disabled)
	if isActive && state.scrollToActive {
		row.ScrollIntoView()
	}

	// Track whether a double-click fired during this frame so the single-click
	// handler does not revert a drill-down or immediate file confirmation.
	handledDouble := false

	row.Children(func() {
		c.Key("main")
		mainBtn := ui.ButtonBase(c).
			Grow(1).MinWidth(0).MinHeight(26).
			AlignItems(ui.Center).Justify(ui.Start).Gap(8).
			Role(ui.RoleOption).Label(entry.Name).
			AccessSelected(isActive && item.selectable).
			Disabled(disabled).DimDisabled(false).
			KeepFocus().TabStop(false)
		if !disabled {
			mainBtn.Cursor(ui.CursorPointer)
		}
		if entry.GitBranch != "" {
			mainBtn.Description(entry.GitBranch)
		}

		// Check double-click on folders (drill in) and files (confirm in ModeFile).
		if !disabled && !clipped(mainBtn) && mainBtn.DoubleClicked() {
			if act.available == nil || act.available() {
				handledDouble = true
				if entry.IsDir {
					if act.onDrill != nil {
						act.onDrill(item)
					}
				} else if o.Mode == ModeFile && act.onConfirm != nil {
					act.onConfirm(item)
				}
			}
		}

		mainBtn.Children(func() {
			// Context rows are non-selectable, so disabled covers both disabled
			// and context rows and keeps their icons at 0% neutral monochrome.
			iconTint := o.IconTint
			if disabled {
				iconTint = theme.TintPercent(0)
			}
			if entry.IsDir {
				iconPalette.DrawFolder(c, isActive && !disabled, 15, iconTint)
			} else {
				iconPalette.DrawFile(c, entry.Name, 15, iconTint)
			}

			renderHighlightedName(c, tok, entry.Name, item.spans, isActive && item.selectable, disabled)

			if entry.IsDir && (entry.GitRepo || entry.GitBranch != "") {
				renderGitBadge(c, tok, entry.GitBranch, isActive || rowHovered)
			}

			if item.contextRow {
				ui.Text(c, i18n.Text(c, "pathPickerContextFileHint", nil)).
					FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).SingleLine().Shrink(0).AccessHidden(true)
			}
		})

		onVisibleClick(mainBtn, func() {
			if handledDouble || disabled {
				return
			}
			if act.available != nil && !act.available() {
				return
			}
			if act.onSelect != nil {
				act.onSelect(item)
			}
		})

		// Compact tabular file size in file-selection mode.
		if !entry.IsDir && o.Mode == ModeFile && (entry.Size > 0 || entry.SizeKnown) {
			if sz := pathcore.FormatCompactSize(entry.Size); sz != "" {
				ui.Text(c, sz).FontSize(tok.Typography.Micro).FontFeatures("tnum").
					TextColor(tok.Text.Muted).SingleLine().Shrink(0).AccessHidden(true)
			}
		}

		// Restrained favorite star toggle on directories: visible at rest when
		// starred, otherwise revealed only on row hover or active highlight.
		if entry.IsDir && o.OnToggleFavorite != nil && !o.Disabled {
			showStar := item.favorite || rowHovered || isActive
			if showStar {
				renderFavoriteButton(c, tok, entry.Name, item.favorite, func() {
					if act.available != nil && !act.available() {
						return
					}
					if act.onFavorite != nil {
						act.onFavorite(item)
					}
				})
			}
		}

		// Inline Tab▸ drill-in button on directory rows.
		if entry.IsDir && !disabled && act.onDrill != nil {
			renderDrillButton(c, tok, isActive, rowHovered, func() {
				if act.available != nil && !act.available() {
					return
				}
				act.onDrill(item)
			})
		}
	})

	return rowHovered && item.selectable
}

func renderHighlightedName(
	c *ui.Context,
	tok theme.Tokens,
	name string,
	spans []pathcore.MatchSpan,
	active bool,
	muted bool,
) {
	baseColor := tok.Text.Primary
	baseWeight := 500
	if muted {
		baseColor = tok.Text.Muted
		baseWeight = 400
	} else if active {
		baseWeight = 600
	}

	if len(spans) == 0 {
		ui.Text(c, name).FontSize(tok.Typography.Label).FontWeight(baseWeight).
			TextColor(baseColor).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
		return
	}

	if !utf8.ValidString(name) {
		name = string([]rune(name))
	}
	runeIndex, byteIndex := 0, 0
	byteOffset := func(target int) int {
		for runeIndex < target && byteIndex < len(name) {
			_, size := utf8.DecodeRuneInString(name[byteIndex:])
			byteIndex += size
			runeIndex++
		}
		return byteIndex
	}
	rich := make([]ui.Span, 0, len(spans)*2+1)
	matchInk := tok.Selection.Mark
	if muted {
		matchInk = tok.Text.Secondary
	}
	pos := 0
	for _, sp := range spans {
		start := byteOffset(sp.Start)
		end := byteOffset(sp.End)
		if start > pos {
			rich = append(rich, ui.Span{
				Text:   name[pos:start],
				Color:  baseColor,
				Weight: baseWeight,
			})
		}
		if end > start {
			spn := ui.Span{
				Text:   name[start:end],
				Color:  matchInk,
				Weight: 700,
			}
			if tok.Mode != theme.AppearanceBlack && !muted {
				spn.Background = tok.Selection.TextSurface
			}
			rich = append(rich, spn)
		}
		pos = end
	}
	if pos < len(name) {
		rich = append(rich, ui.Span{
			Text:   name[pos:],
			Color:  baseColor,
			Weight: baseWeight,
		})
	}
	ui.RichText(c, rich...).FontSize(tok.Typography.Label).
		SingleLine().MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
}

func renderGitBadge(c *ui.Context, tok theme.Tokens, branch string, emphasized bool) {
	label := strings.TrimSpace(branch)
	if label == "" {
		label = "git"
	}
	tone := tok.Accent.Teal
	bg := neutralFace(tok, tok.Surface.Hover)
	edge := tok.Border.Subtle
	ink := tok.Text.Muted
	iconInk := tone.Mark
	if emphasized {
		bg = neutralFace(tok, tone.Surface)
		edge = tone.Border
		ink = tone.Text
	}
	if tok.Mode == theme.AppearanceBlack {
		edge = tok.Border.Subtle
		if emphasized {
			edge = tone.Border
		}
	}
	c.Key("git-badge")
	ui.Row(c).Shrink(0).MaxWidth(120).Height(20).Padding(0, 6).Gap(3).
		AlignItems(ui.Center).Radius(tok.Radius.Small).
		Background(bg).Border(theme.BorderWidthBase, edge).AccessHidden(true).Children(func() {
		ui.Icon(c, icons.GitBranch()).Size(10.5, 10.5).TextColor(iconInk).Shrink(0)
		ui.Text(c, label).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(500).
			TextColor(ink).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
	})
}

func renderFavoriteButton(c *ui.Context, tok theme.Tokens, name string, favorited bool, onClick func()) {
	c.Key("favorite")
	labelKey := "pathPickerAddFavorite"
	if favorited {
		labelKey = "pathPickerRemoveFavorite"
	}
	label := i18n.Text(c, labelKey, nil)
	btn := ui.ButtonBase(c).Size(24, 24).Radius(tok.Radius.Small).Shrink(0).
		AlignItems(ui.Center).Justify(ui.Center).
		Label(label + " " + name).Tooltip(label).
		AccessSelected(favorited).KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
	ink := tok.Text.Muted
	if favorited {
		ink = tok.Accent.Amber.Mark
	}
	if btn.Hovered() {
		btn.Background(neutralFace(tok, tok.Surface.Base)).Border(theme.BorderWidthBase, tok.Border.Subtle)
		if !favorited {
			ink = tok.Accent.Amber.Mark
		}
	} else if favorited {
		btn.Background(ui.Transparent)
	}
	oledControl(tok, btn, false, false, tok.Radius.Small)
	btn.Children(func() {
		ui.Icon(c, icons.Star()).Size(13, 13).TextColor(ink).AccessHidden(true)
	})
	onVisibleClick(btn, onClick)
}

func renderDrillButton(c *ui.Context, tok theme.Tokens, isActive, rowHovered bool, onClick func()) {
	c.Key("open-folder")
	label := i18n.Text(c, "pathPickerOpenFolder", nil)
	drill := ui.ButtonBase(c).MinWidth(24).Height(24).Radius(tok.Radius.Small).
		AlignItems(ui.Center).Justify(ui.Center).Gap(3).Shrink(0).
		Label(label).Tooltip(label).KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
	if isActive {
		drill.Padding(0, 4, 0, 6)
	} else {
		drill.Padding(0, 5)
	}
	ink := tok.Text.Muted
	switch {
	case drill.Hovered():
		drill.Background(neutralFace(tok, tok.Surface.Base)).Border(theme.BorderWidthBase, tok.Border.Control)
		ink = tok.Text.Primary
	case isActive:
		drill.Background(neutralFace(tok, tok.Surface.Base)).Border(theme.BorderWidthBase, tok.Border.Control)
		ink = tok.Text.Secondary
	case rowHovered:
		drill.Background(neutralFace(tok, tok.Surface.Hover))
		ink = tok.Text.Secondary
	default:
		ink = tok.Text.Tertiary
	}
	oledControl(tok, drill, isActive, false, tok.Radius.Small)
	drill.Children(func() {
		if isActive {
			ui.Text(c, "Tab").FontSize(tok.Typography.Micro).FontWeight(500).
				TextColor(ink).SingleLine().AccessHidden(true)
		}
		ui.Icon(c, forwardChevron(c.Direction())).Size(13, 13).TextColor(ink).AccessHidden(true)
	})
	onVisibleClick(drill, onClick)
}

func renderLoadingSkeleton(c *ui.Context, tok theme.Tokens, reduced bool, compact bool) {
	rows := 5
	if compact {
		rows = 3
	}
	c.Key("loading-state")
	ui.Column(c).FillWidth().Padding(8, 8).Gap(6).Role(ui.RoleStatus).
		Label(i18n.Text(c, "pathPickerLoading", nil)).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(2, 4, 6, 4).Children(func() {
			spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: reduced}).AccessHidden(true)
			ui.Text(c, i18n.Text(c, "pathPickerLoading", nil)).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		})
		widths := []float32{168, 220, 144, 196, 158}
		skelStyle := skeleton.Style{Animation: skeleton.Shimmer, ReduceMotion: reduced}
		for i := range rows {
			c.Key(i)
			ui.Row(c).FillWidth().Height(entryRowHeight).Padding(0, 8).AlignItems(ui.Center).Gap(10).Children(func() {
				skeleton.Block(c, skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  16,
					Height: 16,
					Radius: tok.Radius.Small,
				}).Shrink(0)
				skeleton.Block(c, skeleton.BlockOptions{
					Style:  skelStyle,
					Width:  widths[i%len(widths)],
					Height: 12,
					Radius: tok.Radius.Small,
				})
			})
		}
	})
}

type statusCardSpec struct {
	icon            *ui.SVG
	tone            theme.Tone
	title           string
	detail          string
	errorText       string
	pathPreview     string
	primaryLabel    string
	primaryAction   func()
	primaryBusy     bool
	primaryDisabled bool
	secondLabel     string
	secondAction    func()
}

func renderStatusCard(c *ui.Context, tok theme.Tokens, spec statusCardSpec, reduced, compact bool, available func() bool) {
	padV := float32(28)
	if compact {
		padV = 14
	}
	c.Key("status-card")
	ui.Column(c).FillWidth().MinWidth(0).Padding(padV, 16).Gap(10).
		AlignItems(ui.Center).Justify(ui.Center).Role(ui.RoleStatus).Children(func() {
		if spec.icon != nil {
			wellSize := float32(36)
			iconSize := float32(18)
			if compact {
				wellSize = 30
				iconSize = 15
			}
			well := ui.Box(c).Size(wellSize, wellSize).Center().Radius(tok.Radius.Card).AccessHidden(true)
			tok.ApplyIconWell(well, spec.tone.Mark)
			well.Children(func() {
				ui.Icon(c, spec.icon).Size(iconSize, iconSize).TextColor(tok.IconWellGlyph(spec.tone.Mark))
			})
		}

		ui.Column(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			ui.Text(c, spec.title).FontSize(tok.Typography.Label).FontWeight(600).
				TextColor(tok.Text.Primary).TextAlign(ui.Center)
			if spec.detail != "" {
				ui.Text(c, spec.detail).FontSize(tok.Typography.Caption).
					TextColor(tok.Text.Muted).LineHeight(theme.LineHeightCaption).TextAlign(ui.Center)
			}
			if spec.pathPreview != "" {
				ui.Row(c).MaxWidthPercent(96).Padding(3, 8).Radius(tok.Radius.Small).
					Background(neutralFace(tok, spec.tone.Surface)).Border(theme.BorderWidthBase, spec.tone.Border).
					Children(func() {
						ui.Text(c, spec.pathPreview).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(500).
							TextColor(spec.tone.Text).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
					})
			}
			if spec.errorText != "" {
				ui.Text(c, spec.errorText).Role(ui.RoleAlert).FontSize(tok.Typography.Caption).
					TextColor(tok.Status.Danger.Text).LineHeight(theme.LineHeightCaption).TextAlign(ui.Center)
			}
		})

		if spec.primaryAction != nil || spec.secondAction != nil {
			ui.Row(c).Wrap().Gap(8).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
				action := func(key, label string, variant button.Variant, busy, disabled bool, run func()) {
					if run == nil {
						return
					}
					c.Key(key)
					btn := button.Button(c, label, button.Options{Style: button.Style{
						Variant: variant, Size: button.Small, Busy: busy, Disabled: disabled, ReduceMotion: reduced,
					}})
					onVisibleClick(btn, func() {
						if available == nil || available() {
							run()
						}
					})
				}
				action("status-primary", spec.primaryLabel, button.Neutral, spec.primaryBusy, spec.primaryDisabled, spec.primaryAction)
				action("status-secondary", spec.secondLabel, button.Quiet, false, false, spec.secondAction)
			})
		}
	})
}
