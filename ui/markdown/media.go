package markdown

import (
	"fmt"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	muted := theme.TokensFor(c.Theme()).Text.Muted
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
				ui.Text(c, i18n.Text(c, "mediaFile", nil)).FontSize(theme.FontCaption).TextColor(muted).Width(48)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
				c.Key("name")
				b := button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet}).FillWidth().MinWidth(0).Justify(ui.Start).Label(i18n.Text(c, "mediaFullName", map[string]any{"name": item.Name}))
				full := ui.Local(b, "full-name", func() bool { return false })
				b.Children(func() { ui.Text(c, item.Name).SingleLine().MinWidth(0).FontWeight(600) }).OnClick(func() { *full = !*full })
				surfacepkg.Popover(c, b, full, func() { ui.Text(c, item.Name).Selectable() })
				ui.Text(c, item.Metadata).FontSize(theme.FontCaption).TextColor(muted)
			})
		})
		ui.Text(c, item.Source).FontSize(theme.FontCaption).Selectable()
		ui.Text(c, mediaStatus(c, item)).FontSize(theme.FontCaption).TextColor(muted)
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
	open       bool
	request    MediaRequest
	item       MediaItem
	scale      float32 // zero means fit
	Scroll     ui.ScrollState
	bodyScroll ui.ScrollState
}

// Open freezes the selected occurrence and starts a fresh request incarnation.
func (p *ImagePreview) Open(item MediaItem) MediaRequest {
	p.request = MediaRequest{Ref: item.Ref, Generation: previewGeneration.Add(1)}
	p.item = item
	p.open = true
	p.scale = 0
	p.Scroll.X, p.Scroll.Y = 0, 0
	p.bodyScroll.X, p.bodyScroll.Y = 0, 0
	return p.request
}

// Close rejects outstanding replies; native dismissal also makes Apply fail.
func (p *ImagePreview) Close() {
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

// ImagePreviewSurface composes shared modal/header/actions and native Image /
// ScrollBoth. It never decodes, fetches or scales the enclosing window. 100%
// maps one source pixel to one DIP, not a measured physical display pixel.
// Optional actions build caller controls now, including while content is absent.
func ImagePreviewSurface(c *ui.Context, p *ImagePreview, actions ...func()) ui.Element {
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
	var panel ui.Element
	owner.Children(func() {
		panel = imagePreviewDialog(c.Key(p), p, actions)
	})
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
	item, ref := p.item, p.request.Ref
	w, h := c.Size()
	vw, vh := max(float32(1), min(float32(512), w-72)), max(float32(80), min(float32(280), h-420))
	surface := surfacepkg.Surface(c, &p.open, surfacepkg.Options{Label: i18n.Text(c, "mediaImagePreview", nil)}, func() {
		surfacepkg.PanelHeader(c, surfacepkg.PanelHeaderOptions{Title: item.Name, Close: p.Close})
	}, func() {
		ui.Text(c, item.Source).FontSize(theme.FontCaption).Selectable()
		ui.Text(c, item.Metadata).FontSize(theme.FontCaption)
		ui.Text(c, mediaStatus(c, item)).FontSize(theme.FontCaption)
		for _, build := range actions {
			if build != nil {
				button.ActionGroup(c).Children(build)
			}
		}
		if item.Picture == nil {
			return
		}
		iw, ih := item.Picture.Size()
		if iw <= 0 || ih <= 0 {
			return
		}
		fit := min(vw/float32(iw), vh/float32(ih))
		scale := p.scale
		if scale == 0 {
			scale = fit
		}
		// Fit may lie outside the manual limits. Do not reverse an action
		// merely to bring it back inside those limits.
		zoomOut := min(scale, max(float32(.125), scale/1.5))
		zoomIn := max(scale, min(float32(8), scale*1.5))
		button.ActionGroup(c).Children(func() {
			for _, a := range []struct {
				key, message string
				scale        float32
				disabled     bool
			}{{"fit", "mediaFit", 0, false}, {"actual", "mediaActualSize", 1, false}, {"out", "mediaZoomOut", zoomOut, zoomOut == scale}, {"in", "mediaZoomIn", zoomIn, zoomIn == scale}} {
				c.Key(a.key)
				button.StyleButton(c, ui.Button(c, i18n.Text(c, a.message, nil)), button.Style{Size: button.Small, Disabled: a.disabled}).OnClick(func() { p.scale = a.scale; p.Scroll.X, p.Scroll.Y = 0, 0 })
			}
			c.Key("origin")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "mediaResetScroll", nil)), button.Style{Size: button.Small}).OnClick(func() { p.Scroll.X, p.Scroll.Y = 0, 0 })
		})
		ui.Text(c, i18n.Text(c, "mediaScale", map[string]any{"scale": fmt.Sprintf("%.0f%%", scale*100)})).FontSize(theme.FontCaption).FontFeatures("tnum")
		c.Key("picture-scroll")
		ui.ScrollBoth(c).TrackScroll(&p.Scroll).Height(vh).FillWidth().MinWidth(0).KeepScrollbars(true).Children(func() {
			ui.Image(c, item.Picture).Size(float32(iw)*scale, float32(ih)*scale).Shrink(0).Fit(ui.Contain).Label(item.Name)
		})
	}, func() {
		if item.Download != nil {
			c.Key("preview-download")
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "mediaDownloadOriginal", nil)), button.Style{}).OnClick(func() { item.Download(ref) })
		}
	}, &p.bodyScroll)
	if !p.open {
		p.item = MediaItem{}
	}
	return surface
}
