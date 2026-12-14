package appearance

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	viewmount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type panel struct {
	controls
	state   *SettingsState
	value   ui.Reader[SettingsValue]
	opts    SettingsOptions
	preview *ui.Memo[*SettingsValue]
	tint    *ui.Signal[theme.Tint]
	font    readingFont
	rebound bool
}

// SettingsPanel renders theme, typography and motion settings with an
// optional pinnable preview. The host owns value and applies edits from
// the callbacks. A nil state uses mount-local state. A nil value disables
// editing. Leave FillHeight and ViewportHeight unset in a scrolling host.
func SettingsPanel(state *SettingsState, value ui.Reader[SettingsValue], o SettingsOptions) ui.Element {
	fill := readers.Live(o.FillHeight, o.FillHeightFunc)
	pageSize := s.Dynamic(func() s.Attr {
		if fill() {
			return s.Of(s.Height(s.Fill), s.MinHeight(0))
		}
		return s.Of(s.Height(s.Auto), s.MinHeight(s.Auto))
	})
	var previous *SettingsState
	el := settings.Page(settings.PageOptions{MaxWidth: o.MaxWidth, Gap: 24}, func() {
		disabled := readers.Live(o.Disabled, o.DisabledFunc)
		reduced := readers.Live(o.ReduceMotion, o.ReduceMotionFunc)
		fallback := state
		if state == nil || o.StateFunc != nil {
			fallback = new(SettingsState)
		}
		readState := func() any {
			if o.StateFunc != nil {
				if st := o.StateFunc(); st != nil {
					return st
				}
			}
			return fallback
		}
		readValue := func() any { return readers.Resolve(value, o.ValueFunc) }
		mountControls(readState, readValue, o.StateFunc != nil || o.ValueFunc != nil, disabled, reduced, s.Of(pageSize, s.Gap(24)), func(u controls, state, live any) {
			st := state.(*SettingsState)
			v, _ := live.(ui.Reader[SettingsValue])
			if v == nil {
				v = ui.NewSignal(SettingsValue{})
			}
			st.init()
			p := &panel{controls: u, state: st, value: v, opts: o, rebound: st == previous}
			previous = st
			p.initDrafts()
			hideHeader := readers.Live(o.HideHeader, o.HideHeaderFunc)
			ui.Show(func() bool { return !hideHeader() }, p.header)
			p.stage()
		})
	}).Style(pageSize)
	if o.MaxWidthFunc != nil {
		maxW := o.MaxWidthFunc
		el.Style(s.MaxWidth(func() s.Length {
			w := maxW()
			if w > 0 {
				return s.Px(w)
			}
			if w < 0 {
				return s.Auto
			}
			return s.Px(780)
		}))
	}
	return el
}

