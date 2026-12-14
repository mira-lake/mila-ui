package gallery

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const composerAttachmentsID = "composer-attachments"
const composerAttachmentsWidth float32 = 680

const composerAttachmentsInitialLog = `2026-04-12T08:14:22Z ERROR router/retry: attempt 4/4 failed (upstream 503)
goroutine 84 [running]:
example.com/demo/router/internal/router.(*Client).DoWithBackoff(0xc0002b8100, {0x120a3c0, 0xc0001e4090}, 0xc00031c200)
	/app/demo/router/internal/router/retry.go:142 +0x318
example.com/demo/router/internal/router.(*Client).Dispatch(0xc0002b8100, {0x120a3c0, 0xc0001e4090}, {0xc000490040, 0x1a})
	/app/demo/router/internal/router/dispatch.go:88 +0x194
example.com/demo/router/internal/stream.(*Session).sendTurn(0xc000210480, {0x120a3c0, 0xc0001e4090}, 0xc0002c86c0)
	/app/demo/router/internal/stream/session.go:211 +0x24c
example.com/demo/router/internal/stream.(*Session).Run(0xc000210480, {0x120a3c0, 0xc0001e4090})
	/app/demo/router/internal/stream/session.go:104 +0xd8
created by example.com/demo/router/internal/server.(*Server).HandleStream in goroutine 51
	/app/demo/router/internal/server/stream.go:67 +0x1d2
upstream: edge-02.example.test · request_id: req_01js9v7k4c9x · backoff_ms: 1600
retry_budget_remaining: 0 · fallback_pool: exhausted`

const composerAttachmentsExtraLog = `=== RUN   TestRouterRetryBackoffCeiling
    retry_test.go:88: attempt 1 elapsed=52ms expected<=60ms
    retry_test.go:88: attempt 2 elapsed=108ms expected<=120ms
    retry_test.go:88: attempt 3 elapsed=219ms expected<=240ms
    retry_test.go:94: attempt 4 skipped jitter window: got 0ms want [320ms..480ms]
    retry_test.go:101: final upstream status=503 retries_used=3 budget=4
    retry_test.go:107: circuit breaker half-open probes=0
    retry_test.go:112: queue depth at failure=19 active_streams=12
    retry_test.go:118: transport reuse_count=41 tls_handshakes=2
    retry_test.go:124: trace_id=tr_88a41f92c01b span=retry.backoff
--- FAIL: TestRouterRetryBackoffCeiling (0.38s)
FAIL`

var (
	composerAttachmentsPNGOnce sync.Once
	composerAttachmentsPNGData []byte
)

