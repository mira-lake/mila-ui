package stepper

import (
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StepItem is one original, caller-localized step. State is a supplied fact;
// order, CurrentID and user selection never imply completion. Icon decorates
// icon-form steps; failure and running retain their distinct native symbols.
// Disabled blocks user selection, not host updates to this original ID.
type StepItem struct {
	ID, Title, Detail, Caption string
	State                      status.State
	Icon                       *ui.SVG
	Disabled                   bool
}

// Style chooses numbered, custom-icon or small-dot markers.
type Style uint8

const (
	// StepperNumbers displays 1-based step numerals on pending and unknown steps.
	StepperNumbers Style = iota
	// StepperIcons displays each step's supplied Icon on pending and unknown steps.
	StepperIcons
	// StepperDots displays compact circular dots with labels below the connector line.
	StepperDots
)

// Options describes a finite sequence, not a numeric spinner.
// CurrentID only marks a current step. OnSelect is an original-ID viewing intent,
// not a command to execute or complete work. Without it the whole flow is read-only.
// Horizontal flows use native scrolling; vertical flows wrap within their host.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label            string
	LabelFunc        func() string
	CurrentID        string
	CurrentIDFunc    func() string
	Style            Style
	StyleFunc        func() Style
	Vertical         bool
	VerticalFunc     func() bool
	LabelsBelow      bool
	LabelsBelowFunc  func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnSelect         func(string)
	OnSelectFunc     func() func(string)
}

const stepperMarkerSize float32 = 28

type stepperLayoutMode uint8

const (
	layoutEmpty stepperLayoutMode = iota
	layoutVertical
	layoutHorizontalBelow
	layoutHorizontalInline
)

// String returns the compact key shown in the automation tree.
func (k stepKey) String() string {
	return keyutil.HashKey("stepper-step-", k.id) + "-" + strconv.Itoa(k.occ)
}

type stepperEnv struct {
	c                 *ui.Context
	probe             *paintutil.HostProbe
	tokens            ui.Reader[*theme.Tokens]
	snap              *ui.Memo[stepSnapshot]
	keys              *ui.Memo[[]stepKey]
	readCurrentID     func() string
	readStyle         func() Style
	readVertical      func() bool
	readBelow         func() bool
	readDisabled      func() bool
	readOnSelect      func() func(string)
	readOnSelectOwner func() any
	reduced           ui.Reader[bool]
	markerReduced     *ui.Memo[bool]
	interactive       *ui.Memo[bool]
	hostWidth         *ui.Memo[float32]
}

