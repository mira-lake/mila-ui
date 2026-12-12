package segmented

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SegmentOption is one exclusive choice. IDs must be nonempty and unique;
// Label is required, including for icon-only choices.
//
// Width pins this segment's horizontal width in DIPs when positive on a
// non-Block horizontal track. Overlong labels clip to a single line with an
// ellipsis and expose the full label as a tooltip so dynamic label updates
// never resize or shift neighboring segments.
//
// MenuOpen, paired with RenderMenu, embeds a borderless integrated dropdown
// chevron inside the segment without a divider line. Clicking an unselected
// segment body selects ID directly; clicking the chevron or an already-selected
// segment body toggles *MenuOpen and runs RenderMenu to populate the native
// popup menu.
type SegmentOption struct {
	ID, Label, Description string
	Icon                   *ui.SVG
	Disabled               bool
	Width                  float32
	MenuOpen               *ui.Signal[bool]
	MenuLabel              string
	RenderMenu             func(parts *ui.MenuParts)
}

func (opt SegmentOption) hasMenu() bool {
	return opt.MenuOpen != nil && opt.RenderMenu != nil
}

// Options configures a short, finite single-choice control.
// Block distributes horizontal items equally across the actual parent width.
// Vertical stacks them; IconOnly hides labels only where an Icon is available.
// OnChange observes the updated caller-owned ID after native input.
// When a reactive *Func field is set, it overrides the corresponding static field.
type Options struct {
	Label            string
	LabelFunc        func() string
	Size             theme.ControlSize
	SizeFunc         func() theme.ControlSize
	Block            bool
	BlockFunc        func() bool
	Vertical         bool
	VerticalFunc     func() bool
	Round            bool
	RoundFunc        func() bool
	IconOnly         bool
	IconOnlyFunc     func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func(id string)
}

type optionLookup struct {
	list  []SegmentOption
	byID  map[string]int
	order []string
	gen   uint64
}

func (tbl optionLookup) lookup(id string) (SegmentOption, int, bool) {
	idx, ok := tbl.byID[id]
	if !ok || idx < 0 || idx >= len(tbl.list) {
		return SegmentOption{}, -1, false
	}
	return tbl.list[idx], idx, true
}

type itemStructureKey struct {
	hasMenu  bool
	menuOpen *ui.Signal[bool]
	menuSize theme.ControlSize
}

// Segmented selects an original ID using native radio primitives. Pass a
// writable *ui.Signal[T] for interactive selection; nil, typed-nil, or
// read-only ui.Reader[T] values render safely disabled without allowing
// mutation. Unknown, removed, and disabled values are preserved; neither
// rendering nor reordering invents a replacement selection.
// Long labels wrap within items; natural-width horizontal tracks can wrap.
func Segmented[T ~string, V ui.ListValue[SegmentOption]](selected ui.Reader[T], options V, o Options) ui.Element {
	c := ui.Current()
	list := readers.ListOf[SegmentOption](options)
	readOptions := list.Getter()
	if list.Live != nil {
		readOptions = func() []SegmentOption { return slices.Clone(list.Live()) }
	}
	return mountSegmented(c, selected, readOptions, o)
}

