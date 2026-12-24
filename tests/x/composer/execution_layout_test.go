package composer_test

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
)

func executionBounds(t *testing.T, tt *testkit.Harness, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	node, ok := tt.AccessByRole(role, label)
	if !ok || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
		t.Fatalf("missing role %v %q with positive bounds: %+v", role, label, node)
	}
	return node.Bounds
}

func TestExecutionPanelLayoutUnderScaledParent(t *testing.T) {
	for _, tc := range []struct {
		name         string
		width, scale float32
		verticalRail bool
	}{{"wide", 640, 0.7, true}, {"narrow", 400, 1.4, false}} {
		t.Run(tc.name, func(t *testing.T) {
			var state composer.ExecutionState
			opts := composer.ExecutionOptions{
				Providers: providersVal([]composer.ExecutionProvider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}),
				Models:    modelsVal([]composer.ExecutionModel{{ID: "one", Label: "One", ProviderID: "a"}}),
			}
			tt := newComposerTester(t, 900, 680, false, func() {
				ui.Column().Style(s.Width(tc.width)).Style(s.Pose(s.Transform{ScaleX: tc.scale, ScaleY: tc.scale})).Children(func() {
					composer.ExecutionPanel(&state, opts, tc.width)
				})
			})
			tt.Frame()
			a := executionBounds(t, tt, ui.RoleButton, "First")
			b := executionBounds(t, tt, ui.RoleButton, "Second")
			vertical := b.Y > a.Y && a.X == b.X
			horizontal := b.X > a.X && a.Y == b.Y
			if tc.verticalRail && !vertical || !tc.verticalRail && !horizontal {
				t.Fatalf("panel width %v at scale %v: provider positions %v, %v", tc.width, tc.scale, a, b)
			}
		})
	}
}

func TestExecutionPanelSettlesAfterWidthChange(t *testing.T) {
	var state composer.ExecutionState
	opts := composer.ExecutionOptions{
		Providers: providersVal([]composer.ExecutionProvider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}),
		Models:    modelsVal([]composer.ExecutionModel{{ID: "one", Label: "One", ProviderID: "a"}}),
	}
	host, width := float32(640), float32(640)
	dimsSig := ui.NewSignal([2]float32{host, width})
	tt := newComposerTester(t, 800, 640, false, func() {
		ui.Column().Style(s.Width(func() float32 { return dimsSig.Get()[0] })).Children(func() {
			ui.DynamicOn(func() float32 { return dimsSig.Get()[1] }, func(w float32) { composer.ExecutionPanel(&state, opts, w) })
		})
	})
	for _, dims := range [][2]float32{{640, 400}, {640, 640}, {400, 640}, {640, 640}} {
		host, width = dims[0], dims[1]
		dimsSig.Set(dims)
		tt.SettleFrames(2)
		a := executionBounds(t, tt, ui.RoleButton, "First")
		b := executionBounds(t, tt, ui.RoleButton, "Second")
		if horizontal := b.X > a.X && a.Y == b.Y; horizontal != (min(host, width) == 400) || (tt.FrameRequested() || tt.Animating()) {
			t.Fatalf("host %v panel %v: providers at %v, %v, pending frame=%t", host, width, a, b, (tt.FrameRequested() || tt.Animating()))
		}
	}
}

func TestExecutionSelectedProviderVisibleAfterRailRemount(t *testing.T) {
	var providers []composer.ExecutionProvider
	for i := range 18 {
		id := fmt.Sprintf("Provider %d", i)
		providers = append(providers, composer.ExecutionProvider{ID: id, Label: id})
	}
	targetProvider := providers[len(providers)-1].ID
	opts := composer.ExecutionOptions{
		Providers:  providersVal(providers),
		ProviderID: prop.Str(targetProvider),
		Models:     modelsVal([]composer.ExecutionModel{{ID: "model", Label: "Model", ProviderID: targetProvider}}),
		ModelID:    prop.Str("model"),
	}
	for _, entry := range []string{"panel", "picker"} {
		t.Run(entry, func(t *testing.T) {
			var state composer.ExecutionState
			var panel ui.Rect
			width := ui.NewSignal(float32(640))
			tt := newComposerTester(t, 820, 680, false, func() {
				withReducedMotion(func() {
					if entry == "panel" {
						ui.DynamicOn(width.Get, func(w float32) {
							e := composer.ExecutionPanel(&state, opts, w)
							ui.Watch(e.Size().Get, func(_, _ ui.Size) { panel = e.LayoutBounds() })
						})
					} else {
						composer.ExecutionPicker(&state, opts)
					}
				})
			})
			if entry == "picker" {
				click(t, tt, "Model")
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
					frame = executionBounds(t, tt, ui.RolePopup, "")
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
				tt.ClickOutside(executionBounds(t, tt, ui.RolePopup, ""))
				if state.Open {
					t.Fatal("outside press left popup open")
				}
				click(t, tt, "Model")
				tt.Frame()
			}
			if r, visible := providerVisible(); !visible {
				t.Fatalf("remounted active provider outside the panel at %v", r)
			}
		})
	}
}

