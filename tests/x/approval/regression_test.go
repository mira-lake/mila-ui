package approval_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/approval"
)

func TestMultiSelectWithoutOtherShowsUnmatchedRecordedAnswer(t *testing.T) {
	var st approval.State
	st.SetAnswer(0, `["Alpha","CustomUnknown"]`)
	st.SetOpen(true)

	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Questions"),
			Questions: []approval.Question{{
				Header:      "Targets",
				MultiSelect: true,
				Other:       false,
				Options: []approval.Option{
					{Label: "Alpha"},
					{Label: "Beta"},
				},
			}},
		})
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	alpha := h.MustAccessByRole(ui.RoleCheckBox, "Alpha")
	if !alpha.Checked {
		t.Fatal("expected Alpha to be checked")
	}
	if !h.HasText(`["Alpha","CustomUnknown"]`) {
		t.Fatalf("unmatched recorded answer was hidden from UI; texts=%v", h.Texts())
	}

	// Clearing the unmatched label removes the recorded-answer row.
	st.SetAnswer(0, `["Alpha"]`)
	h.Frame()
	if h.HasText(`["Alpha"]`) {
		t.Fatalf("matched-only answer should not show recorded-answer row; texts=%v", h.Texts())
	}

	// Restoring an unmatched label brings the recorded-answer row back.
	st.SetAnswer(0, `["Beta","ExtraLabel"]`)
	h.Frame()
	if !h.HasText(`["Beta","ExtraLabel"]`) {
		t.Fatalf("updated unmatched answer did not show recorded-answer row; texts=%v", h.Texts())
	}
}

func TestCompositionSurvivesOtherEditorRemoval(t *testing.T) {
	for _, multi := range []bool{false, true} {
		name, draft, preset := "single", "Draft", "Preset"
		if multi {
			name, draft, preset = "multiple", `["Draft"]`, `["Preset"]`
		}
		t.Run(name, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			st.SetAnswer(1, draft)
			hits := 0
			h := testkit.New(t, func() {
				approval.Card(&st, approval.Options{
					Name: prop.Str("Review"),
					Questions: []approval.Question{
						{Header: "Reason"},
						{Header: "Target", MultiSelect: multi, Other: true, Options: []approval.Option{{Label: "Preset"}}},
					},
					Actions: []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}},
				})
			}, testkit.WithSize(520, 720), testkit.WithReduceMotion(true))
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
			h.Compose("ni", 2)
			st.SetAnswer(1, preset)
			h.Frame()
			if !h.MustAccessByRole(ui.RoleTextField, "Reason").Focused {
				t.Fatal("first editor lost focus")
			}
			h.MustClick("Approve")
			if hits != 0 {
				t.Fatal("removing the second editor allowed approval during composition")
			}
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
			if got := st.Answer(0); got != "ni" {
				t.Fatalf("answer at blur = %q", got)
			}
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("你")
			h.MustClick("Approve")
			if hits != 1 || st.Answer(0) != "你" {
				t.Fatalf("hits=%d answer=%q", hits, st.Answer(0))
			}
		})
	}
}

func TestInactiveWindowRejectsConfirmKey(t *testing.T) {
	var st approval.State
	hits := 0
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{Name: prop.Str("Review"), Command: &approval.Command{Text: "run"},
			OnConfirmKey: func(ev ui.KeyEvent) bool { return ev.Mods == ui.Ctrl },
			Actions:      []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}}})
	}, testkit.WithReduceMotion(true))
	h.MustFocus("Approve")
	h.SetWindowActive(false)
	h.Key(ui.Ctrl, ui.KeyEnter)
	if hits != 0 {
		t.Fatal("inactive window accepted shortcut")
	}
	h.SetWindowActive(true)
	h.MustFocus("Approve")
	h.Key(ui.Ctrl, ui.KeyEnter)
	if hits != 1 {
		t.Fatal("active window rejected shortcut")
	}
}

func TestFileSelectionBoundToRequest(t *testing.T) {
	for _, name := range []string{"single", "multiple"} {
		t.Run(name, func(t *testing.T) {
			files := []approval.File{{Name: "first", Text: "one"}}
			if name == "multiple" {
				files = append(files, approval.File{Name: "second", Text: "two"})
			}
			var st approval.State
			st.SelectFile(math.MaxInt)
			h := testkit.New(t, func() { approval.Card(&st, approval.Options{Name: prop.Str("Review"), Files: files}) }, testkit.WithReduceMotion(true))
			last := len(files) - 1
			if st.File() != last {
				t.Fatalf("initial file=%d want %d", st.File(), last)
			}
			st.SelectFile(-1)
			if st.File() != 0 {
				t.Fatal("negative selection")
			}
			st.SelectFile(9)
			if st.File() != last {
				t.Fatal("collapsed selection out of bounds")
			}
			st.SetOpen(true)
			h.Frame()
			st.SelectFile(math.MaxInt)
			h.Frame()
			h.MustAccessByRole(ui.RoleTextField, files[last].Name)
			if st.File() != last {
				t.Fatal("expanded selection out of bounds")
			}
		})
	}
}

