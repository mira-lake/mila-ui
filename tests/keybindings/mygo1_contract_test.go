package keybindings_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestKeybindingsStateWindowFreeAndFirstReadSubscription(t *testing.T) {
	// Nil State and zero-value State are safe outside an active window.
	var nilSt *keybindings.State
	if nilSt.Query() != "" || nilSt.AddOpen() || nilSt.JSONOpen() || nilSt.Recorder("a") != nil {
		t.Fatal("nil State returned non-zero values")
	}
	nilSt.SetQuery("x")
	nilSt.OpenAddDialog("g", "s")
	nilSt.OpenJSONDialog()
	nilSt.CancelAll()
	nilSt.Close()
	if nilSt.SubmitAdd(keybindings.Data{}, keybindings.Options{}) {
		t.Fatal("nil State SubmitAdd succeeded")
	}

	var st keybindings.State
	if st.SubmitAdd(keybindings.Data{}, keybindings.Options{OnAdd: func(keybindings.AddRequest) error { return nil }}) {
		t.Fatal("empty title SubmitAdd outside window should fail")
	}
	if st.AddError() == "" {
		t.Fatal("expected localized error outside window")
	}

	// First-read reactive subscription on State getters.
	var observed []string
	var mountedSt keybindings.State
	h := testkit.New(t, func() {
		ui.Watch(mountedSt.Query, func(v, _ string) {
			observed = append(observed, v)
		})
		keybindings.Panel(&mountedSt, keybindings.Data{}, keybindings.Options{})
	}, testkit.WithSize(600, 300), testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	mountedSt.SetQuery("find")
	h.Frame()
	if len(observed) < 2 || observed[len(observed)-1] != "find" {
		t.Fatalf("first-read Query subscription missed update: %v", observed)
	}
	mountedSt.Close()
}

func TestKeybindingsCallerDisabledIsolationAndZeroFrameAncestorDisable(t *testing.T) {
	hostA := newTestHost()
	hostB := newTestHost()
	defer hostA.state.Close()
	defer hostB.state.Close()

	ancDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			keybindings.Panel(&hostA.state, hostA.dataSig, keybindings.Options{
				Heading: prop.Str("Locked Panel"),
				OnAdd:   hostA.options().OnAdd,
			}).Disabled(true)

			ui.Box().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
				keybindings.Panel(&hostB.state, hostB.dataSig, hostB.options())
			})
		})
	}, testkit.WithSize(900, 900), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	// Churn data on Locked Panel; caller .Disabled(true) must remain enforced.
	hostA.sync()
	h.SettleFrames(2)
	all := h.AccessAll()
	var lockedAdd, liveAdd ui.AccessInfo
	addFound := 0
	for _, a := range all {
		if a.Role == ui.RoleButton && a.Name == "Add keybinding" {
			if addFound == 0 {
				lockedAdd = a
			} else if addFound == 1 {
				liveAdd = a
			}
			addFound++
		}
	}
	if addFound != 2 {
		t.Fatalf("expected 2 Add keybinding buttons, found %d", addFound)
	}
	if !lockedAdd.Disabled {
		t.Fatal("caller-chained .Disabled(true) did not disable Locked Panel")
	}
	h.ClickAt(ui.Point{X: lockedAdd.Bounds.X + lockedAdd.Bounds.W/2, Y: lockedAdd.Bounds.Y + lockedAdd.Bounds.H/2})
	h.Frame()
	if hostA.state.AddOpen() {
		t.Fatal("caller-disabled Panel opened Add dialog")
	}

	// Press live Add button, disable ancestor with zero intermediate frames, then release.
	cx, cy := liveAdd.Bounds.X+liveAdd.Bounds.W/2, liveAdd.Bounds.Y+liveAdd.Bounds.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	ancDis.Set(true)
	h.Release(ui.Point{X: cx, Y: cy})
	h.Frame()
	if hostB.state.AddOpen() {
		t.Fatal("zero-frame ancestor disable allowed stale release click to open Add dialog")
	}

	// Re-enable ancestor and verify normal click opens Add dialog.
	ancDis.Set(false)
	h.SettleFrames(2)
	h.ClickAt(ui.Point{X: cx, Y: cy})
	h.Frame()
	if !hostB.state.AddOpen() {
		t.Fatal("after ancestor re-enable, Add keybinding click failed")
	}
}

