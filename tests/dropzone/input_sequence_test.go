package dropzone_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHeldDeleteStopsAtOneRow(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyDelete, ui.KeyBackspace, ui.KeyEnter} {
		h := newZoneHost(t, "root", dropzone.Item{ID: "first", Name: "first.txt"}, dropzone.Item{ID: "next", Name: "next.txt"})
		h.focusFirstRow(t)
		h.KeyPress(0, key)
		if !h.Focused("Remove next.txt") {
			t.Fatal("no focus after deletion")
		}
		if key == ui.KeyBackspace {
			h.state.Replace([]dropzone.Item{{ID: "next", Name: "new.txt"}})
			h.Frame()
		}
		h.KeyRepeat(0, key)
		h.KeyRelease(0, key)
		if h.state.Len() != 1 {
			t.Errorf("repeat %v removed another row", key)
		}
	}
}

func TestPressCanceledAcrossUnavailableInterval(t *testing.T) {
	for _, cause := range []string{"scroll", "window", "route"} {
		for _, label := range []string{"Attachments", "Remove first.txt"} {
			t.Run(cause+"/"+label, func(t *testing.T) {
				h := newZoneHost(t, cause, dropzone.Item{ID: "first", Name: "first.txt"})
				pt := h.MustAccessByRole(ui.RoleButton, label).Bounds.Center()
				h.Press(pt, 0)
				h.suspend(true)
				h.suspend(false)
				h.Release(pt)
				h.Frame()
				if h.picks != 0 || h.state.Len() != 1 {
					t.Error("released a canceled pointer press")
					return
				}
				if label == "Attachments" {
					if err := h.Focus("Outside"); err != nil {
						t.Fatal(err)
					}
					h.Key(0, ui.KeyTab)
				} else if err := h.Focus(label); err != nil {
					t.Fatal(err)
				}
				if !h.Focused(label) {
					t.Fatal("button did not take focus")
				}
				h.KeyPress(0, ui.KeySpace)
				h.suspend(true)
				h.suspend(false)
				h.KeyRelease(0, ui.KeySpace)
				if h.picks != 0 || h.state.Len() != 1 {
					t.Error("released a canceled space press")
				}
			})
		}
	}
}

func TestRemoveHonorsCurrentFocus(t *testing.T) {
	for _, mode := range []string{"other row", "callback", "deferred", "neighbor"} {
		t.Run(mode, func(t *testing.T) {
			st := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a"}, {ID: "b", Name: "b"}, {ID: "c", Name: "c"}})
			defer st.Close()
			var outside ui.Element
			tt := testkit.New(t, func() {
				outside = ui.Button("Outside")
				dropzone.View(st, dropzone.Options{OnRemove: func(dropzone.Item) {
					if mode == "callback" {
						outside.Focus()
					}
				}})
			})
			tt.SetLocale("en")
			tt.Frame()
			if err := tt.Focus("Remove a"); err != nil {
				t.Fatal(err)
			}
			want := "Outside"
			switch mode {
			case "other row":
				st.Remove("c")
				want = "Remove a"
			case "callback":
				tt.Key(0, ui.KeyDelete)
			case "deferred":
				st.Remove("a")
				ui.Flush()
				outside.Focus()
			case "neighbor":
				st.Remove("a")
				want = "Remove b"
			}
			tt.SettleFrames(3)
			if !tt.Focused(want) {
				t.Fatalf("expected focus on %s", want)
			}
		})
	}
}

func TestHoverPasteKeepsKeyOwnership(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	host := 0
	tt := testkit.New(t, func() {
		ui.Shortcut(ui.Cmd, ui.KeyV, func() { host++ })
		dropzone.View(st, dropzone.Options{Label: prop.Str("Paste")})
	})
	tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Paste").Bounds.Center())
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.URIList, []byte("https://example.org/")), transfer.Bytes(transfer.Text, []byte("text")))))
	tt.Key(ui.Cmd, ui.KeyV)
	if host != 1 {
		t.Error("web URL swallowed")
	}
	host = 0
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, solidPNG(t, 24, previewColor)))))
	tt.KeyPress(ui.Cmd, ui.KeyV)
	tt.KeyRepeat(ui.Cmd, ui.KeyV)
	tt.KeyRelease(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	if host != 0 || st.Len() != 1 {
		t.Errorf("host pastes %d attachments %d", host, st.Len())
	}
}

