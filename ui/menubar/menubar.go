package menubar

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MenuBarMenu is a named top-level menu. IDs are stable and unique in the bar;
// Groups use the same entries, icons, checks and submenus as DropdownMenu.
type MenuBarMenu struct {
	ID, Label        string
	Icon             *ui.SVG
	IconBadge, Badge *badge.Options
	Disabled         bool
	Groups           []menupkg.MenuGroup
}

// Options describes an in-window application menu bar. Width and MaxHeight
// bound its popups as in menu.Options. Commands and shortcut registration belong
// to the host; displaying a shortcut does not register it. Optional *Func
// fields override their static counterparts reactively when non-nil; OpenIDFunc
// dynamically selects the bound open-ID signal.
type Options struct {
	OpenIDFunc    func() *ui.Signal[string]
	Label         string
	LabelFunc     func() string
	Disabled      bool
	DisabledFunc  func() bool
	Width         float32
	WidthFunc     func() float32
	MaxHeight     float32
	MaxHeightFunc func() float32
	OnAction      func(string)
	OnActionFunc  func() func(string)
}

type menuSnapshot struct {
	menus []MenuBarMenu
	keys  []string
	byKey map[string]MenuBarMenu
	byID  map[string]int
}

func (sn menuSnapshot) enabledKey(id string) string {
	idx, ok := sn.byID[id]
	if !ok || sn.menus[idx].Disabled {
		return ""
	}
	return sn.keys[idx]
}

type triggerEntry struct {
	parts   *ui.MenuParts
	openSig *ui.Signal[bool]
}

func (entry *triggerEntry) valid() bool {
	return entry != nil && entry.parts != nil && entry.parts.Trigger.Valid()
}

func (entry *triggerEntry) focusAndReveal() {
	entry.parts.Trigger.Focus(ui.FocusOptions{PreventScroll: true})
	entry.parts.Trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
}

type triggerSlots map[string]*triggerEntry

// Row keys are nonempty, so an empty key closes every popup.
func (slots triggerSlots) closeExcept(key string) bool {
	changed := false
	for k, entry := range slots {
		if k != key && entry.openSig.Peek() {
			entry.openSig.Set(false)
			changed = true
		}
	}
	return changed
}

// MenuBar builds one native horizontal focus group of native menu triggers.
// Retain openID with the original window; empty means closed. Only one top-level
// popup opens at a time. The closed bar uses native roving focus; the open bar
// switches on actual pointer entry, or Left/Right at the root (into-direction
// opens a highlighted submenu). Native menus own item navigation, typeahead,
// checks, dismissal and focus return. Passing a nil openID without OpenIDFunc
// renders nothing safely.
func MenuBar[V ui.ListValue[MenuBarMenu]](openID *ui.Signal[string], menus V, o Options) ui.Element {
	if openID == nil && o.OpenIDFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	var openIDReader ui.Reader[*ui.Signal[string]]
	if o.OpenIDFunc != nil {
		openIDReader = ui.NewMemo(o.OpenIDFunc)
		if _, static := any(menus).([]MenuBarMenu); !static {
			// The binding owns the source memo. Detaching it also disposes
			// the memo's subscriptions, even if the getter reads the owner.
			source := ui.NewMemoFunc(func() func() []MenuBarMenu {
				if openIDReader.Get() == nil {
					return nil
				}
				read := readers.ListOf[MenuBarMenu](menus).Snapshot()
				return read
			}, nil)
			return mountMenuBar(c, openIDReader, func() []MenuBarMenu {
				if read := source.Get(); read != nil {
					return read()
				}
				return nil
			}, o)
		}
	} else {
		openIDReader = ui.NewSignal(openID)
	}
	readMenus := readers.ListOf[MenuBarMenu](menus).Snapshot()
	return mountMenuBar(c, openIDReader, readMenus, o)
}

