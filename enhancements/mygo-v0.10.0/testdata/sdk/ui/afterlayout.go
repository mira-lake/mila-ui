package ui

// AfterLayout runs fn once after the final build pass's layout is committed,
// before drawing. Registrations from superseded passes are discarded. The
// callback may read Handle bounds and publish model geometry; it must not build
// elements. Ask Services.Invalidate for another view only when values changed.
// The callback is released in this frame, never retained across frames.
func AfterLayout(c *Context, fn func()) {
	if rt := c.runtime(); rt != nil && fn != nil {
		rt.afterLayout = append(rt.afterLayout, fn)
	}
}
