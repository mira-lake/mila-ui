package toolcall

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/cardcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	zeroHeaderState   cardcore.HeaderState
	zeroHeaderColors  toolHeaderColors
	zeroRowPlan       cardcore.RowPlan
	zeroCallFramePlan cardcore.CallFramePlan
)

func headerStateOf(r ui.Reader[*cardcore.HeaderState]) *cardcore.HeaderState {
	if v := r.Get(); v != nil {
		return v
	}
	return &zeroHeaderState
}

func headerColorsOf(r ui.Reader[*toolHeaderColors]) *toolHeaderColors {
	if v := r.Get(); v != nil {
		return v
	}
	return &zeroHeaderColors
}

func rowPlanOf(r ui.Reader[*cardcore.RowPlan]) *cardcore.RowPlan {
	if v := r.Get(); v != nil {
		return v
	}
	return &zeroRowPlan
}

func callFramePlanOf(r ui.Reader[*cardcore.CallFramePlan]) *cardcore.CallFramePlan {
	if v := r.Get(); v != nil {
		return v
	}
	return &zeroCallFramePlan
}

type toolCallHeaderParams struct {
	c                *ui.Context
	activityOnParent bool
	expanded         *ui.Signal[bool]
	openness         ui.Reader[float32]
	mode             cardcore.HeadMode
	suppressBusy     func() bool
	failureText      prop.Text
	hasFilters       bool
	hasActiveFilters ui.Reader[bool]
	compactGroup     ui.Reader[bool]
	filters          func()
	o                Options
	env              toolCallActivityEnv
}