// Share the mount across list sources while keeping the original typed
// selection for native radios. Only the option table subscribes to the list.
func mountSegmented[T ~string](c *ui.Context, selected ui.Reader[T], readOptions func() []SegmentOption, o Options) ui.Element {
	selectedSig, _ := selected.(*ui.Signal[T])
	writable := selectedSig != nil

	readSelectedID, peekSelectedID := readers.Empty, readers.Empty
	if !readers.IsNil(selected) {
		readSelectedID = func() string { return string(selected.Get()) }
		peekSelectedID = func() string { return string(selected.Peek()) }
	}

	readLabel, labelDyn, initLabel := readers.Initial(o.Label, o.LabelFunc)
	readSize, _, _ := readers.Initial(o.Size, o.SizeFunc)
	readBlock, _, _ := readers.InitialBool(o.Block, o.BlockFunc)
	readVertical, verticalDyn, initVertical := readers.InitialBool(o.Vertical, o.VerticalFunc)
	readRound, _, _ := readers.InitialBool(o.Round, o.RoundFunc)
	readIconOnly, _, _ := readers.InitialBool(o.IconOnly, o.IconOnlyFunc)
	readDisabled, disabledDyn, initDisabled := readers.InitialBool(o.Disabled, o.DisabledFunc)
	reducedReader := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	var optGen uint64
	optTable := ui.NewMemoFunc(func() optionLookup {
		list := readOptions()
		optGen++
		if len(list) == 0 {
			return optionLookup{gen: optGen}
		}

		byID := make(map[string]int, len(list))
		order := make([]string, 0, len(list))
		for i, opt := range list {
			if _, exists := byID[opt.ID]; exists {
				continue
			}
			byID[opt.ID] = i
			order = append(order, opt.ID)
		}
		return optionLookup{list: list, byID: byID, order: order, gen: optGen}
	}, func(a, b optionLookup) bool {
		return segmentOptionsEqual(a.list, b.list)
	})

	optionOrder := ui.NewMemoFunc(func() []string {
		return optTable.Get().order
	}, slices.Equal)

	group := ui.Column().
		Role(ui.RoleRadioGroup).
		DimDisabled(false)

	if labelDyn {
		group.Label(readLabel)
	} else if initLabel != "" {
		group.Label(initLabel)
	}

	// Preserve caller-owned group.Disabled(...) unless Segmented itself disables
	// the control via read-only/nil selected, DisabledFunc, or Disabled: true.
	if !writable {
		group.Disabled(true)
	} else if disabledDyn {
		group.Disabled(readDisabled)
	} else if initDisabled {
		group.Disabled(true)
	}

	dirReader := mount.WatchDirection(c, group)
	inView := group.InView(ui.InViewOptions{})

	innerRadiusFor := func(tok *theme.Tokens, sz theme.ControlSize, round bool) float32 {
		r := tok.Radius.Control
		if sz == button.Compact || sz == button.Mini {
			r = tok.Radius.Small
		}
		if round {
			r = sz.Height() / 2
		}
		return r
	}

	probe, borderOverlay := attachOverlayProbe(group, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		if !tok.Traits.StrongBorders {
			return
		}
		sz := ui.Untrack(readSize)
		round := ui.Untrack(readRound)
		outerRadius := theme.OuterRadius(innerRadiusFor(tok, sz, round), theme.SpaceMicro)
		border := p.Theme().Resolve(tok.Border.Control)
		p.Border(r, border, 1, outerRadius)
	})
	tokens := probe.Tokens()

	group.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := readSize()
		round := readRound()
		block := readBlock()
		vertical := readVertical()
		outerRadius := theme.OuterRadius(innerRadiusFor(tok, sz, round), theme.SpaceMicro)
		alignAttr := s.Attr{}
		widthAttr := s.Attr{}
		if block {
			widthAttr = s.Width(s.Fill)
		} else if !vertical {
			alignAttr = s.AlignSelf(s.Start)
		}
		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Gap(0),
			s.Padding(theme.SpaceMicro),
			s.Radius(outerRadius),
			s.Background(tok.Surface.Base),
			widthAttr,
			alignAttr,
		)
	}))

	// Repaint the passive strong-border overlay when theme or radius geometry changes.
	if borderOverlay.Valid() {
		type borderKey struct {
			tok   *theme.Tokens
			size  theme.ControlSize
			round bool
		}
		initialized := false
		readers.WatchSnapshot(func() borderKey {
			return borderKey{tok: tokens.Get(), size: readSize(), round: readRound()}
		}, func(_, _ borderKey) {
			if initialized && borderOverlay.Valid() {
				borderOverlay.Repaint()
			}
			initialized = true
		})
	}

	// Keep FocusGroup & ARIA orientation synced with Vertical.
	if verticalDyn {
		ui.Effect(func() {
			ori := ui.Horizontal
			if readVertical() {
				ori = ui.Vertical
			}
			group.FocusGroup(ori).Orientation(ori)
		})
	} else {
		ori := ui.Horizontal
		if initVertical {
			ori = ui.Vertical
		}
		group.FocusGroup(ori).Orientation(ori)
	}

	measureStyleMemo := ui.NewMemo(func() segmentedMeasureStyle {
		tok := tokens.Get()
		sz := readSize()
		padding, fontSize := segmentedItemMetrics(*tok, sz)
		family := ""
		if nt := c.Theme(); nt != nil {
			family = nt.Font
		}
		if family == "" && tok.Native != nil {
			family = tok.Native.Font
		}
		return segmentedMeasureStyle{
			font: segmentedFontKey{
				family: family,
				size:   fontSize,
				lang:   c.Locale(),
			},
			size:     sz,
			padding:  padding,
			iconSize: sz.IconSize(),
			iconOnly: readIconOnly(),
			vertical: readVertical(),
			block:    readBlock(),
		}
	})

	metricsMemo := ui.NewMemoFunc(func() segmentedMetrics {
		return computeSegmentedMetrics(c, measureStyleMemo.Get(), optTable.Get().list)
	}, func(_, _ segmentedMetrics) bool {
		return false
	})

	groupSize := group.Size()
	layoutPlanMemo := ui.NewMemoFunc(func() segmentedLayoutPlan {
		gw := groupSize.Get().Width
		availW := float32(0)
		if gw > 0 {
			availW = max(0, gw-2*theme.SpaceMicro)
		}
		opts := segmentedPlanOptions{
			size:     readSize(),
			block:    readBlock(),
			vertical: readVertical(),
			round:    readRound(),
			iconOnly: readIconOnly(),
		}
		return metricsMemo.Get().plan(availW, opts)
	}, segmentedLayoutPlanEqual)

	slots := make(map[string]ui.Element)
	radios := make(map[string]ui.Element)

	motionState := newThumbMotion(group, slots)
	motionState.probe = probe

	stillReader := ui.NewMemo(func() bool {
		return reducedReader.Get() ||
			!writable ||
			readDisabled() ||
			c.WindowHidden().Get() ||
			!c.WindowActive().Get() ||
			!inView.Get()
	})

	groupUnavailableNow := func() bool {
		return !writable || ui.Untrack(readDisabled)
	}

	// Arrow / Home / End navigation moves focus AND selects the target radio
	// in live option order, honoring RTL and skipping disabled options.
	group.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || groupUnavailableNow() {
			return false
		}
		tbl := optTable.Peek()
		n := len(tbl.list)
		if n == 0 {
			return false
		}
		at := -1
		for i, opt := range tbl.list {
			if r, ok := radios[opt.ID]; ok && r.Valid() && ui.Untrack(r.Focused) {
				at = i
				break
			}
		}
		if at < 0 {
			return false
		}
		vertical := ui.Untrack(readVertical)
		rtl := dirReader.Peek() == ui.RightToLeft

		var start, step int
		var wrapAround bool
		switch k.Key {
		case ui.KeyRight:
			if vertical {
				return false
			}
			if rtl {
				start, step, wrapAround = at-1, -1, true
			} else {
				start, step, wrapAround = at+1, 1, true
			}
		case ui.KeyLeft:
			if vertical {
				return false
			}
			if rtl {
				start, step, wrapAround = at+1, 1, true
			} else {
				start, step, wrapAround = at-1, -1, true
			}
		case ui.KeyDown:
			if !vertical {
				return false
			}
			start, step, wrapAround = at+1, 1, true
		case ui.KeyUp:
			if !vertical {
				return false
			}
			start, step, wrapAround = at-1, -1, true
		case ui.KeyHome:
			start, step, wrapAround = 0, 1, false
		case ui.KeyEnd:
			start, step, wrapAround = n-1, -1, false
		default:
			return false
		}

		for offset := 0; offset < n; offset++ {
			idx := start + offset*step
			if wrapAround {
				idx = (idx%n + n) % n
			} else if idx < 0 || idx >= n {
				break
			}
			opt := tbl.list[idx]
			if opt.Disabled {
				continue
			}
			radioEl, ok := radios[opt.ID]
			if !ok || !radioEl.Valid() {
				continue
			}
			radioEl.Focus()
			if !ui.Untrack(radioEl.Focused) {
				continue
			}
			if selectedSig.Peek() != T(opt.ID) {
				selectedSig.Set(T(opt.ID))
				if o.OnChange != nil {
					o.OnChange(opt.ID)
				}
			}
			return true
		}
		return true
	})

	thumbDimmed := ui.NewMemo(func() bool {
		if !writable || readDisabled() {
			return true
		}
		id := readSelectedID()
		if opt, _, ok := optTable.Get().lookup(id); ok && opt.Disabled {
			return true
		}
		return false
	})

	group.Children(func() {
		thumbCanvas := ui.Box().
			Style(paintutil.UnderlayStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		motionState.canvas = thumbCanvas

		thumbCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			sz := ui.Untrack(readSize)
			round := ui.Untrack(readRound)
			radius := innerRadiusFor(tok, sz, round)
			stillNow := stillReader.Peek()
			motionState.paintThumb(p, r, tok, peekSelectedID(), radius, stillNow, thumbDimmed.Peek())
		})

		choices := ui.Row()
		choices.Style(s.Dynamic(func() s.Attr {
			vertical := readVertical()
			plan := layoutPlanMemo.Get()
			dirAttr := s.Direction(s.Horizontal)
			wrapAttr := s.Wrap(plan.wrap)
			if vertical {
				dirAttr = s.Direction(s.Vertical)
				wrapAttr = s.Wrap(false)
			}
			return s.Of(
				dirAttr,
				wrapAttr,
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Gap(segmentedTrackGap),
				s.Align(s.Stretch),
			)
		}))

		choices.Children(func() {
			ui.For(optionOrder, func(id string) string { return id }, func(id string) {
				mount.Keyed(func() itemStructureKey {
					opt, _, ok := optTable.Get().lookup(id)
					if !ok {
						return itemStructureKey{}
					}
					if !opt.hasMenu() {
						return itemStructureKey{}
					}
					return itemStructureKey{hasMenu: true, menuOpen: opt.MenuOpen, menuSize: readSize()}
				}, func(sk itemStructureKey) {
					readOpt := func() SegmentOption {
						opt, _, _ := optTable.Get().lookup(id)
						return opt
					}
					readMinWidth := func() float32 {
						_, idx, ok := optTable.Get().lookup(id)
						if !ok {
							return 0
						}
						plan := layoutPlanMemo.Get()
						if idx >= 0 && idx < len(plan.minWidths) {
							return plan.minWidths[idx]
						}
						return 0
					}

					if sk.hasMenu {
						peekOpt := func() SegmentOption {
							opt, _, _ := optTable.Peek().lookup(id)
							return opt
						}
						slotEl, radioEl := renderSegmentedMenuOption(
							c,
							id,
							selected,
							selectedSig,
							writable,
							readSelectedID,
							readOpt,
							peekOpt,
							sk.menuOpen,
							readMinWidth,
							readSize,
							readBlock,
							readVertical,
							readRound,
							readIconOnly,
							readDisabled,
							measureStyleMemo,
							tokens,
							probe,
							innerRadiusFor,
							o.OnChange,
						)
						slots[id] = slotEl
						radios[id] = radioEl
						ui.OnCleanup(func() {
							if slots[id] == slotEl {
								delete(slots, id)
							}
							if radios[id] == radioEl {
								delete(radios, id)
							}
						})
						return
					}

					itemEl := renderSegmentedPlainOption(
						id,
						selected,
						selectedSig,
						writable,
						readSelectedID,
						readOpt,
						readMinWidth,
						readSize,
						readBlock,
						readVertical,
						readRound,
						readIconOnly,
						readDisabled,
						measureStyleMemo,
						tokens,
						probe,
						innerRadiusFor,
						o.OnChange,
					)
					slots[id] = itemEl
					radios[id] = itemEl
					ui.OnCleanup(func() {
						if slots[id] == itemEl {
							delete(slots, id)
						}
						if radios[id] == itemEl {
							delete(radios, id)
						}
					})
				})
			})
		})
	})

	// Drive pure-paint thumb repaints ONLY while springs advance.
	type animPose struct {
		x, y, w, h float32
		settled    bool
	}
	animInit := false
	readers.WatchSnapshot(func() animPose {
		return animPose{
			x:       motionState.animX.Get(),
			y:       motionState.animY.Get(),
			w:       motionState.animW.Get(),
			h:       motionState.animH.Get(),
			settled: motionState.animX.Settled() && motionState.animY.Settled() && motionState.animW.Settled() && motionState.animH.Settled(),
		}
	}, func(cur, _ animPose) {
		if !animInit {
			animInit = true
			return
		}
		if motionState.suppressTick {
			return
		}
		if cur.settled {
			motionState.animating = false
		}
		if motionState.canvas.Valid() {
			motionState.canvas.Repaint()
		}
	})

	// Coordinate selection changes, mid-flight still interrupts, option table
	// changes, and appearance changes without causing extra layout/measure frames.
	type thumbWatchKey struct {
		selID  string
		still  bool
		tok    *theme.Tokens
		size   theme.ControlSize
		round  bool
		dim    bool
		optGen uint64
	}
	watchInit := false
	readers.WatchSnapshot(func() thumbWatchKey {
		return thumbWatchKey{
			selID:  readSelectedID(),
			still:  stillReader.Get(),
			tok:    tokens.Get(),
			size:   readSize(),
			round:  readRound(),
			dim:    thumbDimmed.Get(),
			optGen: optTable.Get().gen,
		}
	}, func(cur, prev thumbWatchKey) {
		if !watchInit {
			watchInit = true
			motionState.lastID = cur.selID
			return
		}
		effectiveStill := cur.still || probe.DisabledPeek()
		target, hasTarget := motionState.targetRect(cur.selID)

		if effectiveStill {
			if motionState.animating {
				if hasTarget {
					motionState.snapValues(target)
				} else {
					motionState.stopNow()
				}
				if inView.Peek() && !c.WindowHidden().Peek() {
					if motionState.canvas.Valid() {
						motionState.canvas.Repaint()
					}
				} else {
					motionState.pendingPaint = true
				}
			} else if cur.selID != motionState.lastID || cur.tok != prev.tok || cur.size != prev.size || cur.round != prev.round || cur.dim != prev.dim || cur.optGen != prev.optGen {
				if hasTarget {
					motionState.lastRect = target
				}
				motionState.animsSynced = false
				if inView.Peek() && !c.WindowHidden().Peek() {
					if motionState.canvas.Valid() {
						motionState.canvas.Repaint()
					}
				} else {
					motionState.pendingPaint = true
				}
			}
			motionState.lastID = cur.selID
			return
		}

		// Flush deferred resting repaint when returning from hidden/offscreen state.
		if motionState.pendingPaint {
			motionState.pendingPaint = false
			if hasTarget {
				motionState.lastRect = target
			}
			motionState.animsSynced = false
			if motionState.canvas.Valid() {
				motionState.canvas.Repaint()
			}
		}

		// Selection changed while foreground & active: slide from current pose!
		if cur.selID != motionState.lastID {
			motionState.lastID = cur.selID
			if !hasTarget {
				motionState.stopNow()
				motionState.hasPos = false
				motionState.animsSynced = false
				if motionState.canvas.Valid() {
					motionState.canvas.Repaint()
				}
				return
			}
			if !motionState.hasPos {
				motionState.hasPos = true
				motionState.lastRect = target
				motionState.animsSynced = false
				if motionState.canvas.Valid() {
					motionState.canvas.Repaint()
				}
				return
			}
			motionState.animateTo(motionState.lastRect, target)
			if motionState.canvas.Valid() {
				motionState.canvas.Repaint()
			}
			return
		}

		// Visual-only property or option order changed: repaint thumb so paintThumb
		// realigns (or snaps any in-flight glide whose target moved).
		if cur.tok != prev.tok || cur.size != prev.size || cur.round != prev.round || cur.dim != prev.dim || cur.optGen != prev.optGen {
			if motionState.canvas.Valid() {
				motionState.canvas.Repaint()
			}
		}
	})

	return group
}