func composerAttachmentsChartPNG() []byte {
	composerAttachmentsPNGOnce.Do(func() {
		const w, h = 320, 200
		img := image.NewNRGBA(image.Rect(0, 0, w, h))
		bgTop := color.NRGBA{R: 18, G: 22, B: 30, A: 255}
		bgBot := color.NRGBA{R: 12, G: 15, B: 22, A: 255}
		grid := color.NRGBA{R: 38, G: 46, B: 60, A: 255}
		header := color.NRGBA{R: 26, G: 31, B: 42, A: 255}
		accent := color.NRGBA{R: 72, G: 166, B: 255, A: 255}
		accentFill := color.NRGBA{R: 32, G: 66, B: 108, A: 255}
		peak := color.NRGBA{R: 255, G: 138, B: 92, A: 255}

		for y := 0; y < h; y++ {
			t := float64(y) / float64(h-1)
			c := color.NRGBA{
				R: uint8(float64(bgTop.R)*(1-t) + float64(bgBot.R)*t),
				G: uint8(float64(bgTop.G)*(1-t) + float64(bgBot.G)*t),
				B: uint8(float64(bgTop.B)*(1-t) + float64(bgBot.B)*t),
				A: 255,
			}
			if y < 28 {
				c = header
			}
			for x := 0; x < w; x++ {
				img.SetNRGBA(x, y, c)
			}
		}

		// Subtle horizontal and vertical chart gridlines.
		for gy := 56; gy < h-20; gy += 32 {
			for x := 20; x < w-20; x++ {
				img.SetNRGBA(x, gy, grid)
			}
		}
		for gx := 44; gx < w-20; gx += 48 {
			for y := 40; y < h-24; y++ {
				img.SetNRGBA(gx, y, grid)
			}
		}

		// Header status dots.
		dots := []color.NRGBA{
			{R: 235, G: 96, B: 90, A: 255},
			{R: 238, G: 185, B: 74, A: 255},
			{R: 76, G: 196, B: 122, A: 255},
		}
		for i, dc := range dots {
			cx, cy := 18+i*14, 14
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					if dx*dx+dy*dy <= 9 {
						img.SetNRGBA(cx+dx, cy+dy, dc)
					}
				}
			}
		}

		// Latency curve with shaded fill under curve and spike highlight.
		const left, right, baseY = 20, w - 20, h - 24
		for x := left; x < right; x++ {
			u := float64(x-left) / float64(right-left)
			wave := 112.0 - 24.0*math.Sin(u*math.Pi*2.3) - 10.0*math.Cos(u*math.Pi*6.1)
			spike := 46.0 * math.Exp(-math.Pow((u-0.68)/0.075, 2))
			cy := int(math.Round(wave - spike))
			if cy < 42 {
				cy = 42
			}
			if cy > baseY-2 {
				cy = baseY - 2
			}
			for y := cy + 1; y < baseY; y++ {
				blend := float64(y-cy) / float64(baseY-cy)
				cur := img.NRGBAAt(x, y)
				alpha := 0.36 * (1 - blend)
				img.SetNRGBA(x, y, color.NRGBA{
					R: uint8(float64(cur.R)*(1-alpha) + float64(accentFill.R)*alpha),
					G: uint8(float64(cur.G)*(1-alpha) + float64(accentFill.G)*alpha),
					B: uint8(float64(cur.B)*(1-alpha) + float64(accentFill.B)*alpha),
					A: 255,
				})
			}
			lineColor := accent
			if u > 0.58 && u < 0.78 {
				lineColor = peak
			}
			for dy := -1; dy <= 1; dy++ {
				if cy+dy >= 30 && cy+dy < h-2 {
					img.SetNRGBA(x, cy+dy, lineColor)
				}
			}
		}

		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err == nil {
			composerAttachmentsPNGData = buf.Bytes()
		}
	})
	return composerAttachmentsPNGData
}

type composerAttachmentsDemo struct {
	Composer      composer.State
	Files         *dropzone.State
	Tree          filetree.State
	Viewer        imageviewer.State
	ThresholdKey  *ui.Signal[string]
	InlineAnchors *ui.Signal[bool]
	CaptureCount  int
	LastAction    string
	LastEvent     composer.SubmitEvent
	Seeded        bool
	receipt       *ui.Signal[int]
	SeededLocale  string
	SeededText    string
	seedCurrent   bool
}

func composerAttachmentsSeedTree() []*filetree.FileNode {
	ref := func(p string) filetree.FileRef {
		return filetree.FileRef{Root: "workspace", Source: "local", Path: p}
	}
	return []*filetree.FileNode{
		{
			ID: "dir-pkg", Name: "pkg", Path: "pkg", Ref: ref("pkg"), Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{
				{
					ID: "dir-alpha", Name: "alpha", Path: "pkg/alpha", Ref: ref("pkg/alpha"), Directory: true, Loaded: true, Expanded: true,
					Children: []*filetree.FileNode{
						{ID: "alpha-config", Name: "config.go", Path: "pkg/alpha/config.go", Ref: ref("pkg/alpha/config.go")},
						{ID: "alpha-retry", Name: "retry.go", Path: "pkg/alpha/retry.go", Ref: ref("pkg/alpha/retry.go")},
					},
				},
				{
					ID: "dir-beta", Name: "beta", Path: "pkg/beta", Ref: ref("pkg/beta"), Directory: true, Loaded: true, Expanded: true,
					Children: []*filetree.FileNode{
						{ID: "beta-config", Name: "config.go", Path: "pkg/beta/config.go", Ref: ref("pkg/beta/config.go")},
					},
				},
			},
		},
		{
			ID: "dir-docs", Name: "docs", Path: "docs", Ref: ref("docs"), Directory: true, Loaded: true, Expanded: true,
			Children: []*filetree.FileNode{
				{ID: "docs-spec", Name: "spec.md", Path: "docs/spec.md", Ref: ref("docs/spec.md")},
			},
		},
	}
}