func (p *panel) header() {
	o := p.opts
	settings.PageHeader(settings.PageHeaderOptions{
		Title:       p.title("appearancePageTitle", o.Title, o.TitleFunc),
		Context:     func() string { return p.locale().summary(p.value.Get()) },
		Description: p.title("appearancePageDesc", o.Description, o.DescriptionFunc),
		Actions: func() {
			disabled := func() bool { return p.disabled() || TotalModifiedCount(p.value.Get()) == 0 }
			btn := button.Button(p.label("appearanceRestoreDefaults"), button.Options{
				Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(disabled)
			btn.OnClick(p.action(btn, func() {
				if TotalModifiedCount(p.value.Peek()) != 0 {
					p.resetAll()
				}
			}))
		},
	}).Disabled(p.disabled).Style(s.NoShrink(true))
}

func (p *panel) stage() {
	o, st := p.opts, p.state
	height := readers.Live(o.ViewportHeight, o.ViewportHeightFunc)
	fill := readers.Live(o.FillHeight, o.FillHeightFunc)
	hidden := readers.Live(o.HidePreview, o.HidePreviewFunc)
	body := func() {
		p.themeSection()
		p.layoutSection()
		p.motionSection()
	}
	preview := func() {
		ui.Show(st.PreviewExpanded, func() {
			p.workbench(&st.Theme, p.preview, readers.Live(o.AvailableWidth, o.AvailableWidthFunc))
		})
	}
	c := ui.Current()
	var refocus bool
	stageOpts := settings.PinnedStageOptions{
		Title: p.label("appearanceStageTitle"), Status: p.status,
		Scroll: st.PreviewScroll, Gap: 22,
		HeaderExtra: func() {
			label := func() string {
				if st.PreviewExpanded.Get() {
					return p.locale().text("appearanceStageCollapse")
				}
				return p.locale().text("appearanceStageExpand")
			}
			btn := button.Button(label, button.Options{
				Icon: func() *ui.SVG {
					if st.PreviewExpanded.Get() {
						return icons.ChevronUp()
					}
					return icons.ChevronDown()
				},
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(p.disabled).Style(s.Height(22), s.Padding(0, 7), microFont())
			btn.OnClick(p.action(btn, func() {
				refocus = (ui.Untrack(fill) || ui.Untrack(height) > 0) && ui.Untrack(btn.Focused)
				st.PreviewExpanded.Set(!st.PreviewExpanded.Peek())
			}))
			if refocus {
				c.Post(func() {
					if btn.Valid() && refocus && p.enabled() {
						refocus = false
						btn.Focus()
					}
				})
			}
		},
	}
	// Unbounded panels rely on the host for scrolling. Bounded panels use
	// one scroll region, owned by PinnedStage when expanded and by the
	// panel's ScrollView when collapsed or hidden.
	type layout struct{ hidden, bounded, expanded, fill bool }
	viewmount.Keyed(func() layout {
		isFill := fill()
		bounded := isFill || height() > 0
		hide := hidden()
		return layout{hide, bounded, bounded && !hide && st.PreviewExpanded.Get(), isFill}
	}, func(l layout) {
		if !l.bounded {
			if l.hidden {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(22)).Children(body)
			} else {
				settings.PinnedStage(nil, stageOpts, preview, body).Disabled(p.disabled)
			}
			return
		}
		bounds := s.Dynamic(func() s.Attr {
			if fill() {
				return s.Of(s.Basis(0), s.Grow(1), s.MinHeight(0))
			}
			return s.Of(s.Basis(s.Auto), s.Grow(0), s.MinHeight(0), s.Height(height()))
		})
		if l.expanded {
			opts := stageOpts
			opts.FillHeight = l.fill
			if !l.fill {
				opts.ViewportHeight = ui.Untrack(height)
			}
			settings.PinnedStage(st.PreviewPinned, opts, preview, body).Disabled(p.disabled).Style(bounds)
			return
		}
		ui.ScrollView().TrackScroll(st.PreviewScroll).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 2, 16), s.Gap(22), bounds).Children(func() {
			if l.hidden {
				body()
				return
			}
			settings.PinnedStage(nil, stageOpts, nil, body).Disabled(p.disabled)
		})
	})
}

func (p *panel) status() string {
	t := p.preview.Get().Theme
	return i18n.TextFor(string(p.locale()), "appearanceStageStatus", map[string]any{
		"size": int(math.Round(readingSize(t))),
		"tint": int(math.Round(float64(t.Tint.Percent(theme.DefaultTintAmount)))),
	})
}

func microFont() s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Micro) })
}

// A callback may immediately switch to another profile. Never apply the
// remaining parts of a reset to that profile.
func (p *panel) resetAll() {
	p.state.ResetDrafts()
	o := p.opts
	if o.OnResetAll != nil {
		o.OnResetAll()
		return
	}
	if o.OnTintCommit != nil {
		o.OnTintCommit(theme.Tint{})
	}
	if o.OnCodeStyleChange != nil && p.enabled() {
		o.OnCodeStyleChange(codeblock.CodeStyleAuto)
	}
	if o.OnMotionChange != nil && p.enabled() {
		o.OnMotionChange(motion.Policy{})
	}
	if o.OnTooltipDelayChange != nil && p.enabled() {
		o.OnTooltipDelayChange(0)
	}
	if o.OnZoomChange != nil && p.enabled() {
		o.OnZoomChange(1)
	}
	if o.OnReadingWidthChange != nil && p.enabled() {
		o.OnReadingWidthChange(ReadingWidthRegular)
	}
	if o.OnThemeChange != nil && p.enabled() {
		o.OnThemeChange(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	}
}
