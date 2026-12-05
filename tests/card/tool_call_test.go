package card_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestToolCallMotionIsConfinedToTheRunningOutlineAndMark(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		busy := true
		builds := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Padding(12).Children(func() {
				card.ToolCall(c, nil, card.ToolCallOptions{Name: "Read", Summary: "report.txt", Busy: busy, Succeeded: !busy})
			})
		}, 420, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
		image := tt.Image()
		before := bytes.Clone(image.Pix)
		beforeBuilds := builds
		edgeChanged := false
		interiorChanged := false
		// Sample across one full 3600ms outline orbit so wall-clock start phase
		// never leaves both samples on the opposite edge of the card.
		for step := 0; step < 4; step++ {
			tt.Advance(900 * time.Millisecond)
			image = tt.Image()
			for y := 11; y < 15; y++ {
				i := image.PixOffset(24, y)
				j := image.PixOffset(390, y)
				edgeChanged = edgeChanged || !bytes.Equal(before[i:j], image.Pix[i:j])
			}
			i := image.PixOffset(200, 26)
			interiorChanged = interiorChanged || !bytes.Equal(before[i:i+4], image.Pix[i:i+4])
		}
		if edgeChanged == reduced || interiorChanged || builds != beforeBuilds {
			t.Fatalf("reduced=%v edge changed=%v interior changed=%v view builds=%d, expected %d", reduced, edgeChanged, interiorChanged, builds, beforeBuilds)
		}
		busy = false
		tt.Frame()
		if !reduced {
			// Allow the brief running->succeeded status handoff to settle.
			tt.Advance(800 * time.Millisecond)
		}
		still := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if !bytes.Equal(still, tt.Image().Pix) || tt.FramePending() {
			t.Fatal("completed card continued animating")
		}
	}
}

func TestToolCallExpandedOutputStaysStillDuringExecution(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolCall(c, &open, card.ToolCallOptions{Name: "Run", Summary: "go test", Status: "Running", Busy: true,
				Detail: func() { ui.Text(c, "Output").Height(100) },
			})
		})
	}, 420, 175)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open {
		t.Fatal("keyboard did not open the running call")
	}
	tt.Advance(220 * time.Millisecond)
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(900 * time.Millisecond)
	after := tt.Image()
	cut := after.PixOffset(0, 48)
	if !bytes.Equal(before[cut:], after.Pix[cut:]) || bytes.Equal(before[:cut], after.Pix[:cut]) {
		t.Fatal("activity should be visible only in the running header")
	}
}

func TestRetryFieldLivesAcrossTheHeaderUntilTheWaitEnds(t *testing.T) {
	for _, open := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			busy, builds := false, 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				ui.Column(c).Fill().Padding(12).Children(func() {
					card.ToolCall(c, &open, card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Status: "Retrying", HideStatusText: true, Busy: busy, RetryField: true,
						Detail: func() { ui.Text(c, "HTTP 503").Height(60) }})
				})
			}, 320, 130, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
			header, ok := tt.Find("Retry Attempt 2 Retrying")
			if !ok {
				t.Fatal("missing retry header")
			}
			rest := bytes.Clone(tt.Image().Pix)
			busy = true
			tt.Frame()
			first := bytes.Clone(tt.Image().Pix)
			busyBuilds := builds
			// Sample the interior above and below the glyphs, clear of the border
			// and spinner. The wave should reach every third of the header.
			var changed [2][3]bool
			for range 10 {
				tt.Advance(400 * time.Millisecond)
				frame := tt.Image()
				for row, y := range []int{int(header.Y) + 3, int(header.Y+header.H) - 5} {
					for col := range 3 {
						x := int(header.X + header.W*(float32(col)+.5)/3)
						textured := false
						for dy := range 2 {
							i, j := frame.PixOffset(x-6, y+dy), frame.PixOffset(x+6, y+dy)
							textured = textured || !bytes.Equal(first[i:j], rest[i:j])
							changed[row][col] = changed[row][col] || !bytes.Equal(first[i:j], frame.Pix[i:j])
						}
						if !textured {
							t.Fatalf("missing retry texture at row %d, column %d", row, col)
						}
					}
				}
				cut := frame.PixOffset(0, int(header.Y+header.H)+1)
				if !bytes.Equal(rest[cut:], frame.Pix[cut:]) {
					t.Fatal("retry field painted below the header")
				}
			}
			for _, row := range changed {
				for _, moved := range row {
					if moved == reduced {
						t.Fatalf("open=%t reduced=%t, interior motion %v", open, reduced, changed)
					}
				}
			}
			if builds != busyBuilds {
				t.Fatal("animating rebuilt the view")
			}
			busy = false
			tt.Frame()
			tt.Advance(2 * time.Second)
			if tt.FramePending() || !bytes.Equal(rest, tt.Image().Pix) {
				t.Fatal("retry field did not settle")
			}
		}
	}
}

func TestRecapBeamStaysAtTheBottomOfTheGeneratingHeader(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		var reading card.RecapState
		busy := true
		builds := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			builds++
			ui.Column(c).Fill().Padding(12).Children(func() {
				card.Recap(c, &reading, card.ToolCallOptions{Name: "/recap", Summary: "Codex", Busy: busy})
			})
		}, 420, 80, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
		row, ok := tt.Find("/recap Codex")
		if !ok {
			t.Fatal("missing header")
		}
		first := bytes.Clone(tt.Image().Pix)
		buildCount := builds
		bottom := int(row.Y + row.H)
		moved := false
		for range 9 {
			tt.Advance(400 * time.Millisecond)
			frame := tt.Image()
			for y := int(row.Y) + 1; y < bottom; y++ {
				i, j := frame.PixOffset(50, y), frame.PixOffset(337, y)
				changed := !bytes.Equal(first[i:j], frame.Pix[i:j])
				if changed && y < bottom-3 {
					t.Fatal("beam entered the reading surface")
				}
				moved = moved || changed
			}
		}
		if reduced == moved || builds != buildCount {
			t.Fatalf("reduced=%t moving=%t builds=%d want %d", reduced, moved, builds, buildCount)
		}
		busy = false
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FramePending() {
			t.Fatal("settled recap kept requesting frames")
		}
	}
}

