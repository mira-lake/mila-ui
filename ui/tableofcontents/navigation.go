package tableofcontents

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State retains mounted row references and navigation state. Unmounting
// releases the references and leaves the state ready for reuse.
// Use one state per mounted navigation surface; do not copy it after first use.
type State struct {
	rowSlots      handlepool.Slots[string]
	lastActive    activeRow
	manualUntil   time.Time
	viewportSize  ui.Size
	revealPending bool
	glide         scrollGlide
	onScroll      func(y, maxY, vpH float32)
	mountGen      uint64
}

// Reset stops scrolling and clears pending reveals and manual scroll history.
// It retains mounted rows and the active row's geometry so an unchanged
// heading does not trigger a new reveal. It is safe on a nil receiver and
// idempotent.
func (st *State) Reset() {
	if st == nil {
		return
	}
	st.stopGlide()
	// Keep the mounted geometry baseline so the next frame does not
	// mistake the same heading for a navigation request.
	st.manualUntil = time.Time{}
	st.revealPending = false
}

func (st *State) unmount() {
	st.rowSlots.Clear()
	*st = State{}
}

// ReadingValue is the positional scroll progress accepted by Navigation:
// either a static Reading snapshot or a reactive getter returning one.
type ReadingValue interface {
	Reading | func() Reading
}

// Options configures navigation. OnNavigate receives a heading identity; the
// host performs the real scroll using the same Offset as Reading. Height bounds
// the directory independently (nonpositive or nonfinite values default to
// MaxHeight 360 DIP). Reduced motion follows scoped theme.WithReducedMotion,
// window motion policy, and system preferences. Disable navigation by chaining
// Element.Disabled on the returned element or an ancestor.
type Options struct {
	// Label optionally supplies the accessible name for the table-of-contents landmark.
	Label prop.Text
	// Height bounds the directory viewport height in DIPs; nonpositive or nonfinite values default to MaxHeight 360.
	Height float32
	// OnNavigate reports the chosen heading ID when the user activates an entry.
	OnNavigate func(string)
}

func viewportHeightAttr(h float32) s.Attr {
	if uimath.FinitePositive(h) {
		return s.Height(h)
	}
	return s.MaxHeight(360)
}

// Navigation draws a compact directory whose labels and continuous lane share
// actual native row bounds. Items and reading must describe one document
// revision; passing reactive sources updates active headings and scroll
// progress in place without remounting rows or dropping keyboard focus. Tab
// visits native buttons; arrows and Home/End move focus within this landmark.
// A nil state uses element-local fallback state scoped to the mounted
// navigation.
func Navigation[L ui.ListValue[Item], R ReadingValue](st *State, items L, reading R, o Options) ui.Element {
	list := readers.ListOf[Item](items)
	var (
		staticReading Reading
		readReading   func() Reading
	)
	switch v := any(reading).(type) {
	case Reading:
		staticReading = v
	case func() Reading:
		readReading = v
	}
	return mountNavigation(st, list.Static, list.Live, staticReading, readReading, o)
}

