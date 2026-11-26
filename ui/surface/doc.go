// Package surface provides modal dialogs, anchored popovers, floating panels, and shared card surfaces.
//
// Overlays resolve their appearance against c.Theme() on each build. An
// appearance with that same theme supplies its tokens and overlay color. An
// appearance with a nil Theme overrides only the color. A nil appearance or
// one with a different theme uses the current theme's tokens and default fill.
// [Drawer] and [Surface] default to Surface.Canvas. Dialogs, popovers and
// [StyleFloating] default to Surface.Overlay. OLED Black panels always use
// opaque black.
package surface
