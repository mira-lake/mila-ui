package diffviewer_test

import (
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func tester(t testing.TB, view func(), w, h float32) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithSize(w, h), testkit.WithoutTheme()).Tester
}

func buttonCenter(t *testing.T, tt *ui.Tester, label string) ui.Point {
	t.Helper()
	b, ok := tt.AccessNamed(label)
	if !ok || b.Bounds.Empty() {
		t.Fatalf("missing control %q", label)
	}
	return ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
}

func TestControlledLayoutAndReentrantReplacement(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	layout := ui.NewSignal(editor.DiffSplit)
	rev := ui.NewSignal(uint64(0))
	title := ui.NewSignal("file")
	builds, requests := 0, 0
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, Controls: true, Title: title.Get, Layout: layout.Get, Revision: rev.Get, Actions: func() { builds++ },
			OnLayoutChange: func(next editor.DiffLayout) {
				requests++
				if next != editor.DiffUnified || d.Layout != editor.DiffSplit {
					t.Fatal("proposal changed native layout before acceptance")
				}
				if requests == 2 {
					layout.Set(next)
					ui.Flush()
					d.New = editor.NewBuffer("fresh\nsecond")
					rev.Set(1)
					title.Set("replacement")
					ui.Flush()
				}
			}})
	}, 710, 320)
	tt.SetLocale("en")
	initialBuilds := builds
	if err := tt.Click("Unified view"); err != nil {
		t.Fatal(err)
	}
	if b, _ := tt.AccessNamed("Unified view"); b.Checked || d.Layout != editor.DiffSplit || requests != 1 {
		t.Fatal("rejected layout changed the comparison")
	}
	if err := tt.Click("Unified view"); err != nil {
		t.Fatal(err)
	}
	if b, _ := tt.AccessNamed("Unified view"); !b.Checked || d.Layout != editor.DiffUnified || requests != 2 || initialBuilds == 0 || builds != initialBuilds || !tt.HasText("replacement") || !tt.HasText("+2") {
		t.Fatalf("layout=%v requests=%d builds=%d texts=%v", d.Layout, requests, builds, tt.Texts())
	}
}

func TestNativeReadOnlyCompositionAndReplacement(t *testing.T) {
	editable := ui.NewSignal(true)
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 200, Revision: rev.Get, Editable: editable.Get})
	}, 720, 340)
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyA)
	// Native editors keep marked text inside the buffer. The commit
	// must replace the marked range exactly once.
	tt.Compose("候", 1)
	if d.New.String() != "候" {
		t.Fatalf("missing marked range: %q", d.New.String())
	}
	tt.Type("文")
	if d.New.String() != "文" {
		t.Fatal("native commit did not replace the selection")
	}
	editable.Set(false)
	tt.Frame()
	tt.Compose("拒", 1)
	tt.Type("拒绝")
	if d.New.String() != "文" {
		t.Fatalf("read-only input changed text: %q", d.New.String())
	}
	if active, noIME := tt.TextInputActive(); active && !noIME {
		t.Fatal("read-only side kept its input method")
	}
	editable.Set(true)
	tt.Frame()
	focusNativeCode(t, tt, "New text")
	tt.Compose("未", 1)
	original := d.New
	before := original.String()
	d.New = editor.NewBuffer("replacement")
	rev.Set(1)
	tt.Frame()
	tt.Type("late")
	if d.New.String() != "replacement" || original.String() != before {
		t.Fatalf("a pending commit crossed documents: original %q -> %q, new %q", before, original.String(), d.New.String())
	}
}

