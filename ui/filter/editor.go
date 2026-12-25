package filter

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/filtercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels localizes toolbar actions. Nil or empty labels fall back to library
// locale defaults.
type Labels struct {
	// Add overrides the label for the add-filter button.
	Add prop.Text
	// Clear overrides the label for the clear-all-filters button.
	Clear prop.Text
	// Remove overrides the accessible label for removing a condition chip.
	Remove prop.Text
	// Field overrides the heading shown in the field picker menu.
	Field prop.Text
	// All overrides the label representing an unfiltered view.
	All prop.Text
	// Empty overrides the message shown when no filter options are available.
	Empty prop.Text
	// Invalid overrides the fallback label for an invalid condition.
	Invalid prop.Text
}

// MenuStyle selects field-to-value navigation without changing condition data.
type MenuStyle uint8

const (
	// ClickMenu enters a field's values in place after a click or keyboard action.
	ClickMenu MenuStyle = iota
	// CascadingMenu keeps fields visible and opens an adjacent native submenu.
	// Windows narrower than 800 DIP use ClickMenu so both levels remain usable.
	CascadingMenu
)

// Options configures a controlled, flat AND facet toolbar. OnChange receives a
// detached full snapshot on value selection, removal or clear (a nil OnChange
// renders a read-only toolbar). The host accepts it synchronously. Opening,
// navigation, dismissal and external updates never emit. Stacked forces the
// narrow composition; width also adapts.
//
// Chain .Disabled(...) directly on the returned Element or an ancestor to
// disable editing, wrap in theme.WithReducedMotion or motion.Adopt to configure
// reduced motion, and call State.Dismiss() when switching datasets or resetting
// filters.
type Options struct {
	// Stacked forces the compact stacked layout regardless of available width.
	Stacked bool
	// MenuStyle chooses between in-place click navigation and cascading submenus.
	MenuStyle MenuStyle
	// Labels overrides localized toolbar and menu text.
	Labels Labels
	// OnChange receives a detached snapshot of committed conditions; nil renders read-only.
	OnChange func([]Condition)
}

func localizedIssue(loc string, issue *filtercore.Issue) string {
	return i18n.TextFor(loc, issue.LocaleKey, nil)
}

func fieldHintText(loc string, h filtercore.FieldHint) string {
	if h.LocaleKey != "" {
		return i18n.TextFor(loc, h.LocaleKey, nil)
	}
	return h.Summary
}

func rowHintText(loc string, r filtercore.Row) string {
	if r.HintLocaleKey != "" {
		return i18n.TextFor(loc, r.HintLocaleKey, nil)
	}
	return r.Hint
}

type sourceStamp struct {
	st         *State
	dismissGen uint64
	epoch      uint64
}

type filterEnv struct {
	c                 *ui.Context
	s                 *State
	root              ui.Element
	rootSentinel      ui.Element
	addSlot           *overlay.AnchorSlot
	tokens            ui.Reader[*theme.Tokens]
	effectiveDisabled ui.Reader[bool]
	rtl               ui.Reader[bool]
	reduced           ui.Reader[bool]
	openSig           *ui.Signal[bool]
	suppressExitSig   *ui.Signal[bool]
	menuVer           *ui.Signal[uint64]
	dataVer           *ui.Signal[uint64]

	readConditions func() []Condition
	readFields     func() []Field
	labels         Labels
	onChange       func([]Condition)
	menuStyle      MenuStyle
	readNarrow     func() bool
	readCascade    func() bool
	readHidden     func() bool

	condsSnap      []Condition
	fieldsSnap     []Field
	removeBtns     map[filtercore.ConditionKey]ui.Element
	clearBtn       ui.Element
	clickPanel     ui.Element
	menuSessionGen uint64
	stageGen       uint64
	menuOpenStamp  sourceStamp
	menuWasOpen    bool
	alive          bool
}

func (env *filterEnv) captureSource() sourceStamp {
	return sourceStamp{
		st:         env.s,
		dismissGen: env.s.dismissGen,
		epoch:      env.s.core.SourceEpoch,
	}
}

func (env *filterEnv) captureConditions() func() bool {
	stamp := env.captureSource()
	conditions := cloneConditions(readers.UntrackValue(env.readConditions))
	return func() bool {
		return env.sourceMatches(stamp) && conditionsEqual(readers.UntrackValue(env.readConditions), conditions)
	}
}

