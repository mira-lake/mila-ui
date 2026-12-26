package machineview

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/statusbar"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// View renders a collapsible multi-machine service status overview backed by
// [statusbar.Bar] strips and a shared interactive [statusbar.Legend].
//
// Callers usually retain a [State] across updates to drive bulk disclosure
// helpers or inspect shared legend spotlighting. Passing a nil state falls back
// to component-local state so interactive toggles and legend spotlighting still
// work within the mounted view.
//
// Each machine expands to show every monitored service's own full-width history
// bar and collapses into a compact header line above a full-width worst-case
// rolled-up status bar (when services align or SummarySegments is supplied).
// Hovering or pinning a status in the shared legend spotlights matching
// intervals across both collapsed and expanded machines simultaneously.
func View[V ui.ListValue[Machine]](state *State, machines V, o Options) ui.Element {
	return mountView(state, readers.SplitList[Machine](machines), o)
}

func mountView(state *State, split readers.List[Machine], o Options) ui.Element {
	c := ui.Current()
	if state == nil {
		state = &State{}
	}
	readMachines := machineSource(split)
	readStatuses := statusSource(o.Statuses)
	titleMemo := ui.NewMemo(func() string {
		if t := prop.ReadText(o.Title); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "machineViewTitle", nil)
	})

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	).Role(ui.RoleGroup).Label(titleMemo.Get)

	tokens := paintutil.ObserveTheme(root)
	effDisabled := paintutil.EffectiveDisabled(root)
	disSentinel := paintutil.DisabledProbe(root)
	ui.OnCleanup(func() {
		disSentinel = ui.Element{}
		state.aliases = nil
	})
	disabledNow := func() bool {
		return mount.DisabledSync(root, disSentinel)
	}

	rtlReader := mount.WatchRTL(c, root)
	gate := overlay.TrackAvailability(root, effDisabled, nil)
	reducedReader := motion.Reduced()
	reducedMemo := ui.NewMemo(func() bool {
		a := gate.Get()
		return reducedReader.Get() || !a.InView || a.Disabled || a.Hidden || a.Inactive
	})

	dictMemo := readers.MemoFunc(func() *rollupDict {
		value := buildRollupDict(c, readStatuses())
		return &value
	}, nil)

	tableMemo := readers.MemoFunc(func() *machineTable {
		value := buildMachineTable(readMachines())
		return &value
	}, nil)

	groups := make(map[string]groupElements)
	var previousKeys []string
	readers.Watch(func() bool {
		return slices.Equal(previousKeys, tableMemo.Get().keys)
	}, func() {
		table := tableMemo.Peek()
		aliases := make(map[string]bool, len(table.keys))
		for _, entry := range table.byKey {
			if _, seen := aliases[entry.id]; !seen || entry.machine.ID != "" {
				aliases[entry.id] = entry.machine.ID == ""
			}
		}
		state.bindAliases(aliases)
		if len(table.keys) != 0 && len(previousKeys) != 0 && !effDisabled.Peek() && !disabledNow() {
			restoreGroupFocus(groups, previousKeys, table.byKey)
		}
		previousKeys = table.keys
	})

	summaryMemo := readers.MemoFunc(func() *Summary {
		dict := *dictMemo.Get()
		machines := readMachines()
		if o.HideHeader && o.HideLegend {
			return &Summary{TotalMachines: len(machines)}
		}
		value := summarizeWithDict(machines, dict, !o.HideLegend)
		return &value
	}, sameSummary)

	padH := theme.SpaceGroup
	if o.Flat {
		padH = theme.SpaceMicro
	}
	v := &viewEnv{
		groups:      groups,
		c:           c,
		opts:        o,
		state:       state,
		tokens:      tokens,
		rtl:         rtlReader,
		statuses:    readStatuses,
		dictMemo:    dictMemo,
		tableMemo:   tableMemo,
		summaryMemo: summaryMemo,
		effDisabled: effDisabled,
		disabledNow: disabledNow,
		reducedMemo: reducedMemo,
		padH:        padH,
	}

	// Scope Escape strictly inside this view's root and only while a shared
	// legend pin is active, so sibling fleets and host overlays never collide.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 || c.FocusTakesText() {
			return false
		}
		ui.Flush()
		if a := gate.Peek(); !a.InView || a.Disabled || a.Hidden || a.Inactive || disabledNow() {
			return false
		}
		insp := state.Inspection()
		if insp == nil || insp.Pinned() == "" {
			return false
		}
		insp.Clear()
		return true
	})

	hasMachinesMemo := ui.NewMemo(func() bool {
		return len(tableMemo.Get().keys) > 0
	})

	root.Children(func() {
		if !o.HideHeader {
			v.renderFleetHeader(titleMemo)
		}
		if !o.HideLegend {
			ui.Show(hasMachinesMemo.Get, func() {
				statusbar.Legend(readStatuses, statusbar.LegendOptions{
					Counts:     func() map[statusbar.StatusID]int { return summaryMemo.Get().SegmentCounts },
					Style:      o.BarStyle,
					ShowCounts: true,
					Inspection: state.Inspection(),
				}).Style(s.Width(s.Fill), s.MinWidth(0))
			})
		}
		v.renderMachineList(hasMachinesMemo)
		v.renderRangeFooter(hasMachinesMemo)
	})

	return root
}

