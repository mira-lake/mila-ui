package modelpicker_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestModelPanelLayoutUnderScaledParent(t *testing.T) {
	for _, tc := range []struct {
		name         string
		width, scale float32
		verticalRail bool
	}{{"wide", 640, 0.7, true}, {"narrow", 400, 1.4, false}} {
		t.Run(tc.name, func(t *testing.T) {
			var state modelpicker.State
			opts := modelpicker.Options{
				Providers: testkit.Fixed([]modelpicker.Provider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}),
				Models:    testkit.Fixed([]modelpicker.Model{{ID: "one", Label: "One", ProviderID: "a"}}),
			}
			tt := testkit.NewToolbar(t, 900, 680, false, func() {
				ui.Column().Style(s.Width(tc.width)).Style(s.Pose(s.Transform{ScaleX: tc.scale, ScaleY: tc.scale})).Children(func() {
					modelpicker.Panel(&state, opts, tc.width)
				})
			})
			tt.Frame()
			a := testkit.Bounds(t, tt, ui.RoleButton, "First")
			b := testkit.Bounds(t, tt, ui.RoleButton, "Second")
			vertical := b.Y > a.Y && a.X == b.X
			horizontal := b.X > a.X && a.Y == b.Y
			if tc.verticalRail && !vertical || !tc.verticalRail && !horizontal {
				t.Fatalf("panel width %v at scale %v: provider positions %v, %v", tc.width, tc.scale, a, b)
			}
		})
	}
}

func TestModelPanelSettlesAfterWidthChange(t *testing.T) {
	var state modelpicker.State
	opts := modelpicker.Options{
		Providers: testkit.Fixed([]modelpicker.Provider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}),
		Models:    testkit.Fixed([]modelpicker.Model{{ID: "one", Label: "One", ProviderID: "a"}}),
	}
	host, width := float32(640), float32(640)
	dimsSig := ui.NewSignal([2]float32{host, width})
	tt := testkit.NewToolbar(t, 800, 640, false, func() {
		ui.Column().Style(s.Width(func() float32 { return dimsSig.Get()[0] })).Children(func() {
			ui.DynamicOn(func() float32 { return dimsSig.Get()[1] }, func(w float32) { modelpicker.Panel(&state, opts, w) })
		})
	})
	for _, dims := range [][2]float32{{640, 400}, {640, 640}, {400, 640}, {640, 640}} {
		host, width = dims[0], dims[1]
		dimsSig.Set(dims)
		tt.SettleFrames(2)
		a := testkit.Bounds(t, tt, ui.RoleButton, "First")
		b := testkit.Bounds(t, tt, ui.RoleButton, "Second")
		if horizontal := b.X > a.X && a.Y == b.Y; horizontal != (min(host, width) == 400) || (tt.FrameRequested() || tt.Animating()) {
			t.Fatalf("host %v panel %v: providers at %v, %v, pending frame=%t", host, width, a, b, (tt.FrameRequested() || tt.Animating()))
		}
	}
}

func TestExecutionSelectedProviderVisibleAfterRailRemount(t *testing.T) {
	var providers []modelpicker.Provider
	for i := range 18 {
		id := fmt.Sprintf("Provider %d", i)
		providers = append(providers, modelpicker.Provider{ID: id, Label: id})
	}
	targetProvider := providers[len(providers)-1].ID
	opts := modelpicker.Options{
		Providers:  testkit.Fixed(providers),
		ProviderID: prop.Str(targetProvider),
		Models:     testkit.Fixed([]modelpicker.Model{{ID: "model", Label: "Model", ProviderID: targetProvider}}),
		ModelID:    prop.Str("model"),
	}
	for _, entry := range []string{"panel", "picker"} {
		t.Run(entry, func(t *testing.T) {
			var state modelpicker.State
			var panel ui.Rect
			width := ui.NewSignal(float32(640))
			tt := testkit.NewToolbar(t, 820, 680, false, func() {
				testkit.WithReducedMotion(func() {
					if entry == "panel" {
						ui.DynamicOn(width.Get, func(w float32) {
							e := modelpicker.Panel(&state, opts, w)
							ui.Watch(e.Size().Get, func(_, _ ui.Size) { panel = e.LayoutBounds() })
						})
					} else {
						modelpicker.Picker(&state, opts)
					}
				})
			})
			if entry == "picker" {
				tt.MustClick("Model")
				tt.Frame()
			}
			providerVisible := func() (ui.Rect, bool) {
				t.Helper()
				n, ok := tt.AccessByRole(ui.RoleButton, targetProvider)
				r := n.Bounds
				if !ok || r.W <= 0 || r.H <= 0 {
					return r, false
				}
				frame := panel
				if entry == "picker" {
					frame = testkit.Bounds(t, tt, ui.RolePopup, "")
				}
				return r, frame.Contains(ui.Point{X: r.X, Y: r.Y}) && frame.Contains(ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H - 1})
			}
			r, visible := providerVisible()
			if !visible {
				t.Fatalf("initial active provider outside the panel at %v", r)
			}
			if entry == "panel" {
				width.Set(400)
				tt.SettleFrames(2)
			} else {
				tt.Wheel(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, -1000, false, 0)
				tt.Advance(time.Second)
				if after, visible := providerVisible(); visible {
					t.Fatalf("active provider still visible at %v after scrolling away from %v", after, r)
				}
				tt.ClickOutside(testkit.Bounds(t, tt, ui.RolePopup, ""))
				if state.Open {
					t.Fatal("outside press left popup open")
				}
				tt.MustClick("Model")
				tt.Frame()
			}
			if r, visible := providerVisible(); !visible {
				t.Fatalf("remounted active provider outside the panel at %v", r)
			}
		})
	}
}

