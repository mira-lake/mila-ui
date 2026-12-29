package filter_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestClickMenuReanchorKeepsNavigatedChoice(t *testing.T) {
	var st filter.State
	fs := []filter.Field{{
		ID: "f", Label: "Status", Kind: filter.Choice,
		Operators: []filter.Operator{{ID: "eq"}},
		Options:   []filter.Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
	}}
	width := ui.NewSignal[float32](600)
	v := ui.NewSignalFunc([]filter.Condition{{
		ID: "c", Field: "f", Operator: "eq", Values: []string{"a"},
	}}, nil)
	calls := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(width)).Children(func() {
			filter.Editor(&st, v, fs, filter.Options{
				OnChange: func(next []filter.Condition) {
					calls++
					v.Set(next)
				},
			})
		})
	}, testkit.WithSize(900, 550), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	h.MustFocus("Add filter")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnd)

	width.Set(320)
	h.SettleFrames(3)
	if !st.Open() || calls != 0 {
		t.Fatal("resize changed menu or emitted")
	}

	h.Key(0, ui.KeyEnter)
	got := v.Peek()
	if calls != 1 || len(got) != 1 || got[0].ID != "c" ||
		len(got[0].Values) != 1 || got[0].Values[0] != "b" {
		t.Fatalf("calls=%d got=%+v, want b", calls, got)
	}
}

func TestFilterRefreshInOnChangeRestoresAddFocus(t *testing.T) {
	for _, style := range []filter.MenuStyle{
		filter.ClickMenu,
		filter.CascadingMenu,
	} {
		var st filter.State
		var ctx *ui.Context
		fs := []filter.Field{{
			ID: "f", Label: "Status", Kind: filter.Choice,
			Operators: []filter.Operator{{ID: "eq"}},
			Options:   []filter.Option{{ID: "a", Label: "Alpha"}},
		}}
		var src *ui.AsyncSource[[]filter.Field]
		v := ui.NewSignalFunc([]filter.Condition(nil), nil)
		calls := 0

		h := testkit.New(t, func() {
			ctx = ui.Current()
			data, writer := ui.NewAsyncSource[[]filter.Field]()
			src = writer
			src.Resolve(fs)

			filter.Editor(&st, v, data, filter.Options{
				MenuStyle: style,
				OnChange: func(next []filter.Condition) {
					calls++
					v.Set(next)
					src.SetPending()
				},
			})
		}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.MustFocus("Add filter")
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)

		if st.Open() || calls != 1 || len(v.Peek()) != 1 {
			t.Fatalf("style=%d calls=%d open=%t values=%v",
				style, calls, st.Open(), v.Peek())
		}

		src.Resolve(fs)
		h.SettleFrames(3)

		root, overlay := ctx.Root().FocusWithin(), ctx.FocusInOverlay()
		a, ok := h.AccessNamed("Add filter")
		if !ok || a.Disabled {
			t.Fatal("Add unavailable after refresh")
		}

		h.Key(0, ui.KeyDown)
		if !a.Focused || !st.Open() || calls != 1 {
			t.Errorf(
				"style=%d focused=%t open=%t calls=%d root=%t overlay=%t",
				style, a.Focused, st.Open(), calls, root, overlay,
			)
		}
	}

	t.Run("respects-host-focus", func(t *testing.T) {
		var st filter.State
		var outside ui.Element
		fs := []filter.Field{{
			ID: "f", Label: "Status", Kind: filter.Choice,
			Operators: []filter.Operator{{ID: "eq"}},
			Options:   []filter.Option{{ID: "a", Label: "Alpha"}},
		}}
		var src *ui.AsyncSource[[]filter.Field]
		v := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			data, writer := ui.NewAsyncSource[[]filter.Field]()
			src = writer
			src.Resolve(fs)
			ui.Column().Children(func() {
				filter.Editor(&st, v, data, filter.Options{
					OnChange: func(next []filter.Condition) {
						v.Set(next)
						outside.Focus()
						src.SetPending()
					},
				})
				outside = ui.Button("Outside")
			})
		}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.MustFocus("Add filter")
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyEnter)
		src.Resolve(fs)
		h.SettleFrames(3)
		if !h.Focused("Outside") {
			t.Fatal("refresh stole host-assigned focus")
		}
	})
}

