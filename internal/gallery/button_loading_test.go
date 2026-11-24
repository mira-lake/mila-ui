package gallery

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestLoadingButtonDemoCompletesAndReplays(t *testing.T) {
	for _, form := range []string{"text", "icon-text", "icon"} {
		for _, language := range []string{"zh-Hans", "en"} {
			for _, reduced := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/reduced=%v", form, language, reduced), func(t *testing.T) {
					d := &buttonExample{Reduced: reduced}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(false))
						var icon *ui.SVG
						if form != "text" {
							icon = icons.Download()
						}
						ui.Column(c).Fill().Children(func() { renderLoadingButton(c, d, icon, form == "icon", true) })
					}, 390, 240)
					tt.SetLocale(language)
					label, done := galleryText(language, "loadingSpec01"), galleryText(language, "loadingSpecDone")
					before, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || before.Busy || before.Disabled {
						t.Fatal("idle action missing")
					}
					mustClick(t, tt, label)
					busy, _ := tt.AccessByRole(ui.RoleButton, label)
					if !busy.Busy || !busy.Disabled || busy.Bounds != before.Bounds {
						t.Fatalf("busy state changed geometry or allowed activation: %+v", busy)
					}
					due := d.Loading.Due
					_ = tt.Click(label)
					if d.Loading.Due != due {
						t.Fatal("duplicate click restarted pending work")
					}
					tt.Advance(600 * time.Millisecond)
					pending, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || !pending.Busy {
						t.Fatal("completed before the simulated result")
					}
					tt.Advance(700 * time.Millisecond)
					completed, ok := tt.AccessByRole(ui.RoleButton, done)
					if !ok || completed.Busy || completed.Disabled || completed.Bounds != before.Bounds {
						t.Fatalf("completion missing or moved the button: %+v", completed)
					}
					tt.Advance(5 * time.Second)
					if _, ok := tt.AccessByRole(ui.RoleButton, done); !ok {
						t.Fatal("completion feedback disappeared")
					}
					mustClick(t, tt, done)
					restarted, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok || !restarted.Busy || !d.Loading.Due.After(due) {
						t.Fatal("completed action did not start a fresh attempt")
					}
				})
			}
		}
	}
}

func TestLoadingButtonDirectoryPreviewIsInteractiveAndIndependent(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components")
	s.Query = "Button-08"
	tt := ui.NewTester(s.View, 1440, 844)
	mustClick(t, tt, "提交")
	tt.Advance(1300 * time.Millisecond)
	completed, ok := tt.AccessByRole(ui.RoleButton, "已提交")
	if !ok || completed.Busy {
		t.Fatal("directory preview never completed")
	}
	s.RestoreBrowserLocation("#components/button-loading")
	tt.Frame()
	if action, ok := tt.AccessByRole(ui.RoleButton, "提交"); !ok || action.Busy {
		t.Fatal("preview result leaked into detail example")
	}
	mustClick(t, tt, "提交")
	tt.Advance(1300 * time.Millisecond)
	completed, ok = tt.AccessByRole(ui.RoleButton, "已提交")
	if !ok || completed.Busy {
		t.Fatal("detail example never completed")
	}
	shot(t, tt, "button08-complete")
	if !s.ButtonFamily.Examples["button-loading-replace"].Loading.Due.IsZero() || !s.ButtonFamily.Examples["button-loading-icon"].Loading.Due.IsZero() {
		t.Fatal("result leaked between detail examples")
	}
}

