package meter

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	if currentContextOrNil() != nil {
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
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readSnap, snapDyn := snapshotSource(v)
	reduced := motion.Reduced(false)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()

	root := ui.Box().Style(
		s.FontWeight(s.Medium),
	)
	probe := attachHostProbe(root, nil)
	tokens := probe.Tokens()
	inView := root.InView(ui.InViewOptions{})

	ratioMemo := ui.NewMemo(func() struct {
		ratio float64
		known bool
	} {
		r, k := contextPercentRatio(readSnap())
		return struct {
			ratio float64
			known bool
		}{r, k}
	})

	reduceFn := func() bool {
		red := reduced.Get()
		dis := probe.Disabled().Get()
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		return red || dis || wh || !wa || !iv
	}

	if snapDyn {
		var rollUntil time.Time
		disWatcher := newSyncDisableWatcher(probe, &alive, func() bool {
			return !rollUntil.IsZero() && c.Now().Before(rollUntil) && !ui.Untrack(reduceFn)
		}, func() {
			rollUntil = time.Time{}
		})
		ui.Watch(reduceFn, func(red, _ bool) {
			if alive && red {
				rollUntil = time.Time{}
				disWatcher.Stop()
			}
		})
		watchInit := false
		ui.Watch(ratioMemo.Get, func(_, _ struct {
			ratio float64
			known bool
		}) {
			if !alive {
				return
			}
			if !watchInit {
				watchInit = true
				return
			}
			if !ui.Untrack(reduceFn) {
				rollUntil = c.Now().Add(motion.SpringNumericMetric.Duration + 400*time.Millisecond)
				disWatcher.Start()
			}
		})
	}

	root.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		rk := ratioMemo.Get()
		return s.Of(
			s.FontSize(tok.Typography.Body),
			s.TextColor(contextPercentTone(*tok, rk.ratio, rk.known).Text),
		)
	}))

	root.Children(func() {
		textFn := func() string {
			rk := ratioMemo.Get()
			return contextPercentText(c, readSnap(), rk.ratio, rk.known)
		}
		valFn := func() float64 {
			rk := ratioMemo.Get()
			if !rk.known {
				return math.NaN()
			}
			return rk.ratio
		}
		metricText(textFn, valFn, reduceFn)
	})

	return root
}

func buildContextPercent(
	c *ui.Context,
	readSnap func() ContextSnapshot,
	tokens ui.Reader[*theme.Tokens],
	reduceFunc func() bool,
) ui.Element {
	ratioMemo := ui.NewMemo(func() struct {
		ratio float64
		known bool
	} {
		r, k := contextPercentRatio(readSnap())
		return struct {
			ratio float64
			known bool
		}{r, k}
	})
	textFn := func() string {
		rk := ratioMemo.Get()
		return contextPercentText(c, readSnap(), rk.ratio, rk.known)
	}
	valFn := func() float64 {
		rk := ratioMemo.Get()
		if !rk.known {
			return math.NaN()
		}
		return rk.ratio
	}
	return metricText(textFn, valFn, reduceFunc).Style(
		s.FontWeight(s.Medium),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			rk := ratioMemo.Get()
			return s.Of(
				s.FontSize(tok.Typography.Body),
				s.TextColor(contextPercentTone(*tok, rk.ratio, rk.known).Text),
			)
		}),
	)
}
