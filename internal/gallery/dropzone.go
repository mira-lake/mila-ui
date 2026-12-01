package gallery

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var dropzoneIDs = [...]string{"file-dropzone-upload", "file-dropzone-folding"}

func dropzoneIndex(id string) int {
	for i, candidate := range dropzoneIDs {
		if id == candidate {
			return i
		}
	}
	return -1
}

// HostFileSelection carries either desktop paths or browser file contents.
type HostFileSelection struct {
	Paths      []string
	Candidates []dropzone.Candidate
}

// HostFilePicker opens the platform file picker and delivers the selection asynchronously.
type HostFilePicker func(req dropzone.PickerRequest, deliver func(HostFileSelection))

type dropzoneUploadJob struct {
	attempt  dropzone.UploadAttempt
	name     string
	started  time.Time
	duration time.Duration
	fail     bool
}

type dropzoneDemo struct {
	State           *dropzone.State
	swatch          *ui.Bitmap
	kitSwatch       *ui.Bitmap
	Folding         bool
	PreviewCard     bool
	Placement       string
	Delivery        string
	CompactAtChoice string
	SizeLimitChoice string
	SingleFile      bool
	Disabled        bool
	Reduced         bool
	NoteDraft       string
	HostStored      []string
	LastSummary     string
	picking         bool
	lastLocale      string
	uploads         map[string]*dropzoneUploadJob
	code            exampleCodeCache[dropzoneCodeKey]
}

type dropzoneFamily struct {
	Forms, Modules, Previews [2]*dropzoneDemo
	pick                     HostFilePicker
}

type dropzoneCodeKey struct {
	Folding, SingleFile, Disabled, Reduced bool
	Placement, Delivery                    string
	CompactAtChoice, SizeLimitChoice       string
}

const dropzoneTickPeriod = 60 * time.Millisecond

// ConfigureFilePicker binds the host's file-selection dialog.
func (s *State) ConfigureFilePicker(pick HostFilePicker) {
	if s.closed || s.Dropzones.pick != nil {
		return
	}
	s.Dropzones.pick = pick
}

func (f *dropzoneFamily) close() {
	for _, group := range []*[2]*dropzoneDemo{&f.Forms, &f.Modules, &f.Previews} {
		for i, d := range group {
			if d != nil {
				d.close()
				group[i] = nil
			}
		}
	}
}

func (d *dropzoneDemo) close() {
	for id := range d.uploads {
		delete(d.uploads, id)
	}
	if d.State != nil {
		d.State.Close()
		d.State = nil
	}
	if d.swatch != nil {
		d.swatch.ReleasePixels()
		d.swatch = nil
	}
	if d.kitSwatch != nil {
		d.kitSwatch.ReleasePixels()
		d.kitSwatch = nil
	}
}

func dropzoneCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "dropzoneDemo"+key, args...)
}

func dropzoneFormCopy(language string, index int, key string) string {
	if index == 1 {
		key = "Fold" + key
	}
	return dropzoneCopy(language, key)
}

