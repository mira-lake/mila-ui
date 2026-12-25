package tableofcontents

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// State retains directory focus, scrolling and a finite reading animation.
// Use one state per mounted navigation surface; do not copy it after first use.
type State struct {
	rowSlots      handlepool.Slots[string]
	lastActive    activeRow
	manualUntil   time.Time
	viewportSize  ui.Size
	revealPending bool
	glide         scrollGlide
	scroll        *ui.ScrollState
	onScroll      func(y, maxY, vpH float32)
}

// Reset releases retained row element slots and resets transient navigation
// and scroll-glide state while keeping the state reusable on subsequent
// mounts. Safe on a nil receiver and idempotent.
func (st *State) Reset() {
	if st == nil {
		return
	}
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
	policyReduced := motion.Reduced()
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	if st == nil {
		st = &State{}
	}
	mount.Bind(st, (*State).Reset)

	var (
		snapMemo   *ui.Memo[*tocSnapshot]
		staticSnap tocSnapshot
	)
	if readItems != nil || readReading != nil {
		snapMemo = ui.NewMemoFunc(func() *tocSnapshot {
			curItems := staticItems
			if readItems != nil {
				curItems = readItems()
			}
			curReading := staticReading
			if readReading != nil {
				curReading = readReading()
			}
			snap := buildSnapshot(curItems, curReading)
			return &snap
		}, func(a, b *tocSnapshot) bool { return equalSnapshots(*a, *b) })
	} else {
		staticSnap = buildSnapshot(staticItems, staticReading)
	}

	peekSnap := func() tocSnapshot {
		if snapMemo != nil {
			return *snapMemo.Peek()
		}
		return staticSnap
	}

	readLabel := func() string {
		if v := prop.ReadText(o.Label); v != "" {
			return v
		}
		return i18n.Text("contentsTitle", nil)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleNavigation).Label(readLabel)
	inView := root.InView(ui.InViewOptions{})

	root.Children(func() {
		ui.Text(readLabel).Style(
			s.NoShrink(true),
			s.FontWeight(s.Semibold),
			s.MarginBottom(10),
			paintutil.Caption(tokens),
		)

		if st.scroll == nil {
			st.scroll = ui.NewScrollState()
		}
		viewport := ui.ScrollView().TrackScroll(st.scroll).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), viewportHeightAttr(o.Height))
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
		ui.OnCleanup(func() { st.onScroll = nil })
		ui.Effect(func() {
			applyEdgeMask(st.scroll.Y(), st.scroll.MaxY(), vpSize.Get().Height, tokens.Get().Text.Primary)
		})
		deferredFocus := ui.NewSignal("")
		viewport.OnScroll(func(ui.ScrollEvent) bool {
			deferredFocus.Set("")
			st.cancelForManualScroll(c.Now())
			return false
		})

		viewport.Children(func() {
			column := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingTop(6), s.PaddingBottom(6))

			initialSnap := peekSnap()
			lane := &laneGeometry{
				value:  float64(initialSnap.target),
				target: initialSnap.target,
				stamp:  c.Now(),
				base:   tokens.Peek().Border.Hairline,
				accent: tokens.Peek().Selection.Mark,
			}
			rtlSig := mount.WatchRTL(c, column, func(rtl bool) {
				if !lane.disposed {
					lane.rtl = rtl
					column.Repaint()
				}
			})
			lane.rtl = rtlSig.Peek()

			isReducedPeek := func() bool {
				return policyReduced.Peek() || c.Instant() || lane.disabled ||
					winHidden.Peek() || !winActive.Peek() || !inView.Peek()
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
				snap := peekSnap()
				goal := float64(snap.target)
				if lane.target != snap.target || (reduced && lane.value != goal) {
					switch {
					case reduced, snap.target < 0, lane.stamp.IsZero(), now.Before(lane.stamp):
						if lane.value != goal {
							lane.value = goal
							column.Repaint()
						}
						lane.target = snap.target
						lane.stamp = now
					default:
						if !motionLoop.Running() && lane.value == float64(lane.target) {
							lane.stamp = now
						}
						lane.target = snap.target
						if lane.value != goal {
							motionLoop.Start()
							column.Repaint()
						}
					}
				}
				st.revealActive(now, viewport, column, snap.activeKey, reduced)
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
				polRed    bool
				hidden    bool
				activeWin bool
				visible   bool
				sz        ui.Size
				snap      *tocSnapshot
			}
			var seenInView bool
			readers.WatchAny(func() any {
				snap := &staticSnap
				if snapMemo != nil {
					snap = snapMemo.Get()
				}
				return navSyncState{
					polRed:    policyReduced.Get(),
					hidden:    winHidden.Get(),
					activeWin: winActive.Get(),
					visible:   inView.Get(),
					sz:        vpSize.Get(),
					snap:      snap,
				}
			}, func(nextRaw, prevRaw any) {
				if lane.disposed {
					return
				}
				next := nextRaw.(navSyncState)
				snap := *next.snap

				if next.sz.Width > 0 && next.sz.Height > 0 && st.viewportSize != next.sz {
					if st.viewportSize != (ui.Size{}) && !st.glide.active {
						st.revealPending = true
					}
					st.viewportSize = next.sz
				}

				snapChanged := prevRaw == nil || prevRaw.(navSyncState).snap != next.snap
				if snapChanged {
					column.Repaint()
				}

				reduced := next.polRed || next.hidden || !next.activeWin || !next.visible || lane.disabled
				if !next.visible && seenInView {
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
					lane.target = snap.target
					lane.value = float64(snap.target)
					lane.stamp = c.Now()
					motionLoop.Stop()
					return
				}
				if next.visible {
					seenInView = true
				}
				if !snapChanged && reduced && (st.glide.active || motionLoop.Running() || lane.value != float64(snap.target)) {
					syncMotionAndReveal(c.Now(), true)
					return
				}
				if snapChanged || st.revealPending || st.glide.active || lane.value != float64(snap.target) {
					scheduleSync()
				}
			})

			paintutil.RepaintOn(func() any {
				return paintutil.TokenStamp(tokens.Get())
			}, column)

			column.DrawOver(func(p *ui.Painter, box ui.Rect) {
				if !viewport.Valid() {
					return
				}
				if !lane.disposed {
					tok := paintutil.WindowTokens(p, tokens.Peek(), winActive.Peek())
					lane.base, lane.accent = tok.Border.Hairline, tok.Selection.Mark
					lane.rtl = rtlSig.Peek()
					disabled := p.Disabled()
					becameDisabled := disabled && !lane.disabled
					lane.disabled = disabled

					snap := peekSnap()
					lane.syncRows(snap, &st.rowSlots)
					lane.measure(box.Y)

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

					if snap.active >= 0 && snap.active < len(lane.rows) {
						row := lane.rows[snap.active]
						if row.height > 0 {
							cur := activeRow{key: snap.activeKey, top: row.top, height: row.height}
							if cur.moved(st.lastActive) || st.revealPending {
								_, gliding := st.revealActive(p.Now(), viewport, column, snap.activeKey, isReducedPeek())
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
				snap := peekSnap()
				if snap.active >= 0 && snap.active < len(lane.rows) {
					row := lane.rows[snap.active]
					if row.key == snap.activeKey && row.height > 0 {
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
				snap := peekSnap()
				if idx < 0 || idx >= len(snap.keys) {
					return
				}
				key := snap.keys[idx]
				if !st.rowSlots.Focus(key, ui.FocusOptions{PreventScroll: true, FocusVisible: true}) {
					return
				}
				deferredFocus.Set("")
				if !revealFocus(key) {
					deferredFocus.Set(key)
				}
			}

			focusDelta := func(rowKey string, delta int) {
				snap := peekSnap()
				if idx, ok := snap.indexByKey[rowKey]; ok {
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
							snap := peekSnap()
							focusIndex(len(snap.keys) - 1)
							return true
						}
						return false
					})
				}

				mountRow := func(rowKey string, item rowView, view *ui.Memo[*rowView]) {
					get := func() rowView {
						if view != nil {
							return *view.Get()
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
					ui.Effect(func() { tokens.Get().ConfigureFocusRing(b, false) })
					if view != nil {
						b.Label(func() string { return view.Get().label })
						ui.Effect(func() {
							if view.Get().isActive {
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
						if view == nil {
							text = ui.Text(item.label)
						} else {
							text = ui.Text(func() string { return view.Get().label })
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
						if o.OnNavigate == nil {
							return
						}
						id := item.id
						if view != nil {
							id = view.Peek().id
						}
						o.OnNavigate(id)
					})
					attachKeyNav(b, rowKey)
				}
				if snapMemo != nil {
					mount.ForStrings(func() []string { return snapMemo.Get().keys }, func(rowKey string) {
						view := ui.NewMemoFunc(func() *rowView {
							snap := snapMemo.Get()
							idx, ok := snap.indexByKey[rowKey]
							if !ok {
								return &rowView{}
							}
							item := snap.items[idx]
							return &rowView{
								id:       item.ID,
								label:    item.Label,
								indent:   rowIndent(item.Level),
								isActive: idx == snap.active,
								isRead:   idx < snap.active,
							}
						}, func(a, b *rowView) bool { return *a == *b })

						mountRow(rowKey, rowView{}, view)
					})
					return
				}
				for i, item := range staticSnap.items {
					mountRow(staticSnap.keys[i], rowView{
						id: item.ID, label: item.Label, indent: rowIndent(item.Level), isActive: i == staticSnap.active, isRead: i < staticSnap.active,
					}, nil)
				}
			})
		})
	})

	return root
}