func TestToolCallIconColorTintsRestingIconsOnly(t *testing.T) {
	var cur card.ToolCallOptions
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			card.ToolCall(c, nil, cur)
		})
	}, 360, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	render := func(o card.ToolCallOptions) []byte {
		cur = o
		tt.Frame()
		return bytes.Clone(tt.Image().Pix)
	}
	tint := card.ToolIconColor(ui.LightTheme(), card.ToolIconExecute)
	if tint.A == 0 || card.ToolIconColor(ui.LightTheme(), card.ToolIconNeutral).A != 0 {
		t.Fatal("unexpected ToolIconColor zero/non-zero behavior")
	}
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(ui.LightTheme())
		if got := card.ToolIconTint(c, card.ToolIconExecute, theme.TintAmount(0)); got != theme.TokensOf(c).Text.Tertiary {
			t.Fatalf("zero intensity should return tertiary ink, got %v", got)
		}
		if got := card.ToolIconTint(c, card.ToolIconExecute, theme.TintAmount(1.5)); got != tint {
			t.Fatalf("intensity >= 1 should clamp to ToolIconColor, got %v want %v", got, tint)
		}
		mid := card.ToolIconTint(c, card.ToolIconExecute, theme.TintAmount(0.5))
		if mid.A == 0 || mid == tint || mid == theme.TokensOf(c).Text.Tertiary {
			t.Fatalf("intermediate intensity should blend between tertiary ink and the base tone, got %v", mid)
		}
	}, 40, 40)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			seen := map[ui.Color]bool{}
			tones := card.ToolIconTones()
			if len(tones) != 8 {
				t.Fatalf("expected 8 curated tones, got %d", len(tones))
			}
			for _, tone := range tones {
				col := card.ToolIconColor(appearance.Theme, tone)
				if col.A == 0 || seen[col] {
					t.Fatalf("mode=%v highContrast=%v tone=%v produced duplicate or empty color %v", mode, highContrast, tone, col)
				}
				seen[col] = true
			}
		}
	}
	plain := render(card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), Succeeded: true})
	tinted := render(card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), IconColor: tint, Succeeded: true})
	if bytes.Equal(plain, tinted) {
		t.Fatal("resting IconColor did not change rendered icon pixels")
	}
	category := card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), IconTone: card.ToolIconExecute, IconTint: theme.TintPercent(100), Succeeded: true}
	if !bytes.Equal(render(category), tinted) {
		t.Fatal("fully saturated icon tone did not paint the category ink")
	}
	category.IconTint = theme.TintPercent(0)
	category.IconColor = tint
	if !bytes.Equal(render(category), tinted) {
		t.Fatal("explicit icon color lost priority over the category tint")
	}
	// Running cards preserve a supplied IconColor by default and switch to the
	// info running accent when BusyIconAccent is enabled (or IconColor is zero).
	busyPlain := render(card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), Busy: true})
	busyPreserved := render(card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), IconColor: tint, Busy: true})
	if bytes.Equal(busyPlain, busyPreserved) {
		t.Fatal("running card with IconColor should preserve its category tint by default")
	}
	busyAccent := render(card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), IconColor: tint, Busy: true, BusyIconAccent: true})
	if !bytes.Equal(busyPlain, busyAccent) {
		t.Fatal("BusyIconAccent should override IconColor with the info running accent")
	}
	for _, tc := range []struct {
		name string
		o    card.ToolCallOptions
	}{
		{"attention", card.ToolCallOptions{Name: "Permission", Summary: "notes.md", Icon: icons.Shield(), Attention: true}},
		{"failed", card.ToolCallOptions{Name: "Command", Summary: "go test", Icon: icons.Terminal(), Failed: true}},
	} {
		withTint := tc.o
		withTint.IconColor = tint
		if !bytes.Equal(render(tc.o), render(withTint)) {
			t.Fatalf("%s state should override IconColor", tc.name)
		}
	}

	// RetryField preserves its dedicated neutral wait icon treatment regardless
	// of IconColor or BusyIconAccent.
	retryNeutral := render(card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Icon: icons.RotateCw(), Busy: true, RetryField: true})
	retryTinted := render(card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Icon: icons.RotateCw(), IconColor: tint, Busy: true, RetryField: true})
	retryAccent := render(card.ToolCallOptions{Name: "Retry", Summary: "Attempt 2", Icon: icons.RotateCw(), IconColor: tint, Busy: true, RetryField: true, BusyIconAccent: true})
	if !bytes.Equal(retryNeutral, retryTinted) || !bytes.Equal(retryNeutral, retryAccent) {
		t.Fatal("RetryField should keep its dedicated neutral icon treatment regardless of IconColor or BusyIconAccent")
	}

	// Collapsed busy ToolGroup headers honor IconColor by default and switch to
	// the info accent with BusyIconAccent; expanded ToolGroup headers yield
	// running visuals to their visible child rows.
	renderGroupIcon := func(openGroup, accent bool, color ui.Color) []byte {
		state := card.ToolGroupState{}
		var out []byte
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(ui.LightTheme())
			ui.Column(c).Fill().Background(c.Theme().Background).Padding(12).Children(func() {
				card.ToolGroup(c.Key("grp"), &state, card.ToolGroupOptions{
					FollowingText: !openGroup,
					Header: card.ToolCallOptions{
						Name:           "Tools",
						Summary:        "1 call",
						Icon:           icons.Layers(),
						IconColor:      color,
						Busy:           true,
						BusyIconAccent: accent,
						HideStatusText: true,
					},
					Rows: func() {
						card.ToolCall(c.Key("child"), nil, card.ToolCallOptions{
							Name: "Command", Summary: "go test", Icon: icons.Terminal(), Busy: true,
						})
					},
				})
			})
		}, 280, 140)
		head, ok := tt.Find("Tools 1 call")
		if !ok {
			t.Fatal("missing ToolGroup header")
		}
		left := int(head.X) + 8
		top := int(head.Y + (head.H-14)/2 - 1)
		out = regionPixels(tt, left, top, left+18, top+16)
		return out
	}
	groupCollapsedMono := renderGroupIcon(false, false, ui.Color{})
	groupCollapsedTinted := renderGroupIcon(false, false, tint)
	groupCollapsedAccent := renderGroupIcon(false, true, tint)
	if bytes.Equal(groupCollapsedMono, groupCollapsedTinted) {
		t.Fatal("collapsed busy ToolGroup header should preserve IconColor by default")
	}
	if !bytes.Equal(groupCollapsedMono, groupCollapsedAccent) {
		t.Fatal("collapsed busy ToolGroup header should switch to info accent when BusyIconAccent is true")
	}
	groupOpenTinted := renderGroupIcon(true, false, tint)
	groupOpenAccent := renderGroupIcon(true, true, tint)
	if !bytes.Equal(groupOpenTinted, groupOpenAccent) {
		t.Fatal("expanded ToolGroup header should suppress running icon override while child rows own active chrome")
	}
}

