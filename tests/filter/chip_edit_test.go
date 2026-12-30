package filter_test

import (
	"bytes"
	"image/color"
	"reflect"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func editConditions() []filter.Condition {
	return []filter.Condition{
		{ID: "a", Field: "status", Operator: "in", Values: []string{"running"}},
		{ID: "b", Field: "unread", Operator: "neq", Values: []string{"true"}},
	}
}

func TestChipEditSwitchAndCommit(t *testing.T) {
	for _, tc := range []struct {
		name    string
		style   filter.MenuStyle
		add     ui.AccessRole
		reduced bool
	}{
		{"click", filter.ClickMenu, ui.RoleButton, false}, {"cascade", filter.CascadingMenu, ui.RoleMenuButton, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			values := ui.NewSignalFunc(editConditions(), nil)
			fs := fields()
			fs[1].Icon = icons.CircleDot()
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&st, values, fs, filter.Options{MenuStyle: tc.style, OnChange: func(next []filter.Condition) { changes++; values.Set(next) }})
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(tc.reduced))
			h.SetLocale("en")
			h.Advance(time.Second)
			const first = "Run status · Running"
			const second = "Unread · is not Yes"
			body := access(t, h.Tester, ui.RoleButton, first)
			if !strings.Contains(body.Description, "Change") {
				t.Errorf("edit description = %q", body.Description)
			}
			h.ClickAt(ui.Point{X: body.Bounds.X + 12, Y: body.Bounds.Y + body.Bounds.H/2})
			h.Advance(time.Second)
			if !st.Open() || !access(t, h.Tester, ui.RoleMenuItemRadio, "Running").Checked {
				t.Fatal("missing current option")
			}
			absent(t, h.Tester, ui.RoleButton, "Back to fields")
			if access(t, h.Tester, ui.RoleButton, first).Bounds != body.Bounds {
				t.Fatal("opening moved chip")
			}
			click(t, h.Tester, ui.RoleButton, second)
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Running")
			click(t, h.Tester, ui.RoleMenuItemRadio, "Yes")
			if changes != 0 || st.Open() || !h.Focused(second) {
				t.Fatal("same choice must only dismiss and restore focus")
			}
			click(t, h.Tester, ui.RoleButton, second)
			click(t, h.Tester, ui.RoleMenuItemRadio, "No")
			want := editConditions()
			want[1].Values = []string{"false"}
			if changes != 1 || st.Open() || !reflect.DeepEqual(values.Peek(), want) || !h.Focused("Unread · is not No") {
				t.Fatalf("commit = %+v changes=%d", values.Peek(), changes)
			}
			click(t, h.Tester, ui.RoleButton, first)
			click(t, h.Tester, tc.add, "Add filter")
			access(t, h.Tester, ui.RoleMenuItem, "Project")
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
			click(t, h.Tester, ui.RoleButton, first)
			access(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
			absent(t, h.Tester, ui.RoleMenuItem, "Project")
			click(t, h.Tester, ui.RoleButton, first)
			if st.Open() {
				t.Fatal("same chip reopened")
			}
			click(t, h.Tester, ui.RoleButton, first)
			click(t, h.Tester, ui.RoleButton, "Remove Run status: Running")
			if st.Open() || changes != 2 || len(values.Peek()) != 1 {
				t.Fatal("remove also activated chip")
			}
		})
	}
}

