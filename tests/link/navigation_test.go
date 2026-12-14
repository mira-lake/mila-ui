package link_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
)

func TestNavigationKeyedReplacementReorderAndRemoval(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			type destSignals struct {
				id       string
				label    *ui.Signal[string]
				url      *ui.Signal[string]
				external *ui.Signal[bool]
			}
			guide := destSignals{
				id:       "guide",
				label:    ui.NewSignal("Original guide"),
				url:      ui.NewSignal("https://example.com/old-guide"),
				external: ui.NewSignal(true),
			}
			archive := destSignals{
				id:       "archive",
				label:    ui.NewSignal("Original archive"),
				url:      ui.NewSignal("archive:old"),
				external: ui.NewSignal(false),
			}
			byID := map[string]destSignals{"guide": guide, "archive": archive}
			order := ui.NewSignalFunc([]string{"guide", "archive"}, slices.Equal)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(16)).Children(func() {
					ui.For(order, func(id string) string { return id }, func(id string) {
						item := byID[id]
						type navKey struct {
							url string
							ext bool
						}
						ui.DynamicOn(func() navKey {
							return navKey{url: item.url.Get(), ext: item.external.Get()}
						}, func(k navKey) {
							link.Navigation(item.label, k.url, link.Options{
								Icon:     icons.BookOpen,
								External: k.ext,
							}, muted)
						})
					})
					ui.Button("Continue")
				})
			}, testkit.WithSize(500, 220))

			h.SetLocale("en")
			h.Key(0, ui.KeyTab)
			if !h.Focused("Original guide") {
				t.Fatal("initial keyed target did not receive focus")
			}

			guide.label.Set("Current guide")
			archive.label.Set("Current archive")
			order.Set([]string{"archive", "guide"})
			h.Frame()

			if !h.Focused("Current guide") {
				t.Fatal("focus moved to a different destination after reorder")
			}

			guide.external.Set(false)
			archive.external.Set(true)
			guide.url.Set("https://example.com/Guide%2fA?q=a+b&x=%2F")
			archive.url.Set("archive:current?x=%2f")
			h.Frame()

			for _, language := range []string{"zh-Hans", "en"} {
				h.SetLocale(language)
				for _, item := range []destSignals{guide, archive} {
					a := h.MustAccessByRole(ui.RoleLink, item.label.Peek())
					wantDescription := ""
					if item.external.Peek() {
						wantDescription = "External link"
						if language == "zh-Hans" {
							wantDescription = "外部链接"
						}
					}
					if a.Description != wantDescription {
						t.Fatalf("replacement metadata in %s: %+v, want description %q", language, a, wantDescription)
					}
				}
			}
			if _, ok := h.AccessByRole(ui.RoleLink, "Original guide"); ok {
				t.Fatal("old label survived replacement")
			}
			if !h.Focused("Current guide") {
				t.Fatal("focus lost after URL replacement")
			}
			h.Key(0, ui.KeyEnter)
			h.MustClick("Current archive")
			wantURLs := []string{guide.url.Peek(), archive.url.Peek()}
			if got := h.OpenedURLs(); !slices.Equal(got, wantURLs) {
				t.Fatalf("independent current destinations: got %q, want %q", got, wantURLs)
			}

			a := h.MustAccessByRole(ui.RoleLink, "Current guide")
			pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
			h.Press(pt, 0)
			order.Set([]string{"archive"})
			h.Frame()
			h.Release(pt)
			h.Key(0, ui.KeyEnter)
			if got := h.OpenedURLs(); len(got) != 2 {
				t.Fatalf("removed pressed/focused target activated: %q", got)
			}

			guide.url.Set("archive:remounted?version=2")
			order.Set([]string{"archive", "guide"})
			h.Frame()
			h.MustClick("Current guide")
			if got := h.OpenedURLs(); len(got) != 3 || got[2] != "archive:remounted?version=2" {
				t.Fatalf("remounted target used stale activation: %q", got)
			}
			h.AssertBudget("settled navigation idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				h.Advance(time.Second)
			})
			if h.Animating() || h.FrameRequested() || h.Timers() > 0 {
				t.Fatal("settled navigation kept scheduling work")
			}
		})
	}
}

