package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
)

func TestGalleryModuleStagesIsolateDetailState(t *testing.T) {
	const locale = "en"
	cases := []struct {
		id             string
		edit, restore  string
		settings       bool
		moduleSettings bool
		values         func(*State) (detail, module any)
		initial, set   any
	}{
		{
			id: "breadcrumb-basic", settings: true,
			edit: breadcrumbCopy(locale, "Disabled"), restore: breadcrumbCopy(locale, "Disabled"),
			values: func(s *State) (any, any) {
				return s.Breadcrumbs.Forms[0].disabled().Peek(), s.Breadcrumbs.Modules[0].disabled().Peek()
			},
			initial: false, set: true,
		},
		{
			id:   "checkbox-cards-icons",
			edit: checkboxCardCopy(locale, "Desktop"), restore: checkboxCardCopy(locale, "Desktop"),
			values: func(s *State) (any, any) {
				return s.CheckboxCards.Forms[0].Desktop.Peek(), s.CheckboxCards.Modules[0].Desktop.Peek()
			},
			initial: true, set: false,
		},
		{
			id: "link-basic", settings: true,
			edit: linkCopy(locale, "Underline"), restore: linkCopy(locale, "Underline"),
			values: func(s *State) (any, any) {
				return s.Links.Forms[0].Underline.Peek(), s.Links.Modules[0].Underline.Peek()
			},
			initial: true, set: false,
		},
		{
			id: "descriptions-icons", moduleSettings: true,
			edit: metadataNarrowLabel(locale, descriptionsNarrowWidth), restore: metadataNarrowLabel(locale, descriptionsNarrowWidth),
			values: func(s *State) (any, any) {
				return s.Metadata.Forms[0].Narrow.Peek(), s.Metadata.Modules[0].Narrow.Peek()
			},
			initial: false, set: true,
		},
		{
			id:   "notification-collapsible",
			edit: noticeCopy(locale, "FoldedAnchorBottom"), restore: noticeCopy(locale, "FoldedAnchorTop"),
			values: func(s *State) (any, any) {
				form, module := &s.NoticeFamily.Forms[6], &s.NoticeFamily.Modules[6]
				form.init()
				module.init()
				return form.topEnd.Peek(), module.topEnd.Peek()
			},
			initial: false, set: true,
		},
		{
			id:   "radio-cards-basic",
			edit: radioCopy(locale, "Compact"), restore: radioCopy(locale, "Balanced"),
			values: func(s *State) (any, any) {
				return s.RadioCards.Forms[0].Selected.Peek(), s.RadioCards.Modules[0].Selected.Peek()
			},
			initial: "balanced", set: "compact",
		},
		{
			id:   "segmented-basic",
			edit: segmentedCopy(locale, "Month"), restore: segmentedCopy(locale, "Week"),
			values: func(s *State) (any, any) {
				return s.Segmented.Forms[0].Selected.Peek(), s.Segmented.Modules[0].Selected.Peek()
			},
			initial: "week", set: "month",
		},
		{
			id: "stepper-basic", settings: true,
			edit: stepCopy(locale, "Fail"), restore: stepCopy(locale, "Retry"),
			values: func(s *State) (any, any) {
				return s.Steppers.Forms[0].Model.StepItems()[1].State, s.Steppers.Modules[0].Model.StepItems()[1].State
			},
			initial: status.Running, set: status.Failed,
		},
		{
			id:   "toggle-group-formatting",
			edit: toggleGroupCopy(locale, "Bold"), restore: toggleGroupCopy(locale, "Bold"),
			values: func(s *State) (any, any) {
				return s.ToggleGroup.Forms[0].Bold.Peek(), s.ToggleGroup.Modules[0].Bold.Peek()
			},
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
			if tc.id == "stepper-basic" {
				// The settings-only fixture omits the preview that installs the localized plan.
				s.Steppers.ensure()
				s.Steppers.Forms[0].localize(locale)
				s.Steppers.Modules[0].localize(locale)
			}
			module := ui.NewSignal(false)
			tt := newGalleryTester(t, func() {
				render := func() {
					stage := entry.sections(s).Stages[0]
					if tc.settings || tc.moduleSettings && s.Browser.ModuleStageOnly {
						stage.Settings()
					} else {
						stage.Preview(1000)
					}
				}
				ui.Show(module.Get, func() { s.withModuleStage(entry.Index, render) }, func() { s.withDocPage(entry.Index, render) })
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

			module.Set(true)
			tt.Frame()
			mustClick(t, tt, tc.edit)
			check(tc.set, tc.set)
			mustClick(t, tt, tc.restore)
			check(tc.set, tc.initial)
			mustClick(t, tt, tc.edit)
			check(tc.set, tc.set)

			module.Set(false)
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
	const (
		catalogPreview = iota
		detailStage
		moduleStage
	)
	current := ui.NewSignal(catalogPreview)
	tt := newGalleryTester(t, func() {
		ui.DynamicOn(current.Get, func(which int) {
			stage := func() { entry.sections(s).Stages[0].Preview(900) }
			switch which {
			case catalogPreview:
				s.browserPreview(entry)
			case moduleStage:
				s.withModuleStage(entry.Index, stage)
			case detailStage:
				s.withDocPage(entry.Index, stage)
			}
		})
	}, 1000, 600, reducedMotionTesterOptions)
	tt.SetLocale(locale)

	form, overview, preview := &s.NoticeFamily.Forms[index], &s.NoticeFamily.Modules[index], &s.NoticeFamily.Previews[index]
	form.init()
	overview.init()
	preview.init()
	toggle := func(topEnd bool) {
		t.Helper()
		label := "FoldedAnchorBottom"
		if topEnd {
			label = "FoldedAnchorTop"
		}
		mustClick(t, tt, noticeCopy(locale, label))
		if s.NoticeFamily.TopEnd.Peek() == topEnd {
			t.Fatal("placement did not update the shared viewport")
		}
	}
	detailCode := entry.sections(s).resolveCode()
	toggle(false)
	mustClick(t, tt, noticeCopy(locale, "FoldedArrival"))
	mustClick(t, tt, noticeCopy(locale, "FoldedSyncStart"))
	if !preview.topEnd.Peek() || preview.arrivals != 1 || !preview.syncReady.Peek() || form.topEnd.Peek() || overview.topEnd.Peek() ||
		form.arrivals != 0 || overview.arrivals != 0 || form.syncReady.Peek() || overview.syncReady.Peek() {
		t.Fatal("catalog preview edit crossed stage owners")
	}
	if got := entry.sections(s).resolveCode(); got != detailCode {
		t.Fatal("catalog preview placement changed detail code")
	}

	current.Set(detailStage)
	tt.Frame()
	toggle(false)
	if !form.topEnd.Peek() || overview.topEnd.Peek() {
		t.Fatal("detail placement did not update detail state independently")
	}
	if got := entry.sections(s).resolveCode(); got != compiledExample("Notification-07") {
		t.Fatal("detail placement drifted from compiled canonical example")
	}
	current.Set(moduleStage)
	tt.Frame()
	toggle(false)

	current.Set(catalogPreview)
	tt.Frame()
	toggle(true)
	if preview.topEnd.Peek() || !form.topEnd.Peek() || !overview.topEnd.Peek() {
		t.Fatal("catalog preview placement edit changed detail or module placement")
	}

	toggle(false)

	current.Set(moduleStage)
	tt.Frame()
	toggle(true)
	current.Set(detailStage)
	tt.Frame()
	toggle(true)
	if !preview.topEnd.Peek() || form.topEnd.Peek() || overview.topEnd.Peek() || preview.arrivals != 1 || !preview.syncReady.Peek() {
		t.Fatal("detail or module edit changed catalog preview state")
	}
}
