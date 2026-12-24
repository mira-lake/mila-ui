package gallery

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShortcutGalleryKeycapsAndRecorderHostActions(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShortcutKeys-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	keycapChord := shortcut.NewChord(shortcut.PrimaryModifier(shortcut.PlatformAuto), ui.KeyK)
	if _, ok := tt.AccessByRole(ui.RoleGroup, keycapChord.Spoken(shortcut.PlatformAuto)); !ok || !tt.HasText("Shortcut Keycaps") {
		t.Fatal("keycaps detail did not render the accessible palette hint")
	}

	s.RestoreBrowserLocation("#components/ShortcutRecorder-01")
	tt.Frame()
	single := &s.Shortcuts.Forms[1]
	label := "Command Palette: Toggle: " + single.PrimaryChord.Get().Spoken(single.platform())
	trigger, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("missing standalone recorder %q", label)
	}
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + 8, Y: trigger.Bounds.Y + 8})
	tt.Key(0, ui.KeyG)
	armed, ok := tt.AccessByRole(ui.RoleButton, "Command Palette: Toggle: Press keys…")
	if !ok || !tt.HasText("Include a modifier key, or press F1–F12") || armed.Bounds.Y != trigger.Bounds.Y {
		t.Fatalf("single-key hint moved recorder: %v -> %v, %v", trigger.Bounds, armed.Bounds, tt.Texts())
	}
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	want := shortcut.NewChord(ui.Ctrl|ui.Shift, ui.KeyP)
	if !single.PrimaryChord.Get().Equal(want) || single.PrimaryState.Recording() ||
		!strings.Contains(single.LastChange.Get(), "Assigned "+want.Format(single.platform())+" to command.palette") {
		t.Fatalf("standalone form chord=%v, recording=%v, receipt=%q",
			single.PrimaryChord.Get(), single.PrimaryState.Recording(), single.LastChange.Get())
	}

	s.RestoreBrowserLocation("#components/ShortcutRecorder-02")
	tt.Frame()
	scoped := &s.Shortcuts.Forms[2]
	target, other := &scoped.Rows[0], &scoped.Rows[2]
	original, candidate := target.Chord.Get(), other.Chord.Get()
	for _, replace := range []bool{false, true} {
		target.Chord.Set(original)
		other.Chord.Set(candidate)
		scoped.ReplaceOnConflict.Set(replace)
		tt.Frame()
		label = "Command Palette: Toggle: " + target.Chord.Get().Spoken(scoped.platform())
		trigger, ok = tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing scoped recorder %q", label)
		}
		tt.ClickAt(ui.Point{X: trigger.Bounds.X + trigger.Bounds.W/2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
		tt.Key(candidate.Modifiers, candidate.Key)
		if !target.State.Candidate().Equal(candidate) || !target.Chord.Get().Equal(original) || !other.Chord.Get().Equal(candidate) {
			t.Fatalf("replace=%v: capture mutated scoped values before confirmation: target=%v, other=%v, candidate=%v",
				replace, target.Chord.Get(), other.Chord.Get(), target.State.Candidate())
		}
		chord := candidate.Format(scoped.platform())
		hint := "“Use anyway” lets “Command Palette: Toggle” share " + chord + "."
		receipt := "Command Palette: Toggle now shares " + chord + " with Editor: Find."
		if replace {
			hint = "“Use anyway” transfers " + chord + " to “Command Palette: Toggle”."
			receipt = "Transferred " + chord + " from Editor: Find to Command Palette: Toggle."
		}
		if !tt.HasText("Already used by Editor: Find (editorFocus)") || !tt.HasText(hint) {
			t.Fatalf("missing owner or policy before confirmation: %q", hint)
		}
		terminal := &scoped.Rows[3]
		terminal.Chord.Set(candidate)
		tt.Frame()
		if !tt.HasText("Also used by Terminal: Reverse Search. " + hint) {
			t.Fatalf("missing additional owner or policy: %v", tt.Texts())
		}
		terminal.Chord.Set(terminal.Default)
		tt.Frame()
		if err := tt.Click("Use anyway"); err != nil {
			t.Fatal(err)
		}
		wantOther := candidate
		if replace {
			wantOther = shortcut.Chord{}
		}
		if target.State.HasConflict() || !target.Chord.Get().Equal(candidate) || !other.Chord.Get().Equal(wantOther) ||
			scoped.LastChange.Get() != receipt || tt.HasText(hint) {
			t.Fatalf("replace=%v: host confirmation target=%v, other=%v, conflict=%v, receipt=%q",
				replace, target.Chord.Get(), other.Chord.Get(), target.State.HasConflict(), scoped.LastChange.Get())
		}
		_, hasTargetMark := tt.AccessByRole(ui.RoleStatus, "Already used by Editor: Find (editorFocus)")
		_, hasOtherMark := tt.AccessByRole(ui.RoleStatus, "Already used by Command Palette: Toggle")
		if !replace && (!hasTargetMark || !hasOtherMark) {
			t.Fatalf("replace=false: expected persistent conflict badges on both rows, got target=%v other=%v", hasTargetMark, hasOtherMark)
		}
		if replace && (hasTargetMark || hasOtherMark) {
			t.Fatalf("replace=true: expected no persistent conflict badges after clearing peer, got target=%v other=%v", hasTargetMark, hasOtherMark)
		}
	}
}

