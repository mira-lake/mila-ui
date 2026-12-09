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
// "Follow global" readout; live drag previews are observed through
// SliderEdit.PreviewTint while *tint is written only on commit, and Reset
// clears *tint back to the zero value. When Global is true, an unset tint
// tracks DefaultTintPercent (40%) and displays a localized "Default 40%"
// readout.
type TintRowOptions struct {
	Title        string
	Description  string
	Leading      func()
	Global       bool
	Step         float64
	Disabled     bool
	ReduceMotion bool
	ResetLabel   string
	OnChange     func()
	OnCommit     func()
	OnCancel     func()
	OnReset      func()
}

// TintRow renders a standalone semantic color concentration setting row bound
// to tint. Retain one zero-initialized SliderEdit per row and window.
func TintRow(c *ui.Context, edit *SliderEdit, tint *theme.Tint, o TintRowOptions) ui.Element {
	return renderTintRow(c, SurfaceGrouped, false, edit, tint, o)
}

// TintRow adds a standardized semantic color concentration setting row inside
// the section. Retain one zero-initialized SliderEdit per row and window.
func (s *Scope) TintRow(c *ui.Context, edit *SliderEdit, tint *theme.Tint, o TintRowOptions) ui.Element {
	surface, nested, disabled := s.resolve(o.Disabled)
	o.Disabled = disabled
	return s.wrapItem(c, func() {
		renderTintRow(c.Key("inner"), surface, nested, edit, tint, o)
	})
}

func tintPercentFloat64(t theme.Tint) float64 {
	return math.Round(float64(t.Percent(theme.DefaultTintAmount))*100) / 100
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

	inheritedPct := float64(theme.DefaultTintPercent)
	if !o.Global {
		inheritedPct = tintPercentFloat64(tok.DefaultTint)
	}

	col, disabled, sampleDisabled := buildStackedRowShell(c, surface, nested, o.Disabled)
	activeEdit := edit
	if activeEdit == nil {
		activeEdit = ui.Local(col, "tint-edit", func() SliderEdit { return SliderEdit{} })
	}
	draft := activeEdit.syncTint(tint, inheritedPct)
	curBase := *tint
	previewTint := activeEdit.PreviewTint(curBase)

	shown := int(math.Round(*draft))
	var valueText string
	switch {
	case previewTint.IsSet():
		valueText = fmt.Sprintf("%d%%", shown)
	case o.Global:
		valueText = i18nui.Text(c, "settingsTintDefault", map[string]any{"pct": shown})
	default:
		valueText = i18nui.Text(c, "settingsTintFollowGlobal", map[string]any{"pct": shown})
	}

	onReset := func() {
		*tint = theme.Tint{}
		activeEdit.draft = nil
		activeEdit.tintBase = theme.Tint{}
		activeEdit.tintRef = inheritedPct
		if o.OnReset != nil {
			o.OnReset()
		}
	}

	midPct := int(math.Round(inheritedPct))
	midText := i18nui.Text(c, "settingsTintDefault", map[string]any{"pct": midPct})
	if !o.Global && midPct != int(math.Round(float64(theme.DefaultTintPercent))) {
		midText = i18nui.Text(c, "settingsTintFollowGlobal", map[string]any{"pct": midPct})
	}

	return populateStackedRow(c, col, surface, nested, StackedRowOptions{
		Title:       title,
		Description: o.Description,
		Leading:     o.Leading,
		Value:       valueText,
		Modified:    curBase.IsSet(),
		ResetLabel:  o.ResetLabel,
		OnReset:     onReset,
		Disabled:    o.Disabled,
	}, disabled, sampleDisabled, func() {
		curEdit, curDraft := activeEdit, draft
		slider.ElasticSlider(c.Key("tint-slider"), curDraft, 0, 100, slider.ElasticSliderOptions{
			Label:        title,
			Step:         step,
			Slim:         true,
			Disabled:     o.Disabled,
			ReduceMotion: o.ReduceMotion,
			OnChange: func() {
				if curEdit.draft != curDraft {
					return
				}
				if o.OnChange != nil {
					o.OnChange()
				}
			},
			OnCommit: func() {
				if curEdit.draft != curDraft || *tint != curBase {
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
			OnCancel: func() {
				if curEdit.draft != curDraft || curEdit.tintBase != curBase || *tint != curBase {
					return
				}
				if o.OnCancel != nil {
					o.OnCancel()
				}
			},
		})
		scaleRow := ui.Row(c.Key("tint-scale")).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center)
		scaleInk := tok.Text.Muted
		if disabled {
			scaleInk = tok.Disabled.Text
		}
		scaleRow.Children(func() {
			ui.Text(c, i18nui.Text(c, "settingsTintScaleMono", nil)).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
			ui.Text(c, midText).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
			ui.Text(c, i18nui.Text(c, "settingsTintScaleVivid", nil)).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(scaleInk)
		})
	})
}
