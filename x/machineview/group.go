package machineview

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type machineHealthSnap struct {
	worst    resolvedRollupStatus
	affected int
}

type groupMotion struct {
	open    *ui.Animated
	chevron *ui.Animated
	opacity *ui.Animated
	settled *ui.Signal[bool]
}

func (v *viewEnv) newGroupMotion(openMemo *ui.Memo[bool]) groupMotion {
	initOpen := openMemo.Peek()
	initRTL := v.rtl.Peek()
	initProgress := float32(0)
	initAngle := float32(0)
	initOpacity := float32(0.7)
	if initOpen {
		initProgress = 1
		initOpacity = 1
		if initRTL {
			initAngle = -90
		} else {
			initAngle = 90
		}
	}
	gm := groupMotion{
		open: ui.NewAnimated(initProgress, ui.Animation{
			Duration: theme.DurationNormal,
			Ease:     ui.EaseOut,
		}),
		chevron: ui.NewAnimated(initAngle, ui.Animation{
			Duration: theme.DurationNormal,
			Ease:     ui.EaseOut,
		}),
		opacity: ui.NewAnimated(initOpacity, ui.Animation{
			Duration:  theme.DurationNormal,
			Ease:      ui.EaseOut,
			NonMotion: true,
		}),
		settled: ui.NewSignal(true).OwnedWrite(),
	}
	readers.WatchBool(gm.open.Settled, func(settled, _ bool) {
		if gm.settled.Peek() != settled {
			gm.settled.Set(settled)
		}
	})
	readers.WatchInt(func() int {
		bits := 0
		if openMemo.Get() {
			bits |= 1
		}
		if v.rtl.Get() {
			bits |= 2
		}
		if v.reducedMemo.Get() {
			bits |= 4
		}
		return bits
	}, func(next, prev int) {
		nextOpen, prevOpen := next&1 != 0, prev&1 != 0
		nextRTL, prevRTL := next&2 != 0, prev&2 != 0
		nextReduced := next&4 != 0
		target := float32(0)
		angle := float32(0)
		opacity := float32(0.7)
		if nextOpen {
			target = 1
			opacity = 1
			if nextRTL {
				angle = -90
			} else {
				angle = 90
			}
		}
		if nextReduced {
			paintutil.Snap(gm.open, target)
			paintutil.Snap(gm.chevron, angle)
			paintutil.Snap(gm.opacity, opacity)
			if !gm.settled.Peek() {
				gm.settled.Set(true)
			}
			return
		}
		if nextOpen != prevOpen {
			if gm.settled.Peek() {
				gm.settled.Set(false)
			}
			gm.open.Set(target)
			gm.chevron.Set(angle)
			gm.opacity.Set(opacity)
		} else if nextRTL != prevRTL {
			paintutil.Snap(gm.chevron, angle)
		}
	})
	return gm
}

func (v *viewEnv) renderMachineGroup(key string) {
	entryMemo := ui.NewMemoFunc(func() *machineEntry {
		value := v.tableMemo.Get().byKey[key]
		return &value
	}, nil)

	openMemo := ui.NewMemo(func() bool {
		entry := entryMemo.Get()
		return v.state.Expanded(entry.id, !v.opts.DefaultCollapsed)
	})

	healthMemo := ui.NewMemoFunc(func() *machineHealthSnap {
		entry := entryMemo.Get()
		dict := *v.dictMemo.Get()
		w, aff := machineLiveHealth(entry.machine, dict)
		return &machineHealthSnap{worst: w, affected: aff}
	}, nil)

	toneMemo := ui.NewMemoFunc(func() *theme.Tone {
		tok := v.tokens.Get()
		value := statusbar.ResolveTone(tok, healthMemo.Get().worst.status)
		return &value
	}, func(a, b *theme.Tone) bool { return *a == *b })

	var rollups rollupCache
	rollupMemo := ui.NewMemoFunc(func() *RollupResult {
		if openMemo.Get() {
			return &RollupResult{}
		}
		entry := entryMemo.Get()
		statuses := v.statuses()
		dict := *v.dictMemo.Get()
		value := rollups.get(v.c, entry.machine, statuses, dict)
		return &value
	}, nil)

	gm := v.newGroupMotion(openMemo)

	var (
		triggerEl  ui.Element
		rollupWrap ui.Element
		panelWrap  ui.Element
	)
	ui.OnCleanup(func() {
		triggerEl = ui.Element{}
		rollupWrap = ui.Element{}
		panelWrap = ui.Element{}
	})

	// Register focus transfer before mounting rollupWrap and panelWrap so
	// programmatic expand/collapse moves focus cleanly to the disclosure
	// trigger before the outgoing region is disabled or unmounted.
	readers.WatchBool(openMemo.Get, func(nextOpen, prevOpen bool) {
		if nextOpen == prevOpen || v.effDisabled.Peek() || v.disabledNow() || !triggerEl.Valid() {
			return
		}
		if nextOpen && rollupWrap.Valid() && ui.Untrack(rollupWrap.FocusWithin) {
			triggerEl.Focus()
		} else if !nextOpen && panelWrap.Valid() && ui.Untrack(panelWrap.FocusWithin) {
			triggerEl.Focus()
		}
	})

	cardBox := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			tok := v.tokens.Get()
			if entryMemo.Get().index > 0 {
				return s.Of(
					s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
					s.BorderColor(tok.Border.Subtle),
				)
			}
			return s.Attr{}
		}),
	).Role(ui.RoleGroup).Label(func() string { return entryMemo.Get().machine.Name })

	cardBox.Children(func() {
		v.renderMachineHeader(entryMemo, openMemo, healthMemo, toneMemo, rollupMemo, gm.chevron, &triggerEl, &rollupWrap)
		v.renderMachineServices(entryMemo, openMemo, gm, &panelWrap)
	})
}