func TestToolCallStylesFrameSettledAndActiveStates(t *testing.T) {
	var cur card.ToolCallOptions
	ttt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.DarkTheme())
		ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(12).Children(func() {
			card.ToolCall(c, nil, cur)
		})
	}, 360, 72, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	render := func(o card.ToolCallOptions) []byte {
		cur = o
		ttt.Frame()
		return bytes.Clone(ttt.Image().Pix)
	}
	quiet := render(card.ToolCallOptions{Style: card.ToolCallQuiet, Name: "Read", Summary: "main.go", Icon: icons.FileText(), Succeeded: true})
	soft := render(card.ToolCallOptions{Style: card.ToolCallSoft, Name: "Read", Summary: "main.go", Icon: icons.FileText(), Succeeded: true})
	outlined := render(card.ToolCallOptions{Style: card.ToolCallOutlined, Name: "Read", Summary: "main.go", Icon: icons.FileText(), Succeeded: true})
	if bytes.Equal(quiet, soft) || bytes.Equal(quiet, outlined) || bytes.Equal(soft, outlined) {
		t.Fatal("ToolCallQuiet, ToolCallSoft and ToolCallOutlined should produce distinct resting surfaces")
	}
	// Quiet settled rows should blend seamlessly with the canvas along their top border edge.
	cur = card.ToolCallOptions{Style: card.ToolCallQuiet, Name: "Read", Summary: "main.go", Icon: icons.FileText(), Succeeded: true}
	ttt.Frame()
	img := ttt.Image()
	bg := img.RGBAAt(4, 4)
	if img.RGBAAt(180, 12) != bg {
		t.Fatalf("ToolCallQuiet settled row painted a resting top border: got %v want bg %v", img.RGBAAt(180, 12), bg)
	}
	// Active/failed states must still paint a frame even under ToolCallQuiet.
	cur = card.ToolCallOptions{Style: card.ToolCallQuiet, Name: "Command", Summary: "go test", Icon: icons.Terminal(), Failed: true}
	ttt.Frame()
	if ttt.Image().RGBAAt(180, 12) == bg {
		t.Fatal("failed ToolCallQuiet row lost its resting frame")
	}
}

func TestToolCallDisclosureTransitionAndEscape(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		firstOpen, secondOpen := false, true
		copies := 0
		tt := ui.NewTesterWith(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				card.ToolCall(c.Key("first"), &firstOpen, card.ToolCallOptions{
					Style: card.ToolCallOutlined, Name: "Read", Summary: "first.go", Status: "Done", Succeeded: true,
					Detail: func() { ui.Button(c.Key("inner-first"), "Copy first").OnClick(func() { copies++ }) },
				})
				card.ToolCall(c.Key("second"), &secondOpen, card.ToolCallOptions{
					Style: card.ToolCallOutlined, Name: "Edit", Summary: "second.go", Status: "Done", Succeeded: true,
					Detail: func() { ui.Button(c.Key("inner-second"), "Copy second") },
				})
			})
		}, 420, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})

		const firstHead = "Read first.go Done"
		if err := tt.Click(firstHead); err != nil {
			t.Fatal(err)
		}
		if !firstOpen {
			t.Fatal("clicking first card did not open it")
		}
		btn, ok := tt.Find("Copy first")
		if !ok {
			t.Fatal("missing inner button right after opening ToolCall")
		}
		cropDetail := func() []byte {
			im := tt.Image()
			y0, y1 := max(0, int(btn.Y)-4), min(im.Rect.Dy(), int(btn.Y+btn.H)+4)
			return bytes.Clone(im.Pix[y0*im.Stride : y1*im.Stride])
		}
		atOpen := cropDetail()
		if reduced {
			if tt.FramePending() {
				t.Fatal("reduced motion scheduled enter frames on ToolCall disclosure")
			}
			tt.Advance(220 * time.Millisecond)
			if !bytes.Equal(atOpen, cropDetail()) {
				t.Fatal("reduced motion animated ToolCall detail pixels")
			}
		} else {
			tt.Advance(50 * time.Millisecond)
			mid := cropDetail()
			tt.Advance(200 * time.Millisecond)
			settled := cropDetail()
			if bytes.Equal(atOpen, mid) || bytes.Equal(mid, settled) {
				t.Fatal("ToolCall detail 160 ms enter transition did not animate between frame 0, mid-frame and settled")
			}
			if tt.FramePending() {
				t.Fatal("ToolCall disclosure did not settle after enter transition")
			}
		}

		// Focus inside first card and press Escape: only first card folds and focus returns to its header.
		if err := tt.Click("Copy first"); err != nil {
			t.Fatal(err)
		}
		if copies != 1 {
			t.Fatalf("Copy first clicks = %d, want 1", copies)
		}
		tt.Key(0, ui.KeyEscape)
		if firstOpen {
			t.Fatal("Escape did not fold the focused ToolCall")
		}
		if !secondOpen {
			t.Fatal("Escape folded an unrelated sibling ToolCall")
		}
		if !tt.Focused(firstHead) {
			t.Fatal("Escape did not return focus to the folded ToolCall header")
		}

		// Reopen and click the inner button immediately at t=0 without waiting for the transition.
		if err := tt.Click(firstHead); err != nil {
			t.Fatal(err)
		}
		if err := tt.Click("Copy first"); err != nil {
			t.Fatalf("immediate click at t=0 failed during ToolCall enter transition: %v", err)
		}
		if copies != 2 {
			t.Fatalf("immediate click did not fire OnClick: copies=%d", copies)
		}
	}
}

