package gallery

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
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
// Candidates delivered by HostFilePicker transfer prepared-thumbnail pixel
// ownership to the gallery; callers must not pass borrowed bitmaps they still own.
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
	State                *dropzone.State
	swatch, kitSwatch    *ui.Bitmap
	Folding, PreviewCard bool

	Placement, Delivery              *ui.Signal[string]
	CompactAtChoice, SizeLimitChoice *ui.Signal[string]
	SingleFile, Disabled, Reduced    *ui.Signal[bool]
	NoteDraft, LastSummary           *ui.Signal[string]
	HostStored                       *ui.Signal[[]string]

	uploading  *ui.Signal[bool]
	lastLocale string
	uploads    map[string]*dropzoneUploadJob
	code       exampleCodeCache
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
	clear(d.uploads)
	d.uploading.Set(false)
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
	placement, compactAt := "below", "2"
	var stored []string
	var items []dropzone.Item
	var swatch *ui.Bitmap
	if index == 1 {
		placement = "inside"
	} else {
		stored = []string{"launch-deck.pdf", "studio-shot.png"}
		items = append(items, dropzone.Item{
			Name: "launch-deck.pdf", Size: 2_411_724, MIMEType: "application/pdf",
			Status: dropzone.StatusUploaded, Progress: 100,
		})
		if preview {
			compactAt = "1"
		} else {
			swatch = makeStudioSwatch(true)
			items = append(items, dropzone.Item{
				Name: "studio-shot.png", Size: 884_736, MIMEType: "image/png",
				Status: dropzone.StatusUploaded, Progress: 100, Thumbnail: swatch,
			})
		}
		items = append(items, dropzone.Item{
			Name: "raw-footage.mp4", Size: 18_874_368, MIMEType: "video/mp4",
			Status: dropzone.StatusFailed, Error: dropzoneCopy(language, "ConnectionLost"), Retryable: true,
		})
	}
	d := &dropzoneDemo{
		State:           dropzone.NewStateWithItems(items),
		swatch:          swatch,
		Folding:         index == 1,
		PreviewCard:     preview,
		Placement:       ui.NewSignal(placement),
		Delivery:        ui.NewSignal("upload"),
		CompactAtChoice: ui.NewSignal(compactAt),
		SizeLimitChoice: ui.NewSignal("5mb"),
		SingleFile:      ui.NewSignal(false),
		Disabled:        ui.NewSignal(false),
		Reduced:         ui.NewSignal(false),
		NoteDraft:       ui.NewSignal(""),
		LastSummary:     ui.NewSignal(""),
		HostStored:      ui.NewSignalFunc(stored, stringsEqual),
		uploading:       ui.NewSignal(false),
		lastLocale:      language,
		uploads:         make(map[string]*dropzoneUploadJob),
	}
	slot[index] = d
	return d
}

