package stepper

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StepItem is one original, caller-localized step. State is a supplied fact;
// order, Current and user selection never imply completion. Icon decorates
// icon-form steps; failure and running retain their distinct native symbols.
// Disabled blocks user selection, not host updates to this original ID.
type StepItem struct {
	// ID is the stable caller-owned identifier passed to Options.OnSelect.
	// An empty ID is invalid and can never identify the current step.
	ID string
	// Title is the primary caller-localized label for the step.
	Title string
	// Detail is optional secondary descriptive copy rendered under Title.
	Detail string
	// Caption is optional terse metadata shown beside or below the step title.
	Caption string
	// State supplies the explicit status fact rendered by the step marker.
	State status.State
	// Icon decorates pending and unknown steps when Options.Style is Icons.
	Icon *ui.SVG
	// Disabled blocks user selection on this step without suppressing host updates.
	Disabled bool
}

// Style chooses numbered, custom-icon or small-dot markers.
type Style uint8

const (
	// Numbers displays 1-based step numerals on pending and unknown steps.
	Numbers Style = iota
	// Icons displays each step's supplied Icon on pending and unknown steps.
	Icons
	// Dots displays compact circular dots with labels below the connector line.
	Dots
)

// Options describes a finite sequence, not a numeric spinner.
// Current marks the active step ID reactively. OnSelect is an original-ID
// viewing intent, not a command to execute or complete work; without it the
// whole flow is read-only. Horizontal flows use native scrolling; vertical
// flows wrap within their host. Disable the stepper by chaining .Disabled(...)
// on the returned element or an ancestor container, and configure reduced
// motion via theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Label names the step list landmark; nil or empty uses a localized default.
	Label prop.Text
	// Current reactively supplies the ID of the active step. A nil or empty
	// value marks no step as current, even in a direct list with empty IDs.
	Current prop.Text
	// Style selects Numbers (zero value), Icons, or Dots step markers.
	Style Style
	// Vertical lays out steps in a wrapping vertical column instead of a horizontal strip.
	Vertical bool
	// LabelsBelow places labels beneath the horizontal connector line (always true for Dots).
	LabelsBelow bool
	// OnSelect handles user viewing intent with the selected step's original ID; nil makes the flow read-only.
	OnSelect func(string)
}

const stepperMarkerSize float32 = 28

type stepperLayoutMode uint8

const (
	layoutVertical stepperLayoutMode = iota
	layoutHorizontalBelow
	layoutHorizontalInline
)

type stepperEnv struct {
	c               *ui.Context
	alive           *bool
	root            ui.Element
	rootProbe       ui.Element
	listAnchor      ui.Element
	actionEls       map[string]ui.Element
	pendingFocusKey string
	pendingFocusPos int
	pendingFocusSeq uint64
	tokens          ui.Reader[*theme.Tokens]
	snap            *ui.Memo[*stepSnapshot]
	keys            *ui.Memo[[]string]
	currentID       *ui.Selector[string]
	style           Style
	onSelect        func(string)
	hostWidth       *ui.Memo[float32]
}

// Stepper displays explicit step states with shared status symbols and native
// layout, scrolling and optional buttons. Keep domain updates and any
// stale-result or authorization checks with the host. Use unique nonempty IDs
// for selection. Direct lists allow duplicates, which share a selection ID.
// State.Replace validates IDs before adopting a plan.
func Stepper[V ui.ListValue[StepItem]](items V, o Options) ui.Element {
	return mountStepper(readers.SplitList[StepItem](items).Getter(), o)
}

