package dropzone_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

type zoneHost struct {
	*ui.Tester
	state     *dropzone.State
	scroll    ui.ScrollState
	cause     string
	suspended bool
	inView    bool
	picks     int
}

func newZoneHost(t *testing.T, cause string, items ...dropzone.Item) *zoneHost {
	t.Helper()
	h := &zoneHost{state: dropzone.NewStateWithItems(items), cause: cause}
	t.Cleanup(h.state.Close)
	h.Tester = ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Outside")
		ui.Scroll(c).Fill().TrackScroll(&h.scroll).Children(func() {
			parent := ui.Column(c).FillWidth().Disabled(h.suspended && cause == "ancestor").DimDisabled(false).
				Hidden(h.suspended && cause == "route").Children(func() {
				group := dropzone.View(c, h.state, dropzone.Options{
					Label: "Attachments", Disabled: h.suspended && cause == "option",
					ReduceMotion: true,
					OnPickFiles:  func(dropzone.PickerRequest) { h.picks++ },
				})
				h.inView = group.InView()
			})
			if cause == "late ancestor" {
				parent.Disabled(h.suspended)
			}
			ui.Box(c).Height(900)
		})
	}, 480, 460)
	h.SetLocale("en")
	if !h.inView || h.scroll.MaxY < 460 {
		t.Fatal("expected a visible target in a scrollable viewport")
	}
	return h
}

// suspend changes the host before the next input builds the route.
func (h *zoneHost) suspend(on bool) {
	h.suspended = on
	switch h.cause {
	case "scroll":
		h.scroll.Y = 0
		if on {
			h.scroll.Y = h.scroll.MaxY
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
		if h.inView || !found || info.Disabled {
			t.Fatalf("scrolled target: in view %t, present %t, disabled %t", h.inView, found, info.Disabled)
		}
	case "route":
		if h.inView || found {
			t.Fatal("hidden route still shows the target")
		}
	case "ancestor", "late ancestor", "option":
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
	for _, cause := range []string{"option", "ancestor", "late ancestor", "route", "scroll", "window"} {
		t.Run(cause, func(t *testing.T) {
			h := newZoneHost(t, cause)
			btn, ok := h.AccessByRole(ui.RoleButton, "Attachments")
			if !ok {
				t.Fatal("missing prompt")
			}
			x, y := btn.Bounds.X+12, btn.Bounds.Y+12
			h.Move(x, y)
			h.Frame()
			h.SetClipboardData(clip)
			h.suspend(true)
			h.Key(ui.Cmd, ui.KeyV)
			h.Frame()
			h.checkSuspended(t)
			if h.DropFiles(x, y, dropped) {
				t.Error("unavailable target registered for file drops")
			}
			if h.state.FlushAsync() || h.state.Len() != 0 || len(h.Announcements()) != 0 {
				t.Fatalf("unavailable target accepted input: %v", h.state.Summaries())
			}

			h.Move(479, 459)
			h.suspend(false)
			h.Frame()
			h.Key(ui.Cmd, ui.KeyV)
			if h.state.FlushAsync() || h.state.Len() != 0 {
				t.Fatal("previous hover accepted paste after resuming")
			}
			h.Move(x, y)
			h.Key(ui.Cmd, ui.KeyV)
			h.state.FlushAsync()
			h.Frame()
			if !h.DropFiles(x, y, dropped) {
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
		h.suspend(true)
		h.Frame()
		disabled = h.Image().RGBAAt(x, y)
		return active, disabled
	}
	active, disabled := colors("option")
	if active == disabled {
		t.Fatal("explicitly disabling the prompt did not change its surface")
	}
	for _, cause := range []string{"ancestor", "late ancestor"} {
		if a, d := colors(cause); a != active || d != disabled {
			t.Errorf("%s surfaces = %v, %v; want %v, %v", cause, a, d, active, disabled)
		}
	}
}

func TestAnnouncementOnMountRequiresVisibleTarget(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		s := dropzone.NewState()
		t.Cleanup(s.Close)
		s.AddCandidates([]dropzone.Candidate{{Name: "ready.txt"}})
		hide := hidden
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Hidden(hide).Children(func() {
				dropzone.View(c, s, dropzone.Options{ReduceMotion: true})
			})
		}, 500, 400)
		announcements := tt.Announcements()
		if (!hidden && len(announcements) != 1) || (hidden && len(announcements) != 0) {
			t.Errorf("mounted hidden = %t, announcements = %v", hidden, announcements)
		}
		hide = false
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
			h.Frame()
			h.state.SetError("Try again")
			h.Frame()
			h.suspend(false)
			h.Frame()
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
			h.Frame()
			h.focusFirstRow(t)
			h.suspend(true)
			h.Key(0, ui.KeyDelete)
			h.Key(0, ui.KeyBackspace)
			if h.state.Len() != 2 {
				t.Fatal("an unavailable row accepted a removal shortcut")
			}
			h.suspend(false)
			h.Frame()
			h.focusFirstRow(t)
			h.Key(0, ui.KeyDown)
			if !h.Focused("Remove second.txt") {
				t.Fatal("visible row did not handle ArrowDown")
			}
			h.Key(0, ui.KeyUp)
			if !h.Focused("Remove first.txt") {
				t.Fatal("visible row did not handle ArrowUp")
			}

			// A host removal while focus is inside requests focus on the neighbor.
			h.state.Remove("first")
			h.suspend(true)
			h.Frame()
			h.checkSuspended(t)
			if h.Focused("Remove second.txt") || len(h.Announcements()) != 0 {
				t.Error("unavailable removal restored focus or announced the change")
			}
			if err := h.Click("Outside"); err != nil {
				t.Fatal(err)
			}
			h.suspend(false)
			h.Frame()
			if !h.Focused("Outside") || len(h.Announcements()) != 0 {
				t.Error("resuming replayed a focus request or announcement")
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