func TestLoadingButtonCodeTracksConfiguration(t *testing.T) {
	d := &buttonExample{}
	// Each transition changes one input, so a missing cache key cannot hide.
	for _, config := range []loadingCodeKey{
		{"loading-text", "zh-Hans", false, false},
		{"loading-text", "zh-Hans", false, true},
		{"loading-text", "zh-Hans", true, true},
		{"loading-text", "en", true, true},
		{"loading-replace", "en", true, true},
		{"loading-icon", "en", true, true},
		{"loading-icon", "en", false, true},
		{"loading-icon", "en", false, false},
		{"loading-icon", "zh-Hans", false, false},
	} {
		d.Disabled, d.Reduced = config.disabled, config.reduced
		source := loadingButtonCode(config.id, d, config.language)
		for _, expected := range []string{
			fmt.Sprintf("label := %q", galleryText(config.language, "loadingSpec01")),
			fmt.Sprintf("Disabled: %t, ReduceMotion: %t", config.disabled, config.reduced),
			fmt.Sprintf("= %q, icons.Check()", galleryText(config.language, "loadingSpecDone")),
		} {
			if !strings.Contains(source, expected) {
				t.Fatalf("stale loading source for %+v: missing %s", config, expected)
			}
		}
		if strings.Contains(source, "IconOnly: true") != (config.id == "loading-icon") || strings.Contains(source, "options.EndIcon") != (config.id == "loading-text") {
			t.Fatal("source changed the demonstrated form")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "loading.go", "package example\nfunc view(c *ui.Context) {\n"+source+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
	// The owning simulation changes without invalidating its configuration's source.
	d.Loading.Due = time.Unix(100, 0)
	allocations := testing.AllocsPerRun(10, func() { loadingButtonCode("loading-icon", d, "zh-Hans") })
	if allocations != 0 {
		t.Fatalf("unchanged source regenerated: %g allocations", allocations)
	}
}

func TestLoadingButtonGalleryStopsHiddenAndReconcilesOnReturn(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	const route = "#components/Button-08"
	s.RestoreBrowserLocation(route)
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		s.View(c)
	}, 1280, 900, reducedMotionTesterOptions)
	tt.SetLocale("zh-Hans")

	startLabel := galleryText("zh-Hans", "loadingSpec01")
	doneLabel := galleryText("zh-Hans", "loadingSpecDone")
	mustClick(t, tt, startLabel)
	d := buttonExampleState(&s.ButtonFamily.Examples, "button-loading-text")
	if d.Loading.Due.IsZero() {
		t.Fatal("loading did not start")
	}
	due := d.Loading.Due

	// Leaving the route before the deadline must not schedule hidden wakes and
	// must preserve the original deadline on return.
	s.RestoreBrowserLocation("#components?q=unmatched-component")
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before := builds
	tt.Advance(400 * time.Millisecond)
	if builds != before || tt.FramePending() {
		t.Fatalf("hidden Button-08 rebuilt before deadline: %d -> %d pending=%v", before, builds, tt.FramePending())
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	if busy, ok := tt.AccessByRole(ui.RoleButton, startLabel); !ok || !busy.Busy || d.Loading.Due != due {
		t.Fatalf("return lost busy state or deadline: %+v found=%v", busy, ok)
	}

	// Leaving the route across the deadline must stay idle while hidden and
	// reconcile to completed immediately on visible return.
	s.RestoreBrowserLocation("#components?q=unmatched-component")
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before = builds
	tt.Advance(1300 * time.Millisecond)
	if builds != before || tt.FramePending() {
		t.Fatalf("hidden Button-08 woke past deadline: %d -> %d pending=%v", before, builds, tt.FramePending())
	}
	if d.Loading.Due != due {
		t.Fatal("hidden route mutated preserved Loading.Due")
	}
	s.RestoreBrowserLocation(route)
	tt.Frame()
	if done, ok := tt.AccessByRole(ui.RoleButton, doneLabel); !ok || done.Busy || done.Disabled {
		t.Fatalf("route return did not reconcile elapsed loading deadline: %+v found=%v", done, ok)
	}

	// Window-hidden on the active route must also suppress wakes and reconcile on unhide.
	mustClick(t, tt, doneLabel)
	if !tt.Now().Before(d.Loading.Due) {
		t.Fatal("completed loading action did not restart")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	before = builds
	tt.Advance(1300 * time.Millisecond)
	if builds != before || tt.FramePending() {
		t.Fatalf("window-hidden Button-08 woke past deadline: %d -> %d pending=%v", before, builds, tt.FramePending())
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	if done, ok := tt.AccessByRole(ui.RoleButton, doneLabel); !ok || done.Busy || done.Disabled {
		t.Fatalf("window unhide did not reconcile elapsed loading deadline: %+v found=%v", done, ok)
	}
}
