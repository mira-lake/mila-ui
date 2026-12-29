package gallery

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/x/todo"
)

func TestExpandableCardGalleryContracts(t *testing.T) {
	s := New()
	defer s.Close()
	for i, id := range expandableCardIDs {
		code := fmt.Sprintf("ExpandableCard-%02d", i+1)
		e, registered := lookupCatalogKeyForTest(id)
		if !registered {
			t.Fatal("missing stable catalog ID")
		}
		if e.key != id || e.Code != code || e.Legacy || e.sections == nil || e.NavigationModule != "可折叠面板" {
			t.Fatalf("bad registration: %+v", e)
		}
		want := compiledExample(code)
		if !strings.Contains(want, "card.ExpandableCard(model.Open") {
			t.Fatalf("%s missing public usage", code)
		}
		d := &s.ExpandableCards.Forms[i]
		d.init(i)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			d.Open.Set(!d.Open.Peek())
			d.More.Set(lang == "en")
			d.Long.Set(lang == "en")
			d.Version.Set(4)
			detail := s.expandableCardSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", code, lang, detail.BuildCode != nil)
			}
		}
		d.Open.Set(i == 1 || i == 2 || i >= 5)
		d.More.Set(i == 6)
		d.Long.Set(false)
		d.Version.Set(1)
	}
	s.locale = "zh-Hans"
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-04")
	tt := newGalleryTester(t, s.View, 1280, 1000)
	mustClick(t, tt, cardCopy("zh-Hans", "Refresh"))
	s.ExpandableCards.Previews[3].init(3)
	if d := s.ExpandableCards.Forms[3]; d.Version.Peek() != 2 || d.Open.Peek() || s.ExpandableCards.Previews[3].Version.Peek() > 1 {
		t.Fatal("header action folded the card or crossed preview identity")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-03")
	tt.Frame()
	mustClick(t, tt, cardCopy("zh-Hans", "Advance"))
	s.ExpandableCards.Previews[2].init(2)
	if !s.ExpandableCards.Forms[2].More.Peek() || s.ExpandableCards.Previews[2].More.Peek() || cardPlanItems(&s.ExpandableCards.Forms[2], "zh-Hans")[4].Status != todo.Completed {
		t.Fatal("summary update disagreed with the plan or crossed instances")
	}

	// Forms without interactive settings controls must omit the Settings section completely.
	settingsTitle := galleryText("zh-Hans", "documentExample01")
	for i := range expandableCardIDs {
		code := fmt.Sprintf("ExpandableCard-%02d", i+1)
		wantSettings := i == 1 || i == 2 || i == 5 || i == 6 || i == 7
		detail := s.expandableCardSections(i)
		wantTop := slices.Contains([]int{0, 1, 2, 3, 5}, i)
		if got := detail.Stages[0].AlignTop; got != wantTop {
			t.Fatalf("%s AlignTop = %v, want %v", code, got, wantTop)
		}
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
				t.Run(fmt.Sprintf("%d/dark_%t/%s", width, dark, expandableCardIDs[i]), func(t *testing.T) {
					d := expandableCardDemo{}
					d.init(i)
					d.Long.Set(i == 1 || i == 2)
					tt := newGalleryTester(t, func() {
						c := ui.Current()
						c.SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() { renderExpandableCard(i, &d) })
					}, float32(width), 750)
					for _, open := range []bool{false, true} {
						d.Open.Set(open)
						tt.Frame()
						tt.Advance(time.Second)
						label := cardCopy("zh-Hans", fmt.Sprintf("Heading%d", i))
						b, ok := tt.Find(label)
						if !ok || b.X < 16 || b.X+b.W > float32(width)-16 {
							t.Fatalf("header escaped host %d/%t/%d: %+v", width, dark, i, b)
						}
						saveExpandableCardEvidence(t, tt, fmt.Sprintf("card-%02d-%d-dark%t-open%t", i+1, width, dark, open))
					}
				})
			}
			t.Run(fmt.Sprintf("%d/dark_%t/sidebar", width, dark), func(t *testing.T) {
				var environment, plan expandableCardDemo
				environment.init(1)
				plan.init(2)
				plan.Long.Set(true)
				var usage usageDemo
				usage.init()
				tt := newGalleryTester(t, func() {
					c := ui.Current()
					c.SetTheme(theme.Theme(dark))
					ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.MaxWidth(360), style.Gap(12)).Children(func() {
							renderExpandableCard(1, &environment)

							contextmeter.ContextUsage(func() contextmeter.ContextSnapshot { return usageContext(&usage, "zh-Hans") }, usage.Expanded)

							renderExpandableCard(2, &plan)
						})
					})
				}, float32(width), 1050)
				tt.Advance(time.Second)
				saveExpandableCardEvidence(t, tt, fmt.Sprintf("sidebar-%d-dark%t", width, dark))
			})
		}
	}
}

