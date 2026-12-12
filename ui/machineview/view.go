package machineview

import (
	"hash/fnv"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type dictCache struct {
	ready  bool
	locale string
	custom []status.BarStatus
	dict   rollupDict
}

func (l *dictCache) get(c *ui.Context, custom []status.BarStatus) rollupDict {
	locale := i18n.ResolveLocaleIn(c)
	if l.ready && l.locale == locale && slices.Equal(l.custom, custom) {
		return l.dict
	}
	l.ready = true
	l.locale = locale
	if len(custom) == 0 {
		l.custom = l.custom[:0]
	} else {
		l.custom = append(l.custom[:0], custom...)
	}
	l.dict = buildRollupDict(c, custom)
	return l.dict
}

type rollupCache struct {
	ready    bool
	override bool
	locale   string
	hash     uint64
	rollup   RollupResult
}

func machineRollupFingerprint(m Machine, custom []status.BarStatus) uint64 {
	h := fnv.New64a()
	writeStr := func(str string) {
		_, _ = h.Write([]byte(str))
		_, _ = h.Write([]byte{0})
	}
	writeInt := func(v int) {
		var buf [8]byte
		u := uint64(v)
		for i := range 8 {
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

func (l *rollupCache) get(c *ui.Context, m Machine, custom []status.BarStatus, dict rollupDict) RollupResult {
	if len(m.SummarySegments) > 0 {
		if !l.override || !slices.Equal(l.rollup.Segments, m.SummarySegments) {
			l.rollup = rollupMachineWithDict(c, m, dict)
			l.override = true
		}
		return l.rollup
	}
	locale := i18n.ResolveLocaleIn(c)
	fp := machineRollupFingerprint(m, custom)
	if l.ready && !l.override && l.locale == locale && l.hash == fp {
		return l.rollup
	}
	l.ready = true
	l.override = false
	l.locale = locale
	l.hash = fp
	l.rollup = rollupMachineWithDict(c, m, dict)
	return l.rollup
}

type machineEntry struct {
	key     string
	id      string
	index   int
	machine Machine
}

type machineTable struct {
	keys    []string
	byKey   map[string]machineEntry
	ordered []machineEntry
}

func buildMachineTable(machines []Machine) machineTable {
	if len(machines) == 0 {
		return machineTable{}
	}
	keys := make([]string, len(machines))
	ordered := make([]machineEntry, len(machines))
	byKey := make(map[string]machineEntry, len(machines))
	seen := make(map[string]int, len(machines))
	for i, m := range machines {
		id := machineIdentity(m, i)
		occ := seen[id]
		seen[id] = occ + 1
		key := id
		if occ > 0 {
			key = id + "\x00" + strconv.Itoa(occ)
		}
		entry := machineEntry{
			key:     key,
			id:      id,
			index:   i,
			machine: m,
		}
		keys[i] = key
		ordered[i] = entry
		byKey[key] = entry
	}
	return machineTable{
		keys:    keys,
		byKey:   byKey,
		ordered: ordered,
	}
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

type serviceEntry struct {
	key     string
	index   int
	service Service
}

type serviceTable struct {
	keys  []string
	byKey map[string]serviceEntry
}

func buildServiceTable(services []Service) serviceTable {
	if len(services) == 0 {
		return serviceTable{}
	}
	keys := make([]string, len(services))
	byKey := make(map[string]serviceEntry, len(services))
	seenIDs := make(map[string]int, len(services))
	for sIdx, svc := range services {
		var rk serviceRowKey
		if svc.ID != "" {
			occ := seenIDs[svc.ID]
			seenIDs[svc.ID] = occ + 1
			rk = serviceRowKey{id: svc.ID, occurrence: occ}
		} else {
			rk = serviceRowKey{id: serviceDisplayName(svc, sIdx), occurrence: sIdx, positional: true}
		}
		k := rk.keyString()
		keys[sIdx] = k
		byKey[k] = serviceEntry{key: k, index: sIdx, service: svc}
	}
	return serviceTable{keys: keys, byKey: byKey}
}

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
func View(state *State, o Options) ui.Element {
	c := ui.Current()
	readTitle, _, _ := readers.InitialString(o.Title, o.TitleFunc)
	readSubtitle, _, _ := readers.InitialString(o.Subtitle, o.SubtitleFunc)
	readMachines, _, _ := optMachines(o.Machines, o.MachinesFunc)
	readStatuses, _, _ := readers.InitialSlice(o.Statuses, o.StatusesFunc)
	readStartLabel, _, _ := readers.InitialString(o.StartLabel, o.StartLabelFunc)
	readEndLabel, _, _ := readers.InitialString(o.EndLabel, o.EndLabelFunc)
	readBarStyle, _, _ := readers.Initial(o.BarStyle, o.BarStyleFunc)
	readDefaultCollapsed, _, _ := readers.InitialBool(o.DefaultCollapsed, o.DefaultCollapsedFunc)
	readHideHeader, _, _ := readers.InitialBool(o.HideHeader, o.HideHeaderFunc)
	readHideLegend, _, _ := readers.InitialBool(o.HideLegend, o.HideLegendFunc)
	readFlat, _, _ := readers.InitialBool(o.Flat, o.FlatFunc)
	readOwnDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readState, stateDyn, _ := readers.Initial(state, o.StateFunc)
	localReducedOpt, _, _ := readers.InitialBool(o.ReduceMotion, o.ReduceMotionFunc)
	reducedReader := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	var localState State
	curState := func() *State {
		if st := readState(); st != nil {
			return st
		}
		return &localState
	}
	// liveState and liveDisabled read StateFunc/DisabledFunc directly without
	// waiting for a reactive batch's deferred Watch flush.
	liveState := func() *State {
		var st *State
		if o.StateFunc != nil {
			st = ui.Untrack(o.StateFunc)
		} else {
			st = state
		}
		if st != nil {
			return st
		}
		return &localState
	}
	liveDisabled := func() bool {
		if o.DisabledFunc != nil {
			return ui.Untrack(o.DisabledFunc)
		}
		return o.Disabled
	}

	titleMemo := ui.NewMemo(func() string {
		if t := readTitle(); t != "" {
			return t
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "machineViewTitle", nil)
	})

	// Keep caller-owned Disabled on root completely separate from internal
	// Options.Disabled/DisabledFunc so dynamic DisabledFunc updates never clear
	// a caller's chained root.Disabled(true).
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	).Role(ui.RoleGroup).Label(titleMemo.Get)

	probe := attachHostProbe(root)
	var actionsGuard *headerActionsGuard
	if o.HeaderActions != nil {
		actionsGuard = &headerActionsGuard{
			ver: ui.NewSignal[uint64](0).OwnedWrite(),
		}
		root.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				actionsGuard.pressed = false
			case ui.InputPointerUp:
				if ev.Canceled {
					actionsGuard.pressed = false
					return
				}
				if ev.Button == 0 && actionsGuard.pressed &&
					(liveDisabled() || probe.SyncDisabled() || liveState() != actionsGuard.pressState) {
					actionsGuard.pressed = false
					actionsGuard.ver.Set(actionsGuard.ver.Peek() + 1)
				}
			}
		})
	}
	tokens := probe.Tokens()
	rtlReader := mount.WatchRTL(c, root)
	inView := root.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	var stateGen uint64
	var stateGenSig *ui.Signal[uint64]
	if stateDyn {
		stateGenSig = ui.NewSignal[uint64](0).OwnedWrite()
		ui.Watch(func() *State {
			_ = winHidden.Get()
			return curState()
		}, func(next, prev *State) {
			if next != prev {
				stateGen++
				stateGenSig.Set(stateGen)
			}
		})
	}

	effDisabled := ui.NewMemo(func() bool {
		own := readOwnDisabled()
		anc := probe.Get()
		return own || anc
	})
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
	dictMemo := ui.NewMemoFunc(func() rollupDict {
		return dicts.get(c, readStatuses())
	}, nil)

	tableMemo := ui.NewMemoFunc(func() machineTable {
		return buildMachineTable(readMachines())
	}, nil)

	summaryMemo := ui.NewMemoFunc(func() Summary {
		hideHeader := readHideHeader()
		hideLegend := readHideLegend()
		dict := dictMemo.Get()
		machines := readMachines()
		if hideHeader && hideLegend {
			return Summary{TotalMachines: len(machines)}
		}
		return summarizeWithDict(machines, dict, !hideLegend)
	}, nil)

	// Scope Escape strictly inside this view's root and only while a shared
	// legend pin is active, so sibling fleets and host overlays never collide.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyEscape || ev.Mods != 0 {
			return false
		}
		if c.FocusTakesText() {
			return false
		}
		if !availableMemo.Peek() || probe.SyncDisabled() || liveDisabled() {
			return false
		}
		insp := liveState().Inspection()
		if insp == nil || insp.Pinned() == "" {
			return false
		}
		insp.Clear()
		return true
	})

	hasMachinesMemo := ui.NewMemo(func() bool {
		return len(tableMemo.Get().keys) > 0
	})
	showHeaderMemo := ui.NewMemo(func() bool {
		return !readHideHeader()
	})
	showLegendMemo := ui.NewMemo(func() bool {
		return !readHideLegend() && hasMachinesMemo.Get()
	})
	showEmptyMemo := ui.NewMemo(func() bool {
		return !hasMachinesMemo.Get()
	})
	showFooterMemo := ui.NewMemo(func() bool {
		return hasMachinesMemo.Get() && (readStartLabel() != "" || readEndLabel() != "")
	})
	machineKeysMemo := ui.NewMemoFunc(func() []string {
		return tableMemo.Get().keys
	}, slices.Equal)

	root.Children(func() {
		body := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceControl),
		)
		ui.Watch(probe.Get, func(ancDis, _ bool) {
			if body.Valid() {
				body.DimDisabled(!ancDis)
			}
		})
		if disabledDyn {
			body.Disabled(readOwnDisabled)
		} else if initDisabled {
			body.Disabled(true)
		}

		body.Children(func() {
			ui.Show(showHeaderMemo.Get, func() {
				renderFleetHeader(c, tokens, titleMemo, readSubtitle, summaryMemo, dictMemo, o.HeaderActions, stateGenSig, actionsGuard, liveState, liveDisabled, probe)
			})

			ui.Show(showLegendMemo.Get, func() {
				status.BarLegend(status.BarLegendOptions{
					StatusesFunc: readStatuses,
					CountsFunc:   func() map[status.BarStatusID]int { return summaryMemo.Get().SegmentCounts },
					StyleFunc:    readBarStyle,
					ShowCounts:   true,
					InspectionFunc: func() *status.BarInspection {
						return curState().Inspection()
					},
					DisabledFunc:     effDisabled.Get,
					ReduceMotionFunc: localReducedOpt,
				})
			})

			ui.Show(showEmptyMemo.Get, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(theme.SpaceControl, theme.SpaceGroup),
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						return tokens.Get().InsetStyle()
					}),
				).Children(func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "machineViewEmpty", nil)
					}).Style(s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Tertiary))
					}))
				})
			})

			ui.Show(hasMachinesMemo.Get, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(0),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						if readFlat() {
							return s.Attr{}
						}
						return tok.PanelStyle()
					}),
				).Children(func() {
					ui.For(machineKeysMemo.Get, func(key string) string { return key }, func(key string) {
						renderMachineGroup(
							c,
							key,
							tableMemo,
							tokens,
							rtlReader,
							curState,
							liveState,
							&stateGen,
							readStatuses,
							readBarStyle,
							readDefaultCollapsed,
							readFlat,
							dictMemo,
							probe,
							liveDisabled,
							effDisabled,
							reducedMemo,
							localReducedOpt,
						)
					})
				})
			})

			ui.Show(showFooterMemo.Get, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(theme.SpaceInline),
					s.Justify(s.SpaceBetween),
					s.Align(s.Center),
					s.Padding(0, theme.SpaceMicro),
				).Children(func() {
					captionStyle := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Micro),
							s.FontFeatures("tnum"),
							s.TextColor(tok.Text.Tertiary),
							s.SingleLine(true),
							s.Ellipsis("…"),
						)
					})
					ui.Text(readStartLabel).Style(captionStyle)
					ui.Text(readEndLabel).Style(captionStyle)
				})
			})
		})
	})

	return root
}