func (env *filterEnv) sourceMatches(stamp sourceStamp) bool {
	if !env.alive || env.s != stamp.st || env.s.env != env {
		return false
	}
	if env.s.dismissGen != stamp.dismissGen {
		return false
	}
	return env.s.core.SourceEpoch == stamp.epoch
}

func (env *filterEnv) locale() string {
	return i18n.ResolveLocaleIn(env.c)
}

func (env *filterEnv) label(p prop.Text, key string) string {
	if txt := prop.ReadText(p); txt != "" {
		return txt
	}
	return i18n.TextFor(env.locale(), key, nil)
}

func (env *filterEnv) isDisabled() bool {
	return env.effectiveDisabled.Get()
}

func (env *filterEnv) isDisabledNow() bool {
	return !env.root.Valid() || paintutil.DisabledNow(env.root, env.rootSentinel)
}

func (env *filterEnv) isAddDisabled() bool {
	_ = env.dataVer.Get()
	return env.isDisabled() || len(env.fieldsSnap) == 0
}

func (env *filterEnv) isAddDisabledNow() bool {
	return env.isDisabledNow() || len(env.fieldsSnap) == 0
}

func (env *filterEnv) canChange() bool {
	return env.onChange != nil
}

func (env *filterEnv) bumpMenu() {
	env.menuVer.Set(env.menuVer.Peek() + 1)
}

func (env *filterEnv) bumpData() {
	env.dataVer.Set(env.dataVer.Peek() + 1)
}

func (env *filterEnv) registerRemoveButton(key filtercore.ConditionKey, el ui.Element) {
	if env.removeBtns == nil {
		env.removeBtns = make(map[filtercore.ConditionKey]ui.Element)
	}
	env.removeBtns[key] = el
}

func (env *filterEnv) unregisterRemoveButton(key filtercore.ConditionKey, el ui.Element) {
	if cur, ok := env.removeBtns[key]; ok && cur == el {
		delete(env.removeBtns, key)
	}
}

func (env *filterEnv) handleDismiss() {
	wasOpen := env.openSig.Peek()
	liveConds := readers.UntrackValue(env.readConditions)
	cc := conditionCatalog(liveConds)
	env.s.core.Sync("", env.s.dismissGen, &cc)
	env.s.core.FocusAdd = false
	env.s.core.FocusRemove = filtercore.ConditionKey{}
	if wasOpen {
		env.closeMenu(true, !env.isAddDisabledNow() && !ui.Untrack(env.readHidden))
	}
}

func (env *filterEnv) closeMenu(discard, returnFocus bool) {
	env.menuWasOpen = false
	env.menuSessionGen++
	if discard {
		env.suppressExitSig.Set(true)
		if env.clickPanel.Valid() {
			env.clickPanel.Style(ui.Animate(nil), s.Exit())
		}
		env.s.core.DiscardMenu()
	} else {
		env.suppressExitSig.Set(false)
		env.s.core.Open = false
		env.s.core.Field = ""
		env.s.core.ReleaseMenuRows()
	}
	env.openSig.Set(false)
	if returnFocus && !env.isAddDisabledNow() && !ui.Untrack(env.readHidden) {
		if add := env.addSlot.Peek(); add.Valid() {
			add.Focus()
		}
	}
}

func (env *filterEnv) dismissToAdd() {
	env.menuWasOpen = false
	env.menuSessionGen++
	env.suppressExitSig.Set(false)
	env.s.core.DismissToAdd()
	env.openSig.Set(false)
	if !env.isAddDisabledNow() && !ui.Untrack(env.readHidden) {
		if add := env.addSlot.Peek(); add.Valid() {
			add.Focus()
		}
	}
	env.s.core.FocusAdd = false
}

func (env *filterEnv) openClickMenu(last bool, keyboard bool) {
	if env.isAddDisabledNow() || ui.Untrack(env.readHidden) {
		return
	}
	if !env.menuWasOpen {
		env.menuWasOpen = true
		env.menuSessionGen++
	}
	env.menuOpenStamp = env.captureSource()
	env.suppressExitSig.Set(false)
	env.s.core.Begin(last)
	env.s.core.Keyboard = keyboard
	env.openSig.Set(true)
	env.bumpMenu()
}

