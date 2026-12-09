package filetree

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *treeView) fileRow(
	c *ui.Context,
	key Item,
	docked bool,
	origApp *theme.Appearance,
	indentHook *dirRowHook,
	indentClicked, indentDouble bool,
	recordHover func(key Item, bounds ui.Rect, hovered, focused bool, mod, changed, st ui.Element),
) {
	m, o, tok := v.m, v.o, v.tok
	n, row := m.index[key], m.Rows[key]
	missing := n == nil
	if missing {
		if !docked {
			return
		}
		n = &FileNode{Name: pathcore.LiteralBase(key.Ref.Path), Path: key.Ref.Path}
	}
	if docked {
		row.depth = 0
	}
	var content ui.Element
	if origApp != nil {
		// Restore the caller's appearance on the row content so row labels,
		// editors, menus, and Trailing controls read the real AccentSeed and
		// Appearance options instead of the outline's quiet selection scope.
		content = theme.WithAppearance(c, origApp, nil).Background(ui.Transparent).Row()
	} else {
		content = ui.Row(c)
	}
	content.Grow(1).MinWidth(0).MinHeight(fileTreeRowHeight(o.Density)).
		Padding(0).PaddingStart(2).PaddingEnd(fileTreeEdge).Gap(6).AlignItems(ui.Center).Tooltip(n.Path)
	rtl := c.Direction() == ui.RightToLeft
	if n.Ignored {
		content.Tooltip(n.Path + "\n" + fileTreeText(c, "Ignored"))
	}
	if !o.HideGuides {
		m.drawGuides(content, row, tok.Border, rtl)
	}
	current := m.current() == key
	selected := !docked && ((!o.Multiple && current) || (o.Multiple && m.Chosen.Has(key)))
	fill := ui.Transparent
	if selected {
		fill = fileTreeSelectionFill(tok, c.WindowActive())
	}
	dragActive := (m.drag != nil && m.drag.active) || m.hover != (Item{})
	allowHoverTrailing := o.HoverTrailing != nil && !docked && m.available && !content.IsDisabled() && m.Edit != key && !dragActive
	if allowHoverTrailing && !selected && m.hoverOverlayHovered == key {
		content.Background(tok.Surface.Hover)
	}
	supporting := fileTreeSupportingInk(tok, fill)
	var menuOpen *bool
	if !docked {
		menuOpen = ui.Local(content, "menu", func() bool { return false })
	}
	var modSlot, changedSlot, statusSlot ui.Element
	content.Children(func() {
		fileTreeDrawGlyph(c, v.iconPalette, n, m.Outline.Open.Has(key), fileTreeIconTint(o, n.Ignored), supporting)
		if m.Edit == key && m.editAction == FileTreeRename {
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				v.nameEditor(c)
				if docked {
					ui.Text(c, key.Ref.Path).FontSize(tok.Typography.Caption).TextColor(supporting).SingleLine().Ellipsis("…").FillWidth()
					if missing {
						ui.Text(c, fileTreeText(c, "Missing")).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text)
					}
				}
			})
		} else {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				color := tok.Text.Primary
				if n.Ignored {
					color = supporting
				} else if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
					color = fileTreeTone(tok, n.StatusTone)
				}
				weight := 400
				if n.Directory || key == o.Active {
					weight = 500
				}
				if m.compiledQuery.Empty() {
					ui.Text(c, row.Label).FontSize(tok.Typography.Body).FontWeight(weight).TextColor(color).SingleLine().Ellipsis("…").FillWidth()
				} else {
					matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, selected, fill, color)
					searchmatch.TextWithQuery(c, row.Label, m.compiledQuery, searchmatch.Options{
						Mode:            searchmatch.ModeSubstring,
						Size:            tok.Typography.Body,
						Weight:          weight,
						Color:           color,
						MatchColor:      matchColor,
						MatchBackground: matchBg,
						Style:           matchStyle,
					}).FillWidth()
				}
				if !m.compiledQuery.Empty() && !n.Directory {
					matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, selected, fill, supporting)
					searchmatch.TextWithQuery(c, pathcore.LiteralDir(n.Path), m.compiledQuery, searchmatch.Options{
						Mode:            searchmatch.ModeSubstring,
						Size:            tok.Typography.Caption,
						Color:           supporting,
						MatchColor:      matchColor,
						MatchBackground: matchBg,
						Style:           matchStyle,
					}).FillWidth()
				}
				if n.Error != "" {
					ui.Text(c, n.Error).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).FillWidth()
				}
			})
		}
		modSlot, changedSlot, statusSlot = v.accessories(c, key, n, supporting)
		if o.Trailing != nil {
			width := positiveSize(o.TrailingWidth, 76)
			ui.Row(c.Key("host-trailing")).Width(width).MinWidth(0).Shrink(0).AlignItems(ui.Center).Justify(ui.End).
				ObserveInput(func(ev ui.InputEvent) {
					if ev.Button == 0 && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp) {
						m.dirPress, m.dirRelease = nil, nil
					}
				}).Children(func() { o.Trailing(key) })
		}
		if !docked {
			v.contextMenu(c, content, menuOpen, key)
		}
	})
	if allowHoverTrailing && recordHover != nil {
		hovered := content.Hovered()
		focused := current && m.Outline.List.Focused(c)
		if hovered || focused || m.hoverOverlayKey == key || m.focusOverlayKey == key {
			recordHover(key, content.LayoutBounds(), hovered, focused, modSlot, changedSlot, statusSlot)
		}
	}
	if docked {
		return
	}
	if o.FolderClick != FileTreeFolderClickSelectOnly && n.Directory && row.children != nil &&
		!(m.Edit == key && m.editAction == FileTreeRename) {
		if indentHook != nil {
			indentHook.key = key
		}
		contentHook := &dirRowHook{m: m, key: key}
		content.ObserveInput(contentHook.observe)
		queueToggle := func() {
			v.queueInput(func(live *treeView) {
				if live.o.FolderClick != FileTreeFolderClickSelectOnly {
					live.toggleDirectory(key)
				}
			})
		}
		doubleHit := indentDouble || content.RowDoubleClicked()
		switch {
		case indentClicked || content.RowClicked():
			m.dirRelease = nil
			queueToggle()
		case doubleHit:
			if p := m.dirPress; p != nil && p.key == key && p.mods == 0 && !p.dragged {
				p.armed = true
			} else if r := m.dirRelease; r != nil && r.key == key && r.released && !r.dragged {
				m.dirRelease = nil
				queueToggle()
			}
		case m.dirRelease != nil && m.dirRelease.key == key && m.dirRelease.armed && m.dirRelease.released && !m.dirRelease.dragged:
			m.dirRelease = nil
			queueToggle()
		}
	}
	var ring ui.Color
	if current && m.Outline.List.Focused(c) && c.WindowActive() {
		ring = tok.Focus.Ring
	} else if selected && (tok.Mode == theme.AppearanceBlack || tok.HighContrast) {
		ring = tok.Selection.Border
	}
	if *menuOpen {
		ring = tok.Focus.Ring
	}
	if m.available && o.OnAction != nil && !o.ReadOnly && n.Directory {
		if color := v.dropTarget(c, content, key); color.A != 0 {
			ring = color
		}
	}
	v.attachRevealSweep(c, key, rtl)
	if ring.A != 0 {
		fileTreeRowRing(c, ring)
	}
}

