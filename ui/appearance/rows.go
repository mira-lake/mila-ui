package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func (p *panel) updateTheme(change func(*theme.AppearanceOptions)) {
	if p.opts.OnThemeChange == nil || !p.enabled() {
		return
	}
	next := p.value.Peek().Theme
	next.Mode = normalizeMode(next.Mode)
	change(&next)
	p.opts.OnThemeChange(next)
}

func (p *panel) section(key string, count func(SettingsValue) int, reset func(), body func(*settings.Scope)) {
	settings.Section(settings.SectionOptions{
		TitleFunc: p.label(key + "Title"), DescriptionFunc: p.label(key + "Desc"),
		ModifiedCountFunc: func() int { return count(p.value.Get()) },
		DisabledFunc:      p.disabled, ReduceMotionFunc: p.reduced,
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}, body)
}

func (p *panel) row(key string, modified func(SettingsValue) bool, reset func()) settings.RowOptions {
	return settings.RowOptions{
		TitleFunc: p.label(key + "Title"), DescriptionFunc: p.label(key + "Desc"),
		ModifiedFunc: func() bool { return modified(p.value.Get()) },
		DisabledFunc: p.disabled, ReduceMotionFunc: p.reduced,
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}
}

func (p *panel) disclosure(sc *settings.Scope, open *ui.Signal[bool], key string, summary func() string, modified func(SettingsValue) bool, reset func(), body func(*settings.Scope)) {
	sc.DisclosureRow(open, settings.DisclosureRowOptions{
		TitleFunc: p.label(key + "Title"), DescriptionFunc: p.label(key + "Desc"),
		SummaryFunc: summary, ModifiedFunc: func() bool { return modified(p.value.Get()) },
		DisabledFunc: p.disabled, ReduceMotionFunc: p.reduced,
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}, func() { settings.Nested(body) })
}

func (p *panel) segments(row settings.RowOptions, read func() string, list func() []segmented.SegmentOption, apply func(string)) {
	v, change := field(read, func(id string) {
		if p.enabled() && !ui.Untrack(row.DisabledFunc) {
			apply(id)
		}
	})
	theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
		segmented.Segmented(v, list, segmented.Options{
			Label: row.TitleFunc, Size: button.Small,
			OnChange: func(string) { change() },
		}).Disabled(row.DisabledFunc)
	})
}

func (p *panel) switchRow(sc *settings.Scope, row settings.RowOptions, read func(SettingsValue) bool, apply func(bool)) {
	sc.Row(row, func() {
		src := ui.NewMemo(func() bool { return read(p.value.Get()) })
		v := ui.NewSignal(src.Peek())
		ui.Watch(src.Get, func(next, _ bool) { v.Set(next) })
		change := func() {
			if p.enabled() {
				apply(v.Peek())
			}
			v.Set(src.Peek())
		}
		theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
			toggle.Switch(v, toggle.SwitchOptions{
				Label: row.TitleFunc,
			}).Disabled(p.disabled).OnChange(change)
		})
	})
}

func (p *panel) selectField(label func() string, read func() string, choices func() []picker.SelectOption, apply func(string), extra func()) {
	ui.Column().Style(s.Width(204), s.MaxWidth(s.Percent(100)), s.Gap(6)).Children(func() {
		v, change := field(read, func(id string) {
			if p.enabled() {
				apply(id)
			}
		})
		theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
			picker.Select(v, choices, picker.SelectOptions{
				Label: label, PopupWidth: 220,
				OnChange: change,
			}).Disabled(p.disabled).Style(s.Width(s.Fill), s.MinWidth(0))
		}).Style(s.Width(s.Fill), s.MinWidth(0))
		if extra != nil {
			extra()
		}
	})
}
