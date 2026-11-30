package markdown

import (
	"fmt"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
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
// Preview and Download are independent, explicit capabilities.
type MediaItem struct {
	Ref                            MediaRef
	Name, Metadata, Source, Detail string
	Availability                   MediaAvailability
	Picture                        *ui.Bitmap
	Preview, Download              func(MediaRef)
}

func mediaStatus(c *ui.Context, item MediaItem) string {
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
	message := i18n.Text(c, key, nil)
	if item.Detail != "" {
		message += " · " + item.Detail
	}
	return message
}

// MediaCard renders one occurrence in the caller's original mixed-content
// order. Key the card by occurrence before construction; never deduplicate by
// asset or name. Each callback captures this build's original reference.
func MediaCard(c *ui.Context, item MediaItem) ui.Element {
	tok := theme.TokensOf(c)
	muted := tok.Text.Muted
	return surfacepkg.Card(c, surfacepkg.CardMedia).MinWidth(0).Children(func() {
		ui.Row(c).Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
			if item.Picture != nil {
				c.Key("thumbnail")
				button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet, Disabled: item.Preview == nil}).Size(72, 56).Padding(0).
					Label(i18n.Text(c, "mediaPreviewThumbnail", map[string]any{"name": item.Name})).Children(func() { ui.Image(c, item.Picture).Size(72, 56).Fit(ui.Contain) }).
					OnClick(func() {
						if item.Preview != nil {
							item.Preview(item.Ref)
						}
					})
			} else {
				ui.Text(c, i18n.Text(c, "mediaFile", nil)).FontSize(tok.Typography.Caption).TextColor(muted).Width(48)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
				c.Key("name")
				b := button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet}).FillWidth().MinWidth(0).Justify(ui.Start).Label(i18n.Text(c, "mediaFullName", map[string]any{"name": item.Name}))
				full := ui.Local(b, "full-name", func() bool { return false })
				b.Children(func() { ui.Text(c, item.Name).SingleLine().MinWidth(0).FontWeight(600) }).OnClick(func() { *full = !*full })
				overlay.WatchAnchor(c, b, full, nil)
				surfacepkg.Popover(c, b, full, func() { ui.Text(c, item.Name).Selectable() })
				ui.Text(c, item.Metadata).FontSize(tok.Typography.Caption).TextColor(muted)
			})
		})
		ui.Text(c, item.Source).FontSize(tok.Typography.Caption).Selectable()
		ui.Text(c, mediaStatus(c, item)).FontSize(tok.Typography.Caption).TextColor(muted)
		button.ActionGroup(c).Children(func() {
			c.Key("preview")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "mediaPreview", nil)), button.Style{Disabled: item.Preview == nil}).OnClick(func() {
				if item.Preview != nil {
					item.Preview(item.Ref)
				}
			})
			c.Key("download")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "mediaDownload", nil)), button.Style{Disabled: item.Download == nil}).OnClick(func() {
				if item.Download != nil {
					item.Download(item.Ref)
				}
			})
		})
	})
}

// MediaRequest is a frozen opening identity. Compare the whole token on reply.
type MediaRequest struct {
	Ref        MediaRef
	Generation uint64
}

var previewGeneration atomic.Uint64

// ImagePreview owns presentation for one window. It stores data and widget
// state only. Use Open on explicit activation, never during build. Close or
// Invalidate when its original target/window/reference becomes invalid.
// Publish asynchronous replies through Window.Update and Apply.
type ImagePreview struct {
	open     bool
	request  MediaRequest
	item     MediaItem
	scale    float32 // zero means fit
	Scroll   ui.ScrollState
	viewport *previewViewport
}

// Open freezes the selected occurrence and starts a fresh request incarnation.
func (p *ImagePreview) Open(item MediaItem) MediaRequest {
	p.request = MediaRequest{Ref: item.Ref, Generation: previewGeneration.Add(1)}
	p.item = item
	p.open = true
	p.scale = 0
	p.retireViewport()
	p.resetScroll()
	return p.request
}