func TestToolCallSummaryTargetDiffStatsAndTrailingAction(t *testing.T) {
	open := false
	openedFile, openedDiff := 0, 0
	const (
		disclosureLabel = "Edit VERSION-PLAN.md Done 0.2 s"
		openFileLabel   = "Open VERSION-PLAN.md"
		openDiffLabel   = "Open diff"
	)
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.DarkTheme())
		ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(12).Gap(8).Children(func() {
			card.ToolCall(c.Key("plain"), nil, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Search", NameWidth: 84, Summary: "plain.go",
				Icon: icons.Search(), Status: "Done", Elapsed: "0.1 s", Succeeded: true,
			})
			card.ToolCall(c.Key("edit"), &open, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 84, Summary: "VERSION-PLAN.md",
				OpenSummaryLabel: openFileLabel,
				OnOpenSummary:    func() { openedFile++ },
				DiffStats:        &card.ToolCallDiffStats{Added: 24, Deleted: 3},
				TrailingAction: &card.ToolCallAction{
					Icon: icons.FileDiff(), Label: openDiffLabel, Tooltip: openDiffLabel,
					OnClick: func() { openedDiff++ },
				},
				Icon: icons.FilePenLine(), Status: "Done", Elapsed: "0.2 s", Succeeded: true,
				Detail: func() { ui.Button(c.Key("inner"), "Inspect hunk") },
			})
		})
	}, 520, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Clickable summary starts at the exact same X column as an adjacent plain summary.
	plainSummary, ok := tt.Find("plain.go")
	if !ok {
		t.Fatal("missing plain summary")
	}
	fileLink, ok := tt.AccessByRole(ui.RoleButton, openFileLabel)
	if !ok {
		t.Fatal("missing clickable summary button")
	}
	if fileLink.Bounds.X != plainSummary.X {
		t.Fatalf("clickable summary X=%.1f does not align with plain summary X=%.1f", fileLink.Bounds.X, plainSummary.X)
	}
	addedRect, ok1 := tt.Find("+24")
	deletedRect, ok2 := tt.Find("−3")
	diffBtn, ok3 := tt.AccessByRole(ui.RoleButton, openDiffLabel)
	elapsedRect, ok4 := tt.Find("0.2 s")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("missing elements: +24=%v −3=%v diffBtn=%v elapsed=%v", ok1, ok2, ok3, ok4)
	}
	// Diff stats sit immediately after the filename, before the trailing clock and in-place trailing action.
	if addedRect.X <= fileLink.Bounds.X+fileLink.Bounds.W || deletedRect.X <= addedRect.X+addedRect.W {
		t.Fatalf("diff stats out of order: file=%v +24=%v −3=%v", fileLink.Bounds, addedRect, deletedRect)
	}
	if diffBtn.Bounds.X <= elapsedRect.X+elapsedRect.W {
		t.Fatalf("trailing action should sit at the tail after elapsed/status: elapsed=%v diffBtn=%v", elapsedRect, diffBtn.Bounds)
	}

	// Moving pointer across the header, filename, and trailing button must never shift any bounds.
	snapshot := []ui.Rect{fileLink.Bounds, addedRect, deletedRect, elapsedRect, diffBtn.Bounds}
	for _, pt := range [][2]float32{
		{fileLink.Bounds.X + 8, fileLink.Bounds.Y + fileLink.Bounds.H/2},
		{addedRect.X + 4, addedRect.Y + addedRect.H/2},
		{diffBtn.Bounds.X + diffBtn.Bounds.W/2, diffBtn.Bounds.Y + diffBtn.Bounds.H/2},
	} {
		tt.Move(pt[0], pt[1])
		tt.Frame()
		f2, _ := tt.AccessByRole(ui.RoleButton, openFileLabel)
		a2, _ := tt.Find("+24")
		d2, _ := tt.Find("−3")
		e2, _ := tt.Find("0.2 s")
		b2, _ := tt.AccessByRole(ui.RoleButton, openDiffLabel)
		after := []ui.Rect{f2.Bounds, a2, d2, e2, b2.Bounds}
		for i := range snapshot {
			if snapshot[i] != after[i] {
				t.Fatalf("hover shifted layout at element %d: before=%v after=%v", i, snapshot[i], after[i])
			}
		}
	}

	// Clicking the filename opens the source file without toggling disclosure.
	if err := tt.Click(openFileLabel); err != nil {
		t.Fatal(err)
	}
	if openedFile != 1 || openedDiff != 0 || open {
		t.Fatalf("filename click: openedFile=%d openedDiff=%d open=%v", openedFile, openedDiff, open)
	}

	// Clicking the in-place trailing action opens the diff without toggling disclosure.
	if err := tt.Click(openDiffLabel); err != nil {
		t.Fatal(err)
	}
	if openedFile != 1 || openedDiff != 1 || open {
		t.Fatalf("trailing button click: openedFile=%d openedDiff=%d open=%v", openedFile, openedDiff, open)
	}

	// Clicking passive regions (tool name, read-only diff stats, empty space) toggles disclosure only.
	nameRect, ok := tt.Find("Edit")
	if !ok {
		t.Fatal("missing Edit name")
	}
	tt.ClickAt(nameRect.X+nameRect.W/2, nameRect.Y+nameRect.H/2)
	if !open || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking tool name failed to open disclosure cleanly: open=%v file=%d diff=%d", open, openedFile, openedDiff)
	}
	tt.ClickAt(addedRect.X+addedRect.W/2, addedRect.Y+addedRect.H/2)
	if open || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking read-only +24 stat should toggle disclosure, not trigger actions: open=%v file=%d diff=%d", open, openedFile, openedDiff)
	}
	tt.ClickAt(deletedRect.X+deletedRect.W+24, deletedRect.Y+deletedRect.H/2)
	if !open || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking blank header space should toggle disclosure: open=%v file=%d diff=%d", open, openedFile, openedDiff)
	}

	// Escape inside expanded detail folds the card and returns focus to the disclosure trigger.
	if err := tt.Click("Inspect hunk"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open || !tt.Focused(disclosureLabel) {
		t.Fatalf("Escape should fold and return focus to disclosure: open=%v focused=%v", open, tt.Focused(disclosureLabel))
	}

	// Tab order: disclosure -> filename link -> trailing diff button (and Shift+Tab back).
	for _, step := range []struct {
		mods  ui.Modifiers
		label string
	}{
		{0, openFileLabel},
		{0, openDiffLabel},
		{ui.Shift, openFileLabel},
		{ui.Shift, disclosureLabel},
	} {
		tt.Key(step.mods, ui.KeyTab)
		if !tt.Focused(step.label) {
			t.Fatalf("Tab(mods=%v) expected focus on %q", step.mods, step.label)
		}
	}
}

func TestToolCallSummaryTargetAndTrailingActionNarrowAndNonExpandable(t *testing.T) {
	fileClicks, diffClicks := 0, 0
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tt := ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(black.Theme)
		ui.Column(c).Fill().Background(black.Theme.Background).Padding(8).Gap(6).Children(func() {
			card.ToolCall(c.Key("long"), nil, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 64,
				Summary:          "internal/gallery/very_long_component_filename_for_narrow_viewport.go",
				OpenSummaryLabel: "Open long file",
				OnOpenSummary:    func() { fileClicks++ },
				DiffStats:        &card.ToolCallDiffStats{Added: 128, Deleted: 0},
				TrailingAction: &card.ToolCallAction{
					Icon: icons.FileDiff(), Label: "Open long diff",
					OnClick: func() { diffClicks++ },
				},
				Icon: icons.FilePenLine(), Status: "Done", Elapsed: "0.4 s", Succeeded: true,
			})
			card.ToolCall(c.Key("zero"), nil, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 64,
				Summary:   "empty.go",
				DiffStats: &card.ToolCallDiffStats{Added: 0, Deleted: 0},
				Icon:      icons.FilePenLine(), Status: "Done", Succeeded: true,
			})
		})
	}, 320, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	if !tt.HasText("+128") || tt.HasText("−0") || tt.HasText("+0") {
		t.Fatalf("unexpected diff stats formatting: texts=%v", tt.Texts())
	}
	fileBtn, ok1 := tt.AccessByRole(ui.RoleButton, "Open long file")
	diffBtn, ok2 := tt.AccessByRole(ui.RoleButton, "Open long diff")
	addedRect, ok3 := tt.Find("+128")
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing narrow-viewport elements: file=%v diff=%v +128=%v", ok1, ok2, ok3)
	}
	if fileBtn.Bounds.X+fileBtn.Bounds.W > addedRect.X || diffBtn.Bounds.X+diffBtn.Bounds.W > 314 {
		t.Fatalf("narrow layout overflowed: file=%v +128=%v diff=%v", fileBtn.Bounds, addedRect, diffBtn.Bounds)
	}
	if err := tt.Click("Open long file"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Open long diff"); err != nil {
		t.Fatal(err)
	}
	if fileClicks != 1 || diffClicks != 1 {
		t.Fatalf("non-expandable callbacks failed: file=%d diff=%d", fileClicks, diffClicks)
	}
}

