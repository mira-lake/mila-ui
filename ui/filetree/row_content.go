package filetree

import (
	"math"
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (rt *treeRuntime) bindRowPointer(rowEl ui.Element, key string, rowAlive *bool, innerDownSeq *uint64) {
	// Plain primary click on directory row toggles expansion on clean release
	// (FileTreeFolderClickToggle), immune to drag, cancel, off-row release,
	// modifier clicks, arrow clicks, trailing controls, and secondary/middle
	// capture steal. Inner control presses bind strictly to the single pointer
	// gesture sequence rt.pointerDownSeq so a click on arrow/trailing never
	// swallows the next plain directory click.
	var (
		rowPrimaryPressed bool
		rowPressModel     uint64
		rowPressSeq       uint64
		rowPressRef       FileRef
	)
	rowEl.OnPointer(func(ev ui.PointerEvent) {
		if !*rowAlive || !rt.alive {
			return
		}
		st, m := rt.st, rt.boundModel
		if st == nil || m == nil {
			return
		}
		if ev.Button != 0 {
			if ev.Kind == ui.PointerPress {
				rowPrimaryPressed = false
				m.dirPress = nil
				rt.multiHeldKey = ""
				rt.multiHeldModel = nil
				if m.drag != nil && m.drag.rt == rt {
					m.drag.pressed = false
					m.drag.active = false
				}
			}
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			rt.rejectNextTreeChange = false
			fromInner := *innerDownSeq != 0 && *innerDownSeq == rt.pointerDownSeq
			if !fromInner && rt.canActFor(st, m) {
				rowPrimaryPressed = true
				rowPressModel = m.instanceID
				rowPressSeq = rt.gestureSeq
				rowPressRef = st.Ref
			} else {
				rowPrimaryPressed = false
			}
			if rt.o.Multiple && rt.chosenSet.PeekLen() > 1 && rt.chosenSet.PeekHas(key) && ev.Mods == 0 && ev.Clicks < 2 && rt.canActFor(st, m) {
				rt.multiHeldKey = key
				rt.multiHeldModel = m
				rt.multiHeldRef = st.Ref
			} else {
				rt.multiHeldKey = ""
				rt.multiHeldModel = nil
			}
			if d := rt.ensureDragSource(st, m); d != nil {
				d.pressed = true
				d.active = false
			}
			if fromInner || !rt.canActFor(st, m) || ev.Mods != 0 || rt.o.FolderClick == FileTreeFolderClickSelectOnly {
				m.dirPress = nil
				return
			}
			n := m.node(key)
			row, ok := m.Rows[key]
			if !ok || n == nil || !n.Directory || row.Children == nil || (m.editAction == FileTreeRename && m.editKey() == key) {
				m.dirPress = nil
				return
			}
			m.dirPress = &dirClickCandidate{key: key, owner: rt}
		case ui.PointerCancel:
			rowPrimaryPressed = false
			m.dirPress = nil
			rt.multiHeldKey = ""
			rt.multiHeldModel = nil
			rt.rejectNextTreeChange = false
			if m.drag != nil && m.drag.rt == rt {
				m.drag.pressed = false
				m.drag.active = false
			}
			rt.dragActiveSig.Set(false)
		case ui.PointerRelease:
			heldOK := rt.multiHeldKey == key &&
				rt.multiHeldModel == m &&
				st.Ref == rt.multiHeldRef &&
				rt.canActFor(st, m)
			rt.multiHeldKey = ""
			rt.multiHeldModel = nil
			if !heldOK {
				// Reject any deferred SDK multi-select release when capture was
				// stolen by button 1/2, ancestor disabled at 0 frames, or Ref
				// swapped mid-press.
				rt.rejectNextTreeChange = true
				rt.c.Post(func() {
					rt.rejectNextTreeChange = false
				})
			}
			wasDragged := m.drag != nil && m.drag.rt == rt && m.drag.active
			if m.drag != nil && m.drag.rt == rt {
				m.drag.pressed = false
				m.drag.active = false
			}
			rt.dragActiveSig.Set(false)

			validPrimary := rowPrimaryPressed &&
				rowPressModel == m.instanceID && rowPressSeq == rt.gestureSeq &&
				st.Ref == rowPressRef &&
				!wasDragged &&
				rt.canActFor(st, m)
			rowPrimaryPressed = false

			b := rowEl.LayoutBounds()
			lx, ly, locOK := rowEl.WindowToLocal(ev.Window.X, ev.Window.Y)
			inBounds := locOK && lx >= 0 && ly >= 0 && lx <= b.W && ly <= b.H

			cand := m.dirPress
			m.dirPress = nil

			if validPrimary && inBounds && ev.Clicks == 2 && ev.Mods == 0 && !rt.c.FocusTakesText() {
				rt.submitRow(st, m, key, false)
			}
			if cand == nil || cand.owner != rt || cand.key != key || ev.Mods != 0 {
				return
			}
			if !rt.canActFor(st, m) || rt.o.FolderClick == FileTreeFolderClickSelectOnly || !inBounds {
				return
			}
			rt.toggleDirectory(st, m, key)
		}
	})
}

func (rt *treeRuntime) bindDisclosureArrow(arrow ui.Element, key string, rowAlive *bool, innerDownSeq *uint64) {
	var (
		arrowPressed    bool
		arrowPressModel uint64
		arrowPressRef   FileRef
		arrowPressMods  ui.Modifiers
		arrowHasRelease bool
		arrowAllowRel   bool
	)
	// Guard arrow disclosure before openSet is written: require this arrow's own
	// primary press receipt, verify live model, and check synchronous zero-frame
	// availability (DisabledNow / clipped / hidden) before mutating expansion.
	mount.ObserveInput(arrow, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				*innerDownSeq = rt.pointerDownSeq
				if m := rt.boundModel; m != nil {
					m.dirPress = nil
				}
				arrowPressed = rt.boundModel != nil && rt.st != nil
				if arrowPressed {
					arrowPressModel = rt.boundModel.instanceID
				}
				if rt.st != nil {
					arrowPressRef = rt.st.Ref
				} else {
					arrowPressRef = FileRef{}
				}
				arrowPressMods = ev.Mods
				arrowHasRelease = false
				arrowAllowRel = false
			} else {
				arrowPressed = false
				arrowPressModel = 0
				arrowHasRelease = false
				arrowAllowRel = false
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				arrowHasRelease = true
				arrowAllowRel = arrowPressed &&
					!ev.Canceled &&
					rt.boundModel != nil &&
					rt.boundModel.instanceID == arrowPressModel &&
					rt.st != nil &&
					rt.st.Ref == arrowPressRef
				arrowPressed = false
				arrowPressModel = 0
			} else {
				arrowPressed = false
				arrowPressModel = 0
			}
		case ui.InputKeyDown:
			arrowHasRelease = false
			arrowAllowRel = false
		}
	})
	arrow.OnClick(func() {
		if !*rowAlive || !rt.alive || !rt.isAvailableNow() {
			arrowHasRelease = false
			arrowAllowRel = false
			return
		}
		if arrowHasRelease {
			ok := arrowAllowRel
			arrowHasRelease = false
			arrowAllowRel = false
			if !ok {
				return
			}
		}
		st, m := rt.st, rt.boundModel
		if !rt.canActFor(st, m) {
			return
		}
		all := arrowPressMods&fileTreeAllMod() != 0 || rt.c.Modifiers()&fileTreeAllMod() != 0
		rt.setDirectoryOpen(st, m, key, !m.open.Has(key), all)
	})
}

