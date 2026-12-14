package colorpicker

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

var swatchPairSeed = maphash.MakeSeed()

// String returns the compact key shown in the automation tree.
func (k swatchItemKey) String() string {
	c := k.id.rgba
	token := 0
	if k.id.themed {
		raw := k.id.raw
		token = raw.Token()
		if token == 0 {
			// LightDark pairs have opaque, process-local identities.
			return fmt.Sprintf("swatch-pair-%016x-%d", maphash.Comparable(swatchPairSeed, raw), k.ord)
		}
		c = toCoreRGBA(raw)
	}
	return keyutil.HashKey("swatch-", string([]byte{byte(token), c.R, c.G, c.B, c.A})) + "-" + strconv.Itoa(k.ord)
}

type swatchRenderEntry struct {
	key   swatchItemKey
	color s.Color
}

func buildSwatchEntries(swatches []s.Color) []swatchRenderEntry {
	if len(swatches) == 0 {
		return nil
	}
	out := make([]swatchRenderEntry, len(swatches))
	ords := make(map[swatchIdentity]int, len(swatches))
	for i, sw := range swatches {
		id := swatchIDFor(sw)
		ord := ords[id]
		ords[id] = ord + 1
		out[i] = swatchRenderEntry{key: swatchItemKey{id: id, ord: ord}, color: sw}
	}
	return out
}

func swatchEntriesEqual(a, b []swatchRenderEntry) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].key != b[i].key || a[i].color != b[i].color {
			return false
		}
	}
	return true
}

func memoizeSwatches(fn func() []s.Color) func() []s.Color {
	if fn == nil {
		return func() []s.Color { return nil }
	}
	m := ui.NewMemoFunc(func() *[]s.Color {
		value := slices.Clone(fn())
		return &value
	}, func(a, b *[]s.Color) bool { return slices.Equal(*a, *b) })
	return func() []s.Color { return *m.Get() }
}

