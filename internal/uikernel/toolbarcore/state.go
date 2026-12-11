package toolbarcore

// BudgetInput provides the caller width, committed layout bounds, window width,
// control height, and chrome flag needed to resolve the available toolbar budget.
type BudgetInput struct {
	ExplicitWidth float32
	BoundsW       float32
	WindowW       float32
	ControlHeight float32
	Chrome        bool
}

// BudgetResult holds the resolved available width, inner partition budget,
// overflow trigger width, chrome collapse fallback flag, and whether the host
// should request a follow-up layout settling frame.
type BudgetResult struct {
	AvailW          float32
	Budget          float32
	MoreW           float32
	CollapseChrome  bool
	NeedLayoutFrame bool
}

// PopupMode reports which toolbar popup owns the active overlay after
// arbitrating inline submenus against the overflow More menu.
type PopupMode uint8

const (
	// PopupNone leaves all toolbar popups closed.
	PopupNone PopupMode = iota
	// PopupInline keeps an inline item's dropdown submenu open.
	PopupInline
	// PopupMore keeps the trailing overflow menu open.
	PopupMore
)

// PopupDecision carries the resolved popup arbitration outcome for a frame.
type PopupDecision struct {
	Mode               PopupMode
	ClearActiveInline  bool
	MoreOpen           bool
	FocusInlineTrigger bool
	FocusMoreTrigger   bool
}

// FocusTargetKind identifies where keyboard focus should recover when the
// previously focused toolbar item disappears, folds, or becomes unavailable.
type FocusTargetKind uint8

const (
	// FocusNone leaves focus unchanged.
	FocusNone FocusTargetKind = iota
	// FocusMore moves focus onto the trailing More trigger.
	FocusMore
	// FocusInline moves focus onto either the trailing or nearest enabled inline item.
	FocusInline
)

// FocusRecovery describes the focus recovery decision at the end of a build pass.
type FocusRecovery struct {
	Kind    FocusTargetKind
	UseLast bool
}

// State retains per-instance headless toolbar state, reusable bounded scratch
// buffers, host/close generation epochs, and focus-recovery tracking.
type State struct {
	Layout         Layout
	SlotIndex      SlotIndex
	OverflowGroups OccurrenceTracker
	OverflowItems  OccurrenceTracker
	SubmenuActions SubmenuActionProjection

	HostGen       uint64
	CloseGen      uint64
	LocalMoreOpen bool
	WasMoreOpen   bool
	InlineKey     ItemKey
	FocusIndex    int
	FocusKey      ItemKey
	MoreFocused   bool

	measured bool
	lastWinW float32
	laidOut  bool
}

// SyncHost reconciles toolbar state when the caller switches State instances or
// calls State.Close(), resetting open popups, focus history, and scratch caches.
func (s *State) SyncHost(hostChanged, hadHost, hasHost bool, hostCloseGen uint64) {
	if hostChanged {
		if hadHost || hasHost {
			s.HostGen++
		}
		if hasHost {
			s.CloseGen = hostCloseGen
		} else {
			s.CloseGen = 0
		}
		s.InlineKey = ItemKey{}
		s.WasMoreOpen = false
		s.LocalMoreOpen = false
		s.FocusIndex = 0
		s.FocusKey = ItemKey{}
		s.MoreFocused = false
		s.Layout.reset()
		s.SlotIndex.Reset()
		s.ResetOverflowScratch()
		return
	}
	if hasHost && s.CloseGen != hostCloseGen {
		s.CloseGen = hostCloseGen
		s.InlineKey = ItemKey{}
		s.WasMoreOpen = false
		s.LocalMoreOpen = false
		s.ResetOverflowScratch()
	}
}

// CheckEpoch reports whether the toolbar's host generation and close generation
// still match the epoch captured when a deferred callback was registered.
func (s *State) CheckEpoch(builtHostGen, builtCloseGen uint64, hasHost bool, liveCloseGen uint64) bool {
	if s == nil {
		return false
	}
	return s.HostGen == builtHostGen && (!hasHost || liveCloseGen == builtCloseGen)
}

