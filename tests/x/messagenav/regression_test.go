package messagenav_test

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"math"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestNavigatorAsyncPendingAndRejectedSources(t *testing.T) {
	t.Run("pending-list-resolves", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			var state messagenav.NavigatorState
			state.SetOpen(true)
			h := testkit.New(t, func() {
				entries := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) ([]messagenav.Entry, error) {
					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-release:
						return []messagenav.Entry{
							{ID: "t1", Round: 1, Label: "First prompt", Detail: "Alpha detail"},
							{ID: "t2", Round: 2, Label: "Second prompt", Detail: "Beta detail"},
						}, nil
					}
				})
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options:    messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("t2")},
					TotalTurns: func() int { return 2 },
					SavedTurns: func() int { return 2 },
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			close(release)
			synctest.Wait()
			h.Frame()
			if !h.HasText("First prompt") || !h.HasText("Second prompt") {
				t.Fatalf("resolved async navigator missing entries: %v", h.Texts())
			}
			if !h.HasText("2 / 2 turns · 2 saved") {
				t.Fatalf("resolved async navigator missing summary: %v", h.Texts())
			}
		})
	})

	t.Run("rejected-list-reports-to-error-boundary", func(t *testing.T) {
		var state messagenav.NavigatorState
		state.SetOpen(true)
		var caught error
		h := testkit.New(t, func() {
			entries, src := ui.NewAsyncSource[[]messagenav.Entry]()
			src.Reject(errors.New("load failed"))
			ui.Errored(func(err error, _ func()) {
				caught = err
				ui.Text("boundary: " + err.Error())
			}, func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
			})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		h.Frame()
		if caught == nil || caught.Error() != "load failed" || !h.HasText("boundary: load failed") {
			t.Fatalf("rejected async source did not reach error boundary cleanly: caught=%v texts=%v", caught, h.Texts())
		}
	})

	t.Run("indexed-pending-keeps-lazy-lookup", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			keys, lookup := numberedIndex(500)
			var state messagenav.NavigatorState
			state.SetOpen(true)
			prefs := ui.NewSignal(messagenav.NavigatorPrefs{Pinned: true})
			h := testkit.New(t, func() {
				ready := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (bool, error) {
					select {
					case <-ctx.Done():
						return false, ctx.Err()
					case <-release:
						return true, nil
					}
				})
				messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
					_ = ready.Get()
					return messagenav.EntryIndex{
						Keys:         keys,
						Lookup:       lookup,
						IndexedTurns: len(keys),
						MaxRound:     len(keys),
					}
				}, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
					Prefs:   prefs,
				})
			}, testkit.WithSize(720, 540), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			close(release)
			synctest.Wait()
			h.Frame()
			if !h.HasText("Prompt 1") {
				t.Fatalf("indexed navigator missing resolved entry: %v", h.Texts())
			}
			beforeCalls := lookup.calls
			if err := h.Click("Prompt 1"); err != nil {
				t.Fatal(err)
			}
			// Prefix key on focused list must not scan all 500 keys through RowLabel.
			h.Key(0, ui.KeyP)
			if delta := lookup.calls - beforeCalls; delta > 40 {
				t.Fatalf("indexed list scanned %d entries on letter key after pending async mount", delta)
			}
		})
	})

	t.Run("indexed-pending-query-live-catalog", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			keys, lookup := numberedIndex(10)
			var state messagenav.NavigatorState
			state.SetOpen(true)
			state.Directory.SetQuery("needle")
			h := testkit.New(t, func() {
				queryReady := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (bool, error) {
					select {
					case <-ctx.Done():
						return false, ctx.Err()
					case <-release:
						return true, nil
					}
				})
				messagenav.IndexedNavigator(&state, func(q messagenav.IndexQuery) messagenav.EntryIndex {
					if q.Text != "" {
						_ = queryReady.Get()
					}
					return messagenav.EntryIndex{
						Keys:         keys,
						Lookup:       lookup,
						IndexedTurns: len(keys),
						MaxRound:     len(keys),
					}
				}, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			// Trigger liveCatalog via Enter while query projection is still pending.
			h.Key(0, ui.KeyEnter)
			close(release)
			synctest.Wait()
			h.Frame()
		})
	})
}

