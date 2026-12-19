package markdown

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type tableViewport struct {
	hostWidth, windowWidth float32
	rail, scrollbar        bool
}

func resolveTableViewport(c *ui.Context, hostWidth float32, bounded, rail, overflow bool) tableViewport {
	// Before first layout only the window can supply a provisional width.
	// Once the host reports its own width, window resizes need no subscription.
	v := tableViewport{
		hostWidth: hostWidth,
		rail:      rail,
		scrollbar: bounded && overflow,
	}
	if hostWidth <= 0 {
		v.windowWidth = c.Size().Get().Width
	}
	return v
}

// fitTables prepares the theme for the next native view. A live stream
// can continue using the previous width until it settles.
func (st *State) fitTables(p *resolvedReaderPresentation, source string, v tableViewport) {
	st.effectiveTheme = *p.theme
	st.Native.Theme = &st.effectiveTheme
	fit := &st.tableFit
	if v.hostWidth > 0 {
		fit.committedW = v.hostWidth
	}
	if p.customMax {
		fit.source = ""
		fit.doc = nil
		fit.cols = fit.cols[:0]
		return
	}

	st.syncTableColumns(source)
	if len(fit.cols) == 0 {
		return
	}
	width := fit.committedW
	if width <= 0 {
		width = v.windowWidth
	}
	var gutter float32
	if v.rail {
		gutter += focusRailGutter
	}
	if v.scrollbar {
		gutter += st.scrollbarGutter()
	}
	if width > gutter {
		st.effectiveTheme.TableMaxColumn = computeTableMaxColumn(width-gutter, p.theme, fit.cols)
	}
}

// The native view copies its theme on mount. Compare with that copy even
// when the source used to contain no tables or the stream just ended.
func (st *State) needsTableLayout(mounted float32, custom bool) bool {
	if st.streamingActive {
		return false
	}
	if mounted <= 0 {
		mounted = defaultTableColumn
	}
	next := st.effectiveTheme.TableMaxColumn
	if custom {
		return next != mounted
	}
	// An early narrow measurement can wrap extra lines in a table. Give
	// the mounted view the wider columns once the host has room for them.
	return len(st.tableFit.cols) > 0 && next > 0 && next != mounted
}

func (st *State) syncTableColumns(source string) {
	if st.tableFit.source == source {
		return
	}
	prevSource := st.tableFit.source
	st.tableFit.source = source
	st.tableFit.cols = st.tableFit.cols[:0]
	if !strings.Contains(source, "|") {
		st.tableFit.doc = nil
		return
	}
	if st.tableFit.doc == nil || prevSource == "" || !strings.HasPrefix(source, prevSource) {
		st.tableFit.doc = parser.New(parser.Default)
	}
	st.tableFit.doc.Set(source)
	doc := st.tableFit.doc
	for i := 0; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind == parser.Table {
			if n := len(b.Align); n > 0 && !slices.Contains(st.tableFit.cols, n) {
				st.tableFit.cols = append(st.tableFit.cols, n)
			}
			if b.Next > i {
				i = b.Next - 1
			}
		}
	}
}

const defaultTableColumn = float32(24)

func computeTableMaxColumn(availW float32, th *nativemd.Theme, colCounts []int) float32 {
	base := defaultTableColumn
	if th != nil && th.TableMaxColumn > 0 {
		base = th.TableMaxColumn
	}
	if !(availW > 0) || len(colCounts) == 0 {
		return base
	}
	fontSize := float32(14)
	padEm := float32(0.6)
	if th != nil {
		if th.FontSize > 0 {
			fontSize = th.FontSize
		}
		if th.TableCellPadding[0] > 0 {
			padEm = th.TableCellPadding[0]
		}
	}
	padX := padEm * fontSize
	const minReadableColEm = float32(7)
	targetCols := 0
	for _, cols := range colCounts {
		if cols <= 0 {
			continue
		}
		perColEm := ((availW-2)/float32(cols) - 2*padX - 1) / fontSize
		if perColEm >= minReadableColEm && cols > targetCols {
			targetCols = cols
		}
	}
	if targetCols == 0 {
		return min(base, minReadableColEm)
	}
	fitEm := ((availW-2)/float32(targetCols) - 2*padX - 1) / fontSize
	fitEm = float32(math.Floor(float64(fitEm*4))) / 4
	return max(minReadableColEm, min(base, fitEm))
}

func (st *State) scrollbarGutter() float32 {
	trackW := float32(0)
	if st.local.Theme != nil {
		trackW = st.local.Theme.ScrollbarStyle.TrackWidth
	}
	if trackW <= 0 {
		trackW = 10
	}
	return max(float32(12), trackW+4)
}