// Close rejects outstanding replies; native dismissal also makes Apply fail.
func (p *ImagePreview) Close() {
	p.retireViewport()
	stopPreviewScroll(&p.Scroll)
	p.open = false
	p.request.Generation = previewGeneration.Add(1)
	p.item = MediaItem{}
}

// Invalidate closes only if the invalidated occurrence is the original target.
func (p *ImagePreview) Invalidate(ref MediaRef) {
	if p.request.Ref == ref {
		p.Close()
	}
}

// Apply accepts a result only while the exact opening is still live. The
// caller must also reject removed targets/window incarnations before publishing.
func (p *ImagePreview) Apply(r MediaRequest, item MediaItem) bool {
	if !p.open || r != p.request || item.Ref != r.Ref {
		return false
	}
	if item.Picture == nil {
		p.retireViewport()
	}
	p.item = item
	return true
}

// IsOpen reports visibility; Request returns the original immutable identity.
func (p *ImagePreview) IsOpen() bool { return p.open }

// Request returns the stored media reference and generation. While the preview
// is open, this is the token from its most recent Open. Capture it when
// starting work and pass it to Apply with the result. Close keeps the
// reference and advances the generation.
func (p *ImagePreview) Request() MediaRequest { return p.request }

// ImagePreviewSurface displays the picture in a native two-axis scroll area
// with a modal header and actions. It never decodes, fetches or scales the
// enclosing window. At 100%, one source pixel maps to one DIP.
// Mount the surface even when closed. It binds its owner and returns an empty
// element while closed. Optional actions build controls in the open dialog.
// Caller actions targeting one opening should capture Request at construction
// and check IsOpen and Request again on activation.
func ImagePreviewSurface(c *ui.Context, p *ImagePreview, actions ...func()) ui.Element {
	if p == nil {
		return ui.Element{}
	}
	owner := ui.Box(c).Absolute().Size(1, 1).IgnoreInput(true).AccessHidden(true)
	mount.Bind(c, owner, "preview", p, (*ImagePreview).Close)
	placed := ui.Local(owner, "preview-layout", func() bool { return false })
	hidden := c.WindowHidden() || (*placed && owner.Bounds().H == 0)
	if (hidden || owner.IsDisabled()) && p.open {
		p.Close()
	}
	if !p.open {
		return ui.Element{}
	}
	anchor := handlepool.Local(c, owner, "preview-anchor")
	owner.Bind(anchor)
	// Keep the original opener for native focus return while each opening
	// gets its own dialog, including its backdrop and all descendant input.
	layer := overlay.Owner(c, overlay.AnchorKey(owner.ID())).Size(1, 1).
		AttachTo(owner, ui.AnchorTopLeft, ui.AnchorTopLeft).AttachEdgeMargin(0)
	var panel ui.Element
	layer.Children(func() {
		panel = imagePreviewDialog(c.Key(p.request.Generation), p, actions)
	})
	// Native shortcuts can be retried on a replacement overlay. An Escape
	// already down when this dialog first appeared belongs to the old view.
	held := ui.Local(panel, "opening-escape", func() bool { return true })
	if overlay.HoldEscapeUntilRelease(held, func() bool { return c.KeyDown(ui.KeyEscape) }) {
		panel.OverlayShortcut(0, ui.KeyEscape)
	}
	services := c.Services()
	panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		// DialogBase portals out of the route, so it can still paint when
		// its owner has just lost its layout. Retire it on the next build.
		*placed = true
		if anchor.Bounds(c).H == 0 {
			services.Invalidate()
		}
	})
	return panel
}

