package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// compactBadge places a small decorative badge on a known surface. Inline
// badge slots have no cutout; overlays keep any explicit host cutout.
func compactBadge(bo badge.Item, cutout *s.Color) badge.Item {
	bo.Size = badge.Small
	bo.Decorative = true
	if cutout == nil {
		bo.NoCutout = true
	} else if bo.CutoutColor.A == 0 && !bo.NoCutout {
		bo.CutoutColor = *cutout
	}
	return bo
}

type toolbarBadgeStaticKey struct {
	max        int
	showZero   bool
	subtle     bool
	dot        bool
	size       badge.Size
	anchor     badge.BadgeAnchor
	overlap    badge.BadgeOverlap
	offset     [2]float32
	noCutout   bool
	decorative bool
}

func toolbarBadgeStaticKeyOf(v badge.Item) toolbarBadgeStaticKey {
	return toolbarBadgeStaticKey{
		max:        v.Max,
		showZero:   v.ShowZero,
		subtle:     v.Subtle,
		dot:        v.Dot,
		size:       v.Size,
		anchor:     v.Anchor,
		overlap:    v.Overlap,
		offset:     v.Offset,
		noCutout:   v.NoCutout,
		decorative: v.Decorative,
	}
}

func toolbarBadgeOptionsFrom(k toolbarBadgeStaticKey, read func() badge.Item) badge.Options {
	return badge.Options{
		Max:         k.max,
		ShowZero:    k.showZero,
		Text:        func() string { return read().Text },
		Icon:        func() *ui.SVG { return read().Icon },
		Subtle:      k.subtle,
		Dot:         k.dot,
		Presence:    func() badge.BadgePresence { return read().Presence },
		Invisible:   func() bool { return read().Invisible },
		Tone:        func() badge.Tone { return read().Tone },
		Color:       func() s.Color { return read().Color },
		Size:        k.size,
		Anchor:      k.anchor,
		Overlap:     k.overlap,
		Offset:      k.offset,
		CutoutColor: func() s.Color { return read().CutoutColor },
		NoCutout:    k.noCutout,
		Label:       func() string { return read().Label },
		Decorative:  k.decorative,
	}
}

func mountToolbarBadge(read func() badge.Item, readDisabled func() bool) {
	mountKeyedBadge(read, readDisabled, false, nil)
}

func mountToolbarBadgeBox(read func() badge.Item, readDisabled func() bool, target func()) {
	mountKeyedBadge(read, readDisabled, true, target)
}

func mountKeyedBadge(read func() badge.Item, readDisabled func() bool, boxed bool, target func()) {
	mount.KeyedAny(func() any { return toolbarBadgeStaticKeyOf(read()) }, func(v any) {
		count := func() int { return read().Count }
		opts := toolbarBadgeOptionsFrom(v.(toolbarBadgeStaticKey), read)
		var el ui.Element
		if boxed {
			el = badge.Box(count, opts, target)
		} else {
			el = badge.Count(count, opts)
		}
		el.Disabled(readDisabled)
	})
}

func invokeItemCallbacks(id string, onClick func(), onAction func(string)) {
	if onClick != nil {
		onClick()
	}
	if onAction != nil {
		onAction(id)
	}
}

func formatToolbarBadgeSummary(c *ui.Context, bo badge.Item) string {
	text := badge.DisplayText(bo)
	summary := i18n.BadgeAccessibleSummaryIn(c, badge.Visible(bo), bo.Label, text, uint8(bo.Presence), bo.Dot)
	return toolbarcore.FormatBadgeSummary(summary, text, bo.Label)
}

func accessibleDescription(c *ui.Context, description string, iconBadge, trailingBadge *badge.Item, filterValue string, avatar *badge.AvatarItem) string {
	var presenceStatus, iconSummary, trailingSummary string
	var trailingHasLabel bool
	if avatar != nil && !avatar.Invisible && avatar.Presence != badge.PresenceNone {
		presenceStatus = avatar.StatusLabel
		if presenceStatus == "" {
			presenceStatus = i18n.BadgePresenceTextIn(c, uint8(avatar.Presence))
		}
	}
	if iconBadge != nil {
		iconSummary = formatToolbarBadgeSummary(c, *iconBadge)
	}
	if trailingBadge != nil {
		trailingHasLabel = trailingBadge.Label != ""
		trailingSummary = formatToolbarBadgeSummary(c, *trailingBadge)
	}
	return toolbarcore.AccessibleDescription(description, presenceStatus, iconSummary, trailingSummary, trailingHasLabel, filterValue)
}