// Stepper displays explicit step states with shared status symbols and native
// layout, scrolling and optional buttons. Keep domain updates and any
// stale-result or authorization checks with the host.
func Stepper[V ui.ListValue[StepItem]](items V, o Options) ui.Element {
	c := ui.Current()
	readItems := readers.ListOf[StepItem](items).Snapshot()
	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readCurrentID, _ := readers.Option(o.CurrentID, o.CurrentIDFunc)
	readStyle, _ := readers.Option(o.Style, o.StyleFunc)
	readVertical, _ := readers.Option(o.Vertical, o.VerticalFunc)
	readBelow, _ := readers.Option(o.LabelsBelow, o.LabelsBelowFunc)
	readDisabled, disDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readOnSelect, _ := readers.Replace(o.OnSelect, o.OnSelectFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	snapMemo := ui.NewMemoFunc(func() stepSnapshot {
		return buildStepSnapshot(readItems())
	}, stepSnapshotsEqual)
	keysMemo := ui.NewMemoFunc(func() []stepKey {
		return snapMemo.Get().keys
	}, slices.Equal)
	var onSelectGen uint64
	onSelectGenMemo := ui.NewMemo(func() uint64 {
		_ = readOnSelect()
		onSelectGen++
		return onSelectGen
	})
	ui.Watch(onSelectGenMemo.Get, func(_, _ uint64) {})
	readOnSelectOwner := func() any {
		return ui.Untrack(onSelectGenMemo.Get)
	}
	interactiveMemo := ui.NewMemo(func() bool {
		return readOnSelect() != nil
	})

	root := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0)).
		Role(ui.RoleList).
		Label(func() string {
			if lbl := readLabel(); lbl != "" {
				return lbl
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "stepperLabel", nil)
		})
	if disDyn {
		root.AccessDisabled(readDisabled)
	} else if o.Disabled {
		root.AccessDisabled(true)
	}

	rootSize := root.Size()
	hostWidthMemo := ui.NewMemo(func() float32 {
		return rootSize.Get().Width
	})

	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	markerReduced := ui.NewMemo(func() bool {
		return reduced.Get() ||
			readDisabled() ||
			probe.Get() ||
			winHidden.Get() ||
			!winActive.Get()
	})

	env := &stepperEnv{
		c:                 c,
		probe:             probe,
		tokens:            tokens,
		snap:              snapMemo,
		keys:              keysMemo,
		readCurrentID:     readCurrentID,
		readStyle:         readStyle,
		readVertical:      readVertical,
		readBelow:         readBelow,
		readDisabled:      readDisabled,
		readOnSelect:      readOnSelect,
		readOnSelectOwner: readOnSelectOwner,
		reduced:           reduced,
		markerReduced:     markerReduced,
		interactive:       interactiveMemo,
		hostWidth:         hostWidthMemo,
	}

	readMode := func() stepperLayoutMode {
		if len(snapMemo.Get().items) == 0 {
			return layoutEmpty
		}
		if readVertical() {
			return layoutVertical
		}
		if readBelow() || readStyle() == StepperDots {
			return layoutHorizontalBelow
		}
		return layoutHorizontalInline
	}

	root.Children(func() {
		body := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
		if disDyn {
			body.Disabled(readDisabled)
		} else if o.Disabled {
			body.Disabled(true)
		}
		body.Children(func() {
			mount.Keyed(readMode, func(mode stepperLayoutMode) {
				switch mode {
				case layoutEmpty:
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "stepperEmpty", nil)
					}).Style(s.TextColor(func() s.Color { return tokens.Get().Text.Muted }))
				case layoutVertical:
					buildSteps(env, mode)
				default:
					ui.Box().Style(
						s.Overflow(s.ScrollX),
						s.Width(s.Fill),
						s.MinWidth(0),
					).Children(func() {
						buildSteps(env, mode)
					})
				}
			})
		})
	})

	return root
}

func inlineMinTotal(items []StepItem) float32 {
	var minTotal float32
	for i, item := range items {
		if i < len(items)-1 || item.Detail != "" || item.Caption != "" {
			minTotal += 148
		} else {
			minTotal += 100
		}
	}
	return minTotal
}

func buildSteps(env *stepperEnv, mode stepperLayoutMode) {
	var group ui.Element
	switch mode {
	case layoutVertical:
		group = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	case layoutHorizontalBelow:
		widthMemo := ui.NewMemo(func() float32 {
			minTotal := float32(len(env.snap.Get().items)) * 180
			if hw := env.hostWidth.Get(); hw > minTotal {
				return hw
			}
			return minTotal
		})
		group = ui.Row().Style(
			s.Align(s.Start),
			s.Width(func() s.Length { return s.Px(widthMemo.Get()) }),
		)
	default:
		widthMemo := ui.NewMemo(func() float32 {
			minTotal := inlineMinTotal(env.snap.Get().items)
			if hw := env.hostWidth.Get(); hw > minTotal {
				return hw
			}
			return minTotal
		})
		group = ui.Row().Style(
			s.Align(s.Start),
			s.Width(func() s.Length { return s.Px(widthMemo.Get()) }),
		)
	}

	group.Children(func() {
		ui.For(env.keys, func(key stepKey) stepKey { return key }, func(key stepKey) {
			renderStepRow(env, mode, key)
		})
	})
}

