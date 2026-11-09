package mila

import "github.com/egoist/mygo/ui"

// EnvironmentRef identifies the running environment observation, not input model selection.
type EnvironmentRef struct{ Session, Window, Source, Version string }

// EnvironmentOptions uses actual names/values. Unknown values carry explicit
// provenance in ValueOptions.Detail. Expanded is a host-owned card-type local
// preference, initialized false only when no preference exists.
type EnvironmentOptions struct {
	Ref        EnvironmentRef
	Summary    string
	Values     []ValueOptions
	Expanded   *bool
	Preference func(EnvironmentRef, bool)
}

// EnvironmentCard reuses InfoCard/native disclosure/StableValue. No storage or
// mount defaults are applied; the host can reuse the same preference across sessions.
func EnvironmentCard(c *ui.Context, o EnvironmentOptions) ui.Element {
	if o.Expanded == nil {
		return ui.Element{}
	}
	return InfoCard(c).FillWidth().MinWidth(0).Children(func() {
		p := ui.CollapsibleBase(c, o.Expanded)
		StyleButton(c, p.Trigger, ButtonStyle{Variant: Quiet, Size: Small}).FillWidth().MinWidth(0).Label("执行环境 · " + o.Summary).Children(func() {
			arrow := "›"
			if *o.Expanded {
				arrow = "⌄"
			}
			ui.Text(c, arrow).Shrink(0)
			ui.Text(c, "执行环境 · "+o.Summary).SingleLine().Grow(1).MinWidth(0)
		}).OnClick(func() {
			if o.Preference != nil {
				o.Preference(o.Ref, *o.Expanded)
			}
		})
		p.Panel(func() {
			ui.Column(c).Gap(SpaceControl).Children(func() {
				for n, v := range o.Values {
					c.Key(n)
					StableValue(c, v)
				}
			})
		})
	})
}
