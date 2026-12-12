package checklist

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TodoStatus describes a supplied plan item, independently of tool results.
// Unrecognized values display an unknown state and never count as complete.
type TodoStatus uint8

const (
	// TodoPending means the plan item has not started. It is the zero value.
	TodoPending TodoStatus = iota
	// TodoInProgress means the agent is working on the plan item.
	TodoInProgress
	// TodoCompleted means the host reports the plan item complete.
	TodoCompleted
)

// TodoItem is a caller-owned plan fact with a stable, unique ID. ActiveTitle
// optionally replaces Title while in progress; Detail is optional supporting text.
type TodoItem struct {
	ID, Title, ActiveTitle, Detail string
	Status                         TodoStatus
}

// TodoState retains one window's popup visibility and scroll position. Use a
// separate state for each plan/window; it owns no tasks. A zero-value TodoState
// is ready to use and lazily initializes its reactive signals on first use.
type TodoState struct {
	Open   *ui.Signal[bool]
	scroll *ui.ScrollState
}

// NewTodoState constructs a TodoState with initialized Open and scroll state.
func NewTodoState() *TodoState {
	return &TodoState{
		Open:   ui.NewSignal(false),
		scroll: ui.NewScrollState(),
	}
}

func (st *TodoState) ensureOpen() *ui.Signal[bool] {
	if st == nil {
		return nil
	}
	if st.Open == nil {
		st.Open = ui.NewSignal(false)
	}
	return st.Open
}

func (st *TodoState) ensureScroll() *ui.ScrollState {
	if st == nil {
		return nil
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	return st.scroll
}

// IsOpen reports whether the popover is open, subscribing the caller when read
// inside a reactive scope. Returns false when st is nil.
func (st *TodoState) IsOpen() bool {
	if st == nil {
		return false
	}
	return st.ensureOpen().Get()
}

// SetOpen sets the popover visibility signal. Safe on nil or zero-value state.
func (st *TodoState) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.ensureOpen().Set(open)
}

// Close closes the popover if currently open. Safe on nil or zero-value state.
func (st *TodoState) Close() {
	if st == nil || st.Open == nil {
		return
	}
	if st.Open.Peek() {
		st.Open.Set(false)
	}
}

// TodoOptions configures an external plan popup, rail, or inline list. The host
// supplies current Items in display order and replaces them on plan updates.
// Loading means a plan update is arriving, not that every task is running;
// existing items remain readable. Title defaults to Todos (All done when a
// nonempty list is complete). Optional *Func fields override their static
// counterparts reactively when non-nil; StateFunc dynamically selects the
// active TodoState owner for TodoPopover.
type TodoOptions struct {
	StateFunc    func() *TodoState
	Title        string
	TitleFunc    func() string
	Items        []TodoItem
	ItemsFunc    func() []TodoItem
	Loading      bool
	LoadingFunc  func() bool
	Disabled     bool
	DisabledFunc func() bool
	// HideCount renders a compact 24x24 icon-only trigger (progress ring or
	// empty checklist glyph) while keeping the full count in tooltip and AX.
	HideCount        bool
	HideCountFunc    func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type todoSnapshot struct {
	keys   []string
	byKey  map[string]TodoItem
	done   int
	active int
	total  int
}

func makeTodoSnapshot(items []TodoItem) todoSnapshot {
	keys, byKey := uniqueItemKeys(items, func(it TodoItem) string { return it.ID })
	done, active := 0, 0
	for _, it := range items {
		switch it.Status {
		case TodoCompleted:
			done++
		case TodoInProgress:
			active++
		}
	}
	return todoSnapshot{
		keys:   keys,
		byKey:  byKey,
		done:   done,
		active: active,
		total:  len(items),
	}
}

func todoKeysMemo(snapMemo *ui.Memo[todoSnapshot]) *ui.Memo[[]string] {
	return ui.NewMemoFunc(func() []string {
		return snapMemo.Get().keys
	}, func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	})
}