func TestKeybindingsDisabledContract(t *testing.T) {
	var cur *testHost
	opens := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			host := newTestHost()
			cur = host
			ui.OnCleanup(func() { host.state.Close() })
			ui.Watch(host.state.AddOpen, func(open, prev bool) {
				if open && !prev {
					opens++
				}
			})
			return keybindings.Panel(&host.state, host.dataSig, host.options())
		},
		ChurnInternal: func(h *testkit.Harness) {
			cur.state.SetQuery("Editor")
			h.Frame()
			cur.state.SetQuery("")
			cur.sync()
		},
		Trigger: func(h *testkit.Harness) {
			for _, label := range []string{"Add keybinding", "新增快捷键"} {
				if btn, ok := h.AccessByRole(ui.RoleButton, label); ok && btn.Bounds.W > 0 && btn.Bounds.H > 0 {
					h.ClickAt(testkit.AccessCenter(btn))
					h.Frame()
					return
				}
			}
		},
		Fires: func() int { return opens },
	})
}

func TestKeybindingsSecondaryAndMiddleButtonCaptureTransferBlocked(t *testing.T) {
	for _, btn := range []int{1, 2} {
		t.Run(fmt.Sprintf("button=%d", btn), func(t *testing.T) {
			host := newTestHost()
			defer host.state.Close()
			h := testkit.New(t, host.view(), testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			a := h.MustAccessByRole(ui.RoleButton, "Add keybinding").Bounds
			b := h.MustAccessByRole(ui.RoleButton, "Open keybindings JSON").Bounds
			ax, ay := a.X+a.W/2, a.Y+a.H/2
			bx, by := b.X+b.W/2, b.Y+b.H/2

			// Primary press on A, non-primary press on B, primary release on B, non-primary release last.
			h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
			h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
			h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
			h.Frame()
			if host.state.AddOpen() || host.state.JSONOpen() {
				t.Fatalf("button=%d capture transfer triggered dialog: add=%v json=%v", btn, host.state.AddOpen(), host.state.JSONOpen())
			}

			// Subsequent genuine click on Open keybindings JSON works normally.
			clickControl(t, h, ui.RoleButton, "Open keybindings JSON")
			if !host.state.JSONOpen() {
				t.Fatal("subsequent genuine click on Open keybindings JSON failed")
			}
		})
	}
}

func TestKeybindingsStateSwapAndNilFallbackIsolation(t *testing.T) {
	host := newTestHost()
	stA := keybindings.NewState()
	stB := keybindings.NewState()
	defer stA.Close()
	defer stB.Close()

	stA.SetQuery("Editor")
	stB.SetQuery("Terminal")
	active := ui.NewSignal(stA)

	h := testkit.New(t, func() {
		ui.DynamicOn(active.Get, func(st *keybindings.State) {
			keybindings.Panel(st, host.dataSig, host.options())
		})
	}, testkit.WithSize(900, 700), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	if !h.HasText("Editor: Find") || h.HasText("Terminal: Find") {
		t.Fatal("initial stA query did not filter panel")
	}

	// Swap to stB.
	active.Set(stB)
	h.SettleFrames(2)
	if !h.HasText("Terminal: Find") || h.HasText("Editor: Find") {
		t.Fatal("swap to stB did not update filtered panel")
	}

	// Passing nil state must use component-local fallback state isolated from stA and stB.
	active.Set(nil)
	h.SettleFrames(2)
	if !h.HasText("4 bindings") {
		t.Fatal("nil state must fall back to isolated local state")
	}
	clickControl(t, h, ui.RoleButton, "Open keybindings JSON")
	if stA.JSONOpen() || stB.JSONOpen() {
		t.Fatal("local fallback dialog action mutated external states")
	}
}

func TestKeybindingsDataSourceFormsConstantFuncDynamicThemedAndIME(t *testing.T) {
	host := newTestHost()
	defer host.state.Close()

	dark := ui.NewSignal(false)
	subTheme := ui.NewMemo(func() *ui.Theme {
		return theme.Resolve(map[bool]theme.AppearanceMode{false: theme.AppearanceLight, true: theme.AppearanceDark}[dark.Get()], false).Native
	})
	funcGen := ui.NewSignal(1)

	h := testkit.New(t, func() {
		memoData := ui.NewMemoFunc(func() keybindings.Data {
			return keybindings.Data{
				Groups: []keybindings.Group{{ID: "m", Title: "Memo Group"}},
				Items:  []keybindings.Item{{ID: "m.1", Group: "m", Title: "Memo Command", Chord: shortcut.NewChord(ui.Cmd, ui.Key1)}},
			}
		}, nil)
		staticData := keybindings.Data{
			Groups: []keybindings.Group{{ID: "s", Title: "Static Group"}},
			Items:  []keybindings.Item{{ID: "s.1", Group: "s", Title: "Static Command"}},
		}
		funcData := func() keybindings.Data {
			return keybindings.Data{
				Groups: []keybindings.Group{{ID: "f", Title: "Func Group"}},
				Items:  []keybindings.Item{{ID: "f.1", Group: "f", Title: fmt.Sprintf("Func Command %d", funcGen.Get())}},
			}
		}
		var nilSig *ui.Signal[keybindings.Data]

		ui.Themed(subTheme).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				opts := host.options()
				opts.Heading = prop.Str("Static Heading")
				opts.Platform = shortcut.PlatformStandard
				opts.MaxListHeight = 300
				opts.NarrowWidth = 0
				opts.ReplaceOnConflict = true
				opts.HideAddButton = false
				opts.HideJSONButton = false
				keybindings.Panel(&host.state, host.dataSig, opts)

				keybindings.Panel(nil, staticData, keybindings.Options{})
				keybindings.Panel(nil, funcData, keybindings.Options{})
				keybindings.Panel(nil, memoData, keybindings.Options{})
				keybindings.Panel(nil, nilSig, keybindings.Options{})
			})
		})
	}, testkit.WithSize(900, 1400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)

	if !h.HasText("Static Heading") || !h.HasText("Static Command") || !h.HasText("Func Command 1") || !h.HasText("Memo Command") {
		t.Fatal("missing expected heading or DataSource form content")
	}

	funcGen.Set(2)
	h.SettleFrames(2)
	if !h.HasText("Func Command 2") {
		t.Fatal("func() Data DataSource did not update reactively")
	}

	// Dynamic ui.Themed toggle + RTL + locale switch.
	dark.Set(true)
	h.SetDirection(ui.RightToLeft)
	h.SetLocale("zh-Hans")
	h.SettleFrames(2)
	h.SetDirection(ui.LeftToRight)
	h.SetLocale("en")
	h.SettleFrames(2)

	// IME guard in Add dialog Command input: KeyPress/KeyRelease Enter during IME composition must not submit.
	host.state.OpenAddDialog("nav", "Always")
	h.SettleFrames(2)
	cmdField := h.MustAccessByRole(ui.RoleTextField, "Command")
	h.ClickAt(ui.Point{X: cmdField.Bounds.X + cmdField.Bounds.W/2, Y: cmdField.Bounds.Y + cmdField.Bounds.H/2})
	h.Frame()
	h.Compose("nihao", 5)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.Frame()
	if host.addCalls != 0 || host.state.AddError() != "" {
		t.Fatalf("Enter during IME composition submitted Add dialog: calls=%d err=%q", host.addCalls, host.state.AddError())
	}
	h.Compose("", 0)
	h.Type("你好")
	h.Frame()
}

