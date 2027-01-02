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
	*controls
	state       *SettingsState
	value       ui.Reader[SettingsValue]
	opts        SettingsOptions
	tint        settings.SliderEdit
	themeReset  *ui.Signal[uint64]
	layoutReset *ui.Signal[uint64]
	font        readingFont
}

// SettingsPanel renders theme, typography and motion settings with an
// optional pinnable preview. The host owns value and applies edits from
// the callbacks. A nil state uses mount-local state. A nil value disables
// editing. Leave FillHeight and ViewportHeight unset in a scrolling host.
// Disable the panel by chaining Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
func SettingsPanel(state *SettingsState, value ui.Reader[SettingsValue], o SettingsOptions) ui.Element {
	nilValue := readers.IsNil(value)
	if nilValue {
		value = zeroSettingsReader{}
	}
	if state == nil {
		state = new(SettingsState)
		viewmount.Bind(state, nil)
	}
	state.init()

	if !isFinite32(o.ViewportHeight) || o.ViewportHeight <= 0 {
		o.ViewportHeight = 0
	}
	bounded := o.FillHeight || o.ViewportHeight > 0
	var fillStyle s.Attr
	if o.FillHeight {
		fillStyle = s.Of(s.Height(s.Fill), s.MinHeight(0))
	}

	root := settings.Page(settings.PageOptions{MaxWidth: o.MaxWidth, Gap: 24}, nil).DimDisabled(false)
	if o.FillHeight {
		root.Style(fillStyle)
	}
	var rootSize ui.Reader[ui.Size]
	if bounded && !o.HideHeader {
		rootSize = root.Size()
	}
	u := newControls(root, nilValue)
	build := func() {
		p := &panel{controls: u, state: state, value: value, opts: o}
		p.initDrafts()
		if !o.HideHeader {
			p.mountHeader(bounded, rootSize)
		}
		p.stage()
	}
	root.Children(func() {
		if nilValue {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(24), fillStyle).Disabled(true).DimDisabled(false).Children(build)
			return
		}
		build()
	})
	return root
}

func (p *panel) mountHeader(bounded bool, rootSize ui.Reader[ui.Size]) {
	if !bounded {
		p.header()
		return
	}
	maxHeaderH := func() s.Length {
		h := float32(0)
		if rootSize != nil {
			h = rootSize.Get().Height
		}
		if h <= 0 {
			if p.opts.ViewportHeight > 0 {
				return s.Px(max(96, p.opts.ViewportHeight*0.45))
			}
			return s.Auto
		}
		// Reserve a usable viewport for the stage below even when Description is very long.
		return s.Px(max(72, min(h*0.45, h-204)))
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.MaxHeight(maxHeaderH)).Children(func() {
		p.header()
	})
}