func todoTitleMemo(c *ui.Context, readTitleRaw func() string, snapMemo *ui.Memo[todoSnapshot]) *ui.Memo[string] {
	return ui.NewMemo(func() string {
		if t := readTitleRaw(); t != "" {
			return t
		}
		sn := snapMemo.Get()
		key := "todoTitle"
		if sn.total > 0 && sn.done == sn.total {
			key = "todoAllDone"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	})
}

// TodoRail builds the decorative two-DIP segmented status rail for a finite
// Todo list. Each segment follows the caller's item order and status; empty
// static lists build nothing.
func TodoRail(o TodoOptions) ui.Element {
	if o.ItemsFunc == nil && len(o.Items) == 0 {
		return ui.Element{}
	}
	c := ui.Current()
	readItems, itemsDyn := readers.Slice(o.Items, o.ItemsFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)
	ambient := motion.PaceOf(motion.CadenceAmbient)
	interactive := motion.PaceOf(motion.CadenceInteractive)
	hidden := c.WindowHidden()
	active := c.WindowActive()

	snapMemo := ui.NewMemoFunc(func() todoSnapshot {
		return makeTodoSnapshot(readItems())
	}, nil)
	keysMemo := todoKeysMemo(snapMemo)

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(2),
	).AccessHidden(true)
	if itemsDyn {
		row.Hidden(func() bool { return snapMemo.Get().total == 0 })
	}
	rowProbe := paintutil.ObserveHost(row)
	tokens := rowProbe.Tokens()
	effectiveDisabled := ui.NewMemo(func() bool {
		return readDisOpt() || rowProbe.Get()
	})
	rowSize := row.Size()
	row.Style(s.Dynamic(func() s.Attr {
		n := snapMemo.Get().total
		if n <= 1 {
			return s.Gap(0)
		}
		w := rowSize.Get().Width
		if w <= 0 {
			w = 340
		}
		return s.Gap(min(float32(4), max(float32(0), w)/float32(n)*.18))
	}))

	const breathPeriod = 1500 * time.Millisecond

	row.Children(func() {
		ui.For(keysMemo, func(k string) string { return k }, func(rowKey string) {
			readStatus := ui.NewMemo(func() TodoStatus {
				return snapMemo.Get().byKey[rowKey].Status
			})
			seg := ui.Box().Style(
				s.Width(0),
				s.Grow(1),
				s.MinWidth(0),
				s.Height(2),
				s.Radius(theme.RadiusPill),
			)
			if disOptDyn {
				seg.Disabled(readDisOpt)
			} else if o.Disabled {
				seg.Disabled(true)
			}
			inView := seg.InView(ui.InViewOptions{})
			paintutil.RepaintOnWindowState(seg)

			targetColor := func(tok *theme.Tokens, st TodoStatus) s.Color {
				switch st {
				case TodoCompleted:
					return tok.Progress.Complete
				case TodoInProgress:
					return tok.Progress.Active
				default:
					return tok.Progress.Track
				}
			}

			var (
				initialized bool
				fromColor   s.Color
				toColor     s.Color
				lastPaint   s.Color
				transStart  time.Time
				aliveSeg    = true
				stepCancel  func()
				stepAt      time.Time
			)
			cancelStep := func() {
				if stepCancel != nil {
					stepCancel()
					stepCancel = nil
					stepAt = time.Time{}
				}
			}
			scheduleStep := func(now time.Time, delay time.Duration) {
				delay = motion.FrameDelayOrDefault(delay)
				at := now.Add(delay)
				if stepCancel != nil && !at.Before(stepAt) {
					return
				}
				cancelStep()
				stepAt = at
				stepCancel = c.After(delay, func() {
					stepCancel = nil
					stepAt = time.Time{}
					if aliveSeg && seg.Valid() {
						seg.Repaint()
					}
				})
			}
			ui.OnCleanup(func() {
				aliveSeg = false
				cancelStep()
			})

			type segEnv struct {
				st       TodoStatus
				tok      *theme.Tokens
				reduced  bool
				disabled bool
				hidden   bool
				active   bool
				inView   bool
				maxFPS   float32
			}
			readers.WatchSnapshot(func() segEnv {
				return segEnv{
					st:       readStatus.Get(),
					tok:      tokens.Get(),
					reduced:  reduced.Get(),
					disabled: effectiveDisabled.Get(),
					hidden:   hidden.Get(),
					active:   active.Get(),
					inView:   inView.Get(),
					maxFPS:   interactive.Get().FPS,
				}
			}, func(next, prev segEnv) {
				nextTarget := targetColor(next.tok, next.st)
				skip := next.reduced || next.disabled || next.hidden || !next.active || !next.inView
				if skip || next.st != TodoInProgress || next.maxFPS != prev.maxFPS {
					cancelStep()
				}
				if !initialized {
					initialized = true
					fromColor = nextTarget
					toColor = nextTarget
					lastPaint = nextTarget
					transStart = time.Time{}
				} else if nextTarget != toColor {
					if skip {
						fromColor = nextTarget
						toColor = nextTarget
						lastPaint = nextTarget
						transStart = time.Time{}
					} else {
						fromColor = lastPaint
						toColor = nextTarget
						transStart = c.Now()
					}
				} else if skip && !transStart.IsZero() {
					fromColor = toColor
					lastPaint = toColor
					transStart = time.Time{}
				}
				// InView changes after paint. A newly visible segment may
				// already have scheduled its next tick during that paint.
				if next.inView && (prev.inView || stepCancel == nil) && seg.Valid() {
					seg.Repaint()
				}
			})

			seg.Draw(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
				st := readStatus.Peek()
				liveTarget := targetColor(tok, st)
				if !initialized {
					initialized = true
					fromColor = liveTarget
					toColor = liveTarget
					lastPaint = liveTarget
				}
				clip := p.Visible()
				canAnimate := !p.Disabled() && !effectiveDisabled.Peek() && !reduced.Peek() && !p.ReduceMotion() &&
					paintutil.PaintActive(c, r, clip)

				progress := float32(1)
				if !transStart.IsZero() {
					if !canAnimate {
						transStart = time.Time{}
						fromColor = liveTarget
						toColor = liveTarget
						progress = 1
					} else {
						elapsed := p.Now().Sub(transStart)
						if elapsed <= 0 {
							progress = 0
						} else if elapsed >= theme.DurationNormal {
							progress = 1
							transStart = time.Time{}
							fromColor = liveTarget
						} else {
							progress = ui.EaseOut(float32(elapsed) / float32(theme.DurationNormal))
						}
					}
				}

				endColor := liveTarget
				if st == TodoInProgress && canAnimate {
					wave := paintutil.CosinePulse(p.Now(), breathPeriod)
					endColor = tok.Progress.Active.Mix(tok.Progress.ActiveDim, wave)
				}
				paint := fromColor.Mix(endColor, progress)
				lastPaint = paint
				p.Fill(r, paint, 1)

				if canAnimate && (!transStart.IsZero() || st == TodoInProgress) {
					pace := ambient
					if !transStart.IsZero() {
						pace = interactive
					}
					if fps := pace.Peek().EffectiveFPS(p.Accelerated()); fps > 0 {
						if d, ok := motion.FrameInterval(float64(fps)); ok {
							scheduleStep(p.Now(), d)
						}
					} else {
						p.AnimationFrame()
					}
				} else {
					cancelStep()
				}
			})
		})
	})

	return row
}

