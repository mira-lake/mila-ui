// Package overlay gives window overlays stable instance, input, timing, and
// anchor lifetime boundaries.
package overlay

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnchorKey scopes an overlay to the element it belongs to. Use a dedicated
// key type when an element can own multiple overlays.
type AnchorKey uint64

// Owner builds a non-animated, pass-through window overlay layer scoped to the
// active reactive owner. It preserves the caller subtree's effective layout
// direction (including explicit Direction overrides on an ancestor) and keeps
// it synchronized with later window or ancestor direction updates. An optional
// build callback runs inside the overlay layer's own reactive root so
// overlay-scoped bindings and exit transitions remain isolated from the
// caller's tree.
func Owner(key any, build ...func(layer ui.Element)) ui.Element {
	if len(build) > 1 {
		panic("overlay: Owner takes at most one build callback")
	}
	var layer ui.Element
	ui.Overlay(func() {
		layer = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0)).
			PassThrough(true)
		if key != nil {
			layer.Key(key)
		}
		if len(build) == 1 && build[0] != nil {
			layer.Children(func() {
				build[0](layer)
			})
		}
	})
	return layer
}

// optionalBox confines recovery to child creation. The current parent may
// be a leaf or an overlay callback without a mount point.
func optionalBox() (el ui.Element) {
	defer func() { _ = recover() }()
	return ui.Box()
}
