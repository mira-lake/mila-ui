package meter

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextPercentColorForTokens returns the shared context occupancy tone
// resolved against tok without accessing a window context.
func ContextPercentColorForTokens(tok theme.Tokens, v ContextSnapshot) s.Color {
	ratio, known := contextPercentRatio(v)
	return contextPercentTone(tok, ratio, known).Text
}

// ContextPercentColor returns the shared context occupancy tone: below 70% is
// Success, 70% to below 90% is Warning, and 90% or above is Danger. Invalid or
// unknown observations use neutral status ink. These are presentation bands,
// independent of a host's compaction threshold or execution policy. Safe to call
// outside a window (falling back to default theme tokens).
func ContextPercentColor(v ContextSnapshot) s.Color {
	if mount.CurrentOrNil() != nil {
		return ContextPercentColorForTokens(*theme.TokensOf().Get(), v)
	}
	return ContextPercentColorForTokens(theme.TokensFor(nil), v)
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
func ContextPercent[V ContextSnapshotSource](v V) ui.Element {
	read, dynamic := snapshotSource(v)
	return mountContextPercent(read, dynamic, motion.Reduced(false))
}

func mountContextPercent(readSnap func() ContextSnapshot, snapDyn bool, reduced ui.Reader[bool]) ui.Element {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Box().Style(
		s.FontWeight(s.Medium),
	)
	probe := observeMotion(root)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})

	reading := newPercentReading(c, readSnap)

	reduceFn := func() bool {
		red := reduced.Get()
		dis := probe.disabled()
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		return red || dis || wh || !wa || !iv
	}

	if snapDyn {
		watchMetricRoll(probe, &alive, reading.text, reading.value, reduceFn)
	}

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		rk := reading.Get()
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.TextColor(contextPercentTone(*tok, rk.ratio, rk.known).Text),
		)
	}))

	root.Children(func() {
		metricText(reading.text, reading.value, reduceFn)
	})

	return root
}

type percentReading struct {
	ratio float64
	known bool
	text  string
}

type percentMemo struct {
	ui.Reader[percentReading]
}

func newPercentReading(c *ui.Context, readSnap func() ContextSnapshot) percentMemo {
	return percentMemo{readers.Memo(func() percentReading {
		snap := readSnap()
		r, known := contextPercentRatio(snap)
		return percentReading{r, known, contextPercentText(c, snap, r, known)}
	})}
}

func (m percentMemo) text() string { return m.Get().text }

func (m percentMemo) value() float64 {
	r := m.Get()
	if !r.known {
		return math.NaN()
	}
	return r.ratio
}

func buildContextPercent(
	c *ui.Context,
	readSnap func() ContextSnapshot,
	tokens ui.Reader[*theme.Tokens],
	reduceFunc func() bool,
) ui.Element {
	return newPercentReading(c, readSnap).build(tokens, reduceFunc)
}

func (reading percentMemo) build(tokens ui.Reader[*theme.Tokens], reduceFunc func() bool) ui.Element {
	return metricText(reading.text, reading.value, reduceFunc).Style(
		s.FontWeight(s.Medium),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			rk := reading.Get()
			return s.Of(
				s.FontSize(tok.Typography.Body),
				s.TextColor(contextPercentTone(*tok, rk.ratio, rk.known).Text),
			)
		}),
	)
}
