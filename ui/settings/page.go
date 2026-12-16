package settings

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultPageMaxWidth float32 = 780

// PageOptions configures the top-level settings reading column.
// MaxWidth defaults to 780 DIPs when zero; pass a negative value to fill the
// parent width without a reading-width cap.
type PageOptions struct {
	// MaxWidth caps the reading column width in DIPs; zero defaults to 780 and negative values fill the parent width.
	MaxWidth float32
	// Gap sets vertical spacing between top-level blocks in DIPs; non-positive defaults to 24.
	Gap float32
}

// Page constrains settings content to a comfortable reading column while
// remaining fluid in narrow containers.
func Page(o PageOptions, body func()) ui.Element {
	gap := o.Gap
	if gap <= 0 {
		gap = 24
	}
	maxW := s.Px(defaultPageMaxWidth)
	if o.MaxWidth > 0 {
		maxW = s.Px(o.MaxWidth)
	} else if o.MaxWidth < 0 {
		maxW = s.Auto
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(gap),
		s.MaxWidth(maxW),
	).Children(func() {
		if body != nil {
			body()
		}
	})
}

// PageHeaderOptions configures a settings page title bar.
// BackLabel and OnBack add a leading breadcrumb back button and "/" separator
// before Title for drill-down sub-pages.
// Context displays concise active-entity metadata beside the title (for
// example the active account or profile). ContextSlot mounts an interactive
// control (such as an account or environment switcher) beside the title.
// Actions places page-level controls on the trailing edge. Disable the header
// by chaining .Disabled(...) on the returned element or an enclosing container.
type PageHeaderOptions struct {
	// BackLabel supplies the label for the leading drill-down back button when OnBack is set.
	BackLabel prop.Text
	// OnBack handles navigation back from a drill-down sub-page; nil omits the back control.
	OnBack func()
	// Title supplies the main page heading text.
	Title prop.Text
	// Context displays concise active-entity metadata beside Title.
	Context prop.Text
	// ContextSlot mounts an optional interactive control (such as a profile switcher) beside Title.
	ContextSlot func()
	// Description optionally supplies supporting copy beneath the heading row.
	Description prop.Text
	// Actions renders optional page-level controls aligned to the trailing edge.
	Actions func()
	// Divider adds bottom padding and a horizontal separator below the page header.
	Divider bool
}

// PageHeader renders the page title, optional drill-down back button, inline
// context summary, description, and trailing actions.
func PageHeader(o PageHeaderOptions) ui.Element {
	c := ui.Current()
	cWeak := weak.Make(c)

	root := ui.Column().DimDisabled(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(6),
	)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)

	if o.Divider {
		root.Style(
			s.Padding(0, 0, 16, 0),
			s.BorderWidth(0, 0, 1, 0),
			paintutil.BorderHairline(tokens),
		)
	}

	var dirReader ui.Reader[ui.Direction]
	if o.BackLabel != nil || o.OnBack != nil {
		dirReader = mount.WatchDirection(c, root)
	}

	var hasTitle *ui.Memo[bool]
	if o.Title != nil {
		hasTitle = ui.NewMemo(func() bool { return o.Title() != "" })
	}

	mountBack := func() {
		backTextFn := func() string {
			if l := prop.ReadText(o.BackLabel); l != "" {
				return l
			}
			return i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "floatingPanelBack", nil)
		}
		backIconFn := func() *ui.SVG {
			if dirReader != nil && dirReader.Get() == ui.RightToLeft {
				return icons.ChevronRight()
			}
			return icons.ChevronLeft()
		}
		backBtn := button.Button(backTextFn, button.Options{
			Icon: backIconFn,
			Style: button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			},
		})
		if o.OnBack != nil {
			blocked := mount.GuardSelfRelease(backBtn)
			backBtn.OnClick(func() {
				if blocked() {
					return
				}
				o.OnBack()
			})
		}
		if hasTitle != nil {
			ui.Show(hasTitle, func() {
				ui.Text("/").AccessHidden(true).Style(
					s.NoShrink(true),
					paintutil.LabelSize(tokens),
					paintutil.MutedText(tokens),
				)
			})
		}
	}

	return root.Children(func() {
		// MinHeight(28) keeps the header height identical whether a compact
		// trailing action (such as Reset all) is mounted or hidden.
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(28),
			s.Wrap(true),
			s.Gap(10),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		).Children(func() {
			ui.Row().Style(
				s.Grow(1),
				s.MinWidth(0),
				s.Wrap(true),
				s.Gap(10),
				s.Align(s.Center),
			).Children(func() {
				if o.OnBack != nil {
					mountBack()
				} else if o.BackLabel != nil {
					hasBack := ui.NewMemo(func() bool { return o.BackLabel() != "" })
					ui.Show(hasBack, mountBack)
				}

				if hasTitle != nil {
					ui.Show(hasTitle, func() {
						ui.Text(o.Title).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								ink := tok.Text.Primary
								if hostDisabled.Get() {
									ink = tok.Disabled.Text
								}
								return s.Of(
									tok.Typography.Attr(theme.TextHeading),
									s.TextColor(ink),
								)
							}),
						)
					})
				}

				if o.Context != nil {
					hasContext := ui.NewMemo(func() bool { return o.Context() != "" })
					ui.Show(hasContext, func() {
						tag.Tag(o.Context, tag.Options{
							Size: tag.Micro,
							Pill: true,
						}).Tooltip(o.Context).Style(
							s.Shrink(1),
							s.MinWidth(0),
							s.MaxWidth(s.Percent(100)),
						)
					})
				}

				if o.ContextSlot != nil {
					ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(o.ContextSlot)
				}
			})

			if o.Actions != nil {
				ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(o.Actions)
			}
		})

		mount.OptionalText(o.Description,
			s.LineHeight(1.5),
			paintutil.LabelSize(tokens),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if hostDisabled.Get() {
					return tok.Disabled.Text
				}
				return tok.Text.Tertiary
			}),
		)
	})
}

