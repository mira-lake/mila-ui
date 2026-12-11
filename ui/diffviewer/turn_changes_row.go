package diffviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type turnChangesRowLocal struct {
	initialized bool
	measure     diffviewercore.RowMeasureCache
}

func currentTurnChangesFontKey(c *ui.Context, tok *theme.Tokens) diffviewercore.FontKey {
	return diffviewercore.FontKey{
		Font:     tok.Typography.UIFont,
		FontSize: tok.Typography.Body,
		Zoom:     c.Zoom(),
	}
}

// measureCaptionText returns the rounded width in DIPs for a single-line caption.
func measureCaptionText(c *ui.Context, tok *theme.Tokens, text string, weight int, features string) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     text,
		Size:     tok.Typography.Caption,
		Weight:   weight,
		Features: features,
	})
	return float32(math.Ceil(float64(w)))
}

// measureLabelText returns the rounded width in DIPs for a single-line row label.
func measureLabelText(c *ui.Context, tok *theme.Tokens, text string, weight int) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:   text,
		Size:   tok.Typography.Label,
		Weight: weight,
	})
	return float32(math.Ceil(float64(w)))
}

func changeKindBadgeInfo(c *ui.Context, f *FileChange, tok *theme.Tokens, tint theme.Tint) (glyph, tip string, ink ui.Color, show bool) {
	spec := diffviewercore.ClassifyChangeKind(diffviewercore.FileChangeKind(f.Kind), f.PreviousPath)
	if !spec.Show {
		return "", "", ui.Color{}, false
	}
	var base theme.Tone
	switch spec.Tone {
	case diffviewercore.KindToneSuccess:
		base = tok.Status.Success
	case diffviewercore.KindToneDanger:
		base = tok.Status.Danger
	case diffviewercore.KindToneInfo:
		base = tok.Status.Info
	}
	tip = i18n.Text(c, spec.TipKey, nil)
	if spec.HasPreviousPath {
		tip += " · " + i18n.Text(c, "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
	}
	return spec.Glyph, tip, tok.TintTone(base, tint).Text, true
}

func fileChangeTooltip(c *ui.Context, f *FileChange) string {
	lit, needsRenamedFrom := diffviewercore.ResolveFileTooltip(diffviewercore.FileChangeKind(f.Kind), f.Path, f.PreviousPath)
	if needsRenamedFrom {
		return i18n.Text(c, "turnChangesRenamedFrom", map[string]any{"path": f.PreviousPath})
	}
	return lit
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

func renderTurnChangesRow(c *ui.Context, env *turnChangesRowEnv, index int) bool {
	f := &env.files[index]
	rowKey := env.keys[index]
	tok := &env.tok

	c.Key(keyutil.SafeKey("tc-row-", rowKey))
	rowRoot := ui.Column(c).FillWidth().MinWidth(0).Gap(0)
	if index > 0 {
		rowRoot.BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
	}
	rowFocused := rowRoot.FocusWithin()
	local := ui.Local(rowRoot, "row-local", func() turnChangesRowLocal { return turnChangesRowLocal{} })
	rowTriggerHandle := handlepool.Local(c, rowRoot, "row-trigger")

	hasInline := env.o.RenderPreview != nil || f.Diff != nil
	canExpand := hasInline && env.state != nil
	rowOpen := canExpand && env.state.FileExpanded(rowKey)
	target := float32(0)
	if rowOpen {
		target = 1
	}
	var progress float32
	if !local.initialized || env.reduced || c.WindowHidden() {
		progress = rowRoot.Jump("row-disclosure", target)
		local.initialized = true
	} else {
		progress = rowRoot.AnimateTo("row-disclosure", target, turnChangesDisclosureMotion)
	}

	splitName, dir := diffviewercore.SplitChangePath(f.Path)
	name := diffviewercore.ResolveRowDisplayName(splitName, f.ID, index)
	tooltip := fileChangeTooltip(c, f)
	var kindGlyph, kindTip string
	var kindInk ui.Color
	var showKind bool
	if env.hasKindColumn {
		kindGlyph, kindTip, kindInk, showKind = changeKindBadgeInfo(c, f, tok, env.o.BadgeTint)
	}

	rowInteractive := !env.disabled && (canExpand || env.fallbackOpen != nil)

	nameW, dirW, displayDir, dirCut := local.measure.Resolve(
		env.fontKey,
		name,
		dir,
		env.listWidth,
		env.countWidth,
		theme.SpaceInline,
		env.trailingCount,
		env.o.HideFileIcons,
		env.hasKindColumn,
		func(s string) float32 { return measureLabelText(c, tok, s, 600) },
		func(s string) float32 { return measureCaptionText(c, tok, s, 400, "") },
	)

	rowRoot.Children(func() {
		restBg := tok.Surface.Subtle
		if rowOpen {
			restBg = tok.Surface.Base
		}
		restBg = tok.RestingSurface(restBg)
		bar := ui.Row(c.Key("bar")).FillWidth().MinWidth(0).MinHeight(diffviewercore.RowMinHeight).
			Padding(0, theme.SpaceControl).Gap(theme.SpaceInline).AlignItems(ui.Center).
			Background(restBg)
		barHovered := rowInteractive && bar.Hovered()
		if env.reduced {
			bar.Transition(ui.ElementTransition{Colors: true, Duration: -1})
		} else {
			bar.Transition(ui.ElementTransition{Colors: true, Animation: &turnChangesHoverMotion})
		}

		triggerHovered, triggerPressed, actionHovered := false, false, false

		bar.Children(func() {
			var trigger ui.Element
			if canExpand || env.fallbackOpen != nil {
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
			rowStatusText, rowSummary := resolveStatsValue(c, f.Stats)
			trigger.Grow(1).MinWidth(0).MinHeight(diffviewercore.RowMinHeight).
				Padding(theme.SpaceMicro, 0).Gap(theme.SpaceInline).
				AlignItems(ui.Center).
				Label(name).Value(rowSummary.PrefixedValue).Description(tooltip)

			if canExpand {
				state := env.state
				keyCopy := rowKey
				trigger.OnClick(func() {
					state.ToggleFile(keyCopy)
				})
			} else if env.fallbackOpen != nil {
				openFn := env.fallbackOpen
				fileCopy := *f
				trigger.OnClick(func() {
					openFn(fileCopy)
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

				if !env.o.HideFileIcons {
					ui.Box(c.Key("file-icon")).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
						env.iconPalette.DrawFile(c, f.Path, 14, env.o.IconTint)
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
				rowStats.CountWidth = env.countWidth
				if rowStats.Label == "" {
					rowStats.Label = name
				}
				ui.Row(c.Key("stats")).Shrink(0).AlignItems(ui.Center).AccessHidden(true).Children(func() {
					diffStatsWithValue(c.Key("diff-stats"), rowStats, rowStatusText, rowSummary, tok, tok.Diff)
				})

				if env.hasKindColumn {
					// Fixed narrow borderless slot between statistics and trailing actions
					// keeps both the left reading flow and right numeric columns straight.
					slot := ui.Box(c.Key("kind")).Size(diffviewercore.KindSlotWidth, 18).Shrink(0).Center().AccessHidden(true)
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
			if diffviewercore.ShouldShowRowTooltip(
				tooltip,
				dir,
				dirCut,
				nameW,
				nameEl.LayoutBounds().W,
				dirW,
				dirEl.LayoutBounds().W,
				diffviewercore.FileChangeKind(f.Kind),
				f.PreviousPath,
			) {
				trigger.Tooltip(tooltip)
			}

			if env.trailingCount > 0 {
				divider.Divider(c.Key("actions-divider"), divider.Options{
					Orientation: ui.Vertical,
					Hairline:    true,
					Length:      12,
					Decorative:  true,
				})
				ui.Row(c.Key("row-actions")).Shrink(0).Gap(2).AlignItems(ui.Center).Children(func() {
					if openDiff := env.o.OnOpenDiff; openDiff != nil {
						fileCopy := *f
						label := i18n.Text(c, "turnChangesOpenDiff", nil)
						if renderRowIconAction(c.Key("open-diff"), label+" · "+name, label, tooltip, icons.FileDiff(), tok, rowHot, env.reduced, func() {
							openDiff(fileCopy)
						}) {
							actionHovered = true
						}
					}
					if openFile := env.o.OnOpenFile; openFile != nil {
						fileCopy := *f
						label := i18n.Text(c, "turnChangesOpenFile", nil)
						if renderRowIconAction(c.Key("open-file"), label+" · "+name, label, tooltip, icons.ArrowUpRight(), tok, rowHot, env.reduced, func() {
							openFile(fileCopy)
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
				state := env.state
				keyCopy := rowKey
				c.OnShortcut(0, ui.KeyEscape, func() {
					state.SetFileExpanded(keyCopy, false)
					rowTriggerHandle.Focus(c)
				})
			}
			previewBg := tok.RestingSurface(tok.Surface.Inset)
			inner = ui.Column(c.Key("preview-inner")).FillWidth().MinWidth(0).Shrink(0).
				Padding(theme.SpaceInline, theme.SpaceControl, theme.SpaceControl).Gap(theme.SpaceInline).
				Background(previewBg).BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline)
			inner.Children(func() {
				renderTurnChangesInlinePreview(c, inner, f, env)
			})
		})
		if progress < 1 {
			clip.Height(progress * inner.LayoutBounds().H)
		}
		inner.Opacity(diffviewercore.PreviewDisclosureOpacity(progress))
	})
	return rowFocused
}

func renderRowIconAction(c *ui.Context, accessLabel, tooltip, detail string, icon *ui.SVG, tok *theme.Tokens, rowHovered, reduced bool, onClick func()) bool {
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
		b.Background(tok.Surface.Pressed).Border(theme.BorderWidthBase, tok.InsetBorder())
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

func renderTurnChangesInlinePreview(c *ui.Context, owner ui.Element, f *FileChange, env *turnChangesRowEnv) {
	if env.o.RenderPreview != nil {
		env.o.RenderPreview(*f)
	} else {
		preview := ui.Local(owner, "readonly-diff", func() readOnlyPreview { return readOnlyPreview{} })
		preview.sync(f.Diff)
		DiffViewer(c.Key("inline-diff"), &preview.diff, Options{
			Height:     diffviewercore.ResolvePreviewHeight(env.o.PreviewHeight),
			Style:      env.o.Style,
			ColorMode:  env.o.ColorMode,
			Theme:      env.o.Theme,
			HideHeader: true,
			HideStatus: true,
			Controls:   false,
		})
	}

	hasFooterActions := env.o.OnOpenFile != nil || env.o.OnOpenDiff != nil
	caption := fileChangeTooltip(c, f)
	if !hasFooterActions && caption == "" {
		return
	}
	tok := &env.tok
	ui.Row(c.Key("preview-footer")).FillWidth().MinWidth(0).Gap(theme.SpaceInline).
		Padding(theme.SpaceMicro, 0, 0).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Text(c.Key("full-path"), caption).FontSize(tok.Typography.Micro).TextColor(tok.Text.Muted).
			Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(caption)
		if hasFooterActions {
			ui.Row(c.Key("preview-actions")).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
				style := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: env.reduced}
				if openFile := env.o.OnOpenFile; openFile != nil {
					fileCopy := *f
					button.Button(c.Key("preview-open-file"), i18n.Text(c, "turnChangesOpenFile", nil), button.Options{
						Icon:  icons.ArrowUpRight(),
						Style: style,
					}).Height(diffviewercore.RowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption).OnClick(func() {
						openFile(fileCopy)
					})
				}
				if openDiff := env.o.OnOpenDiff; openDiff != nil {
					fileCopy := *f
					button.Button(c.Key("preview-open-diff"), i18n.Text(c, "turnChangesOpenDiff", nil), button.Options{
						Icon:  icons.FileDiff(),
						Style: style,
					}).Height(diffviewercore.RowActionSize).Padding(0, theme.SpaceInline).FontSize(tok.Typography.Caption).OnClick(func() {
						openDiff(fileCopy)
					})
				}
			})
		}
	})
}