func TestFilePatchMetadata(t *testing.T) {
	for _, tc := range []struct {
		name  string
		patch editor.FilePatch
		text  string
	}{
		{"rename", editor.FilePatch{OldName: "previous.txt", NewName: "next.txt"}, ""},
		{"mode", editor.FilePatch{OldName: "next.txt", NewName: "next.txt", OldMode: "100644", NewMode: "100755"}, "source"},
		{"empty", editor.FilePatch{OldName: "next.txt", NewName: "next.txt"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			h := testkit.New(t, func() {
				approval.Card(&st, approval.Options{Name: prop.Str("Review"), Files: []approval.File{{Name: "next.txt", Patch: &tc.patch, Text: tc.text}}})
			}, testkit.WithSize(640, 540), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			want := tc.patch.Format()
			if want == "" {
				h.MustFind("No diff or file text is available for this file.")
				return
			}
			field := h.MustAccessByRole(ui.RoleTextField, "next.txt")
			if field.Bounds.H <= 0 {
				t.Fatal("missing patch viewport")
			}
			h.MustClick("Copy diff")
			if h.Clipboard() != want {
				t.Fatalf("clipboard=%q want %q", h.Clipboard(), want)
			}
			if tc.text != "" {
				h.MustClick("Source")
				h.MustClick("Copy original source")
				if h.Clipboard() != tc.text {
					t.Fatal("missing source")
				}
			}
		})
	}
}

func TestEmptySingleChoiceCannotClearAnswer(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	st.SetAnswer(0, "First")
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"),
			Questions: []approval.Question{{
				Header: "Target", Options: []approval.Option{{Label: "First"}, {Description: "No label"}},
			}},
		})
	}, testkit.WithReduceMotion(true))
	h.ClickAt(h.MustFind("No label").Center())
	if st.Answer(0) != "First" {
		t.Fatal("empty label cleared selection")
	}
}

func TestOtherWhitespaceKeepsRecordedLabels(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	const raw = `[ "First", "Custom" ]`
	st.SetAnswer(0, raw)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name: prop.Str("Review"),
			Questions: []approval.Question{{
				Header: "Target", Other: true, MultiSelect: true, Options: []approval.Option{{Label: "First"}},
			}},
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Custom answer")
	h.Key(0, ui.KeyEnd)
	h.Type(" ")
	if got := st.Answer(0); got != raw {
		t.Fatalf("whitespace rewrote recorded labels: %q", got)
	}
	h.Type("x")
	if got := st.Answer(0); got != `["First","Custom x"]` {
		t.Fatalf("changed draft=%q", got)
	}
}

func BenchmarkOtherWhitespace(b *testing.B) {
	var st approval.State
	st.SetOpen(true)
	st.SetAnswer(0, `["First","Custom"]`)
	opts := make([]approval.Option, 1000)
	for i := range opts {
		opts[i].Label = "First"
	}
	h := testkit.New(b, func() {
		approval.Card(&st, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Target", Other: true, MultiSelect: true, Options: opts}},
		})
	}, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustFocus("Custom answer")
	h.Key(0, ui.KeyEnd)
	b.ReportAllocs()
	for b.Loop() {
		h.Type(" ")
		h.Key(0, ui.KeyBackspace)
	}
}

func TestDisabledCardSettlesAfterPaint(t *testing.T) {
	var st approval.State
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:    prop.Str("Review"),
			Command: &approval.Command{Text: "run"},
			Actions: []approval.Action{{Label: "Approve", OnClick: func() {}}},
		}).Disabled(true)
	}, testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("disabled card kept requesting frames")
	}
}

