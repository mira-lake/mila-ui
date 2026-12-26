package meter

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// CompositionPart is an explicitly supplied nonnegative amount and its legend.
// Text must identify the amount/unit; Color alone must not identify a part.
type CompositionPart struct {
	// Text is metadata for the caller's legend. CompositionTrack does not render it.
	Text string
	// Amount is the caller-supplied nonnegative quantity plotted against the total capacity.
	Amount float64
	// Color sets the segment fill. Unset or transparent colors use UsageColor by index.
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
		value := readTotal()
		if !validComposition(value, initialParts) {
			return mount.Text(fallback).Role(ui.RoleStatus)
		}
		return compositionTrack(func() (float64, []CompositionPart) { return value, initialParts }, nil)
	}
	var value float64
	var parts []CompositionPart
	var valid bool
	version := readers.VersionMemo(func() bool {
		next, list := readTotal(), readParts()
		if value == next && slices.EqualFunc(parts, list, func(a, b CompositionPart) bool { return a.Amount == b.Amount && a.Color == b.Color }) {
			return false
		}
		value, parts = next, list
		valid = validComposition(value, parts)
		return true
	})
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { version.Get(); return valid }, func() {
			compositionTrack(func() (float64, []CompositionPart) { version.Peek(); return value, parts }, version)
		}, func() { mount.Text(fallback).Role(ui.RoleStatus) })
	})
}

// Compensate for repeated additions and allow the final rounding of decimal inputs.
func validComposition(total float64, parts []CompositionPart) bool {
	if len(parts) < 2 {
		return metercore.ValidComposition(total, len(parts), func(i int) float64 { return parts[i].Amount })
	}
	if !metercore.FinitePositive(total) {
		return false
	}
	var sum, correction float64
	for _, part := range parts {
		if !(part.Amount >= 0 && part.Amount <= total) {
			return false
		}
		y := part.Amount - correction
		next := sum + y
		correction = (next - sum) - y
		sum = next
	}
	return sum <= total || sum-total <= total*0x1p-52
}

func compositionTrack(peek func() (float64, []CompositionPart), version *ui.Memo[uint64]) ui.Element {
	row := ui.Row().Style(s.Width(s.Fill), s.Height(8), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(row)
	row.Style(
		s.Radius(func() float32 { return min(tokens.Get().Radius.Control, 4) }),
		s.Background(func() s.Color { return tokens.Get().Border.Subtle }),
	)
	rtl := mount.WatchRTL(ui.Current(), row)
	return row.Children(func() {
		canvas := ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).AccessHidden(true)
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			total, parts := peek()
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			right := rtl.Peek()
			var offset float64
			for i, part := range parts {
				if part.Amount <= 0 {
					continue
				}
				span := r
				start := float32(offset)
				offset += float64(r.W) * (part.Amount / total)
				span.W = float32(offset) - start
				span.X += start
				if right {
					span.X = r.X + r.W - float32(offset)
				}
				p.Fill(span, metertrack.Ink(p, tok, part.Color, metertrack.UsageColor(tok.Accent, i)), 0)
			}
		})
		paintutil.RepaintOn(func() any {
			var rev uint64
			if version != nil {
				rev = version.Get()
			}
			return struct {
				rev, stamp uint64
				rtl        bool
			}{rev, paintutil.TokenStamp(tokens.Get()), rtl.Get()}
		}, canvas)
	})
}
