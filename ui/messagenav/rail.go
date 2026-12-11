package messagenav

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	waveFollow  = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .08, Precision: .04}}
	waveRest    = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .04}}
	thickFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .05, Precision: .01}}
	thickRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0, Precision: .01}}
	alphaFollow = ui.Animation{Spring: ui.SpringOptions{Duration: 180 * time.Millisecond, Bounce: 0, Precision: .005}}
	alphaRest   = ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0, Precision: .005}}
	pressAnim   = ui.Animation{Duration: theme.DurationPress, Ease: ui.EaseOut}
	inkAnim     = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut, Oklab: true}
	previewAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: 0, Precision: .1}}

	previewGlideTransition = &ui.Transition{
		Animation: previewAnim,
		Position:  true,
		Size:      true,
		Opacity:   true,
		Pose:      true,
		Flip:      true,
	}
	previewExitAnim = ui.Animation{Duration: overlay.ExitDuration, Ease: ui.EaseIn}
)

const (
	previewOpenDelay  = 70 * time.Millisecond
	previewCloseDelay = overlay.HoverPreviewCloseDelay
	previewWarmWindow = overlay.HoverWarmWindow
	previewExitTime   = overlay.ExitDuration
)

func quietTickColor(tok *theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	}
	return tok.Border.Control
}

type railPalette struct {
	quiet       s.Color
	primary     s.Color
	neighbor    s.Color
	farNeighbor s.Color
	chapter     s.Color
	chapterNear s.Color
	chapterMid  s.Color
	chapterFar  s.Color
	chapterPeak s.Color
	pending     s.Color
}

func makeRailPalette(tok *theme.Tokens) railPalette {
	quietInk := quietTickColor(tok)
	chapterInk := tok.Action.InlineText
	return railPalette{
		quiet:       quietInk,
		primary:     tok.Text.Primary,
		neighbor:    quietInk.Mix(tok.Text.Primary, .36),
		farNeighbor: quietInk.Mix(tok.Text.Primary, .16),
		chapter:     chapterInk,
		chapterNear: quietInk.Mix(chapterInk, .88),
		chapterMid:  quietInk.Mix(chapterInk, .78),
		chapterFar:  quietInk.Mix(chapterInk, .72),
		chapterPeak: tok.Action.InlineHover,
		pending:     tok.Selection.Mark,
	}
}

func (p *railPalette) colors(rest messagenavcore.TickRestTone, peak messagenavcore.TickPeakTone) (restInk, peakInk s.Color) {
	switch rest {
	case messagenavcore.TickTonePrimary:
		restInk = p.primary
	case messagenavcore.TickToneNeighbor:
		restInk = p.neighbor
	case messagenavcore.TickToneFarNeighbor:
		restInk = p.farNeighbor
	case messagenavcore.TickToneChapter:
		restInk = p.chapter
	case messagenavcore.TickToneChapterNear:
		restInk = p.chapterNear
	case messagenavcore.TickToneChapterMid:
		restInk = p.chapterMid
	case messagenavcore.TickToneChapterFar:
		restInk = p.chapterFar
	case messagenavcore.TickTonePending:
		restInk = p.pending
	default:
		restInk = p.quiet
	}
	if peak == messagenavcore.TickPeakChapter {
		peakInk = p.chapterPeak
	} else {
		peakInk = p.primary
	}
	return restInk, peakInk
}

type railRowItem struct {
	entry Entry
}

type railAnchorBand struct {
	top    float32
	height float32
}

type railViewSource struct {
	readView func() entryView
	dynamic  bool
}

// Rail renders a windowed column of quiet turn ticks and longer chapter marks.
// Ticks anchor to the outer (start) edge and taper around the active reading
// position at rest; hover extends nearby ticks inward toward the content without moving their hit
// areas. Native list keys inspect and navigate; Enter repeats a jump.
// Previews contain supplied text. Passing a nil state without StateFunc returns an empty element.
func Rail[V ui.ListValue[Entry]](s *State, entries V, o Options) ui.Element {
	if s == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	readEntries, entriesDyn, _ := listSource[Entry](entries)
	src := railViewSource{
		readView: func() entryView {
			return entryView{entries: readEntries()}
		},
		dynamic: entriesDyn,
	}
	if o.StateFunc != nil {
		stateMemo := ui.NewMemo(o.StateFunc)
		host := ui.Column().Style(sAttrShrinkZero)
		host.Children(func() {
			ui.DynamicOn(stateMemo.Get, func(cur *State) {
				if cur == nil {
					return
				}
				mountRail(cur, src, o, nil, nil)
			})
		})
		return host
	}
	return mountRail(s, src, o, nil, nil)
}

const previewIDPrefix = ":"

func encodePreviewID(id string) string {
	return previewIDPrefix + id
}

func decodePreviewID(tok string) (string, bool) {
	if !strings.HasPrefix(tok, previewIDPrefix) {
		return "", false
	}
	return tok[len(previewIDPrefix):], true
}

