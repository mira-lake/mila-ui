// Package internaltest provides lightweight white-box test helpers for internal
// packages and private package invariant tests.
package internaltest

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// AssertClean verifies that tt has recorded zero reactivity hygiene violations
// (Untracked reads, OwnedWrites, StaticEffects, StoreWrites, and DisposedMemos).
func AssertClean(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if tt == nil {
		t.Fatal("internaltest: AssertClean requires a non-nil *ui.Tester")
		return
	}
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Errorf("disposed memos: %v", got)
	}
}

// RectCenter returns the midpoint of r in DIPs.
func RectCenter(r ui.Rect) ui.Point {
	return ui.Point{
		X: r.X + r.W/2,
		Y: r.Y + r.H/2,
	}
}

// ClickRect clicks the midpoint of r on tt in DIPs.
func ClickRect(tt *ui.Tester, r ui.Rect) {
	if tt == nil {
		return
	}
	tt.ClickAt(RectCenter(r))
}

// CloneRGBA returns an independent deep copy of src.
func CloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	return &image.RGBA{
		Pix:    bytes.Clone(src.Pix),
		Stride: src.Stride,
		Rect:   src.Rect,
	}
}

// SnapshotRGBA returns an independent copy of tt's current rendered framebuffer
// so later frames cannot mutate the captured image.
func SnapshotRGBA(tt *ui.Tester) *image.RGBA {
	if tt == nil {
		return nil
	}
	return CloneRGBA(tt.Image())
}
