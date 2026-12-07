package diffviewer

import (
	"fmt"
	"hash/fnv"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	turnChangesDefaultPreviewHeight float32 = 220
	turnChangesRowMinHeight         float32 = 36
	turnChangesRowActionSize        float32 = 24
	turnChangesKindSlotWidth        float32 = 18
	turnChangesNarrowDirCutoff      float32 = 360
)

type turnChangesRowLocal struct {
	initialized     bool
	font            turnChangesFontKey
	nameValid       bool
	name            string
	nameW           float32
	dirValid        bool
	dir             string
	dirW            float32
	dirCompactValid bool
	dirBudget       float32
	displayDir      string
	dirCut          bool
}

func turnChangesSafeRowKey(raw string) string {
	clean := len(raw) > 0 && len(raw) <= 48 && !strings.ContainsAny(raw, "\x00\r\n{}")
	if clean {
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] == 0x7f {
				clean = false
				break
			}
		}
	}
	if clean {
		return "tc-row-k-" + raw
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(raw))
	return fmt.Sprintf("tc-row-h-%016x", h.Sum64())
}

func changeKindBadgeInfo(c *ui.Context, f FileChange, tok theme.Tokens, tint theme.Tint) (glyph, tip string, ink ui.Color, show bool) {
	var base theme.Tone
	switch f.Kind {
	case FileAdded:
		glyph, tip, base = "A", i18n.Text(c, "turnChangesAdded", nil), tok.Status.Success
	case FileDeleted:
		glyph, tip, base = "D", i18n.Text(c, "turnChangesDeleted", nil), tok.Status.Danger
	case FileRenamed:
		glyph, tip, base = "R", i18n.Text(c, "turnChangesRenamed", nil), tok.Status.Info
		if f.PreviousPath != "" {
			tip += " · " + i18n.Text(c, "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
		}
	default:
		return "", "", ui.Color{}, false
	}
	return glyph, tip, tok.TintTone(base, tint).Text, true
}

func fileChangeTooltip(c *ui.Context, f FileChange) string {
	if f.Kind == FileRenamed && f.PreviousPath != "" {
		if f.Path != "" {
			return f.PreviousPath + " → " + f.Path
		}
		return i18n.Text(c, "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
	}
	return f.Path
}

func resolvePreviewHeight(h float32) float32 {
	if !(h > 0) || math.IsInf(float64(h), 0) || math.IsNaN(float64(h)) {
		return turnChangesDefaultPreviewHeight
	}
	return h
}

type readOnlyPreview struct {
	diff           editor.DiffState
	srcOld, srcNew *editor.Buffer
}

func (p *readOnlyPreview) sync(src *editor.DiffState) {
	dst := &p.diff
	// DiffViewer owns the empty buffer for a missing side until the caller
	// replaces that side. Reassigning nil would reset the reading position.
	if p.srcOld != src.Old {
		p.srcOld, dst.Old = src.Old, src.Old
	}
	if p.srcNew != src.New {
		p.srcNew, dst.New = src.New, src.New
	}
	dst.Layout = src.Layout
	dst.SplitPercent = src.SplitPercent
	dst.Inline = src.Inline
	dst.Indicators = src.Indicators
	dst.ContextLines = src.ContextLines
	dst.ExpansionLines = src.ExpansionLines
	dst.ExpandUnchanged = src.ExpandUnchanged
	dst.NoBackground = src.NoBackground
	dst.NoLineNumbers = src.NoLineNumbers
	dst.Wrap = src.Wrap
	dst.FitContent = src.FitContent
	dst.ScrollPastEnd = src.ScrollPastEnd
	dst.KeepScrollbars = src.KeepScrollbars
	dst.NoScrollbars = src.NoScrollbars
	dst.Font = src.Font
	dst.LineHeight = src.LineHeight
	dst.TabSize = src.TabSize
	dst.Annotations = src.Annotations
	dst.RenderAnnotation = src.RenderAnnotation
	dst.RenderSeparator = src.RenderSeparator
	dst.RenderFindBar = src.RenderFindBar
	dst.RenderGoToLine = src.RenderGoToLine
	dst.Editable = false
	dst.HunkActions = false
	dst.Bindings = nil
	dst.LineSelection = false
	dst.OnLineSelection = nil
	dst.OnGutterButton = nil
	dst.RenderHunkActions = nil
	dst.RenderGutterButton = nil
}

func cachedRowMeasurements(
	c *ui.Context,
	local *turnChangesRowLocal,
	fontKey turnChangesFontKey,
	name, dir string,
	listWidth, countWidth float32,
	trailingCount int,
	hideFileIcons, hasKindColumn bool,
) (nameW, dirW float32, displayDir string, dirCut bool) {
	if local.font != fontKey {
		local.font = fontKey
		local.nameValid = false
		local.dirValid = false
		local.dirCompactValid = false
	}
	if !local.nameValid || local.name != name {
		local.name = name
		local.nameW = measureLabelText(c, name, 600)
		local.nameValid = true
		local.dirCompactValid = false
	}
	nameW = local.nameW

	if dir == "" {
		local.dir = ""
		local.dirW = 0
		local.dirValid = true
		local.displayDir = ""
		local.dirCut = false
		local.dirCompactValid = true
		return nameW, 0, "", false
	}
	if !local.dirValid || local.dir != dir {
		local.dir = dir
		local.dirW = measureCaptionText(c, dir, 400, "")
		local.dirValid = true
		local.dirCompactValid = false
	}
	dirW = local.dirW

	dirBudget := float32(-1)
	if listWidth > 0 {
		if listWidth < turnChangesNarrowDirCutoff {
			dirBudget = max(float32(56), listWidth*0.24)
		} else {
			fixedW := float32(28) + nameW + countWidth*2 + float32(trailingCount)*28 + 48
			if !hideFileIcons {
				fixedW += 20
			}
			if hasKindColumn {
				fixedW += turnChangesKindSlotWidth + theme.SpaceInline
			}
			dirBudget = max(float32(0), listWidth-fixedW)
		}
	}
	if !local.dirCompactValid || math.Abs(float64(local.dirBudget-dirBudget)) > 0.5 {
		local.dirBudget = dirBudget
		if dirBudget < 0 {
			local.displayDir = dir
			local.dirCut = false
		} else {
			local.displayDir, local.dirCut = compactDirectoryPath(c, dir, dirW, dirBudget)
		}
		local.dirCompactValid = true
	}
	return nameW, dirW, local.displayDir, local.dirCut
}

func renderTurnChangesRow(
	c *ui.Context,
	state *TurnChangesState,
	f FileChange,
	rowKey string,
	index int,
	countWidth float32,
	hasKindColumn bool,
	listWidth float32,
	fontKey turnChangesFontKey,
	o TurnChangesOptions,
	tok theme.Tokens,
	iconPalette icons.FileTypePalette,
	reduced bool,
	disabled bool,
) bool {
	c.Key(turnChangesSafeRowKey(rowKey))
	rowRoot := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if index > 0 {
		rowRoot.BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	}
	rowFocused := rowRoot.FocusWithin()
	local := ui.Local(rowRoot, "row-local", func() turnChangesRowLocal { return turnChangesRowLocal{} })
	rowTriggerHandle := handlepool.Local(c, rowRoot, "row-trigger")

	hasInline := o.RenderPreview != nil || f.Diff != nil
	canExpand := hasInline && state != nil
	rowOpen := canExpand && state.FileExpanded(rowKey)
	target := float32(0)
	if rowOpen {
		target = 1
	}
	var progress float32
	if !local.initialized || reduced || c.WindowHidden() {
		progress = rowRoot.Jump("row-disclosure", target)
		local.initialized = true
	} else {
		progress = rowRoot.AnimateTo("row-disclosure", target, turnChangesDisclosureMotion)
	}

	name, dir := splitChangePath(f.Path)
	if name == "" {
		if f.ID != "" {
			name = f.ID
		} else {
			name = "#" + strconv.Itoa(index+1)
		}
	}
	tooltip := fileChangeTooltip(c, f)
	var kindGlyph, kindTip string
	var kindInk ui.Color
	var showKind bool
	if hasKindColumn {
		kindGlyph, kindTip, kindInk, showKind = changeKindBadgeInfo(c, f, tok, o.BadgeTint)
	}

	fallbackAction := o.OnOpenDiff
	if fallbackAction == nil {
		fallbackAction = o.OnOpenFile
	}
	rowInteractive := !disabled && (canExpand || fallbackAction != nil)

	trailingCount := 0
	if o.OnOpenDiff != nil {
		trailingCount++
	}
	if o.OnOpenFile != nil {
		trailingCount++
	}

	nameW, dirW, displayDir, dirCut := cachedRowMeasurements(
		c, local, fontKey, name, dir, listWidth, countWidth, trailingCount, o.HideFileIcons, hasKindColumn,
	)

	rowRoot.Children(func() {
		restBg := tok.Surface.Subtle
		if tok.Mode == theme.AppearanceBlack {
			restBg = tok.Surface.Canvas
		} else if rowOpen {
			restBg = tok.Surface.Base
		}
		bar := ui.Row(c.Key("bar")).FillWidth().MinWidth(0).MinHeight(turnChangesRowMinHeight).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
			Background(restBg)
		barHovered := rowInteractive && bar.Hovered()
		if reduced {
			bar.Transition(ui.ElementTransition{Colors: true, Duration: -1})
		} else {
			bar.Transition(ui.ElementTransition{Colors: true, Animation: &turnChangesHoverMotion})
		}

		triggerHovered, triggerPressed, actionHovered := false, false, false

		bar.Children(func() {
			var trigger ui.Element
			if canExpand || fallbackAction != nil {
				// The row trigger spans the file summary while its actions stay separate.
				trigger = ui.ButtonBase(c.Key("trigger")).Bind(rowTriggerHandle).Cursor(ui.CursorPointer)
				if canExpand {
					trigger.Expanded(rowOpen)
				}
				tok.ConfigureFocusRing(trigger, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 1)
				triggerHovered = rowInteractive && trigger.Hovered()
				triggerPressed = rowInteractive && trigger.Pressed()
			} else {
				trigger = ui.Row(c.Key("trigger")).Role(ui.RoleGroup)
			}
			rowHot := barHovered || triggerHovered
			trigger.Grow(1).MinWidth(0).MinHeight(turnChangesRowMinHeight).
				Padding(theme.SpaceMicro, 0).Gap(theme.SpaceInline).
				AlignItems(ui.Center).
				Label(name).Value(summarizeStats(c, f.Stats).prefixedValue).Description(tooltip)

			if canExpand {
				keyCopy := rowKey
				trigger.OnClick(func() {
					state.ToggleFile(keyCopy)
				})
			} else if fallbackAction != nil {
				fileCopy := f
				trigger.OnClick(func() {
					fallbackAction(fileCopy)
				})
			}

			var nameEl, dirEl ui.Element
			trigger.Children(func() {
				// Reserve a uniform leading marker slot so filenames and file-type
				// icons remain vertically aligned across expandable and non-text rows.
				ui.Box(c.Key("chevron-slot")).Size(14, 14).Shrink(0).Center().AccessHidden(true).Children(func() {
					if canExpand {
						arrow, rot := icons.ChevronRight(), 90*progress
						if c.Direction() == ui.RightToLeft {
							arrow, rot = icons.ChevronLeft(), -90*progress
						}
						ink := tok.Text.Muted
						if rowHot || trigger.FocusVisible() || rowOpen {
							ink = tok.Text.Primary
						}
						ui.Icon(c, arrow).Size(12, 12).TextColor(ink).Rotate(rot).AccessHidden(true)
					} else {
						ui.Box(c).Size(4, 4).Radius(theme.RadiusPill).Background(tok.Border.Strong).AccessHidden(true)
					}
				})

				if !o.HideFileIcons {
					ui.Box(c.Key("file-icon")).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
						iconPalette.DrawFile(c, f.Path, 14, o.IconTint)
					})
				}

				dirInk := tok.Text.Muted
				if rowHot || rowOpen {
					dirInk = tok.Text.Secondary
				}
				ui.Row(c.Key("identity")).Grow(1).MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
					nameEl = ui.Text(c.Key("name"), name).FontSize(tok.Typography.Label).FontWeight(600).
						TextColor(tok.Text.Primary).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)
					if displayDir != "" {
						nameEl.Shrink(0).MaxWidthPercent(70)
						dirEl = ui.Text(c.Key("dir"), displayDir).FontSize(tok.Typography.Caption).
							TextColor(dirInk).Grow(1).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").AccessHidden(true)
					} else {
						nameEl.Grow(1).Shrink(1)
					}
				})

				rowStats := f.Stats
				rowStats.Variant = StatsNumbers
				rowStats.CountWidth = countWidth
				if rowStats.Label == "" {
					rowStats.Label = name
				}
				ui.Row(c.Key("stats")).Shrink(0).AlignItems(ui.Center).AccessHidden(true).Children(func() {
					diffStats(c.Key("diff-stats"), rowStats, tok, tok.Diff)
				})

				if hasKindColumn {
					// Fixed narrow borderless slot between statistics and trailing actions
					// keeps both the left reading flow and right numeric columns straight.
					slot := ui.Box(c.Key("kind")).Size(turnChangesKindSlotWidth, 18).Shrink(0).Center().AccessHidden(true)
					if showKind {
						slot.Tooltip(kindTip).Children(func() {
							ui.Text(c, kindGlyph).FontSize(tok.Typography.Micro).FontWeight(600).FontFeatures("tnum").
								TextColor(kindInk).SingleLine().AccessHidden(true)
						})
					}
				}
			})

			// Attach a path tooltip whenever the directory or filename is shortened
			// (by compaction or visual ellipsis) or when renamed, avoiding noisy
			// popups on already-complete rows.
			nameCut := nameEl.LayoutBounds().W > 0 && nameW > nameEl.LayoutBounds().W+0.5
			dirLayoutCut := dir != "" && dirEl.LayoutBounds().W > 0 && dirW > dirEl.LayoutBounds().W+0.5
			if tooltip != "" && (dirCut || dirLayoutCut || nameCut || (f.Kind == FileRenamed && f.PreviousPath != "")) {
				trigger.Tooltip(tooltip)
			}

			if trailingCount > 0 {
				divider.Divider(c.Key("actions-divider"), divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      12,
					Decorative:  true,
				})
				ui.Row(c.Key("row-actions")).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
					if o.OnOpenDiff != nil {
						fileCopy := f
						label := i18n.Text(c, "turnChangesOpenDiff", nil)
						if renderRowIconAction(c.Key("open-diff"), label+" · "+name, label, tooltip, icons.FileDiff(), tok, rowHot, reduced, func() {
							o.OnOpenDiff(fileCopy)
						}) {
							actionHovered = true
						}
					}
					if o.OnOpenFile != nil {
						fileCopy := f
						label := i18n.Text(c, "turnChangesOpenFile", nil)
						if renderRowIconAction(c.Key("open-file"), label+" · "+name, label, tooltip, icons.ArrowUpRight(), tok, rowHot, reduced, func() {
							o.OnOpenFile(fileCopy)
						}) {
							actionHovered = true
						}
					}
				})
			}
		})

		// Apply full-bleed edge-to-edge hover/press styling on the entire row bar
		// so trailing icons stay visually unified with the row between hairlines.
		if barHovered || triggerHovered || actionHovered || triggerPressed {
			fill := tok.Surface.Hover
			if triggerPressed {
				fill = tok.Surface.Pressed
			}
			bar.Background(fill)
		}

		previewVisible := canExpand && (rowOpen || progress > 0)
		clip := ui.Column(c.Key("preview-clip")).FillWidth().MinWidth(0).Shrink(0).Gap(0).ClipY()
		if !rowOpen && clip.FocusWithin() {
			rowTriggerHandle.Focus(c)
		}
		if !previewVisible {
			clip.Hidden(true)
			return
		}
		clip.Disabled(!rowOpen).DimDisabled(false).AccessHidden(!rowOpen)
		var inner ui.Element
		clip.Children(func() {
			if rowOpen {
				keyCopy := rowKey
				c.OnShortcut(0, ui.KeyEscape, func() {
					state.SetFileExpanded(keyCopy, false)
					rowTriggerHandle.Focus(c)
				})
			}
			previewBg := tok.Surface.Inset
			if tok.Mode == theme.AppearanceBlack {
				previewBg = tok.Surface.Canvas
			}
			inner = ui.Column(c.Key("preview-inner")).FillWidth().MinWidth(0).Shrink(0).
				Padding(theme.SpaceInline, theme.SpaceControl, theme.SpaceControl).Gap(theme.SpaceInline).
				Background(previewBg).BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
			inner.Children(func() {
				renderTurnChangesInlinePreview(c, inner, f, o, tok, reduced)
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(max(0, min(1, (progress-.15)/.85)))
	})
	return rowFocused
}

func renderRowIconAction(c *ui.Context, accessLabel, tooltip, detail string, icon *ui.SVG, tok theme.Tokens, rowHovered, reduced bool, onClick func()) bool {
	b := button.IconButton(c, tooltip, icon, button.Style{
		Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced,
	}).Cursor(ui.CursorPointer).Label(accessLabel).FocusRingOffset(-1)
	if detail != "" {
		b.Description(detail)
	}
	if reduced {
		b.Transition(ui.ElementTransition{Colors: true, Duration: -1})
	} else {
		b.Transition(ui.ElementTransition{Colors: true, Animation: &turnChangesHoverMotion})
	}

	active := !b.IsDisabled()
	hovered := active && b.Hovered()
	pressed := active && b.Pressed()
	ink := tok.Text.Muted
	if rowHovered {
		ink = tok.Text.Secondary
	}
	switch {
	case pressed:
		b.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Border.Control)
		ink = tok.Text.Primary
	case hovered:
		// Step one surface tier above the full-bleed row hover fill so the icon
		// target remains distinctly elevated inside a hovered row.
		edge := tok.Border.Subtle
		if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
			edge = tok.Border.Base
		}
		b.Background(tok.Surface.Pressed).Border(theme.BorderWidthBase, edge)
		ink = tok.Text.Primary
	case b.FocusVisible():
		ink = tok.Text.Primary
	}
	if active {
		b.TextColor(ink)
	}
	b.OnClick(onClick)
	return hovered || pressed
}