func TestExpandableCardIdleAndHidden(t *testing.T) {
	for _, route := range []string{"ExpandableCard-01", "ExpandableCard-02", "ExpandableCard-03", "ExpandableCard-04", "ExpandableCard-05", "ExpandableCard-06", "ExpandableCard-07", "ExpandableCard-08", "module/collapsible-panels"} {
		t.Run(route, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + route)

			tt := newGalleryTester(t, func() { s.View() }, 1280, 1000)
			tt.Advance(time.Second)
			before := tt.Stats().Made
			tt.Advance(time.Second)
			hasRunningSpinner := route == "ExpandableCard-03" || route == "module/collapsible-panels"
			if tt.Stats().Made != before || (!hasRunningSpinner && galleryPending(tt)) {
				t.Fatalf("idle %s did not settle: nodes %d->%d pending=%v", route, before, tt.Stats().Made, galleryPending(tt))
			}
			if hasRunningSpinner {
				card := &s.ExpandableCards.Forms[2]
				if route == "module/collapsible-panels" {
					card = &s.ExpandableCards.Modules[2]
				}
				card.Open.Set(false)
				tt.Frame()
				tt.Advance(time.Second)
				before = tt.Stats().Made
				tt.Advance(time.Second)
				// Folded card unmounts body rows & spinners; the visible header ProgressRing
				// breathes paint-only with zero rebuilds while an item is in progress.
				if tt.Stats().Made != before {
					t.Fatalf("folded %s triggered extra builds: nodes %d->%d", route, before, tt.Stats().Made)
				}
				if _, ok := tt.AccessByRole(ui.RoleList, ""); ok {
					t.Fatalf("folded %s still mounted detail todo.List while in progress", route)
				}
				card.More.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				before = tt.Stats().Made
				tt.Advance(time.Second)
				if tt.Stats().Made != before || galleryPending(tt) {
					t.Fatalf("completed folded %s did not settle: nodes %d->%d pending=%v", route, before, tt.Stats().Made, galleryPending(tt))
				}
				card.More.Set(false)
				card.Open.Set(true)
				tt.Frame()
			}
			s.RestoreBrowserLocation("#components/Button-01")
			tt.Frame()
			tt.Advance(time.Second)
			before = tt.Stats().Made
			tt.Advance(time.Second)
			if tt.Stats().Made != before || galleryPending(tt) {
				t.Fatalf("hidden %s did not settle", route)
			}
		})
	}
}

func TestExpandableCardDetailModuleAndPreviewOwnersIsolated(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ExpandableCard-01")
	tt := newGalleryTester(t, s.View, 1440, 900, reducedMotionTesterOptions)
	tt.Frame()

	// Detail starts closed (index 0); toggle it open.
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()
	if !s.ExpandableCards.Forms[0].Open.Peek() {
		t.Fatal("detail expandable card did not open")
	}
	s.ExpandableCards.Previews[0].init(0)
	s.ExpandableCards.Modules[0].init(0)
	if s.ExpandableCards.Modules[0].Open.Peek() || s.ExpandableCards.Previews[0].Open.Peek() {
		t.Fatal("detail expandable card edit polluted module or preview state")
	}

	// Module page starts closed independently; open it, then close detail and verify module stays open.
	s.RestoreBrowserLocation("#components/module/collapsible-panels")
	tt.Frame()

	if s.ExpandableCards.Modules[0].Open.Peek() {
		t.Fatal("module expandable card inherited detail open state")
	}
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()

	if !s.ExpandableCards.Modules[0].Open.Peek() {
		t.Fatal("module expandable card did not open")
	}
	s.RestoreBrowserLocation("#components/ExpandableCard-01")
	tt.Frame()
	mustClick(t, tt, cardCopy("zh-Hans", "Heading0"))
	tt.Frame()

	if s.ExpandableCards.Forms[0].Open.Peek() || !s.ExpandableCards.Modules[0].Open.Peek() {
		t.Fatalf("detail/module states crossed: form=%v module=%v", s.ExpandableCards.Forms[0].Open.Peek(), s.ExpandableCards.Modules[0].Open.Peek())
	}

	// Preview card stays isolated from both detail and module.
	s.RestoreBrowserLocation("#components?q=ExpandableCard-01")
	tt.Frame()

	if s.ExpandableCards.Previews[0].Open.Peek() {
		t.Fatal("preview expandable card inherited module open state")
	}
}