func TestShortcutConfirmMultipleOwners(t *testing.T) {
	for _, transfer := range []bool{false, true} {
		d := newShortcutDemo()
		d.ReplaceOnConflict.Set(transfer)
		target, editor, terminal := &d.Rows[0], &d.Rows[2], &d.Rows[3]
		candidate := editor.Default
		terminal.Chord.Set(candidate)
		tt := newGalleryTester(t, func() { renderShortcutExample(2, &d, false) }, 600, 490)
		tt.SetLocale("zh-Hans")
		if err := tt.Click("打开命令面板: " + target.Default.Spoken(d.platform())); err != nil {
			t.Fatal(err)
		}
		tt.Key(candidate.Modifiers, candidate.Key)
		chord := candidate.Format(d.platform())
		action := "「仍然使用」让「打开命令面板」共用 " + chord + "。"
		receipt := "「打开命令面板」已与「编辑器内查找、终端历史检索」共用 " + chord + "。"
		wantOwner := candidate
		if transfer {
			action = "「仍然使用」将 " + chord + " 转给「打开命令面板」。"
			receipt = "已将 " + chord + " 从「编辑器内查找、终端历史检索」转移给「打开命令面板」。"
			wantOwner = shortcut.Chord{}
		}
		owner, okOwner := tt.Find("已用于「编辑器内查找」（editorFocus）")
		hint, okHint := tt.Find("「终端历史检索」也在使用此快捷键。" + action)
		if !okOwner || !okHint || owner.Y+owner.H > hint.Y {
			t.Fatalf("transfer=%v: expected owner above explanation, got %v and %v, texts=%v", transfer, owner, hint, tt.Texts())
		}
		if err := tt.Click("仍然使用"); err != nil {
			t.Fatal(err)
		}
		if target.State.HasConflict() || !target.Chord.Get().Equal(candidate) || !editor.Chord.Get().Equal(wantOwner) || !terminal.Chord.Get().Equal(wantOwner) {
			t.Fatalf("transfer=%v: palette=%v, editor=%v, terminal=%v", transfer, target.Chord.Get(), editor.Chord.Get(), terminal.Chord.Get())
		}
		if got := d.LastChange.Get(); got != receipt {
			t.Fatalf("transfer=%v: feedback = %q, want %q", transfer, got, receipt)
		}
	}
}