func buildToolCallHeader(p toolCallHeaderParams) (box, head ui.Element) {
	alive := true
	ui.OnCleanup(func() { alive = false })

	// Fix the layer structure for the lifetime of the header. Optional actions
	// can then come and go without reparenting the status slot or ResultMark.
	o := &p.o
	actions := newToolHeaderActions(o)
	canDisclose := p.expanded != nil
	split := p.hasFilters || canDisclose
	box, head, face, env := p.mountLayers(split, canDisclose)

	receipt := newToolHeaderStatus(o, p.failureText)
	state := p.headerState(env.tokens, receipt, actions)
	visualBusy := ui.NewMemo(func() bool { return headerStateOf(state).VisualBusy })
	hovered, rowHovered := bindToolHeaderHover(box, head, &alive, split, p.hasFilters, state, env.disabled)
	if canDisclose {
		p.bindDisclosure(box, head, env)
		actions.disclosure = new(mount.HandoffOnRemoval)
		actions.disclosure.Bind(head)
	}

	statusLabel := receipt.bindLabel(head, p.c, state, o.Name, o.Elapsed)
	colors, paintIconInk := toolHeaderPalette(o, receipt, env.tokens, state, hovered)

	anim := newToolHeaderMotion(&alive)
	openness := anim.bindChevron(env, p.expanded, p.openness)
	mode := p.mode
	radius := func(showingDetail bool) s.Attr {
		tok := env.tokens.Get()
		r := theme.NestedRadius(tok.Radius.Card, theme.BorderWidthBase)
		if cardcore.SquareHeadBottomCorners(mode, openness.Get(), showingDetail) {
			return s.Radius(r, r, 0, 0)
		}
		return s.Radius(r, r, r, r)
	}
	styleToolHeader(head, env, state, hovered, radius)
	mountToolHeaderActivity(head, o, p.activityOnParent, state, visualBusy, env)

	metadata := newToolHeaderMetadata(o.HeaderMetadata)
	// Size reports the pre-transform box, so visual scaling cannot change compression.
	boxSize := box.Size()
	available := func() float32 { return resolveAvailableWidth(p.c, boxSize) }
	layout := toolHeaderLayout{
		state: state, split: split, hasFilters: p.hasFilters,
		hasActiveFilters: p.hasActiveFilters,
		compactGroup:     p.compactGroup,
		row: makeRowPlanMemo(
			p.c, env.tokens, available, o.Name, o.NameWidth, o.Icon != nil,
			func() string { return headerStateOf(state).Summary },
			o.Status, o.CompactStatus, o.Elapsed,
			func() bool { return headerStateOf(state).ShowStatusPill },
			metadata != nil,
			func() float32 { return metadata.measuredWidth() },
			o.DiffStats,
			func() bool { return headerStateOf(state).HasDiffStats },
		),
	}
	displayStatus := layout.displayStatus(o.Status)
	singleCall := !p.hasFilters && p.mode == cardcore.HeadCall
	anim.bindHandoff(env, state, receipt, colors, o.ExpandedSummary)
	anim.bindText(box, env, state, colors, displayStatus, singleCall)

	layout.styleFace(face, radius)
	if singleCall {
		// The final compression stage keeps rigid readouts mounted.
		face.Style(s.Overflow(s.ClipX))
	}
	iconHovered := ui.NewMemo(func() bool {
		hs := headerStateOf(state)
		return rowHovered.Get() && (hs.Disclose || hs.InteractiveSummary || hs.HasTrailing || o.Actions != nil || p.hasFilters || hs.VisualBusy)
	})
	face.Children(func() {
		icon := layout.mountIcon(o.Icon, colors, paintIconInk, visualBusy, iconHovered, env)
		layout.mountName(o.Name, o.NameWidth, colors, env)
		if singleCall {
			layout.mountCallSummary(colors, anim.summary, actions, env)
		} else {
			layout.mountGroupSummary(head, p.failureText, env.tokens, p.filters)
		}
		pill := layout.mountPill(colors, env.tokens, anim.status)
		if singleCall && o.Icon != nil && o.Name != nil {
			layout.compactTooltip(head, icon, func() bool { return layout.hideName() }, o.Name)
		}
		if singleCall && o.CompactStatus != nil && o.Status != nil {
			layout.compactTooltip(head, pill, func() bool {
				return displayStatus.Get() != receipt.readText()
			}, o.Status)
		}
		metadata.mount(&alive)
		layout.mountElapsed(o.Elapsed, env.tokens)

		var trailing func()
		if actions.canHaveTrailing {
			active := ui.NewSignal(false).OwnedWrite()
			anim.bindReveal(env, state, head, rowHovered, active)
			trailing = func() { actions.mountTrailing(&alive, env, state, active, anim.reveal) }
		}
		slot := mountToolHeaderStatusSlot(state, split, anim.reveal, trailing, func() {
			mountBusyStatusArc(visualBusy, o.RetryField, env)
			mountToolCallStatusSlot(anim.handoff, visualBusy, env.tokens, func() {
				receipt.mountSettledMark(state, colors, env.tokens)
			})
		})
		layout.compactTooltip(head, slot, func() bool {
			return !headerStateOf(state).HasTrailing && statusLabel.Get() != ""
		}, statusLabel.Get)
		mountToolHeaderChevron(canDisclose, openness, colors, split)
	})
	return box, head
}