func TestAsyncActiveAndPendingIDDoNotFreezeSurface(t *testing.T) {
	t.Run("directory-filters-and-updates-while-active-pending", func(t *testing.T) {
		entries := ui.NewSignalFunc([]messagenav.Entry{
			{ID: "a", Label: "Alpha topic"},
			{ID: "b", Label: "Beta topic"},
		}, nil)
		var state messagenav.State
		var activeSrc *ui.AsyncSource[string]
		h := testkit.New(t, func() {
			var active *ui.Async[string]
			active, activeSrc = ui.NewAsyncSource[string]()
			messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
				Options: messagenav.Options{Label: prop.Str("Contents"), ActiveID: active.Get},
				Search:  true,
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		if !h.HasText("Alpha topic") || !h.HasText("Beta topic") {
			t.Fatalf("initial rows missing: %v", h.Texts())
		}
		// Search must filter immediately even while ActiveID is pending.
		state.SetQuery("beta")
		h.Frame()
		if h.HasText("Alpha topic") || !h.HasText("Beta topic") {
			t.Fatalf("search frozen with pending ActiveID: %v", h.Texts())
		}
		// Clearing search and appending a new entry must publish immediately.
		state.SetQuery("")
		entries.Set([]messagenav.Entry{
			{ID: "a", Label: "Alpha topic"},
			{ID: "b", Label: "Beta topic"},
			{ID: "c", Label: "Gamma topic"},
		})
		h.Frame()
		if !h.HasText("Gamma topic") {
			t.Fatalf("source update frozen with pending ActiveID: %v", h.Texts())
		}
		activeSrc.Resolve("c")
		h.Frame()
		if row := h.MustAccessByRole(ui.RoleButton, "Gamma topic"); row.Current != ui.CurrentLocation {
			t.Fatalf("resolved ActiveID did not mark current row: %+v", row)
		}
	})

	t.Run("rail-source-and-wave-work-while-active-and-pending-async", func(t *testing.T) {
		entries := ui.NewSignalFunc([]messagenav.Entry{
			{ID: "t1", Label: "Turn 1", Detail: "First detail"},
			{ID: "t2", Label: "Turn 2", Detail: "Second detail"},
		}, nil)
		var state messagenav.State
		var activeSrc, pendingSrc *ui.AsyncSource[string]
		h := testkit.New(t, func() {
			var active, pending *ui.Async[string]
			active, activeSrc = ui.NewAsyncSource[string]()
			pending, pendingSrc = ui.NewAsyncSource[string]()
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(s.Palette.Background)).Children(func() {
				messagenav.Rail(&state, entries, messagenav.Options{
					Height:    200,
					ActiveID:  active.Get,
					PendingID: pending.Get,
				})
			})
		}, testkit.WithSize(320, 240), testkit.WithMode(theme.AppearanceLight))
		h.Frame()

		entries.Set([]messagenav.Entry{
			{ID: "t1", Label: "Turn 1", Detail: "First detail"},
			{ID: "t2", Label: "Turn 2", Detail: "Second detail"},
			{ID: "t3", Label: "Turn 3", Detail: "Third detail"},
		})
		h.Frame()
		row3, ok := h.Find("Turn 3")
		if !ok {
			t.Fatal("rail failed to publish appended entry while ActiveID/PendingID pending")
		}

		_, _, restW := tickSpan(t, h.Tester, "Turn 3", 300)
		h.MoveTo(row3.Center())
		h.Advance(260 * time.Millisecond)
		_, _, hoverW := tickSpan(t, h.Tester, "Turn 3", 300)
		if hoverW <= restW+6 {
			t.Fatalf("rail wave frozen while ActiveID/PendingID pending: rest=%d hover=%d", restW, hoverW)
		}

		activeSrc.Resolve("t3")
		pendingSrc.Resolve("t2")
		h.Frame()
		if row := h.MustAccessByRole(ui.RoleButton, "Turn 3"); row.Current != ui.CurrentLocation {
			t.Fatalf("resolved ActiveID did not mark rail row: %+v", row)
		}
		if row := h.MustAccessByRole(ui.RoleButton, "Turn 2"); !row.Busy {
			t.Fatalf("resolved PendingID did not mark rail row busy: %+v", row)
		}
	})
}

func TestNavigatorPreservesHostFocusOnNavigateAndLatest(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First prompt"},
		{ID: "t2", Round: 2, Label: "Second prompt"},
	}
	for _, tc := range []struct {
		name      string
		moveFocus bool
		trigger   func(t *testing.T, h *testkit.Harness)
	}{
		{
			name:      "click-host-focuses-target",
			moveFocus: true,
			trigger: func(t *testing.T, h *testkit.Harness) {
				if err := h.Click("Second prompt"); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:      "search-enter-host-focuses-target",
			moveFocus: true,
			trigger: func(t *testing.T, h *testkit.Harness) {
				h.Type("Second")
				h.Key(0, ui.KeyEnter)
			},
		},
		{
			name:      "latest-host-focuses-target",
			moveFocus: true,
			trigger: func(t *testing.T, h *testkit.Harness) {
				if err := h.Click("Return to latest"); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:      "default-returns-focus-to-trigger",
			moveFocus: false,
			trigger: func(t *testing.T, h *testkit.Harness) {
				if err := h.Click("Second prompt"); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		run := func(t *testing.T, flush bool) {
			var state messagenav.NavigatorState
			var target ui.Element
			moveFocus := func() {
				if tc.moveFocus {
					target.Focus()
				}
				if flush {
					ui.Flush()
				}
			}
			h := testkit.New(t, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{
							Label:      prop.Str("Turns"),
							OnNavigate: func(string) { moveFocus() },
						},
						OnLatest: moveFocus,
					})
					target = ui.Button("Reader target").Style(s.MarginStart(420))
				})
			}, testkit.WithSize(800, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if err := h.Click("Open turn directory"); err != nil {
				t.Fatal(err)
			}
			tc.trigger(t, h)
			h.Frame()
			if state.Open() {
				t.Fatal("unpinned panel remained open")
			}
			if tc.moveFocus {
				if !h.Focused("Reader target") {
					t.Fatalf("host focus was stolen from Reader target (trigger focused=%v)", h.Focused("Open turn directory"))
				}
			} else {
				if !h.Focused("Open turn directory") {
					t.Fatal("trigger did not regain focus when host did not move focus")
				}
			}
		}
		t.Run(tc.name, func(t *testing.T) { run(t, false) })
		t.Run(tc.name+"-flush", func(t *testing.T) { run(t, true) })
	}
}

func TestNonNumberedDirectorySelectedRowRepaintsActiveMarker(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "a", Label: "Row Alpha", Detail: "First body", Meta: "Turn 1"},
		{ID: "b", Label: "Row Beta", Detail: "Second body", Meta: "Turn 2"},
	}
	activeSig := ui.NewSignal("a")
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{
				Label:    prop.Str("Contents"),
				ActiveID: activeSig.Get,
			},
		})
	}, testkit.WithSize(360, 260), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Select Row Alpha so isSelected() remains true across ActiveID toggles.
	if err := h.Click("Row Alpha"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	row := h.MustAccessByRole(ui.RoleButton, "Row Alpha")
	if !row.Checked || row.Current != ui.CurrentLocation {
		t.Fatalf("expected Row Alpha selected and current: %+v", row)
	}
	markerArea := ui.Rect{
		X: row.Bounds.X + 2,
		Y: row.Bounds.Y + row.Bounds.H/2 - 6,
		W: 5,
		H: 12,
	}
	markColor := h.Tokens().Peek().Selection.Mark
	if !h.AreaHasColor(markerArea, markColor, 12) {
		t.Fatal("active marker bar missing while Row Alpha is both selected and active")
	}

	// Switch active to Row Beta while Row Alpha stays selected.
	activeSig.Set("b")
	h.Frame()
	if h.AreaHasColor(markerArea, markColor, 12) {
		t.Fatal("stale active marker bar remained painted on selected Row Alpha after ActiveID moved away")
	}

	// Switch active back to Row Alpha while still selected.
	activeSig.Set("a")
	h.Frame()
	if !h.AreaHasColor(markerArea, markColor, 12) {
		t.Fatal("active marker bar failed to repaint on selected Row Alpha when ActiveID returned")
	}
}

