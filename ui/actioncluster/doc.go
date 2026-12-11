// Package actioncluster provides a floating circular trigger that expands into
// a compact cluster of secondary icon actions with continuous liquid metaball
// adhesion.
//
// Callers retain the open *ui.Signal[bool] state and own all side effects
// triggered via Item.OnAction or Options.OnSelect. Opening floats above
// surrounding content without shifting layout, supports symmetric fans,
// 90-degree corner quadrants, straight lines, and viewport-aware auto
// placement, and dismisses on Escape, outside clicks, anchor loss, or item
// selection (unless Item.KeepOpen is set).
package actioncluster