func TestUnavailableChoiceUsesCustomInvalidPrefix(t *testing.T) {
	var st filter.State
	fs := []filter.Field{{
		ID: "f", Label: "Status", Kind: filter.Choice,
		Operators: []filter.Operator{{ID: "eq"}},
		Options:   []filter.Option{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
	}}
	data := ui.NewSignalFunc(fs, nil)
	v := []filter.Condition{{
		ID: "c", Field: "f", Operator: "eq", Values: []string{"a"},
	}}
	prefix := ui.NewSignal("Check filter")

	h := testkit.New(t, func() {
		filter.Editor(&st, v, data, filter.Options{
			Labels: filter.Labels{Invalid: prefix.Get},
			OnChange: func([]filter.Condition) {
				t.Fatal("unexpected change")
			},
		})
	}, testkit.WithSize(900, 450), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	fs[0].Options = []filter.Option{{ID: "b", Label: "Beta"}}
	data.Set(fs)
	h.Frame()

	prefix.Set("Review selection")
	h.Frame()

	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleButton &&
			strings.HasPrefix(a.Name, "Remove Status:") {
			if !strings.Contains(a.Description, prefix.Peek()) {
				t.Errorf("missing host prefix in %q", a.Description)
			}
			// Hover the chip text just left of the remove button to verify the Tooltip too.
			h.MoveTo(ui.Point{X: a.Bounds.X - 16, Y: a.Bounds.Y + a.Bounds.H/2})
			h.Advance(time.Second)
			if !h.HasText(prefix.Peek()) {
				t.Errorf("missing host prefix %q in tooltip", prefix.Peek())
			}
			return
		}
	}
	t.Fatal("missing remove button")
}

func TestFilterPendingFieldsDoesNotStealMovedFocus(t *testing.T) {
	for _, target := range []string{"clear-all", "remove-chip", "outside-then-blur", "overlay", "overlay-then-close"} {
		t.Run(target, func(t *testing.T) {
			var st filter.State
			var outside, overlayBtn ui.Element
			overlayOpen := ui.NewSignal(false)
			fs := []filter.Field{{
				ID: "f", Label: "Status", Kind: filter.Choice,
				Operators: []filter.Operator{{ID: "eq"}},
				Options:   []filter.Option{{ID: "a", Label: "Alpha"}},
			}}
			var src *ui.AsyncSource[[]filter.Field]
			v := ui.NewSignalFunc([]filter.Condition{{
				ID: "c", Field: "f", Operator: "eq", Values: []string{"a"},
			}}, nil)

			h := testkit.New(t, func() {
				data, writer := ui.NewAsyncSource[[]filter.Field]()
				src = writer
				src.Resolve(fs)
				ui.Column().Children(func() {
					filter.Editor(&st, v, data, filter.Options{
						OnChange: func(next []filter.Condition) { v.Set(next) },
					})
					outside = ui.Button("Outside")
					ui.Show(overlayOpen, func() {
						ui.Overlay(func() {
							overlayBtn = ui.Button("Overlay action")
						})
					})
				})
			}, testkit.WithSize(960, 540), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustFocus("Add filter")
			src.SetPending()
			h.Frame()

			switch target {
			case "clear-all":
				h.MustFocus("Clear all")
			case "remove-chip":
				var rem string
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove Status:") {
						rem = a.Name
						break
					}
				}
				if rem == "" {
					t.Fatal("missing remove button")
				}
				h.MustFocus(rem)
			case "outside-then-blur":
				outside.Focus()
				h.Frame()
				outside.IgnoreInput(true)
				outside.IgnoreInput(false)
				h.Frame()
			case "overlay":
				overlayOpen.Set(true)
				h.Frame()
				overlayBtn.Focus()
				h.Frame()
			case "overlay-then-close":
				overlayOpen.Set(true)
				h.Frame()
				overlayBtn.Focus()
				h.Frame()
				overlayOpen.Set(false)
				h.Frame()
			}

			src.Resolve(fs)
			h.SettleFrames(3)

			switch target {
			case "clear-all":
				if !h.Focused("Clear all") {
					t.Fatal("fields resolve stole focus from Clear all")
				}
			case "remove-chip":
				if h.Focused("Add filter") {
					t.Fatal("fields resolve stole focus from Remove button")
				}
			case "outside-then-blur", "overlay-then-close":
				if h.Focused("Add filter") {
					t.Fatalf("fields resolve restored focus after %s", target)
				}
			case "overlay":
				if !h.Focused("Overlay action") {
					t.Fatal("fields resolve stole focus from overlay")
				}
			}
		})
	}
}