func renderStepRow(env *stepperEnv, mode stepperLayoutMode, key stepKey) {
	c := env.c
	entryMemo := ui.NewMemo(func() stepEntry {
		return env.snap.Get().byKey[key]
	})
	titleMemo := ui.NewMemo(func() string {
		e := entryMemo.Get()
		if e.item.Title != "" {
			return e.item.Title
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "stepperNumber", map[string]any{"number": e.index + 1})
	})
	stateNameMemo := ui.NewMemo(func() string {
		return entryMemo.Get().item.State.TextIn(c)
	})
	rowCurrentMemo := ui.NewMemo(func() ui.AccessCurrent {
		if env.interactive.Get() {
			return ui.CurrentNone
		}
		if entryMemo.Get().item.ID == env.readCurrentID() {
			return ui.CurrentStep
		}
		return ui.CurrentNone
	})

	row := ui.Column().
		Role(ui.RoleListItem).
		Label(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "indicatorAccessible", map[string]any{
				"label": titleMemo.Get(),
				"state": stateNameMemo.Get(),
			})
		}).
		Description(func() string {
			return entryMemo.Get().item.Detail
		}).
		Style(
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				switch mode {
				case layoutVertical:
					return s.Width(s.Fill)
				case layoutHorizontalBelow:
					n := max(1, entryMemo.Get().total)
					return s.Of(s.Width(s.Percent(100/float32(n))), s.NoShrink(true))
				default:
					e := entryMemo.Get()
					if e.index < e.total-1 || e.item.Detail != "" || e.item.Caption != "" {
						return s.Of(s.Basis(0), s.MinWidth(148), s.Grow(1), s.Shrink(1), s.MaxWidth(s.Auto))
					}
					return s.Of(s.Basis(s.Auto), s.MinWidth(0), s.Grow(0), s.NoShrink(true), s.MaxWidth(240))
				}
			}),
		)

	row.Current(ui.Untrack(rowCurrentMemo.Get))
	ui.Watch(rowCurrentMemo.Get, func(next, _ ui.AccessCurrent) {
		if row.Valid() {
			row.Current(next)
		}
	})

	row.Children(func() {
		switch mode {
		case layoutVertical:
			verticalStep(env, entryMemo, titleMemo, stateNameMemo)
		case layoutHorizontalBelow:
			belowStep(env, entryMemo, titleMemo, stateNameMemo)
		default:
			inlineStep(env, entryMemo, titleMemo, stateNameMemo)
		}
	})
}

func inlineStep(env *stepperEnv, entryMemo *ui.Memo[stepEntry], titleMemo, stateNameMemo *ui.Memo[string]) {
	hasNextMemo := ui.NewMemo(func() bool {
		e := entryMemo.Get()
		return e.index < e.total-1
	})
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		stepHeader(env, entryMemo, titleMemo, stateNameMemo)
		ui.Show(hasNextMemo, func() {
			ui.Box().Style(
				s.Grow(1),
				s.MinWidth(theme.SpaceSection),
				s.Height(1),
				s.Background(func() s.Color {
					return stepConnectorColor(env.tokens.Get(), entryMemo.Get().item.State)
				}),
			).AccessHidden(true)
		})
	})
	stepDetail(env, entryMemo, stateNameMemo, stepperMarkerSize+theme.SpaceControl, s.Start)
}

