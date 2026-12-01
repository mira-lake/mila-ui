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

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	ThresholdKey  string
	InlineAnchors bool
	CaptureCount  int
	LastAction    string
	LastEvent     composer.SubmitEvent
	Seeded        bool
	SeededLocale  string
	SeededText    string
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
		d.ThresholdKey = "default"
		d.InlineAnchors = true
		if d.Files == nil {
			d.Files = dropzone.NewState()
		}
		d.Tree.Ref = filetree.FileRef{Root: "workspace", Source: "local"}
		d.Tree.Replace(composerAttachmentsSeedTree())
		d.resetAttachments(locale)
		return
	}
	if locale != "" && d.SeededLocale != locale && d.LastAction == "" && d.Composer.Text == d.SeededText {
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

	if d.InlineAnchors {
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
}

func (d *composerAttachmentsDemo) close() {
	d.Composer.Close()
	if d.Files != nil {
		d.Files.Close()
		d.Files = nil
	}
	d.Viewer.Close()
}

func (d *composerAttachmentsDemo) thresholds() (chars, lines int) {
	switch d.ThresholdKey {
	case "compact":
		return 120, 4
	case "off":
		return -1, -1
	default:
		return 0, 0
	}
}

func renderComposerAttachments(c *ui.Context, d *composerAttachmentsDemo, compactPreview bool, onEditor func(ui.Element)) {
	locale := c.Locale()
	d.seed(locale)

	minLines, maxLines := 2, 7
	if compactPreview {
		minLines, maxLines = 1, 2
	}
	charThreshold, lineThreshold := d.thresholds()

	renderComposerCard := func() {
		c.Key("composer-attachments")
		composer.Composer(c, &d.Composer, composer.Options{
			Placeholder:   composerAttachmentsCopy(locale, "Placeholder"),
			MinLines:      minLines,
			MaxLines:      maxLines,
			DisableExpand: compactPreview,
			OnEditor:      onEditor,
			Attachments: composer.AttachmentOptions{
				Enabled:                  true,
				Files:                    d.Files,
				ImageViewer:              &d.Viewer,
				LongPasteThreshold:       charThreshold,
				LongPasteLineThreshold:   lineThreshold,
				DisableLongPasteCollapse: d.ThresholdKey == "off",
				InlineAnchors:            d.InlineAnchors,
			},
			OnSubmit: func(ev composer.SubmitEvent) {
				d.LastAction = "submitted"
				d.LastEvent = ev
				d.Composer.ClearDraft()
				d.Files.Clear()
			},
		})
	}

	stage := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(composerAttachmentsWidth)
	stage.Children(renderComposerCard)
}

func renderComposerAttachmentsFileTree(c *ui.Context, d *composerAttachmentsDemo, height float32) {
	locale := c.Locale()
	d.seed(locale)
	c.Key("composer-attachments-tree-pane")
	ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
		ui.Text(c, composerAttachmentsCopy(locale, "TreeDragHint")).
			FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).FillWidth().MinWidth(0)
		c.Key("composer-attachments-filetree")
		filetree.FileTree(c, &d.Tree, filetree.Options{
			Label:             composerAttachmentsCopy(locale, "TreeLabel"),
			Height:            height,
			FitContent:        true,
			HideHeader:        true,
			Multiple:          true,
			ReadOnly:          true,
			AllowExternalDrag: true,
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
c.Key("workspace-tree")
filetree.FileTree(c, &m.Tree, filetree.Options{
    Multiple:          true,
    ReadOnly:          true,
    AllowExternalDrag: true,
})

c.Key("chat-composer")
composer.Composer(c, &m.Composer, composer.Options{
    Attachments: composer.AttachmentOptions{
        Enabled:       true,
        Files:         m.Files,
        ImageViewer:   &m.Viewer,
        InlineAnchors: true,
    },
    OnSubmit: func(ev composer.SubmitEvent) {
        // ev.References preserves @ file mentions (including Meta["path"] and source)
        // as well as inline attachment anchors.
        m.sendTurn(ev.Text, ev.Attachments, ev.PastedSnippets, ev.References)
        m.Composer.ClearDraft()
        m.Files.Clear()
    },
})`
}

func (s *State) composerAttachmentsSections() []documentSection {
	d := &s.Composers.AttachmentsForm
	if s.Browser.ModuleStageOnly {
		d = &s.Composers.AttachmentsModule
	}
	d.seed(s.locale)
	return []documentSection{
		{ID: "usage", Title: composerAttachmentsCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, composerAttachmentsCopy(c.Locale(), "Description")).
					FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
				if s.ComponentsOnly && s.Mode == "" {
					s.originalSizeAction(c, "composer-original-size")
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:    composerAttachmentsID,
				Label: composerAttachmentsCopy(c.Locale(), "Title"),
				Code:  code,
				Preview: func() {
					winW, _ := c.Size()
					if winW >= 960 {
						ui.Row(c).FillWidth().MinWidth(0).MaxWidth(940).AlignItems(ui.Start).Gap(14).Children(func() {
							ui.Box(c).Width(236).Shrink(0).Children(func() {
								renderComposerAttachmentsFileTree(c, d, 200)
							})
							ui.Column(c).Grow(1).MinWidth(0).Children(func() {
								renderComposerAttachments(c, d, false, nil)
							})
						})
					} else {
						ui.Column(c).FillWidth().MinWidth(0).MaxWidth(composerAttachmentsWidth).Gap(10).Children(func() {
							renderComposerAttachmentsFileTree(c, d, 148)
							renderComposerAttachments(c, d, false, nil)
						})
					}
				},
				Settings: func() {
					locale := c.Locale()
					c.Key("attachment-actions")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerAttachmentsCopy(locale, "ActionsLabel")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
							c.Key("insert-image")
							button.Button(c, composerAttachmentsCopy(locale, "InsertImage"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnClick(func() {
								d.CaptureCount++
								name := fmt.Sprintf("capture-%02d.png", d.CaptureCount)
								if item, ok := d.Files.AddPNGBytes(name, composerAttachmentsChartPNG()); ok && d.InlineAnchors {
									d.Composer.QueueAttachmentAnchor(item.ID, "image", item.Name)
								}
							})

							c.Key("insert-log")
							button.Button(c, composerAttachmentsCopy(locale, "InsertLog"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnClick(func() {
								sn := d.Composer.AddPastedSnippet(composerAttachmentsExtraLog)
								if d.InlineAnchors {
									d.Composer.QueueAttachmentAnchor(sn.ID, "paste", sn.Preview)
								}
							})

							c.Key("reset-attachments")
							button.Button(c, composerAttachmentsCopy(locale, "Reset"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnClick(func() {
								d.LastAction = ""
								d.resetAttachments(locale)
							})

							c.Key("clear-attachments")
							button.Button(c, composerAttachmentsCopy(locale, "Clear"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnClick(func() {
								d.Composer.ClearAttachments(d.Files)
								d.CaptureCount = 0
							})

							c.Key("clear-all")
							button.Button(c, composerAttachmentsCopy(locale, "ClearAll"), button.Options{
								Style: button.Style{Size: button.Small},
							}).OnClick(func() {
								d.LastAction = ""
								d.Composer.ClearDraft()
								d.Files.Clear()
								d.CaptureCount = 0
							})
						})
					})

					c.Key("inline-anchors-toggle")
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						toggle.Switch(c, &d.InlineAnchors, toggle.SwitchOptions{
							Label: composerAttachmentsCopy(locale, "AnchorToggle"),
						})
						ui.Text(c, composerAttachmentsCopy(locale, "AnchorToggle")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
					})

					c.Key("threshold-mode")
					ui.Column(c).FillWidth().Gap(6).Children(func() {
						ui.Text(c, composerAttachmentsCopy(locale, "ThresholdLabel")).
							FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
						segmented.Segmented(c, &d.ThresholdKey, []segmented.SegmentOption{
							{ID: "default", Label: composerAttachmentsCopy(locale, "ThresholdDefault")},
							{ID: "compact", Label: composerAttachmentsCopy(locale, "ThresholdCompact")},
							{ID: "off", Label: composerAttachmentsCopy(locale, "ThresholdOff")},
						}, segmented.Options{
							Label:    composerAttachmentsCopy(locale, "ThresholdLabel"),
							Size:     button.Small,
							OnChange: func(string) { c.After(0) },
						})
					})
				},
				Feedback: func() {
					ui.Text(c, d.feedback(c.Locale())).
						Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				},
			})
		}},
		{ID: "contract", Title: composerAttachmentsCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, composerAttachmentsCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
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
		sourceFile:       "composer_attachments.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.composerAttachmentsSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.composerAttachmentsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