func mountStepper(readItems func() []StepItem, o Options) ui.Element {
	c := ui.Current()

	var prevSnap *stepSnapshot
	snapMemo := ui.NewMemo(func() *stepSnapshot {
		prevSnap = nextStepSnapshot(prevSnap, readItems())
		return prevSnap
	})

	keysMemo := ui.NewMemoFunc(func() []string {
		return snapMemo.Get().keys
	}, sameKeys)

	var current *ui.Selector[string]
	if o.Current != nil {
		current = ui.NewSelector(ui.NewMemo(func() string { return prop.ReadText(o.Current) }))
	}

	root := ui.Column().
		Style(s.Width(s.Fill), s.MinWidth(0)).
		Role(ui.RoleList)
	if o.Label != nil {
		root.Label(func() string {
			if lbl := o.Label(); lbl != "" {
				return lbl
			}
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "stepperLabel", nil)
		})
	} else {
		root.Label(i18n.Live(c, "stepperLabel"))
	}

	rootSize := root.Size()
	hostWidthMemo := ui.NewMemo(func() float32 {
		return rootSize.Get().Width
	})

	tokens := paintutil.ObserveTheme(root)

	env := &stepperEnv{
		c:         c,
		alive:     mount.Alive(),
		root:      root,
		rootProbe: paintutil.DisabledProbe(root),
		actionEls: make(map[string]ui.Element),
		tokens:    tokens,
		snap:      snapMemo,
		keys:      keysMemo,
		currentID: current,
		style:     o.Style,
		onSelect:  o.OnSelect,
		hostWidth: hostWidthMemo,
	}
	ui.OnCleanup(func() {
		clear(env.actionEls)
		env.pendingFocusKey = ""
		env.listAnchor = ui.Element{}
		env.rootProbe = ui.Element{}
		env.root = ui.Element{}
	})

	mode := layoutHorizontalInline
	if o.Vertical {
		mode = layoutVertical
	} else if o.LabelsBelow || o.Style == Dots {
		mode = layoutHorizontalBelow
	}

	root.Children(func() {
		if o.OnSelect != nil {
			env.listAnchor = mount.FocusAnchor(ui.Box().Style(s.Position(s.Absolute), s.Size(0)).AccessHidden(true))
			mount.IgnoreInheritedRepeat(env.listAnchor)
		}
		mount.KeyedBool(func() bool {
			return len(snapMemo.Get().items) == 0
		}, func(empty bool) {
			if empty {
				ui.Text(i18n.Live(c, "stepperEmpty")).Style(paintutil.MutedText(tokens))
				return
			}
			if mode == layoutVertical {
				buildSteps(env, mode)
				return
			}
			ui.Box().Style(
				s.Overflow(s.ScrollX),
				s.Width(s.Fill),
				s.MinWidth(0),
			).Children(func() {
				buildSteps(env, mode)
			})
		})
	})

	return root
}

func stepUsesInlineMinWidth(item StepItem, index, total int) bool {
	return index < total-1 || item.Detail != "" || item.Caption != ""
}

func inlineMinTotal(items []StepItem) float32 {
	n := len(items)
	if n == 0 {
		return 0
	}
	last := float32(100)
	if stepUsesInlineMinWidth(items[n-1], n-1, n) {
		last = 148
	}
	return float32(n-1)*148 + last
}

func buildSteps(env *stepperEnv, mode stepperLayoutMode) {
	var group ui.Element
	if mode == layoutVertical {
		group = ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	} else {
		widthMemo := ui.NewMemo(func() float32 {
			items := env.snap.Get().items
			var minTotal float32
			if mode == layoutHorizontalBelow {
				minTotal = float32(len(items)) * 180
			} else {
				minTotal = inlineMinTotal(items)
			}
			if hw := env.hostWidth.Get(); hw > minTotal {
				return hw
			}
			return minTotal
		})
		group = ui.Row().Style(
			s.Align(s.Start),
			s.Width(func() s.Length { return s.Px(widthMemo.Get()) }),
			s.PaddingBottom(func() float32 {
				if host := env.hostWidth.Get(); host > 0 && widthMemo.Get() > host {
					return (ui.ScrollbarStyle{}).Resolve(env.tokens.Get().Native).TrackWidth
				}
				return 0
			}),
		)
	}

	group.Children(func() {
		mount.ForStrings(env.keys.Get, func(key string) {
			renderStepRow(env, mode, key)
		})
	})
}