func mountMenuBar(c *ui.Context, openIDReader ui.Reader[*ui.Signal[string]], readMenus func() []MenuBarMenu, o Options) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readWidth, _ := readers.Option(o.Width, o.WidthFunc)
	readMaxHeight, _ := readers.Option(o.MaxHeight, o.MaxHeightFunc)
	readOnAction := readers.Replacement(o.OnAction, o.OnActionFunc)

	bar := ui.Box().Style(
		s.Overflow(s.ScrollX),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(3),
		s.BorderWidth(1),
	).Role(ui.RoleMenuBar).FocusGroup(ui.Horizontal)
	if labelDyn {
		bar.Label(readLabel)
	} else if o.Label != "" {
		bar.Label(o.Label)
	}
	if disOptDyn {
		bar.AccessDisabled(readDisOpt)
	} else if o.Disabled {
		bar.AccessDisabled(true)
	}
	if o.OpenIDFunc != nil {
		bar.Hidden(func() bool { return openIDReader.Get() == nil })
	}

	barProbe := paintutil.ObserveHost(bar)
	tokens := barProbe.Tokens()
	bar.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(s.Radius(tok.Radius.Control), s.BorderColor(tok.Border.Base))
	}))

	// Retire open state when the bar unmounts or OpenIDFunc swaps/detaches.
	retireOpen := func(sig *ui.Signal[string]) {
		if sig != nil && sig.Peek() != "" {
			sig.Set("")
		}
	}
	if o.OpenIDFunc != nil {
		mount.BindReader(openIDReader, retireOpen)
	} else {
		mount.Bind(openIDReader.Peek(), retireOpen)
	}

	winHidden := c.WindowHidden()
	barInView := bar.InView(ui.InViewOptions{})
	// Only first construction can open before any geometry is available.
	// Reattachment must wait out the previous binding's hidden layout.
	const (
		initialLayout = iota
		awaitingLayout
		layoutKnown
	)
	layout := initialLayout
	unavailable := ui.NewMemo(func() bool {
		iv := barInView.Get()
		if openIDReader.Get() == nil {
			layout = awaitingLayout
			return true
		}
		if iv {
			layout = layoutKnown
		}
		if winHidden.Get() || readDisOpt() || barProbe.Get() {
			return true
		}
		return layout != initialLayout && !iv
	})
	blocked := func() bool {
		return winHidden.Peek() || ui.Untrack(readDisOpt) || barProbe.IsDisabledSync()
	}
	syncUnavailable := func() bool {
		return blocked() || openIDReader.Peek() == nil || layout != initialLayout && !barInView.Peek()
	}

	snapMemo := ui.NewMemoFunc(func() menuSnapshot {
		if openIDReader.Get() == nil {
			return menuSnapshot{}
		}
		list := readMenus()
		if len(list) == 0 {
			return menuSnapshot{}
		}
		keys := make([]string, len(list))
		byKey := make(map[string]MenuBarMenu, len(list))
		byID := make(map[string]int, len(list))
		counts := make(map[string]int, len(list))
		for i, m := range list {
			n := counts[m.ID]
			counts[m.ID] = n + 1
			k := m.ID
			if k == "" || n > 0 {
				k = m.ID + "\x00" + strconv.Itoa(n)
			}
			keys[i] = k
			byKey[k] = m
			if _, exists := byID[m.ID]; !exists {
				byID[m.ID] = i
			}
		}
		return menuSnapshot{menus: list, keys: keys, byKey: byKey, byID: byID}
	}, nil)

	keysMemo := ui.NewMemoFunc(func() []string {
		return snapMemo.Get().keys
	}, slices.Equal)

	activeOpenID := ui.NewMemo(func() string {
		sig := openIDReader.Get()
		if sig == nil || unavailable.Get() {
			return ""
		}
		id := sig.Get()
		if id == "" || snapMemo.Get().enabledKey(id) == "" {
			return ""
		}
		return id
	})

	// Shared pointer/keyboard interaction state.
	quietPointer := ui.NewSignal(false).OwnedWrite()
	keyboardReturn := ui.NewSignal("").OwnedWrite()
	var (
		hasPtr         bool
		lastPtrX       float32
		lastPtrY       float32
		hoverSwitchGen uint64
		bindingGen     uint64
		openGen        uint64
		syncing        bool
		prevSig        = ui.Untrack(openIDReader.Get)
		slots          = triggerSlots{}
	)
	ui.OnCleanup(func() {
		hoverSwitchGen++
		openGen++
	})

	bar.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			hoverSwitchGen++
			keyboardReturn.Set("")
			quietPointer.Set(false)
		}
	})
	bar.OnPointerMove(func(lx, ly float32) {
		wx, wy := bar.LocalToWindow(lx, ly)
		if !hasPtr || overlay.PointerMoved(wx, wy, lastPtrX, lastPtrY, 1e-3) {
			lastPtrX, lastPtrY = wx, wy
			hasPtr = true
			if quietPointer.Peek() {
				quietPointer.Set(false)
			}
		}
	})

	setHostOpen := func(id string) {
		sig := openIDReader.Peek()
		if sig == nil {
			return
		}
		if sig.Peek() != id {
			sig.Set(id)
		}
	}

	// Open targetID cleanly: close any other open menu, focus & reveal target
	// trigger so Escape returns to it, then open its native popup.
	switchToMenu := func(targetID string, quiet bool) {
		if !alive || syncUnavailable() {
			return
		}
		targetKey := ui.Untrack(snapMemo.Get).enabledKey(targetID)
		entry := slots[targetKey]
		if !entry.valid() {
			return
		}
		syncing = true
		defer func() { syncing = false }()

		hoverSwitchGen++
		openGen++
		if quiet {
			quietPointer.Set(true)
		}
		keyboardReturn.Set("")
		slots.closeExcept(targetKey)
		setHostOpen(targetID)
		entry.focusAndReveal()
		if !entry.openSig.Peek() {
			entry.openSig.Set(true)
		}
	}

	// Reconcile host openID mutations, OpenIDFunc swaps (including A=file -> B=file),
	// removals, disables, and unavailability in one unified pass.
	type reconcileEnv struct {
		sig     *ui.Signal[string]
		raw     string
		unavail bool
		active  string
	}
	readers.WatchSnapshot(func() reconcileEnv {
		sig := openIDReader.Get()
		var raw string
		if sig != nil {
			raw = sig.Get()
		}
		return reconcileEnv{
			sig:     sig,
			raw:     raw,
			unavail: unavailable.Get(),
			active:  activeOpenID.Get(),
		}
	}, func(_ reconcileEnv, _ reconcileEnv) {
		if !alive || syncing {
			return
		}
		sig := openIDReader.Peek()
		swapped := sig != prevSig
		if swapped {
			prevSig = sig
			bindingGen++
			hoverSwitchGen++
			openGen++
			keyboardReturn.Set("")
			quietPointer.Set(false)
		}

		unavail := unavailable.Peek() && syncUnavailable()
		if unavail {
			hoverSwitchGen++
			openGen++
			keyboardReturn.Set("")
			syncing = true
			slots.closeExcept("")
			syncing = false
			if layout == awaitingLayout && sig != nil && !blocked() {
				// InView still describes the hidden bar. A visible layout
				// reruns this watch and cancels the pending retirement.
				laidOut := false
				ui.OnFrame(func(ui.Frame) bool {
					if !laidOut {
						laidOut = true
						return true
					}
					layout = layoutKnown
					if syncUnavailable() && openIDReader.Peek() == sig {
						retireOpen(sig)
					}
					return false
				})
			} else {
				retireOpen(sig)
			}
			return
		}
		sn := ui.Untrack(snapMemo.Get)
		want, wantKey := "", ""
		if sig != nil && !syncUnavailable() {
			if id := sig.Peek(); id != "" {
				wantKey = sn.enabledKey(id)
				if wantKey != "" {
					want = id
				}
			}
		}
		if sig != nil && sig.Peek() != want {
			sig.Set(want)
		}
		syncing = true
		// Closing and reopening the same signal in one batch leaves the
		// native panel mounted. Keep its focus as well as its open state.
		changed := slots.closeExcept(wantKey)
		if entry := slots[wantKey]; entry.valid() && !entry.openSig.Peek() {
			keyboardReturn.Set("")
			entry.focusAndReveal()
			entry.openSig.Set(true)
			changed = true
		}
		if swapped || changed {
			hoverSwitchGen++
			openGen++
		}
		syncing = false
	})

	bar.Children(func() {
		itemsRow := ui.Row().Style(s.Gap(2))
		if disOptDyn {
			itemsRow.Disabled(readDisOpt)
		} else if o.Disabled {
			itemsRow.Disabled(true)
		}
		itemsRow.Children(func() {
			ui.For(keysMemo, func(k string) string { return k }, func(rowKey string) {
				readMenu := ui.NewMemoFunc(func() MenuBarMenu {
					return snapMemo.Get().byKey[rowKey]
				}, nil)
				menuID := ui.Untrack(readMenu.Get).ID
				menuDisabled := ui.NewMemo(func() bool {
					return readDisOpt() || readMenu.Get().Disabled
				})
				effMenuDisabled := ui.NewMemo(func() bool {
					return menuDisabled.Get() || barProbe.Get()
				})

				initOpen := menuID != "" && !syncUnavailable() && activeOpenID.Peek() == menuID && !menuDisabled.Peek()
				itemOpenSig := ui.NewSignal(initOpen).OwnedWrite()
				parts := ui.MenuBase(itemOpenSig)
				trigger := parts.Trigger

				entry := &triggerEntry{parts: parts, openSig: itemOpenSig}
				slots[rowKey] = entry
				ui.OnCleanup(func() {
					if slots[rowKey] == entry {
						delete(slots, rowKey)
					}
					if itemOpenSig.Peek() {
						itemOpenSig.Set(false)
					}
				})

				readMenuLabel := func() string { return readMenu.Get().Label }
				button.StyleButton(trigger, button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					DisabledFunc: menuDisabled.Get,
					ReduceMotion: true,
				}).Role(ui.RoleMenuItem).Label(readMenuLabel).FocusRingOffset(-2).Style(s.Gap(theme.SpaceInline))

				readDesc := func() string {
					m := readMenu.Get()
					var desc string
					if m.IconBadge != nil {
						desc = badge.AccessibleSummaryIn(c, *m.IconBadge)
					}
					if m.Badge != nil {
						if sm := badge.AccessibleSummaryIn(c, *m.Badge); sm != "" && sm != desc {
							if desc == "" {
								desc = sm
							} else {
								desc += " · " + sm
							}
						}
					}
					return desc
				}
				trigger.Description(readDesc)

				hoveredSig := ui.NewSignal(false).OwnedWrite()

				// Track primary-press authorization and guard zero-frame disable /
				// binding swap before native trigger/click dispatch.
				var (
					trigPrim  bool
					trigGen   uint64
					trigBlock bool
				)
				trigger.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						hoverSwitchGen++
						if ev.Button == 0 {
							keyboardReturn.Set("")
							quietPointer.Set(false)
							if syncUnavailable() || menuDisabled.Peek() {
								trigPrim = false
								trigBlock = true
								c.Post(func() {
									if alive {
										trigBlock = false
									}
								})
								return
							}
							trigPrim = true
							trigGen = bindingGen
							trigBlock = false
						} else {
							trigPrim = false
						}
					case ui.PointerRelease:
						if ev.Button == 0 {
							if !trigPrim || trigGen != bindingGen || syncUnavailable() || menuDisabled.Peek() {
								trigBlock = true
								c.Post(func() {
									if alive {
										trigBlock = false
									}
								})
							}
							trigPrim = false
						}
					case ui.PointerCancel:
						trigPrim = false
						trigBlock = false
					}
				})

				// Trigger background, active/hover/escape-return face,
				// and composited badge cutout color.
				triggerBg := ui.NewMemo(func() s.Color {
					tok := tokens.Get()
					dis := effMenuDisabled.Get()
					anyOpen := activeOpenID.Get() != ""
					isOpen := itemOpenSig.Get() && !dis
					switch {
					case isOpen:
						return tok.Surface.Pressed
					case !anyOpen && !dis && !quietPointer.Get() && hoveredSig.Get():
						return tok.Surface.Hover
					default:
						return s.Transparent
					}
				})

				trigger.Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					bg := triggerBg.Get()
					border := s.Transparent
					anyOpen := activeOpenID.Get() != ""
					if !anyOpen && keyboardReturn.Get() == menuID && trigger.Focused() && !trigger.FocusVisible() {
						border = tok.Focus.Ring
					}
					return s.Of(
						s.Background(bg),
						s.BorderColor(border),
						s.Hover(s.Background(bg), s.BorderColor(border)),
						s.Pressed(s.Background(bg), s.BorderColor(border)),
					)
				}))

				// Track hover and real pointer motion directly on the trigger
				// so stationary pointers never steal ownership after scroll or reorder.
				trigger.OnHover(func(in bool) { hoveredSig.Set(in) })
				trigger.OnPointerMove(func(lx, ly float32) {
					wx, wy := trigger.LocalToWindow(lx, ly)
					moved := !hasPtr || overlay.PointerMoved(wx, wy, lastPtrX, lastPtrY, 1e-3)
					if !moved {
						return
					}
					lastPtrX, lastPtrY = wx, wy
					hasPtr = true
					if quietPointer.Peek() {
						quietPointer.Set(false)
					}
					if !c.Preferences().Hover() || syncUnavailable() || menuDisabled.Peek() {
						return
					}
					cur := activeOpenID.Peek()
					if cur != "" && cur != menuID {
						hoverSwitchGen++
						gen := hoverSwitchGen
						srcMenu := cur
						srcOwner := openIDReader.Peek()
						srcBindGen := bindingGen
						srcOpenGen := openGen
						c.Post(func() {
							if !alive || gen != hoverSwitchGen || srcBindGen != bindingGen || srcOpenGen != openGen || openIDReader.Peek() != srcOwner || syncUnavailable() || menuDisabled.Peek() {
								return
							}
							if curNow := activeOpenID.Peek(); curNow != "" && curNow == srcMenu && curNow != menuID {
								switchToMenu(menuID, false)
							}
						})
					}
				})
				trigger.Children(func() {
					menuBarTriggerContent(readMenu, effMenuDisabled, triggerBg, tokens)
				})

				// Sync native MenuBase open transitions back to host openID.
				ui.Watch(itemOpenSig.Get, func(open, prev bool) {
					if !alive || syncing || open == prev {
						return
					}
					if open {
						if trigBlock || syncUnavailable() || menuDisabled.Peek() {
							syncing = true
							itemOpenSig.Set(false)
							syncing = false
							return
						}
						if initOpen {
							// Give the first popup a return target before it mounts.
							// Hidden or inert ancestors can reject this focus.
							initOpen = false
							trigger.Focus(ui.FocusOptions{PreventScroll: true})
							if !trigger.Focused() {
								itemOpenSig.Set(false)
								return
							}
						}
						hoverSwitchGen++
						openGen++
						syncing = true
						keyboardReturn.Set("")
						slots.closeExcept(rowKey)
						setHostOpen(menuID)
						trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
						syncing = false
						return
					}
					hoverSwitchGen++
					openGen++
					if sig := openIDReader.Peek(); sig != nil && sig.Peek() == menuID {
						syncing = true
						sig.Set("")
						syncing = false
					}
				})

				var pendingIntoGen uint64
				stepPeer := func(step int) bool {
					sn := ui.Untrack(snapMemo.Get)
					idx, ok := sn.byID[menuID]
					if !ok || len(sn.menus) <= 1 {
						return false
					}
					for n := 1; n < len(sn.menus); n++ {
						nextIdx := (idx + step*n + len(sn.menus)) % len(sn.menus)
						if !sn.menus[nextIdx].Disabled {
							switchToMenu(sn.menus[nextIdx].ID, true)
							return true
						}
					}
					return false
				}

				var secondarySteal, blockAction bool
				mountPopup(parts, readMenu, readOnAction, menupkg.Options{
					LabelFunc:     readMenuLabel,
					WidthFunc:     readWidth,
					MaxHeightFunc: readMaxHeight,
					OnAction: func(id string) {
						if blockAction {
							blockAction = false
							return
						}
						if !alive || syncUnavailable() || menuDisabled.Peek() {
							return
						}
						if fn := ui.Untrack(readOnAction); fn != nil {
							fn(id)
						}
					},
				}, func(panel ui.Element, _ bool) {
					panel.ObserveInput(func(ev ui.InputEvent) {
						if !alive {
							return
						}
						switch ev.Kind {
						case ui.InputPointerDown:
							blockAction = false
							secondarySteal = ev.Button != 0
						case ui.InputPointerUp:
							if ev.Button == 0 && secondarySteal {
								secondarySteal = false
								blockAction = true
								c.Post(func() {
									if alive {
										blockAction = false
									}
								})
							}
						case ui.InputKeyDown:
							secondarySteal = false
							blockAction = false
						}
					})
					ui.OnCleanup(func() {
						secondarySteal = false
						blockAction = false
					})
					panel.OnKey(func(k ui.KeyEvent) bool {
						if k.Mods != 0 {
							return false
						}
						if k.Key == ui.KeyEscape {
							hoverSwitchGen++
							openGen++
							keyboardReturn.Set(menuID)
							quietPointer.Set(true)
							return false
						}
						if !ui.Untrack(panel.FocusWithin) {
							return false
						}
						into, out := ui.KeyRight, ui.KeyLeft
						if mount.Direction(c, panel) == ui.RightToLeft {
							into, out = out, into
						}
						switch k.Key {
						case out:
							return stepPeer(-1)
						case into:
							// Yield to MenuBase's native handler first: if the
							// focused row opens a submenu, focus moves out of
							// panel synchronously; otherwise switch to next peer.
							pendingIntoGen++
							gen := pendingIntoGen
							c.Post(func() {
								if !alive || gen != pendingIntoGen || !panel.Valid() {
									return
								}
								if activeOpenID.Peek() == menuID && ui.Untrack(panel.FocusWithin) {
									stepPeer(1)
								}
							})
							return false
						}
						return false
					})
				})
			})
		})
	})

	return bar
}

