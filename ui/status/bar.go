package status

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarOptions configures a discrete service status history bar.
// Segments are rendered in caller-supplied order without implicit aggregation.
// Statuses optionally overrides [DefaultBarStatuses]. Retain a shared
// *BarInspection to coordinate legend spotlighting across multiple bars.
// Reactive *Func overrides take precedence over their static counterparts.
type BarOptions struct {
	// Label sets the accessible name of the bar and prefixes each inspected
	// segment's accessible description. It does not render a visible heading;
	// when empty, a localized default label is used.
	Label     string
	LabelFunc func() string
	// Segments holds the ordered status intervals to render. An empty slice
	// renders a localized empty-state placeholder inset row (and still shows the
	// legend when ShowLegend is true).
	Segments     []BarSegment
	SegmentsFunc func() []BarSegment
	// Statuses optionally overrides [DefaultBarStatuses]. If a custom dictionary
	// omits [BarUnknown], unrecognized segment statuses still fall back to a
	// neutral [BarUnknown] entry without adding it to the legend.
	Statuses     []BarStatus
	StatusesFunc func() []BarStatus
	// StartLabel optionally renders the leading endpoint label below the bar.
	StartLabel     string
	StartLabelFunc func() string
	// EndLabel optionally renders the trailing endpoint label below the bar.
	EndLabel     string
	EndLabelFunc func() string
	// Style selects [BarStyleStrip] (default) or [BarStyleBlock].
	Style     BarStyle
	StyleFunc func() BarStyle
	// Height optionally overrides the visual bar height in DIPs, clamped to
	// [8, 64] DIP. When <= 0 or non-finite, default height follows Style and
	// Compact (Strip: 20/16 DIP; Block: 13/10 DIP).
	Height     float32
	HeightFunc func() float32
	// Compact selects denser default bar height (when Height <= 0), tighter
	// minimum hit height, and narrower vertical spacing between bar, endpoints,
	// and legend.
	Compact     bool
	CompactFunc func() bool
	// ShowLegend mounts a coordinated [BarLegend] beneath the bar.
	ShowLegend     bool
	ShowLegendFunc func() bool
	// ShowCounts passes per-status segment counts to the built-in legend when
	// ShowLegend is true and Segments is non-empty.
	ShowCounts     bool
	ShowCountsFunc func() bool
	// Inspection coordinates bidirectional highlighting with a shared
	// [BarLegend] and other bars. When nil, Bar uses component-local state.
	Inspection     *BarInspection
	InspectionFunc func() *BarInspection
	// Disabled suppresses hover, focus, tooltips, and animations.
	Disabled     bool
	DisabledFunc func() bool
	// ReduceMotion disables color, filter, and tooltip transitions while keeping
	// period tooltips inspectable.
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

func optBarSegments(static []BarSegment, fn func() []BarSegment) (read func() []BarSegment, dynamic bool, initial []BarSegment) {
	if fn != nil {
		m := ui.NewMemoFunc(func() []BarSegment { return slices.Clone(fn()) }, nil)
		return m.Get, true, m.Peek()
	}
	cp := slices.Clone(static)
	return func() []BarSegment { return cp }, false, cp
}

type barPrepared struct {
	segments []BarSegment
	table    barStatusTable
	targets  []s.Color
	statuses []BarStatusID
	keys     []barSegmentKey
}

type barGeomInput struct {
	rect    ui.Rect
	scale   float32
	count   int
	visualH float32
	radius  float32
	rtl     bool
}

// Bar renders an ordered strip of discrete status segments with gap-snapping
// hover and keyboard period inspection, an anchored floating tooltip, optional
// endpoint labels, and an optional interactive legend. Live updates transition
// changed segments smoothly in place by stable segment ID.
func Bar(o BarOptions) ui.Element {
	c := ui.Current()
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)
	readSegments, segsDyn, initSegs := optBarSegments(o.Segments, o.SegmentsFunc)
	readStatuses, statusesDyn, initStatuses := optBarStatuses(o.Statuses, o.StatusesFunc)
	readStart, startDyn, initStart := optString(o.StartLabel, o.StartLabelFunc)
	readEnd, endDyn, initEnd := optString(o.EndLabel, o.EndLabelFunc)
	readStyle, styleDyn, initStyle := optBarStyle(o.Style, o.StyleFunc)
	readHeight, heightDyn, initHeight := optFloat32(o.Height, o.HeightFunc)
	readCompact, compactDyn, initCompact := optBool(o.Compact, o.CompactFunc)
	readShowLegend, showLegendDyn, initShowLegend := optBool(o.ShowLegend, o.ShowLegendFunc)
	readShowCounts, showCountsDyn, initShowCounts := optBool(o.ShowCounts, o.ShowCountsFunc)
	readInsp, inspDyn, initInsp := optBarInspection(o.Inspection, o.InspectionFunc)
	readDisabled, disabledDyn, initDisabled := optBool(o.Disabled, o.DisabledFunc)
	reducedReader := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	paceReader := motion.PaceOf(motion.CadenceInteractive)

	curLabel := func() string {
		lbl := initLabel
		if labelDyn {
			lbl = readLabel()
		}
		if lbl != "" {
			return lbl
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarLabel", nil)
	}
	curSegments := func() []BarSegment {
		if segsDyn {
			return readSegments()
		}
		return initSegs
	}
	curStatuses := func() []BarStatus {
		if statusesDyn {
			return readStatuses()
		}
		return initStatuses
	}
	curStart := func() string {
		if startDyn {
			return readStart()
		}
		return initStart
	}
	curEnd := func() string {
		if endDyn {
			return readEnd()
		}
		return initEnd
	}
	curStyle := func() BarStyle {
		if styleDyn {
			return readStyle()
		}
		return initStyle
	}
	curHeight := func() float32 {
		if heightDyn {
			return readHeight()
		}
		return initHeight
	}
	curCompact := func() bool {
		if compactDyn {
			return readCompact()
		}
		return initCompact
	}
	curShowLegend := func() bool {
		if showLegendDyn {
			return readShowLegend()
		}
		return initShowLegend
	}
	curShowCounts := func() bool {
		if showCountsDyn {
			return readShowCounts()
		}
		return initShowCounts
	}
	curOwnDisabled := func() bool {
		if disabledDyn {
			return readDisabled()
		}
		return initDisabled
	}

	var localInsp BarInspection
	curInsp := func() *BarInspection {
		v := initInsp
		if inspDyn {
			v = readInsp()
		}
		if v == nil {
			return &localInsp
		}
		return v
	}
	usesLocalInsp := func() bool {
		if inspDyn {
			return readInsp() == nil
		}
		return initInsp == nil
	}

	visualHMemo := ui.NewMemo(func() float32 {
		return statuscore.BarHeight(curHeight(), curCompact(), curStyle() == BarStyleBlock)
	})
	hitHMemo := ui.NewMemo(func() float32 {
		vh := visualHMemo.Get()
		if curCompact() {
			return max(vh+6, 22)
		}
		return max(vh+8, 26)
	})

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Dynamic(func() s.Attr {
			if curCompact() {
				return s.Gap(theme.SpaceMicro)
			}
			return s.Gap(theme.SpaceInline)
		}),
	)
	if disabledDyn {
		root.Disabled(curOwnDisabled)
	} else if initDisabled {
		root.Disabled(true)
	}

	// Observe ancestor disabled transitions and dynamic ui.Themed on root so both
	// empty and populated branches recover cleanly when an ancestor re-enables.
	rootProbe := attachHostProbe(root, true, curOwnDisabled, nil)
	tokens := rootProbe.Tokens()
	rtlReader := watchElementRTL(c, root)
	inView := root.InView(ui.InViewOptions{})
	ownerID := root.ID()
	winTip := barWindowTooltipFor(c)

	effDisabled := ui.NewMemo(func() bool {
		own := curOwnDisabled()
		anc := rootProbe.Get()
		return own || anc
	})
	availableMemo := ui.NewMemo(func() bool {
		dis := effDisabled.Get()
		wh := c.WindowHidden().Get()
		wa := c.WindowActive().Get()
		iv := inView.Get()
		return !dis && !wh && wa && iv
	})
	reducedMemo := ui.NewMemo(func() bool {
		red := reducedReader.Get()
		avail := availableMemo.Get()
		return red || !avail
	})

	var statusCache barStatusCache
	preparedMemo := ui.NewMemoFunc(func() barPrepared {
		tok := *tokens.Get()
		table := statusCache.get(c, tok, curStatuses())
		if usesLocalInsp() {
			localInsp.reconcile(table.index)
		}
		segs := curSegments()
		n := len(segs)
		targets := make([]s.Color, n)
		statuses := make([]BarStatusID, n)
		keys := fillSegmentKeys(make([]barSegmentKey, 0, n), segs)
		for i, seg := range segs {
			resolved := table.lookup(seg.Status)
			targets[i] = resolved.tone.Mark
			statuses[i] = resolved.status.ID
		}
		return barPrepared{
			segments: segs,
			table:    table,
			targets:  targets,
			statuses: statuses,
			keys:     keys,
		}
	}, nil)

	// Per-bar motion & interaction state.
	var (
		colors     barColorMotion
		filter     barFilterMotion
		boundInsp  *BarInspection
		plotCanvas ui.Element
		alive      = true

		// Pointer state on plot.
		pointerOverSig = ui.NewSignal(false).OwnedWrite()
		pointerPosSig  = ui.NewSignal(ui.Point{}).OwnedWrite()
		lastWinPtr     ui.Point
		hasWinPtr      bool

		// Geometry state synced from Draw (via c.Post) & plot.Size().
		plotRectSig   = ui.NewSignal(ui.Rect{}).OwnedWrite()
		scaleSig      = ui.NewSignal[float32](1).OwnedWrite()
		panelWidthSig = ui.NewSignal[float32](0).OwnedWrite()
		anchorLeftSig = ui.NewSignal[float32](0).OwnedWrite()
	)

	// Keyboard navigation state.
	type plotFocusState struct {
		focused bool
		visible bool
	}
	keyboardIndexSig := ui.NewSignal(-1).OwnedWrite()
	keyboardModeSig := ui.NewSignal(false).OwnedWrite()
	keyboardDismissedSig := ui.NewSignal(false).OwnedWrite()
	plotFocusSig := ui.NewSignal(plotFocusState{}).OwnedWrite()
	var (
		wasFocused      bool
		wasFocusVisible bool
	)

	// Active resolved indices (for canvas Draw & accessibility).
	activeIdxSig := ui.NewSignal(-1).OwnedWrite()
	focusIdxSig := ui.NewSignal(-1).OwnedWrite()
	activeTooltipIdxSig := ui.NewSignal(-1).OwnedWrite()

	tooltip := newBarTooltipController(c)

	ui.OnCleanup(func() {
		alive = false
		if boundInsp != nil {
			boundInsp.releaseOwner(ownerID)
			boundInsp = nil
		}
		winTip.removeBar(ownerID)
	})

	// Keep bound inspection owner clean on Inspection swaps.
	if inspDyn {
		ui.Watch(curInsp, func(next, _ *BarInspection) {
			if boundInsp != nil && boundInsp != next {
				boundInsp.releaseOwner(ownerID)
			}
			boundInsp = next
		})
	} else {
		boundInsp = curInsp()
	}

	isEmptyMemo := ui.NewMemo(func() bool {
		return len(preparedMemo.Get().segments) == 0
	})

	// Empty state label on root when empty (matches 0.10 root.Role(Group).Label(label)).
	root.Label(func() string {
		if isEmptyMemo.Get() {
			return curLabel()
		}
		return ""
	})

	geomMemo := ui.NewMemoFunc(func() barGeometry {
		prep := preparedMemo.Get()
		rect := plotRectSig.Get()
		scale := scaleSig.Get()
		if scale <= 0 {
			scale = 1
		}
		vh := visualHMemo.Get()
		rad := tokens.Get().Radius.Micro
		rtl := rtlReader.Get()
		return barLayout(scale, len(prep.segments), vh, rad, rtl).Geometry(statuscore.Rect(rect))
	}, nil)

	// Reconcile color/filter motion whenever segments, theme, filter, or reduced state changes.
	ui.Watch(func() uint64 {
		prep := preparedMemo.Get()
		red := reducedMemo.Get()
		insp := curInsp()
		filterID := insp.ActiveStatus()
		now := c.Now()
		if len(prep.segments) == 0 {
			colors.adopt(nil, nil, now, true)
			filter.set("", now, true)
		} else {
			colors.adopt(prep.segments, prep.targets, now, red)
			filter.set(filterID, now, red)
		}
		if plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
		return 0
	}, func(_, _ uint64) {})

	// Central reactive interaction & tooltip reconciliation.
	reconcileInteraction := func() {
		prep := preparedMemo.Get()
		n := len(prep.segments)
		avail := availableMemo.Get()
		red := reducedMemo.Get()
		insp := curInsp()
		geom := geomMemo.Get()
		ptrOver := pointerOverSig.Get()
		ptrPos := pointerPosSig.Get()
		kbIdx := keyboardIndexSig.Get()
		kbMode := keyboardModeSig.Get()
		kbDism := keyboardDismissedSig.Get()
		focState := plotFocusSig.Get()
		focNow := focState.focused
		focVis := focState.visible
		prefer := winTip.prefer()
		_ = tooltip.graceActiveSig.Get()
		_ = tooltip.dismissRevSig.Get()
		rtl := rtlReader.Get()
		panelW := panelWidthSig.Get()
		rect := plotRectSig.Get()

		if n == 0 {
			tooltip.resetImmediate()
			if kbIdx != -1 {
				keyboardIndexSig.Set(-1)
			}
			if kbMode {
				keyboardModeSig.Set(false)
			}
			if kbDism {
				keyboardDismissedSig.Set(false)
			}
			wasFocused = false
			wasFocusVisible = false
			winTip.setBar(ownerID, ui.Rect{}, false)
			winTip.clearPreferIf(ownerID)
			insp.setBarHover(ownerID, "")
			insp.setBarFocus(ownerID, "")
			activeIdxSig.Set(-1)
			focusIdxSig.Set(-1)
			activeTooltipIdxSig.Set(-1)
			return
		}

		if kbIdx >= n {
			kbIdx = n - 1
			keyboardIndexSig.Set(kbIdx)
		}
		if !avail && hasWinPtr && kbMode {
			kbMode = false
			keyboardModeSig.Set(false)
		}

		hoverIdx := -1
		if avail && ptrOver {
			hoverIdx = geom.At(ptrPos.X, ptrPos.Y)
		}

		focusIdx := -1
		focusedActive := avail && focNow
		focusVisActive := focusedActive && focVis
		if focusedActive {
			if !wasFocused {
				if focusVisActive {
					kbMode = true
					kbDism = false
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					if kbIdx < 0 {
						kbIdx = n - 1
						keyboardIndexSig.Set(kbIdx)
					}
					winTip.setPrefer(ownerID)
					prefer = ownerID
				} else {
					// Pointer click gave focus without keyboard navigation: do
					// not show a focus ring or pin a tooltip on the end slot.
					kbMode = false
					kbDism = true
					keyboardModeSig.Set(false)
					keyboardDismissedSig.Set(true)
				}
			} else if focusVisActive && !wasFocusVisible && !kbDism {
				kbMode = true
				keyboardModeSig.Set(true)
				winTip.setPrefer(ownerID)
				prefer = ownerID
			}
			if (focusVisActive || kbMode) && !kbDism {
				if kbIdx < 0 {
					kbIdx = n - 1
					keyboardIndexSig.Set(kbIdx)
				}
				focusIdx = kbIdx
			}
		} else {
			if kbMode {
				kbMode = false
				keyboardModeSig.Set(false)
			}
			if kbDism {
				kbDism = false
				keyboardDismissedSig.Set(false)
			}
		}
		wasFocused = focusedActive
		wasFocusVisible = focusVisActive

		if avail && hoverIdx >= 0 && prefer == 0 {
			winTip.setPrefer(ownerID)
			prefer = ownerID
		}

		yieldTooltip := prefer != 0 && prefer != ownerID
		tipHoverIdx := hoverIdx
		tipFocusIdx := focusIdx
		if yieldTooltip {
			tipHoverIdx = -1
			tipFocusIdx = -1
			tooltip.resetImmediate()
		}

		if avail && hoverIdx >= 0 && hoverIdx < len(prep.statuses) {
			insp.setBarHover(ownerID, prep.statuses[hoverIdx])
		} else {
			insp.setBarHover(ownerID, "")
		}
		if avail && focusIdx >= 0 && focusIdx < len(prep.statuses) {
			insp.setBarFocus(ownerID, prep.statuses[focusIdx])
		} else {
			insp.setBarFocus(ownerID, "")
		}

		activeTooltipIdx := tooltip.resolve(
			prep.segments, prep.keys, prep.table,
			tipHoverIdx, tipFocusIdx, kbMode, avail, red,
			func() {
				// When hover leave-grace expires, release preferred owner so
				// another focused bar can recover its keyboard tooltip.
				winTip.clearPreferIf(ownerID)
			},
		)

		if activeTooltipIdx >= 0 {
			maxPanelW := float32(260)
			if rect.W > 0 {
				maxPanelW = min(maxPanelW, rect.W)
			}
			w := panelW
			if w <= 0 {
				w = maxPanelW
			}
			w = min(w, maxPanelW)
			anchorX := geom.AnchorX(rect.W, activeTooltipIdx, n, rtl)
			var clamped float32
			if rect.W <= w {
				clamped = rect.W / 2
			} else {
				clamped = max(w/2, min(rect.W-w/2, anchorX))
			}
			if anchorLeftSig.Peek() != clamped {
				anchorLeftSig.Set(clamped)
			}
		}

		if (!avail || (hoverIdx < 0 && focusIdx < 0 && activeTooltipIdx < 0 && !tooltip.showingSig.Peek())) && prefer == ownerID {
			winTip.clearPreferIf(ownerID)
		}

		activeIdx := hoverIdx
		if focusIdx >= 0 && (kbMode || activeIdx < 0) {
			activeIdx = focusIdx
		}
		if activeIdx < 0 {
			activeIdx = activeTooltipIdx
		}

		changedPaint := activeIdxSig.Peek() != activeIdx || focusIdxSig.Peek() != focusIdx
		activeIdxSig.Set(activeIdx)
		focusIdxSig.Set(focusIdx)
		activeTooltipIdxSig.Set(activeTooltipIdx)
		if changedPaint && plotCanvas.Valid() {
			plotCanvas.Repaint()
		}
	}

	ui.Effect(reconcileInteraction)

	root.Children(func() {
		// Top strip: empty placeholder OR interactive segment plot.
		ui.DynamicOn(isEmptyMemo.Get, func(empty bool) {
			if empty {
				plotCanvas = ui.Element{}
				root.Role(ui.RoleGroup)
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Padding(0, theme.SpaceTight),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.MinHeight(hitHMemo.Get()),
							s.Radius(tok.Radius.Control),
							s.Background(tok.Surface.Inset),
							s.BorderWidth(theme.BorderWidthBase),
							s.BorderColor(tok.Border.Subtle),
						)
					}),
				).Children(func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarEmpty", nil)
					}).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}))
				})
				return
			}

			root.Role(ui.RoleNone)
			plot := ui.Box().Key("plot").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					return s.Height(hitHMemo.Get())
				}),
			).Role(ui.RoleGroup).
				TabStop(!effDisabled.Peek()).
				Label(func() string {
					base := curLabel()
					prep := preparedMemo.Get()
					idx := activeIdxSig.Get()
					if idx >= 0 && idx < len(prep.segments) {
						seg := prep.segments[idx]
						resolved := prep.table.lookup(seg.Status)
						segLabel := barSegmentLabel(c, seg, idx)
						lbl := base + " · " + i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarSegmentAccessible", map[string]any{
							"label":  segLabel,
							"status": resolved.status.Label,
						})
						if seg.Description != "" {
							lbl += " · " + seg.Description
						}
						return lbl
					}
					return base
				}).
				Description(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "statusBarInspectHint", nil)
				})

			if disabledDyn {
				plot.Disabled(curOwnDisabled)
			} else if initDisabled {
				plot.Disabled(true)
			}

			// Configure native focus ring and tab-stop reactively.
			ui.Watch(effDisabled.Get, func(dis, _ bool) {
				if plot.Valid() {
					plot.TabStop(!dis)
				}
			})
			ui.Watch(func() *theme.Tokens { return tokens.Get() }, func(tok, _ *theme.Tokens) {
				if plot.Valid() && tok != nil {
					tok.ConfigureFocusRing(plot, false)
				}
			})

			ui.Watch(func() plotFocusState {
				return plotFocusState{focused: plot.Focused(), visible: plot.FocusVisible()}
			}, func(st, _ plotFocusState) {
				plotFocusSig.Set(st)
			})

			// Sync plot size changes into plotRectSig so resize updates geometry immediately.
			ui.Watch(plot.Size().Get, func(sz, _ ui.Size) {
				if sz.Width <= 0 || sz.Height <= 0 || !plot.Valid() {
					return
				}
				pwx, pwy := plot.LocalToWindow(0, 0)
				r := ui.Rect{X: pwx, Y: pwy, W: sz.Width, H: sz.Height}
				winTip.setBar(ownerID, r, availableMemo.Peek())
				if plotRectSig.Peek() != r {
					plotRectSig.Set(r)
				}
			})

			plot.OnHover(func(in bool) {
				if !alive {
					return
				}
				pointerOverSig.Set(in)
				if in && availableMemo.Peek() {
					keyboardModeSig.Set(false)
					winTip.setPrefer(ownerID)
				}
			})

			plot.OnPointerMove(func(x, y float32) {
				if !alive || !availableMemo.Peek() {
					return
				}
				wx, wy := plot.LocalToWindow(x, y)
				moved := hasWinPtr && overlay.PointerMoved(wx, wy, lastWinPtr.X, lastWinPtr.Y, 1e-3)
				lastWinPtr = ui.Point{X: wx, Y: wy}
				hasWinPtr = true
				pointerOverSig.Set(true)
				pointerPosSig.Set(ui.Point{X: x, Y: y})
				if moved {
					keyboardModeSig.Set(false)
				}
				if geomMemo.Peek().At(x, y) >= 0 {
					winTip.setPrefer(ownerID)
				}
			})

			plot.OnPointer(func(ev ui.PointerEvent) {
				if !alive || !availableMemo.Peek() {
					return
				}
				switch ev.Kind {
				case ui.PointerMove:
					wx, wy := ev.Window.X, ev.Window.Y
					moved := hasWinPtr && overlay.PointerMoved(wx, wy, lastWinPtr.X, lastWinPtr.Y, 1e-3)
					lastWinPtr = ui.Point{X: wx, Y: wy}
					hasWinPtr = true
					pointerOverSig.Set(true)
					pointerPosSig.Set(ui.Point{X: ev.X, Y: ev.Y})
					if moved {
						keyboardModeSig.Set(false)
					}
					if geomMemo.Peek().At(ev.X, ev.Y) >= 0 {
						winTip.setPrefer(ownerID)
					}
				case ui.PointerPress:
					// Clicking a read-only strip never activates the keyboard focus
					// ring or locks a tooltip; remember the clicked segment only so
					// subsequent arrow keys continue from here instead of jumping.
					keyboardModeSig.Set(false)
					keyboardDismissedSig.Set(true)
					pointerOverSig.Set(true)
					pointerPosSig.Set(ui.Point{X: ev.X, Y: ev.Y})
					if idx := geomMemo.Peek().At(ev.X, ev.Y); idx >= 0 {
						keyboardIndexSig.Set(idx)
						winTip.setPrefer(ownerID)
					}
				}
			})

			stepMove := func(delta int) bool {
				prep := preparedMemo.Peek()
				n := len(prep.segments)
				if !availableMemo.Peek() || n == 0 {
					return false
				}
				keyboardModeSig.Set(true)
				keyboardDismissedSig.Set(false)
				winTip.setPrefer(ownerID)
				cur := keyboardIndexSig.Peek()
				if cur < 0 {
					if delta < 0 {
						keyboardIndexSig.Set(n - 1)
					} else {
						keyboardIndexSig.Set(0)
					}
				} else {
					keyboardIndexSig.Set(max(0, min(n-1, cur+delta)))
				}
				return true
			}

			plot.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Mods != 0 || !availableMemo.Peek() {
					return false
				}
				n := len(preparedMemo.Peek().segments)
				if n == 0 {
					return false
				}
				rtl := rtlReader.Peek()
				leftDelta, rightDelta := -1, 1
				if rtl {
					leftDelta, rightDelta = 1, -1
				}
				switch ev.Key {
				case ui.KeyLeft:
					return stepMove(leftDelta)
				case ui.KeyRight:
					return stepMove(rightDelta)
				case ui.KeyHome:
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					keyboardIndexSig.Set(0)
					winTip.setPrefer(ownerID)
					return true
				case ui.KeyEnd:
					keyboardModeSig.Set(true)
					keyboardDismissedSig.Set(false)
					keyboardIndexSig.Set(n - 1)
					winTip.setPrefer(ownerID)
					return true
				case ui.KeyEscape:
					if focusIdxSig.Peek() >= 0 || activeTooltipIdxSig.Peek() >= 0 {
						keyboardDismissedSig.Set(true)
						tooltip.resetImmediate()
						return true
					}
					insp := ui.Untrack(curInsp)
					if insp.dismissiblePeek() {
						return insp.dismiss()
					}
					return false
				}
				return false
			})

			// Mount passive canvas inside plot.
			var rectPostQueued bool
			var pendingScale float32
			var pendingRect ui.Rect

			plot.Children(func() {
				plotCanvas = ui.Box().Style(fullCanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
				paintutil.RepaintOnWindowState(plotCanvas)
			})

			tooltip.mountOverlay(
				ownerID,
				tokens,
				plotRectSig,
				anchorLeftSig,
				reducedMemo,
				func(w float32) {
					if panelWidthSig.Peek() != w {
						panelWidthSig.Set(w)
					}
				},
				func() {
					if !availableMemo.Peek() {
						return
					}
					idx := activeTooltipIdxSig.Peek()
					prep := preparedMemo.Peek()
					if plotFocusSig.Peek().focused && focusIdxSig.Peek() >= 0 {
						keyboardDismissedSig.Set(true)
						tooltip.resetImmediate()
						return
					}
					if idx >= 0 && idx < len(prep.keys) {
						tooltip.dismissCurrent(prep.keys[idx])
					} else {
						tooltip.resetImmediate()
					}
				},
			)

			plotCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				tok := *resolvePaintTokens(tokens.Peek(), p.Theme())
				prep := preparedMemo.Peek()
				n := len(prep.segments)
				if n == 0 {
					return
				}
				drawScale := p.Scale()
				if drawScale <= 0 {
					drawScale = 1
				}
				vh := visualHMemo.Peek()
				rtl := rtlReader.Peek()

				// Keep reactive geometry synced with exact painted DPR & full window-space
				// rect (including Y) via one coalesced c.Post (never writing signals
				// synchronously inside Draw).
				pendingScale = drawScale
				pendingRect = r
				if (drawScale != scaleSig.Peek() || r != plotRectSig.Peek()) && !rectPostQueued {
					rectPostQueued = true
					c.Post(func() {
						rectPostQueued = false
						if !alive {
							return
						}
						if pendingScale > 0 && scaleSig.Peek() != pendingScale {
							scaleSig.Set(pendingScale)
						}
						if plotRectSig.Peek() != pendingRect {
							plotRectSig.Set(pendingRect)
						}
						winTip.setBar(ownerID, pendingRect, availableMemo.Peek())
					})
				}

				drawGeom := barLayout(drawScale, n, vh, tok.Radius.Micro, rtl).Geometry(statuscore.Rect(r))
				if drawGeom.Count() == 0 {
					return
				}

				lateDis := p.Disabled()
				dis := effDisabled.Peek() || lateDis
				effReduced := reducedMemo.Peek() || lateDis || p.ReduceMotion()
				paintNow := p.Now()
				if effReduced {
					colors.snap()
					filter.snap()
				}
				colorProg := colors.progress(paintNow, effReduced)
				filterAmt := filter.value(paintNow, effReduced)
				animating := !effReduced && (colorProg < 1 || filter.animating(paintNow, effReduced))

				activeFilterID := ui.Untrack(curInsp).activePeek()
				if activeFilterID == "" {
					activeFilterID = filter.lastFilterID
				}

				dimBackdrop := tok.Surface.Subtle
				dimMix := float32(.74)
				if tok.Traits.FlatRestingSurfaces {
					dimBackdrop = tok.Surface.Canvas
					dimMix = .65
				}
				disabledColor := tok.Disabled.Border
				activeOutline := tok.Text.Primary
				highContrast := tok.Traits.StrongBorders
				curActiveIdx := activeIdxSig.Peek()
				curFocusIdx := focusIdxSig.Peek()

				for i := 0; i < n; i++ {
					box := ui.Rect(drawGeom.Rect(i))
					if !paintutil.VisibleOverlap(box, p.Visible()) {
						continue
					}
					col := colors.colorAt(i, colorProg)
					if dis {
						col = col.Mix(disabledColor, .68)
					} else if activeFilterID != "" && filterAmt > 0 && i < len(prep.statuses) && prep.statuses[i] != activeFilterID {
						col = col.Mix(dimBackdrop, dimMix*filterAmt)
					}

					isActive := !dis && i == curActiveIdx
					if isActive {
						// Subtle vertical lift within the reserved hit box keeps surrounding
						// layout completely still while emphasizing the inspected period.
						extra := min(float32(2), (r.H-box.H)/2)
						if extra > 0 {
							box.Y -= extra
							box.H += extra * 2
						}
						if activeFilterID != "" && filterAmt > 0 && i < len(prep.statuses) && prep.statuses[i] != activeFilterID {
							col = colors.colorAt(i, colorProg).Mix(dimBackdrop, .28*filterAmt)
						}
					}
					rad := min(drawGeom.Radius, min(box.W/2, box.H/2))
					p.Fill(box, col, rad)

					if isActive && highContrast && box.W >= 3 {
						p.Border(box, activeOutline, 1, rad)
					}
					if !dis && i == curFocusIdx {
						p.FocusRing(box, rad)
					}
				}

				if animating && paintutil.PaintActive(c, r, p.Visible()) && !lateDis {
					motion.RequestFrame(p, paceReader.Peek())
				}
			})
		})

		// Optional endpoint labels (shown only when populated and either endpoint is non-empty).
		hasEndpointsMemo := ui.NewMemo(func() bool {
			return !isEmptyMemo.Get() && (curStart() != "" || curEnd() != "")
		})
		ui.Show(hasEndpointsMemo, func() {
			ui.Row().Key("endpoints").Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(theme.SpaceInline),
				s.Justify(s.SpaceBetween),
				s.Align(s.Center),
			).Children(func() {
				endpointStyle := s.Of(
					s.FontFeatures("tnum"),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
					}),
				)
				if startDyn {
					ui.Text(curStart).Style(endpointStyle)
				} else {
					ui.Text(initStart).Style(endpointStyle)
				}
				if endDyn {
					ui.Text(curEnd).Style(endpointStyle)
				} else {
					ui.Text(initEnd).Style(endpointStyle)
				}
			})
		})

		// Optional built-in coordinated legend.
		showLegendMemo := ui.NewMemo(curShowLegend)
		ui.Show(showLegendMemo, func() {
			legendOpts := BarLegendOptions{
				Statuses:         o.Statuses,
				StatusesFunc:     o.StatusesFunc,
				Style:            o.Style,
				StyleFunc:        o.StyleFunc,
				ShowCounts:       o.ShowCounts,
				ShowCountsFunc:   o.ShowCountsFunc,
				InspectionFunc:   curInsp,
				DisabledFunc:     effDisabled.Get,
				ReduceMotion:     o.ReduceMotion,
				ReduceMotionFunc: o.ReduceMotionFunc,
			}
			legendOpts.CountsFunc = func() map[BarStatusID]int {
				prep := preparedMemo.Get()
				if !curShowCounts() || len(prep.segments) == 0 {
					return nil
				}
				counts := make(map[BarStatusID]int, len(prep.table.list))
				for _, id := range prep.statuses {
					counts[id]++
				}
				return counts
			}
			BarLegend(legendOpts).Key("legend")
		})
	})

	return root
}
