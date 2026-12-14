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
	"github.com/mira-lake/mila-ui/ui/theme"
)

func attachGuides(container ui.Element, st *State, key string, tokens ui.Reader[*theme.Tokens], rtlReader ui.Reader[bool]) {
	if !container.Valid() {
		return
	}
	rowID := treetablecore.KeyRowID(key)
	isNotice := treetablecore.IsNoticeKey(key)
	alive := mount.Alive()
	var (
		initialized bool
		lastStamp   uint64
		lastRTL     bool
		rev         uint64
	)
	readers.WatchUint64(func() uint64 {
		stamp := paintutil.TokenStamp(tokens.Get())
		rtl := rtlReader != nil && rtlReader.Get()
		if !initialized || stamp != lastStamp || rtl != lastRTL {
			lastStamp, lastRTL = stamp, rtl
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		if !initialized {
			initialized = true
			return
		}
		if *alive && container.Valid() {
			container.Repaint()
		}
	})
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
		rtl := rtlReader != nil && rtlReader.Peek()
		paintutil.PaintTreeGuides(p, r, depth, treeIndentDIP, arrowW/2, rtl, tok.Border.Hairline)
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

	var (
		initialized bool
		lastOpen    bool
		lastInstant bool
		lastSel     bool
		lastRTL     bool
		lastStamp   uint64
		stateRev    uint64
	)
	readers.WatchUint64(func() uint64 {
		openSig.Get()
		structSig.Get()
		n := st.tree.Node(rowID)
		rowDis := n == nil || n.Disabled
		open := st.isExpandedPeek(rowID)
		instant := effectiveReduced() || rowDis || !arrowInView.Get()
		sel := cursorSig.Get() == key
		rtl := rtlReader != nil && rtlReader.Get()
		stamp := paintutil.TokenStamp(tokens.Get())
		if !initialized || open != lastOpen || instant != lastInstant || sel != lastSel || rtl != lastRTL || stamp != lastStamp {
			lastOpen, lastInstant, lastSel, lastRTL, lastStamp = open, instant, sel, rtl, stamp
			stateRev++
		}
		return stateRev
	}, func(_, _ uint64) {
		if !alive {
			return
		}
		target := float32(0)
		if lastOpen {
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
		if lastInstant {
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
		if isNotice || clicks >= 2 || expandMode == ExpandOnRowClick {
			submitKey(key)
		}
	})
}

// bindClickReleaseCheck observes primary pointer press/release on el so
// mid-press ancestor disablement or secondary-button hijacks cannot trigger
// Mila-owned OnClick handlers.
func bindClickReleaseCheck(el ui.Element) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				if !ev.Canceled {
					awaitingRelease = false
				}
			}
		}
	})
	el.OnPress(func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease)
		primaryDown = false
		awaitingRelease = false
		return ok
	}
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
	el.ObserveInput(func(ev ui.InputEvent) {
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
		ui.Flush()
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
	isDisabledNow func() bool,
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

	allowClick := bindClickReleaseCheck(btn)
	btn.OnClick(func() {
		if !allowClick() || isDisabledNow() || ui.Untrack(isBtnDisabled) {
			return
		}
		dispatchLoad(rowID)
	})
	btn.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeyEnter && ui.Untrack(btn.Focused) {
			if !isDisabledNow() && !ui.Untrack(isBtnDisabled) {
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
	isDisabledNow func() bool,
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
	stateSig := ui.NewSignal(readers.UntrackValue(readCheck)).OwnedWrite()
	ui.Watch(readCheck, func(next, _ ui.CheckState) {
		if stateSig.Peek() != next {
			stateSig.Set(next)
		}
	})
	cb := checkbox.CheckboxState(stateSig, checkbox.Options{
		Label: func() string {
			structSig.Get()
			name := st.tree.Label(rowID)
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "treeTableSelectRow", map[string]any{"name": name})
		},
		HideLabel: true,
	}).Disabled(func() bool {
		return !canSelectMemo.Get()
	})
	allowClick := bindClickReleaseCheck(cb)
	cb.OnClick(func() {
		if !allowClick() || !canSelectMemo.Peek() || isDisabledNow() {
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