func composerAttachmentsCopy(language, key string) string {
	return galleryText(language, "composerAttachments"+key)
}

func composerAttachmentsSeedAnchor(locale, category string) (token, badge string) {
	zh := strings.HasPrefix(strings.ToLower(locale), "zh")
	switch category {
	case "image":
		if zh {
			return "[截图1]", "截图1"
		}
		return "[Image 1]", "Image 1"
	case "paste":
		if zh {
			return "[粘贴1]", "粘贴1"
		}
		return "[Paste 1]", "Paste 1"
	default:
		if zh {
			return "[文件1]", "文件1"
		}
		return "[File 1]", "File 1"
	}
}

func replaceSeedAnchor(st *composer.State, placeholder, id, category, label, token, badge string) {
	if st == nil || id == "" {
		return
	}
	bIdx := strings.Index(st.Text, placeholder)
	if bIdx < 0 {
		return
	}
	start := utf8.RuneCountInString(st.Text[:bIdx])
	end := start + utf8.RuneCountInString(placeholder)
	st.InsertAttachmentAnchor(id, category, label, token, badge, start, end)
}

func (d *composerAttachmentsDemo) seed(locale string) {
	if !d.Seeded {
		d.Seeded = true
		d.receipt = ui.NewSignal(0)
		d.ThresholdKey = ui.NewSignal("default")
		d.InlineAnchors = ui.NewSignal(true)
		if d.Files == nil {
			d.Files = dropzone.NewState()
		}
		d.Tree.Ref = filetree.FileRef{Root: "workspace", Source: "local"}
		d.Tree.Replace(composerAttachmentsSeedTree())
		d.resetAttachments(locale)
		return
	}
	if d.seedCurrent && locale != "" && d.SeededLocale != locale && d.LastAction == "" &&
		d.Composer.Text == d.SeededText && !d.Files.PendingAsync() {
		d.resetAttachments(locale)
	}
}

func (d *composerAttachmentsDemo) resetAttachments(locale string) {
	if d.Files == nil {
		d.Files = dropzone.NewState()
	}
	d.Composer.ClearDraft()
	d.Files.Clear()
	d.CaptureCount = 0

	imgItem, imgOK := d.Files.AddPNGBytes("latency-overview.png", composerAttachmentsChartPNG())
	fileAdded := d.Files.AddCandidates([]dropzone.Candidate{{
		Name:     "router_retry.go",
		Size:     4820,
		MIMEType: "text/x-go",
		Source:   dropzone.SourceInitial,
	}})
	snip := d.Composer.AddPastedSnippet(composerAttachmentsInitialLog)

	if d.InlineAnchors.Peek() {
		const (
			imgMark   = "\x00img\x00"
			fileMark  = "\x00file\x00"
			pasteMark = "\x00paste\x00"
		)
		d.Composer.Text = galleryText(locale, "composerAttachmentsSeedDraft", map[string]any{
			"image": imgMark,
			"file":  fileMark,
			"paste": pasteMark,
		})
		if imgOK {
			tok, badge := composerAttachmentsSeedAnchor(locale, "image")
			replaceSeedAnchor(&d.Composer, imgMark, imgItem.ID, "image", imgItem.Name, tok, badge)
		}
		if len(fileAdded) > 0 {
			tok, badge := composerAttachmentsSeedAnchor(locale, "file")
			replaceSeedAnchor(&d.Composer, fileMark, fileAdded[0].ID, "file", fileAdded[0].Name, tok, badge)
		}
		if snip.ID != "" {
			tok, badge := composerAttachmentsSeedAnchor(locale, "paste")
			replaceSeedAnchor(&d.Composer, pasteMark, snip.ID, "paste", snip.Preview, tok, badge)
		}
	}
	d.SeededLocale = locale
	d.SeededText = d.Composer.Text
	d.seedCurrent = true
}

