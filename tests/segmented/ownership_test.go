package segmented_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSegmentedCurrentBindingCallbackAndOptionMetadata(t *testing.T) {
	type mode string
	models := []*ui.Signal[mode]{ui.NewSignal(mode("b")), ui.NewSignal(mode("missing"))}
	modelIdx := ui.NewSignal(0)
	generation := 1
	type receipt struct {
		generation int
		value      string
	}
	var receipts []receipt
	options := newOptionSignal([]segmented.SegmentOption{
		{ID: "a", Label: "Alpha", Description: "First choice", Icon: icons.List()},
		{ID: "b", Label: "Beta", Description: "Second choice", Icon: icons.LayoutGrid()},
		{ID: "c", Label: "Gamma", Disabled: true},
	})

	tt := testkit.New(t, func() {
		ui.DynamicOn(modelIdx.Get, func(idx int) {
			bound := models[idx]
			segmented.Segmented(bound, options, segmented.Options{
				Label:        "Mode",
				IconOnly:     true,
				ReduceMotion: true,
				OnChange: func(id string) {
					if id != string(bound.Peek()) {
						t.Errorf("callback value %q precedes binding %q", id, bound.Peek())
					}
					receipts = append(receipts, receipt{generation, id})
				},
			})
		})
	}, testkit.WithSize(520, 160))

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Beta") {
		t.Fatal("Tab did not enter the caller's selected ID")
	}
	// Update content, order, availability, and generation in place on the same mount.
	updated := slices.Clone(options.Peek())
	updated[1].Label = "Updated beta"
	updated[1].Description = "Current description"
	updated[1].Icon = icons.Columns3()
	updated[0], updated[1] = updated[1], updated[0]
	updated[2].Disabled = false
	generation++
	options.Set(updated)
	tt.Frame()

	info := tt.MustAccessByRole(ui.RoleRadio, "Updated beta")
	if !info.Focused || !info.Checked || !strings.Contains(info.Description, "Current description") || strings.Contains(info.Description, "Second choice") {
		t.Fatalf("stable ID lost current metadata or focus: %+v", info)
	}
	tt.MoveTo(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tt.Advance(time.Second)
	if !tt.HasText("Updated beta") || tt.HasText("Beta") {
		t.Fatal("icon-only tooltip retained an old label")
	}
	if !tt.HasText("Gamma") {
		t.Fatal("icon-only option without an icon lost its visible fallback")
	}
	tt.Key(0, ui.KeyRight)
	if models[0].Peek() != "a" || len(receipts) != 1 || receipts[0] != (receipt{2, "a"}) {
		t.Fatalf("selection used stale order/callback: models=[%q %q] receipts=%v", models[0].Peek(), models[1].Peek(), receipts)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if len(receipts) != 1 {
		t.Fatalf("current choice/rebuild emitted another callback: %v", receipts)
	}
	// Rebind to a different original host signal.
	generation = 3
	modelIdx.Set(1)
	tt.Frame()
	if models[1].Peek() != "missing" || len(receipts) != 1 {
		t.Fatal("rebinding selected a render-time default")
	}
	tt.MustClick("Gamma")
	if models[0].Peek() != "a" || models[1].Peek() != "c" || len(receipts) != 2 || receipts[1] != (receipt{3, "c"}) {
		t.Fatalf("selection used a stale binding/callback: models=[%q %q] receipts=%v", models[0].Peek(), models[1].Peek(), receipts)
	}
	// A removed ID, empty ID, disabled current ID, and empty option list remain
	// host-owned, and content-only changes never masquerade as input.
	trimmed := slices.Clone(options.Peek())[:2]
	trimmed[1].Disabled = true
	options.Set(trimmed)
	for _, id := range []mode{"c", "", "missing", "a"} {
		models[1].Set(id)
		tt.Frame()
		if models[1].Peek() != id || len(receipts) != 2 {
			t.Fatalf("render replaced host ID %q: model=%q receipts=%v", id, models[1].Peek(), receipts)
		}
	}
	options.Set(nil)
	tt.Frame()
	if models[1].Peek() != "a" || len(receipts) != 2 {
		t.Fatal("empty options changed caller state")
	}
}

func TestSegmentedMemoOptionsKeepPressAndFollowReorder(t *testing.T) {
	type mode string
	selected := ui.NewSignal(mode("a"))
	options := newOptionSignal([]segmented.SegmentOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	})
	var changes []string
	tt := testkit.New(t, func() {
		items := ui.NewMemoFunc(options.Get, nil)
		segmented.Segmented(selected, items, segmented.Options{
			Label:        "Mode",
			ReduceMotion: true,
			OnChange:     func(id string) { changes = append(changes, id) },
		})
	}, testkit.WithSize(400, 120))

	pt := segCenter(tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds)
	tt.Press(pt, 0)
	options.Set(slices.Clone(options.Peek()))
	tt.Frame()
	if selected.Peek() != "a" || len(changes) != 0 {
		t.Fatalf("selection before release: selected=%q changes=%v", selected.Peek(), changes)
	}
	tt.Release(pt)
	if selected.Peek() != "b" || !tt.Focused("Beta") || !slices.Equal(changes, []string{"b"}) {
		t.Fatalf("release after equal replacement: selected=%q focused=%t changes=%v", selected.Peek(), tt.Focused("Beta"), changes)
	}

	next := slices.Clone(options.Peek())
	slices.Reverse(next)
	options.Set(next)
	tt.Frame()
	x := func(label string) float32 { return tt.MustAccessByRole(ui.RoleRadio, label).Bounds.X }
	left, middle, right := x("Gamma"), x("Beta"), x("Alpha")
	if !(left < middle && middle < right) {
		t.Fatalf("reordered positions: Gamma=%g Beta=%g Alpha=%g", left, middle, right)
	}
	if selected.Peek() != "b" || !tt.Focused("Beta") || !slices.Equal(changes, []string{"b"}) {
		t.Fatalf("reorder disturbed selection: selected=%q focused=%t changes=%v", selected.Peek(), tt.Focused("Beta"), changes)
	}
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != "a" || !tt.Focused("Alpha") || !slices.Equal(changes, []string{"b", "a"}) {
		t.Fatalf("right after reorder: selected=%q focused=%t changes=%v", selected.Peek(), tt.Focused("Alpha"), changes)
	}
}

