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
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Labels localizes toolbar actions. Empty labels use library locale defaults.
type Labels struct{ Add, Clear, Remove, Field, All, Empty, Invalid string }

// MenuStyle selects field-to-value navigation without changing condition data.
type MenuStyle uint8

const (
	// ClickMenu enters a field's values in place after a click or keyboard action.
	ClickMenu MenuStyle = iota
	// CascadingMenu keeps fields visible and opens an adjacent native submenu.
	// Windows narrower than 800 DIP use ClickMenu so both levels remain usable.
	CascadingMenu
)

// Options configures a controlled, flat AND facet toolbar. Scope identifies the
// dataset; Revision advances on explicit host replacement, even for equal data.
// OnChange receives a detached full snapshot on value selection, removal or clear.
// The host accepts it synchronously. Opening, navigation, dismissal and external
// updates never emit. Stacked forces the narrow composition; width also adapts.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Scope            string
	ScopeFunc        func() string
	Revision         uint64
	RevisionFunc     func() uint64
	Stacked          bool
	StackedFunc      func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	MenuStyle        MenuStyle
	MenuStyleFunc    func() MenuStyle
	Labels           Labels
	LabelsFunc       func() Labels
	// StateFunc optionally swaps the bound *State reactively while mounted.
	StateFunc func() *State
	// OnChange receives detached condition snapshots; OnChangeFunc overrides
	// OnChange reactively when non-nil (returning nil enters read-only mode).
	OnChange     func([]Condition)
	OnChangeFunc func() func([]Condition)
}

func resolveLabels(loc string, l Labels) Labels {
	defaults := [7]string{"filterAddCondition", "filterClearAll", "filterRemove", "filterField", "filterMatchAllConditions", "filterNoConditions", "filterNeedsAttention"}
	ptrs := [7]*string{&l.Add, &l.Clear, &l.Remove, &l.Field, &l.All, &l.Empty, &l.Invalid}
	for i, p := range ptrs {
		if *p == "" {
			*p = i18n.TextFor(loc, defaults[i], nil)
		}
	}
	return l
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
	st       *State
	scope    string
	revision uint64
	epoch    uint64
}

type filterEnv struct {
	c               *ui.Context
	s               *State
	root            ui.Element
	addSlot         *overlay.AnchorSlot
	probe           *paintutil.HostProbe
	tokens          ui.Reader[*theme.Tokens]
	rtl             ui.Reader[bool]
	reduced         ui.Reader[bool]
	openSig         *ui.Signal[bool]
	suppressExitSig *ui.Signal[bool]
	menuVer         *ui.Signal[uint64]
	dataVer         *ui.Signal[uint64]
	sourceEpochSig  *ui.Signal[uint64]

	readState       func() *State
	readConditions  func() []Condition
	readFields      func() []Field
	readScope       func() string
	readRevision    func() uint64
	readLabels      func() Labels
	readOnChange    func() func([]Condition)
	readOwnDisabled func() bool
	readNarrow      func() bool
	readCascade     func() bool
	readHidden      func() bool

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
		st:       env.s,
		scope:    ui.Untrack(env.readScope),
		revision: ui.Untrack(env.readRevision),
		epoch:    env.s.core.SourceEpoch,
	}
}

func (env *filterEnv) sourceMatches(stamp sourceStamp) bool {
	if !env.alive || env.s != stamp.st {
		return false
	}
	if env.readState != nil && ui.Untrack(env.readState) != stamp.st {
		return false
	}
	if ui.Untrack(env.readScope) != stamp.scope || ui.Untrack(env.readRevision) != stamp.revision {
		return false
	}
	return env.s.core.SourceEpoch == stamp.epoch
}

func (env *filterEnv) locale() string {
	return i18n.ResolveLocaleIn(env.c)
}

func (env *filterEnv) resolvedLabels() Labels {
	return resolveLabels(env.locale(), env.readLabels())
}

func (env *filterEnv) isDisabled() bool {
	return env.readOwnDisabled() || env.probe.Get()
}

func (env *filterEnv) isDisabledNow() bool {
	return ui.Untrack(env.readOwnDisabled) || env.probe.IsDisabledSync()
}