func (d *dropzoneDemo) placement() (dropzone.ListPlacement, string) {
	if d.Placement.Get() == "inside" {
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
	n, err := strconv.Atoi(d.CompactAtChoice.Get())
	if err != nil || n < 1 {
		return 2
	}
	return n
}

func (d *dropzoneDemo) maxSizeBytes() int64 {
	if !d.Folding {
		return 25 * 1024 * 1024
	}
	if d.SizeLimitChoice.Get() == "1mb" {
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
	if name == "" || stringContains(d.HostStored.Peek(), name) {
		return
	}
	d.HostStored.Set(append(cloneStrings(d.HostStored.Peek()), name))
}

func (d *dropzoneDemo) startUpload(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
	key := attempt.ItemID()
	job := &dropzoneUploadJob{attempt: attempt, name: item.Name, duration: 720 * time.Millisecond, fail: d.Delivery.Peek() == "fail"}
	d.uploads[key] = job
	attempt.SetProgress(8)
	d.uploading.Set(true)
	return func() {
		if d.uploads[key] == job {
			delete(d.uploads, key)
			d.uploading.Set(len(d.uploads) > 0)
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
			d.LastSummary.Set(dropzoneCopy(language, "UploadFailedReceipt", map[string]any{"name": job.name}))
			continue
		}
		if ratio >= 1 {
			delete(d.uploads, key)
			job.attempt.Complete()
			d.recordStored(job.name)
			d.LastSummary.Set(dropzoneCopy(language, "UploadDoneReceipt", map[string]any{"name": job.name}))
			continue
		}
		pct := min(96, max(8, ratio*100))
		job.attempt.SetProgress(pct)
	}
	d.uploading.Set(len(d.uploads) > 0)
}

func (d *dropzoneDemo) bindUploads(stage ui.Element) {
	c := ui.Current()
	hidden := c.WindowHidden()
	visible := stage.InView(ui.InViewOptions{})
	ui.Watch(func() bool { return d.uploading.Get() && !hidden.Get() && visible.Get() }, func(run, _ bool) {
		if !run {
			return
		}
		var tick, cancel func()
		tick = func() {
			d.stepUploads(c.Now(), c.Locale())
			if len(d.uploads) > 0 {
				cancel = c.After(dropzoneTickPeriod, tick)
			}
		}
		tick()
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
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
	d.uploading.Set(false)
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
	d.LastSummary.Set(dropzoneCopy(language, "ReplacedReceipt"))
}

func (d *dropzoneDemo) clearSelection(language string) {
	if d.State == nil {
		return
	}
	clear(d.uploads)
	d.uploading.Set(false)
	d.State.Clear()
	d.LastSummary.Set(dropzoneCopy(language, "ClearedReceipt"))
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
	for _, it := range d.State.Summaries() {
		if it.Status == dropzone.StatusFailed && (it.Error == prevConnLost || it.Error == zhConnLost || it.Error == enConnLost) {
			d.State.SetItemError(it.ID, nextConnLost)
		}
	}
}

func (s *State) renderDropzone(d *dropzoneDemo) {
	var publish func(func(), func())
	if s.update != nil {
		publish = s.publishOrDiscard
	}
	d.render(s.Dropzones.pick, publish)
}

// Each mount owns its outstanding dialog. A late reply may neither attach
// files to another selection nor unlock a newer dialog.
func (d *dropzoneDemo) picker(pick HostFilePicker, publish func(func(), func())) dropzone.PickerFunc {
	if pick == nil {
		return nil
	}
	c := ui.Current()
	// All admitted batches belong to this continuous enabled lifetime.
	// A new dialog can open while earlier batches are still preparing.
	var lifetime chan struct{}
	ui.Watch(d.Disabled.Get, func(disabled, _ bool) {
		if disabled {
			return
		}
		lifetime = make(chan struct{})
		ui.OnCleanup(func() {
			close(lifetime)
			lifetime = nil
		})
	})
	var generation uint64
	var picking bool
	return func(req dropzone.PickerRequest) {
		state, done := d.State, lifetime
		if state == nil || done == nil || picking || publish == nil || d.Disabled.Peek() {
			return
		}
		epoch := state.Epoch()
		valid := func() bool {
			return lifetime == done && d.State == state && !d.Disabled.Peek() && state.Epoch() == epoch
		}
		generation++
		id := generation
		picking = true
		pick(req, func(selection HostFileSelection) {
			discard := func() {
				if id == generation && picking {
					picking = false
				}
				releaseSelection(selection)
			}
			publish(func() {
				current := id == generation && picking
				if current {
					picking = false
				}
				if !current || !valid() {
					releaseSelection(selection)
					return
				}
				receipt := func(count int) {
					d.LastSummary.Set(dropzoneCopy(d.lastLocale, "PickedReceipt", map[string]any{"count": count}))
				}
				addedItems := state.AddCandidates(selection.Candidates)
				releaseRejectedThumbnails(selection.Candidates, addedItems)
				added := len(addedItems)
				if added > 0 {
					receipt(added)
				}
				if len(selection.Paths) > 0 {
					state.EnqueuePickedPaths(c, selection.Paths, done, valid, func(n int) {
						if n > 0 {
							receipt(added + n)
						}
					})
				}
			}, discard)
		})
	}
}

func (d *dropzoneDemo) render(pick HostFilePicker, publish func(func(), func())) {
	c := ui.Current()
	locale := c.Locale()
	ui.Watch(c.Locale, func(next, _ string) { d.syncLocale(next) })
	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12))
	d.bindUploads(stage)
	stage.Children(func() {
		if d.Folding && !d.PreviewCard {
			input.Input(d.NoteDraft, input.Options{
				Label:       func() string { return dropzoneCopy(locale, "CompanionNoteLabel") },
				Placeholder: func() string { return dropzoneCopy(locale, "CompanionNotePlaceholder") },
				Size:        button.Small,
			}).Disabled(d.Disabled.Get).Key("dropzone-companion-note")
		}
		// Local selection has no upload or retry action. The upload outcome
		// itself is sampled when a new attempt starts.
		type dzCfg struct {
			local     bool
			placement dropzone.ListPlacement
			compactAt int
		}
		galleryWithReduced(d.Reduced.Get, func() {
			ui.DynamicOn(func() dzCfg {
				p, _ := d.placement()
				return dzCfg{
					local:     d.Delivery.Get() == "local",
					placement: p,
					compactAt: d.compactAt(),
				}
			}, func(cfg dzCfg) {
				var upload dropzone.UploadHandler
				if !cfg.local {
					upload = d.startUpload
				}
				dropzone.View(d.State, dropzone.Options{
					Note: func() string {
						if !d.Folding {
							return dropzoneCopy(locale, "UploadNote")
						}
						limit := "5 MB"
						if d.SizeLimitChoice.Get() == "1mb" {
							limit = "1 MB"
						}
						return dropzoneCopy(locale, "FoldNote", map[string]any{"limit": limit, "count": d.maxFiles()})
					},
					Accept:                   prop.Str(d.acceptPattern()),
					SingleFile:               d.SingleFile.Get,
					MaxFiles:                 d.maxFiles,
					MaxSize:                  d.maxSizeBytes,
					ListPlacement:            cfg.placement,
					CompactAt:                cfg.compactAt,
					OnPickFiles:              d.picker(pick, publish),
					PickerUnavailableMessage: prop.Str(dropzoneCopy(locale, "WasmPickerBoundary")),
					OnUpload:                 upload,
					OnChange: func(items []dropzone.ItemSummary) {
						d.LastSummary.Set(dropzoneCopy(locale, "SelectionCountReceipt", map[string]any{"count": len(items)}))
					},
					OnRemove: func(item dropzone.Item) {
						d.LastSummary.Set(dropzoneCopy(locale, "RemovedSelectionReceipt", map[string]any{"name": item.Name}))
					},
				}).Disabled(d.Disabled.Get).Key("dropzone-control")
			})
		})
	})
}

func (d *dropzoneDemo) source() string {
	cacheKey := dropzoneCodeKey{
		Folding:         d.Folding,
		SingleFile:      d.SingleFile.Get(),
		Disabled:        d.Disabled.Get(),
		Reduced:         d.Reduced.Get(),
		Placement:       d.Placement.Get(),
		Delivery:        d.Delivery.Get(),
		CompactAtChoice: d.CompactAtChoice.Get(),
		SizeLimitChoice: d.SizeLimitChoice.Get(),
	}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	_, placement := d.placement()
	uploadLine := "\n    OnUpload: startUpload,"
	if d.Delivery.Get() == "local" {
		uploadLine = ""
	}
	if !d.Folding {
		singleExpr := "prop.False"
		if d.SingleFile.Get() {
			singleExpr = "prop.True"
		}
		call := fmt.Sprintf(`dropzone.View(attachments, dropzone.Options{
    MaxFiles:      func() int { return 5 },
    MaxSize:       func() int64 { return 25 << 20 },
    SingleFile:    %s,
    ListPlacement: dropzone.%s,
    OnPickFiles:   openSystemFilePicker,%s
    OnRemove:      detachFromDraft,
}).Disabled(%t)`, singleExpr, placement, uploadLine, d.Disabled.Get())
		if d.Reduced.Get() {
			call = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(call, "\n", "\n    "))
		}
		return d.code.store(cacheKey, "// Retain a dropzone.State for the draft and call attachments.Close() on teardown.\n// Desktop hosts can use mygo.Dialog.Open inside openSystemFilePicker.\n"+call)
	}
	limitExpr := "5 << 20"
	if d.SizeLimitChoice.Get() == "1mb" {
		limitExpr = "1 << 20"
	}
	dzCall := fmt.Sprintf(`dropzone.View(attachments, dropzone.Options{
    Accept:        prop.Str("image/*,.pdf,.md,.txt"),
    MaxFiles:      func() int { return 4 },
    MaxSize:       func() int64 { return %s },
    CompactAt:     %d,
    ListPlacement: dropzone.%s,
    OnPickFiles:   openSystemFilePicker,%s
}).Disabled(%t)`, limitExpr, d.compactAt(), placement, uploadLine, d.Disabled.Get())
	if d.Reduced.Get() {
		dzCall = fmt.Sprintf("theme.WithReducedMotion(ui.NewSignal(true), func() {\n    %s\n})", strings.ReplaceAll(dzCall, "\n", "\n    "))
	}
	return d.code.store(cacheKey, fmt.Sprintf(`// The note keeps its own text paste while the dropzone accepts files and images
// when hovered or focused outside text fields.
noteDraft := ui.NewSignal("")
input.Input(noteDraft, input.Options{
    Label:       prop.Str("Release note"),
    Placeholder: prop.Str("Paste prose here without triggering file attachment..."),
    Size:        button.Small,
}).Disabled(%t)
%s`, d.Disabled.Get(), dzCall))

}

func (s *State) dropzoneSections(index int) documentDetail {
	examples := &s.Dropzones.Forms
	if s.Browser.ModuleStageOnly {
		examples = &s.Dropzones.Modules
	}
	d := dropzoneExample(examples, index, false, s.locale)

	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: dropzoneFormCopy(s.locale, index, "Title"),
			Preview: func(_ float32) {
				s.renderDropzone(d)
			},
			Settings: func() {
				locale := ui.Current().Locale()
				label := func(key string) string { return dropzoneCopy(locale, key) }
				mediaChoice("placement", label("PlacementLabel"), d.Placement,
					segmented.SegmentOption{ID: "below", Label: label("PlaceBelow")},
					segmented.SegmentOption{ID: "inside", Label: label("PlaceInside")})
				mediaChoice("delivery", label("DeliveryLabel"), d.Delivery,
					segmented.SegmentOption{ID: "upload", Label: label("DeliverUpload")},
					segmented.SegmentOption{ID: "fail", Label: label("DeliverFail")},
					segmented.SegmentOption{ID: "local", Label: label("DeliverLocal")})
				if d.Folding {
					mediaChoice("compact-at", label("CompactAtLabel"), d.CompactAtChoice,
						segmented.SegmentOption{ID: "1", Label: "1"},
						segmented.SegmentOption{ID: "2", Label: "2"},
						segmented.SegmentOption{ID: "3", Label: "3"})
					mediaChoice("size-limit", label("SizeLimitLabel"), d.SizeLimitChoice,
						segmented.SegmentOption{ID: "5mb", Label: "5 MB"},
						segmented.SegmentOption{ID: "1mb", Label: "1 MB"})
				}
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					if !d.Folding {
						checkbox.Checkbox(d.SingleFile, checkbox.Options{Label: prop.Str(label("SingleFile"))})
					}
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(label("Reduced"))})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: prop.Str(label("Disabled"))})
				})

				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					button.Button(label("ReplaceStarterKit"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("dropzone-replace-kit").Disabled(d.Disabled).OnClick(func() {
						d.replaceWithStarterKit(locale)
					})
					button.Button(label("ClearSelection"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("dropzone-clear").Disabled(d.Disabled).OnClick(func() {
						d.clearSelection(locale)
					})
				})
			},
			Feedback: func() {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
					ui.Text(func() string {
						if summary := d.LastSummary.Get(); summary != "" {
							return summary
						}
						return dropzoneCopy(locale, "SelectionCountReceipt", map[string]any{"count": d.State.Len()})
					}).Role(ui.RoleStatus).Style(mediaCaption())
					if !d.Folding {
						ui.Text(func() string {
							names := d.HostStored.Get()
							if len(names) == 0 {
								return dropzoneCopy(locale, "HostStoredNone")
							}
							return dropzoneCopy(locale, "HostStoredList", map[string]any{"files": strings.Join(names, ", ")})
						}).Style(mediaCaption())
					}
				})
			},
		}},
		BuildCode: d.source,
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
		NavigationModule: "文件拖放区",
		Category:         "输入与选择",
		Topic:            "file-dropzone", Guide: "dropzone",
		sourceFile:  "dropzone.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.dropzoneSections(index) },
	}
}
