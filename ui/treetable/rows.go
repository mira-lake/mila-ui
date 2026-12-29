package treetable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/treetablecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func attachGuides(
	container ui.Element,
	st *State,
	key string,
	tokens ui.Reader[*theme.Tokens],
	rtlReader ui.Reader[bool],
	peekMaxDepth func() int,
	selectable prop.Bool,
) {
	if !container.Valid() {
		return
	}
	rowID := treetablecore.KeyRowID(key)
	isNotice := treetablecore.IsNoticeKey(key)
	type guidePaintSnap struct {
		stamp uint64
		rtl   bool
	}
	paintutil.RepaintOn(func() any {
		return guidePaintSnap{
			stamp: paintutil.TokenStamp(tokens.Get()),
			rtl:   rtlReader != nil && rtlReader.Get(),
		}
	}, container)
	container.Draw(func(p *ui.Painter, r ui.Rect) {
		n := st.tree.Node(rowID)
		if n == nil {
			return
		}
		depth := n.Depth
		if isNotice {
			depth++
		}
		if depth == 0 {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		arrowW := paintutil.NativeSpace(tok, 4)
		visDepth := clampTreeDepth(depth, peekMaxDepth())
		if rectMax := maxTreeDepthForInnerWidth(r.W, arrowW, readers.PeekBool(selectable)); visDepth > rectMax {
			visDepth = rectMax
		}
		if visDepth <= 0 {
			return
		}
		rtl := rtlReader != nil && rtlReader.Peek()
		paintutil.PaintTreeGuides(p, r, visDepth, treeIndentDIP, arrowW/2, rtl, tok.Border.Hairline)
	})
}

func mountDisclosureChevron(
	c *ui.Context,
	st *State,
	key string,
	rowID string,
	depth int,
	tokens ui.Reader[*theme.Tokens],
	rtlReader ui.Reader[bool],
	effectiveReduced func() bool,
	isDisabledNow func() bool,
	syncRev func() uint64,
	expandBranch func(key string, open, recursive bool),
) ui.Element {
	arrow := ui.Box().Style(
		s.NoShrink(true),
		s.Width(func() float32 { return paintutil.NativeSpace(tokens.Get(), 4) }),
		s.Height(func() float32 { return paintutil.NativeSpace(tokens.Get(), 4) }),
	)

	if !st.tree.Branch(rowID) {
		arrow.AccessHidden(true)
		return ui.Element{}
	}

	structSig := st.structSignal()
	openSig := st.openSignal()
	cursorSig := st.cursorSignal()
	arrow.Role(ui.RoleDisclosure).
		Level(depth + 1).
		Expanded(func() bool {
			openSig.Get()
			return st.isExpandedPeek(rowID)
		}).
		Label(func() string {
			structSig.Get()
			openSig.Get()
			loc := i18n.ResolveLocaleIn(c)
			verbKey := "settingsExpand"
			if st.isExpandedPeek(rowID) {
				verbKey = "settingsCollapse"
			}
			return i18n.TextFor(loc, verbKey, nil) + " " + st.tree.Label(rowID)
		})
	if n := st.tree.Node(rowID); n != nil && n.Disabled {
		arrow.Disabled(true)
	}

	initOpen := float32(0)
	if st.isExpandedPeek(rowID) {
		initOpen = 1
	}
	turn := ui.NewAnimated(initOpen, motion.DisclosureTurn())
	arrowInView := arrow.InView(ui.InViewOptions{})
	alive := true
	ui.OnCleanup(func() {
		alive = false
		turn.Stop()
	})

	type chevronSnap struct {
		open    bool
		instant bool
		sel     bool
		rtl     bool
		stamp   uint64
	}
	initialized := false
	readers.WatchAny(func() any {
		openSig.Get()
		structSig.Get()
		n := st.tree.Node(rowID)
		rowDis := n == nil || n.Disabled
		return chevronSnap{
			open:    st.isExpandedPeek(rowID),
			instant: effectiveReduced() || rowDis || !arrowInView.Get(),
			sel:     cursorSig.Get() == key,
			rtl:     rtlReader != nil && rtlReader.Get(),
			stamp:   paintutil.TokenStamp(tokens.Get()),
		}
	}, func(nextRaw, _ any) {
		if !alive {
			return
		}
		next := nextRaw.(chevronSnap)
		target := float32(0)
		if next.open {
			target = 1
		}
		if !initialized {
			initialized = true
			paintutil.Snap(turn, target)
			return
		}
		if arrow.Valid() {
			arrow.Repaint()
		}
		if next.instant {
			paintutil.Snap(turn, target)
			return
		}
		if turn.Target() != target {
			turn.Set(target)
		}
	})
	readers.WatchFloat32(turn.Get, func(_, _ float32) {
		if alive && arrow.Valid() {
			arrow.Repaint()
		}
	})

	arrow.Draw(func(p *ui.Painter, r ui.Rect) {
		if !st.tree.Branch(rowID) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink := tok.Text.Muted
		if st.currentKeyPeek() == key {
			ink = tok.Selection.Text
		}
		n := st.tree.Node(rowID)
		if n == nil || n.Disabled || p.Disabled() {
			ink = tok.Disabled.Icon
		}
		amount := turn.Peek()
		if p.Disabled() {
			amount = turn.Target()
		}
		rtl := rtlReader != nil && rtlReader.Peek()
		paintutil.PaintDisclosureChevron(p, r, amount, rtl, ink)
	})

	bindTreeActivation(arrow, syncRev, isDisabledNow, nil, func(_ int, mods ui.Modifiers) {
		if n := st.tree.Node(rowID); n != nil && !n.Disabled {
			expandBranch(key, !st.isExpandedPeek(rowID), mods&treeAllMod() != 0)
		}
	})
	return arrow
}

func attachRowClick(
	body ui.Element,
	key string,
	syncRev func() uint64,
	st *State,
	isDisabledNow func() bool,
	expandMode RowExpandMode,
	submitKey func(string),
) {
	rowID := treetablecore.KeyRowID(key)
	isNotice := treetablecore.IsNoticeKey(key)
	bindTreeActivation(body, syncRev, isDisabledNow, func() { st.setCursor(key) }, func(clicks int, _ ui.Modifiers) {
		n := st.tree.Node(rowID)
		if n == nil || n.Disabled {
			return
		}
		if isNotice {
			if clicks < 2 {
				submitKey(key)
			}
			return
		}
		switch expandMode {
		case ExpandOnChevronOrDoubleClick:
			if clicks == 2 {
				submitKey(key)
			}
		default:
			if clicks < 2 {
				submitKey(key)
			}
		}
	})
}

// Row bodies require a pointer press. A disclosure also accepts keyboard activation.
func bindTreeActivation(el ui.Element, syncRev func() uint64, disabled func() bool, selectRow func(), activate func(int, ui.Modifiers)) {
	c := ui.Current()
	alive := mount.Alive()
	var (
		clicks         int
		mods           ui.Modifiers
		held           bool
		pressSync      uint64
		seq            uint64
		enabledRelease bool
	)
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		if ev.Button == 0 && ev.Kind == ui.InputPointerUp && !ev.Canceled {
			enabledRelease = true
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			seq++
			enabledRelease = false
			held = ev.Button == 0 && !disabled()
			if held {
				clicks, mods = ev.Clicks, ev.Mods
				pressSync = syncRev()
				if selectRow != nil {
					selectRow()
				}
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				held = false
				return
			}
			release := seq
			c.Post(func() {
				if *alive && seq == release {
					held = false
					enabledRelease = false
				}
			})
		case ui.PointerCancel:
			held = false
			enabledRelease = false
		}
	})
	el.OnClick(func() {
		pointer := held
		released := enabledRelease
		held = false
		enabledRelease = false
		if disabled() {
			return
		}
		if pointer {
			if released && pressSync == syncRev() {
				activate(clicks, mods)
			}
			return
		}
		if selectRow == nil {
			activate(0, 0)
		}
	})
}