func TestExecutionGeometryAcrossCatalogScopes(t *testing.T) {
	providers := []composer.ExecutionProvider{
		{ID: "four", Label: "Four models"}, {ID: "six", Label: "Six models"}, {ID: "long", Label: "Long catalog"},
	}
	var models []composer.ExecutionModel
	scopes := make(map[string][]string)
	for i, count := range []int{4, 6, 16} {
		for row := range count {
			name := fmt.Sprintf("%s-%02d", providers[i].ID, row)
			models = append(models, composer.ExecutionModel{ID: name, Label: name, ProviderID: providers[i].ID, Favorite: row == 0})
			scopes[providers[i].Label] = append(scopes[providers[i].Label], name)
			if row == 0 {
				scopes["Favorites"] = append(scopes["Favorites"], name)
			}
		}
	}
	for _, width := range []int{400, 720} {
		for _, entry := range []string{"picker", "panel"} {
			t.Run(fmt.Sprintf("%s/%d", entry, width), func(t *testing.T) {
				var state composer.ExecutionState
				var panel ui.Rect
				curModels := models
				rev := ui.NewSignal(0)
				opts := composer.ExecutionOptions{
					Providers:   providersVal(providers),
					Models:      func() []composer.ExecutionModel { rev.Get(); return curModels },
					ModelID:     prop.Str(models[0].ID),
					Permissions: permsVal(append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "review", Label: "Review"})),
				}
				tt := newComposerTester(t, width, 680, false, func() {
					withReducedMotion(func() {
						if entry == "panel" {
							e := composer.ExecutionPanel(&state, opts, 0)
							ui.Watch(e.Size().Get, func(_, _ ui.Size) { panel = e.Bounds() })
						} else {
							composer.ExecutionPicker(&state, opts)
						}
					})
				})
				if entry == "picker" {
					click(t, tt, models[0].Label)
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
						frame = executionBounds(t, tt, ui.RolePopup, "")
					}
					return geometry{
						frame: frame, list: executionBounds(t, tt, ui.RoleList, "Model"),
						provider:   executionBounds(t, tt, ui.RoleButton, providers[0].Label),
						permission: executionBounds(t, tt, ui.RoleRadio, "Read-only"),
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
					click(t, tt, scope)
					if got := measure(); got != want {
						t.Fatalf("%s: got %+v, want %+v", scope, got, want)
					}
					active, _ := tt.AccessByRole(ui.RoleButton, scope)
					if !active.Selected {
						t.Fatalf("%s did not become the active scope", scope)
					}
					checkOptions(scopes[scope])
				}
				click(t, tt, "Search models…")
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
	var state composer.ExecutionState
	models := sampleExecutionModels()
	curModels := models
	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 720, 480, false, func() {
		composer.ExecutionPanel(&state, composer.ExecutionOptions{
			Models:      func() []composer.ExecutionModel { rev.Get(); return curModels },
			ModelID:     prop.Str(models[0].ID),
			Permissions: permsVal(sampleExecutionPermissions()),
		}, 0)
	})
	first := executionBounds(t, tt, ui.RoleListItem, models[0].Label)
	last := executionBounds(t, tt, ui.RoleListItem, models[len(models)-1].Label)
	list := executionBounds(t, tt, ui.RoleList, "Model")
	if first.Y-list.Y != 6 || list.Y+list.H-last.Y-last.H != 6 {
		t.Fatalf("list %+v does not fit its first and last rows: %+v, %+v", list, first, last)
	}
	curModels = models[:1]
	rev.Set(rev.Peek() + 1)
	tt.SettleFrames(2)
	list = executionBounds(t, tt, ui.RoleList, "Model")
	click(t, tt, "Search models…")
	tt.Type("absent")
	empty := executionBounds(t, tt, ui.RoleText, "No matching models")
	if empty.Y < list.Y || empty.Y+empty.H > list.Y+list.H {
		t.Fatalf("empty message %+v outside single-row viewport %+v", empty, list)
	}
	tt.Wheel(ui.Point{X: list.X + list.W/2, Y: list.Y + list.H/2}, 0, 100, false, 0)
	tt.Advance(time.Second)
	if got := executionBounds(t, tt, ui.RoleText, "No matching models"); got != empty {
		t.Fatalf("empty message scrolled from %+v to %+v", empty, got)
	}
	curModels = nil
	rev.Set(rev.Peek() + 1)
	tt.SettleFrames(2)
	if _, ok := tt.AccessByRole(ui.RoleList, "Model"); ok {
		t.Fatal("permission-only panel has a model list")
	}
	executionBounds(t, tt, ui.RoleRadio, "Read-only")
}

func executionProviderOptions(active *ui.Signal[string]) composer.ExecutionOptions {
	models := []composer.ExecutionModel{{ID: "one", Label: "Model One", ProviderID: "ready"}}
	return composer.ExecutionOptions{
		Providers:        providersVal([]composer.ExecutionProvider{{ID: "ready", Label: "Ready"}, {ID: "empty", Label: "Empty"}}),
		ProviderID:       active.Get,
		OnProviderChange: active.Set,
		Models: func() []composer.ExecutionModel {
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
			var picker composer.ExecutionState
			state := composer.NewState()
			t.Cleanup(state.Close)
			opts := executionProviderOptions(ui.NewSignal("empty"))
			providers := ui.NewSignalFunc(opts.Providers(), nil)
			opts.Providers = providers.Get
			tt := newComposerTester(t, 720, 640, false, func() {
				withReducedMotion(func() {
					if entry == "toolbar" {
						composer.Composer(state, composer.Options{Toolbar: composer.ToolbarOptions{Execution: opts}})
					} else {
						composer.ExecutionPicker(&picker, opts)
					}
				})
			})
			const trigger = "Session execution settings"
			click(t, tt, trigger)
			click(t, tt, "Ready")
			executionBounds(t, tt, ui.RoleListItem, "Model One")
			click(t, tt, "Empty")
			executionBounds(t, tt, ui.RoleButton, "Ready")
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
				var state composer.ExecutionState
				opts := executionProviderOptions(ui.NewSignal("ready"))
				var panel ui.Element
				tt := newComposerTester(t, width, 640, false, func() {
					withReducedMotion(func() {
						if entry == "picker" {
							composer.ExecutionPicker(&state, opts)
						} else {
							panel = composer.ExecutionPanel(&state, opts, 0)
						}
					})
				})
				if entry == "picker" {
					click(t, tt, "Model One")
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
						frame = executionBounds(t, tt, ui.RolePopup, "")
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
				executionBounds(t, tt, ui.RoleListItem, "Model One")
			})
		}
	}
}