func TestShortcutCatalogFormsAndOwnerIsolation(t *testing.T) {
	expected := []struct {
		code string
		id   string
		page int
	}{
		{"ShortcutKeys-01", "shortcut-keys", 602},
		{"ShortcutRecorder-01", "shortcut-recorder", 603},
		{"ShortcutRecorder-02", "shortcut-recorder-conflict", 604},
		{"ShortcutRecorder-03", "shortcut-recorder-compact", 774},
	}
	for _, want := range expected {
		entry, ok := LookupCatalogCode(want.code)
		if !ok {
			t.Fatalf("LookupCatalogCode(%q) failed", want.code)
		}
		if entry.ID != want.id || entry.Index != want.page {
			t.Fatalf("%s resolved %+v, want id=%q page=%d", want.code, entry, want.id, want.page)
		}
		if page, ok := LookupCatalogPage(want.page); !ok || page.Code != want.code {
			t.Fatalf("numeric page %d resolved %+v, want %s", want.page, page, want.code)
		}
	}

	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShortcutRecorder-01")
	tt := newGalleryTester(t, s.View, 1280, 900)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("ShortcutRecorder-01") || !tt.HasText("Shortcut Recorder") {
		t.Fatal("ShortcutRecorder-01 detail view missing heading or code")
	}

	// Start recording on the detail form and record Ctrl+Shift+P.
	s.Shortcuts.Forms[1].PrimaryState.Start()
	tt.Frame()
	if !s.Shortcuts.Forms[1].PrimaryState.Recording() {
		t.Fatal("expected detail recorder to enter recording state")
	}
	// Module and preview owners must remain isolated from detail form state.
	if s.Shortcuts.Modules[1].PrimaryState.Recording() || s.Shortcuts.Previews[1].PrimaryState.Recording() {
		t.Fatal("module/preview owners leaked recording state from detail form")
	}

	// Switch to Chinese and verify ShortcutRecorder-02 and ShortcutRecorder-03 render cleanly.
	tt.SetLocale("zh-Hans")
	s.RestoreBrowserLocation("#components/ShortcutRecorder-02")
	tt.Frame()
	if !tt.HasText("ShortcutRecorder-02") || !tt.HasText("分作用域快捷键行") {
		t.Fatal("ShortcutRecorder-02 Chinese view missing expected title")
	}
	// Navigating away from ShortcutRecorder-01 must cancel its active capture on unmount.
	if s.Shortcuts.Forms[1].PrimaryState.Recording() {
		t.Fatal("unmounted ShortcutRecorder-01 failed to cancel active capture")
	}

	s.RestoreBrowserLocation("#components/ShortcutRecorder-03")
	tt.Frame()
	if !tt.HasText("ShortcutRecorder-03") || !tt.HasText("紧凑单行快捷键行") {
		t.Fatal("ShortcutRecorder-03 Chinese view missing expected title")
	}
	compact := &s.Shortcuts.Forms[3]
	if !compact.Rows[4].Chord.Get().IsZero() {
		t.Fatalf("expected ShortcutRecorder-03 fifth row to start unassigned, got %v", compact.Rows[4].Chord.Get())
	}
	compactLabel := "打开命令面板: " + compact.Rows[0].Chord.Get().Spoken(compact.platform())
	compactTrigger, ok := tt.AccessByRole(ui.RoleButton, compactLabel)
	if !ok {
		t.Fatalf("missing compact row trigger %q", compactLabel)
	}
	if compactTrigger.Bounds.H > 30 {
		t.Fatalf("expected compact single-line trigger height <= 30 DIP, got %v", compactTrigger.Bounds.H)
	}
	detail := s.shortcutSections(3)
	snippet := detail.resolveCode()
	if detail.BuildCode != nil || snippet != compiledExample("ShortcutRecorder-03") || !strings.Contains(snippet, "row := &rows[i]") || !strings.Contains(snippet, "Size:               theme.ControlSmall") {
		t.Fatalf("unexpected ShortcutRecorder-03 snippet (dynamic=%v):\n%s", detail.BuildCode != nil, snippet)
	}

	// Verify zero-value State renders preview cards without panicking.
	var zeroState State
	zeroTester := newGalleryTester(t, func() {
		for _, want := range expected {
			entry, _ := LookupCatalogCode(want.code)
			zeroState.browserPreview(entry)
		}
	}, 960, 720)
	zeroTester.Frame()
	if zeroState.Shortcuts.Previews[1].PrimaryChord.Get() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatalf("unexpected preview default chord: %v", zeroState.Shortcuts.Previews[1].PrimaryChord.Get())
	}
}

