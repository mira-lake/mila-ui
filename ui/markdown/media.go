package markdown

import (
	"fmt"
	"strconv"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	surfacepkg "github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MediaRef identifies one original occurrence, not a filename or shared asset.
// Window must include the caller's window incarnation, even if names are reused.
type MediaRef struct {
	// Window identifies the caller's window incarnation.
	Window string
	// Target identifies the owning conversation, document, or view target.
	Target string
	// Message identifies the message or block containing the media occurrence.
	Message string
	// Position distinguishes multiple occurrences within the same message.
	Position string
}

// MediaAvailability describes content independently of action capabilities.
type MediaAvailability int

const (
	// MediaReady reports that media content is ready for display or download.
	MediaReady MediaAvailability = iota
	// MediaLoading reports that media content is currently loading.
	MediaLoading
	// MediaMissing reports that the referenced media object could not be found.
	MediaMissing
	// MediaFailed reports that loading the referenced media object failed.
	MediaFailed
	// MediaDenied reports that access to the referenced media object was denied.
	MediaDenied
	// MediaUnsupported reports that the media format cannot be previewed.
	MediaUnsupported
	// MediaPartial reports that only a subset or preview of the media is loaded.
	MediaPartial
)

// MediaItem is caller-supplied metadata and already decoded content. Metadata
// and Source are exact readable caller text; an unknown size is not zero.
// Preview and OnDownload are independent, explicit capabilities.
type MediaItem struct {
	// Ref uniquely identifies this media occurrence.
	Ref MediaRef
	// Name is the display name shown in the card and preview header.
	Name string
	// Metadata is optional readable metadata (such as dimensions or byte size).
	Metadata string
	// Source is optional readable provenance or path text.
	Source string
	// Detail is optional supplementary status or error detail text.
	Detail string
	// Availability reports the current loading or readiness state.
	Availability MediaAvailability
	// Picture holds the decoded bitmap when available for thumbnail and preview rendering.
	Picture *ui.Bitmap
	// Preview is invoked when the user explicitly requests opening a full preview.
	Preview func(MediaRef)
	// OnDownload is invoked when the user explicitly requests downloading the media.
	OnDownload func(MediaRef)
}

func mediaStatusText(c *ui.Context, item MediaItem) string {
	key := "mediaReady"
	switch item.Availability {
	case MediaLoading:
		key = "mediaLoading"
	case MediaMissing:
		key = "mediaMissing"
	case MediaFailed:
		key = "mediaFailed"
	case MediaDenied:
		key = "mediaDenied"
	case MediaUnsupported:
		key = "mediaUnsupported"
	case MediaPartial:
		key = "mediaPartial"
	}
	message := i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
	if item.Detail != "" {
		message += " · " + item.Detail
	}
	return message
}

// MediaCard renders one occurrence in the caller's original mixed-content
// order. Key the card by occurrence before construction; never deduplicate by
// asset or name. Each callback captures this mount's original reference.
func MediaCard(item MediaItem) ui.Element {
	c := ui.Current()
	card := surfacepkg.Card(surfacepkg.CardMedia).Style(s.MinWidth(0))
	tokens := paintutil.ObserveTheme(card)
	dis := watchDisabled(card)
	isDisabledNow := func() bool { return dis.sync() }

	card.Children(func() {
		ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
			if item.Picture != nil {
				thumb := button.Button(
					func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaPreviewThumbnail", map[string]any{"name": item.Name})
					},
					button.Options{
						Style: button.Style{Variant: button.Quiet},
						Content: func() {
							ui.Image(item.Picture).Fit(ui.Contain).Style(s.Width(72), s.Height(56))
						},
					},
				).Disabled(item.Preview == nil).Key("thumbnail").Style(s.Width(72), s.Height(56), s.Padding(0))
				if item.Preview != nil {
					previewFn := item.Preview
					ref := item.Ref
					bindGuardedClick(thumb, isDisabledNow, nil, func() {
						previewFn(ref)
					})
				}
			} else {
				ui.Text(i18n.Live(c, "mediaFile")).Style(
					s.Width(48),
					paintutil.Caption(tokens),
				)
			}

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
				fullOpen := ui.NewSignal(false)
				nameBtn := button.Button(item.Name, button.Options{
					Style: button.Style{Variant: button.Quiet},
				}).Key("name").
					Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.FontWeight(600)).
					Label(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaFullName", map[string]any{"name": item.Name})
					})
				bindGuardedClick(nameBtn, isDisabledNow, nil, func() {
					fullOpen.Set(!fullOpen.Peek())
				})
				nameInView := nameBtn.InView(ui.InViewOptions{})
				ui.Watch(nameInView.Get, func(inView, prev bool) {
					if prev && !inView && fullOpen.Peek() {
						fullOpen.Set(false)
					}
				})
				surfacepkg.Popover(nameBtn, fullOpen, func() {
					ui.Text(item.Name).Selectable()
				})
				ui.Text(item.Metadata).Style(paintutil.Caption(tokens))
			})
		})

		ui.Text(item.Source).Selectable().Style(paintutil.CaptionSize(tokens))
		ui.Text(func() string {
			return mediaStatusText(c, item)
		}).Style(paintutil.Caption(tokens))

		button.ActionGroup().Children(func() {
			previewBtn := button.Button(
				i18n.Live(c, "mediaPreview"),
				button.Options{Style: button.Style{}},
			).Disabled(item.Preview == nil).Key("preview")
			if item.Preview != nil {
				previewFn := item.Preview
				ref := item.Ref
				bindGuardedClick(previewBtn, isDisabledNow, nil, func() {
					previewFn(ref)
				})
			}

			downloadBtn := button.Button(
				i18n.Live(c, "mediaDownload"),
				button.Options{Style: button.Style{}},
			).Disabled(item.OnDownload == nil).Key("download")
			if item.OnDownload != nil {
				downloadFn := item.OnDownload
				ref := item.Ref
				bindGuardedClick(downloadBtn, isDisabledNow, nil, func() {
					downloadFn(ref)
				})
			}
		})
	})

	return card
}