// buildHoverTrailingOverlays mounts revealed HoverTrailing action overlays as
// clipped siblings right after the native Outline so pointer presses/drags stay
// isolated from row hit-testing and focused action buttons receive native Enter
// and Space activation without being shadowed by the Outline's Enter shortcut.
func (v *treeView) buildHoverTrailingOverlays(
	c *ui.Context,
	hostBounds ui.Rect,
	keys []Item,
	bounds []ui.Rect,
	hovered, focused []bool,
	modSlots, changedSlots, statusSlots []ui.Element,
) {
	m, o := v.m, v.o
	var nextHover, nextHoverHovered, nextFocus Item
	rtl := c.Direction() == ui.RightToLeft
	endInset := fileTreeEdge
	if o.Trailing != nil {
		endInset += positiveSize(o.TrailingWidth, 76) + 6
	}
	needsBoundsCommit := false
	for i, key := range keys {
		b := bounds[i]
		if hostBounds.W <= 0 || hostBounds.H <= 0 || b.W <= 0 || b.H <= 0 {
			if hovered[i] {
				nextHover = key
				needsBoundsCommit = true
			}
			if focused[i] {
				nextFocus = key
				needsBoundsCommit = true
			}
			continue
		}
		if b.Y+b.H <= hostBounds.Y || b.Y >= hostBounds.Y+hostBounds.H {
			continue
		}
		ov := ui.Row(c.Key(fileTreeItemKey("ft-hov-"+m.modelID(), key))).Absolute().
			Top(b.Y - hostBounds.Y).Height(b.H).
			Shrink(0).AlignItems(ui.Center).Justify(ui.End).Role(ui.RoleNone)
		if rtl {
			left := max(float32(0), (b.X-hostBounds.X)+endInset)
			ov.Left(left)
		} else {
			right := max(float32(0), (hostBounds.X+hostBounds.W)-(b.X+b.W)+endInset)
			ov.Right(right)
		}
		ovHovered := ov.Hovered()
		ovFocused := ov.FocusWithin()
		revealed := hovered[i] || ovHovered || focused[i] || ovFocused
		hasAction := false
		if revealed {
			ov.Children(func() {
				hasAction = o.HoverTrailing(key)
			})
		}
		if hasAction {
			ov.OnClick(func() {})
			if ovFocused {
				ov.OnShortcut(0, ui.KeyEscape, func() {
					m.Outline.List.Focus(c)
				})
			}
			if modSlots[i].Valid() {
				modSlots[i].Opacity(0)
			}
			if changedSlots[i].Valid() {
				changedSlots[i].Opacity(0)
			}
			if statusSlots[i].Valid() {
				statusSlots[i].Opacity(0)
			}
			if hovered[i] || ovHovered {
				nextHover = key
			}
			if ovHovered {
				nextHoverHovered = key
			}
			if focused[i] || ovFocused {
				nextFocus = key
			}
		} else {
			ov.Opacity(0).IgnoreInput(true).AccessHidden(true)
		}
	}
	hoverTintChanged := nextHoverHovered != m.hoverOverlayHovered
	m.hoverOverlayKey = nextHover
	m.hoverOverlayHovered = nextHoverHovered
	m.focusOverlayKey = nextFocus
	if needsBoundsCommit || hoverTintChanged {
		c.Invalidate()
	}
}

