package floatingpanel

import (
	"strconv"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/floatingpanelcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// mountAnchorTracker follows active anchor movement (including pure vertical Y
// movement and scroll containers) via an inert anchored tracker layer while open.
func mountAnchorTracker(
	c *ui.Context,
	st *State,
	alive *bool,
	openMemo *ui.Memo[bool],
	winHidden ui.Reader[bool],
	anchorMemo *ui.Memo[*Anchor],
	anchorRectSig *ui.Signal[ui.Rect],
) {
	type anchorTrack struct {
		el   ui.Element
		keys []string
	}
	tracked := ui.NewMemoFunc(func() *anchorTrack {
		if openMemo.Get() && !winHidden.Get() {
			if el := anchorMemo.Get().elementGet(); el.Valid() {
				return &anchorTrack{el: el, keys: []string{strconv.FormatUint(el.ID(), 10)}}
			}
		}
		return &anchorTrack{}
	}, func(a, b *anchorTrack) bool { return a.el == b.el })

	ui.For(func() []string { return tracked.Get().keys }, func(k string) string { return k }, func(string) {
		k := tracked.Peek()
		var postGen uint64
		var pending bool
		var pendingRect ui.Rect
		trackAlive := true
		ui.OnCleanup(func() {
			trackAlive = false
			pending = false
			postGen++
		})
		ui.AttachTo(k.el, ui.Placement{Side: ui.SideBottom, Offset: 0}, func(tracker ui.Element) {
			// A slight non-identity Pose on tracker ensures copyMoved does not skip
			// its probe child when k.el translates by whole device pixels, while
			// idle frames still hit paint reuse cleanly.
			tracker.Style(
				s.Width(1),
				s.Height(1),
				s.Pose(s.Transform{ScaleX: 0.999}),
			).PassThrough(true).IgnoreInput(true).AccessHidden(true)
			var probeChild ui.Element
			tracker.Children(func() {
				probeChild = ui.Box().
					Style(s.Width(1), s.Height(1)).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true)
			})
			if probeChild.Valid() {
				probeChild.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if !trackAlive || !st.core.IsOpen() || !k.el.Valid() {
						return
					}
					b := k.el.Bounds()
					if b == anchorRectSig.Peek() {
						if pending {
							pending = false
							postGen++
						}
						return
					}
					if pending && pendingRect == b {
						return
					}
					postGen++
					gen := postGen
					pending = true
					pendingRect = b
					c.Post(func() {
						if !trackAlive || !*alive || gen != postGen || !st.core.IsOpen() {
							return
						}
						pending = false
						if k.el.Valid() {
							cur := k.el.Bounds()
							if cur != anchorRectSig.Peek() {
								anchorRectSig.Set(cur)
							}
						}
					})
				})
			}
		})
	})
}