func renderStepRow(env *stepperEnv, mode stepperLayoutMode, key string) {
	c := env.c
	entryMemo := &stepBinding{key: key}
	entryMemo.version = readers.VersionMemo(func() bool {
		next := env.snap.Get().entry(key)
		if entryMemo.value == next {
			return false
		}
		entryMemo.value = next
		return true
	})
	isCurrentMemo := ui.NewMemo(func() bool {
		if env.currentID == nil {
			return false
		}
		id := entryMemo.get().item.ID
		return id != "" && env.currentID.Is(id)
	})
	titleMemo := ui.NewMemo(func() string {
		e := entryMemo.get()
		if e.item.Title != "" {
			return e.item.Title
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "stepperNumber", map[string]any{"number": e.index + 1})
	})
	stateNameMemo := ui.NewMemo(func() string {
		return i18n.StatusStateTextIn(c, uint8(entryMemo.get().item.State))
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
			return entryMemo.get().item.Detail
		}).
		Style(
			s.MinWidth(0),
			s.Dynamic(func() s.Attr {
				switch mode {
				case layoutVertical:
					return s.Width(s.Fill)
				case layoutHorizontalBelow:
					n := max(1, entryMemo.get().total)
					return s.Of(s.Width(s.Percent(100/float32(n))), s.NoShrink(true))
				default:
					e := entryMemo.get()
					if stepUsesInlineMinWidth(e.item, e.index, e.total) {
						return s.Of(s.Basis(0), s.MinWidth(148), s.Grow(1), s.Shrink(1), s.MaxWidth(s.Auto))
					}
					return s.Of(s.Basis(s.Auto), s.MinWidth(0), s.Grow(0), s.NoShrink(true), s.MaxWidth(240))
				}
			}),
		)

	if mode != layoutVertical && env.currentID != nil {
		// Read-only strips follow progress. Selectable strips preserve the
		// viewing position during advancement. Both reveal a new failure.
		const (
			inactive = iota
			current
			failed
		)
		readers.WatchInt(func() int {
			if !isCurrentMemo.Get() {
				return inactive
			}
			if entryMemo.get().item.State == status.Failed {
				return failed
			}
			return current
		}, func(next, prev int) {
			if next > prev && (env.onSelect == nil || next == failed) {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
			}
		})
	}
	if env.onSelect == nil {
		bindCurrent(row, isCurrentMemo.Get)
	}

	row.Children(func() {
		switch mode {
		case layoutVertical:
			verticalStep(env, entryMemo, isCurrentMemo, titleMemo, stateNameMemo)
		case layoutHorizontalBelow:
			belowStep(env, entryMemo, isCurrentMemo, titleMemo, stateNameMemo)
		default:
			inlineStep(env, entryMemo, isCurrentMemo, titleMemo, stateNameMemo)
		}
	})
}

func inlineStep(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], titleMemo, stateNameMemo *ui.Memo[string]) {
	hasNextMemo := ui.NewMemo(func() bool {
		e := entryMemo.get()
		return e.index < e.total-1
	})
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(theme.SpaceControl),
	).Children(func() {
		stepHeader(env, entryMemo, isCurrentMemo, titleMemo, stateNameMemo)
		ui.Show(hasNextMemo, func() {
			ui.Box().Style(
				s.Grow(1),
				s.MinWidth(theme.SpaceSection),
				s.Height(1),
				s.Background(func() s.Color {
					return stepConnectorColor(env.tokens.Get(), entryMemo.get().item.State)
				}),
			).AccessHidden(true)
		})
	})
	stepDetail(env, entryMemo, isCurrentMemo, stateNameMemo, stepperMarkerSize+theme.SpaceControl, s.Start)
}

