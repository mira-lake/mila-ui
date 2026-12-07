package machineview

import (
	"hash/fnv"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type machineViewLocal struct {
	state      State
	dictReady  bool
	dictLocale string
	dictCustom []status.BarStatus
	dict       rollupDict
}

func (l *machineViewLocal) getDict(c *ui.Context, custom []status.BarStatus) rollupDict {
	locale := c.Locale()
	if l.dictReady && l.dictLocale == locale && slices.Equal(l.dictCustom, custom) {
		return l.dict
	}
	l.dictReady = true
	l.dictLocale = locale
	if len(custom) == 0 {
		l.dictCustom = l.dictCustom[:0]
	} else {
		l.dictCustom = append(l.dictCustom[:0], custom...)
	}
	l.dict = buildRollupDict(c, custom)
	return l.dict
}

type machineCardLocal struct {
	triggerHandle  *ui.Handle
	panelHandle    *ui.Handle
	rollupHandle   *ui.Handle
	wasRollupFocus bool
	rollupReady    bool
	rollupOverride bool
	rollupLocale   string
	rollupHash     uint64
	rollup         RollupResult
}

func machineRollupFingerprint(m Machine, custom []status.BarStatus) uint64 {
	h := fnv.New64a()
	writeStr := func(s string) {
		_, _ = h.Write([]byte(s))
		_, _ = h.Write([]byte{0})
	}
	writeInt := func(v int) {
		var buf [8]byte
		u := uint64(v)
		for i := 0; i < 8; i++ {
			buf[i] = byte(u >> (i * 8))
		}
		_, _ = h.Write(buf[:])
	}
	writeStr(m.ID)
	writeStr(m.Name)
	writeInt(len(custom))
	for _, st := range custom {
		writeStr(string(st.ID))
		writeStr(st.Label)
		writeInt(int(st.Tone))
		writeInt(st.Severity)
	}
	writeInt(len(m.Services))
	for _, svc := range m.Services {
		writeStr(svc.ID)
		writeStr(svc.Name)
		writeInt(len(svc.Segments))
		for _, seg := range svc.Segments {
			writeStr(seg.ID)
			writeStr(seg.Label)
			writeStr(string(seg.Status))
			writeStr(seg.Description)
		}
	}
	return h.Sum64()
}

func (l *machineCardLocal) getRollup(c *ui.Context, m Machine, custom []status.BarStatus, dict rollupDict) RollupResult {
	if len(m.SummarySegments) > 0 {
		// The bar resolves the current status dictionary when it renders.
		// This rollup is just an owned copy of the explicit intervals.
		if !l.rollupOverride || !slices.Equal(l.rollup.Segments, m.SummarySegments) {
			l.rollup = rollupMachineWithDict(c, m, dict)
			l.rollupOverride = true
		}
		return l.rollup
	}
	locale := c.Locale()
	fp := machineRollupFingerprint(m, custom)
	if l.rollupReady && !l.rollupOverride && l.rollupLocale == locale && l.rollupHash == fp {
		return l.rollup
	}
	l.rollupReady = true
	l.rollupOverride = false
	l.rollupLocale = locale
	l.rollupHash = fp
	l.rollup = rollupMachineWithDict(c, m, dict)
	return l.rollup
}

// View renders a collapsible multi-machine service status overview backed by
// [status.Bar] strips and a shared interactive [status.BarLegend].
//
// Callers usually retain a [State] across builds to drive bulk disclosure
// helpers or inspect shared legend spotlighting. Passing a nil state falls back
// to element-local state so interactive toggles and legend spotlighting still
// work within the mounted view.
//
// Each machine expands to show every monitored service's own full-width history
// bar and collapses into a compact header line above a full-width worst-case
// rolled-up status bar (when services align or SummarySegments is supplied).
// Hovering or pinning a status in the shared legend spotlights matching
// intervals across both collapsed and expanded machines simultaneously.
func View(c *ui.Context, state *State, o Options) ui.Element {
	tok := theme.TokensOf(c)

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Disabled(o.Disabled)
	local := ui.Local(root, "machine-view", func() machineViewLocal { return machineViewLocal{} })
	if state == nil {
		state = &local.state
	}
	dict := local.getDict(c, o.Statuses)

	needSummary := !o.HideHeader || !o.HideLegend
	var summary Summary
	if needSummary {
		summary = summarizeWithDict(o.Machines, dict, !o.HideLegend)
	}

	disabled := o.Disabled || root.IsDisabled()
	available := !disabled && !c.WindowHidden() && c.WindowActive() && root.InView()
	reduced := motion.Reduced(c, o.ReduceMotion) || !available

	title := o.Title
	if title == "" {
		title = i18n.Text(c, "machineViewTitle", nil)
	}
	root.Role(ui.RoleGroup).Label(title)

	root.Children(func() {
		// Scope Escape strictly inside this view's root and only while a shared
		// legend pin is active, so sibling fleets and host overlays never collide.
		if available && state.inspection.Pinned() != "" {
			c.OnShortcut(0, ui.KeyEscape, func() {
				state.inspection.Clear()
				c.Invalidate()
			})
		}

		if !o.HideHeader {
			renderFleetHeader(c, tok, title, o, summary, dict)
		}
		if !o.HideLegend && len(o.Machines) > 0 {
			c.Key("shared-legend")
			status.BarLegend(c, status.BarLegendOptions{
				Statuses:     o.Statuses,
				Counts:       summary.SegmentCounts,
				Style:        o.BarStyle,
				ShowCounts:   true,
				Inspection:   &state.inspection,
				Disabled:     disabled,
				ReduceMotion: o.ReduceMotion,
			})
		}
		if len(o.Machines) == 0 {
			c.Key("empty")
			empty := ui.Row(c).FillWidth().MinWidth(0).Padding(theme.SpaceControl, theme.SpaceGroup).AlignItems(ui.Center)
			tok.ApplyInset(empty).Children(func() {
				ui.Text(c, i18n.Text(c, "machineViewEmpty", nil)).FontSize(tok.Typography.Body).TextColor(tok.Text.Tertiary)
			})
			return
		}

		c.Key("machines")
		listBox := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip()
		if !o.Flat {
			tok.ApplyPanel(listBox)
		}
		listBox.Children(func() {
			for i, m := range o.Machines {
				id := machineIdentity(m, i)
				c.Key(id)
				renderMachineGroup(c, tok, state, m, id, i > 0, o, dict, disabled, reduced)
			}
		})

		if o.StartLabel != "" || o.EndLabel != "" {
			c.Key("range-footer")
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Justify(ui.SpaceBetween).AlignItems(ui.Center).
				Padding(0, theme.SpaceMicro).Children(func() {
				ui.Text(c, o.StartLabel).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
				ui.Text(c, o.EndLabel).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
			})
		}
	})

	return root
}

func renderFleetHeader(c *ui.Context, tok theme.Tokens, title string, o Options, summary Summary, dict rollupDict) {
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceHairline).Children(func() {
			ui.Text(c, title).FontSize(tok.Typography.Section).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			if o.Subtitle != "" {
				ui.Text(c, o.Subtitle).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
			}
		})
		ui.Row(c).Shrink(0).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
			if summary.TotalMachines > 0 {
				renderFleetHealthPill(c, tok, summary, dict)
			}
			if o.HeaderActions != nil {
				c.Key("header-actions")
				ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(o.HeaderActions)
			}
		})
	})
}