func TestSegmentedInheritedDisabledAndNativeDirections(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("vert=%t/dir=%v", vertical, direction), func(t *testing.T) {
				selected := ui.NewSignal("b")
				changes := 0
				disabled := ui.NewSignal(false)
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Gap(12)).Children(func() {
						ui.Button("Before")
						ui.Column().Disabled(disabled).Children(func() {
							segmented.Segmented(selected, []segmented.SegmentOption{
								{ID: "a", Label: "Alpha"},
								{ID: "b", Label: "Beta"},
								{ID: "c", Label: "Blocked", Disabled: true},
								{ID: "d", Label: "Delta"},
							}, segmented.Options{
								Label:        "Mode",
								Vertical:     vertical,
								ReduceMotion: true,
								OnChange:     func(string) { changes++ },
							})
						})
						ui.Button("After")
					})
				}, testkit.WithSize(520, 400))

				tt.SetDirection(direction)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Beta") {
					t.Fatal("Tab did not enter selected choice")
				}
				key, want := ui.KeyRight, "d"
				if vertical {
					key = ui.KeyDown
				} else if direction == ui.RightToLeft {
					want = "a"
				}
				tt.Key(0, key)
				if selected.Peek() != want || changes != 1 {
					t.Fatalf("native directional selection=%q changes=%d, want %q/1", selected.Peek(), changes, want)
				}
				tt.Key(0, ui.KeyHome)
				if selected.Peek() != "a" || !tt.Focused("Alpha") {
					t.Fatal("Home did not choose first enabled ID")
				}
				tt.Key(0, ui.KeyEnd)
				if selected.Peek() != "d" || !tt.Focused("Delta") {
					t.Fatal("End did not choose last enabled ID")
				}
				before := changes
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeySpace)
				if changes != before {
					t.Fatal("already-current keyboard choice emitted a callback")
				}
				disabled.Set(true)
				tt.Frame()
				info := tt.MustAccessByRole(ui.RoleRadio, "Delta")
				if !info.Disabled || !info.Checked {
					t.Fatalf("inherited disabled lost native semantics: %+v", info)
				}
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeySpace)
				tt.Click("Alpha")
				if selected.Peek() != "d" || changes != before {
					t.Fatal("inherited disabled group accepted input")
				}
				disabled.Set(false)
				tt.Frame()
				tt.MustClick("Delta")
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("After") {
					t.Fatal("radio group added more than one Tab stop")
				}
				tt.Key(ui.Shift, ui.KeyTab)
				if !tt.Focused("Delta") {
					t.Fatal("reverse Tab did not restore the current choice")
				}
			})
		}
	}
}

