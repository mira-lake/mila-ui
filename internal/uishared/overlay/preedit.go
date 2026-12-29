package overlay

import "github.com/egoist/mygo/ui"

// CancelPreedit drops marked text and reports whether a composition was active.
// A non-nil readOnly prevents resuming input methods on a locked editor.
func CancelPreedit(c *ui.Context, ed *ui.TextInputElement, readOnly ui.Reader[bool]) bool {
	if ed == nil || !ed.Valid() || !ui.Untrack(ed.Composing) {
		return false
	}
	ed.InputMethod(false)
	// Close the undo step opened when the preedit replaced a selection.
	ed.SetTextSelection(ed.TextSelection())
	resume := func() {
		if ed.Valid() && (readOnly == nil || !readOnly.Peek()) {
			ed.InputMethod(true)
		}
	}
	// Let the desktop backend see cancellation at frame end. Register
	// outside the host watcher so another update cannot cancel the restore.
	c.Post(func() {
		if ed.Valid() {
			ed.Repaint()
			AfterLayout(c, func() { c.Post(resume) })
		}
	})
	return true
}
