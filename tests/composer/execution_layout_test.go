package composer_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
)

func executionBounds(t *testing.T, tt *ui.Tester, role ui.Role, label string) ui.Rect {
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
				Providers: []composer.ExecutionProvider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}},
				Models:    []composer.ExecutionModel{{ID: "one", Label: "One", ProviderID: "a"}},
			}
			tt := newComposerTester(900, 680, false, func(c *ui.Context) {
				ui.Column(c).Width(tc.width).Scale(tc.scale, tc.scale).Children(func() {
					composer.ExecutionPanel(c, &state, opts, tc.width)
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
		Providers: []composer.ExecutionProvider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}},
		Models:    []composer.ExecutionModel{{ID: "one", Label: "One", ProviderID: "a"}},
	}
	host, width := float32(640), float32(640)
	tt := newComposerTester(800, 640, false, func(c *ui.Context) {
		ui.Column(c).Width(host).Children(func() {
			composer.ExecutionPanel(c, &state, opts, width)
		})
	})
	for _, dims := range [][2]float32{{640, 400}, {640, 640}, {400, 640}, {640, 640}} {
		host, width = dims[0], dims[1]
		tt.Frame()
		a := executionBounds(t, tt, ui.RoleButton, "First")
		b := executionBounds(t, tt, ui.RoleButton, "Second")
		if horizontal := b.X > a.X && a.Y == b.Y; horizontal != (min(host, width) == 400) || tt.FramePending() {
			t.Fatalf("host %v panel %v: providers at %v, %v, pending frame=%t", host, width, a, b, tt.FramePending())
		}
	}
}