func stepHeader(env *stepperEnv, entryMemo *ui.Memo[stepEntry], titleMemo, stateNameMemo *ui.Memo[string]) {
	c := env.c
	ui.DynamicOn(env.interactive.Get, func(interactive bool) {
		if !interactive {
			ui.Row().Style(
				s.Align(s.Center),
				s.Gap(theme.SpaceControl),
				s.MinHeight(button.Medium.Height()),
				s.MinWidth(0),
				s.MaxWidth(240),
			).Children(func() {
				stepMarker(env, entryMemo)
				ui.Text(titleMemo).Style(
					s.MaxWidth(150),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						it := entryMemo.Get().item
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.FontWeight(stepTitleWeight(it.State)),
							s.TextColor(stepTextColor(tok, it, env.readCurrentID())),
						)
					}),
				).AccessHidden(true)
			})
			return
		}

		var titleText ui.Element
		header := button.Button(titleMemo, button.Options{
			Style: button.Style{
				Variant:          button.Quiet,
				DisabledFunc:     func() bool { return entryMemo.Get().item.Disabled },
				ReduceMotionFunc: env.markerReduced.Get,
			},
			Content: func() {
				stepMarker(env, entryMemo)
				titleText = ui.Text(titleMemo).Style(
					s.MaxWidth(150),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						it := entryMemo.Get().item
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.FontWeight(stepTitleWeight(it.State)),
							s.TextColor(stepTextColor(tok, it, env.readCurrentID())),
						)
					}),
				).AccessHidden(true)
			},
		}).Style(
			s.BorderWidth(0),
			s.Padding(0, 4),
			s.Gap(theme.SpaceControl),
			s.MaxWidth(240),
		)

		stepAction(env, header, entryMemo, titleMemo, stateNameMemo, false)

		if titleText.Valid() {
			textSize := titleText.Size()
			textWidthMemo := ui.NewMemo(func() float32 { return textSize.Get().Width })
			var measured textmeasure.Single
			tipMemo := ui.NewMemo(func() string {
				avail := textWidthMemo.Get()
				if avail <= 0 {
					return ""
				}
				tok := env.tokens.Get()
				title := titleMemo.Get()
				w := measured.MeasureIn(c, textmeasure.Key{
					Text:   title,
					Font:   tok.Typography.UIFont,
					Size:   tok.Typography.Body,
					Weight: stepTitleWeight(entryMemo.Get().item.State),
				})
				if w > avail+0.5 {
					return title
				}
				return ""
			})
			header.Tooltip(tipMemo)
		}
	})
}

func stepMarker(env *stepperEnv, entryMemo *ui.Memo[stepEntry]) {
	readDotMode := func() bool {
		return env.readStyle() == StepperDots && entryMemo.Get().item.State != status.StatusRunning
	}

	ui.Box().Style(
		s.Width(stepperMarkerSize),
		s.Height(stepperMarkerSize),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	).AccessHidden(true).Children(func() {
		ui.DynamicOn(readDotMode, func(isDot bool) {
			if isDot {
				ui.Box().Style(
					s.Width(10),
					s.Height(10),
					s.Radius(theme.RadiusPill),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						switch entryMemo.Get().item.State {
						case status.StatusDone:
							return s.Of(s.Background(tok.Status.Success.Mark), s.BorderWidth(0), s.BorderColor(s.Transparent))
						case status.StatusFailed:
							return s.Of(s.Background(tok.Status.Danger.Mark), s.BorderWidth(0), s.BorderColor(s.Transparent))
						default:
							return s.Of(s.Background(s.Transparent), s.BorderWidth(1.25), s.BorderColor(tok.Border.Control))
						}
					}),
				)
				return
			}

			status.TaskMarker(status.TaskMarkerOptions{
				StateFunc: func() status.State {
					return entryMemo.Get().item.State
				},
				IconFunc: func() *ui.SVG {
					if env.readStyle() == StepperIcons {
						return entryMemo.Get().item.Icon
					}
					return nil
				},
				TextFunc: func() string {
					if env.readStyle() == StepperIcons {
						return ""
					}
					e := entryMemo.Get()
					if e.item.State == status.StatusPending || e.item.State == status.StatusUnknown {
						return strconv.Itoa(e.index + 1)
					}
					return ""
				},
				ReduceMotionFunc: env.markerReduced.Get,
			})
		})
	})
}

func stepTextColor(tok *theme.Tokens, item StepItem, currentID string) s.Color {
	if item.State == status.StatusFailed {
		return tok.Status.Danger.Text
	}
	if item.State == status.StatusRunning || item.ID == currentID {
		return tok.Text.Primary
	}
	return tok.Text.Secondary
}

func stepConnectorColor(tok *theme.Tokens, st status.State) s.Color {
	switch st {
	case status.StatusDone:
		return tok.Status.Success.Border
	case status.StatusRunning:
		return tok.Status.Info.Border
	default:
		return tok.Border.Hairline
	}
}

