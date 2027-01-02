package calendar_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/calendar"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestCalendarInlineClearPreservesHostFocusAndSafety(t *testing.T) {
	today := calDay(2026, time.November, 12)
	seedMoment := today.Add(9 * time.Hour)

	kinds := []struct {
		name       string
		clearLabel string
	}{
		{name: "date", clearLabel: "Clear date"},
		{name: "range", clearLabel: "Clear date"},
		{name: "reel", clearLabel: "Clear date and time"},
	}
	modes := []string{"host-dest-focus", "host-dialog", "host-unmount", "host-disable", "normal-return"}

	for _, kind := range kinds {
		for _, mode := range modes {
			t.Run(kind.name+"/"+mode, func(t *testing.T) {
				var fieldState calendar.DateFieldState
				var reelState calendar.DateReelFieldState
				day := ui.NewSignal(today)
				span := ui.NewSignal(calendar.DateRange{Start: today, End: today.AddDate(0, 0, 2)})
				moment := ui.NewSignal(seedMoment)
				mounted := ui.NewSignal(true)
				disabled := ui.NewSignal(false)
				dlgOpen := ui.NewSignal(false)
				var dest ui.Element
				changes := 0

				handleClear := func() {
					changes++
					switch mode {
					case "host-dest-focus":
						if dest.Valid() {
							dest.Focus()
						}
					case "host-dialog":
						dlgOpen.Set(true)
					case "host-unmount":
						mounted.Set(false)
					case "host-disable":
						disabled.Set(true)
					}
				}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.Show(mounted, func() {
							var trig ui.Element
							switch kind.name {
							case "date":
								trig = calendar.DatePicker(&fieldState, day, calendar.DatePickerOptions{
									Label:     prop.Str("Due"),
									Today:     constTime(today),
									Clearable: true,
									OnChange:  func(time.Time) { handleClear() },
								})
							case "range":
								trig = calendar.DateRangePicker(&fieldState, span, calendar.DateRangePickerOptions{
									Label:     prop.Str("Due"),
									Today:     constTime(today),
									Clearable: true,
									OnChange:  func(calendar.DateRange) { handleClear() },
								})
							case "reel":
								trig = calendar.DateReelPicker(&reelState, moment, calendar.DateReelPickerOptions{
									DateReelOptions: calendar.DateReelOptions{
										Label: prop.Str("Due"),
										Today: constTime(seedMoment),
									},
									Clearable: true,
									OnChange:  func(time.Time) { handleClear() },
								})
							}
							trig.Disabled(disabled)
						})
						dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Cleared")}, func() {
						ui.Button("DialogAction").OnClick(func() { dlgOpen.Set(false) }).Focus()
					}, nil, nil)
				}, testkit.WithSize(520, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				clr := h.MustAccessByRole(ui.RoleButton, kind.clearLabel)
				h.ClickAt(clr.Bounds.Center())
				h.SettleFrames(2)

				if changes != 1 {
					t.Fatalf("OnChange count = %d, want 1", changes)
				}
				switch mode {
				case "host-dest-focus":
					if !h.Focused("Destination") || h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused {
						t.Fatalf("inline clear clobbered host dest.Focus(): destFocused=%t dueFocused=%t",
							h.Focused("Destination"), h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused)
					}
				case "host-dialog":
					if !dlgOpen.Peek() || !h.Focused("DialogAction") {
						t.Fatalf("inline clear clobbered dialog opened in OnChange: open=%t dialogFocused=%t",
							dlgOpen.Peek(), h.Focused("DialogAction"))
					}
				case "host-unmount":
					if _, ok := h.AccessByRole(ui.RolePopUpButton, "Due"); ok {
						t.Fatal("picker did not unmount during OnChange")
					}
				case "host-disable":
					if h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused {
						t.Fatal("disabled trigger received focus after inline clear")
					}
				case "normal-return":
					if !h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused {
						t.Fatal("normal inline clear did not return focus to trigger")
					}
				}
			})
		}
	}
}

