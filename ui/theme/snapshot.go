package theme

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// Value reads can miss without allocating. Only a pointer reader publishes a
// separate immutable copy, which remains valid when its cache entry is reused.
type tokenSnapshot[K comparable] struct {
	key   K
	value Tokens
}

type snapshotEntry[K comparable] struct {
	tokenSnapshot[K]
	frozen *tokenSnapshot[K]
}

type snapshotCache[K comparable] struct {
	mu          sync.Mutex
	entries     [4]snapshotEntry[K]
	count, next int
}

func (s *snapshotCache[K]) entry(key *K, resolve func(*K) Tokens) *snapshotEntry[K] {
	for i := range s.count {
		e := &s.entries[i]
		if e.key == *key {
			return e
		}
	}
	e := &s.entries[s.next]
	s.next = (s.next + 1) % len(s.entries)
	s.count = min(s.count+1, len(s.entries))
	e.key = *key
	e.value = resolve(&e.key)
	e.frozen = nil
	return e
}

func (s *snapshotCache[K]) value(key *K, resolve func(*K) Tokens) Tokens {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.entry(key, resolve).value
}

func (s *snapshotCache[K]) snapshot(key *K, resolve func(*K) Tokens) *tokenSnapshot[K] {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.entry(key, resolve)
	if e.frozen == nil {
		frozen := e.tokenSnapshot
		e.frozen = &frozen
	}
	return e.frozen
}

// Each window retains its recent snapshots across passes. Other windows may
// replace entries in the shared cache without displacing this working set.
type windowSnapshots[K comparable] struct {
	recent [4]*tokenSnapshot[K]
	next   int
}

func (w *windowSnapshots[K]) lookup(key *K, cache *snapshotCache[K], resolve func(*K) Tokens) *Tokens {
	for i, snapshot := range w.recent {
		if snapshot != nil && snapshot.key == *key {
			if w.next == i {
				w.next = (i + 1) % len(w.recent)
			}
			return &snapshot.value
		}
	}
	snapshot := cache.snapshot(key, resolve)
	w.recent[w.next] = snapshot
	w.next = (w.next + 1) % len(w.recent)
	return &snapshot.value
}

var (
	nativeSnapshots     snapshotCache[ui.Theme]
	appearanceSnapshots snapshotCache[appearanceKey]
)

type appearanceKey struct {
	theme   ui.Theme
	options AppearanceOptions
	overlay ui.Color
	editor  diffPalette
}

func (a *Appearance) snapshotKey(reduceTransparency bool) appearanceKey {
	overlay := a.Overlay
	if reduceTransparency {
		if overlay == (ui.Color{}) {
			overlay = overlaySurfaceColor(a.Theme)
		}
		overlay.A = 255
	}
	return appearanceKey{theme: *a.Theme, options: a.Options, overlay: overlay, editor: editorDiffPalette(a.Editor)}
}

func (key *appearanceKey) resolve() Tokens {
	t := &key.theme
	mode := ModeOf(t)
	o := key.options
	return buildTokens(t, o.preset(mode), mode, o.HighContrast, key.overlay, key.editor, o)
}
