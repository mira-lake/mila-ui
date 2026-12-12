package settings

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// readout. Optional *Func fields override their static counterparts reactively
// when non-nil.
type TintRowOptions struct {
	TintFunc         func() *ui.Signal[theme.Tint]
	Title            string
	TitleFunc        func() string
	Description      string
	DescriptionFunc  func() string
	Leading          func()
	Global           bool
	GlobalFunc       func() bool
	Step             float64
	StepFunc         func() float64
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	ResetLabel       string
	ResetLabelFunc   func() string
	OnChange         func()
	OnCommit         func()
	OnCancel         func()
	OnReset          func()
}

// TintRow renders a standalone semantic color concentration setting row bound
// to tint. Retain one zero-initialized SliderEdit per row and window.
func TintRow(edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	return renderTintRow(func() SectionSurface { return SurfaceGrouped }, false, edit, tint, o)
}

// TintRow adds a standardized semantic color concentration setting row inside
// the section. Retain one zero-initialized SliderEdit per row and window.
func (sc *Scope) TintRow(edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	surface, nested, disabled := sc.resolve(o.Disabled, o.DisabledFunc)
	o.Disabled = false
	o.DisabledFunc = disabled
	return sc.wrapItem(func() {
		renderTintRow(surface, nested, edit, tint, o)
	})
}

func tintPercentFloat64(t theme.Tint) float64 {
	return math.Round(float64(t.Percent(theme.DefaultTintAmount))*100) / 100
}

type tintSourceSnap struct {
	sig          *ui.Signal[theme.Tint]
	val          theme.Tint
	inheritedPct float64
}

func (s *SliderEdit) syncTintSnap(snap tintSourceSnap) {
	s.ensureSignals()
	if snap.sig == nil {
		if !s.tintInit || s.tintSrc != nil || s.tintRef != snap.inheritedPct {
			s.tintInit = true
			s.tintSrc = nil
			s.source = nil
			s.tintBase = theme.Tint{}
			s.base = snap.inheritedPct
			s.tintRef = snap.inheritedPct
			s.draftSig.Set(ui.NewSignal(snap.inheritedPct))
			s.bump()
		}
		return
	}
	committedPct := snap.inheritedPct
	if snap.val.IsSet() {
		committedPct = tintPercentFloat64(snap.val)
	}
	if !s.tintInit || s.tintSrc != snap.sig || s.tintBase != snap.val || (!snap.val.IsSet() && s.tintRef != snap.inheritedPct) {
		s.tintInit = true
		s.source = nil
		s.tintSrc = snap.sig
		s.tintBase = snap.val
		s.tintRef = snap.inheritedPct
		s.base = committedPct
		s.draftSig.Set(ui.NewSignal(committedPct))
		s.bump()
	}
}

