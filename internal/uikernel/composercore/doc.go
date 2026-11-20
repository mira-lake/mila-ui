// Package composercore implements pure, UI-independent trigger parsing,
// candidate matching, inline highlight span calculation, and structured
// reference reconciliation for the AI composer.
//
// This package belongs to Layer 0 (internal/uikernel) and intentionally has
// zero MyGo or public UI dependencies. Every text span reports both byte
// offsets (for Go string slicing) and rune offsets (for native editor
// selection and TextRanges APIs).
package composercore