func TestRailPreviewClosesImmediatelyWhenAnimationsDisabled(t *testing.T) {
	detail := strings.Repeat("Preview two heap payload ", 4)
	detailPtr := weak.Make(unsafe.StringData(detail))
	entries := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "t1", Label: "Turn 1", Detail: "Preview one"},
		{ID: "t2", Label: "Turn 2", Detail: detail},
	}, nil)
	detail = ""
	var state messagenav.State
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		messagenav.Rail(&state, entries, messagenav.Options{Height: 160, ActiveID: prop.Str("t1")})
	}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceLight))

	row, ok := h.Find("Turn 2")
	if !ok {
		t.Fatal("Turn 2 missing")
	}
	h.MoveTo(row.Center())
	h.Advance(300 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("preview did not open")
	}

	// Dismiss preview while DisableAnimations (c.Instant()) is active.
	ctx.DisableAnimations()
	h.Key(0, ui.KeyEscape)
	h.Frame()

	// Replace entries and drop local reference: if preview stayed stuck in
	// previewFading, railPreview.entry retains the dismissed entry payload.
	entries.Set([]messagenav.Entry{{ID: "t1", Label: "Turn 1", Detail: "Preview one"}})
	h.Frame()
	h.Advance(500 * time.Millisecond)
	runtime.GC()
	if detailPtr.Value() != nil {
		t.Fatal("preview remained stuck in fading phase and retained dismissed entry after DisableAnimations close")
	}
	runtime.KeepAlive(h)
	runtime.KeepAlive(&state)
}

func TestStandaloneDirectoryPreeditEscapeDoesNotDismissOuterOverlay(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "a", Label: "First"},
		{ID: "b", Label: "中文文档"},
	}
	var state messagenav.State
	open := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Dialog(open, func(ui.Element) {
			messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
				Search:  true,
				Options: messagenav.Options{Label: prop.Str("Contents")},
			})
		})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if err := h.Click("Search conversation"); err != nil {
		t.Fatal(err)
	}
	// Deliver Escape directly while composition is active (matching platforms
	// that forward preedit Escape to the window surface).
	h.Compose("文", 1)
	h.KeyPress(0, ui.KeyEscape)
	h.KeyRelease(0, ui.KeyEscape)
	if !open.Peek() {
		t.Fatal("Escape during IME composition dismissed enclosing dialog")
	}

	// Commit composition, then ordinary Escape should still dismiss the dialog.
	h.Type("文")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("ordinary Escape after composition did not dismiss enclosing dialog")
	}
}