// The popup captures its source at mount. Look up children from the live root
// so a closed trigger cannot keep an old tree through a projection closure.
func mountPopup(
	parts *ui.MenuParts,
	readMenu *ui.Memo[MenuBarMenu],
	readOnAction func() func(string),
	o menupkg.Options,
	navigate func(ui.Element, bool),
) {
	readGroups := func() []menupkg.MenuGroup {
		m := readMenu.Get()
		groups, _ := projectMenuLevel(m.Groups, readOnAction() != nil, nil)
		return groups
	}
	readChildren := func(group, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		root := readMenu.Peek().Groups
		if group < 0 || group >= len(root) || row < 0 || row >= len(root[group].Items) {
			return nil, nil
		}
		child := root[group].Items[row].Children
		anc := pushGroupAncestor(nil, root)
		if len(child) == 0 || hasGroupAncestor(anc, child) {
			return nil, nil
		}
		return projectMenuLevel(child, ui.Untrack(readOnAction) != nil, anc)
	}
	overlay.WithSubmenuSource(parts.Trigger, readChildren, func() {
		menupkg.BuildPopupNavigation(parts, readGroups, o, true, navigate)
	})
}

func menuBarTriggerContent(
	readMenu *ui.Memo[MenuBarMenu],
	disabled ui.Reader[bool],
	triggerBg ui.Reader[s.Color],
	tokens ui.Reader[*theme.Tokens],
) {
	readIcon := ui.NewMemo(func() *ui.SVG { return readMenu.Get().Icon })
	hasIcon := ui.NewMemo(func() bool { return readIcon.Get() != nil })
	hasIconBadge := ui.NewMemo(func() bool { return readMenu.Get().IconBadge != nil })
	hasIconWithBadge := ui.NewMemo(func() bool { return hasIcon.Get() && hasIconBadge.Get() })
	hasIconNoBadge := ui.NewMemo(func() bool { return hasIcon.Get() && !hasIconBadge.Get() })
	hasIconBadgeFallback := ui.NewMemo(func() bool { return !hasIcon.Get() && hasIconBadge.Get() })
	hasBadge := ui.NewMemo(func() bool { return readMenu.Get().Badge != nil })

	cutoutColor := ui.NewMemo(func() s.Color {
		tok := tokens.Get()
		return theme.Composite(triggerBg.Get(), tok.Surface.Canvas)
	})

	ui.Show(hasIconWithBadge, func() {
		badgeOpts := func() badge.Options {
			m := readMenu.Get()
			if m.IconBadge == nil {
				return badge.Options{}
			}
			bo := *m.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.Disabled = bo.Disabled || disabled.Get()
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = cutoutColor.Get()
			}
			return bo
		}
		badge.BadgeBox(badgeOpts, func() {
			ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall)).AccessHidden(true)
			})
		})
	})

	ui.Show(hasIconNoBadge, func() {
		ui.DynamicOn(readIcon.Get, func(svg *ui.SVG) {
			if svg == nil {
				return
			}
			ui.Icon(svg).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall))
		})
	})

	ui.Text(func() string { return readMenu.Get().Label })

	ui.Show(hasIconBadgeFallback, func() {
		badge.Badge(func() badge.Options {
			m := readMenu.Get()
			if m.IconBadge == nil {
				return badge.Options{}
			}
			bo := *m.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled.Get()
			return bo
		})
	})

	ui.Show(hasBadge, func() {
		badge.Badge(func() badge.Options {
			m := readMenu.Get()
			if m.Badge == nil {
				return badge.Options{}
			}
			bo := *m.Badge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled.Get()
			return bo
		})
	})
}
