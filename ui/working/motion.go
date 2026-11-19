package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

type workingAfterglow = workingcore.WorkingAfterglow

// MyGo may call Draw just outside a clip to allow paint that spills. These
// drawings stay inside their boxes and have no frame to paint there.
func workingPaintVisible(p *ui.Painter, r ui.Rect) bool {
	clip := p.Visible()
	return max(r.X, clip.X) < min(r.X+r.W, clip.X+clip.W) &&
		max(r.Y, clip.Y) < min(r.Y+r.H, clip.Y+clip.H)
}