func TestExecutionProviderSwitchThroughEmptyCatalog(t *testing.T) {
	for _, entry := range []string{"panel", "picker"} {
		for _, width := range []int{720, 400} {
			t.Run(fmt.Sprintf("%s/%d", entry, width), func(t *testing.T) {
				var state composer.ExecutionState
				active := ui.NewSignal("ready")
				opts := executionProviderOptions(active)
				opts.Permissions = permsVal(append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "review", Label: "Review"}))
				var panel ui.Element
				tt := newComposerTester(t, width, 680, false, func() {
					withReducedMotion(func() {
						if entry == "picker" {
							composer.ExecutionPicker(&state, opts)
						} else {
							panel = composer.ExecutionPanel(&state, opts, 0)
						}
					})
				})
				if entry == "picker" {
					click(t, tt, "Model One")
				}
				click(t, tt, "Empty")
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleList, "Model"); ok || active.Peek() != "empty" {
					t.Fatal("switch did not remove the model list")
				}
				ready := executionBounds(t, tt, ui.RoleButton, "Ready")
				empty := executionBounds(t, tt, ui.RoleButton, "Empty")
				first := executionBounds(t, tt, ui.RoleRadio, "Read-only")
				last := executionBounds(t, tt, ui.RoleRadio, "Review")
				frame := panel.Bounds()
				if entry == "picker" {
					frame = executionBounds(t, tt, ui.RolePopup, "")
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

				click(t, tt, "Ready")
				tt.Frame()
				ready = executionBounds(t, tt, ui.RoleButton, "Ready")
				model := executionBounds(t, tt, ui.RoleListItem, "Model One")
				first = executionBounds(t, tt, ui.RoleRadio, "Read-only")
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
			var state composer.ExecutionState
			var frame ui.Rect
			var permissionID, modelID string
			models := sampleExecutionModels()
			opts := composer.ExecutionOptions{
				Models: modelsVal(models), ModelID: prop.Str(models[0].ID), Permissions: permsVal(sampleExecutionPermissions()),
				OnPermissionChange: func(id string) { permissionID = id },
				OnModelChange:      func(id string) { modelID = id },
			}
			tt := newComposerTester(t, 390, 260, false, func() {
				if entry == "panel" {
					e := composer.ExecutionPanel(&state, opts, 340)
					ui.Watch(e.Size().Get, func(_, _ ui.Size) { frame = e.Bounds() })
				} else {
					composer.ExecutionPicker(&state, opts)
				}
			})
			if entry == "picker" {
				click(t, tt, models[0].Label)
				if !state.Open {
					t.Fatal("picker did not open")
				}
				frame = executionBounds(t, tt, ui.RolePopup, "")
			}
			if frame.H <= 0 || frame.Y < 0 || frame.Y+frame.H > 260 {
				t.Fatalf("frame outside short window: %+v", frame)
			}
			clickVisible := func(role ui.AccessRole, label string) {
				t.Helper()
				r := executionBounds(t, tt, role, label)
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