// Mutation actions supply detached snapshots. Finish the editor's response
// before handing ownership to the host, which can reuse or edit the slice.
func (env *filterEnv) emit(next []Condition, announcement string, focusRemove filtercore.ConditionKey, stamp sourceStamp) {
	if !env.sourceMatches(stamp) {
		return
	}
	if env.onChange == nil || !env.s.core.CanEmit(stamp.epoch, env.isDisabledNow(), env.c.WindowHidden().Peek()) {
		return
	}
	addFocusable := false
	if !env.isAddDisabledNow() && !ui.Untrack(env.readHidden) {
		addEl := env.addSlot.Peek()
		addFocusable = addEl.Valid()
	}
	env.menuWasOpen = false
	env.menuSessionGen++
	env.suppressExitSig.Set(false)
	focusAddNow := env.s.core.CommitEmit(stamp.epoch, announcement, focusRemove, addFocusable)
	env.openSig.Set(false)
	if msg := env.s.core.TakeAnnouncement(); msg != "" {
		env.c.Announce(msg)
	}
	if focusAddNow {
		if addEl := env.addSlot.Peek(); addEl.Valid() {
			addEl.Focus()
		}
		env.s.core.FocusAdd = false
	}
	env.onChange(next)
	// After synchronous host adoption, apply FocusRemove if the surviving
	// neighbor remove button is mounted; otherwise fall back to Add trigger.
	if env.alive && !env.isDisabledNow() && !ui.Untrack(env.readHidden) {
		if env.s.core.FocusRemove != (filtercore.ConditionKey{}) {
			if btn, ok := env.removeBtns[env.s.core.FocusRemove]; ok && btn.Valid() {
				btn.Focus()
			} else if addEl := env.addSlot.Peek(); addEl.Valid() && !env.isAddDisabledNow() {
				addEl.Focus()
			}
			env.s.core.FocusRemove = filtercore.ConditionKey{}
			env.s.core.FocusAdd = false
		}
	}
}

func (env *filterEnv) chooseValueByID(fieldID, optionID string, stamp sourceStamp) {
	if !env.sourceMatches(stamp) {
		return
	}
	liveConds := conditionCatalog(readers.UntrackValue(env.readConditions))
	liveFields := fieldCatalog(readers.UntrackValue(env.readFields))
	next, fieldLabel, optLabel, ok := env.s.core.SelectValueByID(&liveConds, &liveFields, fieldID, optionID)
	if !ok {
		return
	}
	env.emit(fromCoreConditions(next), fieldLabel+": "+optLabel, filtercore.ConditionKey{}, stamp)
}

func (env *filterEnv) removeCondition(key filtercore.ConditionKey, fieldLabel string, stamp sourceStamp) {
	if !env.sourceMatches(stamp) {
		return
	}
	liveConds := conditionCatalog(readers.UntrackValue(env.readConditions))
	next, neighbor, ok := filtercore.RemoveCondition(&liveConds, key)
	if !ok {
		return
	}
	if fieldLabel == "" {
		fieldLabel = key.ID
	}
	env.emit(fromCoreConditions(next), env.label(env.labels.Remove, "filterRemove")+": "+fieldLabel, neighbor, stamp)
}

// Editor renders controlled finite facets with click-through or cascading menus.
// ClickMenu follows Add, field, value; CascadingMenu keeps both levels visible.
// Choosing immediately adds or replaces that field and closes the menu. Modify
// through Add again; chip bodies are summaries with separate remove buttons.
// Back, Escape and outside dismissal never change conditions. Fields use finite
// Choice options and a host-selected fixed operator. Legacy text, date and
// multi-value conditions remain visible and removable without conversion.
// Keep one stable *State per mounted instance. Passing a nil state panics.
func Editor[C ui.ListValue[Condition], F ui.ListValue[Field]](st *State, conditions C, fields F, o Options) ui.Element {
	if st == nil {
		panic("filter: Editor requires a non-nil *State")
	}
	readConds, condsDyn, initConds := readers.InitialList[Condition](conditions)
	readFields, fieldsDyn, initFields := readers.InitialList[Field](fields)
	return mountEditor(st, readConds, condsDyn, initConds, readFields, fieldsDyn, initFields, o)
}