// PinnedStageOptions configures a live-preview stage paired with a scrollable
// settings body. When preview is non-nil and ViewportHeight > 0 or FillHeight
// is true, pinning keeps the preview fixed above an internal scroll region
// while unpinning releases the preview into the top of the scrolling flow so
// the full viewport is freed. When preview is nil or neither ViewportHeight nor
// FillHeight is set, PinnedStage renders in unbounded flow without an internal
// scroll container and hides the pin toggle.
//
// Pass a dedicated caller-owned ScrollState per page identity when the host
// needs to restore scroll position across page transitions; leaving Scroll nil
// allocates a per-mount ScrollState automatically. Disable the stage by
// chaining .Disabled(...) on the returned element or an enclosing container.
type PinnedStageOptions struct {
	// Title supplies the preview stage header heading.
	Title prop.Text
	// Status displays concise live summary text beside the stage header controls.
	Status prop.Text
	// HeaderExtra renders optional controls inside the stage header beside the pin toggle.
	HeaderExtra func()
	// Scroll supplies a caller-owned ScrollState for the bounded body; nil allocates mount-local scroll state.
	Scroll *ui.ScrollState
	// ViewportHeight fixes the bounded stage height in DIPs; zero leaves flow unbounded unless FillHeight is true.
	ViewportHeight float32
	// FillHeight stretches the bounded stage to fill its parent container's height.
	FillHeight bool
	// Gap sets vertical spacing between body items in DIPs; non-positive defaults to 22.
	Gap float32
	// PinLabel overrides the localized label for the Pin action.
	PinLabel prop.Text
	// UnpinLabel overrides the localized label for the Unpin action.
	UnpinLabel prop.Text
	// OnPinChange runs with the new pinned preference when the user toggles pinning.
	OnPinChange func(pinned bool)
}

const (
	stagePinned = 1
	stageFlow   = 2
)