func TestActionOwnerAndCaptureTransfer(t *testing.T) {
	rev := ui.NewSignal(uint64(0))
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	disabled, ancestor := ui.NewSignal(false), ui.NewSignal(false)
	tt := tester(t, func() {
		ui.Column().Style(st.Width(st.Fill)).Disabled(ancestor).Children(func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, CopyNew: true, Height: 180, Revision: rev.Get}).Disabled(disabled)
		})
	}, 680, 320)
	tt.SetLocale("en")
	a, b := buttonCenter(t, tt, "Unified view"), buttonCenter(t, tt, "Copy new text")
	tt.SetClipboard("unchanged")
	for _, button := range []int{1, 2} {
		tt.Press(a, 0)
		tt.PressButton(b, button, 1)
		tt.ReleaseButton(b, 0)
		tt.ReleaseButton(b, button)
		if d.Layout != editor.DiffSplit || tt.Clipboard() != "unchanged" {
			t.Fatalf("button %d transferred primary activation", button)
		}
	}
	for _, off := range []*ui.Signal[bool]{ancestor, disabled} {
		tt.Press(b, 0)
		off.Set(true)
		tt.Frame()
		off.Set(false)
		tt.Frame()
		tt.Release(b)
		if tt.Clipboard() != "unchanged" {
			t.Fatal("disabled press survived re-enable")
		}
	}
	tt.Press(b, 0)
	rev.Set(1)
	tt.Release(b)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("owner revision did not retire copy press")
	}
	tt.ClickAt(b)
	if tt.Clipboard() != "after" {
		t.Fatal("a fresh press did not copy")
	}
}

func TestStableHunkBarAndFeedbackDisposal(t *testing.T) {
	show := ui.NewSignal(true)
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), HunkActions: true}
	tt := tester(t, func() {
		motion.Adopt(motion.Policy{ReduceMotion: true})
		ui.Show(show, func() {
			diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, Controls: true, CopyNew: true})
		})
	}, 690, 320)
	tt.SetLocale("en")
	line, ok := tt.AccessByRole(ui.RoleInsertion, "after")
	if !ok {
		t.Fatal("missing changed line")
	}
	tt.MoveTo(ui.Point{X: line.Bounds.X + 20, Y: line.Bounds.Y + line.Bounds.H/2})
	for range 4 {
		tt.Frame()
	}
	if _, ok := tt.AccessNamed("Revert"); !ok {
		t.Fatal("hover did not expose a hunk")
	}
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Fatal("stationary hunk kept requesting frames")
	}
	if err := tt.Click("Copy new text"); err != nil {
		t.Fatal(err)
	}
	show.Set(false)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("unmounted comparison has %d timers", tt.Timers())
	}
}

func TestDividerUsesLocalMotion(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	var root ui.Element
	pose := ui.NewSignal(st.Transform{Scale: .75})
	tt := tester(t, func() {
		root = diffviewer.DiffViewer(&d, diffviewer.Options{HideHeader: true, HideStatus: true, Frameless: true, Height: 180}).
			Style(st.Pose(pose))
	}, 800, 280)
	tt.SetScale(2)
	tt.Frame()
	x, y := root.LocalToWindow(400, 72)
	start := ui.Point{X: x, Y: y}
	end := ui.Point{X: x + 36, Y: y}
	tt.Drag(start, end)
	want := float32(50 + 100*48.0/799)
	if d.SplitPercent < want-.15 || d.SplitPercent > want+.15 {
		t.Fatalf("divider at %.2f%%, want %.2f%%", d.SplitPercent, want)
	}
	before := d.SplitPercent
	tt.PressButton(end, 2, 1)
	tt.MoveTo(start)
	tt.ReleaseButton(start, 2)
	if d.SplitPercent != before {
		t.Fatal("middle drag changed the split")
	}
	pose.Set(st.Transform{Scale: 1})
	tt.Frame()
	x, y = root.LocalToWindow(448, 72)
	start = ui.Point{X: x, Y: y}
	end = ui.Point{X: x - 28, Y: y}
	for _, button := range []int{1, 2} {
		tt.PressButton(start, button, 1)
		tt.MoveTo(end)
		tt.ReleaseButton(end, button)
		if d.SplitPercent != before {
			t.Fatalf("button %d moved the native divider from %v to %v", button, before, d.SplitPercent)
		}
	}
	tt.Drag(start, end)
	if !(d.SplitPercent < before) {
		t.Fatal("primary drag did not recover")
	}
}

