package surface

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func bindAction(el ui.Element, action func()) {
	mount.BindGuardedClick(el, nil, action)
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
	owner       ui.Element
	gate        *overlay.AvailabilityGate
	syncProbe   ui.Element
	requireView bool
	shown       ui.Reader[bool]
}

func observeOwner(owner ui.Element) (ui.Reader[*theme.Tokens], *ownerDisabledReader) {
	return paintutil.ObserveTheme(owner), &ownerDisabledReader{
		owner:     owner,
		gate:      overlay.TrackAvailability(owner, nil, nil),
		syncProbe: paintutil.DisabledProbe(owner),
	}
}

func (r *ownerDisabledReader) blocked(a overlay.Availability) bool {
	return !r.owner.Valid() || a.Disabled || paintutil.DisabledNow(r.owner, r.syncProbe) ||
		!a.BeforeLayout && (r.requireView && !a.InView || r.shown != nil && !r.shown.Peek())
}

// Get reports whether the surface owner is currently unavailable.
func (r *ownerDisabledReader) Get() bool {
	if r.shown != nil {
		_ = r.shown.Get()
	}
	return r.blocked(r.gate.Get())
}

// Peek reports whether the surface owner is currently disabled without subscribing.
func (r *ownerDisabledReader) Peek() bool {
	a := r.gate.Peek()
	return r.blocked(a) || r.requireView && (a.Unpainted || a.BeforeLayout)
}

// PanelHeaderOptions supplies optional content and actions for PanelHeader.
// Nil actions render no control. OnExpand must change the consumer's local
// presentation; OnClose only dismisses it.
type PanelHeaderOptions struct {
	// Title sets the header heading text; clicking an ellipsized title opens a popover showing the full text.
	Title prop.Text
	// Status optionally displays concise single-line secondary status text beside Title.
	Status prop.Text
	// Narrow sizes header expand and close icon buttons to compact 32x32 DIP hit targets.
	Narrow bool
	// Expanded indicates whether the surface is currently expanded, toggling the expand button icon and label.
	Expanded prop.Bool
	// Actions optionally renders custom controls immediately before the expand and close buttons.
	Actions func()
	// OnExpand renders the expand/restore button when non-nil and runs on activation.
	OnExpand func()
	// OnClose renders the close button when non-nil and runs on activation.
	OnClose func()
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
		ui.Show(func() bool { return prop.ReadText(o.Title) != "" }, func() {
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

		}, func() { ui.Spacer() })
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
	// Label sets the accessible name of the modal dialog surface.
	Label prop.Text
	// Drawer anchors the surface to the trailing window edge (460 DIP wide, or full viewport below 720 DIP).
	Drawer bool
	// Expanded expands the surface to fill the viewport at any window width when true.
	Expanded prop.Bool
	// Configure optionally customizes the mounted dialog panel element at each opening.
	Configure func(panel ui.Element)
	// OnDismiss runs after user-initiated dismissal (Escape or backdrop press) sets open to false.
	OnDismiss func()
}

// Suspend the layer during capture so the same input cannot reach a child
// after its owner becomes unavailable. Keep the host's open intent intact.
func guardInput(layer ui.Element, blocked *ui.Signal[bool], unavailable func() bool) {
	c := ui.Current()
	// Presence observes this signal and rechecks the current owner on release.
	release := func() { blocked.Set(false) }
	mount.ObserveInput(layer, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown, ui.InputPointerUp:
			if unavailable() {
				blocked.Set(true)
				c.Post(release)
			}
		}
	})
}

// A modal belongs to the route even when its declaration scrolls out
// of view. Ignore viewport and scroll clipping while tracking Hidden.
func (r *ownerDisabledReader) trackVisibility() {
	r.owner.Style(paintutil.ProbeStyle, s.Size(s.Auto))
	r.shown = r.owner.InView(ui.InViewOptions{Margin: s.Pad(math.MaxFloat32 / 4)})
}

// Let presence retire the layer when its owner disappears. A layer
// attached to a hidden ancestor would blur and commit its focused input
// before the owner can unmount the body.
func mountDialog(open *ui.Signal[bool], tokens ui.Reader[*theme.Tokens], build func(ui.Element, ui.Element)) {
	c := ui.Current()
	scope := theme.TokensOf()
	c.Root().Children(func() {
		// Distinct scopes can share today's colors and diverge later.
		if readers.Same(scope, theme.TokensOf()) {
			ui.DialogBase(open, build)
			return
		}
		ui.DialogBase(open, func(back, panel ui.Element) {
			theme.WithTokens(tokens, func() {
				build(back, panel)
			}).Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Background(s.Transparent))
		})
	})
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
	ownerDis.trackVisibility()
	dirReader := mount.WatchDirection(c, owner)

	disabledAtInput := ui.NewSignal(false).OwnedWrite()
	available := func() bool {
		return !disabledAtInput.Get() && !ownerDis.Get()
	}

	presence := overlay.NewPresence(open, available, onDismiss)
	requestDismiss := func() {
		presence.RequestDismiss()
	}

	mountDialog(presence.Signal(), tokens, func(back, panel ui.Element) {
		guardInput(back, disabledAtInput, func() bool { return ownerDis.Peek() })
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

		// Budget the fixed regions first so short windows retain reachable actions.
		height := func() float32 {
			h := winSize.Get().Height
			if o.Drawer || prop.ReadBool(o.Expanded) {
				return max(0, h-2)
			}
			return max(0, min(h-24, 620)-2)
		}
		if header != nil {
			ui.ScrollView().Style(s.NoShrink(true), s.MaxHeight(func() float32 {
				limit, _, _ := modalHeightBudget(height(), 0, body != nil, footer != nil)
				return limit
			})).Children(header)
		}
		bodyScroll := ui.ScrollView().
			Style(s.Grow(1), s.MinHeight(0), s.Dynamic(func() s.Attr { return s.Padding(min(20, max(0, (height()-128)/2)), 20) }), s.Gap(theme.SpaceControl))
		if scroll != nil {
			bodyScroll.TrackScroll(scroll)
		}
		if body != nil {
			bodyScroll.Children(body)
		}
		if footer != nil {
			ui.ScrollView().
				Style(s.NoShrink(true), s.MaxHeight(func() float32 {
					_, limit, _ := modalHeightBudget(height(), 0, body != nil, true)
					return limit
				}),
					s.Dynamic(func() s.Attr { return s.Padding(min(12, max(0, (height()-112)/2)), 20) }),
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
