package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveOverlayStyle = s.Of(s.Position(s.Absolute), s.Insets(0), s.ZIndex(10))

func bindAction(el ui.Element, action func()) {
	c := ui.Current()
	alive := mount.Alive()
	// A secondary press can transfer capture without canceling the previous
	// press. A focus move alone must not invalidate the click.
	var primary, transferred bool
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			primary, transferred = ev.Button == 0, false
		case ui.PointerRelease:
			transferred = ev.Button == 0 && !primary
			primary = false
			if transferred {
				c.Post(func() {
					if *alive {
						transferred = false
					}
				})
			}
		case ui.PointerCancel:
			primary, transferred = false, false
		}
	})
	el.OnKey(func(ui.KeyEvent) bool { transferred = false; return false })
	mount.BindGuardedClick(el, func() bool { return !transferred }, action)
}

func namePanel(panel ui.Element, title, desc prop.Text) {
	if title != nil {
		panel.Label(title)
	} else {
		panel.Label("")
	}
	mount.BindDescription(panel, desc)
}

type ownerDisabledReader struct {
	owner     ui.Element
	effDis    ui.Reader[bool]
	syncProbe ui.Element
}

func observeOwner(owner ui.Element) (ui.Reader[*theme.Tokens], ownerDisabledReader) {
	return paintutil.ObserveTheme(owner), ownerDisabledReader{
		owner:     owner,
		effDis:    paintutil.EffectiveDisabled(owner),
		syncProbe: paintutil.DisabledProbe(owner),
	}
}

// Get reports whether the surface owner is currently disabled.
func (r ownerDisabledReader) Get() bool {
	if !r.owner.Valid() {
		return true
	}
	if r.effDis != nil && r.effDis.Get() {
		return true
	}
	return paintutil.DisabledNow(r.owner, r.syncProbe)
}

// Peek reports whether the surface owner is currently disabled without subscribing.
func (r ownerDisabledReader) Peek() bool {
	if !r.owner.Valid() {
		return true
	}
	if r.effDis != nil && r.effDis.Peek() {
		return true
	}
	return paintutil.DisabledNow(r.owner, r.syncProbe)
}

// PanelHeaderOptions supplies optional content and actions for PanelHeader.
// Nil actions render no control. OnExpand must change the consumer's local
// presentation; OnClose only dismisses it.
type PanelHeaderOptions struct {
	Title    prop.Text
	Status   prop.Text
	Narrow   bool
	Expanded prop.Bool
	Actions  func()
	OnExpand func()
	OnClose  func()
}

// PanelHeader builds the shared 44 DIP header. Titles truncate visually;
// activating the title opens the full text for pointer and keyboard users.
// Actions precede expand/close.
func PanelHeader(o PanelHeaderOptions) ui.Element {
	c := ui.Current()

	row := ui.Row().Style(
		s.Height(44),
		s.NoShrink(true),
		s.Padding(0, 12),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0),
	)
	tokens := paintutil.ObserveTheme(row)
	row.Style(paintutil.BorderBase(tokens))

	row.Children(func() {
		show := ui.NewSignal(false)
		fullTitleLabel := func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "panelFullTitle", map[string]any{"title": prop.ReadText(o.Title)})
		}
		titleBtn := button.Button(fullTitleLabel, button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
			Content: func() {
				mount.Text(o.Title, s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Semibold))
			},
		}).Style(s.Grow(1), s.MinWidth(0), s.Height(32), s.Padding(0), s.Justify(s.Start)).
			HasPopup(ui.PopupDialog).Expanded(show)
		bindAction(titleBtn, func() { show.Set(!show.Peek()) })
		PopoverWith(titleBtn, show, PopoverOptions{Role: ui.RoleDialog, Label: o.Title}, func() {
			mount.Text(o.Title).Selectable()
		})

		mount.OptionalText(o.Status, paintutil.SecondaryCaption(tokens), s.SingleLine(true), s.MaxWidth(90))

		if o.Actions != nil {
			o.Actions()
		}

		applyNarrow := func(b ui.Element) {
			if o.Narrow {
				b.Style(s.Size(32, 32))
			}
		}

		if o.OnExpand != nil {
			expandLabel := func() string {
				key := "panelExpand"
				if prop.ReadBool(o.Expanded) {
					key = "panelRestore"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
			}
			var b ui.Element
			if o.Expanded != nil {
				b = button.Button(expandLabel, button.Options{
					Icon: func() *ui.SVG {
						if o.Expanded() {
							return icons.Minimize2()
						}
						return icons.Maximize2()
					},
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				})
			} else {
				b = button.IconButton(expandLabel, icons.Maximize2(), button.Style{Variant: button.Quiet, Size: button.Small})
			}
			bindAction(b.Description(expandLabel), o.OnExpand)
			applyNarrow(b)
		}
		if o.OnClose != nil {
			closeLabel := i18n.Live(c, "drawerClose")
			b := button.IconButton(closeLabel, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
				Description(closeLabel)
			bindAction(b, o.OnClose)
			applyNarrow(b)
		}
	})
	return row
}

// Options selects local dialog/drawer geometry for Surface. Narrow drawers and
// Expanded surfaces fill the viewport. Label names the dialog.
type Options struct {
	Label     prop.Text
	Drawer    bool
	Expanded  prop.Bool
	Configure func(panel ui.Element)
	OnDismiss func()
}