func stepDetail(env *stepperEnv, entryMemo *ui.Memo[stepEntry], stateNameMemo *ui.Memo[string], indent float32, align s.Alignment) {
	showDetailMemo := ui.NewMemo(func() bool {
		it := entryMemo.Get().item
		return it.Detail != "" || it.Caption != "" || env.readStyle() == StepperDots
	})
	hasCaptionMemo := ui.NewMemo(func() bool { return entryMemo.Get().item.Caption != "" })
	showDotStateMemo := ui.NewMemo(func() bool { return env.readStyle() == StepperDots })
	hasDetailMemo := ui.NewMemo(func() bool { return entryMemo.Get().item.Detail != "" })

	textAlign := s.Start
	if align == s.Center {
		textAlign = s.Center
	}

	ui.Show(showDetailMemo, func() {
		col := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.PaddingStart(indent),
			s.Gap(theme.SpaceMicro),
			s.Align(align),
		)
		col.Children(func() {
			ui.Show(hasCaptionMemo, func() {
				ui.Text(func() string { return entryMemo.Get().item.Caption }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.TextAlign(textAlign),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})
			ui.Show(showDotStateMemo, func() {
				ui.Text(stateNameMemo).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.TextAlign(textAlign),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(stepTextColor(tok, entryMemo.Get().item, env.readCurrentID())),
						)
					}),
				)
			})
			ui.Show(hasDetailMemo, func() {
				ui.Text(func() string { return entryMemo.Get().item.Detail }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.LineHeight(1.6),
					s.TextAlign(textAlign),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(stepTextColor(tok, entryMemo.Get().item, env.readCurrentID())),
						)
					}),
				)
			})
		})
	})
}

func verticalStep(env *stepperEnv, entryMemo *ui.Memo[stepEntry], titleMemo, stateNameMemo *ui.Memo[string]) {
	hasNextMemo := ui.NewMemo(func() bool {
		e := entryMemo.Get()
		return e.index < e.total-1
	})
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Align(s.Stretch),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		ui.Column().Style(
			s.Width(stepperMarkerSize),
			s.NoShrink(true),
			s.Align(s.Center),
		).Children(func() {
			ui.Box().Style(
				s.Height(button.Medium.Height()),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				stepMarker(env, entryMemo)
			})
			ui.Show(hasNextMemo, func() {
				ui.Box().Style(
					s.Width(1),
					s.Grow(1),
					s.MinHeight(theme.SpaceSection),
					s.Margin(0, 0, theme.SpaceMicro, 0),
					s.Background(func() s.Color {
						return stepConnectorColor(env.tokens.Get(), entryMemo.Get().item.State)
					}),
				).AccessHidden(true)
			})
		})
		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(theme.SpaceMicro),
			s.Padding(0, 0, theme.SpaceSection, 0),
		).Children(func() {
			ui.DynamicOn(env.interactive.Get, func(interactive bool) {
				if !interactive {
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinHeight(button.Medium.Height()),
						s.Justify(s.Center),
					).Children(func() {
						ui.Text(titleMemo).Style(s.Dynamic(func() s.Attr {
							tok := env.tokens.Get()
							it := entryMemo.Get().item
							return s.Of(
								s.FontSize(tok.Typography.Body),
								s.FontWeight(stepTitleWeight(it.State)),
								s.TextColor(stepTextColor(tok, it, env.readCurrentID())),
							)
						}))
					})
					return
				}
				b := button.Button(titleMemo, button.Options{
					Style: button.Style{
						Variant:          button.Quiet,
						DisabledFunc:     func() bool { return entryMemo.Get().item.Disabled },
						ReduceMotionFunc: env.markerReduced.Get,
					},
				}).Style(s.Padding(0, 6), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Shrink(1))
				stepAction(env, b, entryMemo, titleMemo, stateNameMemo, true)
			})
			stepDetail(env, entryMemo, stateNameMemo, 0, s.Start)
		})
	})
}

