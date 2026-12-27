package gallery

import (
	"image"
	"image/color"
	"image/draw"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/floatingpanel"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestStateCloseDisposesDocumentsAndRetainedStates(t *testing.T) {
	s := New()
	s.ComponentsOnly = true

	// Populate detail documents, catalog search expansion, module documents,
	// command palette items, and deferred code entries.
	s.RestoreBrowserLocation("#components?q=Badge")
	tt := newGalleryTester(t, s.View, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	if len(s.Browser.SearchExpanded) == 0 {
		t.Fatal("expected Browser.SearchExpanded to be populated")
	}

	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	if len(s.Browser.Expanded) == 0 {
		t.Fatal("expected Browser.Expanded to be populated after rendering normal detail view")
	}
	if len(s.Browser.Documents) == 0 {
		t.Fatal("expected Browser.Documents to be populated after rendering detail view")
	}

	s.RestoreBrowserLocation("#components/module/badge")
	tt.Frame()
	if len(s.Browser.ModuleDocuments) == 0 {
		t.Fatal("expected Browser.ModuleDocuments to be populated after rendering module view")
	}

	s.openBrowserPalette()
	tt.Frame()
	if len(s.Browser.paletteItems) == 0 {
		t.Fatal("expected Browser.paletteItems to be populated when palette opens")
	}
	s.Browser.Palette.Open.Set(false)
	s.Browser.deferredCode = append(s.Browser.deferredCode, deferredCodeEntry{ID: "sample", Label: "Sample", Code: "x()"})

	s.RestoreBrowserLocation("#components/Keybindings-01")
	tt.Frame()
	if s.Keybindings.Form == nil {
		t.Fatal("expected Keybindings.Form to be initialized")
	}
	s.Keybindings.Form.Panel.AddRecorder.Start()
	if !s.Keybindings.Form.Panel.AddRecorder.Recording() {
		t.Fatal("expected keybindings recorder to enter recording state")
	}
	keybindingsForm := s.Keybindings.Form

	s.Shortcuts.owner(1, false, false).PrimaryState.Start()
	s.Shortcuts.owner(1, false, true).Rows[0].State.Start()
	if !s.Shortcuts.Forms[1].PrimaryState.Recording() || !s.Shortcuts.Modules[1].Rows[0].State.Recording() {
		t.Fatal("expected shortcut recorders to enter recording state")
	}

	var anchor floatingpanel.Anchor
	newGalleryTester(t, func() { anchor.Bind(ui.Text("Panel anchor")) }, 300, 100)
	s.FloatingPanels.Forms[0].RenameState.Open(&anchor)
	s.FloatingPanels.Modules[1].NoteState.Open(&anchor)
	s.FloatingPanels.Previews[2].FormState.Open(&anchor)
	if !s.FloatingPanels.Forms[0].RenameState.IsOpen() ||
		!s.FloatingPanels.Modules[1].NoteState.IsOpen() ||
		!s.FloatingPanels.Previews[2].FormState.IsOpen() {
		t.Fatal("expected floating panel states to be open before Close")
	}

	// Open a live HoverCard scope, a HelpTip HoverScope, and a SessionHoverCards scope
	// so all three are simultaneously open before State.Close().
	reduced := ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}}
	hoverTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderHoverCardInline(&s.HoverCards.Forms[0])
		})
	}, 800, 600, reduced)
	hoverTT.SetLocale("en")
	hoverTT.Frame()
	hoverChip, ok := hoverTT.AccessByRole(ui.RoleButton, "internal/http/router.go")
	if !ok {
		t.Fatal("missing HoverCard trigger chip")
	}
	hoverTT.MoveTo(hoverChip.Bounds.Center())
	hoverTT.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !s.HoverCards.Forms[0].Scope.IsOpen() {
		t.Fatal("expected HoverCards.Forms[0].Scope to be open before Close")
	}

	s.HelpTips.BasicForm.seed()
	s.HelpTips.BasicForm.TriggerKey.Set("hover")
	helpTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderHelpTipBasicShowcase(&s.HelpTips.BasicForm, false)
		})
	}, 800, 600, reduced)
	helpTT.SetLocale("en")
	helpTT.Frame()
	helpBtn, ok := helpTT.AccessByRole(ui.RoleButton, helpTipCopy("en", "QuotaHelpTitle"))
	if !ok {
		t.Fatal("missing HelpTip trigger button")
	}
	helpTT.MoveTo(helpBtn.Bounds.Center())
	helpTT.Advance(hovercard.DefaultOpenDelay + 20*time.Millisecond)
	if !s.HelpTips.BasicForm.HoverScope.IsOpen() {
		t.Fatal("expected HelpTips.BasicForm.HoverScope to be open before Close")
	}

	sessionTT := newGalleryTester(t, func() {
		theme.AdoptAppearance(s.Appearance)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			renderSessionHoverTriggers(&s.SessionHoverCards.Form, false)
		})
	}, 800, 600, reduced)
	sessionTT.SetLocale("en")
	sessionTT.Frame()
	sessRow, ok := sessionTT.AccessByRole(ui.RoleButton, navHoverCopy("en", "TriggerSession"))
	if !ok {
		t.Fatal("missing SessionHoverCards trigger")
	}
	sessionTT.MoveTo(sessRow.Bounds.Center())
	sessionTT.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	if !s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatal("expected SessionHoverCards.Form.Scope to be open before Close")
	}

	s.Query = "Badge"
	s.catalogProjectionFor("")
	if s.Browser.unscopedFilter == nil || s.Browser.catalogFilterLocale != "en" {
		t.Fatal("expected the unscoped query projection to be populated")
	}
	s.Close()
	// Second Close call must be an idempotent no-op.
	s.Close()

	if s.Browser.Documents != nil || s.Browser.ModuleDocuments != nil {
		t.Fatal("Close did not clear Browser.Documents and Browser.ModuleDocuments")
	}
	if s.Browser.unscopedFilter != nil || s.Browser.catalogFilterLocale != "" {
		t.Fatal("Close did not clear the unscoped query projection")
	}
	if s.Browser.Expanded != nil || s.Browser.SearchExpanded != nil || s.Browser.deferredCode != nil || s.Browser.paletteItems != nil {
		t.Fatal("Close did not clear Expanded, SearchExpanded, deferredCode, and paletteItems")
	}
	if s.Keybindings.Form != nil || s.Keybindings.Module != nil || s.Keybindings.Preview != nil {
		t.Fatal("Close did not release Keybindings owners")
	}
	if keybindingsForm.Panel.AddRecorder.Recording() {
		t.Fatal("Close did not close Keybindings AddRecorder")
	}
	if s.Shortcuts.Forms[1].PrimaryState.Recording() || s.Shortcuts.Modules[1].Rows[0].State.Recording() {
		t.Fatal("Close did not close Shortcuts recorder states")
	}
	if s.FloatingPanels.Forms[0].RenameState.IsOpen() ||
		s.FloatingPanels.Modules[1].NoteState.IsOpen() ||
		s.FloatingPanels.Previews[2].FormState.IsOpen() {
		t.Fatal("Close did not close FloatingPanels states")
	}
	if s.HoverCards.Forms[0].Scope.IsOpen() || s.HelpTips.BasicForm.HoverScope.IsOpen() || s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatal("Close did not close open hover scopes")
	}
}

