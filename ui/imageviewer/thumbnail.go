package imageviewer

import (
	"cmp"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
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
func Thumbnail[I ItemValue, V ThumbnailOptionsValue](state *State, item I, o V) ui.Element {
	return mountThumbnail(state, item, o)
}

// Cache function inputs once per publication. Signal and async readers
// already provide their own initial sample without suspending the mount.
func thumbnailItem(item any) (func() Item, bool, Item) {
	if read, ok := item.(func() Item); ok && read != nil {
		m := ui.NewMemoFunc(func() *Item { return new(read()) }, func(a, b *Item) bool { return *a == *b })
		return func() Item { return *cmp.Or(m.Get(), &Item{}) }, true, *cmp.Or(m.Peek(), &Item{})
	}
	return readers.LiveSource[Item](item)
}

func thumbnailOptions(o any) (func() ThumbnailOptions, bool, ThumbnailOptions) {
	if read, ok := o.(func() ThumbnailOptions); ok && read != nil {
		m := ui.NewMemoFunc(func() *ThumbnailOptions { return new(read()) }, nil)
		return func() ThumbnailOptions { return *cmp.Or(m.Get(), &ThumbnailOptions{}) }, true, *cmp.Or(m.Peek(), &ThumbnailOptions{})
	}
	return readers.LiveSource[ThumbnailOptions](o)
}

func mountThumbnail(state *State, item, o any) ui.Element {
	c := ui.Current()
	readItem, itemDyn, initItem := thumbnailItem(item)
	readOpts, optsDyn, initOpts := thumbnailOptions(o)
	winHidden := c.WindowHidden()

	var localTrigger Trigger
	resolveTrigger := func(trigger *Trigger) *Trigger {
		if trigger != nil {
			return trigger
		}
		return &localTrigger
	}

	// The readers also cover static inputs. Keep the initial image and callback
	// out of live bindings so a source change can release them.
	ownDisabled := func() bool {
		it := readItem()
		opt := readOpts()
		return opt.Disabled || state == nil || it.Image == nil
	}

	reduced := mount.OptionsReduced(optsDyn, initOpts.ReduceMotion, func() bool { return readOpts().ReduceMotion })

	btn := ui.ButtonBase()

	// Preserve caller-chained Disabled on btn when options do not disable it;
	// only set Disabled when Thumbnail itself owns an unavailable condition.
	if itemDyn || optsDyn || ownDisabled() {
		btn.Disabled(ownDisabled)
	}

	// Passive child probe observes inherited/caller-chained Disabled and dynamic
	// ui.Themed(signal) overrides without clobbering caller slots on btn.
	probe := paintutil.NewHostProbe(true, ownDisabled, nil)
	probe.Attach(btn)
	tokens := probe.Tokens()

	effectiveDisabled := ui.NewMemo(func() bool {
		dis := probe.Get()
		return dis || ownDisabled()
	})

	var readBoundTrigger func() *Trigger
	if !itemDyn {
		trigger := resolveTrigger(initItem.Trigger)
		trigger.Bind(btn)
		readBoundTrigger = func() *Trigger { return trigger }
	} else {
		// During an async retry Peek still has the previous item, but Get
		// suspends. Give that first binding the same lifetime as each later
		// one so changing triggers also drops the old slot's cleanup.
		current := ui.NewSignal(resolveTrigger(initItem.Trigger))
		readers.WatchSnapshot(current.Get, func(trigger, _ *Trigger) {
			trigger.Bind(btn)
			// Cancel pending focus only while this button still owns the slot.
			ui.OnCleanup(func() { trigger.releaseIf(btn) })
		})
		readers.WatchSnapshot(func() *Trigger {
			// Subscribe to a live signal first so constant-returning Item
			// closures never register a static Watch.
			_ = winHidden.Get()
			return resolveTrigger(readItem().Trigger)
		}, func(next, _ *Trigger) {
			current.Set(next)
		})
		readBoundTrigger = current.Peek
	}

	// Label & description (locale-aware).
	btn.Label(func() string {
		opt := readOpts()
		it := readItem()
		if opt.Label != "" {
			return opt.Label
		}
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
			opt := readOpts()
			w, h, radius := imagecore.ThumbnailMetrics(opt.Width, opt.Height, opt.Radius, tok.Radius.Panel)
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

	// Focus ring configuration synced reactively with theme tokens.
	tokens.Peek().ConfigureFocusRing(btn, false)
	readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
		if btn.Valid() {
			tok.ConfigureFocusRing(btn, false)
		}
	})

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

	initialFit := initOpts.Fit
	mountImage := func() {
		imgEl := ui.Image(func() ui.ImageSource { return readItem().Image })
		imgEl.Fit(initialFit)
		if optsDyn {
			readers.WatchSnapshot(func() ui.Fit {
				_ = winHidden.Get()
				return readOpts().Fit
			}, func(next, _ ui.Fit) {
				imgEl.Fit(next)
			})
		}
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
		ui.Text(func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "imageViewerUnavailable", nil)
		}).Style(
			paintutil.Caption(tokens),
		)
	}

	btn.Children(func() {
		if itemDyn {
			hasImage := ui.NewMemo(func() bool {
				return readItem().Image != nil
			})
			ui.Show(hasImage, mountImage, mountUnavailable)
		} else if initItem.Image != nil {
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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					media := mediaTokens(tok)
					return s.Of(
						s.Radius(tok.Radius.Control),
						s.Background(media.Surface.Raised),
						s.BorderColor(media.Border.Control),
					)
				}),
			).IgnoreInput(true).AccessHidden(true).Children(func() {
				ui.Icon(icons.ZoomIn()).Style(
					s.Size(14),
					s.TextColor(func() s.Color { return mediaTokens(tokens.Get()).Text.Primary }),
				)
			})
		})
	})

	guard := mount.GuardPress(btn, probe, nil, ownDisabled)
	btn.OnClick(func() {
		if winHidden.Peek() || !guard.AllowClick() {
			return
		}
		openItem := readItem()
		opt := readOpts()
		openItem.Trigger = readBoundTrigger()
		req := state.Open(openItem)
		if opt.OnOpen != nil {
			opt.OnOpen(req)
		}
	})

	return btn
}