func TestRailPreviewExitFadesSmoothlyWithoutRestyle(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "Turn 1", Detail: "Preview body line one"},
		{ID: "t2", Label: "Turn 2", Detail: "Preview body line two"},
	}
	var state messagenav.State
	bgColor := s.Hex("#182230")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Background(bgColor)).Children(func() {
			messagenav.Rail(&state, entries, messagenav.Options{Height: 200, ActiveID: prop.Str("t1")})
		})
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))

	row := h.MustFind("Turn 2")
	h.MoveTo(row.Center())
	h.Advance(360 * time.Millisecond)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("preview did not open")
	}
	// Sample top interior padding of the card so the subtle exit pose shift stays inside.
	samplePt := func() (int, int) {
		return int(tip.Bounds.X + tip.Bounds.W/2), int(tip.Bounds.Y + 6)
	}
	sx, sy := samplePt()
	settledImg := h.Image()
	bgPx := settledImg.RGBAAt(470, 250)
	settledPx := settledImg.RGBAAt(sx, sy)
	pixelDiff := func(px color.RGBA) float64 {
		return math.Abs(float64(px.R)-float64(bgPx.R)) +
			math.Abs(float64(px.G)-float64(bgPx.G)) +
			math.Abs(float64(px.B)-float64(bgPx.B))
	}
	fullDiff := pixelDiff(settledPx)
	if fullDiff < 120 {
		t.Fatalf("settled preview pixel %v too close to background %v", settledPx, bgPx)
	}

	// Leave rail and advance past the 80ms grace period (Advance(68ms) + final 16ms Frame = 84ms)
	// so previewFading (110ms EaseIn) has just started (~4ms elapsed).
	h.MoveTo(ui.Point{X: 460, Y: 240})
	h.Advance(68 * time.Millisecond)

	// Measure restyles across 60fps fade frames, sampling mid-fade (~52ms) and near-end (~100ms)
	// so both an immediate vanish (skipping fade) and a stalled spring are caught.
	before := h.Stats()
	for range 3 {
		h.Frame() // +48ms -> ~52ms into 110ms EaseIn fade
	}
	midPx := h.Image().RGBAAt(sx, sy)
	midRatio := pixelDiff(midPx) / fullDiff
	if midRatio <= 0.25 || midRatio >= 0.92 {
		t.Fatalf("preview mid-fade opacity = %.0f%% (px=%v settled=%v bg=%v), want in (25%%, 92%%)", midRatio*100, midPx, settledPx, bgPx)
	}

	for range 3 {
		h.Frame() // +48ms -> ~100ms into 110ms EaseIn fade
	}
	after := h.Stats()
	if restyles := after.Restyled - before.Restyled; restyles > 1 {
		t.Fatalf("preview exit triggered %d restyles across fade frames, want <= 1", restyles)
	}

	nearEndPx := h.Image().RGBAAt(sx, sy)
	nearEndRatio := pixelDiff(nearEndPx) / fullDiff
	if nearEndRatio >= midRatio || nearEndRatio > 0.30 {
		t.Fatalf("preview near end of 110ms fade = %.0f%% (mid=%.0f%% px=%v settled=%v bg=%v), want < mid and <= 30%%", nearEndRatio*100, midRatio*100, nearEndPx, settledPx, bgPx)
	}

	// Finish fade (+32ms -> ~132ms > 110ms) and confirm clean unmount visually and in accessibility.
	for range 2 {
		h.Frame()
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview tooltip still present after exit completed")
	}
	if endRatio := pixelDiff(h.Image().RGBAAt(sx, sy)) / fullDiff; endRatio > 0.02 {
		t.Fatalf("preview pixels remained visible after exit completed: %.0f%%", endRatio*100)
	}
}