func (rt *treeRuntime) mountRowLabels(
	key string,
	rowSelected func() bool,
	rowFill func() s.Color,
	supportingInk func() s.Color,
) {
	labelColor := func() s.Color {
		_ = rt.viewTick.Get()
		tok := rt.tokens()
		if m := rt.boundModel; m != nil {
			if n := m.node(key); n != nil {
				if n.Ignored {
					return supportingInk()
				}
				if n.Status != "" && n.StatusTone != FileTreeStatusNormal {
					return fileTreeTone(tok, n.StatusTone)
				}
			}
		}
		return tok.Text.Primary
	}
	labelWeight := func() s.Weight {
		_ = rt.viewTick.Get()
		if m := rt.boundModel; m != nil {
			if n := m.node(key); n != nil {
				if n.Directory || m.keys.item(key) == rt.st.Active() {
					return s.Medium
				}
			}
		}
		return s.Regular
	}

	hasError := func() bool {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil {
			return false
		}
		n := m.node(key)
		return n != nil && n.Error != ""
	}
	hasSearchPath := func() bool {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		if m == nil || m.compiledQuery.Empty() {
			return false
		}
		n := m.node(key)
		return n != nil && !n.Directory
	}

	ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.Gap(2),
		s.Dynamic(func() s.Attr {
			if hasError() || hasSearchPath() {
				return s.Padding(theme.SpaceMicro, 0)
			}
			return s.Padding(0)
		}),
	).Children(func() {
		// Primary label (switches cleanly between plain Text and searchmatch highlights).
		ui.DynamicOn(func() bool {
			_ = rt.viewTick.Get()
			m := rt.boundModel
			return m == nil || m.compiledQuery.Empty()
		}, func(emptyQuery bool) {
			if emptyQuery {
				ui.Text(func() string {
					_ = rt.viewTick.Get()
					m := rt.boundModel
					if m == nil {
						return ""
					}
					return m.Rows[key].Label
				}).TruncateMiddle().Style(
					paintutil.BodySize(rt.tokensReader),
					s.FontWeight(labelWeight),
					s.TextColor(labelColor),
					s.SingleLine(true), s.Ellipsis("…"), s.Width(s.Fill),
				)
				return
			}
			searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				_ = rt.viewTick.Get()
				tok := rt.tokens()
				m := rt.boundModel
				if m == nil {
					return "", searchmatch.Query{}, searchmatch.Options{}
				}
				label := m.Rows[key].Label
				fill := rowFill()
				sel := rowSelected()
				color := labelColor()
				weight := labelWeight()
				matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, sel, fill, color)
				return label, m.compiledQuery, searchmatch.Options{
					Mode:            searchmatch.ModeSubstring,
					Size:            tok.Typography.Body,
					Weight:          weight,
					Color:           color,
					MatchColor:      matchColor,
					MatchBackground: matchBg,
					Style:           matchStyle,
				}
			}).TruncateMiddle().Style(s.Width(s.Fill))
		})

		// Matching parent directory path caption for file results under active Search.
		ui.Show(hasSearchPath, func() {
			searchmatch.TextFunc(func() (string, searchmatch.Query, searchmatch.Options) {
				_ = rt.viewTick.Get()
				tok := rt.tokens()
				m := rt.boundModel
				if m == nil {
					return "", searchmatch.Query{}, searchmatch.Options{}
				}
				dir := ""
				if n := m.node(key); n != nil {
					dir = pathcore.LiteralDir(n.Path)
				}
				fill := rowFill()
				sel := rowSelected()
				sup := supportingInk()
				matchStyle, matchBg, matchColor := fileTreeMatchStyle(tok, sel, fill, sup)
				return dir, m.compiledQuery, searchmatch.Options{
					Mode:            searchmatch.ModeSubstring,
					Size:            tok.Typography.Caption,
					Color:           sup,
					MatchColor:      matchColor,
					MatchBackground: matchBg,
					Style:           matchStyle,
				}
			}).TruncateMiddle().Style(s.Width(s.Fill))
		})

		// Inline directory/file error caption.
		ui.Show(hasError, func() {
			ui.Text(func() string {
				_ = rt.viewTick.Get()
				m := rt.boundModel
				if m == nil {
					return ""
				}
				if n := m.node(key); n != nil {
					return n.Error
				}
				return ""
			}).Style(
				paintutil.DangerCaption(rt.tokensReader),
				s.Width(s.Fill),
			)
		})
	})
}