// TodoList builds a read-only inline Todo list using the shared monochrome
// markers, optional active titles, details, loading announcement and empty
// state. The host owns items, order and execution.
func TodoList(o TodoOptions) ui.Element {
	c := ui.Current()
	readTitleRaw, _ := readers.Option(o.Title, o.TitleFunc)
	readItems, _ := readers.Slice(o.Items, o.ItemsFunc)
	readLoading, _ := readers.Option(o.Loading, o.LoadingFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readReduceOpt, _ := readers.Option(o.ReduceMotion, o.ReduceMotionFunc)

	snapMemo := ui.NewMemoFunc(func() todoSnapshot {
		return makeTodoSnapshot(readItems())
	}, nil)
	keysMemo := todoKeysMemo(snapMemo)
	titleMemo := todoTitleMemo(c, readTitleRaw, snapMemo)

	list := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0))
	if disOptDyn {
		list.AccessDisabled(readDisOpt)
	} else if o.Disabled {
		list.AccessDisabled(true)
	}
	list.Children(func() {
		inner := buildTodoList(c, snapMemo, keysMemo, titleMemo.Get, readLoading, readReduceOpt, 6)
		if disOptDyn {
			inner.Disabled(readDisOpt)
		} else if o.Disabled {
			inner.Disabled(true)
		}
	})
	return list
}

