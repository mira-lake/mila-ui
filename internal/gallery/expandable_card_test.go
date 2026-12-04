package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checklist"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableCardGalleryContracts(t *testing.T) {
	for i, id := range expandableCardIDs {
		e, registered := LookupCatalogID(id)
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if e.ID != id || e.Code != fmt.Sprintf("ExpandableCard-%02d", i+1) || e.Legacy || e.sections == nil || e.NavigationModule != "可折叠面板" {
			t.Fatalf("bad registration: %+v", e)
		}
		d := expandableCardDemo{}
		d.init(i)
		source := expandableCardSource(i, &d, "zh-Hans")
		if !strings.Contains(source, "card.ExpandableCard(c, &model.Open") {
			t.Fatal("missing public usage")
		}
		if a := testing.AllocsPerRun(20, func() { expandableCardSource(i, &d, "zh-Hans") }); a != 0 {
			t.Fatalf("cached source allocated %g", a)
		}
		d.Open, d.More, d.Version = !d.Open, true, 4
		if source != expandableCardSource(i, &d, "zh-Hans") {
			t.Fatal("runtime model updates regenerated source")
		}
		if i == 1 || i == 2 {
			d.Long = true
			if source == expandableCardSource(i, &d, "zh-Hans") {
				t.Fatal("long content did not update matching source")
			}
		}
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-04")
	tt := ui.NewTester(s.View, 1280, 1000)
	mustClick(t, tt, cardCopy("zh-Hans", "Refresh"))
	if d := s.ExpandableCards.Forms[3]; d.Version != 2 || d.Open || s.ExpandableCards.Previews[3].Version > 1 {
		t.Fatal("header action folded the card or crossed preview identity")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-03")
	tt.Frame()
	mustClick(t, tt, cardCopy("zh-Hans", "Advance"))
	if !s.ExpandableCards.Forms[2].More || s.ExpandableCards.Previews[2].More || cardPlan(&s.ExpandableCards.Forms[2], "zh-Hans").Items[4].Status != checklist.TodoCompleted {
		t.Fatal("summary update disagreed with the plan or crossed instances")
	}

	// Forms without interactive settings controls must omit the Settings section completely.
	settingsTitle := galleryText("zh-Hans", "documentExample01")
	for i := range expandableCardIDs {
		code := fmt.Sprintf("ExpandableCard-%02d", i+1)
		wantSettings := i == 1 || i == 2 || i == 5 || i == 6 || i == 7
		detail := s.expandableCardSections(i)
		if (detail.Stages[0].Settings != nil) != wantSettings {
			t.Fatalf("%s Settings != nil is %v, want %v", code, detail.Stages[0].Settings != nil, wantSettings)
		}
		s.RestoreBrowserLocation("#components/" + code)
		tt.Frame()
		if got := slices.Contains(tt.Texts(), settingsTitle); got != wantSettings {
			t.Fatalf("%s rendered exact %q = %v, want %v", code, settingsTitle, got, wantSettings)
		}
	}
}

func saveExpandableCardEvidence(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("MILA_CARD_EVIDENCE"); dir != "" {
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		closeErr := f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	}
}

func TestExpandableCardLayoutsAndEvidence(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, dark := range []bool{false, true} {
			for i := range expandableCardIDs {
				d := expandableCardDemo{}
				d.init(i)
				d.Long = i == 1 || i == 2
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).FillWidth().Padding(16).Children(func() { renderExpandableCard(c, i, &d) })
				}, width, 750)
				for _, open := range []bool{false, true} {
					d.Open = open
					tt.Frame()
					tt.Advance(time.Second)
					label := cardCopy("zh-Hans", fmt.Sprintf("Heading%d", i))
					b, ok := tt.Find(label)
					if !ok || b.X < 16 || b.X+b.W > float32(width)-16 {
						t.Fatalf("header escaped host %d/%t/%d: %+v", width, dark, i, b)
					}
					saveExpandableCardEvidence(t, tt, fmt.Sprintf("card-%02d-%d-dark%t-open%t", i+1, width, dark, open))
				}
			}
			var environment, plan expandableCardDemo
			environment.init(1)
			plan.init(2)
			plan.Long = true
			usage := usageDemo{Expanded: true}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).FillWidth().Padding(16).Children(func() {
					ui.Column(c).FillWidth().MaxWidth(360).Gap(12).Children(func() {
						c.Key("environment")
						renderExpandableCard(c, 1, &environment)
						c.Key("context")
						meter.ContextUsagePanel(c, usageContext(&usage, "zh-Hans"), usageContextOptions(&usage))
						c.Key("plan")
						renderExpandableCard(c, 2, &plan)
					})
				})
			}, width, 1050)
			tt.Advance(time.Second)
			saveExpandableCardEvidence(t, tt, fmt.Sprintf("sidebar-%d-dark%t", width, dark))
		}
	}
}

