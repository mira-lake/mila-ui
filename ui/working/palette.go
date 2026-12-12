package working

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A native Themed subtree can replace its palette without notifying the
// window's token reader. Sample outside the readings' token scope so text,
// controls and popovers follow the same colors as the painted status.
func metricPalette() ui.Reader[*theme.Tokens] {
	c := ui.Current()
	base := theme.TokensOf()
	override := ui.NewSignal[*theme.Tokens](nil)
	probe := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	var posted, disposed bool
	ui.OnCleanup(func() { disposed = true })
	sample := func(native *ui.Theme) *theme.Tokens {
		inherited := base.Peek()
		current := inherited.Native
		if native == nil || native == current || current != nil && *native == *current {
			return nil
		}
		// Token resolution can supply missing native defaults. Do not queue a
		// second frame for the very theme that produced the inherited tokens.
		resolved := theme.TokensPtrFor(native)
		if resolved == inherited || current != nil && resolved.Native != nil && *resolved.Native == *current {
			return nil
		}
		return resolved
	}
	flush := func() {
		posted = false
		if disposed || !probe.Valid() {
			return
		}
		// A queued change may have already been reversed. Read the live scope
		// once, without capturing a dimmed copy from an inactive window.
		var native *ui.Theme
		probe.Children(func() { native = ui.Untrack(c.Theme) })
		override.Set(sample(native))
	}
	probe.Draw(func(p *ui.Painter, _ ui.Rect) {
		if !posted && !disposed && c.WindowActive().Peek() && sample(p.Theme()) != override.Peek() {
			posted = true
			c.Post(flush)
		}
	})
	return ui.NewMemo(func() *theme.Tokens {
		if t := override.Get(); t != nil {
			return t
		}
		return base.Get()
	})
}