// ResetOverflowScratch clears overflow and submenu key/projection tables so no
// host strings remain retained while popups are closed.
func (s *State) ResetOverflowScratch() {
	s.OverflowGroups.Reset()
	s.OverflowItems.Reset()
	s.SubmenuActions.Reset()
}

// UpdateLayoutHidden tracks whether a previously laid-out toolbar has collapsed
// to zero height (such as inside a Hidden ancestor route).
func (s *State) UpdateLayoutHidden(boundsH float32) bool {
	h := nonNegFinite32(boundsH)
	layoutHidden := s.laidOut && h == 0
	s.laidOut = s.laidOut || h > 0
	return layoutHidden
}

// ResolveBudget computes the available horizontal width, inner partition budget
// (collapsing chrome padding/border when Chrome alone would consume a tight
// positive width), More trigger width, and whether a layout-settling frame is
// needed after first mount or window resize.
func (s *State) ResolveBudget(in BudgetInput) BudgetResult {
	explicitW := nonNegFinite32(in.ExplicitWidth)
	boundsW := nonNegFinite32(in.BoundsW)
	winW := nonNegFinite32(in.WindowW)
	controlH := nonNegFinite32(in.ControlHeight)

	availW := explicitW
	needFrame := false
	if availW <= 0 {
		availW = boundsW
		if availW <= 0 {
			availW = winW
			if !s.measured {
				s.measured = true
				s.lastWinW = winW
				needFrame = true
			}
		} else {
			s.measured = true
			if winW != s.lastWinW {
				s.lastWinW = winW
				needFrame = true
			}
		}
	}

	budget := availW
	collapseChrome := false
	if in.Chrome {
		budget = safeSubNonNeg32(availW, chromeInset)
		if budget <= 0 && availW > 0 {
			// Leave room for the trigger even when Chrome's insets alone
			// would consume the budget.
			collapseChrome = true
			budget = availW
		}
	}
	moreW := min(controlH, budget)
	return BudgetResult{
		AvailW:          availW,
		Budget:          budget,
		MoreW:           moreW,
		CollapseChrome:  collapseChrome,
		NeedLayoutFrame: needFrame,
	}
}

// BeginFocusPass snapshots the focus target for this build pass and resets
// per-frame More focus tracking.
func (s *State) BeginFocusPass(prevInline ItemKey) FocusPass {
	focusKey := s.FocusKey
	if prevInline != (ItemKey{}) {
		focusKey = prevInline
	}
	s.MoreFocused = false
	return FocusPass{
		PrevFocusKey:   focusKey,
		prevFocusIndex: s.FocusIndex,
		nearestFlatIdx: -1,
		lastFlatIdx:    -1,
	}
}

// FocusPass tracks enabled inline candidates, folded focus detection, and live
// child focus during a single toolbar build pass without allocating.
type FocusPass struct {
	PrevFocusKey    ItemKey
	prevFocusIndex  int
	nearestFlatIdx  int
	nearestDistance int
	lastFlatIdx     int
	focusFolded     bool
	anyChildFocused bool
}

// ObserveFolded records whether the previously focused inline item folded into
// overflow while still available.
func (p *FocusPass) ObserveFolded(key ItemKey, unavailable bool) {
	if p.PrevFocusKey == key && !unavailable {
		p.focusFolded = true
	}
}

// ObserveInline records one rendered inline item, updating nearest/last enabled
// candidates and live focus state. Returns whether this item became the new
// nearest enabled candidate and/or the latest enabled inline item.
func (p *FocusPass) ObserveInline(flatIdx int, key ItemKey, disabled, focused bool, st *State) (becameNearest, becameLast bool) {
	if disabled {
		return false, false
	}
	p.lastFlatIdx = flatIdx
	becameLast = true
	dist := flatIdx - p.prevFocusIndex
	if dist < 0 {
		dist = -dist
	}
	if p.nearestFlatIdx < 0 || dist <= p.nearestDistance {
		p.nearestFlatIdx = flatIdx
		p.nearestDistance = dist
		becameNearest = true
	}
	if focused {
		p.anyChildFocused = true
		if st != nil {
			st.FocusIndex = flatIdx
			st.FocusKey = key
		}
	}
	return becameNearest, becameLast
}