func TestChipEditKeysAndOutsideFocus(t *testing.T) {
	var st filter.State
	changes, escapes := 0, 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			filter.Editor(&st, editConditions(), fields(), filter.Options{OnChange: func([]filter.Condition) { changes++ }})
			button.Button("Outside", button.Options{}).Style(s.AlignSelf(s.End))
		})
	}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	const first = "Run status · Running"
	h.Key(0, ui.KeyTab)
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace, ui.KeyDown} {
		if !h.Focused(first) {
			t.Fatal("expected chip focus")
		}
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if !st.Open() || changes != 0 {
			t.Fatalf("key %v opened and committed", key)
		}
		h.KeyPress(0, ui.KeyEscape)
		h.KeyRepeat(0, ui.KeyEscape)
		h.KeyRelease(0, ui.KeyEscape)
		if escapes != 0 || st.Open() {
			t.Fatal("Escape leaked or left menu open")
		}
	}
	for i, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnd)
		h.KeyPress(0, key)
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if changes != i+1 || st.Open() || !h.Focused(first) {
			t.Fatalf("held confirmation %v: changes=%d open=%t", key, changes, st.Open())
		}
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Remove Run status: Running") {
		t.Fatal("remove must follow chip")
	}
	click(t, h.Tester, ui.RoleButton, first)
	outside := access(t, h.Tester, ui.RoleButton, "Outside").Bounds
	blank := outside.Center()
	blank.Y += outside.H
	h.ClickAt(blank)
	h.Advance(time.Second)
	if st.Open() || !h.Focused(first) {
		t.Fatal("outside dismissal lost focus")
	}
	click(t, h.Tester, ui.RoleButton, first)
	click(t, h.Tester, ui.RoleButton, "Outside")
	if st.Open() || !h.Focused("Outside") {
		t.Fatal("stole focus")
	}
}

func TestChipEditDuplicateAndRejectedChange(t *testing.T) {
	var st filter.State
	initial := append(editConditions(), filter.Condition{ID: "c", Field: "status", Operator: "in", Values: []string{"gone"}})
	var got []filter.Condition
	h := testkit.New(t, func() {
		filter.Editor(&st, initial, fields(), filter.Options{OnChange: func(next []filter.Condition) { got = next }})
	}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	for range 4 {
		h.Key(0, ui.KeyTab)
	}
	h.Key(0, ui.KeyEnter)
	if access(t, h.Tester, ui.RoleMenuItemRadio, "Running").Checked {
		t.Fatal("picked selection from sibling")
	}
	click(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
	want := append(editConditions(), filter.Condition{ID: "c", Field: "status", Operator: "in", Values: []string{"idle"}})
	if !reflect.DeepEqual(got, want) || st.Open() || initial[2].Values[0] != "gone" {
		t.Fatalf("proposal = %+v", got)
	}
	absent(t, h.Tester, ui.RoleButton, "Run status · Idle")
}

func TestChipEditStaleRelease(t *testing.T) {
	for _, mode := range []string{"condition", "options", "field", "delete"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			fs := fields()
			initial := editConditions()
			values := ui.NewSignalFunc(initial, nil)
			h := testkit.New(t, func() {
				filter.Editor(&st, values, fs, filter.Options{OnChange: func([]filter.Condition) { t.Error("stale release committed") }})
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, ui.RoleButton, "Run status · Running")
			b := access(t, h.Tester, ui.RoleMenuItemRadio, "Idle").Bounds
			pt := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(pt, 0)
			switch mode {
			case "condition":
				initial[0].ID = "other"
			case "options":
				fs[1].Options[2].Label = "New"
			case "field":
				fs[1].Kind = filter.Date
			case "delete":
				values.Set(initial[1:])
				h.Frame()
			}
			h.Release(pt)
			if mode == "delete" && (st.Open() || !h.Focused("Add filter")) {
				t.Fatal("deleted trigger lost focus")
			}
		})
	}
}

func TestChipEditWrappedRTL(t *testing.T) {
	var st filter.State
	fs := fields()
	fs[2].Label = strings.Repeat("Long ", 40)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			filter.Editor(&st, editConditions(), fs, filter.Options{Stacked: true, OnChange: func([]filter.Condition) {}})
		})
	}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SetDirection(ui.RightToLeft)
	name := fs[2].Label + " · is not Yes"
	body := access(t, h.Tester, ui.RoleButton, name).Bounds
	rm := access(t, h.Tester, ui.RoleButton, "Remove "+fs[2].Label+": is not Yes").Bounds
	if rm.W <= 0 || body.W >= 320 || rm.X < 640 || body.Y <= access(t, h.Tester, ui.RoleButton, "Run status · Running").Bounds.Y {
		t.Fatalf("body=%v remove=%v", body, rm)
	}
	click(t, h.Tester, ui.RoleButton, name)
	panel := access(t, h.Tester, ui.RoleDialog, fs[2].Label).Bounds
	if panel.Y < body.Y+body.H || panel.X+panel.W != min(body.X+body.W+2, 960-12) {
		t.Fatalf("panel=%v body=%v", panel, body)
	}
	h.Key(0, ui.KeyRight)
	absent(t, h.Tester, ui.RoleMenuItem, "Project")
}