func TestCalendarPopupKeepFocusToolbarAndCommitFocusReturn(t *testing.T) {
	today := calDay(2026, time.November, 12)
	seedMoment := today.Add(9 * time.Hour)

	kinds := []string{"date", "range", "reel"}
	modes := []string{
		"keepfocus-commit",
		"keepfocus-escape",
		"normal-commit",
		"onchange-dest-focus",
		"keepfocus-unfocused-commit",
	}

	commitKind := func(t *testing.T, h *testkit.Harness, kind string) {
		t.Helper()
		switch kind {
		case "date":
			calClick(t, h.Tester, "November 15, 2026")
		case "range":
			calClick(t, h.Tester, "November 15, 2026")
			calClick(t, h.Tester, "November 17, 2026")
			calClick(t, h.Tester, "Apply")
		case "reel":
			calClick(t, h.Tester, "Confirm")
		}
		h.SettleFrames(2)
	}

	for _, kind := range kinds {
		for _, mode := range modes {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				var fieldState calendar.DateFieldState
				var reelState calendar.DateReelFieldState
				day := ui.NewSignal(today)
				span := ui.NewSignal(calendar.DateRange{Start: today, End: today})
				moment := ui.NewSignal(seedMoment)
				editorText := ui.NewSignal("")
				var dest ui.Element
				changes := 0
				keepFocus := mode == "keepfocus-commit" || mode == "keepfocus-escape" || mode == "keepfocus-unfocused-commit"

				onChange := func() {
					changes++
					if mode == "onchange-dest-focus" && dest.Valid() {
						dest.Focus()
					}
				}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
						bar := ui.Row().Style(s.Gap(8))
						if keepFocus {
							bar.KeepFocus()
						}
						bar.Children(func() {
							switch kind {
							case "date":
								calendar.DatePicker(&fieldState, day, calendar.DatePickerOptions{
									Label:    prop.Str("Due"),
									Today:    constTime(today),
									OnChange: func(time.Time) { onChange() },
								})
							case "range":
								calendar.DateRangePicker(&fieldState, span, calendar.DateRangePickerOptions{
									Label:    prop.Str("Due"),
									Today:    constTime(today),
									OnChange: func(calendar.DateRange) { onChange() },
								})
							case "reel":
								calendar.DateReelPicker(&reelState, moment, calendar.DateReelPickerOptions{
									DateReelOptions: calendar.DateReelOptions{
										Label: prop.Str("Due"),
										Today: constTime(seedMoment),
									},
									OnChange: func(time.Time) { onChange() },
								})
							}
						})
						dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
					})
				}, testkit.WithSize(540, 620), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				if mode == "keepfocus-commit" || mode == "keepfocus-escape" {
					editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
					h.ClickAt(editor.Bounds.Center())
					h.Type("hi")
					h.Frame()
					if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
						t.Fatal("editor did not receive initial focus")
					}
				}

				clickDateField(t, h.Tester, "Due")
				h.SettleFrames(2)

				isOpen := func() bool {
					if kind == "reel" {
						return reelState.Open()
					}
					return fieldState.Open()
				}
				if !isOpen() {
					t.Fatal("picker did not open")
				}

				if mode == "keepfocus-escape" {
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				} else {
					commitKind(t, h, kind)
				}

				if isOpen() {
					t.Fatal("picker stayed open after close")
				}
				switch mode {
				case "keepfocus-commit", "keepfocus-escape":
					ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
					trig := h.MustAccessByRole(ui.RolePopUpButton, "Due")
					if !ed.Focused || trig.Focused {
						t.Fatalf("KeepFocus toolbar %s stole editor focus: editorFocused=%t dueFocused=%t",
							mode, ed.Focused, trig.Focused)
					}
					h.Type("!")
					h.Frame()
					if editorText.Peek() != "hi!" {
						t.Fatalf("editor text after close = %q, want %q", editorText.Peek(), "hi!")
					}
					if mode == "keepfocus-commit" && changes != 1 {
						t.Fatalf("changes = %d, want 1", changes)
					}
				case "normal-commit", "keepfocus-unfocused-commit":
					if changes != 1 {
						t.Fatalf("changes = %d, want 1", changes)
					}
					if !h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused {
						t.Fatalf("%s did not return focus to trigger", mode)
					}
				case "onchange-dest-focus":
					if changes != 1 {
						t.Fatalf("changes = %d, want 1", changes)
					}
					if !h.Focused("Destination") || h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused {
						t.Fatalf("OnChange dest.Focus() was clobbered: destFocused=%t dueFocused=%t",
							h.Focused("Destination"), h.MustAccessByRole(ui.RolePopUpButton, "Due").Focused)
					}
				}
			})
		}
	}
}