func fileTreeRevealPeakAlpha(mode theme.AppearanceMode) float32 {
	switch mode {
	case theme.AppearanceBlack:
		return 0.22
	case theme.AppearanceDark:
		return 0.18
	default:
		return 0.14
	}
}

func (v *treeView) attachRevealSweep(c *ui.Context, key Item, rtl bool) {
	m, o, tok := v.m, v.o, v.tok
	if v.reduced || !o.RevealHighlight || key == (Item{}) || m.revealSweepKey != key {
		return
	}
	if _, ok := m.revealSweep.ActiveFor(key.ID, c.Now(), paintutil.RevealSweepDuration); !ok {
		return
	}
	sweep := ui.Box(c.Key("reveal-sweep")).Absolute().Left(0).Right(0).Top(0).Bottom(0).
		IgnoreInput(true).AccessHidden(true)
	watch := paintutil.BindDisabledWatch(c, sweep)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	ink := tok.Selection.Mark
	peakAlpha := fileTreeRevealPeakAlpha(tok.Mode)
	radius := tok.Radius.Small
	sweep.Draw(func(p *ui.Painter, r ui.Rect) {
		if watch.Disabled(c) || !paintutil.PaintActive(c, r, p.Visible()) {
			return
		}
		elapsed, ok := m.revealSweep.ActiveFor(key.ID, p.Now(), paintutil.RevealSweepDuration)
		if !ok {
			return
		}
		if paintutil.PaintRevealSweep(p, r, radius, elapsed, paintutil.RevealSweepDuration, ink, peakAlpha, rtl) {
			motion.RequestFrame(p, pace)
		}
	})
}

func fileTreeSelectionFill(tok theme.Tokens, active bool) ui.Color {
	if active {
		return tok.Selection.Surface.Over(tok.Surface.Canvas)
	}
	if tok.Mode == theme.AppearanceBlack {
		return tok.Selection.Surface
	}
	return tok.Surface.Hover
}

