package tableofcontents

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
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
}

// Close releases retained row element slots and resets transient navigation
// state. It is nil-safe and idempotent.
func (st *State) Close() {
	if st == nil {
		return
	}
	st.rowSlots.Clear()
	*st = State{}
}

// Options configures navigation. OnNavigate receives a heading identity; the
// host performs the real scroll using the same Offset as Reading. ReduceMotion
// makes the reading marker and directory scroll immediate. Height bounds the
// directory independently.
//
// Optional *Reader fields supply reactive overrides (for example *ui.Signal or
// *ui.Memo) so live document, scroll progress, label, height, or motion-policy
// updates apply in place without remounting rows or dropping keyboard focus.
// Nil and typed-nil readers fall back to their static counterparts.
type Options struct {
	Label              string
	LabelReader        ui.Reader[string]
	Height             float32
	HeightReader       ui.Reader[float32]
	ReduceMotion       bool
	ReduceMotionReader ui.Reader[bool]
	ItemsReader        ui.Reader[[]Item]
	ReadingReader      ui.Reader[Reading]
	OnNavigate         func(string)
}

func viewportHeightAttr(h float32) s.Attr {
	if uimath.FinitePositive(h) {
		return s.Height(h)
	}
	return s.MaxHeight(360)
}

func paintTokens(p *ui.Painter, tok *theme.Tokens, winActive bool) *theme.Tokens {
	pt := p.Theme()
	if pt == nil {
		return tok
	}
	if tok != nil && tok.Native != nil {
		if pt == tok.Native {
			return tok
		}
		if !winActive &&
			pt.Dark == tok.Native.Dark &&
			pt.Background == tok.Native.Background &&
			pt.Surface == tok.Native.Surface &&
			pt.Text == tok.Native.Text &&
			pt.Border == tok.Native.Border &&
			pt.InactiveAccent == tok.Native.InactiveAccent {
			return tok
		}
	}
	return theme.TokensPtrFor(pt)
}