func TestShortcutScopedFormsUseTheirOwnBindingRows(t *testing.T) {
	for _, form := range []struct {
		name  string
		index int
	}{
		{"two-line", 2}, {"compact", 3},
	} {
		t.Run(form.name, func(t *testing.T) {
			d := newShortcutDemo()
			d.ReplaceOnConflict.Set(true)
			fifth := &d.Rows[4]
			candidate := shortcut.NewChord(ui.Ctrl|ui.Alt, ui.KeyJ)
			fifth.Chord.Set(candidate)
			row := &d.Rows[0]
			tt := newGalleryTester(t, func() { renderShortcutExample(form.index, &d, false) }, 600, 490)
			tt.SetLocale("en")
			trigger, ok := tt.AccessByRole(ui.RoleButton, shortcutCopy("en", row.Title)+": "+row.Chord.Get().Spoken(d.platform()))
			if !ok {
				t.Fatal("missing recorder trigger")
			}
			tt.ClickAt(ui.Point{X: trigger.Bounds.X + 8, Y: trigger.Bounds.Y + 8})
			tt.Key(candidate.Modifiers, candidate.Key)
			if form.index == 2 {
				if row.State.HasConflict() || !row.Chord.Get().Equal(candidate) || !fifth.Chord.Get().Equal(candidate) {
					t.Fatal("the two-line form included a binding outside its four rows")
				}
				return
			}
			if !row.State.HasConflict() || !fifth.Chord.Get().Equal(candidate) {
				t.Fatal("the compact form did not detect its fifth binding")
			}
			if err := tt.Click("Use anyway"); err != nil || !row.Chord.Get().Equal(candidate) || !fifth.Chord.Get().IsZero() {
				t.Fatalf("the compact form did not adopt the confirmed binding and clear its previous owner: err=%v", err)
			}
		})
	}
}

func TestShortcutCompactUsesNarrowParent(t *testing.T) {
	width := ui.NewSignal(float32(330))
	d := newShortcutDemo()
	a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := newGalleryTester(t, func() {
		c := ui.Current()
		c.SetTheme(a.Theme)
		ui.Column().Style(style.Width(width)).Children(func() { renderShortcutExample(3, &d, false) })
	}, 900, 500)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("Always") {
		t.Error("the compact form kept the global scope label in a narrow parent")
	}

	row := &d.Rows[1]
	title := shortcutCopy("en", row.Title)
	row.Chord.Set(shortcut.NewChord(ui.Ctrl|ui.Alt|ui.Shift|ui.Super, ui.KeyBackspace))
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleButton, title+": "+row.Chord.Get().Spoken(d.platform()))
	if !ok {
		t.Fatal("missing the long chord recorder")
	}
	tt.MoveTo(ui.Point{X: trigger.Bounds.X + 8, Y: trigger.Bounds.Y + 8})
	tt.Frame()
	name, nameVisible := tt.Find(title)
	clear, clearVisible := tt.AccessByRole(ui.RoleButton, "Clear shortcut")
	reset, resetVisible := tt.AccessByRole(ui.RoleButton, "Reset shortcut")
	if !nameVisible || name.W < 48 || !clearVisible || !resetVisible {
		t.Fatalf("the long chord and its actions displaced the title: title=%+v, clear=%+v, reset=%+v", name, clear.Bounds, reset.Bounds)
	}
	hovered, ok := tt.AccessByRole(ui.RoleButton, title+": "+row.Chord.Get().Spoken(d.platform()))
	if !ok || hovered.Bounds != trigger.Bounds {
		t.Fatalf("revealing clear moved the long chord from %+v to %+v", trigger.Bounds, hovered.Bounds)
	}
	for _, action := range []ui.Rect{hovered.Bounds, clear.Bounds, reset.Bounds} {
		if action.X < 0 || action.X+action.W > width.Get() {
			t.Fatalf("recorder or action escaped the parent: %+v", action)
		}
	}
	longChord := row.Chord.Get()
	tt.ClickAt(ui.Point{X: hovered.Bounds.X + 8, Y: hovered.Bounds.Y + 8})
	armed, armedVisible := tt.AccessByRole(ui.RoleButton, title+": Press keys…")
	cancel, cancelVisible := tt.AccessByRole(ui.RoleButton, "Cancel recording")
	if !row.State.Recording() || !armedVisible || !cancelVisible || armed.Bounds.X+armed.Bounds.W > width.Get() || cancel.Bounds.X < 0 {
		t.Fatal("the narrow recorder did not keep capture and cancel available")
	}
	tt.Key(0, ui.KeyEscape)
	if row.State.Recording() || !row.Chord.Get().Equal(longChord) || !tt.Focused(title+": "+longChord.Spoken(d.platform())) {
		t.Fatal("Escape did not restore the bound shortcut and trigger focus")
	}
	if err := tt.Click("Clear shortcut"); err != nil || !row.Chord.Get().IsZero() {
		t.Fatalf("clear failed in the narrow layout: chord=%v, err=%v", row.Chord.Get(), err)
	}
	if err := tt.Click("Reset shortcut"); err != nil || !row.Chord.Get().Equal(row.Default) {
		t.Fatalf("reset failed in the narrow layout: chord=%v, err=%v", row.Chord.Get(), err)
	}
	trigger, _ = tt.AccessByRole(ui.RoleButton, title+": "+row.Chord.Get().Spoken(d.platform()))
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + 8, Y: trigger.Bounds.Y + 8})
	conflicting := d.Rows[0].Chord.Get()
	tt.Key(conflicting.Modifiers, conflicting.Key)
	if !row.State.HasConflict() || !row.Chord.Get().Equal(row.Default) {
		t.Fatal("conflict did not preserve the committed narrow-row binding")
	}
	if err := tt.Click("Keep current"); err != nil || row.State.HasConflict() || !row.Chord.Get().Equal(row.Default) {
		t.Fatalf("could not reject the conflict in the narrow layout: err=%v", err)
	}
	width.Set(600)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Always") {
		t.Fatal("the global scope label did not return with room")
	}
}

