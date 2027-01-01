package approval_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
)

func parseSinglePatch(t *testing.T, diffText string) *editor.FilePatch {
	t.Helper()
	patches, err := editor.ParsePatch(diffText)
	if err != nil || len(patches) == 0 {
		t.Fatalf("ParsePatch failed: err=%v len=%d", err, len(patches))
	}
	patch := patches[0]
	return &patch
}

func TestNarrowWidth320AndLocale(t *testing.T) {
	var st approval.State
	st.SetOpen(true)

	longCWD := "/workspace/project/services/nested/very-long-directory-segment/deploy-scripts"
	longCmd := "git status --porcelain=v2 --branch && go test -count=1 ./internal/service/..."
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
			approval.Card(&st, approval.Options{
				Name:          prop.Str("Shell"),
				Summary:       prop.Str("Run verification command"),
				Status:        prop.Str("Needs approval"),
				CompactStatus: prop.Str("Review"),
				Attention:     prop.True,
				Warning:       prop.Str("Command inspects repository state before continuing."),
				Command: &approval.Command{
					CWD:  longCWD,
					Text: longCmd,
				},
				Actions: []approval.Action{
					{Key: "deny", Label: "Reject", Danger: true, OnClick: func() {}},
					{Key: "allow", Label: "Approve command", Primary: true, OnClick: func() {}},
				},
			})
		})
	}, testkit.WithSize(320, 540), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	for _, name := range []string{"Working directory", longCWD, "Reject", "Approve command"} {
		r := h.MustFind(name)
		if r.W <= 0 || r.H <= 0 {
			t.Fatalf("element %q has empty bounds %+v", name, r)
		}
		if r.X < 0 || r.X+r.W > 320.5 {
			t.Fatalf("element %q overflows 320 DIP viewport: %+v", name, r)
		}
	}

	h.SetLocale("zh-Hans")
	h.MustFind("工作目录")
}

func TestCommandReviewWithoutConfirmShortcut(t *testing.T) {
	const command = "git status\nmake deploy"
	var st approval.State
	st.SetOpen(true)
	clicks := 0
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:    prop.Str("Shell"),
			Command: &approval.Command{Text: command, CWD: "."},
			Actions: []approval.Action{{Label: "Allow", Primary: true, OnClick: func() { clicks++ }}},
		})
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFocus("Allow")
	h.Key(ui.Ctrl, ui.KeyEnter)
	if clicks != 0 {
		t.Fatal("Ctrl+Enter approved without a configured shortcut")
	}
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if clicks != 1 {
		t.Fatalf("focused Enter fired %d times, want 1", clicks)
	}
	if got := h.MustAccessByRole(ui.RoleTextField, "").Value; got != command {
		t.Fatalf("displayed command = %q, want %q", got, command)
	}
	h.MustClick("Copy original source · Command")
	if got := h.Clipboard(); got != command {
		t.Fatalf("copied command = %q, want %q", got, command)
	}
}

func TestActionKeyGuardsFocusAndIME(t *testing.T) {
	var st approval.State
	st.SetOpen(true)

	allowClicks := 0
	rejectClicks := 0
	confirm := func(ev ui.KeyEvent) bool {
		return ev.Key == ui.KeyEnter && ev.Mods == ui.Ctrl
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
			approval.Card(&st, approval.Options{
				Name:         prop.Str("Confirm"),
				Summary:      prop.Str("Choose target"),
				Status:       prop.Str("Pending"),
				Attention:    prop.True,
				OnConfirmKey: confirm,
				Questions: []approval.Question{
					{
						Header: "Scope",
						Text:   "Pick a target or write your own.",
						Other:  true,
						Options: []approval.Option{
							{Label: "Staging"},
						},
					},
				},
				Actions: []approval.Action{
					{Key: "reject", Label: "Reject", OnClick: func() { rejectClicks++ }},
					{Key: "allow", Label: "Allow", Primary: true, OnClick: func() { allowClicks++ }},
				},
			})
		})
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Mounting an expanded request must leave decisions unfocused.
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Ctrl, ui.KeyEnter)
	if allowClicks != 0 || rejectClicks != 0 {
		t.Fatalf("unfocused Enter fired: allow=%d reject=%d", allowClicks, rejectClicks)
	}

	h.MustFocus("Allow")
	h.KeyRepeat(0, ui.KeyEnter)
	h.Key(0, ui.KeySpace)
	h.Key(0, ui.KeyEscape)
	h.Key(ui.Shift, ui.KeyEnter)
	h.Key(ui.Ctrl|ui.Shift, ui.KeyEnter)
	h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
	if allowClicks != 0 || rejectClicks != 0 {
		t.Fatalf("blocked keys fired action: allow=%d reject=%d", allowClicks, rejectClicks)
	}
	if !h.Focused("Allow") {
		t.Fatal("Escape moved focus away from focused action button")
	}

	// Focused single permitted chord fires exactly once; subsequent repeat does not.
	h.KeyPress(ui.Ctrl, ui.KeyEnter)
	h.KeyRepeat(ui.Ctrl, ui.KeyEnter)
	h.KeyRelease(ui.Ctrl, ui.KeyEnter)
	if allowClicks != 1 {
		t.Fatalf("focused single Ctrl+Enter count = %d, want 1", allowClicks)
	}

	// Secondary click and multi-click (Clicks > 1) must not fire.
	if err := h.RightClick("Allow"); err != nil {
		t.Fatalf("RightClick(Allow): %v", err)
	}
	allowInfo := h.MustAccessByRole(ui.RoleButton, "Allow")
	h.ClickCount(testkit.AccessCenter(allowInfo), 2)
	if allowClicks != 1 {
		t.Fatalf("right/double click fired: allow=%d, want 1", allowClicks)
	}

	// Active Chinese IME composition inside "Other" textarea blocks accidental action triggers.
	h.MustClick("Other")
	h.MustFocus("Custom answer")
	h.Compose("nihao", 5)
	h.Key(ui.Ctrl, ui.KeyEnter)
	h.MustClick("Allow")
	if allowClicks != 1 {
		t.Fatalf("action fired during active IME composition: allow=%d", allowClicks)
	}

	// The attempted action moved focus and committed the marked text.
	if got := st.Answer(0); got != "nihao" {
		t.Fatalf("answer at blur = %q", got)
	}
	h.MustFocus("Custom answer")
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("自定义范围")
	if got := st.Answer(0); got != "自定义范围" {
		t.Fatalf("Answer(0) after Chinese commit = %q, want %q", got, "自定义范围")
	}
	h.MustClick("Allow")
	if allowClicks != 2 {
		t.Fatalf("direct primary click after IME commit: allow=%d, want 2", allowClicks)
	}
}

