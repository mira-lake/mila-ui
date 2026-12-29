package keybindings_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/keybindings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func panelHarness(t *testing.T, h *testHost) *testkit.Harness {
	t.Helper()
	tt := testkit.New(t, h.view(), testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)
	return tt
}

func TestStableRowReset(t *testing.T) {
	h := newTestHost()
	h.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	h.sync()
	tt := panelHarness(t, h)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Clear shortcut"); ok {
		t.Error("hidden clear exposed")
	}
	p := tt.MustAccessByRole(ui.RoleButton, "Reset shortcut").Bounds.Center()
	tt.MoveTo(p)
	tt.Frame()
	tt.ClickAt(p)
	if h.items[0].Chord != h.items[0].Default {
		t.Errorf("original reset location produced %v", h.items[0].Chord)
	}
	h.items[0].Chord = shortcut.Chord{}
	h.sync()
	tt.Resize(500, 800)
	tt.SettleFrames(3)
	tt.MustAccessByRole(ui.RoleButton, "Reset shortcut")
}

func TestAddConfirmationRequiresVisibleConflicts(t *testing.T) {
	h := newTestHost()
	tt := panelHarness(t, h)
	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	h.state.SetAddTitle("Custom")
	clickControl(t, tt, ui.RoleButton, "Shortcut: Record shortcut")
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	p := tt.MustAccessByRole(ui.RoleButton, "Transfer").Bounds.Center()
	tt.Press(p, 0)
	h.items[1].Chord = h.items[0].Chord
	h.sync()
	tt.Frame()
	tt.Release(p)
	tt.Frame()
	if h.state.SubmitAdd(h.data(), h.options()) || h.addCalls != 0 {
		t.Fatal("accepted unseen conflict")
	}
	if !h.state.AddRecorder.HasConflict() {
		t.Fatal("updated confirmation missing")
	}
	first := h.items[0]
	if c, ok := h.state.AddRecorder.Conflict(); !ok || c.ID != first.ID || c.Scope != first.Scope || c.Label != first.Title {
		t.Errorf("first conflict = %+v", c)
	}
	if !strings.Contains(strings.Join(tt.Texts(), " "), "2 · Command Palette, Toggle Diff (!terminalFocus)") {
		t.Errorf("missing owners in confirmation: %v", tt.Texts())
	}
	clickControl(t, tt, ui.RoleButton, "Transfer")
	if !h.state.SubmitAdd(h.data(), h.options()) || !h.lastAddReq.ConfirmedConflict {
		t.Fatal("displayed conflicts not confirmed")
	}
}

