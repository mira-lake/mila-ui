package settings

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TintRowOptions configures a standardized semantic color concentration row
// bound directly to a caller-owned *theme.Tint. When Global is false, an unset
// tint follows the active appearance's DefaultTint and shows a localized
// "Follow global" readout; dragging writes an explicit percentage and Reset
// clears *tint back to the zero value. When Global is true, an unset tint
// tracks DefaultTagTintPercent (40%) and displays a localized "Default 40%"
// readout.
type TintRowOptions struct {
	Title       string
	Description string
	Leading     func()
	Global      bool
	Step        float64
	Disabled    bool
	ResetLabel  string
	OnChange    func()
	OnCommit    func()
	OnReset     func()
}

// TintRow renders a standalone semantic color concentration setting row bound
// to tint. Retain one zero-initialized SliderEdit per row and window.
func TintRow(c *ui.Context, edit *SliderEdit, tint *theme.Tint, o TintRowOptions) ui.Element {
	return renderTintRow(c, SurfaceGrouped, false, edit, tint, o)
}

// TintRow adds a standardized semantic color concentration setting row inside
// the section. Retain one zero-initialized SliderEdit per row and window.
func (s *Scope) TintRow(c *ui.Context, edit *SliderEdit, tint *theme.Tint, o TintRowOptions) ui.Element {
	surface := SurfaceGrouped
	nested := false
	if s != nil {
		surface = s.surface
		nested = s.nested
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderTintRow(c.Key("inner"), surface, nested, edit, tint, o)
	})
}

func tintPercentFloat64(t theme.Tint) float64 {
	return math.Round(float64(t.Percent(theme.DefaultTagTintAmount))*100) / 100
}

func (s *SliderEdit) syncTint(tint *theme.Tint, inheritedPct float64) *float64 {
	committedPct := inheritedPct
	if tint.IsSet() {
		committedPct = tintPercentFloat64(*tint)
	}
	if s.draft == nil || s.tintSrc != tint || s.tintBase != *tint || (!tint.IsSet() && s.tintRef != inheritedPct) {
		s.source = nil
		s.tintSrc = tint
		s.tintBase = *tint
		s.tintRef = inheritedPct
		s.base = committedPct
		s.draft = new(float64)
		*s.draft = committedPct
	}
	return s.draft
}

func renderTintRow(c *ui.Context, surface SectionSurface, nested bool, edit *SliderEdit, tint *theme.Tint, o TintRowOptions) ui.Element {
	if tint == nil {
		return ui.Element{}
	}
	tok := theme.TokensOf(c)

	title := o.Title
	if title == "" {
		title = i18nui.Text(c, "settingsTintTitle", nil)
	}
	step := o.Step
	if math.IsNaN(step) || math.IsInf(step, 0) || step <= 0 {
		step = 5
	}

	inheritedPct := float64(theme.DefaultTagTintPercent)
	if !o.Global {
		inheritedPct = tintPercentFloat64(tok.DefaultTint)
	}

	var draft *float64
	if edit != nil {
		draft = edit.syncTint(tint, inheritedPct)
	}
	livePct := inheritedPct
	if draft != nil {
		livePct = *draft
	} else if tint.IsSet() {
		livePct = tintPercentFloat64(*tint)
	}

	shown := int(math.Round(livePct))
	var valueText string
	switch {
	case tint.IsSet():
		valueText = fmt.Sprintf("%d%%", shown)
	case o.Global:
		valueText = i18nui.Text(c, "settingsTintDefault", map[string]any{"pct": shown})
	default:
		valueText = i18nui.Text(c, "settingsTintFollowGlobal", map[string]any{"pct": shown})
	}

	onReset := func() {
		*tint = theme.Tint{}
		if edit != nil {
			edit.draft = nil
			edit.tintBase = theme.Tint{}
			edit.tintRef = inheritedPct
		}
		if o.OnReset != nil {
			o.OnReset()
		}
	}

	return renderStackedRow(c, surface, nested, StackedRowOptions{
		Title:       title,
		Description: o.Description,
		Leading:     o.Leading,
		Value:       valueText,
		Modified:    tint.IsSet(),
		ResetLabel:  o.ResetLabel,
		OnReset:     onReset,
		Disabled:    o.Disabled,
	}, func() {
		activeEdit := edit
		activeDraft := draft
		if activeEdit == nil {
			holder := ui.Box(c.Key("tint-edit-host")).Absolute().Size(0, 0).PassThrough().AccessHidden(true)
			activeEdit = ui.Local(holder, "tint-edit", func() SliderEdit { return SliderEdit{} })
			activeDraft = activeEdit.syncTint(tint, inheritedPct)
		}
		curEdit, curDraft := activeEdit, activeDraft
		slider.ElasticSlider(c.Key("tint-slider"), curDraft, 0, 100, slider.ElasticSliderOptions{
			Label:    title,
			Step:     step,
			Slim:     true,
			Disabled: o.Disabled,
			OnChange: func() {
				if curEdit.draft != curDraft {
					return
				}
				next := theme.TintPercent(float32(*curDraft))
				*tint = next
				curEdit.tintBase = next
				curEdit.base = *curDraft
				if o.OnChange != nil {
					o.OnChange()
				}
			},
			OnCommit: func() {
				if curEdit.draft != curDraft {
					return
				}
				next := theme.TintPercent(float32(*curDraft))
				*tint = next
				curEdit.tintBase = next
				curEdit.base = *curDraft
				if o.OnCommit != nil {
					o.OnCommit()
				}
			},
		})
		scaleRow := ui.Row(c.Key("tint-scale")).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center)
		scaleInk := tok.Text.Muted
		if o.Disabled || scaleRow.IsDisabled() {
			scaleInk = tok.Disabled.Text
		}
		defaultPct := int(math.Round(float64(theme.DefaultTagTintPercent)))
		scaleRow.Children(func() {
			ui.Text(c, i18nui.Text(c, "settingsTintScaleMono", nil)).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
			ui.Text(c, i18nui.Text(c, "settingsTintDefault", map[string]any{"pct": defaultPct})).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
			ui.Text(c, i18nui.Text(c, "settingsTintScaleVivid", nil)).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
		})
	})
}
