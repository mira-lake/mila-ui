package picker

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestThemeSampleSyncCoalescesReversingSamples(t *testing.T) {
	baseTok := theme.Resolve(theme.AppearanceLight, false)
	altTheme := *baseTok.Native
	altTheme.Accent = s.Hex("#E11D48")
	altTheme2 := *baseTok.Native
	altTheme2.Accent = s.Hex("#0D9488")

	t.Run("A to B to A coalesces to one post with nil override", func(t *testing.T) {
		override := ui.NewSignal[*ui.Theme](nil)
		ts := &themeSampleSync{override: override}
		alive := true
		var queue []func()
		post := func(fn func()) { queue = append(queue, fn) }

		// Initial base A is a no-op.
		ts.sample(baseTok.Native, baseTok, post, &alive)
		if len(queue) != 0 {
			t.Fatalf("base sample queued %d posts, want 0", len(queue))
		}

		// Override B queues one post; reversing back to base A before draining
		// must update pending without queueing a second post.
		ts.sample(&altTheme, baseTok, post, &alive)
		ts.sample(baseTok.Native, baseTok, post, &alive)
		if len(queue) != 1 {
			t.Fatalf("A->B->A queued %d posts, want 1", len(queue))
		}
		for _, fn := range queue {
			fn()
		}
		if got := override.Peek(); got != nil {
			t.Fatalf("override after A->B->A drain = %+v, want nil", got)
		}
	})

	t.Run("A to B to C coalesces to one post with C override", func(t *testing.T) {
		override := ui.NewSignal[*ui.Theme](nil)
		ts := &themeSampleSync{override: override}
		alive := true
		var queue []func()
		post := func(fn func()) { queue = append(queue, fn) }

		ts.sample(&altTheme, baseTok, post, &alive)
		ts.sample(&altTheme2, baseTok, post, &alive)
		if len(queue) != 1 {
			t.Fatalf("A->B->C queued %d posts, want 1", len(queue))
		}
		for _, fn := range queue {
			fn()
		}
		got := override.Peek()
		if got == nil || *got != altTheme2 {
			t.Fatalf("override after A->B->C drain = %+v, want %+v", got, altTheme2)
		}

		// Reversing B -> A -> B before drain keeps latest B in one post.
		queue = nil
		ts.sample(baseTok.Native, baseTok, post, &alive)
		ts.sample(&altTheme, baseTok, post, &alive)
		if len(queue) != 1 {
			t.Fatalf("C->A->B queued %d posts, want 1", len(queue))
		}
		for _, fn := range queue {
			fn()
		}
		got = override.Peek()
		if got == nil || *got != altTheme {
			t.Fatalf("override after C->A->B drain = %+v, want %+v", got, altTheme)
		}
	})

	t.Run("dead probe ignores queued post", func(t *testing.T) {
		override := ui.NewSignal[*ui.Theme](nil)
		ts := &themeSampleSync{override: override}
		alive := true
		var queue []func()
		post := func(fn func()) { queue = append(queue, fn) }

		ts.sample(&altTheme, baseTok, post, &alive)
		alive = false
		for _, fn := range queue {
			fn()
		}
		if override.Peek() != nil {
			t.Fatal("dead probe wrote override signal")
		}
	})
}
