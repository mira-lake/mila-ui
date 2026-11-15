package link_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
)

func TestNavigationKeyedReplacementReorderAndRemoval(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			type destination struct {
				id, label, url string
				external       bool
			}
			items := []destination{
				{"guide", "Original guide", "https://example.com/old-guide", true},
				{"archive", "Original archive", "archive:old", false},
			}
			order := []int{0, 1}
			showGuide := true
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				ui.Column(c).Fill().Padding(12).Gap(16).Children(func() {
					for _, i := range order {
						item := items[i]
						if i == 0 && !showGuide {
							continue
						}
						c.Key(item.id)
						link.Navigation(c, item.label, item.url, link.LinkOptions{
							Icon: icons.BookOpen(), External: item.external,
						}, muted)
					}
					ui.Button(c, "Continue")
				})
			}, 500, 220)
			tt.SetLocale("en")
			tt.Key(0, ui.KeyTab)
			if !tt.Focused(items[0].label) {
				t.Fatal("initial keyed target did not receive focus")
			}
			items[0] = destination{"guide", "Current guide", "https://example.com/Guide%2fA?q=a+b&x=%2F", false}
			items[1] = destination{"archive", "Current archive", "archive:current?x=%2f", true}
			order = []int{1, 0}
			tt.Frame()
			for _, language := range []string{"zh-Hans", "en"} {
				tt.SetLocale(language)
				for _, item := range items {
					a, ok := tt.AccessByRole(ui.RoleLink, item.label)
					wantDescription := ""
					if item.external {
						wantDescription = "External link"
						if language == "zh-Hans" {
							wantDescription = "外部链接"
						}
					}
					if !ok || a.Description != wantDescription {
						t.Fatalf("replacement metadata in %s: %+v, want description %q", language, a, wantDescription)
					}
				}
			}
			if _, ok := tt.AccessByRole(ui.RoleLink, "Original guide"); ok {
				t.Fatal("old label survived replacement")
			}
			if !tt.Focused(items[0].label) {
				t.Fatal("focus moved to a different destination after reorder")
			}
			tt.Key(0, ui.KeyEnter)
			if err := tt.Click(items[1].label); err != nil {
				t.Fatal(err)
			}
			if got, want := tt.OpenedURLs(), []string{items[0].url, items[1].url}; !slices.Equal(got, want) {
				t.Fatalf("independent current destinations: got %q, want %q", got, want)
			}

			a, _ := tt.AccessByRole(ui.RoleLink, items[0].label)
			x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
			tt.Press(x, y)
			showGuide = false
			tt.Frame()
			tt.Release(x, y)
			tt.Key(0, ui.KeyEnter)
			if got := tt.OpenedURLs(); len(got) != 2 {
				t.Fatalf("removed pressed/focused target activated: %q", got)
			}
			items[0].url = "archive:remounted?version=2"
			showGuide = true
			tt.Frame()
			if err := tt.Click(items[0].label); err != nil {
				t.Fatal(err)
			}
			if got := tt.OpenedURLs(); len(got) != 3 || got[2] != items[0].url {
				t.Fatalf("remounted target used stale activation: %q", got)
			}
			tt.Advance(time.Second)
			before := builds
			tt.Advance(time.Second)
			if builds != before || tt.FramePending() {
				t.Fatalf("settled navigation rebuilt: before=%d after=%d pending=%t", before, builds, tt.FramePending())
			}
		})
	}
}

func TestNavigationInheritedDisabledAndEmptyDestination(t *testing.T) {
	for _, muted := range []bool{false, true} {
		t.Run(fmt.Sprintf("muted=%t", muted), func(t *testing.T) {
			parentDisabled, disabled := false, false
			target := "archive:original"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Column(c).Disabled(parentDisabled).Children(func() {
						c.Key("destination")
						link.Navigation(c, "Destination", target, link.LinkOptions{
							Disabled: disabled, Icon: icons.BookOpen(), External: true,
						}, muted)
					})
					ui.Button(c, "Continue")
				})
			}, 400, 180)
			tt.Key(0, ui.KeyTab)
			for _, state := range []struct {
				name             string
				parent, disabled bool
				url              string
			}{
				{"ancestor", true, false, target},
				{"option", false, true, target},
				{"empty", false, false, ""},
			} {
				parentDisabled, disabled, target = state.parent, state.disabled, state.url
				tt.Frame()
				a, ok := tt.AccessByRole(ui.RoleLink, "Destination")
				if !ok || !a.Disabled {
					t.Fatalf("%s did not expose inherited/native disabled state: %+v", state.name, a)
				}
				tt.Move(a.Bounds.X+4, a.Bounds.Y+4)
				if err := tt.Click("Destination"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Continue") || len(tt.OpenedURLs()) != 0 {
					t.Fatalf("%s activated or retained a tab stop: focus=%t URLs=%q", state.name, tt.Focused("Continue"), tt.OpenedURLs())
				}
			}
			target = "archive:enabled"
			tt.Frame()
			if err := tt.Click("Destination"); err != nil {
				t.Fatal(err)
			}
			if got := tt.OpenedURLs(); !slices.Equal(got, []string{target}) {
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
					router.Transition = ui.TransitionNone
					tt := ui.NewTester(func(c *ui.Context) {
						render := func() {
							c.Key("destination")
							if native {
								ui.Link(c, "Destination", target)
							} else {
								link.Link(c, "Destination", target, link.LinkOptions{External: true})
							}
						}
						if inRouter {
							router.View(c, func(*ui.Route) { render() })
						} else {
							render()
						}
					}, 400, 180)
					if len(tt.OpenedURLs()) != 0 || router.CanGoBack() {
						t.Fatal("render performed navigation")
					}
					if err := tt.Click("Destination"); err != nil {
						t.Fatal(err)
					}
					results[i] = result{router.Location(), slices.Clone(tt.OpenedURLs())}
					if inRouter && router.CanGoBack() {
						router.Back()
						tt.Frame()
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
	first.Transition, second.Transition = ui.TransitionNone, ui.TransitionNone
	active := first
	target := "edit?mode=a+b&encoded=%2f"
	tt := ui.NewTester(func(c *ui.Context) {
		render := func() {
			c.Key("destination")
			link.Navigation(c, "Destination", target, link.LinkOptions{External: true}, true)
		}
		if active != nil {
			active.View(c, func(*ui.Route) { render() })
		} else {
			render()
		}
	}, 400, 180)
	if err := tt.Click("Destination"); err != nil {
		t.Fatal(err)
	}
	if first.Location() != "/first/edit?mode=a+b&encoded=%2f" || second.CanGoBack() {
		t.Fatal("first activation used a different router")
	}
	active = second
	tt.Frame()
	if err := tt.Click("Destination"); err != nil {
		t.Fatal(err)
	}
	if first.Location() != "/first/edit?mode=a+b&encoded=%2f" || second.Location() != "/second/edit?mode=a+b&encoded=%2f" {
		t.Fatal("replacement retained the first router callback")
	}
	active = nil
	target = "../outside%2fPath?mode=a+b"
	tt.Frame()
	if err := tt.Click("Destination"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); !slices.Equal(got, []string{target}) {
		t.Fatalf("unmounted router still captured the target: %q", got)
	}
}