func findRolePrefix(h *testkit.Harness, role ui.AccessRole, prefix string) (ui.AccessInfo, bool) {
	for _, a := range h.AccessAll() {
		if a.Role == role && strings.HasPrefix(a.Name, prefix) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func TestKeybindingsDesktopRowActionsBlockSecondaryAndMiddleSteal(t *testing.T) {
	for _, tc := range []struct {
		name   string
		action string
		want   shortcut.Chord
	}{
		{"Reset", "Reset shortcut", shortcut.NewChord(ui.Cmd, ui.KeyK)},
		{"Clear", "Clear shortcut", shortcut.Chord{}},
	} {
		for _, btn := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/button=%d", tc.name, btn), func(t *testing.T) {
				host := newTestHost()
				defer host.state.Close()
				// Modify nav.palette so both Reset (differs from default Cmd+K) and Clear (non-zero) are active.
				origChord := shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyU)
				host.items[0].Chord = origChord
				host.sync()
				host.state.SetQuery("Command Palette")

				chordChanges := 0
				h := testkit.New(t, func() {
					opts := host.options()
					baseChange := opts.OnChordChange
					opts.OnChordChange = func(id string, detail shortcut.ChangeDetail) {
						chordChanges++
						baseChange(id, detail)
					}
					keybindings.Panel(&host.state, host.dataSig, opts)
				}, testkit.WithSize(1000, 700), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.SettleFrames(2)

				// Hover the desktop row recorder so hover-revealed Clear shortcut is visible alongside Reset shortcut.
				recBtn, ok := findRolePrefix(h, ui.RoleButton, "Command Palette:")
				if !ok {
					t.Fatal("missing Command Palette recorder trigger")
				}
				h.MoveTo(ui.Point{X: recBtn.Bounds.X + recBtn.Bounds.W/2, Y: recBtn.Bounds.Y + recBtn.Bounds.H/2})
				h.SettleFrames(2)

				src := h.MustAccessByRole(ui.RoleButton, "Add keybinding").Bounds
				tgt := h.MustAccessByRole(ui.RoleButton, tc.action).Bounds
				ax, ay := src.X+src.W/2, src.Y+src.H/2
				bx, by := tgt.X+tgt.W/2, tgt.Y+tgt.H/2

				// Primary press on sibling A, non-primary press on desktop row action B, primary release on B, non-primary release last.
				h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
				h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
				h.Frame()

				if chordChanges != 0 || !host.items[0].Chord.Equal(origChord) {
					t.Fatalf("desktop %s button=%d steal mutated binding: calls=%d chord=%v", tc.action, btn, chordChanges, host.items[0].Chord)
				}

				// Keep row hovered and verify a subsequent genuine click succeeds.
				h.MoveTo(ui.Point{X: recBtn.Bounds.X + recBtn.Bounds.W/2, Y: recBtn.Bounds.Y + recBtn.Bounds.H/2})
				h.SettleFrames(2)
				tgt = h.MustAccessByRole(ui.RoleButton, tc.action).Bounds
				h.ClickAt(ui.Point{X: tgt.X + tgt.W/2, Y: tgt.Y + tgt.H/2})
				h.Frame()

				if chordChanges != 1 || !host.items[0].Chord.Equal(tc.want) {
					t.Fatalf("genuine desktop %s click after blocked steal failed: calls=%d chord=%v want=%v", tc.action, chordChanges, host.items[0].Chord, tc.want)
				}
			})
		}
	}
}