func (d *composerAttachmentsDemo) attachmentsChanged() {
	d.seedCurrent = false
	d.receipt.Notify()
}

func (d *composerAttachmentsDemo) close() {
	d.LastEvent = composer.SubmitEvent{}
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
		d.Files = nil
	}
	d.Viewer.Close()
}

func (d *composerAttachmentsDemo) thresholds(key string) (chars, lines int) {
	switch key {
	case "compact":
		return 120, 4
	case "off":
		return -1, -1
	default:
		return 0, 0
	}
}

func renderComposerAttachments(d *composerAttachmentsDemo, compactPreview bool, onEditor func(*ui.TextAreaElement)) {
	c := ui.Current()
	locale := c.Locale()
	d.seed(locale)

	minLines, maxLines := 2, 7
	if compactPreview {
		minLines, maxLines = 1, 2
	}
	renderComposerCard := func() {
		ui.DynamicOn(d.ThresholdKey.Get, func(thresholdKey string) {
			charThreshold, lineThreshold := d.thresholds(thresholdKey)
			composer.Composer(&d.Composer, composer.Options{
				Placeholder:   prop.Str(composerAttachmentsCopy(locale, "Placeholder")),
				MinLines:      minLines,
				MaxLines:      maxLines,
				DisableExpand: compactPreview,
				OnEditor:      onEditor,
				DraftBox:      composer.DraftBoxOptions{OnSlotChange: func(int) { d.attachmentsChanged() }},
				Attachments: composer.AttachmentOptions{
					Enabled:                  prop.True,
					Files:                    d.Files,
					OnAttachmentsChange:      d.attachmentsChanged,
					ImageViewer:              &d.Viewer,
					LongPasteThreshold:       charThreshold,
					LongPasteLineThreshold:   lineThreshold,
					DisableLongPasteCollapse: prop.Flag(thresholdKey == "off"),
					InlineAnchors:            d.InlineAnchors.Get,
				},
				OnSubmit: func(ev composer.SubmitEvent) {
					defer d.receipt.Notify()
					d.LastAction = "submitted"
					// The receipt only uses line counts from the pasted cards.
					summary := make([]composer.PastedSnippet, len(ev.PastedSnippets))
					for i, sn := range ev.PastedSnippets {
						summary[i].LineCount = sn.LineCount
					}
					d.LastEvent = composer.SubmitEvent{
						Text: ev.Text, References: ev.References,
						Attachments: ev.Attachments, PastedSnippets: summary,
					}
					d.Composer.ClearDraft()
					d.Files.Clear()
				},
			}).Key("composer-attachments")
		})
	}

	stage := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(composerAttachmentsWidth))
	stage.Children(renderComposerCard)
}

func renderComposerAttachmentsFileTree(d *composerAttachmentsDemo, height func() float32) {
	c := ui.Current()
	locale := c.Locale()
	d.seed(locale)

	ui.Column().Key("composer-attachments-tree-pane").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		ui.Text(composerAttachmentsCopy(locale, "TreeDragHint")).
			Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted), style.Width(style.Fill), style.MinWidth(0))

		ui.DynamicOn(height, func(h float32) {
			filetree.FileTree(&d.Tree, filetree.Options{
				Label:             func() string { return composerAttachmentsCopy(c.Locale(), "TreeLabel") },
				Height:            h,
				FitContent:        true,
				HideHeader:        true,
				Multiple:          true,
				ReadOnly:          prop.True,
				AllowExternalDrag: prop.True,
			}).Key("composer-attachments-filetree")
		})
	})
}

