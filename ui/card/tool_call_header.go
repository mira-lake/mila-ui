package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToolCallHeader builds the shared single-line tool heading for hosts that
// compose their own body or adjacent action. A non-nil expanded signal (or
// ExpandedFunc) enables disclosure. The returned element can be focused
// directly when OnOpenSummary, TrailingAction, ResultMark, and their reactive
// *Func overrides are all nil.
func ToolCallHeader(expanded *ui.Signal[bool], o ToolCallOptions) ui.Element {
	c := ui.Current()
	var (
		expVersioned         ui.Reader[versionedOwner[*ui.Signal[bool]]]
		expReader            ui.Reader[*ui.Signal[bool]]
		actionOwnerVersioned ui.Reader[versionedOwner[actionOwnerKey]]
	)
	if o.ExpandedFunc != nil {
		expVersioned = newVersionedOwner(o.ExpandedFunc)
		expReader = ui.NewMemo(func() *ui.Signal[bool] { return expVersioned.Get().val })
		actionOwnerVersioned = newVersionedOwner(func() actionOwnerKey {
			return actionOwnerKey{exp: expVersioned.Get().val}
		})
	} else {
		expVersioned = staticVersionedOwner(expanded)
		expReader = ui.NewSignal(expanded)
		actionOwnerVersioned = staticVersionedOwner(actionOwnerKey{exp: expanded})
	}
	readOwnDisabled, disOptDyn := optBool(o.Disabled, o.DisabledFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	box, _ := buildToolCallHeader(toolCallHeaderParams{
		hasStateOwner:        false,
		activityOnParent:     false,
		expandedReader:       expReader,
		expandedVersioned:    expVersioned,
		actionOwnerVersioned: actionOwnerVersioned,
		canEverDisclose:      expanded != nil || o.ExpandedFunc != nil,
		o:                    o,
		standalone:           true,
		standaloneReduce:     reduced,
		ownDisabled:          readOwnDisabled,
		disOptDyn:            disOptDyn,
		c:                    c,
	})
	return box
}

type actionOwnerKey struct {
	exp   *ui.Signal[bool]
	group *ToolGroupState
}

type toolCallHeaderParams struct {
	c                    *ui.Context
	hasStateOwner        bool
	activityOnParent     bool
	standalone           bool
	standaloneReduce     ui.Reader[bool]
	expandedReader       ui.Reader[*ui.Signal[bool]]
	expandedVersioned    ui.Reader[versionedOwner[*ui.Signal[bool]]]
	actionOwnerVersioned ui.Reader[versionedOwner[actionOwnerKey]]
	canEverDisclose      bool
	openness             ui.Reader[float32]
	mode                 cardcore.HeadMode
	modeFunc             func() cardcore.HeadMode
	suppressBusy         func() bool
	failureText          func() string
	hasFilters           bool
	filters              func()
	o                    ToolCallOptions
	env                  toolCallActivityEnv
	ownDisabled          func() bool
	disOptDyn            bool
}

type toolHeaderColors struct {
	tone       theme.Tone
	iconInk    s.Color
	nameInk    s.Color
	chevronInk s.Color
	summaryInk s.Color
	busyInk    s.Color
}

func resolveToolHeaderColors(
	tok *theme.Tokens,
	iconColor, statusColor s.Color,
	iconTone ToolIconTone,
	iconTint theme.Tint,
	failed, attention, busyIconAccent, hovered, showingDetail, visualBusy, retry bool,
) toolHeaderColors {
	ic := resolveColor(tok, iconColor)
	sc := resolveColor(tok, statusColor)
	if ic.A == 0 && iconTone != ToolIconNeutral {
		ic = toolIconTint(*tok, iconTone, iconTint)
	}
	pres := cardcore.ResolveHeaderPresentation(cardcore.HeaderPresentationInput{
		Failed:         failed,
		Attention:      attention,
		HasStatusColor: sc.A != 0,
		HasIconColor:   ic.A != 0,
		BusyIconAccent: busyIconAccent,
		Hovered:        hovered,
		ShowingDetail:  showingDetail,
		VisualBusy:     visualBusy,
		Retry:          retry,
	})
	var tone theme.Tone
	switch pres.Tone {
	case cardcore.HeaderToneDanger:
		tone = tok.Status.Danger
	case cardcore.HeaderToneWarning:
		tone = tok.Status.Warning
	case cardcore.HeaderToneCustom:
		tone = tok.ToneFromSeed(sc)
	default:
		tone = tok.Status.Neutral
	}
	nameInk, chevronInk := tok.Text.Secondary, tok.Text.Muted
	if pres.ActiveCopy {
		nameInk, chevronInk = tok.Text.Primary, tok.Text.Secondary
	}
	var iconInk s.Color
	switch pres.IconInk {
	case cardcore.IconInkActive:
		iconInk = tok.Text.Secondary
	case cardcore.IconInkCustom:
		iconInk = ic
	case cardcore.IconInkCustomMixed:
		iconInk = ic.Mix(tok.Text.Primary, .14)
	case cardcore.IconInkWarning:
		iconInk = tok.Status.Warning.Mark
	case cardcore.IconInkDanger:
		iconInk = tok.Status.Danger.Mark
	case cardcore.IconInkBusyInfo:
		iconInk = tok.Status.Info.Mark
	default:
		iconInk = tok.Text.Tertiary
	}
	busyInk := tok.Status.Info.Mark
	if pres.RetryBusyInk {
		busyInk = tok.Text.Muted
	}
	return toolHeaderColors{
		tone:       tone,
		iconInk:    iconInk,
		nameInk:    nameInk,
		chevronInk: chevronInk,
		summaryInk: tok.Text.Tertiary,
		busyInk:    busyInk,
	}
}

func buildToolCallHeader(p toolCallHeaderParams) (box, head ui.Element) {
	c := p.c
	if c == nil {
		c = ui.Current()
	}
	alive := true
	ui.OnCleanup(func() { alive = false })

	o := p.o
	readName, _ := optString(o.Name, o.NameFunc)
	readSummary, _ := optString(o.Summary, o.SummaryFunc)
	readStatus, _ := optString(o.Status, o.StatusFunc)
	readElapsed, _ := optString(o.Elapsed, o.ElapsedFunc)
	readCompactStatus, _ := optString(o.CompactStatus, o.CompactStatusFunc)
	readExpandedSummary, _ := optString(o.ExpandedSummary, o.ExpandedSummaryFunc)
	readOnOpenSummary, _ := optCallback(o.OnOpenSummary, o.OnOpenSummaryFunc)
	readOpenSummaryLabel, _ := optString(o.OpenSummaryLabel, o.OpenSummaryLabelFunc)
	readDiffStats, _ := optDiffStats(o.DiffStats, o.DiffStatsFunc)
	readTrailingAction, _ := optTrailingAction(o.TrailingAction, o.TrailingActionFunc)
	readHeaderMetadata, metaDyn := optSlotFunc(o.HeaderMetadata, o.HeaderMetadataFunc)
	readNameWidth, _ := optFloat32(o.NameWidth, o.NameWidthFunc)
	readIcon, _ := optSVG(o.Icon, o.IconFunc)
	readStatusIcon, _ := optSVG(o.StatusIcon, o.StatusIconFunc)
	readIconColor, _ := optColor(o.IconColor, o.IconColorFunc)
	readStatusColor, _ := optColor(o.StatusColor, o.StatusColorFunc)
	readIconTone, _ := optToolIconTone(o.IconTone, o.IconToneFunc)
	readIconTint, _ := optTint(o.IconTint, o.IconTintFunc)
	readBusyIconAccent, _ := optBool(o.BusyIconAccent, o.BusyIconAccentFunc)
	readBusy, _ := optBool(o.Busy, o.BusyFunc)
	readAttention, _ := optBool(o.Attention, o.AttentionFunc)
	readSoftAttention, _ := optBool(o.SoftAttention, o.SoftAttentionFunc)
	readFailed, _ := optBool(o.Failed, o.FailedFunc)
	readSucceeded, _ := optBool(o.Succeeded, o.SucceededFunc)
	readHideStatusText, _ := optBool(o.HideStatusText, o.HideStatusTextFunc)
	readActivityMarkerOnly, _ := optBool(o.ActivityMarkerOnly, o.ActivityMarkerOnlyFunc)
	readCompactionField, compactionDyn := optBool(o.CompactionField, o.CompactionFieldFunc)
	readRecapBeam, _ := optBool(o.RecapBeam, o.RecapBeamFunc)
	readRetryField, retryDyn := optBool(o.RetryField, o.RetryFieldFunc)
	readDetail, _ := optSlotFunc(o.Detail, o.DetailFunc)
	readResultMark, resultMarkDyn := optSlotFunc(o.ResultMark, o.ResultMarkFunc)

	readMode := func() cardcore.HeadMode {
		if p.modeFunc != nil {
			return p.modeFunc()
		}
		return p.mode
	}
	readSuppressBusy := func() bool {
		if p.suppressBusy != nil {
			return p.suppressBusy()
		}
		return false
	}
	readFailureText := func() string {
		if p.failureText != nil {
			return p.failureText()
		}
		return ""
	}
	readOwnDisabled := p.ownDisabled
	if readOwnDisabled == nil {
		readOwnDisabled = func() bool { return false }
	}

	hasInteractiveOrResultMark := o.OnOpenSummary != nil || o.OnOpenSummaryFunc != nil ||
		o.TrailingAction != nil || o.TrailingActionFunc != nil ||
		o.ResultMark != nil || o.ResultMarkFunc != nil

	// Decide split-layer once at mount so dynamic TrailingAction / OnOpenSummary
	// never reparents the status slot or remounts ResultMark mid-handoff, while
	// plain standalone headers stay directly focusable on the returned element.
	splitLayer := p.hasFilters || (p.canEverDisclose && (p.hasStateOwner || hasInteractiveOrResultMark))

	var face ui.Element
	if splitLayer {
		box = ui.Box().Style(
			s.Columns(s.Repeat(1, s.Fr(1))),
			s.Width(s.Fill),
			s.MinWidth(0),
		)
	} else if p.canEverDisclose {
		head = ui.Row().Focusable().Role(ui.RoleDisclosure)
		face = head
		box = head
	} else {
		head = ui.Row()
		face = head
		box = head
	}

	env := p.env
	if p.standalone {
		if p.disOptDyn {
			box.AccessDisabled(readOwnDisabled)
		} else if o.Disabled {
			box.AccessDisabled(true)
		}
		probe := attachHostProbe(box, nil)
		ownDisReader := ui.NewMemo(readOwnDisabled)
		syncDisabled := func() bool {
			return ui.Untrack(readOwnDisabled) || probe.SyncDisabled()
		}
		env = toolCallActivityEnv{
			c:               c,
			tokens:          probe.Tokens(),
			reduced:         p.standaloneReduce,
			ownDisabled:     ownDisReader,
			syncDisabled:    syncDisabled,
			inView:          box.InView(ui.InViewOptions{}),
			winHidden:       c.WindowHidden(),
			winActive:       c.WindowActive(),
			ambientPace:     motion.PaceOf(motion.CadenceAmbient),
			interactivePace: motion.PaceOf(motion.CadenceInteractive),
		}
		if !splitLayer && (p.disOptDyn || o.Disabled) {
			// Plain standalone header cannot wrap an inner disabled box without
			// breaking direct caller Focus(); isolate internal Disabled via
			// IgnoreInput + AccessDisabled + visual dimming so caller-chained
			// .Disabled(true) remains independent. When p.canEverDisclose is
			// true, IgnoreInput is bound once below combining ownDisabled and
			// !discloseMemo.
			if !p.canEverDisclose {
				if p.disOptDyn {
					head.IgnoreInput(readOwnDisabled)
				} else {
					head.IgnoreInput(true)
				}
			}
			head.Style(s.Opacity(func() float32 {
				if readOwnDisabled() && !probe.SyncDisabled() {
					return 0.45
				}
				return 1
			}))
		}
	} else {
		// Scope header-local activity/handoff visibility to the header box itself
		// so a scrolled-off header of an open card with a visible body stays idle.
		env.inView = box.InView(ui.InViewOptions{})
	}

	tokens := env.tokens
	winHidden := env.winHidden
	syncUnavailable := func() bool {
		return env.syncDisabled() || winHidden.Peek()
	}

	boxHovered := ui.NewSignal(false).OwnedWrite()
	headHovered := ui.NewSignal(false).OwnedWrite()
	trailingActive := ui.NewSignal(false).OwnedWrite()

	if splitLayer {
		box.OnHover(func(in bool) {
			if alive && boxHovered.Peek() != in {
				boxHovered.Set(in)
			}
		})
		box.Children(func() {
			if p.canEverDisclose {
				head = ui.Row().Focusable().Style(s.ColumnStart(1), s.RowStart(1)).Role(ui.RoleDisclosure)
				if p.standalone {
					if p.disOptDyn {
						head.Disabled(readOwnDisabled)
					} else if o.Disabled {
						head.Disabled(true)
					}
				}
			} else {
				head = ui.Row().Style(s.ColumnStart(1), s.RowStart(1))
			}
			head.OnHover(func(in bool) {
				if alive && headHovered.Peek() != in {
					headHovered.Set(in)
				}
			})
			face = ui.Row().Style(s.ColumnStart(1), s.RowStart(1)).HitTest(filterStripHitTest)
			if p.standalone {
				if p.disOptDyn {
					face.Disabled(readOwnDisabled)
				} else if o.Disabled {
					face.Disabled(true)
				}
			}
		})
	} else {
		head.OnHover(func(in bool) {
			if alive {
				if boxHovered.Peek() != in {
					boxHovered.Set(in)
				}
				if headHovered.Peek() != in {
					headHovered.Set(in)
				}
			}
		})
	}

	var disWatcher *syncDisableWatcher
	armDisWatcher := func() {
		if disWatcher != nil {
			disWatcher.Start()
		}
	}

	// Disclosure chevron openness channel when not externally supplied (single ToolCall).
	var chevronAnim *ui.Animated
	var chevronState cardcore.ChevronMotionState
	var opennessReader ui.Reader[float32]
	if p.openness != nil {
		opennessReader = p.openness
	} else {
		initOpen := float32(0)
		if exp := ui.Untrack(p.expandedReader.Get); exp != nil && exp.Peek() {
			initOpen = 1
		}
		chevronAnim = ui.NewAnimated(initOpen, toolCallChevronMotion)
		ui.OnCleanup(chevronAnim.Stop)
		opennessReader = chevronAnim

		type chevIn struct {
			expanded bool
			instant  bool
		}
		ui.Watch(func() chevIn {
			exp := p.expandedReader.Get()
			return chevIn{
				expanded: exp != nil && exp.Get(),
				instant:  env.paused(),
			}
		}, func(in, _ chevIn) {
			if !alive {
				return
			}
			target, jump := chevronState.Step(in.expanded, in.instant || env.syncDisabled())
			if jump {
				snapAnimated(chevronAnim, target)
			} else if chevronAnim.Target() != target || (ui.Untrack(chevronAnim.Settled) && chevronAnim.Peek() != target) {
				chevronAnim.Animate(target, toolCallChevronMotion)
				armDisWatcher()
			}
		})
	}

	hsMemo := ui.NewMemo(func() cardcore.HeaderState {
		exp := p.expandedReader.Get()
		isExp := exp != nil && exp.Get()
		ds, hasDS := readDiffStats()
		hasDiffInput := hasDS && cardcore.HasDiffStats(ds.Added, ds.Deleted)
		ta := readTrailingAction()
		hasTrailing := ta != nil && ta.OnClick != nil && ta.Icon != nil
		openVal := float32(-1)
		if p.openness != nil {
			openVal = p.openness.Get()
		}
		sc := resolveColor(tokens.Get(), readStatusColor())
		return cardcore.ResolveHeaderState(cardcore.HeaderStateInput{
			Mode:             readMode(),
			SuppressBusy:     readSuppressBusy(),
			Busy:             readBusy(),
			Attention:        readAttention(),
			SoftAttention:    readSoftAttention(),
			Failed:           readFailed(),
			Succeeded:        readSucceeded(),
			HideStatusText:   readHideStatusText(),
			HasExpanded:      exp != nil,
			Expanded:         isExp,
			HasDetail:        readDetail().fn != nil,
			HasFilters:       p.hasFilters,
			HasStateOwner:    p.hasStateOwner,
			HasOnOpenSummary: readOnOpenSummary() != nil,
			HasTrailing:      hasTrailing,
			HasResultMark:    readResultMark().fn != nil,
			HasStatusIcon:    readStatusIcon() != nil,
			HasStatusColor:   sc.A != 0,
			HasDiffStats:     hasDiffInput,
			Openness:         openVal,
			Summary:          readSummary(),
			ExpandedSummary:  readExpandedSummary(),
			Status:           readStatus(),
			FailureText:      readFailureText(),
		})
	})

	visualBusyMemo := ui.NewMemo(func() bool { return hsMemo.Get().VisualBusy })
	discloseMemo := ui.NewMemo(func() bool { return hsMemo.Get().Disclose })

	if p.canEverDisclose {
		head.Expanded(func() bool {
			exp := p.expandedReader.Get()
			return exp != nil && exp.Get()
		})
		if splitLayer {
			head.IgnoreInput(func() bool { return !discloseMemo.Get() })
			head.AccessHidden(func() bool { return !discloseMemo.Get() })
		} else {
			// Standalone header merges self-disabled and dynamic non-disclosable
			// into one IgnoreInput binding and clears disclosure role/tab stop
			// while keeping child text readable when ExpandedFunc returns nil.
			head.IgnoreInput(func() bool {
				dis := readOwnDisabled()
				disc := discloseMemo.Get()
				return dis || !disc
			})
			ui.Effect(func() {
				disc := discloseMemo.Get()
				if disc {
					head.Role(ui.RoleDisclosure)
					head.TabStop(true)
				} else {
					head.Role(ui.RoleNone)
					head.TabStop(false)
				}
				// Role() does not mark dirtyAccess on its own; mark access tree dirty
				// while keeping child text accessible.
				head.AccessHidden(false)
			})
		}
		ui.Effect(func() {
			tok := tokens.Get()
			if !discloseMemo.Get() || tok.Traits.StrokeElevation {
				head.FocusRing(false)
				return
			}
			tok.ConfigureFocusRing(head, false).FocusRingOffset(-max(tok.Focus.Width, 2) - 2)
		})
		expVer := p.expandedVersioned
		if expVer == nil {
			expVer = newVersionedOwner(p.expandedReader.Get)
		}
		bindGuardedClick(
			c,
			head,
			&alive,
			expVer,
			func(sig *ui.Signal[bool]) bool { return sig != nil && ui.Untrack(discloseMemo.Get) },
			syncUnavailable,
			func(sig *ui.Signal[bool]) {
				sig.Set(!sig.Peek())
			},
			nil,
		)
	}

	statusLabelMemo := ui.NewMemo(func() string {
		if hsMemo.Get().NeedsUnknownStatus {
			return status.SessionStatusTextIn(c, status.SessionUnknown)
		}
		return readStatus()
	})
	head.Label(func() string {
		hs := hsMemo.Get()
		return cardcore.FormatHeaderLabel(readName(), hs.FullSummary, statusLabelMemo.Get(), readElapsed())
	})

	hoveredMemo := ui.NewMemo(func() bool {
		if !hsMemo.Get().Disclose || env.ownDisabled.Get() {
			return false
		}
		return headHovered.Get() || (!p.hasFilters && boxHovered.Get())
	})
	iconHoveredMemo := ui.NewMemo(func() bool {
		if env.ownDisabled.Get() {
			return false
		}
		return headHovered.Get() || boxHovered.Get()
	})

	colorsMemo := ui.NewMemo(func() toolHeaderColors {
		tok := tokens.Get()
		hs := hsMemo.Get()
		return resolveToolHeaderColors(
			tok,
			readIconColor(),
			readStatusColor(),
			readIconTone(),
			readIconTint(),
			readFailed(),
			readAttention(),
			readBusyIconAccent(),
			hoveredMemo.Get(),
			hs.ShowingDetail,
			hs.VisualBusy,
			readRetryField(),
		)
	})

	// Head radius, hover surface, cursor, and color transitions.
	head.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		hs := hsMemo.Get()
		openVal := opennessReader.Get()
		r := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
		tl, tr, br, bl := r, r, r, r
		if cardcore.SquareHeadBottomCorners(readMode(), openVal, hs.ShowingDetail) {
			bl, br = 0, 0
		}
		attrs := []s.Attr{s.Radius(tl, tr, br, bl)}
		if hs.Disclose && !env.ownDisabled.Get() {
			attrs = append(attrs, s.Cursor(s.CursorPointer))
			if !env.reduced.Get() && !env.winHidden.Get() {
				attrs = append(attrs, ui.Animate(&ui.Transition{Animation: toolCallHoverMotion, Colors: true}))
			}
		} else {
			attrs = append(attrs, s.Cursor(s.CursorDefault))
		}
		if !tok.Traits.StrokeElevation && hoveredMemo.Get() {
			attrs = append(attrs, s.Background(tok.Surface.Hover))
		} else {
			attrs = append(attrs, s.Background(s.Transparent))
		}
		return s.Of(attrs...)
	}))

	// OLED leading active heading stroke mark.
	head.Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute),
			s.InsetStart(4),
			s.Top(5),
			s.Bottom(5),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				ink, width := tok.Border.Strong, theme.BorderWidthBase
				if head.Valid() && head.FocusVisible() {
					ink, width = tok.Focus.Ring, max(theme.BorderWidthStrong, tok.Focus.Width)
				}
				return s.Of(s.Width(width), s.Background(ink), s.Radius(tok.Radius.Micro))
			}),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).Hidden(func() bool {
			tok := tokens.Get()
			if !tok.Traits.StrokeElevation || !hsMemo.Get().Disclose || env.ownDisabled.Get() {
				return true
			}
			return !hoveredMemo.Get() && !(head.Valid() && head.FocusVisible())
		})
	})

	// Background activity/recap/retry/compaction visual treatments on head.
	fieldReduced := ui.NewMemo(func() bool {
		r := env.reduced.Get()
		d := env.ownDisabled.Get()
		return r || d
	})
	if o.RecapBeam || o.RecapBeamFunc != nil {
		recapActive := ui.NewMemo(func() bool {
			return readRecapBeam() && visualBusyMemo.Get()
		})
		mountToolCallRecapBeam(head, recapActive, env)
	}
	if o.RetryField || retryDyn {
		retryActive := ui.NewMemo(func() bool {
			return !readRecapBeam() && readRetryField() && visualBusyMemo.Get()
		})
		head.Children(func() {
			ui.Show(retryActive.Get, func() {
				layer := ui.Box().Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.ZIndex(-1),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
				button.RetryFieldWithMotion(layer, fieldReduced.Get)
			})
		})
	}
	if o.CompactionField || compactionDyn {
		if !compactionDyn && !retryDyn && o.CompactionField && !o.RetryField && !o.RecapBeam && o.RecapBeamFunc == nil {
			button.SummaryFieldWithMotion(head, visualBusyMemo.Get, fieldReduced.Get)
		} else {
			compActive := ui.NewMemo(func() bool {
				return !readRecapBeam() && readCompactionField() && !readRetryField()
			})
			head.Children(func() {
				ui.Show(compActive.Get, func() {
					layer := ui.Box().Style(
						s.Position(s.Absolute),
						s.Insets(0),
						s.ZIndex(-1),
					).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false)
					button.SummaryFieldWithMotion(layer, visualBusyMemo.Get, fieldReduced.Get)
				})
			})
		}
	}
	if !p.activityOnParent {
		expandedOutlineActive := ui.NewMemo(func() bool {
			hs := hsMemo.Get()
			return !readRecapBeam() && !readRetryField() && !readCompactionField() &&
				hs.VisualBusy && hs.ShowingDetail && !readActivityMarkerOnly()
		})
		mountToolCallActivityOutline(head, expandedOutlineActive, true, env)
	}

	// Layout measurement & row plan (pre-transform box size, immune to s.Scale).
	boxSize := box.Size()
	availW := func() float32 { return resolveAvailableWidth(c, boxSize) }
	compactGroupMemo := ui.NewMemo(func() bool {
		return hsMemo.Get().IsGroup && cardcore.IsNarrowGroup(availW())
	})
	metadataWidthSig := ui.NewSignal[float32](0).OwnedWrite()

	rowPlanMemo := makeRowPlanMemo(
		c,
		tokens,
		availW,
		readName,
		readNameWidth,
		readIcon,
		func() string { return hsMemo.Get().Summary },
		readStatus,
		readCompactStatus,
		readElapsed,
		func() bool { return hsMemo.Get().ShowStatusPill },
		func() bool { return readHeaderMetadata().fn != nil },
		metadataWidthSig.Get,
		readDiffStats,
		func() bool { return hsMemo.Get().HasDiffStats },
		func() bool { return hsMemo.Get().ShowFailure },
		readFailureText,
	)

	displayStatusMemo := ui.NewMemo(func() string {
		if !hsMemo.Get().IsGroup && !p.hasFilters {
			if ds := rowPlanMemo.Get().DisplayStatus; ds != "" {
				return ds
			}
		}
		return readStatus()
	})

	// Status handoff + text swap controllers (handoff watch created BEFORE TextSwap
	// watches so single-edge completion/reclassification flags propagate in the same flush).
	handoff := newToolCallStatusHandoff(c)
	type handoffWatchIn struct {
		actuallyBusy    bool
		visualBusy      bool
		outcome         cardcore.Outcome
		hasResultMark   bool
		instant         bool
		busyInk         s.Color
		expandedView    bool
		expandedSummary string
	}
	ui.Watch(func() handoffWatchIn {
		hs := hsMemo.Get()
		busy := readBusy()
		return handoffWatchIn{
			actuallyBusy:    busy,
			visualBusy:      hs.VisualBusy,
			outcome:         classifyToolCallOutcome(busy, readAttention(), readSoftAttention(), readFailed(), readSucceeded(), readStatusIcon(), readFailureText()),
			hasResultMark:   readResultMark().fn != nil,
			instant:         env.paused(),
			busyInk:         colorsMemo.Get().busyInk,
			expandedView:    hs.ExpandedView,
			expandedSummary: readExpandedSummary(),
		}
	}, func(in, _ handoffWatchIn) {
		if !alive {
			return
		}
		handoff.step(
			c.Now(),
			in.actuallyBusy,
			in.visualBusy,
			in.outcome,
			in.hasResultMark,
			in.instant || env.syncDisabled(),
			in.busyInk,
			in.expandedView,
			in.expandedSummary,
		)
		if handoff.isActive() {
			armDisWatcher()
		}
	})

	var summarySwap *motion.TextSwapController
	if !p.hasFilters && p.mode == cardcore.HeadCall && p.modeFunc == nil {
		summarySwap = motion.NewTextSwap(box, func() string { return hsMemo.Get().Summary }, motion.TextSwapStepOptions{
			ColorFunc: func() s.Color {
				if hsMemo.Get().InteractiveSummary {
					return tokens.Get().Action.InlineText
				}
				return colorsMemo.Get().summaryInk
			},
			Visible:          func() bool { return hsMemo.Get().Summary != "" },
			Suppress:         func() bool { return !handoff.summaryAllowSig.Get() },
			Cancel:           handoff.summaryCancel.Get,
			ReduceMotionFunc: env.reduced.Get,
		})
		summarySwap.WatchDisabled(box)
	}

	statusSwap := motion.NewTextSwap(box, displayStatusMemo.Get, motion.TextSwapStepOptions{
		ColorFunc:                func() s.Color { return colorsMemo.Get().tone.Text },
		Visible:                  func() bool { return hsMemo.Get().ShowStatusPill },
		Suppress:                 func() bool { return !handoff.statusAllowSig.Get() },
		AllowEnterFromHiddenFunc: handoff.statusAllowSig.Get,
		Cancel:                   handoff.statusCancel.Get,
		ReduceMotionFunc:         env.reduced.Get,
	})
	statusSwap.WatchDisabled(box)

	var revealAnim *ui.Animated
	disWatcher = newSyncDisableWatcher(
		&alive,
		func() bool {
			if handoff.isActive() || statusSwap.Active().Peek() {
				return true
			}
			if summarySwap != nil && summarySwap.Active().Peek() {
				return true
			}
			if chevronAnim != nil && !ui.Untrack(chevronAnim.Settled) {
				return true
			}
			if revealAnim != nil && !ui.Untrack(revealAnim.Settled) {
				return true
			}
			return false
		},
		env.syncDisabled,
		func() {
			handoff.cancelOnDisabled()
			if chevronAnim != nil {
				snapAnimated(chevronAnim, chevronAnim.Target())
			}
			if revealAnim != nil {
				snapAnimated(revealAnim, revealAnim.Target())
			}
		},
	)
	ui.Watch(func() bool {
		if statusSwap.Active().Get() {
			return true
		}
		return summarySwap != nil && summarySwap.Active().Get()
	}, func(rolling, _ bool) {
		if alive && rolling {
			armDisWatcher()
		}
	})

	// Face styling (shared padding, gap, alignment, corner rounding).
	face.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(30),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hs := hsMemo.Get()
			openVal := opennessReader.Get()
			r := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
			tl, tr, br, bl := r, r, r, r
			if cardcore.SquareHeadBottomCorners(readMode(), openVal, hs.ShowingDetail) {
				bl, br = 0, 0
			}
			var padTop, padEnd, padStart, gap float32 = 4, 8, 10, 6
			if !hs.IsGroup && !p.hasFilters {
				rp := rowPlanMemo.Get()
				padTop, padEnd, padStart, gap = rp.PadTop, rp.PadEnd, rp.PadStart, rp.Gap
			} else {
				if compactGroupMemo.Get() {
					padTop, padEnd, padStart, gap = 4, 6, 8, 4
				}
				metrics := cardcore.ResolveGroupSummaryMetrics(p.hasFilters, hs.ShowFailure, compactGroupMemo.Get())
				if metrics.OverrideFacePad {
					padTop, padEnd, padStart = 0, metrics.PadEnd, metrics.PadStart
				}
			}
			return s.Of(
				s.Radius(tl, tr, br, bl),
				s.Padding(padTop, padEnd, padTop, padStart),
				s.PaddingStart(padStart),
				s.PaddingEnd(padEnd),
				s.Gap(gap),
			)
		}),
	)

	var nameMeasure textmeasure.Single

	face.Children(func() {
		// Leading 14x14 semantic tool icon (with tooltip fallback when narrow rows hide Name).
		iconWrap := ui.Box().Style(
			s.Width(14),
			s.Height(14),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).IgnoreInput(splitLayer).Tooltip(func() string {
			hs := hsMemo.Get()
			if !hs.IsGroup && !p.hasFilters && rowPlanMemo.Get().HideName {
				return readName()
			}
			return ""
		})
		iconWrap.Children(func() {
			resolvePaintIconInk := func(pt *ui.Painter, tok *theme.Tokens) s.Color {
				hs := ui.Untrack(hsMemo.Get)
				rawIC := ui.Untrack(readIconColor)
				rawSC := ui.Untrack(readStatusColor)
				ic := resolvePainterColor(pt, tok, rawIC)
				sc := resolvePainterColor(pt, tok, rawSC)
				tone := ui.Untrack(readIconTone)
				if ic.A == 0 && tone != ToolIconNeutral {
					ic = toolIconTint(*tok, tone, ui.Untrack(readIconTint))
				}
				pres := cardcore.ResolveHeaderPresentation(cardcore.HeaderPresentationInput{
					Failed:         ui.Untrack(readFailed),
					Attention:      ui.Untrack(readAttention),
					HasStatusColor: sc.A != 0,
					HasIconColor:   ic.A != 0,
					BusyIconAccent: ui.Untrack(readBusyIconAccent),
					Hovered:        ui.Untrack(hoveredMemo.Get),
					ShowingDetail:  hs.ShowingDetail,
					VisualBusy:     hs.VisualBusy,
					Retry:          ui.Untrack(readRetryField),
				})
				switch pres.IconInk {
				case cardcore.IconInkActive:
					return tok.Text.Secondary
				case cardcore.IconInkCustom:
					return ic
				case cardcore.IconInkCustomMixed:
					return ic.Mix(tok.Text.Primary, .14)
				case cardcore.IconInkWarning:
					return tok.Status.Warning.Mark
				case cardcore.IconInkDanger:
					return tok.Status.Danger.Mark
				case cardcore.IconInkBusyInfo:
					return tok.Status.Info.Mark
				default:
					return tok.Text.Tertiary
				}
			}
			mountToolCallIcon(
				readIcon,
				func() s.Color { return colorsMemo.Get().iconInk },
				resolvePaintIconInk,
				visualBusyMemo.Get,
				iconHoveredMemo.Get,
				splitLayer,
				env,
			)
		})

		// Tool name column.
		ui.Text(readName).Style(
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontWeight(s.Semibold),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				col := colorsMemo.Get()
				hs := hsMemo.Get()
				base := s.Of(s.FontSize(tok.Typography.Label), s.TextColor(col.nameInk))
				if hs.IsGroup || p.hasFilters {
					metrics := cardcore.ResolveGroupSummaryMetrics(p.hasFilters, hs.ShowFailure, compactGroupMemo.Get())
					measured := cardcore.CeilNonNegWidth(nameMeasure.MeasureIn(c, textmeasure.Key{
						Text:   readName(),
						Font:   tok.Typography.UIFont,
						Size:   tok.Typography.Label,
						Weight: s.Semibold,
					})) + 2
					if nw := readNameWidth(); cardcore.IsValidWidth(nw) {
						measured = min(nw, measured)
					}
					return s.Of(base, s.Width(measured), s.MaxWidth(s.Percent(metrics.MaxNamePct)))
				}
				rp := rowPlanMemo.Get()
				nw := readNameWidth()
				if !cardcore.IsValidWidth(nw) {
					nw = cardcore.DefaultNameWidth
				}
				switch {
				case rp.NameShrink:
					return s.Of(base, s.Width(s.Auto), s.Shrink(1), s.MaxWidth(rp.NameMaxWidth))
				case rp.NameWidth > 0:
					return s.Of(base, s.Width(rp.NameWidth), s.NoShrink(true), s.MaxWidth(s.Auto))
				default:
					return s.Of(base, s.Width(nw), s.MaxWidth(s.Percent(30)))
				}
			}),
		).IgnoreInput(splitLayer).TooltipTruncated().Hidden(func() bool {
			hs := hsMemo.Get()
			return !hs.IsGroup && !p.hasFilters && rowPlanMemo.Get().HideName
		})

		actionOwnerVer := p.actionOwnerVersioned
		if actionOwnerVer == nil {
			actionOwnerVer = staticVersionedOwner(actionOwnerKey{})
		}

		// Summary / Group count + Filters.
		if p.hasFilters || p.mode != cardcore.HeadCall || p.modeFunc != nil {
			renderToolGroupSummary1(hsMemo, readFailureText, compactGroupMemo, tokens, p.hasFilters, p.filters, splitLayer)
		} else {
			renderToolCallSummary1(
				c, &alive, hsMemo, rowPlanMemo, colorsMemo, tokens,
				summarySwap, readOnOpenSummary, readOpenSummaryLabel, readFailureText,
				actionOwnerVer, env, syncUnavailable, splitLayer,
			)
		}

		// Status pill.
		pill := ui.Row().Style(
			s.NoShrink(true),
			s.Align(s.Center),
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				hs := hsMemo.Get()
				col := colorsMemo.Get()
				pillPadX := float32(6)
				if !hs.IsGroup && !p.hasFilters {
					if px := rowPlanMemo.Get().PillPadX; px > 0 {
						pillPadX = px
					}
				}
				attrs := []s.Attr{
					s.Padding(1, pillPadX),
					tok.ToneSurfaceStyle(col.tone, false),
				}
				if tok.Traits.FlatRestingSurfaces {
					attrs = append(attrs, s.Background(tok.Surface.Canvas))
				}
				if hs.IsGroup || p.hasFilters {
					attrs = append(attrs, s.MaxWidth(s.Percent(28)))
				} else if maxW := rowPlanMemo.Get().StatusMaxWidth; maxW > 0 {
					attrs = append(attrs, s.MaxWidth(maxW))
				} else {
					attrs = append(attrs, s.MaxWidth(s.Auto))
				}
				return s.Of(attrs...)
			}),
		).IgnoreInput(splitLayer).Tooltip(func() string {
			if displayStatusMemo.Get() != readStatus() {
				return readStatus()
			}
			return ""
		}).TooltipTruncated().Hidden(func() bool { return !hsMemo.Get().ShowStatusPill })
		pill.Children(func() {
			renderToolCallRollText(
				statusSwap,
				func() s.Color { return colorsMemo.Get().tone.Text },
				false,
				nil,
				func(text string, ink s.Color, _ bool) ui.Element {
					return ui.Text(text).Style(
						s.FontSize(func() float32 { return tokens.Get().Typography.Micro }),
						s.FontWeight(s.Medium),
						s.TextColor(ink),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
				},
			)
		})

		// Elapsed duration readout.
		ui.Text(readElapsed).Style(
			s.FontFeatures("tnum"),
			s.TextAlign(s.End),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				hs := hsMemo.Get()
				elapsedMin := cardcore.MinElapsedReserve
				if !hs.IsGroup && !p.hasFilters {
					elapsedMin = rowPlanMemo.Get().ElapsedMinWidth
				}
				attrs := []s.Attr{
					s.Font(tok.Typography.MonoFont),
					s.FontSize(tok.Typography.Micro),
					s.TextColor(tok.Text.Muted),
				}
				if elapsedMin > 0 {
					attrs = append(attrs, s.MinWidth(elapsedMin), s.MaxWidth(s.Percent(35)))
				} else {
					attrs = append(attrs, s.MinWidth(0), s.MaxWidth(s.Auto))
				}
				return s.Of(attrs...)
			}),
		).IgnoreInput(splitLayer).TooltipTruncated().Hidden(func() bool { return readElapsed() == "" })

		// Optional HeaderMetadata slot (width tracked reactively via Size()).
		if o.HeaderMetadata != nil || o.HeaderMetadataFunc != nil {
			metadata := ui.Row().Style(
				s.NoShrink(true),
				s.Gap(4),
				s.Align(s.Center),
			).IgnoreInput(true).Hidden(func() bool { return readHeaderMetadata().fn == nil })
			metadata.Children(func() {
				mountVersionedSlot(readHeaderMetadata, metaDyn)
			})
			metaSize := metadata.Size()
			ui.Watch(func() float32 {
				if readHeaderMetadata().fn == nil {
					return 0
				}
				return cardcore.CeilNonNegWidth(metaSize.Get().Width)
			}, func(w, _ float32) {
				if alive && metadataWidthSig.Peek() != w {
					metadataWidthSig.Set(w)
				}
			})
		}

		// Status slot (16x16) with optional in-place TrailingAction and permanently
		// mounted settled-mark layer.
		revealAnim = mountToolHeaderStatusSlot(
			c, &alive, box, head,
			boxHovered, headHovered, trailingActive,
			hsMemo, visualBusyMemo, colorsMemo, readRetryField,
			handoff, statusLabelMemo,
			readTrailingAction, readStatusIcon, readStatusColor, readStatus,
			readFailed, readAttention, readSoftAttention, readFailureText,
			readResultMark, resultMarkDyn,
			actionOwnerVer,
			o.TrailingAction != nil || o.TrailingActionFunc != nil,
			splitLayer, env, syncUnavailable, armDisWatcher,
		)

		// Disclosure chevron (or 13x13 spacer when non-disclosable).
		if p.canEverDisclose {
			ui.Icon(func() *ui.SVG {
				useDown, _ := cardcore.DisclosureChevron(opennessReader.Get())
				if useDown {
					return icons.ChevronDown()
				}
				return icons.ChevronRight()
			}).Style(
				s.Width(13),
				s.Height(13),
				s.NoShrink(true),
				s.TextColor(func() s.Color { return colorsMemo.Get().chevronInk }),
				ui.LivePose(func() s.Transform {
					_, angle := cardcore.DisclosureChevron(opennessReader.Get())
					return s.Transform{Rotate: angle}
				}),
			).IgnoreInput(splitLayer).AccessHidden(true).Hidden(func() bool { return !discloseMemo.Get() })

			ui.Box().Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true).Hidden(discloseMemo.Get)
		} else {
			ui.Box().Style(s.Width(13), s.Height(13), s.NoShrink(true)).AccessHidden(true)
		}
	})

	return box, head
}