func TestKeybindingsAddDialogRecorderZeroFrameAncestorDisable(t *testing.T) {
	host := newTestHost()
	defer host.state.Close()
	ancDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Box().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
			keybindings.Panel(&host.state, host.dataSig, host.options())
		})
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)

	origChord := shortcut.NewChord(ui.Cmd|ui.Shift, ui.KeyJ)
	host.state.OpenAddDialog("nav", "Always")
	host.state.SetAddTitle("My Custom")
	host.state.SetAddChord(origChord)
	host.state.SetAddError("Keep error")
	h.SettleFrames(2)

	// 1. Start recording in Add dialog, disable panel ancestor with ZERO Frame, send non-conflicting chord.
	recTrigger, ok := findRolePrefix(h, ui.RoleButton, "Shortcut:")
	if !ok {
		t.Fatal("missing Add dialog Shortcut recorder trigger")
	}
	h.ClickAt(ui.Point{X: recTrigger.Bounds.X + recTrigger.Bounds.W/2, Y: recTrigger.Bounds.Y + recTrigger.Bounds.H/2})
	h.Frame()
	if !host.state.AddRecorder.Recording() {
		t.Fatal("AddRecorder did not enter recording mode")
	}
	ancDis.Set(true) // Zero intermediate Frame!
	h.KeyPress(ui.Cmd|ui.Shift, ui.KeyP)
	h.KeyRelease(ui.Cmd|ui.Shift, ui.KeyP)
	if !host.state.AddChord().Equal(origChord) || host.state.AddError() != "Keep error" || host.addCalls != 0 {
		t.Fatalf("zero-frame ancestor disable allowed recording key to mutate Add draft: chord=%v err=%q calls=%d", host.state.AddChord(), host.state.AddError(), host.addCalls)
	}

	// Re-enable ancestor and settle; dialog restores with original chord & error intact.
	h.SettleFrames(2)
	ancDis.Set(false)
	h.SettleFrames(2)
	host.state.AddRecorder.Cancel()
	h.Frame()

	// 2. Focus recorder idle, disable panel ancestor with ZERO Frame, press Backspace clear key.
	recTrigger, ok = findRolePrefix(h, ui.RoleButton, "Shortcut:")
	if !ok {
		t.Fatal("missing Add dialog Shortcut recorder trigger after restore")
	}
	h.ClickAt(ui.Point{X: recTrigger.Bounds.X + recTrigger.Bounds.W/2, Y: recTrigger.Bounds.Y + recTrigger.Bounds.H/2})
	h.Frame()
	host.state.AddRecorder.Cancel() // stay focused on trigger without recording
	h.Frame()
	ancDis.Set(true) // Zero intermediate Frame!
	h.KeyPress(0, ui.KeyBackspace)
	h.KeyRelease(0, ui.KeyBackspace)
	if !host.state.AddChord().Equal(origChord) || host.state.AddError() != "Keep error" {
		t.Fatalf("zero-frame ancestor disable allowed Backspace to clear Add draft: chord=%v err=%q", host.state.AddChord(), host.state.AddError())
	}

	// 3. Re-enable, press guarded Clear button, disable ancestor with ZERO Frame, release Clear button.
	h.SettleFrames(2)
	ancDis.Set(false)
	h.SettleFrames(2)
	clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear shortcut").Bounds
	cx, cy := clearBtn.X+clearBtn.W/2, clearBtn.Y+clearBtn.H/2
	h.Press(ui.Point{X: cx, Y: cy}, 0)
	ancDis.Set(true) // Zero intermediate Frame!
	h.Release(ui.Point{X: cx, Y: cy})
	if !host.state.AddChord().Equal(origChord) || host.state.AddError() != "Keep error" {
		t.Fatalf("zero-frame ancestor disable allowed Clear button release to clear Add draft: chord=%v err=%q", host.state.AddChord(), host.state.AddError())
	}

	// 4. Re-enable and verify normal Clear click clears chord cleanly.
	h.SettleFrames(2)
	ancDis.Set(false)
	h.SettleFrames(2)
	clearBtn = h.MustAccessByRole(ui.RoleButton, "Clear shortcut").Bounds
	h.ClickAt(ui.Point{X: clearBtn.X + clearBtn.W/2, Y: clearBtn.Y + clearBtn.H/2})
	h.Frame()
	if !host.state.AddChord().IsZero() || host.state.AddError() != "" {
		t.Fatalf("normal Add Clear click failed after re-enable: chord=%v err=%q", host.state.AddChord(), host.state.AddError())
	}
}