func fileTreeSupportingInk(tok theme.Tokens, fill ui.Color) ui.Color {
	if fill.A == 0 {
		return tok.Text.Muted
	}
	bg := theme.Composite(fill, tok.Surface.Canvas)
	return paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
}

func (v *treeView) accessories(c *ui.Context, key Item, n *FileNode, supporting ui.Color) (modified, containsChanges, status ui.Element) {
	o, tok := v.o, v.tok
	retry := n.Directory && n.Error != "" && o.Read != nil
	readState := n.Loading || retry || n.Directory && (!n.Loaded || n.Partial)
	if n.LinkTarget == "" && !n.Modified && !(n.Directory && n.ContainsChanges) && !readState && !n.ReadOnly && n.Status == "" {
		return modified, containsChanges, status
	}
	ui.Row(c).Shrink(0).Gap(0).AlignItems(ui.Center).Children(func() {
		slot := func(draw func()) ui.Element {
			el := ui.Box(c).MinWidth(fileTreeSlot).MinHeight(16).Shrink(0).Center()
			el.Children(draw)
			return el
		}
		if n.LinkTarget != "" {
			slot(func() {
				ui.Icon(c, icons.Link2()).Size(12, 12).TextColor(supporting).Tooltip(n.LinkTarget).Label(fileTreeText(c, "Link") + ": " + n.LinkTarget)
			})
		}
		if n.Modified {
			modified = slot(func() {
				label := fileTreeText(c, "Modified")
				badge.Badge(c, badge.Options{
					Dot:   true,
					Color: supporting,
					Label: label,
				}).Size(6, 6).Tooltip(label)
			})
		}
		if n.Directory && n.ContainsChanges {
			containsChanges = slot(func() {
				label := fileTreeText(c, "ContainsChanges")
				badge.Badge(c, badge.Options{
					Dot:   true,
					Tone:  badge.BadgeWarning,
					Label: label,
				}).Size(5, 5).Tooltip(label)
			})
		}
		if n.Loading {
			slot(func() {
				label := fileTreeText(c, "Loading")
				if v.reduced {
					size := float32(spinner.XSmall)
					ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleProgress).Range(0, 1, -1).Label(label).
						Draw(func(p *ui.Painter, r ui.Rect) {
							spinnerpaint.PaintArc(p, r, supporting, ui.Transparent, -math.Pi/2)
						})
				} else {
					spinner.Spinner(c, spinner.Options{Size: spinner.XSmall, Color: supporting, Label: label, HideTrack: true})
				}
			})
		} else if retry {
			slot(func() {
				readAgain := func() {
					v.queueInput(func(live *treeView) {
						cur := live.s.prepare(live.o.Compact).index[key]
						if live.o.Read != nil && cur != nil && cur.Directory && cur.Error != "" && !cur.Loading {
							if read := live.s.Begin(cur); read.Request != 0 {
								live.o.Read(read)
							}
						}
					})
				}
				button.IconButton(c, fileTreeText(c, "Retry"), icons.RotateCw(), button.Style{Variant: button.Quiet, Size: button.Small, Disabled: !v.m.available}).
					Size(fileTreeSlot, fileTreeSlot).OnClick(readAgain).OnShortcut(0, ui.KeyEnter, readAgain).
					ObserveInput(func(ev ui.InputEvent) {
						if ev.Button == 0 && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp) {
							v.m.dirPress, v.m.dirRelease = nil, nil
						}
					})
			})
		} else if n.Directory && (!n.Loaded || n.Partial) {
			key := "Partial"
			if !n.Loaded {
				key = "Unloaded"
			}
			ui.Text(c, fileTreeText(c, key)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
		}
		if n.ReadOnly {
			slot(func() { ui.Icon(c, icons.Lock()).Size(12, 12).Label(fileTreeText(c, "ReadOnly")) })
		}
		if n.Status != "" {
			status = slot(func() {
				ui.Text(c, n.Status).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(fileTreeTone(tok, n.StatusTone)).SingleLine().Tooltip(n.StatusLabel).Label(n.StatusLabel)
			})
		}
	})
	return modified, containsChanges, status
}