func TestExecutionGeometryAcrossCatalogScopes(t *testing.T) {
	providers := []modelpicker.Provider{
		{ID: "four", Label: "Four models"}, {ID: "six", Label: "Six models"}, {ID: "long", Label: "Long catalog"},
	}
	var models []modelpicker.Model
	scopes := make(map[string][]string)
	for i, count := range []int{4, 6, 16} {
		for row := range count {
			name := fmt.Sprintf("%s-%02d", providers[i].ID, row)
			models = append(models, modelpicker.Model{ID: name, Label: name, ProviderID: providers[i].ID, Favorite: row == 0})
			scopes[providers[i].Label] = append(scopes[providers[i].Label], name)
			if row == 0 {
				scopes["Favorites"] = append(scopes["Favorites"], name)
			}
		}
	}
	for _, width := range []int{400, 720} {
		for _, entry := range []string{"picker", "panel"} {
			t.Run(fmt.Sprintf("%s/%d", entry, width), func(t *testing.T) {
				var state modelpicker.State
				var panel ui.Rect
				curModels := models
				rev := ui.NewSignal(0)
				opts := modelpicker.Options{
					Providers:   testkit.Fixed(providers),
					Models:      func() []modelpicker.Model { rev.Get(); return curModels },
					ModelID:     prop.Str(models[0].ID),
					Permissions: testkit.Fixed(append(sampleExecutionPermissions(), modelpicker.Permission{ID: "review", Label: "Review"})),
				}
				tt := testkit.NewToolbar(t, width, 680, false, func() {
					testkit.WithReducedMotion(func() {
						if entry == "panel" {
							e := modelpicker.Panel(&state, opts, 0)
							ui.Watch(e.Size().Get, func(_, _ ui.Size) { panel = e.Bounds() })
						} else {
							modelpicker.Picker(&state, opts)
						}
					})
				})
				if entry == "picker" {
					tt.MustClick(models[0].Label)
				}
				type geometry struct{ frame, list, provider, permission ui.Rect }
				checkOptions := func(want []string) {
					t.Helper()
					var got []string
					for _, node := range tt.AccessAll() {
						if node.Role == ui.RoleListItem {
							got = append(got, node.Name)
						}
					}
					if !slices.Equal(got, want) {
						t.Fatalf("model options = %v, want %v", got, want)
					}
				}
				measure := func() geometry {
					tt.Frame()
					frame := panel
					if entry == "picker" {
						frame = testkit.Bounds(t, tt, ui.RolePopup, "")
					}
					return geometry{
						frame: frame, list: testkit.Bounds(t, tt, ui.RoleList, "Model"),
						provider:   testkit.Bounds(t, tt, ui.RoleButton, providers[0].Label),
						permission: testkit.Bounds(t, tt, ui.RoleRadio, "Read-only"),
					}
				}
				want := measure()
				if width == 720 {
					// The permission grid already leaves room for six complete rows.
					curModels = models[:6]
					rev.Set(rev.Peek() + 1)
					tt.Frame()
					if compact := measure(); compact.frame != want.frame {
						t.Fatalf("long catalog enlarged the wide frame: %+v vs %+v", want.frame, compact.frame)
					}
					curModels = models
					rev.Set(rev.Peek() + 1)
					tt.Frame()
				}
				for _, scope := range []string{"Six models", "Long catalog", "Four models", "Favorites"} {
					tt.MustClick(scope)
					if got := measure(); got != want {
						t.Fatalf("%s: got %+v, want %+v", scope, got, want)
					}
					active, _ := tt.AccessByRole(ui.RoleButton, scope)
					if !active.Selected {
						t.Fatalf("%s did not become the active scope", scope)
					}
					checkOptions(scopes[scope])
				}
				tt.MustClick("Search models…")
				tt.Type("03")
				checkOptions([]string{"four-03", "six-03", "long-03"})
				if got := measure(); got != want {
					t.Fatalf("global search: got %+v, want %+v", got, want)
				}
				tt.Type("absent")
				checkOptions(nil)
				if got := measure(); got != want || !tt.HasText("No matching models") {
					t.Fatalf("empty search: got %+v, want %+v with empty message", got, want)
				}
			})
		}
	}
}