type headerActionsGuard struct {
	ver        *ui.Signal[uint64]
	pressed    bool
	pressState *State
}

func renderFleetHeader(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	titleMemo *ui.Memo[string],
	readSubtitle func() string,
	summaryMemo *ui.Memo[Summary],
	dictMemo *ui.Memo[rollupDict],
	headerActions func(),
	stateGenSig *ui.Signal[uint64],
	actionsGuard *headerActionsGuard,
	liveState func() *State,
	liveDisabled func() bool,
	probe *hostProbe,
) {
	hasSubtitleMemo := ui.NewMemo(func() bool {
		return readSubtitle() != ""
	})
	hasMachinesMemo := ui.NewMemo(func() bool {
		return summaryMemo.Get().TotalMachines > 0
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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Section), s.TextColor(tok.Text.Primary))
				}),
			)
			ui.Show(hasSubtitleMemo.Get, func() {
				ui.Text(readSubtitle).Style(
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				)
			})
		})

		ui.Row().Style(
			s.NoShrink(true),
			s.Wrap(true),
			s.Gap(theme.SpaceTight),
			s.Align(s.Center),
		).Children(func() {
			ui.Show(hasMachinesMemo.Get, func() {
				renderFleetHealthPill(c, summaryMemo, dictMemo)
			})
			if headerActions != nil {
				type actionSlotKey struct {
					stateGen uint64
					guardVer uint64
				}
				wrap := ui.Row().Style(
					s.NoShrink(true),
					s.Gap(theme.SpaceMicro),
					s.Align(s.Center),
				)
				if actionsGuard != nil {
					wrap.ObserveInput(func(ev ui.InputEvent) {
						switch ev.Kind {
						case ui.InputPointerDown:
							if ev.Button == 0 && !liveDisabled() && !probe.SyncDisabled() {
								actionsGuard.pressed = true
								actionsGuard.pressState = liveState()
							} else {
								actionsGuard.pressed = false
							}
						case ui.InputPointerUp:
							if ev.Button == 0 && !ev.Canceled {
								valid := actionsGuard.pressed &&
									!liveDisabled() &&
									!probe.SyncDisabled() &&
									liveState() == actionsGuard.pressState
								actionsGuard.pressed = false
								if !valid {
									actionsGuard.ver.Set(actionsGuard.ver.Peek() + 1)
								}
							} else {
								actionsGuard.pressed = false
							}
						}
					})
				}
				wrap.Children(func() {
					mount.Keyed(func() actionSlotKey {
						var k actionSlotKey
						if stateGenSig != nil {
							k.stateGen = stateGenSig.Get()
						}
						if actionsGuard != nil {
							k.guardVer = actionsGuard.ver.Get()
						}
						return k
					}, func(_ actionSlotKey) {
						ui.Row().Style(
							s.NoShrink(true),
							s.Gap(theme.SpaceMicro),
							s.Align(s.Center),
						).Children(headerActions)
					})
				})
			}
		})
	})
}

