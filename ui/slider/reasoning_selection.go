package slider

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func reasoningLevelSignature(levels []ReasoningLevel) string {
	var buf [128]byte
	return string(slidercore.AppendReasoningSignature(buf[:0], len(levels), func(i int) string { return levels[i].ID }))
}

func findReasoningIndex(levels []ReasoningLevel, selected string) int {
	return slidercore.FindReasoningIndex(len(levels), func(i int) string { return levels[i].ID }, selected)
}

type reasoningTrackHooks struct {
	transitions  []*ui.Animated
	onDragChange func(dragging bool, localX float32, width float32)
	onHoverMove  func(over bool, x, y float32)
}

// mountReasoningTrack builds the focusable RoleSlider track shared by
// ReasoningSlider and BasicReasoningSlider. It handles inset hit testing via
// WindowToLocal, RTL mirroring, stale/single-stop activation, level-signature
// drag retirement, sibling capture loss, and caller-owned Disabled preservation.
func mountReasoningTrack(
	c *ui.Context,
	readSelSig func() *ui.Signal[string],
	selSigDyn bool,
	selFallback *ui.Signal[string],
	readLevels func() []ReasoningLevel,
	levelsDyn bool,
	label string,
	labelFn func() string,
	disabledStatic bool,
	disabledFn func() bool,
	readDis func() bool,
	inset float32,
	onChange func(string),
	hooks reasoningTrackHooks,
) (track ui.Element, probe *paintutil.HostProbe, rtlReader ui.Reader[bool], draggingSig *ui.Signal[bool], selectID func(string)) {
	draggingSig = ui.NewSignal(false).OwnedWrite()

	// Interactive when not disabled AND either multi-stop or currently unselected
	// (so clicking/keying a stale single-stop slider activates its stop).
	// Read the selection signal unconditionally when reactive so constant-closure
	// DisabledFunc/levels sources never register a dependency-free effect.
	isUninteractive := func() bool {
		sel := readSelSig().Get()
		if readDis() {
			return true
		}
		levels := readLevels()
		if len(levels) == 0 {
			return true
		}
		if len(levels) > 1 {
			return false
		}
		return findReasoningIndex(levels, sel) >= 0
	}

	// Keep component-managed Disabled (including dynamic single-stop
	// uninteractive state) on an enclosing wrapper so reactive Disabled updates
	// never clear caller-chained track.Disabled(true).
	trackHost := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
	initLevels := readers.UntrackValue(readLevels)
	if levelsDyn || disabledFn != nil || len(initLevels) == 1 {
		trackHost.Disabled(ui.NewMemo(isUninteractive))
	} else if disabledStatic || len(initLevels) == 0 {
		trackHost.Disabled(true)
	}

	trackHost.Children(func() {
		track = ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			FocusRing(false).
			DimDisabled(false)
	})

	bindLabel(track, label, labelFn)

	var (
		activeDrag    bool
		dragOwner     *ui.Signal[string]
		dragLevelSig  string
		lastOwner     = ui.Untrack(readSelSig)
		lastLevelSig  = reasoningLevelSignature(initLevels)
		hasLastOwnSel bool
		lastOwnSel    string
		seenInView    bool
		hovered       bool
	)

	probe = paintutil.NewHostProbe(false, readDis, nil)
	probe.Attach(track)
	rtlReader = mount.WatchRTL(c, track, func(bool) {
		track.Repaint()
	})
	inView := track.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()

	track.Style(
		s.Width(s.Fill),
		s.MinWidth(2*inset+16),
		s.Height(ReasoningBarControlHeight),
		s.PaddingX(inset),
		s.Dynamic(func() s.Attr {
			if isUninteractive() || probe.Get() {
				return s.Attr{}
			}
			return s.Cursor(s.CursorPointer)
		}),
	)

	isDisabled := func() bool {
		return ui.Untrack(readDis) || probe.IsDisabledSync()
	}

	isTrackInteractive := func(levels []ReasoningLevel, sel string) bool {
		if isDisabled() || len(levels) == 0 {
			return false
		}
		return len(levels) > 1 || findReasoningIndex(levels, sel) < 0
	}

	retireDrag := func() {
		if activeDrag {
			activeDrag = false
			dragOwner = nil
			dragLevelSig = ""
			draggingSig.Set(false)
			if hooks.onDragChange != nil {
				hooks.onDragChange(false, 0, track.LayoutBounds().W)
			}
		}
	}

	// Ambient animation stops directly in Draw. Only an active drag or a
	// finite transition needs a follow-up after an inherited disable.
	probe.IsOpen = func() bool {
		if activeDrag {
			return true
		}
		for _, a := range hooks.transitions {
			if !ui.Untrack(a.Settled) {
				return true
			}
		}
		return false
	}
	probe.Close = func() {
		retireDrag()
		for _, a := range hooks.transitions {
			if !ui.Untrack(a.Settled) {
				a.Jump(a.Target())
			}
		}
	}

	selectID = func(id string) {
		if isDisabled() {
			return
		}
		sig := ui.Untrack(readSelSig)
		if sig == nil || sig.Peek() == id {
			return
		}
		lastOwnSel = id
		hasLastOwnSel = true
		sig.Set(id)
		track.SetChanged()
		if onChange != nil {
			onChange(id)
		}
	}

	pickIndexAt := func(levels []ReasoningLevel, localX, width float32) int {
		if len(levels) <= 1 {
			return 0
		}
		f := slidercore.RangeRawFraction(localX, width, inset, rtlReader.Peek())
		if f < 0 {
			f = 0
		} else if f > 1 {
			f = 1
		}
		return slidercore.ReasoningClampIndex(float64(f)*float64(len(levels)-1), len(levels))
	}

	track.OnHover(func(in bool) {
		hovered = in
		if hooks.onHoverMove != nil && !in {
			hooks.onHoverMove(false, 0, 0)
		}
	})

	track.OnPointerMove(func(x, y float32) {
		if hooks.onHoverMove != nil && hovered && !isDisabled() {
			hooks.onHoverMove(true, x, y)
		}
	})

	track.OnFocus(func(in bool) {
		if !in && activeDrag {
			retireDrag()
		}
		track.Repaint()
	})

	track.OnPressOutside(func() {
		if activeDrag {
			retireDrag()
		}
	})

	track.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				if activeDrag {
					retireDrag()
				}
				return
			}
			levels := readers.UntrackValue(readLevels)
			sig := ui.Untrack(readSelSig)
			if !isTrackInteractive(levels, sig.Peek()) {
				return
			}
			levelSig := reasoningLevelSignature(levels)
			activeDrag = true
			dragOwner = sig
			dragLevelSig = levelSig
			lastOwnSel = sig.Peek()
			hasLastOwnSel = true
			draggingSig.Set(true)

			lx, _, _ := pointerLocalPos(track, ev)
			w := track.LayoutBounds().W
			if hooks.onDragChange != nil {
				hooks.onDragChange(true, lx, w)
			}
			idx := pickIndexAt(levels, lx, w)
			selectID(levels[idx].ID)
			// OnChange may have mutated the stop catalog or selected signal in place.
			afterLevels := readers.UntrackValue(readLevels)
			if ui.Untrack(readSelSig) != dragOwner || reasoningLevelSignature(afterLevels) != dragLevelSig {
				retireDrag()
			}
		case ui.PointerMove:
			if !activeDrag || ev.Button != 0 {
				return
			}
			if isDisabled() {
				retireDrag()
				return
			}
			levels := readers.UntrackValue(readLevels)
			sig := ui.Untrack(readSelSig)
			if sig != dragOwner || len(levels) == 0 || reasoningLevelSignature(levels) != dragLevelSig {
				retireDrag()
				return
			}
			lx, _, _ := pointerLocalPos(track, ev)
			w := track.LayoutBounds().W
			if hooks.onDragChange != nil {
				hooks.onDragChange(true, lx, w)
			}
			idx := pickIndexAt(levels, lx, w)
			selectID(levels[idx].ID)
			afterLevels := readers.UntrackValue(readLevels)
			if ui.Untrack(readSelSig) != dragOwner || reasoningLevelSignature(afterLevels) != dragLevelSig {
				retireDrag()
			}
		case ui.PointerRelease:
			if !activeDrag || ev.Button != 0 {
				retireDrag()
				return
			}
			if isDisabled() {
				retireDrag()
				return
			}
			levels := readers.UntrackValue(readLevels)
			sig := ui.Untrack(readSelSig)
			if sig == dragOwner && len(levels) > 0 && reasoningLevelSignature(levels) == dragLevelSig {
				lx, _, _ := pointerLocalPos(track, ev)
				w := track.LayoutBounds().W
				idx := pickIndexAt(levels, lx, w)
				selectID(levels[idx].ID)
			}
			retireDrag()
		case ui.PointerCancel:
			retireDrag()
		}
	})

	track.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || isDisabled() {
			return false
		}
		action, ok := sliderKeyAction(ev.Key, rtlReader.Peek())
		if !ok {
			return false
		}
		levels := readers.UntrackValue(readLevels)
		sig := ui.Untrack(readSelSig)
		if !isTrackInteractive(levels, sig.Peek()) {
			return false
		}
		if activeDrag {
			retireDrag()
		}
		curIdx := findReasoningIndex(levels, sig.Peek())
		last := len(levels) - 1
		var targetIdx int
		if curIdx < 0 {
			// Stale or empty selection: Home/step-back activates stop 0,
			// End activates the final stop, forward steps from 0.
			switch action {
			case slidercore.KeyEnd:
				targetIdx = last
			case slidercore.KeyStepForward, slidercore.KeyPageForward:
				targetIdx = min(1, last)
			default:
				targetIdx = 0
			}
		} else {
			switch action {
			case slidercore.KeyStepBack, slidercore.KeyPageBack:
				targetIdx = max(0, curIdx-1)
			case slidercore.KeyStepForward, slidercore.KeyPageForward:
				targetIdx = min(last, curIdx+1)
			case slidercore.KeyHome:
				targetIdx = 0
			case slidercore.KeyEnd:
				targetIdx = last
			}
		}
		selectID(levels[targetIdx].ID)
		return true
	})

	// Watch selection and level changes for accessibility range/step and drag retirement.
	type trackAccessSnap struct {
		sig      *ui.Signal[string]
		selected string
		levelSig string
		count    int
		index    int
	}
	readers.WatchFunc(func() trackAccessSnap {
		sig := readSelSig()
		sel := sig.Get()
		levels := readLevels()
		return trackAccessSnap{
			sig:      sig,
			selected: sel,
			levelSig: reasoningLevelSignature(levels),
			count:    len(levels),
			index:    findReasoningIndex(levels, sel),
		}
	}, func(next, _ trackAccessSnap) {
		ownerChanged := selSigDyn && next.sig != lastOwner
		levelsChanged := next.levelSig != lastLevelSig
		if ownerChanged {
			lastOwner = next.sig
			lastLevelSig = next.levelSig
			hasLastOwnSel = false
			if next.sig == selFallback && selFallback.Peek() != "" {
				selFallback.Set("")
				next.selected = ""
				next.index = findReasoningIndex(readers.UntrackValue(readLevels), "")
			}
			retireDrag()
		} else if levelsChanged {
			lastLevelSig = next.levelSig
			retireDrag()
		} else if activeDrag && hasLastOwnSel && next.selected != lastOwnSel {
			retireDrag()
		}
		lastOwnSel = next.selected
		hasLastOwnSel = true
		if next.count > 0 {
			hi := float64(max(1, next.count-1))
			now := float64(max(0, next.index))
			track.Range(0, hi, now)
			track.Step(1)
		}
		track.Repaint()
	}, func(a, b trackAccessSnap) bool {
		return a == b
	})

	// Watch interruptions (disable, hidden, offscreen) to retire active drag.
	readers.WatchSnapshot(func() [3]bool {
		dis := readDis() || probe.Get()
		iv := inView.Get()
		wh := winHidden.Get()
		return [3]bool{dis, iv, wh}
	}, func(st, _ [3]bool) {
		dis, iv, wh := st[0], st[1], st[2]
		if iv {
			seenInView = true
		}
		if dis || wh || (seenInView && !iv) {
			retireDrag()
		}
		if iv && !wh {
			track.Repaint()
		}
	})

	return track, probe, rtlReader, draggingSig, selectID
}