func mountPanelOverlay(
	d panelStateDeps,
	session overlaySessionKey,
	handles *panelOverlayHandles,
	flushedRelaySig *ui.Signal[bool],
	onLayerFocusLeave func(),
	openMemo *ui.Memo[bool],
	epochMemo *ui.Memo[uint64],
	anchorMemo *ui.Memo[*Anchor],
	anchorRectSig *ui.Signal[ui.Rect],
	panelHeightSig *ui.Signal[float32],
	winSize ui.Reader[ui.Size],
	winActive ui.Reader[bool],
	dirReader ui.Reader[ui.Direction],
	bodyScroll *ui.ScrollState,
	paintedGen *uint64,
	paintedEpoch *uint64,
	finishExit func(gen uint64),
) {
	c := d.c
	st := d.st
	alive := true

	openForSession := ui.NewMemo(func() bool {
		return openMemo.Get() && st.core.MatchesGeneration(session.openGen)
	})
	closedForSession := ui.NewMemo(func() bool {
		return !openForSession.Get()
	})
	inertExit := ui.NewMemo(func() bool {
		return closedForSession.Get() && !flushedRelaySig.Get()
	})

	layoutMemo := ui.NewMemoFunc(func() *floatingpanelcore.PanelLayout {
		sz := winSize.Get()
		measuredAnchor := anchorRectSig.Get()
		anchorRect := st.core.EffectiveAnchor(toCoreRect(measuredAnchor))
		rtl := dirReader.Get() == ui.RightToLeft
		return new(floatingpanelcore.ResolveLayout(floatingpanelcore.LayoutInput{
			WindowW:        sz.Width,
			WindowH:        sz.Height,
			RequestedWidth: d.opts.Width,
			MeasuredHeight: panelHeightSig.Get(),
			Anchor:         anchorRect,
			Placement:      toCorePlacement(d.opts.Placement),
			RTL:            rtl,
		}))
	}, func(a, b *floatingpanelcore.PanelLayout) bool { return *a == *b })

	initLayout := layoutMemo.Peek()
	firstOpenFrame := st.core.MarkEntered()
	st.core.RecordMorphOffset(initLayout.MorphDX, initLayout.MorphDY)
	initNoMotion := d.reducedMemo.Peek() || !winActive.Peek()

	initProgress := float32(1)
	if firstOpenFrame && !initNoMotion && openForSession.Peek() {
		initProgress = 0
	}
	backAnim := ui.NewAnimated(initProgress, backdropEnterAnim)
	cardAnim := ui.NewAnimated(initProgress, cardEnterAnim)
	exitingSig := ui.NewSignal(!openForSession.Peek())

	if initProgress == 0 {
		backAnim.Animate(1, backdropEnterAnim)
		cardAnim.Animate(1, cardEnterAnim)
	}

	ui.OnCleanup(func() {
		alive = false
		backAnim.Stop()
		cardAnim.Stop()
	})

	// Keep morph offsets updated while open so exit glides cleanly back toward
	// the latest anchor position.
	readers.WatchSnapshot(layoutMemo.Get, func(l, _ *floatingpanelcore.PanelLayout) {
		if alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
			st.core.RecordMorphOffset(l.MorphDX, l.MorphDY)
		}
	})

	// Drive entrance/exit pure-paint animations and reduced-motion/inactive snaps.
	motionInit := false
	readers.WatchInt(func() int {
		bits := 0
		if openForSession.Get() {
			bits |= 1
		}
		if d.reducedMemo.Get() || !winActive.Get() || flushedRelaySig.Get() {
			bits |= 2
		}
		return bits
	}, func(next, prev int) {
		if !alive {
			return
		}
		if !motionInit {
			motionInit = true
			return
		}
		open := next&1 != 0
		prevOpen := prev&1 != 0
		noMotion := next&2 != 0
		if open {
			exitingSig.Set(false)
			if noMotion {
				paintutil.Snap(backAnim, 1)
				paintutil.Snap(cardAnim, 1)
			}
			// Never replay entrance when reduced motion toggles off while already open.
			return
		}
		// Close started: snap immediately under reduced motion / inactive window, else glide out inertly.
		exitingSig.Set(true)
		if noMotion {
			paintutil.Snap(backAnim, 0)
			paintutil.Snap(cardAnim, 0)
			finishExit(session.openGen)
			return
		}
		if prevOpen {
			backAnim.Animate(0, panelExitAnim)
			cardAnim.Animate(0, panelExitAnim)
		}
	})

	isUnavailableNow := func() bool {
		if !alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
			return true
		}
		if d.ownerDisabledNow() {
			st.markOwnerUnavailable()
			return true
		}
		if a := anchorMemo.Peek(); a != nil && a.Valid() && a.disabledNow() {
			st.markAnchorLost()
			return true
		}
		return false
	}

	currentSession := func() (uint64, uint64, bool) {
		busy := false
		if d.text != nil {
			busy = readers.PeekBool(d.text.opts.Busy)
		}
		return st.core.OpenGeneration(), st.core.Epoch(), busy
	}

	dismiss := func() {
		if isUnavailableNow() {
			return
		}
		st.Dismiss()
	}

	overlayKey := "fp-overlay-" + strconv.FormatUint(session.keyToken, 10) + "-" + strconv.FormatUint(session.openGen, 10)
	overlay.Owner(overlayKey, func(layer ui.Element) {
		layer.PassThrough(flushedRelaySig.Get).
			AccessHidden(flushedRelaySig.Get).
			Style(s.Dynamic(func() s.Attr {
				if flushedRelaySig.Get() {
					return s.Of(s.Width(0), s.Height(0), s.Overflow(s.Clip), s.Opacity(0))
				}
				return s.Attr{}
			}))
		if onLayerFocusLeave != nil {
			layer.OnFocusLeave(onLayerFocusLeave)
		}
		if handles != nil {
			handles.layer = layer
			ui.OnCleanup(func() {
				if handles.layer == layer {
					handles.layer = ui.Element{}
				}
			})
		}
		// Re-verify owner, active anchor zero-frame availability, and session
		// before any overlay input reaches built-in or host-supplied controls.
		// Snapshot the active session on primary InputPointerDown before focus
		// blurs any in-panel helper that may synchronously replace the draft.
		var backdropPress backdropPressSnap
		var backdropPressSeq uint64
		mount.ObserveInput(layer, func(ev ui.InputEvent) {
			if flushedRelaySig.Peek() {
				return
			}
			switch ev.Kind {
			case ui.InputKeyDown:
				// Let layer.OnKey handle Escape so it consumes the key and
				// prevents the engine's Escape fallback from blurring FallbackFocus.
				if ev.Key == ui.KeyEscape {
					return
				}
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
				}
			case ui.InputPointerDown:
				backdropPressSeq++
				if ev.Button == 0 {
					backdropPress.gen, backdropPress.epoch, _ = currentSession()
					backdropPress.valid = true
				} else {
					backdropPress.valid = false
				}
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
				}
			case ui.InputPointerUp:
				if ev.Canceled {
					backdropPress.valid = false
				} else if ev.Button == 0 && backdropPress.valid {
					seq := backdropPressSeq
					c.Post(func() {
						if alive && backdropPressSeq == seq {
							backdropPress.valid = false
						}
					})
				}
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
				}
			case ui.InputText, ui.InputCommand:
				if isUnavailableNow() {
					if !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
						finishExit(session.openGen)
					}
				}
			}
		})

		// Mirror owner's scoped appearance into the overlay layer so buttons,
		// inputs, textareas, and spinners inside the panel inherit the exact tokens.
		theme.WithTokens(d.tokens, func() {
			// Separate modal marker whose Hidden binding flips layerModal off the
			// exact instant close begins, keeping dlg mounted for its inert exit.
			modalBox := ui.Box().
				Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Hidden(closedForSession.Get).
				Modal()
			if handles != nil {
				handles.modalBox = modalBox
				ui.OnCleanup(func() {
					if handles.modalBox == modalBox {
						handles.modalBox = ui.Element{}
					}
				})
			}

			back := ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Insets(0),
					s.Justify(s.Start),
					s.Align(s.Start),
					s.Background(func() s.Color {
						if d.opts.Backdrop != BackdropScrim {
							return s.Transparent
						}
						tok := d.tokens.Get()
						if layoutMemo.Get().HasAnchor {
							return tok.Surface.ScrimSubtle
						}
						return tok.Surface.Scrim
					}),
					s.Dynamic(func() s.Attr {
						if flushedRelaySig.Get() {
							return s.Of(s.Width(0), s.Height(0), s.Overflow(s.Clip))
						}
						return s.Attr{}
					}),
					ui.LiveOpacity(backAnim),
				).
				PassThrough(flushedRelaySig.Get).
				IgnoreInput(inertExit.Get).
				AccessHidden(closedForSession.Get)

			if d.opts.Backdrop == BackdropBlur {
				back.MaterialFunc(func() ui.Material {
					tok := d.tokens.Get()
					scrim := tok.Surface.Scrim
					if layoutMemo.Get().HasAnchor {
						scrim = tok.Surface.ScrimSubtle
					}
					// A fixed adopted palette can predate a system preference change.
					blur := !tok.ReduceTransparency && !paintutil.NativeTokens(nil, d.c.Preferences()).ReduceTransparency
					return backdropBlurMaterial{radius: backdropBlurRadius, tint: scrim, blur: blur}
				})
			}

			attachGuardedBackdropClick(back, isUnavailableNow, currentSession, &backdropPress, dismiss)

			// Escape key handler on the overlay layer (fires when focus is on a
			// helper/button or Panel body; inside TextPanel's editor, OnTextKey
			// intercepts Escape first to respect IME composition).
			layer.OnKey(func(k ui.KeyEvent) bool {
				if k.Key != ui.KeyEscape {
					return false
				}
				if !alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
					return false
				}
				if d.ownerDisabledNow() {
					st.markOwnerUnavailable()
					return true
				}
				if a := anchorMemo.Peek(); a != nil && a.Valid() && a.disabledNow() {
					st.markAnchorLost()
					return true
				}
				if k.Mods != 0 {
					return false
				}
				if *paintedGen != session.openGen {
					return true
				}
				if d.text != nil && *paintedEpoch != st.core.Epoch() {
					return true
				}
				st.Dismiss()
				return true
			})

			dlg := buildPanelDialog(c, d, session, &alive, closedForSession, inertExit, flushedRelaySig, layoutMemo, cardAnim, exitingSig, panelHeightSig, epochMemo, paintedGen, paintedEpoch, back)
			if !dlg.Valid() {
				return
			}

			chromeMemo := ui.NewMemoFunc(func() *floatingpanelcore.ChromeLayout {
				return new(floatingpanelcore.ResolveChromeLayout(floatingpanelcore.ChromeInput{
					HasTitle:        prop.ReadText(d.opts.Title) != "",
					HasSubtitle:     prop.ReadText(d.opts.Subtitle) != "",
					HasIcon:         d.opts.Icon != nil,
					ShowCloseButton: d.opts.ShowCloseButton,
					HasFooter:       d.footer != nil || d.text != nil,
					PanelWidth:      layoutMemo.Get().PanelW,
				}))
			}, func(a, b *floatingpanelcore.ChromeLayout) bool { return *a == *b })
			hasHeaderMemo := ui.NewMemo(func() bool { return chromeMemo.Get().HasHeader })

			bodyContent := d.body
			if d.text != nil {
				bodyContent = func() {
					renderTextPanelBody(d, session, openForSession, epochMemo, paintedGen, paintedEpoch, isUnavailableNow)
				}
			}
			footerContent := d.footer
			if d.text != nil {
				footerContent = func() {
					renderTextPanelFooter(d, session, isUnavailableNow, currentSession)
				}
			}

			dlg.Children(func() {
				ui.Show(hasHeaderMemo, func() {
					renderPanelHeader(d, chromeMemo, bodyScroll, isUnavailableNow, currentSession, dismiss)
				})

				if bodyContent != nil {
					ui.ScrollView().
						Key("fp-body").
						TrackScroll(bodyScroll).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Shrink(1),
							s.Gap(12),
							s.Dynamic(func() s.Attr {
								ch := chromeMemo.Get()
								return s.Padding(ch.BodyPaddingTop, 16, ch.BodyPaddingBottom, 16)
							}),
						).
						Children(bodyContent)
				}

				if footerContent != nil {
					overlaychrome.ActionFooter(
						d.tokens,
						func() float32 { return chromeMemo.Get().FooterPaddingHoriz },
						footerContent,
					).Key("fp-footer")
				}
			})
		}).PassThrough(flushedRelaySig.Get).Style(
			s.Position(s.Absolute),
			s.Insets(0),
			s.Background(s.Transparent),
			s.Dynamic(func() s.Attr {
				if flushedRelaySig.Get() {
					return s.Of(s.Width(0), s.Height(0), s.Overflow(s.Clip))
				}
				return s.Attr{}
			}),
		)
	})
}