func TestFileSummary(t *testing.T) {
	var st approval.State
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{Name: prop.Str("Review"), Files: []approval.File{{Name: "a.txt"}, {Name: "b.txt"}}})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.MustFind("2 files")
	st.SetOpen(true)
	h.SettleFrames(3)
	h.MustFind("#1 / 2")
	n := 0
	for _, s := range h.Texts() {
		if s == "2 files" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("file counts = %d: %v", n, h.Texts())
	}
	h.SetLocale("zh-Hans")
	h.SettleFrames(3)
	h.MustFind("2 个文件")
}

func TestMultiFileSelectionAndBodySwitching(t *testing.T) {
	var st approval.State
	st.SetOpen(true)

	patch := parseSinglePatch(t, strings.Join([]string{
		"--- a/cmd/server/main.go",
		"+++ b/cmd/server/main.go",
		"@@ -1,3 +1,3 @@",
		" package main",
		"-const port = 8080",
		"+const port = 9090",
		" func main() {}",
		"",
	}, "\n"))

	patch.OldName = "cmd/old server/main.go"
	patch.OldMode, patch.NewMode = "100644", "100755"
	files := []approval.File{
		{
			Name:    "cmd/server/main.go",
			Kind:    "Modify",
			Text:    "package main\nconst port = 9090\nfunc main() {}\n",
			Added:   1,
			Deleted: 1,
			Bytes:   2048,
			Patch:   patch,
		},
		{
			Name:  "internal/notes/readme.txt",
			Kind:  "Create",
			Bytes: 512,
			Text:  "raw file payload line one\nline two\n",
		},
		{
			Name: "internal/missing/empty.bin",
			Kind: "Update",
		},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(540), s.Padding(12)).Children(func() {
			approval.Card(&st, approval.Options{
				Name:      prop.Str("Edit files"),
				Summary:   prop.Str("3 files staged"),
				Status:    prop.Str("Awaiting review"),
				Attention: prop.True,
				Files:     files,
			})
			ui.Text(func() string {
				return "active-file:" + strconv.Itoa(st.File())
			})
		})
	}, testkit.WithSize(580, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	if st.File() != 0 {
		t.Fatalf("initial File() = %d, want 0", st.File())
	}
	h.MustFind("3 files staged")
	if text := h.Texts(); slices.Contains(text, "3 files") || slices.Contains(text, "1 / 3") {
		t.Fatal("repeated file overview", h.Texts())
	}
	h.MustFind("active-file:0")
	h.MustFind("#1 / 3")
	h.MustFind("2.0 KB")
	h.MustFind("Modify")
	h.MustClick("Copy diff")
	if !strings.Contains(h.Clipboard(), "+const port = 9090") {
		t.Fatalf("Copy diff clipboard = %q, want patch hunk", h.Clipboard())
	}

	copied := parseSinglePatch(t, h.Clipboard())
	if copied.OldName != patch.OldName || copied.NewName != patch.NewName ||
		copied.OldMode != patch.OldMode || copied.NewMode != patch.NewMode {
		t.Fatalf("lost rename or mode in clipboard: %q", h.Clipboard())
	}

	// Switch File 0 between Diff and Source views and confirm raw text export.
	h.MustClick("Source")
	h.MustClick("Copy original source")
	if got := h.Clipboard(); got != files[0].Text {
		t.Fatalf("File 0 source clipboard = %q, want %q", got, files[0].Text)
	}
	h.MustClick("Diff")

	// Switch to File 1 by clicking its row in the virtualized file list.
	h.MustClick("internal/notes/readme.txt")
	if st.File() != 1 {
		t.Fatalf("File() after clicking row 1 = %d, want 1", st.File())
	}
	h.MustFind("active-file:1")
	h.MustFind("#2 / 3")
	h.MustFind("512 B")
	h.MustFind("Create")
	h.MustClick("Copy original source")
	if got := h.Clipboard(); got != files[1].Text {
		t.Fatalf("File 1 source clipboard = %q, want %q", got, files[1].Text)
	}
	h.MustClick("Copy path")
	if got := h.Clipboard(); got != files[1].Name {
		t.Fatalf("File 1 path clipboard = %q, want %q", got, files[1].Name)
	}

	// Switch to File 2 (no patch and no raw text) and verify missing-content alert renders.
	st.SelectFile(2)
	h.Frame()
	if st.File() != 2 {
		t.Fatalf("File() after SelectFile(2) = %d, want 2", st.File())
	}
	h.MustFind("active-file:2")
	h.MustFind("#3 / 3")
	if _, ok := h.AccessByRole(ui.RoleAlert, ""); !ok {
		t.Fatal("expected missing file content alert for empty file entry")
	}
}