func TestInstanceReducedBusyFields(t *testing.T) {
	for _, field := range []string{"outline", "recap", "retry", "compaction"} {
		for _, grouped := range []bool{false, true} {
			for _, open := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/group=%t/open=%t", field, grouped, open), func(t *testing.T) {
					var group card.ToolGroupState
					tt := ui.NewTesterWith(func(c *ui.Context) {
						render := func() {
							card.ToolCall(c.Key("call"), &open, card.ToolCallOptions{
								Name: "Call", Busy: true, ReduceMotion: true,
								RecapBeam: field == "recap", RetryField: field == "retry", CompactionField: field == "compaction",
								Detail: func() { ui.Text(c, "Output") },
							})
						}
						if grouped {
							card.ToolGroup(c, &group, card.ToolGroupOptions{Header: card.ToolCallOptions{Name: "Group"}, Rows: render})
						} else {
							render()
						}
					}, 450, 210, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
					if !tt.HasText("Call") {
						t.Fatal("missing call")
					}
					before := bytes.Clone(tt.Image().Pix)
					tt.Advance(time.Second)
					img := tt.Image()
					// The trailing status spinner advances in discrete reduced-motion steps.
					// The rest of the header includes the outline, recap beam and pixel fields.
					for y := range img.Bounds().Dy() {
						i, j := img.PixOffset(0, y), img.PixOffset(img.Bounds().Dx()/2, y)
						if !bytes.Equal(before[i:j], img.Pix[i:j]) {
							t.Fatalf("busy field moved at y=%d", y)
						}
					}
					if tt.FramePending() {
						t.Fatal("busy field requested continuous frames")
					}
				})
			}
		}
	}
}

func TestToolCallSemanticTypographyAlignmentAndTruncation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("%v", mode), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := appearance.Tokens()
			open := false
			var groupState card.ToolGroupState
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Gap(8).Children(func() {
					card.ToolCall(c.Key("plain"), nil, card.ToolCallOptions{
						Style: card.ToolCallOutlined, Name: "Read", NameWidth: 80, Summary: "export/order.go",
						Icon: icons.FileText(), Status: "Done", Elapsed: "0.2 s", Succeeded: true,
					})
					card.ToolCall(c.Key("diff"), &open, card.ToolCallOptions{
						Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 80,
						Summary:          "ui/card/tool_call.go",
						OpenSummaryLabel: "Open tool_call.go",
						OnOpenSummary:    func() {},
						DiffStats:        &card.ToolCallDiffStats{Added: 14, Deleted: 13},
						Icon:             icons.FilePenLine(), Status: "Failed", Elapsed: "1.4 s", Failed: true,
						Detail: func() { ui.Text(c, "Details") },
					})
					card.ToolGroup(c.Key("grp"), &groupState, card.ToolGroupOptions{
						FollowingText: true,
						FailureText:   "1 failed",
						Header: card.ToolCallOptions{
							Name: "Checks", Summary: "4 calls", Icon: icons.Layers(),
							Status: "Failed", Elapsed: "2.1 s",
						},
						Rows: func() {
							card.ToolCall(c.Key("child"), nil, card.ToolCallOptions{
								Name: "Command", Summary: "go test ./tests/card", Icon: icons.Terminal(), Failed: true,
							})
						},
					})
				})
			}, 460, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			nameRect, okName := tt.Find("Edit")
			linkBtn, okLink := tt.AccessByRole(ui.RoleButton, "Open tool_call.go")
			addedRect, okAdd := tt.Find("+14")
			delRect, okDel := tt.Find("−13")
			statusRect, okStatus := tt.Find("Failed")
			elapsedRect, okElapsed := tt.Find("1.4 s")
			if !okName || !okLink || !okAdd || !okDel || !okStatus || !okElapsed {
				t.Fatalf("missing row elements: name=%v link=%v add=%v del=%v status=%v elapsed=%v",
					okName, okLink, okAdd, okDel, okStatus, okElapsed)
			}

			// Verify vertical optical centering across FontLabel name, FontCaption summary/diff,
			// and FontMicro status/elapsed within the single-line header.
			mid := func(r ui.Rect) float32 { return r.Y + r.H/2 }
			diffCenter := mid(addedRect)
			for label, r := range map[string]ui.Rect{
				"name":    nameRect,
				"link":    linkBtn.Bounds,
				"deleted": delRect,
				"status":  statusRect,
				"elapsed": elapsedRect,
			} {
				if d := mid(r) - diffCenter; d < -2 || d > 2 {
					t.Errorf("%s vertical center %.2f drifted from +14 center %.2f (delta=%.2f)", label, mid(r), diffCenter, d)
				}
			}
			// Diff stats share identical FontCaption height.
			if addedRect.H != delRect.H {
				t.Errorf("diff stats heights diverged: +14=%.2f −13=%.2f", addedRect.H, delRect.H)
			}

			// Collapsed group header badge keeps summary, separator and failure text aligned.
			grpSummary, okGS := tt.Find("4 calls")
			grpFail, okGF := tt.Find("1 failed")
			if !okGS || !okGF {
				t.Fatalf("missing group count elements: summary=%v failure=%v", okGS, okGF)
			}
			if d := mid(grpSummary) - mid(grpFail); d < -1 || d > 1 {
				t.Errorf("group badge baseline drifted: summary=%.2f failure=%.2f", mid(grpSummary), mid(grpFail))
			}

			// Verify summary typography matches the caption role and truncates
			// cleanly with an independent summary click target on narrow widths.
			summaryClicks := 0
			narrowTT := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(appearance.Theme)
				ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(8).Gap(6).Children(func() {
					ui.Text(c, "caption-ref").FontSize(theme.TokensOf(c).Typography.Caption).SingleLine()
					card.ToolCall(c.Key("narrow-edit"), &open, card.ToolCallOptions{
						Style:            card.ToolCallOutlined,
						Name:             "Edit",
						NameWidth:        56,
						Summary:          "internal/gallery/very/long/path/tool_call_narrow_summary_truncation.go",
						OpenSummaryLabel: "Open long path",
						OnOpenSummary:    func() { summaryClicks++ },
						DiffStats:        &card.ToolCallDiffStats{Added: 12, Deleted: 4},
						Icon:             icons.FilePenLine(),
						Elapsed:          "0.8 s",
					})
				})
			}, 300, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			capRef, okCap := narrowTT.Find("caption-ref")
			narrowAdd, okNA := narrowTT.Find("+12")
			narrowBtn, okNB := narrowTT.AccessByRole(ui.RoleButton, "Open long path")
			if !okCap || !okNA || !okNB {
				t.Fatalf("missing narrow elements: cap=%v add=%v btn=%v", okCap, okNA, okNB)
			}
			if narrowAdd.H != capRef.H {
				t.Errorf("summary/diff height %.2f != FontCaption reference %.2f", narrowAdd.H, capRef.H)
			}
			if narrowBtn.Bounds.X+narrowBtn.Bounds.W > narrowAdd.X+0.5 {
				t.Errorf("truncated summary button %+v overlapped diff stats %+v", narrowBtn.Bounds, narrowAdd)
			}
			if err := narrowTT.Click("Open long path"); err != nil {
				t.Fatalf("clicking truncated summary target failed: %v", err)
			}
			if summaryClicks != 1 || open {
				t.Fatalf("narrow summary click leaked card toggle: clicks=%d open=%v", summaryClicks, open)
			}
		})
	}
}

