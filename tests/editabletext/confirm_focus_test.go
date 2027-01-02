package editabletext_test

import (
	"errors"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestConfirmRespectsHostFocus(t *testing.T) {
	t.Run("accept with dest focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Original"})
		var dest ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						cur := src.Peek()
						cur.Value = ch.Value
						cur.Revision++
						src.Set(cur)
						dest.Focus()
						return nil
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Updated")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)

		if st.Editing() {
			t.Fatal("expected editing to end on accepted confirm")
		}
		if !h.Focused("Destination") {
			t.Fatalf("confirm clobbered host destination focus: destFocused=%v titleFocused=%v",
				h.Focused("Destination"), h.Focused("Title"))
		}
	})

	t.Run("error with dest focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Original"})
		var dest ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(editabletext.Change) error {
						dest.Focus()
						return errors.New("rejected")
					},
				})
				dest = button.Button("Destination", button.Options{})
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Bad value")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)

		if !h.Focused("Destination") {
			t.Fatalf("error confirm clobbered host destination focus: destFocused=%v titleFocused=%v editing=%v",
				h.Focused("Destination"), h.Focused("Title"), st.Editing())
		}
	})

	t.Run("accept opens non-modal overlay and focuses overlay control", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Original"})
		showPop := ui.NewSignal(false)
		var anchor ui.Element
		var popBtn ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						cur := src.Peek()
						cur.Value = ch.Value
						cur.Revision++
						src.Set(cur)
						showPop.Set(true)
						ui.Flush()
						if popBtn.Valid() {
							popBtn.Focus()
						}
						return nil
					},
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showPop, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						popBtn = button.Button("Overlay action", button.Options{})
					})
				})
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Updated")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)

		if !h.Focused("Overlay action") {
			t.Fatalf("confirm stole focus out of non-modal overlay: popFocused=%v titleFocused=%v",
				h.Focused("Overlay action"), h.Focused("Title"))
		}
	})

	t.Run("accept opens reactive non-modal overlay with autofocus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Original"})
		showPop := ui.NewSignal(false)
		var anchor ui.Element

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						cur := src.Peek()
						cur.Value = ch.Value
						cur.Revision++
						src.Set(cur)
						showPop.Set(true)
						return nil
					},
				})
				anchor = button.Button("Anchor", button.Options{})
				ui.Show(showPop, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						button.Button("Overlay action", button.Options{}).AutoFocus()
					})
				})
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Updated")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)

		if !h.Focused("Overlay action") {
			t.Fatalf("confirm stole focus from reactive non-modal overlay: popFocused=%v titleFocused=%v",
				h.Focused("Overlay action"), h.Focused("Title"))
		}
	})

	t.Run("normal accept and error retain focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc/1", Revision: 1, Value: "Original"})
		reject := true

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						if reject {
							return errors.New("must be valid")
						}
						cur := src.Peek()
						cur.Value = ch.Value
						cur.Revision++
						src.Set(cur)
						return nil
					},
				})
				button.Button("Outside", button.Options{})
			})
		}, testkit.WithSize(360, 180), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Bad")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)
		if !st.Editing() || st.Error() != "must be valid" || !h.Focused("Title") {
			t.Fatalf("normal error confirm: editing=%v err=%q focused=%v", st.Editing(), st.Error(), h.Focused("Title"))
		}

		reject = false
		h.Type("Good")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)
		if st.Editing() || !h.Focused("Title") {
			t.Fatalf("normal accept confirm: editing=%v focused=%v", st.Editing(), h.Focused("Title"))
		}
	})
}