type healthPillSpec struct {
	text  string
	tone  tag.Tone
	color s.Color
}

func renderFleetHealthPill(c *ui.Context, summaryMemo *ui.Memo[Summary], dictMemo *ui.Memo[rollupDict]) {
	pillMemo := ui.NewMemo(func() healthPillSpec {
		summary := summaryMemo.Get()
		dict := dictMemo.Get()
		locale := i18n.ResolveLocaleIn(c)
		spec := healthPillSpec{
			tone: tag.TagSuccess,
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
				spec.tone = tag.TagDanger
			case status.BarToneWarning:
				spec.tone = tag.TagWarning
			case status.BarToneInfo:
				spec.tone = tag.TagProcessing
			case status.BarToneSuccess:
				spec.tone = tag.TagSuccess
			default:
				spec.tone = tag.TagNeutral
			}
		}
		return spec
	})

	tag.Tag(func() string { return pillMemo.Get().text }, tag.Options{
		ToneFunc:  func() tag.Tone { return pillMemo.Get().tone },
		ColorFunc: func() s.Color { return pillMemo.Get().color },
		Size:      tag.TagMicro,
		Pill:      true,
		Dot:       true,
	}).Style(s.FontFeatures("tnum")).Role(ui.RoleStatus).Label(func() string { return pillMemo.Get().text })
}