func mountNavigation(
	st *State,
	staticItems []Item,
	readItems func() []Item,
	staticReading Reading,
	readReading func() Reading,
	o Options,
) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	tokStampMemo := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
	policyReduced := motion.Reduced()

	if st == nil {
		st = &State{}
	}
	mount.Bind(st, (*State).unmount)
	st.mountGen++
	myMountGen := st.mountGen

	var (
		itemsVer   *ui.Memo[uint64]
		itemsVal   tocItems
		readingVer *ui.Memo[uint64]
		readingVal tocReading
		activeVer  *ui.Memo[uint64]
		activeVal  int
		hasItems   bool
		hasReading bool
		hasActive  bool
	)
	if readItems != nil {
		var itemsRev uint64
		itemsVer = readers.VersionMemo(func() bool {
			raw := readItems()
			if hasItems && slices.Equal(itemsVal.items, raw) {
				return false
			}
			itemsRev++
			next := buildItems(raw, itemsRev)
			// A new directory may reuse the active ID at the same position.
			// Renames and appends preserve the existing navigation targets.
			prefix := next.keys[:min(len(itemsVal.keys), len(next.keys))]
			if st.mountGen == myMountGen && !slices.Equal(itemsVal.keys, prefix) {
				st.lastActive = activeRow{}
				st.manualUntil = time.Time{}
			}
			itemsVal = next
			hasItems = true
			return true
		})
	} else {
		itemsVal = buildItems(staticItems, 1)
		hasItems = true
	}

	peekItems := func() *tocItems {
		if itemsVer != nil {
			itemsVer.Peek()
		}
		return &itemsVal
	}
	getItems := func() *tocItems {
		if itemsVer != nil {
			itemsVer.Get()
		}
		return &itemsVal
	}

	if readItems != nil || readReading != nil {
		readingVer = readers.VersionMemo(func() bool {
			its := getItems()
			curReading := staticReading
			if readReading != nil {
				curReading = readReading()
			}
			next := buildReading(its, curReading)
			if hasReading && next == readingVal {
				return false
			}
			readingVal = next
			hasReading = true
			return true
		})
		activeVer = readers.VersionMemo(func() bool {
			readingVer.Get()
			if hasActive && activeVal == readingVal.active {
				return false
			}
			activeVal = readingVal.active
			hasActive = true
			return true
		})
	} else {
		readingVal = buildReading(&itemsVal, staticReading)
		activeVal = readingVal.active
		hasReading = true
		hasActive = true
	}

	peekReading := func() tocReading {
		if readingVer != nil {
			readingVer.Peek()
		}
		return readingVal
	}
	getReading := func() tocReading {
		if readingVer != nil {
			readingVer.Get()
		}
		return readingVal
	}

	readLabel := func() string {
		if v := prop.ReadText(o.Label); v != "" {
			return v
		}
		return i18n.Text("contentsTitle", nil)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleNavigation).Label(readLabel)
	avail := overlay.TrackAvailability(root, nil, nil)

	root.Children(func() {
		ui.Text(readLabel).Style(
			s.NoShrink(true),
			s.FontWeight(s.Semibold),
			s.MarginBottom(10),
			paintutil.Caption(tokens),
		)

		scroll := ui.NewScrollState()
		viewport := ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), viewportHeightAttr(o.Height))
		vpSize := viewport.Size()
		type edgeMaskState struct {
			hasStart, hasEnd bool
			fade             float32
			ink              s.Color
		}
		var (
			lastMask   edgeMaskState
			maskInited bool
		)
		applyEdgeMask := func(pos, lim, h float32, ink s.Color) {
			hasStart := lim > 2 && pos > 2
			hasEnd := lim > 2 && pos < lim-2
			var fade float32
			if hasStart || hasEnd {
				if h <= 0 {
					h = 360
				}
				fade = min(float32(0.18), 32/h)
			}
			next := edgeMaskState{hasStart: hasStart, hasEnd: hasEnd, fade: fade, ink: ink}
			if maskInited && next == lastMask {
				return
			}
			lastMask = next
			maskInited = true
			paintutil.ScrollEdgeMask(viewport, ink, pos, lim, fade, 1-fade, 180)
		}
		st.onScroll = func(y, maxY, vpH float32) {
			applyEdgeMask(y, maxY, vpH, tokens.Peek().Text.Primary)
		}
		ui.OnCleanup(func() {
			if st.mountGen == myMountGen {
				st.onScroll = nil
			}
		})
		ui.Effect(func() {
			applyEdgeMask(scroll.Y(), scroll.MaxY(), vpSize.Get().Height, tokens.Get().Text.Primary)
		})
		deferredFocus := ui.NewSignal("")
		viewport.OnScroll(func(ui.ScrollEvent) bool {
			if st.mountGen != myMountGen {
				return false
			}
			deferredFocus.Set("")
			st.cancelForManualScroll(c.Now())
			return false
		})

		viewport.Children(func() {
			column := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingTop(6), s.PaddingBottom(6))

			initialReading := peekReading()
			lane := &laneGeometry{
				value:  float64(initialReading.target),
				target: initialReading.target,
				stamp:  c.Now(),
				base:   tokens.Peek().Border.Hairline,
				accent: tokens.Peek().Selection.Mark,
			}
			var slotsVer uint64
			rtlSig := mount.WatchRTL(c, column, func(rtl bool) {
				if !lane.disposed {
					lane.rtl = rtl
					column.Repaint()
				}
			})
			lane.rtl = rtlSig.Peek()

			isReducedPeek := func() bool {
				return policyReduced.Peek() || c.Instant() || lane.disabled || !avail.Peek().CanAnimate()
			}

			var motionLoop *ui.FrameLoop
			motionLoop = ui.OnFrame(func(f ui.Frame) bool {
				if lane.disposed {
					return false
				}
				reduced := isReducedPeek()
				moved, markerMoving := lane.advanceMarker(f.Now, lane.target, reduced)
				if moved {
					column.Repaint()
				}
				scrollMoving := st.stepGlide(f.Now, viewport, column, reduced)
				return markerMoving || scrollMoving
			})
			motionLoop.Stop()

			ui.OnCleanup(func() {
				lane.disposed = true
				motionLoop.Stop()
			})

			syncMotionAndReveal := func(now time.Time, reduced bool) {
				if lane.disposed {
					return
				}
				rd := peekReading()
				goal := float64(rd.target)
				if lane.target != rd.target || (reduced && lane.value != goal) {
					switch {
					case reduced, rd.target < 0, lane.stamp.IsZero(), now.Before(lane.stamp):
						if lane.value != goal {
							lane.value = goal
							column.Repaint()
						}
						lane.target = rd.target
						lane.stamp = now
					default:
						if !motionLoop.Running() && lane.value == float64(lane.target) {
							lane.stamp = now
						}
						lane.target = rd.target
						if lane.value != goal {
							motionLoop.Start()
							column.Repaint()
						}
					}
				}
				st.revealActive(now, viewport, column, rd.activeKey, reduced)
				st.settleReveal(viewport, column, reduced)
				if st.glide.active || (!reduced && lane.target >= 0 && lane.value != float64(lane.target)) {
					motionLoop.Start()
				} else {
					motionLoop.Stop()
				}
			}

			var syncPosted bool
			scheduleSync := func() {
				if syncPosted || lane.disposed {
					return
				}
				syncPosted = true
				c.Post(func() {
					syncPosted = false
					syncMotionAndReveal(c.Now(), isReducedPeek())
				})
			}

			type navSyncState struct {
				polRed   bool
				avail    overlay.Availability
				sz       ui.Size
				itemsRev uint64
				reading  tocReading
			}
			watchInit := false
			var next, prev navSyncState
			readers.Watch(func() bool {
				next = navSyncState{
					polRed:   policyReduced.Get(),
					avail:    avail.Get(),
					sz:       vpSize.Get(),
					itemsRev: getItems().rev,
					reading:  getReading(),
				}
				return watchInit && next == prev
			}, func() {
				if lane.disposed {
					return
				}
				cur := next
				old := prev
				first := !watchInit
				prev = cur
				watchInit = true

				if cur.sz.Width > 0 && cur.sz.Height > 0 && st.viewportSize != cur.sz {
					if st.viewportSize != (ui.Size{}) && !st.glide.active {
						st.revealPending = true
					}
					st.viewportSize = cur.sz
				}

				snapChanged := first || old.itemsRev != cur.itemsRev || old.reading != cur.reading
				if snapChanged {
					column.Repaint()
				}

				reduced := cur.polRed || !cur.avail.CanAnimate() || lane.disabled
				offscreen := !cur.avail.InView && !cur.avail.BeforeLayout
				if offscreen {
					if snapChanged {
						// A document or progress change while already offscreen runs before the
						// next frame: settle scroll & marker immediately with zero animation.
						syncMotionAndReveal(c.Now(), true)
						return
					}
					// Transitioned offscreen during post-frame inView check: stop any active
					// motion without dirtying paint, preserving a pending reveal for return.
					if st.glide.active {
						st.revealPending = true
						st.stopGlide()
					}
					lane.target = cur.reading.target
					lane.value = float64(cur.reading.target)
					lane.stamp = c.Now()
					motionLoop.Stop()
					return
				}
				if !snapChanged && reduced && (st.glide.active || motionLoop.Running() || lane.value != float64(cur.reading.target)) {
					syncMotionAndReveal(c.Now(), true)
					return
				}
				if snapChanged || st.revealPending || st.glide.active || lane.value != float64(cur.reading.target) {
					scheduleSync()
				}
			})

			paintutil.RepaintOn(func() any {
				return tokStampMemo.Get()
			}, column)

			column.DrawOver(func(p *ui.Painter, box ui.Rect) {
				if !viewport.Valid() {
					return
				}
				if !lane.disposed {
					tok := paintutil.WindowTokens(p, tokens.Peek(), !avail.Peek().Inactive)
					lane.base, lane.accent = tok.Border.Hairline, tok.Selection.Mark
					rtl := rtlSig.Peek()
					lane.rtl = rtl
					disabled := p.Disabled()
					becameDisabled := disabled && !lane.disabled
					lane.disabled = disabled

					its := peekItems()
					rd := peekReading()
					lane.syncRows(its, &st.rowSlots, slotsVer)
					lane.measure(box.Y, laneMeasureKey{
						itemsRev: its.rev,
						slotsVer: slotsVer,
						tokStamp: tokStampMemo.Peek(),
						active:   rd.active,
						rtl:      rtl,
						colW:     box.W,
						colH:     box.H,
					})

					if becameDisabled {
						lane.value = float64(lane.target)
						if st.glide.active {
							st.settleReveal(viewport, column, true)
						}
						motionLoop.Stop()
					}

					vpResized := false
					vp := viewport.LayoutBounds()
					if vp.W > 0 && vp.H > 0 {
						vpSz := ui.Size{Width: vp.W, Height: vp.H}
						if st.viewportSize != vpSz {
							if st.viewportSize != (ui.Size{}) {
								vpResized = true
								if !st.glide.active {
									st.revealPending = true
								}
							}
							st.viewportSize = vpSz
						}
					}

					if vpResized && st.glide.active {
						if st.refreshGlide(p.Now(), viewport, column, isReducedPeek()) {
							motionLoop.Start()
						}
					}

					if rd.active >= 0 && rd.active < len(lane.rows) {
						row := lane.rows[rd.active]
						if row.height > 0 {
							cur := activeRow{key: rd.activeKey, top: row.top, height: row.height}
							if cur.moved(st.lastActive) || st.revealPending {
								_, gliding := st.revealActive(p.Now(), viewport, column, rd.activeKey, isReducedPeek())
								if gliding {
									motionLoop.Start()
								}
							}
						}
					}

					if !motionLoop.Running() && p.Now().After(lane.stamp) {
						lane.stamp = p.Now()
					}
				}
				lane.paint(p, box)
			})

			// Revealing a keyboard destination can move the host's reading
			// line. Record the marker from that frame without scrolling the
			// directory back to it. Later reading changes reveal normally.
			pageFocus := ui.NewSignal("")
			ui.Watch(pageFocus.Get, func(key, previous string) {
				if key != "" {
					ui.AfterFrame(func() { pageFocus.Set("") })
					return
				}
				if row, ok := st.rowSlots.Get(previous); !ok || !row.Focused() {
					return
				}
				rd := peekReading()
				if rd.active >= 0 && rd.active < len(lane.rows) {
					row := lane.rows[rd.active]
					if row.key == rd.activeKey && row.height > 0 {
						st.lastActive = activeRow{key: row.key, top: row.top, height: row.height}
					}
				}
			})

			revealFocus := func(targetKey string) bool {
				ready, gliding := st.revealRow(c.Now(), viewport, column, targetKey, isReducedPeek(), true)
				if !ready {
					return false
				}
				// A keyboard destination supersedes an active-row reveal left
				// pending when the directory went offscreen mid-glide.
				st.revealPending = false
				if gliding {
					motionLoop.Start()
				}
				// Reveal the landing area to the page without disturbing the
				// directory glide or widening the visible horizontal slice.
				vp, shown := viewport.LayoutBounds(), viewport.Shown()
				if row, ok := st.rowSlots.Get(targetKey); ok && shown.H < vp.H {
					b := row.LayoutBounds()
					h := min(vp.H, b.H+2*revealInset)
					y := max(0, min(b.Y-vp.Y-revealInset, vp.H-h))
					x := vp.W / 2
					if shown.W > 0 {
						x = shown.X + shown.W/2
					}
					viewport.Reveal(ui.Rect{X: x, Y: y, H: h})
					if viewport.LayoutBounds().Y != vp.Y {
						pageFocus.Set(targetKey)
					}
				}
				return true
			}

			// A newly replaced row can take focus before its first layout.
			// Retry once after that layout, only while the request still owns focus.
			ui.Watch(deferredFocus.Get, func(key, _ string) {
				if key == "" {
					return
				}
				ui.AfterFrame(func() {
					deferredFocus.Set("")
					if row, ok := st.rowSlots.Get(key); ok && row.Focused() {
						revealFocus(key)
					}
				})
			})

			focusIndex := func(idx int) {
				its := peekItems()
				if idx < 0 || idx >= len(its.keys) {
					return
				}
				key := its.keys[idx]
				if !st.rowSlots.Focus(key, ui.FocusOptions{PreventScroll: true, FocusVisible: true}) {
					return
				}
				deferredFocus.Set("")
				if !revealFocus(key) {
					deferredFocus.Set(key)
				}
			}

			focusDelta := func(rowKey string, delta int) {
				its := peekItems()
				if idx, ok := its.indexByKey[rowKey]; ok {
					focusIndex(idx + delta)
				}
			}

			column.Children(func() {
				rowBaseStyle := []s.Attr{
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(28),
					s.Justify(s.Start),
					s.PaddingTop(5),
					s.PaddingBottom(5),
					s.PaddingEnd(8),
					s.BorderWidth(0),
					s.BorderColor(s.Transparent),
				}

				attachKeyNav := func(b ui.Element, rowKey string) {
					b.OnKey(func(ev ui.KeyEvent) bool {
						if mount.RepeatActivation(ev) {
							return true
						}
						if ev.Mods != 0 {
							return false
						}
						switch ev.Key {
						case ui.KeyDown:
							focusDelta(rowKey, 1)
							return true
						case ui.KeyUp:
							focusDelta(rowKey, -1)
							return true
						case ui.KeyHome:
							focusIndex(0)
							return true
						case ui.KeyEnd:
							its := peekItems()
							focusIndex(len(its.keys) - 1)
							return true
						}
						return false
					})
				}

				mountRow := func(rowKey string, item rowView, getView, peekView func() rowView) ui.Element {
					get := func() rowView {
						if getView != nil {
							return getView()
						}
						return item
					}
					b := ui.ButtonBase().Style(rowBaseStyle...).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						v := get()
						color := tok.Text.Muted
						if v.isActive {
							color = tok.Text.Primary
						} else if v.isRead {
							color = tok.Text.Secondary
						}
						return s.Of(
							s.PaddingStart(24+v.indent),
							s.TextColor(color),
							s.Background(tok.RestingSurface(s.Transparent)),
							s.Radius(tok.Radius.Control),
							s.Hover(s.Background(tok.Surface.Hover)),
							s.Pressed(s.Background(tok.Surface.Pressed)),
						)
					}))
					st.rowSlots.Bind(rowKey, b)
					slotsVer++
					ui.OnCleanup(func() { slotsVer++ })
					ui.Effect(func() {
						tok := tokens.Get()
						tok.ConfigureFocusRing(b, false).FocusRingOffset(-tok.Focus.Width)
					})
					if getView != nil {
						b.Label(func() string { return getView().label })
						ui.Effect(func() {
							if getView().isActive {
								b.Current(ui.CurrentLocation)
							} else {
								b.Current(ui.CurrentNone)
							}
						})
					} else {
						b.Label(item.label)
						if item.isActive {
							b.Current(ui.CurrentLocation)
						}
					}
					b.Children(func() {
						var text ui.Element
						if getView == nil {
							text = ui.Text(item.label)
						} else {
							text = ui.Text(func() string { return getView().label })
						}
						text.Style(s.Width(s.Fill), s.MinWidth(0), s.Dynamic(func() s.Attr {
							weight := s.Regular
							if get().isActive {
								weight = s.Semibold
							}
							return s.Of(s.FontSize(tokens.Get().Typography.Caption), s.FontWeight(weight))
						}))
					})
					b.OnClick(func() {
						if o.OnNavigate == nil || !avail.Peek().CanAct() {
							return
						}
						id := item.id
						if peekView != nil {
							id = peekView().id
						}
						o.OnNavigate(id)
					})
					attachKeyNav(b, rowKey)
					return b
				}
				if itemsVer != nil {
					mount.ForStrings(func() []string { return getItems().keys }, func(rowKey string) {
						var position int
						var rv rowView
						hasRV := false
						rvVer := readers.VersionMemo(func() bool {
							its := getItems()
							idx, ok := its.indexByKey[rowKey]
							var next rowView
							if ok {
								position = idx
								item := its.items[idx]
								activeVer.Get()
								next = rowView{
									id:       item.ID,
									label:    item.Label,
									indent:   rowIndent(item.Level),
									isActive: idx == activeVal,
									isRead:   idx < activeVal,
								}
							}
							if hasRV && next == rv {
								return false
							}
							rv = next
							hasRV = true
							return true
						})
						b := mountRow(rowKey, rowView{}, func() rowView { rvVer.Get(); return rv }, func() rowView { rvVer.Peek(); return rv })
						handoff := mount.HandoffOnRemoval{PreventScroll: true, Candidates: func() []ui.Element {
							if lane.disposed {
								return nil
							}
							keys := peekItems().keys
							if len(keys) == 0 {
								return nil
							}
							row, _ := st.rowSlots.Get(keys[min(position, len(keys)-1)])
							return []ui.Element{row}
						}}
						mount.IgnoreInheritedRepeat(b)
						handoff.Watch(b)
					})
					return
				}
				if activeVer != nil {
					for i, item := range itemsVal.items {
						idx := i
						it := item
						var rv rowView
						hasRV := false
						rvVer := readers.VersionMemo(func() bool {
							activeVer.Get()
							next := rowView{
								id:       it.ID,
								label:    it.Label,
								indent:   rowIndent(it.Level),
								isActive: idx == activeVal,
								isRead:   idx < activeVal,
							}
							if hasRV && next == rv {
								return false
							}
							rv = next
							hasRV = true
							return true
						})
						mountRow(itemsVal.keys[i], rowView{}, func() rowView { rvVer.Get(); return rv }, func() rowView { rvVer.Peek(); return rv })
					}
					return
				}
				for i, item := range itemsVal.items {
					mountRow(itemsVal.keys[i], rowView{
						id: item.ID, label: item.Label, indent: rowIndent(item.Level), isActive: i == readingVal.active, isRead: i < readingVal.active,
					}, nil, nil)
				}
			})
		})
	})

	return root
}
