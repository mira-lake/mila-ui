package colorpicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	swatchItemSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08},
	}
	swatchItemTransition = &ui.Transition{
		Animation: swatchItemSpring,
		Position:  true,
		Opacity:   true,
		Pose:      true,
	}
	swatchHoverAnimSpec = ui.Animation{Duration: 90 * time.Millisecond}
)

func swatchesStrip(
	c *ui.Context,
	st *State,
	colorSig *ui.Signal[s.Color],
	tokens ui.Reader[*theme.Tokens],
	tokenStamp ui.Reader[uint64],
	dirReader ui.Reader[ui.Direction],
	readSwatches func() []s.Color,
	refreshSwatches func(),
	maxSwatches int,
	readDisabled func() bool,
	readReadOnly func() bool,
	reduced ui.Reader[bool],
	onChange func(s.Color),
	onSwatchesChange func([]s.Color),
	canEdit func() bool,
	registerCancel func(func()) func(),
	onMenuState func(*ui.Signal[bool], bool),
) {
	// A plain palette getter may change while the popup is closed or
	// between gestures. Proposals must use the current host palette.
	refreshSwatches()
	maxLimit := maxSwatches
	if maxLimit <= 0 {
		maxLimit = 7
	}

	ui.Show(func() bool {
		return len(readSwatches()) > 0 || onSwatchesChange != nil
	}, func() {
		peekSwatches := func() []s.Color {
			return ui.Untrack(readSwatches)
		}
		alive := true
		winHidden := c.WindowHidden()
		winActive := c.WindowActive()
		editableFn := func() bool { return !readDisabled() && !readReadOnly() }
		canMutateFn := func() bool { return !readDisabled() && !readReadOnly() && onSwatchesChange != nil }

		divider.Divider(divider.Options{Hairline: true, Decorative: true})

		row := ui.Row().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Wrap(true),
				s.Gap(swatchGap),
				s.Align(s.Center),
			).
			Role(ui.RoleGroup).
			Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerSwatchesLabel", nil)
			})

		store := newSwatchStore(readSwatches)
		store.row = row
		drag := &swatchDrag{}
		if registerCancel != nil {
			unreg := registerCancel(func() { drag.cancel(true) })
			ui.OnCleanup(unreg)
		}

		ui.OnCleanup(func() {
			alive = false
			drag.reset()
			store.dispose()
			row = ui.Element{}
		})

		readers.WatchFunc(func() [2]uint64 {
			return [2]uint64{
				store.entriesMemo.Get().rev,
				uint64(dirReader.Get()),
			}
		}, func(next, prev [2]uint64) {
			if !alive {
				return
			}
			store.markLayoutDirty()
			if next[0] != prev[0] {
				c.Post(func() {
					if alive {
						store.applyFocusIfAdopted(peekSwatches(), drag, editableFn, canMutateFn)
					}
				})
			}
		}, func(a, b [2]uint64) bool { return a == b })

		ui.AfterFrame(func() {
			if !alive || !store.row.Valid() {
				return
			}
			rb := store.row.LayoutBounds()
			resized := finiteRect32(rb) && (rb.W != store.lastRowSize.Width || rb.H != store.lastRowSize.Height)
			if store.layoutDirty || resized {
				store.refreshLayout(peekSwatches(), drag)
			}
		})

		runAction := func(act swatchAction) {
			if !alive || !canEdit() {
				return
			}
			if act.kind != swatchDrop && act.kind != swatchSelect {
				drag.cancel(true)
			}
			refreshSwatches()
			curSwatches := peekSwatches()
			origin := store.tileButtons[act.source]
			if act.kind == swatchAdd {
				origin = store.addBtnEl
			}
			f := act.apply(st, colorSig, curSwatches, maxLimit, nativeTheme(tokens.Peek()), onChange, onSwatchesChange)
			if !alive {
				return
			}
			if act.kind != swatchSelect {
				refreshSwatches()
			}
			if f != nil {
				f.origin = origin
				store.pendingFocus = f
				ui.Flush()
				if !alive {
					return
				}
				store.applyFocusIfAdopted(peekSwatches(), drag, editableFn, canMutateFn)
				c.Post(func() {
					if !alive || store.pendingFocus != f {
						return
					}
					store.applyFocusIfAdopted(peekSwatches(), drag, editableFn, canMutateFn)
					store.pendingFocus = nil
				})
			}
		}

		row.Children(func() {
			ui.For[string, string](func() []string { return store.entriesMemo.Get().keys }, func(k string) string { return k }, func(id string) {
				key := store.keyForID(id)
				paintColor := key.id.paintColor()

				var (
					readRGBA  func() colorcore.RGBA8
					hexNameFn func() string
				)
				if key.id.themed {
					resolvedMemo := readers.MemoFunc(func() colorcore.RGBA8 {
						return toCoreRGBAResolved(nativeTheme(tokens.Get()), key.id.raw)
					}, func(a, b colorcore.RGBA8) bool { return a == b })
					readRGBA = resolvedMemo.Get
					hexNameFn = func() string {
						return colorcore.FormatRGBA8(resolvedMemo.Get(), colorcore.FormatHex)
					}
				} else {
					fixedRGBA := key.id.rgba
					fixedHex := colorcore.FormatRGBA8(fixedRGBA, colorcore.FormatHex)
					readRGBA = func() colorcore.RGBA8 { return fixedRGBA }
					hexNameFn = func() string { return fixedHex }
				}

				selectedMemo := ui.NewMemo(func() bool {
					return toCoreRGBAResolved(nativeTheme(tokens.Get()), colorSig.Get()) == readRGBA()
				})

				hoveredSig := ui.NewSignal(false).OwnedWrite()
				pressedSig := ui.NewSignal(false).OwnedWrite()

				btn := ui.ButtonBase().
					Label(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerSwatchSelect", map[string]any{"color": hexNameFn()})
					}).
					Selected(selectedMemo.Get).
					Disabled(func() bool { return readDisabled() || readReadOnly() }).
					DimDisabled(ui.Untrack(readDisabled)).
					FocusRing(false)

				ui.Watch(readDisabled, func(d, _ bool) {
					if btn.Valid() {
						btn.DimDisabled(d)
					}
				})

				store.tileButtons[key] = btn
				ui.OnCleanup(func() {
					if store.tileButtons[key] == btn {
						delete(store.tileButtons, key)
					}
					btn = ui.Element{}
				})

				btn.Tooltip(func() string {
					if hoveredSig.Get() {
						return hexNameFn()
					}
					return ""
				})
				btn.OnHover(func(in bool) { hoveredSig.Set(in) })

				inView := btn.InView(ui.InViewOptions{})
				scaleAnim := ui.NewAnimated(1, swatchHoverAnimSpec)

				readers.WatchFunc(func() [4]bool {
					canAnim := !reduced.Get() && !winHidden.Get() && winActive.Get() && inView.Get() && !readDisabled()
					return [4]bool{hoveredSig.Get(), pressedSig.Get(), editableFn(), canAnim}
				}, func(next, _ [4]bool) {
					target := float32(1)
					if next[2] {
						if next[1] {
							target = 0.94
						} else if next[0] {
							target = 1.07
						}
					}
					if !next[3] {
						paintutil.Snap(scaleAnim, target)
						return
					}
					scaleAnim.Set(target)
				}, func(a, b [4]bool) bool { return a == b })

				btn.Style(
					s.Width(swatchSize),
					s.Height(swatchSize),
					s.NoShrink(true),
					paintutil.ControlRadius(tokens),
					ui.LivePose(ui.AnimatedPose{Scale: scaleAnim}),
					s.Dynamic(func() s.Attr {
						if !reduced.Get() && alive && winActive.Get() && !winHidden.Get() && !readDisabled() {
							return s.Of(
								ui.Animate(swatchItemTransition),
								s.Enter(s.Opacity(0), s.Scale(0.72)),
								s.Exit(s.Opacity(0), s.Scale(0.72)),
							)
						}
						return s.Of(ui.Animate(nil))
					}),
				)

				gesture := bindSwatchTileGesture(
					c, btn, key, store, drag, &alive, pressedSig,
					editableFn, canMutateFn, canEdit, peekSwatches, runAction,
				)

				remove := func() { runAction(swatchAction{kind: swatchRemove, source: key}) }
				earlier := func() { runAction(swatchAction{kind: swatchMove, source: key, step: -1}) }
				later := func() { runAction(swatchAction{kind: swatchMove, source: key, step: 1}) }

				btn.OnKey(func(ev ui.KeyEvent) bool {
					gesture.clearSuppress()
					if onSwatchesChange == nil || !ui.Untrack(canMutateFn) {
						return false
					}
					rtl := dirReader.Peek() == ui.RightToLeft
					earlierKey, laterKey := ui.KeyLeft, ui.KeyRight
					if rtl {
						earlierKey, laterKey = ui.KeyRight, ui.KeyLeft
					}
					if ev.Mods == 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace) {
						remove()
						return true
					}
					if ev.Mods == ui.Alt && ev.Key == earlierKey {
						earlier()
						return true
					}
					if ev.Mods == ui.Alt && ev.Key == laterKey {
						later()
						return true
					}
					return false
				})

				if onSwatchesChange != nil {
					bindSwatchContextMenu(c, btn, key, tokens, dirReader, readSwatches, canMutateFn, canEdit, earlier, later, remove, onMenuState)
				}

				readers.WatchFunc(func() [3]uint64 {
					var flags uint64
					if selectedMemo.Get() {
						flags |= 1
					}
					if btn.FocusVisible() {
						flags |= 2
					}
					flags |= uint64(dirReader.Get()) << 2
					return [3]uint64{
						tokenStamp.Get(),
						packRGBA8(readRGBA()),
						flags,
					}
				}, func(_, _ [3]uint64) {
					if btn.Valid() {
						btn.Repaint()
					}
				}, func(a, b [3]uint64) bool { return a == b })

				btn.Draw(func(p *ui.Painter, r ui.Rect) {
					tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
					swatchRadius := tok.Radius.Control
					paintColorWell(p, r, swatchRadius, paintColor, isDarkCanvas(tok), tok.Border.Subtle)
					if selectedMemo.Peek() {
						paintSwatchSelection(p, r, swatchRadius, paintColor)
					}
					if ui.Untrack(btn.FocusVisible) {
						paintSampleFocus(p, r, swatchRadius, tok.Focus)
					}
				})
			})

			if onSwatchesChange != nil {
				ui.Show(func() bool {
					return len(readSwatches()) < maxLimit
				}, func() {
					addLabel := func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerSwatchAdd", nil)
					}
					addBtn := button.IconButton(addLabel, icons.Plus(), button.Style{
						Size:    button.Compact,
						Variant: button.Quiet,
					}).Disabled(func() bool { return !canMutateFn() }).Style(
						s.Width(swatchSize),
						s.Height(swatchSize),
						paintutil.ControlRadius(tokens),
					)
					store.addBtnEl = addBtn
					ui.OnCleanup(func() {
						if store.addBtnEl == addBtn {
							store.addBtnEl = ui.Element{}
						}
					})
					mount.BindGuardedClick(addBtn, func() bool {
						return ui.Untrack(canMutateFn)
					}, func() {
						runAction(swatchAction{kind: swatchAdd})
					})
				})
			}
		})
	})
}

func paintSwatchSelection(p *ui.Painter, r ui.Rect, radius float32, color s.Color) {
	resolved := paintutil.Color(p.Theme(), color).SRGB()
	ring := sampleLightInk
	if resolved.A > 140 && colorcore.RelativeLuminance(toCoreRGBA(resolved)) > 0.45 {
		ring = sampleDarkInk
	}
	const inset float32 = 3
	inner := ui.Rect{X: r.X + inset, Y: r.Y + inset, W: r.W - 2*inset, H: r.H - 2*inset}
	p.Border(inner, ring, 1.75, theme.NestedRadius(radius, inset))
}