const countedGalleryPreviewMagic = "gallery-counted-preview"

var (
	registerCountedGalleryPreview sync.Once
	galleryPreviewDecodes         atomic.Int64
	galleryPreviewColor           = color.RGBA{R: 31, G: 85, B: 203, A: 255}
)

func newCountedGalleryThumbnail(t *testing.T) *ui.Bitmap {
	t.Helper()
	registerCountedGalleryPreview.Do(func() {
		image.RegisterFormat("gallery-preview", countedGalleryPreviewMagic, func(io.Reader) (image.Image, error) {
			galleryPreviewDecodes.Add(1)
			img := image.NewRGBA(image.Rect(0, 0, 16, 16))
			draw.Draw(img, img.Bounds(), image.NewUniform(galleryPreviewColor), image.Point{}, draw.Src)
			return img, nil
		}, func(io.Reader) (image.Config, error) {
			return image.Config{ColorModel: color.RGBAModel, Width: 16, Height: 16}, nil
		})
	})
	bmp, err := ui.DecodeBitmap([]byte(countedGalleryPreviewMagic))
	if err != nil {
		t.Fatalf("DecodeBitmap: %v", err)
	}
	return bmp
}

func assertThumbnailRedrawDecodes(t *testing.T, bmp *ui.Bitmap, want int64) {
	t.Helper()
	before := galleryPreviewDecodes.Load()
	tt := newGalleryTester(t, func() {
		ui.Image(bmp).Fit(ui.Cover).Style(style.Size(16, 16))
	}, 16, 16)
	_ = tt.Image()
	if got := galleryPreviewDecodes.Load() - before; got != want {
		t.Fatalf("redrawing thumbnail decoded %d times, want %d", got, want)
	}
}

