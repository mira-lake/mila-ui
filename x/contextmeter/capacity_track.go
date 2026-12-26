package contextmeter

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextCapacityTrack draws comparable category amounts against the window,
// falling back to observed usage when categories are absent or incomparable.
// Known overage saturates the rail and retains a specific over-window notice;
// an invalid window leaves the rail empty. With unknown usage, comparable
// categories may still fill the rail alongside an unavailable total.
// Invalid comparable compositions retain meter.CompositionTrack's fallback.
func ContextCapacityTrack(read func() ContextSnapshot) ui.Element {
	c := ui.Current()
	readSnap := snapshotReader(read)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(theme.SpaceInline),
	)
	tokens := paintutil.ObserveTheme(root)

	var curPlan metercore.CapacityTrackPlan
	var hasPlan bool
	planVer := readers.VersionMemo(func() bool {
		snap := readSnap()
		next := metercore.PlanContextCapacityTrack(
			toCoreAmount(snap.Used),
			toCoreAmount(snap.Window),
			len(snap.Categories) > 0 && snap.CategoriesComparable,
		)
		if !hasPlan || next != curPlan {
			curPlan = next
			hasPlan = true
			return true
		}
		return false
	})
	readPlan := func() metercore.CapacityTrackPlan { planVer.Get(); return curPlan }

	root.Children(func() {
		ui.Show(func() bool { return readPlan().Mode == metercore.CapacityTrackUnknown }, func() {
			metertrack.CapacityTrack(8, tokens, func() s.Color {
				return metertrack.EmptyColor(*tokens.Get(), true)
			}).Role(ui.RoleGroup).Label(i18n.Live(c, "capacityUnknown"))
		}, func() {
			partsMemo := readers.MemoFunc(func() *[]meter.CompositionPart {
				plan := readPlan()
				tok := tokens.Get()
				snap := readSnap()
				tone := contextPercentTone(*tok, plan.Ratio, plan.Known).Mark
				var parts []meter.CompositionPart
				switch plan.Mode {
				case metercore.CapacityTrackOver:
					// This is observed overage, not an invalid category decomposition.
					parts = []meter.CompositionPart{{Amount: plan.Total, Color: tone}}
				case metercore.CapacityTrackCategories:
					parts = make([]meter.CompositionPart, 0, len(snap.Categories))
					for i, cat := range snap.Categories {
						amount := math.NaN()
						if cat.Value.Known {
							amount = cat.Value.Amount
						}
						parts = append(parts, meter.CompositionPart{Amount: amount, Color: contextCapacityCategoryColor(*tok, i, cat)})
					}
				default:
					parts = []meter.CompositionPart{{Amount: snap.Used.Amount, Color: tone}}
				}
				return &parts
			}, func(a, b *[]meter.CompositionPart) bool {
				as, bs := *a, *b
				if len(as) != len(bs) {
					return false
				}
				for i := range as {
					if as[i].Color != bs[i].Color || as[i].Text != bs[i].Text || !metertrack.SameFloat64(as[i].Amount, bs[i].Amount) {
						return false
					}
				}
				return true
			})
			meter.CompositionTrack(
				func() float64 { return readPlan().Total },
				func() []meter.CompositionPart { return *partsMemo.Get() },
				meter.CompositionOptions{Fallback: i18n.Live(c, "capacityCompositionUnknown")},
			)
		})

		noticeMemo := ui.NewMemo(func() string {
			loc := i18n.ResolveLocaleIn(c)
			switch readPlan().Notice {
			case metercore.NoticeContextUnknown:
				return i18n.TextFor(loc, "capacityUnknown", nil)
			case metercore.NoticeOver:
				return i18n.TextFor(loc, "capacityOver", nil)
			default:
				return ""
			}
		})
		ui.Text(noticeMemo.Get).Style(
			s.SingleLine(true),
			paintutil.Caption(tokens),
		).Tooltip(noticeMemo.Get).Role(ui.RoleStatus).Hidden(func() bool { return noticeMemo.Get() == "" })
	})

	return root
}

func contextCapacityCategoryColor(tok theme.Tokens, index int, cat ContextCategory) s.Color {
	if cat.Color.Themed() {
		return cat.Color
	}
	if cat.Color != s.Transparent && cat.Color.IsSet() {
		return cat.Color
	}
	return metertrack.UsageColor(tok.Accent, index)
}