func (rt *treeRuntime) mountRowAccessories(key string, supportingInk func() s.Color, onInnerPress func()) {
	var (
		accInited bool
		accRev    uint64
		lastAcc   accessorySpec
	)
	mount.KeyedUint64(func() uint64 {
		_ = rt.viewTick.Get()
		m := rt.boundModel
		var next accessorySpec
		if m != nil {
			if n := m.node(key); n != nil {
				retry := n.Directory && n.Error != "" && rt.o.Read != nil
				next = accessorySpec{
					linkTarget:      n.LinkTarget,
					modified:        n.Modified,
					containsChanges: n.Directory && n.ContainsChanges,
					loading:         n.Loading,
					retry:           retry,
					unloaded:        n.Directory && !n.Loaded && !n.Loading && !retry && m.open.Has(key),
					partial:         n.Directory && n.Loaded && n.Partial && !n.Loading && !retry,
					readOnly:        n.ReadOnly,
					status:          n.Status,
					statusLabel:     n.StatusLabel,
					statusTone:      n.StatusTone,
					reduced:         rt.reduced.Get(),
				}
			}
		}
		if !accInited || next != lastAcc {
			accInited = true
			lastAcc = next
			accRev++
		}
		return accRev
	}, func(_ uint64) {
		ak := lastAcc
		if ak.linkTarget == "" && !ak.modified && !ak.containsChanges && !ak.loading && !ak.retry && !ak.unloaded && !ak.partial && !ak.readOnly && ak.status == "" {
			return
		}
		hideForHover := func() float32 {
			_ = rt.hoverActionVer.Get()
			if _, ok := rt.hoverActionSet[key]; ok {
				return 0
			}
			return 1
		}
		slot := func(fade bool, draw func()) {
			attrs := []s.Attr{
				s.MinWidth(fileTreeSlot), s.MinHeight(16), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
			}
			if fade {
				attrs = append(attrs, s.Opacity(hideForHover))
			}
			ui.Box().Style(attrs...).Children(draw)
		}

		group := ui.Row().Style(s.NoShrink(true), s.Gap(0), s.Align(s.Center))
		if ak.linkTarget != "" || ak.loading || ak.retry || ak.unloaded || ak.partial || ak.readOnly {
			row := rt.mountedRows[key]
			row.protected = group
			rt.mountedRows[key] = row
			ui.OnCleanup(func() {
				if current := rt.mountedRows[key]; current.protected == group {
					current.protected = ui.Element{}
					rt.mountedRows[key] = current
				}
			})
		}
		group.Children(func() {
			if ak.linkTarget != "" {
				slot(false, func() {
					ui.Icon(icons.Link2()).Style(
						s.Width(12), s.Height(12),
						s.TextColor(supportingInk),
					).Tooltip(ak.linkTarget).Label(func() string {
						return rt.text("Link") + ": " + ak.linkTarget
					})
				})
			}
			if ak.modified {
				slot(true, func() {
					label := func() string { return rt.text("Modified") }
					badge.Badge(badge.Options{
						Dot:   true,
						Size:  badge.Small,
						Color: supportingInk,
						Label: label,
					}).Tooltip(label)
				})
			}
			if ak.containsChanges {
				slot(true, func() {
					label := func() string { return rt.text("ContainsChanges") }
					badge.Badge(badge.Options{
						Dot:   true,
						Size:  badge.Small,
						Tone:  func() badge.Tone { return badge.Warning },
						Label: label,
					}).Tooltip(label)
				})
			}
			if ak.loading {
				slot(false, func() {
					label := func() string { return rt.text("Loading") }
					if ak.reduced {
						sz := float32(spinner.XSmall)
						box := ui.Box().Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).
							Role(ui.RoleProgress).Range(0, 1, -1).Label(label)
						box.Draw(func(p *ui.Painter, r ui.Rect) {
							var ink s.Color
							readers.Untrack(func() { ink = supportingInk() })
							ink = paintutil.Color(p.Theme(), ink)
							spinnerpaint.PaintArc(p, r, ink, s.Transparent, -math.Pi/2)
						})
					} else {
						spinner.Spinner(spinner.Options{
							Size:      spinner.XSmall,
							Color:     supportingInk,
							Label:     label,
							HideTrack: true,
						})
					}
				})
			} else if ak.retry {
				slot(false, func() {
					readAgain := func() {
						st, m := rt.st, rt.boundModel
						if !rt.canActFor(st, m) || rt.o.Read == nil {
							return
						}
						cur := st.prepare().node(key)
						if cur != nil && cur.Directory && cur.Error != "" && !cur.Loading {
							if read := st.Begin(cur); read.Request != 0 {
								rt.o.Read(read)
							}
						}
					}
					retryBtn := button.IconButton(
						func() string { return rt.text("Retry") },
						icons.RotateCw(),
						button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						},
					).Disabled(func() bool { return rt.offscreenOrHidden() }).Style(s.Width(fileTreeSlot), s.Height(fileTreeSlot))
					rt.bindToolbarButton(retryBtn, nil, func(expected *fileTreeModel) {
						if rt.boundModel == expected {
							readAgain()
						}
					})
					retryBtn.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods == 0 && k.Key == ui.KeyEnter && rt.isAvailableNow() {
							readAgain()
							return true
						}
						return false
					})
					mount.ObserveRelease(retryBtn, func(ev ui.InputEvent) {
						if ev.Button == 0 && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerUp) {
							onInnerPress()
						}
					})
				})
			} else if ak.unloaded || ak.partial {
				textKey := "Partial"
				if ak.unloaded {
					textKey = "Unloaded"
				}
				ui.Text(func() string { return rt.text(textKey) }).Style(
					paintutil.MutedCaption(rt.tokensReader),
					s.SingleLine(true),
				)
			}
			if ak.readOnly {
				slot(false, func() {
					ui.Icon(icons.Lock()).Style(
						s.Width(12), s.Height(12),
						s.TextColor(supportingInk),
					).Label(func() string { return rt.text("ReadOnly") })
				})
			}
			if ak.status != "" {
				slot(true, func() {
					ui.Text(ak.status).Style(
						s.Font(func() string { return rt.tokens().Typography.MonoFont }),
						paintutil.CaptionSize(rt.tokensReader),
						s.FontWeight(s.Medium),
						s.TextColor(func() s.Color { return fileTreeTone(rt.tokens(), ak.statusTone) }),
						s.SingleLine(true),
					).Tooltip(ak.statusLabel).Label(ak.statusLabel)
				})
			}
		})
	})
}

func fileTreeAllMod() ui.Modifiers {
	if runtime.GOOS == "darwin" {
		return ui.Alt
	}
	return ui.Shift
}

func isFileTreeBlockedChildKey(k ui.KeyEvent) bool {
	switch k.Key {
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown,
		ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown,
		ui.KeyF2, ui.KeyF5, ui.KeyDelete, ui.KeyBackspace,
		ui.KeyContextMenu:
		return true
	case ui.KeySpace:
		return k.Mods == ui.Ctrl
	case ui.KeyF10:
		return k.Mods == ui.Shift
	case ui.KeyA:
		return k.Mods == ui.Cmd || k.Mods == ui.Ctrl
	default:
		return false
	}
}