func TestReleaseSelectionDeduplicatesSharedBitmaps(t *testing.T) {
	shared := newCountedGalleryThumbnail(t)
	other := newCountedGalleryThumbnail(t)
	assertThumbnailRedrawDecodes(t, shared, 0)
	assertThumbnailRedrawDecodes(t, other, 0)

	counts := map[*ui.Bitmap]int{}
	sel := HostFileSelection{
		Candidates: []dropzone.Candidate{
			{Name: "nil.txt"},
			{Name: "a.png", Thumbnail: shared},
			{Name: "b.png", Thumbnail: shared},
			{Name: "c.png", Thumbnail: other},
			{Name: "d.png", Thumbnail: shared},
			{Name: "e.png", Thumbnail: other},
		},
	}
	releaseSelectionWith(sel, nil, func(bmp *ui.Bitmap) {
		counts[bmp]++
		bmp.ReleasePixels()
	})
	if counts[shared] != 1 || counts[other] != 1 || len(counts) != 2 {
		t.Fatalf("unexpected release counts: shared=%d other=%d total=%d", counts[shared], counts[other], len(counts))
	}
	assertThumbnailRedrawDecodes(t, shared, 1)
	assertThumbnailRedrawDecodes(t, other, 1)
}

func TestReleaseSelectionWithPreservesAcceptedAndDeduplicatesRejected(t *testing.T) {
	acceptedOnly := newCountedGalleryThumbnail(t)
	shared := newCountedGalleryThumbnail(t)
	rejected := newCountedGalleryThumbnail(t)
	t.Cleanup(func() {
		acceptedOnly.ReleasePixels()
		shared.ReleasePixels()
	})
	assertThumbnailRedrawDecodes(t, acceptedOnly, 0)
	assertThumbnailRedrawDecodes(t, shared, 0)
	assertThumbnailRedrawDecodes(t, rejected, 0)

	counts := map[*ui.Bitmap]int{}
	sel := HostFileSelection{
		Candidates: []dropzone.Candidate{
			{Name: "kept-1.png", Thumbnail: acceptedOnly},
			{Name: "kept-2.png", Thumbnail: shared},
			{Name: "rejected-shared.bin", Thumbnail: shared},
			{Name: "rejected-a.bin", Thumbnail: rejected},
			{Name: "rejected-b.bin", Thumbnail: rejected},
		},
	}
	accepted := []dropzone.Item{
		{Name: "kept-1.png", Thumbnail: acceptedOnly},
		{Name: "kept-2.png", Thumbnail: shared},
	}
	releaseSelectionWith(sel, accepted, func(bmp *ui.Bitmap) {
		counts[bmp]++
		bmp.ReleasePixels()
	})
	if counts[acceptedOnly] != 0 || counts[shared] != 0 || counts[rejected] != 1 || len(counts) != 1 {
		t.Fatalf("unexpected partial release counts: acceptedOnly=%d shared=%d rejected=%d total=%d",
			counts[acceptedOnly], counts[shared], counts[rejected], len(counts))
	}
	assertThumbnailRedrawDecodes(t, acceptedOnly, 0)
	assertThumbnailRedrawDecodes(t, shared, 0)
	assertThumbnailRedrawDecodes(t, rejected, 1)
}