func TestToolCallSoftAttentionDistinctFromBlockingAttention(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("%v", mode), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := appearance.Tokens()
			renderCard := func(o card.ToolCallOptions) (*ui.Tester, []byte) {
				open := true
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(appearance.Theme)
					ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Children(func() {
						o.Detail = func() { ui.Text(c, "Prompt body") }
						card.ToolCall(c.Key("q"), &open, o)
					})
				}, 420, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				return tt, bytes.Clone(tt.Image().Pix)
			}

			neutralTT, _ := renderCard(card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Ask question", Summary: "Theme",
				Icon: icons.MessageCircle(), Status: "Can answer later",
			})
			softTT, softPix := renderCard(card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Ask question", Summary: "Theme",
				Icon: icons.MessageCircle(), Status: "Can answer later", SoftAttention: true,
			})
			blockTT, blockPix := renderCard(card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Ask question", Summary: "Theme",
				Icon: icons.MessageCircle(), Status: "Can answer later", Attention: true,
			})

			if bytes.Equal(softPix, blockPix) {
				t.Fatal("SoftAttention rendered identically to blocking Attention")
			}
			// Top card border and body surface of SoftAttention stay neutral (matching
			// an ordinary open card) instead of escalating to amber Warning chrome.
			if softTT.Image().RGBAAt(210, 12) != neutralTT.Image().RGBAAt(210, 12) {
				t.Fatalf("SoftAttention top border %v diverged from neutral open border %v",
					softTT.Image().RGBAAt(210, 12), neutralTT.Image().RGBAAt(210, 12))
			}
			if softTT.Image().RGBAAt(210, 12) == blockTT.Image().RGBAAt(210, 12) {
				t.Fatalf("SoftAttention top border matched blocking amber border %v", blockTT.Image().RGBAAt(210, 12))
			}
			// Trailing indicator dot distinguishes SoftAttention from an ordinary neutral idle dot.
			if bytes.Equal(neutralTT.Image().Pix, softPix) {
				t.Fatal("SoftAttention did not render a distinct subdued indicator dot")
			}
		})
	}
}