func TestQuestionsOrderNoPreselectionAndOther(t *testing.T) {
	var st approval.State
	st.SetOpen(true)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Padding(12)).Children(func() {
			approval.Card(&st, approval.Options{
				Name:      prop.Str("Questions"),
				Summary:   prop.Str("Clarify release options"),
				Status:    prop.Str("Needs input"),
				Attention: prop.True,
				Questions: []approval.Question{
					{
						Header: "Environment",
						Text:   "Which environment should receive the build?",
						Other:  true,
						Options: []approval.Option{
							{Label: "Staging", Description: "Internal verification cluster"},
							{Label: "Canary", Description: "10% traffic slice"},
						},
					},
					{
						Header: "Migrations",
						Text:   "Run schema migrations?",
						Options: []approval.Option{
							{Label: "Skip"},
							{Label: "Run before start"},
						},
					},
				},
			})
		})
	}, testkit.WithSize(520, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Verify no option is preselected initially.
	if st.Answer(0) != "" || st.Answer(1) != "" {
		t.Fatalf("initial answers = (%q, %q), want empty", st.Answer(0), st.Answer(1))
	}
	for _, node := range h.AccessAll() {
		if node.Role == ui.RoleRadio && node.Checked {
			t.Fatalf("radio %q unexpectedly preselected on initial render", node.Name)
		}
	}

	// Verify questions render in original order.
	rEnv := h.MustFind("Environment")
	rMig := h.MustFind("Migrations")
	if rEnv.Y >= rMig.Y {
		t.Fatalf("question order inverted: Environment.Y=%g >= Migrations.Y=%g", rEnv.Y, rMig.Y)
	}

	// Select preset option, then switch to Other and type a custom answer.
	h.MustClick("Staging")
	if got := st.Answer(0); got != "Staging" {
		t.Fatalf("Answer(0) after clicking Staging = %q, want Staging", got)
	}
	h.MustClick("Other")
	h.MustFocus("Custom answer")
	h.Type("eu-west-sandbox")
	if got := st.Answer(0); got != "eu-west-sandbox" {
		t.Fatalf("Answer(0) after Other input = %q, want eu-west-sandbox", got)
	}

	h.MustClick("Canary")
	if got := st.Answer(0); got != "Canary" {
		t.Fatal("preset did not replace draft", got)
	}
	h.MustClick("Other")
	if got := st.Answer(0); got != "eu-west-sandbox" {
		t.Fatal("custom answer lost on switch", got)
	}
	// Programmatic SetAnswer updates the matching radio option on question 1.
	st.SetAnswer(1, "Run before start")
	h.Frame()
	if got := st.Answer(1); got != "Run before start" {
		t.Fatalf("Answer(1) = %q, want Run before start", got)
	}
	info := h.MustAccessByRole(ui.RoleRadio, "Run before start")
	if !info.Checked {
		t.Fatal("radio 'Run before start' was not checked after SetAnswer")
	}
}

