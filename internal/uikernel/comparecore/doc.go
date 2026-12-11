// Package comparecore implements pure, UI-independent dual-viewport
// comparison slider and curtain-wipe math, normalized split ratio clamping and
// stepping, LTR/RTL coordinate projection, pointer-drag/flick/click/keyboard
// state transitions, hit-testing, divider/handle/edge-peek/focus-ring/label
// geometry, complementary viewport clip insets, and curtain-wipe transition
// planning.
//
// This package belongs to Layer 0 (internal/uikernel) and depends solely on
// the Go standard library so host applications and UI backends can compile and
// reuse every algorithm without UI framework dependencies.
package comparecore
