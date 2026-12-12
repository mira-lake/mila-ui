package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const defaultPageMaxWidth float32 = 780

// PageOptions configures the top-level settings reading column.
// MaxWidth defaults to 780 DIPs when zero; pass a negative value to fill the
// parent width without a reading-width cap. Optional *Func fields override
// their static counterparts reactively when non-nil.
type PageOptions struct {
	MaxWidth     float32
	MaxWidthFunc func() float32
	Gap          float32
	GapFunc      func() float32
}

// Page constrains settings content to a comfortable reading column while
// remaining fluid in narrow containers.
func Page(o PageOptions, body func()) ui.Element {
	readMaxW := readers.Value(o.MaxWidth, o.MaxWidthFunc)
	readGap := readers.Value(o.Gap, o.GapFunc)

	col := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(func() float32 {
			if g := readGap(); g > 0 {
				return g
			}
			return 24
		}),
		s.MaxWidth(func() s.Length {
			mw := readMaxW()
			if mw == 0 {
				return s.Px(defaultPageMaxWidth)
			}
			if mw > 0 {
				return s.Px(mw)
			}
			return s.Auto
		}),
	)
	return col.Children(func() {
		if body != nil {
			body()
		}
	})
}

// PageHeaderOptions configures a settings page title bar.
// BackLabel and OnBack add a leading breadcrumb back button and "/" separator
// before Title for drill-down sub-pages.
// Context displays concise static active-entity metadata beside the title (for
// example the active account or profile). ContextSlot mounts an interactive
// control (such as an account or environment switcher) beside the title.
// Actions places page-level controls on the trailing edge. Optional *Func
// fields override their static counterparts reactively when non-nil.
type PageHeaderOptions struct {
	BackLabel        string
	BackLabelFunc    func() string
	OnBack           func()
	Title            string
	TitleFunc        func() string
	Context          string
	ContextFunc      func() string
	ContextSlot      func()
	Description      string
	DescriptionFunc  func() string
	Actions          func()
	Divider          bool
	DividerFunc      func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

// PageHeader renders the page title, optional drill-down back button, inline
// context summary, description, and trailing actions.
func PageHeader(o PageHeaderOptions) ui.Element {
	c := ui.Current()
	readBackLabel := readers.Value(o.BackLabel, o.BackLabelFunc)
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readContext := readers.Value(o.Context, o.ContextFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readDivider := readers.Value(o.Divider, o.DividerFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	root := ui.Column().DimDisabled(false).Style(s.Width(s.Fill), s.MinWidth(0))
	probe := attachHostProbe(root, ownDisabled.Get)
	tokens := probe.Tokens()
	dirMemo := probe.Direction()
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.AncestorDisabled().Get()
	})
	root.AccessDisabled(hostDisabled)

	showBackMemo := ui.NewMemo(func() bool {
		return readBackLabel() != "" || o.OnBack != nil
	})
	hasTitleMemo := ui.NewMemo(func() bool { return readTitle() != "" })
	hasContextMemo := ui.NewMemo(func() bool { return readContext() != "" })
	hasDescMemo := ui.NewMemo(func() bool { return readDesc() != "" })

	root.Children(func() {
		col := ui.Column().
			Disabled(ownDisabled).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(6),
				s.Dynamic(func() s.Attr {
					if !readDivider() {
						return s.Of(s.Padding(0), s.BorderWidth(0))
					}
					tok := tokens.Get()
					return s.Of(
						s.Padding(0, 0, 16, 0),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(tok.Border.Hairline),
					)
				}),
			)
		col.Children(func() {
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
					ui.Show(showBackMemo, func() {
						backTextFn := func() string {
							if l := readBackLabel(); l != "" {
								return l
							}
							return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "floatingPanelBack", nil)
						}
						backIconFn := func() *ui.SVG {
							if dirMemo.Get() == ui.RightToLeft {
								return icons.ChevronRight()
							}
							return icons.ChevronLeft()
						}
						backBtn := button.Button(backTextFn, button.Options{
							IconFunc: backIconFn,
							Style: button.Style{
								Variant:          button.Quiet,
								Size:             button.Small,
								DisabledFunc:     ownDisabled.Get,
								ReduceMotionFunc: reduced.Get,
							},
						})
						guard := attachPressReleaseGuard(backBtn, probe, hostDisabled.Peek, nil)
						if o.OnBack != nil {
							backBtn.OnClick(func() {
								if !guard.AllowClick() {
									return
								}
								o.OnBack()
							})
						}
						ui.Show(hasTitleMemo, func() {
							ui.Text("/").AccessHidden(true).Style(
								s.NoShrink(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Label), s.TextColor(tok.Text.Muted))
								}),
							)
						})
					})

					ui.Show(hasTitleMemo, func() {
						ui.Text(readTitle).Style(
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									tok.Typography.Attr(theme.TextHeading),
									s.TextColor(tok.Text.Primary),
									s.Disabled(s.TextColor(tok.Disabled.Text)),
								)
							}),
						)
					})

					ui.Show(hasContextMemo, func() {
						tag.Tag(readContext, tag.Options{
							Size:         tag.TagMicro,
							Pill:         true,
							DisabledFunc: ownDisabled.Get,
						}).Tooltip(readContext).Style(
							s.Shrink(1),
							s.MinWidth(0),
							s.MaxWidth(s.Percent(100)),
						)
					})

					if o.ContextSlot != nil {
						ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(o.ContextSlot)
					}
				})

				if o.Actions != nil {
					ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(o.Actions)
				}
			})

			ui.Show(hasDescMemo, func() {
				ui.Text(readDesc).Style(
					s.LineHeight(1.5),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(
							s.FontSize(tok.Typography.Label),
							s.TextColor(tok.Text.Tertiary),
							s.Disabled(s.TextColor(tok.Disabled.Text)),
						)
					}),
				)
			})
		})
	})

	return root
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
// allocates a per-mount ScrollState automatically. Optional *Func fields
// override their static counterparts reactively when non-nil.
type PinnedStageOptions struct {
	PinnedFunc         func() *ui.Signal[bool]
	Title              string
	TitleFunc          func() string
	Status             string
	StatusFunc         func() string
	HeaderExtra        func()
	Scroll             *ui.ScrollState
	ViewportHeight     float32
	ViewportHeightFunc func() float32
	FillHeight         bool
	FillHeightFunc     func() bool
	Gap                float32
	GapFunc            func() float32
	PinLabel           string
	PinLabelFunc       func() string
	UnpinLabel         string
	UnpinLabelFunc     func() string
	Disabled           bool
	DisabledFunc       func() bool
	ReduceMotion       bool
	ReduceMotionFunc   func() bool
	OnPinChange        func(pinned bool)
}