func TestQuestionOptionalSingleChoice(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	readOnly := ui.NewSignal(false)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"), ReadOnly: readOnly.Get,
			Questions: []approval.Question{{
				Header: "Target", Optional: true, Other: true,
				Options: []approval.Option{{Label: "Preset"}},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	checkCleared := func() {
		t.Helper()
		if got := st.Answer(0); got != "" {
			t.Fatalf("answer = %q, want empty", got)
		}
		if h.MustAccessByRole(ui.RoleRadio, "Preset").Checked || h.MustAccessByRole(ui.RoleRadio, "Other").Checked {
			t.Fatal("radio still selected")
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
			t.Fatal("clear button shown without a selection")
		}
		if _, ok := h.AccessByRole(ui.RoleTextField, "Custom answer"); ok {
			t.Fatal("custom editor visible without a selection")
		}
	}
	checkCleared()
	h.MustClick("Preset")
	readOnly.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok || st.Answer(0) != "Preset" {
		t.Fatal("read-only card must hide the clear button and keep the preset")
	}
	readOnly.Set(false)
	h.Frame()
	h.MustClick("Clear selection")
	checkCleared()

	h.MustClick("Other")
	h.MustFocus("Custom answer")
	h.Type("Draft")
	// Switching away and back also populates the saved draft.
	h.MustClick("Preset")
	h.MustClick("Other")
	if got := st.Answer(0); got != "Draft" {
		t.Fatalf("answer before clearing = %q, want Draft", got)
	}
	h.MustClick("Clear selection")
	checkCleared()
	h.MustClick("Other")
	if st.Answer(0) != "" || h.MustAccessByRole(ui.RoleTextField, "Custom answer").Value != "" {
		t.Fatal("reselecting Other restored the cleared draft")
	}
	h.SetLocale("zh-Hans")
	h.MustAccessByRole(ui.RoleButton, "清除选择")
}

func TestQuestionOptionalClearRecordedAnswer(t *testing.T) {
	const recorded = "Previous choice"
	var st approval.State
	st.SetOpen(true)
	st.SetAnswer(0, recorded)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{{
				Header: "Target", Optional: true,
				Options: []approval.Option{{Label: "Preset"}},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !h.HasText(recorded) || h.MustAccessByRole(ui.RoleRadio, "Preset").Checked {
		t.Fatal("unmatched answer must appear without selecting a preset")
	}
	h.MustClick("Clear selection")
	if got := st.Answer(0); got != "" || h.HasText(recorded) {
		t.Fatalf("after clearing, answer = %q, recorded value visible = %t", got, h.HasText(recorded))
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
		t.Fatal("clear button still visible after removing the recorded answer")
	}
}

func TestQuestionMultiSelect(t *testing.T) {
	const first, second, third = "A,B", "第一行\n第二行", "中文"
	const initial = `["A,B","中文"]`
	var st approval.State
	st.SetAnswer(0, initial)
	st.SetOpen(true)
	readOnly := ui.NewSignal(false)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"), ReadOnly: readOnly.Get,
			Questions: []approval.Question{{
				Header: "Targets", MultiSelect: true,
				Options: []approval.Option{
					{Label: first, Description: "Include both"},
					{Label: second},
					{Label: third},
				},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	check := func(want string, a, b, c bool) {
		t.Helper()
		if got := st.Answer(0); got != want {
			t.Fatalf("answer = %q, want %q", got, want)
		}
		for label, checked := range map[string]bool{first: a, second: b, third: c} {
			box := h.MustAccessByRole(ui.RoleCheckBox, label)
			if box.Checked != checked || box.Disabled != readOnly.Peek() {
				t.Fatalf("%q checked=%t disabled=%t, want %t and %t", label, box.Checked, box.Disabled, checked, readOnly.Peek())
			}
		}
	}
	check(initial, true, false, true)
	if got := h.MustAccessByRole(ui.RoleCheckBox, first).Description; got != "Include both" {
		t.Fatalf("checkbox description = %q", got)
	}
	h.MustClick(first)
	check(`["中文"]`, false, false, true)
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeySpace)
	check(`["第一行\n第二行","中文"]`, false, true, true)
	h.MustClick(first)
	check(`["A,B","第一行\n第二行","中文"]`, true, true, true)

	st.SetAnswer(0, initial)
	h.Frame()
	check(initial, true, false, true)
	readOnly.Set(true)
	h.Frame()
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleCheckBox, first)))
	h.Key(0, ui.KeySpace)
	check(initial, true, false, true)
	readOnly.Set(false)
	h.Frame()
	h.MustClick(third)
	h.MustClick(first)
	check("", false, false, false)

	for _, raw := range []string{`["中文",42]`, "old answer"} {
		st.SetAnswer(0, raw)
		h.Frame()
		check(raw, false, false, false)
		h.MustClick(first)
		check(`["A,B"]`, true, false, false)
	}
}

func TestQuestionMultiSelectOther(t *testing.T) {
	var st approval.State
	const initial = `["First", "Draft"]`
	st.SetAnswer(0, initial)
	st.SetOpen(true)
	readOnly := ui.NewSignal(false)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"), ReadOnly: readOnly.Get,
			Questions: []approval.Question{{
				Header: "Targets", MultiSelect: true, Other: true,
				Options: []approval.Option{{Label: "First"}, {Label: "Second"}},
			}},
		})
	}, testkit.WithSize(480, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	check := func(want string, first, second, other bool, draft string) {
		t.Helper()
		if got := st.Answer(0); got != want {
			t.Fatalf("answer = %q, want %q", got, want)
		}
		for label, checked := range map[string]bool{"First": first, "Second": second, "Other": other} {
			box := h.MustAccessByRole(ui.RoleCheckBox, label)
			if box.Checked != checked || box.Disabled != readOnly.Peek() {
				t.Fatalf("%q checked=%t disabled=%t, want %t and %t", label, box.Checked, box.Disabled, checked, readOnly.Peek())
			}
		}
		field, visible := h.AccessByRole(ui.RoleTextField, "Custom answer")
		if visible != other || visible && (field.Value != draft || field.ReadOnly != readOnly.Peek()) {
			t.Fatalf("custom field visible=%t value=%q readOnly=%t, want %t, %q, %t", visible, field.Value, field.ReadOnly, other, draft, readOnly.Peek())
		}
		if want != "" && h.HasText(want) {
			t.Fatalf("unexpected recorded answer %q", want)
		}
	}
	check(initial, true, false, true, "Draft")
	st.SetAnswer(0, "")
	h.Frame()
	check("", false, false, false, "")
	if desc := h.MustAccessByRole(ui.RoleCheckBox, "Other").Description; desc != "Enter a custom answer" {
		t.Fatalf("Other description = %q", desc)
	}
	h.MustClick("Other")
	h.MustFocus("Custom answer")
	h.Compose("zi", 2)
	if got := st.Answer(0); got != "" {
		t.Fatalf("preedit became an answer: %q", got)
	}
	h.Type("  自定义,范围  ")
	check(`["自定义,范围"]`, false, false, true, "  自定义,范围  ")
	h.Key(ui.Ctrl, ui.KeyZ)
	check("", false, false, true, "")
	h.Key(ui.Ctrl|ui.Shift, ui.KeyZ)
	check(`["自定义,范围"]`, false, false, true, "  自定义,范围  ")
	h.MustClick("Second")
	h.MustClick("First")
	check(`["First","Second","自定义,范围"]`, true, true, true, "  自定义,范围  ")
	h.MustClick("Other")
	check(`["First","Second"]`, true, true, false, "")
	h.MustClick("Other")
	check(`["First","Second","自定义,范围"]`, true, true, true, "  自定义,范围  ")

	const restored = `["Second", "New"]`
	st.SetAnswer(0, restored)
	h.Frame()
	check(restored, false, true, true, "New")
	readOnly.Set(true)
	h.Frame()
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleCheckBox, "Other")))
	h.MustFocus("Custom answer")
	h.Type("ignored")
	check(restored, false, true, true, "New")

	readOnly.Set(false)
	h.Frame()
	h.MustFocus("Custom answer")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type(" Second ")
	check(`["Second"]`, false, true, true, " Second ")
	h.MustClick("Second")
	check(`["Second"]`, false, false, true, " Second ")
	h.MustFocus("Custom answer")
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("   ")
	check("", false, false, true, "   ")
	h.MustClick("Other")
	check("", false, false, false, "")

	st.SetAnswer(0, `["Custom only"]`)
	h.Frame()
	check(`["Custom only"]`, false, false, true, "Custom only")
	st.SetAnswer(0, "")
	h.Frame()
	check("", false, false, false, "")
	h.MustClick("Other")
	check("", false, false, true, "")
}

func TestQuestionMultiSelectOtherRecordedAnswers(t *testing.T) {
	const mixed = `["First","CustomA","CustomB"]`
	var st approval.State
	st.SetAnswer(0, mixed)
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{{
				Header: "Targets", MultiSelect: true, Other: true,
				Options: []approval.Option{{Label: "First"}},
			}},
		})
	}, testkit.WithSize(480, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	checkRecorded := func(raw string, first bool) {
		t.Helper()
		if st.Answer(0) != raw || !h.HasText(raw) {
			t.Fatalf("recorded answer = %q visible=%t, want %q visible", st.Answer(0), h.HasText(raw), raw)
		}
		if h.MustAccessByRole(ui.RoleCheckBox, "First").Checked != first ||
			h.MustAccessByRole(ui.RoleCheckBox, "Other").Checked {
			t.Fatalf("unexpected selections for %q", raw)
		}
		if _, ok := h.AccessByRole(ui.RoleTextField, "Custom answer"); ok {
			t.Fatalf("unexpected custom editor for %q", raw)
		}
	}
	checkRecorded(mixed, true)
	st.SetOpen(false)
	h.Frame()
	st.SetOpen(true)
	h.Frame()
	checkRecorded(mixed, true)
	h.MustClick("First")
	if st.Answer(0) != "" || h.HasText(mixed) {
		t.Fatal("clearing the preset retained the recorded answer")
	}

	const multiple = `["CustomA","CustomB"]`
	st.SetAnswer(0, multiple)
	h.Frame()
	checkRecorded(multiple, false)
	h.MustClick("First")
	if st.Answer(0) != `["First"]` || h.HasText(`["First"]`) {
		t.Fatal("editing the selection left the recorded answer visible")
	}

	const repeated = `["First","CustomA"," ","CustomA"]`
	st.SetAnswer(0, repeated)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleCheckBox, "Other").Checked ||
		h.MustAccessByRole(ui.RoleTextField, "Custom answer").Value != "CustomA" ||
		st.Answer(0) != repeated || h.HasText(repeated) {
		t.Fatal("repeated custom label did not restore as one draft")
	}
	for _, raw := range []string{`["First","CustomA",42]`, `["First",null]`, `["First"`} {
		st.SetAnswer(0, raw)
		h.Frame()
		checkRecorded(raw, false)
	}
}