func TestRejectedEditsFollowHost(t *testing.T) {
	h := newTestHost()
	o := h.options()
	o.OnChordChange = func(string, shortcut.ChangeDetail) { h.sync() }
	o.OnScopeChange = func(string, string) { h.sync() }
	tt := testkit.New(t, func() { keybindings.Panel(&h.state, h.dataSig, o) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	label := "Command Palette: " + h.items[0].Chord.Spoken(shortcut.PlatformAuto)
	clickControl(t, tt, ui.RoleButton, label)
	tt.Key(ui.Cmd, ui.KeyU)
	tt.SettleFrames(2)
	if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
		t.Error("rejected chord retained")
	}
	clickControl(t, tt, ui.RolePopUpButton, "Command Palette When")
	clickControl(t, tt, ui.RoleListItem, "diffFocus")
	tt.SettleFrames(3)
	if tt.HasText("diffFocus") {
		t.Error("rejected scope retained")
	}
}

func TestDisabledDialogTitle(t *testing.T) {
	h := newTestHost()
	disabled := ui.NewSignal(false)
	tt := testkit.New(t, func() { keybindings.Panel(&h.state, h.dataSig, h.options()).Disabled(disabled) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	tt.Type("test")
	tt.Frame()
	h.state.SetAddError("error")
	tt.Frame()
	disabled.Set(true)
	tt.Type("Q")
	tt.Frame()
	if h.state.AddTitle() != "test" || h.state.AddError() != "error" {
		t.Errorf("title=%q error=%q", h.state.AddTitle(), h.state.AddError())
	}
}

func TestScopeFocusAcrossResize(t *testing.T) {
	h := newTestHost()
	tt := panelHarness(t, h)
	label := "Command Palette When"
	clickControl(t, tt, ui.RolePopUpButton, label)
	tt.Key(0, ui.KeyEscape)
	tt.SettleFrames(3)
	if !tt.MustAccessByRole(ui.RolePopUpButton, label).Focused {
		t.Fatal("scope focus missing before resize")
	}
	tt.Resize(500, 800)
	tt.SettleFrames(3)
	if !tt.MustAccessByRole(ui.RolePopUpButton, label).Focused {
		t.Fatal("scope focus lost")
	}
}

func TestMountedResetKeepsRecorderConnected(t *testing.T) {
	h := newTestHost()
	tt := panelHarness(t, h)
	h.state.Reset()
	tt.Frame()
	clickControl(t, tt, ui.RoleButton, "Command Palette: "+h.items[0].Chord.Spoken(shortcut.PlatformAuto))
	if !h.state.Recorder(h.items[0].ID).Recording() {
		t.Fatal("disconnected recorder")
	}
	h.state.CancelAll()
	tt.Key(ui.Cmd, ui.KeyU)
	if h.items[0].Chord != h.items[0].Default {
		t.Fatal("cancel missed active capture")
	}
	h.state.OpenAddDialog("", "")
	h.state.SetAddTitle("draft")
	tt.Frame()
	h.state.Reset()
	tt.Frame()
	if h.state.AddOpen() || h.state.AddTitle() != "" {
		t.Error("draft survived reset")
	}
}

func TestEmptyScopeSelection(t *testing.T) {
	h := newTestHost()
	h.scopes = append(h.scopes[:1:1], keybindings.ScopeOption{Label: "Global"})
	h.sync()
	tt := panelHarness(t, h)
	clickControl(t, tt, ui.RolePopUpButton, "Command Palette When")
	clickControl(t, tt, ui.RoleListItem, "Global")
	if h.items[0].Scope != "" {
		t.Fatal(h.items[0].Scope)
	}
	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	h.state.SetAddTitle("Custom")
	clickControl(t, tt, ui.RolePopUpButton, "When")
	clickControl(t, tt, ui.RoleListItem, "Global")
	if !h.state.SubmitAdd(h.data(), h.options()) || h.lastAddReq.Scope != "" {
		t.Fatal(h.lastAddReq)
	}
}

func TestDraftErrorTracksLocale(t *testing.T) {
	h := newTestHost()
	tt := panelHarness(t, h)
	clickControl(t, tt, ui.RoleButton, "Add keybinding")
	h.state.SubmitAdd(h.data(), h.options())
	tt.Frame()
	old := h.state.AddError()
	tt.SetLocale("zh-CN")
	tt.SettleFrames(3)
	if old == "" || tt.HasText(old) {
		t.Errorf("stale error %q", old)
	}
}

func BenchmarkPanelSearch(b *testing.B) {
	for _, long := range []bool{false, true} {
		name, n, q1, q2 := "equivalent", 100, "pa", "PA"
		if long {
			name, n, q1, q2 = "group", 1000, "missing1", "missing2"
		}
		b.Run(name, func(b *testing.B) {
			h := newTestHost()
			it := h.items[0]
			h.items = nil
			if long {
				h.groups[0].Title = strings.Repeat("x", 65536)
			}
			for i := range n {
				it.ID = strconv.Itoa(i)
				it.Chord = shortcut.Chord{}
				h.items = append(h.items, it)
			}
			h.sync()
			h.state.SetQuery(q1)
			tt := testkit.New(b, h.view(), testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			tt.SettleFrames(3)
			for b.Loop() {
				q1, q2 = q2, q1
				h.state.SetQuery(q1)
				tt.Frame()
			}
		})
	}
}

func TestResetClosesDraftAcrossRemount(t *testing.T) {
	host := newTestHost()
	show := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(show, func() { ui.OnCleanup(host.state.Reset); keybindings.Panel(&host.state, host.dataSig, host.options()) })
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	host.state.OpenAddDialog("nav", "Always")
	host.state.SetAddTitle("draft")
	tt.Frame()
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	if host.state.AddOpen() || host.state.AddTitle() != "" {
		t.Fatal("draft reopened after reset")
	}
}

func TestRowResetRejectsHostReplacement(t *testing.T) {
	host := newTestHost()
	host.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	host.sync()
	tt := panelHarness(t, host)
	tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Reset shortcut").Bounds.Center())
	tt.Frame()
	p := tt.MustAccessByRole(ui.RoleButton, "Reset shortcut").Bounds.Center()
	tt.Press(p, 0)
	next := shortcut.NewChord(ui.Cmd, ui.KeyL)
	host.items[0].Chord = next
	host.sync()
	tt.Frame()
	tt.Release(p)
	if host.items[0].Chord != next {
		t.Fatal("reset overwrote replacement")
	}
}

func BenchmarkChordSearchMiss(b *testing.B) {
	it := keybindings.Item{Chord: shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyP)}
	for b.Loop() {
		if keybindings.MatchesQuery(it, "", nil, shortcut.PlatformStandard, "missing") {
			b.Fatal("unexpected match")
		}
	}
}

func TestUnlistedScopes(t *testing.T) {
	h := newTestHost()
	h.items[0].Scope = ""
	h.items[1].Scope = ":custom"
	h.sync()
	tt := panelHarness(t, h)
	check := func(label, want string) {
		t.Helper()
		tt.SettleFrames(2)
		if got := tt.MustAccessByRole(ui.RolePopUpButton, label).Value; got != want {
			t.Errorf("%s value = %q, want %q", label, got, want)
		}
	}
	check("Command Palette When", "")
	check("Toggle Diff When", ":custom")
	h.state.OpenAddDialog("nav", "unlisted")
	check("When", "unlisted")
	h.state.SetAddScope("")
	check("When", "")
	h.scopes = append(h.scopes, keybindings.ScopeOption{Label: "Global"})
	h.sync()
	check("When", "Global")
}

func TestLongTitleKeepsScopeInteractive(t *testing.T) {
	h := newTestHost()
	h.items[0].Title = strings.Repeat("Command ", 9) + "Palette"
	h.items[0].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
	h.sync()
	tt := panelHarness(t, h)
	tt.Resize(612, 800) // 580 inside the host padding.
	tt.SettleFrames(3)
	label := h.items[0].Title + " When"
	bounds := tt.MustAccessByRole(ui.RolePopUpButton, label).Bounds
	reset := tt.MustAccessByRole(ui.RoleButton, "Reset shortcut").Bounds
	if bounds.W < 40 || bounds.X+bounds.W > reset.X {
		t.Fatalf("scope=%v reset=%v", bounds, reset)
	}
	tt.ClickAt(bounds.Center())
	clickControl(t, tt, ui.RoleListItem, "diffFocus")
	if h.items[0].Scope != "diffFocus" {
		t.Fatal("scope did not change")
	}
}

func TestPanelCleanupReleasesRecorders(t *testing.T) {
	h := newTestHost()
	show := ui.NewSignal(true)
	tt := testkit.New(t, func() {
		ui.Show(show, func() {
			keybindings.Panel(&h.state, h.dataSig, h.options())
			ui.OnCleanup(h.state.Reset)
		})
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	before := h.state.Recorder(h.items[0].ID)
	show.Set(false)
	tt.Frame()
	if h.state.Recorder(h.items[0].ID) == before {
		t.Fatal("retired recorder retained after cleanup")
	}
}

func BenchmarkAddCapture(b *testing.B) {
	for _, n := range []int{1, 30000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			h := newTestHost()
			it := h.items[0]
			h.items = make([]keybindings.Item, n)
			for i := range h.items {
				it.ID = strconv.Itoa(i)
				h.items[i] = it
			}
			h.sync()
			h.state.SetQuery("unmatched")
			tt := testkit.New(b, h.view(), testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
			h.state.OpenAddDialog("nav", "Always")
			tt.SettleFrames(3)
			k := ui.KeyL
			for b.Loop() {
				h.state.AddRecorder.Start()
				tt.Frame()
				tt.Key(ui.Cmd, k)
				if h.state.AddChord().Key != k {
					b.Fatal("candidate not recorded")
				}
				if k == ui.KeyL {
					k = ui.KeyU
				} else {
					k = ui.KeyL
				}
			}
		})
	}
}

func TestDelayedPublicationChecksDisplayedBinding(t *testing.T) {
	for _, scopeFirst := range []bool{false, true} {
		host := newTestHost()
		host.items[0].Scope = "editorFocus"
		host.items[3].Chord = shortcut.NewChord(ui.Cmd, ui.KeyU)
		host.sync()
		o := host.options()
		var edits int
		o.OnChordChange = func(string, shortcut.ChangeDetail) { edits++ }
		o.OnScopeChange = func(string, string) { edits++ }
		h := testkit.New(t, func() { keybindings.Panel(&host.state, host.dataSig, o) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		chord := func() {
			clickControl(t, h, ui.RoleButton, "Command Palette: "+host.items[0].Chord.Spoken(shortcut.PlatformAuto))
			h.Key(ui.Cmd, ui.KeyU)
			h.SettleFrames(2)
		}
		scope := func() {
			clickControl(t, h, ui.RolePopUpButton, "Command Palette When")
			clickControl(t, h, ui.RoleListItem, "terminalFocus")
		}
		first, second := chord, scope
		if scopeFirst {
			first, second = scope, chord
		}
		first()
		if edits != 1 {
			t.Fatalf("scope first %t: initial edit missing", scopeFirst)
		}
		second()
		if edits != 1 {
			t.Errorf("scope first %t: accepted %d edits despite conflict", scopeFirst, edits)
		}
	}
}

func TestRowResetRequiresConflictDecision(t *testing.T) {
	for _, transfer := range []bool{true, false} {
		h := newTestHost()
		h.replaceSig.Set(transfer)
		h.items[0].Chord = shortcut.Chord{}
		h.items[1].Chord = h.items[0].Default
		h.sync()
		tt := panelHarness(t, h)
		clickControl(t, tt, ui.RoleButton, "Reset shortcut")
		if !h.items[0].Chord.IsZero() || h.items[1].Chord.IsZero() || !h.state.Recorder("nav.palette").HasConflict() {
			t.Fatalf("reset bypassed confirmation: %v", h.items)
		}
		clickControl(t, tt, ui.RoleButton, "Keep current")
		if !h.items[0].Chord.IsZero() || h.items[1].Chord.IsZero() {
			t.Fatal("cancel changed bindings")
		}
		clickControl(t, tt, ui.RoleButton, "Reset shortcut")
		action := "Share"
		if transfer {
			action = "Transfer"
		}
		clickControl(t, tt, ui.RoleButton, action)
		if h.items[0].Chord != h.items[0].Default || h.items[1].Chord.IsZero() != transfer {
			t.Fatal("wrong conflict result")
		}
	}
}

func TestRowConflictExplainsPolicy(t *testing.T) {
	for _, transfer := range []bool{true, false} {
		h := newTestHost()
		h.replaceSig.Set(transfer)
		tt := panelHarness(t, h)
		clickControl(t, tt, ui.RoleButton, "Command Palette: "+h.items[0].Chord.Spoken(shortcut.PlatformAuto))
		tt.Key(ui.Cmd, ui.KeyD)
		tt.SettleFrames(3)
		want := "This action and “Toggle Diff” will share this shortcut."
		if transfer {
			want = "“Toggle Diff” will lose this shortcut."
		}
		if !tt.HasText(want) {
			t.Errorf("missing %q in %v", want, tt.Texts())
		}
	}
}

func TestResetPositionNeverClears(t *testing.T) {
	h := newTestHost()
	h.items[0].Chord = shortcut.Chord{}
	h.sync()
	tt := panelHarness(t, h)
	tt.SetLocale("zh-Hans")
	tt.SettleFrames(2)
	p := tt.MustAccessByRole(ui.RoleButton, "恢复默认快捷键").Bounds.Center()
	tt.MoveTo(p)
	tt.Frame()
	tt.ClickAt(p)
	tt.SettleFrames(3)
	clear := tt.MustAccessByRole(ui.RoleButton, "清除快捷键").Bounds
	if clear.X < p.X+clear.W/2 {
		t.Fatalf("reset center %v overlaps subsequent clear %v", p, clear)
	}
	tt.ClickAt(p)
	if h.items[0].Chord != h.items[0].Default {
		t.Fatal("repeat reset cleared the restored binding")
	}
}

func TestRowResetScopeOnly(t *testing.T) {
	h := newTestHost()
	h.items[0].Scope = "editorFocus"
	h.sync()
	tt := panelHarness(t, h)
	clickControl(t, tt, ui.RoleButton, "Reset binding")
	if h.items[0].Scope != h.items[0].DefaultScope {
		t.Fatal("scope not restored")
	}
}

func TestRowResetHostOrder(t *testing.T) {
	for _, mode := range []string{"direct", "next frame", "row scope", "detail scope"} {
		t.Run(mode, func(t *testing.T) {
			h := newTestHost()
			it := &h.items[2]
			it.Scope, it.Chord = "Always", shortcut.Chord{}
			h.items[1].Chord = it.Default
			transfer := mode == "row scope" || mode == "detail scope"
			h.replaceSig.Set(transfer)
			h.sync()
			opts := h.options()
			var calls string
			publish := func() {
				if mode != "next frame" {
					h.sync()
				}
			}
			opts.OnScopeChange = func(id, scope string) {
				calls += "scope"
				h.items[h.indexOf(id)].Scope = scope
				publish()
			}
			opts.OnChordChange = func(id string, d shortcut.ChangeDetail) {
				calls += "chord"
				if d.Scope != it.DefaultScope || d.Current != it.Default || d.Reason != shortcut.ChangeUseAnyway || d.Conflict == nil || d.Conflict.ID != h.items[1].ID {
					t.Errorf("wrong reset detail %+v", d)
				}
				if transfer {
					scope := d.Scope
					if mode == "row scope" {
						scope = h.items[h.indexOf(id)].Scope
					}
					for i, other := range h.items {
						if other.ID != id && other.Chord == d.Current && testScopesOverlap(scope, other.Scope) {
							h.items[i].Chord = shortcut.Chord{}
						}
					}
				}
				h.items[h.indexOf(id)].Chord = d.Current
				publish()
			}
			tt := resetHarness(t, h, opts)
			clickControl(t, tt, ui.RoleButton, "Reset binding")
			if calls != "" {
				t.Fatal("edited before confirmation")
			}
			action := "Share"
			if transfer {
				action = "Transfer"
			}
			clickControl(t, tt, ui.RoleButton, action)
			tt.Frame()
			if mode == "next frame" {
				h.sync()
				tt.Frame()
			}
			if calls != "scopechord" || it.IsModified() || h.items[3].Chord != it.Default || h.items[1].Chord.IsZero() != transfer {
				t.Fatalf("calls %q, items %v", calls, h.items)
			}
		})
	}
}

func resetHarness(t *testing.T, h *testHost, opts keybindings.Options) *testkit.Harness {
	t.Helper()
	tt := testkit.New(t, func() { keybindings.Panel(&h.state, h.dataSig, opts) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SettleFrames(2)
	return tt
}

func TestRowResetCallbackAvailability(t *testing.T) {
	h := newTestHost()
	h.items[0].Scope = "terminalFocus"
	h.items[0].Chord = shortcut.Chord{}
	h.items[1].Chord = h.items[0].Default
	h.items[1].Default = h.items[1].Chord
	h.sync()
	opts := h.options()
	opts.OnScopeChange = nil
	tt := resetHarness(t, h, opts)
	clickControl(t, tt, ui.RoleButton, "Reset shortcut")
	if h.items[0].Chord != h.items[0].Default || h.items[0].Scope != "terminalFocus" || h.items[1].Chord.IsZero() {
		t.Fatal("chord-only reset changed scope or unrelated binding")
	}
}

func TestScopeEditorCannotResetReadOnlyBinding(t *testing.T) {
	h := newTestHost()
	h.items[0].Scope = "terminalFocus"
	h.sync()
	opts := h.options()
	opts.OnChordChange = nil
	tt := resetHarness(t, h, opts)
	for _, label := range []string{"Reset shortcut", "Reset binding"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, label); ok {
			t.Errorf("unexpected %q without a chord callback", label)
		}
	}
}

func TestRowResetScopeConflict(t *testing.T) {
	for _, conflict := range []bool{true, false} {
		h := newTestHost()
		h.items[0].Scope = "terminalFocus"
		if conflict {
			h.items[1].Chord = h.items[0].Default
		}
		h.sync()
		opts := h.options()
		change := opts.OnChordChange
		opts.OnChordChange = func(id string, d shortcut.ChangeDetail) {
			if !conflict || d.Reason != shortcut.ChangeUseAnyway || d.Conflict == nil {
				t.Errorf("unexpected chord change %+v", d)
			}
			change(id, d)
		}
		tt := resetHarness(t, h, opts)
		clickControl(t, tt, ui.RoleButton, "Reset binding")
		if conflict {
			clickControl(t, tt, ui.RoleButton, "Transfer")
		}
		if h.items[0].IsModified() || h.items[1].Chord.IsZero() != conflict {
			t.Fatal("wrong scope-only reset")
		}
	}
}

func TestRowResetTargetChangeCancels(t *testing.T) {
	for _, field := range []string{"default", "scope", "custom"} {
		t.Run(field, func(t *testing.T) {
			h := newTestHost()
			h.items[0].Chord = shortcut.Chord{}
			h.items[1].Chord = h.items[0].Default
			h.sync()
			tt := panelHarness(t, h)
			clickControl(t, tt, ui.RoleButton, "Reset shortcut")
			rec := h.state.Recorder(h.items[0].ID)
			if !rec.HasConflict() {
				t.Fatal("missing initial conflict")
			}
			switch field {
			case "default":
				h.items[0].Default = shortcut.NewChord(ui.Cmd, ui.KeyL)
			case "scope":
				h.items[0].DefaultScope = "diffFocus"
			case "custom":
				h.items[0].Custom = true
			}
			h.sync()
			tt.SettleFrames(3)
			if rec.HasConflict() || tt.HasText("Transfer") {
				t.Fatal("stale reset prompt")
			}
		})
	}
}

func TestRowResetKeyboardFocus(t *testing.T) {
	for _, confirm := range []bool{false, true} {
		h := newTestHost()
		h.items[0].Chord = shortcut.Chord{}
		if confirm {
			h.items[1].Chord = h.items[0].Default
		}
		h.sync()
		tt := panelHarness(t, h)
		tt.MustFocus("Reset shortcut")
		tt.Key(0, ui.KeyEnter)
		tt.SettleFrames(3)
		if confirm {
			tt.MustFocus("Transfer")
			tt.Key(0, ui.KeyEnter)
			tt.SettleFrames(3)
		}
		label := "Command Palette: " + h.items[0].Default.Spoken(shortcut.PlatformAuto)
		if h.items[0].IsModified() || !tt.Focused(label) {
			t.Errorf("confirm=%v: expected focus on %q", confirm, label)
		}
	}
}

func TestPanelRecorderResetClearsPolicy(t *testing.T) {
	h := newTestHost()
	tt := panelHarness(t, h)
	rec := h.state.Recorder(h.items[0].ID)
	tt.Close()
	rec.Reset()
	value := ui.NewSignal(shortcut.Chord{})
	standalone := testkit.New(t, func() {
		shortcut.Recorder(value, rec, shortcut.RecorderOptions{ConflictFunc: func(shortcut.Chord, string, string) *shortcut.Conflict {
			return &shortcut.Conflict{ID: "other", Label: "Other"}
		}})
	})
	standalone.SetLocale("en")
	standalone.MustClick("Record shortcut")
	standalone.Key(ui.Cmd, ui.KeyK)
	standalone.SettleFrames(3)
	standalone.MustAccessByRole(ui.RoleButton, "Use anyway")
}

func TestRowConfirmationReportsRealBinding(t *testing.T) {
	h := newTestHost()
	h.items[0].Chord = shortcut.Chord{}
	h.items[1].Chord = h.items[0].Default
	h.items[2].Chord = h.items[0].Default
	h.sync()
	opts := h.options()
	var got *shortcut.Conflict
	opts.OnChordChange = func(_ string, d shortcut.ChangeDetail) { got = d.Conflict }
	tt := testkit.New(t, func() { keybindings.Panel(&h.state, h.dataSig, opts) }, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	clickControl(t, tt, ui.RoleButton, "Reset shortcut")
	if !strings.Contains(strings.Join(tt.Texts(), " "), "2 · Toggle Diff (!terminalFocus), Editor: Find (editorFocus)") {
		t.Errorf("missing multiple owners in %v", tt.Texts())
	}
	clickControl(t, tt, ui.RoleButton, "Transfer")
	if got == nil || got.ID != h.items[1].ID {
		t.Fatalf("unexpected conflict: %v", got)
	}
}

func TestConflictRefreshPreservesExternalFocus(t *testing.T) {
	var st keybindings.State
	d := shortcut.NewChord(ui.Cmd, ui.KeyD)
	rows := []keybindings.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta", Chord: d, Default: d},
	}
	data := ui.NewSignalFunc(keybindings.Data{Items: rows}, nil)
	var other ui.Element
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Children(func() {
			other = ui.Button("Other")
			keybindings.Panel(&st, data, keybindings.Options{
				OnChordChange: func(string, shortcut.ChangeDetail) {},
			})
		})
	}, testkit.WithSize(1000, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(2)
	st.Recorder("a").Start()
	h.SettleFrames(2)
	h.Key(ui.Cmd, ui.KeyD)
	h.SettleFrames(3)
	h.MustFocus("Keep current")
	moved := false
	ctx.Post(func() {
		data.Set(keybindings.Data{Items: append(rows, keybindings.Item{
			ID: "c", Title: "Gamma",
			Chord: d, Default: d,
		})})
		ctx.Post(func() {
			other.Focus()
			moved = other.Focused()
		})
	})
	h.SettleFrames(3)
	if !moved {
		t.Fatal("did not take focus")
	}
	if !h.Focused("Other") {
		t.Fatalf("focus stolen, Keep current=%v pending=%v",
			h.Focused("Keep current"),
			st.Recorder("a").HasConflict())
	}
}

func TestPendingConflictIdentity(t *testing.T) {
	var st keybindings.State
	k := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	u := shortcut.NewChord(ui.Ctrl, ui.KeyU)
	data := keybindings.Data{Items: []keybindings.Item{
		{ID: "A", Title: "Action", Chord: k, Default: k},
		{ID: "B", Title: "Build", Scope: "edit", Chord: u, Custom: true},
		{ID: "C", Title: "Copy", Scope: "term", Chord: u, Custom: true},
	}}
	var got *shortcut.Conflict
	h := testkit.NewDeferred(t, func() {
		keybindings.Panel(&st, data, keybindings.Options{
			OnChordChange: func(_ string, d shortcut.ChangeDetail) {
				got = d.Conflict
			},
		})
	}, 1000, 800, testkit.WithReduceMotion(true))
	h.SettleFrames(2)
	h.MustClick("Action: " + k.Spoken(shortcut.PlatformAuto))
	h.Key(ui.Ctrl, ui.KeyU)
	h.SettleFrames(3)
	pending, ok := st.Recorder("A").Conflict()
	if !ok {
		t.Fatal("missing conflict")
	}
	h.MustClick("Share")
	h.SettleFrames(3)
	if got == nil || *got != (shortcut.Conflict{ID: "B", Scope: "edit", Label: "Build"}) || pending != *got {
		t.Fatalf("pending=%+v callback=%+v", pending, got)
	}
}

func TestPendingConflictTitleTracksWhitespace(t *testing.T) {
	var st keybindings.State
	k := shortcut.NewChord(ui.Cmd, ui.KeyK)
	rows := []keybindings.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "   ", Chord: k, Default: k}}
	data := ui.NewSignalFunc(keybindings.Data{Items: rows}, nil)
	h := testkit.New(t, func() {
		keybindings.Panel(&st, data, keybindings.Options{OnChordChange: func(string, shortcut.ChangeDetail) {}})
	}, testkit.WithSize(1000, 800))
	h.SettleFrames(2)
	r := st.Recorder("a")
	r.Start()
	h.Frame()
	h.Key(ui.Cmd, ui.KeyK)
	h.SettleFrames(2)
	rows = []keybindings.Item{rows[0], {ID: "b", Chord: k, Default: k}}
	data.Set(keybindings.Data{Items: rows})
	h.SettleFrames(3)
	if c, ok := r.Conflict(); !ok || c.ID != "b" || c.Label != "" {
		t.Fatalf("conflict=%+v", c)
	}
}