func renderTintRow(readSurface func() SectionSurface, nested bool, edit *SliderEdit, tint *ui.Signal[theme.Tint], o TintRowOptions) ui.Element {
	if tint == nil && o.TintFunc == nil {
		return ui.Element{}
	}
	c := ui.Current()
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readGlobal := readers.Value(o.Global, o.GlobalFunc)
	readStep := readers.Value(o.Step, o.StepFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)
	readResetLabel := readers.Value(o.ResetLabel, o.ResetLabelFunc)

	activeEdit := edit
	if activeEdit == nil {
		activeEdit = &SliderEdit{}
	}
	activeEdit.ensureSignals()

	activeTintSig := ui.NewMemo(func() *ui.Signal[theme.Tint] {
		if o.TintFunc != nil {
			return o.TintFunc()
		}
		return tint
	})

	type tintOwnerIdentity struct {
		sig *ui.Signal[theme.Tint]
		gen uint64
	}
	var lastTintOwner *ui.Signal[theme.Tint]
	var tintOwnerGen uint64
	tintOwnerMemo := ui.NewMemo(func() tintOwnerIdentity {
		sig := activeTintSig.Get()
		if tintOwnerGen == 0 || sig != lastTintOwner {
			lastTintOwner = sig
			tintOwnerGen++
		}
		return tintOwnerIdentity{sig: sig, gen: tintOwnerGen}
	})
	readers.WatchSnapshot(tintOwnerMemo.Get, func(_, _ tintOwnerIdentity) {})
	readResetOwner := func() any { return ui.Untrack(tintOwnerMemo.Get) }

	effectiveDisMemo := ui.NewMemo(func() bool {
		return readOwnDis() || activeTintSig.Get() == nil
	})

	tokens := theme.TokensOf()

	titleMemo := ui.NewMemo(func() string {
		if t := readTitle(); t != "" {
			return t
		}
		return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsTintTitle", nil)
	})

	stepMemo := ui.NewMemo(func() float64 {
		step := readStep()
		if math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
			return 5
		}
		return step
	})

	inheritedPctMemo := ui.NewMemo(func() float64 {
		if readGlobal() {
			return float64(theme.DefaultTintPercent)
		}
		return tintPercentFloat64(tokens.Get().DefaultTint)
	})

	readers.WatchSnapshot(func() tintSourceSnap {
		sig := activeTintSig.Get()
		inh := inheritedPctMemo.Get()
		if sig == nil {
			return tintSourceSnap{inheritedPct: inh}
		}
		return tintSourceSnap{sig: sig, val: sig.Get(), inheritedPct: inh}
	}, func(next, _ tintSourceSnap) {
		activeEdit.syncTintSnap(next)
	})

	valueTextMemo := ui.NewMemo(func() string {
		sig := activeTintSig.Get()
		var curBase theme.Tint
		if sig != nil {
			curBase = sig.Get()
		}
		previewTint := activeEdit.PreviewTint(curBase)
		shown := int(math.Round(activeEdit.currentDraft()))
		loc := i18nui.ResolveLocaleIn(c)
		switch {
		case previewTint.IsSet():
			return fmt.Sprintf("%d%%", shown)
		case readGlobal():
			return i18nui.TextFor(loc, "settingsTintDefault", map[string]any{"pct": shown})
		default:
			return i18nui.TextFor(loc, "settingsTintFollowGlobal", map[string]any{"pct": shown})
		}
	})

	modifiedMemo := ui.NewMemo(func() bool {
		if sig := activeTintSig.Get(); sig != nil {
			return sig.Get().IsSet()
		}
		return false
	})

	onReset := func() {
		sig := ui.Untrack(activeTintSig.Get)
		if sig == nil {
			return
		}
		inh := inheritedPctMemo.Peek()
		activeEdit.activeDragDraft = nil
		activeEdit.tintBase = theme.Tint{}
		activeEdit.tintRef = inh
		activeEdit.base = inh
		activeEdit.draftSig.Set(ui.NewSignal(inh))
		sig.Set(theme.Tint{})
		activeEdit.bump()
		if o.OnReset != nil {
			o.OnReset()
		}
	}

	midTextMemo := ui.NewMemo(func() string {
		loc := i18nui.ResolveLocaleIn(c)
		midPct := int(math.Round(inheritedPctMemo.Get()))
		if !readGlobal() && midPct != int(math.Round(float64(theme.DefaultTintPercent))) {
			return i18nui.TextFor(loc, "settingsTintFollowGlobal", map[string]any{"pct": midPct})
		}
		return i18nui.TextFor(loc, "settingsTintDefault", map[string]any{"pct": midPct})
	})

	return renderStackedRowWithResetOwner(readSurface, nested, StackedRowOptions{
		TitleFunc:        titleMemo.Get,
		DescriptionFunc:  readDesc,
		Leading:          o.Leading,
		ValueFunc:        valueTextMemo.Get,
		ModifiedFunc:     modifiedMemo.Get,
		ResetLabelFunc:   readResetLabel,
		OnReset:          onReset,
		DisabledFunc:     effectiveDisMemo.Get,
		ReduceMotionFunc: readReduce,
	}, readResetOwner, func() {
		slider.ElasticSlider(activeEdit.draftSig.Peek(), 0, 100, slider.ElasticSliderOptions{
			ValueFunc:        activeEdit.draftSig.Get,
			LabelFunc:        titleMemo.Get,
			StepFunc:         stepMemo.Get,
			Slim:             true,
			DisabledFunc:     effectiveDisMemo.Get,
			ReduceMotionFunc: readReduce,
			OnChange: func() {
				activeEdit.activeDragDraft = activeEdit.draftSig.Peek()
				if o.OnChange != nil {
					o.OnChange()
				}
			},
			OnCommit: func() {
				sig := activeTintSig.Peek()
				d := activeEdit.draftSig.Peek()
				activeEdit.activeDragDraft = nil
				if sig == nil || d == nil || activeEdit.tintSrc != sig || sig.Peek() != activeEdit.tintBase {
					return
				}
				dv := d.Peek()
				next := theme.TintPercent(float32(dv))
				activeEdit.tintBase = next
				activeEdit.base = dv
				sig.Set(next)
				activeEdit.bump()
				if o.OnCommit != nil {
					o.OnCommit()
				}
			},
			OnCancel: func() {
				dragDraft := activeEdit.activeDragDraft
				activeEdit.activeDragDraft = nil
				sig := activeTintSig.Peek()
				curDraft := activeEdit.draftSig.Peek()
				if sig == nil || curDraft == nil || activeEdit.tintSrc != sig || sig.Peek() != activeEdit.tintBase {
					return
				}
				if dragDraft != nil && dragDraft != curDraft {
					return
				}
				if o.OnCancel != nil {
					o.OnCancel()
				}
			},
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
		).Children(func() {
			scaleStyle := s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(
					s.FontSize(tok.Typography.Micro),
					s.FontFeatures("tnum"),
					s.TextColor(tok.Text.Muted),
					s.Disabled(s.TextColor(tok.Disabled.Text)),
				)
			})
			ui.Text(func() string { return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsTintScaleMono", nil) }).Style(scaleStyle)
			ui.Text(midTextMemo).Style(scaleStyle)
			ui.Text(func() string { return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsTintScaleVivid", nil) }).Style(scaleStyle)
		})
	})
}