func TestClickMenuOffscreenReplacementRevealsOnKey(t *testing.T) {
	for _, mode := range []string{"enter", "down", "up"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			opts := make([]filter.Option, 24)
			for i := range opts {
				opts[i] = filter.Option{
					ID:    fmt.Sprint(i),
					Label: fmt.Sprintf("Choice %d", i),
				}
			}
			fs := []filter.Field{{
				ID: "f", Label: "Status", Kind: filter.Choice,
				Operators: []filter.Operator{{ID: "eq"}},
				Options:   opts,
			}}
			fieldsSig := ui.NewSignalFunc(fs, nil)
			v := ui.NewSignalFunc([]filter.Condition(nil), nil)
			calls := 0

			h := testkit.New(t, func() {
				filter.Editor(&st, v, fieldsSig, filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange: func(next []filter.Condition) {
						calls++
						v.Set(next)
					},
				})
			}, testkit.WithSize(960, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.MustFocus("Add filter")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			h.Key(0, ui.KeyDown)
			h.SettleFrames(2)

			c1 := h.MustAccessByRole(ui.RoleMenuItemRadio, "Choice 1")
			pt := ui.Point{X: c1.Bounds.X + c1.Bounds.W/2, Y: c1.Bounds.Y + c1.Bounds.H/2}
			h.Scroll(pt, 0, 1200)
			h.Frame()
			if r, ok := h.AccessByRole(ui.RoleMenuItemRadio, "Choice 0"); ok && !r.Offscreen {
				t.Fatal("expected Choice 0 offscreen")
			}

			nextOpts := append([]filter.Option(nil), opts...)
			nextOpts[1].Disabled = true
			nextFields := []filter.Field{{
				ID: "f", Label: "Status", Kind: filter.Choice,
				Operators: []filter.Operator{{ID: "eq"}},
				Options:   nextOpts,
			}}
			fieldsSig.Set(nextFields)
			h.Frame()

			switch mode {
			case "enter":
				h.Key(0, ui.KeyEnter)
				h.Frame()
				if calls != 0 {
					t.Fatalf("first Enter submitted offscreen replacement: calls=%d", calls)
				}
				r, ok := h.AccessByRole(ui.RoleMenuItemRadio, "Choice 0")
				if !ok || r.Offscreen {
					t.Fatalf("first Enter did not reveal Choice 0: present=%v offscreen=%v", ok, r.Offscreen)
				}
				h.Key(0, ui.KeyEnter)
				if calls != 1 || len(v.Peek()) != 1 || v.Peek()[0].Values[0] != "0" {
					t.Fatalf("second Enter did not commit Choice 0: calls=%d got=%+v", calls, v.Peek())
				}
			case "down":
				h.Key(0, ui.KeyDown)
				h.Frame()
				r, ok := h.AccessByRole(ui.RoleMenuItemRadio, "Choice 0")
				if !ok || r.Offscreen {
					t.Fatalf("first Down did not reveal Choice 0: present=%v offscreen=%v", ok, r.Offscreen)
				}
				h.Key(0, ui.KeyEnter)
				if calls != 1 || len(v.Peek()) != 1 || v.Peek()[0].Values[0] != "0" {
					t.Fatalf("first Down skipped Choice 0: calls=%d got=%+v", calls, v.Peek())
				}
			case "up":
				h.Key(0, ui.KeyUp)
				h.Frame()
				r, ok := h.AccessByRole(ui.RoleMenuItemRadio, "Choice 0")
				if !ok || r.Offscreen {
					t.Fatalf("first Up did not reveal Choice 0: present=%v offscreen=%v", ok, r.Offscreen)
				}
				h.Key(0, ui.KeyEnter)
				if calls != 1 || len(v.Peek()) != 1 || v.Peek()[0].Values[0] != "0" {
					t.Fatalf("first Up skipped Choice 0: calls=%d got=%+v", calls, v.Peek())
				}
			}
		})
	}
}