func renderFleetHealthPill(c *ui.Context, tok theme.Tokens, summary Summary, dict rollupDict) {
	tone := tok.Status.Success
	text := i18n.Text(c, "machineViewAllHealthy", nil)
	if summary.AffectedMachines > 0 {
		worst := dict.lookup(summary.WorstStatus)
		tone = status.ResolveBarTone(tok, worst.status)
		text = i18n.Text(c, "machineViewHealthyRatio", map[string]any{
			"healthy": summary.HealthyMachines,
			"total":   summary.TotalMachines,
		})
	}
	pill := ui.Row(c).Shrink(0).MinHeight(theme.ControlHeightCompact).Padding(theme.SpaceMicro, theme.SpaceTight).
		Gap(theme.SpaceInline).AlignItems(ui.Center).Radius(tok.Radius.Control).
		Background(tone.Surface).Border(theme.BorderWidthBase, tone.Border).Role(ui.RoleStatus).Label(text)
	pill.Children(func() {
		ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(tone.Mark).Shrink(0).AccessHidden(true)
		ui.Text(c, text).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").TextColor(tone.Text).NoWrap().AccessHidden(true)
	})
}

type serviceRowKey struct {
	id         string
	occurrence int
	positional bool
}

func (k serviceRowKey) keyString() string {
	if k.positional {
		return "svc-pos:" + strconv.Itoa(k.occurrence) + ":" + k.id
	}
	return "svc:" + strconv.Itoa(k.occurrence) + ":" + k.id
}