func renderSegmentedPlainOption[T ~string](
	id string,
	selected ui.Reader[T],
	selectedSig *ui.Signal[T],
	writable bool,
	readSelectedID func() string,
	readOpt func() SegmentOption,
	readMinWidth func() float32,
	readSize func() theme.ControlSize,
	readBlock func() bool,
	readVertical func() bool,
	readRound func() bool,
	readIconOnly func() bool,
	readDisabled func() bool,
	measureStyle *ui.Memo[segmentedMeasureStyle],
	tokens ui.Reader[*theme.Tokens],
	groupProbe *hostProbe,
	innerRadiusFor func(*theme.Tokens, theme.ControlSize, bool) float32,
	onChange func(string),
) ui.Element {
	var guard *mount.ReleaseGuard
	unavailable := readers.Func[bool](func() bool {
		if !writable || readDisabled() || readOpt().Disabled {
			return true
		}
		if guard != nil && guard.ConsumeBlocked() {
			return true
		}
		return false
	})

	item := choiceinput.Radio(selected, T(id), unavailable)
	guard = mount.GuardRelease(item, func() bool {
		return !writable || ui.Untrack(readDisabled) || ui.Untrack(readOpt).Disabled || groupProbe.DisabledPeek()
	})

	item.Disabled(func() bool {
		return !writable || readDisabled() || readOpt().Disabled
	}).DimDisabled(false)

	item.Label(func() string { return readOpt().Label })
	item.Description(func() string { return readOpt().Description })
	item.Tooltip(func() string {
		opt := readOpt()
		if readIconOnly() || segmentedPinnedWidth(opt, readVertical(), readBlock()) > 0 {
			return opt.Label
		}
		return ""
	})

	if writable && onChange != nil {
		item.OnChange(func() {
			onChange(string(selectedSig.Peek()))
		})
	}

	ui.Effect(func() {
		tok := tokens.Get()
		tok.ConfigureFocusRing(item, false).FocusRingOffset(-3)
	})

	// Passive OLED hover/press underline overlay (only draws when StrokeElevation is active).
	var hovered, pressed bool
	if underlineCanvas, ok := paintutil.PassiveCanvas(item, passiveOverlayStyle); ok {
		underlineCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			if !tok.Traits.StrokeElevation || p.Disabled() || (!hovered && !pressed) {
				return
			}
			underline := p.Theme().Resolve(tok.Border.Strong)
			p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underline, 0)
		})
		item.OnPointer(func(ev ui.PointerEvent) {
			tok := tokens.Peek()
			if !tok.Traits.StrokeElevation {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					pressed = true
					underlineCanvas.Repaint()
				}
			case ui.PointerRelease, ui.PointerCancel:
				if pressed {
					pressed = false
					underlineCanvas.Repaint()
				}
			}
		})
		item.OnHover(func(in bool) {
			hovered = in
			if tokens.Peek().Traits.StrokeElevation {
				underlineCanvas.Repaint()
			}
		})
	}

	item.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		opt := readOpt()
		sz := readSize()
		block := readBlock()
		vertical := readVertical()
		round := readRound()
		iconOnly := readIconOnly()
		st := measureStyle.Get()
		minW := readMinWidth()
		pinnedW := segmentedPinnedWidth(opt, vertical, block)
		innerRadius := innerRadiusFor(tok, sz, round)
		padY := segmentedItemPadY(sz)
		isSelected := readSelectedID() == id
		optDisabled := !writable || readDisabled() || opt.Disabled

		geom := segmentedSlotStyle(sz, st, innerRadius, minW, pinnedW, block, vertical)
		padAttr := s.Padding(padY, st.padding)
		if iconOnly {
			padAttr = s.Padding(padY)
		}

		textCol := tok.Text.Muted
		if isSelected {
			textCol = tok.Text.Primary
		}

		var hoverAttr, pressAttr, cursorAttr s.Attr
		if !optDisabled {
			cursorAttr = s.Cursor(s.CursorPointer)
			if tok.Traits.StrokeElevation {
				hoverAttr = s.Hover(s.TextColor(tok.Text.Primary))
				pressAttr = s.Pressed(s.TextColor(tok.Text.Primary))
			} else {
				if !isSelected {
					hoverAttr = s.Hover(s.Background(tok.Surface.Hover))
				}
				pressAttr = s.Pressed(s.Background(tok.Surface.Pressed), s.TextColor(tok.Text.Primary))
			}
		}

		return s.Of(
			geom,
			padAttr,
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Transparent),
			s.TextColor(textCol),
			s.Checked(s.Background(s.Transparent), s.TextColor(textCol)),
			cursorAttr,
			hoverAttr,
			pressAttr,
			s.Disabled(s.Background(s.Transparent), s.TextColor(textCol)),
		)
	}))

	item.Children(func() {
		segmentedContent(readOpt, readIconOnly, readVertical, readBlock, measureStyle)
	})

	return item
}