func stepHeader(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], titleMemo, stateNameMemo *ui.Memo[string]) {
	if env.onSelect == nil {
		ui.Row().Style(
			s.Align(s.Center),
			s.Gap(theme.SpaceControl),
			s.MinHeight(button.Medium.Height()),
			s.MinWidth(0),
			s.MaxWidth(240),
		).Children(func() {
			stepMarker(env, entryMemo, isCurrentMemo)
			ui.Text(titleMemo).Style(
				s.MaxWidth(150),
				s.MinWidth(0),
				stepTitleStyle(env, entryMemo, isCurrentMemo),
			).AccessHidden(true)
		})
		return
	}

	var titleText ui.Element
	var header ui.Element
	ui.Box().Style(
		s.Position(s.Relative),
		s.MinWidth(0),
		s.MaxWidth(240),
	).Children(func() {
		header = button.Button(titleMemo, button.Options{
			Style: button.Style{
				Variant: button.Quiet,
			},
			Content: func() {
				// Keep the status marker outside the per-step Disabled subtree so
				// StepItem.Disabled blocks selection without pausing Running motion.
				ui.Box().Style(
					s.Width(stepperMarkerSize),
					s.Height(stepperMarkerSize),
					s.NoShrink(true),
				).AccessHidden(true)
				titleText = ui.Text(titleMemo).Style(
					s.MaxWidth(150),
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					stepTitleStyle(env, entryMemo, isCurrentMemo),
				).AccessHidden(true)
			},
		}).Disabled(func() bool { return entryMemo.get().item.Disabled }).Style(
			s.BorderWidth(0),
			s.Padding(0, 4),
			s.Gap(theme.SpaceControl),
			s.MaxWidth(240),
		)

		ui.Row().Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.Padding(0, 4),
			s.Align(s.Center),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).Children(func() {
			stepMarker(env, entryMemo, isCurrentMemo)
		})
	})

	stepAction(env, header, entryMemo, isCurrentMemo, stateNameMemo, false)

	stepTitleTip(env, header, titleText, entryMemo, isCurrentMemo, titleMemo)
}

func stepTitleTip(env *stepperEnv, header, titleText ui.Element, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], titleMemo *ui.Memo[string]) {
	c := env.c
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
				Weight: stepTitleWeight(entryMemo.get().item.State, isCurrentMemo.Get()),
			})
			if w > avail+0.5 {
				return title
			}
			return ""
		})
		header.Tooltip(tipMemo)
	}
}

func stepMarker(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool]) {
	readDotMode := func() bool {
		return env.style == Dots && entryMemo.get().item.State != status.Running
	}

	ui.Box().Style(
		s.Width(stepperMarkerSize),
		s.Height(stepperMarkerSize),
		s.NoShrink(true),
		s.Radius(theme.RadiusPill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			if !isCurrentMemo.Get() {
				return s.Of(s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent))
			}
			tok := env.tokens.Get()
			return s.Of(
				s.Background(tok.Selection.Surface),
				s.BorderWidth(1.5),
				s.BorderColor(tok.Selection.Border),
			)
		}),
	).AccessHidden(true).Children(func() {
		ui.DynamicOn(readDotMode, func(isDot bool) {
			if isDot {
				ui.Box().Style(
					s.Width(10),
					s.Height(10),
					s.Radius(theme.RadiusPill),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						switch entryMemo.get().item.State {
						case status.Done:
							return s.Of(s.Background(tok.Status.Success.Mark), s.BorderWidth(0), s.BorderColor(s.Transparent))
						case status.Failed:
							return s.Of(s.Background(tok.Status.Danger.Mark), s.BorderWidth(0), s.BorderColor(s.Transparent))
						default:
							return s.Of(s.Background(s.Transparent), s.BorderWidth(1.25), s.BorderColor(tok.Border.Control))
						}
					}),
				)
				return
			}

			var iconFn func() *ui.SVG
			var textFn prop.Text
			if env.style == Icons {
				iconFn = func() *ui.SVG {
					e := entryMemo.get()
					if e.item.State == status.Pending || e.item.State == status.Unknown {
						return e.item.Icon
					}
					return nil
				}
			} else {
				textFn = func() string {
					e := entryMemo.get()
					if e.item.State == status.Pending || e.item.State == status.Unknown {
						return strconv.Itoa(e.index + 1)
					}
					return ""
				}
			}

			marker := status.TaskMarker(func() status.State {
				return entryMemo.get().item.State
			}, status.TaskMarkerOptions{
				Icon: iconFn,
				Text: textFn,
			}).Style(s.NoShrink(true))
			if textFn != nil {
				var measure textmeasure.Single
				marker.Style(s.Dynamic(func() s.Attr {
					n := textFn()
					if len(n) < 2 {
						return s.Attr{}
					}
					tok := env.tokens.Get()
					w := measure.MeasureIn(env.c, textmeasure.Key{Text: n, Font: tok.Typography.UIFont, Size: tok.Typography.Caption, Weight: s.Medium, Features: "tnum"})
					// Leave room for the current-step ring around the shared marker.
					diameter := max(status.TaskMarkerSize, w+2*theme.SpaceMicro)
					scale := min(float32(1), (stepperMarkerSize-theme.SpaceMicro)/diameter)
					return s.Of(s.Size(s.Px(diameter), s.Px(diameter)), s.Scale(scale))
				}))
			}
		})
	})
}

