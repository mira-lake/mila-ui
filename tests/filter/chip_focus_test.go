package filter_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

const statusChip = "Run status · Running"

func TestChipFocusWhenTargetDisappears(t *testing.T) {
	for _, mode := range []string{"delete", "clear", "field", "kind", "operator", "onChange", "onChangeOutside", "externalFocus", "clearAction", "removeAction", "cascadeEscape"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			conds := ui.NewSignalFunc(editConditions(), nil)
			fs := ui.NewSignalFunc(fields(), nil)
			var outside ui.Element
			escaped := 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escaped++ })
				filter.Editor(&st, conds, fs, filter.Options{MenuStyle: filter.CascadingMenu, OnChange: func(next []filter.Condition) {
					if mode == "onChange" || mode == "onChangeOutside" {
						next = next[1:]
						if mode == "onChangeOutside" {
							outside.Focus()
						}
					}
					conds.Set(next)
				}})
				outside = ui.Button("Outside")
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus(statusChip)
			want := "Add filter"
			switch mode {
			case "clear":
				conds.Set(nil)
			case "delete":
				conds.Set(editConditions()[1:])
			case "field":
				fs.Set(fields()[2:])
			case "kind":
				next := fields()
				next[1].Kind = filter.Text
				fs.Set(next)
			case "operator":
				next := fields()
				next[1].Operators[0].Unary = true
				fs.Set(next)
			case "onChange", "onChangeOutside":
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnd)
				h.Key(0, ui.KeyEnter)
				if len(conds.Peek()) != 1 {
					t.Fatal("host did not remove target")
				}
				if mode == "onChangeOutside" {
					want = "Outside"
				}
			case "externalFocus":
				h.MustFocus("Outside")
				conds.Set(nil)
				want = "Outside"
			case "clearAction", "removeAction":
				h.Key(0, ui.KeyDown)
				if mode == "clearAction" {
					h.MustFocus("Clear all")
				} else {
					h.MustFocus("Remove Run status: Running")
					want = "Remove Unread: is not Yes"
				}
				if !st.Open() {
					t.Fatal("focus dismissed menu before action")
				}
				h.Key(0, ui.KeyEnter)
				if len(conds.Peek()) >= 2 {
					t.Fatal("action not invoked")
				}
			case "cascadeEscape":
				h.Key(0, ui.KeyDown)
				h.KeyPress(0, ui.KeyEscape)
				conds.Set(nil)
				h.Frame()
				h.KeyRepeat(0, ui.KeyEscape)
				h.KeyRelease(0, ui.KeyEscape)
				if escaped != 0 {
					t.Errorf("held Escape reached host %d times", escaped)
				}
			}
			h.SettleFrames(3)
			if st.Open() || !h.Focused(want) {
				t.Fatalf("open=%v, want focus on %s", st.Open(), want)
			}
		})
	}
}

func TestChipFocusAfterRefresh(t *testing.T) {
	for _, mode := range []string{"conditions", "fields", "both", "remove", "uneditable", "outside", "onChange", "menu"} {
		t.Run(mode, func(t *testing.T) {
			var st filter.State
			var cs *ui.AsyncSource[[]filter.Condition]
			var fs *ui.AsyncSource[[]filter.Field]
			h := testkit.New(t, func() {
				conditions, cw := ui.NewAsyncSource[[]filter.Condition]()
				catalog, fw := ui.NewAsyncSource[[]filter.Field]()
				cs, fs = cw, fw
				cs.Resolve(editConditions())
				fs.Resolve(fields())
				filter.Editor(&st, conditions, catalog, filter.Options{OnChange: func(next []filter.Condition) {
					cs.Resolve(next)
					fs.SetPending()
				}})
				ui.Button("Outside")
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustFocus(statusChip)
			want := statusChip
			switch mode {
			case "conditions", "remove":
				cs.SetPending()
			case "both":
				cs.SetPending()
				fs.SetPending()
			case "onChange":
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyEnd)
				h.Key(0, ui.KeyEnter)
				want = "Run status · Idle"
			case "menu":
				h.Key(0, ui.KeyDown)
				fs.SetPending()
			default:
				fs.SetPending()
			}
			h.SettleFrames(2)
			if st.Open() {
				t.Fatal("refresh left menu open")
			}
			if mode == "outside" {
				h.MustFocus("Outside")
				want = "Outside"
			}
			if mode == "remove" {
				cs.Resolve(editConditions()[1:])
				want = "Add filter"
			} else if mode == "conditions" || mode == "both" {
				cs.Resolve(editConditions())
			}
			if mode == "both" {
				h.SettleFrames(2)
			}
			if mode == "uneditable" {
				fs.Resolve(fields()[2:])
				want = "Add filter"
			} else if mode != "conditions" && mode != "remove" {
				fs.Resolve(fields())
			}
			h.SettleFrames(4)
			if !h.Focused(want) {
				t.Fatalf("want focus on %s", want)
			}
		})
	}
}