func TestNavigatorOverlayMotionFollowsReadingDirectionAndPlacement(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First prompt"},
		{ID: "t2", Round: 2, Label: "Second prompt"},
	}

	t.Run("rtl-beside-enters-from-anchor-on-right", func(t *testing.T) {
		var state messagenav.NavigatorState
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
			})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")
		h.SetDirection(ui.RightToLeft)
		h.Frame()

		if err := h.Click("Open turn directory"); err != nil {
			t.Fatal(err)
		}
		h.Advance(16 * time.Millisecond)
		early, ok := h.AccessByRole(ui.RolePopup, "Turns")
		if !ok {
			t.Fatal("missing RTL popup early")
		}
		h.Advance(400 * time.Millisecond)
		settled, ok := h.AccessByRole(ui.RolePopup, "Turns")
		if !ok {
			t.Fatal("missing RTL popup settled")
		}
		// Panel is on SideLeft of the right-edge anchor: entering from anchor means early X > settled X.
		earlyCenterX := early.Bounds.X + early.Bounds.W/2
		settledCenterX := settled.Bounds.X + settled.Bounds.W/2
		if earlyCenterX <= settledCenterX+0.5 {
			t.Fatalf("RTL popup entered from wrong horizontal side: earlyCenterX=%.2f settledCenterX=%.2f", earlyCenterX, settledCenterX)
		}
	})

	t.Run("narrow-align-start-enters-vertically", func(t *testing.T) {
		var state messagenav.NavigatorState
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{Label: prop.Str("Turns")},
				})
			})
		}, testkit.WithSize(360, 600), testkit.WithMode(theme.AppearanceLight))
		h.SetLocale("en")

		if err := h.Click("Open turn directory"); err != nil {
			t.Fatal(err)
		}
		h.Advance(16 * time.Millisecond)
		early, ok := h.AccessByRole(ui.RolePopup, "Turns")
		if !ok {
			t.Fatal("missing narrow popup early")
		}
		h.Advance(400 * time.Millisecond)
		settled, ok := h.AccessByRole(ui.RolePopup, "Turns")
		if !ok {
			t.Fatal("missing narrow popup settled")
		}
		dx := early.Bounds.X - settled.Bounds.X
		dy := early.Bounds.Y - settled.Bounds.Y
		if dy >= -1.5 || math.Abs(float64(dx)) > 1.5 {
			t.Fatalf("narrow bottom popup motion not vertical: early=%+v settled=%+v (dx=%.2f dy=%.2f)",
				early.Bounds, settled.Bounds, dx, dy)
		}
	})
}

func TestRailClearsStaleHoverWhenEmptied(t *testing.T) {
	entries := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "m1", Label: "Turn 1", Detail: "Stale preview target"},
	}, nil)
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{Height: 160}).Style(s.Height(160))
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

	row := h.MustFind("Turn 1")
	h.MoveTo(row.Center())
	h.Advance(200 * time.Millisecond)
	if !h.HasText("Stale preview target") {
		t.Fatal("initial hover preview did not open")
	}

	// Empty the rail while the pointer stays inside its container, then move
	// to an empty lower band of the rail container where no row will mount.
	entries.Set(nil)
	h.Frame()
	h.MoveTo(ui.Point{X: row.Center().X, Y: 100})
	h.Advance(200 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("preview survived empty rail")
	}

	// Repopulate with m1 at row 0, far above the pointer at Y=100.
	entries.Set([]messagenav.Entry{
		{ID: "m1", Label: "Turn 1", Detail: "Stale preview target"},
	})
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if h.HasText("Stale preview target") {
		t.Fatal("stale hovered ID reopened preview even though pointer is away from row 0")
	}
}

func TestNarrowDirectoryExcerptDoesNotFallBackToWindowWidth(t *testing.T) {
	longLabel := strings.Repeat("alpha ", 40) + "needle"
	entries := []messagenav.Entry{
		{ID: "c1", Round: 12345, Kind: messagenav.Chapter, Reverted: true, Label: longLabel},
	}
	var state messagenav.State
	state.SetQuery("needle")
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(120), s.Height(240)).Children(func() {
			messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
				Search:   true,
				Numbered: true,
				Options:  messagenav.Options{Label: prop.Str("Contents")},
			})
		})
	}, testkit.WithSize(1200, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	texts := h.Texts()
	idx := slices.Index(texts, "12345")
	if idx < 0 || idx+1 >= len(texts) {
		t.Fatalf("missing turn number in narrow directory: texts=%q", texts)
	}
	displayed := texts[idx+1]
	if !strings.Contains(displayed, "needle") || len(displayed) >= len(longLabel)/2 {
		t.Fatalf("narrow directory fell back to window width instead of excerpting match: displayed=%q texts=%q", displayed, texts)
	}
}