func TestApprovalHeaderHoverAndFocusRingOLED(t *testing.T) {
	for _, hc := range []bool{false, true} {
		t.Run(fmt.Sprintf("hc=%t", hc), func(t *testing.T) {
			opts := theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: hc}
			tok := theme.NewAppearance(opts).Tokens()
			var st approval.State
			st.SetOpen(true)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(tok.Surface.Canvas),
					s.Padding(16),
				).Children(func() {
					approval.Card(&st, approval.Options{
						Name:      prop.Str("Command"),
						Summary:   prop.Str("Check status"),
						Status:    prop.Str("Pending"),
						Attention: prop.True,
						Command:   &approval.Command{CWD: "/project", Text: "git status --short"},
						Actions:   []approval.Action{{Key: "allow", Label: "Allow", Primary: true, OnClick: func() {}}},
					})
				})
			}, testkit.WithSize(520, 320), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			hdr := h.MustAccessByRole(ui.RoleDisclosure, "").Bounds
			probe := ui.Point{X: hdr.X + hdr.W/2 + 20, Y: hdr.Y + hdr.H/2}
			outside := ui.Point{X: hdr.X - 8, Y: hdr.Y - 8}

			wantRest := testkit.ColorFromStyle(tok.Surface.Canvas)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("rest approval header fill = %v, want %v", got, wantRest)
			}

			h.MoveTo(probe)
			h.Frame()
			wantHover := testkit.ColorFromStyle(tok.Surface.Hover)
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantHover {
				t.Fatalf("hovered approval header fill = %v, want Surface.Hover %v", got, wantHover)
			}

			h.MoveTo(outside)
			h.Key(0, ui.KeyTab)
			h.Frame()
			if got := h.Image().RGBAAt(int(probe.X), int(probe.Y)); got != wantRest {
				t.Fatalf("focused approval header fill = %v, want rest %v", got, wantRest)
			}
			h.AssertInsetFocusRing(hdr)
		})
	}
}

func TestApprovalWaitsForRestrictions(t *testing.T) {
	for _, kind := range []string{"card", "action"} {
		t.Run(kind, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			hits := 0
			var supply *ui.AsyncSource[bool]
			h := testkit.New(t, func() {
				pending, src := ui.NewAsyncSource[bool]()
				supply = src
				opt := approval.Options{
					Name:         prop.Str("Review"),
					Questions:    []approval.Question{{Header: "Reason"}},
					Actions:      []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}},
					OnConfirmKey: func(e ui.KeyEvent) bool { return e.Mods == ui.Ctrl },
				}
				if kind == "card" {
					opt.ReadOnly = pending.Get
				} else {
					opt.Actions[0].Disabled = pending.Get
				}
				approval.Card(&st, opt)
			}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
			if kind == "card" {
				h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
				h.Type("draft")
				if st.Answer(0) != "" {
					t.Error("edited while permission was pending")
				}
			}
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Approve")))
			h.Key(ui.Ctrl, ui.KeyEnter)
			if hits != 0 {
				t.Fatalf("pending permission allowed %d approvals", hits)
			}
			supply.Resolve(false)
			h.Frame()
			h.MustClick("Approve")
			if hits != 1 {
				t.Fatalf("approved %d times after resolution", hits)
			}
		})
	}
}

func TestApprovalHiddenComposition(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	hits := 0
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{
			Name:      prop.Str("Review"),
			Questions: []approval.Question{{Header: "Reason"}},
			Actions:   []approval.Action{{Label: "Approve", OnClick: func() { hits++ }}},
		})
	}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
	h.Compose("ni", 2)
	h.SetWindowHidden(true)
	h.Frame()
	h.SetWindowHidden(false)
	h.Frame()
	h.MustClick("Approve")
	if hits != 0 {
		t.Fatalf("approved composition %q", st.Answer(0))
	}
	h.MustClick("Approve")
	if hits != 1 {
		t.Fatalf("approval after composition = %d", hits)
	}
}

func TestExplicitResetCancelsPreedit(t *testing.T) {
	var st approval.State
	st.SetOpen(true)
	h := testkit.New(t, func() {
		approval.Card(&st, approval.Options{Name: prop.Str("Review"), Questions: []approval.Question{{Header: "Reason"}, {Header: "Other"}}})
	}, testkit.WithSize(520, 560), testkit.WithReduceMotion(true))
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
	h.Compose("ni", 2)
	before := h.TextInputState()
	st.SetAnswer(0, "")
	h.Frame()
	after := h.TextInputState()
	if !after.Active || after.Client == nil || before.Client == after.Client {
		t.Errorf("reset did not hand off the focused platform input client")
	}
	h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Other")))
	if got := st.Answer(0); got != "" {
		t.Fatalf("stale preedit overwrote reset: %q", got)
	}
}