func (d *composerAttachmentsDemo) feedback(locale string) string {
	if d.LastAction == "submitted" {
		names := make([]string, 0, len(d.LastEvent.Attachments))
		for _, att := range d.LastEvent.Attachments {
			names = append(names, att.Name)
		}
		for _, ref := range d.LastEvent.References {
			if ref.Trigger == composer.TriggerMention {
				if p := ref.Meta["path"]; p != "" {
					names = append(names, "@"+p)
				} else if ref.Token != "" {
					names = append(names, ref.Token)
				}
			}
		}
		nameList := strings.Join(names, ", ")
		if nameList == "" {
			nameList = composerAttachmentsCopy(locale, "None")
		}
		totalLines := 0
		for _, sn := range d.LastEvent.PastedSnippets {
			totalLines += sn.LineCount
		}
		text := strings.TrimSpace(d.LastEvent.Text)
		if text == "" {
			text = composerAttachmentsCopy(locale, "EmptyText")
		}
		return galleryText(locale, "composerAttachmentsFeedbackSubmitted", map[string]any{
			"files":    fmt.Sprint(len(d.LastEvent.Attachments)),
			"names":    nameList,
			"snippets": fmt.Sprint(len(d.LastEvent.PastedSnippets)),
			"lines":    fmt.Sprint(totalLines),
			"text":     text,
		})
	}
	fileCount := 0
	if d.Files != nil {
		fileCount = d.Files.Len()
	}
	return galleryText(locale, "composerAttachmentsFeedbackIdle", map[string]any{
		"files":    fmt.Sprint(fileCount),
		"snippets": fmt.Sprint(len(d.Composer.PastedSnippets())),
	})
}

func (d *composerAttachmentsDemo) source() string {
	return `// Imports: MyGo ui; Mila ui/composer, ui/dropzone, ui/filetree, ui/imageviewer.
// Enable AllowExternalDrag on FileTree so dragging files or folders into Composer
// inserts structured @ references with full FileRef metadata in SubmitEvent.References.

filetree.FileTree(&m.Tree, filetree.Options{
    Multiple:          true,
    ReadOnly:          prop.True,
    AllowExternalDrag: prop.True,
}).Key("workspace-tree")

composer.Composer(&m.Composer, composer.Options{
    Attachments: composer.AttachmentOptions{
        Enabled:       prop.True,
        Files:         m.Files,
        ImageViewer:   &m.Viewer,
        InlineAnchors: prop.True,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        // ev.References preserves @ file mentions (including Meta["path"] and source)
        // as well as inline attachment anchors.
        m.sendTurn(ev.Text, ev.Attachments, ev.PastedSnippets, ev.References)
        m.Composer.ClearDraft()
        m.Files.Clear()
    },
}).Key("chat-composer")`
}

