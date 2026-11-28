# Image Viewer (`ui/imageviewer`)

`ui/imageviewer` provides Mila UI's standard single-image zoom viewer (`ImageViewer-01`..`02`). Clicking or activating an inline image or `Thumbnail` continuously expands the image from its live window slot into a quiet, image-centric modal stage, and continuously flies back into its slot on dismissal while restoring keyboard focus to the opener.

## Responsibility Boundary

| Surface | Package / API | Responsibility |
| --- | --- | --- |
| Standard single-image zoom | `imageviewer.Thumbnail` + `imageviewer.Viewer` | Continuous shared-bounds open/close flight from a single trigger `&ui.Handle`, stage-fitted initial view, cursor-anchored wheel/double-click zoom, clamped drag panning, quiet floating Mila controls, and generation-checked async high-resolution replacement. |
| Markdown attachment dialog | `markdown.MediaCard` + `markdown.ImagePreview` | Existing Markdown attachment card and scrollable dialog preview bound to `markdown.MediaRef` / `MediaRequest`; preserved unchanged for existing Markdown callers. |
| Multi-image message layouts | Caller / future message composition | Multi-photo message grids and batch expansion belong to message-surface compositions, not `ui/imageviewer`. `ui/imageviewer` is intentionally a single-image inspector, never a masonry wall, photo album, or image manager. |

## Behavioral and Ownership Contract

- **Caller-Owned State and Occurrence Identity (`State`, `Origin`, `Request`)**:
  - Retain one `imageviewer.State` on the owning window or view model (`State` stores zero `ui.Element` pointers, `*ui.Context` references, or closures).
  - Hiding the window or disabling the host pauses presentation while retaining the image. When removing the viewer permanently or replacing its source occurrence, call `Close()` or invalidate the original occurrence.
  - Every `Item` carries an `Origin{Window, Source, Item}` identifying the owning window incarnation, host container/document/message, and specific image occurrence.
  - `State.Open(item)` advances a monotonic `Generation` and returns a `Request{Origin, Generation}`. Asynchronous high-resolution loaders call `State.Apply(req, updatedItem)` on the owning UI thread; replies from another window incarnation, another occurrence, or a superseded generation are rejected (`false`).
  - `State.Invalidate(origin)` closes the viewer and clears retained `ImageSource` references only when `origin` matches the currently open occurrence. `State.Close()` dismisses unconditionally and releases retained image references.
- **Scale Semantics (`Fit` vs `1:1`)**:
  - On open, the viewer fits the source image inside the padded stage using `min(1.0, min(stageW/iw, stageH/ih))`. Oversized wide or tall diagrams shrink cleanly without aspect distortion, while small icons (`iw <= stageW && ih <= stageH`) stay crisp at `100%` (`1:1`) without blurry upscaling.
  - A fitted image can already read `100%`. Choose `1:1` or press `1` to keep one source pixel per DIP as the window resizes. Choose `Fit` or press `0` to follow the available space again. The percentage readout rounds to the nearest whole number.
  - `100%` (`1:1` / `ActualSize`) maps `1` source image pixel to `1` MyGo logical DIP (dimensions from `ui.ImageSize`, also used to adjust scale after an image upgrade), up to `MaxScale` (`8.0` / `800%`). When an async `Apply` replaces a preview bitmap with a higher-resolution source while the user has manually zoomed, `State` rescales proportionally so the on-screen DIP width does not jump, including when the equivalent source scale falls below the manual `0.1` floor. This resolution allowance survives layout and window resizing; it does not widen the manual zoom range. Below the floor, ZoomOut holds and ZoomIn approaches the normal range monotonically. ActualSize restores scale `1`, while Fit resets the allowance and computes the current source fit. The zoom animation tracks DIP width so replacing source dimensions does not introduce a transient size jump.
