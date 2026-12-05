package filetree

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *treeView) fileRow(c *ui.Context, key Item, docked bool, indentHook *dirRowHook, indentClicked, indentDouble bool) {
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
	content := ui.Row(c).Grow(1).MinWidth(0).MinHeight(fileTreeRowHeight(o.Density)).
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
		fill = c.Theme().Accent
		if !c.WindowActive() {
			fill = c.Theme().InactiveAccent
		}
	}
	supporting := fileTreeSupportingInk(tok, fill)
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
				var label ui.Element
				if m.query == "" {
					label = ui.Text(c, row.Label)
				} else {
					label = ui.RichText(c, fileTreeSpans(row.Label, m.query, tok.Selection.TextSurface)...)
				}
				label.FontSize(tok.Typography.Body).FontWeight(weight).TextColor(color).SingleLine().Ellipsis("…").FillWidth()
				if m.query != "" && !n.Directory {
					ui.RichText(c, fileTreeSpans(pathcore.LiteralDir(n.Path), m.query, tok.Selection.TextSurface)...).FontSize(tok.Typography.Caption).TextColor(supporting).SingleLine().Ellipsis("…").FillWidth()
				}
				if n.Error != "" {
					ui.Text(c, n.Error).FontSize(tok.Typography.Caption).TextColor(tok.Status.Danger.Text).FillWidth()
				}
			})
		}
		v.accessories(c, key, n, supporting)
		if o.Trailing != nil {
			width := positiveSize(o.TrailingWidth, 76)
			ui.Row(c.Key("host-trailing")).Width(width).MinWidth(0).Shrink(0).AlignItems(ui.Center).Justify(ui.End).
				ObserveInput(func(ev ui.InputEvent) {
					if ev.Button == 0 && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp) {
						m.dirPress, m.dirRelease = nil, nil
					}
				}).Children(func() { o.Trailing(c, key) })
		}
	})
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
	open := ui.Local(content, "menu", func() bool { return false })
	v.contextMenu(c, content, open, key)
	if *open {
		ring = tok.Focus.Ring
	}
	if m.available && o.Action != nil && !o.ReadOnly && n.Directory {
		if color := v.dropTarget(c, content, key); color.A != 0 {
			ring = color
		}
	}
	if ring.A != 0 {
		fileTreeRowRing(c, ring)
	}
}

func fileTreeSupportingInk(tok theme.Tokens, fill ui.Color) ui.Color {
	if fill.A == 0 {
		return tok.Text.Muted
	}
	bg := theme.Composite(fill, tok.Surface.Canvas)
	return paintutil.FitInk(tok.Text.Muted, bg, theme.ContrastNormalText, tok.Selection.Text)
}

func (v *treeView) accessories(c *ui.Context, key Item, n *FileNode, supporting ui.Color) {
	o, tok := v.o, v.tok
	retry := n.Directory && n.Error != "" && o.Read != nil
	readState := n.Loading || retry || n.Directory && (!n.Loaded || n.Partial)
	if n.LinkTarget == "" && !n.Modified && !(n.Directory && n.ContainsChanges) && !readState && !n.ReadOnly && n.Status == "" {
		return
	}
	ui.Row(c).Shrink(0).Gap(0).AlignItems(ui.Center).Children(func() {
		slot := func(draw func()) {
			ui.Box(c).MinWidth(fileTreeSlot).MinHeight(16).Shrink(0).Center().Children(draw)
		}
		if n.LinkTarget != "" {
			slot(func() {
				ui.Icon(c, icons.Link2()).Size(12, 12).TextColor(supporting).Tooltip(n.LinkTarget).Label(fileTreeText(c, "Link") + ": " + n.LinkTarget)
			})
		}
		if n.Modified {
			slot(func() {
				ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(supporting).Tooltip(fileTreeText(c, "Modified")).Label(fileTreeText(c, "Modified"))
			})
		}
		if n.Directory && n.ContainsChanges {
			slot(func() {
				ui.Box(c).Size(5, 5).Radius(theme.RadiusPill).Background(tok.Status.Warning.Mark).Tooltip(fileTreeText(c, "ContainsChanges")).Label(fileTreeText(c, "ContainsChanges"))
			})
		}
		if n.Loading {
			slot(func() {
				label := fileTreeText(c, "Loading")
				if motion.Reduced(c, false) {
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
			slot(func() {
				ui.Text(c, n.Status).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).FontWeight(500).
					TextColor(fileTreeTone(tok, n.StatusTone)).SingleLine().Tooltip(n.StatusLabel).Label(n.StatusLabel)
			})
		}
	})
}