// MediaRequest is a frozen opening identity. Compare the whole token on reply.
type MediaRequest struct {
	// Ref is the media occurrence identity captured when the preview opened.
	Ref MediaRef
	// Generation is a monotonic token distinguishing successive openings.
	Generation uint64
}

var previewGeneration atomic.Uint64

// ImagePreview owns presentation for one window. Its zero value is ready to use
// and safe to inspect outside a window. Use Open on explicit activation, never
// during build. Call Dismiss or Invalidate when its original target, window, or
// reference becomes invalid. Publish asynchronous replies through Apply.
type ImagePreview struct {
	open     bool
	request  MediaRequest
	item     MediaItem
	scale    float32 // zero means fit
	scroll   *ui.ScrollState
	openSig  *ui.Signal[bool]
	revSig   *ui.Signal[uint64]
	scaleSig *ui.Signal[float32]
}

// Scroll returns the image preview's lazily allocated native two-axis scroll
// state. Returns nil on a nil receiver.
func (p *ImagePreview) Scroll() *ui.ScrollState {
	if p == nil {
		return nil
	}
	if p.scroll == nil {
		p.scroll = ui.NewScrollState()
	}
	return p.scroll
}

func (p *ImagePreview) openSignal() *ui.Signal[bool] {
	if p.openSig == nil {
		p.openSig = ui.NewSignal(p.open)
	}
	return p.openSig
}

func (p *ImagePreview) revSignal() *ui.Signal[uint64] {
	if p.revSig == nil {
		p.revSig = ui.NewSignal[uint64](0)
	}
	return p.revSig
}

func (p *ImagePreview) scaleSignal() *ui.Signal[float32] {
	if p.scaleSig == nil {
		p.scaleSig = ui.NewSignal(p.scale)
	}
	return p.scaleSig
}

func (p *ImagePreview) resetScroll() {
	if p.scroll != nil {
		p.scroll.ScrollTo(0, 0)
	}
}