// PinnedStage pairs a compact live preview with a settings body and a built-in
// pin/unpin toggle. Pass a caller-owned pinned *ui.Signal[bool] (defaulting to
// true keeps the preview fixed at the top until the user clicks to release it).
// If a tall preview would leave less than a usable body viewport while bounded,
// it falls back to scrolling flow automatically so settings controls stay
// reachable. The caller's pin preference applies again when enough space is
// available.
func PinnedStage(pinned *ui.Signal[bool], o PinnedStageOptions, preview, body func()) ui.Element {
	c := ui.Current()
	cWeak := weak.Make(c)

	cardHost, hasCardHost := activeCardPanelHost(c)
	inBoundedCard := hasCardHost && cardHost.bounded

	bounded := preview != nil && (o.ViewportHeight > 0 || o.FillHeight)
	canToggle := bounded && pinned != nil
	gap := o.Gap
	if gap <= 0 {
		gap = 22
	}

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0))
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)

	if !bounded {
		root.Style(s.Gap(gap), s.Height(s.Auto), s.MaxHeight(s.Auto), s.Shrink(0), s.MinHeight(s.Auto))
		return root.Children(func() {
			renderStageCard(stageCardConfig{
				cWeak:        cWeak,
				tokens:       tokens,
				hostDisabled: hostDisabled,
				o:            o,
				preview:      preview,
			})
			if body != nil {
				body()
			}
		})
	}

	scrollState := o.Scroll
	if scrollState == nil {
		scrollState = ui.NewScrollState()
	}

	root.Style(s.Gap(0), stageRootBoundStyle(o, inBoundedCard, cardHost))

	rootSize := root.Size()
	cardHeightSig := ui.NewSignal[float32](0).OwnedWrite()

	wantsPinMemo := ui.NewMemo(func() bool {
		if pinned != nil {
			return pinned.Get()
		}
		return true
	})

	effectivePinnedMemo := ui.NewMemo(func() bool {
		if !wantsPinMemo.Get() {
			return false
		}
		availH := rootSize.Get().Height
		if availH <= 0 {
			availH = o.ViewportHeight
		}
		cardH := cardHeightSig.Get()
		// Guard narrow/short bounded viewports: if the measured preview card leaves
		// less than 180 DIP (or consumes >58% of the stage height), fall back to
		// scrolling flow so controls below remain comfortably readable. Inside a
		// fit-height card, only evaluate this fallback when the panel actually
		// overflows (scrollState.MaxY() > 0.5) so short unclamped content never feeds
		// its own branch height back into the pin threshold.
		if (!inBoundedCard || scrollState.MaxY() > 0.5) && availH > 0 && cardH > 0 && (availH-cardH-14 < 180 || cardH > availH*0.58) {
			return false
		}
		return true
	})

	modeMemo := ui.NewMemo(func() int {
		if effectivePinnedMemo.Get() {
			return stagePinned
		}
		return stageFlow
	})

	elevatedMemo := ui.NewMemo(func() bool {
		return effectivePinnedMemo.Get() && scrollState.Y() > 2
	})

	alive := true
	var curPinBtn ui.Element
	refocusPin := false
	ui.OnCleanup(func() {
		alive = false
		curPinBtn = ui.Element{}
	})

	// Preserve keyboard focus across automatic pinned <-> flow resize transitions.
	prevMode := modeMemo.Peek()
	readers.WatchInt(modeMemo.Get, func(next, _ int) {
		if next != prevMode {
			if curPinBtn.Valid() && ui.Untrack(curPinBtn.Focused) {
				refocusPin = true
			}
			prevMode = next
		}
	})

	insetH, bottomPad := float32(2), float32(16)
	if inBoundedCard {
		insetH, bottomPad = cardHost.insetH, cardHost.insetH
	}
	scrollFlex := s.Of(s.Grow(1), s.Shrink(1))
	if inBoundedCard && o.FillHeight {
		scrollFlex = s.Of(s.Grow(0), s.Shrink(1))
	}

	mountCard := func(allowElevated bool) {
		renderStageCard(stageCardConfig{
			cWeak:        cWeak,
			tokens:       tokens,
			hostDisabled: hostDisabled,
			o:            o,
			preview:      preview,
			allowElev:    allowElevated,
			elevated:     elevatedMemo,
			measureH:     cardHeightSig,
			canToggle:    canToggle,
			wantsPin:     wantsPinMemo,
			effPinned:    effectivePinnedMemo,
			onToggle: func() {
				if pinned == nil {
					return
				}
				next := !pinned.Peek()
				refocusPin = true
				if !next {
					scrollState.ScrollTo(0, 0)
				}
				pinned.Set(next)
				if o.OnPinChange != nil {
					o.OnPinChange(next)
				}
			},
			onMountPin: func(btn ui.Element) {
				curPinBtn = btn
				if refocusPin {
					refocusPin = false
					targetBtn := btn
					if c := cWeak.Value(); c != nil {
						c.Post(func() {
							if alive && targetBtn.Valid() && !hostDisabled.Peek() {
								targetBtn.Focus()
								targetBtn.ScrollIntoView(ui.ScrollIntoViewOptions{})
							}
						})
					}
				}
			},
		})
	}

	return root.Children(func() {
		mount.KeyedInt(modeMemo.Get, func(mode int) {
			if mode == stagePinned {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.NoShrink(true),
					s.ZIndex(1),
					s.Padding(0, insetH, 8, insetH),
				).Children(func() {
					mountCard(true)
				})

				bodyScroll := ui.ScrollView().
					TrackScroll(scrollState).
					Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.MinHeight(0),
						scrollFlex,
					)
				ui.Watch(elevatedMemo.Get, func(_, _ bool) {
					if bodyScroll.Valid() {
						bodyScroll.Repaint()
					}
				})
				ui.OnCleanup(func() {
					bodyScroll = ui.Element{}
				})
				bodyScroll.DrawOver(func(pt *ui.Painter, r ui.Rect) {
					if r.W <= 0 || r.H <= 0 || !elevatedMemo.Peek() {
						return
					}
					fadeH := min(float32(22), r.H*0.28)
					if fadeH <= 0 {
						return
					}
					var fadeBg s.Color
					if hasCardHost && cardHost.sheetBg != nil {
						fadeBg = paintutil.Color(pt.Theme(), cardHost.sheetBg.Peek())
					} else {
						fadeBg = paintutil.Color(pt.Theme(), paintutil.PainterTokens(pt.Theme(), tokens.Peek()).Surface.Canvas)
					}
					pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: fadeH}, ui.LinearGradient{
						From:  fadeBg,
						To:    paintutil.TransparentOf(fadeBg),
						Angle: 180,
						Start: 0.22,
					}, 0)
				})
				bodyScroll.Children(func() {
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(gap),
						s.Padding(8, insetH, bottomPad, insetH),
					).Children(func() {
						if body != nil {
							body()
						}
					})
				})
				return
			}

			flowTopPad := float32(2)
			if inBoundedCard && o.FillHeight {
				// Ensure flow overhead (flowTopPad + gap) is never smaller than pinned
				// overhead (8 + 8 = 16) so an overflowing pinned stage cannot become
				// non-overflowing in flow mode and oscillate back.
				flowTopPad = max(flowTopPad, 16-gap)
			}
			ui.ScrollView().
				TrackScroll(scrollState).
				Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.MinHeight(0),
					scrollFlex,
				).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Gap(gap),
					s.Padding(flowTopPad, insetH, bottomPad, insetH),
				).Children(func() {
					mountCard(false)
					if body != nil {
						body()
					}
				})
			})
		})
	})
}