// TodoPopover builds a progress button and a native anchored popup outside the
// message stream. Opening, closing and animation never edit or complete items.
// The panel opens below the trigger when comfortable room is available and
// flips above near the bottom edge. Escape, outside presses and the close button
// dismiss it; explicit close and Escape return focus to the trigger. Closed
// popups build no task rows. Passing a nil state without StateFunc returns an
// empty element.
func TodoPopover(st *TodoState, o TodoOptions) ui.Element {
	if st == nil && o.StateFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readTitleRaw, _ := readers.Option(o.Title, o.TitleFunc)
	readItems, _ := readers.Slice(o.Items, o.ItemsFunc)
	readLoading, _ := readers.Option(o.Loading, o.LoadingFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readHideCount, _ := readers.Option(o.HideCount, o.HideCountFunc)
	readReduceOpt, _ := readers.Option(o.ReduceMotion, o.ReduceMotionFunc)

	var stateReader ui.Reader[*TodoState]
	if o.StateFunc != nil {
		stateReader = ui.NewMemo(o.StateFunc)
	} else {
		stateReader = ui.NewSignal(st)
	}

	snapMemo := ui.NewMemoFunc(func() todoSnapshot {
		return makeTodoSnapshot(readItems())
	}, nil)
	keysMemo := todoKeysMemo(snapMemo)
	titleMemo := todoTitleMemo(c, readTitleRaw, snapMemo)

	countText := ui.NewMemo(func() string {
		sn := snapMemo.Get()
		if sn.total == 0 {
			return "—"
		}
		return fmt.Sprintf("%d / %d", sn.done, sn.total)
	})
	countVal := ui.NewMemo(func() float64 {
		sn := snapMemo.Get()
		if sn.total == 0 {
			return math.NaN()
		}
		return float64(sn.done)
	})
	summaryText := ui.NewMemo(func() string {
		sn := snapMemo.Get()
		loc := i18n.ResolveLocaleIn(c)
		if sn.total == 0 {
			if readLoading() {
				return i18n.TextFor(loc, "todoUpdating", nil)
			}
			return i18n.TextFor(loc, "todoEmpty", nil)
		}
		return i18n.TextFor(loc, "todoCount", map[string]any{
			"done":  sn.done,
			"total": sn.total,
		})
	})

	hasItems := ui.NewMemo(func() bool { return snapMemo.Get().total > 0 })
	noItems := ui.NewMemo(func() bool { return snapMemo.Get().total == 0 })
	showCount := ui.NewMemo(func() bool { return !readHideCount() })
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	// Separate the returned outer container from the inner button trigger so
	// internal DisabledFunc bindings never overwrite caller-chained .Disabled(true).
	root := ui.Box().DimDisabled(false).Style(
		s.AlignSelf(s.Start),
		s.NoShrink(true),
	)
	if o.StateFunc != nil {
		root.Hidden(func() bool { return stateReader.Get() == nil })
	}
	triggerProbe := paintutil.ObserveHost(root)
	tokens := triggerProbe.Tokens()
	effectiveDisabled := ui.NewMemo(func() bool {
		return readDisOpt() || triggerProbe.Get()
	})
	syncDisabled := readers.Pair[bool]{
		Read:   effectiveDisabled.Get,
		Sample: func() bool { return ui.Untrack(readDisOpt) || triggerProbe.IsDisabledSync() },
	}
	triggerRingStatic := ui.NewMemo(func() bool {
		if readReduceOpt() || effectiveDisabled.Get() || winHidden.Get() || !winActive.Get() {
			return true
		}
		return o.StateFunc != nil && stateReader.Get() == nil
	})

	var triggerDisabledFunc func() bool
	if disOptDyn {
		triggerDisabledFunc = readDisOpt
	}

	var trigger ui.Element
	root.Children(func() {
		trigger = button.Button(titleMemo.Get, button.Options{
			Style: button.Style{
				Variant:          button.Quiet,
				Size:             button.Small,
				Disabled:         o.Disabled && !disOptDyn,
				DisabledFunc:     triggerDisabledFunc,
				ReduceMotionFunc: readReduceOpt,
			},
			Content: func() {
				ui.Show(hasItems, func() {
					ui.DynamicOn(readHideCount, func(hc bool) {
						ringSize := float32(18)
						if hc {
							ringSize = 16
						}
						progressring.Ring(progressring.Options{
							TotalFunc:        func() int { return snapMemo.Get().total },
							CompletedFunc:    func() int { return snapMemo.Get().done },
							InProgressFunc:   func() int { return snapMemo.Get().active },
							Size:             ringSize,
							ReduceMotionFunc: triggerRingStatic.Get,
						}).AccessHidden(true)
					})
				})
				ui.Show(noItems, func() {
					ui.Icon(icons.ListTodo()).Style(s.Dynamic(func() s.Attr {
						iconSize := button.Small.IconSize()
						if readHideCount() {
							iconSize = 13
						}
						return s.Of(s.Width(iconSize), s.Height(iconSize))
					})).AccessHidden(true)
				})
				ui.Show(showCount, func() {
					motion.NumericText(countText.Get, countVal.Get, motion.NumericOptions{
						Tempo:            motion.NumericDefault,
						ReduceMotionFunc: readReduceOpt,
					}).Style(s.SingleLine(true))
				})
			},
		}).Style(
			s.FontFeatures("tnum"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				if readHideCount() {
					compactH := button.Compact.Height()
					return s.Of(
						s.Width(compactH),
						s.Height(compactH),
						s.Padding(0),
						s.Gap(0),
						s.Radius(tok.Radius.Small),
						s.FontSize(tok.Typography.Caption),
					)
				}
				pad := float32(8)
				if tok.Native != nil && tok.Native.Spacing > 0 {
					pad = tok.Native.Spacing * 2
				}
				gap := float32(4)
				if snapMemo.Get().total > 0 {
					gap = 6
				}
				return s.Of(
					s.Width(s.Auto),
					s.Height(button.Small.Height()),
					s.Padding(0, pad),
					s.Gap(gap),
					s.Radius(tok.Radius.Control),
					s.FontSize(tok.Typography.Body),
				)
			}),
		).Description(summaryText.Get).HasPopup(ui.PopupDialog)
	})

	// Owner lifecycle binding: swapping StateFunc closes the previous owner
	// while keeping the new owner mounted at the exact same trigger element.
	if o.StateFunc != nil {
		mount.BindReader(stateReader, func(owner *TodoState) {
			owner.Close()
		})
	} else {
		mount.Bind(st, func(owner *TodoState) {
			owner.Close()
		})
	}

	// Track trigger press owner identity + generation and secondary-button isolation.
	// Capturing pressOwner and re-reading live stateReader.Get() under Untrack
	// catches same-batch StateFunc swaps before Watch flushes stateGen.
	var (
		stateGen       uint64
		stateGenInit   bool
		primaryDown    bool
		pressStateGen  uint64
		pressOwner     *TodoState
		commitOwner    *TodoState
		commitStateGen uint64
		fromPointer    bool
		releaseBlocked bool
	)
	ui.Watch(stateReader.Get, func(_, _ *TodoState) {
		if stateGenInit {
			stateGen++
		}
		stateGenInit = true
	})

	trigger.OnKey(func(ui.KeyEvent) bool {
		releaseBlocked = false
		fromPointer = false
		commitOwner = nil
		return false
	})
	trigger.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				ownerNow := ui.Untrack(stateReader.Get)
				if ownerNow == nil || syncDisabled.Peek() {
					primaryDown = false
					pressOwner = nil
					return
				}
				primaryDown = true
				pressOwner = ownerNow
				pressStateGen = stateGen
				releaseBlocked = false
			} else {
				primaryDown = false
				pressOwner = nil
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				liveOwner := ui.Untrack(stateReader.Get)
				stale := !primaryDown || pressOwner == nil || liveOwner != pressOwner || pressStateGen != stateGen || syncDisabled.Peek()
				if stale {
					fromPointer = false
					commitOwner = nil
					releaseBlocked = true
					c.Post(func() {
						if alive {
							releaseBlocked = false
						}
					})
				} else {
					fromPointer = true
					commitOwner = pressOwner
					commitStateGen = pressStateGen
				}
				primaryDown = false
				pressOwner = nil
			}
		case ui.PointerCancel:
			primaryDown = false
			pressOwner = nil
			fromPointer = false
			commitOwner = nil
			releaseBlocked = false
		}
	})
	trigger.OnClick(func() {
		if releaseBlocked {
			releaseBlocked = false
			return
		}
		if syncDisabled.Peek() {
			return
		}
		cur := ui.Untrack(stateReader.Get)
		if fromPointer {
			fromPointer = false
			expOwner := commitOwner
			expGen := commitStateGen
			commitOwner = nil
			if expOwner == nil || cur != expOwner || expGen != stateGen {
				return
			}
		}
		if cur == nil {
			return
		}
		cur.SetOpen(!cur.ensureOpen().Peek())
	})

	// Visual tooltip on trigger hover/focus when closed.
	triggerHovered := ui.NewSignal(false).OwnedWrite()
	trigger.Children(func() {
		ui.Box().
			Style(paintutil.UnderlayStyle).
			AccessHidden(true).
			DimDisabled(false).
			OnHover(func(in bool) { triggerHovered.Set(in) })
	})
	isAnyOpen := ui.NewMemo(func() bool {
		cur := stateReader.Get()
		return cur != nil && cur.IsOpen()
	})
	trigger.Expanded(isAnyOpen.Get)
	mountTodoTooltip(c, trigger, titleMemo.Get, summaryText.Get, isAnyOpen, triggerProbe.Tokens(), triggerHovered)

	const (
		todoMaxPanelHeight   float32 = 340
		todoHeaderReserve    float32 = 76
		todoPreferBelowFloor float32 = 260
	)
	winSize := c.Size()
	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(trigger), effectiveDisabled)

	type popLayout struct {
		placement  surface.Placement
		scrollMaxH float32
	}
	layoutMemo := ui.NewMemo(func() popLayout {
		h := winSize.Get().Height
		bounds := anchorLayout.Bounds().Get()
		if bounds.W == 0 && bounds.H == 0 && trigger.Valid() {
			bounds = trigger.Bounds()
		}
		above := max(float32(0), bounds.Y-24)
		below := max(float32(0), h-bounds.Y-bounds.H-24)
		openBelow := below >= todoPreferBelowFloor || below >= above
		room := above
		placement := surface.PlacementAboveEnd
		if openBelow {
			room = below
			placement = surface.PlacementBelowEnd
		}
		panelMaxH := max(float32(1), min(todoMaxPanelHeight, room))
		scrollMaxH := max(float32(1), panelMaxH-todoHeaderReserve)
		return popLayout{placement: placement, scrollMaxH: scrollMaxH}
	})

	mountStatePopover := func(owner *TodoState) {
		if owner == nil {
			return
		}
		openSig := owner.ensureOpen()
		scrollState := owner.ensureScroll()

		available := overlay.WatchAnchorWith(trigger, overlay.WatchAnchorOptions{
			Open:     openSig,
			Disabled: syncDisabled,
		})

		surface.PopoverWith(trigger, openSig, surface.PopoverOptions{
			PlacementFunc: func() surface.Placement { return layoutMemo.Get().placement },
			Width:         388,
			MaxHeight:     todoMaxPanelHeight,
			NoPadding:     true,
			NoScroll:      true,
			LabelFunc:     titleMemo.Get,
			DisabledFunc:  effectiveDisabled.Get,
			Configure: func(panel ui.Element) {
				panel.Style(s.Gap(0))
				panel.OverlayShortcut(0, ui.KeyEscape, func() {
					if !alive || !openSig.Peek() {
						return
					}
					openSig.Set(false)
					if trigger.Valid() && !syncDisabled.Peek() {
						trigger.Focus(ui.FocusOptions{PreventScroll: true})
					}
				})
			},
		}, func() {
			panelTokens := triggerProbe.Tokens()
			ui.Column().Style(
				s.Width(s.Fill),
				s.NoShrink(true),
				s.PaddingTop(14),
				s.PaddingRight(18),
				s.PaddingBottom(12),
				s.PaddingLeft(18),
				s.BorderWidth(0, 0, 1, 0),
				s.Dynamic(func() s.Attr {
					return s.BorderColor(panelTokens.Get().Border.Hairline)
				}),
			).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Align(s.Center),
					s.Gap(10),
				).Children(func() {
					ui.Show(hasItems, func() {
						panelRingStatic := ui.NewMemo(func() bool {
							return readReduceOpt() || effectiveDisabled.Get() || winHidden.Get() || !winActive.Get() || !openSig.Get()
						})
						progressring.Ring(progressring.Options{
							TotalFunc:        func() int { return snapMemo.Get().total },
							CompletedFunc:    func() int { return snapMemo.Get().done },
							InProgressFunc:   func() int { return snapMemo.Get().active },
							Size:             progressring.Medium,
							CenterFunc:       func() string { return fmt.Sprint(snapMemo.Get().done) },
							ReduceMotionFunc: panelRingStatic.Get,
						}).AccessHidden(true)
					})
					ui.Text(titleMemo.Get).Style(
						s.Grow(1),
						s.MinWidth(0),
						s.FontWeight(600),
						s.Dynamic(func() s.Attr {
							tok := panelTokens.Get()
							return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Primary))
						}),
					)
					motion.NumericText(countText.Get, countVal.Get, motion.NumericOptions{
						Tempo:            motion.NumericDefault,
						ReduceMotionFunc: readReduceOpt,
					}).Style(s.Dynamic(func() s.Attr {
						tok := panelTokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					})).Description(summaryText.Get)

					closeBtn := button.IconButton(
						func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "todoClose", nil) },
						icons.X(),
						button.Style{
							Variant:          button.Quiet,
							Size:             button.Compact,
							ReduceMotionFunc: readReduceOpt,
						},
					)
					var closePrim, closeBlocked bool
					closeBtn.OnKey(func(ui.KeyEvent) bool {
						closeBlocked = false
						return false
					})
					closeBtn.OnPointer(func(ev ui.PointerEvent) {
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Button == 0 {
								closePrim = true
								closeBlocked = false
							} else {
								closePrim = false
							}
						case ui.PointerRelease:
							if ev.Button == 0 {
								if !closePrim {
									closeBlocked = true
									c.Post(func() {
										if alive {
											closeBlocked = false
										}
									})
								}
								closePrim = false
							}
						case ui.PointerCancel:
							closePrim = false
							closeBlocked = false
						}
					})
					closeBtn.OnClick(func() {
						if closeBlocked {
							closeBlocked = false
							return
						}
						if available != nil && available() {
							openSig.Set(false)
							if trigger.Valid() && !syncDisabled.Peek() {
								trigger.Focus(ui.FocusOptions{PreventScroll: true})
							}
						}
					})
				})
			})

			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.MinHeight(0),
				s.Dynamic(func() s.Attr { return s.MaxHeight(layoutMemo.Get().scrollMaxH) }),
			).TrackScroll(scrollState).Scrollbars(true).Children(func() {
				buildTodoListWithTokens(c, snapMemo, keysMemo, titleMemo.Get, readLoading, readReduceOpt, panelTokens, 9).Style(
					s.PaddingTop(8),
					s.PaddingRight(18),
					s.PaddingBottom(18),
					s.PaddingLeft(18),
				)
			})
		})
	}

	if o.StateFunc != nil {
		ui.DynamicOn(stateReader.Get, func(owner *TodoState) {
			mountStatePopover(owner)
		})
	} else {
		mountStatePopover(st)
	}

	return root
}

