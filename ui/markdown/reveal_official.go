//go:build !mila_enhanced

package markdown

import (
	"time"

	native "github.com/egoist/mygo/ui/markdown"
)

func readerReveal(host *native.Reveal, _ bool) native.Reveal {
	r := native.Reveal{Fade: 700 * time.Millisecond}
	if host != nil {
		r = *host
	}
	if r.Fade == 0 {
		r.Fade = 700 * time.Millisecond
	}
	return r
}
