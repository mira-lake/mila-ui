package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// CompositionPart is an explicitly supplied nonnegative amount and its legend.
// Text must identify the amount/unit; Color alone must not identify a part.
type CompositionPart struct {
	// Text names the part and its explicit amount or unit in the legend.
	Text string
	// Amount is the caller-supplied nonnegative quantity plotted against the total capacity.
	Amount float64
	// Color sets the segment and legend swatch fill color.
	Color s.Color
}

// CompositionOptions configures fallback display for [CompositionTrack] when
// total or parts are invalid or exceed total.
type CompositionOptions struct {
	// Fallback supplies the message shown when total or part amounts are invalid or exceed total.
	Fallback prop.Text
}

// CompositionTrack draws a capacity track against an explicit positive total,
// including unused space. Caller supplies adjacent values and text legends.
// Invalid values render fallback; parts are never normalized to fit the total.
func CompositionTrack[F ui.FloatValue, V ui.ListValue[CompositionPart]](total F, parts V, o CompositionOptions) ui.Element {
	return mountCompositionTrack(total, readers.SplitList[CompositionPart](parts), o.Fallback)
}

func mountCompositionTrack(total any, source readers.List[CompositionPart], fallback prop.Text) ui.Element {
	readTotal, totalDyn := floatSource(total)
	readParts, partsDyn, initialParts := readers.InitialSlice(source.Static, source.Live)
	if !partsDyn && !totalDyn {
		return compositionTrack(readTotal(), initialParts, fallback)
	}
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.Dynamic(func() { compositionTrack(readTotal(), readParts(), fallback) })
	})
}

func compositionTrack(total float64, parts []CompositionPart, fallback prop.Text) ui.Element {
	if !statuscore.ValidComposition(total, len(parts), func(i int) float64 { return parts[i].Amount }) {
		return mount.Text(fallback).Role(ui.RoleStatus)
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Height(8), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(row)
	row.Style(
		s.Radius(func() float32 { return min(tokens.Get().Radius.Control, 4) }),
		s.Background(func() s.Color { return tokens.Get().Border.Subtle }),
	)
	row.Children(func() {
		for _, p := range parts {
			if p.Amount > 0 {
				ui.Box().Style(
					s.Width(s.Percent(statuscore.Percent(p.Amount, total))),
					s.Height(8),
					s.Background(p.Color),
				)
			}
		}
	})
	return row
}