func TestExecutionSelectedProviderVisibleAfterRailRemount(t *testing.T) {
	opts := composer.ExecutionOptions{
		Models: []composer.ExecutionModel{{ID: "model", Label: "Model"}}, ModelID: "model", ReduceMotion: true,
	}
	for i := range 18 {
		id := fmt.Sprintf("Provider %d", i)
		opts.Providers = append(opts.Providers, composer.ExecutionProvider{ID: id, Label: id})
	}
	opts.ProviderID = opts.Providers[len(opts.Providers)-1].ID
	opts.Models[0].ProviderID = opts.ProviderID
	for _, entry := range []string{"panel", "picker"} {
		t.Run(entry, func(t *testing.T) {
			var state composer.ExecutionState
			var panel ui.Rect
			width := float32(640)
			tt := newComposerTester(820, 680, false, func(c *ui.Context) {
				if entry == "panel" {
					panel = composer.ExecutionPanel(c, &state, opts, width).LayoutBounds()
				} else {
					composer.ExecutionPicker(c, &state, opts)
				}
			})
			if entry == "picker" {
				click(t, tt, "Model")
			}
			providerVisible := func() (ui.Rect, bool) {
				t.Helper()
				r := executionBounds(t, tt, ui.RoleButton, opts.ProviderID)
				frame := panel
				if entry == "picker" {
					frame = executionBounds(t, tt, ui.RolePopup, "")
				}
				return r, frame.Contains(r.X, r.Y) && frame.Contains(r.X+r.W-1, r.Y+r.H-1)
			}
			r, visible := providerVisible()
			if !visible {
				t.Fatalf("initial active provider outside the panel at %v", r)
			}
			if entry == "panel" {
				width = 400
				tt.Frame()
			} else {
				tt.Wheel(r.X+r.W/2, r.Y+r.H/2, 0, -1000)
				tt.Advance(time.Second)
				if after, visible := providerVisible(); visible {
					t.Fatalf("active provider still visible at %v after scrolling away from %v", after, r)
				}
				tt.ClickAt(2, 2)
				if state.Open {
					t.Fatal("outside press left popup open")
				}
				click(t, tt, "Model")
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
				opts := composer.ExecutionOptions{
					Providers: providers, Models: models, ModelID: models[0].ID,
					Permissions:  append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "review", Label: "Review"}),
					ReduceMotion: true,
				}
				tt := newComposerTester(width, 680, false, func(c *ui.Context) {
					if entry == "panel" {
						panel = composer.ExecutionPanel(c, &state, opts, 0).Bounds()
					} else {
						composer.ExecutionPicker(c, &state, opts)
					}
				})
				if entry == "picker" {
					click(t, tt, models[0].Label)
				}
				type geometry struct{ frame, list, provider, permission ui.Rect }
				checkOptions := func(want []string) {
					t.Helper()
					var got []string
					for _, node := range tt.AccessAll() {
						if node.Role == ui.RoleOption {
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
						frame: frame, list: executionBounds(t, tt, ui.RoleListBox, "Model"),
						provider:   executionBounds(t, tt, ui.RoleButton, providers[0].Label),
						permission: executionBounds(t, tt, ui.RoleRadio, "Read-only"),
					}
				}
				want := measure()
				if width == 720 {
					// The permission grid already leaves room for six complete rows.
					opts.Models = models[:6]
					tt.Frame()
					if compact := measure(); compact.frame != want.frame {
						t.Fatalf("long catalog enlarged the wide frame: %+v vs %+v", want.frame, compact.frame)
					}
					opts.Models = models
					tt.Frame()
				}
				for _, scope := range []string{"Six models", "Long catalog", "Four models", "Favorites"} {
					click(t, tt, scope)
					if got := measure(); got != want {
						t.Fatalf("%s: got %+v, want %+v", scope, got, want)
					}
					active, _ := tt.AccessByRole(ui.RoleButton, scope)
					if !active.Checked {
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
	opts := composer.ExecutionOptions{Models: models, ModelID: models[0].ID, Permissions: sampleExecutionPermissions()}
	tt := newComposerTester(720, 480, false, func(c *ui.Context) {
		composer.ExecutionPanel(c, &state, opts, 0)
	})
	first := executionBounds(t, tt, ui.RoleOption, models[0].Label)
	last := executionBounds(t, tt, ui.RoleOption, models[len(models)-1].Label)
	list := executionBounds(t, tt, ui.RoleListBox, "Model")
	if first.Y-list.Y != 6 || list.Y+list.H-last.Y-last.H != 6 {
		t.Fatalf("list %+v does not fit its first and last rows: %+v, %+v", list, first, last)
	}
	opts.Models = models[:1]
	tt.Frame()
	list = executionBounds(t, tt, ui.RoleListBox, "Model")
	click(t, tt, "Search models…")
	tt.Type("absent")
	empty := executionBounds(t, tt, ui.RoleText, "No matching models")
	if empty.Y < list.Y || empty.Y+empty.H > list.Y+list.H {
		t.Fatalf("empty message %+v outside single-row viewport %+v", empty, list)
	}
	tt.Wheel(list.X+list.W/2, list.Y+list.H/2, 0, 100)
	tt.Advance(time.Second)
	if got := executionBounds(t, tt, ui.RoleText, "No matching models"); got != empty {
		t.Fatalf("empty message scrolled from %+v to %+v", empty, got)
	}
	opts.Models = nil
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListBox, "Model"); ok {
		t.Fatal("permission-only panel has a model list")
	}
	executionBounds(t, tt, ui.RoleRadio, "Read-only")
}

func TestExecutionShortHostScrollsBetweenControls(t *testing.T) {
	for _, entry := range []string{"picker", "panel"} {
		t.Run(entry, func(t *testing.T) {
			var state composer.ExecutionState
			var frame ui.Rect
			var permissionID, modelID string
			models := sampleExecutionModels()
			opts := composer.ExecutionOptions{
				Models: models, ModelID: models[0].ID, Permissions: sampleExecutionPermissions(),
				OnPermissionChange: func(id string) { permissionID = id },
				OnModelChange:      func(id string) { modelID = id },
			}
			tt := newComposerTester(390, 260, false, func(c *ui.Context) {
				if entry == "panel" {
					frame = composer.ExecutionPanel(c, &state, opts, 340).Bounds()
				} else {
					composer.ExecutionPicker(c, &state, opts)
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
			clickVisible := func(role ui.Role, label string) {
				t.Helper()
				r := executionBounds(t, tt, role, label)
				if r.X < frame.X || r.Y < frame.Y || r.X+r.W > frame.X+frame.W || r.Y+r.H > frame.Y+frame.H {
					t.Fatalf("%q at %+v outside frame %+v", label, r, frame)
				}
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			}
			tt.Wheel(frame.X+16, frame.Y+8, 0, 600)
			tt.Advance(time.Second)
			clickVisible(ui.RoleRadio, "Full access")
			if permissionID != "full" {
				t.Fatalf("permission selection = %q, want full", permissionID)
			}
			tt.Wheel(frame.X+frame.W-16, frame.Y+frame.H-8, 0, -600)
			tt.Advance(time.Second)
			clickVisible(ui.RoleOption, models[1].Label)
			if modelID != models[1].ID {
				t.Fatalf("model selection = %q, want %q", modelID, models[1].ID)
			}
		})
	}
}