func renderMachineGroup(
	c *ui.Context,
	tok theme.Tokens,
	state *State,
	m Machine,
	id string,
	hasTopDivider bool,
	o Options,
	dict rollupDict,
	disabled, reduced bool,
) {
	open := state.Expanded(id, !o.DefaultCollapsed)
	worst, affected := machineLiveHealth(m, dict)
	healthTone := status.ResolveBarTone(tok, worst.status)

	cardBox := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup).Label(m.Name)
	if hasTopDivider {
		cardBox.BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Subtle)
	}

	local := ui.Local(cardBox, "machine-card", func() machineCardLocal {
		return machineCardLocal{
			triggerHandle: handlepool.Local(c, cardBox, "machine-trigger-handle"),
			panelHandle:   handlepool.Local(c, cardBox, "machine-panel-handle"),
			rollupHandle:  handlepool.Local(c, cardBox, "machine-rollup-handle"),
		}
	})

	target := float32(0)
	if open {
		target = 1
	}
	progress := target
	if reduced {
		cardBox.Jump("machine-open", target)
	} else {
		progress = cardBox.Animate("machine-open", target, theme.DurationNormal)
	}

	var rollup RollupResult
	if !open {
		rollup = local.getRollup(c, m, o.Statuses, dict)
	}

	// If a host expands this machine (for example via ExpandAll) while keyboard
	// focus is inside its collapsed rollup bar, hand focus cleanly to the
	// disclosure trigger before unmounting the rollup bar.
	rollupFocusedNow := local.rollupHandle.FocusWithin(c)
	if open && (rollupFocusedNow || local.wasRollupFocus) && !disabled {
		local.triggerHandle.Focus(c)
	}
	local.wasRollupFocus = !open && rollup.Aligned && rollupFocusedNow

	padH := theme.SpaceGroup
	if o.Flat {
		padH = theme.SpaceMicro
	}

	cardBox.Children(func() {
		compactRollup := !open && rollup.Aligned

		c.Key("header")
		headerCol := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Padding(theme.SpaceTight, padH)
		headerCol.Children(func() {
			c.Key("trigger")
			disclosureLabel := i18n.Text(c, "machineViewExpand", map[string]any{"name": m.Name})
			if open {
				disclosureLabel = i18n.Text(c, "machineViewCollapse", map[string]any{"name": m.Name})
			}
			trigger := ui.ButtonBase(c).Bind(local.triggerHandle).
				Role(ui.RoleDisclosure).Expanded(open).Label(disclosureLabel).
				FillWidth().MinWidth(0).MinHeight(theme.ControlHeightCompact).
				Padding(theme.SpaceHairline, theme.SpaceMicro).Gap(theme.SpaceTight).
				AlignItems(ui.Center).Radius(tok.Radius.Control).
				Disabled(disabled).Cursor(ui.CursorPointer)
			tok.ConfigureFocusRing(trigger, false)
			trigger.OnClick(func() {
				if disabled {
					return
				}
				state.SetExpanded(id, !open)
				c.Invalidate()
			})
			if !disabled && (trigger.Hovered() || trigger.Pressed()) {
				if trigger.Pressed() {
					trigger.Background(tok.Action.GhostPressed)
				} else {
					trigger.Background(tok.Action.GhostHover)
				}
			}
			if !reduced {
				trigger.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
			} else {
				trigger.Transition(ui.ElementTransition{Colors: true, Duration: -1})
			}

			trigger.Children(func() {
				ui.Box(c).Size(8, 8).Radius(theme.RadiusPill).Background(healthTone.Mark).Shrink(0).AccessHidden(true)
				ui.Text(c, m.Name).FontSize(tok.Typography.Body).FontWeight(600).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…").MinWidth(48).Shrink(1)
				if m.Role != "" {
					ui.Text(c, m.Role).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).
						SingleLine().Ellipsis("…").MinWidth(0).Shrink(3).AccessHidden(true)
				}
				countText := i18n.Text(c, "machineViewNoServices", nil)
				if len(m.Services) > 0 {
					countText = i18n.Text(c, "machineViewServiceCount", map[string]any{"count": len(m.Services)})
				}
				ui.Row(c).Shrink(0).Gap(theme.SpaceHairline).AlignItems(ui.Center).AccessHidden(true).Children(func() {
					ui.Text(c, countText).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary).NoWrap()
					ui.Icon(c, icons.ChevronRight()).Size(12, 12).Shrink(0).
						TextColor(tok.Text.Tertiary).Rotate(90 * progress)
				})
				ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
				renderMachineRightMeta(c, tok, m, healthTone, affected)
			})

			// When collapsed and services align (or SummarySegments was provided),
			// render a full-width slim synthesized worst-case rollup bar directly
			// beneath the header row so every time slot breathes across 100% width.
			if compactRollup {
				c.Key("rollup-bar")
				rollupHeight := float32(18)
				if o.BarStyle == status.BarStyleBlock {
					rollupHeight = 12
				}
				ui.Box(c).Bind(local.rollupHandle).FillWidth().MinWidth(0).Padding(0, theme.SpaceMicro).Children(func() {
					status.Bar(c, status.BarOptions{
						Label:      m.Name,
						Segments:   rollup.Segments,
						Statuses:   o.Statuses,
						Style:      o.BarStyle,
						Height:     rollupHeight,
						Compact:    true,
						Inspection: &state.inspection,

						Disabled:     disabled,
						ReduceMotion: o.ReduceMotion,
					})
				})
			}
		})

		c.Key("body")
		hiddenSettled := !open && progress == 0
		clip := ui.Column(c).Bind(local.panelHandle).FillWidth().MinWidth(0).Shrink(0).ClipY().
			Disabled(!open || disabled).DimDisabled(false).AccessHidden(!open).
			Hidden(hiddenSettled)
		var inner ui.Element
		if !hiddenSettled {
			clip.Children(func() {
				inner = ui.Column(c).FillWidth().MinWidth(0).Shrink(0)
				inner.Children(func() {
					if len(m.Services) == 0 {
						ui.Row(c).FillWidth().MinWidth(0).
							BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).
							Padding(theme.SpaceTight, padH).Children(func() {
							ui.Text(c, i18n.Text(c, "machineViewNoServices", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
						})
						return
					}
					seenIDs := make(map[string]int, len(m.Services))
					for sIdx, svc := range m.Services {
						var rk serviceRowKey
						if svc.ID != "" {
							occ := seenIDs[svc.ID]
							seenIDs[svc.ID] = occ + 1
							rk = serviceRowKey{id: svc.ID, occurrence: occ}
						} else {
							rk = serviceRowKey{id: serviceDisplayName(svc, sIdx), occurrence: sIdx, positional: true}
						}
						c.Key(rk.keyString())
						renderServiceRow(c, tok, state, svc, sIdx, padH, o, dict, disabled || !open)
					}
				})
			})
			if progress < 1 {
				clip.Height(progress * inner.LayoutBounds().H)
			}
			inner.Opacity(.7 + .3*progress)
		}
		if !open && local.panelHandle.FocusWithin(c) {
			local.triggerHandle.Focus(c)
		}
	})
}