func TestSelectionChangeDropsPendingAnnouncement(t *testing.T) {
	for _, mounted := range []bool{false, true} {
		st := dropzone.NewState()
		defer st.Close()
		change := func() { st.AddCandidates([]dropzone.Candidate{{Name: "gone"}}); st.Clear() }
		if !mounted {
			change()
		}
		tt := testkit.New(t, func() { dropzone.View(st, dropzone.Options{}) })
		if mounted {
			change()
		}
		tt.SettleFrames(3)
		if got := tt.Announcements(); len(got) != 0 {
			t.Errorf("mounted %t stale announcement %v", mounted, got)
		}
	}
}

func TestCompactHoverStaysIdle(t *testing.T) {
	st := dropzone.NewStateWithItems([]dropzone.Item{{Name: "doc"}})
	defer st.Close()
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{Label: prop.Str("Choose"), CompactAt: 1, OnPickFiles: func(dropzone.PickerRequest) {}})
	})
	tt.SettleMotion(time.Second)
	tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Choose").Bounds.Center())
	tt.Frame()
	if tt.Animating() {
		t.Error("collapsed illustration animated")
	}
}

func TestCompleteAfterProgressSettles(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var a dropzone.UploadAttempt
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{OnUpload: func(_ dropzone.Item, b dropzone.UploadAttempt) func() { a = b; return nil }})
	})
	tt.SetLocale("en")
	st.AddCandidates([]dropzone.Candidate{{Name: "doc"}})
	tt.Frame()
	a.SetProgress(100)
	tt.Frame()
	tt.Advance(time.Second)
	if bar := tt.MustAccessByRole(ui.RoleProgress, "Uploading doc"); bar.Now != 100 {
		t.Fatal(bar.Now)
	}
	a.Complete()
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Uploading doc"); ok || !tt.HasText("Uploaded") {
		t.Error("did not switch to success")
	}
}

func TestRetryFocusSurvivesResize(t *testing.T) {
	st := dropzone.NewStateWithItems([]dropzone.Item{{Name: "doc", Status: dropzone.StatusFailed, Retryable: true}})
	defer st.Close()
	calls := 0
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { calls++; return nil }})
	}, testkit.WithSize(640, 500))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Focus("Retry doc"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(350, 500)
	tt.SettleFrames(3)
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Error("lost Retry across breakpoint")
	}
}

func TestExternalStateOwnsCallbacksAfterUnmount(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	mounted := ui.NewSignal(true)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			dropzone.View(st, dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { calls++; return nil }})
		})
	})
	st.EnqueuePNGBytes(nil, "", solidPNG(t, 24, previewColor), dropzone.BatchOptions{})
	mounted.Set(false)
	tt.Frame()
	st.FlushAsync()
	if calls != 1 {
		t.Errorf("upload calls after view unmounted: %d", calls)
	}
}

func TestExpandedNoteFitsCaption(t *testing.T) {
	appearance := theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 16}}
	for _, noteText := range []string{"English note pyg", "文件 pyg"} {
		t.Run(noteText, func(t *testing.T) {
			var caption float32
			tt := testkit.New(t, func() {
				caption = ui.Untrack(theme.TokensOf().Get).Typography.Caption
				dropzone.View(nil, dropzone.Options{
					Label:       prop.Str("Choose"),
					Description: prop.Str("Drop files"),
					Note:        prop.Str(noteText),
				})
			}, testkit.WithAppearanceOptions(appearance))
			desc := tt.MustFind("Drop files")
			note := tt.MustFind(noteText)
			btn := tt.MustAccessByRole(ui.RoleButton, "Choose").Bounds
			minSlot := 6 + max(float32(16), float32(math.Ceil(float64(caption*1.35))))
			t.Logf("caption=%g minSlot=%g desc %+v note %+v button %+v", caption, minSlot, desc, note, btn)
			if note.Y+note.H > btn.Y+btn.H-34 {
				t.Fatalf("caption exceeds prompt: note bottom %.3f > content bottom %.3f", note.Y+note.H, btn.Y+btn.H-34)
			}
			slotHeight := (btn.Y + btn.H - 34) - (desc.Y + desc.H)
			if slotHeight+0.01 < minSlot {
				t.Fatalf("note slot height %.3f shrank below minimum floor %.3f", slotHeight, minSlot)
			}
		})
	}
}

