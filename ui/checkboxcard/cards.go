package checkboxcard

import (
	"math"
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes one independent choice. IDs must be nonempty and unique
// among siblings. Labels may repeat. Checked points to the host's persistent
// reactive value (*ui.Signal[bool] for user edits, or a read-only ui.Reader[bool]
// rendered as a live-synced disabled, non-tabbable choice); nil displays an
// unchecked, unavailable choice. DisabledReason also disables the option and
// remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Checked                      ui.Reader[bool]
	Disabled                     bool
	DisabledReason               string
}

// Layout controls arrangement without changing checkbox semantics.
type Layout uint8

const (
	// Grid wraps flexible cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width cards with metadata after their text.
	List
)

// Options configures a named group of independent checkbox cards.
// MinCardWidth defaults to 160 DIPs; narrow parents shrink to one column.
// OnChange receives the original item ID and updated value once per native edit.
// Rendering, external value updates, and changes to availability do not emit it.
type Options struct {
	Label            string
	LabelFunc        func() string
	Layout           Layout
	MinCardWidth     float32
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	OnChange         func(id string, checked bool)
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func listSource[V ui.ListValue[Option]](v V) (read func() []Option, dynamic bool, initial []Option) {
	switch x := any(v).(type) {
	case []Option:
		cp := slices.Clone(x)
		return func() []Option { return cp }, false, cp
	case func() []Option:
		if x == nil {
			return func() []Option { return nil }, false, nil
		}
		return x, true, ui.Untrack(x)
	case *ui.Signal[[]Option]:
		if x == nil {
			return func() []Option { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Memo[[]Option]:
		if x == nil {
			return func() []Option { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	case *ui.Async[[]Option]:
		if x == nil {
			return func() []Option { return nil }, false, nil
		}
		return x.Get, true, x.Peek()
	default:
		return func() []Option { return nil }, false, nil
	}
}

func isWritableBoolReader(r ui.Reader[bool]) bool {
	sig, ok := r.(*ui.Signal[bool])
	return ok && sig != nil
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(local)
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	return tok
}

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (b boolReaderFunc) Get() bool { return b.get() }

// Peek reads the boolean value without subscribing.
func (b boolReaderFunc) Peek() bool { return b.peek() }

type checkStateReaderFunc struct {
	get  func() ui.CheckState
	peek func() ui.CheckState
}

// Get reads the check state and tracks dependencies.
func (r checkStateReaderFunc) Get() ui.CheckState { return r.get() }

// Peek reads the check state without subscribing.
func (r checkStateReaderFunc) Peek() ui.CheckState { return r.peek() }

type cardTitleKey struct {
	id    string
	label string
	icon  *ui.SVG
}

var cardFaceAnim = ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}

// CheckboxCards edits zero or more caller-owned values through native checkbox
// controls. Retain each item's original ID and bool signal storage across
// reorder, translation, and availability changes. Rendering never initializes,
// clears, or normalizes host values. Every enabled card is a Tab stop; Space
// or a click anywhere on the card toggles only that card. Observe
// Options.OnChange instead of the returned layout element's Changed notice.
func CheckboxCards[V ui.ListValue[Option]](options V, o Options) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	hidden := c.WindowHidden()
	active := c.WindowActive()

	minWidth := o.MinCardWidth
	if !(minWidth > 0) || math.IsInf(float64(minWidth), 1) {
		minWidth = 160
	}

	readOpts, optsDyn, initOpts := listSource(options)

	readGroupDisabled := func() bool {
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return o.Disabled
	}
	peekGroupDisabled := func() bool {
		if o.DisabledFunc != nil {
			return ui.Untrack(o.DisabledFunc)
		}
		return o.Disabled
	}

	alive := true
	ui.OnCleanup(func() { alive = false })

	overrideTheme := ui.NewSignal[*ui.Theme](nil).OwnedWrite()
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		return baseTokens.Get()
	})
	ancestorDisabled := ui.NewSignal(false).OwnedWrite()
	groupEffDisabled := ui.NewMemo(func() bool {
		return readGroupDisabled() || ancestorDisabled.Get()
	})

	var optIndexMemo *ui.Memo[map[string]Option]
	if optsDyn {
		optIndexMemo = ui.NewMemoFunc(func() map[string]Option {
			list := readOpts()
			idx := make(map[string]Option, len(list))
			for _, opt := range list {
				if _, exists := idx[opt.ID]; !exists {
					idx[opt.ID] = opt
				}
			}
			return idx
		}, func(_, _ map[string]Option) bool { return false })
	}

	renderCard := func(id string, staticOpt Option, dynamic bool) {
		initOpt := staticOpt
		if dynamic {
			initOpt = ui.Untrack(func() Option {
				if opt, ok := optIndexMemo.Get()[id]; ok {
					return opt
				}
				return Option{ID: id}
			})
		}

		readOpt := func() Option {
			if dynamic {
				if opt, ok := optIndexMemo.Get()[id]; ok {
					return opt
				}
				return Option{ID: id}
			}
			return staticOpt
		}
		peekOpt := func() Option {
			if dynamic {
				if opt, ok := optIndexMemo.Peek()[id]; ok {
					return opt
				}
				return Option{ID: id}
			}
			return staticOpt
		}

		checkedBinding := initOpt.Checked
		nilChecked := isNilReader(checkedBinding)
		writableSig, isWritable := checkedBinding.(*ui.Signal[bool])
		isWritable = isWritable && writableSig != nil

		readChecked := func() bool {
			r := checkedBinding
			if dynamic {
				r = readOpt().Checked
			}
			if isNilReader(r) {
				return false
			}
			return r.Get()
		}
		peekChecked := func() bool {
			r := checkedBinding
			if dynamic {
				r = peekOpt().Checked
			}
			if isNilReader(r) {
				return false
			}
			return r.Peek()
		}

		var (
			pointerPressed bool
			pressedFocused bool
			releaseBlocked bool
			card           ui.Element
		)

		hovered := ui.NewSignal(false).OwnedWrite()
		pressed := ui.NewSignal(false).OwnedWrite()

		isUnavailable := func() bool {
			opt := readOpt()
			return readGroupDisabled() || opt.Disabled || opt.DisabledReason != "" || !isWritableBoolReader(opt.Checked)
		}
		peekUnavailable := func() bool {
			if releaseBlocked {
				releaseBlocked = false
				return true
			}
			opt := peekOpt()
			if peekGroupDisabled() || opt.Disabled || opt.DisabledReason != "" || !isWritableBoolReader(opt.Checked) {
				return true
			}
			if ui.Untrack(card.Focused) {
				return false
			}
			return ancestorDisabled.Peek()
		}

		unavailableReader := boolReaderFunc{get: isUnavailable, peek: peekUnavailable}
		cardEffDisabled := ui.NewMemo(func() bool {
			return isUnavailable() || groupEffDisabled.Get()
		})

		if nilChecked {
			card = choiceinput.Checkbox(nil, unavailableReader)
		} else {
			card = choiceinput.Checkbox(checkedBinding, unavailableReader)
		}

		card.OnKey(func(ui.KeyEvent) bool {
			releaseBlocked = false
			return false
		})
		card.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					pointerPressed = true
					pressedFocused = ui.Untrack(card.Focused)
					releaseBlocked = false
					pressed.Set(true)
				}
			case ui.PointerRelease:
				if ev.Button == 0 {
					blocked := pointerPressed && (ancestorDisabled.Peek() || (pressedFocused && !ui.Untrack(card.Focused)))
					pointerPressed = false
					pressedFocused = false
					pressed.Set(false)
					if blocked {
						b := card.Bounds()
						inBounds := b.W <= 0 || b.H <= 0 || (ev.X >= 0 && ev.Y >= 0 && ev.X <= b.W && ev.Y <= b.H)
						if inBounds {
							releaseBlocked = true
							c.Post(func() { releaseBlocked = false })
						}
					}
				}
			case ui.PointerCancel:
				pointerPressed = false
				pressedFocused = false
				releaseBlocked = false
				pressed.Set(false)
			}
		})

		if dynamic {
			card.Label(func() string { return readOpt().Label }).
				Description(func() string {
					opt := readOpt()
					return strings.Join(details(opt.Description, opt.Meta, opt.DisabledReason), "; ")
				}).
				Disabled(isUnavailable).
				IgnoreInput(isUnavailable)
			if !isWritable {
				card.TabStop(false)
			}
		} else {
			card.Label(staticOpt.Label).
				Description(strings.Join(details(staticOpt.Description, staticOpt.Meta, staticOpt.DisabledReason), "; "))
			groupStaticDis := o.DisabledFunc == nil && o.Disabled
			cardAlwaysDis := !isWritable || groupStaticDis || staticOpt.Disabled || staticOpt.DisabledReason != ""
			if cardAlwaysDis {
				card.Disabled(true).IgnoreInput(true)
				if !isWritable {
					card.TabStop(false)
				}
			} else if o.DisabledFunc != nil {
				card.Disabled(isUnavailable).IgnoreInput(isUnavailable)
			}
		}
		card.DimDisabled(false)

		inView := card.InView(ui.InViewOptions{})
		initProgress := float32(0)
		if ui.Untrack(readChecked) {
			initProgress = 1
		}
		progressAnim := ui.NewAnimated(initProgress, cardFaceAnim)

		type cardMotionEnv struct {
			checked  bool
			disabled bool
			reduced  bool
			hidden   bool
			active   bool
			inView   bool
		}
		motionInit := false
		ui.Watch(func() cardMotionEnv {
			return cardMotionEnv{
				checked:  readChecked(),
				disabled: cardEffDisabled.Get(),
				reduced:  reduced.Get(),
				hidden:   hidden.Get(),
				active:   active.Get(),
				inView:   inView.Get(),
			}
		}, func(next, _ cardMotionEnv) {
			target := float32(0)
			if next.checked {
				target = 1
			}
			snap := next.reduced || next.disabled || next.hidden || !next.active || !next.inView
			if !motionInit {
				motionInit = true
				snapAnimated(progressAnim, target)
				return
			}
			if snap {
				snapAnimated(progressAnim, target)
				return
			}
			if progressAnim.Target() != target || progressAnim.Peek() != target {
				progressAnim.Animate(target, cardFaceAnim)
			}
		})

		cardAttrs := []s.Attr{
			s.Direction(s.Vertical),
			s.Align(s.Stretch),
			s.Justify(s.Start),
			s.Gap(theme.SpaceControl),
			s.Padding(16),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.BorderWidth(1),
		}
		if o.Layout == List {
			cardAttrs = append(cardAttrs, s.Width(s.Fill), s.NoShrink(false), s.Shrink(1))
		} else {
			cardAttrs = append(cardAttrs, s.Basis(minWidth), s.Grow(1), s.NoShrink(false), s.Shrink(1))
		}
		cardAttrs = append(cardAttrs, s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			p := progressAnim.Get()
			return s.Of(
				s.Radius(tok.Radius.Card),
				s.Background(tok.Surface.Canvas.Mix(tok.Selection.Surface, p)),
				s.BorderColor(tok.Border.Control.Mix(tok.Selection.Border, p)),
				s.TextColor(tok.Text.Primary),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(tok.Surface.Hover.Mix(tok.Selection.SurfaceHover, p))),
				s.Pressed(s.Background(tok.Surface.Pressed.Mix(tok.Selection.SurfacePressed, p))),
				s.Disabled(
					s.Background(tok.Disabled.Surface),
					s.BorderColor(tok.Disabled.Border),
					// Keep disabled titles above supporting text and metadata while
					// remaining clearly quieter than enabled cards across all appearances.
					s.TextColor(tok.Text.Muted),
					s.Cursor(s.CursorDefault),
				),
			)
		}))
		card.Style(cardAttrs...)

		ui.Effect(func() {
			tok := tokens.Get()
			_ = c.Theme()
			if alive && card.Valid() {
				tok.ConfigureFocusRing(card, false)
			}
		})

		if o.OnChange != nil && isWritable {
			onChange := o.OnChange
			card.OnChange(func() {
				onChange(id, peekChecked())
			})
		}

		stateReader := checkStateReaderFunc{
			get: func() ui.CheckState {
				if readChecked() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
			peek: func() ui.CheckState {
				if peekChecked() {
					return ui.CheckOn
				}
				return ui.CheckOff
			},
		}

		card.Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinWidth(0),
				s.Gap(theme.SpaceControl),
				s.Align(s.Stretch),
			).AccessHidden(true).Children(func() {
				// The mark is decoration inside the one native input. It
				// never becomes a second checkbox or another click target.
				choiceface.CheckboxBox(card, choiceface.CheckboxBoxOptions{
					Size:               18,
					RadiusFunc:         func() float32 { return tokens.Get().Radius.Small },
					StateReader:        stateReader,
					PressedReader:      pressed,
					HoveredReader:      hovered,
					DisabledReader:     cardEffDisabled,
					ReduceMotionReader: reduced,
					Colors: func(dis bool) choiceface.CheckboxColors {
						tok := tokens.Get()
						boxFill, boxInk := tok.CheckFill()
						uncheckedFill := tok.Surface.Canvas
						checkedFill := boxFill
						uncheckedEdge, checkedEdge := tok.Border.Control, tok.Selection.Border
						hoverEdge := tok.Border.Strong
						pressGlow, uncheckedPressGlow := s.Transparent, s.Transparent
						if dis {
							uncheckedFill = tok.Disabled.Surface
							checkedFill = tok.Disabled.Icon
							boxInk = tok.Surface.Canvas
							uncheckedEdge = tok.Disabled.Border
							checkedEdge = tok.Disabled.Border
							hoverEdge = tok.Disabled.Border
						} else if !tok.Traits.SuppressShadows {
							pressGlow = checkedFill
							uncheckedPressGlow = tok.Border.Strong
						}
						return choiceface.CheckboxColors{
							UncheckedFill:      uncheckedFill,
							UncheckedBorder:    uncheckedEdge,
							HoverBorder:        hoverEdge,
							CheckedFill:        checkedFill,
							CheckedBorder:      checkedEdge,
							MarkInk:            boxInk,
							PressGlow:          pressGlow,
							UncheckedPressGlow: uncheckedPressGlow,
						}
					},
				}).Style(s.MarginTop(2), s.AlignSelf(s.Start))

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					titleStyle := s.Dynamic(func() s.Attr {
						return s.FontSize(tokens.Get().Typography.Body)
					})
					supportStyle := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.TextColor(tok.Text.Secondary),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					})
					captionStyle := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Secondary),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					})

					renderTitleRow := func(k cardTitleKey) {
						if k.icon != nil {
							ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
								ui.Icon(k.icon).Style(
									s.Width(theme.IconDefault),
									s.Height(theme.IconDefault),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										p := progressAnim.Get()
										return s.Of(
											s.TextColor(tok.Text.Muted.Mix(tok.Selection.Mark, p)),
											s.Disabled(s.TextColor(tok.Disabled.Icon)),
										)
									}),
								)
								ui.Text(k.label).Style(s.MinWidth(0), s.Shrink(1), s.FontWeight(s.Semibold), titleStyle)
							})
						} else {
							ui.Text(k.label).Style(s.FontWeight(s.Semibold), titleStyle)
						}
					}

					if dynamic {
						ui.DynamicOn(func() cardTitleKey {
							opt := readOpt()
							return cardTitleKey{id: opt.ID, label: opt.Label, icon: opt.Icon}
						}, renderTitleRow)

						ui.Show(func() bool { return readOpt().Description != "" }, func() {
							ui.Text(func() string { return readOpt().Description }).Style(s.LineHeight(1.6), captionStyle)
						})

						ui.Show(func() bool { return readOpt().DisabledReason != "" }, func() {
							ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
								ui.Icon(icons.Lock()).Style(
									s.Width(12), s.Height(12),
									s.MarginTop(3),
									s.NoShrink(true),
									s.AlignSelf(s.Start),
									supportStyle,
								)
								ui.Text(func() string { return readOpt().DisabledReason }).Style(
									s.MinWidth(0), s.Shrink(1), s.LineHeight(1.6), captionStyle,
								)
							})
						})

						if o.Layout != List {
							ui.Show(func() bool { return readOpt().Meta != "" }, func() {
								ui.Spacer()
								ui.Text(func() string { return readOpt().Meta }).Style(s.PaddingTop(4), captionStyle)
							})
						}
					} else {
						renderTitleRow(cardTitleKey{id: staticOpt.ID, label: staticOpt.Label, icon: staticOpt.Icon})
						if staticOpt.Description != "" {
							ui.Text(staticOpt.Description).Style(s.LineHeight(1.6), captionStyle)
						}
						if staticOpt.DisabledReason != "" {
							ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
								ui.Icon(icons.Lock()).Style(
									s.Width(12), s.Height(12),
									s.MarginTop(3),
									s.NoShrink(true),
									s.AlignSelf(s.Start),
									supportStyle,
								)
								ui.Text(staticOpt.DisabledReason).Style(
									s.MinWidth(0), s.Shrink(1), s.LineHeight(1.6), captionStyle,
								)
							})
						}
						if staticOpt.Meta != "" && o.Layout != List {
							ui.Spacer()
							ui.Text(staticOpt.Meta).Style(s.PaddingTop(4), captionStyle)
						}
					}
				})

				if o.Layout == List {
					captionStyle := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Caption),
							s.TextColor(tok.Text.Secondary),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					})
					if dynamic {
						ui.Show(func() bool { return readOpt().Meta != "" }, func() {
							ui.Text(func() string { return readOpt().Meta }).Style(s.MaxWidth(s.Percent(30)), captionStyle)
						})
					} else if staticOpt.Meta != "" {
						ui.Text(staticOpt.Meta).Style(s.MaxWidth(s.Percent(30)), captionStyle)
					}
				}
			})

			// Non-clobbering hover sensor covering card bounds including 1px border.
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Top(-1), s.Right(-1), s.Bottom(-1), s.Left(-1),
			).AccessHidden(true).OnHover(hovered.Set)
		})
	}

	group := ui.Column().Role(ui.RoleGroup)
	if o.LabelFunc != nil {
		group.Label(o.LabelFunc)
	} else if o.Label != "" {
		group.Label(o.Label)
	}
	if o.DisabledFunc != nil {
		group.Disabled(o.DisabledFunc)
	} else if o.Disabled {
		group.Disabled(true)
	}
	group.DimDisabled(false)

	groupAttrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceControl),
	}
	if o.Layout == Grid {
		groupAttrs = append(groupAttrs, s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Stretch))
	} else {
		groupAttrs = append(groupAttrs, s.Direction(s.Vertical), s.Align(s.Stretch))
	}
	group.Style(groupAttrs...)

	group.Children(func() {
		// Invisible 1x1 probe tracks ancestor Disabled and dynamic raw
		// ui.Themed(signal) updates without clobbering caller Draw/DrawOver.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).DimDisabled(false).Draw(func(p *ui.Painter, _ ui.Rect) {
			if !alive {
				return
			}
			if d := p.Disabled() && !peekGroupDisabled(); d != ancestorDisabled.Peek() {
				c.Post(func() {
					if alive {
						ancestorDisabled.Set(d)
					}
				})
			}
			base := baseTokens.Peek()
			nt := p.Theme()
			if resolvePaintTokens(base, nt) != base && nt != nil {
				if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if alive {
							overrideTheme.Set(&cp)
						}
					})
				}
			} else if overrideTheme.Peek() != nil {
				c.Post(func() {
					if alive {
						overrideTheme.Set(nil)
					}
				})
			}
		})

		if optsDyn {
			idsMemo := ui.NewMemoFunc(func() []string {
				list := readOpts()
				ids := make([]string, len(list))
				for i, opt := range list {
					ids[i] = opt.ID
				}
				return ids
			}, slices.Equal)
			ui.For(idsMemo, func(id string) string { return id }, func(id string) {
				renderCard(id, Option{ID: id}, true)
			})
		} else {
			for _, opt := range initOpts {
				renderCard(opt.ID, opt, false)
			}
		}
	})

	return group
}

func snapAnimated(x *ui.Animated, v float32) {
	if x == nil {
		return
	}
	if x.Peek() != v || !ui.Untrack(x.Settled) || x.Velocity() != 0 {
		x.Jump(v)
		x.Stop()
	}
}

func details(values ...string) []string {
	var result []string
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