func renderSegmentedMenuOption[T ~string](
	c *ui.Context,
	id string,
	selected ui.Reader[T],
	selectedSig *ui.Signal[T],
	writable bool,
	readSelectedID func() string,
	readOpt func() SegmentOption,
	peekOpt func() SegmentOption,
	menuOpen *ui.Signal[bool],
	readMinWidth func() float32,
	readSize func() theme.ControlSize,
	readBlock func() bool,
	readVertical func() bool,
	readRound func() bool,
	readIconOnly func() bool,
	readDisabled func() bool,
	measureStyle *ui.Memo[segmentedMeasureStyle],
	tokens ui.Reader[*theme.Tokens],
	groupProbe *hostProbe,
	innerRadiusFor func(*theme.Tokens, theme.ControlSize, bool) float32,
	onChange func(string),
) (slot ui.Element, radio ui.Element) {
	optDisabledReader := ui.NewMemo(func() bool {
		return !writable || readDisabled() || readOpt().Disabled
	})

	// Close menu when option becomes disabled or window hides.
	ui.Watch(func() [3]bool {
		return [3]bool{menuOpen.Get(), optDisabledReader.Get(), c.WindowHidden().Get()}
	}, func(cur, _ [3]bool) {
		if cur[0] && (cur[1] || cur[2]) {
			menuOpen.Set(false)
		}
	})

	// Track whether the menu was open before PointerPress so clicking the
	// already-selected radio body while the menu is open lets outside-press
	// dismiss it without immediately reopening on PointerRelease/OnClick.
	alive := true
	ui.OnCleanup(func() { alive = false })
	wasMenuOpen := menuOpen.Peek()
	justClosed := false
	ui.Watch(menuOpen.Get, func(cur, prev bool) {
		wasMenuOpen = cur
		if prev && !cur {
			justClosed = true
			c.Post(func() {
				if alive {
					justClosed = false
				}
			})
		}
	})

	slot = ui.Row().
		Disabled(optDisabledReader).
		DimDisabled(false)

	var guard *mount.ReleaseGuard
	var suppressNextRadioOpen bool

	slot.Children(func() {
		unavailable := readers.Func[bool](func() bool {
			if !writable || optDisabledReader.Get() {
				return true
			}
			if guard != nil && guard.ConsumeBlocked() {
				return true
			}
			return false
		})

		radio = choiceinput.Radio(selected, T(id), unavailable)
		guard = mount.GuardRelease(radio, func() bool {
			return !writable || optDisabledReader.Peek() || groupProbe.DisabledPeek()
		})

		radio.Disabled(optDisabledReader).DimDisabled(false)
		radio.Label(func() string { return readOpt().Label })
		radio.Description(func() string { return readOpt().Description })
		radio.Tooltip(func() string {
			opt := readOpt()
			if readIconOnly() || segmentedPinnedWidth(opt, readVertical(), readBlock()) > 0 {
				return opt.Label
			}
			return ""
		})

		radio.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 && (menuOpen.Peek() || wasMenuOpen || justClosed) {
					suppressNextRadioOpen = true
				}
			case ui.PointerRelease:
				if ev.Button == 0 && suppressNextRadioOpen {
					r := radio.LayoutBounds()
					inBounds := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
					if !inBounds {
						suppressNextRadioOpen = false
						return
					}
					c.Post(func() {
						if alive {
							suppressNextRadioOpen = false
						}
					})
				}
			case ui.PointerCancel:
				suppressNextRadioOpen = false
			}
		})
		radio.OnKey(func(ui.KeyEvent) bool {
			suppressNextRadioOpen = false
			return false
		})

		if writable {
			if onChange != nil {
				radio.OnChange(func() {
					onChange(string(selectedSig.Peek()))
				})
			}
			radio.OnClick(func() {
				if unavailable.Peek() {
					suppressNextRadioOpen = false
					return
				}
				if suppressNextRadioOpen {
					suppressNextRadioOpen = false
					return
				}
				if selectedSig.Peek() == T(id) {
					if !c.WindowHidden().Peek() && !menuOpen.Peek() {
						menuOpen.Set(true)
					}
					return
				}
				selectedSig.Set(T(id))
				radio.SetChanged()
			})
		}

		ui.Effect(func() {
			tok := tokens.Get()
			tok.ConfigureFocusRing(radio, false).FocusRingOffset(-3)
		})

		radio.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := readSize()
			round := readRound()
			iconOnly := readIconOnly()
			st := measureStyle.Get()
			padY := segmentedItemPadY(sz)
			leadPad := segmentedMenuLeadPad(iconOnly, st.padding, padY)
			innerRadius := innerRadiusFor(tok, sz, round)
			optDis := optDisabledReader.Get()
			isSelected := readSelectedID() == id
			openNow := menuOpen.Get()
			ink := tok.Text.Muted
			if isSelected || (!optDis && openNow) {
				ink = tok.Text.Primary
			}
			var cursorAttr, pressAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
				if tok.Traits.StrokeElevation {
					pressAttr = s.Pressed(s.TextColor(tok.Text.Primary))
				} else {
					pressAttr = s.Pressed(s.TextColor(tok.Text.Primary))
				}
			}
			return s.Of(
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(sz.Height()),
				s.Padding(padY, 0),
				s.PaddingStart(leadPad),
				s.PaddingEnd(segmentedMenuContentGap),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(innerRadius),
				s.Font(st.font.family),
				s.FontSize(st.font.size),
				s.FontWeight(segmentedFontWeight),
				s.Background(s.Transparent),
				s.TextColor(ink),
				s.Checked(s.Background(s.Transparent), s.TextColor(ink)),
				cursorAttr,
				pressAttr,
				s.Disabled(s.Background(s.Transparent), s.TextColor(ink)),
			)
		}))

		radio.Children(func() {
			segmentedContent(readOpt, readIconOnly, readVertical, readBlock, measureStyle)
		})

		menuLabelFn := func() string {
			opt := readOpt()
			if opt.MenuLabel != "" {
				return opt.MenuLabel
			}
			return opt.Label
		}
		parts := button.MenuButton(menuOpen, menuLabelFn, button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         ui.Untrack(readSize),
				IconOnly:     true,
				DisabledFunc: optDisabledReader.Get,
				ReduceMotion: true,
			},
			Icon: icons.ChevronDown(),
		})
		parts.Trigger.DimDisabled(false)

		ui.Effect(func() {
			tok := tokens.Get()
			tok.ConfigureFocusRing(parts.Trigger, false).FocusRingOffset(-3)
		})

		parts.Trigger.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := readSize()
			round := readRound()
			st := measureStyle.Get()
			innerRadius := innerRadiusFor(tok, sz, round)
			trigW := segmentedMenuTriggerWidth(sz)
			trigPadEnd := max(float32(2), st.padding-2)
			optDis := optDisabledReader.Get()
			isSelected := readSelectedID() == id
			openNow := menuOpen.Get()
			ink := tok.Text.Muted
			if isSelected || (!optDis && openNow) {
				ink = tok.Text.Primary
			}
			var cursorAttr s.Attr
			if !optDis {
				cursorAttr = s.Cursor(s.CursorPointer)
			}
			return s.Of(
				s.Width(trigW),
				s.Height(sz.Height()),
				s.MinWidth(0),
				s.MinHeight(0),
				s.NoShrink(true),
				s.Padding(0, 0),
				s.PaddingEnd(trigPadEnd),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.BorderColor(s.Transparent),
				s.Radius(innerRadius),
				s.TextColor(ink),
				cursorAttr,
				s.Hover(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Pressed(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(tok.Text.Primary)),
				s.FocusVisible(s.Background(s.Transparent), s.BorderColor(s.Transparent)),
				s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.TextColor(ink)),
			)
		}))

		var menuGen uint64
		menuRev := ui.NewMemo(func() uint64 {
			_ = readOpt()
			menuGen++
			return menuGen
		})
		ui.Watch(menuRev.Get, func(_, _ uint64) {
			if renderMenu := peekOpt().RenderMenu; renderMenu != nil {
				renderMenu(parts)
			}
		})
	})

	// Passive OLED hover/press underline on the unified capsule slot.
	var slotHovered bool
	if underlineCanvas, ok := paintutil.PassiveCanvas(slot, passiveOverlayStyle); ok {
		underlineCanvas.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			if !tok.Traits.StrokeElevation || p.Disabled() || !slotHovered {
				return
			}
			underline := p.Theme().Resolve(tok.Border.Strong)
			p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - 3, W: max(0, r.W-16), H: 1}, underline, 0)
		})
		slot.OnHover(func(in bool) {
			slotHovered = in
			if tokens.Peek().Traits.StrokeElevation {
				underlineCanvas.Repaint()
			}
		})
	}

	slot.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		opt := readOpt()
		sz := readSize()
		block := readBlock()
		vertical := readVertical()
		round := readRound()
		st := measureStyle.Get()
		minW := readMinWidth()
		pinnedW := segmentedPinnedWidth(opt, vertical, block)
		innerRadius := innerRadiusFor(tok, sz, round)
		isSelected := readSelectedID() == id
		optDis := optDisabledReader.Get()

		geom := segmentedSlotStyle(sz, st, innerRadius, minW, pinnedW, block, vertical)
		var hoverAttr, pressAttr s.Attr
		if !optDis && !tok.Traits.StrokeElevation {
			if !isSelected {
				hoverAttr = s.Hover(s.Background(tok.Surface.Hover))
			}
			pressAttr = s.Pressed(s.Background(tok.Surface.Pressed))
		}
		return s.Of(
			geom,
			s.Align(s.Stretch),
			s.Gap(0),
			s.Background(s.Transparent),
			hoverAttr,
			pressAttr,
		)
	}))

	return slot, radio
}

