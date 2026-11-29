package machineview

import (
	"hash/fnv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	if l.dictReady && l.dictLocale == locale && equalBarStatuses(l.dictCustom, custom) {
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

func equalBarStatuses(a, b []status.BarStatus) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type machineCardLocal struct {
	triggerHandle  *ui.Handle
	panelHandle    *ui.Handle
	rollupHandle   *ui.Handle
	wasRollupFocus bool
	rollupReady    bool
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
	writeInt(len(m.SummarySegments))
	for _, seg := range m.SummarySegments {
		writeStr(seg.ID)
		writeStr(seg.Label)
		writeStr(string(seg.Status))
		writeStr(seg.Description)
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
	locale := c.Locale()
	fp := machineRollupFingerprint(m, custom)
	if l.rollupReady && l.rollupLocale == locale && l.rollupHash == fp {
		return l.rollup
	}
	l.rollupReady = true
	l.rollupLocale = locale
	l.rollupHash = fp
	l.rollup = rollupMachineWithDict(c, m, dict)
	return l.rollup
}

// View renders a collapsible multi-machine service status overview backed by
// [status.Bar] strips and a shared interactive [status.BarLegend].
//
// Each machine expands to show every monitored service's own history bar and
// collapses into a single header row containing a worst-case rolled-up status
// bar (when services align or SummarySegments is supplied). Hovering or pinning
// a status in the shared legend spotlights matching intervals across both
// collapsed and expanded machines simultaneously.
func View(c *ui.Context, state *State, o Options) ui.Element {
	tok := theme.TokensFor(c.Theme())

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
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || !available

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
				ui.Text(c, i18n.Text(c, "machineViewEmpty", nil)).FontSize(theme.FontBody).TextColor(tok.Text.Tertiary)
			})
			return
		}

		stackGap := theme.SpaceTight
		if o.Flat {
			stackGap = 0
		}
		c.Key("machines")
		ui.Column(c).FillWidth().MinWidth(0).Gap(stackGap).Children(func() {
			for i, m := range o.Machines {
				id := machineIdentity(m, i)
				c.Key(id)
				renderMachineGroup(c, tok, state, m, id, o, dict, disabled, reduced)
			}
		})

		if o.StartLabel != "" || o.EndLabel != "" {
			c.Key("range-footer")
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Justify(ui.SpaceBetween).AlignItems(ui.Center).
				Padding(0, theme.SpaceMicro).Children(func() {
				ui.Text(c, o.StartLabel).FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
				ui.Text(c, o.EndLabel).FontSize(theme.FontMicro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
			})
		}
	})

	return root
}

