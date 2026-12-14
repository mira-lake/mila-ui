package settings

import (
	"fmt"
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TintRowOptions configures a standardized semantic color concentration row
// bound directly to a caller-owned *ui.Signal[theme.Tint]. When Global is
// false, an unset tint follows the active appearance's DefaultTint and shows a
// localized "Follow global" readout; live drag previews are observed through
// SliderEdit.PreviewTint while the tint signal is written only on commit, and
// Reset clears tint back to the zero value. When Global is true, an unset tint
// tracks DefaultTintPercent (40%) and displays a localized "Default 40%"
// readout. Disable the row using native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type TintRowOptions struct {
	Title       prop.Text
	Description prop.Text
	Leading     func()
	Global      bool
	Step        float64
	ResetLabel  prop.Text
	OnChange    func()
	OnCommit    func()
	OnCancel    func()
	OnReset     func()
}

// TintRow renders a standalone semantic color concentration setting row bound
// to tint. Retain one zero-initialized SliderEdit per row and window.
func TintRow(edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	return renderTintRow(SurfaceGrouped, false, edit, tint, o)
}

// TintRow adds a standardized semantic color concentration setting row inside
// the section. Retain one zero-initialized SliderEdit per row and window.
func (sc *Scope) TintRow(edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	surface, nested := sc.resolve()
	return sc.wrapItem(func() {
		renderTintRow(surface, nested, edit, tint, o)
	})
}

func tintPercentFloat64(t theme.Tint) float64 {
	return math.Round(float64(t.Percent(theme.DefaultTintAmount))*100) / 100
}

func (s *SliderEdit) syncTint(sig *ui.Signal[theme.Tint], val theme.Tint, inheritedPct float64) {
	s.ensureSignals()
	committedPct := inheritedPct
	if val.IsSet() {
		committedPct = tintPercentFloat64(val)
	}
	if !s.tintInit || s.tintSrc != sig || s.tintBase != val || (!val.IsSet() && s.tintRef != inheritedPct) {
		s.tintInit = true
		s.source = nil
		s.tintSrc = sig
		s.tintBase = val
		s.tintRef = inheritedPct
		s.applyExternalDraft(committedPct)
	}
}

func renderTintRow(surface SectionSurface, nested bool, edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	if tint == nil {
		return ui.Element{}
	}
	cWeak := weak.Make(ui.Current())

	activeEdit := edit
	if activeEdit == nil {
		activeEdit = &SliderEdit{}
	}
	activeEdit.ensureSignals()

	step := o.Step
	if math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
		step = 5
	}

	tokens := theme.TokensOf()

	titleMemo := ui.NewMemo(func() string {
		if t := prop.ReadText(o.Title); t != "" {
			return t
		}
		return i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "settingsTintTitle", nil)
	})

	inheritedPctMemo := ui.NewMemo(func() float64 {
		if o.Global {
			return float64(theme.DefaultTintPercent)
		}
		return tintPercentFloat64(tokens.Get().DefaultTint)
	})

	var (
		hasSnap  bool
		lastTint theme.Tint
		lastInh  float64
		snapRev  uint64
	)
	readers.WatchUint64(func() uint64 {
		val := tint.Get()
		inh := inheritedPctMemo.Get()
		if !hasSnap || val != lastTint || inh != lastInh {
			hasSnap = true
			lastTint = val
			lastInh = inh
			snapRev++
		}
		return snapRev
	}, func(_, _ uint64) {
		activeEdit.syncTint(tint, lastTint, lastInh)
	})

	valueText := func() string {
		curBase := tint.Get()
		previewTint := activeEdit.PreviewTint(curBase)
		shown := int(math.Round(activeEdit.currentDraft()))
		loc := i18nui.ResolveLocaleIn(cWeak.Value())
		switch {
		case previewTint.IsSet():
			return fmt.Sprintf("%d%%", shown)
		case o.Global:
			return i18nui.TextFor(loc, "settingsTintDefault", map[string]any{"pct": shown})
		default:
			return i18nui.TextFor(loc, "settingsTintFollowGlobal", map[string]any{"pct": shown})
		}
	}

	modified := func() bool {
		return tint.Get().IsSet()
	}

	onReset := func() {
		inh := inheritedPctMemo.Peek()
		activeEdit.gen++
		activeEdit.dragging = false
		activeEdit.tintBase = theme.Tint{}
		activeEdit.tintRef = inh
		activeEdit.base = inh
		activeEdit.draft.Set(inh)
		activeEdit.remount.Set(activeEdit.gen)
		tint.Set(theme.Tint{})
		activeEdit.bump()
		if o.OnReset != nil {
			o.OnReset()
		}
	}

	midText := func() string {
		loc := i18nui.ResolveLocaleIn(cWeak.Value())
		midPct := int(math.Round(inheritedPctMemo.Get()))
		if !o.Global && midPct != int(math.Round(float64(theme.DefaultTintPercent))) {
			return i18nui.TextFor(loc, "settingsTintFollowGlobal", map[string]any{"pct": midPct})
		}
		return i18nui.TextFor(loc, "settingsTintDefault", map[string]any{"pct": midPct})
	}

	return renderStackedRowWithControl(surface, nested, StackedRowOptions{
		Title:       titleMemo.Get,
		Description: o.Description,
		Leading:     o.Leading,
		Value:       valueText,
		Modified:    modified,
		ResetLabel:  o.ResetLabel,
		OnReset:     onReset,
	}, func(rowTokens ui.Reader[*theme.Tokens], hostDisabled *settingsDisabled) {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).DimDisabled(false).Children(func() {
			activeEdit.mountSlider(0, 100, slider.ElasticSliderOptions{
				Label:    titleMemo.Get,
				Step:     step,
				Slim:     true,
				OnChange: o.OnChange,
				OnCommit: o.OnCommit,
				OnCancel: o.OnCancel,
			}, func(dv float64) {
				next := theme.TintPercent(float32(dv))
				activeEdit.tintBase = next
				activeEdit.base = dv
				activeEdit.draft.Set(dv)
				tint.Set(next)
				activeEdit.bump()
			}, func() bool {
				return activeEdit.tintSrc == tint && tint.Peek() == activeEdit.tintBase
			})
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
		).Children(func() {
			scaleStyle := s.Of(
				paintutil.MicroSize(rowTokens),
				s.FontFeatures("tnum"),
				s.TextColor(func() s.Color {
					tok := rowTokens.Get()
					if hostDisabled.Get() {
						return tok.Disabled.Text
					}
					return tok.Text.Muted
				}),
			)
			ui.Text(settingsText(cWeak, "settingsTintScaleMono")).Style(scaleStyle)
			ui.Text(midText).Style(scaleStyle)
			ui.Text(settingsText(cWeak, "settingsTintScaleVivid")).Style(scaleStyle)
		})
	})
}
