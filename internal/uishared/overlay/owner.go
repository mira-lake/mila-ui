// Package overlay gives window overlays stable instance and lifetime boundaries.
package overlay

import "github.com/egoist/mygo/ui"

// AnchorKey scopes an overlay to the element it belongs to. Use a dedicated
// key type when an element can own multiple overlays.
type AnchorKey uint64

// Owner builds a non-animated overlay layer. Add animated panels as children so
// native exit copies can only survive while this layer is still built.
func Owner(c *ui.Context, key any) ui.Element {
	var layer ui.Element
	ui.Overlay(c, func() {
		layer = ui.Box(c.Key(key)).Absolute().Fill().PassThrough()
	})
	return layer
}
