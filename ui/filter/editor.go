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
	// Invalid overrides the prefix label shown in invalid-condition diagnostics and tooltips.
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
	hintStyle         *ui.Memo[s.Attr]
	effectiveDisabled ui.Reader[bool]
	rtl               ui.Reader[bool]
	reduced           ui.Reader[bool]
	addOpen           *ui.Signal[bool]
	edit              *ui.Signal[menuTarget]
	escape            mount.EscapePress
	suppressExitSig   *ui.Signal[bool]
	menuVer           *ui.Signal[uint64]
	dataVer           *ui.Signal[uint64]

	readConditions func() []Condition
	condsPending   *ui.Signal[bool]
	readFields     func() []Field
	fieldsPending  *ui.Signal[bool]
	labels         Labels
	onChange       func([]Condition)
	rootSize       ui.Reader[ui.Size]
	readNarrow     func() bool
	readCascade    func() bool
	gate           *overlay.AvailabilityGate
	readHidden     func() bool

	condsSnap      []Condition
	fieldsSnap     []Field
	fieldsSource   uint64
	chips          map[filtercore.ConditionKey]*chipButtons
	focusedChip    filtercore.ConditionKey
	clearBtn       ui.Element
	clickPanel     ui.Element
	cascadePanel   ui.Element
	cascadeChild   ui.Element
	menuSessionGen uint64
	stageGen       uint64
	menuOpenStamp  sourceStamp
	menuOpenConds  []Condition
	menuWasOpen    bool
	restoreFocus   bool
	restoreChip    filtercore.ConditionKey
	restoreStamp   [2]uint64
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

func (env *filterEnv) menuConditionsMatch() bool {
	return env.sourceMatches(env.menuOpenStamp) &&
		conditionsEqual(readers.UntrackValue(env.readConditions), env.menuOpenConds)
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

func repeatActivation(k ui.KeyEvent) bool {
	return k.Repeat && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace)
}

func (env *filterEnv) isAddDisabled() bool {
	_ = env.dataVer.Get()
	return env.isDisabled() || env.condsPending.Get() || env.fieldsPending.Get() || len(env.fieldsSnap) == 0
}

func (env *filterEnv) isAddDisabledNow() bool {
	return env.isDisabledNow() || !sourceReady(env.readConditions) || !sourceReady(env.readFields) || len(env.fieldsSnap) == 0
}