func TestKeybindingsDialogHeaderCloseAndEscapeProtection(t *testing.T) {
	findHeaderClose := func(t *testing.T, h *testkit.Harness) ui.AccessInfo {
		t.Helper()
		return h.MustAccessByRole(ui.RoleButton, "Close dialog")
	}

	for _, tc := range []struct {
		name        string
		openerName  string
		otherBtn    string
		isOpen      func(*keybindings.State) bool
		dialogTitle string
	}{
		{
			name:        "AddDialog",
			openerName:  "Add keybinding",
			otherBtn:    "Cancel",
			isOpen:      func(st *keybindings.State) bool { return st.AddOpen() },
			dialogTitle: "Add Keybinding",
		},
		{
			name:        "JSONDialog",
			openerName:  "Open keybindings JSON",
			otherBtn:    "Copy JSON",
			isOpen:      func(st *keybindings.State) bool { return st.JSONOpen() },
			dialogTitle: "Keybindings Overrides JSON",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := newTestHost()
			defer host.state.Close()
			ancDis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Box().Disabled(ancDis).Style(s.Width(s.Fill)).Children(func() {
					keybindings.Panel(&host.state, host.dataSig, host.options())
				})
			}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(2)

			// Open dialog via its real toolbar opener button so DialogBase captures focus return target.
			clickControl(t, h, ui.RoleButton, tc.openerName)
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s did not open", tc.name)
			}

			// 1. Secondary & middle button steal on header X close button (non-primary released last).
			for _, btn := range []int{1, 2} {
				other := h.MustAccessByRole(ui.RoleButton, tc.otherBtn).Bounds
				xBtn := findHeaderClose(t, h).Bounds
				ax, ay := other.X+other.W/2, other.Y+other.H/2
				bx, by := xBtn.X+xBtn.W/2, xBtn.Y+xBtn.H/2

				h.PressButton(ui.Point{X: ax, Y: ay}, 0, 1)
				h.PressButton(ui.Point{X: bx, Y: by}, btn, 1)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, 0)
				h.ReleaseButton(ui.Point{X: bx, Y: by}, btn)
				h.Frame()

				if !tc.isOpen(&host.state) {
					t.Fatalf("%s button=%d steal on header X closed host open signal", tc.name, btn)
				}
				if _, ok := h.AccessByRole(ui.RoleDialog, tc.dialogTitle); !ok {
					t.Fatalf("%s button=%d steal on header X unmounted dialog", tc.name, btn)
				}
			}

			// 2. Normal click on header X after blocked steals closes cleanly and restores focus to opener.
			xBtn := findHeaderClose(t, h).Bounds
			h.ClickAt(ui.Point{X: xBtn.X + xBtn.W/2, Y: xBtn.Y + xBtn.H/2})
			h.SettleFrames(2)
			if tc.isOpen(&host.state) {
				t.Fatalf("%s normal header X click did not close dialog", tc.name)
			}
			if opener, ok := h.AccessByRole(ui.RoleButton, tc.openerName); !ok || !opener.Focused {
				t.Fatalf("%s normal header X close did not restore focus to opener %q: ok=%v info=%+v", tc.name, tc.openerName, ok, opener)
			}

			// Re-open dialog via opener for zero-frame ancestor disable checks.
			clickControl(t, h, ui.RoleButton, tc.openerName)
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s did not reopen", tc.name)
			}

			// 3. Press header X -> zero-frame ancestor disable -> release X: host open stays true, restores on re-enable.
			xBtn = findHeaderClose(t, h).Bounds
			xx, xy := xBtn.X+xBtn.W/2, xBtn.Y+xBtn.H/2
			h.Press(ui.Point{X: xx, Y: xy}, 0)
			ancDis.Set(true) // Zero intermediate Frame!
			h.Release(ui.Point{X: xx, Y: xy})
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s zero-frame ancestor disable on X release cleared host open signal", tc.name)
			}
			h.SettleFrames(2)
			ancDis.Set(false)
			h.SettleFrames(2)
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s host open lost across disable/re-enable cycle", tc.name)
			}
			if _, ok := h.AccessByRole(ui.RoleDialog, tc.dialogTitle); !ok {
				t.Fatalf("%s did not restore after re-enable following X zero-frame disable", tc.name)
			}

			// 4. Zero-frame ancestor disable -> Escape: host open stays true, restores on re-enable.
			ancDis.Set(true) // Zero intermediate Frame!
			h.Key(0, ui.KeyEscape)
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s zero-frame ancestor disable on Escape cleared host open signal", tc.name)
			}
			h.SettleFrames(2)
			ancDis.Set(false)
			h.SettleFrames(2)
			if !tc.isOpen(&host.state) {
				t.Fatalf("%s host open lost after Escape zero-frame disable", tc.name)
			}
			if _, ok := h.AccessByRole(ui.RoleDialog, tc.dialogTitle); !ok {
				t.Fatalf("%s did not restore after re-enable following Escape zero-frame disable", tc.name)
			}

			// 5. Final normal click on header X after restore closes dialog cleanly.
			xBtn = findHeaderClose(t, h).Bounds
			h.ClickAt(ui.Point{X: xBtn.X + xBtn.W/2, Y: xBtn.Y + xBtn.H/2})
			h.SettleFrames(2)
			if tc.isOpen(&host.state) {
				t.Fatalf("%s normal header X click after restore did not close dialog", tc.name)
			}
		})
	}
}