func swatchesStrip(
	c *ui.Context,
	st *State,
	colorSig *ui.Signal[s.Color],
	tokens ui.Reader[*theme.Tokens],
	dirReader ui.Reader[ui.Direction],
	readSwatches func() []s.Color,
	maxSwatches int,
	readDisabled func() bool,
	readReadOnly func() bool,
	reduced ui.Reader[bool],
	onChange func(s.Color),
	onSwatchesChange func([]s.Color),
	canEdit func() bool,
) {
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

		drag := &swatchDrag{}
		tileButtons := make(map[swatchItemKey]ui.Element)
		var addBtnEl ui.Element
		var pendingFocus *swatchFocus
		transferringDragFocus := false

		ui.OnCleanup(func() {
			alive = false
			clear(tileButtons)
			addBtnEl = ui.Element{}
			row = ui.Element{}
		})

		applyFocusIfAdopted := func(curSwatches []s.Color) {
			f := pendingFocus
			if f == nil {
				return
			}
			if !slices.Equal(f.order, curSwatches) {
				return
			}
			pendingFocus = nil
			if f.drag && drag.active && f.index >= 0 && f.index < len(curSwatches) {
				drag.source = swatchKeyAt(curSwatches, f.index)
				drag.lastTarget = drag.source
				drag.order = slices.Clone(curSwatches)
			}
			if !ui.Untrack(editableFn) {
				return
			}
			if f.index == -1 {
				if ui.Untrack(canMutateFn) && addBtnEl.Valid() {
					addBtnEl.Focus(ui.FocusOptions{PreventScroll: true})
				}
				return
			}
			if f.index >= 0 && f.index < len(curSwatches) {
				targetKey := swatchKeyAt(curSwatches, f.index)
				if btn, ok := tileButtons[targetKey]; ok && btn.Valid() {
					if f.drag && drag.active {
						transferringDragFocus = true
					}
					btn.Focus(ui.FocusOptions{PreventScroll: true})
					transferringDragFocus = false
				}
			}
		}

		type swatchSnapshot struct {
			rev     uint64
			keys    []string
			byKey   map[string]swatchRenderEntry
			entries []swatchRenderEntry
		}
		var snapRev uint64
		entriesMemo := ui.NewMemoFunc(func() *swatchSnapshot {
			entries := buildSwatchEntries(readSwatches())
			snapRev++
			snap := &swatchSnapshot{
				rev:     snapRev,
				entries: entries,
				keys:    make([]string, len(entries)),
				byKey:   make(map[string]swatchRenderEntry, len(entries)),
			}
			for i, e := range entries {
				k := e.key.String()
				snap.keys[i], snap.byKey[k] = k, e
			}
			return snap
		}, func(a, b *swatchSnapshot) bool { return swatchEntriesEqual(a.entries, b.entries) })

		runAction := func(act swatchAction) {
			if !alive || !canEdit() {
				return
			}
			curSwatches := peekSwatches()
			f := act.apply(st, colorSig, curSwatches, maxLimit, nativeTheme(tokens.Peek()), onChange, onSwatchesChange)
			if f != nil {
				pendingFocus = f
				ui.Flush()
				applyFocusIfAdopted(peekSwatches())
				c.Post(func() {
					if !alive || pendingFocus == nil {
						return
					}
					applyFocusIfAdopted(peekSwatches())
					pendingFocus = nil
				})
			}
		}

		ui.Watch(func() uint64 { return entriesMemo.Get().rev }, func(_, _ uint64) {
			if !alive {
				return
			}
			c.Post(func() {
				if alive {
					applyFocusIfAdopted(peekSwatches())
				}
			})
		})

		row.Children(func() {
			ui.For[string, string](func() []string { return entriesMemo.Get().keys }, func(k string) string { return k }, func(id string) {
				key := entriesMemo.Peek().byKey[id].key
				resolvedMemo := ui.NewMemoFunc(func() *colorcore.RGBA8 {
					value := toCoreRGBAResolved(nativeTheme(tokens.Get()), entriesMemo.Get().byKey[id].color)
					return &value
				}, func(a, b *colorcore.RGBA8) bool { return *a == *b })
				hexNameFn := func() string {
					return colorcore.FormatRGBA8(*resolvedMemo.Get(), colorcore.FormatHex)
				}

				selectedMemo := ui.NewMemo(func() bool {
					if colorSig == nil {
						return false
					}
					return toCoreRGBAResolved(nativeTheme(tokens.Get()), colorSig.Get()) == *resolvedMemo.Get()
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

				tileButtons[key] = btn
				ui.OnCleanup(func() {
					if tileButtons[key] == btn {
						delete(tileButtons, key)
					}
					if drag.active && drag.captured == key {
						drag.reset()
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

				ui.Watch(func() [4]bool {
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
				})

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

				var (
					suppressClick  bool
					releaseEnabled bool
					blockClick     bool
				)
				btn.ObserveInput(func(ev ui.InputEvent) {
					switch ev.Kind {
					case ui.InputPointerUp:
						if ev.Button == 0 && !ev.Canceled {
							releaseEnabled = true
						}
					case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown:
						blockClick = false
					}
				})

				btn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						suppressClick = false
						blockClick = false
						releaseEnabled = false
						if ev.Button != 0 {
							if drag.active && drag.captured == key {
								drag.reset()
							}
							pressedSig.Set(false)
							return
						}
						if !ui.Untrack(editableFn) || !canEdit() {
							return
						}
						pressedSig.Set(true)
						if ui.Untrack(canMutateFn) {
							pt, ok := paintutil.PointerLocal(row, ev)
							rowX := pt.X
							if !ok {
								rowX = ev.X + btn.LayoutBounds().X - row.LayoutBounds().X
							}
							drag.begin(key, rowX, peekSwatches())
						}
					case ui.PointerMove:
						if !drag.active || drag.captured != key || !ui.Untrack(canMutateFn) {
							return
						}
						if !canEdit() {
							drag.reset()
							pressedSig.Set(false)
							return
						}
						act := drag.trackMove(row, btn, ev.Window.X, ev.Window.Y, ev.X, dirReader.Peek() == ui.RightToLeft, peekSwatches())
						if act.kind != swatchIdle {
							runAction(act)
						}
					case ui.PointerRelease:
						pressedSig.Set(false)
						if ev.Button == 0 {
							r := btn.LayoutBounds()
							inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
							if !releaseEnabled && inBox {
								blockClick = true
								c.Post(func() {
									if alive {
										blockClick = false
									}
								})
							}
							releaseEnabled = false
						}
						if drag.active && drag.captured == key {
							wasMoved := drag.moved
							drag.reset()
							if ev.Button == 0 && wasMoved {
								suppressClick = true
								c.Post(func() {
									if alive {
										suppressClick = false
									}
								})
							} else {
								suppressClick = false
							}
						} else if ev.Button != 0 {
							suppressClick = false
						}
					case ui.PointerCancel:
						suppressClick = false
						blockClick = false
						releaseEnabled = false
						pressedSig.Set(false)
						if drag.active && drag.captured == key {
							drag.reset()
						}
					}
				})
				btn.OnPressOutside(func() {
					suppressClick = false
					blockClick = false
					releaseEnabled = false
					pressedSig.Set(false)
					if drag.active && drag.captured == key {
						drag.reset()
					}
				})
				btn.OnFocus(func(focused bool) {
					if !focused {
						if transferringDragFocus {
							return
						}
						suppressClick = false
						blockClick = false
						releaseEnabled = false
						pressedSig.Set(false)
						if drag.active && drag.captured == key {
							drag.reset()
						}
					}
				})

				btn.OnClick(func() {
					if suppressClick {
						suppressClick = false
						return
					}
					if blockClick {
						blockClick = false
						return
					}
					if !ui.Untrack(editableFn) {
						return
					}
					runAction(swatchAction{kind: swatchSelect, source: key})
				})

				remove := func() { runAction(swatchAction{kind: swatchRemove, source: key}) }
				earlier := func() { runAction(swatchAction{kind: swatchMove, source: key, step: -1}) }
				later := func() { runAction(swatchAction{kind: swatchMove, source: key, step: 1}) }

				btn.OnKey(func(ev ui.KeyEvent) bool {
					suppressClick = false
					blockClick = false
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
					menuOpen := ui.NewSignal(false)
					cm := ui.ContextMenuBase(btn, menuOpen)
					cm.Popup(func(panel ui.Element) {
						paintutil.FloatingSurface(panel, tokens).Style(
							s.BorderColor(func() s.Color {
								tok := tokens.Get()
								if tok.HighContrast {
									return tok.Border.Control
								}
								return tok.Border.Floating
							}),
							s.Direction(s.Vertical),
							s.MinWidth(164),
							s.Padding(4),
							s.Gap(2),
						)
						rtl := dirReader.Peek() == ui.RightToLeft
						earlierIcon, laterIcon := icons.ChevronLeft(), icons.ChevronRight()
						if rtl {
							earlierIcon, laterIcon = icons.ChevronRight(), icons.ChevronLeft()
						}
						swatchMenuItem(c, cm.Item(), "colorPickerSwatchMoveLeft", earlierIcon,
							func() bool {
								if !canMutateFn() {
									return true
								}
								return key.index(readSwatches()) <= 0
							},
							false, tokens, canEdit, func() {
								menuOpen.Set(false)
								earlier()
							})
						swatchMenuItem(c, cm.Item(), "colorPickerSwatchMoveRight", laterIcon,
							func() bool {
								if !canMutateFn() {
									return true
								}
								sw := readSwatches()
								idx := key.index(sw)
								return idx < 0 || idx >= len(sw)-1
							},
							false, tokens, canEdit, func() {
								menuOpen.Set(false)
								later()
							})
						divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Margin(2, 4))
						swatchMenuItem(c, cm.Item(), "colorPickerSwatchRemove", icons.Trash(),
							func() bool { return !canMutateFn() },
							true, tokens, canEdit, func() {
								menuOpen.Set(false)
								remove()
							})
					})
				}

				ui.Watch(func() [3]uint64 {
					var flags uint64
					if selectedMemo.Get() {
						flags |= 1
					}
					if btn.FocusVisible() {
						flags |= 2
					}
					flags |= uint64(dirReader.Get()) << 2
					return [3]uint64{
						paintutil.TokenStamp(tokens.Get()),
						packRGBA8(*resolvedMemo.Get()),
						flags,
					}
				}, func(_, _ [3]uint64) {
					if btn.Valid() {
						btn.Repaint()
					}
				})

				btn.Draw(func(p *ui.Painter, r ui.Rect) {
					tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
					swatchRadius := tok.Radius.Control
					color := entriesMemo.Peek().byKey[id].color
					paintColorWell(p, r, swatchRadius, color, tok.Mode, tok.Border.Subtle)
					if selectedMemo.Peek() {
						resolved := paintutil.Color(p.Theme(), color).SRGB()
						ring := sampleLightInk
						if resolved.A > 140 && colorcore.RelativeLuminance(toCoreRGBA(resolved)) > 0.45 {
							ring = sampleDarkInk
						}
						const selectInset float32 = 3
						inset := ui.Rect{X: r.X + selectInset, Y: r.Y + selectInset, W: r.W - 2*selectInset, H: r.H - 2*selectInset}
						p.Border(inset, ring, 1.75, theme.NestedRadius(swatchRadius, selectInset))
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
					addBtnEl = addBtn
					ui.OnCleanup(func() {
						if addBtnEl == addBtn {
							addBtnEl = ui.Element{}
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

func swatchMenuItem(
	c *ui.Context,
	item ui.Element,
	labelKey string,
	icon *ui.SVG,
	disabledFn func() bool,
	danger bool,
	tokens ui.Reader[*theme.Tokens],
	canEdit func() bool,
	action func(),
) {
	labelFn := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(c), labelKey, nil)
	}
	item.Label(labelFn).Disabled(disabledFn).DimDisabled(false)
	item.Style(
		s.Direction(s.Horizontal),
		s.Width(s.Fill),
		s.MinHeight(30),
		s.Padding(0, 8),
		s.Gap(8),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			return swatchMenuItemAttr(tokens.Get(), danger)
		}),
	)
	item.Children(func() {
		ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true)).AccessHidden(true)
		ui.Text(labelFn).Style(
			s.SingleLine(true),
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption + 0.5 }),
		).AccessHidden(true)
	})
	mount.BindGuardedClick(item, func() bool {
		return !ui.Untrack(disabledFn) && canEdit()
	}, action)
}

func swatchMenuItemAttr(tok *theme.Tokens, danger bool) s.Attr {
	fg := tok.Text.Primary
	hoverBg := tok.Action.GhostHover
	hoverFg := fg
	if danger {
		fg = tok.Action.DangerText
		hoverBg = tok.Action.DangerFill
		hoverFg = tok.Action.OnDangerFill
	}
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Background(s.Transparent),
		s.TextColor(fg),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Focused(s.Background(hoverBg), s.TextColor(hoverFg)),
		s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Text)),
	)
}
