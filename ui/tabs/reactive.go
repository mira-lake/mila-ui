package tabs

import (
	"runtime"
	"slices"
	"strconv"
	"unsafe"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

func closureInstanceID(fn func()) uintptr {
	if fn == nil {
		return 0
	}
	return *(*uintptr)(unsafe.Pointer(&fn))
}

type funcSlot struct {
	fn  func()
	gen uint64
}

func funcOpt(static func(), fn func() func()) (read func() funcSlot, dyn bool) {
	if fn != nil {
		var prevFn func()
		var gen uint64
		hasPrev := false
		m := ui.NewMemoFunc(func() funcSlot {
			f := fn()
			if !hasPrev || closureInstanceID(f) != closureInstanceID(prevFn) {
				gen++
				hasPrev = true
			}
			runtime.KeepAlive(prevFn)
			prevFn = f
			return funcSlot{fn: f, gen: gen}
		}, func(a, b funcSlot) bool {
			return a.gen == b.gen && (a.fn == nil) == (b.fn == nil)
		})
		// Resolve in option order without retaining the first closure in the strip.
		m.Peek()
		return m.Get, true
	}
	return func() funcSlot { return funcSlot{fn: static, gen: 1} }, false
}

func tabItemsEqual(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID ||
			a[i].Label != b[i].Label ||
			a[i].Subtitle != b[i].Subtitle ||
			a[i].Icon != b[i].Icon ||
			a[i].Disabled != b[i].Disabled ||
			a[i].Closable != b[i].Closable ||
			a[i].Attention != b[i].Attention ||
			(a[i].Content == nil) != (b[i].Content == nil) ||
			closureInstanceID(a[i].Content) != closureInstanceID(b[i].Content) {
			return false
		}
	}
	return true
}

type tabRowRef struct {
	key string
	id  string
}

type tabSnapshot struct {
	list       []Item
	rows       []tabRowRef
	byKey      map[string]int
	byID       map[string]int
	contentVer map[string]uint64
	gen        uint64
}

func newTabSnapshotMemo(readRaw func() []Item) *ui.Memo[tabSnapshot] {
	var gen uint64
	var verSeq uint64
	var prevContent map[string]func()
	var prevVer map[string]uint64
	return ui.NewMemoFunc(func() tabSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			prevContent = nil
			prevVer = nil
			return tabSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		rows := make([]tabRowRef, len(cp))
		byKey := make(map[string]int, len(cp))
		byID := make(map[string]int, len(cp))
		nextContent := make(map[string]func(), len(cp))
		nextVer := make(map[string]uint64, len(cp))
		for i, it := range cp {
			var key string
			if it.ID != "" {
				if _, exists := byID[it.ID]; !exists {
					byID[it.ID] = i
					key = "tab:" + it.ID
				} else {
					key = "tabdup:" + strconv.Itoa(i) + ":" + it.ID
				}
			} else {
				key = "tabempty:" + strconv.Itoa(i)
			}
			rows[i] = tabRowRef{key: key, id: it.ID}
			byKey[key] = i
			nextContent[key] = it.Content
			if it.Content == nil {
				nextVer[key] = 0
			} else if prevFn, ok := prevContent[key]; ok && prevFn != nil && closureInstanceID(it.Content) == closureInstanceID(prevFn) {
				nextVer[key] = prevVer[key]
			} else {
				verSeq++
				nextVer[key] = verSeq
			}
		}
		runtime.KeepAlive(prevContent)
		prevContent = nextContent
		prevVer = nextVer
		return tabSnapshot{
			list:       cp,
			rows:       rows,
			byKey:      byKey,
			byID:       byID,
			contentVer: nextVer,
			gen:        gen,
		}
	}, func(a, b tabSnapshot) bool {
		return tabItemsEqual(a.list, b.list)
	})
}

// pressReleaseGuard defends an internal component-owned action button against
// same-turn ancestor Disabled(true) between press and release, transient
// ancestor disable/re-enable cycles, secondary-button capture transfer onto an
// unpressed sibling button, SelectedID owner swaps while held, and focus loss
// while pressed, without poisoning keyboard, accessibility, or rapid touch
// activations.
type pressReleaseGuard struct {
	c               *ui.Context
	btn             ui.Element
	probe           *paintutil.ControlProbe
	alive           bool
	primaryDown     bool
	pressed         bool
	pressSeq        uint64
	activeTicket    uint64
	fromPointer     bool
	observedUp      bool
	canceled        bool
	hadFocus        bool
	blocked         bool
	pressedEdges    uint64
	readOwnerGen    func() uint64
	pressedOwnerGen uint64
	spaceDown       bool
	spaceOwnerGen   uint64
	isDisabled      func() bool
	onPointerDown   func()
}