type machineHealthSnap struct {
	worst    resolvedRollupStatus
	affected int
}

func renderMachineGroup(
	c *ui.Context,
	key string,
	tableMemo *ui.Memo[machineTable],
	tokens ui.Reader[*theme.Tokens],
	rtlReader ui.Reader[bool],
	curState func() *State,
	liveState func() *State,
	stateGen *uint64,
	readStatuses func() []status.BarStatus,
	readBarStyle func() status.BarStyle,
	readDefaultCollapsed func() bool,
	readFlat func() bool,
	dictMemo *ui.Memo[rollupDict],
	probe *hostProbe,
	liveDisabled func() bool,
	effDisabled *ui.Memo[bool],
	reducedMemo *ui.Memo[bool],
	localReducedOpt func() bool,
) {
	entryMemo := ui.NewMemoFunc(func() machineEntry {
		return tableMemo.Get().byKey[key]
	}, nil)

	openMemo := ui.NewMemo(func() bool {
		entry := entryMemo.Get()
		return curState().Expanded(entry.id, !readDefaultCollapsed())
	})

	healthMemo := ui.NewMemoFunc(func() machineHealthSnap {
		entry := entryMemo.Get()
		dict := dictMemo.Get()
		w, aff := machineLiveHealth(entry.machine, dict)
		return machineHealthSnap{worst: w, affected: aff}
	}, nil)

	toneMemo := ui.NewMemo(func() theme.Tone {
		tok := *tokens.Get()
		return status.ResolveBarTone(tok, healthMemo.Get().worst.status)
	})

	var rollups rollupCache
	rollupMemo := ui.NewMemoFunc(func() RollupResult {
		open := openMemo.Get()
		entry := entryMemo.Get()
		statuses := readStatuses()
		dict := dictMemo.Get()
		if open {
			return RollupResult{}
		}
		return rollups.get(c, entry.machine, statuses, dict)
	}, nil)

	compactRollupMemo := ui.NewMemo(func() bool {
		return !openMemo.Get() && rollupMemo.Get().Aligned
	})

	initOpen := ui.Untrack(openMemo.Get)
	initRTL := rtlReader.Peek()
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

	openAnim := ui.NewAnimated(initProgress, ui.Animation{
		Duration: theme.DurationNormal,
		Ease:     ui.EaseOut,
	})
	chevronAnim := ui.NewAnimated(initAngle, ui.Animation{
		Duration: theme.DurationNormal,
		Ease:     ui.EaseOut,
	})
	opacityAnim := ui.NewAnimated(initOpacity, ui.Animation{
		Duration:  theme.DurationNormal,
		Ease:      ui.EaseOut,
		NonMotion: true,
	})

	settledSig := ui.NewSignal(true).OwnedWrite()
	ui.Watch(openAnim.Settled, func(settled, _ bool) {
		if settledSig.Peek() != settled {
			settledSig.Set(settled)
		}
	})

	type animSnap struct {
		open    bool
		rtl     bool
		reduced bool
	}
	readers.WatchSnapshot(func() animSnap {
		o := openMemo.Get()
		r := rtlReader.Get()
		red := reducedMemo.Get()
		return animSnap{open: o, rtl: r, reduced: red}
	}, func(next, prev animSnap) {
		target := float32(0)
		angle := float32(0)
		opacity := float32(0.7)
		if next.open {
			target = 1
			opacity = 1
			if next.rtl {
				angle = -90
			} else {
				angle = 90
			}
		}
		if next.reduced {
			paintutil.Snap(openAnim, target)
			paintutil.Snap(chevronAnim, angle)
			paintutil.Snap(opacityAnim, opacity)
			if !settledSig.Peek() {
				settledSig.Set(true)
			}
			return
		}
		if next.open != prev.open {
			if settledSig.Peek() {
				settledSig.Set(false)
			}
			openAnim.Set(target)
			chevronAnim.Set(angle)
			opacityAnim.Set(opacity)
		} else if next.rtl != prev.rtl {
			paintutil.Snap(chevronAnim, angle)
		}
	})

	var (
		triggerEl  ui.Element
		rollupWrap ui.Element
		panelWrap  ui.Element
	)

	// Register focus transfer before mounting rollupWrap and panelWrap so
	// programmatic expand/collapse moves focus cleanly to the disclosure
	// trigger before the outgoing region is disabled or unmounted.
	ui.Watch(openMemo.Get, func(nextOpen, prevOpen bool) {
		if nextOpen == prevOpen {
			return
		}
		if effDisabled.Peek() || probe.SyncDisabled() || liveDisabled() || !triggerEl.Valid() {
			return
		}
		if nextOpen && rollupWrap.Valid() && ui.Untrack(rollupWrap.FocusWithin) {
			triggerEl.Focus()
		} else if !nextOpen && panelWrap.Valid() && ui.Untrack(panelWrap.FocusWithin) {
			triggerEl.Focus()
		}
	})

	showBodyMemo := ui.NewMemo(func() bool {
		open := openMemo.Get()
		settled := settledSig.Get()
		if open {
			return true
		}
		return !settled
	})

	cardBox := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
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
		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceHairline),
			s.Dynamic(func() s.Attr {
				padH := theme.SpaceGroup
				if readFlat() {
					padH = theme.SpaceMicro
				}
				return s.Padding(theme.SpaceTight, padH)
			}),
		).Children(func() {
			disclosureLabelMemo := ui.NewMemo(func() string {
				name := entryMemo.Get().machine.Name
				locale := i18n.ResolveLocaleIn(c)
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
				locale := i18n.ResolveLocaleIn(c)
				if n > 0 {
					return i18n.TextFor(locale, "machineViewServiceCount", map[string]any{"count": n})
				}
				return i18n.TextFor(locale, "machineViewNoServices", nil)
			})
			hasAffectedMemo := ui.NewMemo(func() bool {
				return healthMemo.Get().affected > 0
			})
			hasDetailMemo := ui.NewMemo(func() bool {
				return entryMemo.Get().machine.Detail != ""
			})

			trigger := button.Button(disclosureLabelMemo.Get, button.Options{
				Style: button.Style{
					Size:             button.Compact,
					Variant:          button.Quiet,
					DisabledFunc:     effDisabled.Get,
					ReduceMotionFunc: reducedMemo.Get,
				},
				Content: func() {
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
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
						}),
					)

					ui.Show(hasRoleMemo.Get, func() {
						ui.Text(func() string { return entryMemo.Get().machine.Role }).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Shrink(3),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}),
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
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}),
						)
						ui.Icon(func() *ui.SVG {
							if rtlReader.Get() {
								return icons.ChevronLeft()
							}
							return icons.ChevronRight()
						}).Style(
							s.Size(12, 12),
							s.NoShrink(true),
							s.TextColor(func() s.Color { return tokens.Get().Text.Tertiary }),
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
						ui.Show(hasAffectedMemo.Get, func() {
							ui.Text(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "machineViewIssueCount", map[string]any{
									"count": healthMemo.Get().affected,
								})
							}).Style(
								s.FontWeight(s.Medium),
								s.FontFeatures("tnum"),
								s.NoWrap(true),
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(toneMemo.Get().Text))
								}),
							)
						})

						ui.Show(hasDetailMemo.Get, func() {
							ui.Text(func() string { return entryMemo.Get().machine.Detail }).Style(
								s.FontFeatures("tnum"),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.MinWidth(0),
								s.Shrink(2),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									ink := tok.Text.Tertiary
									if healthMemo.Get().affected > 0 {
										ink = tok.Text.Secondary
									}
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
								}),
							)
						})
					})
				},
			})

			triggerEl = trigger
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

			var (
				pressArmed    bool
				pressStateGen uint64
				pressState    *State
				pointerUpSeen bool
				allowPointer  bool
			)
			trigger.ObserveInput(func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					pointerUpSeen = false
					allowPointer = false
					if ev.Button == 0 {
						pressArmed = true
						pressStateGen = *stateGen
						pressState = liveState()
					} else {
						pressArmed = false
						pressState = nil
					}
				case ui.InputPointerUp:
					if ev.Button == 0 {
						pointerUpSeen = true
						allowPointer = pressArmed && !ev.Canceled && pressStateGen == *stateGen && pressState != nil && liveState() == pressState
						pressArmed = false
					} else {
						pressArmed = false
						pressState = nil
					}
				case ui.InputKeyDown:
					pointerUpSeen = false
					allowPointer = false
					pressArmed = false
					pressState = nil
				}
			})

			trigger.OnClick(func() {
				fromPointer := pointerUpSeen
				if fromPointer {
					ok := allowPointer
					pointerUpSeen = false
					allowPointer = false
					if !ok {
						pressState = nil
						return
					}
				}
				if effDisabled.Peek() || probe.SyncDisabled() || liveDisabled() {
					pressState = nil
					return
				}
				st := liveState()
				if fromPointer && st != pressState {
					pressState = nil
					return
				}
				pressState = nil
				entry := entryMemo.Peek()
				nextOpen := !st.expandedPeek(entry.id, !ui.Untrack(readDefaultCollapsed))
				st.SetExpanded(entry.id, nextOpen)
			})

			// When collapsed and services align (or SummarySegments was provided),
			// render a full-width slim synthesized worst-case rollup bar directly
			// beneath the header row so every time slot spans 100% width.
			ui.Show(compactRollupMemo.Get, func() {
				rollupWrap = ui.Box().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(0, theme.SpaceMicro),
				)
				ui.OnCleanup(func() {
					rollupWrap = ui.Element{}
				})
				rollupWrap.Children(func() {
					status.Bar(status.BarOptions{
						LabelFunc:    func() string { return entryMemo.Get().machine.Name },
						SegmentsFunc: func() []status.BarSegment { return rollupMemo.Get().Segments },
						StatusesFunc: readStatuses,
						StyleFunc:    readBarStyle,
						HeightFunc: func() float32 {
							if readBarStyle() == status.BarStyleBlock {
								return 12
							}
							return 18
						},
						Compact: true,
						InspectionFunc: func() *status.BarInspection {
							return curState().Inspection()
						},
						DisabledFunc:     effDisabled.Get,
						ReduceMotionFunc: localReducedOpt,
					})
				})
			})
		})

		ui.Show(showBodyMemo.Get, func() {
			bodyDisabledMemo := ui.NewMemo(func() bool {
				return !openMemo.Get() || effDisabled.Get()
			})
			svcTableMemo := ui.NewMemoFunc(func() serviceTable {
				return buildServiceTable(entryMemo.Get().machine.Services)
			}, nil)
			svcKeysMemo := ui.NewMemoFunc(func() []string {
				return svcTableMemo.Get().keys
			}, slices.Equal)
			hasServicesMemo := ui.NewMemo(func() bool {
				return len(svcTableMemo.Get().keys) > 0
			})
			noServicesMemo := ui.NewMemo(func() bool {
				return !hasServicesMemo.Get()
			})

			clip := ui.Column().
				Disabled(bodyDisabledMemo.Get).
				DimDisabled(false).
				AccessHidden(func() bool { return !openMemo.Get() })
			panelWrap = clip
			ui.OnCleanup(func() {
				panelWrap = ui.Element{}
			})

			var innerSize ui.Reader[ui.Size]
			clip.Children(func() {
				inner := ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					ui.LiveOpacity(opacityAnim),
				)
				innerSize = inner.Size()
				inner.Children(func() {
					ui.Show(noServicesMemo.Get, func() {
						ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								padH := theme.SpaceGroup
								if readFlat() {
									padH = theme.SpaceMicro
								}
								return s.Of(
									s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
									s.BorderColor(tok.Border.Hairline),
									s.Padding(theme.SpaceTight, padH),
								)
							}),
						).Children(func() {
							ui.Text(func() string {
								return i18n.TextFor(i18n.ResolveLocaleIn(c), "machineViewNoServices", nil)
							}).Style(s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
							}))
						})
					})

					ui.Show(hasServicesMemo.Get, func() {
						ui.For(svcKeysMemo.Get, func(sk string) string { return sk }, func(sk string) {
							renderServiceRow(
								sk,
								svcTableMemo,
								tokens,
								curState,
								readStatuses,
								readBarStyle,
								readFlat,
								dictMemo,
								bodyDisabledMemo,
								localReducedOpt,
							)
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
					settled := settledSig.Get()
					if open && settled {
						return s.Attr{}
					}
					p := openAnim.Get()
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
	})
}

func renderServiceRow(
	svcKey string,
	svcTableMemo *ui.Memo[serviceTable],
	tokens ui.Reader[*theme.Tokens],
	curState func() *State,
	readStatuses func() []status.BarStatus,
	readBarStyle func() status.BarStyle,
	readFlat func() bool,
	dictMemo *ui.Memo[rollupDict],
	disabledMemo *ui.Memo[bool],
	localReducedOpt func() bool,
) {
	entryMemo := ui.NewMemoFunc(func() serviceEntry {
		return svcTableMemo.Get().byKey[svcKey]
	}, nil)

	nameMemo := ui.NewMemo(func() string {
		e := entryMemo.Get()
		return serviceDisplayName(e.service, e.index)
	})

	type svcStatusSnap struct {
		resolved resolvedRollupStatus
		healthy  bool
	}
	statusMemo := ui.NewMemoFunc(func() svcStatusSnap {
		e := entryMemo.Get()
		dict := dictMemo.Get()
		res := dict.lookup(serviceCurrentStatus(e.service))
		return svcStatusSnap{resolved: res, healthy: dict.isHealthy(res)}
	}, nil)

	toneMemo := ui.NewMemo(func() theme.Tone {
		tok := *tokens.Get()
		return status.ResolveBarTone(tok, statusMemo.Get().resolved.status)
	})

	hasRoleMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().service.Role != ""
	})
	hasUptimeMemo := ui.NewMemo(func() bool {
		return entryMemo.Get().service.Uptime != ""
	})

	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceHairline),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			padH := theme.SpaceGroup
			if readFlat() {
				padH = theme.SpaceMicro
			}
			return s.Of(
				s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
				s.BorderColor(tok.Border.Hairline),
				s.Padding(theme.SpaceTight, padH),
				s.PaddingStart(padH+theme.SpaceControl),
			)
		}),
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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Primary))
				}),
			)

			ui.Show(hasRoleMemo.Get, func() {
				ui.Text(func() string { return entryMemo.Get().service.Role }).Style(
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(3),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				).AccessHidden(true)
			})

			ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)

			ui.Show(hasUptimeMemo.Get, func() {
				ui.Text(func() string { return entryMemo.Get().service.Uptime }).Style(
					s.FontFeatures("tnum"),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.MinWidth(0),
					s.Shrink(2),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						ink := tok.Text.Tertiary
						if !statusMemo.Get().healthy {
							ink = toneMemo.Get().Text
						}
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(ink))
					}),
				)
			})
		})

		ui.Box().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(0, theme.SpaceMicro),
		).Children(func() {
			status.Bar(status.BarOptions{
				LabelFunc:    nameMemo.Get,
				SegmentsFunc: func() []status.BarSegment { return entryMemo.Get().service.Segments },
				StatusesFunc: readStatuses,
				StyleFunc:    readBarStyle,
				HeightFunc: func() float32 {
					if readBarStyle() == status.BarStyleBlock {
						return 10
					}
					return 16
				},
				Compact: true,
				InspectionFunc: func() *status.BarInspection {
					return curState().Inspection()
				},
				DisabledFunc:     disabledMemo.Get,
				ReduceMotionFunc: localReducedOpt,
			})
		})
	})
}