func mountNoticeLoadButton(
	c *ui.Context,
	st *State,
	rowID string,
	i18nKey string,
	hasOnLoad bool,
	dispatchLoad func(string),
) {
	structSig := st.structSignal()
	closedSig := st.closedSignal()
	isBtnDisabled := func() bool {
		if !hasOnLoad || closedSig.Get() {
			return true
		}
		structSig.Get()
		n := st.tree.Node(rowID)
		return n == nil || n.Disabled
	}
	btn := button.Button(i18n.Live(c, i18nKey), button.Options{
		Style: button.Style{Size: button.Small},
	}).Disabled(isBtnDisabled).Style(s.NoShrink(true))

	blocked := mount.GuardSelfRelease(btn)
	btn.OnClick(func() {
		if blocked() || ui.Untrack(isBtnDisabled) {
			return
		}
		dispatchLoad(rowID)
	})
	btn.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeyEnter && ui.Untrack(btn.Focused) {
			if !ui.Untrack(isBtnDisabled) {
				dispatchLoad(rowID)
			}
			return true
		}
		return false
	})
}

func mountRowCheckbox(
	c *ui.Context,
	st *State,
	rowID string,
	onSelectionChange func(),
) {
	structSig := st.structSignal()
	checkSig := st.checkSignal()
	readCheck := func() ui.CheckState {
		checkSig.Get()
		return toUICheck(st.tree.CheckState(rowID))
	}
	canSelectMemo := ui.NewMemo(func() bool {
		checkSig.Get()
		return st.tree.CanSelect(rowID)
	})
	var initCheck ui.CheckState
	readers.Untrack(func() { initCheck = readCheck() })
	stateSig := ui.NewSignal(initCheck).OwnedWrite()
	readers.WatchInt(func() int { return int(readCheck()) }, func(next, _ int) {
		st := ui.CheckState(next)
		if stateSig.Peek() != st {
			stateSig.Set(st)
		}
	})
	cb := checkbox.TriState(stateSig, checkbox.Options{
		Label: func() string {
			structSig.Get()
			name := st.tree.Label(rowID)
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "treeTableSelectRow", map[string]any{"name": name})
		},
		HideLabel: true,
	}).Disabled(func() bool {
		return !canSelectMemo.Get()
	})
	blocked := mount.GuardSelfRelease(cb)
	cb.OnClick(func() {
		if blocked() || !canSelectMemo.Peek() || st.tree.Closed() {
			return
		}
		next := ui.Untrack(func() bool { return readCheck() != ui.CheckOn })
		st.SetChecked(rowID, next)
		stateSig.Set(readers.UntrackValue(readCheck))
		cb.SetChanged()
		if onSelectionChange != nil {
			onSelectionChange()
		}
	})
}