func stepTextColor(tok *theme.Tokens, item StepItem, isCurrent bool) s.Color {
	if item.State == status.Failed {
		return tok.Status.Danger.Text
	}
	if item.State == status.Running || isCurrent {
		return tok.Text.Primary
	}
	return tok.Text.Secondary
}

func stepConnectorColor(tok *theme.Tokens, st status.State) s.Color {
	switch st {
	case status.Done:
		return tok.Status.Success.Border
	case status.Running:
		return tok.Status.Info.Border
	default:
		return tok.Border.Hairline
	}
}

func stepDetail(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], stateNameMemo *ui.Memo[string], indent float32, align s.Alignment) {
	isDots := env.style == Dots
	showDetailMemo := ui.NewMemo(func() bool {
		if isDots {
			return true
		}
		it := entryMemo.get().item
		return it.Detail != "" || it.Caption != ""
	})
	hasCaptionMemo := ui.NewMemo(func() bool { return entryMemo.get().item.Caption != "" })
	hasDetailMemo := ui.NewMemo(func() bool { return entryMemo.get().item.Detail != "" })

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
				ui.Text(func() string { return entryMemo.get().item.Caption }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.TextAlign(textAlign),
					paintutil.Caption(env.tokens),
				)
			})
			if isDots {
				ui.Text(stateNameMemo).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.TextAlign(textAlign),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(stepTextColor(tok, entryMemo.get().item, isCurrentMemo.Get())),
						)
					}),
				)
			}
			ui.Show(hasDetailMemo, func() {
				ui.Text(func() string { return entryMemo.get().item.Detail }).Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.LineHeight(1.6),
					s.TextAlign(textAlign),
					s.Dynamic(func() s.Attr {
						tok := env.tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(stepTextColor(tok, entryMemo.get().item, isCurrentMemo.Get())),
						)
					}),
				)
			})
		})
	})
}

func verticalStep(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], titleMemo, stateNameMemo *ui.Memo[string]) {
	hasNextMemo := ui.NewMemo(func() bool {
		e := entryMemo.get()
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
				stepMarker(env, entryMemo, isCurrentMemo)
			})
			ui.Show(hasNextMemo, func() {
				ui.Box().Style(
					s.Width(1),
					s.Grow(1),
					s.MinHeight(theme.SpaceSection),
					s.Margin(0, 0, theme.SpaceMicro, 0),
					s.Background(func() s.Color {
						return stepConnectorColor(env.tokens.Get(), entryMemo.get().item.State)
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
			if env.onSelect == nil {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinHeight(button.Medium.Height()),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text(titleMemo).Style(stepTitleStyle(env, entryMemo, isCurrentMemo))
				})
			} else {
				var titleText ui.Element
				b := button.Button(titleMemo, button.Options{
					Style: button.Style{
						Variant: button.Quiet,
					},
					Content: func() {
						titleText = ui.Text(titleMemo).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Shrink(1),
							stepTitleStyle(env, entryMemo, isCurrentMemo),
						).AccessHidden(true)
					},
				}).Disabled(func() bool { return entryMemo.get().item.Disabled }).Style(s.Padding(0, 6), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Shrink(1))
				stepAction(env, b, entryMemo, isCurrentMemo, stateNameMemo, true)
				stepTitleTip(env, b, titleText, entryMemo, isCurrentMemo, titleMemo)
			}
			stepDetail(env, entryMemo, isCurrentMemo, stateNameMemo, 0, s.Start)
		})
	})
}