func TestSegmentedReleaseUsesCurrentAvailabilityAndBinding(t *testing.T) {
	type mode string
	for _, scenario := range []struct {
		name     string
		disabled bool
		reorder  bool
	}{
		{name: "option disabled", disabled: true},
		{name: "reordered", reorder: true},
		{name: "reordered and disabled", disabled: true, reorder: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			selected := ui.NewSignal(mode("a"))
			var changes []string
			options := newOptionSignal([]segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
				{ID: "c", Label: "Gamma"},
			})
			tt := testkit.New(t, func() {
				segmented.Segmented(selected, options, segmented.Options{
					Label:        "Mode",
					ReduceMotion: true,
					OnChange: func(id string) {
						if mode(id) != selected.Peek() {
							t.Fatalf("callback value %q precedes binding %q", id, selected.Peek())
						}
						changes = append(changes, id)
					},
				})
			}, testkit.WithSize(510, 150))

			b := radioMotionBounds(t, tt, "Beta")
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			tt.Press(pt, 0)
			next := slices.Clone(options.Peek())
			next[1].Disabled = scenario.disabled
			if scenario.reorder {
				next[1], next[2] = next[2], next[1]
			}
			options.Set(next)
			tt.Release(pt)
			beta := tt.MustAccessByRole(ui.RoleRadio, "Beta")
			if beta.Disabled != scenario.disabled || beta.Checked != !scenario.disabled {
				t.Errorf("Beta semantics after release: %+v", beta)
			}
			if scenario.disabled {
				if selected.Peek() != "a" || len(changes) != 0 {
					t.Fatalf("unavailable release wrote to host: selected=%q changes=%v", selected.Peek(), changes)
				}
				reenabled := slices.Clone(options.Peek())
				for i := range reenabled {
					reenabled[i].Disabled = false
				}
				options.Set(reenabled)
				tt.Frame()
				tt.MustClick("Beta")
			}
			if selected.Peek() != "b" || len(changes) != 1 || changes[0] != "b" || !tt.Focused("Beta") {
				t.Fatalf("enabled input lost its ID, binding or focus: selected=%q changes=%v", selected.Peek(), changes)
			}
		})
	}
}

func TestQueuedReleaseAfterGroupDisabled(t *testing.T) {
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		segmented.Segmented(selected, []segmented.SegmentOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, segmented.Options{
			DisabledFunc: disabled.Get,
			OnChange:     func(string) { changes++ },
		})
	}, testkit.WithSize(500, 200))

	b := tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected.Peek(), changes)
	}
}

func TestQueuedReleaseAfterAncestorDisabled(t *testing.T) {
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	changes := 0
	tt := testkit.New(t, func() {
		ui.Column().Disabled(disabled).Children(func() {
			segmented.Segmented(selected, []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
			}, segmented.Options{
				OnChange: func(string) { changes++ },
			})
		})
	}, testkit.WithSize(500, 200))

	b := tt.MustAccessByRole(ui.RoleRadio, "Beta").Bounds
	pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(pt, 0)
	disabled.Set(true)
	tt.Release(pt)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected.Peek(), changes)
	}
}

