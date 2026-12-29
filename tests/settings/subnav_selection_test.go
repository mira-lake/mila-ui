package settings_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/settings"
)

func TestSubNavWatchVeto(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		for _, after := range []bool{false, true} {
			t.Run(fmt.Sprintf("style%d/after%t", style, after), func(t *testing.T) {
				active := ui.NewSignal("A")
				mounts := 0
				approved := false
				scroll := ui.NewScrollState()
				var editor *ui.TextAreaElement
				var draft *ui.Signal[string]
				h := testkit.New(t, func() {
					watch := func() {
						ui.Watch(active.Get, func(id, prev string) {
							if id == "B" && !approved {
								active.Set(prev)
							}
						})
					}
					if !after {
						watch()
					}
					items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}
					opts := settings.SubNavOptions{Style: style, ViewportHeight: 260, Scroll: scroll}
					settings.SubNavLayout(active, items, opts, func(id string) {
						mounts++
						ui.Text("Body " + id)
						draft = ui.NewSignal("")
						editor = ui.TextArea(draft)
						editor.Label("Notes")
						ui.Box().Style(s.Height(700), s.NoShrink(true))
					})
					if after {
						watch()
					}
				}, testkit.WithSize(480, 300))
				h.SettleFrames(2)
				h.MustFocus("Notes")
				h.Type("unsaved")
				editor.SetTextSelection(3, 3)
				scroll.ScrollTo(0, 60)
				h.Frame()
				offset := scroll.Y()
				h.MustClickRole(ui.RoleTab, "B")
				h.SettleFrames(5)
				a := h.MustAccessByRole(ui.RoleTab, "A")
				if active.Peek() != "A" || !a.Selected || style == settings.SubNavStyleDefault && !a.Focused || mounts != 1 || !h.HasText("Body A") || h.HasText("Body B") {
					t.Fatalf("active=%q selected=%t focused=%t mounts=%d texts=%v", active.Peek(), a.Selected, a.Focused, mounts, h.Texts())
				}
				if start, end := editor.TextSelection(); start != 3 || end != 3 || draft.Peek() != "unsaved" || offset <= 0 || scroll.Y() != offset {
					t.Fatalf("draft=%q selection=%d:%d scroll=%v->%v", draft.Peek(), start, end, offset, scroll.Y())
				}
				approved = true
				active.Set("B")
				h.SettleFrames(3)
				if mounts != 2 || !h.MustAccessByRole(ui.RoleTab, "B").Selected || !h.HasText("Body B") || h.HasText("Body A") {
					t.Fatalf("approved page did not mount once: mounts=%d texts=%v", mounts, h.Texts())
				}
			})
		}
	}
}

func TestSubNavSelectionSequence(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		t.Run(fmt.Sprint(style), func(t *testing.T) {
			rng := rand.New(rand.NewPCG(21, 84))
			active := ui.NewSignal("A")
			items := ui.NewSignalFunc([]settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}, nil)
			width := ui.NewSignal[float32](480)
			const (
				accept = iota
				callback
				watch
				delayed
			)
			mode := accept
			var before string
			mounts := 0
			drafts := map[string]*ui.Signal[string]{}
			h := testkit.New(t, func() {
				ui.Watch(active.Get, func(id, _ string) {
					if mode == watch && id != before {
						active.Set(before)
					}
				})
				ui.Column().Style(s.Width(func() s.Length { return s.Px(width.Get()) })).Children(func() {
					settings.SubNavLayout(active, items, settings.SubNavOptions{Style: style, OnChange: func(string) {
						if mode == callback {
							active.Set(before)
							ui.Flush()
						}
					}}, func(id string) {
						mounts++
						if drafts[id] == nil {
							drafts[id] = ui.NewSignal("")
						}
						ui.Text("Body " + id)
						ui.Text(drafts[id])
					})
				})
			}, testkit.WithSize(860, 360), testkit.WithReduceMotion(true))
			h.SettleFrames(2)
			for step := range 80 {
				before = active.Peek()
				draft := fmt.Sprintf("Draft %s %d", before, step)
				drafts[before].Set(draft)
				h.Frame()
				oldMounts := mounts
				mode = accept
				want := before
				action := rng.IntN(8)
				switch action {
				case 0:
					width.Set(1280 - width.Peek())
				case 1, 2:
					next := slices.Clone(items.Peek())
					if len(next) == 2 {
						next = append(next, settings.SubNavItem{ID: "C", Label: "C"})
					} else if action == 1 {
						next = next[:2]
					} else {
						next[2].Disabled = !next[2].Disabled
					}
					if before == "C" {
						want = "A"
						active.Set(want)
					}
					items.Set(next)
				case 3:
					available := items.Peek()
					if available[len(available)-1].Disabled {
						available = available[:len(available)-1]
					}
					want = available[rng.IntN(len(available))].ID
					active.Set(want)
				default:
					mode = rng.IntN(4)
					target, key := "B", ui.KeyRight
					if before != "A" {
						target, key = "A", ui.KeyLeft
						if before == "C" {
							target = "B"
						}
					}
					if action%2 == 0 {
						h.MustClickRole(ui.RoleTab, target)
					} else {
						if width.Peek() > 720 && style == settings.SubNavStyleDefault {
							if key == ui.KeyLeft {
								key = ui.KeyUp
							} else {
								key = ui.KeyDown
							}
						}
						h.MustFocus(before)
						h.Key(0, key)
					}
					if mode == accept {
						want = target
					}
					if mode == delayed {
						h.SettleFrames(1 + rng.IntN(3))
						if active.Peek() != target || !h.HasText("Body "+target) {
							t.Fatalf("step %d: missed selection %s", step, target)
						}
						active.Set(before)
					}
				}
				h.SettleFrames(3)
				tab := h.MustAccessByRole(ui.RoleTab, want)
				lostFocus := action >= 4 && style == settings.SubNavStyleDefault && !tab.Focused
				lostDraft := want == before && (!h.HasText(draft) || mode != delayed && mounts != oldMounts)
				if active.Peek() != want || !tab.Selected || !h.HasText("Body "+want) || lostFocus || lostDraft {
					t.Fatalf("step %d action=%d mode=%d from=%s want=%s active=%s selected=%t focused=%t mounts=%d->%d texts=%v", step, action, mode, before, want, active.Peek(), tab.Selected, tab.Focused, oldMounts, mounts, h.Texts())
				}
			}
		})
	}
}

