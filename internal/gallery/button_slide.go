package gallery

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	slideConfirmID         = "button-slide-confirm"
	slideConfirmPage       = 792
	slideConfirmStageWidth = 416
)

type slideConfirmDemo struct {
	Confirmed, Async, Large, Disabled, ReduceMotion *ui.Signal[bool]
	Count                                           *ui.Signal[int]
	due                                             *ui.Signal[time.Time]
	PrimaryConfirmed, NeutralConfirmed              *ui.Signal[bool]
	PrimaryCount, NeutralCount                      int
}

type slideConfirmFamily struct {
	initialized           bool
	Form, Module, Preview slideConfirmDemo
}

func (f *slideConfirmFamily) ensure() *slideConfirmFamily {
	if f.initialized {
		return f
	}
	makeDemo := func(async bool) slideConfirmDemo {
		return slideConfirmDemo{
			Confirmed: ui.NewSignal(false), Async: ui.NewSignal(async), Large: ui.NewSignal(false),
			Disabled: ui.NewSignal(false), ReduceMotion: ui.NewSignal(false),
			Count: ui.NewSignal(0), due: ui.NewSignal(time.Time{}),
			PrimaryConfirmed: ui.NewSignal(false), NeutralConfirmed: ui.NewSignal(false),
		}
	}
	*f = slideConfirmFamily{Form: makeDemo(true), Module: makeDemo(true), Preview: makeDemo(false)}
	f.initialized = true
	return f
}

func slideConfirmCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "slideConfirm"+key, args...)
}

func (d *slideConfirmDemo) busy() bool { return !d.due.Get().IsZero() }

func (d *slideConfirmDemo) onDangerConfirm() {
	d.Count.Set(d.Count.Peek() + 1)
	if d.Async.Peek() {
		d.due.Set(ui.Current().Now().Add(1600 * time.Millisecond))
	}
}

func (d *slideConfirmDemo) resetDanger() {
	d.Confirmed.Set(false)
	d.due.Set(time.Time{})
}

func (d *slideConfirmDemo) resetVariants() {
	d.PrimaryConfirmed.Set(false)
	d.NeutralConfirmed.Set(false)
}

func renderSlideConfirmDanger(d *slideConfirmDemo) {
	c := ui.Current()
	track := ui.Column().Style(style.AlignSelf(style.Center), style.Width(slideConfirmStageWidth), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Align(style.Center), style.Gap(12))
	bindButtonDeadline(track, d.due, func() { d.due.Set(time.Time{}) })
	track.Children(func() {
		theme.WithReducedMotion(d.ReduceMotion, func() {
			ui.DynamicOn(d.Large.Get, func(large bool) {
				size := theme.ControlMedium
				if large {
					size = theme.ControlLarge
				}
				slideconfirm.Confirm(d.Confirmed, func() string { return slideConfirmCopy(c.Locale(), "DangerLabel") }, slideconfirm.Options{
					Variant:        slideconfirm.Danger,
					Size:           size,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "DangerArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "DangerConfirmed") },
					BusyLabel:      func() string { return slideConfirmCopy(c.Locale(), "DangerBusy") },
					Busy:           d.busy,
					OnConfirm:      d.onDangerConfirm,
				}).Disabled(d.Disabled.Get).Style(style.Width(style.Fill))
			})
		}).Style(style.Width(style.Fill))
	})
}

func renderSlideConfirmVariants(d *slideConfirmDemo) {
	c := ui.Current()
	muted := style.Palette.TextMuted
	theme.WithReducedMotion(d.ReduceMotion, func() {
		ui.Column().Style(style.AlignSelf(style.Center), style.Width(slideConfirmStageWidth), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Align(style.Start), style.Gap(16)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(6)).Children(func() {
				ui.Text(func() string { return slideConfirmCopy(c.Locale(), "PrimaryCaption") }).Style(buttonCaptionSize(), style.FontWeight(600), style.TextColor(muted))

				slideconfirm.Confirm(d.PrimaryConfirmed, func() string { return slideConfirmCopy(c.Locale(), "PrimaryLabel") }, slideconfirm.Options{
					Variant:        slideconfirm.Primary,
					Icon:           icons.Rocket,
					ArmedIcon:      icons.Zap,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "PrimaryArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "PrimaryConfirmed") },
					OnConfirm:      func() { d.PrimaryCount++ },
				}).Disabled(d.Disabled.Get).Style(style.Width(style.Fill))
			})
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(6)).Children(func() {
				ui.Text(func() string { return slideConfirmCopy(c.Locale(), "NeutralCaption") }).Style(buttonCaptionSize(), style.FontWeight(600), style.TextColor(muted))
				slideconfirm.Confirm(d.NeutralConfirmed, func() string { return slideConfirmCopy(c.Locale(), "NeutralLabel") }, slideconfirm.Options{
					Variant:        slideconfirm.Neutral,
					Icon:           icons.Lock,
					ArmedIcon:      icons.LockOpen,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "NeutralArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "NeutralConfirmed") },
					OnConfirm:      func() { d.NeutralCount++ },
				}).Disabled(d.Disabled.Get).Style(style.Width(style.Fill))
			})
		})
	}).Style(style.AlignSelf(style.Center), style.Width(style.Fill))
}