func TestChipEditDisplayOnly(t *testing.T) {
	for _, mode := range []string{"readonly", "disabled", "text", "date", "multiple", "missing", "unary"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			fs := fields()
			conds := editConditions()[:1]
			opts := filter.Options{OnChange: func([]filter.Condition) {}}
			switch mode {
			case "readonly":
				opts.OnChange = nil
			case "text":
				fs[1].Kind = filter.Text
			case "date":
				fs[1].Kind = filter.Date
			case "multiple":
				fs[1].Kind = filter.Multiple
			case "missing":
				conds[0].Field = "missing"
			case "unary":
				fs[1].Operators[0].Unary = true
			}
			h := testkit.New(t, func() { filter.Editor(&st, conds, fs, opts).Disabled(mode == "disabled") }, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			var summary, remove ui.AccessInfo
			for _, node := range h.AccessAll() {
				if node.Role == ui.RoleText && strings.Contains(node.Name, " · ") {
					summary = node
				}
				if node.Role == ui.RoleButton && strings.HasPrefix(node.Name, "Remove ") {
					remove = node
				}
			}
			if summary.Name == "" || remove.Name == "" {
				t.Fatalf("missing static summary or remove action: %v", h.AccessAll())
			}
			absent(t, h.Tester, ui.RoleButton, summary.Name)
			before := h.Image()
			h.MoveTo(summary.Bounds.Center())
			h.Advance(200 * time.Millisecond)
			if !bytes.Equal(before.Pix, h.Image().Pix) {
				t.Error("hover changed display-only chip")
			}
			h.ClickAt(summary.Bounds.Center())
			if st.Open() {
				t.Fatal("display-only chip opened")
			}
			if mode != "readonly" && mode != "disabled" {
				h.Key(0, ui.KeyTab)
				if !h.Focused(remove.Name) {
					t.Fatal("Tab did not reach remove")
				}
			}
		})
	}
}

