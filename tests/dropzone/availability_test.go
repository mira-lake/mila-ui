package dropzone_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type zoneHost struct {
	*testkit.Harness
	state     *dropzone.State
	scroll    *ui.ScrollState
	cause     string
	suspended *ui.Signal[bool]
	inView    ui.Reader[bool]
	picks     int
}

func newZoneHost(t *testing.T, cause string, items ...dropzone.Item) *zoneHost {
	t.Helper()
	h := &zoneHost{
		state:     dropzone.NewStateWithItems(items),
		scroll:    ui.NewScrollState(),
		cause:     cause,
		suspended: ui.NewSignal(false),
	}
	t.Cleanup(h.state.Close)
	h.Harness = testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Button("Outside")
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).TrackScroll(h.scroll).Children(func() {
				parent := ui.Column().Style(s.Width(s.Fill)).
					Disabled(func() bool { return h.suspended.Get() && cause == "ancestor" }).
					DimDisabled(false).
					Hidden(func() bool { return h.suspended.Get() && cause == "route" }).
					Children(func() {
						group := dropzone.View(h.state, dropzone.Options{
							Label:       prop.Str("Attachments"),
							OnPickFiles: func(dropzone.PickerRequest) { h.picks++ },
						})
						if cause == "root" {
							group.Disabled(h.suspended)
						}
						h.inView = group.InView(ui.InViewOptions{})
					})
				if cause == "late ancestor" {
					parent.Disabled(h.suspended)
				}
				ui.Box().Style(s.Height(900))
			})
		})
	}, testkit.WithSize(480, 460), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	if !h.inView.Peek() || h.scroll.MaxY() < 400 {
		t.Fatalf("expected a visible target in a scrollable viewport (inView=%v maxY=%.1f)", h.inView.Peek(), h.scroll.MaxY())
	}
	return h
}

// suspend transitions the target's availability and settles the frame so the
// retained tree reflects the suspended state before subsequent inputs arrive.
func (h *zoneHost) suspend(on bool) {
	h.suspended.Set(on)
	switch h.cause {
	case "scroll":
		if on {
			h.scroll.ScrollTo(0, h.scroll.MaxY())
		} else {
			h.scroll.ScrollTo(0, 0)
		}
		h.Frame()
	case "window":
		h.SetWindowHidden(on)
	default:
		h.Frame()
	}
}

// suspendBeforeFrame mutates the suspension control without running Frame yet,
// verifying same-frame cancellation of already-queued feedback/focus requests.
func (h *zoneHost) suspendBeforeFrame(on bool) {
	h.suspended.Set(on)
	switch h.cause {
	case "scroll":
		if on {
			h.scroll.ScrollTo(0, h.scroll.MaxY())
		} else {
			h.scroll.ScrollTo(0, 0)
		}
	case "window":
		h.SetWindowHidden(on)
	}
}

func (h *zoneHost) checkSuspended(t *testing.T) {
	t.Helper()
	info, found := h.AccessByRole(ui.RoleButton, "Attachments")
	switch h.cause {
	case "scroll":
		if h.inView.Peek() || !found || info.Disabled {
			t.Fatalf("scrolled target: in view %t, present %t, disabled %t", h.inView.Peek(), found, info.Disabled)
		}
	case "route":
		if h.inView.Peek() || found {
			t.Fatal("hidden route still shows the target")
		}
	case "ancestor", "late ancestor", "root":
		if !found || !info.Disabled {
			t.Fatal("visible target lost its disabled state")
		}
	}
}

func TestUnavailableTargetRejectsPasteAndDrop(t *testing.T) {
	dir := t.TempDir()
	pasted := writeTempFile(t, dir, "pasted.txt", []byte("paste"))
	dropped := writeTempFile(t, dir, "dropped.txt", []byte("drop"))
	clip, err := transfer.FileData(pasted)
	if err != nil {
		t.Fatal(err)
	}
	for _, cause := range []string{"root", "ancestor", "late ancestor", "route", "scroll", "window"} {
		t.Run(cause, func(t *testing.T) {
			h := newZoneHost(t, cause)
			btn, ok := h.AccessByRole(ui.RoleButton, "Attachments")
			if !ok {
				t.Fatal("missing prompt")
			}
			pt := ui.Point{X: btn.Bounds.X + 12, Y: btn.Bounds.Y + 12}
			h.MoveTo(pt)
			h.Frame()
			h.SetClipboardData(clip)
			h.suspend(true)
			h.Key(ui.Cmd, ui.KeyV)
			h.Frame()
			h.checkSuspended(t)
			if h.DropFiles(pt, dropped) {
				t.Error("unavailable target registered for file drops")
			}
			if h.state.FlushAsync() || h.state.Len() != 0 || len(h.Announcements()) != 0 {
				t.Fatalf("unavailable target accepted input: %v", h.state.Summaries())
			}

			h.MoveTo(ui.Point{X: 479, Y: 459})
			h.suspend(false)
			h.Frame()
			h.Key(ui.Cmd, ui.KeyV)
			if h.state.FlushAsync() || h.state.Len() != 0 {
				t.Fatal("previous hover accepted paste after resuming")
			}
			h.MoveTo(pt)
			h.Key(ui.Cmd, ui.KeyV)
			h.state.FlushAsync()
			h.Frame()
			if !h.DropFiles(pt, dropped) {
				t.Fatal("visible target refused file drop")
			}
			h.state.FlushAsync()
			h.Frame()
			items := h.state.Summaries()
			if len(items) != 2 || items[0].Path != pasted || items[1].Path != dropped {
				t.Fatalf("visible target selection = %v", items)
			}
		})
	}
}