func belowStep(env *stepperEnv, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], titleMemo, stateNameMemo *ui.Memo[string]) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(theme.SpaceInline),
	).Children(func() {
		ui.Box().Style(
			s.Grow(1),
			s.Height(1),
			s.Background(func() s.Color {
				e := entryMemo.get()
				if e.index <= 0 {
					return s.Transparent
				}
				return stepConnectorColor(env.tokens.Get(), e.previous)
			}),
		).AccessHidden(true)

		if env.onSelect == nil {
			stepMarker(env, entryMemo, isCurrentMemo)
		} else {
			var b ui.Element
			ui.Box().Style(
				s.Position(s.Relative),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.NoShrink(true),
			).Children(func() {
				b = button.Button(titleMemo, button.Options{
					Style: button.Style{
						Variant: button.Quiet,
					},
					Content: func() {
						// Keep the status marker outside the per-step Disabled subtree so
						// StepItem.Disabled blocks selection without pausing Running motion.
						ui.Box().Style(
							s.Width(stepperMarkerSize),
							s.Height(stepperMarkerSize),
							s.NoShrink(true),
						).AccessHidden(true)
					},
				}).Disabled(func() bool { return entryMemo.get().item.Disabled }).Style(s.Padding(4))
				ui.Box().Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.Align(s.Center),
					s.Justify(s.Center),
				).PassThrough(true).IgnoreInput(true).AccessHidden(true).Children(func() {
					stepMarker(env, entryMemo, isCurrentMemo)
				})
			})
			stepAction(env, b, entryMemo, isCurrentMemo, stateNameMemo, false)
		}

		ui.Box().Style(
			s.Grow(1),
			s.Height(1),
			s.Background(func() s.Color {
				e := entryMemo.get()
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
			stepTitleStyle(env, entryMemo, isCurrentMemo),
		)
		stepDetail(env, entryMemo, isCurrentMemo, stateNameMemo, 0, s.Center)
	})
}

func focusRingWidth(tok *theme.Tokens) float32 {
	if tok == nil || tok.Focus.Width <= 0 {
		return theme.BorderWidthStrong
	}
	return tok.Focus.Width
}

func walkNearestIndices(n, pos int, visit func(idx int) bool) bool {
	if n <= 0 {
		return false
	}
	start := min(max(pos, 0), n-1)
	if visit(start) {
		return true
	}
	for d := 1; d < n; d++ {
		if start+d < n && visit(start+d) {
			return true
		}
		if start-d >= 0 && visit(start-d) {
			return true
		}
	}
	return false
}

func (env *stepperEnv) tryFocusNearest(pos int, excludeKey string) (focused bool, targetKey string) {
	snap := env.snap.Peek()
	if snap == nil || len(snap.keys) == 0 {
		return false, ""
	}
	opts := ui.FocusOptions{PreventScroll: true}
	focused = walkNearestIndices(len(snap.keys), pos, func(idx int) bool {
		if idx < 0 || idx >= len(snap.items) || snap.items[idx].Disabled {
			return false
		}
		k := snap.keys[idx]
		if k == excludeKey {
			return false
		}
		if targetKey == "" {
			targetKey = k
		}
		if el := env.actionEls[k]; el.Valid() {
			el.Focus(opts)
			return ui.Untrack(el.Focused)
		}
		return false
	})
	return focused, targetKey
}