func TestCardSubNavKeysAfterVeto(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace, ui.KeyRight} {
		active := ui.NewSignal("A")
		reject := true
		h := testkit.New(t, func() {
			items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}, {ID: "C", Label: "C"}}
			settings.SubNavLayout(active, items, settings.SubNavOptions{Style: settings.SubNavStyleCard, OnChange: func(string) {
				if reject {
					active.Set("A")
				}
			}}, func(id string) { ui.Text("Body " + id) })
		}, testkit.WithSize(480, 300))
		h.SettleFrames(2)
		h.MustClickRole(ui.RoleTab, "B")
		h.SettleFrames(2)
		if !h.MustAccessByRole(ui.RoleTab, "B").Focused || !h.MustAccessByRole(ui.RoleTab, "A").Selected || active.Peek() != "A" || !h.HasText("Body A") {
			t.Fatalf("missing focused rejected tab: %v", h.Texts())
		}
		reject = false
		h.Key(0, key)
		h.SettleFrames(3)
		want := "B"
		if key == ui.KeyRight {
			want = "C"
		}
		if active.Peek() != want || !h.MustAccessByRole(ui.RoleTab, want).Selected || !h.HasText("Body "+want) {
			t.Fatalf("key %v after veto: active=%s want=%s texts=%v", key, active.Peek(), want, h.Texts())
		}
	}
}

func TestSubNavVetoRestoresTabLink(t *testing.T) {
	active := ui.NewSignal("A")
	all := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}
	items := ui.NewSignalFunc(all, nil)
	h := testkit.New(t, func() {
		settings.SubNavLayout(active, items, settings.SubNavOptions{OnChange: func(string) {
			items.Set(all[1:])
			ui.Flush()
			items.Set(all)
			active.Set("A")
		}}, func(id string) { ui.Text("Body " + id) })
	}, testkit.WithSize(480, 300))
	h.SettleFrames(2)
	h.MustClickRole(ui.RoleTab, "B")
	h.SettleFrames(3)
	a := h.MustAccessByRole(ui.RoleTab, "A")
	if !a.Focused || !a.Selected || !slices.Equal(a.Controls, []string{"A"}) || !h.HasText("Body A") {
		t.Fatalf("restored tab lost focus or panel link: %+v", a)
	}
}

func TestSubNavConsecutiveRequestsRespectHostFocus(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		active := ui.NewSignal("A")
		h := testkit.New(t, func() {
			external := ui.Button("External")
			items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}, {ID: "C", Label: "C"}}
			settings.SubNavLayout(active, items, settings.SubNavOptions{Style: style}, func(id string) { ui.Text("Body " + id) })
			ui.Watch(active.Get, func(id, prev string) {
				if id == "B" {
					active.Set(prev)
					external.Focus()
				}
			})
		}, testkit.WithSize(480, 300))
		h.SettleFrames(2)
		h.MustClickRole(ui.RoleTab, "B")
		h.MustClickRole(ui.RoleTab, "C")
		h.Key(0, ui.KeyLeft)
		h.SettleFrames(2)
		if active.Peek() != "C" || !h.MustAccessByRole(ui.RoleTab, "C").Selected || !h.HasText("Body C") || !h.Focused("External") {
			t.Fatalf("style %d: active=%s external focus=%t texts=%v", style, active.Peek(), h.Focused("External"), h.Texts())
		}
	}
}