func TestNumberedDirectoryNumericSearchKeepsLabel(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t4", Round: 4, Label: "Architecture summary", Detail: "Fix 404 route and 14px spacing"},
	}
	for _, q := range []string{"4", "#4"} {
		t.Run(q, func(t *testing.T) {
			var state messagenav.State
			state.SetQuery(q)
			h := testkit.New(t, func() {
				messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
					Search:   true,
					Numbered: true,
					Options:  messagenav.Options{Label: prop.Str("Turns")},
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if !h.HasText("Architecture summary") {
				t.Fatalf("numeric round query %q replaced Label with Detail: %v", q, h.Texts())
			}
			if h.HasText("404") {
				t.Fatalf("numeric round query %q displayed Detail text: %v", q, h.Texts())
			}
		})
	}
}

func TestNavigatorPrefsSyncsWhenHostVetoesChange(t *testing.T) {
	var state messagenav.NavigatorState
	state.SetOpen(true)
	prefs := ui.NewSignal(messagenav.NavigatorPrefs{})
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn"},
		{ID: "r1", Round: 1, Label: "Reverted turn", Reverted: true},
	}
	vetoes := 0
	h := testkit.New(t, func() {
		messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
			Options: messagenav.Options{Label: prop.Str("Turns")},
			Prefs:   prefs,
			OnPrefsChange: func(messagenav.NavigatorPrefs) {
				vetoes++
				prefs.Set(messagenav.NavigatorPrefs{})
			},
		})
	}, testkit.WithSize(640, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if err := h.Click("Pin directory"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if pin := h.MustAccessNamed("Pin directory"); pin.Checked {
		t.Fatalf("vetoed Pin toggle stayed active: %+v", pin)
	}

	if err := h.Click("Include reverted history"); err != nil {
		t.Fatal(err)
	}
	h.Frame()
	if cb := h.MustAccessByRole(ui.RoleCheckBox, "Include reverted history"); cb.Checked {
		t.Fatalf("vetoed Include reverted checkbox stayed checked: %+v", cb)
	}
	if vetoes != 2 {
		t.Fatalf("expected 2 OnPrefsChange calls, got %d", vetoes)
	}
}

func TestNavigatorPreservesDirectoryScrollAcrossLayoutReflow(t *testing.T) {
	entries := make([]messagenav.Entry, 30)
	for i := range entries {
		entries[i] = messagenav.Entry{
			ID:     fmt.Sprintf("turn-%d", i+1),
			Round:  i + 1,
			Label:  fmt.Sprintf("Conversation turn %02d", i+1),
			Detail: fmt.Sprintf("Body %d", i+1),
		}
	}
	for _, trigger := range []string{"resize", "rtl"} {
		t.Run(trigger, func(t *testing.T) {
			var state messagenav.NavigatorState
			h := testkit.New(t, func() {
				ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
					messagenav.Navigator(&state, entries, messagenav.NavigatorOptions{
						Options:     messagenav.Options{Label: prop.Str("Turns"), ActiveID: prop.Str("turn-25")},
						PanelHeight: 320,
					})
				})
			}, testkit.WithSize(760, 540), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if err := h.Click("Open turn directory"); err != nil {
				t.Fatal(err)
			}
			popup := h.MustAccessByRole(ui.RolePopup, "Turns")
			var listBounds ui.Rect
			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleList && a.Name == "Turns" && a.Bounds.X >= popup.Bounds.X {
					listBounds = a.Bounds
					break
				}
			}
			// Scroll to the very top (y == 0) away from the active turn-25.
			for range 20 {
				h.Scroll(listBounds.Center(), 0, -100)
			}
			h.Frame()
			findPopupRow := func(name string) (ui.AccessInfo, bool) {
				pop, ok := h.AccessByRole(ui.RolePopup, "Turns")
				if !ok {
					return ui.AccessInfo{}, false
				}
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleButton && a.Name == name && a.Bounds.X >= pop.Bounds.X && a.Bounds.X < pop.Bounds.X+pop.Bounds.W {
						return a, true
					}
				}
				return ui.AccessInfo{}, false
			}
			beforeRow, ok := findPopupRow("Conversation turn 01")
			if !ok || beforeRow.Offscreen {
				t.Fatalf("turn 01 not visible after scrolling to top: ok=%v info=%+v", ok, beforeRow)
			}

			if trigger == "resize" {
				h.Resize(340, 540)
				h.Frame()
				h.Resize(760, 540)
			} else {
				h.SetDirection(ui.RightToLeft)
				h.Frame()
				h.SetDirection(ui.LeftToRight)
			}
			h.Frame()
			h.Frame()

			afterRow, ok := findPopupRow("Conversation turn 01")
			if !ok || afterRow.Offscreen {
				t.Fatalf("directory jumped away from top scroll position after %s reflow: ok=%v info=%+v", trigger, ok, afterRow)
			}
		})
	}
}

func TestRailActiveChangeScalesWithSelector(t *testing.T) {
	entries := railTurns(60)
	source := ui.NewSignalFunc(entries, nil)
	active := ui.NewSignal("0")
	activeReads := 0
	var state messagenav.State
	h := testkit.New(t, func() {
		messagenav.Rail(&state, source, messagenav.Options{
			Height: 720,
			ActiveID: func() string {
				activeReads++
				return active.Get()
			},
		})
	}, testkit.WithSize(240, 760), testkit.WithReduceMotion(true))

	if row := h.MustAccessByRole(ui.RoleButton, "Turn 0"); row.Current != ui.CurrentLocation {
		t.Fatalf("initial active row missing CurrentLocation: %+v", row)
	}
	activeReads = 0
	active.Set("1")
	h.Frame()
	if activeReads > 4 {
		t.Fatalf("ActiveID reader called %d times across 60 visible rows on one active change, want O(1)", activeReads)
	}
	if row := h.MustAccessByRole(ui.RoleButton, "Turn 0"); row.Current != ui.CurrentNone {
		t.Fatalf("previous active row kept CurrentLocation: %+v", row)
	}
	if row := h.MustAccessByRole(ui.RoleButton, "Turn 1"); row.Current != ui.CurrentLocation {
		t.Fatalf("new active row missing CurrentLocation: %+v", row)
	}

	activeReads = 0
	next := slices.Clone(entries)
	next[59].Detail = "Updated"
	source.Set(next)
	h.Frame()
	if activeReads > 2 {
		t.Fatalf("ActiveID reader called %d times on source update without active change", activeReads)
	}
}