func TestCalendarSyncFocusReturnUnmountSkipsStaleCommit(t *testing.T) {
	today := calDay(2026, time.November, 12)
	seedMoment := today.Add(9 * time.Hour)
	replacement := calDay(2026, time.December, 1)
	replacementMoment := replacement.Add(14 * time.Hour)

	for _, kind := range []string{"date", "range", "reel"} {
		t.Run(kind, func(t *testing.T) {
			var fieldState calendar.DateFieldState
			var reelState calendar.DateReelFieldState
			day := ui.NewSignal(today)
			span := ui.NewSignal(calendar.DateRange{Start: today, End: today})
			moment := ui.NewSignal(seedMoment)
			editorText := ui.NewSignal("")
			live := ui.NewSignal(true)
			armUnmount := false
			retired := false
			calls := 0
			staleCallback := false

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ed := ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
					ed.OnFocus(func(on bool) {
						if on && armUnmount {
							armUnmount = false
							live.Set(false)
							day.Set(replacement)
							span.Set(calendar.DateRange{Start: replacement, End: replacement})
							moment.Set(replacementMoment)
						}
					})
					ui.Row().KeepFocus().Children(func() {
						ui.Show(live, func() {
							ui.OnCleanup(func() { retired = true })
							onChange := func() {
								calls++
								if retired {
									staleCallback = true
								}
							}
							switch kind {
							case "date":
								calendar.DatePicker(&fieldState, day, calendar.DatePickerOptions{
									Label:    prop.Str("Due"),
									Today:    constTime(today),
									OnChange: func(time.Time) { onChange() },
								})
							case "range":
								calendar.DateRangePicker(&fieldState, span, calendar.DateRangePickerOptions{
									Label:    prop.Str("Due"),
									Today:    constTime(today),
									OnChange: func(calendar.DateRange) { onChange() },
								})
							case "reel":
								calendar.DateReelPicker(&reelState, moment, calendar.DateReelPickerOptions{
									DateReelOptions: calendar.DateReelOptions{
										Label: prop.Str("Due"),
										Today: constTime(seedMoment),
									},
									OnChange: func(time.Time) { onChange() },
								})
							}
						})
					})
				})
			}, testkit.WithSize(540, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
			h.ClickAt(editor.Bounds.Center())
			h.Frame()

			clickDateField(t, h.Tester, "Due")
			h.SettleFrames(2)

			switch kind {
			case "date":
				armUnmount = true
				calClick(t, h.Tester, "November 15, 2026")
			case "range":
				calClick(t, h.Tester, "November 15, 2026")
				calClick(t, h.Tester, "November 17, 2026")
				armUnmount = true
				calClick(t, h.Tester, "Apply")
			case "reel":
				armUnmount = true
				calClick(t, h.Tester, "Confirm")
			}
			h.SettleFrames(2)

			if !retired {
				t.Fatal("picker instance did not unmount during editor focus return")
			}
			if calls != 0 || staleCallback {
				t.Fatalf("unmounted picker fired OnChange: calls=%d stale=%t", calls, staleCallback)
			}
			switch kind {
			case "date":
				if day.Peek() != replacement {
					t.Fatalf("unmounted date picker overwrote value: got %v, want %v", day.Peek(), replacement)
				}
			case "range":
				want := calendar.DateRange{Start: replacement, End: replacement}
				if span.Peek() != want {
					t.Fatalf("unmounted range picker overwrote value: got %+v, want %+v", span.Peek(), want)
				}
			case "reel":
				if moment.Peek() != replacementMoment {
					t.Fatalf("unmounted reel picker overwrote value: got %v, want %v", moment.Peek(), replacementMoment)
				}
			}
		})
	}
}