func stageRootBoundStyle(o PinnedStageOptions, inBoundedCard bool, cardHost cardPanelHost) s.Attr {
	if o.FillHeight {
		if inBoundedCard {
			// Inside a bounded SubNavStyleCard, fit content tightly up to the card's
			// remaining height instead of stretching short panels to the floor.
			return s.Of(
				s.Height(s.Auto),
				s.Shrink(1),
				s.MinHeight(0),
				s.MaxHeight(func() s.Length {
					if cardHost.maxPanelH != nil {
						if h := cardHost.maxPanelH.Get(); h > 0 {
							return s.Px(max(0, h-14))
						}
					}
					return s.Percent(100)
				}),
			)
		}
		return s.Of(s.Height(s.Fill), s.MinHeight(0), s.MaxHeight(s.Auto), s.Shrink(1))
	}
	return s.Of(s.Height(o.ViewportHeight), s.MinHeight(0), s.MaxHeight(s.Auto), s.Shrink(0))
}

type stageCardConfig struct {
	cWeak        weak.Pointer[ui.Context]
	tokens       ui.Reader[*theme.Tokens]
	hostDisabled *settingsDisabled
	o            PinnedStageOptions
	preview      func()
	allowElev    bool
	elevated     *ui.Memo[bool]
	measureH     *ui.Signal[float32]
	canToggle    bool
	wantsPin     *ui.Memo[bool]
	effPinned    *ui.Memo[bool]
	onToggle     func()
	onMountPin   func(ui.Element)
}

