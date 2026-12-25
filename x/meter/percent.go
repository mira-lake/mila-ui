package meter

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}

// ContextPercentColor returns the shared context occupancy tone: below 70% is
// Success, 70% to below 90% is Warning, and 90% or above is Danger. Invalid or
// unknown observations use neutral status ink. These are presentation bands,
// independent of a host's compaction threshold or execution policy. When tok
// is nil, it samples a non-reactive fallback snapshot of the active window's
// scoped tokens (or default Light tokens outside a window); pass tokens.Get()
// from [theme.TokensOf] inside reactive closures to track theme changes.
func ContextPercentColor(tok *theme.Tokens, v ContextSnapshot) s.Color {
	ratio, known := contextPercentRatio(v)
	return contextPercentTone(*resolveTokens(tok), ratio, known).Text
}

func contextPercentRatio(v ContextSnapshot) (float64, bool) {
	return metercore.ContextPercentRatio(toCoreAmount(v.Used), toCoreAmount(v.Window))
}

func contextPercentTone(tok theme.Tokens, ratio float64, known bool) theme.Tone {
	return occupancyTone(tok, metercore.ClassifyOccupancy(ratio, known))
}

func occupancyTone(tok theme.Tokens, severity metercore.OccupancySeverity) theme.Tone {
	switch severity {
	case metercore.OccupancyDanger:
		return tok.Status.Danger
	case metercore.OccupancyWarning:
		return tok.Status.Warning
	case metercore.OccupancyNormal:
		return tok.Status.Success
	default:
		return tok.Status.Neutral
	}
}

func contextPercentText(c *ui.Context, v ContextSnapshot, ratio float64, known bool) string {
	return metercore.FormatOccupancyPercent(ratio, known, v.Percent, i18n.TextFor(i18n.ResolveLocaleIn(c), "usageUnknownValue", nil))
}

// ContextPercent is the reusable, unboxed context occupancy reading. Used and
// Window determine its tone; a supplied Percent preserves host formatting for
// those same observations, otherwise it uses one decimal place. Unknown is a
// neutral dash and overflow remains above 100%. FontSize and FontWeight can be
// adjusted on the returned native element to express local visual hierarchy.
func ContextPercent(read func() ContextSnapshot) ui.Element {
	c := ui.Current()
	readSnap := snapshotReader(read)

	root := ui.Box().Style(
		s.FontWeight(s.Medium),
	)
	tokens := paintutil.ObserveTheme(root)
	reading := newPercentReading(c, readSnap)

	root.Style(
		paintutil.BodySize(tokens),
		s.TextColor(func() s.Color {
			rk := reading()
			return contextPercentTone(*tokens.Get(), rk.ratio, rk.known).Text
		}),
	)

	root.Children(func() {
		metricText(
			func() string { return reading().text },
			func() float64 {
				r := reading()
				if !r.known {
					return math.NaN()
				}
				return r.ratio
			},
		)
	})

	return root
}

type percentReading struct {
	ratio float64
	known bool
	text  string
}

func newPercentReading(c *ui.Context, readSnap func() *ContextSnapshot) func() percentReading {
	var cur percentReading
	var has bool
	ver := readers.VersionMemo(func() bool {
		snap := readSnap()
		r, known := contextPercentRatio(*snap)
		next := percentReading{ratio: r, known: known, text: contextPercentText(c, *snap, r, known)}
		if !has || next != cur {
			cur = next
			has = true
			return true
		}
		return false
	})
	return func() percentReading { ver.Get(); return cur }
}

func buildContextPercent(
	c *ui.Context,
	readSnap func() *ContextSnapshot,
	tokens ui.Reader[*theme.Tokens],
) ui.Element {
	reading := newPercentReading(c, readSnap)
	return metricText(
		func() string { return reading().text },
		func() float64 {
			r := reading()
			if !r.known {
				return math.NaN()
			}
			return r.ratio
		},
	).Style(
		s.FontWeight(s.Medium),
		paintutil.BodySize(tokens),
		s.TextColor(func() s.Color {
			rk := reading()
			return contextPercentTone(*tokens.Get(), rk.ratio, rk.known).Text
		}),
	)
}