func TestOverlaySiblingReplaceDraftKeepsDraftAndFocusesEditor(t *testing.T) {
	var st editabletext.State
	src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
	showOverlay := ui.NewSignal(true)
	var anchor ui.Element
	replaced := false

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
			anchor = button.Button("Anchor", button.Options{})
			ui.Show(showOverlay, func() {
				ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
					ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
						editabletext.Text(&st, src.Get, editabletext.Options{
							Label:     prop.Str("Title"),
							OnConfirm: func(editabletext.Change) error { return nil },
						})
						button.Button("Replace", button.Options{}).OnClick(func() {
							replaced = st.ReplaceDraft("doc", "Generated")
						})
					})
				})
			})
		})
	}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Replace")
	h.SettleFrames(4)

	if !replaced {
		t.Fatal("ReplaceDraft returned false for matching ID")
	}
	if !st.Editing() || st.Draft() != "Generated" || !h.Focused("Title") {
		t.Fatalf("overlay sibling ReplaceDraft failed: editing=%v draft=%q titleFocused=%v replaceFocused=%v",
			st.Editing(), st.Draft(), h.Focused("Title"), h.Focused("Replace"))
	}
}

func TestReplaceDraftDoesNotClobberSubsequentHostFocus(t *testing.T) {
	t.Run("overlay ReplaceDraft then Flush then page dest Focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
		showOverlay := ui.NewSignal(true)
		var anchor, dest ui.Element
		var immediateDest bool

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				anchor = button.Button("Anchor", button.Options{})
				dest = button.Button("Destination", button.Options{})
				ui.Show(showOverlay, func() {
					ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
						ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
							editabletext.Text(&st, src.Get, editabletext.Options{
								Label:     prop.Str("Title"),
								OnConfirm: func(editabletext.Change) error { return nil },
							})
							button.Button("Replace", button.Options{}).OnClick(func() {
								if !st.ReplaceDraft("doc", "Generated") {
									t.Error("ReplaceDraft returned false")
								}
								ui.Flush()
								dest.Focus()
								immediateDest = ui.Untrack(dest.Focused)
							})
						})
					})
				})
			})
		}, testkit.WithSize(400, 280), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustClick("Replace")
		if !immediateDest {
			t.Fatal("Destination did not receive focus immediately after Flush + Focus")
		}
		h.SettleFrames(5)

		if !h.Focused("Destination") || h.Focused("Title") {
			t.Fatalf("queued ReplaceDraft clobbered page Destination focus after settle: destFocused=%v titleFocused=%v editing=%v draft=%q",
				h.Focused("Destination"), h.Focused("Title"), st.Editing(), st.Draft())
		}
	})

	for _, inOverlay := range []bool{false, true} {
		name := "page ReplaceDraft then Flush then new non-modal overlay manual Focus"
		if inOverlay {
			name = "overlay ReplaceDraft then Flush then new non-modal overlay manual Focus"
		}
		t.Run(name, func(t *testing.T) {
			var st editabletext.State
			src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
			showBase := ui.NewSignal(true)
			showOther := ui.NewSignal(false)
			var anchor, otherAnchor, otherBtn ui.Element
			var immediateOther bool

			mountFieldAndReplace := func() {
				ui.Column().Style(s.Width(280), s.Gap(8)).Children(func() {
					editabletext.Text(&st, src.Get, editabletext.Options{
						Label:     prop.Str("Title"),
						OnConfirm: func(editabletext.Change) error { return nil },
					})
					button.Button("Replace", button.Options{}).OnClick(func() {
						if !st.ReplaceDraft("doc", "Generated") {
							t.Error("ReplaceDraft returned false")
						}
						showOther.Set(true)
						ui.Flush()
						if otherBtn.Valid() {
							otherBtn.Focus()
							immediateOther = ui.Untrack(otherBtn.Focused)
						}
					})
				})
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					anchor = button.Button("Anchor", button.Options{})
					otherAnchor = button.Button("Other anchor", button.Options{})
					if inOverlay {
						ui.Show(showBase, func() {
							ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
								mountFieldAndReplace()
							})
						})
					} else {
						mountFieldAndReplace()
					}
					ui.Show(showOther, func() {
						ui.AttachTo(otherAnchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
							otherBtn = button.Button("Other overlay", button.Options{})
						})
					})
				})
			}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustClick("Replace")
			if !immediateOther {
				t.Fatal("Other overlay button did not receive focus immediately after Flush + Focus")
			}
			h.SettleFrames(5)

			if !h.Focused("Other overlay") || h.Focused("Title") {
				t.Fatalf("queued ReplaceDraft clobbered manual overlay focus after settle: otherFocused=%v titleFocused=%v editing=%v draft=%q",
					h.Focused("Other overlay"), h.Focused("Title"), st.Editing(), st.Draft())
			}
		})
	}
}