func (env *stepperEnv) handoffRemovedStep(key string, lastPos int, active, hidden ui.Reader[bool]) {
	c := env.c
	if !*env.alive || !env.root.Valid() || mount.DisabledSync(env.root, env.rootProbe) {
		return
	}
	if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
		return
	}
	handed, targetKey := env.tryFocusNearest(lastPos, key)
	if handed || !env.listAnchor.Valid() {
		return
	}
	env.listAnchor.Focus(ui.FocusOptions{PreventScroll: true})
	if targetKey == "" || !ui.Untrack(env.listAnchor.Focused) {
		return
	}
	env.pendingFocusKey = targetKey
	env.pendingFocusPos = lastPos
	env.pendingFocusSeq++
	seq := env.pendingFocusSeq
	c.Post(func() {
		if env.pendingFocusSeq != seq {
			return
		}
		pos := env.pendingFocusPos
		env.pendingFocusKey = ""
		if !*env.alive || !env.root.Valid() || !env.listAnchor.Valid() || !ui.Untrack(env.listAnchor.Focused) {
			return
		}
		if !active.Peek() || hidden.Peek() || mount.DisabledSync(env.root, env.rootProbe) {
			return
		}
		env.tryFocusNearest(pos, "")
	})
}

func stepAction(env *stepperEnv, b ui.Element, entryMemo *stepBinding, isCurrentMemo *ui.Memo[bool], stateNameMemo *ui.Memo[string], vertical bool) {
	c := env.c
	key := entryMemo.key
	lastPos := entryMemo.peek().index
	readers.WatchInt(func() int { return entryMemo.get().index }, func(index, previous int) {
		lastPos = index
		if !vertical && index != previous && b.Valid() && b.Focused() && !entryMemo.peek().item.Disabled {
			b.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	if !vertical {
		if b.Valid() {
			b.FocusRingOffset(-focusRingWidth(env.tokens.Peek()))
		}
		readers.WatchFloat32(func() float32 {
			return focusRingWidth(env.tokens.Get())
		}, func(width, _ float32) {
			if b.Valid() {
				b.FocusRingOffset(-width)
			}
		})
	}

	bindCurrent(b, isCurrentMemo.Get)
	b.Description(stateNameMemo)
	b.OnKey(mount.RepeatActivation)
	mount.IgnoreInheritedRepeat(b)

	focused := ui.Untrack(b.Focused)
	b.OnFocus(func(on bool) { focused = on })
	env.actionEls[key] = b
	if env.pendingFocusKey != "" && env.pendingFocusKey == key {
		if env.listAnchor.Valid() && ui.Untrack(env.listAnchor.Focused) && !entryMemo.peek().item.Disabled {
			b.Focus(ui.FocusOptions{PreventScroll: true})
			if ui.Untrack(b.Focused) {
				env.pendingFocusKey = ""
				env.pendingFocusSeq++
			}
		}
	}

	active, hidden := c.WindowActive(), c.WindowHidden()
	ui.OnCleanup(func() {
		if cur, ok := env.actionEls[key]; ok && cur == b {
			delete(env.actionEls, key)
		}
		if focused {
			env.handoffRemovedStep(key, lastPos, active, hidden)
		}
	})

	probe := paintutil.DisabledProbe(b)
	mount.BindFocusedClick(b, nil, func() {
		wasFocused := ui.Untrack(b.Focused)
		ui.Flush()
		if mount.DisabledSync(b, probe) || wasFocused && !ui.Untrack(b.Focused) {
			return
		}
		item := entryMemo.peek().item
		if !item.Disabled && env.onSelect != nil {
			env.onSelect(item.ID)
		}
	})
}

func bindCurrent(el ui.Element, current func() bool) {
	readers.WatchBool(current, func(on, _ bool) {
		if !el.Valid() {
			return
		}
		value := ui.CurrentNone
		if on {
			value = ui.CurrentStep
		}
		el.Current(value)
	})
}

func stepTitleStyle(env *stepperEnv, entry *stepBinding, current *ui.Memo[bool]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := env.tokens.Get()
		it := entry.get().item
		cur := current.Get()
		return s.Of(s.FontSize(tok.Typography.Body), s.FontWeight(stepTitleWeight(it.State, cur)), s.TextColor(stepTextColor(tok, it, cur)))
	})
}

func stepTitleWeight(st status.State, isCurrent bool) s.Weight {
	if st == status.Running || isCurrent {
		return s.Medium
	}
	return s.Regular
}