func itemTooltipText(item Item) string {
	var hint string
	if item.Shortcut != nil {
		hint = item.Shortcut.Hint
	}
	return toolbarcore.TooltipText(item.Tooltip, item.Label, hint, item.Icon != nil && !item.ShowLabel)
}

type targetPressState struct {
	spaceActive, spaceCanceled bool
	spaceTarget                any
	spaceGen                   uint64
	hasRelease                 bool
	releaseTarget              any
	releaseGen                 uint64
}

func (s *targetPressState) bindToggle(c *ui.Context, alive *bool, elem ui.Element, readItem func() Item, onSwap func(), installInput bool) {
	var next, prev any
	hasPrev := false
	readers.Watch(func() bool {
		next = readItem().Checked
		if !hasPrev {
			prev = next
			hasPrev = true
			return true
		}
		return readers.Same(prev, next)
	}, func() {
		prev = next
		onSwap()
		s.cancelSpace()
	})
	elem.OnFocus(func(in bool) {
		if !in && s.spaceActive {
			s.clear(true, false)
		}
	})
	if installInput {
		mount.ObserveInput(elem, func(ev ui.InputEvent) {
			s.onKey(c, alive, ev, readItem)
		})
	}
}

func (s *targetPressState) onKey(c *ui.Context, alive *bool, ev ui.InputEvent, readItem func() Item) {
	if s == nil {
		return
	}
	switch ev.Kind {
	case ui.InputKeyDown:
		if ev.Key == ui.KeySpace && ev.Mods == 0 {
			if !ev.Repeat {
				s.arm(nil, nil, true, readers.UntrackValue(readItem).Checked, false)
			}
		} else if !ev.Repeat {
			s.clear(true, true)
		}
	case ui.InputKeyUp:
		if ev.Key == ui.KeySpace {
			s.arm(c, alive, true, nil, true)
		}
	}
}

func (s *targetPressState) clear(space, release bool) {
	if s == nil {
		return
	}
	if space {
		s.spaceActive, s.spaceCanceled, s.spaceTarget = false, false, nil
		s.spaceGen++
	}
	if release {
		s.hasRelease, s.releaseTarget = false, nil
		s.releaseGen++
	}
}

func (s *targetPressState) cancelSpace() {
	if s != nil && s.spaceActive {
		s.spaceCanceled = true
		s.spaceTarget = nil
	}
}

func (s *targetPressState) arm(c *ui.Context, alive *bool, isSpace bool, target any, deferOnly bool) {
	if s == nil {
		return
	}
	var gen uint64
	if isSpace {
		if !deferOnly {
			s.clear(false, true)
			s.spaceActive, s.spaceCanceled, s.spaceTarget = true, false, target
			s.spaceGen++
			return
		}
		if !s.spaceActive {
			return
		}
		gen = s.spaceGen
	} else {
		s.hasRelease, s.releaseTarget = true, target
		s.releaseGen++
		gen = s.releaseGen
	}
	if c == nil {
		return
	}
	c.Post(func() {
		if !*alive {
			return
		}
		if isSpace {
			if s.spaceActive && s.spaceGen == gen {
				s.clear(true, false)
			}
		} else if s.hasRelease && s.releaseGen == gen {
			s.clear(false, true)
		}
	})
}

func (s *targetPressState) consume() (canceled, hasTarget bool, target any) {
	if s == nil {
		return false, false, nil
	}
	if s.spaceActive {
		c, t := s.spaceCanceled, s.spaceTarget
		s.clear(true, false)
		return c, !c, t
	}
	if s.hasRelease {
		t := s.releaseTarget
		s.clear(false, true)
		return false, true, t
	}
	return false, false, nil
}