func (v *viewEnv) renderMachineHeader(
	entryMemo *ui.Memo[*machineEntry],
	openMemo *ui.Memo[bool],
	healthMemo *ui.Memo[*machineHealthSnap],
	toneMemo *ui.Memo[*theme.Tone],
	rollupMemo *ui.Memo[*RollupResult],
	chevronAnim *ui.Animated,
	triggerOut *ui.Element,
	rollupOut *ui.Element,
) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceHairline),
		s.Padding(theme.SpaceTight, v.padH),
	).Children(func() {
		disclosureLabelMemo := ui.NewMemo(func() string {
			name := entryMemo.Get().machine.Name
			locale := i18n.ResolveLocaleIn(v.c)
			if openMemo.Get() {
				return i18n.TextFor(locale, "machineViewCollapse", map[string]any{"name": name})
			}
			return i18n.TextFor(locale, "machineViewExpand", map[string]any{"name": name})
		})
		hasRoleMemo := ui.NewMemo(func() bool {
			return entryMemo.Get().machine.Role != ""
		})
		countTextMemo := ui.NewMemo(func() string {
			n := len(entryMemo.Get().machine.Services)
			locale := i18n.ResolveLocaleIn(v.c)
			if n > 0 {
				return i18n.TextFor(locale, "machineViewServiceCount", map[string]any{"count": n})
			}
			return i18n.TextFor(locale, "machineViewNoServices", nil)
		})

		trigger := button.Button(disclosureLabelMemo.Get, button.Options{
			Style: button.Style{
				Size:    button.Compact,
				Variant: button.Quiet,
			},
			Content: func() {
				v.renderMachineHeaderContent(entryMemo, healthMemo, toneMemo, hasRoleMemo, countTextMemo, chevronAnim)
			},
		})
		*triggerOut = trigger
		trigger.
			Role(ui.RoleDisclosure).
			Expanded(openMemo.Get).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(theme.ControlHeightCompact),
				s.Padding(theme.SpaceHairline, theme.SpaceMicro),
				s.Gap(theme.SpaceTight),
				s.Justify(s.Start),
			)

		bindDisclosureClick(trigger, func() bool {
			return !v.disabledNow()
		}, func() {
			entry := entryMemo.Peek()
			nextOpen := !v.state.expandedPeek(entry.id, !v.opts.DefaultCollapsed)
			v.state.SetExpanded(entry.id, nextOpen)
		})

		// When collapsed and services align (or SummarySegments was provided),
		// render a full-width slim synthesized worst-case rollup bar directly
		// beneath the header row so every time slot spans 100% width.
		rollupH := float32(18)
		if v.opts.BarStyle == statusbar.StyleBlock {
			rollupH = 12
		}
		ui.Show(func() bool {
			return !openMemo.Get() && rollupMemo.Get().Aligned
		}, func() {
			wrap := ui.Box().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Padding(0, theme.SpaceMicro),
			)
			*rollupOut = wrap
			ui.OnCleanup(func() {
				*rollupOut = ui.Element{}
			})
			wrap.Children(func() {
				statusbar.Bar(func() []statusbar.Segment { return rollupMemo.Get().Segments }, statusbar.Options{
					Label:      func() string { return entryMemo.Get().machine.Name },
					Statuses:   v.statuses,
					Style:      v.opts.BarStyle,
					Height:     rollupH,
					Compact:    true,
					Inspection: v.state.Inspection(),
				}).Style(s.Width(s.Fill), s.MinWidth(0))
			})
		})
	})
}

