package paintutil

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LightDark interns pairs for the life of the process. Bound the share taken
// by selectable rows even when an accent picker produces many distinct colors.
const maxListPairs = 48 * 3

type listPaint [3]s.Color

type listPairs map[[2]s.Color]s.Color

var (
	rowPairs   = make(listPairs)
	rowPairsMu sync.Mutex
)

// ListSelectionPaint keeps a native row's fill, ink and mark together when
// the window switches polarity without rebinding the mounted row.
func ListSelectionPaint(tok *theme.Tokens) (fill, ink, mark s.Color) {
	current := listPaint{tok.Selection.Surface, tok.Selection.Text, tok.Selection.Mark}
	dark := theme.Resolve(tok.Mode, false).Native.Dark
	other := theme.AppearanceDark
	if dark {
		other = theme.AppearanceLight
	}
	alpha := theme.Resolve(other, false).Selection.Surface.A
	fallback := listPaint{theme.WithAlpha8(s.Palette.Focus, alpha), s.Palette.Text, s.Palette.Focus}
	rowPairsMu.Lock()
	paint := rowPairs.pair(current, fallback, dark, s.LightDark)
	rowPairsMu.Unlock()
	return paint[0], paint[1], paint[2]
}

func (pairs listPairs) pair(current, fallback listPaint, dark bool, register func(s.Color, s.Color) s.Color) listPaint {
	var result listPaint
	for i, color := range current {
		lightSide, darkSide := color, fallback[i]
		if dark {
			lightSide, darkSide = darkSide, lightSide
		}
		if lightSide == darkSide {
			result[i] = color
			continue
		}
		key := [2]s.Color{lightSide, darkSide}
		if cached, ok := pairs[key]; ok {
			result[i] = cached
			continue
		}
		if len(pairs) == maxListPairs {
			return current
		}
		result[i] = register(lightSide, darkSide)
		// A full native registry returns the light side, even on dark windows.
		if l, d, ok := result[i].Pair(); !ok || l != lightSide || d != darkSide {
			return current
		}
		pairs[key] = result[i]
	}
	return result
}