func mountTodoTooltip(
	c *ui.Context,
	anchor ui.Element,
	readTitle func() string,
	readSummary func() string,
	isOpen ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	hovered ui.Reader[bool],
) {
	tipOpen := ui.NewSignal(false).OwnedWrite()
	dismissed := ui.NewSignal(false).OwnedWrite()
	dwell := overlay.NewHoverDwell()
	inView := anchor.InView(ui.InViewOptions{})
	hidden := c.WindowHidden()

	readTip := func() string {
		t, sm := readTitle(), readSummary()
		if t == "" {
			return sm
		}
		if sm == "" {
			return t
		}
		return t + " · " + sm
	}

	type tipEnv struct {
		popOpen  bool
		hov      bool
		focusVis bool
		inView   bool
		hidden   bool
		dismiss  bool
	}
	readers.WatchSnapshot(func() tipEnv {
		return tipEnv{
			popOpen:  isOpen.Get(),
			hov:      hovered.Get(),
			focusVis: anchor.FocusVisible(),
			inView:   inView.Get(),
			hidden:   hidden.Get(),
			dismiss:  dismissed.Get(),
		}
	}, func(next, _ tipEnv) {
		if next.popOpen || next.hidden || !next.inView {
			dwell.Reset()
			tipOpen.Set(false)
			if !next.hov && !next.focusVis {
				dismissed.Set(false)
			}
			return
		}
		if !next.hov && !next.focusVis {
			dwell.Reset()
			dismissed.Set(false)
			tipOpen.Set(false)
			return
		}
		if next.dismiss {
			dwell.Reset()
			tipOpen.Set(false)
			return
		}
		if next.focusVis {
			dwell.Reset()
			tipOpen.Set(true)
			return
		}
		if next.hov {
			if tipOpen.Peek() {
				return
			}
			delay := overlay.HoverDelay(overlay.HoldConfirmDuration, 0)
			if delay <= 0 {
				tipOpen.Set(true)
				return
			}
			dwell.Start(delay, func() {
				if hovered.Peek() && !dismissed.Peek() && !hidden.Peek() && inView.Peek() && !isOpen.Peek() {
					tipOpen.Set(true)
				}
			})
		}
	})

	anchor.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			dwell.Reset()
			dismissed.Set(true)
			tipOpen.Set(false)
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && tipOpen.Peek() {
			dwell.Reset()
			dismissed.Set(true)
			tipOpen.Set(false)
			return true
		}
		if (k.Key == ui.KeySpace || k.Key == ui.KeyEnter) && k.Mods == 0 {
			dwell.Reset()
			dismissed.Set(true)
			tipOpen.Set(false)
		}
		return false
	})

	ui.Show(tipOpen, func() {
		ui.AttachTo(anchor, ui.Placement{
			Side:   ui.SideTop,
			Align:  s.Center,
			Offset: 6,
		}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).IgnoreInput(true).Label(readTip).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						paintutil.InverseFloatingStyle(*tok),
						s.MaxWidth(320),
						s.PaddingY(5),
						s.PaddingX(8),
						s.Radius(tok.Radius.Control),
						s.FontSize(tok.Typography.Label),
					)
				}),
			)
			tip.OverlayShortcut(0, ui.KeyEscape, func() {
				dwell.Reset()
				dismissed.Set(true)
				tipOpen.Set(false)
			})
			ui.Text(readTip)
		})
	})
}