// ObserveMore records whether the trailing More trigger currently holds focus.
func (p *FocusPass) ObserveMore(focused bool, st *State) {
	if focused {
		p.anyChildFocused = true
		if st != nil {
			st.MoreFocused = true
		}
	}
}

// ResolveRecovery determines where keyboard focus should recover if a focused
// inline item folded into More, was removed or disabled, or More itself
// disappeared when widening the toolbar.
func (p FocusPass) ResolveRecovery(
	disabled, moreOpen, inlineOpen, hadFocusWithin, prevMoreOpen, prevMoreFocused, hasMore bool,
	prevInline ItemKey, prevInlineAvailable bool,
) FocusRecovery {
	if disabled || moreOpen || inlineOpen || p.anyChildFocused {
		return FocusRecovery{Kind: FocusNone}
	}
	if !(hadFocusWithin || (prevMoreOpen && !hasMore) || (prevInline != (ItemKey{}) && !prevInlineAvailable)) {
		return FocusRecovery{Kind: FocusNone}
	}
	switch {
	case hasMore && (p.focusFolded || p.nearestFlatIdx < 0):
		return FocusRecovery{Kind: FocusMore}
	case (prevMoreOpen || prevMoreFocused) && p.lastFlatIdx >= 0:
		return FocusRecovery{Kind: FocusInline, UseLast: true}
	case p.nearestFlatIdx >= 0:
		return FocusRecovery{Kind: FocusInline, UseLast: false}
	default:
		return FocusRecovery{Kind: FocusNone}
	}
}

// InlineSubmenuStep computes the initial open flag for one inline submenu
// trigger before native MenuBase processes click/keyboard input.
func InlineSubmenuStep(key, prevInline ItemKey, unavailable, moreOpen bool) (wasOpen, initialOpen bool) {
	wasOpen = key == prevInline
	initialOpen = wasOpen && !unavailable && !moreOpen
	return wasOpen, initialOpen
}

// SelectActiveInline resolves contention when two inline submenus report open
// in the same pass: a newly opened submenu supersedes the previously open one.
func SelectActiveInline(hasActive, wasOpen bool) (takeOwnership, clearPrevious bool) {
	if !hasActive {
		return true, false
	}
	if !wasOpen {
		return true, true
	}
	return false, false
}

// ArbitratePopups resolves precedence between an open inline submenu and the
// overflow More menu. A newly opened More wins over the previous inline menu;
// an inline menu newly opened from More takes over its popup.
func ArbitratePopups(
	prevInline ItemKey,
	prevMoreOpen, hasActiveInline bool,
	activeInlineKey ItemKey,
	hasMore, moreOpenLocal bool,
) PopupDecision {
	if hasActiveInline {
		if moreOpenLocal && !prevMoreOpen {
			if hasMore {
				return PopupDecision{
					Mode:              PopupMore,
					ClearActiveInline: true,
					MoreOpen:          true,
					FocusMoreTrigger:  prevInline != (ItemKey{}),
				}
			}
			return PopupDecision{
				Mode:              PopupNone,
				ClearActiveInline: true,
			}
		}
		return PopupDecision{
			Mode:               PopupInline,
			MoreOpen:           false,
			FocusInlineTrigger: prevInline != activeInlineKey && prevMoreOpen,
		}
	}
	if hasMore {
		return PopupDecision{
			Mode:             PopupMore,
			MoreOpen:         moreOpenLocal,
			FocusMoreTrigger: moreOpenLocal && !prevMoreOpen && prevInline != (ItemKey{}),
		}
	}
	return PopupDecision{Mode: PopupNone}
}