func buildPanelDialog(
	c *ui.Context,
	d panelStateDeps,
	session overlaySessionKey,
	alive *bool,
	closedForSession *ui.Memo[bool],
	inertExit *ui.Memo[bool],
	flushedRelaySig *ui.Signal[bool],
	layoutMemo *ui.Memo[*floatingpanelcore.PanelLayout],
	cardAnim *ui.Animated,
	exitingSig *ui.Signal[bool],
	panelHeightSig *ui.Signal[float32],
	epochMemo *ui.Memo[uint64],
	paintedGen *uint64,
	paintedEpoch *uint64,
	back ui.Element,
) ui.Element {
	st := d.st
	var dlg ui.Element
	back.Children(func() {
		slot := ui.Column().
			Key("fp-position").
			PassThrough(true).
			IgnoreInput(inertExit.Get).
			AccessHidden(closedForSession.Get).
			Style(
				// ResolveLayout already places the panel in window coordinates.
				s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
				s.Dynamic(func() s.Attr {
					l := layoutMemo.Get()
					return s.Of(
						s.Margin(l.EdgeMarginY, 0, 0, l.PanelX),
						s.Width(l.PanelW),
						s.Height(l.MaxAvailH),
					)
				}),
			)

		slot.Children(func() {
			// Top spacer adapts reactively between centered, above, and below.
			ui.Box().
				PassThrough(true).
				Style(
					s.Shrink(1),
					s.MinHeight(0),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						switch {
						case !l.HasAnchor:
							return s.Grow(36)
						case l.PlaceAbove:
							return s.Grow(1)
						default:
							return s.Of(s.Grow(0), s.Height(l.TopGap))
						}
					}),
				)

			dlg = ui.Column().
				Role(ui.RoleDialog).
				PassThrough(flushedRelaySig.Get).
				IgnoreInput(inertExit.Get).
				AccessHidden(closedForSession.Get).
				MaterialFunc(func() ui.Material {
					return d.tokens.Get().FloatingMaterial()
				}).
				Style(
					s.MinWidth(0),
					s.Shrink(0),
					s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						tok := d.tokens.Get()
						return s.Of(
							tok.FloatingStyle(),
							s.BorderColor(tok.Border.Frame),
							s.Width(l.PanelW),
							s.MaxHeight(l.MaxAvailH),
						)
					}),
					ui.LivePose(func() s.Transform {
						p := cardAnim.Get()
						t := 1 - p
						if t <= 0 {
							return s.Transform{}
						}
						if exitingSig.Get() {
							ex, ey := st.core.ExitMorph()
							sc := 1 - 0.03*t
							return s.Transform{X: ex * t, Y: ey * t, ScaleX: sc, ScaleY: sc}
						}
						l := layoutMemo.Peek()
						sc := 1 - 0.04*t
						return s.Transform{X: l.MorphDX * t, Y: l.MorphDY * t, ScaleX: sc, ScaleY: sc}
					}),
					ui.LiveOpacity(cardAnim),
				)
			mount.BindLabel(dlg, d.opts.Title)
			mount.BindDescription(dlg, d.opts.Subtitle)
			// Absorb clicks on the card surface so they do not bubble to backdrop.
			dlg.OnClick(func() {})
			st.panelSlot.Bind(dlg)

			// Observe committed dialog height reactively so body height changes
			// flip placement without extra user input.
			dlgSize := dlg.Size()
			readers.WatchFloat32(func() float32 { return dlgSize.Get().Height }, func(h, _ float32) {
				if !*alive || !st.core.IsOpen() || !st.core.MatchesGeneration(session.openGen) {
					return
				}
				if h > 0 {
					st.core.RecordPanelHeight(h)
					if panelHeightSig.Peek() != h {
						panelHeightSig.Set(h)
					}
				}
			})

			// Passive paint marker recording the visible painted (gen, epoch).
			if paintMarker, ok := paintutil.PassiveCanvas(dlg, paintutil.ProbeStyle); ok {
				paintMarker.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if *alive && st.core.IsOpen() && st.core.MatchesGeneration(session.openGen) {
						*paintedGen = session.openGen
						*paintedEpoch = st.core.Epoch()
					}
				})
				epochInit := false
				ui.Watch(epochMemo.Get, func(_, _ uint64) {
					if !epochInit {
						epochInit = true
						return
					}
					if *alive && paintMarker.Valid() {
						paintMarker.Repaint()
					}
				})
			}

			if d.opts.Configure != nil {
				d.opts.Configure(dlg)
			}

			// Bottom spacer for centered / above placement.
			ui.Box().
				PassThrough(true).
				Style(
					s.Shrink(1),
					s.MinHeight(0),
					s.Dynamic(func() s.Attr {
						l := layoutMemo.Get()
						switch {
						case !l.HasAnchor:
							return s.Grow(64)
						case l.PlaceAbove:
							return s.Of(s.Grow(0), s.Height(l.BottomGap))
						default:
							return s.Of(s.Grow(0), s.Height(0))
						}
					}),
				)
		})
	})
	return dlg
}