func TestCopySpaceRetiresOnReplacementAndEditing(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after")}
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, CopyNew: true, Height: 180, Revision: rev.Get})
	}, 700, 330)
	tt.SetLocale("en")
	for n := 0; n < 18 && !tt.Focused("Copy new text"); n++ {
		tt.Key(0, ui.KeyTab)
	}
	if !tt.Focused("Copy new text") {
		t.Fatal("cannot reach copy")
	}
	tt.SetClipboard("unchanged")
	tt.KeyPress(0, ui.KeySpace)
	d.New = editor.NewBuffer("next")
	rev.Set(1)
	tt.Frame()
	tt.KeyRelease(0, ui.KeySpace)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("Space crossed a replacement")
	}
	pt := buttonCenter(t, tt, "Copy new text")
	tt.Press(pt, 0)
	d.New.Reset("edited")
	tt.Frame()
	tt.Release(pt)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("copy crossed an edit")
	}
	tt.ClickAt(pt)
	if got := tt.Clipboard(); got != "edited" {
		t.Fatalf("fresh copy %q", got)
	}
}

func TestDiffPanelCompositionAndReadOnlySearch(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before\nother"), New: editor.NewBuffer("after\n新词")}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220, Controls: true}) }, 760, 420)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Compose("候", 1)
	tt.Type("新词")
	tt.Key(0, ui.KeyEnter)
	if f, ok := tt.AccessByRole(ui.RoleTextField, "Find text"); !ok || f.Value != "新词" || !f.Focused || d.New.String() != "after\n新词" {
		t.Fatalf("composed search escaped its field: %+v", f)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Ctrl, ui.KeyG)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Compose("1", 1)
	tt.Type("2")
	tt.Key(0, ui.KeyEnter)
	if d.CursorPos().Line != 1 || d.New.String() != "after\n新词" {
		t.Fatalf("go to committed line failed: %+v", d.CursorPos())
	}
}

func TestDiffBufferReleaseAfterAction(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("first"), New: editor.NewBuffer("second")}
	rev := ui.NewSignal(uint64(0))
	old, newBuf := weak.Make(d.Old), weak.Make(d.New)
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 160, Controls: true, CopyNew: true, Revision: rev.Get})
	}, 660, 330)
	tt.SetLocale("en")
	if err := tt.Click("Copy new text"); err != nil {
		t.Fatal(err)
	}
	d.Old, d.New = editor.NewBuffer("third"), editor.NewBuffer("fourth")
	rev.Set(1)
	for range 4 {
		tt.Frame()
	}
	runtime.GC()
	if old.Value() != nil || newBuf.Value() != nil {
		t.Fatalf("retained replaced buffers: old=%v new=%v", old.Value() != nil, newBuf.Value() != nil)
	}
	if tt.Timers() != 0 {
		t.Fatal("retained copy timer")
	}
	runtime.KeepAlive(tt)
}

