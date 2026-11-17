//go:build mila_enhanced

package markdown

import (
	"time"

	native "github.com/egoist/mygo/ui/markdown"
)

func readerReveal(host *native.Reveal, dark bool) native.Reveal {
	r := native.Reveal{Fade: 700 * time.Millisecond}
	if host != nil {
		r = *host
	}
	if r.Fade == 0 {
		r.Fade = 700 * time.Millisecond
	}
	// Preserve the caller's pacing and explicit no-fade option. This copy is
	// scoped to the current build; never mutate the caller's Reveal pointer.
	if r.Fade >= 0 {
		if r.Blur == 0 {
			r.Blur = 8
			if dark {
				r.Blur = 6
			}
		}
		if r.Rise == 0 {
			r.Rise = .35
		}
	}
	return r
}