func buildTodoList(
	c *ui.Context,
	snapMemo *ui.Memo[todoSnapshot],
	keysMemo *ui.Memo[[]string],
	readTitle func() string,
	readLoading func() bool,
	readReduceOpt func() bool,
	rowPad float32,
) ui.Element {
	return buildTodoListWithTokens(c, snapMemo, keysMemo, readTitle, readLoading, readReduceOpt, nil, rowPad)
}

func buildTodoListWithTokens(
	c *ui.Context,
	snapMemo *ui.Memo[todoSnapshot],
	keysMemo *ui.Memo[[]string],
	readTitle func() string,
	readLoading func() bool,
	readReduceOpt func() bool,
	overrideTokens ui.Reader[*theme.Tokens],
	rowPad float32,
) ui.Element {
	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(4),
	)
	tokens := overrideTokens
	if tokens == nil {
		probe := paintutil.ObserveHost(root)
		tokens = probe.Tokens()
	}

	showLoading := ui.NewMemo(readLoading)
	showEmpty := ui.NewMemo(func() bool {
		return snapMemo.Get().total == 0 && !readLoading()
	})

	root.Children(func() {
		ui.Show(showLoading, func() {
			ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "todoUpdating", nil)
			}).Style(
				s.PaddingTop(4),
				s.PaddingBottom(8),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}),
			).Role(ui.RoleStatus)
		})

		ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
		).Role(ui.RoleList).Label(readTitle).Children(func() {
			ui.Show(showEmpty, func() {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "todoEmpty", nil)
				}).Style(
					s.PaddingY(12),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Body), s.TextColor(tok.Text.Muted))
					}),
				)
			})

			ui.For(keysMemo, func(k string) string { return k }, func(rowKey string) {
				readItem := ui.NewMemo(func() TodoItem {
					return snapMemo.Get().byKey[rowKey]
				})
				todoRow(c, readItem, readReduceOpt, tokens, rowPad)
			})
		})
	})

	return root
}

