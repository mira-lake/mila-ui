# Image Viewer (`ui/imageviewer`)

`ui/imageviewer` provides a single-image zoom viewer (`ImageViewer-01` and
`ImageViewer-02`). Activating a thumbnail expands the image from its current
position into a modal stage. Dismissal returns the image and keyboard focus
to the opener when it is available.

## Responsibility Boundary

| Surface | Package / API | Responsibility |
| --- | --- | --- |
| Standard single-image zoom | `imageviewer.Thumbnail` + `imageviewer.Viewer` | Fits the image, animates from the trigger, supports pointer-anchored zoom and clamped panning, and checks asynchronous replacements against the active request. |
| Markdown attachment dialog | `markdown.MediaCard` + `markdown.ImagePreview` | Uses `markdown.MediaRef` and `markdown.MediaRequest` to identify the attachment shown by `markdown.ImagePreviewSurface`. |
| Multi-image message layouts | Host application | Arranges thumbnails into grids and manages batch expansion or navigation between images. |

## Behavioral and Ownership Contract

- **Caller-Owned State and Occurrence Identity (`State`, `Origin`, `Request`)**
  - Retain one `imageviewer.State` on the owning window or view model. Mount `Viewer` once for that state and pass the same pointer to each `Thumbnail`. Hiding the window or disabling the host retains the current image. Call `Dismiss()` to close the lightbox programmatically.
  - Give each occurrence a distinct `Origin`. Its `Window` identifies the window instance, `Source` the owning document or message, and `Item` the image slot, even when several slots show the same file.
  - `State.Open(item)` advances the generation and returns a `Request` containing the origin and generation. For a thumbnail, receive this request in `ThumbnailOptions.OnOpen`. Capture `ui.Current()` before starting a background load and use its `Post` method to call `State.Apply(req, updatedItem)` on the UI thread. It returns false for a closed viewer, a superseded request or a different origin. A nil trigger on the replacement preserves the current trigger.
  - `State.Invalidate(origin)` dismisses the viewer only when the open occurrence matches. Use it when removing or replacing a source. `State.Dismiss()` dismisses unconditionally while keeping the state reusable via `Open`. Both successful paths release the state's image reference and reject late updates.
- **Scale Semantics (`Fit` and `1:1`)**
  - On open, the viewer fits the source image inside the padded stage using `min(1.0, min(stageW/iw, stageH/ih))`. Oversized diagrams shrink proportionally. Small images stay at 100%.
  - A fitted image can already read `100%`. Choose `1:1` or press `1` to keep one source pixel per DIP as the window resizes. Choose `Fit` or press `0` to follow the available space again. The percentage readout rounds to the nearest whole number.
  - Manual zoom ranges from 10% to 800%. When `Apply` replaces a manually zoomed bitmap with a higher-resolution image, the viewer uses `ui.ImageSize` to preserve its displayed width in DIPs, including during animation and even if the resulting scale falls below 10%. This allowance survives resizing. Below the floor, `ZoomOut` holds the scale and `ZoomIn` moves toward the usual range. `ActualSize` restores scale 1. `Fit` clears the allowance and fits the new source.
- **Continuous Shared-Bounds Motion and Zero Idle Work**
  - `Thumbnail` binds an `imageviewer.Trigger` automatically. For a custom opener, call `trigger.Bind(element)` and pass `&trigger` in `Item.Trigger`. The viewer reads `trigger.Bounds()` for the opening spring and the return to the trigger's current position as the backdrop fades.
  - The binding clears on unmount. If the trigger is missing or has no usable bounds, the viewer scales and fades in place.
  - `theme.WithReducedMotion` and the system reduced-motion preference each make opening and closing immediate. At rest the viewer requests no animation frames.