func TestNavigationInheritedDisabledAndEmptyDestination(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			parentDisabled := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			target := ui.NewSignal("archive:original")

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Disabled(parentDisabled).Children(func() {
						ui.DynamicOn(target.Get, func(u string) {
							link.Navigation("Destination", u, link.Options{
								Icon:     icons.BookOpen,
								External: true,
							}, muted).Disabled(disabled)
						})
					})
					ui.Button("Continue")
				})
			}, testkit.WithSize(400, 180))

			h.Key(0, ui.KeyTab)
			for _, state := range []struct {
				name             string
				parent, disabled bool
				url              string
			}{
				{"ancestor", true, false, "archive:original"},
				{"option", false, true, "archive:original"},
				{"empty", false, false, ""},
			} {
				parentDisabled.Set(state.parent)
				disabled.Set(state.disabled)
				target.Set(state.url)
				h.Frame()
				a := h.MustAccessByRole(ui.RoleLink, "Destination")
				if !a.Disabled {
					t.Fatalf("%s did not expose inherited/native disabled state: %+v", state.name, a)
				}
				h.MoveTo(ui.Point{X: a.Bounds.X + 4, Y: a.Bounds.Y + 4})
				h.MustClick("Destination")
				h.Key(0, ui.KeyEnter)
				h.Key(0, ui.KeyTab)
				if !h.Focused("Continue") || len(h.OpenedURLs()) != 0 {
					t.Fatalf("%s activated or retained a tab stop: focus=%t URLs=%q", state.name, h.Focused("Continue"), h.OpenedURLs())
				}
			}
			target.Set("archive:enabled")
			h.Frame()
			h.MustClick("Destination")
			if got := h.OpenedURLs(); !slices.Equal(got, []string{"archive:enabled"}) {
				t.Fatalf("re-enabled target: %q", got)
			}
		})
	}
}

func TestLinkDestinationDispatchMatchesNative(t *testing.T) {
	targets := []string{
		"/notes/42?mode=a+b&encoded=%2f",
		"../edit?mode=review",
		"?mode=a+b&encoded=%2F",
		"#section",
		"//example.com/archive",
		"HTTPS://example.com/Guide%2fA?q=a+b&x=%2F#section",
		"archive+app:open?name=A%2fb",
		" https://example.com/original ",
	}
	for _, inRouter := range []bool{false, true} {
		for _, target := range targets {
			t.Run(fmt.Sprintf("router=%t/%s", inRouter, target), func(t *testing.T) {
				type result struct {
					location string
					opened   []string
				}
				results := make([]result, 2)
				for i, native := range []bool{true, false} {
					router := ui.NewRouter("/notes/current?old=1")
					router.Transition = ui.PageNone
					h := testkit.New(t, func() {
						render := func() {
							if native {
								ui.Link("Destination", target)
							} else {
								link.Link("Destination", target, link.Options{External: true})
							}
						}
						if inRouter {
							router.View(func(*ui.Route) { render() })
						} else {
							render()
						}
					}, testkit.WithSize(400, 180))
					if len(h.OpenedURLs()) != 0 || router.CanGoBack() {
						t.Fatal("render performed navigation")
					}
					h.MustClick("Destination")
					results[i] = result{router.Location(), slices.Clone(h.OpenedURLs())}
					if inRouter && router.CanGoBack() {
						router.Back()
						h.Frame()
						if router.Location() != "/notes/current?old=1" || router.CanGoBack() {
							t.Fatal("one activation created more than one history entry")
						}
					}
				}
				if results[0].location != results[1].location || !slices.Equal(results[0].opened, results[1].opened) {
					t.Fatalf("native=%+v library=%+v", results[0], results[1])
				}
				if !inRouter && !slices.Equal(results[1].opened, []string{target}) {
					t.Fatalf("original URL bytes changed: %q", results[1].opened)
				}
			})
		}
	}
}