func TestQuestionMultiSelectRecordedAnswers(t *testing.T) {
	const both = `["Target","Target"]`
	var st approval.State
	st.SetAnswer(0, both)
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"), ReadOnly: prop.True,
			Questions: []approval.Question{{
				Text: "Choose targets", MultiSelect: true,
				Options: []approval.Option{
					{Label: "Target", Description: "First"},
					{Label: "Target", Description: "Second"},
				},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	check := func(want string, first, second, recorded bool) {
		t.Helper()
		var checked []bool
		for _, box := range h.AccessAll() {
			if box.Role == ui.RoleCheckBox {
				checked = append(checked, box.Checked)
			}
		}
		if !slices.Equal(checked, []bool{first, second}) || st.Answer(0) != want {
			t.Fatalf("answer = %q, checked = %v, want %q and [%t %t]", st.Answer(0), checked, want, first, second)
		}
		if h.HasText(want) != recorded {
			t.Fatalf("recorded answer %q visible = %t, want %t", want, h.HasText(want), recorded)
		}
	}
	check(both, true, true, false)
	st.SetOpen(false)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleCheckBox, "Target"); ok {
		t.Fatal("collapsed question retained visible checkboxes")
	}
	st.SetOpen(true)
	h.Frame()
	check(both, true, true, false)
	st.SetAnswer(0, `["Target"]`)
	h.Frame()
	check(`["Target"]`, true, false, false)
	for _, raw := range []string{`["Archived"]`, "Prior answer"} {
		st.SetAnswer(0, raw)
		h.Frame()
		check(raw, false, false, true)
	}
}

func TestQuestionMultiSelectWithoutOptionsAndDefaultSingleChoice(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{
				{Header: "Notes", MultiSelect: true},
				{Header: "Target", Options: []approval.Option{{Label: "First"}, {Label: "Second"}}},
			},
		})
	}, testkit.WithSize(480, 540), testkit.WithReduceMotion(true))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Notes")))
	h.Type("A,B")
	h.MustClick("First")
	h.MustClick("Second")
	if st.Answer(0) != "A,B" || st.Answer(1) != "Second" {
		t.Fatalf("answers = %q, %q", st.Answer(0), st.Answer(1))
	}
	if h.MustAccessByRole(ui.RoleRadio, "First").Checked || !h.MustAccessByRole(ui.RoleRadio, "Second").Checked {
		t.Fatal("default choices must remain mutually exclusive")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
		t.Fatal("default single choice must not offer a clear button")
	}
}

func TestReadOnlyDisabledUpdatesStatePreservationAndMissingDetail(t *testing.T) {
	var st approval.State
	st.SetOpen(true)

	readOnly := ui.NewSignal(false)
	actionDisabled := ui.NewSignal(false)
	statusText := ui.NewSignal("Pending")
	clicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(500), s.Padding(12), s.Gap(12)).Children(func() {
			approval.Card(&st, approval.Options{
				Name:      prop.Str("Review"),
				Summary:   prop.Str("Apply config update"),
				Status:    statusText.Get,
				Attention: prop.Not(readOnly.Get),
				Succeeded: readOnly.Get,
				ReadOnly:  readOnly.Get,
				OnConfirmKey: func(ev ui.KeyEvent) bool {
					return ev.Key == ui.KeyEnter && ev.Mods == ui.Ctrl
				},
				Files: []approval.File{
					{Name: "a.yaml", Kind: "Modify", Text: "first: true\n"},
					{Name: "b.yaml", Kind: "Modify", Text: "second: true\n"},
				},
				Questions: []approval.Question{
					{
						Header: "Mode",
						Options: []approval.Option{
							{Label: "Dry run"},
							{Label: "Apply"},
						},
					},
				},
				Actions: []approval.Action{
					{
						Key:      "confirm",
						Label:    "Confirm",
						Primary:  true,
						Disabled: actionDisabled.Get,
						OnClick:  func() { clicks++ },
					},
				},
			})
		})
	}, testkit.WithSize(540, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Establish open state, file selection, and answer.
	h.MustClick("b.yaml")
	h.MustClick("Apply")
	if !st.Open() || st.File() != 1 || st.Answer(0) != "Apply" {
		t.Fatalf("unexpected pre-update state: open=%v file=%d answer=%q", st.Open(), st.File(), st.Answer(0))
	}

	// Updating action Disabled must block activation while preserving Open/File/Answer.
	actionDisabled.Set(true)
	h.Frame()
	disabled := h.MustAccessByRole(ui.RoleButton, "Confirm")
	if !disabled.Disabled {
		t.Fatal("action must be disabled")
	}
	h.ClickAt(testkit.AccessCenter(disabled))
	if clicks != 0 {
		t.Fatal("disabled button fired")
	}
	if !st.Open() || st.File() != 1 || st.Answer(0) != "Apply" {
		t.Fatalf("state changed after action disable: open=%v file=%d answer=%q", st.Open(), st.File(), st.Answer(0))
	}

	// Re-enable action, then lock entire card into ReadOnly mode.
	actionDisabled.Set(false)
	readOnly.Set(true)
	statusText.Set("Approved")
	h.Frame()

	h.MustFind("Read only")
	confirmNode := h.MustAccessByRole(ui.RoleButton, "Confirm")
	if !confirmNode.Disabled {
		t.Fatal("Confirm action button must be disabled in ReadOnly mode")
	}
	_ = h.Click("Confirm")
	_ = h.Click("Dry run")
	if clicks != 0 {
		t.Fatalf("ReadOnly action fired: clicks=%d", clicks)
	}
	if st.Answer(0) != "Apply" {
		t.Fatalf("ReadOnly allowed mutating Answer(0) to %q", st.Answer(0))
	}
	if !st.Open() || st.File() != 1 {
		t.Fatalf("ReadOnly lost state: open=%v file=%d", st.Open(), st.File())
	}

	// Missing-detail card without payload must render an alert callout.
	var emptyState approval.State
	emptyState.SetOpen(true)
	hMissing := testkit.New(t, func() {
		ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
			approval.Card(&emptyState, approval.Options{
				Name:    prop.Str("Approval"),
				Summary: prop.Str("Missing payload"),
				Status:  prop.Str("Incomplete"),
			})
		})
	}, testkit.WithSize(460, 240), testkit.WithReduceMotion(true))
	hMissing.SetLocale("en")
	hMissing.Frame()
	if _, ok := hMissing.AccessByRole(ui.RoleAlert, ""); !ok {
		t.Fatal("expected missing-detail RoleAlert when card has no payload")
	}
}