func ownedDialog(
	owner ui.Element,
	open *ui.Signal[bool],
	onDismiss func(),
	build func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction], requestDismiss func()),
) {
	if open == nil {
		return
	}
	c := ui.Current()
	tokens, ownerDis := observeOwner(owner)
	dirReader := mount.WatchDirection(c, owner)

	alive := mount.Alive()
	disabledAtInput := ui.NewSignal(false).OwnedWrite()
	available := func() bool {
		dis := ownerDis.Get()
		return !dis && !disabledAtInput.Get()
	}

	presence := overlay.NewPresence(open, available, onDismiss)
	requestDismiss := func() {
		presence.RequestDismiss()
	}

	ui.DialogBase(presence.Signal(), func(back, panel ui.Element) {
		disabledAtInput.Set(false)
		back.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown, ui.InputPointerUp:
				if ownerDis.Peek() {
					disabledAtInput.Set(true)
					c.Post(func() {
						if !*alive {
							return
						}
						disabledAtInput.Set(false)
						if open.Peek() && !ownerDis.Peek() {
							presence.Set(true)
						}
					})
				}
			}
		})
		mount.MirrorDirection(back, dirReader)
		build(back, panel, tokens, dirReader, requestDismiss)
	})
}

// Surface uses native DialogBase for modal focus, top-layer dismissal, and
// focus return. It only changes open; submission, cancellation, and persistence
// belong to the caller. Passing a nil open signal renders nothing safely.
func Surface(open *ui.Signal[bool], o Options, header, body, footer func(), scroll *ui.ScrollState) {
	owner := paintutil.InertOwner()
	if open == nil {
		return
	}
	c := ui.Current()
	winSize := c.Size()

	ownedDialog(owner, open, o.OnDismiss, func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction], _ func()) {
		if o.Drawer {
			back.Style(s.Align(s.End), s.Justify(s.Start), s.Background(func() s.Color { return tokens.Get().Surface.Scrim }))
		} else {
			back.Style(s.Align(s.Center), s.Justify(s.Center), s.Background(func() s.Color { return tokens.Get().Surface.Scrim }))
		}

		if o.Label != nil {
			panel.Label(o.Label)
		} else {
			panel.Label("")
		}
		panel.MaterialFunc(func() ui.Material {
			tok := tokens.Get()
			return tok.FloatingMaterialFor(tok.Surface.Overlay)
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := winSize.Get()
			w, h := sz.Width, sz.Height
			expanded := prop.ReadBool(o.Expanded)
			rtl := dir.Get() == ui.RightToLeft

			pw, ph := min(float32(560), max(0, w-24)), min(float32(620), max(0, h-24))
			full := expanded || (o.Drawer && w < 720)
			if o.Drawer {
				pw, ph = min(float32(460), w), h
			}
			if full {
				pw, ph = w, h
			}
			radius := tok.Radius.Panel
			if o.Drawer || full {
				radius = 0
			}
			base := s.Of(
				s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
				s.Direction(s.Vertical),
				s.Width(pw),
				s.Height(ph),
				s.MinWidth(0),
				s.Radius(radius),
				s.Shadow(s.BoxShadow{}),
			)
			if o.Drawer {
				return s.Of(base, drawerEdgeStyle(*tok, DrawerRight, pw < w, rtl))
			}
			bw := min(theme.BorderWidthBase, pw/2, ph/2)
			return s.Of(base, s.BorderWidth(bw), s.BorderColor(tok.Border.Base))
		}))
		if o.Configure != nil {
			o.Configure(panel)
		}

		if header != nil {
			header()
		}
		bodyScroll := ui.ScrollView().
			Style(s.Grow(1), s.MinHeight(0), s.Padding(20), s.Gap(theme.SpaceControl))
		if scroll != nil {
			bodyScroll.TrackScroll(scroll)
		}
		if body != nil {
			bodyScroll.Children(body)
		}
		if footer != nil {
			ui.Column().
				Style(
					s.NoShrink(true),
					s.Padding(12, 20),
					s.BorderWidth(1, 0, 0, 0),
					paintutil.BorderBase(tokens),
				).
				Children(footer)
		}
	})
}

// InfoCard is a neutral local disclosure container. Supply a native Collapsible
// or Accordion inside it; open, loading/error, and body data remain independent.
func InfoCard() ui.Element {
	return Card(CardInfo)
}

// CardKind selects the shared padding and border treatment of a Card.
// The zero value is CardInfo.
// These are the library's existing card roles, not arbitrary styling options.
// Keep their shared surface here and retain each role's established density.
type CardKind uint8

const (
	// CardInfo selects standard informational card density.
	CardInfo CardKind = iota
	// CardMedia selects 16-DIP media card padding.
	CardMedia
	// CardRequest selects 20-DIP request card padding.
	CardRequest
	// CardQuestion selects 20-DIP borderless question card styling.
	CardQuestion
)

// Card creates a themed column with padding for kind and a shared card radius.
// Question cards omit the border; the caller adds children to the returned element.
func Card(kind CardKind) ui.Element {
	padding := theme.SpaceControl
	switch kind {
	case CardMedia:
		padding = 16
	case CardRequest, CardQuestion:
		padding = 20
	}
	e := ui.Column().Style(s.Gap(theme.SpaceControl), s.Padding(padding))
	tokens := paintutil.ObserveTheme(e)
	if kind == CardQuestion {
		e.Style(paintutil.CardRadius(tokens), paintutil.SurfaceBase(tokens), s.Shadow(s.BoxShadow{}))
	} else {
		e.Style(paintutil.Panel(tokens))
	}
	return e
}