func TestCustomHunkReleaseUsesPressedDocument(t *testing.T) {
	for _, mode := range []string{"unchanged", "replacement", "edited", "revision", "editable", "controlled", "disabled", "hidden"} {
		t.Run(mode, func(t *testing.T) {
			original := editor.NewBuffer("after")
			d := editor.DiffState{Old: editor.NewBuffer("before"), New: original, Editable: true, HunkActions: true}
			editable := ui.NewSignal(true)
			revision, disabled := ui.NewSignal(uint64(0)), ui.NewSignal(false)
			opts := diffviewer.Options{Height: 180, Revision: revision.Get}
			if mode == "controlled" {
				d.EditableOriginal = true
				opts.Editable = editable.Get
			}
			calls := 0
			d.RenderHunkActions = func(bar ui.Element, a *editor.DiffHunkActions) {
				bar.Children(func() {
					ui.Button("Revert change").Style(st.Height(20)).KeepFocus().OnClick(func() {
						calls++
						a.Revert()
					})
				})
			}
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, opts).Disabled(disabled)
			}, 700, 320)
			focusNativeCode(t, tt, "New text")
			pt := buttonCenter(t, tt, "Revert change")
			tt.Press(pt, 0)
			switch mode {
			case "replacement":
				d.New = editor.NewBuffer("replacement")
				revision.Set(1)
			case "edited":
				d.New.Reset("changed")
			case "revision":
				revision.Set(1)
			case "editable":
				d.Editable = false
				revision.Set(1)
			case "controlled":
				editable.Set(false)
				tt.Frame()
			case "disabled":
				disabled.Set(true)
				tt.Frame()
				disabled.Set(false)
			case "hidden":
				d.HunkActions = false
				revision.Set(1)
			}
			before, after := original.String(), d.New.String()
			tt.Release(pt)
			if mode == "unchanged" {
				if calls != 1 || d.New.String() != "before" {
					t.Fatalf("fresh action: calls %d, text %q", calls, d.New.String())
				}
			} else if calls != 0 || original.String() != before || d.New.String() != after {
				t.Fatalf("stale action: calls %d, original %q, current %q", calls, original.String(), d.New.String())
			}
		})
	}
}

func TestCustomNativeHunkControlsRetirePress(t *testing.T) {
	for _, mode := range []string{"fresh", "space", "replacement", "secondary", "middle"} {
		t.Run(mode, func(t *testing.T) {
			d := editor.DiffState{
				Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"),
				HunkActions: true, RenderHunkActions: editor.DefaultHunkActions,
			}
			revision := ui.NewSignal(uint64(0))
			tt := tester(t, func() {
				diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, Revision: revision.Get})
			}, 700, 320)
			focusNativeCode(t, tt, "New text")
			a := buttonCenter(t, tt, "Revert change")
			b := buttonCenter(t, tt, "Keep change")
			pane, _ := tt.AccessByRole(ui.RoleTextField, "New text")
			if !pane.Bounds.Contains(a) || !pane.Bounds.Contains(b) {
				t.Fatal("native actions left the hunk")
			}
			switch mode {
			case "fresh":
				tt.ClickAt(a)
				if d.New.String() != "before" {
					t.Fatal("native revert failed")
				}
				return
			case "space":
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Revert change") {
					t.Fatal("cannot focus native action")
				}
				tt.KeyPress(0, ui.KeySpace)
				d.New.Reset("replacement")
				tt.KeyRelease(0, ui.KeySpace)
			case "replacement":
				tt.Press(a, 0)
				d.New = editor.NewBuffer("replacement")
				revision.Set(1)
				tt.Frame()
				tt.Release(a)
			default:
				button := 1
				if mode == "middle" {
					button = 2
				}
				tt.Press(a, 0)
				tt.PressButton(b, button, 1)
				tt.ReleaseButton(b, 0)
				tt.ReleaseButton(b, button)
			}
			want := "replacement"
			if mode == "secondary" || mode == "middle" {
				want = "after"
			}
			if d.New.String() != want || d.Old.String() != "before" {
				t.Fatalf("stale action changed the documents: %q, %q", d.Old.String(), d.New.String())
			}
		})
	}
}

