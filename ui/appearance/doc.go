// Package appearance provides theme pickers and appearance settings panels.
// Hosts supply reactive snapshots, accept edits through callbacks, and own
// persistence, window appearance, zoom, and motion policy. Previews are local
// to each control. Disable controls by chaining Element.Disabled on the
// returned element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
package appearance