func TestNoOptionsRequiresTextAndPreservesComposition(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Details", Text: "What should change?"}},
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Details")))
	h.Compose("wancheng", 8)
	if st.Answer(0) != "" {
		t.Fatal("preedit became an answer")
	}
	h.Type("完成")
	if st.Answer(0) != "完成" {
		t.Fatal("lost typed answer")
	}
	st.SetOpen(false)
	h.Frame()
	st.SetOpen(true)
	h.Frame()
	if st.Answer(0) != "完成" {
		t.Fatal("collapsed question lost its answer")
	}
}

func TestStaleReleaseNeverActsOnReplacement(t *testing.T) {
	request := ui.NewSignal(1)
	disabled := ui.NewSignal(false)
	var hits []int
	h := testkit.New(t, func() {
		ui.DynamicOn(request.Get, func(id int) {
			var st approval.State
			st.SetOpen(true)
			approval.Card(&st, approval.Options{
				Name: prop.Str("Proposal"), Command: &approval.Command{Text: "pwd", CWD: "/work"},
				Actions: []approval.Action{{Key: "accept", Label: "Accept", OnClick: func() { hits = append(hits, id) }}},
			}).Disabled(disabled.Get)
		})
	}, testkit.WithSize(640, 520), testkit.WithReduceMotion(true))
	for _, change := range []func(){func() { request.Set(2) }, func() { disabled.Set(true) }} {
		p := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Accept"))
		h.PressButton(p, 0, 1)
		change()
		h.Frame()
		h.ReleaseButton(p, 0)
		h.Frame()
		if len(hits) != 0 {
			t.Fatalf("stale click fired for request %v", hits)
		}
	}
	disabled.Set(false)
	h.Frame()
	h.MustClick("Accept")
	if len(hits) != 1 || hits[0] != 2 {
		t.Fatalf("wrong current target %v", hits)
	}
}

func TestMultiSelectOtherReplacementEndsComposition(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	st.SetAnswer(0, `["Draft"]`)
	hits := 0
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"),
			Questions: []approval.Question{{
				Header: "Targets", MultiSelect: true, Other: true,
				Options: []approval.Option{{Label: "First"}},
			}},
			Actions: []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}},
		})
	}, testkit.WithSize(540, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Custom answer")
	h.Compose("ni", 2)
	st.SetAnswer(0, `["Replacement"]`)
	h.Frame()
	if !h.Focused("Custom answer") || h.MustAccessByRole(ui.RoleTextField, "Custom answer").Value != "Replacement" {
		t.Fatal("SetAnswer did not replace the focused draft in place")
	}
	h.MustClick("Approve")
	if hits != 1 {
		t.Fatal("replacing the composing draft blocked the next decision")
	}
}

func TestCompositionRetiresWithEditor(t *testing.T) {
	for _, mode := range []string{"collapse", "preset", "clear"} {
		t.Run(mode, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			hits := 0
			h := testkit.New(t, func() {
				approval.Card(&st, approval.Options{Name: prop.Str("Review"),
					Questions: []approval.Question{{Header: "Target", Other: true, Optional: mode == "clear", Options: []approval.Option{{Label: "Preset"}}}},
					Actions:   []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}}})
			}, testkit.WithSize(540, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.MustClick("Other")
			h.MustFocus("Custom answer")
			h.Compose("ni", 2)
			switch mode {
			case "collapse":
				st.SetOpen(false)
				h.Frame()
				st.SetOpen(true)
			case "preset":
				st.SetAnswer(0, "Preset")
			case "clear":
				h.MustClick("Clear selection")
			}
			h.Frame()
			h.MustClick("Approve")
			if hits != 1 {
				t.Fatal("retired composition blocked the next decision")
			}
		})
	}
}

