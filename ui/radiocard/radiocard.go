package radiocard

import (
	"math"
	"reflect"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Option describes a finite choice. IDs must be nonempty and unique;
// labels may repeat. DisabledReason also disables the option and remains visible.
type Option struct {
	ID, Label, Description, Meta string
	Icon                         *ui.SVG
	Disabled                     bool
	DisabledReason               string
}

// Layout controls the arrangement, without changing radio semantics.
type Layout uint8

const (
	// Grid wraps cards within their actual parent width.
	Grid Layout = iota
	// List stacks full-width options with metadata after their text.
	List
)

// Options configures a single native radio group. Preview is optional
// noninteractive content above each option's label; do not nest controls in it.
// MinCardWidth defaults to 160 DIP; narrow parents can shrink to one column.
// DescriptionSize sets the supporting text size in DIP and defaults to the
// caption size. Compact switches to tighter 8-DIP group and card rhythm, 10×12
// card padding, single-line caption titles, and a vertically centered 14-DIP
// radio indicator. OnChange runs after native input updates the caller-owned
// selected ID.
type Options struct {
	Label            string
	LabelFunc        func() string
	Layout           Layout
	MinCardWidth     float32
	DescriptionSize  float32
	Compact          bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Preview          func(id string)
	OnChange         func(id string)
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

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if local {
		return motion.Reduced(true)
	}
	if fn != nil {
		return motion.Reduced(fn)
	}
	return motion.Reduced(false)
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

// RadioCards selects one original ID using native radio group roving-tab and
// arrow-key behavior, including dynamically loaded, appended, reordered, or
// removed options. Pass a writable *ui.Signal[T] to allow user selection, or a
// read-only ui.Reader[T] (or nil) for a read-only display. Unknown, removed, or
// newly disabled values are preserved until the host or an explicit user choice
// changes them. Rendering never selects a default.
func RadioCards[T ~string, V ui.ListValue[Option]](selected ui.Reader[T], options V, o Options) ui.Element {
	c := ui.Current()
	baseTokens := theme.TokensOf()
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)

	minWidth := o.MinCardWidth
	if !(minWidth > 0) || math.IsInf(float64(minWidth), 1) {
		minWidth = 160
	}
	customDescSize := o.DescriptionSize
	hasCustomDescSize := customDescSize > 0 && !math.IsInf(float64(customDescSize), 1)

	groupGap := theme.SpaceControl
	if o.Compact {
		groupGap = theme.SpaceTight
	}

	readOpts, optsDyn, initOpts := listSource(options)
	selectedValid := !isNilReader(selected)
	writableSig, isWritable := selected.(*ui.Signal[T])
	isWritable = isWritable && writableSig != nil

	readSelected := func() T {
		if !selectedValid {
			var zero T
			return zero
		}
		return selected.Get()
	}
	peekSelected := func() T {
		if !selectedValid {
			var zero T
			return zero
		}
		return selected.Peek()
	}

	readGroupDisabled := func() bool {
		if o.Disabled {
			return true
		}
		if o.DisabledFunc != nil {
			return o.DisabledFunc()
		}
		return false
	}
	peekGroupDisabled := func() bool {
		if o.Disabled {
			return true
		}
		if o.DisabledFunc != nil {
			return ui.Untrack(o.DisabledFunc)
		}
		return false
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

	// Build one shared ID -> Option index per list change so each dynamic card
	// resolves its Option in O(1) instead of scanning the full slice.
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
		}, func(a, b map[string]Option) bool { return false })
	}

	owner := &radioCardMotionOwner{}
	matchTrans := &ui.Transition{
		Match:     radioCardRingMatch{owner: owner},
		Animation: radioCardSpring,
	}
	dotTrans := &ui.Transition{
		Animation: radioCardSpring,
		Pose:      true,
		Opacity:   true,
	}

	cardsByID := make(map[string]ui.Element)

	renderCard := func(id string, staticOpt Option, dynamic bool) {
		var optMemo *ui.Memo[Option]
		if dynamic {
			optMemo = ui.NewMemo(func() Option {
				if opt, ok := optIndexMemo.Get()[id]; ok {
					return opt
				}
				return Option{ID: id}
			})
		}
		readOpt := func() Option {
			if optMemo != nil {
				return optMemo.Get()
			}
			return staticOpt
		}
		peekOpt := func() Option {
			if optMemo != nil {
				return optMemo.Peek()
			}
			return staticOpt
		}

		var pointerPressed bool
		var releaseBlocked bool
		var card ui.Element

		isUnavailable := func() bool {
			opt := readOpt()
			return readGroupDisabled() || opt.Disabled || opt.DisabledReason != ""
		}
		peekUnavailable := func() bool {
			opt := peekOpt()
			if releaseBlocked {
				releaseBlocked = false
				return true
			}
			return peekGroupDisabled() || opt.Disabled || opt.DisabledReason != ""
		}

		unavailableReader := boolReaderFunc{get: isUnavailable, peek: peekUnavailable}
		cardEffDisabled := ui.NewMemo(func() bool {
			return isUnavailable() || groupEffDisabled.Get()
		})

		var chosenMemo *ui.Memo[bool]
		var chosenReader ui.Reader[bool]
		if selectedValid {
			chosenMemo = ui.NewMemo(func() bool { return string(readSelected()) == id })
			chosenReader = chosenMemo
		} else {
			chosenReader = choiceinput.Static(false)
		}

		card = choiceinput.Radio(selected, T(id), unavailableReader)
		cardsByID[id] = card
		ui.OnCleanup(func() {
			if cur, ok := cardsByID[id]; ok && cur == card {
				delete(cardsByID, id)
			}
		})

		card.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pointerPressed = true
				releaseBlocked = false
			case ui.PointerRelease:
				releaseBlocked = pointerPressed && !ui.Untrack(card.Focused)
				pointerPressed = false
			case ui.PointerCancel:
				pointerPressed = false
				releaseBlocked = false
			}
		})
		if dynamic {
			card.Label(func() string { return readOpt().Label }).
				Description(func() string {
					opt := readOpt()
					return strings.Join(nonemptyStrings(opt.Description, opt.Meta, opt.DisabledReason), "; ")
				}).
				Disabled(isUnavailable)
		} else {
			card.Label(staticOpt.Label).
				Description(strings.Join(nonemptyStrings(staticOpt.Description, staticOpt.Meta, staticOpt.DisabledReason), "; "))
			if o.DisabledFunc != nil {
				card.Disabled(isUnavailable)
			} else if o.Disabled || staticOpt.Disabled || staticOpt.DisabledReason != "" {
				card.Disabled(true)
			}
		}
		card.DimDisabled(false)

		cardAttrs := []s.Attr{
			s.Direction(s.Vertical),
			s.Align(s.Stretch),
			s.Justify(s.Start),
			s.Gap(groupGap),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.BorderWidth(1),
		}
		if o.Compact {
			cardAttrs = append(cardAttrs, s.PaddingY(10), s.PaddingX(12))
		} else {
			cardAttrs = append(cardAttrs, s.Padding(16))
		}
		if o.Layout == List {
			cardAttrs = append(cardAttrs, s.Width(s.Fill), s.NoShrink(false), s.Shrink(1))
		} else {
			cardAttrs = append(cardAttrs, s.Basis(minWidth), s.Grow(1), s.NoShrink(false), s.Shrink(1))
		}
		cardAttrs = append(cardAttrs, s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			chosen := chosenReader.Get()
			fRest := resolveRadioCardFace(tok, chosen, false, false, false)
			fHover := resolveRadioCardFace(tok, chosen, true, false, false)
			fPress := resolveRadioCardFace(tok, chosen, false, true, false)
			fDis := resolveRadioCardFace(tok, chosen, false, false, true)
			z := 0
			if chosen {
				z = 1
			}
			return s.Of(
				s.Radius(tok.Radius.Card),
				s.Background(fRest.bg),
				s.BorderColor(fRest.edge),
				s.TextColor(tok.Text.Primary),
				s.Cursor(s.CursorPointer),
				s.ZIndex(z),
				s.Hover(s.Background(fHover.bg), s.BorderColor(fHover.edge)),
				s.Pressed(s.Background(fPress.bg), s.BorderColor(fPress.edge)),
				s.Disabled(
					s.Background(fDis.bg),
					s.BorderColor(fDis.edge),
					s.TextColor(tok.Text.Muted),
					s.Cursor(s.CursorDefault),
				),
			)
		}))
		card.Style(cardAttrs...)

		ui.Effect(func() {
			tok := tokens.Get()
			_ = c.Theme()
			if card.Valid() {
				tok.ConfigureFocusRing(card, false)
			}
		})

		if o.OnChange != nil && isWritable {
			onChange := o.OnChange
			card.OnChange(func() {
				onChange(string(peekSelected()))
			})
		}

		card.Children(func() {
			if chosenMemo != nil {
				ui.Show(chosenMemo, func() {
					radioCardSelectionRing(tokens, matchTrans, reduced, cardEffDisabled)
				})
			}

			if o.Preview != nil {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).AccessHidden(true).Children(func() {
					o.Preview(id)
				})
			}

			contentAlign := s.Stretch
			if o.Compact {
				contentAlign = s.Center
			}
			titleWeight := s.Semibold
			if o.Compact {
				titleWeight = s.Medium
			}

			ui.Row().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinWidth(0),
				s.Gap(groupGap),
				s.Align(contentAlign),
			).AccessHidden(true).Children(func() {
				radioCardIndicator(tokens, chosenReader, cardEffDisabled, reduced, dotTrans, o.Compact)

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
					titleStyle := func() s.Attr {
						tok := tokens.Get()
						sz := tok.Typography.Body
						if o.Compact {
							sz = tok.Typography.Caption
						}
						return s.FontSize(sz)
					}

					renderTitleRow := func(opt Option) {
						if opt.Icon != nil {
							ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
								ui.Icon(opt.Icon).Style(
									s.Width(theme.IconDefault),
									s.Height(theme.IconDefault),
									s.NoShrink(true),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										ink := tok.Text.Muted
										if chosenReader.Get() {
											ink = tok.Selection.Mark
										}
										return s.Of(s.TextColor(ink), s.Disabled(s.TextColor(tok.Disabled.Icon)))
									}),
								)
								tAttrs := []s.Attr{s.MinWidth(0), s.Shrink(1), s.FontWeight(titleWeight), s.Dynamic(titleStyle)}
								if o.Compact {
									tAttrs = append(tAttrs, s.SingleLine(true), s.Ellipsis("…"))
								}
								ui.Text(opt.Label).Style(tAttrs...)
							})
						} else {
							tAttrs := []s.Attr{s.FontWeight(titleWeight), s.Dynamic(titleStyle)}
							if o.Compact {
								tAttrs = append(tAttrs, s.MinWidth(0), s.Shrink(1), s.SingleLine(true), s.Ellipsis("…"))
							}
							ui.Text(opt.Label).Style(tAttrs...)
						}
					}

					supportColorAttr := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.TextColor(tok.Text.Secondary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					})
					descAttr := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						sz := tok.Typography.Caption
						if hasCustomDescSize {
							sz = customDescSize
						}
						return s.Of(s.FontSize(sz), s.TextColor(tok.Text.Secondary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					})
					captionAttr := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					})

					if dynamic {
						ui.DynamicOn(func() Option {
							opt := readOpt()
							return Option{ID: opt.ID, Label: opt.Label, Icon: opt.Icon}
						}, renderTitleRow)

						ui.Show(func() bool { return readOpt().Description != "" }, func() {
							ui.Text(func() string { return readOpt().Description }).Style(s.LineHeight(1.6), descAttr)
						})

						ui.Show(func() bool { return readOpt().DisabledReason != "" }, func() {
							ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
								ui.Icon(icons.Lock()).Style(
									s.Width(12), s.Height(12),
									s.MarginTop(3),
									s.NoShrink(true),
									s.AlignSelf(s.Start),
									supportColorAttr,
								)
								ui.Text(func() string { return readOpt().DisabledReason }).Style(
									s.MinWidth(0), s.Shrink(1), s.LineHeight(1.6), captionAttr,
								)
							})
						})

						if o.Layout != List {
							ui.Show(func() bool { return readOpt().Meta != "" }, func() {
								ui.Spacer()
								ui.Text(func() string { return readOpt().Meta }).Style(s.PaddingTop(4), captionAttr)
							})
						}
					} else {
						renderTitleRow(staticOpt)
						if staticOpt.Description != "" {
							ui.Text(staticOpt.Description).Style(s.LineHeight(1.6), descAttr)
						}
						if staticOpt.DisabledReason != "" {
							ui.Row().Style(s.Gap(theme.SpaceMicro), s.Align(s.Start)).Children(func() {
								ui.Icon(icons.Lock()).Style(
									s.Width(12), s.Height(12),
									s.MarginTop(3),
									s.NoShrink(true),
									s.AlignSelf(s.Start),
									supportColorAttr,
								)
								ui.Text(staticOpt.DisabledReason).Style(
									s.MinWidth(0), s.Shrink(1), s.LineHeight(1.6), captionAttr,
								)
							})
						}
						if staticOpt.Meta != "" && o.Layout != List {
							ui.Spacer()
							ui.Text(staticOpt.Meta).Style(s.PaddingTop(4), captionAttr)
						}
					}
				})

				if o.Layout == List {
					captionAttr := s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Secondary), s.Disabled(s.TextColor(tok.Disabled.Text)))
					})
					if dynamic {
						ui.Show(func() bool { return readOpt().Meta != "" }, func() {
							ui.Text(func() string { return readOpt().Meta }).Style(s.MaxWidth(s.Percent(30)), captionAttr)
						})
					} else if staticOpt.Meta != "" {
						ui.Text(staticOpt.Meta).Style(s.MaxWidth(s.Percent(30)), captionAttr)
					}
				}
			})
		})
	}

	// FocusGroup + RoleRadioGroup maintains a single roving Tab stop dynamically
	// across empty -> non-empty loads, insertions, reorders, and removals,
	// entering on the checked card automatically.
	group := ui.Column().
		Role(ui.RoleRadioGroup).
		FocusGroup(ui.Horizontal | ui.Vertical)

	group.Children(func() {
		// Invisible 1x1 probe tracks ancestor Disabled and dynamic raw
		// ui.Themed(signal) changes without clobbering caller Draw/DrawOver.
		ui.Box().Style(
			s.Position(s.Absolute),
			s.Top(0), s.Left(0),
			s.Width(1), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			d := p.Disabled()
			if d != ancestorDisabled.Peek() {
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

	// Radio-group keyboard selection: Arrow/Home/End move focus across live
	// enabled cards and update the caller-owned selection signal.
	group.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || peekGroupDisabled() || ancestorDisabled.Peek() {
			return false
		}
		dir := ui.Untrack(c.Direction)
		if group.Valid() {
			group.Children(func() { dir = ui.Untrack(c.Direction) })
		}
		key := k.Key
		if dir == ui.RightToLeft {
			switch key {
			case ui.KeyLeft:
				key = ui.KeyRight
			case ui.KeyRight:
				key = ui.KeyLeft
			}
		}
		switch key {
		case ui.KeyRight, ui.KeyDown, ui.KeyLeft, ui.KeyUp, ui.KeyHome, ui.KeyEnd:
		default:
			return false
		}

		opts := ui.Untrack(readOpts)
		type liveCard struct {
			id string
			el ui.Element
		}
		live := make([]liveCard, 0, len(opts))
		at := -1
		for _, opt := range opts {
			if opt.Disabled || opt.DisabledReason != "" {
				continue
			}
			el, ok := cardsByID[opt.ID]
			if !ok || !el.Valid() {
				continue
			}
			if ui.Untrack(el.Focused) {
				at = len(live)
			}
			live = append(live, liveCard{id: opt.ID, el: el})
		}
		n := len(live)
		if at < 0 || n == 0 {
			return false
		}

		var to int
		switch key {
		case ui.KeyRight, ui.KeyDown:
			to = (at + 1) % n
		case ui.KeyLeft, ui.KeyUp:
			to = (at - 1 + n) % n
		case ui.KeyHome:
			to = 0
		case ui.KeyEnd:
			to = n - 1
		}

		target := live[to]
		target.el.Focus()
		if isWritable && writableSig.Peek() != T(target.id) {
			writableSig.Set(T(target.id))
			target.el.SetChanged()
		}
		return true
	})

	if o.LabelFunc != nil {
		group.Label(o.LabelFunc)
	} else if o.Label != "" {
		group.Label(o.Label)
	}

	if o.Disabled {
		group.Disabled(true)
	} else if o.DisabledFunc != nil {
		group.Disabled(o.DisabledFunc)
	}
	group.DimDisabled(false)

	groupAttrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(groupGap),
	}
	if o.Layout == Grid {
		groupAttrs = append(groupAttrs, s.Direction(s.Horizontal), s.Wrap(true), s.Align(s.Stretch))
	} else {
		groupAttrs = append(groupAttrs, s.Direction(s.Vertical), s.Align(s.Stretch))
	}
	group.Style(groupAttrs...)

	return group
}

