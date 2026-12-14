package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	slideConfirmID   = "button-slide-confirm"
	slideConfirmPage = 792
)

type slideConfirmCodeKey struct {
	locale                          string
	disabled, reduced, async, large bool
}

type slideConfirmDemo struct {
	Confirmed, Async, Large, Disabled, ReduceMotion *ui.Signal[bool]
	Count                                           *ui.Signal[int]
	due                                             *ui.Signal[time.Time]
	PrimaryConfirmed, NeutralConfirmed              *ui.Signal[bool]
	PrimaryCount, NeutralCount                      int
	code                                            exampleCodeCache
}

type slideConfirmFamily struct {
	Form, Module, Preview slideConfirmDemo
}

func newSlideConfirmFamily() slideConfirmFamily {
	makeDemo := func(async bool) slideConfirmDemo {
		return slideConfirmDemo{
			Confirmed: ui.NewSignal(false), Async: ui.NewSignal(async), Large: ui.NewSignal(false),
			Disabled: ui.NewSignal(false), ReduceMotion: ui.NewSignal(false),
			Count: ui.NewSignal(0), due: ui.NewSignal(time.Time{}),
			PrimaryConfirmed: ui.NewSignal(false), NeutralConfirmed: ui.NewSignal(false),
		}
	}
	return slideConfirmFamily{Form: makeDemo(true), Module: makeDemo(true), Preview: makeDemo(false)}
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

func (d *slideConfirmDemo) source(locale string) string {
	key := slideConfirmCodeKey{
		locale:   locale,
		disabled: d.Disabled.Get(),
		reduced:  d.ReduceMotion.Get(),
		async:    d.Async.Get(),
		large:    d.Large.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		size := "button.Medium"
		if key.large {
			size = "button.Large"
		}
		busyExpr := "Busy:           prop.False,"
		if key.async {
			busyExpr = "Busy:           running.Get, // host-owned in-flight job"
		}
		return fmt.Sprintf(`// Keep confirmed with the original object and window; reset it after failure or retry.
confirmed := ui.NewSignal(false)
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    button.SlideConfirm(confirmed, %q, button.SlideConfirmOptions{
        Variant:        button.SlideDanger,
        Size:           %s,
        ArmedLabel:     prop.Str(%q),
        ConfirmedLabel: prop.Str(%q),
        BusyLabel:      prop.Str(%q),
        %s
        OnConfirm:      requestDeleteWorktree, // runs once on threshold release
    }).Disabled(%t)
})`,
			key.reduced,
			slideConfirmCopy(locale, "DangerLabel"),
			size,
			slideConfirmCopy(locale, "DangerArmed"),
			slideConfirmCopy(locale, "DangerConfirmed"),
			slideConfirmCopy(locale, "DangerBusy"),
			busyExpr,
			key.disabled,
		)
	})
}

func renderSlideConfirmDanger(d *slideConfirmDemo) {
	c := ui.Current()
	track := ui.Column().Style(style.AlignSelf(style.Center), style.Width(336), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Align(style.Center), style.Gap(12))
	bindButtonDeadline(track, d.due, func() { d.due.Set(time.Time{}) })
	track.Children(func() {
		theme.WithReducedMotion(d.ReduceMotion, func() {
			ui.DynamicOn(d.Large.Get, func(large bool) {
				size := button.Medium
				if large {
					size = button.Large
				}
				button.SlideConfirm(d.Confirmed, func() string { return slideConfirmCopy(c.Locale(), "DangerLabel") }, button.SlideConfirmOptions{
					Variant:        button.SlideDanger,
					Size:           size,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "DangerArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "DangerConfirmed") },
					BusyLabel:      func() string { return slideConfirmCopy(c.Locale(), "DangerBusy") },
					Busy:           d.busy,
					OnConfirm:      d.onDangerConfirm,
				}).Disabled(d.Disabled.Get)
			})
		}).Style(style.Width(style.Fill))
	})
}

