package settings

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// settingsDisabled mirrors effective disabled state (direct or inherited from
// an ancestor) on a widget's returned root without writing Disabled onto root.
type settingsDisabled struct {
	host  ui.Element
	leaf  ui.Element
	size  ui.Reader[ui.Size]
	eff   ui.Reader[bool]
	alive bool
}

func observeHostDisabled(host ui.Element) *settingsDisabled {
	d := &settingsDisabled{
		host:  host,
		alive: true,
	}
	if leaf, ok := paintutil.PassiveLeaf(host, paintutil.WatchDisabledStyle); ok {
		d.leaf = leaf
		d.size = leaf.Size()
	} else {
		d.eff = paintutil.EffectiveDisabled(host)
	}
	ui.OnCleanup(func() {
		d.alive = false
		d.host = ui.Element{}
		d.leaf = ui.Element{}
	})
	return d
}

// Get subscribes to the effective disabled state (true = disabled).
func (d *settingsDisabled) Get() bool {
	if d == nil {
		return true
	}
	if d.size != nil {
		sz := d.size.Get()
		return !d.alive || !d.host.Valid() || !d.leaf.Valid() || sz.Width > 0
	}
	return !d.alive || !d.host.Valid() || d.eff.Get()
}

// Peek samples the effective disabled state without subscribing.
func (d *settingsDisabled) Peek() bool {
	if d == nil || !d.alive || !d.host.Valid() {
		return true
	}
	if d.leaf.Valid() {
		if mount.DisabledSync(d.host, d.leaf) {
			return true
		}
		if _, _, ok := d.host.WindowToLocal(0, 0); ok {
			return false
		}
	}
	if d.size != nil {
		return !d.leaf.Valid() || d.size.Peek().Width > 0
	}
	return d.eff.Peek()
}

// syncNow flushes pending reactive disabled bindings and probes the synchronous
// disabled transform so zero-frame ancestor disables block clicks immediately.
func (d *settingsDisabled) syncNow() bool {
	if d == nil {
		return true
	}
	ui.Flush()
	return d.Peek()
}

var rowHoverMarkerStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.Invisible(true), s.Opacity(0),
	s.GroupHover(s.Invisible(false), s.Opacity(1)),
)

func rowActivity(row ui.Element, disabled ui.Reader[bool]) func() bool {
	if shared := overlay.RowHover(row); shared != nil {
		return func() bool { return !disabled.Get() && (shared.Get() || (row.Valid() && row.FocusWithin())) }
	}
	var markerInView, windowHidden ui.Reader[bool]
	if marker, ok := paintutil.PassiveCanvas(row, rowHoverMarkerStyle); ok {
		row.Group()
		ui.OnCleanup(func() {
			if marker.Valid() {
				marker.Remove()
			}
			marker = ui.Element{}
			row = ui.Element{}
		})
		markerInView = marker.InView(ui.InViewOptions{})
		windowHidden = ui.Current().WindowHidden()
	} else {
		ui.OnCleanup(func() {
			row = ui.Element{}
		})
	}
	return func() bool {
		if disabled.Get() {
			return false
		}
		if markerInView != nil && markerInView.Get() && !windowHidden.Get() {
			return true
		}
		return row.Valid() && row.FocusWithin()
	}
}

func readTone(fn func() Tone) Tone {
	if fn == nil {
		return ToneNeutral
	}
	t := fn()
	if t > ToneDanger {
		return ToneNeutral
	}
	return t
}

func readCount(fn func() int) int {
	if fn == nil {
		return 0
	}
	return fn()
}

func settingsText(cWeak weak.Pointer[ui.Context], key string) prop.Text {
	return func() string {
		return i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), key, nil)
	}
}

func resetActionStyle(tok *theme.Tokens, active, section bool) s.Attr {
	if tok.Traits.StrokeElevation {
		edge, ink := s.Transparent, tok.Text.Tertiary
		if section {
			ink = tok.Text.Secondary
		} else if active {
			edge, ink = tok.Border.Subtle, tok.Action.OnGhost
		}
		return s.Of(
			s.Radius(tok.Radius.Control),
			s.Cursor(s.CursorPointer),
			s.Background(s.Transparent),
			s.BorderColor(edge),
			s.TextColor(ink),
			s.Hover(s.BorderColor(tok.Action.GhostBorderHover), s.TextColor(tok.Action.OnGhost)),
			s.Pressed(s.BorderColor(tok.Action.GhostBorderPressed), s.TextColor(tok.Action.OnGhost)),
			s.Disabled(
				s.Background(s.Transparent),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Disabled.Text),
				s.Cursor(s.CursorDefault),
			),
		)
	}
	bg, ink := tok.Status.Info.Surface, tok.Status.Info.Text
	if !section && active {
		bg, ink = tok.Selection.Surface, tok.Selection.Text
	}
	hover := s.Hover(s.Background(tok.Selection.SurfaceHover), s.TextColor(tok.Selection.Text))
	pressed := s.Pressed(s.Background(tok.Selection.SurfacePressed), s.TextColor(tok.Selection.Text))
	if section {
		hover = s.Hover(
			s.Background(tok.Selection.SurfaceHover),
			s.BorderColor(tok.Selection.Border),
			s.TextColor(tok.Selection.Text),
		)
		pressed = s.Pressed(
			s.Background(tok.Selection.SurfacePressed),
			s.BorderColor(tok.Selection.Border),
			s.TextColor(tok.Selection.Text),
		)
	}
	return s.Of(
		s.Radius(tok.Radius.Control),
		s.Cursor(s.CursorPointer),
		s.Background(bg),
		s.BorderColor(s.Transparent),
		s.TextColor(ink),
		hover,
		pressed,
		s.Disabled(
			s.Background(s.Transparent),
			s.BorderColor(s.Transparent),
			s.TextColor(tok.Disabled.Text),
			s.Cursor(s.CursorDefault),
		),
	)
}
