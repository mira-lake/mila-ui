package overlay

// HoldEscapeUntilRelease reports whether the caller should consume Escape in
// its own shortcut scope. Set held to true when mounting a replacement or
// handling the press that closed an inner control. The first key-up sample
// clears held, as does a nil keyDown. An inactive or nil guard skips sampling.
func HoldEscapeUntilRelease(held *bool, keyDown func() bool) bool {
	if held == nil || !*held {
		return false
	}
	*held = keyDown != nil && keyDown()
	return *held
}
