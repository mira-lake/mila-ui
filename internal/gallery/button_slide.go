package gallery

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Confirmed    bool
	Busy         bool
	Async        bool
	Large        bool
	Disabled     bool
	ReduceMotion bool
	Count        int
	due          time.Time

	PrimaryConfirmed bool
	PrimaryCount     int
	NeutralConfirmed bool
	NeutralCount     int

	code exampleCodeCache[slideConfirmCodeKey]
}

type slideConfirmFamily struct {
	Form, Module, Preview slideConfirmDemo
}

func newSlideConfirmFamily() slideConfirmFamily {
	return slideConfirmFamily{
		Form:    slideConfirmDemo{Async: true},
		Module:  slideConfirmDemo{Async: true},
		Preview: slideConfirmDemo{},
	}
}

func slideConfirmCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "slideConfirm"+key, args...)
}

func (d *slideConfirmDemo) onDangerConfirm(c *ui.Context) {
	d.Count++
	if d.Async {
		d.Busy = true
		d.due = c.Now().Add(1600 * time.Millisecond)
	}
}

func (d *slideConfirmDemo) advance(c *ui.Context, visible bool) {
	if !d.Busy || d.due.IsZero() {
		return
	}
	if c.Now().Before(d.due) {
		if visible {
			c.After(d.due.Sub(c.Now()))
		}
		return
	}
	d.Busy = false
	d.due = time.Time{}
}

func (d *slideConfirmDemo) resetDanger() {
	d.Confirmed = false
	d.Busy = false
	d.due = time.Time{}
}

func (d *slideConfirmDemo) resetVariants() {
	d.PrimaryConfirmed = false
	d.NeutralConfirmed = false
}

func (d *slideConfirmDemo) source(locale string) string {
	key := slideConfirmCodeKey{
		locale:   locale,
		disabled: d.Disabled,
		reduced:  d.ReduceMotion,
		async:    d.Async,
		large:    d.Large,
	}
	return d.code.get(key, func() string {
		size := "button.Medium"
		if d.Large {
			size = "button.Large"
		}
		busyExpr := "false,"
		if d.Async {
			busyExpr = "running, // host-owned in-flight job"
		}
		return fmt.Sprintf(`// Keep confirmed with the original object and window; reset it after failure or retry.
c.Key("delete-worktree")
button.SlideConfirm(c, &confirmed, %q, button.SlideConfirmOptions{
    Variant:        button.SlideDanger,
    Size:           %s,
    ArmedLabel:     %q,
    ConfirmedLabel: %q,
    BusyLabel:      %q,
    Disabled:       %t,
    Busy:           %s
    ReduceMotion:   %t,
    OnConfirm:      requestDeleteWorktree, // runs once on threshold release
})`,
			slideConfirmCopy(locale, "DangerLabel"),
			size,
			slideConfirmCopy(locale, "DangerArmed"),
			slideConfirmCopy(locale, "DangerConfirmed"),
			slideConfirmCopy(locale, "DangerBusy"),
			d.Disabled,
			busyExpr,
			d.ReduceMotion,
		)
	})
}

func renderSlideConfirmDanger(c *ui.Context, d *slideConfirmDemo) {
	locale := c.Locale()
	size := button.Medium
	if d.Large {
		size = button.Large
	}
	ui.Column(c).AlignSelf(ui.Center).Width(336).MaxWidthPercent(100).MinWidth(0).AlignItems(ui.Center).Gap(12).Children(func() {
		c.Key("slide-danger")
		button.SlideConfirm(c, &d.Confirmed, slideConfirmCopy(locale, "DangerLabel"), button.SlideConfirmOptions{
			Variant:        button.SlideDanger,
			Size:           size,
			ArmedLabel:     slideConfirmCopy(locale, "DangerArmed"),
			ConfirmedLabel: slideConfirmCopy(locale, "DangerConfirmed"),
			BusyLabel:      slideConfirmCopy(locale, "DangerBusy"),
			Disabled:       d.Disabled,
			Busy:           d.Busy,
			ReduceMotion:   d.ReduceMotion,
			OnConfirm:      func() { d.onDangerConfirm(c) },
		})
	})
}

func renderSlideConfirmVariants(c *ui.Context, d *slideConfirmDemo) {
	locale := c.Locale()
	muted := c.Theme().TextMuted
	ui.Column(c).AlignSelf(ui.Center).Width(336).MaxWidthPercent(100).MinWidth(0).AlignItems(ui.Start).Gap(16).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(6).Children(func() {
			ui.Text(c, slideConfirmCopy(locale, "PrimaryCaption")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			c.Key("slide-primary")
			button.SlideConfirm(c, &d.PrimaryConfirmed, slideConfirmCopy(locale, "PrimaryLabel"), button.SlideConfirmOptions{
				Variant:        button.SlidePrimary,
				Icon:           icons.Rocket(),
				ArmedIcon:      icons.Zap(),
				ArmedLabel:     slideConfirmCopy(locale, "PrimaryArmed"),
				ConfirmedLabel: slideConfirmCopy(locale, "PrimaryConfirmed"),
				Disabled:       d.Disabled,
				ReduceMotion:   d.ReduceMotion,
				OnConfirm:      func() { d.PrimaryCount++ },
			})
		})
		ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(6).Children(func() {
			ui.Text(c, slideConfirmCopy(locale, "NeutralCaption")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(muted)
			c.Key("slide-neutral")
			button.SlideConfirm(c, &d.NeutralConfirmed, slideConfirmCopy(locale, "NeutralLabel"), button.SlideConfirmOptions{
				Variant:        button.SlideNeutral,
				Icon:           icons.Lock(),
				ArmedIcon:      icons.LockOpen(),
				ArmedLabel:     slideConfirmCopy(locale, "NeutralArmed"),
				ConfirmedLabel: slideConfirmCopy(locale, "NeutralConfirmed"),
				Disabled:       d.Disabled,
				ReduceMotion:   d.ReduceMotion,
				OnConfirm:      func() { d.NeutralCount++ },
			})
		})
	})
}