func bindItemClick(c *ui.Context, alive *bool, elem ui.Element, readItem func() Item, onAction func(string), disabled func() bool, pressed *ui.Signal[bool], toggle bool) {
	var (
		primary, awaitingRelease, pressCanceled, blockClick bool
		blockGen                                            uint64
		pointerTarget                                       any
		hasPointerTarget                                    bool
		targets                                             *targetPressState
	)
	ui.OnCleanup(func() {
		pointerTarget = nil
		hasPointerTarget = false
		targets.clear(true, true)
	})
	if toggle {
		targets = &targetPressState{}
		targets.bindToggle(c, alive, elem, readItem, func() {
			if primary || awaitingRelease {
				pressCanceled = true
				primary = false
				awaitingRelease = false
				pointerTarget = nil
				hasPointerTarget = false
				pressed.Set(false)
			}
		}, false)
	}
	mount.ObserveInput(elem, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pressCanceled = false
				awaitingRelease = true
				targets.clear(false, true)
				if toggle {
					pointerTarget = readers.UntrackValue(readItem).Checked
					hasPointerTarget = true
				}
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				awaitingRelease = false
			}
		case ui.InputKeyDown:
			if !ev.Repeat {
				pressCanceled = false
				blockClick = false
				blockGen++
			}
			targets.onKey(c, alive, ev, readItem)
		case ui.InputKeyUp:
			targets.onKey(c, alive, ev, readItem)
		}
	})
	mount.ObservePress(elem, func(down bool) {
		if !down && awaitingRelease {
			pressCanceled = true
			primary = false
			awaitingRelease = false
			pointerTarget = nil
			hasPointerTarget = false
			pressed.Set(false)
		}
	})
	elem.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			blockClick = false
			blockGen++
			pressCanceled = false
			targets.clear(false, true)
			primary = ev.Button == 0 && !disabled()
			if primary && toggle {
				pointerTarget = readers.UntrackValue(readItem).Checked
				hasPointerTarget = true
			} else if ev.Button == 0 {
				pointerTarget = nil
				hasPointerTarget = false
			}
			pressed.Set(primary)
		case ui.PointerRelease:
			if ev.Button == 0 {
				pt := pointerTarget
				hadPT := hasPointerTarget
				pointerTarget = nil
				hasPointerTarget = false
				bindingChanged := toggle && hadPT && !readers.Same(pt, readers.UntrackValue(readItem).Checked)
				if !primary || pressCanceled || awaitingRelease || disabled() || bindingChanged {
					targets.clear(false, true)
					blockClick = true
					blockGen++
					gen := blockGen
					c.Post(func() {
						if *alive && blockGen == gen {
							blockClick = false
						}
					})
				} else if toggle && hadPT {
					targets.arm(c, alive, false, pt, false)
				}
				primary = false
				pressCanceled = false
				awaitingRelease = false
			}
			pressed.Set(false)
		case ui.PointerCancel:
			primary = false
			awaitingRelease = false
			pressCanceled = false
			pointerTarget = nil
			hasPointerTarget = false
			targets.clear(false, true)
			blockClick = false
			blockGen++
			pressed.Set(false)
		}
	})
	elem.OnClick(func() {
		canceled, hasExpectedTarget, expectedTarget := targets.consume()
		if blockClick || pressCanceled || canceled {
			blockClick = false
			pressCanceled = false
			return
		}
		if disabled() {
			return
		}
		it := readers.UntrackValue(readItem)
		if toggle {
			if hasExpectedTarget && !readers.Same(expectedTarget, it.Checked) {
				return
			}
		} else if !readers.IsNil(it.Checked) {
			return
		}
		if itemMeta(it).Unavailable() || len(it.Children) > 0 {
			return
		}
		if toggle {
			sig, ok := it.Checked.(*ui.Signal[bool])
			if !ok || sig == nil {
				return
			}
			next := !sig.Peek()
			sig.Set(next)

			elem.SetChanged()
		}
		invokeItemCallbacks(it.ID, it.OnClick, onAction)
	})
}