type stageLayoutMode uint8

const (
	stageUnbounded stageLayoutMode = iota
	stagePinned
	stageFlow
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
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readStatus := readers.Value(o.Status, o.StatusFunc)
	readVH := readers.Value(o.ViewportHeight, o.ViewportHeightFunc)
	readFillH := readers.Value(o.FillHeight, o.FillHeightFunc)
	readGap := readers.Value(o.Gap, o.GapFunc)
	readPinLabel := readers.Value(o.PinLabel, o.PinLabelFunc)
	readUnpinLabel := readers.Value(o.UnpinLabel, o.UnpinLabelFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)

	activePinnedSig := ui.NewMemo(func() *ui.Signal[bool] {
		if o.PinnedFunc != nil {
			return o.PinnedFunc()
		}
		return pinned
	})

	cardHost, hasCardHost := activeCardPanelHost(c)
	inBoundedCardMemo := ui.NewMemo(func() bool {
		return hasCardHost && cardHost.bounded != nil && cardHost.bounded.Get()
	})
	scrollState := o.Scroll
	if scrollState == nil {
		scrollState = ui.NewScrollState()
	}

	boundedMemo := ui.NewMemo(func() bool {
		return preview != nil && (readVH() > 0 || readFillH())
	})
	canToggleMemo := ui.NewMemo(func() bool {
		return boundedMemo.Get() && activePinnedSig.Get() != nil
	})
	wantsPinMemo := ui.NewMemo(func() bool {
		if sig := activePinnedSig.Get(); sig != nil {
			return sig.Get()
		}
		return true
	})
	gapMemo := ui.NewMemo(func() float32 {
		if g := readGap(); g > 0 {
			return g
		}
		return 22
	})

	root := ui.Column().DimDisabled(false).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(0),
		s.Dynamic(func() s.Attr {
			if !boundedMemo.Get() {
				return s.Of(s.Height(s.Auto), s.MaxHeight(s.Auto), s.Shrink(0), s.MinHeight(s.Auto))
			}
			if readFillH() {
				if inBoundedCardMemo.Get() {
					// Inside a bounded SubNavStyleCard, fit content tightly up to the card's
					// remaining height instead of stretching short panels to the floor.
					maxH := s.Percent(100)
					if cardHost.maxPanelH != nil {
						if h := cardHost.maxPanelH.Get(); h > 0 {
							maxH = s.Px(max(0, h-14))
						}
					}
					return s.Of(s.Height(s.Auto), s.Shrink(1), s.MinHeight(0), s.MaxHeight(maxH))
				}
				return s.Of(s.Height(s.Fill), s.MinHeight(0), s.MaxHeight(s.Auto), s.Shrink(1))
			}
			if vh := readVH(); vh > 0 {
				return s.Of(s.Height(vh), s.MinHeight(0), s.MaxHeight(s.Auto), s.Shrink(0))
			}
			return s.Of(s.Height(s.Auto), s.MaxHeight(s.Auto))
		}),
	)

	probe := attachHostProbe(root, ownDisabled.Get)
	tokens := probe.Tokens()
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.AncestorDisabled().Get()
	})
	root.AccessDisabled(hostDisabled)

	rootSize := root.Size()
	cardHeightSig := ui.NewSignal[float32](0)

	effectivePinnedMemo := ui.NewMemo(func() bool {
		if !boundedMemo.Get() || !wantsPinMemo.Get() {
			return false
		}
		availH := rootSize.Get().Height
		if availH <= 0 {
			availH = readVH()
		}
		cardH := cardHeightSig.Get()
		// Guard narrow/short bounded viewports: if the measured preview card leaves
		// less than 180 DIP (or consumes >58% of the stage height), fall back to
		// scrolling flow so controls below remain comfortably readable. Inside a
		// fit-height card, only evaluate this fallback when the panel actually
		// overflows (scrollState.MaxY() > 0.5) so short unclamped content never feeds
		// its own branch height back into the pin threshold.
		if (!inBoundedCardMemo.Get() || scrollState.MaxY() > 0.5) && availH > 0 && cardH > 0 && (availH-cardH-14 < 180 || cardH > availH*0.58) {
			return false
		}
		return true
	})

	modeMemo := ui.NewMemo(func() stageLayoutMode {
		if !boundedMemo.Get() {
			return stageUnbounded
		}
		if effectivePinnedMemo.Get() {
			return stagePinned
		}
		return stageFlow
	})

	elevatedMemo := ui.NewMemo(func() bool {
		return effectivePinnedMemo.Get() && scrollState.Y() > 2
	})

	var curPinBtn ui.Element
	refocusPin := false

	renderStageCard := func(allowElevated bool) {
		card := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.NoShrink(true),
			s.Padding(12, 16, 14, 16),
			s.Gap(10),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				attrs := []s.Attr{tok.PanelStyle()}
				if allowElevated && elevatedMemo.Get() {
					if !tok.Traits.StrokeElevation {
						attrs = append(attrs, s.Background(tok.Surface.Raised), s.BorderColor(tok.Border.Base))
					}
					if !tok.Traits.SuppressShadows {
						attrs = append(attrs, tok.Shadow.Floating.Attr())
					}
				}
				return s.Of(attrs...)
			}),
		)

		cardSize := card.Size()
		ui.Watch(cardSize.Get, func(sz, _ ui.Size) {
			if sz.Height > 0 {
				cardHeightSig.Set(sz.Height)
			}
		})

		hasTitleMemo := ui.NewMemo(func() bool { return readTitle() != "" })
		hasStatusMemo := ui.NewMemo(func() bool { return readStatus() != "" })
		hasBothMetaMemo := ui.NewMemo(func() bool { return hasTitleMemo.Get() && hasStatusMemo.Get() })
		hasMetaTextMemo := ui.NewMemo(func() bool { return hasTitleMemo.Get() || hasStatusMemo.Get() })
		hasHeadMemo := ui.NewMemo(func() bool {
			return hasMetaTextMemo.Get() || o.HeaderExtra != nil || canToggleMemo.Get()
		})

		card.Children(func() {
			ui.Show(hasHeadMemo, func() {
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
						s.Dynamic(func() s.Attr {
							if hasMetaTextMemo.Get() {
								return s.Basis(96)
							}
							return s.Basis(s.Auto)
						}),
					).Children(func() {
						ui.Show(hasTitleMemo, func() {
							ui.Text(readTitle).Tooltip(readTitle).Style(
								s.Shrink(1),
								s.MinWidth(0),
								s.MaxWidth(s.Percent(100)),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.FontWeight(600),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(
										s.FontSize(tok.Typography.Caption),
										s.TextColor(tok.Text.Secondary),
										s.Disabled(s.TextColor(tok.Disabled.Text)),
									)
								}),
							)
						})
						ui.Show(hasBothMetaMemo, func() {
							ui.Text("·").AccessHidden(true).Style(
								s.NoShrink(true),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
								}),
							)
						})
						ui.Show(hasStatusMemo, func() {
							ui.Text(readStatus).Tooltip(readStatus).Style(
								s.MinWidth(0),
								s.SingleLine(true),
								s.Ellipsis("…"),
								s.FontWeight(500),
								s.FontFeatures("tnum"),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									return s.Of(
										s.FontSize(tok.Typography.Caption-0.5),
										s.TextColor(tok.Text.Tertiary),
										s.Disabled(s.TextColor(tok.Disabled.Text)),
									)
								}),
							)
						})
					})

					ui.Row().Style(
						s.NoShrink(true),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
						s.Wrap(true),
						s.Gap(6),
						s.Align(s.Center),
					).Children(func() {
						if o.HeaderExtra != nil {
							o.HeaderExtra()
						}
						ui.Show(canToggleMemo, func() {
							btn := renderPinToggle(c, probe, tokens, wantsPinMemo, effectivePinnedMemo, readPinLabel, readUnpinLabel, ownDisabled, hostDisabled, reduced, func() any {
								return activePinnedSig.Peek()
							}, func() {
								sig := activePinnedSig.Peek()
								if sig == nil {
									return
								}
								next := !sig.Peek()
								refocusPin = true
								if !next {
									scrollState.ScrollTo(0, 0)
								}
								sig.Set(next)
								if o.OnPinChange != nil {
									o.OnPinChange(next)
								}
							})
							curPinBtn = btn
							if refocusPin {
								refocusPin = false
								targetBtn := btn
								c.Post(func() {
									if targetBtn.Valid() && !probe.SyncDisabled() && !hostDisabled.Peek() {
										targetBtn.Focus()
										targetBtn.ScrollIntoView(ui.ScrollIntoViewOptions{})
									}
								})
							}
						})
					})
				})
			})
			if preview != nil {
				preview()
			}
		})
	}

	// Preserve keyboard focus across automatic pinned <-> flow resize transitions.
	prevMode := ui.Untrack(modeMemo.Get)
	readers.WatchSnapshot(modeMemo.Get, func(next, _ stageLayoutMode) {
		if next != prevMode {
			if curPinBtn.Valid() && ui.Untrack(curPinBtn.Focused) {
				refocusPin = true
			}
			prevMode = next
		}
	})

	insetMetrics := func() (float32, float32) {
		if inBoundedCardMemo.Get() {
			return cardHost.insetH, cardHost.insetH
		}
		return 2, 16
	}

	root.Children(func() {
		ui.Column().
			Disabled(ownDisabled).
			DimDisabled(false).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(0),
				s.Dynamic(func() s.Attr {
					if !boundedMemo.Get() {
						return s.Of(s.Grow(0), s.Shrink(0), s.MinHeight(s.Auto))
					}
					if inBoundedCardMemo.Get() && readFillH() {
						return s.Of(s.Grow(0), s.Shrink(1), s.MinHeight(0))
					}
					return s.Of(s.Grow(1), s.Shrink(1), s.MinHeight(0))
				}),
			).Children(func() {
			mount.Keyed(modeMemo.Get, func(mode stageLayoutMode) {
				switch mode {
				case stageUnbounded:
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.Gap(gapMemo),
					).Children(func() {
						renderStageCard(false)
						if body != nil {
							body()
						}
					})
				case stagePinned:
					ui.Column().Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.NoShrink(true),
						s.ZIndex(1),
						s.Dynamic(func() s.Attr {
							insetH, _ := insetMetrics()
							return s.Padding(0, insetH, 8, insetH)
						}),
					).Children(func() {
						renderStageCard(true)
					})

					bodyScroll := ui.ScrollView().
						TrackScroll(scrollState).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Dynamic(func() s.Attr {
								if inBoundedCardMemo.Get() && readFillH() {
									return s.Of(s.Grow(0), s.Shrink(1))
								}
								return s.Of(s.Grow(1), s.Shrink(1))
							}),
						)
					ui.Watch(elevatedMemo.Get, func(_, _ bool) {
						if bodyScroll.Valid() {
							bodyScroll.Repaint()
						}
					})
					bodyScroll.DrawOver(func(pt *ui.Painter, r ui.Rect) {
						if !elevatedMemo.Peek() {
							return
						}
						fadeH := min(float32(22), r.H*0.28)
						if fadeH <= 0 || r.W <= 0 {
							return
						}
						var fadeBg s.Color
						if hasCardHost && cardHost.sheetBg != nil {
							fadeBg = resolveColor(pt, cardHost.sheetBg.Peek())
						} else {
							fadeBg = resolveColor(pt, paintTokens(pt, tokens).Surface.Canvas)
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
							s.Gap(gapMemo),
							s.Dynamic(func() s.Attr {
								insetH, bottomPad := insetMetrics()
								return s.Padding(8, insetH, bottomPad, insetH)
							}),
						).Children(func() {
							if body != nil {
								body()
							}
						})
					})
				default: // stageFlow
					flowScroll := ui.ScrollView().
						TrackScroll(scrollState).
						Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Dynamic(func() s.Attr {
								if inBoundedCardMemo.Get() && readFillH() {
									return s.Of(s.Grow(0), s.Shrink(1))
								}
								return s.Of(s.Grow(1), s.Shrink(1))
							}),
						)
					flowScroll.Children(func() {
						ui.Column().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.Gap(gapMemo),
							s.Dynamic(func() s.Attr {
								insetH, bottomPad := insetMetrics()
								flowTopPad := float32(2)
								if inBoundedCardMemo.Get() && readFillH() {
									// Ensure flow overhead (flowTopPad + gap) is never smaller than pinned
									// overhead (8 + 8 = 16) so an overflowing pinned stage cannot become
									// non-overflowing in flow mode and oscillate back.
									flowTopPad = max(flowTopPad, 16-gapMemo.Get())
								}
								return s.Padding(flowTopPad, insetH, bottomPad, insetH)
							}),
						).Children(func() {
							renderStageCard(false)
							if body != nil {
								body()
							}
						})
					})
				}
			})
		})
	})

	return root
}