func (g *pressReleaseGuard) blockNextClick() {
	g.blocked = true
	g.c.Post(func() {
		if g.alive {
			g.blocked = false
		}
	})
}

// Each element has one capture observer. Dispatch the tab's pointer-down
// action here so both kinds of guard see the same input as the tooltip.
func (g *pressReleaseGuard) observe() {
	btn := g.btn
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if g.onPointerDown != nil {
				g.onPointerDown()
			}
			if ev.Button == 0 {
				g.primaryDown = true
				g.fromPointer = true
				g.observedUp = false
				g.canceled = false
				g.blocked = false
				if g.readOwnerGen != nil {
					g.pressedOwnerGen = g.readOwnerGen()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.fromPointer = false
				g.observedUp = false
				g.canceled = false
				g.hadFocus = false
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if ev.Canceled {
				g.canceled = true
			} else {
				ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
				if !g.primaryDown || !ownerOK {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				g.spaceDown = true
				if g.readOwnerGen != nil {
					g.spaceOwnerGen = g.readOwnerGen()
				}
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && g.spaceDown {
				if g.readOwnerGen != nil && g.spaceOwnerGen != g.readOwnerGen() {
					g.blockNextClick()
				}
				g.spaceDown = false
			}
		}
	})

	if g.readOwnerGen != nil {
		ui.Watch(btn.Focused, func(on, _ bool) {
			if !on {
				g.spaceDown = false
			}
		})
	}
}

func attachPressReleaseGuard(btn ui.Element, probe *paintutil.ControlProbe, isDisabled func() bool) *pressReleaseGuard {
	return attachTabPressReleaseGuard(btn, probe, isDisabled, nil)
}

func attachTabPressReleaseGuard(btn ui.Element, probe *paintutil.ControlProbe, isDisabled func() bool, readOwnerGen func() uint64) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:            c,
		btn:          btn,
		probe:        probe,
		alive:        true,
		readOwnerGen: readOwnerGen,
		isDisabled:   isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	g.observe()

	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				g.pressSeq++
				g.activeTicket = g.pressSeq
				g.primaryDown = true
				g.pressed = true
				g.observedUp = false
				g.hadFocus = ui.Untrack(btn.Focused)
				g.blocked = false
				if g.readOwnerGen != nil {
					g.pressedOwnerGen = g.readOwnerGen()
				}
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
			disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
			if !g.primaryDown || !g.pressed || g.activeTicket == 0 || !g.observedUp || !edgesOK || !focusOK || !ownerOK || disNow {
				g.blockNextClick()
			}
			g.primaryDown = false
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
		case ui.PointerCancel:
			g.primaryDown = false
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
			g.blocked = false
		}
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})

	return g
}

// attachPressReleaseGuardNoPointer protects a clickable element without
// attaching Element.OnPointer, allowing enclosing scroll containers to pan
// natively under touch gestures (both quick swipes and held pans).
func attachPressReleaseGuardNoPointer(
	btn ui.Element,
	probe *paintutil.ControlProbe,
	isDisabled func() bool,
	readOwnerGen func() uint64,
	onPressState func(down, canceled bool),
) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:            c,
		btn:          btn,
		probe:        probe,
		alive:        true,
		readOwnerGen: readOwnerGen,
		isDisabled:   isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	g.observe()

	btn.OnPress(func(down bool) {
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if !g.fromPointer && g.readOwnerGen != nil {
				g.pressedOwnerGen = g.readOwnerGen()
			}
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			if onPressState != nil {
				onPressState(true, false)
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
		disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		canceled := g.canceled
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || !ownerOK || disNow {
			g.blockNextClick()
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.canceled = false
		g.hadFocus = false
		if onPressState != nil {
			onPressState(false, canceled)
		}
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		g.fromPointer = false
		return false
	})

	return g
}

// AllowClick checks whether the current activation can still reach the action.
func (g *pressReleaseGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	if g.blocked {
		g.blocked = false
		return false
	}
	if g.probe != nil && g.probe.IsDisabledSync() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}
