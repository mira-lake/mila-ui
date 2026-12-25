package machineview

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// View renders a collapsible multi-machine service status overview backed by
// [status.Bar] strips and a shared interactive [status.BarLegend].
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
	ui.OnCleanup(func() { disSentinel = ui.Element{} })
	disabledNow := func() bool {
		return mount.DisabledSync(root, disSentinel)
	}

	rtlReader := mount.WatchRTL(c, root)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	reducedReader := motion.Reduced()

	availableMemo := ui.NewMemo(func() bool {
		dis := effDisabled.Get()
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		return !dis && !wh && wa && iv
	})
	reducedMemo := ui.NewMemo(func() bool {
		red := reducedReader.Get()
		avail := availableMemo.Get()
		return red || !avail
	})

	var dicts dictCache
	dictMemo := ui.NewMemoFunc(func() *rollupDict {
		value := dicts.get(c, readStatuses())
		return &value
	}, func(a, b *rollupDict) bool {
		return a != nil && b != nil && a.gen == b.gen
	})

	tableMemo := ui.NewMemoFunc(func() *machineTable {
		value := buildMachineTable(readMachines())
		return &value
	}, nil)

	summaryMemo := ui.NewMemoFunc(func() *Summary {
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
		if !availableMemo.Peek() || disabledNow() {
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
			ui.Show(hasMachinesMemo, func() {
				status.BarLegend(readStatuses, status.BarLegendOptions{
					Counts:     func() map[status.BarStatusID]int { return summaryMemo.Get().SegmentCounts },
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

	ui.Show(hasMachinesMemo, func() {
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
	hasMachinesMemo := ui.NewMemo(func() bool {
		return v.summaryMemo.Get().TotalMachines > 0
	})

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
			ui.Show(hasMachinesMemo, func() {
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
	pillMemo := ui.NewMemoFunc(func() *healthPillSpec {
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
			case status.BarToneDanger:
				spec.tone = tag.Danger
			case status.BarToneWarning:
				spec.tone = tag.Warning
			case status.BarToneInfo:
				spec.tone = tag.Processing
			case status.BarToneSuccess:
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