func TestToolCallNarrowCompressionPriorityAndUnclippedStatus(t *testing.T) {
	measureLabel := func(c *ui.Context, text, font string, size float32, weight int, features string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size, Weight: weight, Features: features})
		return w
	}

	t.Run("390px nested approval keeps full status badge unclipped", func(t *testing.T) {
		for _, statusText := range []string{"Approval needed", "Allowed · Once"} {
			var group card.ToolGroupState
			open := false
			var wantStatusW float32
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(ui.DarkTheme())
				wantStatusW = measureLabel(c, statusText, c.Theme().Font, theme.TokensOf(c).Typography.Micro, 500, "")
				ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(16).Children(func() {
					card.ToolGroup(c.Key("grp"), &group, card.ToolGroupOptions{
						Style:  card.ToolGroupContained,
						Header: card.ToolCallOptions{Name: "Execution", Summary: "Calls · 1", Status: "Pending", Attention: true, HideStatusText: true},
						Rows: func() {
							card.ToolCall(c.Key("perm"), &open, card.ToolCallOptions{
								Style:         card.ToolCallOutlined,
								Name:          "Permission",
								NameWidth:     96,
								Summary:       "Run a 6-line command",
								Icon:          icons.Shield(),
								Status:        statusText,
								CompactStatus: "Approve",
								Attention:     statusText == "Approval needed",
								Detail:        func() { ui.Text(c, "Details") },
							})
						},
					})
				})
			}, 390, 220, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			cardNode, okCard := tt.AccessByRole(ui.RoleDisclosure, "Permission Run a 6-line command "+statusText)
			statusRect, okStatus := tt.Find(statusText)
			nameRect, okName := tt.Find("Permission")
			if !okCard || !okStatus || !okName {
				t.Fatalf("missing elements for %q at 390px: card=%v status=%v name=%v texts=%v", statusText, okCard, okStatus, okName, tt.Texts())
			}
			if statusRect.W < wantStatusW-0.5 {
				t.Fatalf("status %q truncated at 390px: got width %.1f < measured %.1f", statusText, statusRect.W, wantStatusW)
			}
			if statusRect.X < cardNode.Bounds.X || statusRect.X+statusRect.W > cardNode.Bounds.X+cardNode.Bounds.W+0.5 {
				t.Fatalf("status %q escaped card bounds: status=%+v card=%+v", statusText, statusRect, cardNode.Bounds)
			}
			if nameRect.X+nameRect.W > statusRect.X+0.5 {
				t.Fatalf("tool title overlapped status %q: name=%+v status=%+v", statusText, nameRect, statusRect)
			}
		}
	})

	t.Run("tight width switches cleanly to CompactStatus and keeps Elapsed", func(t *testing.T) {
		open := false
		var wantCompactW, wantElapsedW float32
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(ui.DarkTheme())
			wantCompactW = measureLabel(c, "Approve", c.Theme().Font, theme.TokensOf(c).Typography.Micro, 500, "")
			wantElapsedW = measureLabel(c, "0.7 s", theme.TokensOf(c).Typography.MonoFont, theme.TokensOf(c).Typography.Micro, 400, "tnum")
			ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("tight"), &open, card.ToolCallOptions{
					Style:         card.ToolCallOutlined,
					Name:          "Permission",
					NameWidth:     96,
					Summary:       "Run a 6-line command",
					Icon:          icons.Shield(),
					Status:        "Approval needed",
					CompactStatus: "Approve",
					Elapsed:       "0.7 s",
					Attention:     true,
					Detail:        func() { ui.Text(c, "Details") },
				})
			})
		}, 260, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		cardNode, okCard := tt.AccessByRole(ui.RoleDisclosure, "Permission Run a 6-line command Approval needed 0.7 s")
		statusRect, okStatus := tt.Find("Approve")
		elapsedRect, okElapsed := tt.Find("0.7 s")
		if !okCard || !okStatus || !okElapsed {
			t.Fatalf("missing compact elements at 260px: card=%v status=%v elapsed=%v texts=%v", okCard, okStatus, okElapsed, tt.Texts())
		}
		if statusRect.W < wantCompactW-0.5 {
			t.Fatalf("CompactStatus 'Approve' truncated: width %.1f < measured %.1f", statusRect.W, wantCompactW)
		}
		if elapsedRect.W < wantElapsedW-0.5 {
			t.Fatalf("Elapsed '0.7 s' truncated: width %.1f < measured %.1f", elapsedRect.W, wantElapsedW)
		}
		if statusRect.X+statusRect.W > elapsedRect.X+0.5 {
			t.Fatalf("CompactStatus overlapped Elapsed: status=%+v elapsed=%+v", statusRect, elapsedRect)
		}
		if elapsedRect.X+elapsedRect.W > cardNode.Bounds.X+cardNode.Bounds.W+0.5 {
			t.Fatalf("Elapsed escaped parent card bounds: elapsed=%+v card=%+v", elapsedRect, cardNode.Bounds)
		}
	})

	t.Run("very tight width degrades title to icon-only before clipping status badge", func(t *testing.T) {
		open := false
		var wantStatusW, wantElapsedW float32
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(ui.DarkTheme())
			wantStatusW = measureLabel(c, "Approval needed", c.Theme().Font, theme.TokensOf(c).Typography.Micro, 500, "")
			wantElapsedW = measureLabel(c, "0.7 s", theme.TokensOf(c).Typography.MonoFont, theme.TokensOf(c).Typography.Micro, 400, "tnum")
			ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(8).Children(func() {
				card.ToolCall(c.Key("icon-only"), &open, card.ToolCallOptions{
					Style:     card.ToolCallOutlined,
					Name:      "Permission",
					NameWidth: 96,
					Summary:   "Run a 6-line command",
					Icon:      icons.Shield(),
					Status:    "Approval needed",
					Elapsed:   "0.7 s",
					Attention: true,
					Detail:    func() { ui.Text(c, "Details") },
				})
			})
		}, 240, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Frame()

		cardNode, okCard := tt.AccessByRole(ui.RoleDisclosure, "Permission Run a 6-line command Approval needed 0.7 s")
		statusRect, okStatus := tt.Find("Approval needed")
		elapsedRect, okElapsed := tt.Find("0.7 s")
		if !okCard || !okStatus || !okElapsed {
			t.Fatalf("missing elements at 240px: card=%v status=%v elapsed=%v texts=%v", okCard, okStatus, okElapsed, tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleText, "Permission"); ok {
			t.Fatalf("expected tool title to degrade cleanly to icon-only at 240px width: texts=%v", tt.Texts())
		}
		if statusRect.W < wantStatusW-0.5 {
			t.Fatalf("full status badge truncated at 240px: width %.1f < measured %.1f", statusRect.W, wantStatusW)
		}
		if elapsedRect.W < wantElapsedW-0.5 {
			t.Fatalf("elapsed readout truncated at 240px: width %.1f < measured %.1f", elapsedRect.W, wantElapsedW)
		}
		if statusRect.X+statusRect.W > elapsedRect.X+0.5 {
			t.Fatalf("status badge overlapped elapsed readout: status=%+v elapsed=%+v", statusRect, elapsedRect)
		}
		if statusRect.X < cardNode.Bounds.X || elapsedRect.X+elapsedRect.W > cardNode.Bounds.X+cardNode.Bounds.W+0.5 {
			t.Fatalf("readouts escaped card bounds: status=%+v elapsed=%+v card=%+v", statusRect, elapsedRect, cardNode.Bounds)
		}
	})

	t.Run("empty Name narrow row accounts cleanly for Status and Elapsed", func(t *testing.T) {
		for _, explicitWidth := range []float32{0, 92} {
			open := false
			var wantStatusW, wantElapsedW float32
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(ui.DarkTheme())
				wantStatusW = measureLabel(c, "Approval needed", c.Theme().Font, theme.TokensOf(c).Typography.Micro, 500, "")
				wantElapsedW = measureLabel(c, "0.7 s", theme.TokensOf(c).Typography.MonoFont, theme.TokensOf(c).Typography.Micro, 400, "tnum")
				ui.Column(c).Fill().Background(ui.DarkTheme().Background).Padding(8).Children(func() {
					card.ToolCall(c.Key("empty-name"), &open, card.ToolCallOptions{
						Style:     card.ToolCallOutlined,
						Name:      "",
						NameWidth: explicitWidth,
						Summary:   "Run a 6-line command",
						Icon:      icons.Shield(),
						Status:    "Approval needed",
						Elapsed:   "0.7 s",
						Attention: true,
						Detail:    func() { ui.Text(c, "Details") },
					})
				})
			}, 260, 100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			cardNode, okCard := tt.AccessByRole(ui.RoleDisclosure, "Run a 6-line command Approval needed 0.7 s")
			statusRect, okStatus := tt.Find("Approval needed")
			elapsedRect, okElapsed := tt.Find("0.7 s")
			if !okCard || !okStatus || !okElapsed {
				t.Fatalf("NameWidth=%.0f: missing elements: card=%v status=%v elapsed=%v texts=%v", explicitWidth, okCard, okStatus, okElapsed, tt.Texts())
			}
			if statusRect.W < wantStatusW-0.5 {
				t.Fatalf("NameWidth=%.0f: status badge truncated: width %.1f < measured %.1f", explicitWidth, statusRect.W, wantStatusW)
			}
			if elapsedRect.W < wantElapsedW-0.5 {
				t.Fatalf("NameWidth=%.0f: elapsed readout truncated: width %.1f < measured %.1f", explicitWidth, elapsedRect.W, wantElapsedW)
			}
			if statusRect.X+statusRect.W > elapsedRect.X+0.5 {
				t.Fatalf("NameWidth=%.0f: status overlapped elapsed: status=%+v elapsed=%+v", explicitWidth, statusRect, elapsedRect)
			}
			if statusRect.X < cardNode.Bounds.X || elapsedRect.X+elapsedRect.W > cardNode.Bounds.X+cardNode.Bounds.W+0.5 {
				t.Fatalf("NameWidth=%.0f: readouts escaped card bounds: status=%+v elapsed=%+v card=%+v", explicitWidth, statusRect, elapsedRect, cardNode.Bounds)
			}
		}
	})
}

