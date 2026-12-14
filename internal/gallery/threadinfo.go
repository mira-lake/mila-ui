package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

const (
	threadInfoPage              = 580
	threadInfoGitPage           = 823
	threadInfoChangesPage       = 824
	threadInfoArtifactsPage     = 825
	threadInfoFilesPage         = 828
	threadInfoCollaborationPage = 829

	// Shared relative-time button inset preserved for alignment verification tests.
	threadInfoRelativeTimeInset float32 = 5
)

type threadInfoModel struct {
	threadpanel.OverviewState
	initialized bool
	Extras      *ui.Signal[bool]
	Narrow      *ui.Signal[bool]
	requested   *ui.Signal[string]
	Now         time.Time
	CurrentID   string
	// OpenSession reports navigation to the host; it never stands in for a reader.
	OpenSession func(string)
}

func (d *threadInfoModel) init() {
	if d.initialized {
		return
	}
	d.initialized = true
	d.Extras = ui.NewSignal(false)
	d.Narrow = ui.NewSignal(false)
	d.requested = ui.NewSignal(d.CollaborationRequested)
	if d.Now.IsZero() {
		d.Now = threadInfoSampleNow()
	}
	d.OverviewState.EnsureInitialized(threadInfoOverviewData("en", d.Now, false))
}

func threadInfoText(language, key string) string { return galleryText(language, "threadInfo"+key) }

func threadInfoLabel(key string) func() string {
	locale := ui.Current().Locale
	return func() string { return threadInfoText(locale(), key) }
}

func (d *threadInfoModel) overview(fit bool) {
	locale := ui.Current().Locale
	var dataSig *ui.Signal[*threadpanel.OverviewData]
	type overviewKey struct {
		locale string
		extras bool
	}
	ui.Watch(func() overviewKey {
		return overviewKey{locale(), d.Extras.Get()}
	}, func(k, _ overviewKey) {
		data := threadInfoOverviewData(k.locale, d.Now, k.extras)
		data.CurrentCollaboratorID = d.CurrentID
		if dataSig == nil {
			dataSig = ui.NewSignal(&data)
		} else {
			dataSig.Set(&data)
		}
	})
	threadpanel.Overview(&d.OverviewState, dataSig, threadpanel.OverviewOptions{
		FitViewport: fit,
		OnOpenSession: func(id string) {
			d.requested.Set(id)
			if d.OpenSession != nil {
				d.OpenSession(id)
			}
		},
	}).Key("thread-overview")
}

func renderThreadInfo(d *threadInfoModel, height float32) ui.Element {
	d.init()
	c := ui.Current()
	return ui.Column().Style(style.Width(style.Fill), style.MaxWidth(520), style.MinWidth(0), style.Height(height),
		style.Background(func() style.Color {
			t := c.Theme()
			return t.Surface.Mix(t.Background, .35)
		}), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5)),
		style.Radius(6), style.Padding(2), style.Overflow(style.Clip)).
		Children(func() { d.overview(false) })
}

func renderThreadInfoPane(d *threadInfoModel) {
	d.init()
	d.overview(true)
}

// Preview receives the initial width. After layout, bind the frame and panel
// to the measured space so resizing also works inside a retained document.
func threadInfoFrame(initial, height float32, baseBorder bool, fit func(float32) float32, panel func(width func() float32)) ui.Element {
	slot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center))
	size := slot.Size()
	width := ui.NewMemo(func() float32 {
		available := size.Get().Width
		if available <= 0 {
			available = initial
		}
		return fit(available)
	})
	return slot.Children(func() {
		ui.Column().Style(style.Width(width.Get), style.Height(height), style.MinWidth(0),
			style.BorderWidth(theme.BorderWidthBase), style.Overflow(style.Clip),
			theme.Style(func(t *theme.Tokens) style.Attr {
				border := style.Palette.Border.Alpha(.5)
				if baseBorder {
					border = t.Border.Base
				}
				return style.Of(style.Background(t.Surface.Canvas), style.BorderColor(border), style.Radius(t.Radius.Card))
			})).Children(func() { panel(width.Get) })
	})
}

func threadInfoWidth(wide *ui.Signal[bool], limit float32) func(float32) float32 {
	return func(available float32) float32 {
		if !wide.Get() {
			return 360
		}
		if available <= 0 {
			return limit
		}
		return min(limit, max(560, available-24))
	}
}

// Show how to read the enclosing slot in a retained layout. A fixed narrow
// example needs no measurement or subscription.
func threadInfoPanelCode(wide bool, narrow, minimum, limit float32, panel func(width string) string) string {
	if !wide {
		width := fmt.Sprint(narrow)
		return panel(width) + ".Style(style.Width(" + width + "))"
	}
	return fmt.Sprintf(`slot := ui.Column().Style(style.Size(style.Fill), style.Align(style.Center))
size := slot.Size()
slot.Children(func() {
    width := ui.NewMemo(func() float32 {
        return min(float32(%g), max(float32(%g), size.Get().Width-24))
    })
    %s.Style(style.Width(width.Get))
})`, limit, minimum, strings.ReplaceAll(panel("width.Get()"), "\n", "\n    "))
}

func threadInfoWideSetting(wide *ui.Signal[bool]) {
	checkbox.Checkbox(wide, checkbox.Options{Label: threadInfoLabel("WidePanel")})
}

func threadInfoFeedback(key string, value func() string) func() {
	return func() {
		label := threadInfoLabel(key)
		ui.Show(func() bool { return value() != "" }, func() {
			ui.Text(func() string { return fmt.Sprintf(label(), value()) }).
				Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
		})
	}
}