// Open freezes the selected occurrence and starts a fresh request incarnation.
func (p *ImagePreview) Open(item MediaItem) MediaRequest {
	if p == nil {
		return MediaRequest{}
	}
	p.request = MediaRequest{Ref: item.Ref, Generation: previewGeneration.Add(1)}
	p.item = item
	p.open = true
	p.scale = 0
	p.resetScroll()
	if p.scaleSig != nil && p.scaleSig.Peek() != 0 {
		p.scaleSig.Set(0)
	}
	p.openSignal().Set(true)
	p.revSignal().Set(p.revSignal().Peek() + 1)
	return p.request
}

// Dismiss closes the preview overlay, stops scroll inertia, and advances the
// request generation when dismissing an open or populated preview so late Apply
// replies fail while keeping the preview reusable via Open. Safe on a nil
// receiver and idempotent.
func (p *ImagePreview) Dismiss() {
	if p == nil {
		return
	}
	if p.scroll != nil && ui.Untrack(p.scroll.Scrolling) {
		p.scroll.ScrollTo(ui.Untrack(p.scroll.X), ui.Untrack(p.scroll.Y))
	}
	wasActive := p.open || p.scale != 0 ||
		p.item.Ref != (MediaRef{}) || p.item.Name != "" || p.item.Metadata != "" ||
		p.item.Source != "" || p.item.Detail != "" || p.item.Availability != 0 ||
		p.item.Picture != nil || p.item.Preview != nil || p.item.OnDownload != nil
	p.open = false
	if !wasActive {
		return
	}
	p.request.Generation = previewGeneration.Add(1)
	p.item = MediaItem{}
	p.scale = 0
	if p.scaleSig != nil && p.scaleSig.Peek() != 0 {
		p.scaleSig.Set(0)
	}
	if p.openSig != nil && p.openSig.Peek() {
		p.openSig.Set(false)
	}
	if p.revSig != nil {
		p.revSig.Set(p.revSig.Peek() + 1)
	}
}

// Invalidate closes only if the invalidated occurrence is the original target.
func (p *ImagePreview) Invalidate(ref MediaRef) {
	if p == nil {
		return
	}
	if p.request.Ref == ref {
		p.Dismiss()
	}
}

// Apply accepts a result only while the exact opening is still live. The
// caller must also reject removed targets and window incarnations before
// publishing.
func (p *ImagePreview) Apply(r MediaRequest, item MediaItem) bool {
	if p == nil || !p.open || r != p.request || item.Ref != r.Ref {
		return false
	}
	p.item = item
	p.revSignal().Set(p.revSignal().Peek() + 1)
	return true
}

// IsOpen reports visibility. Reading IsOpen inside a reactive binding
// subscribes to open and close transitions.
func (p *ImagePreview) IsOpen() bool {
	if p == nil {
		return false
	}
	return p.openSignal().Get()
}

// Request returns the stored media reference and generation. While the preview
// is open, this is the token from its most recent Open. Capture it when
// starting work and pass it to Apply with the result. Dismiss keeps the
// reference and advances the generation. Reading Request inside a reactive
// binding subscribes to opening, update, and dismissal transitions.
func (p *ImagePreview) Request() MediaRequest {
	if p == nil {
		return MediaRequest{}
	}
	_ = p.revSignal().Get()
	return p.request
}

func (p *ImagePreview) pictureScale(vw, vh float32) (width, height int, scale float32) {
	if p == nil || p.item.Picture == nil {
		return 0, 0, 0
	}
	width, height = p.item.Picture.Size()
	if width <= 0 || height <= 0 {
		return 0, 0, 0
	}
	scale = p.scale
	if scale == 0 {
		scale = min(vw/float32(width), vh/float32(height))
	}
	return width, height, scale
}