func renderMachineRightMeta(c *ui.Context, tok theme.Tokens, m Machine, tone theme.Tone, affected int) {
	ui.Row(c).MinWidth(0).Shrink(2).Gap(theme.SpaceTight).AlignItems(ui.Center).AccessHidden(true).Children(func() {
		if affected > 0 {
			label := i18n.Text(c, "machineViewIssueCount", map[string]any{"count": affected})
			ui.Text(c, label).FontSize(tok.Typography.Caption).FontWeight(500).FontFeatures("tnum").TextColor(tone.Text).NoWrap().Shrink(0)
		}
		if m.Detail != "" {
			detailInk := tok.Text.Tertiary
			if affected > 0 {
				detailInk = tok.Text.Secondary
			}
			ui.Text(c, m.Detail).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(detailInk).
				SingleLine().Ellipsis("…").MinWidth(0).Shrink(2)
		}
	})
}

func renderServiceRow(
	c *ui.Context,
	tok theme.Tokens,
	state *State,
	svc Service,
	index int,
	padH float32,
	o Options,
	dict rollupDict,
	disabled bool,
) {
	name := serviceDisplayName(svc, index)
	curStatus := dict.lookup(serviceCurrentStatus(svc))
	curTone := status.ResolveBarTone(tok, curStatus.status)

	rowHeight := float32(16)
	if o.BarStyle == status.BarStyleBlock {
		rowHeight = 10
	}
	insetStart := padH + theme.SpaceControl
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).
		Padding(theme.SpaceTight, padH).PaddingStart(insetStart).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(curTone.Mark).Shrink(0).AccessHidden(true)
			ui.Text(c, name).FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Primary).
				SingleLine().Ellipsis("…").MinWidth(48).Shrink(1)
			if svc.Role != "" {
				ui.Text(c, svc.Role).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary).
					SingleLine().Ellipsis("…").MinWidth(0).Shrink(3).AccessHidden(true)
			}
			ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
			if svc.Uptime != "" {
				uptimeInk := tok.Text.Tertiary
				if !dict.isHealthy(curStatus) {
					uptimeInk = curTone.Text
				}
				ui.Text(c, svc.Uptime).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(uptimeInk).
					SingleLine().Ellipsis("…").MinWidth(0).Shrink(2)
			}
		})
		ui.Box(c).FillWidth().MinWidth(0).Padding(0, theme.SpaceMicro).Children(func() {
			status.Bar(c, status.BarOptions{
				Label:      name,
				Segments:   svc.Segments,
				Statuses:   o.Statuses,
				Style:      o.BarStyle,
				Height:     rowHeight,
				Compact:    true,
				Inspection: &state.inspection,

				Disabled:     disabled,
				ReduceMotion: o.ReduceMotion,
			})
		})
	})
}