func renderToolCallSummary1(
	c *ui.Context,
	alive *bool,
	hsMemo ui.Reader[cardcore.HeaderState],
	rowPlanMemo ui.Reader[cardcore.RowPlan],
	colorsMemo ui.Reader[toolHeaderColors],
	tokens ui.Reader[*theme.Tokens],
	summarySwap *motion.TextSwapController,
	readOnOpenSummary func() func(),
	readOpenSummaryLabel func() string,
	readFailureText func() string,
	actionOwner ui.Reader[versionedOwner[actionOwnerKey]],
	env toolCallActivityEnv,
	syncUnavailable func() bool,
	splitLayer bool,
) {
	summaryRow := ui.Row().Style(
		s.Basis(0),
		s.Grow(1),
		s.MinWidth(0),
		s.Gap(6),
		s.Align(s.Center),
	).Hidden(func() bool { return rowPlanMemo.Get().HideSummary })
	if splitLayer {
		summaryRow.HitTest(filterStripHitTest)
	}
	summaryRow.TooltipTruncated()

	summaryRow.Children(func() {
		// Interactive clickable summary link vs passive summary text.
		interactiveMemo := ui.NewMemo(func() bool { return hsMemo.Get().InteractiveSummary })
		ui.Show(interactiveMemo.Get, func() {
			labelMemo := ui.NewMemo(func() string {
				if lbl := readOpenSummaryLabel(); lbl != "" {
					return lbl
				}
				return hsMemo.Get().Summary
			})
			btnHovered := ui.NewSignal(false).OwnedWrite()
			btnPressed := ui.NewSignal(false).OwnedWrite()
			btn := ui.ButtonBase().Style(
				s.MinWidth(0),
				s.Shrink(1),
				s.MinHeight(20),
				s.Padding(0),
				s.Align(s.Center),
				s.Cursor(s.CursorPointer),
				s.Radius(func() float32 { return tokens.Get().Radius.Small }),
			).Label(labelMemo).Tooltip(labelMemo)
			ui.Effect(func() {
				tokens.Get().ConfigureFocusRing(btn, false).FocusRingOffset(1)
			})
			btn.OnHover(func(in bool) {
				if !*alive {
					return
				}
				if btnHovered.Peek() != in {
					btnHovered.Set(in)
				}
				if !in && btnPressed.Peek() {
					btnPressed.Set(false)
				}
			})
			btn.OnFocus(func(in bool) {
				if *alive && !in && btnPressed.Peek() {
					btnPressed.Set(false)
				}
			})
			ui.Watch(func() bool {
				dis := env.ownDisabled.Get()
				hid := env.winHidden.Get()
				return dis || hid
			}, func(unavail, _ bool) {
				if *alive && unavail && btnPressed.Peek() {
					btnPressed.Set(false)
				}
			})
			linkActive := ui.NewMemo(func() bool {
				return btnHovered.Get() || (btn.Valid() && btn.FocusVisible())
			})
			linkColor := func() s.Color {
				tok := tokens.Get()
				if btnPressed.Get() || linkActive.Get() {
					return tok.Action.InlineHover
				}
				return tok.Action.InlineText
			}
			// Bind guarded click (real host/disclosure identity + secondary/middle capture + zero-frame disable + live callback hot-swap).
			bindGuardedClick(
				c,
				btn,
				alive,
				actionOwner,
				func(actionOwnerKey) bool {
					return ui.Untrack(hsMemo.Get).InteractiveSummary && ui.Untrack(readOnOpenSummary) != nil
				},
				syncUnavailable,
				func(actionOwnerKey) {
					if !ui.Untrack(hsMemo.Get).InteractiveSummary {
						return
					}
					if fn := ui.Untrack(readOnOpenSummary); fn != nil {
						fn()
					}
				},
				func(on bool) {
					if *alive && btnPressed.Peek() != on {
						btnPressed.Set(on)
					}
				},
			)
			btn.Children(func() {
				renderToolCallRollText(summarySwap, linkColor, false, nil, func(text string, col s.Color, ghost bool) ui.Element {
					txt := ui.Text(text).Style(
						s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
						s.TextColor(col),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
					)
					if !ghost {
						txt.Style(s.Underline(linkActive.Get))
					}
					return txt
				})
			})
		}, func() {
			wrap := renderToolCallRollText(
				summarySwap,
				func() s.Color { return colorsMemo.Get().summaryInk },
				false,
				nil,
				func(text string, col s.Color, _ bool) ui.Element {
					return ui.Text(text).Style(
						s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
						s.TextColor(col),
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
					).IgnoreInput(splitLayer)
				},
			)
			wrap.IgnoreInput(splitLayer).Hidden(func() bool { return hsMemo.Get().Summary == "" })
		})

		// DiffStats inline addition / deletion counts.
		diffRow := ui.Row().Style(
			s.NoShrink(true),
			s.Gap(4),
			s.Align(s.Center),
		).IgnoreInput(splitLayer).Hidden(func() bool { return !hsMemo.Get().HasDiffStats })
		diffRow.Children(func() {
			ui.Text(func() string { return rowPlanMemo.Get().DiffAddedText }).Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Diff.AddedText))
				}),
			).Hidden(func() bool { return rowPlanMemo.Get().DiffAddedText == "" })
			ui.Text(func() string { return rowPlanMemo.Get().DiffDeletedText }).Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.NoShrink(true),
				s.SingleLine(true),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Diff.DeletedText))
				}),
			).Hidden(func() bool { return rowPlanMemo.Get().DiffDeletedText == "" })
		})

		// Failure summary suffix.
		ui.Text("·").Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}),
		).IgnoreInput(splitLayer).Hidden(func() bool {
			hs := hsMemo.Get()
			return !hs.ShowFailure || (hs.Summary == "" && !hs.HasDiffStats)
		})
		ui.Text(readFailureText).Style(
			s.FontWeight(s.Medium),
			s.NoShrink(true),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Status.Danger.Text))
			}),
		).IgnoreInput(splitLayer).Hidden(func() bool { return !hsMemo.Get().ShowFailure })
	})
}

