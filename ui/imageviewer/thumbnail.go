package imageviewer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	c := ui.Current()
	readItem, itemDyn, initItem := itemSource(item)
	readOpts, optsDyn, initOpts := thumbOptionsSource(o)
	winHidden := c.WindowHidden()

	var localTrigger Trigger
	resolveTrigger := func(it Item) *Trigger {
		if it.Trigger != nil {
			return it.Trigger
		}
		return &localTrigger
	}

	ownDisabled := func() bool {
		it := initItem
		if itemDyn {
			it = readItem()
		}
		opt := initOpts
		if optsDyn {
			opt = readOpts()
		}
		return opt.Disabled || state == nil || it.Image == nil
	}

	reduced := combineReduce(optsDyn, initOpts.ReduceMotion, func() bool { return readOpts().ReduceMotion })

	btn := ui.ButtonBase()

	// Preserve caller-chained Disabled on btn when options do not disable it;
	// only set Disabled when Thumbnail itself owns an unavailable condition.
	if !itemDyn && !optsDyn {
		if ownDisabled() {
			btn.Disabled(true)
		}
	} else {
		btn.Disabled(ownDisabled)
	}

	// Passive child probe observes inherited/caller-chained Disabled and dynamic
	// ui.Themed(signal) overrides without clobbering caller slots on btn.
	probe := attachDisabledProbe(btn, true, ownDisabled, nil, nil, nil)
	tokens := probe.Tokens()

	effectiveDisabled := ui.NewMemo(func() bool {
		dis := probe.Get()
		return dis || ownDisabled()
	})

	// Bind live Trigger (caller-supplied or component-local) and keep synced if
	// reactive Item swaps its Trigger pointer.
	boundTrigger := resolveTrigger(initItem)
	boundTrigger.Bind(btn)
	if itemDyn {
		ui.Watch(func() *Trigger {
			// Subscribe to a live signal first so constant-returning Item
			// closures never register a static Watch.
			_ = winHidden.Get()
			return resolveTrigger(readItem())
		}, func(next, prev *Trigger) {
			if prev != nil && prev != next {
				prev.releaseIf(btn)
			}
			boundTrigger = next
			if next != nil && btn.Valid() {
				next.Bind(btn)
			}
		})
	}

	// Label & description (locale-aware).
	btn.Label(func() string {
		opt := initOpts
		if optsDyn {
			opt = readOpts()
		}
		it := initItem
		if itemDyn {
			it = readItem()
		}
		if opt.Label != "" {
			return opt.Label
		}
		locale := i18n.ResolveLocaleIn(c)
		if it.Title != "" {
			return i18n.TextFor(locale, "imageViewerOpenNamed", map[string]any{"title": it.Title})
		}
		return i18n.TextFor(locale, "imageViewerOpen", nil)
	})
	if !itemDyn {
		if initItem.Caption != "" {
			btn.Description(initItem.Caption)
		} else if initItem.Metadata != "" {
			btn.Description(initItem.Metadata)
		}
	} else {
		btn.Description(func() string {
			it := readItem()
			if it.Caption != "" {
				return it.Caption
			}
			return it.Metadata
		})
	}

	btn.Style(
		s.Padding(0),
		s.Overflow(s.Clip),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.BorderWidth(theme.BorderWidthBase),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			opt := initOpts
			if optsDyn {
				opt = readOpts()
			}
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
	ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
		if btn.Valid() {
			tok.ConfigureFocusRing(btn, false)
		}
	})

	var isLifted ui.Reader[bool]
	if state != nil {
		liftedRev := state.liftedSignal()
		isLifted = ui.NewMemo(func() bool {
			_ = liftedRev.Get()
			it := initItem
			if itemDyn {
				it = readItem()
			}
			trig := resolveTrigger(it)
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
		var imgEl *ui.ImageElement
		if itemDyn {
			imgEl = ui.Image(func() ui.ImageSource { return readItem().Image }).Fit(initOpts.Fit)
		} else {
			switch src := initItem.Image.(type) {
			case *ui.Bitmap:
				imgEl = ui.Image(src).Fit(initOpts.Fit)
			case *ui.SVG:
				imgEl = ui.Image(src).Fit(initOpts.Fit)
			default:
				imgEl = ui.Image(func() ui.ImageSource { return initItem.Image }).Fit(initOpts.Fit)
			}
		}
		if optsDyn {
			ui.Watch(func() ui.Fit {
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
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption }),
			s.TextColor(func() s.Color { return tokens.Get().Text.Muted }),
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

	btn.OnClick(func() {
		if state == nil || winHidden.Peek() || ownDisabled() || probe.DisabledNow() {
			return
		}
		it := initItem
		if itemDyn {
			it = readItem()
		}
		opt := initOpts
		if optsDyn {
			opt = readOpts()
		}
		openItem := it
		openItem.Trigger = boundTrigger
		req := state.Open(openItem)
		if opt.OnOpen != nil {
			opt.OnOpen(req)
		}
	})

	return btn
}