func renderPanelHeader(
	d panelStateDeps,
	chromeMemo *ui.Memo[*floatingpanelcore.ChromeLayout],
	bodyScroll *ui.ScrollState,
	isUnavailableNow func() bool,
	currentSession func() (uint64, uint64, bool),
	dismiss func(),
) {
	c := d.c
	row := ui.Row().Style(
		s.Width(s.Fill),
		s.Shrink(0),
		s.Padding(14, 16, 10, 16),
		s.Gap(10),
		s.Dynamic(func() s.Attr {
			if chromeMemo.Get().AlignHeaderStart {
				return s.Align(s.Start)
			}
			return s.Align(s.Center)
		}),
	)

	// Draw subtle scroll divider under header only while body is scrolled.
	overlaychrome.ScrolledHairline(row, bodyScroll, d.tokens)

	row.Children(func() {
		if d.opts.Icon != nil {
			badge := ui.Box().
				Style(
					s.Shrink(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Dynamic(func() s.Attr {
						tok := d.tokens.Get()
						ch := chromeMemo.Get()
						boxRadius := tok.Radius.Control
						if ch.IconUseCardRadius {
							boxRadius = tok.Radius.Card
						}
						var marginAttr s.Attr
						if ch.IconTopMargin > 0 {
							marginAttr = s.Margin(ch.IconTopMargin, 0, 0, 0)
						}
						return s.Of(
							tok.InsetStyle(),
							s.Width(ch.IconBoxSize),
							s.Height(ch.IconBoxSize),
							s.Radius(boxRadius),
							marginAttr,
						)
					}),
				).
				AccessHidden(true)
			badge.Children(func() {
				ui.Icon(d.opts.Icon).Style(
					s.Dynamic(func() s.Attr {
						ch := chromeMemo.Get()
						tok := d.tokens.Get()
						return s.Of(
							s.Width(ch.IconSize),
							s.Height(ch.IconSize),
							s.TextColor(tok.Text.Secondary),
						)
					}),
				)
			})
		}

		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			if d.opts.Title != nil {
				hasTitle := ui.NewMemo(func() bool { return d.opts.Title() != "" })
				ui.Show(hasTitle, func() {
					ui.Text(d.opts.Title).Style(
						s.FontWeight(600),
						s.LineHeight(1.3),
						s.SingleLine(true),
						s.MinWidth(0),
						s.FontSize(func() float32 { return d.tokens.Get().Typography.Subheading - 1 }),
					)
				})
			}
			if d.opts.Subtitle != nil {
				hasSub := ui.NewMemo(func() bool { return d.opts.Subtitle() != "" })
				ui.Show(hasSub, func() {
					ui.Text(d.opts.Subtitle).Style(
						s.LineHeight(1.35),
						s.SingleLine(true),
						s.MinWidth(0),
						paintutil.Caption(d.tokens),
					)
				})
			}
		})

		if d.opts.ShowCloseButton {
			b := overlaychrome.CloseButton(c, "floatingPanelClose", nil).
				Key("fp-header-close").
				Style(
					s.Width(28),
					s.Height(28),
					paintutil.ControlRadius(d.tokens),
				)
			attachGuardedClick(b, isUnavailableNow, currentSession, false, nil, dismiss)
		}
	})
}

type backdropBlurMaterial struct {
	radius float32
	tint   s.Color
	blur   bool
}

// PaintMaterial paints the backdrop blur and composites the scrim tint over box.
func (m backdropBlurMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if m.blur {
		glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	}
	tint := m.tint
	if pt := p.Theme(); pt != nil && tint.Themed() {
		tint = pt.Resolve(tint)
	}
	if tint.A > 0 {
		p.FillRadii(box, radii, tint)
	}
}