func (p *toolCallHeaderParams) headerState(
	tokens ui.Reader[*theme.Tokens],
	receipt *toolHeaderStatus,
	actions *toolHeaderActions,
) ui.Reader[*cardcore.HeaderState] {
	o := &p.o
	expanded, openness := p.expanded, p.openness
	mode, suppressBusy, hasFilters := p.mode, p.suppressBusy, p.hasFilters
	hasDetail := o.Detail != nil
	hasOnOpenSummary := actions.openSummary != nil
	hasResultMark := receipt.resultMark != nil
	diffStats := o.DiffStats
	summary := o.Summary
	expandedSummary := o.ExpandedSummary
	hideStatusText := o.HideStatusText
	// Only the summary transition needs the disclosure threshold. The
	// chevron and corners still follow the continuous animation directly.
	var expandedView ui.Reader[bool]
	if openness != nil {
		expandedView = ui.NewMemo(func() bool { return openness.Get() > .5 })
	}

	return ui.NewMemoFunc(func() *cardcore.HeaderState {
		var hasDS bool
		if diffStats != nil {
			if ds := diffStats(); ds != nil {
				hasDS = cardcore.HasDiffStats(ds.Added, ds.Deleted)
			}
		}
		openVal := float32(-1)
		if expandedView != nil {
			openVal = 0
			if expandedView.Get() {
				openVal = 1
			}
		}
		value := cardcore.ResolveHeaderState(cardcore.HeaderStateInput{
			Mode:             mode,
			SuppressBusy:     suppressBusy != nil && suppressBusy(),
			Busy:             receipt.readBusy(),
			Attention:        receipt.readAttention(),
			SoftAttention:    receipt.readSoftAttention(),
			Failed:           receipt.readFailed(),
			Succeeded:        receipt.readSucceeded(),
			HideStatusText:   prop.ReadBool(hideStatusText),
			HasExpanded:      expanded != nil,
			Expanded:         expanded != nil && expanded.Get(),
			HasDetail:        hasDetail,
			HasFilters:       hasFilters,
			HasStateOwner:    true,
			HasOnOpenSummary: hasOnOpenSummary,
			HasTrailing:      actions.trailing() != nil,
			HasResultMark:    hasResultMark,
			HasStatusIcon:    receipt.readIcon() != nil,
			HasStatusColor:   paintutil.TokenColor(tokens.Get(), receipt.readColor()).A != 0,
			HasDiffStats:     hasDS,
			Openness:         openVal,
			Summary:          prop.ReadText(summary),
			ExpandedSummary:  prop.ReadText(expandedSummary),
			Status:           receipt.readText(),
			FailureText:      receipt.readFailure(),
		})
		return &value
	}, func(a, b *cardcore.HeaderState) bool { return *a == *b })
}

func (p *toolCallHeaderParams) mountLayers(split, canDisclose bool) (box, head, face ui.Element, env toolCallActivityEnv) {
	if split {
		box = ui.Box().Style(
			s.Columns(s.Repeat(1, s.Fr(1))),
			s.Width(s.Fill),
			s.MinWidth(0),
		)
	} else {
		box = ui.Row()
	}
	// A visible body should not keep a scrolled-off header running.
	env = p.env
	env.gate = overlay.TrackAvailability(box, env.disabled, nil)
	if !split {
		return box, box, box, env
	}
	box.Children(func() {
		head = ui.Row().Style(s.ColumnStart(1), s.RowStart(1))
		if canDisclose {
			head.Focusable().Role(ui.RoleDisclosure)
		}
		face = ui.Row().Style(s.ColumnStart(1), s.RowStart(1)).HitTest(paintutil.NoHit)
	})
	return box, head, face, env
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
	o *Options, receipt *toolHeaderStatus, tokens ui.Reader[*theme.Tokens],
	state ui.Reader[*cardcore.HeaderState], hovered ui.Reader[bool],
) (ui.Reader[*toolHeaderColors], func(*ui.Painter, *theme.Tokens) s.Color) {
	iconColor := o.IconColor
	iconTone := o.IconTone
	iconTint := o.IconTint
	busyIconAccent := o.BusyIconAccent
	retryField := o.RetryField

	resolve := func(pt *ui.Painter, tok *theme.Tokens) (cardcore.HeaderPresentation, s.Color, s.Color) {
		hs := headerStateOf(state)
		var ic s.Color
		if iconColor != nil {
			ic = iconColor()
		}
		ic = paintutil.PainterColor(pt, tok, ic)
		var sc s.Color
		if pt == nil {
			// Only the status tone uses this color. Canvas draws need just the icon.
			sc = paintutil.TokenColor(tok, receipt.readColor())
		}
		if ic.A == 0 && iconTone != IconNeutral {
			ic = toolIconTint(tok, iconTone, iconTint)
		}
		pres := cardcore.ResolveHeaderPresentation(cardcore.HeaderPresentationInput{
			Failed:         receipt.readFailed(),
			Attention:      receipt.readAttention(),
			HasStatusColor: sc.A != 0,
			HasIconColor:   ic.A != 0,
			BusyIconAccent: prop.ReadBool(busyIconAccent),
			Hovered:        hovered.Get(),
			ShowingDetail:  hs.ShowingDetail,
			VisualBusy:     hs.VisualBusy,
			Retry:          prop.ReadBool(retryField),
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
