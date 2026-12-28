package meter

import (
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

type compositionSegment struct {
	amount float64
	color  s.Color
}

func sameCompositionSegments(cur []compositionSegment, next []CompositionPart) bool {
	if len(cur) != len(next) {
		return false
	}
	for i := range cur {
		if cur[i].amount != next[i].Amount || cur[i].color != next[i].Color {
			return false
		}
	}
	return true
}

func copyCompositionSegments(dst []compositionSegment, src []CompositionPart) []compositionSegment {
	if len(src) == 0 {
		return nil
	}
	if cap(dst) < len(src) || cap(dst) > 2*len(src) {
		dst = make([]compositionSegment, len(src))
	} else {
		dst = dst[:len(src)]
	}
	for i, part := range src {
		dst[i] = compositionSegment{amount: part.Amount, color: part.Color}
	}
	return dst
}

func mountCompositionTrack(total any, source readers.List[CompositionPart], fallback prop.Text) ui.Element {
	readTotal, totalDyn := floatSource(total)
	readParts, partsDyn, initialParts := readers.InitialSlice(source.Static, source.Live)
	if !partsDyn && !totalDyn {
		value := readTotal()
		segs := copyCompositionSegments(nil, initialParts)
		if !validComposition(value, segs) {
			return mount.Text(fallback).Role(ui.RoleStatus)
		}
		return compositionTrack(func() (float64, []compositionSegment) { return value, segs }, nil)
	}
	var value float64
	var parts []compositionSegment
	var valid bool
	version := readers.VersionMemo(func() bool {
		next, list := readTotal(), readParts()
		if value == next && sameCompositionSegments(parts, list) {
			return false
		}
		value = next
		parts = copyCompositionSegments(parts, list)
		valid = validComposition(value, parts)
		return true
	})
	return ui.Box().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool { version.Get(); return valid }, func() {
			compositionTrack(func() (float64, []compositionSegment) { version.Peek(); return value, parts }, version)
		}, func() { mount.Text(fallback).Role(ui.RoleStatus) })
	})
}

func validComposition(total float64, parts []compositionSegment) bool {
	return metercore.ValidComposition(total, len(parts), func(i int) float64 { return parts[i].amount })
}

func compositionTrack(peek func() (float64, []compositionSegment), version *ui.Memo[uint64]) ui.Element {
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
				if part.amount <= 0 {
					continue
				}
				span := r
				start := float32(offset)
				offset += float64(r.W) * (part.amount / total)
				span.W = float32(offset) - start
				span.X += start
				if right {
					span.X = r.X + r.W - float32(offset)
				}
				p.Fill(span, metertrack.Ink(p, tok, part.color, metertrack.UsageColor(tok.Accent, i)), 0)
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