func imagePreviewDialog(c *ui.Context, p *ImagePreview, actions []func()) ui.Element {
	tok := theme.TokensOf(c)
	item, request := p.item, p.request
	// OnClick runs after construction. An earlier host action may have
	// reopened the preview or applied updated content to this request.
	action := func(fn func()) func() {
		return func() {
			if p.open && p.request == request {
				fn()
			}
		}
	}
	w, h := c.Size()
	vw, vh := max(float32(1), min(float32(512), w-72)), max(float32(80), min(float32(280), h-420))
	surface := surfacepkg.Surface(c, &p.open, surfacepkg.Options{Label: i18n.Text(c, "mediaImagePreview", nil)}, func() {
		surfacepkg.PanelHeader(c, surfacepkg.PanelHeaderOptions{Title: item.Name, Close: action(p.Close)})
	}, func() {
		ui.Text(c, item.Source).FontSize(tok.Typography.Caption).Selectable()
		ui.Text(c, item.Metadata).FontSize(tok.Typography.Caption)
		ui.Text(c, mediaStatus(c, item)).FontSize(tok.Typography.Caption)
		for _, build := range actions {
			if build != nil {
				button.ActionGroup(c).Children(build)
			}
		}
		iw, ih, scale := p.pictureScale(vw, vh)
		if scale == 0 {
			p.retireViewport()
			return
		}
		button.ActionGroup(c).Children(func() {
			control := func(key, message string, disabled bool, run func(float32)) {
				btn := ui.Button(c.Key(key), i18n.Text(c, message, nil))
				button.StyleButton(c, btn, button.Style{Size: button.Small, Disabled: disabled}).OnClick(action(func() {
					if _, _, current := p.pictureScale(vw, vh); current > 0 {
						run(current)
					}
				}))
			}
			setScale := func(next float32) {
				p.scale = next
				p.resetScroll()
			}
			control("fit", "mediaFit", false, func(float32) { setScale(0) })
			control("actual", "mediaActualSize", false, func(float32) { setScale(1) })
			zoom := func(key, message string, step func(float32) float32) {
				control(key, message, step(scale) == scale, func(current float32) {
					if next := step(current); next != current {
						setScale(next)
					}
				})
			}
			// Fit can lie outside the manual limits. A zoom step must
			// still move in the requested direction or stay at the limit.
			zoom("out", "mediaZoomOut", func(s float32) float32 { return min(s, max(.125, s/1.5)) })
			zoom("in", "mediaZoomIn", func(s float32) float32 { return max(s, min(8, s*1.5)) })
			control("origin", "mediaResetScroll", false, func(float32) { p.resetScroll() })
		})
		ui.Text(c, i18n.Text(c, "mediaScale", map[string]any{"scale": fmt.Sprintf("%.0f%%", scale*100)})).FontSize(tok.Typography.Caption).FontFeatures("tnum")
		if p.viewport == nil {
			p.viewport = &previewViewport{}
		}
		owner := p.viewport
		current := func() bool { return p.open && p.viewport == owner && p.request == request && p.item.Picture != nil }
		ui.Box(c).Height(vh).FillWidth().MinWidth(0).HandleInput(func(ev ui.InputEvent) bool {
			return ev.Kind == ui.InputScroll && !current()
		}).Children(func() {
			// Static list content uses box layout for the picture. The native
			// list has a separate scroll request to stop a pending wheel notch
			// without replacing or queuing a ScrollTo on the caller's binding.
			viewport := ui.List(c.Key("picture-scroll"), &owner.motion, 0).RowWidth(float32(iw) * scale).
				Role(ui.RoleScroll).Fill().MinWidth(0).KeepScrollbars(true).Rows(nil)
			hit := func(_, _ float32, _ ui.Rect) bool { return current() }
			viewport.HitTest(hit).TrackScroll(&p.Scroll).Children(func() {
				ui.Image(c, item.Picture).Size(float32(iw)*scale, float32(ih)*scale).Shrink(0).Fit(ui.Contain).Label(item.Name).HitTest(hit)
			})
			owner.bind(c, viewport, p, current, float32(iw)*scale, float32(ih)*scale, vh)
		})
	}, func() {
		if item.Download != nil {
			c.Key("preview-download")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "mediaDownloadOriginal", nil)), button.Style{}).OnClick(action(func() {
				if download := p.item.Download; download != nil {
					download(request.Ref)
				}
			}))
		}
	}, nil)
	if !p.open && p.request == request {
		p.Close()
	}
	return surface
}

func (p *ImagePreview) pictureScale(vw, vh float32) (width, height int, scale float32) {
	if p.item.Picture == nil {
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