func renderSlideConfirmVariants(d *slideConfirmDemo) {
	c := ui.Current()
	locale := c.Locale()
	muted := style.Palette.TextMuted
	theme.WithReducedMotion(d.ReduceMotion, func() {
		ui.Column().Style(style.AlignSelf(style.Center), style.Width(336), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Align(style.Start), style.Gap(16)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(6)).Children(func() {
				ui.Text(slideConfirmCopy(locale, "PrimaryCaption")).Style(buttonCaptionSize(), style.FontWeight(600), style.TextColor(muted))

				button.SlideConfirm(d.PrimaryConfirmed, func() string { return slideConfirmCopy(c.Locale(), "PrimaryLabel") }, button.SlideConfirmOptions{
					Variant:        button.SlidePrimary,
					Icon:           icons.Rocket,
					ArmedIcon:      icons.Zap,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "PrimaryArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "PrimaryConfirmed") },
					OnConfirm:      func() { d.PrimaryCount++ },
				}).Disabled(d.Disabled.Get)
			})
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(6)).Children(func() {
				ui.Text(slideConfirmCopy(locale, "NeutralCaption")).Style(buttonCaptionSize(), style.FontWeight(600), style.TextColor(muted))
				button.SlideConfirm(d.NeutralConfirmed, func() string { return slideConfirmCopy(c.Locale(), "NeutralLabel") }, button.SlideConfirmOptions{
					Variant:        button.SlideNeutral,
					Icon:           icons.Lock,
					ArmedIcon:      icons.LockOpen,
					ArmedLabel:     func() string { return slideConfirmCopy(c.Locale(), "NeutralArmed") },
					ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "NeutralConfirmed") },
					OnConfirm:      func() { d.NeutralCount++ },
				}).Disabled(d.Disabled.Get)
			})
		})
	}).Style(style.AlignSelf(style.Center), style.Width(style.Fill))
}

func renderSlideConfirmPreview(d *slideConfirmDemo) {
	c := ui.Current()
	button.SlideConfirm(d.Confirmed, func() string { return slideConfirmCopy(c.Locale(), "PreviewLabel") }, button.SlideConfirmOptions{
		Variant:        button.SlideDanger,
		Size:           button.Small,
		ConfirmedLabel: func() string { return slideConfirmCopy(c.Locale(), "DangerConfirmed") },
	}).Style(style.Width(248))
}

func (d *slideConfirmDemo) documentSource(locale string) string {
	variantsCode := fmt.Sprintf(`deployed := ui.NewSignal(false)
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    button.SlideConfirm(deployed, %q, button.SlideConfirmOptions{
        Variant:        button.SlidePrimary,
        Icon:           icons.Rocket,
        ArmedIcon:      icons.Zap,
        ArmedLabel:     prop.Str(%q),
        ConfirmedLabel: prop.Str(%q),
        OnConfirm:      triggerDeploy,
    }).Disabled(%t)
})

sealed := ui.NewSignal(false)
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    button.SlideConfirm(sealed, %q, button.SlideConfirmOptions{
        Variant:        button.SlideNeutral,
        Icon:           icons.Lock,
        ArmedIcon:      icons.LockOpen,
        ArmedLabel:     prop.Str(%q),
        ConfirmedLabel: prop.Str(%q),
        OnConfirm:      sealSnapshot,
    }).Disabled(%t)
})`,
		d.ReduceMotion.Get(),
		slideConfirmCopy(locale, "PrimaryLabel"),
		slideConfirmCopy(locale, "PrimaryArmed"),
		slideConfirmCopy(locale, "PrimaryConfirmed"), d.Disabled.Get(),
		d.ReduceMotion.Get(),
		slideConfirmCopy(locale, "NeutralLabel"),
		slideConfirmCopy(locale, "NeutralArmed"),
		slideConfirmCopy(locale, "NeutralConfirmed"), d.Disabled.Get(),
	)
	return "// Destructive slide confirmation\n" + d.source(locale) + "\n\n// Primary and neutral variants\n" + variantsCode
}

func (s *State) slideConfirmDetail() documentDetail {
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
					locale := c.Locale()
					ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Async, checkbox.Options{Label: prop.Str(slideConfirmCopy(locale, "OptAsync"))})
						checkbox.Checkbox(d.Large, checkbox.Options{Label: prop.Str(slideConfirmCopy(locale, "OptLarge"))})
						checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(slideConfirmCopy(locale, "OptDisabled"))})
						checkbox.Checkbox(d.ReduceMotion, checkbox.Options{Label: prop.Str(slideConfirmCopy(locale, "OptReduced"))})
						button.Button(slideConfirmCopy(locale, "Reset"), button.Options{
							Style: button.Style{Size: button.Small},
							Icon:  icons.RotateCcw,
						}).Disabled(func() bool { return !d.Confirmed.Get() && !d.busy() }).OnClick(d.resetDanger)
					})
				},
				Feedback: func() {
					c := ui.Current()
					locale := c.Locale()
					ui.Text(func() string {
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
					button.Button(slideConfirmCopy(c.Locale(), "ResetVariants"), button.Options{
						Style: button.Style{
							Size: button.Small,
						},
						Icon: icons.RotateCcw,
					}).Disabled(func() bool { return !d.PrimaryConfirmed.Get() && !d.NeutralConfirmed.Get() }).OnClick(d.resetVariants)
				},
			},
		},
		BuildCode: func() string { return d.documentSource(s.locale) },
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.slideConfirmDetail(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.slideConfirmDetail() },
	}
}