func TestExpiredPickerSelectionsReleaseThumbnails(t *testing.T) {
	t.Run("composer picker does not launch or wedge without host updater", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		var opens int
		var deliver func(HostFileSelection)
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
			opens++
			deliver = fn
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-04")
		tt := newGalleryTester(t, s.View, 1280, 1050)
		tt.SetLocale("en")

		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if opens != 0 || deliver != nil || s.Composers.ToolbarForm.picker != nil {
			t.Fatalf("picker launched or wedged without host updater: opens=%d picker=%v", opens, s.Composers.ToolbarForm.picker)
		}

		// Binding the host updater afterwards allows picking without any wedged lock.
		s.ConfigureHost(func(fn func()) { fn() })
		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if opens != 1 || deliver == nil {
			t.Fatalf("picker did not open after host updater bound: opens=%d", opens)
		}
		deliver(HostFileSelection{})
		if s.Composers.ToolbarForm.picker != nil {
			t.Fatal("empty selection left composer picker lock wedged")
		}
	})

	t.Run("dropzone picker does not launch or wedge without host updater", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		var opens int
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, _ func(HostFileSelection)) {
			opens++
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/FileDropzone-01")
		tt := newGalleryTester(t, s.View, 1180, 1320, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()
		mustClick(t, tt, "Clear selection")
		tt.Frame()
		mustClick(t, tt, "Add files")
		if opens != 0 {
			t.Fatalf("dropzone picker launched without host updater: opens=%d", opens)
		}
	})

	t.Run("closed gallery before composer picker callback runs", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		var queued []func()
		s.ConfigureHost(func(fn func()) { queued = append(queued, fn) })
		var deliver func(HostFileSelection)
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
			deliver = fn
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-04")
		tt := newGalleryTester(t, s.View, 1280, 1050)
		tt.SetLocale("en")
		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if deliver == nil || s.Composers.ToolbarForm.picker == nil {
			t.Fatal("composer picker did not open")
		}
		shared := newCountedGalleryThumbnail(t)
		distinct := newCountedGalleryThumbnail(t)
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, distinct, 0)

		s.Close()
		deliver(HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "a.png", Thumbnail: shared},
			{Name: "b.png", Thumbnail: shared},
			{Name: "c.png", Thumbnail: distinct},
		}})
		if len(queued) != 1 {
			t.Fatalf("closed composer picker queued %d UI callbacks, want 1", len(queued))
		}
		// Thumbnails must not be released off-UI-thread before the queued callback runs.
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, distinct, 0)

		queued[0]()
		if s.Composers.ToolbarForm.picker != nil {
			t.Fatal("closed composer picker discard did not clear busy lock")
		}
		assertThumbnailRedrawDecodes(t, shared, 1)
		assertThumbnailRedrawDecodes(t, distinct, 1)
	})

	t.Run("replaced composer draft releases rejected thumbnails without touching accepted ones", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ConfigureHost(func(fn func()) { fn() })
		var pending []func(HostFileSelection)
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
			pending = append(pending, fn)
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-04")
		tt := newGalleryTester(t, s.View, 1280, 1050)
		tt.SetLocale("en")
		d := &s.Composers.ToolbarForm

		mustClick(t, tt, "Message composer")
		tt.Type("draft-0")
		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if len(pending) != 1 {
			t.Fatalf("picker opened %d times, want 1", len(pending))
		}
		mustClick(t, tt, "Message composer")
		tt.Key(ui.Alt, ui.KeyDown)
		if d.Composer.DraftSlotIndex() != 1 {
			t.Fatalf("draft slot = %d, want 1", d.Composer.DraftSlotIndex())
		}

		expired := newCountedGalleryThumbnail(t)
		assertThumbnailRedrawDecodes(t, expired, 0)
		pending[0](HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "expired-1.png", Thumbnail: expired},
			{Name: "expired-2.png", Thumbnail: expired},
		}})
		tt.Frame()
		if d.Files.Len() != 0 {
			t.Fatalf("expired draft selection attached %d files, want 0", d.Files.Len())
		}
		assertThumbnailRedrawDecodes(t, expired, 1)

		// Verify an active selection handed to AddCandidates keeps its pixels intact.
		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if len(pending) != 2 {
			t.Fatalf("picker opened %d times, want 2", len(pending))
		}
		accepted := newCountedGalleryThumbnail(t)
		t.Cleanup(accepted.ReleasePixels)
		assertThumbnailRedrawDecodes(t, accepted, 0)
		pending[1](HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "accepted.png", Thumbnail: accepted},
		}})
		tt.Frame()
		if d.Files.Len() != 1 {
			t.Fatalf("active selection attached %d files, want 1", d.Files.Len())
		}
		assertThumbnailRedrawDecodes(t, accepted, 0)
	})

	t.Run("closed gallery before dropzone picker callback runs", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		var queued []func()
		s.ConfigureHost(func(fn func()) { queued = append(queued, fn) })
		var deliver func(HostFileSelection)
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
			deliver = fn
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/FileDropzone-01")
		tt := newGalleryTester(t, s.View, 1180, 1320, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		tt.Frame()
		mustClick(t, tt, "Clear selection")
		tt.Frame()
		mustClick(t, tt, "Add files")
		if deliver == nil {
			t.Fatal("dropzone picker did not open")
		}
		thumb := newCountedGalleryThumbnail(t)
		assertThumbnailRedrawDecodes(t, thumb, 0)

		deliver(HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "late-1.png", Thumbnail: thumb},
			{Name: "late-2.png", Thumbnail: thumb},
		}})
		if len(queued) != 1 {
			t.Fatalf("dropzone picker callback queued %d callbacks, want 1", len(queued))
		}
		// Must not release off-UI-thread before the host updater callback runs.
		assertThumbnailRedrawDecodes(t, thumb, 0)
		s.Close()
		for _, fn := range queued {
			fn()
		}
		assertThumbnailRedrawDecodes(t, thumb, 1)
	})

	t.Run("discarded dropzone picker callback clears busy lock on UI thread", func(t *testing.T) {
		var demos [2]*dropzoneDemo
		d := dropzoneExample(&demos, 1, false, "en")
		defer d.close()
		d.Delivery.Set("local")
		var opens int
		var deliver func(HostFileSelection)
		discardNext := true
		tt := newGalleryTester(t, func() {
			d.render(
				func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
					opens++
					deliver = fn
				},
				func(fn, discard func()) {
					if discardNext {
						discard()
						return
					}
					fn()
				},
			)
		}, 760, 700, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")
		mustClick(t, tt, "Add files")
		if opens != 1 || deliver == nil {
			t.Fatalf("first picker did not open: opens=%d", opens)
		}
		thumb := newCountedGalleryThumbnail(t)
		assertThumbnailRedrawDecodes(t, thumb, 0)
		deliver(HostFileSelection{Candidates: []dropzone.Candidate{{Name: "a.png", Thumbnail: thumb}}})
		assertThumbnailRedrawDecodes(t, thumb, 1)

		// Because discard cleared picking=false, a subsequent click must open cleanly.
		discardNext = false
		deliver = nil
		mustClick(t, tt, "Add files")
		if opens != 2 || deliver == nil {
			t.Fatalf("busy lock remained wedged after discard: opens=%d", opens)
		}
		deliver(HostFileSelection{})
	})
}