func renderToolGroupSummary1(
	hsMemo ui.Reader[cardcore.HeaderState],
	readFailureText func() string,
	compactGroupMemo ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	hasFilters bool,
	filters func(),
	splitLayer bool,
) {
	countRow := ui.Row().Style(
		s.Padding(1.5, 6),
		s.MinWidth(0),
		s.Gap(4),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			hs := hsMemo.Get()
			metrics := cardcore.ResolveGroupSummaryMetrics(hasFilters, hs.ShowFailure, compactGroupMemo.Get())
			attrs := []s.Attr{
				s.Radius(tok.Radius.Small),
				s.Background(tok.Surface.Inset),
				s.MaxWidth(s.Percent(metrics.CountMaxPct)),
			}
			if tok.Traits.StrokeElevation {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Subtle))
			} else {
				attrs = append(attrs, s.BorderWidth(0))
			}
			return s.Of(attrs...)
		}),
	).IgnoreInput(splitLayer).Tooltip(func() string {
		hs := hsMemo.Get()
		if hs.ShowFailure {
			return hs.FullSummary
		}
		return hs.Summary
	}).Hidden(func() bool {
		hs := hsMemo.Get()
		return hs.Summary == "" && !hs.ShowFailure
	})

	countRow.Children(func() {
		ui.Text(func() string { return hsMemo.Get().Summary }).Style(
			s.FontWeight(s.Medium),
			s.FontFeatures("tnum"),
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Tertiary))
			}),
		).Hidden(func() bool { return hsMemo.Get().Summary == "" })

		ui.Text("·").Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Text.Muted))
			}),
		).Hidden(func() bool {
			hs := hsMemo.Get()
			return !hs.ShowFailure || hs.Summary == ""
		})

		ui.Text(readFailureText).Style(
			s.FontWeight(s.Semibold),
			s.FontFeatures("tnum"),
			s.NoShrink(true),
			s.SingleLine(true),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tok.Status.Danger.Text))
			}),
		).Hidden(func() bool { return !hsMemo.Get().ShowFailure })
	})

	if filters != nil {
		filters()
	} else {
		ui.Spacer()
	}
}