func TestActionShortcutAndDragOff(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	hits, shortcuts := 0, 0
	disable := false
	h := testkit.New(t, func() {
		parent := ui.Column()
		parent.OnKey(func(ev ui.KeyEvent) bool {
			if (ev.Key == ui.KeySpace && ev.Mods == ui.Ctrl) || ev.Key == ui.KeyEnter {
				shortcuts++
				return true
			}
			return false
		})
		parent.ObserveInput(func(ev ui.InputEvent) {
			if disable && ev.Kind == ui.InputKeyDown {
				parent.Disabled(true)
			}
		})
		parent.Children(func() {
			approval.Card(&st, approval.Options{Name: prop.Str("Review"), Command: &approval.Command{Text: "echo ok", CWD: "."},
				OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl && ev.Key == ui.KeyEnter },
				Actions:      []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}}})
		})
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	h.MustFocus("Approve")
	h.Key(ui.Ctrl, ui.KeySpace)
	h.Key(ui.Alt, ui.KeyEnter)
	h.Key(ui.Shift, ui.KeyEnter)
	h.Key(0, ui.KeyEnter)
	if shortcuts != 3 || hits != 1 {
		t.Fatalf("shortcuts=%d actions=%d", shortcuts, hits)
	}
	hits = 0
	r := h.MustFind("Approve")
	pt := r.Center()
	h.Press(pt, 0)
	h.Release(ui.Point{X: r.X - 2, Y: pt.Y})
	if hits != 0 {
		t.Fatal("release outside the action activated it")
	}
	h.Press(pt, 0)
	h.Release(ui.Point{X: 1, Y: 1})
	h.Frame()
	h.Key(0, ui.KeySpace)
	if hits != 0 {
		t.Fatal("drag-off release leaked into keyboard action")
	}
	h.MustClick("Approve")
	if hits != 1 {
		t.Fatal("fresh click was lost")
	}
	h.MustFocus("Approve")
	disable = true
	h.Key(ui.Ctrl, ui.KeyEnter)
	if hits != 1 {
		t.Fatal("disabled ancestor allowed confirmation")
	}
}

func TestMissingCommandBinaryAndRecordedAnswer(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{Name: prop.Str("Review"), Command: &approval.Command{},
			Files:     []approval.File{{Name: "data.bin", Patch: &editor.FilePatch{Binary: true}}},
			Questions: []approval.Question{{Header: "Choice", Options: []approval.Option{{Label: "Preset"}}}}})
	}, testkit.WithSize(720, 860), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	st.SetAnswer(0, "Previously recorded")
	h.Frame()
	for _, label := range []string{"Working directory not specified. Verify execution scope.", "Command text is missing. Verify full scope before continuing.", "Binary file change (line diff unavailable).", "Previously recorded"} {
		if !h.HasText(label) {
			t.Fatalf("missing %q in %v", label, h.Texts())
		}
	}
	if h.MustAccessByRole(ui.RoleRadio, "Preset").Checked || h.HasText("Other") {
		t.Fatal("unmatched answer changed available choices")
	}
}

func TestActionKeysPreserveUniqueExplicitKeys(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	var hits []string
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:    prop.Str("Review"),
			Command: &approval.Command{Text: "echo ok", CWD: "/work"},
			Actions: []approval.Action{
				{Key: "decide-accept-1234", Label: "Approve", Primary: true, OnClick: func() { hits = append(hits, "accept") }},
				{Key: "decide-accept-1234", Label: "Approve duplicate", OnClick: func() { hits = append(hits, "dup") }},
				{Key: "", Label: "Empty key", OnClick: func() { hits = append(hits, "empty") }},
			},
		})
	}, testkit.WithSize(720, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Approve")
	h.MustClick("Approve duplicate")
	h.MustClick("Empty key")
	if len(hits) != 3 || hits[0] != "accept" || hits[1] != "dup" || hits[2] != "empty" {
		t.Fatalf("unexpected action hits: %v", hits)
	}
}

func TestFileNavigationIndependentOfDecisionAndDisclosure(t *testing.T) {
	var st approval.State
	var opens, diffs, decisions int
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"), Files: []approval.File{{
				Name: "dir/a.go", Text: "package a", Navigation: &approval.FileNavigation{
					OnOpen: func() { opens++ }, OnOpenDiff: func() { diffs++ },
				},
			}},
			Actions: []approval.Action{{Label: "Accept", OnClick: func() { decisions++ }}},
		}).Disabled(disabled)
	}, testkit.WithSize(600, 450), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.ClickRect(h.MustFind("Open file · dir/a.go"))
	h.MustFocus("View changes · dir/a.go")
	h.Key(0, ui.KeyEnter)
	if opens != 1 || diffs != 1 || decisions != 0 || st.Open() {
		t.Fatalf("navigation opened=%d diff=%d decision=%d expanded=%v", opens, diffs, decisions, st.Open())
	}
	h.ClickRect(h.MustFind("Review"))
	h.SettleFrames(3)
	h.MustFocus("Open file · dir/a.go")
	h.Key(0, ui.KeySpace)
	disabled.Set(true)
	h.Frame()
	h.ClickRect(h.MustFind("Open file · dir/a.go"))
	if opens != 2 || diffs != 1 || decisions != 0 || !st.Open() {
		t.Fatalf("expanded opened=%d diff=%d decision=%d expanded=%v", opens, diffs, decisions, st.Open())
	}
}

func TestFileNavigationFollowsSelection(t *testing.T) {
	var st approval.State
	var calls []string
	files := []approval.File{{Name: "a.go", Text: "first"}, {Name: "b.go", Text: "second"}}
	for i, f := range files {
		files[i].Navigation = &approval.FileNavigation{
			OnOpen: func() { calls = append(calls, f.Name) }, OnOpenDiff: func() { calls = append(calls, "diff "+f.Name) },
		}
	}
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{Name: prop.Str("Files"), Files: files, ReadOnly: prop.True})
	}, testkit.WithSize(560, 460), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.ClickRect(h.MustFind("2 files"))
	h.SettleFrames(3)
	h.MustClick("b.go")
	h.MustClick("Open file · b.go")
	h.MustFocus("View changes · b.go")
	h.Key(0, ui.KeyEnter)
	h.MustClick("Copy path")
	if !st.Open() || st.File() != 1 || h.Clipboard() != "b.go" || !slices.Equal(calls, []string{"b.go", "diff b.go"}) {
		t.Fatalf("open=%v file=%d path=%q calls=%v", st.Open(), st.File(), h.Clipboard(), calls)
	}
}

