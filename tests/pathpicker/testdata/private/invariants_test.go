package pathpicker

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRetireLoadingRefreshReleasesRetainedEntries(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/big")
	defer st.Close()
	entries := make([]Entry, 1024)
	for i := range entries {
		entries[i] = Entry{Name: fmt.Sprintf("dir-%04d", i), IsDir: true}
	}
	if !st.ApplyDirectoryResult(DirectoryResult{Path: "/big", Status: LoadReady, Entries: entries}) {
		t.Fatal("preload rejected")
	}

	show := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			Browser(st, Options{})
		})
	}, 780, 540)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	// Unmounting while LoadReady (no pending loading refresh) keeps the snapshot for reuse.
	show.Set(false)
	tt.Frame()
	if len(st.entries) != 1024 {
		t.Fatalf("ready snapshot dropped on normal unmount: len=%d", len(st.entries))
	}

	// Remount, start a pending refresh that retains the listing, then unmount and switch path.
	show.Set(true)
	tt.Frame()
	st.Refresh(func(LoadRequest) {})
	tt.Frame()
	show.Set(false)
	tt.Frame()
	st.SetPath("/other")

	if len(st.entries) != 0 || st.listing != nil || st.cache.FindSiblingIndex("dir-0000", pathcore.StylePOSIX) != -1 {
		t.Fatalf("retired loading refresh retained stale snapshot: entries=%d listing=%v sibling=%d",
			len(st.entries), st.listing != nil, st.cache.FindSiblingIndex("dir-0000", pathcore.StylePOSIX))
	}
}

func TestEarlyGuardInvalidationDuringFirstMountDoesNotPanic(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	defer st.Close()
	allow := true
	var h *binding
	tt := ui.NewTester(func() {
		root := ui.Column()
		g := mountGate(root)
		h = bind(g, st, nil, nil, func() bool { return allow }, InputOptions{
			Options: Options{
				Title: func() string {
					allow = false
					return "Projects"
				},
			},
		})
		root.Children(func() {
			mountBrowserSurface(h, root, nil)
		})
	}, 780, 540)
	defer tt.Close()
	tt.Frame()
	if h == nil || h.view.Peek() == nil {
		t.Fatal("h.view stayed nil after early guard invalidation on first mount")
	}
}

func TestThemeAndDirectionSwitchDoNotRebroadcastView(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	defer st.Close()
	st.ApplyDirectoryResult(DirectoryResult{
		Path:    "/work",
		Status:  LoadReady,
		Entries: []Entry{{Name: "alpha", IsDir: true}, {Name: "beta", IsDir: true}},
	})
	mode := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var h *binding
	viewUpdates := 0
	tt := ui.NewTester(func() {
		theme.AdoptOptions(mode)
		root := ui.Column()
		g := mountGate(root)
		h = bind(g, st, nil, nil, nil, InputOptions{})
		ui.Watch(h.view.Get, func(*view, *view) { viewUpdates++ })
		root.Children(func() {
			mountBrowserSurface(h, root, nil)
		})
	}, 780, 540)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	viewUpdates = 0
	mode.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt.Frame()
	mode.Set(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt.Frame()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()

	if viewUpdates != 0 {
		t.Fatalf("theme and direction changes triggered %d redundant view broadcasts", viewUpdates)
	}

	// Verify reduced motion toggles still propagate reactively through h.reduced without broadcasting h.view.
	tt.SetReduceMotion(true)
	tt.Frame()
	if !h.reduced.Peek() {
		t.Fatal("h.reduced did not reflect ReduceMotion=true")
	}
	tt.SetReduceMotion(false)
	tt.Frame()
	if h.reduced.Peek() || viewUpdates != 0 {
		t.Fatalf("unexpected state after ReduceMotion toggle: reduced=%v viewUpdates=%d", h.reduced.Peek(), viewUpdates)
	}
}

func BenchmarkThemeSwitch(b *testing.B) {
	ui.TakeTurn(b)
	st := NewState("/work")
	defer st.Close()
	entries := make([]Entry, 2000)
	for i := range entries {
		entries[i] = Entry{Name: fmt.Sprintf("dir-%04d", i), IsDir: true}
	}
	st.ApplyDirectoryResult(DirectoryResult{Path: "/work", Status: LoadReady, Entries: entries})
	mode := ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	tt := ui.NewTester(func() {
		theme.AdoptOptions(mode)
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			Browser(st, Options{})
		})
	}, 780, 540)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			mode.Set(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		} else {
			mode.Set(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		}
		tt.Frame()
	}
}

func BenchmarkPlacesSelectionMovement(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			ui.TakeTurn(b)
			st := NewState("/work")
			defer st.Close()
			st.ApplyDirectoryResult(DirectoryResult{
				Path:   "/work",
				Status: LoadReady,
				Entries: []Entry{
					{Name: "alpha", IsDir: true},
					{Name: "beta", IsDir: true},
				},
			})
			recent := make([]Place, n)
			for i := range recent {
				recent[i] = Place{
					Label: fmt.Sprintf("Recent %d", i),
					Path:  fmt.Sprintf("/recent/dir-%05d", i),
				}
			}
			tt := ui.NewTester(func() {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					Browser(st, Options{
						Recent: func() []Place { return recent },
					})
				})
			}, 780, 540)
			defer tt.Close()
			tt.Frame()
			tt.Frame()

			ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
			if !ok {
				b.Fatal("missing combobox")
			}
			tt.ClickAt(ui.Point{X: ed.Bounds.X + ed.Bounds.W - 12, Y: ed.Bounds.Y + ed.Bounds.H/2})
			tt.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; b.Loop(); i++ {
				if i%2 == 0 {
					tt.Key(0, ui.KeyDown)
				} else {
					tt.Key(0, ui.KeyUp)
				}
				tt.Frame()
			}
		})
	}
}

func TestCloseReleasesMount(t *testing.T) {
	ui.TakeTurn(t)
	st := NewState("/work")
	tt := ui.NewTester(func() { Browser(st, Options{}) }, 780, 540)
	defer tt.Close()
	tt.Frame()
	if st.mounted == nil {
		t.Fatal("browser did not mount")
	}
	st.Close()
	if st.mounted != nil {
		t.Error("close retained the browser binding")
	}
}