func mountToolHeaderStatusSlot(
	c *ui.Context,
	alive *bool,
	box, head ui.Element,
	boxHovered, headHovered, trailingActive *ui.Signal[bool],
	hsMemo ui.Reader[cardcore.HeaderState],
	visualBusyMemo ui.Reader[bool],
	colorsMemo ui.Reader[toolHeaderColors],
	readRetryField func() bool,
	handoff *toolCallStatusHandoff,
	statusLabelMemo ui.Reader[string],
	readTrailingAction func() *ToolCallAction,
	readStatusIcon func() *ui.SVG,
	readStatusColor func() s.Color,
	readStatus func() string,
	readFailed func() bool,
	readAttention func() bool,
	readSoftAttention func() bool,
	readFailureText func() string,
	readResultMark func() versionedSlot,
	resultMarkDyn bool,
	actionOwner ui.Reader[versionedOwner[actionOwnerKey]],
	canHaveTrailing bool,
	splitLayer bool,
	env toolCallActivityEnv,
	syncUnavailable func() bool,
	armDisWatcher func(),
) *ui.Animated {
	tokens := env.tokens

	revealAnim := ui.NewAnimated(0, toolCallHoverMotion)
	ui.OnCleanup(revealAnim.Stop)

	var revealState cardcore.TrailingRevealState
	if canHaveTrailing {
		type revealIn struct {
			hasTrailing bool
			wantReveal  bool
			instant     bool
			reduced     bool
		}
		ui.Watch(func() revealIn {
			hs := hsMemo.Get()
			dis := env.ownDisabled.Get()
			rowHovered := !dis && (headHovered.Get() || boxHovered.Get())
			headFocusVis := head.Valid() && head.FocusVisible()
			want := hs.HasTrailing && !dis && (rowHovered || headFocusVis || trailingActive.Get())
			return revealIn{
				hasTrailing: hs.HasTrailing,
				wantReveal:  want,
				instant:     env.paused(),
				reduced:     env.reduced.Get(),
			}
		}, func(in, _ revealIn) {
			if !*alive {
				return
			}
			if !in.hasTrailing {
				snapAnimated(revealAnim, 0)
				return
			}
			target, jump := revealState.Step(in.wantReveal, in.instant || env.syncDisabled(), in.reduced)
			if jump {
				snapAnimated(revealAnim, target)
			} else if revealAnim.Target() != target || (ui.Untrack(revealAnim.Settled) && revealAnim.Peek() != target) {
				revealAnim.Animate(target, toolCallHoverMotion)
				armDisWatcher()
			}
		})
	}

	slot := ui.Box().Style(
		s.Width(16),
		s.Height(16),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	if canHaveTrailing {
		if splitLayer {
			slot.HitTest(filterStripHitTest)
		}
		slot.IgnoreInput(func() bool { return splitLayer && !hsMemo.Get().HasTrailing })
		slot.AccessHidden(func() bool { return !hsMemo.Get().HasTrailing })
		slot.Tooltip(func() string {
			if hsMemo.Get().HasTrailing {
				return ""
			}
			return statusLabelMemo.Get()
		})
	} else {
		slot.IgnoreInput(splitLayer).AccessHidden(true).Tooltip(statusLabelMemo.Get)
	}

	slot.Children(func() {
		if canHaveTrailing {
			hasTrailingMemo := ui.NewMemo(func() bool { return hsMemo.Get().HasTrailing })
			ui.Show(hasTrailingMemo.Get, func() {
				tipFn := func() string {
					if a := readTrailingAction(); a != nil {
						if a.Tooltip != "" {
							return a.Tooltip
						}
						return a.Label
					}
					return ""
				}
				labelFn := func() string {
					if a := readTrailingAction(); a != nil {
						return a.Label
					}
					return ""
				}
				descFn := func() string {
					if a := readTrailingAction(); a != nil {
						return a.Description
					}
					return ""
				}
				iconFn := func() *ui.SVG {
					if a := readTrailingAction(); a != nil {
						return a.Icon
					}
					return nil
				}

				actHovered := ui.NewSignal(false).OwnedWrite()
				actFocused := ui.NewSignal(false).OwnedWrite()
				actPressed := ui.NewSignal(false).OwnedWrite()
				ui.Watch(func() bool {
					return !env.ownDisabled.Get() && (actHovered.Get() || actFocused.Get() || actPressed.Get())
				}, func(v, _ bool) {
					if *alive && trailingActive.Peek() != v {
						trailingActive.Set(v)
					}
				})
				ui.OnCleanup(func() {
					if *alive && trailingActive.Peek() {
						trailingActive.Set(false)
					}
				})

				act := button.Button(tipFn, button.Options{
					Style: button.Style{
						Variant:          button.Quiet,
						Size:             button.Small,
						IconOnly:         true,
						ReduceMotionFunc: env.reduced.Get,
					},
					IconFunc: iconFn,
					Progress: true,
				})
				act.Style(
					s.Position(s.Absolute),
					s.Top(s.Offset(-3)),
					s.InsetStart(s.Offset(-3)),
					s.Width(22),
					s.Height(22),
					s.ZIndex(1),
					s.Cursor(s.CursorPointer),
					ui.LiveOpacity(revealAnim),
					s.Dynamic(func() s.Attr {
						if env.ownDisabled.Get() {
							return s.Attr{}
						}
						tok := tokens.Get()
						focused := actFocused.Get()
						if (act.Valid() && act.FocusVisible()) || focused {
							return s.TextColor(tok.Text.Primary)
						}
						if !actHovered.Get() && !actPressed.Get() {
							return s.TextColor(tok.Text.Secondary)
						}
						return s.Attr{}
					}),
				).Label(labelFn).Description(descFn).Tooltip(tipFn).FocusRingOffset(-1)

				act.OnHover(func(in bool) {
					if !*alive {
						return
					}
					if actHovered.Peek() != in {
						actHovered.Set(in)
					}
					if !in && actPressed.Peek() {
						actPressed.Set(false)
					}
				})
				act.OnFocus(func(in bool) {
					if !*alive {
						return
					}
					if actFocused.Peek() != in {
						actFocused.Set(in)
					}
					if !in && actPressed.Peek() {
						actPressed.Set(false)
					}
				})
				ui.Watch(func() bool {
					dis := env.ownDisabled.Get()
					hid := env.winHidden.Get()
					return dis || hid
				}, func(unavail, _ bool) {
					if *alive && unavail && actPressed.Peek() {
						actPressed.Set(false)
					}
				})

				bindGuardedClick(
					c,
					act,
					alive,
					actionOwner,
					func(actionOwnerKey) bool {
						if !ui.Untrack(hsMemo.Get).HasTrailing {
							return false
						}
						a := ui.Untrack(readTrailingAction)
						return a != nil && a.OnClick != nil && a.Icon != nil
					},
					syncUnavailable,
					func(actionOwnerKey) {
						if !ui.Untrack(hsMemo.Get).HasTrailing {
							return
						}
						if a := ui.Untrack(readTrailingAction); a != nil && a.OnClick != nil && a.Icon != nil {
							a.OnClick()
						}
					},
					func(on bool) {
						if *alive && actPressed.Peek() != on {
							actPressed.Set(on)
						}
					},
				)
			})
		}

		// Status mark layer (busy arc + status handoff + permanently mounted settled mark).
		markLayer := ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0),
			s.InsetStart(0),
			s.Width(16),
			s.Height(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			ui.LiveOpacity(func() float32 {
				r := revealAnim.Get()
				if r <= 0 {
					return 1
				}
				op, _ := cardcore.MarkLayerTransform(r)
				return op
			}),
			ui.LivePose(func() s.Transform {
				r := revealAnim.Get()
				if r <= 0 {
					return s.Transform{}
				}
				_, sc := cardcore.MarkLayerTransform(r)
				return s.Transform{Scale: sc}
			}),
		).IgnoreInput(true).AccessHidden(true)

		markLayer.Children(func() {
			mountBusyStatusArc(visualBusyMemo, readRetryField, env)
			mountToolCallStatusSlot(handoff, visualBusyMemo, tokens, func() {
				renderToolSettledMark1(
					hsMemo, colorsMemo, tokens,
					readStatusIcon, readStatusColor, readStatus,
					readFailed, readAttention, readSoftAttention, readFailureText,
					readResultMark, resultMarkDyn,
				)
			})
		})
	})
	return revealAnim
}