func TestRestoredEmptyMultiSelect(t *testing.T) {
	var st approval.State
	st.SetAnswer(0, "[ ]")
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{{
				Header: "Targets", MultiSelect: true,
				Options: []approval.Option{{Label: "Build"}, {Label: "Test"}},
			}},
		})
	})
	h.Frame()
	if st.Answer(0) != "" {
		t.Errorf("collapsed restore=%q", st.Answer(0))
	}
	st.SetOpen(true)
	h.Frame()
	if st.Answer(0) != "" || h.HasText("[ ]") {
		t.Errorf("empty restore=%q", st.Answer(0))
	}
	const recorded = `[ "Test", "Build" ]`
	for _, raw := range []string{"[]", " [ ] ", "null", " null "} {
		st.SetAnswer(0, recorded)
		if st.Answer(0) != recorded {
			t.Fatal("record changed before editing")
		}
		st.SetAnswer(0, raw)
		h.Frame()
		if got := st.Answer(0); got != "" || h.HasText(raw) {
			t.Errorf("restore %q=%q", raw, got)
		}
	}
}

func TestEmptyMultiSelectRestorationScope(t *testing.T) {
	var st approval.State
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{
				{Header: "Targets", MultiSelect: true, Other: true, Options: []approval.Option{{Label: "Build"}}},
				{Header: "Mode", Options: []approval.Option{{Label: "Normal"}}},
				{Header: "Notes"},
			},
		})
	}, testkit.WithSize(580, 800), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	for _, raw := range []string{"[]", "null"} {
		st.SetOpen(false)
		h.Frame()
		st.SetAnswer(0, `["Build","Custom"]`)
		st.SetAnswer(0, raw)
		if st.Answer(0) != "" {
			t.Errorf("collapsed replacement=%q", st.Answer(0))
		}
		st.SetOpen(true)
		st.SetAnswer(0, `["Custom"]`)
		h.Frame()
		if h.MustAccessByRole(ui.RoleTextField, "Custom answer").Value != "Custom" {
			t.Fatal("custom answer missing")
		}
		st.SetAnswer(0, raw)
		h.Frame()
		if st.Answer(0) != "" || h.MustAccessByRole(ui.RoleCheckBox, "Other").Checked || h.HasText("Custom") {
			t.Fatal("custom answer survived clear")
		}
		if _, ok := h.AccessByRole(ui.RoleTextField, "Custom answer"); ok {
			t.Error("editor still visible")
		}
		h.MustClick("Other")
		if h.MustAccessByRole(ui.RoleTextField, "Custom answer").Value != "" {
			t.Error("custom draft survived clear")
		}
		for _, index := range []int{1, 2} {
			st.SetAnswer(index, raw)
			if st.Answer(index) != raw {
				t.Errorf("answer %d lost literal %q", index, raw)
			}
		}
	}
}

func TestHeldEnterOpensApprovalOnce(t *testing.T) {
	var st approval.State
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Note"}},
			Actions:   []approval.Action{{Label: "Allow", Primary: true, OnClick: func() { t.Fatal("disclosure approved") }}},
		})
	}, testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if !st.Open() {
		t.Fatal("held Enter folded the card")
	}
	h.Key(0, ui.KeyEnter)
	if st.Open() {
		t.Fatal("fresh Enter did not fold the card")
	}
}

func TestApprovalFileCopyAlignment(t *testing.T) {
	long := strings.Repeat("longname", 24) + ".go"
	for _, tc := range []struct{ name, text string }{{"a.go", "b"}, {long, "b"}, {long, ""}} {
		name := tc.name
		var state approval.State
		state.SetOpen(true)
		patch := parseSinglePatch(t, "--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-a\n+b\n")
		h := testkit.New(t, func() {
			approval.Card(&state, approval.Options{Name: prop.Str("Review"), Summary: prop.Str("Selected file"), Files: []approval.File{{Name: name, Patch: patch, Text: tc.text}}})
		}, testkit.WithSize(380, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()
		path, copyPath := h.MustFind(name), h.MustFind("Copy path")
		copyBody, wrap := h.MustFind("Copy diff"), h.MustFind("Soft wrap")
		if copyBody.Center().Y != wrap.Center().Y || copyPath.Center().Y != path.Center().Y ||
			copyPath.X < path.X+path.W || copyPath.X+copyPath.W > 380 || copyPath.W != wrap.W || path.H > copyPath.H {
			t.Errorf("path=%v copy path=%v wrap=%v copy diff=%v", path, copyPath, wrap, copyBody)
		}
		if gap := copyPath.Y - (copyBody.Y + copyBody.H); gap < 2 {
			t.Errorf("copy buttons only %.2f DIP apart with source=%v", gap, tc.text != "")
		}
		h.MustClick("Copy path")
		if h.Clipboard() != name {
			t.Fatal("copy lost part of the path")
		}
	}
}

func TestApprovalWorkingDirectorySurface(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		var state approval.State
		state.SetOpen(true)
		pending := ui.NewSignal(true)
		h := testkit.New(t, func() {
			approval.Card(&state, approval.Options{Name: prop.Str("Review"), Attention: pending.Get, Command: &approval.Command{CWD: "/project", Text: "pwd"}})
		}, testkit.WithSize(480, 350), testkit.WithMode(mode), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		for _, attention := range []bool{true, false} {
			pending.Set(attention)
			h.Frame()
			cwd, cmd := h.MustFind("Working directory"), h.MustFind("Command")
			img := h.Image()
			x := int(cwd.Center().X)
			if got, want := img.RGBAAt(x, int(cwd.Center().Y)), img.RGBAAt(x, int(cmd.Center().Y)); got != want {
				t.Errorf("%v attention=%t: directory fill %v, command fill %v", mode, attention, got, want)
			}
			tok := h.Tokens().Peek()
			top := h.MustFind("Copy directory").Y - theme.SpaceTight - theme.BorderWidthBase
			border := theme.Composite(tok.Border.Hairline, tok.Surface.Inset)
			if got, want := img.RGBAAt(x, int(top)), testkit.ColorFromStyle(border); !testkit.RGBANear(got, want, 1) {
				t.Errorf("%v attention=%t: directory edge %v, want %v", mode, attention, got, want)
			}
			if !h.AreaHasColor(cwd, tok.Text.Muted, 2) {
				t.Errorf("%v attention=%t: directory title lacks muted ink %v", mode, attention, tok.Text.Muted)
			}
		}
	}
}