func bindRowNavigation(c *ui.Context, rows *ui.ListElement[string, string], cursor *ui.Signal[string], label func(string) string) func(ui.KeyEvent) bool {
	// Native type-ahead yields to shortcuts. Follow only actual cursor moves.
	typeAhead := ui.NewSignalFunc(cursor.Peek(), nil)
	var selectingText bool
	readers.WatchFunc(typeAhead.Get, func(before, _ string) {
		selectingText = false
		if before != cursor.Peek() && ui.Untrack(rows.FocusWithin) && !ui.Untrack(rows.Focused) {
			rows.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}, nil)
	rows.RowLabel(func(tok string) string {
		// Block type-ahead matches only during selectable text input.
		if selectingText {
			return ""
		}
		return label(tok)
	})
	return func(ev ui.KeyEvent) bool {
		if c.FocusTakesText() {
			return false
		}
		// Space can extend a prefix even though it cannot start one.
		prefixKey := ev.Key == ui.KeySpace || ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ || ev.Key >= ui.Key0 && ev.Key <= ui.Key9
		if prefixKey && ev.Mods&^ui.Shift == 0 {
			selectingText = c.FocusSelectsText()
			typeAhead.Set(cursor.Peek())
			return false
		}
		return routeRowNavigation(c, rows.Element, ev)
	}
}

// The native list handles navigation after this handler. Move focus with
// its cursor so Space cannot act on an offscreen row control.
func routeRowNavigation(c *ui.Context, rows ui.Element, ev ui.KeyEvent) bool {
	if !listNavigationKey(ev) {
		return false
	}
	if c.FocusSelectsText() {
		// The list still handles keys that selectable text leaves unconsumed.
		return true
	}
	rows.Focus(ui.FocusOptions{PreventScroll: true})
	return !ui.Untrack(rows.Focused)
}

func listNavigationKey(ev ui.KeyEvent) bool {
	switch ev.Key {
	case ui.KeyHome, ui.KeyEnd, ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown:
		return ev.Mods == 0
	}
	return false
}