type radioCardFace struct {
	bg         s.Color
	edge       s.Color
	ring       s.Color
	mark       s.Color
	supportInk s.Color
	iconBase   s.Color
}

func resolveRadioCardFace(tok *theme.Tokens, chosen, hovered, pressed, disabled bool) radioCardFace {
	f := radioCardFace{
		bg:         tok.Surface.Canvas,
		edge:       tok.Border.Control,
		ring:       tok.Selection.Border,
		mark:       tok.Selection.Mark,
		supportInk: tok.Text.Secondary,
		iconBase:   tok.Text.Muted,
	}
	switch {
	case disabled:
		f.bg, f.edge = tok.Disabled.Surface, tok.Disabled.Border
		f.ring, f.mark = tok.Disabled.Border, tok.Disabled.Icon
		f.iconBase = tok.Disabled.Icon
		f.supportInk = tok.Disabled.Text
	case chosen && pressed:
		f.bg = tok.Selection.SurfacePressed
	case chosen && hovered:
		f.bg = tok.Selection.SurfaceHover
	case chosen:
		f.bg = tok.Selection.Surface
	case pressed:
		if tok.Traits.StrokeElevation {
			f.bg = tok.Surface.Canvas.Mix(tok.Selection.Surface, .45)
			f.edge = tok.Border.Strong
		} else {
			f.bg = tok.Surface.Canvas.Mix(tok.Surface.Pressed, .52)
			f.edge = tok.Border.Control.Mix(tok.Border.Strong, .55)
		}
	case hovered:
		if tok.Traits.StrokeElevation {
			f.edge = tok.Border.Control.Mix(tok.Border.Strong, .50)
		} else {
			f.bg = tok.Surface.Canvas.Mix(tok.Surface.Hover, .42)
			f.edge = tok.Border.Control.Mix(tok.Border.Strong, .35)
		}
	}
	if chosen {
		f.edge = s.Transparent
	}
	return f
}