func TestCalendarCommitVetoOnHiddenOrIgnoreInput(t *testing.T) {
	today := calDay(2026, time.November, 12)
	seedMoment := today.Add(9 * time.Hour)

	kinds := []string{"date", "range", "reel"}
	modes := []string{
		"onfocus-hidden",
		"onfocus-ignore-input",
		"press-release-ignore-input",
		"press-release-hidden",
	}

	for _, kind := range kinds {
		for _, mode := range modes {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				var fieldState calendar.DateFieldState
				var reelState calendar.DateReelFieldState
				day := ui.NewSignal(today)
				span := ui.NewSignal(calendar.DateRange{Start: today, End: today})
				moment := ui.NewSignal(seedMoment)
				hidden := ui.NewSignal(false)
				ignore := ui.NewSignal(false)
				armFocus := false
				changes := 0
				confirms := 0

				h := testkit.New(t, func() {
					host := ui.Column().Style(s.Padding(16), s.Gap(12))
					if mode == "onfocus-hidden" || mode == "press-release-hidden" {
						host.Hidden(hidden)
					} else {
						host.IgnoreInput(ignore)
					}
					host.Children(func() {
						var trig ui.Element
						switch kind {
						case "date":
							trig = calendar.DatePicker(&fieldState, day, calendar.DatePickerOptions{
								Label:    prop.Str("Due"),
								Today:    constTime(today),
								Confirm:  true,
								OnChange: func(time.Time) { changes++ },
							})
						case "range":
							trig = calendar.DateRangePicker(&fieldState, span, calendar.DateRangePickerOptions{
								Label:    prop.Str("Due"),
								Today:    constTime(today),
								OnChange: func(calendar.DateRange) { changes++ },
							})
						case "reel":
							trig = calendar.DateReelPicker(&reelState, moment, calendar.DateReelPickerOptions{
								DateReelOptions: calendar.DateReelOptions{
									Label:     prop.Str("Due"),
									Today:     constTime(seedMoment),
									Layout:    calendar.DateReelTime,
									Clock:     calendar.DateReelClock24,
									OnConfirm: func(time.Time) { confirms++ },
								},
								OnChange: func(time.Time) { changes++ },
							})
						}
						trig.OnFocus(func(on bool) {
							if !on || !armFocus {
								return
							}
							armFocus = false
							if mode == "onfocus-hidden" {
								hidden.Set(true)
							} else if mode == "onfocus-ignore-input" {
								ignore.Set(true)
							}
						})
					})
				}, testkit.WithSize(540, 620), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				clickDateField(t, h.Tester, "Due")
				h.SettleFrames(2)

				actionLabel := "Apply"
				switch kind {
				case "date":
					calClick(t, h.Tester, "November 15, 2026")
				case "range":
					calClick(t, h.Tester, "November 15, 2026")
					calClick(t, h.Tester, "November 17, 2026")
				case "reel":
					actionLabel = "Confirm"
					calClick(t, h.Tester, "Hour")
					h.Key(0, ui.KeyDown)
				}

				btn := h.MustAccessByRole(ui.RoleButton, actionLabel)
				pt := btn.Bounds.Center()
				switch mode {
				case "onfocus-hidden", "onfocus-ignore-input":
					armFocus = true
					h.ClickAt(pt)
				case "press-release-ignore-input":
					h.Press(pt, 0)
					ignore.Set(true)
					ui.Flush()
					h.Release(pt)
				case "press-release-hidden":
					h.Press(pt, 0)
					hidden.Set(true)
					ui.Flush()
					h.Release(pt)
				}
				h.SettleFrames(2)

				if changes != 0 || confirms != 0 {
					t.Fatalf("%s/%s: unavailable anchor committed: changes=%d confirms=%d", kind, mode, changes, confirms)
				}
				switch kind {
				case "date":
					if !day.Peek().Equal(today) {
						t.Fatalf("date mutated to %v, want %v", day.Peek(), today)
					}
				case "range":
					want := calendar.DateRange{Start: today, End: today}
					if span.Peek() != want {
						t.Fatalf("range mutated to %+v, want %+v", span.Peek(), want)
					}
				case "reel":
					if !moment.Peek().Equal(seedMoment) {
						t.Fatalf("reel mutated to %v, want %v", moment.Peek(), seedMoment)
					}
				}
			})
		}
	}
}