func TestOnConfirmReentrantReplaceDraftFocusLifecycle(t *testing.T) {
	for _, tc := range []struct {
		name           string
		flushBefore    bool
		flushAfter     bool
		useRefreshSig  bool
		clickDestFirst bool
	}{
		{"flush-dest-then-equal-source-set", true, false, false, false},
		{"flush-dest-then-refresh-signal-equal-source", true, false, true, false},
		{"flush-dest-extra-flush", true, true, false, false},
		{"dest-then-flush", false, true, false, false},
		{"flush-dest-click-dest-then-equal-source-set", true, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st editabletext.State
			src := ui.NewSignalFunc(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"}, nil)
			refresh := ui.NewSignal(0)
			destVal := ui.NewSignal("")
			var dest ui.Element
			confirms := 0

			readSrc := src.Get
			if tc.useRefreshSig {
				readSrc = func() editabletext.Source {
					_ = refresh.Get()
					return src.Get()
				}
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					editabletext.Text(&st, readSrc, editabletext.Options{
						Label: prop.Str("Title"),
						OnConfirm: func(editabletext.Change) error {
							confirms++
							if !st.ReplaceDraft("doc", "Generated") {
								t.Error("reentrant ReplaceDraft returned false")
							}
							if tc.flushBefore {
								ui.Flush()
							}
							dest.Focus()
							if tc.flushAfter {
								ui.Flush()
							}
							return nil
						},
					})
					dest = ui.TextInputBase(destVal).Label("Destination")
				})
			}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			h.Type("Updated")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(5)

			if confirms != 1 {
				t.Fatalf("confirms = %d, want 1", confirms)
			}
			if !h.Focused("Destination") || h.Focused("Title") {
				t.Fatalf("after confirm: destFocused=%v titleFocused=%v editing=%v draft=%q",
					h.Focused("Destination"), h.Focused("Title"), st.Editing(), st.Draft())
			}

			if tc.clickDestFirst {
				h.MustClick("Destination")
				h.SettleFrames(2)
				if st.Editing() {
					t.Fatalf("clicking Destination left stale edit active: editing=%v draft=%q", st.Editing(), st.Draft())
				}
			}

			if tc.useRefreshSig {
				refresh.Set(refresh.Peek() + 1)
			} else {
				src.Set(src.Peek())
			}
			h.SettleFrames(3)

			if !h.Focused("Destination") || h.Focused("Title") {
				t.Fatalf("equal-value refresh stole focus back to Title: destFocused=%v titleFocused=%v editing=%v draft=%q",
					h.Focused("Destination"), h.Focused("Title"), st.Editing(), st.Draft())
			}

			h.Type("X")
			h.Frame()
			if destVal.Peek() != "X" {
				t.Fatalf("typed input missed Destination: destVal=%q titleDraft=%q destFocused=%v titleFocused=%v",
					destVal.Peek(), st.Draft(), h.Focused("Destination"), h.Focused("Title"))
			}
		})
	}

	t.Run("reentrant ReplaceDraft without dest focus keeps Generated and Title focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignalFunc(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"}, nil)
		destVal := ui.NewSignal("")

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(editabletext.Change) error {
						if !st.ReplaceDraft("doc", "Generated") {
							t.Error("reentrant ReplaceDraft returned false")
						}
						return nil
					},
				})
				ui.TextInputBase(destVal).Label("Destination")
			})
		}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Updated")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(5)

		if !st.Editing() || st.Draft() != "Generated" || !h.Focused("Title") {
			t.Fatalf("reentrant ReplaceDraft without redirect failed: editing=%v draft=%q titleFocused=%v",
				st.Editing(), st.Draft(), h.Focused("Title"))
		}
	})

	for _, tc := range []struct {
		name       string
		inOverlay  bool
		adoptValue bool
		wantDraft  string
	}{
		{"page-revision-only", false, false, "Original"},
		{"page-revision-and-value", false, true, "Updated"},
		{"overlay-revision-only", true, false, "Original"},
		{"overlay-revision-and-value", true, true, "Updated"},
	} {
		t.Run("reentrant ReplaceDraft with same-ID revision bump and dest focus before Flush/"+tc.name, func(t *testing.T) {
			var st editabletext.State
			src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
			showOverlay := ui.NewSignal(true)
			destVal := ui.NewSignal("")
			var anchor, dest ui.Element
			var focusAfterFocus, focusAfterFlush bool

			mountTitle := func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						if !st.ReplaceDraft("doc", "Generated") {
							t.Error("reentrant ReplaceDraft returned false")
						}
						v := src.Peek()
						v.Revision++
						if tc.adoptValue {
							v.Value = ch.Value
						}
						src.Set(v)
						dest.Focus()
						focusAfterFocus = ui.Untrack(dest.Focused)
						ui.Flush()
						focusAfterFlush = ui.Untrack(dest.Focused)
						return nil
					},
				})
			}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
					if tc.inOverlay {
						anchor = button.Button("Anchor", button.Options{})
						dest = ui.TextInputBase(destVal).Label("Destination")
						ui.Show(showOverlay, func() {
							ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom}, func(ui.Element) {
								ui.Column().Style(s.Width(280)).Children(mountTitle)
							})
						})
					} else {
						mountTitle()
						dest = ui.TextInputBase(destVal).Label("Destination")
					}
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if tc.inOverlay {
				h.MustClick("Title")
			} else {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyEnter)
			}
			h.Type("Updated")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(5)

			if !focusAfterFocus || !focusAfterFlush {
				t.Fatalf("Destination did not keep focus during callback: afterFocus=%v afterFlush=%v",
					focusAfterFocus, focusAfterFlush)
			}
			if st.Editing() || st.Draft() != tc.wantDraft {
				t.Fatalf("unexpected editor state after revision sync: editing=%v draft=%q wantDraft=%q",
					st.Editing(), st.Draft(), tc.wantDraft)
			}
			if !h.Focused("Destination") || h.Focused("Title") {
				t.Fatalf("same-ID revision bump stole focus back to Title: destFocused=%v titleFocused=%v editing=%v draft=%q",
					h.Focused("Destination"), h.Focused("Title"), st.Editing(), st.Draft())
			}

			h.Type("X")
			h.Frame()
			if destVal.Peek() != "X" || st.Draft() != tc.wantDraft {
				t.Fatalf("typed input went to wrong field: destVal=%q titleDraft=%q wantDraft=%q",
					destVal.Peek(), st.Draft(), tc.wantDraft)
			}
		})
	}

	t.Run("reentrant ReplaceDraft with same-ID revision bump without dest focus keeps editing and Title focus", func(t *testing.T) {
		var st editabletext.State
		src := ui.NewSignal(editabletext.Source{ID: "doc", Revision: 1, Value: "Original"})
		destVal := ui.NewSignal("")

		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				editabletext.Text(&st, src.Get, editabletext.Options{
					Label: prop.Str("Title"),
					OnConfirm: func(ch editabletext.Change) error {
						if !st.ReplaceDraft("doc", "Generated") {
							t.Error("reentrant ReplaceDraft returned false")
						}
						v := src.Peek()
						v.Revision++
						v.Value = ch.Value
						src.Set(v)
						ui.Flush()
						return nil
					},
				})
				ui.TextInputBase(destVal).Label("Destination")
			})
		}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Type("Updated")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(5)

		if !st.Editing() || st.Draft() != "Updated" || !h.Focused("Title") {
			t.Fatalf("reentrant ReplaceDraft + revision bump without redirect failed: editing=%v draft=%q titleFocused=%v",
				st.Editing(), st.Draft(), h.Focused("Title"))
		}
	})
}