func (p *panel) header() {
	o := p.opts
	settings.PageHeader(settings.PageHeaderOptions{
		Title:       p.title("appearancePageTitle", o.Title),
		Context:     func() string { return p.locale().summary(p.value.Get()) },
		Description: p.title("appearancePageDesc", o.Description),
		Actions: func() {
			disabled := func() bool { return TotalModifiedCount(p.value.Get()) == 0 }
			btn := button.Button(p.label("appearanceRestoreDefaults"), button.Options{
				Icon:  icons.RotateCcw,
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Disabled(disabled)
			btn.OnClick(p.action(btn, func() {
				if TotalModifiedCount(p.value.Peek()) != 0 {
					p.resetAll()
				}
			}))
		},
	}).Style(s.NoShrink(true))
}

func (p *panel) stage() {
	o, st := p.opts, p.state
	bounded := o.FillHeight || o.ViewportHeight > 0
	body := func() {
		p.themeSection()
		p.layoutSection()
		p.motionSection()
	}
	preview := func() {
		ui.Show(st.PreviewExpanded, func() {
			live := readers.Func[SettingsValue](func() SettingsValue {
				v := p.value.Get()
				v.Theme.Tint = p.tint.PreviewTint(v.Theme.Tint)
				return v
			})
			p.workbench(&st.Theme, live, o.AvailableWidth)
		})
	}
	var (
		refocus   bool
		curToggle ui.Element
	)
	ui.OnCleanup(func() {
		curToggle = ui.Element{}
	})
	stageOpts := settings.PinnedStageOptions{
		Title:  p.label("appearanceStageTitle"),
		Status: func() string { return p.status() },
		Scroll: st.PreviewScroll,
		Gap:    22,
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
			}).Style(s.Height(22), s.Padding(0, 7), microFont())

			if bounded && !refocus && curToggle.Valid() && curToggle != btn && ui.Untrack(curToggle.Focused) && p.enabledPeek() {
				refocus = true
			}
			curToggle = btn

			wasFocused := ui.Untrack(btn.Focused)
			if bounded {
				readers.WatchBool(btn.Focused, func(next, _ bool) {
					wasFocused = next
				})
				ui.OnCleanup(func() {
					if curToggle == btn {
						curToggle = ui.Element{}
						if wasFocused && p.enabledPeek() {
							refocus = true
						}
					}
				})
			}

			btn.OnClick(p.action(btn, func() {
				refocus = bounded && ui.Untrack(btn.Focused)
				st.PreviewExpanded.Set(!st.PreviewExpanded.Peek())
			}))
			if refocus {
				if c := p.context(); c != nil {
					c.Post(func() {
						if !refocus || curToggle != btn {
							return
						}
						refocus = false
						if *p.alive && curToggle.Valid() && p.enabled() && !c.FocusInOverlay() && !ui.Untrack(c.Root().FocusWithin) {
							curToggle.Focus()
						}
					})
				}
			}
		},
	}
	// Unbounded panels rely on the host for scrolling. Bounded panels use
	// one scroll region, owned by PinnedStage when expanded and by the
	// panel's ScrollView when collapsed or hidden.
	if !bounded {
		if o.HidePreview {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(22)).Children(body)
		} else {
			settings.PinnedStage(nil, stageOpts, preview, body)
		}
		return
	}
	var bounds s.Attr
	if o.FillHeight {
		bounds = s.Of(s.Basis(0), s.Grow(1), s.MinHeight(0))
	} else {
		bounds = s.Of(s.Basis(s.Auto), s.Grow(0), s.MinHeight(0), s.Height(o.ViewportHeight))
	}
	if o.HidePreview {
		ui.ScrollView().TrackScroll(st.PreviewScroll).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 2, 16), s.Gap(22), bounds).Children(body)
		return
	}
	viewmount.KeyedBool(st.PreviewExpanded.Get, func(expanded bool) {
		if expanded {
			opts := stageOpts
			opts.FillHeight = o.FillHeight
			if !o.FillHeight {
				opts.ViewportHeight = o.ViewportHeight
			}
			settings.PinnedStage(st.PreviewPinned, opts, preview, body).Style(bounds)
			return
		}
		ui.ScrollView().TrackScroll(st.PreviewScroll).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 2, 16), s.Gap(22), bounds).Children(func() {
			settings.PinnedStage(nil, stageOpts, nil, body)
		})
	})
}

func (p *panel) status() string {
	t := p.value.Get().Theme
	tint := p.tint.PreviewTint(t.Tint)
	return i18n.TextFor(string(p.locale()), "appearanceStageStatus", map[string]any{
		"size": int(math.Round(readingSize(t))),
		"tint": int(math.Round(float64(tint.Percent(theme.DefaultTintAmount)))),
	})
}

func microFont() s.Attr {
	return theme.Style(func(t *theme.Tokens) s.Attr { return s.FontSize(t.Typography.Micro) })
}

// A callback may immediately switch to another profile. Never apply the
// remaining parts of a reset to that profile.
func (p *panel) resetAll() {
	p.state.ResetDrafts()
	if !p.enabled() {
		return
	}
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
		p.applyTheme(func(t *theme.AppearanceOptions) {
			p.resetThemeSectionFields(t)
			t.Typography = theme.TypographyOptions{}
		})
	}
}