func TestShortcutCompactNarrow390WrapsScopeWithoutCrushingToEllipsis(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ShortcutRecorder-03")
	tt := newGalleryTester(t, s.View, 390, 844)
	tt.SetLocale("en")
	tt.Frame()

	for _, scope := range []string{"!terminalFocus", "editorFocus", "terminalFocus"} {
		bounds, ok := tt.Find(scope)
		if !ok {
			t.Fatalf("missing scope label %q at 390px", scope)
		}
		if bounds.W < 60 {
			t.Fatalf("scope label %q was crushed to narrow pill at 390px: %+v", scope, bounds)
		}
		if bounds.X < 0 || bounds.X+bounds.W > 390 {
			t.Fatalf("scope label %q escaped 390px viewport: %+v", scope, bounds)
		}
	}
	titleBounds, okTitle := tt.Find("Project Search: Toggle")
	scopeBounds, okScope := tt.Find("!terminalFocus")
	if !okTitle || !okScope {
		t.Fatal("missing Project Search title or scope at 390px")
	}
	if scopeBounds.Y <= titleBounds.Y {
		t.Fatalf("expected !terminalFocus to wrap beneath title at 390px: title=%+v scope=%+v", titleBounds, scopeBounds)
	}
}

func TestShortcutUsageSourceUsesPrecomputedBindingIndex(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range shortcutCodes {
		want := compiledExample(code)
		d := s.Shortcuts.owner(i, false, false)
		for _, lang := range []string{"zh-Hans", "en"} {
			s.locale = lang
			d.Mac.Set(lang == "en")
			d.Disabled.Set(lang == "en")
			detail := s.shortcutSections(i)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s): expected static compiled example, dynamic=%v", code, lang, detail.BuildCode != nil)
			}
		}
	}
	for _, index := range []int{2, 3} {
		src := compiledExample(shortcutCodes[index])
		if strings.Contains(src, "bindingIndex := shortcut.IndexBindings(") {
			t.Fatalf("index=%d View snippet must not rebuild IndexBindings per frame:\n%s", index, src)
		}
		if count := strings.Count(src, "bindingIndex := host.BindingIndex()"); count != 1 {
			t.Fatalf("index=%d expected 1 host.BindingIndex() read outside loop, got %d:\n%s", index, count, src)
		}
		if !strings.Contains(src, "shortcut.IndexBindings(") {
			t.Fatalf("index=%d snippet comment should document host IndexBindings rebuild:\n%s", index, src)
		}
		if !strings.Contains(src, "BindingIndex:       bindingIndex.Get") || strings.Contains(src, "Bindings:           bindings") {
			t.Fatalf("index=%d snippet should pass BindingIndex instead of Bindings:\n%s", index, src)
		}
		indexPos := strings.Index(src, "bindingIndex := host.BindingIndex()")
		loopPos := strings.Index(src, "for i := range rows")
		if indexPos < 0 || loopPos < 0 || indexPos > loopPos {
			t.Fatalf("index=%d host.BindingIndex() must precede row loop:\n%s", index, src)
		}
	}
}