func TestExpandableCardDetailHeaderStaysInPlace(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for _, reduced := range []bool{false, true} {
			for _, index := range []int{1, 2, 3, 5} {
				code := fmt.Sprintf("ExpandableCard-%02d", index+1)
				t.Run(fmt.Sprintf("%s/%s/reduced=%t", code, locale, reduced), func(t *testing.T) {
					s := New()
					t.Cleanup(s.Close)
					s.ComponentsOnly = true
					s.RestoreBrowserLocation("#components/" + code)
					tt := newGalleryTester(t, s.View, 1440, 900, ui.TesterOptions{ReduceMotion: reduced})
					tt.SetLocale(locale)

					var title string
					if index == 5 {
						title = flatCardTitle(locale, false)
					} else {
						title = cardCopy(locale, fmt.Sprintf("Heading%d", index))
					}
					header, ok := tt.AccessByRole(ui.RoleDisclosure, title)
					open := s.ExpandableCards.Forms[index].Open
					initial := index != 3
					if !ok || header.Offscreen || header.Expanded != initial || open.Peek() != initial {
						t.Fatalf("expected visible %q with expanded=%t, got %+v", title, initial, header)
					}

					// Pick the edge that would move past the pointer if the stage recentered.
					b := header.Bounds
					point := ui.Point{X: b.X + b.W/4, Y: b.Y + b.H/8}
					if !initial {
						point.Y = b.Y + b.H*7/8
					}
					check := func(action string, want bool) {
						t.Helper()
						if !reduced {
							tt.Advance(motion.DisclosureReveal().Duration / 2)
							if mid, ok := tt.AccessByRole(ui.RoleDisclosure, title); !ok || mid.Bounds != b {
								t.Errorf("%s moved header during transition: %v -> %v", action, b, mid.Bounds)
							}
							tt.Advance(motion.DisclosureReveal().Duration / 2)
						}
						got, ok := tt.AccessByRole(ui.RoleDisclosure, title)
						if !ok || !got.Focused || got.Expanded != want || open.Peek() != want {
							t.Fatalf("%s: want focused header with expanded=%t, got focused=%t expanded=%t open=%t", action, want, got.Focused, got.Expanded, open.Peek())
						}
						if got.Bounds != b {
							t.Errorf("%s moved header: %v -> %v", action, b, got.Bounds)
						}
					}
					tt.ClickAt(point)
					check("first click", !initial)
					tt.ClickAt(point)
					check("repeat click", initial)
					tt.Key(0, ui.KeyEnter)
					check("Enter", !initial)
					tt.Key(0, ui.KeySpace)
					check("Space", initial)
				})
			}
		}
	}
}

func TestExpandableCardCompactHeaderStableAcrossToggle(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			s.locale = locale
			entry, ok := LookupCatalogCode("ExpandableCard-01")
			if !ok {
				t.Fatal("missing ExpandableCard-01")
			}
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				c.SetTheme(theme.Theme(false))
				entry.render(s, demoSize{ContentWidth: 760})
			}, 1280, 900, reducedMotionTesterOptions)
			tt.SetLocale(locale)

			heading := cardCopy(locale, "Heading0")
			headerBounds := func() ui.Rect {
				t.Helper()
				b, found := tt.Find(heading)
				if !found {
					t.Fatalf("missing card heading %q", heading)
				}
				return b
			}

			closed := headerBounds()
			origin := closed.Center()
			tt.ClickAt(origin)
			if !s.ExpandableCards.Forms[0].Open.Peek() {
				t.Fatal("first click at card header did not open card")
			}
			opened := headerBounds()
			if math.Abs(float64(opened.Center().Y-origin.Y)) > 0.5 || math.Abs(float64(opened.Center().X-origin.X)) > 0.5 {
				t.Fatalf("header moved on expand: closed=%+v opened=%+v", closed, opened)
			}

			tt.ClickAt(origin)
			if s.ExpandableCards.Forms[0].Open.Peek() {
				t.Fatal("second click at same header coordinate did not collapse card")
			}
			reclosed := headerBounds()
			if math.Abs(float64(reclosed.Center().Y-origin.Y)) > 0.5 {
				t.Fatalf("header moved on collapse: closed=%+v reclosed=%+v", closed, reclosed)
			}

			tt.ClickAt(origin)
			if !s.ExpandableCards.Forms[0].Open.Peek() {
				t.Fatal("third click at same header coordinate did not reopen card")
			}
		})
	}
}