// A menu trigger opens in the SDK. Veto the gesture before the popup's
// open signal is consumed, including a release captured from another trigger.
func guardMenuTrigger(trig ui.Element, canOpen func() bool, block func()) {
	var primary, awaitingRelease, pressCanceled bool
	mount.ObserveInput(trig, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pressCanceled = false
				awaitingRelease = true
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				awaitingRelease = false
			}
		case ui.InputKeyDown:
			pressCanceled = false
		}
	})
	mount.ObservePress(trig, func(down bool) {
		if !down && awaitingRelease {
			pressCanceled = true
			primary = false
			awaitingRelease = false
		}
	})
	trig.OnKey(func(k ui.KeyEvent) bool {
		return k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyDown || k.Key == ui.KeyUp) && !canOpen()
	})
	trig.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pressCanceled = false
			primary = ev.Button == 0 && canOpen()
			if ev.Button == 0 && !primary {
				block()
			}
		case ui.PointerRelease:
			if ev.Button == 0 {
				if !primary || pressCanceled || awaitingRelease || !canOpen() {
					block()
				}
				primary = false
				pressCanceled = false
				awaitingRelease = false
			}
		case ui.PointerCancel:
			primary = false
			awaitingRelease = false
			pressCanceled = false
		}
	})
}

func decorateAccessibility(c *ui.Context, elem ui.Element, readItem func() Item) {
	elem.Label(func() string { return readItem().accessibleLabel() })
	elem.Tooltip(func() string {
		return itemTooltipText(readItem())
	})
	elem.Description(func() string {
		it := readItem()
		return accessibleDescription(c, it.Description, it.IconBadge, it.Badge, it.filterValue(), nil)
	})
	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		sc := readItem().Shortcut
		if sc != nil {
			elem.KeyShortcuts(sc.Modifiers, sc.Key)
		} else {
			elem.KeyShortcuts(0, 0)
		}
	})
}

func toolbarGlyph(icon func() *ui.SVG, size func() float32) {
	dimensions := s.Dynamic(func() s.Attr {
		sz := size()
		return s.Of(s.Width(sz), s.Height(sz))
	})
	ui.Box().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), dimensions).
		AccessHidden(true).Children(func() {
		ui.DynamicOn(icon, func(svg *ui.SVG) {
			if svg != nil {
				ui.Icon(svg).Style(dimensions).AccessHidden(true)
			}
		})
	})
}

func renderInlineItemBody(
	elem ui.Element,
	readItem func() Item,
	cutout ui.Reader[s.Color],
	size theme.ControlSize,
	readDisabled func() bool,
	readPressed func() bool,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	readIcon := func() *ui.SVG { return readItem().Icon }
	iconMode := func() int {
		it := readItem()
		if it.Icon == nil {
			return 0
		}
		corner, _, _ := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
		if corner != nil {
			return 2
		}
		return 1
	}

	isSwitchMemo := ui.NewMemo(func() bool { return itemMeta(readItem()).IsSwitch() })
	filterValMemo := ui.NewMemo(func() string { return readItem().filterValue() })
	hasFilterVal := ui.NewMemo(func() bool { return filterValMemo.Get() != "" })

	iconSz := size.IconSize()
	renderGlyph := func() {
		toolbarGlyph(readIcon, func() float32 { return iconSz })
	}

	elem.Children(func() {
		mount.KeyedInt(iconMode, func(mode int) {
			if mode == 0 {
				return
			}
			if mode == 1 {
				renderGlyph()
				return
			}
			mountToolbarBadgeBox(func() badge.Item {
				it := readItem()
				corner, _, _ := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
				if corner == nil {
					return badge.Item{Invisible: true}
				}
				co := cutout.Get()
				return compactBadge(*corner, &co)
			}, readDisabled, renderGlyph)
		})

		ui.Show(func() bool {
			it := readItem()
			return (it.ShowLabel || it.Icon == nil) && it.Label != ""
		}, func() {
			ui.Text(func() string { return readItem().Label }).
				Style(s.MaxLines(1), s.NoShrink(true)).
				AccessHidden(isSwitchMemo.Get)
		})
		ui.Show(func() bool {
			it := readItem()
			_, fb, _ := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
			return fb != nil
		}, func() {
			mountToolbarBadge(func() badge.Item {
				it := readItem()
				_, fb, _ := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
				if fb == nil {
					return badge.Item{Invisible: true}
				}
				return compactBadge(*fb, nil)
			}, readDisabled)
		})
		ui.Show(hasFilterVal, func() {
			filterCounter(filterValMemo.Get, readDisabled, tokens)
		})
		ui.Show(func() bool {
			if hasFilterVal.Get() {
				return false
			}
			it := readItem()
			_, _, tr := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
			return tr != nil
		}, func() {
			mountToolbarBadge(func() badge.Item {
				it := readItem()
				_, _, tr := resolveItemBadges(it, inlineBadges(it, itemMeta(it)))
				if tr == nil {
					return badge.Item{Invisible: true}
				}
				return compactBadge(*tr, nil)
			}, readDisabled)
		})
		ui.Show(func() bool { return itemMeta(readItem()).HasSubmenu() }, func() {
			ui.Icon(icons.ChevronDown()).Style(
				s.Width(theme.IconSmall),
				s.Height(theme.IconSmall),
				s.NoShrink(true),
			).AccessHidden(true)
		})
		ui.Show(isSwitchMemo, func() {
			checkedReader := readers.Func[bool](func() bool { return readers.Flag(readItem().Checked) })
			pressedReader := readers.Func[bool](readPressed)
			disReader := readers.Func[bool](readDisabled)
			renderCompactSwitchTrack(elem, cutout, checkedReader, pressedReader, size, disReader, reduced, tokens)
		})
	})
}