// Before the keyed list unmounts a focused group, prefer its next surviving
// neighbor. At equal distances the following row wins.
func restoreGroupFocus(groups map[string]groupElements, prev []string, current map[string]machineEntry) {
	for i, key := range prev {
		if _, ok := current[key]; ok || !ui.Untrack(groups[key].card.FocusWithin) {
			continue
		}
		for distance := 1; distance < len(prev); distance++ {
			for _, j := range [...]int{i + distance, i - distance} {
				if j < 0 || j >= len(prev) {
					continue
				}
				if _, ok := current[prev[j]]; ok {
					groups[prev[j]].trigger.Focus()
					return
				}
			}
		}
		return
	}
}

func (v *viewEnv) renderMachineList(hasMachinesMemo *ui.Memo[bool]) {
	ui.Show(func() bool {
		return !hasMachinesMemo.Get()
	}, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(theme.SpaceControl, theme.SpaceGroup),
			s.Align(s.Center),
			paintutil.Inset(v.tokens),
		).Children(func() {
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(v.c), "machineViewEmpty", nil)
			}).Style(paintutil.BodySize(v.tokens), paintutil.TertiaryText(v.tokens))
		})
	})

	ui.Show(hasMachinesMemo.Get, func() {
		col := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
			s.Overflow(s.Clip),
		)
		if !v.opts.Flat {
			col.Style(paintutil.Panel(v.tokens))
		}
		col.Children(func() {
			mount.ForStrings(func() []string { return v.tableMemo.Get().keys }, func(key string) {
				v.renderMachineGroup(key)
			})
		})
	})
}

func (v *viewEnv) renderRangeFooter(hasMachinesMemo *ui.Memo[bool]) {
	if v.opts.StartLabel == nil && v.opts.EndLabel == nil {
		return
	}
	ui.Show(func() bool {
		return hasMachinesMemo.Get() && (prop.ReadText(v.opts.StartLabel) != "" || prop.ReadText(v.opts.EndLabel) != "")
	}, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceInline),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Padding(0, theme.SpaceMicro),
		).Children(func() {
			captionStyle := s.Of(
				paintutil.MicroCaption(v.tokens),
				s.FontFeatures("tnum"),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
			mount.Text(v.opts.StartLabel, captionStyle)
			mount.Text(v.opts.EndLabel, captionStyle)
		})
	})
}

func (v *viewEnv) renderFleetHeader(titleMemo *ui.Memo[string]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Wrap(true),
		s.Gap(theme.SpaceTight),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
	).Children(func() {
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(140),
			s.Gap(theme.SpaceHairline),
		).Children(func() {
			ui.Text(titleMemo.Get).Style(
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.FontWeight(s.Semibold),
				s.FontSize(func() float32 { return v.tokens.Get().Typography.Section }),
				paintutil.PrimaryText(v.tokens),
			)
			mount.OptionalText(v.opts.Subtitle,
				s.SingleLine(true),
				s.Ellipsis("…"),
				paintutil.Caption(v.tokens),
			)
		})

		ui.Row().Style(
			s.NoShrink(true),
			s.Wrap(true),
			s.Gap(theme.SpaceTight),
			s.Align(s.Center),
		).Children(func() {
			ui.Show(func() bool { return v.summaryMemo.Get().TotalMachines > 0 }, func() {
				v.renderFleetHealthPill()
			})
			if v.opts.HeaderActions != nil {
				ui.Row().Style(
					s.NoShrink(true),
					s.Gap(theme.SpaceMicro),
					s.Align(s.Center),
				).Children(v.opts.HeaderActions)
			}
		})
	})
}

type healthPillSpec struct {
	text  string
	tone  tag.Tone
	color s.Color
}

func (v *viewEnv) renderFleetHealthPill() {
	pillMemo := readers.MemoFunc(func() *healthPillSpec {
		summary := v.summaryMemo.Get()
		dict := *v.dictMemo.Get()
		locale := i18n.ResolveLocaleIn(v.c)
		spec := healthPillSpec{
			tone: tag.Success,
			text: i18n.TextFor(locale, "machineViewAllHealthy", nil),
		}
		if summary.AffectedMachines > 0 {
			worst := dict.lookup(summary.WorstStatus)
			spec.text = i18n.TextFor(locale, "machineViewHealthyRatio", map[string]any{
				"healthy": summary.HealthyMachines,
				"total":   summary.TotalMachines,
			})
			spec.color = worst.status.Color
			switch worst.status.Tone {
			case statusbar.ToneDanger:
				spec.tone = tag.Danger
			case statusbar.ToneWarning:
				spec.tone = tag.Warning
			case statusbar.ToneInfo:
				spec.tone = tag.Processing
			case statusbar.ToneSuccess:
				spec.tone = tag.Success
			default:
				spec.tone = tag.Neutral
			}
		}
		return &spec
	}, func(a, b *healthPillSpec) bool { return *a == *b })

	tag.Tag(func() string { return pillMemo.Get().text }, tag.Options{
		Tone:  func() tag.Tone { return pillMemo.Get().tone },
		Color: func() s.Color { return pillMemo.Get().color },
		Size:  tag.Micro,
		Pill:  true,
		Dot:   true,
	}).Style(s.FontFeatures("tnum")).Role(ui.RoleStatus).Label(func() string { return pillMemo.Get().text })
}
