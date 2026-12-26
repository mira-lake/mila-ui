package mount

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

func keyedCore(step func() any, build func()) {
	ui.DynamicOn(step, func(any) { build() })
}

// KeyedAny shares DynamicOn across comparable keys boxed as any without
// stamping a per-type generic wrapper.
func KeyedAny(key func() any, build func(any)) {
	var current any
	var revision bool
	keyedCore(func() any {
		next := key()
		if next != current {
			current = next
			revision = !revision
			if next != next {
				return next
			}
		}
		return revision
	}, func() { build(current) })
}

func equalComparable[K comparable](a, b K) bool { return a == b }

func keyedFunc[K any](key func() K, build func(K), equal func(a, b K) bool) {
	var current K
	var revision bool
	keyedCore(func() any {
		next := key()
		if !equal(next, current) {
			current = next
			revision = !revision
			if !equal(next, next) {
				// MyGo compares keys containing NaN by their printed value.
				return next
			}
		}
		return revision
	}, func() { build(current) })
}

// Keyed shares DynamicOn across concrete, comparable view keys. A change
// flips a bit so the memo doesn't need to box a large key on every read.
// MyGo still owns the branch, including its focus and cleanup.
func Keyed[K comparable](key func() K, build func(K)) {
	keyedFunc(key, build, equalComparable[K])
}

// Session mounts at most one keyed child. Unlike a positional replacement,
// a different session starts without the retiring child's focus or editor.
// A missing key removes the child. The key must be non-nil and comparable.
// Use lightweight keys. The last identity is retained through absence until
// the next distinct key or unmount so an exiting child can resume.
func Session[K comparable](read func() (K, bool), build func(K)) {
	var current, lastKey K
	var active, hasLast bool
	var rev uint64
	var lastID string
	var keys []string
	token := ui.NewMemo(func() uint64 {
		key, ok := read()
		if !ok {
			if active {
				active = false
				keys = nil
				rev++
			}
			return rev
		}
		if !active || current != key {
			current = key
			active = true
			rev++
			if !hasLast || lastKey != key {
				if s, ok := any(key).(string); ok {
					lastID = s
					// Mixed interface keys can contain both strings and
					// generated identities. Escape only the reserved prefix.
					if len(s) > 0 && s[0] == '~' {
						lastID = "~" + s
					}
				} else {
					lastID = "~" + strconv.FormatUint(rev, 36)
				}
				lastKey = key
				hasLast = true
			}
			keys = []string{lastID}
		}
		return rev
	})
	ui.For[string, string](func() []string {
		token.Get()
		return keys
	}, func(k string) string { return k }, func(string) { build(current) })
}