func TestNavigationTracksCurrentRouterOwner(t *testing.T) {
	first, second := ui.NewRouter("/first/current"), ui.NewRouter("/second/current")
	first.Transition, second.Transition = ui.PageNone, ui.PageNone
	active := ui.NewSignal(0)
	target := ui.NewSignal("edit?mode=a+b&encoded=%2f")

	h := testkit.New(t, func() {
		render := func() {
			ui.DynamicOn(target.Get, func(u string) {
				link.Navigation("Destination", u, link.Options{External: true}, true)
			})
		}
		ui.DynamicOn(active.Get, func(which int) {
			switch which {
			case 0:
				first.View(func(*ui.Route) { render() })
			case 1:
				second.View(func(*ui.Route) { render() })
			default:
				render()
			}
		})
	}, testkit.WithSize(400, 180))

	h.MustClick("Destination")
	if first.Location() != "/first/edit?mode=a+b&encoded=%2f" || second.CanGoBack() {
		t.Fatal("first activation used a different router")
	}
	active.Set(1)
	h.Frame()
	h.MustClick("Destination")
	if first.Location() != "/first/edit?mode=a+b&encoded=%2f" || second.Location() != "/second/edit?mode=a+b&encoded=%2f" {
		t.Fatal("replacement retained the first router callback")
	}
	active.Set(2)
	target.Set("../outside%2fPath?mode=a+b")
	h.Frame()
	h.MustClick("Destination")
	if got := h.OpenedURLs(); !slices.Equal(got, []string{"../outside%2fPath?mode=a+b"}) {
		t.Fatalf("unmounted router still captured the target: %q", got)
	}
}

func TestLinkQueuedReleaseAfterDisabledNeverNavigates(t *testing.T) {
	// 1. External URL target.
	linkDisabled := ui.NewSignal(false)
	hExt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			link.Link("External docs", "https://example.com/docs", link.Options{External: true}).Disabled(linkDisabled)
		})
	}, testkit.WithSize(320, 120))

	extNode := hExt.MustAccessByRole(ui.RoleLink, "External docs")
	extPt := ui.Point{X: extNode.Bounds.X + extNode.Bounds.W/2, Y: extNode.Bounds.Y + extNode.Bounds.H/2}
	hExt.Press(extPt, 0)
	linkDisabled.Set(true)
	hExt.Release(extPt)
	hExt.Frame()
	if got := hExt.OpenedURLs(); len(got) != 0 {
		t.Fatalf("external link navigated on release after disabled: %q", got)
	}
	if a := hExt.MustAccessByRole(ui.RoleLink, "External docs"); !a.Disabled {
		t.Fatalf("external link lost caller Disabled binding after mid-press disable+release: %+v", a)
	}
	hExt.MustClick("External docs")
	if got := hExt.OpenedURLs(); len(got) != 0 {
		t.Fatalf("disabled external link navigated on subsequent click: %q", got)
	}
	linkDisabled.Set(false)
	hExt.Frame()
	hExt.MustClick("External docs")
	if got := hExt.OpenedURLs(); !slices.Equal(got, []string{"https://example.com/docs"}) {
		t.Fatalf("re-enabled external link failed to navigate: %q", got)
	}

	// 2. Internal Router target.
	router := ui.NewRouter("/start")
	router.Transition = ui.PageNone
	routerDisabled := ui.NewSignal(false)
	hRouter := testkit.New(t, func() {
		router.View(func(r *ui.Route) {
			switch r.Path() {
			case "/start":
				ui.Column().Style(s.Padding(16)).Children(func() {
					link.Link("Open detail", "/detail", link.Options{Icon: icons.BookOpen}).Disabled(routerDisabled)
				})
			case "/detail":
				ui.Text("Detail page")
			}
		})
	}, testkit.WithSize(320, 120))

	rNode := hRouter.MustAccessByRole(ui.RoleLink, "Open detail")
	rPt := ui.Point{X: rNode.Bounds.X + rNode.Bounds.W/2, Y: rNode.Bounds.Y + rNode.Bounds.H/2}
	hRouter.Press(rPt, 0)
	routerDisabled.Set(true)
	hRouter.Release(rPt)
	hRouter.Frame()
	if router.Path() != "/start" || hRouter.HasText("Detail page") {
		t.Fatalf("router link navigated on release after disabled: path=%q", router.Path())
	}
	if a := hRouter.MustAccessByRole(ui.RoleLink, "Open detail"); !a.Disabled {
		t.Fatalf("router link lost caller Disabled binding after mid-press disable+release: %+v", a)
	}
	hRouter.MustClick("Open detail")
	if router.Path() != "/start" || hRouter.HasText("Detail page") {
		t.Fatalf("disabled router link navigated on subsequent click: path=%q", router.Path())
	}
	routerDisabled.Set(false)
	hRouter.Frame()
	hRouter.MustClick("Open detail")
	if router.Path() != "/detail" || !hRouter.HasText("Detail page") {
		t.Fatalf("re-enabled router link failed to navigate: path=%q", router.Path())
	}
}