func renderInlineActionOrToggle(
	c *ui.Context,
	alive *bool,
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	chrome bool,
	size theme.ControlSize,
	readFontSize func() float32,
	onAction func(string),
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canActivate func() bool,
	isToggle bool,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	pressedSig := ui.NewSignal(false).OwnedWrite()

	var elem ui.Element

	toggled := readers.False
	unavailable := func() bool {
		return readNativeDisabled() || readBusy() || isToggle && !readers.Writable(readItem().Checked)
	}
	if isToggle {
		toggled = func() bool { return readers.Flag(readItem().Checked) }
		elem = choiceinput.Toggle(readers.Func[bool](toggled), nil)
	} else {
		elem = ui.ButtonBase()
	}
	bindItemClick(c, alive, elem, readItem, onAction, func() bool {
		return !*alive || !canActivate() || ui.Untrack(unavailable)
	}, pressedSig, isToggle)
	elem.OnHover(hoveredSig.Set)
	iconOnlyMemo := ui.NewMemo(func() bool { return inlineSquare(readItem()) })
	cutout := applyInlineToolbarFace(
		elem,
		readItem,
		readWidth,
		iconOnlyMemo.Get,
		toggled,
		readers.False,
		hoveredSig.Get,
		pressedSig.Get,
		readNativeDisabled,
		readVisualDisabled,
		readBusy,
		chrome,
		size,
		readFontSize,
		tokens,
	)
	decorateAccessibility(c, elem, readItem)
	renderInlineItemBody(elem, readItem, cutout, size, func() bool { return readVisualDisabled() || readBusy() }, pressedSig.Get, reduced, tokens)
	return elem
}

func renderInlineMenuTrigger(
	c *ui.Context,
	openSig *ui.Signal[bool],
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	chrome bool,
	size theme.ControlSize,
	readFontSize func() float32,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canOpen func() bool,
	onBlock func(),
) *ui.MenuParts {
	parts := ui.MenuBase(openSig)
	trig := parts.Trigger
	hoveredSig := ui.NewSignal(false).OwnedWrite()

	guardMenuTrigger(trig, canOpen, onBlock)
	trig.OnHover(hoveredSig.Set)

	iconOnlyMemo := ui.NewMemo(func() bool { return inlineSquare(readItem()) })
	cutout := applyInlineToolbarFace(
		trig,
		readItem,
		readWidth,
		iconOnlyMemo.Get,
		readers.False,
		openSig.Get,
		hoveredSig.Get,
		readers.False,
		readNativeDisabled,
		readVisualDisabled,
		readBusy,
		chrome,
		size,
		readFontSize,
		tokens,
	)
	decorateAccessibility(c, trig, readItem)
	renderInlineItemBody(trig, readItem, cutout, size, func() bool { return readVisualDisabled() || readBusy() }, readers.False, reduced, tokens)
	return parts
}