// ImagePreviewSurface displays the picture in a native two-axis scroll area
// with a modal header and actions. It never decodes, fetches, or scales the
// enclosing window. At 100%, one source pixel maps to one DIP.
//
// Mount the surface even when closed so it tracks owner lifetime and
// availability. Passing a nil preview returns an empty element safely.
// Caller actions targeting one opening should capture Request at construction
// and check IsOpen and Request again on activation.
func ImagePreviewSurface(p *ImagePreview, actions ...func()) ui.Element {
	if p == nil {
		return ui.Element{}
	}
	c := ui.Current()
	alive := true
	placed := false

	owner := ui.Box().
		Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
		IgnoreInput(true).
		AccessHidden(true)
	tokens := paintutil.ObserveTheme(owner)
	effDisabled := paintutil.EffectiveDisabled(owner)
	disSentinel := paintutil.DisabledProbe(owner)
	winSize := c.Size()
	winHidden := c.WindowHidden()
	ownerVisible := owner.InView(ui.InViewOptions{Margin: s.Pad(1e6)})
	seenVisible := false
	escGuard := overlay.NewEscapeGuard()

	var onBeforePaint func(disabled bool)
	if paintLeaf, ok := paintutil.PassiveLeaf(owner, paintutil.ProbeStyle); ok {
		paintLeaf.Draw(func(p *ui.Painter, _ ui.Rect) {
			if fn := onBeforePaint; fn != nil {
				fn(p.Disabled())
			}
		})
	}

	mount.Bind(p, func(ip *ImagePreview) { ip.Dismiss() })
	ui.OnCleanup(func() {
		alive = false
		onBeforePaint = nil
	})

	isDisabledNow := func() bool {
		ui.Flush()
		return !owner.Valid() || !disSentinel.Valid() || paintutil.DisabledNow(owner, disSentinel)
	}

	openSig := p.openSignal()
	revSig := p.revSignal()
	scaleSig := p.scaleSignal()

	// Watch window hidden / owner disabled / hidden ancestor / lost layout to close open previews.
	readers.WatchInt(func() int {
		h := owner.Size().Get().Height
		if h > 0 {
			placed = true
		}
		lostLayout := placed && h == 0
		vis := ownerVisible.Get()
		if vis {
			seenVisible = true
		}
		ancestorHidden := seenVisible && !vis
		mask := 0
		if winHidden.Get() {
			mask |= 1
		}
		if effDisabled.Get() {
			mask |= 2
		}
		if lostLayout {
			mask |= 4
		}
		if ancestorHidden {
			mask |= 8
		}
		return mask
	}, func(next, _ int) {
		if !alive {
			return
		}
		if (next&1 != 0 || (next&2 != 0 && isDisabledNow()) || next&4 != 0 || next&8 != 0) && p.open {
			p.Dismiss()
		}
	})

	openGenMemo := ui.NewMemo(func() uint64 {
		_ = revSig.Get()
		if !openSig.Get() {
			return 0
		}
		return p.request.Generation
	})

	initGen := openGenMemo.Peek()
	renderedGen := ui.NewSignal(initGen)
	var replaceSeq uint64
	ui.Watch(openGenMemo.Get, func(next, prev uint64) {
		if !alive {
			return
		}
		if next == renderedGen.Peek() {
			return
		}
		replaceSeq++
		seq := replaceSeq
		if next == 0 {
			renderedGen.Set(0)
			return
		}
		if prev == 0 || renderedGen.Peek() == 0 {
			escGuard.Hold()
			renderedGen.Set(next)
			return
		}
		// Replacing an already-open preview defers mounting the new generation
		// until the replacement frame so input aimed at the previous opening
		// cannot dismiss or activate the replacement before it is painted.
		c.Post(func() {
			if !alive || seq != replaceSeq {
				return
			}
			if !p.open || p.request.Generation != next {
				renderedGen.Set(0)
				return
			}
			// Dispose the previous dialog layer and flush synchronously before
			// mounting the replacement so focus returns to the original opener
			// first and the new dialog captures that opener for its own return.
			renderedGen.Set(0)
			ui.Flush()
			escGuard.Hold()
			renderedGen.Set(next)
		})
	})

	owner.Children(func() {
		ui.DynamicOn(renderedGen.Get, func(gen uint64) {
			if gen == 0 || !p.open || p.request.Generation != gen {
				return
			}
			mountImagePreviewDialog(c, p, gen, tokens, winSize, escGuard, isDisabledNow, &onBeforePaint, revSig, scaleSig, actions)
		})
	})

	return owner
}

