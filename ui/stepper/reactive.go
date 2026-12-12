package stepper

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// stepKey uniquely identifies one rendered row by its original ID and
// occurrence ordinal without concatenating sentinel strings that could collide
// with caller-provided IDs.
type stepKey struct {
	id  string
	occ int
}

type stepEntry struct {
	item  StepItem
	index int
	total int
}

type stepSnapshot struct {
	items []StepItem
	keys  []stepKey
	byKey map[stepKey]stepEntry
}

func buildStepSnapshot(raw []StepItem) stepSnapshot {
	items := slices.Clone(raw)
	n := len(items)
	if n == 0 {
		return stepSnapshot{}
	}
	keys := make([]stepKey, n)
	byKey := make(map[stepKey]stepEntry, n)
	counts := make(map[string]int, n)
	for i, it := range items {
		occ := counts[it.ID]
		counts[it.ID] = occ + 1
		key := stepKey{id: it.ID, occ: occ}
		keys[i] = key
		byKey[key] = stepEntry{item: it, index: i, total: n}
	}
	return stepSnapshot{items: items, keys: keys, byKey: byKey}
}

func stepSnapshotsEqual(a, b stepSnapshot) bool {
	return slices.Equal(a.items, b.items)
}

// pressReleaseGuard defends step buttons against zero-frame ancestor disable
// between press and release, transient disable/re-enable cycles, secondary or
// middle-button capture transfer onto an unpressed sibling, and focus loss
// without attaching Element.OnPointer (preserving native touch panning inside
// horizontal scroll containers).
type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *paintutil.HostProbe
	alive        bool
	primaryDown  bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	fromPointer  bool
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedEdges uint64
	pressedOwner any
	readOwner    func() any
	isDisabled   func() bool
}

func (g *pressReleaseGuard) blockNextClick() {
	g.blocked = true
	g.c.Post(func() {
		if g.alive {
			g.blocked = false
		}
	})
}

func attachPressReleaseGuardNoPointer(btn ui.Element, probe *paintutil.HostProbe, isDisabled func() bool, readOwner func() any) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		isDisabled: isDisabled,
		readOwner:  readOwner,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.primaryDown = true
				g.fromPointer = true
				g.observedUp = false
				g.blocked = false
				if g.readOwner != nil {
					g.pressedOwner = g.readOwner()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.fromPointer = false
				g.observedUp = false
				g.hadFocus = false
				g.pressedOwner = nil
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if !ev.Canceled {
				if !g.primaryDown {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		}
	})

	btn.OnPress(func(down bool) {
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			if g.readOwner != nil {
				g.pressedOwner = g.readOwner()
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
		ownerOK := g.readOwner == nil || g.pressedOwner == g.readOwner()
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || !ownerOK || disNow {
			g.blockNextClick()
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.hadFocus = false
		g.pressedOwner = nil
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		g.fromPointer = false
		g.pressedOwner = nil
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