func renderPinToggle(
	c *ui.Context,
	probe *hostProbe,
	tokens ui.Reader[*theme.Tokens],
	wantsPinMemo *ui.Memo[bool],
	pinnedMemo *ui.Memo[bool],
	readPinLabel func() string,
	readUnpinLabel func() string,
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	readOwner func() any,
	onToggle func(),
) ui.Element {
	shortLabelFn := func() string {
		loc := i18nui.ResolveLocaleIn(c)
		if pinnedMemo.Get() {
			return i18nui.TextFor(loc, "settingsPinnedShort", nil)
		}
		if wantsPinMemo.Get() {
			return i18nui.TextFor(loc, "settingsPinInFlow", nil)
		}
		return i18nui.TextFor(loc, "settingsPinShort", nil)
	}
	tipFn := func() string {
		loc := i18nui.ResolveLocaleIn(c)
		if pinnedMemo.Get() {
			if l := readUnpinLabel(); l != "" {
				return l
			}
			return i18nui.TextFor(loc, "settingsUnpin", nil)
		}
		if wantsPinMemo.Get() {
			return i18nui.TextFor(loc, "settingsCancelAutoPin", nil)
		}
		if l := readPinLabel(); l != "" {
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
		IconFunc: iconFn,
		Style: button.Style{
			Size:             button.Mini,
			Variant:          button.Quiet,
			SelectedFunc:     pinnedMemo.Get,
			DisabledFunc:     ownDisabled.Get,
			ReduceMotionFunc: reduced.Get,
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

	guard := attachPressReleaseGuard(btn, probe, hostDisabled.Peek, readOwner)
	btn.OnClick(func() {
		if !guard.AllowClick() {
			return
		}
		onToggle()
	})
	return btn
}