func TestUnavailablePromptRejectsKeyboardActivation(t *testing.T) {
	for _, cause := range []string{"ancestor", "late ancestor", "route", "scroll", "window"} {
		t.Run(cause, func(t *testing.T) {
			h := newZoneHost(t, cause)
			if err := h.Click("Attachments"); err != nil {
				t.Fatal(err)
			}
			if h.picks != 1 || !h.Focused("Attachments") {
				t.Fatal("visible prompt did not take focus and open the picker")
			}
			h.suspend(true)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			h.checkSuspended(t)
			h.suspend(false)
			h.Frame()
			if h.picks != 1 {
				t.Fatal("unavailable prompt activated the picker")
			}
		})
	}
}

func TestDisabledSurfaceFollowsAncestor(t *testing.T) {
	colors := func(cause string) (active, disabled color.RGBA) {
		h := newZoneHost(t, cause)
		btn, ok := h.AccessByRole(ui.RoleButton, "Attachments")
		if !ok {
			t.Fatal("missing prompt")
		}
		x, y := int(btn.Bounds.X+8), int(btn.Bounds.Y+btn.Bounds.H/2)
		active = h.Image().RGBAAt(x, y)
		h.suspendBeforeFrame(true)
		h.Frame()
		disabled = h.Image().RGBAAt(x, y)
		return active, disabled
	}
	active, disabled := colors("root")
	if active == disabled {
		t.Fatal("explicitly disabling the prompt did not change its surface")
	}
	for _, cause := range []string{"ancestor", "late ancestor"} {
		if a, d := colors(cause); a != active || d != disabled {
			t.Errorf("%s surfaces = %v, %v; want %v, %v", cause, a, d, active, disabled)
		}
	}
}

func TestDropzonePickerHoverAndFileDrag(t *testing.T) {
	for _, picker := range []bool{false, true} {
		o := dropzone.Options{Label: prop.Str("Attachments"), DropLabel: prop.Str("Release files"), PickerUnavailableMessage: prop.Str("No picker")}
		if picker {
			o.OnPickFiles = func(dropzone.PickerRequest) {}
		}
		h := testkit.New(t, func() { dropzone.View(nil, o) }, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		btn := h.MustAccessByRole(ui.RoleButton, "Attachments").Bounds
		pt := ui.Point{X: btn.X + 12, Y: btn.Center().Y}
		surface := func() color.RGBA { return h.Image().RGBAAt(int(pt.X), int(pt.Y)) }
		h.MoveTo(ui.Point{X: pt.X, Y: btn.Y + btn.H + 8})
		idle := surface()
		h.MoveTo(pt)
		hover := surface()
		if (idle != hover) != picker || (h.Cursor() == s.CursorPointer) != picker {
			t.Fatalf("picker=%t: idle %v, hover %v, cursor %v", picker, idle, hover, h.Cursor())
		}
		if !h.DragFiles(pt) || !h.HasText("Release files") || surface() == hover {
			t.Fatalf("picker=%t: missing distinct drag feedback", picker)
		}
		h.DragFilesOut()
		if !picker {
			h.ClickAt(pt)
			if !h.HasText("No picker") {
				t.Fatal("missing picker availability message")
			}
		}
	}
}

func TestAnnouncementOnMountRequiresVisibleTarget(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		st := dropzone.NewState()
		t.Cleanup(st.Close)
		st.AddCandidates([]dropzone.Candidate{{Name: "ready.txt"}})
		hide := ui.NewSignal(hidden)
		tt := testkit.New(t, func() {
			ui.Column().Hidden(hide).Children(func() {
				dropzone.View(st, dropzone.Options{})
			})
		}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true))
		announcements := tt.Announcements()
		if (!hidden && len(announcements) != 1) || (hidden && len(announcements) != 0) {
			t.Errorf("mounted hidden = %t, announcements = %v", hidden, announcements)
		}
		hide.Set(false)
		tt.Frame()
		if got := tt.Announcements(); len(got) != 0 {
			t.Errorf("mounted hidden = %t, replayed announcements = %v", hidden, got)
		}
	}
}