func TestDiffBodyCompositionEndsOnReplacement(t *testing.T) {
	for _, tc := range []struct {
		pane string
		find bool
	}{{"Old text", false}, {"Old text", true}, {"New text", true}} {
		name := tc.pane
		if tc.find {
			name += " with find"
		}
		t.Run(name, func(t *testing.T) {
			rev := ui.NewSignal(uint64(0))
			d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new"), EditableOriginal: true, Editable: tc.pane == "New text"}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 210, Revision: rev.Get}) }, 720, 340)
			tt.SetLocale("en")
			focusNativeCode(t, tt, tc.pane)
			if tc.find {
				tt.Key(ui.Cmd, ui.KeyF)
				tt.Frame()
				focusNativeCode(t, tt, tc.pane)
			}
			side := &d.Old
			if tc.pane == "New text" {
				side = &d.New
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Compose("候", 1)
			tt.Frame()
			if (*side).String() != "候" || d.BarOpen() != tc.find {
				t.Fatalf("preedit %q, panel open %v", (*side).String(), d.BarOpen())
			}
			*side = editor.NewBuffer("replacement")
			rev.Set(1)
			tt.Frame()
			tt.Type("late")
			if got := (*side).String(); got != "replacement" {
				t.Fatalf("commit crossed documents: %q", got)
			}
		})
	}
}

func TestPendingHunkRelease(t *testing.T) {
	for _, label := range []string{"Revert", "Revert change"} {
		t.Run(label, func(t *testing.T) {
			tail := strings.Repeat("unchanged\n", 130000)
			d := editor.DiffState{
				Old:         editor.NewBuffer("old0\ns1\ns2\ns3\ns4\nold5\n" + tail),
				New:         editor.NewBuffer("new0\ns1\ns2\ns3\ns4\nnew5\n" + tail),
				HunkActions: true, ExpandUnchanged: true,
			}
			if label == "Revert change" {
				d.RenderHunkActions = editor.DefaultHunkActions
			}
			tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 200}) }, 760, 340)
			tt.SetLocale("en")
			settled := func() bool { return !d.Comparing() }
			testkit.WaitUntil(t, nil, 10*time.Second, settled)
			tt.Frame()
			focusNativeCode(t, tt, "New text")
			tt.Frame()
			if len(d.Hunks()) != 2 {
				t.Fatal("missing initial hunks")
			}
			pt := buttonCenter(t, tt, label)
			tt.Press(pt, 0)
			d.Old.Edit(editor.Edit{End: 4, Text: "new0"})
			if !d.Comparing() {
				t.Fatal("expected a background comparison")
			}
			// Let the remaining change take index zero without repainting the bar.
			testkit.WaitUntil(t, nil, 10*time.Second, settled)
			tt.Release(pt)
			if hunks := d.Hunks(); len(hunks) != 1 || hunks[0].NewStart != 5 || d.New.Snapshot().Line(5) != "new5" {
				t.Fatalf("release changed the remaining hunk: %v", hunks)
			}
		})
	}
}

func TestHunkDraftSurvivesWrap(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), HunkActions: true}
	var draft *ui.Signal[string]
	renders := 0
	d.RenderHunkActions = func(bar ui.Element, _ *editor.DiffHunkActions) {
		renders++
		draft = ui.NewSignal("")
		bar.Children(func() { ui.TextInput(draft).Label("Note") })
	}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Controls: true, Height: 180}) }, 800, 340)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Frame()
	if draft == nil {
		t.Fatal("missing note")
	}
	draft.Set("review")
	if err := tt.Click("Soft wrap"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if note, ok := tt.AccessNamed("Note"); !ok || note.Value != "review" || renders != 1 || !d.Wrap {
		t.Fatalf("wrap=%v, note present=%v, text=%q, renders=%d", d.Wrap, ok, note.Value, renders)
	}
}

func TestDiffUnmountReleasesSelectedComparison(t *testing.T) {
	var state weak.Pointer[editor.DiffState]
	var old, next weak.Pointer[editor.Buffer]
	t.Run("mount", func(t *testing.T) {
		d := &editor.DiffState{Old: editor.NewBuffer("before"), New: editor.NewBuffer("after"), LineSelection: true}
		tester(t, func() { diffviewer.DiffViewer(d, diffviewer.Options{Height: 180}) }, 650, 350)
		d.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}, true)
		state, old, next = weak.Make(d), weak.Make(d.Old), weak.Make(d.New)
	})
	runtime.GC()
	runtime.GC()
	if state.Value() != nil || old.Value() != nil || next.Value() != nil {
		t.Fatal("unmounted selection retained comparison or buffers")
	}
}
