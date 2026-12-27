package modelpicker

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/sliderface"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func reasoningLevels(source readers.List[Level]) func() []Level {
	id := func(l *Level) string { return l.ID }
	if source.Live == nil {
		return readers.Fixed(uniqueItems(source.Static, false, id))
	}
	return readers.MemoFunc(func() []Level { return slices.Clone(uniqueItems(source.Live(), false, id)) }, slices.Equal).Get
}

func reasoningLevelSignature(levels []Level) string {
	var buf [128]byte
	return string(slidercore.AppendReasoningSignature(buf[:0], len(levels), func(i int) string { return levels[i].ID }))
}

func findReasoningIndex(levels []Level, selected string) int {
	return slidercore.FindReasoningIndex(len(levels), func(i int) string { return levels[i].ID }, selected)
}

type reasoningTrackHooks struct {
	transitions  []*ui.Animated
	onDragChange func(dragging bool, localX float32, width float32)
	onHoverMove  func(over bool, x, y float32)
}

// mountReasoningTrack builds the focusable RoleSlider track shared by
// ReasoningSlider and BasicSlider. It handles inset hit testing via
// paintutil.PointerLocal, RTL mirroring, stale/single-stop activation,
// level-signature drag retirement, and caller-owned Disabled preservation.
func mountReasoningTrack(
	c *ui.Context,
	selSig *ui.Signal[string],
	readLevels func() []Level,
	levelsDyn bool,
	label prop.Text,
	inset float32,
	onChange func(string),
	hooks reasoningTrackHooks,
) (
	track ui.Element,
	baseTokens ui.Reader[*theme.Tokens],
	tokens ui.Reader[*theme.Tokens],
	disReader ui.Reader[bool],
	availability *overlay.AvailabilityGate,
	isDisabled func() bool,
	rtlReader ui.Reader[bool],
	draggingSig *ui.Signal[bool],
	selectID func(string),
) {
	draggingSig = ui.NewSignal(false).OwnedWrite()
	var initLevels []Level
	readers.Untrack(func() { initLevels = readLevels() })

	// Structural single-stop / empty-stop locking lives on an enclosing wrapper
	// only when needed so reactive stop updates never overwrite caller-chained
	// track.Disabled(...).
	newTrack := func() ui.Element {
		return ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Orientation(ui.Horizontal).
			FocusRing(false).
			DimDisabled(false)
	}
	if levelsDyn || len(initLevels) <= 1 {
		isSingleLocked := func() bool {
			sel := selSig.Get()
			levels := readLevels()
			if len(levels) == 0 {
				return true
			}
			if len(levels) > 1 {
				return false
			}
			return findReasoningIndex(levels, sel) >= 0
		}
		trackHost := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false)
		trackHost.Disabled(ui.NewMemo(isSingleLocked).Get)
		trackHost.Children(func() {
			track = newTrack()
		})
	} else {
		track = newTrack()
	}

	sliderface.BindPropLabel(track, label)

	signature := ui.NewMemo(func() string { return reasoningLevelSignature(readLevels()) })
	var (
		activeDrag    bool
		dragLevelSig  string
		lastLevelSig  = signature.Peek()
		hasLastOwnSel bool
		lastOwnSel    string
		hovered       bool
	)

	baseTokens = theme.TokensOf()
	tokens = paintutil.ObserveTheme(track)
	disReader, isDisabled = sliderface.ObserveControlDisabled(track)
	availability = overlay.TrackAvailability(track, disReader, nil)

	track.Style(
		s.Width(s.Fill),
		s.MinWidth(2*inset+16),
		s.Height(BarControlHeight),
		s.PaddingX(inset),
		s.Cursor(s.CursorPointer),
		s.Disabled(s.Cursor(s.CursorDefault)),
	)

	isTrackInteractive := func(levels []Level, sel string) bool {
		if isDisabled() || len(levels) == 0 {
			return false
		}
		return len(levels) > 1 || findReasoningIndex(levels, sel) < 0
	}

	retireDrag := func() {
		if activeDrag {
			activeDrag = false
			dragLevelSig = ""
			draggingSig.Set(false)
			if hooks.onDragChange != nil {
				hooks.onDragChange(false, 0, track.LayoutBounds().W)
			}
		}
	}

	rtlReader = mount.WatchRTL(c, track, func(bool) {
		retireDrag()
		track.Repaint()
	})
	selectID = func(id string) {
		if isDisabled() {
			return
		}
		if selSig.Peek() == id {
			return
		}
		lastOwnSel = id
		hasLastOwnSel = true
		selSig.Set(id)
		track.SetChanged()
		if onChange != nil {
			onChange(id)
			if selSig.Peek() != id {
				retireDrag()
			}
		}
	}

	pickIndexAt := func(levels []Level, localX, width float32) int {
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
			if !isTrackInteractive(levels, selSig.Peek()) {
				return
			}
			activeDrag = true
			dragLevelSig = signature.Peek()
			lastOwnSel = selSig.Peek()
			hasLastOwnSel = true
			draggingSig.Set(true)

			lx, _, _ := sliderface.PointerLocal(track, ev)
			w := track.LayoutBounds().W
			if hooks.onDragChange != nil {
				hooks.onDragChange(true, lx, w)
			}
			idx := pickIndexAt(levels, lx, w)
			selectID(levels[idx].ID)
			// OnChange may have mutated the stop catalog in place.
			if signature.Peek() != dragLevelSig {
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
			if len(levels) == 0 || signature.Peek() != dragLevelSig {
				retireDrag()
				return
			}
			lx, _, _ := sliderface.PointerLocal(track, ev)
			w := track.LayoutBounds().W
			if hooks.onDragChange != nil {
				hooks.onDragChange(true, lx, w)
			}
			idx := pickIndexAt(levels, lx, w)
			selectID(levels[idx].ID)
			if signature.Peek() != dragLevelSig {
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
			if len(levels) > 0 && signature.Peek() == dragLevelSig {
				lx, _, _ := sliderface.PointerLocal(track, ev)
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
		action, ok := sliderface.KeyAction(ev.Key, rtlReader.Peek())
		if !ok {
			return false
		}
		levels := readers.UntrackValue(readLevels)
		if !isTrackInteractive(levels, selSig.Peek()) {
			return false
		}
		if activeDrag {
			retireDrag()
		}
		curIdx := findReasoningIndex(levels, selSig.Peek())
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
	var (
		curSel      string
		curLevelSig string
		curCount    int
		curIndex    int
		curValue    string
	)
	readers.WatchFunc(func() uint64 {
		sel := selSig.Get()
		levels := readLevels()
		curSel = sel
		curLevelSig = signature.Get()
		curCount = len(levels)
		curIndex = findReasoningIndex(levels, sel)
		curValue = "—"
		if curIndex >= 0 {
			level := levels[curIndex]
			curValue = slidercore.ReasoningStopFullText(level.Label, level.ShortLabel)
			if curValue == "" {
				curValue = level.ID
			}
		}
		return 0
	}, func(_, _ uint64) {
		if curLevelSig != lastLevelSig {
			lastLevelSig = curLevelSig
			retireDrag()
		} else if activeDrag && hasLastOwnSel && curSel != lastOwnSel {
			retireDrag()
		}
		lastOwnSel = curSel
		hasLastOwnSel = true
		if curCount > 0 {
			hi := float64(max(1, curCount-1))
			now := float64(max(0, curIndex))
			track.Range(0, hi, now).Value(curValue)
			track.Step(1)
		}
		track.Repaint()
	}, nil)

	// Watch interruptions (disable, hidden, offscreen) to retire active drag
	// and settle finite transitions immediately.
	interruptInit := false
	readers.WatchInt(func() int {
		bits := 0
		if disReader.Get() {
			bits |= 1
		}
		a := availability.Get()
		if a.InView {
			bits |= 2
		}
		if a.Hidden {
			bits |= 4
		}
		return bits
	}, func(bits, prev int) {
		dis, iv, wh := bits&1 != 0, bits&2 != 0, bits&4 != 0
		if dis || wh || !iv {
			retireDrag()
			if dis {
				for _, a := range hooks.transitions {
					if !ui.Untrack(a.Settled) {
						a.Jump(a.Target())
					}
				}
			}
		}
		// MyGo already repaints track synchronously when effective Disabled changes;
		// only force an extra repaint when visibility (inView/winHidden) changed.
		if interruptInit && (bits&^1) != (prev&^1) && iv && !wh {
			track.Repaint()
		}
		interruptInit = true
	})

	return track, baseTokens, tokens, disReader, availability, isDisabled, rtlReader, draggingSig, selectID
}