func (s *State) composerAttachmentsSections() documentDetail {
	d := &s.Composers.AttachmentsForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.AttachmentsModule
	}
	d.seed(s.locale)
	return documentDetail{
		Stages: []documentStage{{
			ID:              "usage",
			Title:           composerAttachmentsCopy(s.locale, "Title"),
			OriginalSizeKey: "composer-original-size",
			Preview: func(_ float32) {
				c := ui.Current()

				wide := ui.NewMemo(func() bool { return c.Size().Get().Width >= 960 })
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Dynamic(func() style.Attr {
					if wide.Get() {
						return style.Of(style.Direction(style.Horizontal), style.MaxWidth(940), style.Align(style.Start), style.Gap(14))
					}
					return style.Of(style.MaxWidth(composerAttachmentsWidth), style.Gap(10))
				})).Children(func() {
					ui.Column().Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
						if wide.Get() {
							return style.Width(236)
						}
						return style.Width(style.Fill)
					})).Children(func() {
						renderComposerAttachmentsFileTree(d, func() float32 {
							if wide.Get() {
								return 200
							}
							return 148
						})
					})
					ui.Column().Style(style.MinWidth(0), style.Dynamic(func() style.Attr {
						if wide.Get() {
							return style.Grow(1)
						}
						return style.Width(style.Fill)
					})).Children(func() { renderComposerAttachments(d, false, nil) })
				})
			},
			Settings: func() {
				c := ui.Current()
				locale := c.Locale()

				ui.Column().Key("attachment-actions").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					ui.Text(composerAttachmentsCopy(locale, "ActionsLabel")).
						Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
						composerAction(button.Button(composerAttachmentsCopy(locale, "InsertImage"), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key("insert-image"), func() {
							defer d.receipt.Notify()
							d.CaptureCount++
							name := fmt.Sprintf("capture-%02d.png", d.CaptureCount)
							if item, ok := d.Files.AddPNGBytes(name, composerAttachmentsChartPNG()); ok && d.InlineAnchors.Get() {
								d.Composer.QueueAttachmentAnchor(item.ID, "image", item.Name)
							}
						})

						composerAction(button.Button(composerAttachmentsCopy(locale, "InsertLog"), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key("insert-log"), func() {
							defer d.attachmentsChanged()
							sn := d.Composer.AddPastedSnippet(composerAttachmentsExtraLog)
							if d.InlineAnchors.Peek() {
								d.Composer.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
							}
						})

						composerAction(button.Button(composerAttachmentsCopy(locale, "Reset"), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key("reset-attachments"), func() {
							defer d.receipt.Notify()
							d.LastAction = ""
							d.LastEvent = composer.SubmitEvent{}
							d.resetAttachments(locale)
						})

						composerAction(button.Button(composerAttachmentsCopy(locale, "Clear"), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key("clear-attachments"), func() {
							defer d.receipt.Notify()
							d.Composer.ClearAttachments(d.Files)
							d.CaptureCount = 0
						})

						composerAction(button.Button(composerAttachmentsCopy(locale, "ClearAll"), button.Options{
							Style: button.Style{Size: button.Small},
						}).Key("clear-all"), func() {
							defer d.receipt.Notify()
							d.LastAction = ""
							d.LastEvent = composer.SubmitEvent{}
							d.Composer.ClearDraft()
							d.Files.Clear()
							d.CaptureCount = 0
						})
					})
				})

				ui.Row().Key("inline-anchors-toggle").Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8)).Children(func() {
					toggle.Switch(d.InlineAnchors, toggle.SwitchOptions{
						Label: prop.Str(composerAttachmentsCopy(locale, "AnchorToggle")),
					})

					ui.Text(composerAttachmentsCopy(locale, "AnchorToggle")).
						Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
				})

				ui.Column().Key("threshold-mode").Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
					ui.Text(composerAttachmentsCopy(locale, "ThresholdLabel")).
						Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
					segmented.Segmented(d.ThresholdKey, []segmented.SegmentOption{
						{ID: "default", Label: composerAttachmentsCopy(locale, "ThresholdDefault")},
						{ID: "compact", Label: composerAttachmentsCopy(locale, "ThresholdCompact")},
						{ID: "off", Label: composerAttachmentsCopy(locale, "ThresholdOff")},
					}, segmented.Options{
						Label: prop.Str(composerAttachmentsCopy(locale, "ThresholdLabel")),
						Size:  button.Small,
					})
				})
			},
			Feedback: func() {
				c := ui.Current()

				ui.Text(func() string { d.receipt.Get(); return d.feedback(c.Locale()) }).
					Role(ui.RoleStatus).Style(composerCaptionSize(), style.TextColor(style.Palette.TextMuted))
			},
		}},
		Code: d.source(),
	}
}

func composerAttachmentsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            745,
		ID:               composerAttachmentsID,
		Name:             composerAttachmentsCopy("zh-Hans", "Title"),
		ShortName:        composerAttachmentsCopy("zh-Hans", "Title"),
		Purpose:          composerAttachmentsCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "AI 输入框",
		Category:         "AI 输入",
		Topic:            "composer",
		Guide:            "composer",
		sourceFile:       "composer_attachments.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.composerAttachmentsSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.composerAttachmentsSections(), d.ContentWidth)
		},
	}
}