func renderSlideConfirmPreview(d *slideConfirmDemo) {
	c := ui.Current()
	slideconfirm.Confirm(d.Confirmed, func() string { return slideConfirmCopy(c.Locale(), "PreviewLabel") }, slideconfirm.Options{
		Variant:        slideconfirm.Danger,
		Size:           theme.ControlSmall,
		ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "DangerConfirmed") },
	}).Style(style.Width(248))
}

func (s *State) slideConfirmDetail() documentDetail {
	s.SlideConfirms.ensure()
	d := &s.SlideConfirms.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SlideConfirms.Module
	}
	return documentDetail{
		Stages: []documentStage{
			{
				ID:    "slide-confirm-danger",
				Title: slideConfirmCopy(s.locale, "DangerTitle"),
				Preview: func(_ float32) {
					renderSlideConfirmDanger(d)
				},
				Settings: func() {
					c := ui.Current()
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Async, checkbox.Options{Label: func() string { return slideConfirmCopy(c.Locale(), "OptAsync") }})
						checkbox.Checkbox(d.Large, checkbox.Options{Label: func() string { return slideConfirmCopy(c.Locale(), "OptLarge") }})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return slideConfirmCopy(c.Locale(), "OptDisabled") }})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: func() string { return slideConfirmCopy(c.Locale(), "OptReduced") }})
						button.Button(func() string { return slideConfirmCopy(c.Locale(), "Reset") }, button.Options{
							Style: button.Style{Size: button.Small},
							Icon:  icons.RotateCcw,
						}).Disabled(func() bool { return !d.Confirmed.Get() && !d.busy() }).OnClick(d.resetDanger)
					})
				},
				Feedback: func() {
					c := ui.Current()
					ui.Text(func() string {
						locale := c.Locale()
						switch {
						case d.busy():
							return slideConfirmCopy(locale, "BusyFeedback")
						case d.Confirmed.Get():
							return slideConfirmCopy(locale, "DoneFeedback", map[string]any{"count": d.Count.Get()})
						default:
							return slideConfirmCopy(locale, "ReadyFeedback")
						}
					}).Style(buttonBodySize(), buttonSecondaryInk(), style.LineHeight(1.6)).Role(ui.RoleStatus)
				},
			},
			{
				ID:      "slide-confirm-variants",
				Title:   slideConfirmCopy(s.locale, "VariantsTitle"),
				Preview: func(_ float32) { renderSlideConfirmVariants(d) },
				Settings: func() {
					c := ui.Current()
					button.Button(func() string { return slideConfirmCopy(c.Locale(), "ResetVariants") }, button.Options{
						Style: button.Style{
							Size: button.Small,
						},
						Icon: icons.RotateCcw,
					}).Disabled(func() bool { return !d.PrimaryConfirmed.Get() && !d.NeutralConfirmed.Get() }).OnClick(d.resetVariants)
				},
			},
		},
		Code: compiledExample("SlideConfirm-01"),
	}
}

func slideConfirmCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            slideConfirmPage,
		ID:               slideConfirmID,
		Name:             slideConfirmCopy("zh-Hans", "Name"),
		ShortName:        slideConfirmCopy("zh-Hans", "Name"),
		Purpose:          slideConfirmCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "按钮",
		Category:         "基础与动作",
		Topic:            "button",
		Guide:            "button",
		sourceFile:       "button_slide.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.slideConfirmDetail() },
	}
}
