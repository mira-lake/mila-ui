package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestGalleryModuleStagesIsolateDetailState(t *testing.T) {
	const locale = "en"
	cases := []struct {
		id            string
		edit, restore string
		settings      bool
		values        func(*State) (detail, module any)
		initial, set  any
	}{
		{
			id: "breadcrumb-basic", settings: true,
			edit: breadcrumbCopy(locale, "Disabled"), restore: breadcrumbCopy(locale, "Disabled"),
			values:  func(s *State) (any, any) { return s.Breadcrumbs.Forms[0].Disabled, s.Breadcrumbs.Modules[0].Disabled },
			initial: false, set: true,
		},
		{
			id:   "checkbox-cards-icons",
			edit: checkboxCardCopy(locale, "Desktop"), restore: checkboxCardCopy(locale, "Desktop"),
			values:  func(s *State) (any, any) { return s.CheckboxCards.Forms[0].Desktop, s.CheckboxCards.Modules[0].Desktop },
			initial: true, set: false,
		},
		{
			id: "link-basic", settings: true,
			edit: linkCopy(locale, "Underline"), restore: linkCopy(locale, "Underline"),
			values:  func(s *State) (any, any) { return s.Links.Forms[0].Underline, s.Links.Modules[0].Underline },
			initial: true, set: false,
		},
		{
			id: "descriptions-icons", settings: true,
			edit: metadataText(locale, "Narrow"), restore: metadataText(locale, "Narrow"),
			values:  func(s *State) (any, any) { return s.Metadata.Forms[0].Narrow, s.Metadata.Modules[0].Narrow },
			initial: false, set: true,
		},
		{
			id:   "notification-collapsible",
			edit: noticeCopy(locale, "FoldedAnchorBottom"), restore: noticeCopy(locale, "FoldedAnchorTop"),
			values:  func(s *State) (any, any) { return s.NoticeFamily.Forms[6].topEnd, s.NoticeFamily.Modules[6].topEnd },
			initial: false, set: true,
		},
		{
			id:   "radio-cards-basic",
			edit: radioCopy(locale, "Compact"), restore: radioCopy(locale, "Balanced"),
			values:  func(s *State) (any, any) { return s.RadioCards.Forms[0].Selected, s.RadioCards.Modules[0].Selected },
			initial: "balanced", set: "compact",
		},
		{
			id:   "segmented-basic",
			edit: segmentedCopy(locale, "Month"), restore: segmentedCopy(locale, "Week"),
			values:  func(s *State) (any, any) { return s.Segmented.Forms[0].Selected, s.Segmented.Modules[0].Selected },
			initial: "week", set: "month",
		},
		{
			id: "stepper-basic", settings: true,
			edit: stepCopy(locale, "Fail"), restore: stepCopy(locale, "Retry"),
			values: func(s *State) (any, any) {
				return s.Steppers.Forms[0].Model.Items[1].State, s.Steppers.Modules[0].Model.Items[1].State
			},
			initial: status.StatusRunning, set: status.StatusFailed,
		},
		{
			id:   "toggle-group-formatting",
			edit: toggleGroupCopy(locale, "Bold"), restore: toggleGroupCopy(locale, "Bold"),
			values:  func(s *State) (any, any) { return s.ToggleGroup.Forms[0].Bold, s.ToggleGroup.Modules[0].Bold },
			initial: true, set: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			entry, ok := catalogLocator(tc.id)
			if !ok || entry.sections == nil {
				t.Fatal("missing catalog stage")
			}
			s := New()
			defer s.Close()
			s.locale = locale
			module := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				render := func() {
					stage := entry.sections(s).Stages[0]
					if tc.settings {
						stage.Settings(c)
					} else {
						stage.Preview(c, 1000)
					}
				}
				if module {
					s.withModuleStage(entry.Index, render)
				} else {
					s.withDocPage(entry.Index, render)
				}
			}, 1100, 600, reducedMotionTesterOptions)
			tt.SetLocale(locale)

			check := func(wantDetail, wantModule any) {
				t.Helper()
				if detail, module := tc.values(s); detail != wantDetail || module != wantModule {
					t.Fatalf("detail = %v, module = %v, want %v and %v", detail, module, wantDetail, wantModule)
				}
			}
			check(tc.initial, tc.initial)
			mustClick(t, tt, tc.edit)
			check(tc.set, tc.initial)

			module = true
			tt.Frame()
			mustClick(t, tt, tc.edit)
			check(tc.set, tc.set)
			mustClick(t, tt, tc.restore)
			check(tc.set, tc.initial)
			mustClick(t, tt, tc.edit)
			check(tc.set, tc.set)

			module = false
			tt.Frame()
			mustClick(t, tt, tc.restore)
			check(tc.initial, tc.set)
		})
	}
}

func TestNotificationCatalogPreviewIsolatesStageState(t *testing.T) {
	const locale = "en"
	index := notificationIndex("notification-collapsible")
	entry := catalogEntry(notificationCatalogIndex(index))
	s := New()
	defer s.Close()
	s.locale = locale
	renderPreview := true
	module := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		if renderPreview {
			s.browserPreview(c, entry)
			return
		}
		stage := func() { entry.sections(s).Stages[0].Preview(c, 900) }
		if module {
			s.withModuleStage(entry.Index, stage)
		} else {
			stage()
		}
	}, 1000, 600, reducedMotionTesterOptions)
	tt.SetLocale(locale)

	form, overview, preview := &s.NoticeFamily.Forms[index], &s.NoticeFamily.Modules[index], &s.NoticeFamily.Previews[index]
	toggle := func(topEnd bool) {
		t.Helper()
		label := "FoldedAnchorBottom"
		if topEnd {
			label = "FoldedAnchorTop"
		}
		mustClick(t, tt, noticeCopy(locale, label))
		if s.NoticeFamily.TopEnd == topEnd {
			t.Fatal("placement did not update the shared viewport")
		}
	}
	detailCode := entry.sections(s).Code
	toggle(false)
	mustClick(t, tt, noticeCopy(locale, "FoldedArrival"))
	mustClick(t, tt, noticeCopy(locale, "FoldedSyncStart"))
	if !preview.topEnd || preview.arrivals != 1 || !preview.syncReady || form.topEnd || overview.topEnd ||
		form.arrivals != 0 || overview.arrivals != 0 || form.syncReady || overview.syncReady {
		t.Fatal("catalog preview edit crossed stage owners")
	}
	if got := entry.sections(s).Code; got != detailCode {
		t.Fatal("catalog preview placement changed detail code")
	}

	renderPreview = false
	tt.Frame()
	toggle(false)
	if got := entry.sections(s).Code; !strings.Contains(got, "Placement: notification.NotificationTopEnd") {
		t.Fatal("detail placement did not update generated code")
	}
	module = true
	tt.Frame()
	toggle(false)

	renderPreview = true
	tt.Frame()
	toggle(true)
	if preview.topEnd || !form.topEnd || !overview.topEnd {
		t.Fatal("catalog preview placement edit changed detail or module placement")
	}

	toggle(false)

	renderPreview = false
	tt.Frame()
	toggle(true)
	module = false
	tt.Frame()
	toggle(true)
	if !preview.topEnd || form.topEnd || overview.topEnd || preview.arrivals != 1 || !preview.syncReady {
		t.Fatal("detail or module edit changed catalog preview state")
	}
}