func renderInlineSwitch(
	c *ui.Context,
	alive *bool,
	readItem func() Item,
	readWidth func() float32,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	chrome bool,
	size theme.ControlSize,
	readFontSize func() float32,
	onAction func(string),
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	canActivate func() bool,
) ui.Element {
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	pressedSig := ui.NewSignal(false).OwnedWrite()

	checked := readers.Func[bool](func() bool { return readers.Flag(readItem().Checked) })
	nativeUnavail := ui.NewMemo(func() bool {
		return readNativeDisabled() || readBusy() || !readers.Writable(readItem().Checked)
	})
	visualUnavail := ui.NewMemo(func() bool {
		return readVisualDisabled() || readBusy() || !readers.Writable(readItem().Checked)
	})
	elem := choiceinput.Switch(checked, nil)
	bindItemClick(c, alive, elem, readItem, onAction, func() bool {
		return !*alive || !canActivate() || nativeUnavail.Peek()
	}, pressedSig, true)
	elem.OnHover(hoveredSig.Set)
	elem.DimDisabled(false).Disabled(nativeUnavail.Get).Busy(readBusy)

	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		tokens.Get().ConfigureFocusRing(elem, false).FocusRingOffset(1)
	})

	var (
		curTok      *theme.Tokens
		curIn       toolbarcore.SwitchFaceInput
		curOverride s.Attr
		curCutout   s.Color
		hasPlan     bool
	)
	faceVer := readers.VersionMemo(func() bool {
		tok := tokens.Get()
		it := readItem()
		in := toolbarcore.SwitchFaceInput{
			Subtle:      it.Variant == VariantSubtle,
			Unavailable: visualUnavail.Get(),
			Hovered:     hoveredSig.Get(),
			Pressed:     pressedSig.Get(),
			Chrome:      chrome,
		}
		if hasPlan && tok == curTok && in == curIn {
			return false
		}
		hasPlan = true
		curTok, curIn = tok, in
		curOverride, curCutout = themerecipe.ToolbarSwitchFace(tok, inlineFacePalette(tok), in)
		return true
	})

	elem.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		pad, gap := buttonface.SizeSpacing(size, tok)
		_ = faceVer.Get()
		return s.Of(
			s.Width(readWidth()),
			s.Height(size.Height()),
			s.Padding(0, pad),
			s.Gap(gap),
			s.NoShrink(true),
			s.Radius(tok.Radius.Control),
			s.FontSize(readFontSize()),
			s.FontWeight(s.Medium),
			s.Align(s.Center),
			// Keep the track anchored to the trailing padding at fractional label widths.
			s.Justify(s.End),
			curOverride,
		)
	}))

	cutout := readers.Func[s.Color](func() s.Color { _ = faceVer.Get(); return curCutout })
	decorateAccessibility(c, elem, readItem)
	renderInlineItemBody(elem, readItem, cutout, size, visualUnavail.Get, pressedSig.Get, reduced, tokens)
	return elem
}

func renderCompactSwitchTrack(
	owner ui.Element,
	cutout ui.Reader[s.Color],
	on ui.Reader[bool],
	pressed ui.Reader[bool],
	size theme.ControlSize,
	disabled ui.Reader[bool],
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) {
	trackW, trackH, thumbSz := switchDims(size)
	choiceface.SwitchTrack(owner, choiceface.SwitchTrackOptions{
		Width:              trackW,
		Height:             trackH,
		ThumbSize:          thumbSz,
		OnReader:           on,
		PressedReader:      pressed,
		DisabledReader:     disabled,
		ReduceMotionReader: reduced,
		Colors: func(pos float32, dis bool) choiceface.SwitchColors {
			tok := tokens.Get()
			return choiceface.ResolveSwitchColors(tok, pos, dis, choiceface.SwitchColorOptions{
				Host: paintutil.TokenColor(tok, cutout.Get()),
			})
		},
	})
}