func TestOldErrorDoesNotBecomeAnAlertOnReturn(t *testing.T) {
	for _, cause := range []string{"ancestor", "late ancestor", "route", "scroll", "window"} {
		t.Run(cause, func(t *testing.T) {
			h := newZoneHost(t, cause)
			h.state.SetError("File rejected")
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleAlert, ""); !ok {
				t.Fatal("visible refusal did not expose an alert")
			}
			h.suspend(true)
			h.state.SetError("Try again")
			h.Frame()
			h.suspend(false)
			if _, ok := h.AccessByRole(ui.RoleAlert, ""); ok || !h.HasText("Try again") {
				t.Fatal("returning to the refusal did not preserve it as ordinary text")
			}
			h.state.SetError("Try again")
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleAlert, ""); !ok {
				t.Fatal("a new refusal with identical text lost its alert")
			}
		})
	}
}

func (h *zoneHost) focusFirstRow(t *testing.T) {
	t.Helper()
	if err := h.Click("Attachments"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Remove first.txt") {
		t.Fatal("first row did not acquire keyboard focus")
	}
}

func TestUnavailableRowShortcutsAndFocusRestoration(t *testing.T) {
	for _, cause := range []string{"ancestor", "route", "scroll", "window"} {
		t.Run(cause, func(t *testing.T) {
			h := newZoneHost(t, cause, dropzone.Item{ID: "first", Name: "first.txt"}, dropzone.Item{ID: "second", Name: "second.txt"})
			h.focusFirstRow(t)
			h.suspend(true)
			h.Key(0, ui.KeyDown)
			if h.Focused("Remove second.txt") {
				t.Error("unavailable row moved focus on ArrowDown")
			}
			h.suspend(false)
			h.focusFirstRow(t)
			h.suspend(true)
			h.Key(0, ui.KeyDelete)
			h.Key(0, ui.KeyBackspace)
			if h.state.Len() != 2 {
				t.Fatal("an unavailable row accepted a removal shortcut")
			}
			h.suspend(false)
			h.focusFirstRow(t)
			h.Key(0, ui.KeyDown)
			if !h.Focused("Remove second.txt") {
				t.Fatal("visible row did not handle ArrowDown")
			}
			h.Key(0, ui.KeyUp)
			if !h.Focused("Remove first.txt") {
				t.Fatal("visible row did not handle ArrowUp")
			}

			// A host removal while focus is inside requests focus on the neighbor,
			// which must be suppressed when the host suspends before the next frame.
			h.state.Remove("first")
			h.suspendBeforeFrame(true)
			h.Frame()
			h.checkSuspended(t)
			anns := h.Announcements()
			if h.Focused("Remove second.txt") || len(anns) != 0 {
				t.Errorf("unavailable removal restored focus (%v) or announced %v", h.Focused("Remove second.txt"), anns)
			}
			if err := h.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			h.suspend(false)
			anns2 := h.Announcements()
			if !h.Focused("Outside") || len(anns2) != 0 {
				t.Errorf("resuming replayed focus (Outside=%v) or announcements %v", h.Focused("Outside"), anns2)
			}
			if err := h.Click("Remove second.txt"); err != nil {
				t.Fatal(err)
			}
			if h.state.Len() != 0 || !h.Focused("Attachments") || len(h.Announcements()) != 1 {
				t.Fatal("visible removal lost its focus or announcement")
			}
		})
	}
}

func TestRowActionHeldPressRejectsReplacedSameID(t *testing.T) {
	h := newZoneHost(t, "root", dropzone.Item{
		ID:        "same",
		Name:      "old.txt",
		Size:      10,
		Status:    dropzone.StatusFailed,
		Retryable: true,
	})
	removeBtn := h.MustAccessByRole(ui.RoleButton, "Remove old.txt")
	pt := removeBtn.Bounds.Center()
	h.Press(pt, 0)
	h.state.Replace([]dropzone.Item{{
		ID:     "same",
		Name:   "new.txt",
		Size:   20,
		Status: dropzone.StatusNone,
	}})
	h.Frame()
	h.Release(pt)
	h.Frame()
	if h.state.Len() != 1 {
		t.Fatalf("held Remove button deleted replacement item reusing the same ID: len=%d", h.state.Len())
	}
}
