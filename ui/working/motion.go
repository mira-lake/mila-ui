package working

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

const (
	workingWavePeriod  = 2200 * time.Millisecond
	thinkingWavePeriod = 2850 * time.Millisecond
)

type workingAfterglow = workingcore.WorkingAfterglow

func workingWindowMotion(c *ui.Context, reduced bool) bool {
	return !reduced && !motion.Reduced(c, false) && c.WindowActive()
}

// Check the completed tree during paint. A caller can disable the returned
// element after construction, and exit copies can paint after its pass ends.
func workingPaintEnabled(root ui.Element) bool {
	return root.Valid() && !root.IsDisabled()
}

// A hidden window can paint once as it hides. Skip that sample, as well as
// MyGo's margin outside a clip, to retain the last visible pose and material.
func workingPaintVisible(c *ui.Context, p *ui.Painter, r ui.Rect) bool {
	return !c.WindowHidden() && paintutil.VisibleOverlap(r, p.Visible())
}

// workingBarClock coordinates the single shared phase used by the default
// Codex activity mark and the enhanced status-text wave inside one WorkingBar.
type workingBarClock struct {
	last   time.Time
	phase  float64
	moving bool
}

func (k *workingBarClock) step(now time.Time, period time.Duration, moving, animate bool) float64 {
	if !animate || period <= 0 {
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