func mountImagePreviewDialog(
	c *ui.Context,
	p *ImagePreview,
	gen uint64,
	tokens ui.Reader[*theme.Tokens],
	winSize ui.Reader[ui.Size],
	escGuard *overlay.EscapeGuard,
	isDisabledNow func() bool,
	onBeforePaint *func(bool),
	revSig *ui.Signal[uint64],
	scaleSig *ui.Signal[float32],
	actions []func(),
) {
	request := p.request
	alive := true
	ui.OnCleanup(func() { alive = false })

	current := func() bool {
		return alive && p.open && p.request == request
	}
	currentGen := func() uint64 {
		if !p.open {
			return 0
		}
		return p.request.Generation
	}
	action := func(fn func()) func() {
		return func() {
			if current() && !isDisabledNow() {
				fn()
			}
		}
	}

	viewportSize := readers.MemoFunc(func() *[2]float32 {
		sz := winSize.Get()
		vw := max(float32(1), min(float32(512), sz.Width-72))
		vh := max(float32(80), min(float32(280), sz.Height-420))
		return &[2]float32{vw, vh}
	}, func(a, b *[2]float32) bool { return *a == *b })

	localOpen := ui.NewSignal(true)
	slotLive := ui.NewSignal(true)
	slotPrimaryDown := make([]bool, len(actions))
	var (
		panelHijacked     bool
		headerPrimaryDown bool
		headerCloseVeto   bool
		restorePending    bool
	)

	scheduleSlotRestore := func() {
		if restorePending {
			return
		}
		restorePending = true
		c.Post(func() {
			restorePending = false
			if !alive {
				return
			}
			headerCloseVeto = false
			if !slotLive.Peek() && !isDisabledNow() {
				slotLive.Set(true)
			}
		})
	}

	ui.Watch(p.openSignal().Get, func(open, _ bool) {
		if !alive {
			return
		}
		if !open && localOpen.Peek() {
			localOpen.Set(false)
		}
	})
	// A disabled release can be reversed before the probe publishes a
	// change. Recover the suppressed slot on the next enabled paint too.
	*onBeforePaint = func(disabled bool) {
		if alive && !slotLive.Peek() && !disabled {
			scheduleSlotRestore()
		}
	}
	ui.OnCleanup(func() { *onBeforePaint = nil })

	surfacepkg.Surface(localOpen, surfacepkg.Options{
		Label: i18n.Live(c, "mediaImagePreview"),
		Configure: func(panel ui.Element) {
			if !panel.Valid() {
				return
			}
			mount.ObserveInput(panel, func(ev ui.InputEvent) {
				if !alive {
					return
				}
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button != 0 {
						panelHijacked = true
						headerPrimaryDown = false
						headerCloseVeto = true
						clear(slotPrimaryDown)
						return
					}
					if isDisabledNow() {
						headerPrimaryDown = false
						headerCloseVeto = true
						clear(slotPrimaryDown)
						if slotLive.Peek() {
							slotLive.Set(false)
						}
						scheduleSlotRestore()
						return
					}
					panelHijacked = false
					headerCloseVeto = false
				case ui.InputPointerUp:
					if ev.Canceled {
						panelHijacked = false
						headerPrimaryDown = false
						headerCloseVeto = false
						clear(slotPrimaryDown)
						return
					}
					if ev.Button == 0 {
						if isDisabledNow() || panelHijacked {
							headerCloseVeto = true
							if slotLive.Peek() {
								slotLive.Set(false)
							}
							scheduleSlotRestore()
							return
						}
					} else {
						panelHijacked = false
					}
				case ui.InputKeyDown:
					if ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace {
						if isDisabledNow() {
							headerCloseVeto = true
							if slotLive.Peek() {
								slotLive.Set(false)
							}
							scheduleSlotRestore()
						} else {
							headerCloseVeto = false
						}
					}
				case ui.InputKeyUp:
					if ev.Key == ui.KeySpace && isDisabledNow() {
						headerCloseVeto = true
						if slotLive.Peek() {
							slotLive.Set(false)
						}
						scheduleSlotRestore()
					}
				}
			})
		},
		OnDismiss: func() {
			if !current() {
				return
			}
			if isDisabledNow() || escGuard.Suppressed() {
				localOpen.Set(true)
				return
			}
			p.Dismiss()
		},
	}, func() {
		headerBox := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
		mount.ObserveInput(headerBox, func(ev ui.InputEvent) {
			if !alive {
				return
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button == 0 && !isDisabledNow() && !panelHijacked {
					headerPrimaryDown = true
					headerCloseVeto = false
				} else {
					headerPrimaryDown = false
					headerCloseVeto = true
				}
			case ui.InputPointerUp:
				if ev.Canceled {
					headerPrimaryDown = false
					return
				}
				if ev.Button == 0 {
					if !headerPrimaryDown || panelHijacked || isDisabledNow() {
						headerCloseVeto = true
					}
					headerPrimaryDown = false
				}
			}
		})
		headerBox.Children(func() {
			surfacepkg.PanelHeader(surfacepkg.PanelHeaderOptions{
				Title: func() string {
					_ = revSig.Get()
					if p.request != request {
						return ""
					}
					return p.item.Name
				},
				OnClose: func() {
					vetoed := headerCloseVeto
					headerCloseVeto = false
					if vetoed || !current() || isDisabledNow() {
						return
					}
					localOpen.Set(false)
					p.Dismiss()
				},
			})
		})
	}, func() {
		ui.Text(func() string {
			_ = revSig.Get()
			if p.request != request {
				return ""
			}
			return p.item.Source
		}).Selectable().Style(paintutil.CaptionSize(tokens))

		ui.Text(func() string {
			_ = revSig.Get()
			if p.request != request {
				return ""
			}
			return p.item.Metadata
		}).Style(paintutil.CaptionSize(tokens))

		ui.Text(func() string {
			_ = revSig.Get()
			if p.request != request {
				return ""
			}
			return mediaStatusText(c, p.item)
		}).Style(paintutil.CaptionSize(tokens))

		for idx, build := range actions {
			if build != nil {
				idx := idx
				build := build
				slotOuter := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
				mount.ObserveInput(slotOuter, func(ev ui.InputEvent) {
					if !alive {
						return
					}
					switch ev.Kind {
					case ui.InputPointerDown:
						if ev.Button == 0 && !isDisabledNow() && !panelHijacked {
							slotPrimaryDown[idx] = true
						} else {
							slotPrimaryDown[idx] = false
						}
					case ui.InputPointerUp:
						if ev.Canceled {
							slotPrimaryDown[idx] = false
							return
						}
						if ev.Button == 0 {
							ok := slotPrimaryDown[idx] && !panelHijacked && !isDisabledNow() && current()
							slotPrimaryDown[idx] = false
							if !ok && slotLive.Peek() {
								slotLive.Set(false)
								scheduleSlotRestore()
							}
						}
					}
				})
				slotOuter.Children(func() {
					ui.Show(func() bool {
						_ = revSig.Get()
						return slotLive.Get() && p.open && p.request == request
					}, func() {
						button.ActionGroup().
							Key("action-" + strconv.Itoa(idx)).
							Children(build)
					})
				})
			}
		}

		type picMetrics struct {
			hasPic bool
			iw, ih int
			scale  float32
			vw, vh float32
		}
		metricsMemo := readers.MemoFunc(func() *picMetrics {
			_ = revSig.Get()
			_ = scaleSig.Get()
			if p.request != request {
				return &picMetrics{}
			}
			vp := viewportSize.Get()
			iw, ih, sc := p.pictureScale(vp[0], vp[1])
			return &picMetrics{hasPic: sc > 0, iw: iw, ih: ih, scale: sc, vw: vp[0], vh: vp[1]}
		}, func(a, b *picMetrics) bool { return *a == *b })

		ui.Show(func() bool { return metricsMemo.Get().hasPic }, func() {
			setScale := func(next float32) {
				if !current() {
					return
				}
				p.scale = next
				scaleSig.Set(next)
				p.resetScroll()
			}
			zoomOutStep := func(sc float32) float32 { return min(sc, max(float32(0.125), sc/1.5)) }
			zoomInStep := func(sc float32) float32 { return max(sc, min(float32(8), sc*1.5)) }

			button.ActionGroup().Children(func() {
				makeControl := func(key, msgKey string, disabledFn func() bool, run func(float32)) {
					b := button.Button(
						i18n.Live(c, msgKey),
						button.Options{
							Style: button.Style{
								Size: button.Small,
							},
						},
					).Key(key)
					if disabledFn != nil {
						b.Disabled(disabledFn)
					}
					bindGuardedClick(b, func() bool {
						if isDisabledNow() {
							return true
						}
						if disabledFn != nil && ui.Untrack(disabledFn) {
							return true
						}
						return false
					}, currentGen, action(func() {
						vp := viewportSize.Peek()
						if _, _, curScale := p.pictureScale(vp[0], vp[1]); curScale > 0 {
							run(curScale)
						}
					}))
				}

				makeControl("fit", "mediaFit", nil, func(float32) { setScale(0) })
				makeControl("actual", "mediaActualSize", nil, func(float32) { setScale(1) })
				makeControl("out", "mediaZoomOut", func() bool {
					m := metricsMemo.Get()
					return !m.hasPic || zoomOutStep(m.scale) == m.scale
				}, func(curScale float32) {
					if next := zoomOutStep(curScale); next != curScale {
						setScale(next)
					}
				})
				makeControl("in", "mediaZoomIn", func() bool {
					m := metricsMemo.Get()
					return !m.hasPic || zoomInStep(m.scale) == m.scale
				}, func(curScale float32) {
					if next := zoomInStep(curScale); next != curScale {
						setScale(next)
					}
				})
				makeControl("origin", "mediaResetScroll", nil, func(float32) { p.resetScroll() })
			})

			ui.Text(func() string {
				m := metricsMemo.Get()
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaScale", map[string]any{
					"scale": fmt.Sprintf("%.0f%%", m.scale*100),
				})
			}).Style(
				s.FontFeatures("tnum"),
				paintutil.CaptionSize(tokens),
			)

			// Native two-axis scroll viewport for the zoomed/fitted picture.
			// Guard against stale scroll events arriving after this opening was replaced or closed.
			scroll := p.Scroll()
			vpHost := ui.Box().
				Key("picture-scroll-"+strconv.FormatUint(gen, 16)).
				Role(ui.RoleScroll).
				TrackScroll(scroll).
				KeepScrollbars(true).
				Style(
					s.Overflow(s.ScrollBoth),
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Dynamic(func() s.Attr {
						return s.Height(viewportSize.Get()[1])
					}),
				)
			vpHost.OnScroll(func(_ ui.ScrollEvent) bool {
				return !current() || p.item.Picture == nil
			})
			vpHost.Children(func() {
				// Remount ui.Image only when the bitmap pointer changes on Apply.
				mount.KeyedAny(func() any {
					_ = revSig.Get()
					if p.request != request {
						return (*ui.Bitmap)(nil)
					}
					return p.item.Picture
				}, func(raw any) {
					bmp, _ := raw.(*ui.Bitmap)
					if bmp == nil {
						return
					}
					ui.Image(bmp).
						Fit(ui.Contain).
						Label(func() string {
							_ = revSig.Get()
							if p.request != request {
								return ""
							}
							return p.item.Name
						}).
						Style(
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								m := metricsMemo.Get()
								return s.Of(
									s.Width(float32(m.iw)*m.scale),
									s.Height(float32(m.ih)*m.scale),
								)
							}),
						)
				})
			})
		})
	}, func() {
		ui.Show(func() bool {
			_ = revSig.Get()
			return p.request == request && p.item.OnDownload != nil
		}, func() {
			dlBtn := button.Button(
				i18n.Live(c, "mediaDownloadOriginal"),
				button.Options{},
			).Key("preview-download")
			bindGuardedClick(dlBtn, isDisabledNow, currentGen, action(func() {
				if download := p.item.OnDownload; download != nil {
					download(request.Ref)
				}
			}))
		})
	}, nil)
}