func TestExecutionSmallCatalogFitsRows(t *testing.T) {
	var state modelpicker.State
	models := sampleExecutionModels()
	curModels := models
	rev := ui.NewSignal(0)
	tt := testkit.NewToolbar(t, 720, 480, false, func() {
		modelpicker.Panel(&state, modelpicker.Options{
			Models:      func() []modelpicker.Model { rev.Get(); return curModels },
			ModelID:     prop.Str(models[0].ID),
			Permissions: testkit.Fixed(sampleExecutionPermissions()),
		}, 0)
	})
	first := testkit.Bounds(t, tt, ui.RoleListItem, models[0].Label)
	last := testkit.Bounds(t, tt, ui.RoleListItem, models[len(models)-1].Label)
	list := testkit.Bounds(t, tt, ui.RoleList, "Model")
	if first.Y-list.Y != 6 || list.Y+list.H-last.Y-last.H != 6 {
		t.Fatalf("list %+v does not fit its first and last rows: %+v, %+v", list, first, last)
	}
	curModels = models[:1]
	rev.Set(rev.Peek() + 1)
	tt.SettleFrames(2)
	list = testkit.Bounds(t, tt, ui.RoleList, "Model")
	tt.MustClick("Search models…")
	tt.Type("absent")
	empty := testkit.Bounds(t, tt, ui.RoleText, "No matching models")
	if empty.Y < list.Y || empty.Y+empty.H > list.Y+list.H {
		t.Fatalf("empty message %+v outside single-row viewport %+v", empty, list)
	}
	tt.Wheel(ui.Point{X: list.X + list.W/2, Y: list.Y + list.H/2}, 0, 100, false, 0)
	tt.Advance(time.Second)
	if got := testkit.Bounds(t, tt, ui.RoleText, "No matching models"); got != empty {
		t.Fatalf("empty message scrolled from %+v to %+v", empty, got)
	}
	curModels = nil
	rev.Set(rev.Peek() + 1)
	tt.SettleFrames(2)
	if _, ok := tt.AccessByRole(ui.RoleList, "Model"); ok {
		t.Fatal("permission-only panel has a model list")
	}
	testkit.Bounds(t, tt, ui.RoleRadio, "Read-only")
}

func executionProviderOptions(active *ui.Signal[string]) modelpicker.Options {
	models := []modelpicker.Model{{ID: "one", Label: "Model One", ProviderID: "ready"}}
	return modelpicker.Options{
		Providers:        testkit.Fixed([]modelpicker.Provider{{ID: "ready", Label: "Ready"}, {ID: "empty", Label: "Empty"}}),
		ProviderID:       active.Get,
		OnProviderChange: active.Set,
		Models: func() []modelpicker.Model {
			if active.Get() == "empty" {
				return nil
			}
			return models
		},
		ModelID: prop.Str("one"),
	}
}

func TestExecutionProviderOnlyTrigger(t *testing.T) {
	for _, entry := range []string{"picker", "toolbar"} {
		t.Run(entry, func(t *testing.T) {
			var picker modelpicker.State
			state := composer.NewState()
			t.Cleanup(state.Close)
			opts := executionProviderOptions(ui.NewSignal("empty"))
			providers := ui.NewSignalFunc(opts.Providers(), nil)
			opts.Providers = providers.Get
			tt := testkit.NewToolbar(t, 720, 640, false, func() {
				testkit.WithReducedMotion(func() {
					if entry == "toolbar" {
						composer.Composer(state, composer.Options{Toolbar: composer.ToolbarOptions{Execution: opts}})
					} else {
						modelpicker.Picker(&picker, opts)
					}
				})
			})
			const trigger = "Session execution settings"
			tt.MustClick(trigger)
			tt.MustClick("Ready")
			testkit.Bounds(t, tt, ui.RoleListItem, "Model One")
			tt.MustClick("Empty")
			testkit.Bounds(t, tt, ui.RoleButton, "Ready")
			providers.Set(nil)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, trigger); ok {
				t.Fatal("trigger remained visible without providers, models or permissions")
			}
			if _, ok := tt.AccessByRole(ui.RolePopup, ""); ok {
				t.Fatal("empty picker remained open")
			}
		})
	}
}