func TestTrailingActionAlignsStatusColumnAndRevealsOnHover(t *testing.T) {
	// Symmetric header corners in both LTR and RTL because TrailingAction lives
	// inside the status-dot slot instead of appending a squared-off tail strip.
	for _, open := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Direction(direction).Children(func() {
					card.ToolCallHeader(c, &open, card.ToolCallOptions{
						Name: "Read", Status: "Ready", ReduceMotion: true,
						TrailingAction: &card.ToolCallAction{Icon: icons.Copy(), Label: "Copy", OnClick: func() {}},
					})
				})
			}, 320, 120)
			head, ok := tt.Access("Read  Ready")
			if !ok {
				t.Fatalf("missing disclosure: %v", tt.AccessAll())
			}
			r := head.Bounds
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			img := tt.Image()
			left, right, y := int(r.X+1), int(r.X+r.W-2), int(r.Y+1)
			face := img.RGBAAt(int(r.X+r.W/2), y)
			if img.RGBAAt(left, y) == face || img.RGBAAt(right, y) == face {
				t.Fatalf("expected symmetric rounded top corners direction=%v open=%v left=%v right=%v face=%v",
					direction, open, img.RGBAAt(left, y), img.RGBAAt(right, y), face)
			}
		}
	}

	// Sibling rows with and without TrailingAction keep identical Elapsed X
	// alignment, render byte-for-byte identical resting status dots, and swap in
	// place to the action icon on row hover (verified without hover background
	// contamination) or keyboard focus.
	open := false
	clickedPlain, clickedExpandable := 0, 0
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := darkApp.Tokens()
	tt := ui.NewTesterWith(func(c *ui.Context) {
		theme.Adopt(c, darkApp)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(12).Gap(8).Children(func() {
			card.ToolCall(c.Key("plain"), nil, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Read", NameWidth: 72, Summary: "a.go",
				Icon: icons.FileText(), Status: "Done", Elapsed: "0.1 s", Succeeded: true,
			})
			card.ToolCall(c.Key("edit-static"), nil, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 72, Summary: "b.go",
				Icon: icons.FilePenLine(), Status: "Done", Elapsed: "0.2 s", Succeeded: true,
				TrailingAction: &card.ToolCallAction{
					Icon: icons.FileDiff(), Label: "Open static diff",
					OnClick: func() { clickedPlain++ },
				},
			})
			card.ToolCall(c.Key("edit-open"), &open, card.ToolCallOptions{
				Style: card.ToolCallOutlined, Name: "Edit", NameWidth: 72, Summary: "c.go",
				Icon: icons.FilePenLine(), Status: "Done", Elapsed: "0.3 s", Succeeded: true,
				TrailingAction: &card.ToolCallAction{
					Icon: icons.FileDiff(), Label: "Open diff",
					OnClick: func() { clickedExpandable++ },
				},
				Detail: func() { ui.Text(c, "body") },
			})
		})
	}, 420, 180, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	plainElapsed, ok1 := tt.Find("0.1 s")
	staticElapsed, ok2 := tt.Find("0.2 s")
	expandElapsed, ok3 := tt.Find("0.3 s")
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing elapsed texts: plain=%v static=%v expand=%v", ok1, ok2, ok3)
	}
	if plainElapsed.X+plainElapsed.W != staticElapsed.X+staticElapsed.W || plainElapsed.X+plainElapsed.W != expandElapsed.X+expandElapsed.W {
		t.Fatalf("Elapsed right edge drifted across rows: plain=%.1f static=%.1f expand=%.1f",
			plainElapsed.X+plainElapsed.W, staticElapsed.X+staticElapsed.W, expandElapsed.X+expandElapsed.W)
	}
	staticDiffBtn, ok := tt.AccessByRole(ui.RoleButton, "Open static diff")
	if !ok {
		t.Fatal("missing static in-place diff button")
	}
	expandDiffBtn, ok := tt.AccessByRole(ui.RoleButton, "Open diff")
	if !ok {
		t.Fatal("missing expandable in-place diff button")
	}
	staticName, ok := tt.Find("b.go")
	if !ok {
		t.Fatal("missing static row summary")
	}

	crop := func(r ui.Rect) []byte {
		im := tt.Image()
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(im.Rect.Dx(), int(r.X+r.W)), min(im.Rect.Dy(), int(r.Y+r.H))
		var out []byte
		for y := y0; y < y1; y++ {
			out = append(out, im.Pix[y*im.Stride+x0*4:y*im.Stride+x1*4]...)
		}
		return out
	}
	countNear := func(r ui.Rect, want ui.Color, tol int) int {
		im := tt.Image()
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(im.Rect.Dx(), int(r.X+r.W)), min(im.Rect.Dy(), int(r.Y+r.H))
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := im.RGBAAt(x, y)
				dr := int(px.R) - int(want.R)
				dg := int(px.G) - int(want.G)
				db := int(px.B) - int(want.B)
				if dr < 0 {
					dr = -dr
				}
				if dg < 0 {
					dg = -dg
				}
				if db < 0 {
					db = -db
				}
				if dr <= tol && dg <= tol && db <= tol {
					n++
				}
			}
		}
		return n
	}

	// Build exact 16x16 status-slot rects for the plain row and static TrailingAction row.
	slotOffsetX := staticDiffBtn.Bounds.X + 3
	plainSlotRect := ui.Rect{X: slotOffsetX, Y: plainElapsed.Y + plainElapsed.H/2 - 8, W: 16, H: 16}
	staticSlotRect := ui.Rect{X: slotOffsetX, Y: staticDiffBtn.Bounds.Y + 3, W: 16, H: 16}

	// Capture resting status-slot pixels (pointer outside all cards).
	tt.Move(4, 4)
	tt.Frame()
	plainResting := crop(plainSlotRect)
	staticResting := crop(staticSlotRect)
	if !bytes.Equal(plainResting, staticResting) {
		t.Fatal("resting TrailingAction status slot differed from plain sibling status dot")
	}
	if got := countNear(staticSlotRect, tok.Text.Secondary, 18); got != 0 {
		t.Fatalf("resting status slot unexpectedly painted %d action-icon pixels", got)
	}
	bgSamplePt := [2]int{int(staticSlotRect.X - 3), int(staticSlotRect.Y + 8)}
	bgBefore := tt.Image().RGBAAt(bgSamplePt[0], bgSamplePt[1])

	// Hover the non-expandable Edit row's summary: row background stays constant while the dot swaps to FileDiff.
	tt.Move(staticName.X+staticName.W/2, staticName.Y+staticName.H/2)
	tt.Frame()
	bgAfter := tt.Image().RGBAAt(bgSamplePt[0], bgSamplePt[1])
	if bgBefore != bgAfter {
		t.Fatalf("non-expandable row background unexpectedly changed on hover: before=%v after=%v", bgBefore, bgAfter)
	}
	if got := countNear(staticSlotRect, tok.Text.Secondary, 24); got < 12 {
		t.Fatalf("hovering row did not render FileDiff icon ink inside status slot: got %d matching pixels, want >= 12", got)
	}

	// Moving pointer away restores the exact resting status dot pixels.
	tt.Move(4, 4)
	tt.Frame()
	if !bytes.Equal(plainResting, crop(staticSlotRect)) {
		t.Fatal("leaving ToolCall row did not restore resting status dot pixels")
	}

	// Keyboard focus on the expandable row's diff button reveals the icon strictly inside the inner 14x14 glyph box
	// (excluding the outer focus ring) even while the pointer remains outside the card.
	innerGlyphRect := ui.Rect{X: expandDiffBtn.Bounds.X + 4, Y: expandDiffBtn.Bounds.Y + 4, W: 14, H: 14}
	if got := countNear(innerGlyphRect, tok.Text.Primary, 24); got != 0 {
		t.Fatalf("unfocused expandable status slot unexpectedly had %d bright icon pixels", got)
	}
	tt.Key(0, ui.KeyTab) // Open static diff
	tt.Key(0, ui.KeyTab) // expandable disclosure
	tt.Key(0, ui.KeyTab) // Open diff
	if !tt.Focused("Open diff") {
		t.Fatal("expected Tab to focus in-place Open diff button")
	}
	if got := countNear(innerGlyphRect, tok.Text.Primary, 24); got < 12 {
		t.Fatalf("keyboard focus on TrailingAction did not render FileDiff glyph pixels inside slot: got %d, want >= 12", got)
	}
	tt.Key(0, ui.KeyEnter)
	if clickedExpandable != 1 || open {
		t.Fatalf("activating focused TrailingAction: clicked=%d open=%v", clickedExpandable, open)
	}
}