- **Keyboard, Pointer, and Dismissal**
  - Use `=` or `+` to zoom in, `-` to zoom out, and the arrow keys to pan an overflowing image. Zoom and pan shortcuts yield to text entry and focused caller actions. At widths up to 420 DIPs, caller-provided `Actions` move to a second row. The zoom controls, `Fit`, `1:1` and Close remain reachable by pointer and keyboard.
  - The rounded image has a neutral theme background so transparent PNGs stay legible against the dark backdrop. The optional footer fits the title, metadata and caption to the available width; set `Options.HideCaption: true` (zero `false`) to suppress the bottom caption and metadata bar.
  - Pinch, discrete wheel steps, `Ctrl` or `Super` with scrolling, and double-click zoom around the pointer. Dragging and precise trackpad scrolling pan within bounds computed from the current image dimensions, even after `Apply` and before the next layout.
  - Releasing a drag ends the gesture. A tap on empty stage margin, Close or Escape dismisses the viewer and restores focus to the available trigger.

## Complete Consumer Example

The example creates a four-stage diagram in memory. Open it, choose **Pin figure** and dismiss the viewer to see the updated count. The action captures
`State.Request()` when built and checks it again on click so it applies only to
that opening.

`Thumbnail` accepts `imageviewer.ItemValue` (a static `imageviewer.Item` or a
`func() imageviewer.Item` getter such as a signal or memo getter) along with
`imageviewer.ThumbnailOptions` (`Radius` overrides the corner radius in DIPs when
positive and finite, otherwise defaulting to the theme's panel radius); `Viewer`
accepts `imageviewer.Options` (with `prop.Text` for `Label`, `Actions`, and
`HideCaption`). Use `State.Apply` to update the image already on stage.

```go
package main

import (
	"image"
	"image/color"
	"image/draw"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type DiagramView struct {
	WindowTheme *theme.Appearance
	Viewer      imageviewer.State
	Schematic   *ui.Bitmap
	Pinned      *ui.Signal[int]
}

func NewDiagramView() *DiagramView {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	img := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	ink := app.Theme.Accent
	bar := image.NewUniform(color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255})
	x := 80
	for i, width := range []int{200, 360, 240, 320} {
		y := 100 + i*160
		draw.Draw(img, image.Rect(x, y, x+width, y+120), bar, image.Point{}, draw.Src)
		x += width
	}
	return &DiagramView{
		WindowTheme: app,
		Schematic:   ui.NewBitmap(img),
		Pinned:      ui.NewSignal(0),
	}
}

func (v *DiagramView) View() {
	theme.AdoptAppearance(v.WindowTheme)
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: "main", Source: "architecture-note", Item: "pipeline"},
		Image:    v.Schematic,
		Title:    "Render Pipeline Timing Schematic",
		Caption:  "Four-stage frame budget and latency distribution.",
		Metadata: "1280 × 800",
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background),
		s.Padding(theme.SpaceSection), s.Gap(theme.SpaceControl), s.Align(s.Start),
	).Children(func() {
		imageviewer.Thumbnail(&v.Viewer, item, imageviewer.ThumbnailOptions{
			Width:  360,
			Height: 220,
		})
		ui.Textf("Pins: %d", v.Pinned).Role(ui.RoleStatus)
		imageviewer.Viewer(&v.Viewer, imageviewer.Options{
			Actions: func() {
				req := v.Viewer.Request()
				button.Button("Pin figure", button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() {
					if v.Viewer.Request() == req {
						v.Pinned.Update(func(n int) int { return n + 1 })
					}
				})
			},
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Diagram",
			Width:   960,
			Height:  640,
			Content: ui.View(NewDiagramView().View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Gallery Forms

- `ImageViewer-01` (`image-viewer-standard`, page `709`): Single inline architecture diagram card expanding from its thumbnail slot into the zoomable stage with caller toolbar action, caption pill, cursor zoom, drag panning, and focus return.
- `ImageViewer-02` (`image-viewer-bounds`, page `710`): Single-stage aspect-ratio switcher covering a tall vertical execution capture (`920 × 2640`), a wide multi-node topology (`2400 × 860`), and a compact emblem (`72 × 72`) with generation invalidation on specimen change.

[Implementation](../../ui/imageviewer)
