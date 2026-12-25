package settings

import (
	"fmt"
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	// Title supplies the primary label for the tint concentration row.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Leading optionally renders a leading icon or custom visual beside Title.
	Leading func()
	// Global selects global default tint semantics (unset tracks DefaultTintPercent 40% instead of following global).
	Global bool
	// Step sets the slider increment in percentage points; it must evenly divide
	// the 0–100 range (for example 1, 2, 5, 10, 20, 25, or 50). Non-positive,
	// non-finite, or non-dividing values fall back to 5.
	Step float64
	// ResetLabel overrides the localized label for the inline reset button.
	ResetLabel prop.Text
	// OnChange runs during transient drag previews as the slider moves.
	OnChange func()
	// OnCommit runs once when a tint concentration edit is committed to the bound signal.
	OnCommit func()
	// OnCancel runs when an uncommitted drag preview is aborted and rolled back.
	OnCancel func()
	// OnReset runs when the user resets the tint concentration back to unset.
	OnReset func()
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
	if step <= 0 || slidercore.ValidateScale(0, 100, step) != slidercore.ScaleOK {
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

	type tintSyncSnap struct {
		tint    theme.Tint
		inhBits uint64
	}
	canonicalF64 := func(v float64) uint64 {
		if math.IsNaN(v) {
			return 0x7ff8000000000001
		}
		if v == 0 {
			return 0
		}
		return math.Float64bits(v)
	}
	readers.WatchAny(func() any {
		return tintSyncSnap{
			tint:    tint.Get(),
			inhBits: canonicalF64(inheritedPctMemo.Get()),
		}
	}, func(nextRaw, _ any) {
		next := nextRaw.(tintSyncSnap)
		activeEdit.syncTint(tint, next.tint, math.Float64frombits(next.inhBits))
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

		scale := &tintScale{}
		box := ui.Box().Style(s.Width(s.Fill), s.MinWidth(0)).Placer(scale)
		rtl := mount.WatchRTL(cWeak.Value(), box)
		font := ui.NewMemo(func() theme.TextStyle {
			tok := rowTokens.Get()
			family := tok.Typography.UIFont
			if family == "" && tok.Native != nil {
				family = tok.Native.Font
			}
			return theme.TextStyle{Font: family, Size: tok.Typography.Micro}
		})
		labelStyle := func() s.Attr {
			return s.Of(font.Get().Attr(), s.FontFeatures("tnum"), s.SingleLine(true))
		}
		box.Children(func() {
			style := s.Of(s.Dynamic(labelStyle), s.Ellipsis("…"),
				s.TextColor(func() s.Color {
					tok := rowTokens.Get()
					if hostDisabled.Get() {
						return tok.Disabled.Text
					}
					return tok.Text.Muted
				}))
			scale.start = ui.Text(settingsText(cWeak, "settingsTintScaleMono")).Style(style)
			scale.middle = ui.Text(midText).Style(style)
			scale.end = ui.Text(settingsText(cWeak, "settingsTintScaleVivid")).Style(style)
		})
		// Reserve the longest reference even while the default label is
		// shorter. A change of the inherited value must not move the next row.
		ui.Effect(func() {
			c := cWeak.Value()
			if c == nil {
				return
			}
			loc := i18nui.ResolveLocaleIn(c)
			attrs := labelStyle()
			width := func(key string, pct int) float32 {
				text := i18nui.TextFor(loc, key, map[string]any{"pct": pct})
				return c.ShapeText(text, attrs, 0).Width
			}
			scale.startW = c.ShapeText(i18nui.TextFor(loc, "settingsTintScaleMono", nil), attrs, 0).Width
			scale.defaultW = width("settingsTintDefault", int(theme.DefaultTintPercent))
			scale.reserve = scale.defaultW
			if !o.Global {
				scale.reserve = max(scale.reserve, width("settingsTintFollowGlobal", 100))
			}
			box.Relayout()
		})
		ui.Effect(func() {
			scale.fraction = float32(inheritedPctMemo.Get() / 100)
			scale.rtl = rtl.Get()
			box.Relayout()
		})
	})
}

// tintScale places the three native labels using the track width from
// this layout pass. Text measurement includes inherited font attributes.
type tintScale struct {
	start, middle, end                          ui.Element
	fraction, startW, defaultW, reserve, height float32
	rtl                                         bool
}

// ContentSize reports the height of the last placement.
func (p *tintScale) ContentSize() (float32, float32) { return 0, p.height }

// Place keeps the reference on its tick whenever both endpoints leave room.
func (p *tintScale) Place(w, _ float32) {
	sw, sh := p.start.MeasureWithin(w, math.MaxFloat32)
	ew, eh := p.end.MeasureWithin(w, math.MaxFloat32)
	mw, mh := p.middle.MeasureWithin(w, math.MaxFloat32)
	place := func(el ui.Element, x, y, width, height float32) {
		if p.rtl {
			x = w - x - width
		}
		el.Place(x, y, width, height)
	}
	gap := float32(theme.SpaceTight)
	place(p.start, 0, 0, sw, sh)
	var endY float32
	if sw+gap+ew > w {
		endY = sh + theme.SpaceMicro
	}
	place(p.end, w-ew, endY, ew, eh)
	p.height = max(sh, endY+eh)
	lo, hi := sw+gap, w-ew-gap
	defX := w * float32(theme.DefaultTintPercent) / 100
	var y float32
	// Parent text attributes such as letter spacing also apply to the
	// endpoints. Account for them when reserving the alternate label.
	ratio := float32(1)
	if p.startW > 0 {
		ratio = max(ratio, sw/p.startW)
	}
	half := p.defaultW * ratio / 2
	if hi-lo < max(p.reserve*ratio, mw) || defX-half < lo || defX+half > hi {
		lo, hi = 0, w
		y = p.height + theme.SpaceMicro
	}
	x := max(lo, min(hi-mw, p.fraction*w-mw/2))
	place(p.middle, x, y, mw, mh)
	p.height = max(p.height, y+mh)
}