func TestDirectoryListUsesScopedThemeFocusRing(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "a", Label: "First item"},
		{ID: "b", Label: "Second item"},
	}
	ringColor := s.RGB(220, 0, 220)
	scopedTok := *theme.Resolve(theme.AppearanceLight, false)
	scopedTok.Focus.Ring = ringColor
	scopedTok.Focus.Offset = 2
	scopedSig := ui.NewSignal(&scopedTok)
	var state messagenav.State
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			theme.WithTokens(scopedSig, func() {
				messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
					Options: messagenav.Options{Label: prop.Str("Contents")},
				})
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Keyboard Tab gives the list focus-visible.
	h.Key(0, ui.KeyTab)
	h.Frame()
	list := h.MustAccessByRole(ui.RoleList, "Contents")
	if !list.Focused {
		t.Fatalf("directory list did not receive keyboard focus: %+v", list)
	}
	// Check top border strip around the list for the scoped focus ring color.
	ringBand := ui.Rect{
		X: list.Bounds.X - 6,
		Y: list.Bounds.Y - 6,
		W: list.Bounds.W + 12,
		H: 10,
	}
	if !h.AreaHasColor(ringBand, ringColor, 18) {
		t.Fatalf("directory list focus ring ignored scoped theme Focus.Ring %v around %+v", ringColor, list.Bounds)
	}
}

func TestRailAsyncAvailableHeightFirstResolveStepsPreview(t *testing.T) {
	t.Run("resolves-height", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			entries := railTurns(12)
			var state messagenav.State
			h := testkit.New(t, func() {
				avail := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (float32, error) {
					select {
					case <-ctx.Done():
						return 0, ctx.Err()
					case <-release:
						return 48, nil
					}
				})
				messagenav.Rail(&state, entries, messagenav.Options{
					Height:          160,
					AvailableHeight: avail.Get,
				})
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			h.Frame()
			close(release)
			synctest.Wait()
			h.Frame()
			nav := h.MustAccessByRole(ui.RoleNavigation, "")
			if nav.Bounds.H != 48 {
				t.Fatalf("rail height after async AvailableHeight resolved = %g, want 48", nav.Bounds.H)
			}
		})
	})

	t.Run("first-resolve-steps-preview", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			release := make(chan struct{})
			entries := []messagenav.Entry{
				{ID: "t0", Label: "Turn 0", Detail: "First preview body"},
				{ID: "t1", Label: "Turn 1", Detail: "Second preview body"},
				{ID: "t2", Label: "Turn 2", Detail: "Third preview body"},
				{ID: "t3", Label: "Turn 3", Detail: "Fourth preview body"},
			}
			details := make(map[string]string, len(entries))
			for _, e := range entries {
				details[e.ID] = e.Detail
			}
			var state messagenav.State
			var navigated []string
			h := testkit.New(t, func() {
				avail := ui.NewAsync(nil, func(ctx context.Context, _ struct{}) (float32, error) {
					select {
					case <-ctx.Done():
						return 0, ctx.Err()
					case <-release:
						return 48, nil
					}
				})
				// Override outer width/height so root.Size().Height stays constant across
				// resolution and only the rail environment watcher can step the preview.
				messagenav.Rail(&state, entries, messagenav.Options{
					Height:          160,
					AvailableHeight: avail.Get,
					OnNavigate: func(id string) {
						navigated = append(navigated, id)
					},
				}).Style(s.Width(36), s.Height(160))
			}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
			h.Frame()

			// Focus rail list and inspect a visible row via keyboard while AvailableHeight is pending.
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyDown)
			h.Frame()
			if len(navigated) == 0 {
				t.Fatal("keyboard inspection did not select an entry before async AvailableHeight resolved")
			}
			selectedID := navigated[len(navigated)-1]
			wantDetail, ok := details[selectedID]
			if !ok {
				t.Fatalf("unexpected selected entry ID %q before resolve", selectedID)
			}
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
				t.Fatal("preview opened before async AvailableHeight resolved")
			}

			// Resolve AvailableHeight without any further user input; preview must step open.
			close(release)
			synctest.Wait()
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
				t.Fatalf("preview did not open after async AvailableHeight resolved; texts=%v", h.Texts())
			}
			if !h.HasText(wantDetail) {
				t.Fatalf("preview content after resolve did not match selected entry %q (want %q): texts=%v", selectedID, wantDetail, h.Texts())
			}
		})
	})
}