func (v *viewEnv) renderMachineHeaderContent(
	entryMemo *ui.Memo[*machineEntry],
	healthMemo *ui.Memo[*machineHealthSnap],
	toneMemo *ui.Memo[*theme.Tone],
	hasRoleMemo *ui.Memo[bool],
	countTextMemo *ui.Memo[string],
	chevronAnim *ui.Animated,
) {
	ui.Box().Style(
		s.Size(8, 8),
		s.Radius(theme.RadiusPill),
		s.NoShrink(true),
		s.Background(func() s.Color { return toneMemo.Get().Mark }),
	).AccessHidden(true)

	ui.Text(func() string { return entryMemo.Get().machine.Name }).Style(
		s.FontWeight(s.Semibold),
		s.SingleLine(true),
		s.Ellipsis("…"),
		s.MinWidth(48),
		s.Shrink(1),
		paintutil.PrimaryBody(v.tokens),
	)

	ui.Show(hasRoleMemo, func() {
		ui.Text(func() string { return entryMemo.Get().machine.Role }).Style(
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.MinWidth(0),
			s.Shrink(3),
			paintutil.Caption(v.tokens),
		).AccessHidden(true)
	})

	ui.Row().Style(
		s.NoShrink(true),
		s.Gap(theme.SpaceHairline),
		s.Align(s.Center),
	).AccessHidden(true).Children(func() {
		ui.Text(countTextMemo.Get).Style(
			s.FontFeatures("tnum"),
			s.NoWrap(true),
			paintutil.Caption(v.tokens),
		)
		ui.Icon(func() *ui.SVG {
			if v.rtl.Get() {
				return icons.ChevronLeft()
			}
			return icons.ChevronRight()
		}).Style(
			s.Size(12, 12),
			s.NoShrink(true),
			paintutil.TertiaryText(v.tokens),
			ui.LivePose(ui.AnimatedPose{Rotate: chevronAnim}),
		)
	})

	ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

	ui.Row().Style(
		s.MinWidth(0),
		s.Shrink(2),
		s.Gap(theme.SpaceTight),
		s.Align(s.Center),
	).AccessHidden(true).Children(func() {
		ui.Show(func() bool {
			return healthMemo.Get().affected > 0
		}, func() {
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "machineViewIssueCount", map[string]any{
					"count": healthMemo.Get().affected,
				})
			}).Style(
				s.FontWeight(s.Medium),
				s.FontFeatures("tnum"),
				s.NoWrap(true),
				s.NoShrink(true),
				paintutil.CaptionSize(v.tokens),
				s.TextColor(func() s.Color { return toneMemo.Get().Text }),
			)
		})

		ui.Show(func() bool {
			return entryMemo.Get().machine.Detail != ""
		}, func() {
			ui.Text(func() string { return entryMemo.Get().machine.Detail }).Style(
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.MinWidth(0),
				s.Shrink(2),
				paintutil.CaptionSize(v.tokens),
				s.TextColor(func() s.Color {
					tok := v.tokens.Get()
					if healthMemo.Get().affected > 0 {
						return tok.Text.Secondary
					}
					return tok.Text.Tertiary
				}),
			)
		})
	})
}