func TestPartialAddCandidatesReleasesOnlyRejectedThumbnails(t *testing.T) {
	t.Run("dropzone partial acceptance keeps accepted and releases rejected once", func(t *testing.T) {
		var demos [2]*dropzoneDemo
		d := dropzoneExample(&demos, 1, false, "en")
		defer d.close()
		d.Delivery.Set("local")
		var deliver func(HostFileSelection)
		tt := newGalleryTester(t, func() {
			d.render(
				func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn },
				func(fn, _ func()) { fn() },
			)
		}, 760, 700, ui.TesterOptions{ReduceMotion: true})
		tt.SetLocale("en")

		accepted := newCountedGalleryThumbnail(t)
		shared := newCountedGalleryThumbnail(t)
		rejected := newCountedGalleryThumbnail(t)
		t.Cleanup(func() {
			accepted.ReleasePixels()
			shared.ReleasePixels()
		})
		assertThumbnailRedrawDecodes(t, accepted, 0)
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, rejected, 0)

		mustClick(t, tt, "Add files")
		if deliver == nil {
			t.Fatal("dropzone picker did not open")
		}
		// FileDropzone-02 accepts image/*,.pdf,.md,.txt and rejects .bin.
		deliver(HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "kept.png", MIMEType: "image/png", Thumbnail: accepted},
			{Name: "kept-shared.png", MIMEType: "image/png", Thumbnail: shared},
			{Name: "rejected-shared.bin", MIMEType: "application/octet-stream", Thumbnail: shared},
			{Name: "rejected-1.bin", MIMEType: "application/octet-stream", Thumbnail: rejected},
			{Name: "rejected-2.bin", MIMEType: "application/octet-stream", Thumbnail: rejected},
		}})
		tt.Frame()
		if d.State.Len() != 2 {
			t.Fatalf("dropzone accepted %d items, want 2", d.State.Len())
		}
		assertThumbnailRedrawDecodes(t, accepted, 0)
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, rejected, 1)
	})

	t.Run("composer partial acceptance under MaxFiles keeps accepted and releases rejected once", func(t *testing.T) {
		s := New()
		t.Cleanup(s.Close)
		s.ConfigureHost(func(fn func()) { fn() })
		var deliver func(HostFileSelection)
		s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) {
			deliver = fn
		})
		s.ComponentsOnly = true
		s.RestoreBrowserLocation("#components/Composer-04")
		tt := newGalleryTester(t, s.View, 1280, 1050)
		tt.SetLocale("en")
		d := &s.Composers.ToolbarForm

		shared := newCountedGalleryThumbnail(t)
		rejected := newCountedGalleryThumbnail(t)
		t.Cleanup(shared.ReleasePixels)
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, rejected, 0)

		mustClick(t, tt, "More actions")
		mustClick(t, tt, "Add images or files")
		if deliver == nil {
			t.Fatal("composer picker did not open")
		}
		d.Files.Configure(dropzone.Rules{MaxFiles: 1})
		deliver(HostFileSelection{Candidates: []dropzone.Candidate{
			{Name: "first.png", MIMEType: "image/png", Thumbnail: shared},
			{Name: "second-shared.png", MIMEType: "image/png", Thumbnail: shared},
			{Name: "third-rejected.png", MIMEType: "image/png", Thumbnail: rejected},
			{Name: "fourth-rejected.png", MIMEType: "image/png", Thumbnail: rejected},
		}})
		tt.Frame()
		if d.Files.Len() != 1 {
			t.Fatalf("composer accepted %d items under MaxFiles=1, want 1", d.Files.Len())
		}
		assertThumbnailRedrawDecodes(t, shared, 0)
		assertThumbnailRedrawDecodes(t, rejected, 1)
	})
}