func TestExpandableCardIdleAndHidden(t *testing.T) {
	for _, route := range []string{"ExpandableCard-01", "ExpandableCard-02", "ExpandableCard-03", "ExpandableCard-04", "ExpandableCard-05", "ExpandableCard-06", "ExpandableCard-07", "ExpandableCard-08", "module/collapsible-panels"} {
		s := New()
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/" + route)
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) { builds++; s.View(c) }, 1280, 1000)
		tt.Advance(time.Second)
		before := builds
		tt.Advance(time.Second)
		hasRunningSpinner := route == "ExpandableCard-03" || route == "module/collapsible-panels"
		if builds != before || (!hasRunningSpinner && tt.FramePending()) {
			t.Fatalf("idle %s did not settle: builds %d->%d pending=%v", route, before, builds, tt.FramePending())
		}
		if hasRunningSpinner {
			card := &s.ExpandableCards.Forms[2]
			if route == "module/collapsible-panels" {
				card = &s.ExpandableCards.Modules[2]
			}
			card.Open = false
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			tt.Advance(time.Second)
			// Folded card unmounts body rows & spinners; the visible header ProgressRing
			// breathes paint-only with zero rebuilds while an item is in progress.
			if builds != before {
				t.Fatalf("folded %s triggered extra builds: builds %d->%d", route, before, builds)
			}
			if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
				t.Fatalf("folded %s still mounted detail TodoList while in progress", route)
			}
			card.More = true
			tt.Frame()
			tt.Advance(time.Second)
			before = builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatalf("completed folded %s did not settle: builds %d->%d pending=%v", route, before, builds, tt.FramePending())
			}
			card.More = false
			card.Open = true
			tt.Frame()
		}
		s.RestoreBrowserLocation("#components/Button-01")
		tt.Frame()
		tt.Advance(time.Second)
		before = builds
		tt.Advance(time.Second)
		if builds != before || tt.FramePending() {
			t.Fatalf("hidden %s did not settle", route)
		}
		s.Close()
	}
}

func TestExpandableCardDetailModuleAndPreviewOwnersIsolated(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-01")
	tt := ui.NewTesterWith(s.View, 1440, 900, reducedMotionTesterOptions)
	tt.Frame()

	// Detail starts closed (index 0); toggle it open.
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()
	if !s.ExpandableCards.Forms[0].Open {
		t.Fatal("detail expandable card did not open")
	}
	if s.ExpandableCards.Modules[0].Open || s.ExpandableCards.Previews[0].Open {
		t.Fatal("detail expandable card edit polluted module or preview state")
	}

	// Module page starts closed independently; open it, then close detail and verify module stays open.
	s.RestoreBrowserLocation("#components/module/collapsible-panels")
	tt.Frame()
	if s.ExpandableCards.Modules[0].Open {
		t.Fatal("module expandable card inherited detail open state")
	}
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()
	if !s.ExpandableCards.Modules[0].Open {
		t.Fatal("module expandable card did not open")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-01")
	tt.Frame()
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()
	if s.ExpandableCards.Forms[0].Open || !s.ExpandableCards.Modules[0].Open {
		t.Fatalf("detail/module states crossed: form=%v module=%v", s.ExpandableCards.Forms[0].Open, s.ExpandableCards.Modules[0].Open)
	}

	// Preview card stays isolated from both detail and module.
	s.RestoreBrowserLocation("#components?q=ExpandableCard-01")
	tt.Frame()
	if s.ExpandableCards.Previews[0].Open {
		t.Fatal("preview expandable card inherited module open state")
	}
}