func toCorePreviewEntry(e Entry) messagenavcore.Entry {
	ce := toCoreEntry(e)
	ce.ID = encodePreviewID(e.ID)
	return ce
}

var sAttrShrinkZero = s.NoShrink(true)

func mountRail(st *State, src railViewSource, o Options, suppressPreview ui.Reader[bool], dismiss func()) ui.Element {
	c := ui.Current()
	readLabel, _, _ := stringOverride(o.Label, o.LabelFunc)
	readActiveID, activeDyn, _ := stringOverride(o.ActiveID, o.ActiveIDFunc)
	readPendingID, _, _ := stringOverride(o.PendingID, o.PendingIDFunc)
	readHeight, _, _ := float32Override(o.Height, o.HeightFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	reducedDyn := o.ReduceMotionFunc != nil || !o.ReduceMotion
	readOnNavigate := func() func(string) {
		if o.OnNavigateFunc != nil {
			return o.OnNavigateFunc()
		}
		return o.OnNavigate
	}
	readSuppress := func() bool {
		if suppressPreview == nil {
			return false
		}
		return suppressPreview.Get()
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	winSize := c.Size()

	// Snapshot the current entry view (cloning entries to isolate caller in-place edits).
	snapshotView := func(raw entryView) entryView {
		cp := raw
		cp.entries = cloneEntries(raw.entries)
		if raw.indices != nil {
			cp.indices = append([]int(nil), raw.indices...)
		}
		return cp
	}

	viewSnap := snapshotView(ui.Untrack(src.readView))
	buildItems := func(v *entryView) []railRowItem {
		n := v.EntryCount()
		if n == 0 {
			return nil
		}
		out := make([]railRowItem, n)
		for i := range n {
			out[i] = railRowItem{entry: v.entryAt(i)}
		}
		return out
	}
	buildIndexMap := func(v *entryView) map[string]int {
		n := v.EntryCount()
		m := make(map[string]int, n)
		for i := range n {
			m[v.entryAt(i).ID] = i
		}
		return m
	}

	indexMap := buildIndexMap(&viewSnap)
	itemsSig := ui.NewSignalFunc(buildItems(&viewSnap), nil).OwnedWrite()
	dataVer := ui.NewSignal[uint64](0).OwnedWrite()
	focusVer := ui.NewSignal[uint64](0).OwnedWrite()
	activeIdxSig := ui.NewSignal(-1).OwnedWrite()
	cursorIdxSig := ui.NewSignal(-1).OwnedWrite()
	selectedKeySig := ui.NewSignal(entryRowKey{}).OwnedWrite()

	pointerOverSig := ui.NewSignal(false).OwnedWrite()
	pointerListYSig := ui.NewSignal[float32](0).OwnedWrite()
	hoveredRowSig := ui.NewSignal(entryRowKey{}).OwnedWrite()
	kbPreviewSig := ui.NewSignal(false).OwnedWrite()

	previewLogicalOpenSig := ui.NewSignal(false).OwnedWrite()
	previewFadingSig := ui.NewSignal(false).OwnedWrite()
	previewMountedMemo := ui.NewMemo(func() bool {
		return previewLogicalOpenSig.Get() || previewFadingSig.Get()
	})
	previewEntrySig := ui.NewSignal(Entry{}).OwnedWrite()
	previewAnchorSig := ui.NewSignal(railAnchorBand{height: 12}).OwnedWrite()
	previewFade := ui.NewAnimated(1, previewExitAnim)

	scrollState := st.ensureViewport()
	var list *ui.ListElement[railRowItem, entryRowKey]
	var previewCancel func()
	alive := true
	var lastSyncedKey entryRowKey
	var suppressPointerSelect bool

	cancelPreviewTimer := func() {
		if previewCancel != nil {
			previewCancel()
			previewCancel = nil
		}
	}

	dimsMemo := ui.NewMemo(func() [3]float32 {
		coarse := c.Preferences().Pointer == ui.PointerCoarse
		w, pitch, inset := messagenavcore.RailDimensions(coarse)
		return [3]float32{w, pitch, inset}
	})

	root := ui.Column().
		Role(ui.RoleNavigation).
		Label(readLabel).
		Style(
			s.NoShrink(true),
			s.Background(s.Transparent),
			s.Dynamic(func() s.Attr {
				_ = dataVer.Get()
				d := dimsMemo.Get()
				h := messagenavcore.RailHeight(readHeight(), viewSnap.EntryCount(), d[1])
				return s.Of(s.Width(d[0]), s.Height(h))
			}),
		)

	rootInView := root.InView(ui.InViewOptions{})
	canHoverMemo := ui.NewMemo(func() bool {
		return c.Preferences().AnyHover() && !winHidden.Get() && winActive.Get() && rootInView.Get()
	})

	probe := attachDisabledProbe(root, true, nil, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, root)

	isDisabled := func() bool { return probe.Get() }
	isDisabledNow := func() bool { return probe.DisabledNow() }

	lookupRow := func(id string) (int, Entry, bool) {
		idx, ok := indexMap[id]
		if !ok || idx < 0 || idx >= viewSnap.EntryCount() {
			return -1, Entry{}, false
		}
		return idx, viewSnap.entryAt(idx), true
	}

	rowBand := func(id string) (railAnchorBand, bool) {
		idx, _, ok := lookupRow(id)
		if !ok {
			return railAnchorBand{}, false
		}
		d := dimsMemo.Peek()
		pitch := d[1]
		railH := messagenavcore.RailHeight(ui.Untrack(readHeight), viewSnap.EntryCount(), pitch)
		scrollY := ui.Untrack(scrollState.Y)
		top := float32(idx)*pitch - scrollY
		if top+pitch <= 0 || top >= railH {
			return railAnchorBand{}, false
		}
		return railAnchorBand{top: top, height: pitch}, true
	}

	clearPreviewImmediate := func() {
		cancelPreviewTimer()
		st.core.ResetPreview()
		previewLogicalOpenSig.Set(false)
		previewFadingSig.Set(false)
		previewFade.Jump(1)
	}

	var stepPreview func()
	stepPreview = func() {
		if !alive {
			return
		}
		cancelPreviewTimer()
		hidden := winHidden.Peek()
		inactive := !winActive.Peek()
		outOfView := !rootInView.Peek()
		dis := isDisabledNow() || probe.Peek()
		sup := ui.Untrack(readSuppress)
		if hidden || inactive || outOfView || dis {
			clearPreviewImmediate()
			return
		}
		if sup {
			st.core.StepPreview(messagenavcore.PreviewInput{
				Now:      c.Now(),
				Suppress: true,
			})
			previewLogicalOpenSig.Set(false)
			previewFadingSig.Set(false)
			previewFade.Jump(1)
			return
		}

		listFocused := list != nil && list.Valid() && ui.Untrack(list.Focused)
		kbActive := kbPreviewSig.Peek() && listFocused
		var kbEntry Entry
		var kbBand railAnchorBand
		hasKB := false
		if kbActive {
			if sel := selectedKeySig.Peek(); sel.valid {
				if _, e, ok := lookupRow(sel.id); ok {
					if band, vis := rowBand(sel.id); vis {
						kbEntry, kbBand, hasKB = e, band, true
					}
				}
			}
		}

		var hoverEntry Entry
		var hoverBand railAnchorBand
		hasHover := false
		if !kbActive && canHoverMemo.Peek() && pointerOverSig.Peek() {
			if hk := hoveredRowSig.Peek(); hk.valid {
				if _, e, ok := lookupRow(hk.id); ok {
					if band, vis := rowBand(hk.id); vis {
						hoverEntry, hoverBand, hasHover = e, band, true
					}
				}
			}
		}

		var graceEntry Entry
		var graceBand railAnchorBand
		hasGrace := false
		if !kbActive && st.core.PreviewShowing {
			if pid, ok := decodePreviewID(st.core.PreviewEntry.ID); ok {
				if _, e, found := lookupRow(pid); found {
					if band, vis := rowBand(pid); vis {
						graceEntry, graceBand, hasGrace = e, band, true
					}
				}
			}
		}

		var coreKB, coreHover, coreGrace messagenavcore.Entry
		if hasKB {
			coreKB = toCorePreviewEntry(kbEntry)
		}
		if hasHover {
			coreHover = toCorePreviewEntry(hoverEntry)
		}
		if hasGrace {
			coreGrace = toCorePreviewEntry(graceEntry)
		}

		decision := st.core.StepPreview(messagenavcore.PreviewInput{
			Now:            c.Now(),
			OpenDelay:      overlay.HoverDelay(previewOpenDelay, overlay.HoverPreviewFloor),
			CloseDelay:     previewCloseDelay,
			WarmWindow:     previewWarmWindow,
			Suppress:       false,
			KeyboardActive: kbActive,
			HasKB:          hasKB,
			KBEntry:        coreKB,
			HasHover:       hasHover,
			HoverEntry:     coreHover,
			HasGrace:       hasGrace,
			GraceEntry:     coreGrace,
		})
		if decision.Wait > 0 {
			previewCancel = c.After(decision.Wait, func() {
				previewCancel = nil
				if alive {
					stepPreview()
				}
			})
		}
		if decision.Mode != messagenavcore.PreviewNone {
			var band railAnchorBand
			var shown Entry
			switch decision.Mode {
			case messagenavcore.PreviewKeyboard:
				band, shown = kbBand, kbEntry
			case messagenavcore.PreviewHover:
				band, shown = hoverBand, hoverEntry
			case messagenavcore.PreviewGrace:
				band, shown = graceBand, graceEntry
			}
			previewAnchorSig.Set(band)
			previewEntrySig.Set(shown)
			previewFadingSig.Set(false)
			previewFade.Jump(1)
			previewLogicalOpenSig.Set(true)
			return
		}
		wasOpen := previewLogicalOpenSig.Peek()
		previewLogicalOpenSig.Set(false)
		if wasOpen {
			if reduced.Peek() {
				previewFadingSig.Set(false)
				previewFade.Jump(1)
			} else {
				previewFadingSig.Set(true)
				previewFade.Jump(1)
				previewFade.Animate(0, previewExitAnim)
			}
		}
	}

	// Finish fade-out cleanly once previewFade settles at 0.
	ui.Watch(previewFade.Settled, func(settled, _ bool) {
		if alive && settled && previewFadingSig.Peek() && previewFade.Peek() <= 0.01 {
			previewFadingSig.Set(false)
		}
	})

	// Cancel in-flight fade immediately if ReduceMotion turns on.
	if reducedDyn {
		ui.Watch(reduced.Get, func(red, _ bool) {
			if alive && red && previewFadingSig.Peek() {
				previewFadingSig.Set(false)
				previewFade.Jump(1)
			}
		})
	}

	restoreKeyboardFocus := func() {
		if st.core.RestoreKeyboardFocus() {
			focusVer.Set(focusVer.Peek() + 1)
		}
		if list != nil && list.Valid() {
			list.Repaint()
		}
	}

	reconcileInspect := func(applyScroll bool) {
		activeID := ui.Untrack(readActiveID)
		idx, scrollCmd := st.core.Inspect(&viewSnap, activeID)
		activeIdxSig.Set(idx)
		cursorIdxSig.Set(st.core.Cursor)
		var nextKey entryRowKey
		if st.core.Cursor >= 0 && st.core.Cursor < viewSnap.EntryCount() {
			nextKey = makeRowKey(viewSnap.entryAt(st.core.Cursor).ID)
		}
		lastSyncedKey = nextKey
		selectedKeySig.Set(nextKey)
		if applyScroll && list != nil && list.Valid() && idx >= 0 {
			switch scrollCmd {
			case messagenavcore.ScrollCenter:
				list.ScrollTo(idx, s.Center)
			case messagenavcore.ScrollIntoView:
				list.ScrollTo(idx, 0)
			}
		}
	}

	chooseCursor := func() {
		if !alive || isDisabledNow() {
			return
		}
		live := ui.Untrack(src.readView)
		full := entryCatalog(live.entries)
		if navID, ok := st.core.ChooseCursor(&viewSnap, &full, "", false, false, live.excludeReverted); ok {
			cursorIdxSig.Set(st.core.Cursor)
			if fn := ui.Untrack(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	clickEntryID := func(entryID string) {
		if !alive || isDisabledNow() {
			return
		}
		live := ui.Untrack(src.readView)
		full := entryCatalog(live.entries)
		navID, ok := st.core.HandleRailClick(&full, entryID, live.excludeReverted)
		st.core.DismissedHover = encodePreviewID(entryID)
		kbPreviewSig.Set(false)
		focusVer.Set(focusVer.Peek() + 1)
		cursorIdxSig.Set(st.core.Cursor)
		if st.core.Cursor >= 0 && st.core.Cursor < viewSnap.EntryCount() {
			nextKey := makeRowKey(viewSnap.entryAt(st.core.Cursor).ID)
			lastSyncedKey = nextKey
			selectedKeySig.Set(nextKey)
		}
		if list != nil && list.Valid() {
			list.Focus()
			list.Repaint()
		}
		stepPreview()
		if ok {
			if fn := ui.Untrack(readOnNavigate); fn != nil {
				fn(navID)
			}
		}
	}

	// Initial inspect before mounting list so initial selection and scroll are ready.
	reconcileInspect(false)

	root.OnHover(func(in bool) {
		if !in {
			pointerOverSig.Set(false)
			hoveredRowSig.Set(entryRowKey{})
			st.core.SyncHoverPresence(false)
			stepPreview()
		}
	})

	var previewAnchorBox ui.Element

	root.Children(func() {
		// Invisible zero-input anchor positioned at the active/hovered tick band
		// so MyGo's native AttachTo layout computes clamped coordinates before frame 1.
		previewAnchorBox = ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Left(0),
				s.Width(s.Fill),
				s.Dynamic(func() s.Attr {
					band := previewAnchorSig.Get()
					return s.Of(s.Top(band.top), s.Height(band.height))
				}),
			).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true)

		list = ui.List(itemsSig, func(it railRowItem) entryRowKey {
			return makeRowKey(it.entry.ID)
		}, func(it railRowItem, _ ui.ListRow) {
			entryID := it.entry.ID
			readRow := func() (int, Entry, bool) {
				_ = dataVer.Get()
				return lookupRow(entryID)
			}

			pressedSig := ui.NewSignal(false).OwnedWrite()

			b := ui.ButtonBase().
				TabStop(false).
				KeepFocus().
				Label(func() string {
					_, e, _ := readRow()
					return e.Label
				}).
				Description(func() string {
					_, e, _ := readRow()
					return e.Meta + " · " + e.Detail
				}).
				Busy(func() bool {
					pid := readPendingID()
					return pid != "" && entryID == pid
				}).
				Style(
					s.Width(s.Fill),
					s.Dynamic(func() s.Attr {
						return s.Height(dimsMemo.Get()[1])
					}),
				)

			// Bind CurrentLocation reactively when ActiveIDFunc is supplied;
			// otherwise apply statically to avoid static-effect watches.
			if activeDyn {
				ui.Watch(func() bool {
					aid := readActiveID()
					return aid != "" && entryID == aid
				}, func(cur, _ bool) {
					if !b.Valid() {
						return
					}
					if cur {
						b.Current(ui.CurrentLocation)
					} else {
						b.Current(ui.CurrentNone)
					}
				})
			} else if aid := ui.Untrack(readActiveID); aid != "" && entryID == aid {
				b.Current(ui.CurrentLocation)
			}

			rowBlocked := attachSelfReleaseGuard(b, probe)
			b.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerMove:
					if !canHoverMemo.Peek() || isDisabledNow() || probe.Peek() {
						return
					}
					idx, _, ok := lookupRow(entryID)
					if !ok {
						return
					}
					pitch := dimsMemo.Peek()[1]
					scrollY := ui.Untrack(scrollState.Y)
					listY := float32(idx)*pitch - scrollY + ev.Y
					pointerOverSig.Set(true)
					pointerListYSig.Set(listY)
					hk := makeRowKey(entryID)
					prevHK := hoveredRowSig.Peek()
					hoveredRowSig.Set(hk)
					st.core.NoteHoveredID(encodePreviewID(entryID))
					if prevHK != hk || !previewLogicalOpenSig.Peek() {
						stepPreview()
					}
				case ui.PointerPress:
					if ev.Button == 0 {
						suppressPointerSelect = true
						pressedSig.Set(true)
					} else {
						pressedSig.Set(false)
					}
				case ui.PointerRelease, ui.PointerCancel:
					if ev.Kind == ui.PointerCancel || ev.Button == 0 {
						suppressPointerSelect = false
					}
					pressedSig.Set(false)
				}
			})
			b.OnHover(func(in bool) {
				if in {
					if !canHoverMemo.Peek() || isDisabledNow() || probe.Peek() {
						return
					}
					idx, _, ok := lookupRow(entryID)
					if !ok {
						return
					}
					pitch := dimsMemo.Peek()[1]
					scrollY := ui.Untrack(scrollState.Y)
					if !pointerOverSig.Peek() {
						pointerListYSig.Set(float32(idx)*pitch - scrollY + pitch/2)
					}
					pointerOverSig.Set(true)
					hk := makeRowKey(entryID)
					hoveredRowSig.Set(hk)
					st.core.NoteHoveredID(encodePreviewID(entryID))
					stepPreview()
				} else if hoveredRowSig.Peek() == makeRowKey(entryID) {
					hoveredRowSig.Set(entryRowKey{})
					stepPreview()
				}
			})
			b.OnClick(func() {
				if rowBlocked() || isDisabledNow() {
					return
				}
				clickEntryID(entryID)
			})

			// Per-tick pure-paint wave animations (Made == 0, Measured == 0).
			computeRowMetrics := func() (messagenavcore.TickMetrics, s.Color, s.Color) {
				idx, e, ok := readRow()
				if !ok {
					idx = -1
				}
				aid := readActiveID()
				pid := readPendingID()
				cur := aid != "" && entryID == aid
				pend := pid != "" && entryID == pid
				aIdx := activeIdxSig.Get()
				cIdx := cursorIdxSig.Get()
				d := dimsMemo.Get()
				pitch := d[1]
				over := canHoverMemo.Get() && !isDisabled() && pointerOverSig.Get()
				kb := kbPreviewSig.Get() && list != nil && list.Valid() && list.Focused()
				red := reduced.Get()
				var ptrY float32
				if over && idx >= 0 {
					ptrY = pointerListYSig.Get() - (float32(idx)*pitch - scrollState.Y())
				}
				m := messagenavcore.ComputeTickMetrics(
					idx, aIdx, cIdx,
					messagenavcore.Kind(e.Kind),
					cur, pend, over, kb, red,
					ptrY, pitch,
				)
				tok := tokens.Get()
				pal := makeRailPalette(tok)
				restInk, peakInk := pal.colors(m.RestTone, m.PeakTone)
				return m, restInk, peakInk
			}

			type initMetrics struct {
				m    messagenavcore.TickMetrics
				rest s.Color
			}
			initRow := ui.Untrack(func() initMetrics {
				m, rest, _ := computeRowMetrics()
				return initMetrics{m: m, rest: rest}
			})
			initM, initRest := initRow.m, initRow.rest
			waveW := ui.NewAnimated(initM.BaseW, waveRest)
			waveH := ui.NewAnimated(initM.BaseH, thickRest)
			waveA := ui.NewAnimated(initM.Glow, alphaRest)
			waveHue := ui.NewAnimatedColor(initRest, inkAnim)

			lastMetrics := initM
			rowAlive := true
			ui.OnCleanup(func() { rowAlive = false })

			type tickDrive struct {
				m       messagenavcore.TickMetrics
				restInk s.Color
				pressed bool
				reduced bool
				paused  bool
			}
			firstDrive := true
			ui.Watch(func() tickDrive {
				m, restInk, _ := computeRowMetrics()
				paused := winHidden.Get() || !winActive.Get() || !rootInView.Get() || isDisabled()
				return tickDrive{
					m:       m,
					restInk: restInk,
					pressed: pressedSig.Get(),
					reduced: reduced.Get(),
					paused:  paused,
				}
			}, func(next, _ tickDrive) {
				if !rowAlive {
					return
				}
				lastMetrics = next.m
				if firstDrive {
					firstDrive = false
					waveW.Jump(next.m.BaseW)
					waveH.Jump(next.m.BaseH)
					waveA.Jump(next.m.Glow)
					waveHue.Jump(next.restInk)
					return
				}
				if next.reduced || next.paused {
					waveW.Jump(next.m.BaseW)
					waveH.Jump(next.m.BaseH)
					waveA.Jump(next.m.Glow)
					waveHue.Jump(next.restInk)
					b.Repaint()
					return
				}
				wAnim, hAnim, aAnim := waveRest, thickRest, alphaRest
				if next.m.ActiveWave {
					wAnim, hAnim, aAnim = waveFollow, thickFollow, alphaFollow
				}
				targetW := next.m.TargetW
				if next.pressed {
					targetW *= .92
					wAnim = pressAnim
				}
				waveW.Animate(targetW, wAnim)
				waveH.Animate(next.m.TargetH, hAnim)
				waveA.Animate(next.m.Glow, aAnim)
				waveHue.Animate(next.restInk, inkAnim)
			})

			// Repaint the tick row whenever its pure-paint animation tracks or direction change.
			type tickPaintKey struct {
				w   uint32
				h   uint32
				a   uint32
				col s.Color
				rtl bool
			}
			firstPaint := true
			ui.Watch(func() tickPaintKey {
				return tickPaintKey{
					w:   math.Float32bits(waveW.Get()),
					h:   math.Float32bits(waveH.Get()),
					a:   math.Float32bits(waveA.Get()),
					col: waveHue.Get(),
					rtl: rtlReader.Get(),
				}
			}, func(_, _ tickPaintKey) {
				if !rowAlive {
					return
				}
				if firstPaint {
					firstPaint = false
					return
				}
				if b.Valid() {
					b.Repaint()
				}
			})

			b.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := resolvePaintTokens(tokens.Peek(), p.Theme())
				pal := makeRailPalette(tok)
				m := lastMetrics
				restInk, peakInk := pal.colors(m.RestTone, m.PeakTone)
				w := waveW.Peek()
				h := waveH.Peek()
				mix := waveA.Peek()
				base := waveHue.Peek()
				if ui.Untrack(waveHue.Settled) {
					base = restInk
				}
				base = resolveColor(p.Theme(), base)
				peakInk = resolveColor(p.Theme(), peakInk)
				ink := base.Mix(peakInk, min(1, max(0, mix)))
				inset := dimsMemo.Peek()[2]
				rtl := rtlReader.Peek()
				x, dy, drawW, drawH := messagenavcore.TickDrawRect(r.X, r.Y, r.W, r.H, m.BaseW, w, h, inset, rtl)
				p.Fill(ui.Rect{X: x, Y: dy, W: drawW, H: drawH}, ink, drawH/2)
			})
		})

		list.Select(selectedKeySig).
			SelectionColor(s.Transparent).
			SelectionTextColor(s.Palette.Text).
			RowStyle(s.Of(s.Hover(s.Background(s.Transparent)), s.Pressed(s.Background(s.Transparent)))).
			RowLabel(func(it railRowItem) string {
				return messagenavcore.RowLabel(it.entry.Meta, it.entry.Label)
			}).
			TrackScroll(scrollState).
			Label(readLabel).
			Style(
				s.Size(s.Fill, s.Fill),
				s.MinHeight(0),
				s.Background(s.Transparent),
			)

		// Keep native focus ring configuration and pointer-vs-keyboard suppression synced.
		type focusRingSnap struct {
			ver     uint64
			focused bool
			visible bool
			ringCol s.Color
			ringOff float32
		}
		ui.Watch(func() focusRingSnap {
			tok := tokens.Get()
			return focusRingSnap{
				ver:     focusVer.Get(),
				focused: list.Focused(),
				visible: list.FocusVisible(),
				ringCol: tok.Focus.Ring,
				ringOff: tok.Focus.Offset,
			}
		}, func(next, _ focusRingSnap) {
			if !alive || list == nil || !list.Valid() {
				return
			}
			list.FocusRing(st.core.ShouldShowNativeFocusRing(next.visible)).
				FocusRingColor(next.ringCol).
				FocusRingOffset(next.ringOff)
			list.Repaint()
		})

		// Keep RowHeight synced with coarse/fine pointer pitch.
		ui.Watch(dimsMemo.Get, func(d, _ [3]float32) {
			if alive && list != nil && list.Valid() {
				list.RowHeight(d[1])
			}
		})

		// Fallback focus ring when keyboard navigation occurs on an already
		// pointer-focused list without native FocusVisible re-triggering.
		list.DrawOver(func(p *ui.Painter, r ui.Rect) {
			focused := ui.Untrack(list.Focused)
			visible := ui.Untrack(list.FocusVisible)
			if st.core.ShouldApplyKeyboardFocusRing(focused, visible) {
				tok := resolvePaintTokens(tokens.Peek(), p.Theme())
				tok.PaintFocusRing(p, r, 0, false)
			}
		})

		list.ObserveInput(func(ev ui.InputEvent) {
			if !alive || isDisabledNow() {
				return
			}
			if ev.Kind == ui.InputKeyDown {
				switch ev.Key {
				case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyEnter, ui.KeySpace:
					restoreKeyboardFocus()
				}
			}
		})

		list.OnKey(func(ev ui.KeyEvent) bool {
			if !alive || isDisabledNow() {
				return false
			}
			if ev.Mods == 0 && ev.Key == ui.KeyEscape {
				hoveredTok := ""
				if hk := hoveredRowSig.Peek(); hk.valid {
					hoveredTok = encodePreviewID(hk.id)
				}
				st.core.DismissRailPreview(hoveredTok)
				kbPreviewSig.Set(false)
				stepPreview()
				if dismiss != nil {
					dismiss()
				}
				return true
			}
			return false
		})

		list.OnActivate(func(_ railRowItem) {
			if !alive || isDisabledNow() || !ui.Untrack(list.Focused) {
				return
			}
			restoreKeyboardFocus()
			chooseCursor()
		})

		// React to native ListElement keyboard/typeahead selection updates.
		ui.Watch(selectedKeySig.Get, func(next, prev entryRowKey) {
			if !alive || next == lastSyncedKey {
				return
			}
			lastSyncedKey = next
			if suppressPointerSelect || !next.valid {
				return
			}
			if idx, ok := indexMap[next.id]; ok {
				st.core.Cursor = idx
				st.core.Inspected = next.id
				cursorIdxSig.Set(idx)
				restoreKeyboardFocus()
				st.core.Preview = true
				kbPreviewSig.Set(true)
				chooseCursor()
				stepPreview()
			}
		})

		// Clear pointer/keyboard focus markers when list loses focus.
		ui.Watch(list.Focused, func(foc, _ bool) {
			if !alive {
				return
			}
			st.core.SyncListFocus(foc)
			if !foc {
				kbPreviewSig.Set(false)
				focusVer.Set(focusVer.Peek() + 1)
				stepPreview()
			}
		})

		// Apply initial active scroll once the list is mounted.
		if idx := activeIdxSig.Peek(); idx >= 0 {
			list.ScrollTo(idx, 0)
		}
	})

	// React to entry source or ActiveID updates.
	if src.dynamic || activeDyn {
		type railSourceSnap struct {
			view     entryView
			activeID string
		}
		firstSrc := true
		ui.WatchFunc(func() railSourceSnap {
			return railSourceSnap{
				view:     src.readView(),
				activeID: readActiveID(),
			}
		}, func(next, _ railSourceSnap) {
			if !alive {
				return
			}
			if firstSrc {
				firstSrc = false
				return
			}
			viewSnap = snapshotView(next.view)
			indexMap = buildIndexMap(&viewSnap)
			itemsSig.Set(buildItems(&viewSnap))
			dataVer.Set(dataVer.Peek() + 1)
			reconcileInspect(true)
			stepPreview()
		}, nil)
	}

	// React to window visibility, activity, viewport visibility, ancestor disable,
	// hover capability, scroll, or directory suppress.
	firstEnv := true
	ui.Watch(func() [7]any {
		return [7]any{
			winHidden.Get(),
			winActive.Get(),
			rootInView.Get(),
			isDisabled(),
			canHoverMemo.Get(),
			readSuppress(),
			math.Float32bits(scrollState.Y()),
		}
	}, func(_, _ [7]any) {
		if !alive {
			return
		}
		if firstEnv {
			firstEnv = false
			return
		}
		unavailable := winHidden.Peek() || !winActive.Peek() || !rootInView.Peek() || isDisabled()
		if unavailable || !canHoverMemo.Peek() {
			pointerOverSig.Set(false)
			hoveredRowSig.Set(entryRowKey{})
		}
		if unavailable {
			kbPreviewSig.Set(false)
		}
		stepPreview()
	})

	// Single gliding preview tooltip: attaches to the rail band without a detached
	// ghost layer, glides position and size on warm handoff, fades out over 110ms
	// when motion is enabled, and clears immediately on unmount, state swap, hide,
	// window deactivation, out-of-view, disable, or directory suppression.
	ui.Show(previewMountedMemo, func() {
		mountPreview := func(isReduced bool) {
			const edge, gap = 12, 8
			sz := winSize.Peek()
			rb := root.Bounds()
			_, _, attachBeside := messagenavcore.PreviewGeometry(sz.Width, sz.Height, rb.X, rb.W, edge, gap)

			side := ui.SideRight
			if rtlReader.Peek() {
				side = ui.SideLeft
			}
			place := ui.Placement{
				Side:       side,
				Align:      s.Center,
				Offset:     gap,
				EdgeMargin: edge,
			}
			if !attachBeside {
				place = ui.Placement{
					Side:       ui.SideBottom,
					Align:      s.Start,
					Offset:     0,
					EdgeMargin: edge,
				}
			}

			ui.AttachTo(previewAnchorBox, place, func(tip ui.Element) {
				tip.Role(ui.RoleTooltip).
					IgnoreInput(true).
					AccessHidden(previewFadingSig.Get)

				styleFloatingCard(tip, tokens, true)
				tip.Style(s.Dynamic(func() s.Attr {
					sz := winSize.Get()
					ab := root.Bounds()
					width, maxHeight, _ := messagenavcore.PreviewGeometry(sz.Width, sz.Height, ab.X, ab.W, edge, gap)
					attrs := []s.Attr{
						s.Width(width),
						s.MaxHeight(maxHeight),
						s.Padding(10, 13),
						s.Gap(5),
						s.Overflow(s.Clip),
					}
					if !isReduced {
						attrs = append(attrs,
							ui.Animate(previewGlideTransition),
							s.Enter(s.Opacity(0), s.X(-6), s.Scale(0.965)),
						)
						if previewFadingSig.Get() {
							fade := previewFade.Get()
							shiftX := float32(-4) * (1 - fade)
							if rtlReader.Get() {
								shiftX = -shiftX
							}
							attrs = append(attrs,
								s.Opacity(fade),
								s.Pose(s.Transform{X: shiftX, Scale: 1 - 0.015*(1-fade)}),
							)
						}
					}
					return s.Of(attrs...)
				}))

				// Claim Escape only while logically open (never during fade-out).
				ui.Show(previewLogicalOpenSig, func() {
					ui.Box().
						Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
						PassThrough(true).
						IgnoreInput(true).
						AccessHidden(true).
						OverlayShortcut(0, ui.KeyEscape, func() {
							if !alive || c.FocusTakesText() {
								return
							}
							st.core.DismissActivePreview(encodePreviewID(previewEntrySig.Peek().ID))
							kbPreviewSig.Set(false)
							stepPreview()
						})
				})

				// Preview content updates reactively on warm handoff without remounting tip.
				ui.Show(func() bool { return previewEntrySig.Get().Meta != "" }, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(6),
						s.Align(s.Center),
					).Children(func() {
						ui.Show(func() bool { return previewEntrySig.Get().Kind == Chapter }, func() {
							ui.Box().Style(
								s.Size(s.Px(5), s.Px(5)),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(s.Radius(tok.Radius.Micro), s.Background(tok.Action.InlineText))
								}),
							)
						})
						ui.Show(func() bool {
							e := previewEntrySig.Get()
							aid := readActiveID()
							return e.Kind != Chapter && aid != "" && e.ID == aid
						}, func() {
							ui.Box().Style(
								s.Size(s.Px(4), s.Px(4)),
								s.Radius(theme.RadiusPill),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									return s.Background(tokens.Get().Selection.Mark)
								}),
							)
						})
						ui.Text(func() string { return previewEntrySig.Get().Meta }).Style(
							s.Grow(1),
							s.MinWidth(0),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								e := previewEntrySig.Get()
								col := tok.Text.Muted
								weight := s.Regular
								if e.Kind == Chapter {
									col = tok.Action.InlineText
									weight = s.Medium
								}
								return s.Of(s.FontSize(tok.Typography.Micro), s.FontWeight(weight), s.TextColor(col))
							}),
						)
					})
				})

				ui.Text(func() string { return previewEntrySig.Get().Label }).Style(
					s.FontWeight(s.Semibold),
					s.LineHeight(1.38),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MaxLines(3),
					s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
					}),
				)

				ui.Show(func() bool { return previewEntrySig.Get().Detail != "" }, func() {
					ui.Text(func() string { return previewEntrySig.Get().Detail }).Style(
						s.LineHeight(1.5),
						s.Width(s.Fill),
						s.MinWidth(0),
						s.MaxLines(6),
						s.Ellipsis("…"),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)
				})
			})
		}
		if reducedDyn {
			ui.DynamicOn(reduced.Get, mountPreview)
		} else {
			mountPreview(reduced.Peek())
		}
	})

	ui.OnCleanup(func() {
		alive = false
		cancelPreviewTimer()
		previewLogicalOpenSig.Set(false)
		previewFadingSig.Set(false)
		previewFade.Jump(1)
		viewSnap = entryView{}
		indexMap = nil
		itemsSig.Set(nil)
		st.retireRail()
	})

	return root
}