func TestPasteRepeatStaysWithOriginalTarget(t *testing.T) {
	for _, focused := range []bool{false, true} {
		st := dropzone.NewState()
		defer st.Close()
		host := 0
		tt := testkit.New(t, func() {
			ui.Shortcut(ui.Cmd, ui.KeyV, func() { host++ })
			ui.Button("Elsewhere")
			dropzone.View(st, dropzone.Options{Label: prop.Str("Paste here")})
		})
		pt := tt.MustAccessByRole(ui.RoleButton, "Paste here").Bounds.Center()
		tt.MoveTo(pt)
		if focused {
			tt.ClickAt(pt)
		}
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, solidPNG(t, 24, previewColor)))))
		tt.KeyPress(ui.Cmd, ui.KeyV)
		tt.MoveTo(tt.MustAccessByRole(ui.RoleButton, "Elsewhere").Bounds.Center())
		tt.KeyRepeat(ui.Cmd, ui.KeyV)
		tt.KeyRelease(ui.Cmd, ui.KeyV)
		st.FlushAsync()
		if host != 0 || st.Len() != 1 {
			t.Errorf("focused %t host pastes %d attachments %d", focused, host, st.Len())
		}
	}
}

func TestRemoveRespectsNewRetryFocus(t *testing.T) {
	st := dropzone.NewStateWithItems([]dropzone.Item{{ID: "a", Name: "a"}, {ID: "b", Name: "b", Status: dropzone.StatusFailed, Retryable: true}})
	defer st.Close()
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { return nil }})
	})
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Focus("Remove a"); err != nil {
		t.Fatal(err)
	}
	st.Remove("a")
	if err := tt.Focus("Retry b"); err != nil {
		t.Fatal(err)
	}
	tt.SettleFrames(3)
	if !tt.Focused("Retry b") {
		t.Fatal("neighbor focus replaced the user's retry focus")
	}
}

func TestIdleTargetsIgnoreUnrelatedKeys(t *testing.T) {
	tt := testkit.New(t, func() {
		for range 8 {
			dropzone.View(nil, dropzone.Options{})
		}
	})
	tt.SettleFrames(3)
	tt.Key(0, ui.KeyA)
	before := tt.Stats().Bindings
	tt.Key(0, ui.KeyB)
	n := tt.Stats().Bindings - before
	t.Logf("unrelated key ran %d bindings", n)
	if n >= 8 {
		t.Fatalf("unrelated key ran %d bindings", n)
	}
}

func TestClosedTracksDisposal(t *testing.T) {
	var st *dropzone.State
	if st.Closed() {
		t.Fatal("nil state reports closed")
	}
	st = dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	defer st.Close()
	var observed []bool
	h := testkit.New(t, func() { ui.Effect(func() { observed = append(observed, st.Closed()) }) })
	h.Frame()
	if len(observed) == 0 || observed[0] {
		t.Fatal("initial state closed")
	}
	st.Clear()
	h.Frame()
	if st.Closed() {
		t.Fatal("clear disposed state")
	}
	st.Close()
	h.Frame()
	if !st.Closed() || !observed[len(observed)-1] {
		t.Fatalf("close not published: %v", observed)
	}
}

func TestDoubleClickDoesNotRemoveNextFile(t *testing.T) {
	h := newZoneHost(t, "root", dropzone.Item{ID: "first", Name: "first.txt"}, dropzone.Item{ID: "next", Name: "next.txt"})
	p := h.MustAccessByRole(ui.RoleButton, "Remove first.txt").Bounds.Center()
	h.ClickAt(p)
	h.ClickCount(p, 2)
	if h.state.Len() != 1 {
		t.Fatal("double click removed the replacement row")
	}
	h.MustAccessByRole(ui.RoleButton, "Remove next.txt")
	h.ClickAt(p)
	if h.state.Len() != 0 {
		t.Fatal("fresh click did not remove the next file")
	}
}