func renderFleetHeader(c *ui.Context, tok theme.Tokens, title string, o Options, summary Summary, dict rollupDict) {
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Column(c).Grow(1).MinWidth(140).Gap(theme.SpaceHairline).Children(func() {
			ui.Text(c, title).FontSize(theme.FontSection).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
			if o.Subtitle != "" {
				ui.Text(c, o.Subtitle).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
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
		Gap(theme.SpaceInline).AlignItems(ui.Center).Radius(theme.RadiusControl).
		Background(tone.Surface).Border(theme.BorderWidthBase, tone.Border).Role(ui.RoleStatus).Label(text)
	pill.Children(func() {
		ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(tone.Mark).Shrink(0).AccessHidden(true)
		ui.Text(c, text).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").TextColor(tone.Text).NoWrap().AccessHidden(true)
	})
}

type serviceRowKey struct {
	id         string
	occurrence int
	positional bool
}

func renderMachineGroup(
	c *ui.Context,
	tok theme.Tokens,
	state *State,
	m Machine,
	id string,
	o Options,
	dict rollupDict,
	disabled, reduced bool,
) {
	open := state.Expanded(id, !o.DefaultCollapsed)
	worst, affected := machineLiveHealth(m, dict)
	healthTone := status.ResolveBarTone(tok, worst.status)

	cardBox := ui.Column(c).FillWidth().MinWidth(0).Gap(0).Clip().Role(ui.RoleGroup).Label(m.Name)
	if o.Flat {
		cardBox.BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Subtle)
	} else {
		tok.ApplyPanel(cardBox)
		tok.Shadow.Subtle.Apply(cardBox)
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

	cardBox.Children(func() {
		c.Key("header")
		compactRollup := !open && rollup.Aligned
		headerRow := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center)
		if o.Flat {
			headerRow.Padding(theme.SpaceInline, theme.SpaceMicro)
		} else {
			headerRow.Padding(theme.SpaceTight, theme.SpaceControl)
		}

		headerRow.Children(func() {
			c.Key("trigger")
			disclosureLabel := i18n.Text(c, "machineViewExpand", map[string]any{"name": m.Name})
			if open {
				disclosureLabel = i18n.Text(c, "machineViewCollapse", map[string]any{"name": m.Name})
			}
			trigger := ui.ButtonBase(c).Bind(local.triggerHandle).
				Role(ui.RoleDisclosure).Expanded(open).Label(disclosureLabel).
				MinHeight(theme.ControlHeightSmall).
				Padding(theme.SpaceMicro, theme.SpaceTight).Gap(theme.SpaceInline).
				AlignItems(ui.Center).Radius(theme.RadiusControl).
				Disabled(disabled).Cursor(ui.CursorPointer)
			if compactRollup {
				// Match renderServiceRow's 196 DIP label column so collapsed rollup
				// bars and expanded service bars share the exact same horizontal track.
				trigger.Width(196).MinWidth(168).Shrink(0)
			} else {
				trigger.Grow(1).MinWidth(180)
			}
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
				ui.Icon(c, icons.ChevronRight()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
					TextColor(tok.Text.Tertiary).Rotate(90 * progress).AccessHidden(true)
				iconTint := tok.Text.Secondary
				if affected > 0 {
					iconTint = healthTone.Mark
				}
				ui.Icon(c, icons.Server()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).
					TextColor(iconTint).AccessHidden(true)
				if compactRollup {
					ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceHairline).AccessHidden(true).Children(func() {
						ui.Text(c, m.Name).FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary).
							SingleLine().Ellipsis("…").MinWidth(0)
						renderCollapsedMachineMeta(c, tok, m, healthTone, affected)
					})
				} else {
					ui.Text(c, m.Name).FontSize(theme.FontBody).FontWeight(600).TextColor(tok.Text.Primary).
						SingleLine().Ellipsis("…").MinWidth(0)
					if m.Role != "" {
						ui.Row(c).Shrink(0).Padding(theme.SpaceHairline, theme.SpaceInline).Radius(theme.RadiusSmall).
							Background(tok.Surface.Subtle).Border(theme.BorderWidthBase, tok.Border.Subtle).
							AlignItems(ui.Center).AccessHidden(true).Children(func() {
							ui.Text(c, m.Role).FontSize(theme.FontMicro).FontWeight(500).TextColor(tok.Text.Tertiary).NoWrap()
						})
					}
					ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
					renderMachineHealthBadge(c, tok, m, healthTone, affected)
				}
			})

			// When collapsed and services align (or SummarySegments was provided),
			// render a compact synthesized worst-case rollup bar beside the trigger
			// as an independent interactive sibling so hovering inspects periods
			// without colliding with disclosure clicks or Tab order.
			if compactRollup {
				c.Key("rollup-bar")
				ui.Box(c).Bind(local.rollupHandle).Grow(1).MinWidth(160).Children(func() {
					status.Bar(c, status.BarOptions{
						Label:        m.Name,
						Segments:     rollup.Segments,
						Statuses:     o.Statuses,
						Style:        o.BarStyle,
						Compact:      true,
						Inspection:   &state.inspection,
						Appearance:   o.Appearance,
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
							Padding(theme.SpaceTight, theme.SpaceControl).Children(func() {
							ui.Text(c, i18n.Text(c, "machineViewNoServices", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary)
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
						c.Key(rk)
						renderServiceRow(c, tok, state, svc, sIdx, o, dict, disabled || !open)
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

func renderCollapsedMachineMeta(c *ui.Context, tok theme.Tokens, m Machine, tone theme.Tone, affected int) {
	summary := i18n.Text(c, "machineViewNoServices", nil)
	textColor := tok.Text.Tertiary
	dotColor := tok.Status.Neutral.Mark
	if len(m.Services) > 0 {
		summary = i18n.Text(c, "machineViewServiceCount", map[string]any{"count": len(m.Services)})
		dotColor = tok.Status.Success.Mark
		if affected > 0 {
			summary = i18n.Text(c, "machineViewIssueCount", map[string]any{"count": affected})
			textColor = tone.Text
			dotColor = tone.Mark
		}
	}
	meta := summary
	if m.Role != "" {
		meta = m.Role + " · " + summary
	}
	ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(dotColor).Shrink(0)
		ui.Text(c, meta).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(textColor).SingleLine().Ellipsis("…").MinWidth(0)
	})
}

func renderMachineHealthBadge(c *ui.Context, tok theme.Tokens, m Machine, tone theme.Tone, affected int) {
	if len(m.Services) == 0 {
		ui.Text(c, i18n.Text(c, "machineViewNoServices", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Tertiary).NoWrap().AccessHidden(true)
		return
	}
	label := i18n.Text(c, "machineViewServiceCount", map[string]any{"count": len(m.Services)})
	textColor := tok.Text.Tertiary
	dotColor := tok.Status.Success.Mark
	if affected > 0 {
		label = i18n.Text(c, "machineViewIssueCount", map[string]any{"count": affected})
		textColor = tone.Text
		dotColor = tone.Mark
	}
	ui.Row(c).Shrink(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).AccessHidden(true).Children(func() {
		ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(dotColor).Shrink(0)
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").TextColor(textColor).NoWrap()
	})
}

func renderServiceRow(
	c *ui.Context,
	tok theme.Tokens,
	state *State,
	svc Service,
	index int,
	o Options,
	dict rollupDict,
	disabled bool,
) {
	name := serviceDisplayName(svc, index)
	curStatus := dict.lookup(serviceCurrentStatus(svc))
	curTone := status.ResolveBarTone(tok, curStatus.status)

	rowPadH := theme.SpaceControl
	if o.Flat {
		rowPadH = theme.SpaceMicro
	}
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(tok.Border.Hairline).
		Padding(theme.SpaceTight, rowPadH).Children(func() {
		ui.Column(c).Width(196).MinWidth(168).Shrink(0).PaddingStart(theme.SpaceTight).Gap(theme.SpaceHairline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(6, 6).Radius(theme.RadiusPill).Background(curTone.Mark).Shrink(0).AccessHidden(true)
				ui.Text(c, name).FontSize(theme.FontLabel).FontWeight(500).TextColor(tok.Text.Primary).
					SingleLine().Ellipsis("…").MinWidth(0)
			})
			meta := svc.Role
			if svc.Uptime != "" {
				if meta != "" {
					meta += " · " + svc.Uptime
				} else {
					meta = svc.Uptime
				}
			}
			if meta != "" {
				metaColor := tok.Text.Tertiary
				if !dict.isHealthy(curStatus) {
					metaColor = curTone.Text
				}
				ui.Text(c, meta).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(metaColor).
					SingleLine().Ellipsis("…").PaddingStart(theme.SpaceControl)
			}
		})
		ui.Box(c).Grow(1).MinWidth(160).Children(func() {
			rowHeight := float32(26)
			if o.BarStyle == status.BarStyleBlock {
				rowHeight = 18
			}
			status.Bar(c, status.BarOptions{
				Label:        name,
				Segments:     svc.Segments,
				Statuses:     o.Statuses,
				Style:        o.BarStyle,
				Height:       rowHeight,
				Inspection:   &state.inspection,
				Appearance:   o.Appearance,
				Disabled:     disabled,
				ReduceMotion: o.ReduceMotion,
			})
		})
	})
}
