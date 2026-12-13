package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func settingsHost(root ui.Element, ownDisabled func() bool) (*paintutil.HostProbe, *ui.Memo[bool]) {
	probe := paintutil.ObserveHost(root)
	disabled := ui.NewMemo(func() bool { return ownDisabled() || probe.Get() })
	root.AccessDisabled(disabled)
	return probe, disabled
}

func rowActivity(row ui.Element, disabled ui.Reader[bool]) func() bool {
	hovered := ui.NewSignal(false)
	row.OnHover(hovered.Set)
	return func() bool { return !disabled.Get() && (hovered.Get() || row.FocusWithin()) }
}

func hasText(read func() string) func() bool {
	return func() bool { return read() != "" }
}

func paintTokens(p *ui.Painter, fallback ui.Reader[*theme.Tokens]) *theme.Tokens {
	if pt := p.Theme(); pt != nil {
		return theme.TokensPtrFor(pt)
	}
	if fallback != nil {
		return fallback.Peek()
	}
	return theme.TokensPtrFor(theme.Theme(false))
}

func resolveColor(p *ui.Painter, col s.Color) s.Color {
	if pt := p.Theme(); pt != nil {
		return pt.Resolve(col)
	}
	return col
}