func renderTurnChangesInlinePreview(c *ui.Context, owner ui.Element, f FileChange, o TurnChangesOptions, tok theme.Tokens, reduced bool) {
	if o.RenderPreview != nil {
		o.RenderPreview(c, f)
	} else {
		preview := ui.Local(owner, "readonly-diff", func() readOnlyPreview { return readOnlyPreview{} })
		preview.sync(f.Diff)
		DiffViewer(c.Key("inline-diff"), &preview.diff, Options{
			Height:     resolvePreviewHeight(o.PreviewHeight),
			Style:      o.Style,
			ColorMode:  o.ColorMode,
			Theme:      o.Theme,
			HideHeader: true,
			HideStatus: true,
			Controls:   false,
		})
	}

	hasFooterActions := o.OnOpenFile != nil || o.OnOpenDiff != nil
	caption := fileChangeTooltip(c, f)
	if !hasFooterActions && caption == "" {
		return
	}
	ui.Row(c.Key("preview-footer")).FillWidth().MinWidth(0).Gap(theme.SpaceInline).
		Padding(theme.SpaceMicro, 0, 0).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Text(c.Key("full-path"), caption).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).
			Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(caption)
		if hasFooterActions {
			ui.Row(c.Key("preview-actions")).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
				if o.OnOpenFile != nil {
					fileCopy := f
					button.Button(c.Key("preview-open-file"), i18n.Text(c, "turnChangesOpenFile", nil), button.Options{
						Icon:  icons.ArrowUpRight(),
						Style: style,
					}).Height(turnChangesRowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption).OnClick(func() {
						o.OnOpenFile(fileCopy)
					})
				}
				if o.OnOpenDiff != nil {
					fileCopy := f
					button.Button(c.Key("preview-open-diff"), i18n.Text(c, "turnChangesOpenDiff", nil), button.Options{
						Icon:  icons.FileDiff(),
						Style: style,
					}).Height(turnChangesRowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption).OnClick(func() {
						o.OnOpenDiff(fileCopy)
					})
				}
			})
		}
	})
}
