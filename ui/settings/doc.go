// Package settings provides composable native primitives for structured settings
// pages: page headers, optional in-page secondary navigation (horizontal tabs or
// a vertical sub-rail), pinnable live-preview stages, grouped or flat sections,
// progressive-disclosure rows, slider preview bindings, tint controls,
// autosave preference switches with versioned preference field state, and
// standardized setting rows with quiet inline reset affordances.
//
// Applications retain all setting values, default comparisons, persistence,
// search indexing, and outer workspace navigation. Widgets in this package emit
// explicit intent callbacks (OnReset, OnChange, OnPinChange) and perform no I/O.
//
// Disable settings widgets using native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
package settings