func renderStageCard(cfg stageCardConfig) {
	var panelStyle s.Attr
	if cfg.allowElev && cfg.elevated != nil {
		panelStyle = s.Dynamic(func() s.Attr {
			tok := cfg.tokens.Get()
			attrs := []s.Attr{tok.PanelStyle()}
			if cfg.elevated.Get() {
				attrs = append(attrs,
					s.Background(tok.Surface.Raised),
					s.BorderColor(tok.Border.FrameHover),
					tok.Shadow.Floating.Attr(),
				)
			}
			return s.Of(attrs...)
		})
	} else {
		panelStyle = paintutil.Panel(cfg.tokens)
	}

	card := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.NoShrink(true),
		s.Padding(12, 16, 14, 16),
		s.Gap(10),
		panelStyle,
	)

	if cfg.measureH != nil {
		cardSize := card.Size()
		readers.WatchFloat32(func() float32 {
			return cardSize.Get().Height
		}, func(h, _ float32) {
			if h > 0 {
				cfg.measureH.Set(h)
			}
		})
	}

	hasTitle := ui.NewMemo(func() bool { return prop.ReadText(cfg.o.Title) != "" })
	hasStatus := ui.NewMemo(func() bool { return prop.ReadText(cfg.o.Status) != "" })
	hasBothMeta := ui.NewMemo(func() bool { return hasTitle.Get() && hasStatus.Get() })
	hasMetaText := ui.NewMemo(func() bool { return hasTitle.Get() || hasStatus.Get() })
	hasHead := ui.NewMemo(func() bool {
		return hasMetaText.Get() || cfg.o.HeaderExtra != nil || cfg.canToggle
	})

	card.Children(func() {
		if cfg.o.Title != nil || cfg.o.Status != nil || cfg.o.HeaderExtra != nil || cfg.canToggle {
			ui.Show(hasHead, func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Wrap(true),
					s.Gap(8),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
				).Children(func() {
					ui.Row().Style(
						s.Grow(1),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Gap(6),
						s.Align(s.Center),
						s.Basis(func() s.Length {
							if hasMetaText.Get() {
								return s.Px(96)
							}
							return s.Auto
						}),
					).Children(func() {
						if cfg.o.Title != nil {
							ui.Show(hasTitle, func() {
								ui.Text(cfg.o.Title).Tooltip(cfg.o.Title).Style(
									s.Shrink(1),
									s.MinWidth(0),
									s.MaxWidth(s.Percent(100)),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.FontWeight(600),
									paintutil.CaptionSize(cfg.tokens),
									s.TextColor(func() s.Color {
										tok := cfg.tokens.Get()
										if cfg.hostDisabled.Get() {
											return tok.Disabled.Text
										}
										return tok.Text.Secondary
									}),
								)
							})
						}
						if cfg.o.Title != nil && cfg.o.Status != nil {
							ui.Show(hasBothMeta, func() {
								ui.Text("·").AccessHidden(true).Style(
									s.NoShrink(true),
									s.SingleLine(true),
									paintutil.Caption(cfg.tokens),
								)
							})
						}
						if cfg.o.Status != nil {
							ui.Show(hasStatus, func() {
								ui.Text(cfg.o.Status).Tooltip(cfg.o.Status).Style(
									s.MinWidth(0),
									s.SingleLine(true),
									s.Ellipsis("…"),
									s.FontWeight(500),
									s.FontFeatures("tnum"),
									s.FontSize(func() float32 { return cfg.tokens.Get().Typography.Caption - 0.5 }),
									s.TextColor(func() s.Color {
										tok := cfg.tokens.Get()
										if cfg.hostDisabled.Get() {
											return tok.Disabled.Text
										}
										return tok.Text.Tertiary
									}),
								)
							})
						}
					})

					if cfg.o.HeaderExtra != nil || cfg.canToggle {
						ui.Row().Style(
							s.NoShrink(true),
							s.MinWidth(0),
							s.MaxWidth(s.Percent(100)),
							s.Wrap(true),
							s.Gap(6),
							s.Align(s.Center),
						).Children(func() {
							if cfg.o.HeaderExtra != nil {
								cfg.o.HeaderExtra()
							}
							if cfg.canToggle {
								btn := renderPinToggle(cfg.cWeak, cfg.tokens, cfg.wantsPin, cfg.effPinned, cfg.o.PinLabel, cfg.o.UnpinLabel, cfg.onToggle)
								if cfg.onMountPin != nil {
									cfg.onMountPin(btn)
								}
							}
						})
					}
				})
			})
		}
		if cfg.preview != nil {
			cfg.preview()
		}
	})
}

