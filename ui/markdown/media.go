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
	"github.com/mira-lake/mila-ui/ui/button"
	surfacepkg "github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// MediaRef identifies one original occurrence, not a filename or shared asset.
// Window must include the caller's window incarnation, even if names are reused.
type MediaRef struct{ Window, Target, Message, Position string }

// MediaAvailability describes content independently of action capabilities.
type MediaAvailability int

const (
	MediaReady MediaAvailability = iota
	MediaLoading
	MediaMissing
	MediaFailed
	MediaDenied
	MediaUnsupported
	MediaPartial
)

// MediaItem is caller-supplied metadata and already decoded content. Metadata
// and Source are exact readable caller text; an unknown size is not zero.
// Preview and OnDownload are independent, explicit capabilities.
type MediaItem struct {
	Ref                            MediaRef
	Name, Metadata, Source, Detail string
	Availability                   MediaAvailability
	Picture                        *ui.Bitmap
	Preview, OnDownload            func(MediaRef)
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
	sentinel := paintutil.DisabledProbe(card)
	probe := attachHostProbe(c, card)
	tokens := probe.palette.WithPreferences(c)
	isDisabledNow := func() bool {
		return paintutil.DisabledNow(card, sentinel)
	}

	card.Children(func() {
		ui.Row().Style(s.Gap(theme.SpaceControl), s.Align(s.Center)).Children(func() {
			if item.Picture != nil {
				thumb := button.Button(
					func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaPreviewThumbnail", map[string]any{"name": item.Name})
					},
					button.Options{
						Style: button.Style{Variant: button.Quiet, Disabled: item.Preview == nil},
						Content: func() {
							ui.Image(item.Picture).Fit(ui.Contain).Style(s.Width(72), s.Height(56))
						},
					},
				).Key("thumbnail").Style(s.Width(72), s.Height(56), s.Padding(0))
				if item.Preview != nil {
					previewFn := item.Preview
					ref := item.Ref
					attachClickGuard(thumb, isDisabledNow, nil, func() {
						previewFn(ref)
					})
				}
			} else {
				ui.Text(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaFile", nil)
				}).Style(
					s.Width(48),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
					}),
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
				attachClickGuard(nameBtn, isDisabledNow, nil, func() {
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
				ui.Text(item.Metadata).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}))
			})
		})

		ui.Text(item.Source).Selectable().Style(s.Dynamic(func() s.Attr {
			return s.FontSize(tokens.Get().Typography.Caption)
		}))
		ui.Text(func() string {
			return mediaStatusText(c, item)
		}).Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		}))

		button.ActionGroup().Children(func() {
			previewBtn := button.Button(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaPreview", nil) },
				button.Options{Style: button.Style{Disabled: item.Preview == nil}},
			).Key("preview")
			if item.Preview != nil {
				previewFn := item.Preview
				ref := item.Ref
				attachClickGuard(previewBtn, isDisabledNow, nil, func() {
					previewFn(ref)
				})
			}

			downloadBtn := button.Button(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaDownload", nil) },
				button.Options{Style: button.Style{Disabled: item.OnDownload == nil}},
			).Key("download")
			if item.OnDownload != nil {
				downloadFn := item.OnDownload
				ref := item.Ref
				attachClickGuard(downloadBtn, isDisabledNow, nil, func() {
					downloadFn(ref)
				})
			}
		})
	})

	return card
}

// MediaRequest is a frozen opening identity. Compare the whole token on reply.
type MediaRequest struct {
	Ref        MediaRef
	Generation uint64
}

var previewGeneration atomic.Uint64

// ImagePreview owns presentation for one window. Its zero value is ready to use
// and safe to inspect outside a window. Use Open on explicit activation, never
// during build. Close or Invalidate when its original target, window, or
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

// Close rejects outstanding replies; native dismissal also makes Apply fail.
func (p *ImagePreview) Close() {
	if p == nil {
		return
	}
	if p.scroll != nil && ui.Untrack(p.scroll.Scrolling) {
		p.scroll.ScrollTo(ui.Untrack(p.scroll.X), ui.Untrack(p.scroll.Y))
	}
	p.open = false
	p.request.Generation = previewGeneration.Add(1)
	p.item = MediaItem{}
	p.scale = 0
	if p.scaleSig != nil && p.scaleSig.Peek() != 0 {
		p.scaleSig.Set(0)
	}
	p.openSignal().Set(false)
	p.revSignal().Set(p.revSignal().Peek() + 1)
}

