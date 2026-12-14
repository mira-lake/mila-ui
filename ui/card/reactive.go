package card

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// observeHostDisabled mounts a passive layout-and-transform probe on root
// without touching root's own Disabled binding. The returned reader updates
// during layout before paint so active transitions settle on the same frame,
// while the synchronous check reads inherited disabled state immediately inside
// input handlers before layout runs.
func observeHostDisabled(root ui.Element) (ui.Reader[bool], func() bool) {
	probe, ok := paintutil.PassiveLeaf(root, paintutil.WatchDisabledStyle)
	if !ok {
		return readers.FlagOf(prop.False), func() bool { return !root.Valid() }
	}
	sz := probe.Size()
	reactive := ui.NewMemo(func() bool {
		return sz.Get().Width > 0
	})
	syncCheck := func() bool {
		if !root.Valid() || !probe.Valid() {
			return true
		}
		if _, _, ok := root.WindowToLocal(0, 0); ok {
			return paintutil.DisabledNow(root, probe)
		}
		return reactive.Peek()
	}
	ui.OnCleanup(func() {
		root = ui.Element{}
		probe = ui.Element{}
	})
	return reactive, syncCheck
}

func applyTopHairline(owner ui.Element, tokens ui.Reader[*theme.Tokens]) {
	if !owner.Valid() {
		return
	}
	owner.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		col := paintutil.PainterColor(p, tok, tok.Border.Subtle)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, col, 0)
	})
}

func bindTokenRepaint(el ui.Element, alive *bool, tokens ui.Reader[*theme.Tokens]) {
	initialized := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if initialized && *alive && el.Valid() {
			el.Repaint()
		}
		initialized = true
	})
	ui.OnCleanup(func() { el = ui.Element{} })
}

func packColor(col s.Color) uint64 {
	return uint64(col.R) | uint64(col.G)<<8 | uint64(col.B)<<16 | uint64(col.A)<<24
}