func TestStateCloseResetsActiveUndoTimersReadersAndOverlays(t *testing.T) {
	s := New()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/button-undo-text")
	tt := newGalleryTester(t, s.View, 1280, 820, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	btn, ok := tt.AccessByRole(ui.RoleButton, galleryText("en", "undoArchive"))
	if !ok {
		t.Fatal("missing undo archive button")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	undoDemo := s.ButtonFamily.Examples["button-undo-text"]
	if undoDemo.Undo.Phase() != undobutton.Pending {
		t.Fatalf("undo button phase before Close = %v, want Pending", undoDemo.Undo.Phase())
	}

	sr := s.SearchResults.demo(false)
	sr.Palette.Open = ui.NewSignal(true)
	srPaletteOpen := sr.Palette.Open
	s.CommandPalettes.Form.init()
	s.CommandPalettes.Form.open()
	s.Browser.Palette.Open.Set(true)
	s.Browser.AppearanceDrawerOpen = true
	s.drawerChanged()
	s.AITodo.popup.Open = ui.NewSignal(true)
	aiTodoOpen := s.AITodo.popup.Open
	pn := projectNavigationExample(&s.projectNavigation.detail)
	pnUndo := &undobutton.State{}
	pnMenu := &menu.ActionMenuState{}
	pn.Archives["row-1"] = pnUndo
	pn.RowMenus["row-1"] = pnMenu
	_ = s.MarkdownReaders.form(0, false)
	_ = s.contentsDemo()
	s.toolCall.replay = map[string]*sessionRowState{"sample": {}}
	s.toolCall.groups = map[string]*toolcall.GroupState{"sample": {}}
	s.toolCall.history[0].blocks = map[string]*codeblock.State{"h0": {}}
	s.toolCall.initial.reader.blocks = map[string]*codeblock.State{"init": {}}
	s.toolCall.commandOutput.row.blocks = map[string]*codeblock.State{"cmd": {}}
	s.toolCall.fileDrawer.openTarget(toolCallFileTarget{
		Path:   "main.go",
		Source: "package main\n",
		Diff:   "+package main\n",
	})
	drawerOpen := s.toolCall.fileDrawer.open
	s.toolCall.story.elapsed = 600
	s.Close()

	if undoDemo.Undo.Phase() != undobutton.Idle {
		t.Fatalf("Close did not reset active undo button: phase=%v", undoDemo.Undo.Phase())
	}
	tt.Advance(2600 * time.Millisecond)
	if undoDemo.Undo.Phase() != undobutton.Idle {
		t.Fatalf("undo countdown fired after Close: phase=%v", undoDemo.Undo.Phase())
	}
	if s.SearchResults.Form != nil || srPaletteOpen.Peek() {
		t.Fatalf("Close left SearchResults owner or palette open: form=%v open=%v", s.SearchResults.Form != nil, srPaletteOpen.Peek())
	}
	if s.CommandPalettes.Form.isOpen() {
		t.Fatal("Close left CommandPalettes.Form open")
	}
	if s.Browser.Palette.Open.Peek() || s.Browser.AppearanceDrawerOpen {
		t.Fatalf("Close left browser overlays open: palette=%v drawer=%v", s.Browser.Palette.Open.Peek(), s.Browser.AppearanceDrawerOpen)
	}
	if aiTodoOpen.Peek() {
		t.Fatal("Close left AITodo popup open")
	}
	if s.projectNavigation.detail != nil {
		t.Fatal("Close did not clear projectNavigation owner")
	}
	if s.MarkdownReaders.Forms[0] != nil {
		t.Fatal("Close did not release MarkdownReaders owners")
	}
	if len(s.toolCall.replay) != 0 || len(s.toolCall.groups) != 0 {
		t.Fatalf("Close did not clear toolCall state: replay=%d groups=%d", len(s.toolCall.replay), len(s.toolCall.groups))
	}
	if len(s.toolCall.history[0].blocks) != 0 || len(s.toolCall.initial.reader.blocks) != 0 || len(s.toolCall.commandOutput.row.blocks) != 0 {
		t.Fatalf("Close retained embedded toolCall code blocks: history=%d initial=%d commandOutput=%d",
			len(s.toolCall.history[0].blocks), len(s.toolCall.initial.reader.blocks), len(s.toolCall.commandOutput.row.blocks))
	}
	if drawerOpen.Peek() || s.toolCall.fileDrawer.target != nil || s.toolCall.fileDrawer.sourceCode != nil ||
		s.toolCall.fileDrawer.diffCode != nil || s.toolCall.fileDrawer.scroll != nil {
		t.Fatalf("Close retained toolCall fileDrawer resources: open=%v target=%v sourceCode=%v diffCode=%v scroll=%v",
			drawerOpen.Peek(), s.toolCall.fileDrawer.target != nil, s.toolCall.fileDrawer.sourceCode != nil,
			s.toolCall.fileDrawer.diffCode != nil, s.toolCall.fileDrawer.scroll != nil)
	}
	if s.toolCall.story.elapsed != 600 {
		t.Fatalf("Close did not preserve frozen story.elapsed: got %d, want 600", s.toolCall.story.elapsed)
	}
}