func TestShortcutCopiedUsage(t *testing.T) {
	src2 := compiledExample("ShortcutRecorder-02")
	src3 := compiledExample("ShortcutRecorder-03")
	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)
type copiedShortcutRow struct {
	ID, Title, Scope string
	Default shortcut.Chord
	Chord   *ui.Signal[shortcut.Chord]
}
type copiedShortcutHost struct {
	rows        []copiedShortcutRow
	states      map[string]*shortcut.RecorderState
	index *ui.Signal[*shortcut.BindingIndex]
	indexBuilds int
}
func newCopiedShortcutHost(rows []copiedShortcutRow) *copiedShortcutHost {
	h := &copiedShortcutHost{rows: rows, states: map[string]*shortcut.RecorderState{}}
	h.RebuildIndex()
	return h
}
func (h *copiedShortcutHost) CurrentBindings() []shortcut.Binding {
	out := make([]shortcut.Binding, len(h.rows))
	for i, r := range h.rows {
		out[i] = shortcut.Binding{ID: r.ID, Label: r.Title, Scope: r.Scope, Chord: r.Chord.Get()}
	}
	return out
}
func (h *copiedShortcutHost) RebuildIndex() {
	idx := shortcut.IndexBindings(h.CurrentBindings(), nil)
	if h.index == nil {
		h.index = ui.NewSignal(idx)
	} else {
		h.index.Set(idx)
	}
	h.indexBuilds++
}
func (h *copiedShortcutHost) BindingIndex() *ui.Signal[*shortcut.BindingIndex] {
	return h.index
}
func (h *copiedShortcutHost) RecorderState(id string) *shortcut.RecorderState {
	if h.states[id] == nil {
		h.states[id] = &shortcut.RecorderState{}
	}
	return h.states[id]
}
func (h *copiedShortcutHost) ResolveScopedChange(shortcut.ChangeDetail) {
	h.RebuildIndex()
}

func TestCopiedShortcutUsage(t *testing.T) {
	makeRows := func() []copiedShortcutRow {
		k := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		f := shortcut.NewChord(ui.Ctrl, ui.KeyF)
		return []copiedShortcutRow{
			{ID: "nav.palette", Title: "Command Palette", Scope: "Always", Default: k, Chord: ui.NewSignal(k)},
			{ID: "editor.find", Title: "Editor Find", Scope: "editorFocus", Default: f, Chord: ui.NewSignal(f)},
		}
	}
	verifyReuseAndConflict := func(t *testing.T, rows []copiedShortcutRow, host *copiedShortcutHost, tt *ui.Tester) {
		t.Helper()
		tt.SetLocale("en")
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if host.indexBuilds != 1 {
			t.Fatalf("expected 1 index build across steady frames, got %d", host.indexBuilds)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor Find (editorFocus)"); ok {
			t.Fatal("unexpected conflict before rebinding")
		}
		// Host updates a binding and rebuilds the shared index once; both rows read the conflict immediately.
		rows[1].Chord.Set(rows[0].Chord.Get())
		host.RebuildIndex()
		tt.Frame()
		tt.Frame()
		if host.indexBuilds != 2 {
			t.Fatalf("expected 2 index builds after single host update, got %d", host.indexBuilds)
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Editor Find (editorFocus)"); !ok {
			t.Fatal("first row did not read updated conflict after host index rebuild")
		}
		if _, ok := tt.AccessByRole(ui.RoleStatus, "Already used by Command Palette"); !ok {
			t.Fatal("second row did not read updated conflict after host index rebuild")
		}
	}
	t.Run("scoped", func(t *testing.T) {
		rows := makeRows()
		host := newCopiedShortcutHost(rows)
		tt := ui.NewTester(func() {
` + src2 + `
		}, 600, 320)
		defer tt.Close()
		verifyReuseAndConflict(t, rows, host, tt)
	})
	t.Run("compact", func(t *testing.T) {
		rows := makeRows()
		host := newCopiedShortcutHost(rows)
		parentWidth := ui.NewSignal(float32(480))
		tt := ui.NewTester(func() {
` + src3 + `
		}, 600, 320)
		defer tt.Close()
		verifyReuseAndConflict(t, rows, host, tt)
	})
}
`
	testCopiedUsage(t, source, "TestCopiedShortcutUsage")
}