func belowStep(env *stepperEnv, entryMemo *ui.Memo[stepEntry], titleMemo, stateNameMemo *ui.Memo[string]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		ui.Box().Style(
			s.Grow(1),
			s.Height(1),
			s.Background(func() s.Color {
				e := entryMemo.Get()
				if e.index <= 0 {
					return s.Transparent
				}
				items := env.snap.Get().items
				if e.index-1 >= len(items) {
					return s.Transparent
				}
				return stepConnectorColor(env.tokens.Get(), items[e.index-1].State)
			}),
		).AccessHidden(true)

		ui.DynamicOn(env.interactive.Get, func(interactive bool) {
			if !interactive {
				stepMarker(env, entryMemo)
				return
			}
			b := button.Button(titleMemo, button.Options{
				Style: button.Style{
					Variant:          button.Quiet,
					DisabledFunc:     func() bool { return entryMemo.Get().item.Disabled },
					ReduceMotionFunc: env.markerReduced.Get,
				},
				Content: func() { stepMarker(env, entryMemo) },
			}).Style(s.Padding(4))
			stepAction(env, b, entryMemo, titleMemo, stateNameMemo, false)
		})

		ui.Box().Style(
			s.Grow(1),
			s.Height(1),
			s.Background(func() s.Color {
				e := entryMemo.Get()
				if e.index >= e.total-1 {
					return s.Transparent
				}
				return stepConnectorColor(env.tokens.Get(), e.item.State)
			}),
		).AccessHidden(true)
	})
	ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.SpaceMicro, theme.SpaceInline),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(titleMemo).Style(
			s.MaxWidth(160),
			s.Dynamic(func() s.Attr {
				tok := env.tokens.Get()
				it := entryMemo.Get().item
				return s.Of(
					s.FontSize(tok.Typography.Body),
					s.FontWeight(stepTitleWeight(it.State)),
					s.TextColor(stepTextColor(tok, it, env.readCurrentID())),
				)
			}),
		)
		stepDetail(env, entryMemo, stateNameMemo, 0, s.Center)
	})
}

func stepAction(env *stepperEnv, b ui.Element, entryMemo *ui.Memo[stepEntry], titleMemo, stateNameMemo *ui.Memo[string], vertical bool) ui.Element {
	if !vertical {
		applyRingOffset := func(tok *theme.Tokens) {
			if !b.Valid() || tok == nil {
				return
			}
			width := tok.Focus.Width
			if width <= 0 {
				width = theme.BorderWidthStrong
			}
			b.FocusRingOffset(-width)
		}
		applyRingOffset(env.tokens.Peek())
		ui.Watch(env.tokens.Get, func(next, _ *theme.Tokens) {
			applyRingOffset(next)
		})
	}

	curMemo := ui.NewMemo(func() ui.AccessCurrent {
		if entryMemo.Get().item.ID == env.readCurrentID() {
			return ui.CurrentStep
		}
		return ui.CurrentNone
	})
	b.Current(ui.Untrack(curMemo.Get))
	ui.Watch(curMemo.Get, func(next, _ ui.AccessCurrent) {
		if b.Valid() {
			b.Current(next)
		}
	})

	isDisabled := func() bool {
		return ui.Untrack(env.readDisabled) || ui.Untrack(entryMemo.Get).item.Disabled || ui.Untrack(env.readOnSelect) == nil
	}
	guard := attachPressReleaseGuardNoPointer(b, env.probe, isDisabled, env.readOnSelectOwner)

	return b.Label(titleMemo).Description(stateNameMemo).OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		onSelect := ui.Untrack(env.readOnSelect)
		if onSelect == nil {
			return
		}
		it := ui.Untrack(entryMemo.Get).item
		if it.Disabled {
			return
		}
		onSelect(it.ID)
	})
}

func stepTitleWeight(st status.State) s.Weight {
	if st == status.StatusRunning {
		return s.Medium
	}
	return s.Regular
}