func TestSegmentedReadOnlyNilConstantClosuresAndCallerOwnership(t *testing.T) {
	var typedNilSig *ui.Signal[string]
	var typedNilMemo *ui.Memo[string]
	source := ui.NewSignal("b")
	readOnly := ui.NewMemo(func() string { return source.Get() })
	callerDisabled := ui.NewSignal(true)
	writable := ui.NewSignal("a")
	callerClicks := 0

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
			// Nil and typed-nil selected signals must never panic and must render disabled.
			segmented.Segmented[string](nil, []segmented.SegmentOption{{ID: "a", Label: "NilA"}}, segmented.Options{Label: "NilGroup"})
			segmented.Segmented(typedNilSig, []segmented.SegmentOption{{ID: "a", Label: "TypedNilSig"}}, segmented.Options{Label: "TypedNilSigGroup"})
			segmented.Segmented(typedNilMemo, []segmented.SegmentOption{{ID: "a", Label: "TypedNilMemo"}}, segmented.Options{Label: "TypedNilMemoGroup"})

			// Read-only Memo must reflect value reactively and render disabled without accepting clicks.
			segmented.Segmented(readOnly, []segmented.SegmentOption{
				{ID: "a", Label: "ReadOnlyA"},
				{ID: "b", Label: "ReadOnlyB"},
			}, segmented.Options{
				Label:            "ReadOnlyGroup",
				DisabledFunc:     func() bool { return false }, // constant closure; read-only still wins
				LabelFunc:        func() string { return "ReadOnlyGroup" },
				SizeFunc:         func() theme.ControlSize { return theme.ControlMedium },
				BlockFunc:        func() bool { return false },
				VerticalFunc:     func() bool { return false },
				RoundFunc:        func() bool { return false },
				IconOnlyFunc:     func() bool { return false },
				ReduceMotionFunc: func() bool { return true },
				OnChange:         func(string) { t.Error("read-only segmented emitted OnChange") },
			})

			// Caller-owned Disabled on returned group must not be overwritten by Segmented.
			segmented.Segmented(writable, []segmented.SegmentOption{
				{ID: "a", Label: "OwnedA"},
				{ID: "b", Label: "OwnedB"},
			}, segmented.Options{
				Label:        "CallerOwned",
				ReduceMotion: true,
				OnChange:     func(string) { callerClicks++ },
			}).Disabled(callerDisabled)
		})
	}, testkit.WithSize(600, 480))

	if n := tt.MustAccessByRole(ui.RoleRadio, "NilA"); !n.Disabled {
		t.Fatalf("nil selected should be disabled: %+v", n)
	}
	if n := tt.MustAccessByRole(ui.RoleRadio, "TypedNilSig"); !n.Disabled {
		t.Fatalf("typed-nil signal should be disabled: %+v", n)
	}
	if n := tt.MustAccessByRole(ui.RoleRadio, "TypedNilMemo"); !n.Disabled {
		t.Fatalf("typed-nil memo should be disabled: %+v", n)
	}
	roB := tt.MustAccessByRole(ui.RoleRadio, "ReadOnlyB")
	if !roB.Checked || !roB.Disabled {
		t.Fatalf("read-only memo radio should be checked and disabled: %+v", roB)
	}
	tt.Click("ReadOnlyA")
	if source.Peek() != "b" {
		t.Fatal("read-only segmented mutated source")
	}
	source.Set("a")
	tt.Frame()
	if roA := tt.MustAccessByRole(ui.RoleRadio, "ReadOnlyA"); !roA.Checked || !roA.Disabled {
		t.Fatalf("read-only memo failed to track update: %+v", roA)
	}

	// Caller-owned Disabled(true) stays honored until caller flips it false.
	if owned := tt.MustAccessByRole(ui.RoleRadio, "OwnedB"); !owned.Disabled {
		t.Fatalf("caller Disabled(true) was overwritten: %+v", owned)
	}
	tt.Click("OwnedB")
	if writable.Peek() != "a" || callerClicks != 0 {
		t.Fatalf("caller-disabled segmented accepted click: %q/%d", writable.Peek(), callerClicks)
	}
	callerDisabled.Set(false)
	tt.Frame()
	tt.MustClick("OwnedB")
	if writable.Peek() != "b" || callerClicks != 1 {
		t.Fatalf("re-enabled caller-owned segmented failed: %q/%d", writable.Peek(), callerClicks)
	}
}