func segmentedSlotStyle(
	sz theme.ControlSize,
	st segmentedMeasureStyle,
	radius, minWidth, pinnedWidth float32,
	block, vertical bool,
) s.Attr {
	var widthAttr s.Attr
	if pinnedWidth > 0 {
		widthAttr = s.Of(s.Width(pinnedWidth), s.MinWidth(0))
	} else {
		widthAttr = s.MinWidth(minWidth)
	}
	var flexAttr s.Attr
	if block && !vertical {
		flexAttr = s.Of(s.Basis(s.Px(0)), s.Grow(1), s.Shrink(1))
	} else {
		flexAttr = s.NoShrink(true)
	}
	return s.Of(
		s.MaxWidth(s.Percent(100)),
		s.MinHeight(sz.Height()),
		s.Radius(radius),
		s.Font(st.font.family),
		s.FontSize(st.font.size),
		s.FontWeight(segmentedFontWeight),
		widthAttr,
		flexAttr,
	)
}

func segmentedContent(
	readOpt func() SegmentOption,
	readIconOnly func() bool,
	readVertical func() bool,
	readBlock func() bool,
	measureStyle *ui.Memo[segmentedMeasureStyle],
) {
	iconMemo := ui.NewMemo(func() *ui.SVG { return readOpt().Icon })
	showTextMemo := ui.NewMemo(func() bool {
		return !readIconOnly() || iconMemo.Get() == nil
	})
	ui.Row().
		AccessHidden(true).
		Style(s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Gap(theme.SpaceInline),
			s.Align(s.Center),
			s.Justify(s.Center),
		)).
		Children(func() {
			ui.DynamicOn(iconMemo.Get, func(svg *ui.SVG) {
				if svg == nil {
					return
				}
				ui.Icon(svg).Style(s.Dynamic(func() s.Attr {
					sz := measureStyle.Get().iconSize
					return s.Of(s.Size(s.Px(sz), s.Px(sz)), s.NoShrink(true))
				}))
			})
			ui.Show(showTextMemo, func() {
				ui.Text(func() string { return readOpt().Label }).Style(s.Dynamic(func() s.Attr {
					st := measureStyle.Get()
					opt := readOpt()
					clip := segmentedPinnedWidth(opt, readVertical(), readBlock()) > 0
					var clipAttr s.Attr
					if clip {
						clipAttr = s.Of(s.SingleLine(true), s.Ellipsis("…"))
					}
					return s.Of(
						s.Font(st.font.family),
						s.FontSize(st.font.size),
						s.FontWeight(segmentedFontWeight),
						s.MinWidth(0),
						s.Shrink(1),
						s.TextAlign(s.Center),
						clipAttr,
					)
				}))
			})
		})
}