func renderPinToggle(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	wantsPinMemo *ui.Memo[bool],
	pinnedMemo *ui.Memo[bool],
	pinLabel prop.Text,
	unpinLabel prop.Text,
	onToggle func(),
) ui.Element {
	shortLabelFn := func() string {
		loc := i18nui.ResolveLocaleIn(cWeak.Value())
		if pinnedMemo.Get() {
			return i18nui.TextFor(loc, "settingsPinnedShort", nil)
		}
		if wantsPinMemo.Get() {
			return i18nui.TextFor(loc, "settingsPinInFlow", nil)
		}
		return i18nui.TextFor(loc, "settingsPinShort", nil)
	}
	tipFn := func() string {
		loc := i18nui.ResolveLocaleIn(cWeak.Value())
		if pinnedMemo.Get() {
			if l := prop.ReadText(unpinLabel); l != "" {
				return l
			}
			return i18nui.TextFor(loc, "settingsUnpin", nil)
		}
		if wantsPinMemo.Get() {
			return i18nui.TextFor(loc, "settingsCancelAutoPin", nil)
		}
		if l := prop.ReadText(pinLabel); l != "" {
			return l
		}
		return i18nui.TextFor(loc, "settingsPin", nil)
	}
	iconFn := func() *ui.SVG {
		if pinnedMemo.Get() {
			return icons.Pin()
		}
		return icons.PinOff()
	}

	btn := button.Button(shortLabelFn, button.Options{
		Icon: iconFn,
		Style: button.Style{
			Size:     button.Mini,
			Variant:  button.Quiet,
			Selected: pinnedMemo.Get,
		},
	}).Label(tipFn).Tooltip(tipFn).Style(
		s.Height(22),
		s.Padding(0, 7),
		s.Gap(4),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			pinned := pinnedMemo.Get()
			wantsPin := wantsPinMemo.Get()
			baseAttrs := []s.Attr{
				s.Radius(tok.Radius.Control),
				s.FontSize(tok.Typography.Caption - 0.5),
				s.Cursor(s.CursorPointer),
			}
			if pinned {
				baseAttrs = append(baseAttrs,
					s.Background(tok.Selection.Surface),
					s.BorderColor(tok.Selection.Border),
					s.TextColor(tok.Selection.Text),
					s.Hover(s.Background(tok.Selection.SurfaceHover)),
					s.Pressed(s.Background(tok.Selection.SurfacePressed)),
				)
			} else {
				bg := s.Transparent
				if wantsPin {
					bg = tok.Action.Secondary
				}
				baseAttrs = append(baseAttrs,
					s.Background(bg),
					s.BorderColor(tok.Border.Control),
					s.TextColor(tok.Text.Secondary),
					s.Hover(
						s.Background(tok.Action.SecondaryHover),
						s.BorderColor(tok.Action.SecondaryBorderHover),
						s.TextColor(tok.Action.OnSecondary),
					),
					s.Pressed(
						s.Background(tok.Action.SecondaryPressed),
						s.BorderColor(tok.Action.SecondaryBorderPressed),
						s.TextColor(tok.Action.OnSecondary),
					),
				)
			}
			baseAttrs = append(baseAttrs, s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			))
			return s.Of(baseAttrs...)
		}),
	)

	blocked := mount.GuardSelfRelease(btn)
	btn.OnClick(func() {
		if blocked() {
			return
		}
		onToggle()
	})
	return btn
}