// A host write can precede the watch that updates the disabled controls.
func sourceReady[T any](read func() []T) bool {
	ready := false
	pending := ui.Untrack(func() bool {
		return ui.IsPending(func() {
			read()
			ready = true
		})
	})
	return ready && !pending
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

func (env *filterEnv) handleDismiss() {
	if !sourceReady(env.readConditions) {
		return
	}
	env.syncConditions(readers.UntrackValue(env.readConditions))
}

func (env *filterEnv) syncConditions(nextConds []Condition) {
	cc := conditionCatalog(nextConds)
	conditionsEdited, sourceChanged := env.s.core.Sync("", env.s.dismissGen, &cc)
	snapChanged := !conditionsEqual(env.condsSnap, nextConds)
	if !conditionsEdited && !sourceChanged && !snapChanged {
		return
	}

	wasOpen := ui.Untrack(env.menuOpen)
	wasFocusInRoot := ui.Untrack(env.root.FocusWithin)
	addEl := env.addSlot.Peek()
	wasAddFocused := addEl.Valid() && ui.Untrack(addEl.Focused)
	wasClearFocused := env.clearBtn.Valid() && ui.Untrack(env.clearBtn.Focused)
	var focusedRemoveKey filtercore.ConditionKey
	for k, chip := range env.chips {
		btn := chip.remove
		if btn.Valid() && ui.Untrack(btn.Focused) {
			focusedRemoveKey = k
			break
		}
	}

	env.condsSnap = cloneConditions(nextConds)

	if wasOpen {
		env.closeMenu(true, env.menuHasFocus())
	}

	env.recoverChipFocus()
	env.bumpData()

	if env.s.core.FocusRemove != (filtercore.ConditionKey{}) {
		env.restoreRemoveFocus()
		return
	}
	// If external clear removed the focused Clear all / Remove button,
	// restore focus to the Add trigger without stealing external focus.
	lostFocusedControl := (wasClearFocused && len(env.condsSnap) == 0) ||
		(focusedRemoveKey != (filtercore.ConditionKey{}) && !hasConditionKey(env.condsSnap, focusedRemoveKey)) ||
		(wasFocusInRoot && !wasAddFocused && !ui.Untrack(env.root.FocusWithin))
	if snapChanged && lostFocusedControl && !env.focusElsewhere() && !env.isAddDisabledNow() && env.gate.Peek().CanAct() {
		if curAdd := env.addSlot.Peek(); curAdd.Valid() {
			curAdd.Focus()
		}
	}
}

func (env *filterEnv) focusElsewhere() bool {
	return !ui.Untrack(env.root.FocusWithin) && (env.c.FocusInOverlay() || ui.Untrack(env.c.Root().FocusWithin))
}

func (env *filterEnv) menuHasFocus() bool {
	for _, panel := range [...]ui.Element{env.clickPanel, env.cascadePanel, env.cascadeChild} {
		if panel.Valid() && ui.Untrack(panel.FocusWithin) {
			return true
		}
	}
	return false
}

func (env *filterEnv) resetMenuSession() {
	env.menuWasOpen = false
	env.menuSessionGen++
	env.menuOpenConds = nil
}

func (env *filterEnv) closeMenu(discard, returnFocus bool) {
	target := env.edit.Peek()
	env.resetMenuSession()
	if discard {
		env.suppressExitSig.Set(true)
		if env.clickPanel.Valid() {
			env.clickPanel.Style(ui.Animate(nil), s.Exit())
		}
		env.s.core.DiscardMenu()
	} else {
		env.suppressExitSig.Set(false)
		env.s.core.DismissToAdd()
	}
	env.clearOpen()
	if returnFocus {
		env.focusTrigger(target.key)
	}
}

func (env *filterEnv) openClickMenu(target menuTarget, last bool) {
	if env.isAddDisabledNow() || !env.gate.Peek().CanAct() {
		return
	}
	live := readers.UntrackValue(env.readConditions)
	var field string
	if target.chip() {
		if !env.canChange() || !conditionsEqual(live, env.condsSnap) || !fieldsEqual(readers.UntrackValue(env.readFields), env.fieldsSnap) {
			return
		}
		var editable bool
		field, editable = env.editableField(target.key)
		if !editable {
			return
		}
		// The editor replaces this detached snapshot on every source change.
		env.menuOpenConds = env.condsSnap
	} else {
		env.menuOpenConds = cloneConditions(live)
	}
	env.menuWasOpen = true
	env.menuSessionGen++
	env.menuOpenStamp = env.captureSource()
	env.suppressExitSig.Set(false)
	env.s.core.Begin(last)
	if target.chip() {
		env.s.core.Enter(field)
		env.addOpen.Set(false)
		env.edit.Set(target)
	} else {
		env.edit.Set(menuTarget{})
		env.addOpen.Set(true)
	}
	env.bumpMenu()
}

type changeFocus struct {
	chip, remove filtercore.ConditionKey
}

// Mutation actions supply detached snapshots. Finish the editor's response
// before handing ownership to the host, which can reuse or edit the slice.
func (env *filterEnv) emit(next []Condition, announcement string, focus changeFocus, stamp sourceStamp) {
	if !env.sourceMatches(stamp) {
		return
	}
	if !sourceReady(env.readConditions) || env.onChange == nil || !env.s.core.CanEmit(stamp.epoch, env.isDisabledNow(), !env.gate.Peek().CanAct()) {
		return
	}
	addFocusable := len(env.fieldsSnap) != 0 && env.addSlot.Peek().Valid()
	env.resetMenuSession()
	env.suppressExitSig.Set(false)
	focusAddNow := env.s.core.CommitEmit(announcement, focus.remove, addFocusable)
	env.clearOpen()
	if msg := env.s.core.TakeAnnouncement(); msg != "" {
		env.c.Announce(msg)
	}
	if focusAddNow {
		env.focusTrigger(focus.chip)
	}
	env.onChange(next)
	if env.alive && env.s.core.FocusRemove != (filtercore.ConditionKey{}) {
		env.restoreRemoveFocus()
	}
}

// A host can flush the update before OnChange returns. Consume the request
// once, and respect focus the host moved while adopting the new conditions.
func (env *filterEnv) restoreRemoveFocus() {
	key := env.s.core.FocusRemove
	env.s.core.FocusRemove = filtercore.ConditionKey{}
	if env.focusElsewhere() || env.isDisabledNow() || !env.gate.Peek().CanAct() || !sourceReady(env.readConditions) {
		return
	}
	if chip := env.chips[key]; chip != nil && chip.remove.Valid() {
		chip.remove.Focus()
	} else if add := env.addSlot.Peek(); add.Valid() && len(env.fieldsSnap) != 0 {
		add.Focus()
	}
}

func (env *filterEnv) chooseValueByID(fieldID, optionID string, stamp sourceStamp) {
	if !env.gate.Peek().CanAct() || !env.sourceMatches(stamp) || !sourceReady(env.readFields) {
		return
	}
	liveConds := conditionCatalog(readers.UntrackValue(env.readConditions))
	liveFields := fieldCatalog(readers.UntrackValue(env.readFields))
	target := env.edit.Peek()
	if target.chip() && (!env.menuConditionsMatch() || !fieldsEqual(liveFields, env.fieldsSnap)) {
		return
	}
	next, fieldLabel, optLabel, ok := env.s.core.SelectTargetValue(target.key, &liveConds, &liveFields, fieldID, optionID)
	if !ok {
		return
	}
	proposal := fromCoreConditions(next)
	if target.chip() && conditionsEqual(proposal, liveConds) {
		env.closeMenu(false, true)
		return
	}
	env.emit(proposal, fieldLabel+": "+optLabel, changeFocus{chip: target.key}, stamp)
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
	env.emit(fromCoreConditions(next), env.label(env.labels.Remove, "filterRemove")+": "+fieldLabel, changeFocus{remove: neighbor}, stamp)
}

// Editor renders controlled finite facets with click-through or cascading menus.
// ClickMenu follows Add, field, value; CascadingMenu keeps both levels visible.
// Choosing immediately adds or replaces that field and closes the menu. Click a Choice
// chip to change only its value. Its remove button is a separate action.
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

	reduced := motion.Reduced()

	// DynamicOn may mount the replacement before retiring its predecessor.
	if st.env != nil {
		st.core.ResetOnUnmount()
	}
	initCC := conditionCatalog(initConds)
	st.core.Sync("", st.dismissGen, &initCC)
	st.core.SyncMenuStyle(filtercore.MenuStyle(o.MenuStyle), winSize.Peek().Width)

	env := &filterEnv{
		c:               c,
		s:               st,
		addSlot:         overlay.NewAnchorSlot(),
		reduced:         reduced,
		edit:            ui.NewSignal(menuTarget{}).OwnedWrite(),
		addOpen:         ui.NewSignal(false).OwnedWrite(),
		suppressExitSig: ui.NewSignal(false).OwnedWrite(),
		menuVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		dataVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		readConditions:  readConds,
		condsPending:    ui.NewSignal(condsDyn).OwnedWrite(),
		readFields:      readFields,
		fieldsPending:   ui.NewSignal(fieldsDyn).OwnedWrite(),
		labels:          o.Labels,
		onChange:        o.OnChange,
		condsSnap:       cloneConditions(initConds),
		fieldsSnap:      cloneFields(initFields),
		fieldsSource:    st.dismissGen,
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
	env.hintStyle = filterHintStyle(env.tokens)
	env.effectiveDisabled = paintutil.EffectiveDisabled(root)
	env.rootSentinel = paintutil.DisabledProbe(root)
	env.rtl = mount.WatchRTL(c, root)

	ui.Watch(env.effectiveDisabled.Get, func(disabled, prev bool) {
		if !env.alive || !disabled || prev {
			return
		}
		env.s.core.FocusRemove = filtercore.ConditionKey{}
		env.closeMenu(true, false)
	})

	// Track layout width cleanly via native Element.Size() without DrawOver loops.
	rootSize := root.Size()
	env.rootSize = rootSize
	narrowMemo := ui.NewMemo(func() bool {
		return filtercore.IsNarrow(o.Stacked, rootSize.Get().Width)
	})
	env.readNarrow = narrowMemo.Get

	env.gate = overlay.TrackAvailability(root, env.effectiveDisabled, nil)
	env.readHidden = func() bool {
		a := env.gate.Get()
		return a.Hidden || (!a.BeforeLayout && !a.InView)
	}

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
		wasOpen := ui.Untrack(env.menuOpen)
		w := winSize.Peek().Width
		env.s.core.SyncMenuStyle(filtercore.MenuStyle(o.MenuStyle), w)
		if wasOpen {
			oldAdd := env.addSlot.Peek()
			env.closeMenu(true, false)
			sess := env.menuSessionGen
			// Return focus to the newly mounted trigger after DynamicOn swaps it,
			// unless a new menu session opened or focus already moved cleanly.
			c.Post(func() {
				if !env.alive || env.menuSessionGen != sess || ui.Untrack(env.menuOpen) {
					return
				}
				if ui.Untrack(c.Root().FocusWithin) || c.FocusInOverlay() {
					return
				}
				if !env.isAddDisabledNow() && env.gate.Peek().CanAct() {
					if addEl := env.addSlot.Peek(); addEl.Valid() && addEl != oldAdd {
						addEl.Focus()
					}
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
		env.s.core.FocusRemove = filtercore.ConditionKey{}
		if ui.Untrack(env.menuOpen) {
			target := env.edit.Peek()
			restore := target.chip() && (env.condsPending.Peek() || env.fieldsPending.Peek()) && env.menuHasFocus()
			env.closeMenu(true, false)
			if restore {
				env.rememberFocus(target.key)
			}
		}
	})

	var staleTap bool
	var tapGeneration uint64
	ui.Watch(env.menuOwner, func(owner, previous menuTarget) {
		open := owner != (menuTarget{})
		if !env.alive {
			return
		}
		// Native cascading menus can open independently of the click handler.
		if open && (!owner.chip() && staleTap || !env.gate.Peek().CanAct()) {
			staleTap = false
			env.clearOpen()
			return
		}
		if open && !owner.chip() && env.edit.Peek().chip() {
			// Native menus take ownership on pointer down, before outside dismissal.
			env.edit.Set(menuTarget{})
			env.resetMenuSession()
			env.s.core.DismissToAdd()
		}
		env.s.core.Open = open
		if st.env == env {
			st.openSignal().Set(open)
		}
		if open && !env.menuWasOpen {
			env.menuWasOpen = true
			env.menuSessionGen++
			env.menuOpenStamp = env.captureSource()
			env.menuOpenConds = cloneConditions(readers.UntrackValue(env.readConditions))
		} else if !open && previous != (menuTarget{}) {
			if env.menuWasOpen {
				env.resetMenuSession()
			}
			env.s.core.Field = ""
			env.s.core.ReturnField = ""
			env.s.core.ReleaseMenuRows()
		}
	})

	// Synchronize reactive host fields independently so condition edits never
	// clone fields or trigger redundant menu/chip rebuilds.
	if fieldsDyn {
		watchSource(env, readFields, env.fieldsPending, func(nextFields []Field) {
			if !env.alive {
				return
			}
			if fieldsEqual(env.fieldsSnap, nextFields) {
				return
			}
			env.fieldsSnap = cloneFields(nextFields)
			if env.edit.Peek().chip() {
				env.closeMenu(true, env.menuHasFocus())
			}
			env.fieldsSource = env.s.dismissGen
			env.recoverChipFocus()
			env.bumpData()
		})
	}

	// Synchronize reactive host conditions independently so equal snapshots do
	// not clone conditions, touch fields, or bump dataVer.
	if condsDyn {
		watchSource(env, readConds, env.condsPending, func(nextConds []Condition) {
			if env.alive {
				env.syncConditions(nextConds)
			}
		})
	}

	if fieldsDyn || condsDyn {
		env.watchRestoreFocus()
	}

	// Render chips + trailing action buttons (Add trigger + optional Clear all).
	root.Children(func() {
		renderFilterChips(env)
		mountChipMenu(env)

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
				add.OnKey(repeatActivation)
				add.Style(
					s.Height(filterControlHeight),
					s.Padding(0, 10),
					s.PaddingStart(8),
					s.Gap(4),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						_ = env.dataVer.Get()
						open := env.addOpen.Get()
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
					return env.condsPending.Get() || env.fieldsPending.Get() || len(env.fieldsSnap) == 0
				}
				addDisabledMemo := ui.NewMemo(func() bool { return env.isAddDisabled() })

				if isCascade {
					m := ui.MenuBase(env.addOpen)
					add := button.StyleButton(m.Trigger, addOpts.Style).Disabled(addNoFields).Label(addLabelFn)
					button.RenderContent(add, addLabelFn, addOpts)
					addStyleFn(add)
					env.addSlot.Bind(add)

					// MenuBase opens on release for touch. Observe passively to
					// preserve its native swipe and mouse press handling.
					var tap sourceStamp
					mount.ObserveInput(add, func(ev ui.InputEvent) {
						switch ev.Kind {
						case ui.InputPointerDown:
							staleTap = false
							tap = sourceStamp{}
							if ev.Pointer == ui.PointerTouch {
								tap = env.captureSource()
							}
						case ui.InputPointerUp:
							press := tap
							tap = sourceStamp{}
							if press.st == nil || ev.Pointer != ui.PointerTouch || ev.Canceled || env.sourceMatches(press) {
								return
							}
							staleTap = true
							tapGeneration++
							gen := tapGeneration
							// A swipe may end without a native open to consume the guard.
							c.Post(func() {
								if tapGeneration == gen {
									staleTap = false
								}
							})
						case ui.InputKeyDown:
							staleTap = false
						}
					})
					overlay.WatchAnchorWith(add, overlay.WatchAnchorOptions{
						Open:     env.addOpen,
						Disabled: addDisabledMemo,
						Discard:  func() { env.closeMenu(true, false) },
					})
					mountCascadingPopup(env, m)
					return
				}

				add := button.Button(addLabelFn, addOpts).Disabled(addNoFields)
				addStyleFn(add)
				add.HasPopup(ui.PopupMenu).Expanded(env.addOpen.Get)
				env.addSlot.Bind(add)

				addBlocked := mount.GuardTargetRelease(add, func() func() bool {
					stamp := env.captureSource()
					return func() bool { return env.sourceMatches(stamp) }
				})
				add.OnClick(func() {
					if addBlocked() || env.isAddDisabledNow() || !env.gate.Peek().CanAct() {
						return
					}
					if env.addOpen.Peek() {
						env.closeMenu(false, false)
					} else {
						env.openClickMenu(menuTarget{anchor: add}, false)
					}
				})
				add.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 || !ui.Untrack(add.Focused) || env.isAddDisabledNow() || !env.gate.Peek().CanAct() {
						return false
					}
					switch ev.Key {
					case ui.KeyDown:
						env.openClickMenu(menuTarget{anchor: add}, false)
						return true
					case ui.KeyUp:
						env.openClickMenu(menuTarget{anchor: add}, true)
						return true
					}
					return false
				})

				available := overlay.WatchAnchorWith(add, overlay.WatchAnchorOptions{
					Open:     env.addOpen,
					Disabled: addDisabledMemo,
					Discard:  func() { env.closeMenu(true, false) },
				})
				env.escape.Bind(add)
				mountClickMenu(env, menuTarget{anchor: add}, available)
			})

			// Keep the localized width reserved so Clear never replaces Add under the pointer.
			empty := ui.NewMemo(func() bool { _ = env.dataVer.Get(); return len(env.condsSnap) == 0 })
			clearBtn := button.Button(func() string {
				return env.label(env.labels.Clear, "filterClearAll")
			}, button.Options{
				Style: button.Style{
					Size:    button.Small,
					Variant: button.Quiet,
				},
			}).Style(
				s.Height(filterControlHeight),
				s.Invisible(empty.Get),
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
			clearBtn.Disabled(func() bool {
				return empty.Get() || !env.canChange() || env.condsPending.Get()
			})
			env.clearBtn = clearBtn
			ui.OnCleanup(func() {
				if env.clearBtn == clearBtn {
					env.clearBtn = ui.Element{}
				}
			})

			clearBtn.OnKey(repeatActivation)
			clearBlocked := mount.GuardTargetRelease(clearBtn, func() func() bool { return env.captureConditions() })
			clearBtn.OnClick(func() {
				if clearBlocked() || !env.canChange() {
					return
				}
				stamp := env.captureSource()
				env.emit(nil, env.label(env.labels.Clear, "filterClearAll"), changeFocus{}, stamp)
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
		env.clearOpen()
		env.rootSentinel = ui.Element{}
		env.clickPanel = ui.Element{}
		env.cascadePanel = ui.Element{}
		env.cascadeChild = ui.Element{}
		env.clearBtn = ui.Element{}
		env.condsSnap = nil
		env.fieldsSnap = nil
		env.menuOpenConds = nil
		env.chips = nil
		if st.env == env {
			st.env = nil
			st.openSignal().Set(false)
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
		(a.Values == nil) == (b.Values == nil) &&
		slices.Equal(a.Values, b.Values)
}

func conditionsEqual(a, b []Condition) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if !conditionEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}

func fieldEqual(a, b *Field) bool {
	return a.ID == b.ID &&
		a.Label == b.Label &&
		a.Kind == b.Kind &&
		a.DefaultOperator == b.DefaultOperator &&
		a.Icon == b.Icon &&
		(a.Operators == nil) == (b.Operators == nil) &&
		slices.Equal(a.Operators, b.Operators) &&
		(a.Options == nil) == (b.Options == nil) &&
		slices.Equal(a.Options, b.Options)
}

func fieldsEqual(a, b []Field) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if !fieldEqual(&a[i], &b[i]) {
			return false
		}
	}
	return true
}