func TestApprovalRestrictionRevoked(t *testing.T) {
	for _, kind := range []string{"reject", "switch", "pending"} {
		t.Run(kind, func(t *testing.T) {
			var st approval.State
			st.SetOpen(true)
			calls := 0
			var revoke, restore func()
			h := testkit.New(t, func() {
				permission, src := ui.NewAsyncSource[bool]()
				src.Resolve(false)
				current := ui.NewSignal(permission)
				next, future := ui.NewAsyncSource[bool]()
				revoke = func() {
					switch kind {
					case "reject":
						src.Reject(errors.New("permission unavailable"))
					case "switch":
						src = future
						current.Set(next)
					case "pending":
						src.SetPending()
					}
				}
				restore = func() { src.Resolve(false) }
				approval.Card(&st, approval.Options{
					Name: prop.Str("Review"), ReadOnly: func() bool { return current.Get().Get() },
					Questions:    []approval.Question{{Header: "Reason"}},
					Actions:      []approval.Action{{Label: "Approve", OnClick: func() { calls++ }}},
					OnConfirmKey: func(e ui.KeyEvent) bool { return e.Mods == ui.Ctrl },
				})
			}, testkit.WithSize(520, 480), testkit.WithReduceMotion(true))
			h.MustClick("Approve")
			revoke()
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyEnter)
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Approve")))
			h.ClickAt(testkit.AccessCenter(h.MustAccessByRole(ui.RoleTextField, "Reason")))
			h.Type("blocked")
			if calls != 1 || st.Answer(0) != "" {
				t.Errorf("unavailable restriction allowed calls=%d text=%q", calls, st.Answer(0))
			}
			restore()
			h.Frame()
			h.MustClick("Approve")
			if calls != 2 {
				t.Fatalf("calls after recovery=%d", calls)
			}
		})
	}
}

func TestPlainEnterRequiresAvailableDecision(t *testing.T) {
	for _, kind := range []string{"inactive", "ancestor", "stale"} {
		t.Run(kind, func(t *testing.T) {
			var revoke bool
			h := startApprovalKeyboard(t, func() {
				parent := ui.Column()
				parent.ObserveInput(func(ev ui.InputEvent) {
					if revoke && kind == "ancestor" && ev.Kind == ui.InputKeyDown {
						parent.Disabled(true)
					}
				}).Children(func() {
					approval.Card(new(approval.State), approval.Options{
						Name: prop.Str("Review"),
						Actions: []approval.Action{{
							Label:    "Allow",
							Disabled: func() bool { return revoke && kind == "stale" },
							OnClick:  func() { t.Error("Enter confirmed an unavailable decision") },
						}},
					})
				})
			})
			h.MustFocus("Allow")
			revoke = true
			if kind == "inactive" {
				h.SetWindowActive(false)
			}
			h.keys(ui.KeyEnter)
		})
	}
}

func TestPlainEnterWithAsyncRestriction(t *testing.T) {
	for _, kind := range []string{"read-only", "disabled"} {
		t.Run(kind, func(t *testing.T) {
			var hits, shortcuts int
			var permission *ui.AsyncSource[bool]
			h := startApprovalKeyboard(t, func() {
				ui.Shortcut(0, ui.KeyEnter, func() { shortcuts++ })
				value, src := ui.NewAsyncSource[bool]()
				permission = src
				src.Resolve(false)
				o := approval.Options{
					Name: prop.Str("Review"),
					Actions: []approval.Action{{Label: "Allow", OnClick: func() {
						hits++
						src.Resolve(true)
					}}},
				}
				if kind == "read-only" {
					o.ReadOnly = value.Get
				} else {
					o.Actions[0].Disabled = value.Get
				}
				approval.Card(new(approval.State), o)
			})
			for _, revoke := range []func(){permission.SetPending, func() { permission.Reject(errors.New("permission unavailable")) }} {
				h.MustFocus("Allow")
				revoke()
				h.Frame()
				h.keys(ui.KeyEnter)
				if hits != 0 || !h.MustAccessByRole(ui.RoleButton, "Allow").Disabled {
					t.Fatal("unavailable decision remained active")
				}
				permission.Resolve(false)
				h.Frame()
			}
			h.MustFocus("Allow")
			shortcuts = 0
			h.KeyPress(0, ui.KeyEnter)
			h.repeat(0, ui.KeyEnter)
			if hits != 1 || shortcuts != 0 || !h.Focused("Approval actions") {
				t.Fatalf("held Enter after recovery: decisions=%d shortcuts=%d", hits, shortcuts)
			}
		})
	}
}