func TestEmptyIDInspectedCursorSurvivesSourceUpdate(t *testing.T) {
	entries := ui.NewSignalFunc([]messagenav.Entry{
		{ID: "", Label: "Root"},
		{ID: "n1", Label: "Next"},
	}, nil)
	var state messagenav.State
	var navigated []string
	h := testkit.New(t, func() {
		messagenav.Directory(&state, entries, messagenav.DirectoryOptions{
			Options: messagenav.Options{
				Height:   200,
				ActiveID: prop.Str("n1"),
				OnNavigate: func(id string) {
					navigated = append(navigated, id)
				},
			},
		})
	}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))

	// Focus the list (starts on active "n1" with no inspected target yet), hold a
	// pointer press so watchKeys targets row 0 ("") without immediately invoking
	// chooseCursor, then cancel the pointer release outside the row.
	h.Key(0, ui.KeyTab)
	pt := h.MustFind("Root").Center()
	h.Press(pt, 0)
	h.Key(0, ui.KeyUp)
	h.Release(ui.Point{X: 315, Y: 235})
	h.Frame()

	// Append a new entry; Inspect must preserve the inspected empty-ID cursor
	// rather than resetting Cursor back to ActiveID ("n1").
	entries.Set([]messagenav.Entry{
		{ID: "", Label: "Root"},
		{ID: "n1", Label: "Next"},
		{ID: "n2", Label: "Later"},
	})
	h.Frame()

	h.Key(0, ui.KeyEnter)
	h.Frame()

	if len(navigated) != 1 || navigated[0] != "" {
		t.Fatalf("navigated = %#v, want [\"\"]", navigated)
	}
}

func TestRailEmptyIDHoverEscapeAndClick(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "", Label: "Root", Detail: "Root preview detail"},
		{ID: "n1", Label: "Next", Detail: "Next preview detail"},
	}
	var state messagenav.State
	var navigated []string
	h := testkit.New(t, func() {
		messagenav.Rail(&state, entries, messagenav.Options{
			Height: 160,
			OnNavigate: func(id string) {
				navigated = append(navigated, id)
			},
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))

	rootPt := h.MustFind("Root").Center()
	nextPt := h.MustFind("Next").Center()

	// Hovering the empty-ID row opens its preview after the dwell delay.
	h.MoveTo(rootPt)
	h.Advance(260 * time.Millisecond)
	if !h.HasText("Root preview detail") {
		t.Fatalf("expected empty-ID preview detail, texts=%v", h.Texts())
	}

	// Clicking the empty-ID row navigates and keeps hover preview suppressed
	// while the pointer stays on the same row.
	h.ClickAt(rootPt)
	h.Advance(260 * time.Millisecond)
	if len(navigated) != 1 || navigated[0] != "" {
		t.Fatalf("navigated = %#v, want [\"\"]", navigated)
	}
	if h.HasText("Root preview detail") {
		t.Fatalf("empty-ID preview reopened while still hovered after click")
	}

	// Moving to another row clears dismissal and opens its preview.
	h.MoveTo(nextPt)
	h.Advance(260 * time.Millisecond)
	if !h.HasText("Next preview detail") {
		t.Fatalf("expected next row preview after moving off dismissed empty ID, texts=%v", h.Texts())
	}

	// Returning to empty ID reopens preview, and Escape suppresses it while hovered.
	h.MoveTo(rootPt)
	h.Advance(260 * time.Millisecond)
	if !h.HasText("Root preview detail") {
		t.Fatalf("expected empty-ID preview on re-hover, texts=%v", h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	h.Advance(260 * time.Millisecond)
	if h.HasText("Root preview detail") {
		t.Fatalf("Escape did not suppress empty-ID preview while still hovered")
	}
}

func BenchmarkRailPreviewExitFrames(b *testing.B) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "Turn 1", Detail: "Preview body one"},
		{ID: "t2", Label: "Turn 2", Detail: "Preview body two"},
	}
	var state messagenav.State
	h := testkit.New(b, func() {
		messagenav.Rail(&state, entries, messagenav.Options{Height: 160, ActiveID: prop.Str("t1")})
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))
	row := h.MustFind("Turn 2")

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		h.MoveTo(row.Center())
		h.Advance(260 * time.Millisecond)
		h.MoveTo(ui.Point{X: 460, Y: 240})
		h.Advance(84 * time.Millisecond)
		b.StartTimer()
		for range 12 {
			h.Advance(8 * time.Millisecond)
		}
		h.Advance(30 * time.Millisecond)
	}
}

func BenchmarkRailTallActiveAndEdit(b *testing.B) {
	for _, op := range []string{"active", "edit"} {
		b.Run(op, func(b *testing.B) {
			entries := railTurns(100)
			source := ui.NewSignalFunc(entries, nil)
			active := ui.NewSignal("0")
			var state messagenav.State
			h := testkit.New(b, func() {
				messagenav.Rail(&state, source, messagenav.Options{
					Height:   1200,
					ActiveID: active.Get,
				})
			}, testkit.WithSize(240, 1240), testkit.WithReduceMotion(true))

			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				switch op {
				case "active":
					active.Set(entries[i%2].ID)
					h.Frame()
				case "edit":
					entries[99].Detail = [2]string{"Edited", "Original"}[i%2]
					source.Set(entries)
					h.Frame()
				}
			}
		})
	}
}
