package imageviewer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var thumbColorTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
	Colors:    true,
}

// Thumbnail renders an accessible single-image trigger card that binds a live
// *Trigger for continuous open/close flight and opens state on activation.
// Key before calling when rendering multiple independent triggers. A nil state
// renders the trigger card without opening a viewer on activation.
func Thumbnail[I ItemValue](state *State, item I, o ThumbnailOptions) ui.Element {
	return mountThumbnail(state, item, o)
}

func thumbnailItem(item any) (func() Item, bool, Item) {
	switch src := item.(type) {
	case Item:
		return func() Item { return src }, false, src
	case func() Item:
		if src == nil {
			return func() Item { return Item{} }, false, Item{}
		}
		initItem := readers.UntrackValue(src)
		m := ui.NewMemoFunc(func() *Item { return new(src()) }, func(a, b *Item) bool { return *a == *b })
		return func() Item {
			if ptr := m.Get(); ptr != nil {
				return *ptr
			}
			return Item{}
		}, true, initItem
	default:
		return func() Item { return Item{} }, false, Item{}
	}
}

func mountThumbnail(state *State, item any, o ThumbnailOptions) ui.Element {
	c := ui.Current()
	readItem, itemDyn, initItem := thumbnailItem(item)
	winHidden := c.WindowHidden()
	reduced := motion.Reduced(false)

	var localTrigger Trigger
	resolveTrigger := func(trigger *Trigger) *Trigger {
		if trigger != nil {
			return trigger
		}
		return &localTrigger
	}

	unavailable := func() bool {
		return state == nil || readItem().Image == nil
	}

	btn := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(btn)
	effDis := paintutil.EffectiveDisabled(btn)
	btnDis := paintutil.DisabledProbe(btn)

	effectiveDisabled := ui.NewMemo(func() bool {
		return effDis.Get() || unavailable()
	})

	alive := true
	var readBoundTrigger func() *Trigger
	if !itemDyn {
		trigger := resolveTrigger(initItem.Trigger)
		trigger.Bind(btn)
		readBoundTrigger = func() *Trigger { return trigger }
	} else {
		// Isolate each trigger binding in its own reactive owner so replacing
		// the trigger drops the prior slot cleanup and releases its page.
		activeTrigger := resolveTrigger(initItem.Trigger)
		// Bind synchronously on mount so sibling trigger bindings observe the
		// exact mount order, even if readItem() is suspended during a retry.
		triggerSig := ui.NewSignal(activeTrigger).OwnedWrite()
		ui.DynamicOn(triggerSig.Get, func(trig *Trigger) {
			if trig == nil {
				return
			}
			activeTrigger = trig
			trig.Bind(btn)
			ui.OnCleanup(func() { trig.releaseIf(btn) })
		})
		var watchGen uint64
		readers.WatchUint64(func() uint64 {
			_ = winHidden.Get()
			next := resolveTrigger(readItem().Trigger)
			if next != activeTrigger {
				activeTrigger = next
				watchGen++
			}
			return watchGen
		}, func(_, _ uint64) {
			if alive && activeTrigger != triggerSig.Peek() {
				triggerSig.Set(activeTrigger)
			}
		})
		readBoundTrigger = triggerSig.Peek
		ui.OnCleanup(func() {
			activeTrigger = nil
			triggerSig.Set(nil)
		})
	}
	// Clear initItem references after initial binding when item is dynamic so
	// replaced bitmaps and trigger pages can be collected while mounted.
	initHasImage := initItem.Image != nil
	initItem = Item{}

	btn.Label(func() string {
		if lbl := prop.ReadText(o.Label); lbl != "" {
			return lbl
		}
		it := readItem()
		locale := i18n.ResolveLocaleIn(c)
		if it.Title != "" {
			return i18n.TextFor(locale, "imageViewerOpenNamed", map[string]any{"title": it.Title})
		}
		return i18n.TextFor(locale, "imageViewerOpen", nil)
	})
	btn.Description(func() string {
		it := readItem()
		if it.Caption != "" {
			return it.Caption
		}
		return it.Metadata
	})

	btn.Style(
		s.Padding(0),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.BorderWidth(theme.BorderWidthBase),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			w, h, radius := imagecore.ThumbnailMetrics(o.Width, o.Height, o.Radius, tok.Radius.Panel)
			dis := effectiveDisabled.Get()
			red := reduced.Get()

			var cursorAttr s.Attr
			if !dis {
				cursorAttr = s.Cursor(s.CursorZoomIn)
			}
			var animAttr s.Attr
			if !red {
				animAttr = ui.Animate(thumbColorTransition)
			}
			return s.Of(
				s.Width(w),
				s.Height(h),
				s.Radius(radius),
				s.Background(tok.Surface.Base),
				s.BorderColor(tok.Border.Control),
				s.Hover(
					s.Background(tok.Action.SecondaryHover),
					s.BorderColor(tok.Border.Strong),
				),
				s.Pressed(
					s.Background(tok.Action.SecondaryPressed),
					s.BorderColor(tok.Selection.Border),
				),
				s.Disabled(
					s.Background(tok.Surface.Base),
					s.BorderColor(tok.Border.Control),
				),
				cursorAttr,
				animAttr,
			)
		}),
	)

	paintutil.BindFocusRing(btn, tokens, nil)

	var isLifted ui.Reader[bool]
	if state != nil {
		liftedRev := state.liftedSignal()
		isLifted = ui.NewMemo(func() bool {
			_ = liftedRev.Get()
			it := readItem()
			trig := resolveTrigger(it.Trigger)
			return state.core.IsThumbnailLifted(
				state.item.Image != nil,
				state.item.Trigger == trig,
				toCoreOrigin(it.Origin),
			)
		})
	}

	showBadge := ui.NewMemo(func() bool {
		dis := effectiveDisabled.Get()
		lifted := isLifted != nil && isLifted.Get()
		return !dis && !lifted
	})

	mountImage := func() {
		imgEl := ui.Image(func() ui.ImageSource { return readItem().Image }).Fit(o.Fit)
		if isLifted != nil {
			imgEl.Style(
				s.Size(s.Fill),
				ui.LiveOpacity(func() float32 {
					if isLifted.Get() {
						return 0
					}
					return 1
				}),
			)
		} else {
			imgEl.Style(s.Size(s.Fill))
		}
	}

	mountUnavailable := func() {
		ui.Text(i18n.Live(c, "imageViewerUnavailable")).Style(
			paintutil.Caption(tokens),
		)
	}

	btn.Children(func() {
		if itemDyn {
			hasImage := ui.NewMemo(func() bool {
				return readItem().Image != nil
			})
			ui.Show(hasImage, mountImage, mountUnavailable)
		} else if initHasImage {
			mountImage()
		} else {
			mountUnavailable()
		}

		ui.Show(showBadge, func() {
			ui.Box().Style(
				s.Position(s.Absolute),
				s.InsetEnd(8),
				s.Bottom(8),
				s.Size(26),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(theme.BorderWidthBase),
				s.Radius(func() float32 { return tokens.Get().Radius.Control }),
				s.Background(func() s.Color { return mediaTokens(tokens.Get()).Surface.Raised }),
				s.BorderColor(func() s.Color { return mediaTokens(tokens.Get()).Border.Control }),
			).IgnoreInput(true).AccessHidden(true).Children(func() {
				ui.Icon(icons.ZoomIn()).Style(
					s.Size(14),
					s.TextColor(func() s.Color { return mediaTokens(tokens.Get()).Text.Primary }),
				)
			})
		})
	})

	// Never call btn.Disabled on the returned root element; wire internal
	// unavailability via passive lockout so caller .Disabled(...) composes cleanly.
	if itemDyn {
		mount.BindLockout(btn, unavailable, nil, prop.True)
	} else if state == nil || !initHasImage {
		mount.BindLockout(btn, prop.True, nil, prop.True)
	}

	// Guard against mid-press caller/ancestor disable or secondary-button hijack
	// via a passive child observer so caller slots on btn remain unclobbered.
	var (
		primaryDown    bool
		releaseEnabled bool
		blockClick     bool
	)
	obsMounted := mount.ObserveRelease(btn, func(ev ui.InputEvent) {
		if !alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			releaseEnabled = false
			blockClick = false
		case ui.InputPointerUp:
			releaseEnabled = !ev.Canceled
		}
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				primaryDown = true
				releaseEnabled = false
				blockClick = false
			} else {
				primaryDown = false
			}
		case ui.PointerCancel:
			primaryDown = false
			releaseEnabled = false
			blockClick = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			primaryDown = false
			r := btn.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X <= r.W && ev.Y <= r.H
			if !wasPrimary || (inBox && ((obsMounted && !releaseEnabled) || paintutil.DisabledNow(btn, btnDis))) {
				blockClick = true
				c.Post(func() {
					if alive {
						blockClick = false
					}
				})
			} else {
				blockClick = false
			}
			releaseEnabled = false
		}
	})
	btn.OnKey(func(ui.KeyEvent) bool {
		blockClick = false
		return false
	})

	btn.OnClick(func() {
		if blockClick {
			blockClick = false
			return
		}
		if !alive || winHidden.Peek() || effDis.Peek() || paintutil.DisabledNow(btn, btnDis) {
			return
		}
		openItem := readers.UntrackValue(readItem)
		if state == nil || openItem.Image == nil {
			return
		}
		openItem.Trigger = readBoundTrigger()
		req := state.Open(openItem)
		if o.OnOpen != nil {
			o.OnOpen(req)
		}
	})

	ui.OnCleanup(func() {
		alive = false
		btnDis = ui.Element{}
		btn = ui.Element{}
	})

	return btn
}