- **Continuous Shared-Bounds Motion and Zero Idle Work**:
  - When `Item.Trigger` points to a mounted `&ui.Handle` with live window bounds (`Trigger.Bounds(c)`), opening springs from the trigger center/scale into the stage and closing eases back into the trigger's current window slot while the scrim fades quietly.
  - If the trigger is unmounted, scrolled out to zero bounds, hidden, or omitted, open/close degrades to a calm centered scale-fade without panicking or flying to `(0, 0)`.
  - Setting `Options.ReduceMotion` or system `c.Preferences().ReduceMotion` disables spatial flight and uses a brief opacity transition. Once open or closed transitions finish, zero animation frames remain pending at rest.
- **Keyboard, Pointer, and Dismissal**:
  - The toolbar and keyboard share the same zoom and pan behavior. Use `=` or `+` to zoom in, `-` to zoom out, and the arrow keys to pan an overflowing image. At widths up to 420 DIPs, caller-provided `Actions` move to a second row. The zoom controls, `Fit`, `1:1` and Close remain reachable by pointer and keyboard.
  - A subtle neutral theme canvas matte sits behind the rounded image box so transparent PNGs remain legible against the dark scrim without reintroducing an ancestor `Clip()`. The optional bottom footer pill and its inner title/metadata row size responsively to `100%` of the available pill width.
  - Wheel/trackpad pinch (`InputZoom` and `Ctrl`/`Super` + scroll or discrete wheel steps) and double-click on the image zoom around the pointer anchor so the inspected detail stays under the cursor.
  - Dragging and precise trackpad scrolling pan smoothly within clamped stage bounds computed from the live `ui.ImageSize(state.item.Image)` so pan limits stay accurate even if `State.Apply` upgrades dimensions before the next layout pass. Releasing a drag gesture never misfires as a backdrop dismissal; a clean tap on empty stage margin, clicking Close, or pressing `Escape` dismisses and restores focus to the activating trigger.

## Complete Consumer Example

```go
package main

import (
	"image"
	"image/color"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type DiagramView struct {
	Appearance *theme.Appearance
	Viewer     imageviewer.State
	Schematic  *ui.Bitmap
	Pinned     int
}

func NewDiagramView() *DiagramView {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	img.SetRGBA(0, 0, color.RGBA{R: 36, G: 52, B: 78, A: 255})
	return &DiagramView{
		Appearance: theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}),
		Schematic:  ui.NewBitmap(img),
	}
}

func (v *DiagramView) View(c *ui.Context) {
	c.SetTheme(v.Appearance.Theme)
	item := imageviewer.Item{
		Origin:   imageviewer.Origin{Window: "main", Source: "architecture-note", Item: "pipeline"},
		Image:    v.Schematic,
		Title:    "Render Pipeline Timing Schematic",
		Caption:  "Four-stage frame budget and latency distribution.",
		Metadata: "1280 × 800",
	}

	ui.Column(c).Fill().Padding(24).Gap(12).Background(c.Theme().Background).Children(func() {
		c.Key("pipeline-thumb")
		imageviewer.Thumbnail(c, &v.Viewer, item, imageviewer.ThumbnailOptions{
			Width:  360,
			Height: 220,
		})

		imageviewer.Viewer(c, &v.Viewer, imageviewer.Options{
			Appearance: v.Appearance,
			Actions: func() {
				req := v.Viewer.Request()
				c.Key("pin")
				button.StyleButton(c, ui.Button(c, "Pin figure"), button.Style{
					Variant: button.Quiet,
					Size:    button.Small,
				}).OnClick(func() {
					if v.Viewer.Request() == req {
						v.Pinned++
					}
				})
			},
		})
	})
}

func main() {}
```

## Gallery Forms

- `ImageViewer-01` (`image-viewer-standard`, page `709`): Single inline architecture diagram card expanding from its thumbnail slot into the zoomable stage with caller toolbar action, caption pill, cursor zoom, drag panning, and focus return.
- `ImageViewer-02` (`image-viewer-bounds`, page `710`): Single-stage aspect-ratio switcher covering a tall vertical execution capture (`920 × 2640`), a wide multi-node topology (`2400 × 860`), and a compact emblem (`72 × 72`) with generation invalidation on specimen change.

[Implementation](../../ui/imageviewer)