func TestExecutionProviderArrowsAcrossEmptyCatalog(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, width := range []int{720, 400} {
			t.Run(fmt.Sprintf("%s/%d", entry, width), func(t *testing.T) {
				var state modelpicker.State
				opts := executionProviderOptions(ui.NewSignal("ready"))
				var panel ui.Element
				tt := testkit.NewToolbar(t, width, 640, false, func() {
					testkit.WithReducedMotion(func() {
						if entry == "picker" {
							modelpicker.Picker(&state, opts)
						} else {
							panel = modelpicker.Panel(&state, opts, 0)
						}
					})
				})
				if entry == "picker" {
					tt.MustClick("Model One")
				}
				next, prev := ui.KeyDown, ui.KeyUp
				if width == 400 {
					next, prev = ui.KeyRight, ui.KeyLeft
				}
				tt.MustFocus("Ready")
				tt.Key(0, next)
				tt.SettleFrames(2)
				empty := tt.MustAccessByRole(ui.RoleButton, "Empty")
				if !empty.Selected || !empty.Focused {
					t.Errorf("empty provider selected=%t focused=%t", empty.Selected, empty.Focused)
				}
				if width == 400 {
					frame := panel.Bounds()
					if entry == "picker" {
						frame = testkit.Bounds(t, tt, ui.RolePopup, "")
					}
					// A lone horizontal rail has equal space above and below its buttons.
					if frame.Center().Y != empty.Bounds.Center().Y {
						t.Errorf("extra space under provider %v in %v", empty.Bounds, frame)
					}
				}
				tt.Key(0, prev)
				tt.SettleFrames(2)
				ready := tt.MustAccessByRole(ui.RoleButton, "Ready")
				if !ready.Selected || !ready.Focused {
					t.Errorf("restored provider selected=%t focused=%t", ready.Selected, ready.Focused)
				}
				testkit.Bounds(t, tt, ui.RoleListItem, "Model One")
			})
		}
	}
}

func TestExecutionProviderSwitchThroughEmptyCatalog(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, width := range []int{720, 400} {
			t.Run(fmt.Sprintf("%s/%d", entry, width), func(t *testing.T) {
				var state modelpicker.State
				active := ui.NewSignal("ready")
				opts := executionProviderOptions(active)
				opts.Permissions = testkit.Fixed(append(sampleExecutionPermissions(), modelpicker.Permission{ID: "review", Label: "Review"}))
				var panel ui.Element
				tt := testkit.NewToolbar(t, width, 680, false, func() {
					testkit.WithReducedMotion(func() {
						if entry == "picker" {
							modelpicker.Picker(&state, opts)
						} else {
							panel = modelpicker.Panel(&state, opts, 0)
						}
					})
				})
				if entry == "picker" {
					tt.MustClick("Model One")
				}
				tt.MustClick("Empty")
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleList, "Model"); ok || active.Peek() != "empty" {
					t.Fatal("switch did not remove the model list")
				}
				ready := testkit.Bounds(t, tt, ui.RoleButton, "Ready")
				empty := testkit.Bounds(t, tt, ui.RoleButton, "Empty")
				first := testkit.Bounds(t, tt, ui.RoleRadio, "Read-only")
				last := testkit.Bounds(t, tt, ui.RoleRadio, "Review")
				frame := panel.Bounds()
				if entry == "picker" {
					frame = testkit.Bounds(t, tt, ui.RolePopup, "")
				}
				for _, r := range []ui.Rect{ready, empty, first, last} {
					if r.X < frame.X || r.Y < frame.Y || r.X+r.W > frame.X+frame.W || r.Y+r.H > frame.Y+frame.H {
						t.Fatalf("control %v clipped by %v", r, frame)
					}
				}
				if width == 720 {
					if ready.X != empty.X || ready.Y+ready.H > empty.Y || empty.X+empty.W > first.X {
						t.Fatalf("expected a vertical rail beside permissions: %v %v %v", ready, empty, first)
					}
				} else if ready.Y != empty.Y || ready.X+ready.W > empty.X || empty.Y+empty.H > first.Y {
					t.Fatalf("expected a horizontal rail above permissions: %v %v %v", ready, empty, first)
				}

				tt.MustClick("Ready")
				tt.Frame()
				ready = testkit.Bounds(t, tt, ui.RoleButton, "Ready")
				model := testkit.Bounds(t, tt, ui.RoleListItem, "Model One")
				first = testkit.Bounds(t, tt, ui.RoleRadio, "Read-only")
				if width == 720 && (ready.X+ready.W > model.X || model.X+model.W > first.X) {
					t.Fatalf("three columns did not return: %v %v %v", ready, model, first)
				}
			})
		}
	}
}