func TestChipEditSwitchToAddThenSelect(t *testing.T) {
	for _, tc := range []struct {
		style filter.MenuStyle
		add   ui.AccessRole
	}{{filter.ClickMenu, ui.RoleButton}, {filter.CascadingMenu, ui.RoleMenuButton}} {
		var st filter.State
		values := ui.NewSignalFunc(editConditions(), nil)
		h := testkit.New(t, func() {
			filter.Editor(&st, values, fields(), filter.Options{MenuStyle: tc.style, OnChange: values.Set})
		}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		click(t, h.Tester, ui.RoleButton, "Unread · is not Yes")
		click(t, h.Tester, tc.add, "Add filter")
		click(t, h.Tester, ui.RoleMenuItem, "Run status")
		click(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
		if st.Open() || values.Peek()[0].Values[0] != "idle" {
			t.Errorf("style %v failed to commit after switching menus, open=%v values=%v", tc.style, st.Open(), values.Peek())
		}
	}
}

func TestChipEditHoverAndFlip(t *testing.T) {
	var st filter.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Justify(s.End), s.Padding(20)).Children(func() {
			filter.Editor(&st, editConditions(), fields(), filter.Options{OnChange: func([]filter.Condition) {}})
		})
	}, testkit.WithSize(960, 480), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	body := access(t, h.Tester, ui.RoleButton, "Run status · Running").Bounds
	remove := access(t, h.Tester, ui.RoleButton, "Remove Run status: Running").Bounds
	sample := func(b ui.Rect) color.RGBA { return h.Image().RGBAAt(int(b.X+5), int(b.Y+5)) }
	rest, restX := sample(body), sample(remove)
	h.MoveTo(body.Center())
	h.Advance(200 * time.Millisecond)
	if sample(body) == rest || sample(remove) != restX {
		t.Error("body hover not isolated")
	}
	h.MoveTo(remove.Center())
	h.Advance(200 * time.Millisecond)
	if sample(body) != rest || sample(remove) == restX {
		t.Error("remove hover not isolated")
	}
	click(t, h.Tester, ui.RoleButton, "Run status · Running")
	panel := access(t, h.Tester, ui.RoleDialog, "Run status").Bounds
	if panel.Y+panel.H > body.Y || panel.X != body.X-2 {
		t.Fatalf("flipped panel=%v body=%v", panel, body)
	}
	h.MoveTo(ui.Point{X: 500, Y: 50})
	h.Advance(200 * time.Millisecond)
	selected := sample(body)
	h.Key(0, ui.KeyEscape)
	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.MoveTo(ui.Point{X: 500, Y: 50})
	h.Advance(200 * time.Millisecond)
	if selected == rest || selected != sample(access(t, h.Tester, ui.RoleButton, "Add filter").Bounds) {
		t.Errorf("selection pixels chip=%v Add=%v rest=%v", selected, sample(access(t, h.Tester, ui.RoleButton, "Add filter").Bounds), rest)
	}
}

func TestChipEditReactiveFieldRemoval(t *testing.T) {
	var st filter.State
	fs := ui.NewSignalFunc(fields(), nil)
	h := testkit.New(t, func() {
		filter.Editor(&st, editConditions(), fs, filter.Options{OnChange: func([]filter.Condition) { t.Fatal("field refresh committed") }})
	}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	click(t, h.Tester, ui.RoleButton, "Run status · Running")
	fs.Set(fs.Peek()[2:])
	h.Frame()
	if st.Open() || !h.Focused("Add filter") {
		t.Fatal("missing field left menu or focus on stale chip")
	}
}

func TestChipEditReactiveUpdates(t *testing.T) {
	for _, mode := range []string{"reorder", "disable", "deferred", "reselect"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			values := ui.NewSignalFunc(editConditions(), nil)
			disabled := ui.NewSignal(false)
			var proposal []filter.Condition
			calls := 0
			h := testkit.New(t, func() {
				filter.Editor(&st, values, fields(), filter.Options{OnChange: func(next []filter.Condition) { proposal = next; calls++ }}).Disabled(disabled)
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			click(t, h.Tester, ui.RoleButton, statusChip)
			switch mode {
			case "reorder":
				next := editConditions()
				next[0], next[1] = next[1], next[0]
				values.Set(next)
			case "disable":
				disabled.Set(true)
			case "deferred":
				click(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
				if st.Open() || calls != 1 || !h.Focused(statusChip) {
					t.Fatal("proposed change appeared before host adoption")
				}
				values.Set(proposal)
				h.Frame()
				access(t, h.Tester, ui.RoleButton, "Run status · Idle")
				return
			case "reselect":
				click(t, h.Tester, ui.RoleMenuItemRadio, "Running")
				if calls != 0 || st.Open() {
					t.Fatal("reselect from chip must only dismiss")
				}
				pick(t, h.Tester, "Run status", "Running")
				if calls != 1 || !reflect.DeepEqual(proposal, editConditions()) {
					t.Fatal("reselect from Add must emit")
				}
				return
			}
			h.SettleFrames(2)
			if st.Open() || calls != 0 {
				t.Fatalf("external update: open=%t calls=%d", st.Open(), calls)
			}
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
		})
	}
}
