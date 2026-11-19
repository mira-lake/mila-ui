package working

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

const (
	workingWavePeriod  = 2200 * time.Millisecond
	thinkingWavePeriod = 2850 * time.Millisecond
)

type workingAfterglow = workingcore.WorkingAfterglow

// MyGo may call Draw just outside a clip to allow paint that spills. These
// drawings stay inside their boxes and have no frame to paint there.
func workingPaintVisible(p *ui.Painter, r ui.Rect) bool {
	clip := p.Visible()
	return max(r.X, clip.X) < min(r.X+r.W, clip.X+clip.W) &&
		max(r.Y, clip.Y) < min(r.Y+r.H, clip.Y+clip.H)
}

// workingBarClock coordinates the single shared phase used by the default
// Codex activity mark and the enhanced status-text wave inside one WorkingBar.
type workingBarClock struct {
	last   time.Time
	phase  float64
	moving bool
}

func (k *workingBarClock) step(now time.Time, period time.Duration, moving, animate bool) float64 {
	if !animate {
		k.last, k.moving = now, false
		return k.phase
	}
	if now == k.last && k.moving == moving {
		return k.phase
	}
	dt := now.Sub(k.last)
	if moving {
		if k.last.IsZero() || (!k.moving && dt > 250*time.Millisecond) {
			k.phase = 0
		} else if k.moving && dt > 0 && dt <= 250*time.Millisecond {
			k.phase = math.Mod(k.phase+float64(dt)/float64(period), 1)
		}
	}
	k.last, k.moving = now, moving
	return k.phase
}