func TestExecutionShortHostScrollsBetweenControls(t *testing.T) {
	for _, entry := range []string{"picker", "panel"} {
		t.Run(entry, func(t *testing.T) {
			var state modelpicker.State
			var frame ui.Rect
			var permissionID, modelID string
			models := sampleExecutionModels()
			opts := modelpicker.Options{
				Models: testkit.Fixed(models), ModelID: prop.Str(models[0].ID), Permissions: testkit.Fixed(sampleExecutionPermissions()),
				OnPermissionChange: func(id string) { permissionID = id },
				OnModelChange:      func(id string) { modelID = id },
			}
			tt := testkit.NewToolbar(t, 390, 260, false, func() {
				if entry == "panel" {
					e := modelpicker.Panel(&state, opts, 340)
					ui.Watch(e.Size().Get, func(_, _ ui.Size) { frame = e.Bounds() })
				} else {
					modelpicker.Picker(&state, opts)
				}
			})
			if entry == "picker" {
				tt.MustClick(models[0].Label)
				if !state.Open {
					t.Fatal("picker did not open")
				}
				frame = testkit.Bounds(t, tt, ui.RolePopup, "")
			}
			if frame.H <= 0 || frame.Y < 0 || frame.Y+frame.H > 260 {
				t.Fatalf("frame outside short window: %+v", frame)
			}
			clickVisible := func(role ui.AccessRole, label string) {
				t.Helper()
				r := testkit.Bounds(t, tt, role, label)
				if r.X < frame.X || r.Y < frame.Y || r.X+r.W > frame.X+frame.W || r.Y+r.H > frame.Y+frame.H {
					t.Fatalf("%q at %+v outside frame %+v", label, r, frame)
				}
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			}
			tt.Wheel(ui.Point{X: frame.X + 16, Y: frame.Y + 8}, 0, 600, false, 0)
			tt.Advance(time.Second)
			clickVisible(ui.RoleRadio, "Full access")
			if permissionID != "full" {
				t.Fatalf("permission selection = %q, want full", permissionID)
			}
			tt.Wheel(ui.Point{X: frame.X + frame.W - 16, Y: frame.Y + frame.H - 8}, 0, -600, false, 0)
			tt.Advance(time.Second)
			clickVisible(ui.RoleListItem, models[1].Label)
			if modelID != models[1].ID {
				t.Fatalf("model selection = %q, want %q", modelID, models[1].ID)
			}
		})
	}
}

func TestPickerLiveCompactTrigger(t *testing.T) {
	var state modelpicker.State
	compact := ui.NewSignal(false)
	var models []modelpicker.Model
	opts := modelpicker.Options{
		Models:         func() []modelpicker.Model { return models },
		ModelID:        prop.Str("row-5.4"),
		Effort:         prop.Str("high"),
		CompactTrigger: compact.Get,
	}
	if opts.HasChoices() {
		t.Fatal("empty catalog reported choices")
	}
	models = sampleExecutionModels()
	if !opts.HasChoices() {
		t.Fatal("populated catalog reported no choices")
	}
	h := testkit.NewToolbar(t, 760, 540, false, func() { modelpicker.Picker(&state, opts) })
	width := func() float32 {
		h.Frame()
		return testkit.Bounds(t, h, ui.RoleButton, "Row-5.4 · High").W
	}
	wide := width()
	compact.Set(true)
	if narrow := width(); narrow >= wide {
		t.Fatalf("compact trigger width %v, want less than %v", narrow, wide)
	}
	compact.Set(false)
	if restored := width(); restored != wide {
		t.Fatalf("restored trigger width %v, want %v", restored, wide)
	}
}