func mountEditor(
	st *State,
	readConds func() []Condition,
	condsDyn bool,
	initConds []Condition,
	readFields func() []Field,
	fieldsDyn bool,
	initFields []Field,
	o Options,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	winHidden := c.WindowHidden()
	reduced := motion.Reduced()

	initCC := conditionCatalog(initConds)
	st.core.Sync("", st.dismissGen, &initCC)
	st.core.SyncMenuStyle(filtercore.MenuStyle(o.MenuStyle), winSize.Peek().Width, false)

	env := &filterEnv{
		c:               c,
		s:               st,
		addSlot:         overlay.NewAnchorSlot(),
		reduced:         reduced,
		openSig:         ui.NewSignal(false).OwnedWrite(),
		suppressExitSig: ui.NewSignal(false).OwnedWrite(),
		menuVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		dataVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		readConditions:  readConds,
		readFields:      readFields,
		labels:          o.Labels,
		onChange:        o.OnChange,
		menuStyle:       o.MenuStyle,
		condsSnap:       cloneConditions(initConds),
		fieldsSnap:      cloneFields(initFields),
		alive:           true,
	}
	st.env = env

	root := ui.Box().
		Role(ui.RoleGroup).
		Label(func() string { return env.label(env.labels.All, "filterMatchAllConditions") }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.BorderWidth(theme.BorderWidthBase),
			s.Overflow(s.Clip),
		)
	env.root = root
	env.tokens = paintutil.ObserveTheme(root)
	env.effectiveDisabled = paintutil.EffectiveDisabled(root)
	env.rootSentinel = paintutil.DisabledProbe(root)
	env.rtl = mount.WatchRTL(c, root)

	ui.Watch(env.effectiveDisabled.Get, func(disabled, prev bool) {
		if !env.alive || !disabled || prev {
			return
		}
		env.s.core.FocusAdd = false
		env.s.core.FocusRemove = filtercore.ConditionKey{}
		env.closeMenu(true, false)
	})

	// Track layout width cleanly via native Element.Size() without DrawOver loops.
	rootSize := root.Size()
	narrowMemo := ui.NewMemo(func() bool {
		return filtercore.IsNarrow(o.Stacked, rootSize.Get().Width)
	})
	env.readNarrow = narrowMemo.Get

	// Track visibility / hidden state via WindowHidden + root InView.
	rootInView := root.InView(ui.InViewOptions{})
	seenInView := rootInView.Peek()
	hiddenMemo := ui.NewMemo(func() bool {
		iv := rootInView.Get()
		if iv {
			seenInView = true
		}
		return winHidden.Get() || (seenInView && !iv)
	})
	env.readHidden = hiddenMemo.Get

	// Effective menu style switches between CascadingMenu (>= 800 DIP) and ClickMenu (< 800 DIP).
	cascadeMemo := ui.NewMemo(func() bool {
		w := winSize.Get().Width
		return filtercore.MenuStyle(o.MenuStyle) == filtercore.CascadingMenu && w >= 800
	})
	env.readCascade = cascadeMemo.Get

	root.Style(s.Dynamic(func() s.Attr {
		tok := env.tokens.Get()
		narrow := env.readNarrow()
		attrs := []s.Attr{
			s.Radius(tok.Radius.Panel),
			s.Background(tok.Surface.Base),
			s.BorderColor(tok.Border.Subtle),
			s.Gap(8),
		}
		if narrow {
			attrs = append(attrs,
				s.Direction(s.Vertical),
				s.Padding(8, 10),
				s.Align(s.Stretch),
			)
		} else {
			attrs = append(attrs,
				s.Direction(s.Horizontal),
				s.Padding(6, 8),
				s.Align(s.Center),
			)
		}
		return s.Of(attrs...)
	}))

	// Sync menu style transitions (window resize across 800 DIP).
	firstStyle := true
	ui.Watch(cascadeMemo.Get, func(isCascade, _ bool) {
		if !env.alive {
			return
		}
		if firstStyle {
			firstStyle = false
			return
		}
		wasOpen := env.openSig.Peek()
		w := winSize.Peek().Width
		env.s.core.SyncMenuStyle(filtercore.MenuStyle(o.MenuStyle), w, wasOpen)
		if wasOpen {
			oldAdd := env.addSlot.Peek()
			env.closeMenu(true, false)
			sess := env.menuSessionGen
			// Return focus to the newly mounted trigger after DynamicOn swaps it,
			// unless a new menu session opened or focus already moved cleanly.
			c.Post(func() {
				if !env.alive || env.menuSessionGen != sess || env.openSig.Peek() {
					return
				}
				if !env.isAddDisabledNow() && !ui.Untrack(env.readHidden) {
					if addEl := env.addSlot.Peek(); addEl.Valid() && addEl != oldAdd {
						addEl.Focus()
					}
					env.s.core.FocusAdd = false
				}
			})
		}
	})

	// Retire open menu immediately whenever trigger becomes unavailable or hidden.
	ui.Watch(func() bool {
		return env.isAddDisabled() || env.readHidden()
	}, func(unavailable, _ bool) {
		if !env.alive || !unavailable {
			return
		}
		env.s.core.FocusAdd = false
		env.s.core.FocusRemove = filtercore.ConditionKey{}
		if env.openSig.Peek() {
			env.closeMenu(true, false)
		}
	})

	// Keep filtercore.State.Open synchronized when native MenuBase opens/closes openSig.
	ui.Watch(env.openSig.Get, func(open, prev bool) {
		if !env.alive {
			return
		}
		env.s.core.Open = open
		if open && !prev {
			if !env.menuWasOpen {
				env.menuWasOpen = true
				env.menuSessionGen++
			}
			env.menuOpenStamp = env.captureSource()
		} else if !open && prev {
			if env.menuWasOpen {
				env.menuWasOpen = false
				env.menuSessionGen++
			}
			env.s.core.Field = ""
			env.s.core.ReleaseMenuRows()
		}
	})

	// Synchronize reactive host conditions and fields.
	if condsDyn || fieldsDyn {
		type dataSnap struct {
			conds  []Condition
			fields []Field
		}
		firstSync := true
		readers.WatchFunc(func() dataSnap {
			var snap dataSnap
			if condsDyn {
				snap.conds = readConds()
			}
			if fieldsDyn {
				snap.fields = readFields()
			}
			return snap
		}, func(next, _ dataSnap) {
			if !env.alive {
				return
			}
			if firstSync {
				firstSync = false
				return
			}
			nextConds := next.conds
			if !condsDyn {
				nextConds = env.condsSnap
			}
			nextFields := next.fields
			if !fieldsDyn {
				nextFields = env.fieldsSnap
			}

			wasOpen := env.openSig.Peek()
			wasFocusInRoot := ui.Untrack(root.FocusWithin)
			addEl := env.addSlot.Peek()
			wasAddFocused := addEl.Valid() && ui.Untrack(addEl.Focused)
			wasClearFocused := env.clearBtn.Valid() && ui.Untrack(env.clearBtn.Focused)
			var focusedRemoveKey filtercore.ConditionKey
			for k, btn := range env.removeBtns {
				if btn.Valid() && ui.Untrack(btn.Focused) {
					focusedRemoveKey = k
					break
				}
			}

			cc := conditionCatalog(nextConds)
			conditionsEdited, sourceChanged := env.s.core.Sync("", env.s.dismissGen, &cc)
			if condsDyn {
				env.condsSnap = cloneConditions(nextConds)
			}
			if fieldsDyn {
				env.fieldsSnap = cloneFields(nextFields)
			}

			if sourceChanged || conditionsEdited {
				if wasOpen {
					env.closeMenu(true, sourceChanged && !env.isAddDisabledNow() && !ui.Untrack(env.readHidden))
				}
			}

			env.bumpData()

			// Focus recovery after chips/Clear update synchronously above.
			addDisabled := env.isAddDisabledNow()
			hidden := ui.Untrack(env.readHidden)
			if sourceChanged || addDisabled || hidden {
				env.s.core.FocusAdd = false
				env.s.core.FocusRemove = filtercore.ConditionKey{}
				return
			}
			if env.s.core.FocusRemove != (filtercore.ConditionKey{}) {
				if btn, ok := env.removeBtns[env.s.core.FocusRemove]; ok && btn.Valid() {
					btn.Focus()
				} else if curAdd := env.addSlot.Peek(); curAdd.Valid() {
					curAdd.Focus()
				}
				env.s.core.FocusRemove = filtercore.ConditionKey{}
				env.s.core.FocusAdd = false
				return
			}
			// If external clear removed the focused Clear all / Remove button,
			// restore focus to the Add trigger without stealing external focus.
			lostFocusedControl := (wasClearFocused && len(env.condsSnap) == 0) ||
				(focusedRemoveKey != (filtercore.ConditionKey{}) && !hasConditionKey(env.condsSnap, focusedRemoveKey)) ||
				(wasFocusInRoot && !wasAddFocused && !ui.Untrack(root.FocusWithin))
			if conditionsEdited && lostFocusedControl {
				if curAdd := env.addSlot.Peek(); curAdd.Valid() {
					curAdd.Focus()
				}
				env.s.core.FocusAdd = false
			}
		}, nil)
	}

	// Render chips + trailing action buttons (Add trigger + optional Clear all).
	root.Children(func() {
		renderFilterChips(env)

		actions := ui.Row().Style(
			s.Gap(6),
			s.Align(s.Center),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				_ = env.dataVer.Get()
				if env.readNarrow() {
					return s.Of(
						s.Width(s.Fill),
						s.Justify(s.SpaceBetween),
						s.Padding(8, 0, 0, 0),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(tok.Border.Hairline),
					)
				}
				if len(env.condsSnap) > 0 {
					// Keep actions aligned beside the first 28 DIP chip row when chips wrap.
					return s.AlignSelf(s.Start)
				}
				return s.Attr{}
			}),
		)

		actions.Children(func() {
			addStyleFn := func(add ui.Element) {
				add.Style(
					s.Height(filterControlHeight),
					s.Padding(0, 10),
					s.PaddingStart(8),
					s.Gap(4),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						_ = env.dataVer.Get()
						open := env.openSig.Get()
						dis := env.isAddDisabled()
						attrs := []s.Attr{
							s.Radius(tok.Radius.Control),
							s.FontSize(tok.Typography.Label),
						}
						if !dis {
							restBG, restEdge := s.Transparent, tok.Border.Control
							if len(env.condsSnap) == 0 {
								restBG = tok.Surface.Raised
							}
							if open {
								attrs = append(attrs,
									s.Background(tok.Selection.Surface),
									s.BorderWidth(theme.BorderWidthBase),
									s.BorderColor(tok.Selection.Border),
								)
							} else {
								attrs = append(attrs,
									s.Background(restBG),
									s.BorderWidth(theme.BorderWidthBase),
									s.BorderColor(restEdge),
									s.Hover(s.Background(tok.Surface.Hover), s.BorderColor(tok.Border.Control)),
									s.Pressed(s.Background(tok.Surface.Pressed), s.BorderColor(tok.Border.Control)),
								)
								if len(env.condsSnap) == 0 {
									attrs = append(attrs, tok.Shadow.Subtle.Attr())
								}
							}
						}
						return s.Of(attrs...)
					}),
				)
			}

			ui.DynamicOn(cascadeMemo.Get, func(isCascade bool) {
				addOpts := button.Options{
					Style: button.Style{
						Size:    button.Small,
						Variant: button.Neutral,
					},
					Icon: icons.Plus,
				}
				addLabelFn := func() string { return env.label(env.labels.Add, "filterAddCondition") }
				addNoFields := func() bool {
					_ = env.dataVer.Get()
					return len(env.fieldsSnap) == 0
				}
				addDisabledMemo := ui.NewMemo(func() bool { return env.isAddDisabled() })

				if isCascade {
					m := ui.MenuBase(env.openSig)
					add := button.StyleButton(m.Trigger, addOpts.Style).Disabled(addNoFields).Label(addLabelFn)
					button.RenderContent(add, addLabelFn, addOpts)
					addStyleFn(add)
					env.addSlot.Bind(add)

					overlay.WatchAnchorWith(add, overlay.WatchAnchorOptions{
						Open:     env.openSig,
						Disabled: addDisabledMemo,
						Discard:  func() { env.closeMenu(true, false) },
					})
					mountCascadingPopup(env, m)
					return
				}

				add := button.Button(addLabelFn, addOpts).Disabled(addNoFields)
				addStyleFn(add)
				add.HasPopup(ui.PopupMenu).Expanded(env.openSig.Get)
				env.addSlot.Bind(add)

				addBlocked := mount.GuardTargetRelease(add, func() func() bool {
					stamp := env.captureSource()
					return func() bool { return env.sourceMatches(stamp) }
				})
				add.OnClick(func() {
					if addBlocked() || len(env.fieldsSnap) == 0 || ui.Untrack(env.readHidden) {
						return
					}
					if env.openSig.Peek() {
						env.closeMenu(false, false)
					} else {
						env.openClickMenu(false, false)
					}
				})
				add.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 || !ui.Untrack(add.Focused) || len(env.fieldsSnap) == 0 || ui.Untrack(env.readHidden) {
						return false
					}
					switch ev.Key {
					case ui.KeyDown:
						env.openClickMenu(false, true)
						return true
					case ui.KeyUp:
						env.openClickMenu(true, true)
						return true
					}
					return false
				})

				available := overlay.WatchAnchorWith(add, overlay.WatchAnchorOptions{
					Open:     env.openSig,
					Disabled: addDisabledMemo,
					Discard:  func() { env.closeMenu(true, false) },
				})
				mountClickMenu(env, add, available)
			})

			hasCondsMemo := ui.NewMemo(func() bool {
				_ = env.dataVer.Get()
				return len(env.condsSnap) > 0
			})
			ui.Show(hasCondsMemo, func() {
				clearBtn := button.Button(func() string {
					return env.label(env.labels.Clear, "filterClearAll")
				}, button.Options{
					Style: button.Style{
						Size:    button.Small,
						Variant: button.Quiet,
					},
				}).Style(
					s.Height(filterControlHeight),
					s.Padding(0, 8),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						attrs := []s.Attr{
							s.Radius(tok.Radius.Control),
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Muted),
						}
						if !env.isDisabled() && env.canChange() {
							attrs = append(attrs, s.Hover(s.TextColor(tok.Text.Primary)))
						}
						return s.Of(attrs...)
					}),
				)
				if !env.canChange() {
					clearBtn.Disabled(true)
				}
				env.clearBtn = clearBtn
				ui.OnCleanup(func() {
					if env.clearBtn == clearBtn {
						env.clearBtn = ui.Element{}
					}
				})

				clearBlocked := mount.GuardTargetRelease(clearBtn, func() func() bool { return env.captureConditions() })
				clearBtn.OnClick(func() {
					if clearBlocked() || !env.canChange() {
						return
					}
					stamp := env.captureSource()
					env.emit(nil, env.label(env.labels.Clear, "filterClearAll"), filtercore.ConditionKey{}, stamp)
				})
			})
		})
	})

	// Register unmount cleanup AFTER children so LIFO cleanup suppresses ClickMenu
	// exit ghosts synchronously before ui.AttachTo pops its layer.
	ui.OnCleanup(func() {
		env.alive = false
		env.suppressExitSig.Set(true)
		if env.clickPanel.Valid() {
			env.clickPanel.Style(ui.Animate(nil), s.Exit())
		}
		env.openSig.Set(false)
		env.rootSentinel = ui.Element{}
		env.clickPanel = ui.Element{}
		env.clearBtn = ui.Element{}
		env.condsSnap = nil
		env.fieldsSnap = nil
		env.removeBtns = nil
		if st.env == env {
			st.env = nil
			st.core.ResetOnUnmount()
		}
	})

	return root
}

func hasConditionKey(conds []Condition, target filtercore.ConditionKey) bool {
	_, ok := conditionByKey(conds, target)
	return ok
}

func conditionByKey(conds []Condition, target filtercore.ConditionKey) (Condition, bool) {
	if target.Occurrence <= 0 {
		return Condition{}, false
	}
	occ := 0
	for i := range conds {
		if conds[i].ID == target.ID {
			occ++
			if occ == target.Occurrence {
				return conds[i], true
			}
		}
	}
	return Condition{}, false
}

func conditionEqual(a, b Condition) bool {
	return a.ID == b.ID &&
		a.Field == b.Field &&
		a.Operator == b.Operator &&
		a.Text == b.Text &&
		slices.Equal(a.Values, b.Values)
}

func conditionsEqual(a, b []Condition) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !conditionEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}