// Invalidate closes only if the invalidated occurrence is the original target.
func (p *ImagePreview) Invalidate(ref MediaRef) {
	if p == nil {
		return
	}
	if p.request.Ref == ref {
		p.Close()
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
// starting work and pass it to Apply with the result. Close keeps the
// reference and advances the generation. Reading Request inside a reactive
// binding subscribes to opening, update, and close transitions.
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
	sentinel := paintutil.DisabledProbe(owner)
	probe := attachHostProbe(c, owner)
	tokens := probe.palette.WithPreferences(c)
	winSize := c.Size()
	winHidden := c.WindowHidden()
	ownerVisible := owner.InView(ui.InViewOptions{Margin: s.Pad(1e6)})
	seenVisible := false
	escGuard := overlay.NewEscapeGuard()

	mount.Bind(p, (*ImagePreview).Close)
	ui.OnCleanup(func() {
		alive = false
	})

	isDisabledNow := func() bool {
		return paintutil.DisabledNow(owner, sentinel)
	}

	openSig := p.openSignal()
	revSig := p.revSignal()
	scaleSig := p.scaleSignal()

	// Watch window hidden / owner disabled / hidden ancestor / lost layout to close open previews.
	ui.Watch(func() [4]bool {
		h := probe.heightSig.Get()
		if h > 0 {
			placed = true
		}
		lostLayout := placed && h == 0
		vis := ownerVisible.Get()
		if vis {
			seenVisible = true
		}
		ancestorHidden := seenVisible && !vis
		return [4]bool{winHidden.Get(), probe.disSig.Get(), lostLayout, ancestorHidden}
	}, func(next, _ [4]bool) {
		if !alive {
			return
		}
		if (next[0] || (next[1] && isDisabledNow()) || next[2] || next[3]) && p.open {
			p.Close()
		}
	})

	openGenMemo := ui.NewMemo(func() uint64 {
		_ = revSig.Get()
		if !openSig.Get() {
			return 0
		}
		return p.request.Generation
	})

	initGen := ui.Untrack(openGenMemo.Get)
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
			mountImagePreviewDialog(c, p, gen, tokens, winSize, escGuard, isDisabledNow, probe.disSig, revSig, scaleSig, actions)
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
	probeDisSig *ui.Signal[bool],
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
	currentGen := func() any {
		if !p.open {
			return uint64(0)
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

	viewportSize := ui.NewMemo(func() [2]float32 {
		sz := winSize.Get()
		vw := max(float32(1), min(float32(512), sz.Width-72))
		vh := max(float32(80), min(float32(280), sz.Height-420))
		return [2]float32{vw, vh}
	})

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
	if probeDisSig != nil {
		ui.Watch(probeDisSig.Get, func(dis, _ bool) {
			if !alive {
				return
			}
			if !dis && !slotLive.Peek() && !isDisabledNow() {
				slotLive.Set(true)
			}
		})
	}

	surfacepkg.Surface(localOpen, surfacepkg.Options{
		LabelFunc: func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaImagePreview", nil)
		},
		Configure: func(panel ui.Element) {
			if !panel.Valid() {
				return
			}
			panel.ObserveInput(func(ev ui.InputEvent) {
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
							ui.Flush()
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
								ui.Flush()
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
								ui.Flush()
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
							ui.Flush()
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
			p.Close()
		},
	}, func() {
		headerBox := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
		headerBox.ObserveInput(func(ev ui.InputEvent) {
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
				TitleFunc: func() string {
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
					p.Close()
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
		}).Selectable().Style(s.Dynamic(func() s.Attr {
			return s.FontSize(tokens.Get().Typography.Caption)
		}))

		ui.Text(func() string {
			_ = revSig.Get()
			if p.request != request {
				return ""
			}
			return p.item.Metadata
		}).Style(s.Dynamic(func() s.Attr {
			return s.FontSize(tokens.Get().Typography.Caption)
		}))

		ui.Text(func() string {
			_ = revSig.Get()
			if p.request != request {
				return ""
			}
			return mediaStatusText(c, p.item)
		}).Style(s.Dynamic(func() s.Attr {
			return s.FontSize(tokens.Get().Typography.Caption)
		}))

		for idx, build := range actions {
			if build != nil {
				idx := idx
				build := build
				slotOuter := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0))
				slotOuter.ObserveInput(func(ev ui.InputEvent) {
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
								ui.Flush()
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
		metricsMemo := ui.NewMemo(func() picMetrics {
			_ = revSig.Get()
			_ = scaleSig.Get()
			if p.request != request {
				return picMetrics{}
			}
			vp := viewportSize.Get()
			iw, ih, sc := p.pictureScale(vp[0], vp[1])
			return picMetrics{hasPic: sc > 0, iw: iw, ih: ih, scale: sc, vw: vp[0], vh: vp[1]}
		})
		hasPicMemo := ui.NewMemo(func() bool { return metricsMemo.Get().hasPic })

		ui.Show(hasPicMemo.Get, func() {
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
						func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), msgKey, nil) },
						button.Options{
							Style: button.Style{
								Size:         button.Small,
								DisabledFunc: disabledFn,
							},
						},
					).Key(key)
					attachClickGuard(b, func() bool {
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
				s.Dynamic(func() s.Attr {
					return s.FontSize(tokens.Get().Typography.Caption)
				}),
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
				ui.DynamicOn(func() *ui.Bitmap {
					_ = revSig.Get()
					if p.request != request {
						return nil
					}
					return p.item.Picture
				}, func(bmp *ui.Bitmap) {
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
		hasDownload := ui.NewMemo(func() bool {
			_ = revSig.Get()
			return p.request == request && p.item.OnDownload != nil
		})
		ui.Show(hasDownload.Get, func() {
			dlBtn := button.Button(
				func() string { return i18n.TextFor(i18n.ResolveLocaleIn(c), "mediaDownloadOriginal", nil) },
				button.Options{},
			).Key("preview-download")
			attachClickGuard(dlBtn, isDisabledNow, currentGen, action(func() {
				if download := p.item.OnDownload; download != nil {
					download(request.Ref)
				}
			}))
		})
	}, nil)
}
