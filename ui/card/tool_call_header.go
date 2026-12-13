package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ToolCallHeader builds the shared single-line tool heading for hosts that
// compose their own body or adjacent action. A non-nil expanded signal (or
// ExpandedFunc) enables disclosure. The returned element can be focused
// directly when OnOpenSummary, TrailingAction, ResultMark, and their reactive
// *Func overrides are all nil.
func ToolCallHeader(expanded *ui.Signal[bool], o ToolCallOptions) ui.Element {
	c := ui.Current()
	expReader := trackExpansion(expanded, o.ExpandedFunc)
	readOwnDisabled, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	box, _ := buildToolCallHeader(toolCallHeaderParams{
		hasStateOwner:        false,
		activityOnParent:     false,
		expandedReader:       expReader,
		actionOwnerVersioned: expReader.owner,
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

type toolCallHeaderParams struct {
	c                    *ui.Context
	hasStateOwner        bool
	activityOnParent     bool
	standalone           bool
	standaloneReduce     ui.Reader[bool]
	expandedReader       expansion
	actionOwnerVersioned ui.Reader[mount.Owner[*ui.Signal[bool]]]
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

func buildToolCallHeader(p toolCallHeaderParams) (box, head ui.Element) {
	alive := true
	ui.OnCleanup(func() { alive = false })

	// Fix the layer structure for the lifetime of the header. Optional actions
	// can then come and go without reparenting the status slot or ResultMark.
	o := &p.o
	actions := newToolHeaderActions(o, p.actionOwnerVersioned)
	split := p.hasFilters || (p.canEverDisclose && (p.hasStateOwner || actions.canHaveTrailing ||
		o.OnOpenSummary != nil || o.OnOpenSummaryFunc != nil || o.ResultMark != nil || o.ResultMarkFunc != nil))
	box, head, face, env := p.mountLayers(split)

	readMode := p.modeFunc
	if readMode == nil {
		mode := p.mode
		readMode = func() cardcore.HeadMode { return mode }
	}
	receipt := newToolHeaderStatus(o, p.failureText)
	readDiffStats, _ := readers.Optional(o.DiffStats, o.DiffStatsFunc)
	readExpandedSummary, _ := readers.Option(o.ExpandedSummary, o.ExpandedSummaryFunc)
	readRetry, _ := readers.Option(o.RetryField, o.RetryFieldFunc)
	state := p.headerState(env.tokens, receipt, actions, readMode, readExpandedSummary, readDiffStats)
	visualBusy := ui.NewMemo(func() bool { return state.Get().VisualBusy })
	disclose := ui.NewMemo(func() bool { return state.Get().Disclose })
	hovered, rowHovered := bindToolHeaderHover(box, head, &alive, split, p.hasFilters, state, env.ownDisabled)
	if p.canEverDisclose {
		p.bindDisclosure(head, &alive, env, disclose, split)
	}

	readName, _ := readers.Option(o.Name, o.NameFunc)
	readElapsed, _ := readers.Option(o.Elapsed, o.ElapsedFunc)
	statusLabel := receipt.bindLabel(head, env.c, state, readName, readElapsed)
	colors, paintIconInk := toolHeaderPalette(o, receipt, env.tokens, state, hovered, readRetry)

	anim := newToolHeaderMotion(&alive, env.syncDisabled)
	openness := anim.bindChevron(env, p.expandedReader, p.openness)
	radius := func(showingDetail bool) s.Attr {
		tok := env.tokens.Get()
		r := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
		if cardcore.SquareHeadBottomCorners(readMode(), openness.Get(), showingDetail) {
			return s.Radius(r, r, 0, 0)
		}
		return s.Radius(r, r, r, r)
	}
	styleToolHeader(head, env, state, hovered, radius)
	mountToolHeaderActivity(head, o, p.activityOnParent, state, visualBusy, readRetry, env)

	readIcon, _ := readers.Option(o.Icon, o.IconFunc)
	readNameWidth, _ := readers.Option(o.NameWidth, o.NameWidthFunc)
	readCompactStatus, _ := readers.Option(o.CompactStatus, o.CompactStatusFunc)
	metadata := newToolHeaderMetadata(o)
	// Size reports the pre-transform box, so visual scaling cannot change compression.
	boxSize := box.Size()
	available := func() float32 { return resolveAvailableWidth(env.c, boxSize) }
	layout := toolHeaderLayout{
		state: state, split: split, hasFilters: p.hasFilters,
		compactGroup: ui.NewMemo(func() bool {
			return state.Get().IsGroup && cardcore.IsNarrowGroup(available())
		}),
		row: makeRowPlanMemo(
			env.c, env.tokens, available, readName, readNameWidth, readIcon,
			func() string { return state.Get().Summary },
			receipt.text, readCompactStatus, readElapsed,
			func() bool { return state.Get().ShowStatusPill },
			metadata.present, metadata.measuredWidth, readDiffStats,
			func() bool { return state.Get().HasDiffStats },
			func() bool { return state.Get().ShowFailure }, receipt.failure,
		),
	}
	displayStatus := layout.displayStatus(receipt.text)
	singleCall := !p.hasFilters && p.mode == cardcore.HeadCall && p.modeFunc == nil
	anim.bindHandoff(env, state, receipt, colors, readExpandedSummary)
	anim.bindText(box, env, state, colors, displayStatus, singleCall)

	layout.styleFace(face, radius)
	face.Children(func() {
		icon := layout.mountIcon(readIcon, colors, paintIconInk, visualBusy, rowHovered, env)
		layout.mountName(readName, readNameWidth, colors, env)
		if singleCall {
			layout.mountCallSummary(colors, anim.summary, actions, receipt.failure, env)
		} else {
			layout.mountGroupSummary(receipt.failure, env.tokens, p.filters)
		}
		pill := layout.mountPill(colors, env.tokens, anim.status)
		if singleCall && (o.Icon != nil || o.IconFunc != nil) {
			layout.compactTooltip(head, icon, layout.hideName, readName)
		}
		if singleCall && (o.CompactStatus != "" || o.CompactStatusFunc != nil) {
			layout.compactTooltip(head, pill, func() bool {
				return displayStatus.Get() != receipt.text()
			}, receipt.text)
		}
		layout.mountElapsed(readElapsed, env.tokens)
		metadata.mount(&alive)

		var trailing func()
		if actions.canHaveTrailing {
			active := ui.NewSignal(false).OwnedWrite()
			anim.bindReveal(env, state, head, rowHovered, active)
			trailing = func() { actions.mountTrailing(&alive, env, state, active, anim.reveal) }
		}
		mountToolHeaderStatusSlot(state, statusLabel, split, anim.reveal, trailing, func() {
			mountBusyStatusArc(visualBusy, readRetry, env)
			mountToolCallStatusSlot(anim.handoff, visualBusy, env.tokens, func() {
				receipt.mountSettledMark(state, colors, env.tokens)
			})
		})
		mountToolHeaderChevron(p.canEverDisclose, disclose, openness, colors, split)
	})
	return box, head
}

func (p *toolCallHeaderParams) headerState(
	tokens ui.Reader[*theme.Tokens],
	receipt *toolHeaderStatus,
	actions *toolHeaderActions,
	readMode func() cardcore.HeadMode,
	readExpandedSummary func() string,
	readDiffStats func() (ToolCallDiffStats, bool),
) ui.Reader[*cardcore.HeaderState] {
	o := &p.o
	readSummary := readers.Live(o.Summary, o.SummaryFunc)
	readHideStatusText := readers.Live(o.HideStatusText, o.HideStatusTextFunc)
	readDetail, _ := readers.SlotSource(o.Detail, o.DetailFunc)
	expanded, openness := p.expandedReader, p.openness
	suppressBusy, hasFilters, hasOwner := p.suppressBusy, p.hasFilters, p.hasStateOwner
	return ui.NewMemoFunc(func() *cardcore.HeaderState {
		exp := expanded.Get()
		ds, hasDS := readDiffStats()
		openVal := float32(-1)
		if openness != nil {
			openVal = openness.Get()
		}
		value := cardcore.ResolveHeaderState(cardcore.HeaderStateInput{
			Mode:             readMode(),
			SuppressBusy:     suppressBusy != nil && suppressBusy(),
			Busy:             receipt.busy(),
			Attention:        receipt.attention(),
			SoftAttention:    receipt.softAttention(),
			Failed:           receipt.failed(),
			Succeeded:        receipt.succeeded(),
			HideStatusText:   readHideStatusText(),
			HasExpanded:      exp != nil,
			Expanded:         exp != nil && exp.Get(),
			HasDetail:        readDetail().Build != nil,
			HasFilters:       hasFilters,
			HasStateOwner:    hasOwner,
			HasOnOpenSummary: actions.openSummary() != nil,
			HasTrailing:      actions.trailing() != nil,
			HasResultMark:    receipt.resultMark().Build != nil,
			HasStatusIcon:    receipt.icon() != nil,
			HasStatusColor:   paintutil.TokenColor(tokens.Get(), receipt.color()).A != 0,
			HasDiffStats:     hasDS && cardcore.HasDiffStats(ds.Added, ds.Deleted),
			Openness:         openVal,
			Summary:          readSummary(),
			ExpandedSummary:  readExpandedSummary(),
			Status:           receipt.text(),
			FailureText:      receipt.failure(),
		})
		return &value
	}, func(a, b *cardcore.HeaderState) bool { return *a == *b })
}

func (p *toolCallHeaderParams) mountLayers(split bool) (box, head, face ui.Element, env toolCallActivityEnv) {
	if split {
		box = ui.Box().Style(
			s.Columns(s.Repeat(1, s.Fr(1))),
			s.Width(s.Fill),
			s.MinWidth(0),
		)
	} else {
		box = ui.Row()
		if p.canEverDisclose {
			box.Focusable().Role(ui.RoleDisclosure)
		}
	}
	env = p.headerEnv(box, split)
	if !split {
		return box, box, box, env
	}
	box.Children(func() {
		head = ui.Row().Style(s.ColumnStart(1), s.RowStart(1))
		if p.canEverDisclose {
			head.Focusable().Role(ui.RoleDisclosure)
		}
		face = ui.Row().Style(s.ColumnStart(1), s.RowStart(1)).HitTest(filterStripHitTest)
		if p.standalone {
			disableLayer(head, p.ownDisabled, p.disOptDyn)
			disableLayer(face, p.ownDisabled, p.disOptDyn)
		}
	})
	return box, head, face, env
}

func (p *toolCallHeaderParams) headerEnv(box ui.Element, split bool) toolCallActivityEnv {
	if !p.standalone {
		// A visible body should not keep a scrolled-off header running.
		env := p.env
		env.inView = box.InView(ui.InViewOptions{})
		return env
	}
	c, disabled := p.c, p.ownDisabled
	probe := cardHost(box, disabled, p.disOptDyn)
	if !split && (p.disOptDyn || p.o.Disabled) {
		// The returned row must accept Focus and an independent Disabled binding.
		// A disclosure combines both reasons for ignoring input in bindDisclosure.
		if !p.canEverDisclose {
			if p.disOptDyn {
				box.IgnoreInput(disabled)
			} else {
				box.IgnoreInput(true)
			}
		}
		box.Style(s.Opacity(func() float32 {
			if disabled() && !probe.IsDisabledSync() {
				return 0.45
			}
			return 1
		}))
	}
	return newToolActivity(c, box, probe, disabled, p.standaloneReduce)
}

type toolHeaderColors struct {
	tone       theme.Tone
	iconInk    s.Color
	nameInk    s.Color
	chevronInk s.Color
	summaryInk s.Color
	busyInk    s.Color
}

// Style keys and canvas draws use the same precedence rules. Resolve symbolic
// colors again at paint time when the native theme can be ahead of the probe.
func toolHeaderPalette(
	o *ToolCallOptions, receipt *toolHeaderStatus, tokens ui.Reader[*theme.Tokens],
	state ui.Reader[*cardcore.HeaderState], hovered ui.Reader[bool], readRetry func() bool,
) (ui.Reader[*toolHeaderColors], func(*ui.Painter, *theme.Tokens) s.Color) {
	readIconColor := readers.Live(o.IconColor, o.IconColorFunc)
	readIconTone := readers.Live(o.IconTone, o.IconToneFunc)
	readIconTint := readers.Live(o.IconTint, o.IconTintFunc)
	readBusyIconAccent := readers.Live(o.BusyIconAccent, o.BusyIconAccentFunc)
	resolve := func(pt *ui.Painter, tok *theme.Tokens) (cardcore.HeaderPresentation, s.Color, s.Color) {
		hs := state.Get()
		ic := paintutil.PainterColor(pt, tok, readIconColor())
		sc := paintutil.PainterColor(pt, tok, receipt.color())
		tone, tint := readIconTone(), readIconTint()
		if ic.A == 0 && tone != ToolIconNeutral {
			ic = toolIconTint(*tok, tone, tint)
		}
		pres := cardcore.ResolveHeaderPresentation(cardcore.HeaderPresentationInput{
			Failed:         receipt.failed(),
			Attention:      receipt.attention(),
			HasStatusColor: sc.A != 0,
			HasIconColor:   ic.A != 0,
			BusyIconAccent: readBusyIconAccent(),
			Hovered:        hovered.Get(),
			ShowingDetail:  hs.ShowingDetail,
			VisualBusy:     hs.VisualBusy,
			Retry:          readRetry(),
		})
		return pres, ic, sc
	}
	colors := ui.NewMemoFunc(func() *toolHeaderColors {
		tok := tokens.Get()
		pres, ic, sc := resolve(nil, tok)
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
		busyInk := tok.Status.Info.Mark
		if pres.RetryBusyInk {
			busyInk = tok.Text.Muted
		}
		value := toolHeaderColors{
			tone:       tone,
			iconInk:    toolHeaderIconInk(tok, pres.IconInk, ic),
			nameInk:    nameInk,
			chevronInk: chevronInk,
			summaryInk: tok.Text.Tertiary,
			busyInk:    busyInk,
		}
		return &value
	}, func(a, b *toolHeaderColors) bool { return *a == *b })
	paint := func(pt *ui.Painter, tok *theme.Tokens) s.Color {
		var ink s.Color
		readers.Untrack(func() {
			pres, ic, _ := resolve(pt, tok)
			ink = toolHeaderIconInk(tok, pres.IconInk, ic)
		})
		return ink
	}
	return colors, paint
}

func toolHeaderIconInk(tok *theme.Tokens, role cardcore.HeaderIconInkRole, ic s.Color) s.Color {
	switch role {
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