// Navigation draws a compact directory whose labels and continuous lane share
// actual native row bounds. Items and reading must describe one document revision.
// Tab visits native buttons; arrows and Home/End move focus within this landmark.
// A nil state uses element-local fallback state scoped to the mounted navigation.
func Navigation(st *State, items []Item, r Reading, o Options) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	policyReduced := motion.Reduced(false)
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()

	var (
		labelR   ui.Reader[string]
		heightR  ui.Reader[float32]
		reduceR  ui.Reader[bool]
		itemsR   ui.Reader[[]Item]
		readingR ui.Reader[Reading]
	)
	if !isNilReader(o.LabelReader) {
		labelR = o.LabelReader
	}
	if !isNilReader(o.HeightReader) {
		heightR = o.HeightReader
	}
	if !isNilReader(o.ReduceMotionReader) {
		reduceR = o.ReduceMotionReader
	}
	if !isNilReader(o.ItemsReader) {
		itemsR = o.ItemsReader
	}
	if !isNilReader(o.ReadingReader) {
		readingR = o.ReadingReader
	}

	if st == nil {
		st = &State{}
	}
	mount.Bind(st, (*State).Close)

	var (
		snapMemo   *ui.Memo[tocSnapshot]
		staticSnap tocSnapshot
	)
	if itemsR != nil || readingR != nil {
		staticItems := slices.Clone(items)
		staticReading := r
		snapMemo = ui.NewMemoFunc(func() tocSnapshot {
			curItems := staticItems
			if itemsR != nil {
				curItems = itemsR.Get()
			}
			curReading := staticReading
			if readingR != nil {
				curReading = readingR.Get()
			}
			return buildSnapshot(curItems, curReading)
		}, equalSnapshots)
	} else {
		staticSnap = buildSnapshot(items, r)
	}

	peekSnap := func() tocSnapshot {
		if snapMemo != nil {
			return snapMemo.Peek()
		}
		return staticSnap
	}

	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Role(ui.RoleNavigation)
	switch {
	case labelR != nil:
		root.Label(func() string {
			if v := labelR.Get(); v != "" {
				return v
			}
			return i18n.Text("contentsTitle", nil)
		})
	case o.Label != "":
		root.Label(o.Label)
	default:
		root.Label(func() string {
			return i18n.Text("contentsTitle", nil)
		})
	}

	inView := root.InView(ui.InViewOptions{})

	root.Children(func() {
		headerStyle := []s.Attr{
			s.FontWeight(s.Semibold),
			s.MarginBottom(10),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}),
		}
		switch {
		case labelR != nil:
			ui.Text(func() string {
				if v := labelR.Get(); v != "" {
					return v
				}
				return i18n.Text("contentsTitle", nil)
			}).Style(headerStyle...)
		case o.Label != "":
			ui.Text(o.Label).Style(headerStyle...)
		default:
			ui.Text(func() string {
				return i18n.Text("contentsTitle", nil)
			}).Style(headerStyle...)
		}

		heightAttr := viewportHeightAttr(o.Height)
		if heightR != nil {
			heightAttr = s.Dynamic(func() s.Attr {
				return viewportHeightAttr(heightR.Get())
			})
		}

		viewport := ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), heightAttr)
		vpSize := viewport.Size()
		viewport.OnScroll(func(ui.ScrollEvent) bool {
			st.cancelForManualScroll(c.Now())
			return false
		})

		viewport.Children(func() {
			column := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.PaddingTop(6), s.PaddingBottom(6))

			initialSnap := peekSnap()
			initialTok := tokens.Peek()
			lane := &laneGeometry{
				value:  float64(initialSnap.target),
				target: initialSnap.target,
				stamp:  c.Now(),
				rtl:    ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft }),
				base:   initialTok.Border.Hairline,
				accent: initialTok.Selection.Mark,
			}

			isReducedPeek := func() bool {
				optRed := o.ReduceMotion
				if reduceR != nil {
					optRed = reduceR.Peek()
				}
				return optRed || policyReduced.Peek() || c.Instant() || lane.disabled ||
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

			var (
				seenInView  bool
				prevSnap    tocSnapshot
				hasPrevSnap bool
			)
			ui.Effect(func() {
				optRed := o.ReduceMotion
				if reduceR != nil {
					optRed = reduceR.Get()
				}
				polRed := policyReduced.Get()
				hidden := winHidden.Get()
				activeWin := winActive.Get()
				visible := inView.Get()
				sz := vpSize.Get()

				var snap tocSnapshot
				if snapMemo != nil {
					snap = snapMemo.Get()
				} else {
					snap = staticSnap
				}
				if lane.disposed {
					return
				}

				if sz.Width > 0 && sz.Height > 0 && st.viewportSize != sz {
					if st.viewportSize != (ui.Size{}) && !st.glide.active {
						st.revealPending = true
					}
					st.viewportSize = sz
				}

				snapChanged := !hasPrevSnap || !equalSnapshots(prevSnap, snap)
				if snapChanged {
					prevSnap = snap
					hasPrevSnap = true
					column.Repaint()
				}

				reduced := optRed || polRed || hidden || !activeWin || !visible || lane.disabled
				if !visible && seenInView {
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
				if visible {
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

			ui.Effect(func() {
				_ = c.Direction()
				_ = tokens.Get()
				if !lane.disposed {
					column.Repaint()
				}
			})

			var dirRow, dirProbe ui.Element

			column.DrawOver(func(p *ui.Painter, box ui.Rect) {
				if !lane.disposed {
					tok := paintTokens(p, tokens.Peek(), winActive.Peek())
					lane.base, lane.accent = tok.Border.Hairline, tok.Selection.Mark
					if rb, pb := dirRow.LayoutBounds(), dirProbe.LayoutBounds(); rb.W > 0 && pb.W > 0 {
						lane.rtl = pb.X > rb.X+0.5
					}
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

			focusIndex := func(idx int) {
				snap := peekSnap()
				if idx < 0 || idx >= len(snap.keys) {
					return
				}
				targetKey := snap.keys[idx]
				st.rowSlots.Focus(targetKey, ui.FocusOptions{PreventScroll: true})
				if _, gliding := st.revealRow(c.Now(), viewport, column, targetKey, isReducedPeek(), true); gliding {
					motionLoop.Start()
				}
			}

			focusDelta := func(rowKey string, delta int) {
				snap := peekSnap()
				if idx, ok := snap.indexByKey[rowKey]; ok {
					focusIndex(idx + delta)
				}
			}

			column.Children(func() {
				// Out-of-flow 2x1 probe resolves the effective subtree direction
				// (honoring both window SetDirection and ancestor Direction overrides).
				dirRow = ui.Row().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0),
					s.Width(2), s.Height(1),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				dirRow.Children(func() {
					dirProbe = ui.Box().Style(s.Width(1), s.Height(1)).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				})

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

				if snapMemo != nil {
					keysMemo := ui.NewMemoFunc(func() []string {
						return snapMemo.Get().keys
					}, slices.Equal)

					ui.For(keysMemo, func(k string) string { return k }, func(rowKey string) {
						view := ui.NewMemo(func() rowView {
							snap := snapMemo.Get()
							idx, ok := snap.indexByKey[rowKey]
							if !ok {
								return rowView{}
							}
							item := snap.items[idx]
							return rowView{
								id:       item.ID,
								label:    item.Label,
								indent:   rowIndent(item.Level),
								isActive: idx == snap.active,
								isRead:   idx < snap.active,
							}
						})

						b := ui.ButtonBase().Style(append(slices.Clone(rowBaseStyle), s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							v := view.Get()
							color := tok.Text.Muted
							if v.isRead {
								color = tok.Text.Secondary
							}
							if v.isActive {
								color = tok.Text.Primary
							}
							return s.Of(
								s.PaddingStart(24+v.indent),
								s.TextColor(color),
								s.Background(tok.RestingSurface(s.Transparent)),
								s.Radius(tok.Radius.Control),
								s.Hover(s.Background(tok.Surface.Hover)),
								s.Pressed(s.Background(tok.Surface.Pressed)),
							)
						}))...).Label(func() string {
							return view.Get().label
						})

						st.rowSlots.Bind(rowKey, b)
						ui.Effect(func() {
							tokens.Get().ConfigureFocusRing(b, false)
						})
						ui.Effect(func() {
							if view.Get().isActive {
								b.Current(ui.CurrentLocation)
							} else {
								b.Current(ui.CurrentNone)
							}
						})

						b.Children(func() {
							ui.Text(func() string {
								return view.Get().label
							}).Style(
								s.Width(s.Fill),
								s.MinWidth(0),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									weight := s.Regular
									if view.Get().isActive {
										weight = s.Semibold
									}
									return s.Of(s.FontSize(tok.Typography.Caption), s.FontWeight(weight))
								}),
							)
						})

						b.OnClick(func() {
							if o.OnNavigate != nil {
								o.OnNavigate(view.Peek().id)
							}
						})
						attachKeyNav(b, rowKey)
					})
					return
				}

				for i, item := range staticSnap.items {
					rowKey := staticSnap.keys[i]
					indent := rowIndent(item.Level)
					isActive := i == staticSnap.active
					isRead := i < staticSnap.active
					itemID := item.ID
					itemLabel := item.Label

					b := ui.ButtonBase().Style(append(slices.Clone(rowBaseStyle),
						s.PaddingStart(24+indent),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							color := tok.Text.Muted
							if isRead {
								color = tok.Text.Secondary
							}
							if isActive {
								color = tok.Text.Primary
							}
							return s.Of(
								s.TextColor(color),
								s.Background(tok.RestingSurface(s.Transparent)),
								s.Radius(tok.Radius.Control),
								s.Hover(s.Background(tok.Surface.Hover)),
								s.Pressed(s.Background(tok.Surface.Pressed)),
							)
						}),
					)...).Label(itemLabel)

					st.rowSlots.Bind(rowKey, b)
					ui.Effect(func() {
						tokens.Get().ConfigureFocusRing(b, false)
					})
					if isActive {
						b.Current(ui.CurrentLocation)
					}

					b.Children(func() {
						weight := s.Regular
						if isActive {
							weight = s.Semibold
						}
						ui.Text(itemLabel).Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.FontWeight(weight),
							s.Dynamic(func() s.Attr {
								return s.FontSize(tokens.Get().Typography.Caption)
							}),
						)
					})

					b.OnClick(func() {
						if o.OnNavigate != nil {
							o.OnNavigate(itemID)
						}
					})
					attachKeyNav(b, rowKey)
				}
			})
		})
	})

	return root
}
