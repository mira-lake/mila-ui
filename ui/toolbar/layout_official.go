//go:build !mila_enhanced

package toolbar

import "github.com/egoist/mygo/ui"

// Official v0.8.3 has no committed-layout observation hook. Hosts supply
// Options.Width for parent-only resizes; window resize settling stays shared.
func observeToolbarLayout(_ *ui.Context, _ ui.Element, _ *ui.Handle, _ float32) {}