func (v *viewEnv) renderMachineServices(
	entryMemo *ui.Memo[*machineEntry],
	openMemo *ui.Memo[bool],
	gm groupMotion,
	panelOut *ui.Element,
) {
	ui.Show(func() bool {
		if openMemo.Get() {
			return true
		}
		return !gm.settled.Get()
	}, func() {
		svcTableMemo := ui.NewMemoFunc(func() *serviceTable {
			value := buildServiceTable(entryMemo.Get().machine.Services)
			return &value
		}, nil)
		hasServicesMemo := ui.NewMemo(func() bool {
			return len(svcTableMemo.Get().keys) > 0
		})

		clip := ui.Column().
			Disabled(func() bool { return !openMemo.Get() }).
			DimDisabled(false).
			AccessHidden(func() bool { return !openMemo.Get() })
		*panelOut = clip
		ui.OnCleanup(func() {
			*panelOut = ui.Element{}
		})

		var innerSize ui.Reader[ui.Size]
		clip.Children(func() {
			inner := ui.Column().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.NoShrink(true),
				ui.LiveOpacity(gm.opacity),
			)
			innerSize = inner.Size()
			inner.Children(func() {
				ui.Show(func() bool {
					return !hasServicesMemo.Get()
				}, func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
						paintutil.BorderHairline(v.tokens),
						s.Padding(theme.SpaceTight, v.padH),
					).Children(func() {
						ui.Text(func() string {
							return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "machineViewNoServices", nil)
						}).Style(paintutil.Caption(v.tokens))
					})
				})

				ui.Show(hasServicesMemo, func() {
					mount.ForStrings(func() []string { return svcTableMemo.Get().keys }, func(sk string) {
						v.renderServiceRow(sk, svcTableMemo)
					})
				})
			})
		})

		clip.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				open := openMemo.Get()
				settled := gm.settled.Get()
				if open && settled {
					return s.Attr{}
				}
				p := gm.open.Get()
				if open && p >= 1 {
					return s.Attr{}
				}
				if innerSize == nil {
					return s.Height(0)
				}
				h := innerSize.Get().Height
				if h <= 0 {
					return s.Height(0)
				}
				return s.Height(p * h)
			}),
		)
	})
}

func (v *viewEnv) renderServiceRow(svcKey string, svcTableMemo *ui.Memo[*serviceTable]) {
	entryMemo := ui.NewMemoFunc(func() *serviceEntry {
		value := svcTableMemo.Get().byKey[svcKey]
		return &value
	}, nil)

	nameMemo := ui.NewMemo(func() string {
		e := entryMemo.Get()
		return serviceDisplayName(e.service, e.index)
	})

	type svcStatusSnap struct {
		resolved resolvedRollupStatus
		healthy  bool
	}
	statusMemo := ui.NewMemoFunc(func() *svcStatusSnap {
		e := entryMemo.Get()
		dict := *v.dictMemo.Get()
		res := dict.lookup(serviceCurrentStatus(e.service))
		return &svcStatusSnap{resolved: res, healthy: dict.isHealthy(res)}
	}, nil)

	toneMemo := ui.NewMemoFunc(func() *theme.Tone {
		tok := v.tokens.Get()
		value := statusbar.ResolveTone(tok, statusMemo.Get().resolved.status)
		return &value
	}, func(a, b *theme.Tone) bool { return *a == *b })

	hasRoleMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().service.Role != ""
	})

	barH := float32(16)
	if v.opts.BarStyle == statusbar.StyleBlock {
		barH = 10
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceHairline),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		paintutil.BorderHairline(v.tokens),
		s.Padding(theme.SpaceTight, v.padH),
		s.PaddingStart(v.padH+theme.SpaceControl),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
		).Children(func() {
			ui.Box().Style(
				s.Size(6, 6),
				s.Radius(theme.RadiusPill),
				s.NoShrink(true),
				s.Background(func() s.Color { return toneMemo.Get().Mark }),
			).AccessHidden(true)

			ui.Text(nameMemo.Get).Style(
				s.FontWeight(s.Medium),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.MinWidth(48),
				s.Shrink(1),
				paintutil.PrimaryLabel(v.tokens),
			)

			ui.Show(hasRoleMemo, func() {
				ui.Text(func() string { return entryMemo.Get().service.Role }).Style(
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(3),
					paintutil.Caption(v.tokens),
				).AccessHidden(true)
			})

			ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

			ui.Show(func() bool {
				return entryMemo.Get().service.Uptime != ""
			}, func() {
				ui.Text(func() string { return entryMemo.Get().service.Uptime }).Style(
					s.FontFeatures("tnum"),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(2),
					paintutil.CaptionSize(v.tokens),
					s.TextColor(func() s.Color {
						if !statusMemo.Get().healthy {
							return toneMemo.Get().Text
						}
						return v.tokens.Get().Text.Tertiary
					}),
				)
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(0, theme.SpaceMicro),
		).Children(func() {
			statusbar.Bar(func() []statusbar.Segment { return entryMemo.Get().service.Segments }, statusbar.Options{
				Label:      nameMemo.Get,
				Statuses:   v.statuses,
				Style:      v.opts.BarStyle,
				Height:     barH,
				Compact:    true,
				Inspection: v.state.Inspection(),
			}).Style(s.Width(s.Fill), s.MinWidth(0))
		})
	})
}