func (env *filterEnv) isAddDisabled() bool {
	_ = env.dataVer.Get()
	return env.isDisabled() || len(env.fieldsSnap) == 0
}

func (env *filterEnv) isAddDisabledNow() bool {
	return env.isDisabledNow() || len(env.fieldsSnap) == 0
}

func (env *filterEnv) canChange() bool {
	return env.readOnChange() != nil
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
	onChange := ui.Untrack(env.readOnChange)
	if onChange == nil || !env.s.core.CanEmit(stamp.epoch, env.isDisabledNow(), env.c.WindowHidden().Peek()) {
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
	onChange(next)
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
	liveConds := conditionCatalog(ui.Untrack(env.readConditions))
	liveFields := fieldCatalog(ui.Untrack(env.readFields))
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
	liveConds := conditionCatalog(ui.Untrack(env.readConditions))
	next, neighbor, ok := filtercore.RemoveCondition(&liveConds, key)
	if !ok {
		return
	}
	if fieldLabel == "" {
		fieldLabel = key.ID
	}
	env.emit(fromCoreConditions(next), env.resolvedLabels().Remove+": "+fieldLabel, neighbor, stamp)
}

// Editor renders controlled finite facets with click-through or cascading menus.
// ClickMenu follows Add, field, value; CascadingMenu keeps both levels visible.
// Choosing immediately adds or replaces that field and closes the menu. Modify
// through Add again; chip bodies are summaries with separate remove buttons.
// Back, Escape and outside dismissal never change conditions. Fields use finite
// Choice options and a host-selected fixed operator. Legacy text, date and
// multi-value conditions remain visible and removable without conversion.
// Keep one stable *State per mounted instance. Passing a nil state (with nil
// StateFunc) panics.
func Editor[C ui.ListValue[Condition], F ui.ListValue[Field]](st *State, conditions C, fields F, o Options) ui.Element {
	if st == nil && o.StateFunc == nil {
		panic("filter: Editor requires a non-nil *State")
	}
	readConds, condsDyn, initConds := readers.InitialList[Condition](conditions)
	readFields, fieldsDyn, initFields := readers.InitialList[Field](fields)
	if !condsDyn {
		readConds = func() []Condition { return initConds }
	}
	if !fieldsDyn {
		readFields = func() []Field { return initFields }
	}

	// Keep the publicly returned outer shell free of internal Disabled bindings
	// so a caller chaining outer.Disabled(true) is never cleared when internal
	// DisabledFunc toggles back to false.
	host := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	outerProbe := paintutil.ObserveHost(host)
	if o.StateFunc == nil {
		host.Children(func() {
			buildEditor(st, nil, readConds, condsDyn, readFields, fieldsDyn, o, outerProbe)
		})
		return host
	}

	readState := o.StateFunc
	host.Children(func() {
		ui.DynamicOn(readState, func(active *State) {
			if active == nil {
				return
			}
			localOpts := o
			localOpts.StateFunc = nil
			buildEditor(active, readState, readConds, condsDyn, readFields, fieldsDyn, localOpts, outerProbe)
		})
	})
	return host
}

func buildEditor(
	st *State,
	readState func() *State,
	readConds func() []Condition,
	condsDyn bool,
	readFields func() []Field,
	fieldsDyn bool,
	o Options,
	outerProbe *paintutil.HostProbe,
) ui.Element {
	c := ui.Current()
	winSize := c.Size()
	winHidden := c.WindowHidden()

	readScope, scopeDyn, initScope := readers.InitialString(o.Scope, o.ScopeFunc)
	readRevision, revDyn, initRev := readers.Initial(o.Revision, o.RevisionFunc)
	readStacked, stackedDyn, initStacked := readers.InitialBool(o.Stacked, o.StackedFunc)
	readOwnDisabled, ownDisDyn, initOwnDis := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readMenuStyle, _, _ := readers.Initial(o.MenuStyle, o.MenuStyleFunc)
	readLabels, _, _ := readers.Initial(o.Labels, o.LabelsFunc)
	readOnChange, _ := onChangeOverride(o.OnChange, o.OnChangeFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	initConds := ui.Untrack(readConds)
	initFields := ui.Untrack(readFields)
	initCC := conditionCatalog(initConds)
	st.core.Sync(initScope, initRev, &initCC)
	st.core.SyncMenuStyle(filtercore.MenuStyle(ui.Untrack(readMenuStyle)), winSize.Peek().Width, false)

	env := &filterEnv{
		c:               c,
		s:               st,
		addSlot:         overlay.NewAnchorSlot(),
		reduced:         reduced,
		openSig:         ui.NewSignal(false).OwnedWrite(),
		suppressExitSig: ui.NewSignal(false).OwnedWrite(),
		menuVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		dataVer:         ui.NewSignal[uint64](0).OwnedWrite(),
		sourceEpochSig:  ui.NewSignal(st.core.SourceEpoch).OwnedWrite(),
		readState:       readState,
		readConditions:  readConds,
		readFields:      readFields,
		readScope:       readScope,
		readRevision:    readRevision,
		readLabels:      readLabels,
		readOnChange:    readOnChange,
		readOwnDisabled: readOwnDisabled,
		condsSnap:       cloneConditions(initConds),
		fieldsSnap:      cloneFields(initFields),
		alive:           true,
	}

	root := ui.Box().
		Role(ui.RoleGroup).
		Label(func() string { return env.resolvedLabels().All }).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.BorderWidth(theme.BorderWidthBase),
			s.Overflow(s.Clip),
		)
	if ownDisDyn {
		root.Disabled(readOwnDisabled)
	} else if initOwnDis {
		root.Disabled(true)
	}
	env.root = root

	probe := outerProbe
	if probe == nil {
		probe = paintutil.NewHostProbe(true, readOwnDisabled, nil)
		probe.Attach(root)
	}
	env.probe = probe
	env.tokens = probe.Tokens()
	env.rtl = mount.WatchRTL(c, root)
	ui.Watch(probe.Get, func(disabled, prev bool) {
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
		stacked := initStacked
		if stackedDyn {
			stacked = readStacked()
		}
		return filtercore.IsNarrow(stacked, rootSize.Get().Width)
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
		req := filtercore.MenuStyle(readMenuStyle())
		w := winSize.Get().Width
		return req == filtercore.CascadingMenu && w >= 800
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

	// Sync menu style transitions (window resize across 800 DIP or MenuStyleFunc toggle).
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
		req := filtercore.MenuStyle(ui.Untrack(readMenuStyle))
		w := winSize.Peek().Width
		env.s.core.SyncMenuStyle(req, w, wasOpen)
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

	// Synchronize host scope, revision, conditions, and fields.
	hasReactiveSource := condsDyn || fieldsDyn || scopeDyn || revDyn
	if hasReactiveSource {
		type syncSnap struct {
			scope    string
			revision uint64
			conds    []Condition
			fields   []Field
		}
		firstSync := true
		ui.WatchFunc(func() syncSnap {
			return syncSnap{
				scope:    readScope(),
				revision: readRevision(),
				conds:    readConds(),
				fields:   readFields(),
			}
		}, func(next, _ syncSnap) {
			if !env.alive {
				return
			}
			if firstSync {
				firstSync = false
				return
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

			cc := conditionCatalog(next.conds)
			conditionsEdited, sourceChanged := env.s.core.Sync(next.scope, next.revision, &cc)
			env.condsSnap = cloneConditions(next.conds)
			env.fieldsSnap = cloneFields(next.fields)
			env.sourceEpochSig.Set(env.s.core.SourceEpoch)

			if sourceChanged || conditionsEdited {
				if wasOpen {
					// If host reset scope/revision while the menu held focus,
					// return focus to the Add trigger after closing.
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
						Size:             button.Small,
						Variant:          button.Neutral,
						DisabledFunc:     env.isAddDisabled,
						ReduceMotionFunc: env.reduced.Get,
					},
					Icon: icons.Plus(),
				}
				addLabelFn := func() string { return env.resolvedLabels().Add }

				if isCascade {
					m := ui.MenuBase(env.openSig)
					add := button.StyleButton(m.Trigger, addOpts.Style).Label(addLabelFn)
					button.RenderContent(add, addLabelFn, addOpts)
					addStyleFn(add)
					env.addSlot.Bind(add)

					overlay.WatchAnchorWith(add, overlay.WatchAnchorOptions{
						Open:     env.openSig,
						Disabled: ui.NewMemo(env.isAddDisabled),
						Discard:  func() { env.closeMenu(true, false) },
					})
					mountCascadingPopup(env, m)
					return
				}

				add := button.Button(addLabelFn, addOpts)
				addStyleFn(add)
				add.HasPopup(ui.PopupMenu).Expanded(env.openSig.Get)
				env.addSlot.Bind(add)

				addBlocked := mount.GuardSelfRelease(add, env.probe)
				add.OnClick(func() {
					if addBlocked() || env.isAddDisabledNow() || ui.Untrack(env.readHidden) {
						return
					}
					if env.openSig.Peek() {
						env.closeMenu(false, false)
					} else {
						env.openClickMenu(false, false)
					}
				})
				add.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Mods != 0 || !ui.Untrack(add.Focused) || env.isAddDisabledNow() || ui.Untrack(env.readHidden) {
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
					Disabled: ui.NewMemo(env.isAddDisabled),
					Discard:  func() { env.closeMenu(true, false) },
				})
				mountClickMenu(env, add, available)
			})

			hasCondsMemo := ui.NewMemo(func() bool {
				_ = env.dataVer.Get()
				return len(env.condsSnap) > 0
			})
			ui.Show(hasCondsMemo, func() {
				clearDisabled := func() bool {
					return env.isDisabled() || !env.canChange()
				}
				clearBtn := button.Button(func() string {
					return env.resolvedLabels().Clear
				}, button.Options{
					Style: button.Style{
						Size:             button.Small,
						Variant:          button.Quiet,
						DisabledFunc:     clearDisabled,
						ReduceMotionFunc: env.reduced.Get,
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
						if !clearDisabled() {
							attrs = append(attrs, s.Hover(s.TextColor(tok.Text.Primary)))
						}
						return s.Of(attrs...)
					}),
				)
				env.clearBtn = clearBtn
				ui.OnCleanup(func() {
					if env.clearBtn == clearBtn {
						env.clearBtn = ui.Element{}
					}
				})

				clearBlocked := mount.GuardSelfRelease(clearBtn, env.probe)
				clearAlive := true
				ui.OnCleanup(func() { clearAlive = false })
				var pressStamp sourceStamp
				var pressConds []Condition
				var pressByPointer bool
				var clearSeq uint64
				clearBtn.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						clearSeq++
						if ev.Button == 0 {
							pressByPointer = true
							pressStamp = env.captureSource()
							pressConds = cloneConditions(ui.Untrack(env.readConditions))
						} else {
							pressByPointer = false
						}
					case ui.PointerRelease:
						if ev.Button != 0 {
							pressByPointer = false
							return
						}
						clearSeq++
						seq := clearSeq
						c.Post(func() {
							if clearAlive && clearSeq == seq {
								pressByPointer = false
							}
						})
					case ui.PointerCancel:
						clearSeq++
						pressByPointer = false
					}
				})
				clearBtn.OnKey(func(ui.KeyEvent) bool {
					clearSeq++
					pressByPointer = false
					return false
				})
				clearBtn.OnClick(func() {
					byPtr := pressByPointer
					stamp := pressStamp
					wantConds := pressConds
					pressByPointer = false
					clearSeq++
					if clearBlocked() || env.isDisabledNow() || !ui.Untrack(env.canChange) {
						return
					}
					if byPtr {
						if !env.sourceMatches(stamp) || !conditionsEqual(ui.Untrack(env.readConditions), wantConds) {
							return
						}
					} else {
						stamp = env.captureSource()
					}
					env.emit(nil, env.resolvedLabels().Clear, filtercore.ConditionKey{}, stamp)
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
		env.clickPanel = ui.Element{}
		env.clearBtn = ui.Element{}
		env.condsSnap = nil
		env.fieldsSnap = nil
		env.removeBtns = nil
		st.id = 0
		st.core.ResetOnUnmount()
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
