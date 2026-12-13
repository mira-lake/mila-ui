package kernelbase

// PopupMaxHeight resolves a popup's maximum height, falling back to defaultMaxH
// when requestedMaxH is non-positive or non-finite, and clamping against
// windowH minus edgeMargin (total combined top/bottom inset).
func PopupMaxHeight(requestedMaxH, windowH, defaultMaxH, edgeMargin float32) float32 {
	def := NonNegFinite32(defaultMaxH)
	maxH := PosFiniteOrDefault32(requestedMaxH, def)
	avail := NonNegFinite32(FiniteSub32(NonNegFinite32(windowH), NonNegFinite32(edgeMargin)))
	return min(maxH, avail)
}

// ClampPopupWidth clamps width to the available horizontal viewport after
// reserving edgeMargin (total combined left/right inset) from windowW.
func ClampPopupWidth(width, windowW, edgeMargin float32) float32 {
	w := NonNegFinite32(width)
	avail := NonNegFinite32(FiniteSub32(NonNegFinite32(windowW), NonNegFinite32(edgeMargin)))
	return min(w, avail)
}
