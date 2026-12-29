package appearance

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	uimount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func (p *panel) applyTheme(change func(*theme.AppearanceOptions)) {
	if p.opts.OnThemeChange == nil {
		return
	}
	next := p.value.Peek().Theme
	next.Mode = normalizeMode(next.Mode)
	change(&next)
	p.opts.OnThemeChange(next)
}

func (p *panel) updateTheme(change func(*theme.AppearanceOptions)) {
	if p.opts.OnThemeChange == nil || !p.enabled() {
		return
	}
	p.applyTheme(change)
}

func (p *panel) section(key string, count func(SettingsValue) int, reset func(), body func(*settings.Scope)) {
	settings.Section(settings.SectionOptions{
		Title:         p.label(key + "Title"),
		Description:   p.label(key + "Desc"),
		ModifiedCount: func() int { return count(p.value.Get()) },
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}, body)
}

func (p *panel) row(key string, modified func(SettingsValue) bool, reset func()) settings.RowOptions {
	return settings.RowOptions{
		Title:       p.label(key + "Title"),
		Description: p.label(key + "Desc"),
		Modified:    func() bool { return modified(p.value.Get()) },
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}
}

func (p *panel) disclosure(sc *settings.Scope, open *ui.Signal[bool], key string, summary func() string, modified func(SettingsValue) bool, reset func(), body func(*settings.Scope)) {
	sc.DisclosureRow(open, settings.DisclosureRowOptions{
		Title:       p.label(key + "Title"),
		Description: p.label(key + "Desc"),
		Summary:     summary,
		Modified:    func() bool { return modified(p.value.Get()) },
		OnReset: func() {
			if p.enabled() {
				reset()
			}
		},
	}, func() { settings.Nested(body) })
}

func (p *panel) segments(row settings.RowOptions, allow func() bool, read func() string, list func() []segmented.SegmentOption, apply func(string)) {
	v, change := uimount.MirrorString(read, func(id string) {
		if p.enabled() && (allow == nil || allow()) {
			apply(id)
		}
	})
	segmented.Segmented(v, list, segmented.Options{
		Recessed: true,
		Label:    row.Title,
		Size:     button.Small,
		OnChange: func(string) { change() },
	})
}

func (p *panel) switchRow(sc *settings.Scope, row settings.RowOptions, read func(SettingsValue) bool, apply func(bool)) {
	sc.Row(row, func() {
		src := ui.NewMemo(func() bool { return read(p.value.Get()) })
		v := ui.NewSignal(src.Peek())
		readers.WatchBool(src.Get, func(next, _ bool) { v.Set(next) })
		change := func() {
			if p.enabled() {
				apply(v.Peek())
			}
			v.Set(src.Peek())
		}
		toggle.Switch(v, toggle.SwitchOptions{
			Label: row.Title,
		}).OnChange(change)
	})
}

func (p *panel) selectField(label func() string, read func() string, choices func() []picker.SelectOption, apply func(string), extra func()) {
	p.selectFieldWith(picker.SelectOptions{Label: label}, read, choices, apply, extra)
}

func (p *panel) selectFieldWith(opts picker.SelectOptions, read func() string, choices func() []picker.SelectOption, apply func(string), extra func()) {
	ui.Column().Style(s.Width(204), s.MaxWidth(s.Percent(100)), s.Gap(6)).Children(func() {
		v, change := uimount.MirrorString(read, func(id string) {
			if p.enabled() {
				apply(id)
			}
		})
		opts.PopupWidth = 220
		opts.OnChange = change
		picker.Select(v, choices, opts).Style(s.Width(s.Fill), s.MinWidth(0))
		if extra != nil {
			extra()
		}
	})
}