func makeStudioSwatch(warm bool) *ui.Bitmap {
	const size = 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		fy := float64(y) / float64(size-1)
		for x := range size {
			fx := float64(x) / float64(size-1)
			var r, g, b uint8
			if warm {
				r = uint8(58 + 148*(1-fy)*0.85 + 36*fx)
				g = uint8(66 + 92*(1-fy)*0.75 + 48*(1-fx))
				b = uint8(88 + 98*fy + 24*(1-fx))
			} else {
				r = uint8(38 + 74*(1-fy) + 54*fx)
				g = uint8(82 + 110*(1-fy)*0.85 + 26*fx)
				b = uint8(116 + 104*(1-fx)*0.8)
			}
			// Architectural horizon and sunlit card geometry.
			if x >= 14 && x <= 50 && y >= 18 && y <= 46 {
				r = uint8(min(255, int(r)+34))
				g = uint8(min(255, int(g)+28))
				b = uint8(min(255, int(b)+22))
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

func dropzoneExample(slot *[2]*dropzoneDemo, index int, preview bool, language string) *dropzoneDemo {
	if slot[index] != nil {
		return slot[index]
	}
	d := &dropzoneDemo{
		Folding:         index == 1,
		PreviewCard:     preview,
		Placement:       "below",
		Delivery:        "upload",
		CompactAtChoice: "2",
		SizeLimitChoice: "5mb",
		lastLocale:      language,
		uploads:         make(map[string]*dropzoneUploadJob),
	}
	if d.Folding {
		d.Placement = "inside"
		d.State = dropzone.NewState()
	} else {
		d.swatch = makeStudioSwatch(true)
		connLost := dropzoneCopy(language, "ConnectionLost")
		if preview {
			d.CompactAtChoice = "1"
			d.State = dropzone.NewStateWithItems([]dropzone.Item{
				{
					Name:     "launch-deck.pdf",
					Size:     2_411_724,
					MIMEType: "application/pdf",
					Status:   dropzone.StatusUploaded,
					Progress: 100,
				},
				{
					Name:      "raw-footage.mp4",
					Size:      18_874_368,
					MIMEType:  "video/mp4",
					Status:    dropzone.StatusFailed,
					Error:     connLost,
					Retryable: true,
				},
			})
		} else {
			d.State = dropzone.NewStateWithItems([]dropzone.Item{
				{
					Name:     "launch-deck.pdf",
					Size:     2_411_724,
					MIMEType: "application/pdf",
					Status:   dropzone.StatusUploaded,
					Progress: 100,
				},
				{
					Name:      "studio-shot.png",
					Size:      884_736,
					MIMEType:  "image/png",
					Status:    dropzone.StatusUploaded,
					Progress:  100,
					Thumbnail: d.swatch,
				},
				{
					Name:      "raw-footage.mp4",
					Size:      18_874_368,
					MIMEType:  "video/mp4",
					Status:    dropzone.StatusFailed,
					Error:     connLost,
					Retryable: true,
				},
			})
		}
		d.HostStored = []string{"launch-deck.pdf", "studio-shot.png"}
	}
	slot[index] = d
	return d
}

func (d *dropzoneDemo) placement() (dropzone.ListPlacement, string) {
	if d.Placement == "inside" {
		return dropzone.ListInside, "ListInside"
	}
	return dropzone.ListBelow, "ListBelow"
}

func (d *dropzoneDemo) compactAt() int {
	if d.PreviewCard && !d.Folding {
		return 1
	}
	if !d.Folding {
		return 0
	}
	n, err := strconv.Atoi(d.CompactAtChoice)
	if err != nil || n < 1 {
		return 2
	}
	return n
}

func (d *dropzoneDemo) maxSizeBytes() int64 {
	if !d.Folding {
		return 25 * 1024 * 1024
	}
	if d.SizeLimitChoice == "1mb" {
		return 1 * 1024 * 1024
	}
	return 5 * 1024 * 1024
}

func (d *dropzoneDemo) acceptPattern() string {
	if d.Folding {
		return "image/*,.pdf,.md,.txt"
	}
	return ""
}

func (d *dropzoneDemo) maxFiles() int {
	if d.Folding {
		return 4
	}
	return 5
}

func (d *dropzoneDemo) recordStored(name string) {
	if name == "" || slices.Contains(d.HostStored, name) {
		return
	}
	d.HostStored = append(d.HostStored, name)
}

func (d *dropzoneDemo) uploadHandler(now time.Time) dropzone.UploadHandler {
	if d.Delivery == "local" {
		return nil
	}
	failNext := d.Delivery == "fail"
	return func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
		if d.uploads == nil {
			d.uploads = make(map[string]*dropzoneUploadJob)
		}
		key := attempt.ItemID()
		job := &dropzoneUploadJob{
			attempt:  attempt,
			name:     item.Name,
			started:  now,
			duration: 720 * time.Millisecond,
			fail:     failNext,
		}
		d.uploads[key] = job
		attempt.SetProgress(8)
		return func() {
			delete(d.uploads, key)
		}
	}
}

func (d *dropzoneDemo) stepUploads(now time.Time, language string) {
	if len(d.uploads) == 0 {
		return
	}
	for key, job := range d.uploads {
		if !job.attempt.Active() {
			delete(d.uploads, key)
			continue
		}
		if job.started.IsZero() {
			job.started = now
		}
		elapsed := max(0, now.Sub(job.started))
		ratio := float32(elapsed) / float32(max(time.Millisecond, job.duration))
		if job.fail && ratio >= 0.58 {
			delete(d.uploads, key)
			job.attempt.Fail(dropzoneCopy(language, "ConnectionLost"), true)
			d.LastSummary = dropzoneCopy(language, "UploadFailedReceipt", map[string]any{"name": job.name})
			continue
		}
		if ratio >= 1 {
			delete(d.uploads, key)
			job.attempt.Complete()
			d.recordStored(job.name)
			d.LastSummary = dropzoneCopy(language, "UploadDoneReceipt", map[string]any{"name": job.name})
			continue
		}
		pct := min(96, max(8, ratio*100))
		job.attempt.SetProgress(pct)
	}
}

func (d *dropzoneDemo) rules(language string, now time.Time) dropzone.Rules {
	return dropzone.Rules{
		Accept:     d.acceptPattern(),
		SingleFile: d.SingleFile,
		MaxFiles:   d.maxFiles(),
		MaxSize:    d.maxSizeBytes(),
		Locale:     language,
		OnUpload:   d.uploadHandler(now),
	}
}

func (d *dropzoneDemo) replaceWithStarterKit(language string) {
	if d.State == nil {
		return
	}
	if d.kitSwatch == nil {
		d.kitSwatch = makeStudioSwatch(false)
	}
	// Clear in-flight jobs before replacing; epoch rotation in State.Replace also
	// rejects any late receipt from superseded attempts.
	clear(d.uploads)
	d.State.Replace([]dropzone.Item{
		{
			Name:     "design-tokens.json",
			Size:     18_432,
			MIMEType: "application/json",
			Status:   dropzone.StatusUploaded,
			Progress: 100,
		},
		{
			Name:      "brand-cover.png",
			Size:      642_048,
			MIMEType:  "image/png",
			Status:    dropzone.StatusUploaded,
			Progress:  100,
			Thumbnail: d.kitSwatch,
		},
	})
	d.LastSummary = dropzoneCopy(language, "ReplacedReceipt")
}

func (d *dropzoneDemo) clearSelection(language string) {
	if d.State == nil {
		return
	}
	clear(d.uploads)
	d.State.Clear()
	d.LastSummary = dropzoneCopy(language, "ClearedReceipt")
}

func (d *dropzoneDemo) syncLocale(locale string) {
	if locale == "" {
		locale = "zh-Hans"
	}
	if d.lastLocale == locale {
		return
	}
	prevConnLost := dropzoneCopy(d.lastLocale, "ConnectionLost")
	nextConnLost := dropzoneCopy(locale, "ConnectionLost")
	d.lastLocale = locale
	if d.State == nil || prevConnLost == nextConnLost {
		return
	}
	zhConnLost := dropzoneCopy("zh-Hans", "ConnectionLost")
	enConnLost := dropzoneCopy("en", "ConnectionLost")
	for _, it := range d.State.Items() {
		if it.Status == dropzone.StatusFailed && (it.Error == prevConnLost || it.Error == zhConnLost || it.Error == enConnLost) {
			d.State.SetItemError(it.ID, nextConnLost)
		}
	}
}

func (s *State) renderDropzone(c *ui.Context, d *dropzoneDemo) {
	locale := c.Locale()
	d.syncLocale(locale)
	now := c.Now()
	d.stepUploads(now, locale)

	placement, _ := d.placement()
	var pickFn dropzone.PickerFunc
	if s.Dropzones.pick != nil {
		pickLocale := locale
		if pickLocale == "" {
			pickLocale = "zh-Hans"
		}
		pickFn = func(req dropzone.PickerRequest) {
			state := d.State
			if d.picking || state == nil {
				return
			}
			epoch := state.Epoch()
			d.picking = true
			s.Dropzones.pick(req, func(selection HostFileSelection) {
				prepared := selection.Candidates
				if len(selection.Paths) > 0 {
					prepared = append(prepared, dropzone.PreparePaths(selection.Paths, pickLocale)...)
				}
				s.publish(func() {
					d.picking = false
					if len(prepared) == 0 {
						return
					}
					if d.State != state || state.Epoch() != epoch {
						for _, candidate := range prepared {
							if candidate.Thumbnail != nil {
								candidate.Thumbnail.ReleasePixels()
							}
						}
						return
					}
					lang := d.lastLocale
					if lang == "" {
						lang = "zh-Hans"
					}
					state.Configure(d.rules(lang, time.Time{}))
					added := state.AddCandidates(prepared)
					if len(added) > 0 {
						d.LastSummary = dropzoneCopy(lang, "PickedReceipt", map[string]any{"count": len(added)})
					}
				})
			})
		}
	}

	note := dropzoneCopy(locale, "UploadNote")
	if d.Folding {
		limitText := "5 MB"
		if d.SizeLimitChoice == "1mb" {
			limitText = "1 MB"
		}
		note = dropzoneCopy(locale, "FoldNote", map[string]any{
			"limit": limitText,
			"count": d.maxFiles(),
		})
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	stage.Children(func() {
		if d.Folding && !d.PreviewCard {
			c.Key("dropzone-companion-note")
			input.Input(c, &d.NoteDraft, input.Options{
				Label:       dropzoneCopy(locale, "CompanionNoteLabel"),
				Placeholder: dropzoneCopy(locale, "CompanionNotePlaceholder"),
				Size:        button.Small,
				Disabled:    d.Disabled,
			})
		}
		c.Key("dropzone-control")
		dropzone.View(c, d.State, dropzone.Options{
			Note:                     note,
			Accept:                   d.acceptPattern(),
			SingleFile:               d.SingleFile,
			MaxFiles:                 d.maxFiles(),
			MaxSize:                  d.maxSizeBytes(),
			ListPlacement:            placement,
			CompactAt:                d.compactAt(),
			Disabled:                 d.Disabled,
			ReduceMotion:             d.Reduced,
			OnPickFiles:              pickFn,
			PickerUnavailableMessage: dropzoneCopy(locale, "WasmPickerBoundary"),
			OnUpload:                 d.uploadHandler(now),
			OnChange: func(items []dropzone.ItemSummary) {
				d.LastSummary = dropzoneCopy(locale, "SelectionCountReceipt", map[string]any{"count": len(items)})
			},
			OnRemove: func(item dropzone.Item) {
				d.LastSummary = dropzoneCopy(locale, "RemovedSelectionReceipt", map[string]any{"name": item.Name})
			},
		})
	})

	if len(d.uploads) > 0 && !c.WindowHidden() && stage.InView() {
		c.After(dropzoneTickPeriod)
	}
}

func (d *dropzoneDemo) source() string {
	return d.code.get(dropzoneCodeKey{
		Folding:         d.Folding,
		SingleFile:      d.SingleFile,
		Disabled:        d.Disabled,
		Reduced:         d.Reduced,
		Placement:       d.Placement,
		Delivery:        d.Delivery,
		CompactAtChoice: d.CompactAtChoice,
		SizeLimitChoice: d.SizeLimitChoice,
	}, func() string {
		_, placement := d.placement()
		uploadLine := "\n    OnUpload: startUpload,"
		if d.Delivery == "local" {
			uploadLine = ""
		}
		if !d.Folding {
			return fmt.Sprintf(`// Retain *dropzone.State per attachment owner; call attachments.Close() on teardown.
// Desktop hosts wire mygo.Dialog.Open to OnPickFiles; OnUpload stays host-owned.
c.Key("attachments")
dropzone.View(c, attachments, dropzone.Options{
    MaxFiles:      5,
    MaxSize:       25 << 20,
    SingleFile:    %t,
    ListPlacement: dropzone.%s,
    Disabled:      %t,
    ReduceMotion:  %t,
    OnPickFiles:   openSystemFilePicker,%s
    OnRemove:      detachFromDraft,
})`, d.SingleFile, placement, d.Disabled, d.Reduced, uploadLine)
		}
		limitExpr := "5 << 20"
		if d.SizeLimitChoice == "1mb" {
			limitExpr = "1 << 20"
		}
		return fmt.Sprintf(`// Companion text inputs keep their own clipboard paste; the dropzone only
// accepts file/image paste when hovered or focused outside text fields.
c.Key("release-note")
input.Input(c, &noteDraft, input.Options{
    Label:       "Release note",
    Placeholder: "Paste prose here without triggering file attachment...",
    Size:        button.Small,
})
c.Key("release-files")
dropzone.View(c, attachments, dropzone.Options{
    Accept:        "image/*,.pdf,.md,.txt",
    MaxFiles:      4,
    MaxSize:       %s,
    CompactAt:     %d,
    ListPlacement: dropzone.%s,
    Disabled:      %t,
    ReduceMotion:  %t,
    OnPickFiles:   openSystemFilePicker,%s
})`, limitExpr, d.compactAt(), placement, d.Disabled, d.Reduced, uploadLine)
	})
}

func (s *State) dropzoneSections(index int) []documentSection {
	examples := &s.Dropzones.Forms
	if s.Browser.ModuleStageOnly {
		examples = &s.Dropzones.Modules
	}
	d := dropzoneExample(examples, index, false, s.locale)
	return []documentSection{
		{ID: "usage", Title: dropzoneFormCopy(s.locale, index, "Title"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, dropzoneFormCopy(locale, index, "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:    dropzoneIDs[index],
				Label: dropzoneFormCopy(locale, index, "Title"),
				Code:  code,
				Preview: func() {
					s.renderDropzone(c, d)
				},
				Settings: func() {
					c.Key("placement")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, dropzoneCopy(locale, "PlacementLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.Placement, []segmented.SegmentOption{
							{ID: "below", Label: dropzoneCopy(locale, "PlaceBelow")},
							{ID: "inside", Label: dropzoneCopy(locale, "PlaceInside")},
						}, segmented.Options{Label: dropzoneCopy(locale, "PlacementLabel"), Size: button.Small})
					})

					c.Key("delivery")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, dropzoneCopy(locale, "DeliveryLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.Delivery, []segmented.SegmentOption{
							{ID: "upload", Label: dropzoneCopy(locale, "DeliverUpload")},
							{ID: "fail", Label: dropzoneCopy(locale, "DeliverFail")},
							{ID: "local", Label: dropzoneCopy(locale, "DeliverLocal")},
						}, segmented.Options{Label: dropzoneCopy(locale, "DeliveryLabel"), Size: button.Small})
					})

					if d.Folding {
						c.Key("compact-at")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, dropzoneCopy(locale, "CompactAtLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.CompactAtChoice, []segmented.SegmentOption{
								{ID: "1", Label: "1"},
								{ID: "2", Label: "2"},
								{ID: "3", Label: "3"},
							}, segmented.Options{Label: dropzoneCopy(locale, "CompactAtLabel"), Size: button.Small})
						})

						c.Key("size-limit")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, dropzoneCopy(locale, "SizeLimitLabel")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.SizeLimitChoice, []segmented.SegmentOption{
								{ID: "5mb", Label: "5 MB"},
								{ID: "1mb", Label: "1 MB"},
							}, segmented.Options{Label: dropzoneCopy(locale, "SizeLimitLabel"), Size: button.Small})
						})
					}

					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						if !d.Folding {
							checkbox.Checkbox(c, &d.SingleFile, checkbox.Options{Label: dropzoneCopy(locale, "SingleFile")})
						}
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: dropzoneCopy(locale, "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: dropzoneCopy(locale, "Disabled")})
					})

					ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
						c.Key("dropzone-replace-kit")
						button.Button(c, dropzoneCopy(locale, "ReplaceStarterKit"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Disabled(d.Disabled).OnClick(func() {
							d.replaceWithStarterKit(locale)
						})
						c.Key("dropzone-clear")
						button.Button(c, dropzoneCopy(locale, "ClearSelection"), button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Disabled(d.Disabled).OnClick(func() {
							d.clearSelection(locale)
						})
					})
				},
				Feedback: func() {
					summary := d.LastSummary
					if summary == "" {
						count := 0
						if d.State != nil {
							count = d.State.Len()
						}
						summary = dropzoneCopy(locale, "SelectionCountReceipt", map[string]any{"count": count})
					}
					stored := dropzoneCopy(locale, "HostStoredNone")
					if len(d.HostStored) > 0 {
						stored = dropzoneCopy(locale, "HostStoredList", map[string]any{"files": strings.Join(d.HostStored, ", ")})
					}
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						ui.Text(c, summary).Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						if !d.Folding {
							ui.Text(c, stored).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						}
					})
				},
			})
		}},
		{ID: "contract", Title: dropzoneCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, dropzoneCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func dropzoneCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            454 + index,
		ID:               dropzoneIDs[index],
		Name:             dropzoneFormCopy("zh-Hans", index, "Title"),
		ShortName:        dropzoneFormCopy("zh-Hans", index, "Title"),
		Purpose:          dropzoneFormCopy("zh-Hans", index, "Description"),
		NavigationGroup:  "基础控件",
		NavigationModule: "文件投放区",
		Category:         "输入与选择",
		Topic:            "file-dropzone",
		sourceFile:       "dropzone.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.dropzoneSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.dropzoneSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