func renderSlideConfirmPreview(c *ui.Context, d *slideConfirmDemo) {
	c.Key("slide-preview")
	button.SlideConfirm(c, &d.Confirmed, slideConfirmCopy(c.Locale(), "PreviewLabel"), button.SlideConfirmOptions{
		Variant:        button.SlideDanger,
		Size:           button.Small,
		ConfirmedLabel: slideConfirmCopy(c.Locale(), "DangerConfirmed"),
	}).Width(248)
}

func (s *State) slideConfirmSections() []documentSection {
	d := &s.SlideConfirms.Form
	if s.Browser.ModuleStageOnly {
		d = &s.SlideConfirms.Module
	}
	return []documentSection{
		{
			ID:    "slide-confirm-danger",
			Title: slideConfirmCopy(s.locale, "DangerTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, slideConfirmCopy(locale, "Description")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				s.documentExample(c, documentExampleOptions{
					ID:    slideConfirmID,
					Label: slideConfirmCopy(locale, "DangerTitle"),
					Code:  d.source(locale),
					Preview: func() {
						visible := s.stageActive(c)
						d.advance(c, visible)
						renderSlideConfirmDanger(c, d)
						d.advance(c, visible)
					},
					Settings: func() {
						ui.Row(c).Wrap().AlignItems(ui.Center).Gap(16).Children(func() {
							checkbox.Checkbox(c, &d.Async, checkbox.Options{Label: slideConfirmCopy(locale, "OptAsync")})
							checkbox.Checkbox(c, &d.Large, checkbox.Options{Label: slideConfirmCopy(locale, "OptLarge")})
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: slideConfirmCopy(locale, "OptDisabled")})
							checkbox.Checkbox(c, &d.ReduceMotion, checkbox.Options{Label: slideConfirmCopy(locale, "OptReduced")})
							button.Button(c, slideConfirmCopy(locale, "Reset"), button.Options{
								Style: button.Style{Size: button.Small, Disabled: !d.Confirmed && !d.Busy},
								Icon:  icons.RotateCcw(),
							}).OnClick(d.resetDanger)
						})
					},
					Feedback: func() {
						msg := slideConfirmCopy(locale, "ReadyFeedback")
						switch {
						case d.Busy:
							msg = slideConfirmCopy(locale, "BusyFeedback")
						case d.Confirmed:
							msg = slideConfirmCopy(locale, "DoneFeedback", map[string]any{"count": d.Count})
						}
						ui.Text(c, msg).FontSize(theme.TokensOf(c).Typography.Body).TextColor(theme.TokensOf(c).Text.Secondary).
							LineHeight(1.6).Role(ui.RoleStatus)
					},
				})
			},
		},
		{
			ID:    "slide-confirm-variants",
			Title: slideConfirmCopy(s.locale, "VariantsTitle"),
			Body: func(c *ui.Context, width float32) {
				locale := c.Locale()
				if !s.Browser.ModuleStageOnly {
					ui.Text(c, slideConfirmCopy(locale, "VariantsDescription")).
						FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				}
				s.documentExample(c, documentExampleOptions{
					ID:    "slide-confirm-variants",
					Label: slideConfirmCopy(locale, "VariantsTitle"),
					Code: fmt.Sprintf(`c.Key("deploy-release")
button.SlideConfirm(c, &deployed, %q, button.SlideConfirmOptions{
    Variant:        button.SlidePrimary,
    Icon:           icons.Rocket(),
    ArmedIcon:      icons.Zap(),
    ConfirmedLabel: %q,
    OnConfirm:      triggerDeploy,
})

c.Key("seal-snapshot")
button.SlideConfirm(c, &sealed, %q, button.SlideConfirmOptions{
    Variant:        button.SlideNeutral,
    Icon:           icons.Lock(),
    ConfirmedLabel: %q,
    OnConfirm:      sealSnapshot,
})`,
						slideConfirmCopy(locale, "PrimaryLabel"),
						slideConfirmCopy(locale, "PrimaryConfirmed"),
						slideConfirmCopy(locale, "NeutralLabel"),
						slideConfirmCopy(locale, "NeutralConfirmed"),
					),
					Preview: func() { renderSlideConfirmVariants(c, d) },
					Settings: func() {
						button.Button(c, slideConfirmCopy(locale, "ResetVariants"), button.Options{
							Style: button.Style{
								Size:     button.Small,
								Disabled: !d.PrimaryConfirmed && !d.NeutralConfirmed,
							},
							Icon: icons.RotateCcw(),
						}).OnClick(d.resetVariants)
					},
				})
			},
		},
		{
			ID:    "slide-confirm-contract",
			Title: slideConfirmCopy(s.locale, "ContractTitle"),
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, slideConfirmCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
		{
			ID:    "slide-confirm-api",
			Title: "API",
			Body: func(c *ui.Context, width float32) {
				ui.Text(c, "SlideConfirm(c, confirmed *bool, label string, SlideConfirmOptions) → ui.Element").
					Font(theme.TokensOf(c).Typography.MonoFont).FontSize(13).Selectable()
				ui.Text(c, slideConfirmCopy(c.Locale(), "API")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
			},
		},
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
		sourceFile:       "button_slide.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.slideConfirmSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.slideConfirmSections() },
	}
}