func TestCalendarCommitVetoOnFocusHostClose(t *testing.T) {
	today := calDay(2026, time.November, 12)
	seedMoment := today.Add(9 * time.Hour)

	kinds := []string{"date", "range", "reel"}
	entries := []string{"set-open-false", "open-signal-false"}

	for _, kind := range kinds {
		for _, entry := range entries {
			t.Run(kind+"/"+entry, func(t *testing.T) {
				var fieldState calendar.DateFieldState
				var reelState calendar.DateReelFieldState
				day := ui.NewSignal(today)
				span := ui.NewSignal(calendar.DateRange{Start: today, End: today})
				moment := ui.NewSignal(seedMoment)
				armFocus := false
				changes := 0
				confirms := 0

				isOpen := func() bool {
					if kind == "reel" {
						return reelState.Open()
					}
					return fieldState.Open()
				}

				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
						var trig ui.Element
						switch kind {
						case "date":
							trig = calendar.DatePicker(&fieldState, day, calendar.DatePickerOptions{
								Label:    prop.Str("Due"),
								Today:    constTime(today),
								Confirm:  true,
								OnChange: func(time.Time) { changes++ },
							})
						case "range":
							trig = calendar.DateRangePicker(&fieldState, span, calendar.DateRangePickerOptions{
								Label:    prop.Str("Due"),
								Today:    constTime(today),
								OnChange: func(calendar.DateRange) { changes++ },
							})
						case "reel":
							trig = calendar.DateReelPicker(&reelState, moment, calendar.DateReelPickerOptions{
								DateReelOptions: calendar.DateReelOptions{
									Label:     prop.Str("Due"),
									Today:     constTime(seedMoment),
									Layout:    calendar.DateReelTime,
									Clock:     calendar.DateReelClock24,
									OnConfirm: func(time.Time) { confirms++ },
								},
								OnChange: func(time.Time) { changes++ },
							})
						}
						trig.OnFocus(func(on bool) {
							if !on || !armFocus {
								return
							}
							armFocus = false
							switch entry {
							case "set-open-false":
								if kind == "reel" {
									reelState.SetOpen(false)
								} else {
									fieldState.SetOpen(false)
								}
							case "open-signal-false":
								if kind == "reel" {
									reelState.OpenSignal().Set(false)
								} else {
									fieldState.OpenSignal().Set(false)
								}
							}
						})
					})
				}, testkit.WithSize(540, 620), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				clickDateField(t, h.Tester, "Due")
				h.SettleFrames(2)

				actionLabel := "Apply"
				switch kind {
				case "date":
					calClick(t, h.Tester, "November 15, 2026")
				case "range":
					calClick(t, h.Tester, "November 15, 2026")
					calClick(t, h.Tester, "November 17, 2026")
				case "reel":
					actionLabel = "Confirm"
					calClick(t, h.Tester, "Hour")
					h.Key(0, ui.KeyDown)
				}

				armFocus = true
				calClick(t, h.Tester, actionLabel)
				h.SettleFrames(2)

				if isOpen() || changes != 0 || confirms != 0 {
					t.Fatalf("%s/%s: host close in OnFocus failed to cancel commit: open=%t changes=%d confirms=%d",
						kind, entry, isOpen(), changes, confirms)
				}
				switch kind {
				case "date":
					if !day.Peek().Equal(today) {
						t.Fatalf("date mutated to %v, want %v", day.Peek(), today)
					}
				case "range":
					want := calendar.DateRange{Start: today, End: today}
					if span.Peek() != want {
						t.Fatalf("range mutated to %+v, want %+v", span.Peek(), want)
					}
				case "reel":
					if !moment.Peek().Equal(seedMoment) {
						t.Fatalf("reel mutated to %v, want %v", moment.Peek(), seedMoment)
					}
				}

				// Reopening after cancellation starts fresh from the unchanged value and commits normally.
				clickDateField(t, h.Tester, "Due")
				h.SettleFrames(2)
				if !isOpen() {
					t.Fatal("picker could not reopen after OnFocus cancellation")
				}
				calClick(t, h.Tester, actionLabel)
				h.SettleFrames(2)
				if isOpen() || changes != 1 || (kind == "reel" && confirms != 1) {
					t.Fatalf("reopened commit failed: open=%t changes=%d confirms=%d", isOpen(), changes, confirms)
				}
			})
		}
	}
}
