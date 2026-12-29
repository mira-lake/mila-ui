package notification

import (
	"fmt"
	"slices"
	"sync/atomic"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// Tone selects an optional semantic icon. The surface stays neutral.
type Tone uint8

const (
	// Plain renders a neutral notice without a leading status icon.
	Plain Tone = iota
	// Info renders an informational notice icon.
	Info
	// Success renders a success notice icon.
	Success
	// Warning renders a warning notice icon.
	Warning
	// Error renders an error notice icon.
	Error
)

// Notice describes a transient window notification, not a task or
// delivery receipt. Reusing ID replaces that notice and restarts its countdown.
// Duration defaults to 4.5 seconds (8 with an Action); negative means persistent.
// Progress measures remaining display time, never business progress. Hovering
// the stack pauses time unless NoPauseOnHover; keyboard focus and hidden windows
// always pause it. Activating Action dismisses the notice before calling OnAction.
// OnClose runs on dismissal, timeout or capacity eviction, but not on an
// in-place replacement.
type Notice struct {
	// ID optionally identifies the notice; reusing a non-empty ID replaces the existing notice in place and restarts its countdown.
	ID string
	// Title is the primary heading line of the toast notice.
	Title string
	// Description optionally renders supporting body text beneath Title.
	Description string
	// Tone selects the semantic icon and tint; zero defaults to Plain.
	Tone Tone
	// Duration sets auto-dismiss time; zero defaults to 4.5s (8s when Action is non-empty), and negative stays open until dismissed.
	Duration time.Duration
	// ShowProgress renders a bottom countdown bar representing remaining display time.
	ShowProgress bool
	// NoPauseOnHover keeps the countdown running while the pointer hovers the stack; focus and hidden windows still pause it.
	NoPauseOnHover bool
	// Action optionally labels a single follow-up action button that invokes OnAction and dismisses the notice.
	Action string
	// OnAction runs after OnClose when the user activates the Action button.
	OnAction func()
	// OnClose runs on dismissal, timeout or eviction, including before OnAction
	// on action activation. In-place replacement does not call OnClose.
	OnClose func()
}

// State belongs to one window, alongside its single viewport.
// The zero value is ready to use. Native MyGo owns the overlay, announcements,
// action/close controls and Escape. Managed clocks add optional hover-independent
// timeouts, cancelable timers, and paint-only countdowns to that base.
// Call all methods on the UI thread; do not copy a state after first use.
// Keep rendering Viewport even when the originating page is hidden.
type State struct {
	ctx               weak.Pointer[ui.Context]
	vp                *viewportController
	scroll            *ui.ScrollState
	idPrefix          uint64
	nextID            uint64
	nextNativeID      uint64
	clocks            []*notificationClock
	keyboardFocusedID string
	focusNext         string
	focusGen          uint64
	retiring          bool
	hiddenWatchStop   weak.Pointer[func()]
}

const notificationLimit = 3

var statePrefixSeq atomic.Uint64

type notificationClock struct {
	id            string
	nativeID      string
	gen           uint64
	bindSeq       uint64
	nativeBind    uint64
	timerSeq      uint64
	cardSeq       uint64
	barSeq        uint64
	noticeSig     *ui.Signal[*Notice]
	life, left    time.Duration
	at            time.Time
	nativeDirty   bool
	evicted       bool
	paused        bool
	active        bool
	cancelTimer   func()
	actionEl      ui.Element
	closeEl       ui.Element
	actionFocused bool
	closeFocused  bool
	barStop       func()
	barRepaint    func()
}

func (c *notificationClock) stopTimer() {
	if c == nil {
		return
	}
	c.timerSeq++
	if c.cancelTimer != nil {
		c.cancelTimer()
		c.cancelTimer = nil
	}
}

func (c *notificationClock) stopBar() {
	if c != nil && c.barStop != nil {
		c.barStop()
	}
}

func (c *notificationClock) repaintBar() {
	if c != nil && c.barRepaint != nil {
		c.barRepaint()
	}
}

func (c *notificationClock) clearCardHandles() {
	if c == nil {
		return
	}
	c.cardSeq = 0
	c.actionEl = ui.Element{}
	c.closeEl = ui.Element{}
	c.actionFocused = false
	c.closeFocused = false
}

func (c *notificationClock) clearBarHandles() {
	if c == nil {
		return
	}
	c.barSeq = 0
	c.barStop = nil
	c.barRepaint = nil
}

func (c *notificationClock) isFocused() bool {
	if c == nil {
		return false
	}
	if c.actionEl.Valid() && c.actionEl.Focused() {
		return true
	}
	if c.closeEl.Valid() && c.closeEl.Focused() {
		return true
	}
	return c.actionFocused || c.closeFocused
}

func (c *notificationClock) isActionFocused() bool {
	if c == nil {
		return false
	}
	if c.actionEl.Valid() {
		return c.actionEl.Focused()
	}
	return c.actionFocused
}

func (st *State) setContext(c *ui.Context) {
	if st == nil {
		return
	}
	if c == nil {
		st.ctx = weak.Pointer[ui.Context]{}
		return
	}
	st.ctx = weak.Make(c)
}

func (st *State) currentContext() *ui.Context {
	if st == nil {
		return nil
	}
	return st.ctx.Value()
}

func (st *State) context() *ui.Context {
	if c := st.currentContext(); c != nil {
		return c
	}
	c := ui.Current()
	st.setContext(c)
	return c
}

func (st *State) mounted() bool {
	return st != nil && st.vp != nil && !st.vp.unmounted && st.vp.availability != nil
}

func (st *State) hasTimedClock() bool {
	if st == nil {
		return false
	}
	for _, cl := range st.clocks {
		if cl.active && cl.life > 0 {
			return true
		}
	}
	return false
}

func (st *State) stopUnmountedHiddenWatch() {
	if st == nil {
		return
	}
	stop := st.hiddenWatchStop.Value()
	st.hiddenWatchStop = weak.Pointer[func()]{}
	if stop != nil && *stop != nil {
		(*stop)()
	}
}

func (st *State) watchUnmountedHidden(c *ui.Context) {
	if st == nil || c == nil || (st.vp != nil && !st.vp.unmounted) || !st.hasTimedClock() {
		return
	}
	if st.hiddenWatchStop.Value() != nil {
		return
	}
	root := c.Root()
	if !root.Valid() {
		return
	}
	active := ui.NewSignal(true).OwnedWrite()
	var host ui.Element
	var stopBox *func()
	stopFn := func() {
		if host.Valid() {
			host.Remove()
		}
		host = ui.Element{}
		active.Set(false)
	}
	stopBox = &stopFn
	root.Children(func() {
		host = ui.Box().Hidden(true).AccessHidden(true).IgnoreInput(true).Style(s.Position(s.Absolute), s.Size(0, 0))
		host.Children(func() {
			ui.Show(active, func() {
				ready := false
				readers.WatchBool(c.WindowHidden().Get, func(hidden, _ bool) {
					// Keep stopBox reachable while this watcher lives on WindowHidden.
					_ = stopBox
					if !ready {
						ready = true
						return
					}
					if !st.mounted() {
						st.accountUnmounted(c.Now(), hidden)
					}
				})
			})
		})
	})
	st.hiddenWatchStop = weak.Make(stopBox)
}

func (st *State) syncUnmountedHiddenWatch(c *ui.Context) {
	if st == nil || (st.vp != nil && !st.vp.unmounted) {
		return
	}
	if st.hasTimedClock() {
		st.watchUnmountedHidden(c)
	} else {
		st.stopUnmountedHiddenWatch()
	}
}

func (st *State) attachNative(c *ui.Context, cl *notificationClock, n Notice) {
	if st == nil || c == nil || cl == nil {
		return
	}
	if cl.nativeID == "" || cl.nativeBind == 0 {
		cl.nativeID = st.nextNativeToastID()
		if st.vp != nil {
			st.vp.forgetSeq(cl.nativeID)
		}
	}
	cl.bindSeq++
	cl.nativeBind = cl.bindSeq
	cl.nativeDirty = false
	cl.nativeID = c.AddToast(st.nativeToast(cl, n, cl.nativeBind))
}

func (st *State) detachNative(c *ui.Context, cl *notificationClock) {
	if cl == nil || cl.nativeBind == 0 {
		return
	}
	oldID := cl.nativeID
	cl.nativeBind = 0
	cl.nativeDirty = false
	cl.clearCardHandles()
	cl.clearBarHandles()
	if c != nil && oldID != "" {
		c.CloseToast(oldID)
	}
}

func (st *State) flushDeferredNative(c *ui.Context) {
	if st == nil || c == nil {
		return
	}
	for _, cl := range slices.Clone(st.clocks) {
		if cl.active && cl.nativeBind == 0 {
			st.attachNative(c, cl, *cl.noticeSig.Peek())
		}
	}
}

func (st *State) closeClock(c *ui.Context, cl *notificationClock) {
	if cl == nil || !cl.active {
		return
	}
	if cl.nativeBind == 0 {
		st.finishCloseClock(cl)
		return
	}
	c.CloseToast(cl.nativeID)
}

func (st *State) ensurePrefix() {
	if st.idPrefix == 0 {
		st.idPrefix = statePrefixSeq.Add(1)
	}
}

func (st *State) clockByID(id string) *notificationClock {
	if st == nil || id == "" {
		return nil
	}
	for _, cl := range st.clocks {
		if cl.active && cl.id == id {
			return cl
		}
	}
	return nil
}

func (st *State) clockByNativeID(nativeID string) *notificationClock {
	if st == nil || nativeID == "" {
		return nil
	}
	for _, cl := range st.clocks {
		if cl.active && cl.nativeBind != 0 && cl.nativeID == nativeID {
			return cl
		}
	}
	return nil
}

func (st *State) nextNativeToastID() string {
	st.ensurePrefix()
	st.nextNativeID++
	return fmt.Sprintf("\x00mila-notification:%d:%d", st.idPrefix, st.nextNativeID)
}

func (st *State) finishCloseClock(clock *notificationClock) {
	if !clock.active {
		return
	}
	clock.stopTimer()
	clock.stopBar()
	focused := st.keyboardFocusedID == clock.id && clock.isFocused()
	curNotice := *clock.noticeSig.Peek()
	clock.active = false
	oldSeq := clock.cardSeq
	clock.clearCardHandles()
	clock.clearBarHandles()
	if i := slices.Index(st.clocks, clock); i >= 0 {
		st.clocks = slices.Delete(st.clocks, i, i+1)
		if st.keyboardFocusedID == clock.id {
			st.keyboardFocusedID = ""
		}
		if focused || st.focusNext == clock.id {
			st.focusNext = ""
			if len(st.clocks) > 0 {
				next := st.clocks[min(i, len(st.clocks)-1)]
				st.focusNext = next.id
				st.focusGen = next.gen
			}
		}
	}
	if st.vp != nil {
		st.vp.forgetSeq(clock.nativeID)
		if oldSeq != 0 {
			st.vp.removeCard(oldSeq, clock.evicted)
		}
	}
	if !st.mounted() && !st.hasTimedClock() {
		st.stopUnmountedHiddenWatch()
	}
	if curNotice.OnClose != nil {
		curNotice.OnClose()
	}
	if st.focusNext != "" {
		st.scheduleFocusNext()
	}
	st.syncTimers()
}

func (st *State) nativeToast(clock *notificationClock, n Notice, bind uint64) ui.Toast {
	gen := clock.gen
	return ui.Toast{
		ID:          clock.nativeID,
		Title:       n.Title,
		Description: n.Description,
		Timeout:     -1,
		Action:      n.Action,
		OnAction: func() {
			if bind == clock.nativeBind && gen == clock.gen {
				if fn := clock.noticeSig.Peek().OnAction; fn != nil {
					fn()
				}
			}
		},
		OnClose: func() {
			if clock.nativeBind != bind {
				return
			}
			st.finishCloseClock(clock)
		},
	}
}

func defaultDuration(n Notice) time.Duration {
	if n.Duration != 0 {
		return n.Duration
	}
	if n.Action != "" {
		return 8 * time.Second
	}
	return 4500 * time.Millisecond
}

// Show opens or replaces a notice. At most three are retained; opening a fourth
// dismisses the oldest. The returned ID can be used to update or close it.
// Labels and callbacks belong to the host; this method performs no host I/O.
func (st *State) Show(n Notice) string {
	if st == nil {
		return ""
	}
	c := st.context()
	life := defaultDuration(n)
	now := c.Now()

	if n.ID != "" {
		if existing := st.clockByID(n.ID); existing != nil {
			prevNotice := clockNoticePeek(existing)
			hadActionFocus := st.keyboardFocusedID == existing.id && existing.isActionFocused()
			existing.stopTimer()
			existing.gen++
			if st.focusNext == existing.id {
				st.focusGen = existing.gen
				st.scheduleFocusNext()
			}
			existing.life = life
			existing.left = life
			existing.at = now
			existing.stopBar()
			existing.nativeDirty = false
			existing.paused = !st.mounted() && c.WindowHidden().Peek()
			cp := n
			existing.noticeSig.Set(&cp)
			if hadActionFocus && n.Action == "" {
				existing.actionFocused = false
				if existing.closeEl.Valid() {
					existing.closeEl.Focus()
				} else {
					st.focusNext = existing.id
					st.focusGen = existing.gen
					st.scheduleFocusNext()
				}
			}
			if st.retiring {
				st.detachNative(c, existing)
			} else if existing.nativeBind == 0 {
				// Deferred notice stays detached until this state mounts its viewport.
			} else if !st.mounted() {
				// Before a custom Viewport binds this State, keep
				// MyGo's native toast entry synchronized so default cards show
				// the updated text and invoke the latest action/close callbacks.
				st.attachNative(c, existing, n)
			} else {
				// Replacing the native entry remounts its row. Defer that until
				// handoff so a live action keeps its focus and animation.
				existing.nativeDirty = true
				if st.vp.shrinking != nil {
					st.vp.shrinking.Set(false)
				}
				st.vp.announceInPlaceUpdate(c, existing, prevNotice, n)
			}
			st.syncUnmountedHiddenWatch(c)
			st.syncTimers()
			existing.repaintBar()
			return existing.id
		}
	}

	if n.ID == "" {
		st.ensurePrefix()
		for {
			st.nextID++
			n.ID = fmt.Sprintf("mila-notice-%d-%d", st.idPrefix, st.nextID)
			if st.clockByID(n.ID) == nil {
				break
			}
		}
	}

	cp := n
	clock := &notificationClock{
		id:        n.ID,
		gen:       1,
		noticeSig: ui.NewSignal(&cp).OwnedWrite(),
		life:      life,
		left:      life,
		at:        now,
		active:    true,
		paused:    !st.mounted() && c.WindowHidden().Peek(),
	}
	st.clocks = append(st.clocks, clock)

	if len(st.clocks) > notificationLimit {
		// Native insertion may unmount the displaced row synchronously.
		st.clocks[0].evicted = true
	}
	if !st.retiring {
		st.attachNative(c, clock, n)
	}

	if len(st.clocks) > notificationLimit {
		oldest := st.clocks[0]
		if oldest.active {
			oldest.stopTimer()
			st.closeClock(c, oldest)
		}
	}

	st.syncUnmountedHiddenWatch(c)
	st.syncTimers()
	return clock.id
}

// Dismiss closes the active notice with id. Empty and unknown IDs have no effect.
func (st *State) Dismiss(id string) {
	if st == nil || id == "" {
		return
	}
	clock := st.clockByID(id)
	if clock == nil {
		return
	}
	clock.stopTimer()
	st.closeClock(st.context(), clock)
}

type snapEntry struct {
	clock *notificationClock
	gen   uint64
}

// DismissAll closes the original active notices. Notices opened or replaced
// by dismissal callbacks remain active.
func (st *State) DismissAll() {
	if st == nil || len(st.clocks) == 0 {
		return
	}
	snap := make([]snapEntry, len(st.clocks))
	for i, cl := range st.clocks {
		snap[i] = snapEntry{clock: cl, gen: cl.gen}
	}
	st.closeSnapshot(st.context(), snap)
}

func (st *State) closeSnapshot(c *ui.Context, snap []snapEntry) {
	for _, entry := range snap {
		if entry.clock.active && entry.clock.gen == entry.gen {
			entry.clock.stopTimer()
			st.closeClock(c, entry.clock)
		}
	}
}

func (st *State) hasFocus() bool {
	if st == nil {
		return false
	}
	if st.focusNext != "" {
		return true
	}
	for _, cl := range st.clocks {
		if cl.active && cl.isFocused() {
			return true
		}
	}
	return false
}

func (st *State) scheduleFocusNext() {
	c := st.currentContext()
	if st == nil || c == nil || st.focusNext == "" {
		return
	}
	if st.vp != nil {
		st.vp.bumpFocusPending()
	}
	vp, id, gen := st.vp, st.focusNext, st.focusGen
	c.Post(func() {
		if st.vp == vp && st.focusNext == id && st.focusGen == gen {
			st.applyFocusNext()
		}
	})
}

func (st *State) applyFocusNext() {
	if st == nil || st.focusNext == "" {
		return
	}
	if !st.mounted() {
		st.focusNext = ""
		st.keyboardFocusedID = ""
		if st.vp != nil {
			st.vp.bumpFocusPending()
		}
		return
	}
	id := st.focusNext
	target := st.clockByID(id)
	// Native toasts share the three visible slots. A handoff to a card
	// outside that window must not keep the visible stack paused.
	hostFocused := !st.vp.hasViewportFocus() && (st.vp.c.FocusInOverlay() || ui.Untrack(st.vp.c.Root().FocusWithin))
	if hostFocused || target == nil || target.gen != st.focusGen || !st.vp.isCardMounted(target.nativeID) {
		st.focusNext = ""
		st.keyboardFocusedID = ""
		st.vp.bumpFocusPending()
		st.syncTimers()
		return
	}
	st.focusNext = ""
	st.keyboardFocusedID = target.id
	st.vp.bumpFocusPending()
	notice := clockNoticePeek(target)
	if notice.Action != "" && target.actionEl.Valid() {
		target.actionEl.Focus()
	} else if target.closeEl.Valid() {
		target.closeEl.Focus()
	}
	st.syncTimers()
}

func (st *State) detachTimers() {
	if st == nil {
		return
	}
	st.keyboardFocusedID = ""
	st.focusNext = ""
	for _, cl := range st.clocks {
		cl.stopTimer()
		cl.stopBar()
		cl.clearCardHandles()
		cl.clearBarHandles()
	}
	c := st.currentContext()
	if c == nil {
		return
	}
	st.accountUnmounted(c.Now(), c.WindowHidden().Peek())
	st.syncUnmountedHiddenWatch(c)
}

// While detached, charge only visible time. Expiry waits for the next mount.
func (st *State) accountUnmounted(now time.Time, hidden bool) {
	for _, cl := range st.clocks {
		if cl.life > 0 {
			cl.advance(now)
			cl.paused = hidden
		}
	}
}

func (cl *notificationClock) advance(now time.Time) {
	if !cl.paused {
		cl.left = max(0, cl.left-max(time.Duration(0), now.Sub(cl.at)))
	}
	cl.at = now
}

func clockNoticePeek(cl *notificationClock) Notice {
	if cl == nil || cl.noticeSig == nil {
		return Notice{}
	}
	if n := cl.noticeSig.Peek(); n != nil {
		return *n
	}
	return Notice{}
}

func (st *State) syncTimers() {
	c := st.currentContext()
	if st == nil || c == nil {
		return
	}
	vp := st.vp
	if !st.mounted() {
		// No mounted viewport owns timers right now.
		for _, cl := range st.clocks {
			cl.stopTimer()
		}
		return
	}

	now := c.Now()
	hidden := vp.availability.Peek().Hidden
	hover := vp.hoveredSig.Peek()
	vpFocus := vp.hasViewportFocus()
	focused := vpFocus || st.hasFocus()
	if !focused && st.focusNext == "" {
		st.keyboardFocusedID = ""
	}

	var expired []snapEntry
	for _, cl := range st.clocks {
		if !cl.active || cl.life < 0 {
			cl.stopTimer()
			continue
		}
		notice := clockNoticePeek(cl)
		wantPaused := hidden || focused || (hover && !notice.NoPauseOnHover)

		cl.advance(now)
		wasPaused := cl.paused
		cl.paused = wantPaused

		if cl.left <= 0 {
			cl.stopTimer()
			cl.stopBar()
			expired = append(expired, snapEntry{cl, cl.gen})
			continue
		}

		if wantPaused {
			cl.stopTimer()
			cl.stopBar()
			if !wasPaused {
				cl.repaintBar()
			}
			continue
		}

		// Running: ensure a single cancelable timer is scheduled.
		if cl.cancelTimer == nil {
			targetClock := cl
			targetGen := cl.gen
			cl.timerSeq++
			targetSeq := cl.timerSeq
			cl.cancelTimer = c.After(cl.left, func() {
				if !targetClock.active || targetClock.gen != targetGen || targetClock.timerSeq != targetSeq || targetClock.paused {
					return
				}
				targetClock.cancelTimer = nil
				targetClock.left = 0
				targetClock.stopBar()
				st.closeClock(c, targetClock)
			})
		}
		if wasPaused {
			cl.repaintBar()
		}
	}

	st.closeSnapshot(c, expired)
}