// A nonzero-sized local identity scopes the shared ring to one radio group,
// even when two groups bind the same caller-owned signal.
type radioCardMotionOwner struct{ marker byte }
type radioCardRingMatch struct{ owner *radioCardMotionOwner }

var radioCardSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: .10}}

func radioCardSelectionRing(tokens ui.Reader[*theme.Tokens], matchTrans *ui.Transition, reduced, disabled ui.Reader[bool]) {
	// Absolute children fill the padding box; include the card's one-DIP
	// border so the settled ring exactly replaces its static edge.
	ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(-1), s.Right(-1), s.Bottom(-1), s.Left(-1),
		s.BorderWidth(1),
		s.ZIndex(1),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			suppressed := reduced.Get() || disabled.Get()
			attrs := [4]s.Attr{
				s.Radius(tok.Radius.Card),
				s.BorderColor(tok.Selection.Border),
				s.Disabled(s.BorderColor(tok.Disabled.Border)),
			}
			n := 3
			if !suppressed {
				attrs[n] = ui.Animate(matchTrans)
				n++
			}
			return s.Of(attrs[:n]...)
		}),
	).PassThrough(true).IgnoreInput(true).AccessHidden(true)
}

func radioCardIndicator(tokens ui.Reader[*theme.Tokens], chosen, disabled, reduced ui.Reader[bool], dotTrans *ui.Transition, compact bool) {
	outerSize, dotSize := float32(16), float32(8)
	if compact {
		outerSize, dotSize = 14, 6
	}
	outerAttrs := []s.Attr{
		s.Width(outerSize),
		s.Height(outerSize),
		s.NoShrink(true),
		s.Radius(theme.RadiusPill),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			on := chosen.Get()
			edge := tok.Border.Control
			disEdge := tok.Disabled.Border
			if on {
				edge = tok.Selection.Mark
				disEdge = tok.Disabled.Icon
			}
			return s.Of(s.BorderColor(edge), s.Disabled(s.BorderColor(disEdge)))
		}),
	}
	if compact {
		outerAttrs = append(outerAttrs, s.AlignSelf(s.Center))
	} else {
		outerAttrs = append(outerAttrs, s.MarginTop(2), s.AlignSelf(s.Start))
	}

	ui.Box().Style(outerAttrs...).Children(func() {
		ui.Box().Style(
			s.Width(dotSize),
			s.Height(dotSize),
			s.Radius(theme.RadiusPill),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				on := chosen.Get()
				suppressed := reduced.Get() || disabled.Get()
				scale := float32(0.001)
				op := float32(0)
				if on {
					scale = 1
					op = 1
				}
				attrs := [5]s.Attr{
					s.Background(tok.Selection.Mark),
					s.Disabled(s.Background(tok.Disabled.Icon)),
					s.Pose(s.Transform{Scale: scale}),
					s.Opacity(op),
				}
				n := 4
				if !suppressed {
					attrs[n] = ui.Animate(dotTrans)
					n++
				}
				return s.Of(attrs[:n]...)
			}),
		)
	})
}

func nonemptyStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