func todoRow(
	c *ui.Context,
	readItem *ui.Memo[TodoItem],
	readReduceOpt func() bool,
	tokens ui.Reader[*theme.Tokens],
	rowPad float32,
) {
	readText := ui.NewMemo(func() string {
		it := readItem.Get()
		if it.Status == TodoInProgress && it.ActiveTitle != "" {
			return it.ActiveTitle
		}
		return it.Title
	})
	readName := func() string {
		it := readItem.Get()
		text := readText.Get()
		key := "todoUnknown"
		switch it.Status {
		case TodoPending:
			key = "todoPending"
		case TodoInProgress:
			key = "todoRunning"
		case TodoCompleted:
			key = "todoCompleted"
		}
		loc := i18n.ResolveLocaleIn(c)
		return i18n.TextFor(loc, "todoItem", map[string]any{
			"title":  text,
			"status": i18n.TextFor(loc, key, nil),
		})
	}
	readDetail := ui.NewMemo(func() string { return readItem.Get().Detail })
	hasDetail := ui.NewMemo(func() bool { return readDetail.Get() != "" })

	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.PaddingY(rowPad),
		s.Gap(12),
		s.Align(s.Start),
	).Role(ui.RoleListItem).Label(readName).Description(readDetail.Get).Children(func() {
		status.TaskMarker(status.TaskMarkerOptions{
			StateFunc: func() status.State {
				switch readItem.Get().Status {
				case TodoPending:
					return status.StatusPending
				case TodoInProgress:
					return status.StatusRunning
				case TodoCompleted:
					return status.StatusDone
				default:
					return status.StatusUnknown
				}
			},
			ReduceMotionFunc: readReduceOpt,
		}).Style(s.MarginTop(3))

		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(3),
		).AccessHidden(true).Children(func() {
			ui.Text(readText.Get).Style(
				s.LineHeight(1.55),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					switch readItem.Get().Status {
					case TodoCompleted:
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.FontWeight(400),
							s.TextColor(tok.Text.Muted),
							s.Strikethrough(true),
						)
					case TodoInProgress:
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.FontWeight(500),
							s.TextColor(tok.Text.Primary),
							s.Strikethrough(false),
						)
					default:
						return s.Of(
							s.FontSize(tok.Typography.Body),
							s.FontWeight(400),
							s.TextColor(tok.Text.Muted),
							s.Strikethrough(false),
						)
					}
				}),
			)
			ui.Show(hasDetail, func() {
				ui.Text(readDetail.Get).Style(
					s.LineHeight(1.55),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
				)
			})
		})
	})
}