func renderToolSettledMark1(
	hsMemo ui.Reader[cardcore.HeaderState],
	colorsMemo ui.Reader[toolHeaderColors],
	tokens ui.Reader[*theme.Tokens],
	readStatusIcon func() *ui.SVG,
	readStatusColor func() s.Color,
	readStatus func() string,
	readFailed func() bool,
	readAttention func() bool,
	readSoftAttention func() bool,
	readFailureText func() string,
	readResultMark func() versionedSlot,
	resultMarkDyn bool,
) {
	type markKey struct {
		kind      cardcore.SettledMarkKind
		resultVer uint64
	}
	keyMemo := ui.NewMemo(func() markKey {
		hs := hsMemo.Get()
		rm := readResultMark()
		sc := resolveColor(tokens.Get(), readStatusColor())
		kind := cardcore.ResolveSettledMark(
			hs.Success,
			rm.fn != nil,
			readStatusIcon() != nil,
			readFailed(),
			readAttention(),
			readSoftAttention(),
			readFailureText() != "",
			sc.A != 0,
			readStatus() != "",
		)
		var ver uint64
		if kind == cardcore.SettledMarkResult && resultMarkDyn {
			ver = rm.ver
		}
		return markKey{kind: kind, resultVer: ver}
	})

	ui.DynamicOn(keyMemo.Get, func(k markKey) {
		switch k.kind {
		case cardcore.SettledMarkResult:
			if fn := ui.Untrack(readResultMark).fn; fn != nil {
				fn()
			}
		case cardcore.SettledMarkStatusIcon:
			iconCanvas := ui.Box().Style(
				s.Width(13),
				s.Height(13),
			).AccessHidden(true)
			iconCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				svg := ui.Untrack(readStatusIcon)
				if svg == nil {
					return
				}
				tok := resolvePaintTokens(p.Theme(), tokens.Peek())
				ink := resolvePaintStatusToneMark(p, tok, ui.Untrack(readFailed), ui.Untrack(readAttention), ui.Untrack(readStatusColor))
				p.Icon(svg, r, ink)
			})
			type statusIconWatchKey struct {
				svg  *ui.SVG
				mark s.Color
			}
			initIconWatch := false
			ui.Watch(func() statusIconWatchKey {
				return statusIconWatchKey{svg: readStatusIcon(), mark: colorsMemo.Get().tone.Mark}
			}, func(_, _ statusIconWatchKey) {
				if initIconWatch && iconCanvas.Valid() {
					iconCanvas.Repaint()
				}
				initIconWatch = true
			})
		case cardcore.SettledMarkSoftAttentionDot:
			// Subdued amber indicator dot for deferrable/optional questions
			// without escalating the card surface or status pill to warning.
			ui.Box().Style(
				s.Width(7),
				s.Height(7),
				s.Radius(theme.RadiusPill),
				s.Background(func() s.Color {
					tok := tokens.Get()
					return tok.Status.Warning.Mark.Mix(tok.Text.Muted, .32)
				}),
			)
		case cardcore.SettledMarkStatusColorDot:
			dotCanvas := ui.Box().Style(
				s.Width(7),
				s.Height(7),
			)
			dotCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := resolvePaintTokens(p.Theme(), tokens.Peek())
				ink := resolvePaintStatusToneMark(p, tok, ui.Untrack(readFailed), ui.Untrack(readAttention), ui.Untrack(readStatusColor))
				p.Fill(r, ink, min(r.W, r.H)/2)
			})
			initDotWatch := false
			ui.Watch(func() s.Color {
				return colorsMemo.Get().tone.Mark
			}, func(_, _ s.Color) {
				if initDotWatch && dotCanvas.Valid() {
					dotCanvas.Repaint()
				}
				initDotWatch = true
			})
		case cardcore.SettledMarkUnknownIcon:
			ui.Icon(icons.CircleDashed()).Style(
				s.Width(13),
				s.Height(13),
				s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
			).AccessHidden(true)
		case cardcore.SettledMarkSessionWaiting:
			status.SessionStatusDot(status.SessionStatusOptions{Tone: status.SessionWaiting, LabelFunc: readStatus}).AccessHidden(true)
		case cardcore.SettledMarkSessionError:
			status.SessionStatusDot(status.SessionStatusOptions{Tone: status.SessionError, LabelFunc: readStatus}).AccessHidden(true)
		default:
			status.SessionStatusDot(status.SessionStatusOptions{Tone: status.SessionIdle, LabelFunc: readStatus}).AccessHidden(true)
		}
	})
}

func resolvePaintStatusToneMark(p *ui.Painter, tok *theme.Tokens, failed, attention bool, statusColor s.Color) s.Color {
	switch {
	case failed:
		return tok.Status.Danger.Mark
	case attention:
		return tok.Status.Warning.Mark
	default:
		if sc := resolvePainterColor(p, tok, statusColor); sc.A != 0 {
			return tok.ToneFromSeed(sc).Mark
		}
		return tok.Status.Neutral.Mark
	}
}