func TestSubNavSharedDraft(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		for _, flush := range []bool{false, true} {
			t.Run(fmt.Sprintf("style%d/flush%t", style, flush), func(t *testing.T) {
				drafts := map[string]string{
					"A": "",
					"B": "saved B",
				}
				field := ui.NewSignal("")
				active := ui.NewSignal("A")
				items := []settings.SubNavItem{
					{ID: "A", Label: "A"},
					{ID: "B", Label: "B"},
				}
				h := testkit.New(t, func() {
					settings.SubNavLayout(
						active,
						items,
						settings.SubNavOptions{
							Style: style,
							OnChange: func(id string) {
								field.Set(drafts[id])
								if flush {
									ui.Flush()
								}
							},
						},
						func(id string) {
							ui.TextArea(field).Label("Notes")
							ui.Watch(field.Get, func(text, _ string) {
								drafts[id] = text
							})
						},
					)
				}, testkit.WithSize(480, 300))
				h.SettleFrames(2)
				h.MustFocus("Notes")
				h.Type("new A")
				h.Frame()
				if drafts["A"] != "new A" {
					t.Fatalf("A before switch = %q", drafts["A"])
				}
				h.MustClickRole(ui.RoleTab, "B")
				h.SettleFrames(2)
				if active.Peek() != "B" ||
					field.Peek() != "saved B" ||
					drafts["A"] != "new A" {
					t.Fatalf("active=%q field=%q drafts=%v", active.Peek(), field.Peek(), drafts)
				}
			})
		}
	}
}

func TestSubNavExternalVeto(t *testing.T) {
	for _, style := range []settings.SubNavStyle{settings.SubNavStyleDefault, settings.SubNavStyleCard} {
		t.Run(fmt.Sprint(style), func(t *testing.T) {
			active := ui.NewSignal("A")
			dirty := ui.NewSignal(false)
			var mounts []string
			veto := 0
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Go to B").OnClick(func() {
						active.Set("B")
					})
					items := []settings.SubNavItem{
						{ID: "A", Label: "A"},
						{ID: "B", Label: "B"},
					}
					settings.SubNavLayout(
						active,
						items,
						settings.SubNavOptions{Style: style},
						func(id string) {
							mounts = append(mounts, id)
							if id == "A" {
								draft := ui.NewSignal("")
								ui.TextInput(draft).Label("Notes").OnChange(func() { dirty.Set(true) })
							}
						},
					)
					blocked := ui.NewMemo(func() bool {
						return active.Get() == "B" && dirty.Get()
					})
					ui.Watch(blocked.Get, func(block, _ bool) {
						if block {
							veto++
							active.Set("A")
						}
					})
				})
			}, testkit.WithSize(480, 380))
			h.SettleFrames(2)
			h.MustClick("Notes")
			h.Type("draft")
			value := func() string {
				return h.MustAccessByRole(
					ui.RoleTextField, "Notes",
				).Value
			}
			if value() != "draft" || !dirty.Peek() {
				t.Fatal("draft setup")
			}
			h.MustClick("Go to B")
			h.SettleFrames(3)
			if veto != 1 ||
				active.Peek() != "A" ||
				!h.MustAccessByRole(ui.RoleTab, "A").Selected ||
				len(mounts) != 1 ||
				value() != "draft" {
				t.Fatalf("veto=%d active=%s mounts=%v draft=%q", veto, active.Peek(), mounts, value())
			}
		})
	}
}

func TestSubNavChangeFlushesHostWrites(t *testing.T) {
	active := ui.NewSignal("A")
	shown := ui.NewSignal(false)
	var dialog ui.Element
	h := testkit.New(t, func() {
		ui.Show(shown.Get, func() { dialog = ui.Button("Confirm") })
		items := []settings.SubNavItem{{ID: "A", Label: "A"}, {ID: "B", Label: "B"}}
		settings.SubNavLayout(active, items, settings.SubNavOptions{OnChange: func(id string) {
			active.Set("A")
			shown.Set(true)
			ui.Flush()
			if !dialog.Valid() {
				t.Error("host dialog was not mounted during OnChange")
			}
		}}, func(id string) { ui.Text("Body " + id) })
	})
	h.MustClickRole(ui.RoleTab, "B")
	if !h.HasText("Body A") || !dialog.Valid() {
		t.Fatal("veto did not retain the original page")
	}
}
