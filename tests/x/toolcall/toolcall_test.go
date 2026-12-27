package toolcall_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallMotionIsConfinedToTheRunningOutlineAndMark(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		busy := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				toolcall.ToolCall(nil, toolcall.Options{
					Name:      prop.Str("Read"),
					Summary:   prop.Str("report.txt"),
					Busy:      busy.Get,
					Succeeded: func() bool { return !busy.Get() },
				})
			})
		}, testkit.WithSize(420, 100), testkit.WithReduceMotion(reduced))
		tt := h.Tester
		image := tt.Image()
		before := bytes.Clone(image.Pix)
		beforeStats := tt.Stats()
		edgeChanged := false
		interiorChanged := false
		for range 4 {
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
		afterStats := tt.Stats()
		if edgeChanged == reduced || interiorChanged || afterStats.Made != beforeStats.Made || afterStats.Measured != beforeStats.Measured {
			t.Fatalf("reduced=%v edgeChanged=%v interiorChanged=%v Made=%d Measured=%d", reduced, edgeChanged, interiorChanged, afterStats.Made-beforeStats.Made, afterStats.Measured-beforeStats.Measured)
		}
		busy.Set(false)
		tt.Frame()
		if !reduced {
			tt.Advance(800 * time.Millisecond)
		}
		still := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		if !bytes.Equal(still, tt.Image().Pix) || tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("completed card continued animating: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	}
}

func TestToolCallExpandedOutputStaysStillDuringExecution(t *testing.T) {
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			toolcall.ToolCall(open, toolcall.Options{
				Name: prop.Str("Run"), Summary: prop.Str("go test"), Status: prop.Str("Running"), Busy: prop.True,
				Detail: func() { ui.Text("Output").Style(s.Height(100)) },
			})
		})
	}, testkit.WithSize(420, 175))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	if !open.Peek() {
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
	for _, initOpen := range []bool{false, true} {
		for _, reduced := range []bool{false, true} {
			open := ui.NewSignal(initOpen)
			busy := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					toolcall.ToolCall(open, toolcall.Options{
						Name: prop.Str("Retry"), Summary: prop.Str("Attempt 2"), Status: prop.Str("Retrying"), HideStatusText: prop.True,
						Busy: busy.Get, RetryField: prop.True,
						Detail: func() { ui.Text("HTTP 503").Style(s.Height(60)) },
					})
				})
			}, testkit.WithSize(320, 130), testkit.WithReduceMotion(reduced))
			tt := h.Tester
			tt.Frame()
			header, ok := tt.Find("Retry Attempt 2 Retrying")
			if !ok {
				t.Fatal("missing retry header")
			}
			rest := bytes.Clone(tt.Image().Pix)
			busy.Set(true)
			tt.Frame()
			first := bytes.Clone(tt.Image().Pix)
			beforeStats := tt.Stats()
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
						t.Fatalf("open=%t reduced=%t, interior motion %v", initOpen, reduced, changed)
					}
				}
			}
			afterStats := tt.Stats()
			if afterStats.Made != beforeStats.Made || afterStats.Measured != beforeStats.Measured {
				t.Fatalf("animating retry field mutated layout/elements: Made=%d Measured=%d", afterStats.Made-beforeStats.Made, afterStats.Measured-beforeStats.Measured)
			}
			busy.Set(false)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if tt.FrameRequested() || tt.Timers() != 0 || !bytes.Equal(rest, tt.Image().Pix) {
				t.Fatalf("retry field did not settle: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
			}
		}
	}
}

func TestRecapBeamStaysAtTheBottomOfTheGeneratingHeader(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		reading := toolcall.NewRecapState()
		busy := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				toolcall.Recap(reading, toolcall.Options{Name: prop.Str("/recap"), Summary: prop.Str("Codex"), Busy: busy.Get})
			})
		}, testkit.WithSize(420, 80), testkit.WithReduceMotion(reduced))
		tt := h.Tester
		row, ok := tt.Find("/recap Codex")
		if !ok {
			t.Fatal("missing header")
		}
		first := bytes.Clone(tt.Image().Pix)
		beforeStats := tt.Stats()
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
		afterStats := tt.Stats()
		if reduced == moved || afterStats.Made != beforeStats.Made || afterStats.Measured != beforeStats.Measured {
			t.Fatalf("reduced=%t moving=%t Made=%d Measured=%d", reduced, moved, afterStats.Made-beforeStats.Made, afterStats.Measured-beforeStats.Measured)
		}
		busy.Set(false)
		tt.Frame()
		tt.Advance(time.Second)
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("settled recap kept requesting work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	}
}

func TestToolCallIconColorTintsRestingIconsOnly(t *testing.T) {
	render := func(o toolcall.Options) []byte {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				toolcall.ToolCall(nil, o)
			})
		}, testkit.WithSize(360, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		return bytes.Clone(h.Image().Pix)
	}
	lightTok := theme.TokensPtrFor(ui.LightTheme())
	tint := toolcall.IconTint(lightTok, toolcall.IconExecute, theme.TintAmount(1))
	if tint.A == 0 || toolcall.IconTint(lightTok, toolcall.IconNeutral, theme.TintAmount(1)).A != 0 {
		t.Fatal("unexpected IconTint zero/non-zero behavior")
	}
	if got := toolcall.IconTint(lightTok, toolcall.IconExecute, theme.TintAmount(0)); got != lightTok.Text.Tertiary {
		t.Fatalf("zero intensity should return tertiary ink, got %v", got)
	}
	if got := toolcall.IconTint(lightTok, toolcall.IconExecute, theme.TintAmount(1.5)); got != tint {
		t.Fatalf("intensity >= 1 should clamp to full tint, got %v want %v", got, tint)
	}
	mid := toolcall.IconTint(lightTok, toolcall.IconExecute, theme.TintAmount(0.5))
	if mid.A == 0 || mid == tint || mid == lightTok.Text.Tertiary {
		t.Fatalf("intermediate intensity should blend between tertiary ink and the base tone, got %v", mid)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
			seen := map[s.Color]bool{}
			tones := toolcall.IconTones()
			if len(tones) != 8 {
				t.Fatalf("expected 8 curated tones, got %d", len(tones))
			}
			for _, tone := range tones {
				col := toolcall.IconTint(appearance.TokensPtr(), tone, theme.TintAmount(1))
				if col.A == 0 || seen[col] {
					t.Fatalf("mode=%v highContrast=%v tone=%v produced duplicate or empty color %v", mode, highContrast, tone, col)
				}
				seen[col] = true
			}
		}
	}
	plain := render(toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), Succeeded: prop.True})
	readTint := func() s.Color { return tint }
	tinted := render(toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), IconColor: readTint, Succeeded: prop.True})
	if bytes.Equal(plain, tinted) {
		t.Fatal("resting IconColor did not change rendered icon pixels")
	}
	category := toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), IconTone: toolcall.IconExecute, IconTint: theme.TintPercent(100), Succeeded: prop.True}
	if !bytes.Equal(render(category), tinted) {
		t.Fatal("fully saturated icon tone did not paint the category ink")
	}
	category.IconColor = func() s.Color { return s.Transparent }
	if !bytes.Equal(render(category), tinted) {
		t.Fatal("transparent icon color suppressed category tint")
	}
	category.IconTint = theme.TintPercent(0)
	category.IconColor = readTint
	if !bytes.Equal(render(category), tinted) {
		t.Fatal("explicit icon color lost priority over the category tint")
	}
	busyPlain := render(toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), Busy: prop.True})
	busyPreserved := render(toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), IconColor: readTint, Busy: prop.True})
	if bytes.Equal(busyPlain, busyPreserved) {
		t.Fatal("running card with IconColor should preserve its category tint by default")
	}
	busyAccent := render(toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), IconColor: readTint, Busy: prop.True, BusyIconAccent: prop.True})
	if !bytes.Equal(busyPlain, busyAccent) {
		t.Fatal("BusyIconAccent should override IconColor with the info running accent")
	}
	for _, tc := range []struct {
		name string
		o    toolcall.Options
	}{
		{"attention", toolcall.Options{Name: prop.Str("Permission"), Summary: prop.Str("notes.md"), Icon: icons.Shield(), Attention: prop.True}},
		{"failed", toolcall.Options{Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), Failed: prop.True}},
	} {
		withTint := tc.o
		withTint.IconColor = readTint
		if !bytes.Equal(render(tc.o), render(withTint)) {
			t.Fatalf("%s state should override IconColor", tc.name)
		}
	}

	// Reuse one mounted RetryField instance so its per-mount pixel seed stays
	// identical across BusyIconAccent updates, and confirm RetryField suppresses
	// green IconColor tinting in the icon region.
	retryBusyAccent := ui.NewSignal(false)
	retryH := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Name:           prop.Str("Retry"),
				Summary:        prop.Str("Attempt 2"),
				Icon:           icons.RotateCw(),
				IconColor:      readTint,
				BusyIconAccent: retryBusyAccent.Get,
				Busy:           prop.True,
				RetryField:     prop.True,
			})
		})
	}, testkit.WithSize(360, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	retryH.Frame()
	retryNeutral := bytes.Clone(retryH.Image().Pix)
	if head, ok := retryH.Find("Retry Attempt 2"); ok {
		if greens := countDominantGreenPixels(retryH.Image(), int(head.X)+8, int(head.Y), int(head.X)+26, int(head.Y+head.H)); greens > 0 {
			t.Fatalf("RetryField painted %d green category-tint pixels instead of neutral icon treatment", greens)
		}
	}
	retryBusyAccent.Set(true)
	retryH.Frame()
	retryAccent := bytes.Clone(retryH.Image().Pix)
	if !bytes.Equal(retryNeutral, retryAccent) {
		t.Fatal("RetryField should keep its dedicated neutral icon treatment regardless of BusyIconAccent")
	}

	renderGroupIcon := func(openGroup, accent bool, color s.Color) []byte {
		state := toolcall.NewGroupState()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				toolcall.Group(state, toolcall.GroupOptions{
					FollowingText: prop.Flag(!openGroup),
					Header: toolcall.Options{
						Name:           prop.Str("Tools"),
						Summary:        prop.Str("1 call"),
						Icon:           icons.Layers(),
						IconColor:      func() s.Color { return color },
						Busy:           prop.True,
						BusyIconAccent: prop.Flag(accent),
						HideStatusText: prop.True,
					},
					Rows: func() {
						toolcall.ToolCall(nil, toolcall.Options{
							Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), Busy: prop.True,
						})
					},
				})
			})
		}, testkit.WithSize(280, 140), testkit.WithMode(theme.AppearanceLight))
		head, ok := h.Find("Tools 1 call")
		if !ok {
			t.Fatal("missing Group header")
		}
		left := int(head.X) + 8
		top := int(head.Y + (head.H-14)/2 - 1)
		return regionPixels(h.Tester, left, top, left+18, top+16)
	}
	groupCollapsedMono := renderGroupIcon(false, false, s.Color{})
	groupCollapsedTinted := renderGroupIcon(false, false, tint)
	groupCollapsedAccent := renderGroupIcon(false, true, tint)
	if bytes.Equal(groupCollapsedMono, groupCollapsedTinted) {
		t.Fatal("collapsed busy Group header should preserve IconColor by default")
	}
	if !bytes.Equal(groupCollapsedMono, groupCollapsedAccent) {
		t.Fatal("collapsed busy Group header should switch to info accent when BusyIconAccent is true")
	}
	groupOpenTinted := renderGroupIcon(true, false, tint)
	groupOpenAccent := renderGroupIcon(true, true, tint)
	if !bytes.Equal(groupOpenTinted, groupOpenAccent) {
		t.Fatal("expanded Group header should suppress running icon override while child rows own active chrome")
	}
}

func TestToolCallStylesFrameSettledAndActiveStates(t *testing.T) {
	render := func(o toolcall.Options) (*testkit.Harness, []byte) {
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12)).Children(func() {
				toolcall.ToolCall(nil, o)
			})
		}, testkit.WithSize(360, 72), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		return h, bytes.Clone(h.Image().Pix)
	}
	quietH, quiet := render(toolcall.Options{Style: toolcall.Quiet, Name: prop.Str("Read"), Summary: prop.Str("main.go"), Icon: icons.FileText(), Succeeded: prop.True})
	_, soft := render(toolcall.Options{Style: toolcall.Soft, Name: prop.Str("Read"), Summary: prop.Str("main.go"), Icon: icons.FileText(), Succeeded: prop.True})
	_, outlined := render(toolcall.Options{Style: toolcall.Outlined, Name: prop.Str("Read"), Summary: prop.Str("main.go"), Icon: icons.FileText(), Succeeded: prop.True})
	if bytes.Equal(quiet, soft) || bytes.Equal(quiet, outlined) || bytes.Equal(soft, outlined) {
		t.Fatal("Quiet, Soft and Outlined should produce distinct resting surfaces")
	}
	img := quietH.Image()
	bg := img.RGBAAt(4, 4)
	if img.RGBAAt(180, 12) != bg {
		t.Fatalf("Quiet settled row painted a resting top border: got %v want bg %v", img.RGBAAt(180, 12), bg)
	}
	failedH, _ := render(toolcall.Options{Style: toolcall.Quiet, Name: prop.Str("Command"), Summary: prop.Str("go test"), Icon: icons.Terminal(), Failed: prop.True})
	if failedH.Image().RGBAAt(180, 12) == bg {
		t.Fatal("failed Quiet row lost its resting frame")
	}
}

func TestToolCallDisclosureTransitionAndEscape(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		firstOpen := ui.NewSignal(false)
		secondOpen := ui.NewSignal(true)
		copies := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				toolcall.ToolCall(firstOpen, toolcall.Options{
					Style: toolcall.Outlined, Name: prop.Str("Read"), Summary: prop.Str("first.go"), Status: prop.Str("Done"), Succeeded: prop.True,
					Detail: func() { ui.Button("Copy first").OnClick(func() { copies++ }) },
				})
				toolcall.ToolCall(secondOpen, toolcall.Options{
					Style: toolcall.Outlined, Name: prop.Str("Edit"), Summary: prop.Str("second.go"), Status: prop.Str("Done"), Succeeded: prop.True,
					Detail: func() { ui.Button("Copy second") },
				})
			})
		}, testkit.WithSize(420, 260), testkit.WithReduceMotion(reduced))
		tt := h.Tester

		const firstHead = "Read first.go Done"
		if err := tt.Click(firstHead); err != nil {
			t.Fatal(err)
		}
		if !firstOpen.Peek() {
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
			if tt.FrameRequested() || tt.Timers() != 0 {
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
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatal("ToolCall disclosure did not settle after enter transition")
			}
		}

		if err := tt.Click("Copy first"); err != nil {
			t.Fatal(err)
		}
		if copies != 1 {
			t.Fatalf("Copy first clicks = %d, want 1", copies)
		}
		tt.Key(0, ui.KeyEscape)
		if firstOpen.Peek() {
			t.Fatal("Escape did not fold the focused ToolCall")
		}
		if !secondOpen.Peek() {
			t.Fatal("Escape folded an unrelated sibling ToolCall")
		}
		if !tt.Focused(firstHead) {
			t.Fatal("Escape did not return focus to the folded ToolCall header")
		}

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
	open := ui.NewSignal(false)
	openedFile, openedDiff := 0, 0
	const (
		disclosureLabel = "Edit VERSION-PLAN.md Done 0.2 s"
		openFileLabel   = "Open VERSION-PLAN.md"
		openDiffLabel   = "Open diff"
	)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(12), s.Gap(8)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Search"), NameWidth: 84, Summary: prop.Str("plain.go"),
				Icon: icons.Search(), Status: prop.Str("Done"), Elapsed: prop.Str("0.1 s"), Succeeded: prop.True,
			})
			toolcall.ToolCall(open, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 84, Summary: prop.Str("VERSION-PLAN.md"),
				OpenSummaryLabel: prop.Str(openFileLabel),
				OnOpenSummary:    func() { openedFile++ },
				DiffStats:        func() *toolcall.DiffStats { return &toolcall.DiffStats{Added: 24, Deleted: 3} },
				TrailingAction: func() *toolcall.Action {
					return &toolcall.Action{
						Icon: icons.FileDiff(), Label: openDiffLabel, Tooltip: openDiffLabel,
						OnClick: func() { openedDiff++ },
					}
				},
				Icon: icons.FilePenLine(), Status: prop.Str("Done"), Elapsed: prop.Str("0.2 s"), Succeeded: prop.True,
				Detail: func() { ui.Button("Inspect hunk") },
			})
		})
	}, testkit.WithSize(520, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester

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
	if addedRect.X <= fileLink.Bounds.X+fileLink.Bounds.W || deletedRect.X <= addedRect.X+addedRect.W {
		t.Fatalf("diff stats out of order: file=%v +24=%v −3=%v", fileLink.Bounds, addedRect, deletedRect)
	}
	if diffBtn.Bounds.X <= elapsedRect.X+elapsedRect.W {
		t.Fatalf("trailing action should sit at the tail after elapsed/status: elapsed=%v diffBtn=%v", elapsedRect, diffBtn.Bounds)
	}

	snapshot := []ui.Rect{fileLink.Bounds, addedRect, deletedRect, elapsedRect, diffBtn.Bounds}
	for _, pt := range []ui.Point{
		{X: fileLink.Bounds.X + 8, Y: fileLink.Bounds.Y + fileLink.Bounds.H/2},
		{X: addedRect.X + 4, Y: addedRect.Y + addedRect.H/2},
		{X: diffBtn.Bounds.X + diffBtn.Bounds.W/2, Y: diffBtn.Bounds.Y + diffBtn.Bounds.H/2},
	} {
		tt.MoveTo(pt)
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

	if err := tt.Click(openFileLabel); err != nil {
		t.Fatal(err)
	}
	if openedFile != 1 || openedDiff != 0 || open.Peek() {
		t.Fatalf("filename click: openedFile=%d openedDiff=%d open=%v", openedFile, openedDiff, open.Peek())
	}

	if err := tt.Click(openDiffLabel); err != nil {
		t.Fatal(err)
	}
	if openedFile != 1 || openedDiff != 1 || open.Peek() {
		t.Fatalf("trailing button click: openedFile=%d openedDiff=%d open=%v", openedFile, openedDiff, open.Peek())
	}

	nameRect, ok := tt.Find("Edit")
	if !ok {
		t.Fatal("missing Edit name")
	}
	tt.ClickAt(ui.Point{X: nameRect.X + nameRect.W/2, Y: nameRect.Y + nameRect.H/2})
	if !open.Peek() || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking tool name failed to open disclosure cleanly: open=%v file=%d diff=%d", open.Peek(), openedFile, openedDiff)
	}
	tt.ClickAt(ui.Point{X: addedRect.X + addedRect.W/2, Y: addedRect.Y + addedRect.H/2})
	if open.Peek() || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking read-only +24 stat should toggle disclosure, not trigger actions: open=%v file=%d diff=%d", open.Peek(), openedFile, openedDiff)
	}
	tt.ClickAt(ui.Point{X: deletedRect.X + deletedRect.W + 24, Y: deletedRect.Y + deletedRect.H/2})
	if !open.Peek() || openedFile != 1 || openedDiff != 1 {
		t.Fatalf("clicking blank header space should toggle disclosure: open=%v file=%d diff=%d", open.Peek(), openedFile, openedDiff)
	}

	if err := tt.Click("Inspect hunk"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() || !tt.Focused(disclosureLabel) {
		t.Fatalf("Escape should fold and return focus to disclosure: open=%v focused=%v", open.Peek(), tt.Focused(disclosureLabel))
	}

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
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8), s.Gap(6)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 64,
				Summary:          prop.Str("internal/gallery/very_long_component_filename_for_narrow_viewport.go"),
				OpenSummaryLabel: prop.Str("Open long file"),
				OnOpenSummary:    func() { fileClicks++ },
				DiffStats:        func() *toolcall.DiffStats { return &toolcall.DiffStats{Added: 128, Deleted: 0} },
				TrailingAction: func() *toolcall.Action {
					return &toolcall.Action{
						Icon: icons.FileDiff(), Label: "Open long diff",
						OnClick: func() { diffClicks++ },
					}
				},
				Icon: icons.FilePenLine(), Status: prop.Str("Done"), Elapsed: prop.Str("0.4 s"), Succeeded: prop.True,
			})
			toolcall.ToolCall(nil, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 64,
				Summary:   prop.Str("empty.go"),
				DiffStats: func() *toolcall.DiffStats { return &toolcall.DiffStats{Added: 0, Deleted: 0} },
				Icon:      icons.FilePenLine(), Status: prop.Str("Done"), Succeeded: prop.True,
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	tt := h.Tester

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
			for _, initOpen := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/group=%t/open=%t", field, grouped, initOpen), func(t *testing.T) {
					group := toolcall.NewGroupState()
					open := ui.NewSignal(initOpen)
					h := testkit.New(t, func() {
						render := func() {
							theme.WithReducedMotion(ui.NewSignal(true), func() {
								toolcall.ToolCall(open, toolcall.Options{
									Name: prop.Str("Call"), Busy: prop.True,
									RecapBeam: prop.Flag(field == "recap"), RetryField: prop.Flag(field == "retry"), CompactionField: prop.Flag(field == "compaction"),
									Detail: func() { ui.Text("Output") },
								})
							})
						}
						if grouped {
							toolcall.Group(group, toolcall.GroupOptions{Header: toolcall.Options{Name: prop.Str("Group")}, Rows: render})
						} else {
							render()
						}
					}, testkit.WithSize(450, 210), testkit.WithReduceMotion(false))
					tt := h.Tester
					if !tt.HasText("Call") {
						t.Fatal("missing call")
					}
					before := bytes.Clone(tt.Image().Pix)
					tt.Advance(time.Second)
					img := tt.Image()
					for y := range img.Bounds().Dy() {
						i, j := img.PixOffset(0, y), img.PixOffset(img.Bounds().Dx()/2, y)
						if !bytes.Equal(before[i:j], img.Pix[i:j]) {
							t.Fatalf("busy field moved at y=%d", y)
						}
					}
					if tt.FrameRequested() || tt.Timers() != 0 {
						t.Fatalf("busy field requested continuous work: req=%v timers=%d", tt.FrameRequested(), tt.Timers())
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
			open := ui.NewSignal(false)
			groupState := toolcall.NewGroupState()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12), s.Gap(8)).Children(func() {
					toolcall.ToolCall(nil, toolcall.Options{
						Style: toolcall.Outlined, Name: prop.Str("Read"), NameWidth: 80, Summary: prop.Str("export/order.go"),
						Icon: icons.FileText(), Status: prop.Str("Done"), Elapsed: prop.Str("0.2 s"), Succeeded: prop.True,
					})
					toolcall.ToolCall(open, toolcall.Options{
						Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 80,
						Summary:          prop.Str("x/toolcall/toolcall.go"),
						OpenSummaryLabel: prop.Str("Open toolcall.go"),
						OnOpenSummary:    func() {},
						DiffStats:        func() *toolcall.DiffStats { return &toolcall.DiffStats{Added: 14, Deleted: 13} },
						Icon:             icons.FilePenLine(), Status: prop.Str("Failed"), Elapsed: prop.Str("1.4 s"), Failed: prop.True,
						Detail: func() { ui.Text("Details") },
					})
					toolcall.Group(groupState, toolcall.GroupOptions{
						FollowingText: prop.True,
						FailureText:   prop.Str("1 failed"),
						Header: toolcall.Options{
							Name: prop.Str("Checks"), Summary: prop.Str("4 calls"), Icon: icons.Layers(),
							Status: prop.Str("Failed"), Elapsed: prop.Str("2.1 s"),
						},
						Rows: func() {
							toolcall.ToolCall(nil, toolcall.Options{
								Name: prop.Str("Command"), Summary: prop.Str("go test ./tests/card"), Icon: icons.Terminal(), Failed: prop.True,
							})
						},
					})
				})
			}, testkit.WithSize(460, 220), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt := h.Tester

			nameRect, okName := tt.Find("Edit")
			linkBtn, okLink := tt.AccessByRole(ui.RoleButton, "Open toolcall.go")
			addedRect, okAdd := tt.Find("+14")
			delRect, okDel := tt.Find("−13")
			statusRect, okStatus := tt.Find("Failed")
			elapsedRect, okElapsed := tt.Find("1.4 s")
			if !okName || !okLink || !okAdd || !okDel || !okStatus || !okElapsed {
				t.Fatalf("missing row elements: name=%v link=%v add=%v del=%v status=%v elapsed=%v",
					okName, okLink, okAdd, okDel, okStatus, okElapsed)
			}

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
			if addedRect.H != delRect.H {
				t.Errorf("diff stats heights diverged: +14=%.2f −13=%.2f", addedRect.H, delRect.H)
			}

			grpSummary, okGS := tt.Find("4 calls")
			grpFail, okGF := tt.Find("1 failed")
			if !okGS || !okGF {
				t.Fatalf("missing group count elements: summary=%v failure=%v", okGS, okGF)
			}
			if d := mid(grpSummary) - mid(grpFail); d < -1 || d > 1 {
				t.Errorf("group badge baseline drifted: summary=%.2f failure=%.2f", mid(grpSummary), mid(grpFail))
			}

			summaryClicks := 0
			narrowOpen := ui.NewSignal(false)
			narrowH := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(8), s.Gap(6)).Children(func() {
					ui.Text("caption-ref").Style(s.FontSize(tok.Typography.Caption), s.SingleLine(true))
					toolcall.ToolCall(narrowOpen, toolcall.Options{
						Style:            toolcall.Outlined,
						Name:             prop.Str("Edit"),
						NameWidth:        56,
						Summary:          prop.Str("internal/gallery/very/long/path/tool_call_narrow_summary_truncation.go"),
						OpenSummaryLabel: prop.Str("Open long path"),
						OnOpenSummary:    func() { summaryClicks++ },
						DiffStats:        func() *toolcall.DiffStats { return &toolcall.DiffStats{Added: 12, Deleted: 4} },
						Icon:             icons.FilePenLine(),
						Elapsed:          prop.Str("0.8 s"),
					})
				})
			}, testkit.WithSize(300, 120), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			narrowTT := narrowH.Tester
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
			if summaryClicks != 1 || narrowOpen.Peek() {
				t.Fatalf("narrow summary click leaked card toggle: clicks=%d open=%v", summaryClicks, narrowOpen.Peek())
			}
		})
	}
}

func TestToolCallSoftAttentionDistinctFromBlockingAttention(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(fmt.Sprintf("%v", mode), func(t *testing.T) {
			appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := appearance.Tokens()
			renderCard := func(o toolcall.Options) (*testkit.Harness, []byte) {
				open := ui.NewSignal(true)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12)).Children(func() {
						o.Detail = func() { ui.Text("Prompt body") }
						toolcall.ToolCall(open, o)
					})
				}, testkit.WithSize(420, 120), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				return h, bytes.Clone(h.Image().Pix)
			}

			neutralH, _ := renderCard(toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Ask question"), Summary: prop.Str("Theme"),
				Icon: icons.MessageCircle(), Status: prop.Str("Can answer later"),
			})
			softH, softPix := renderCard(toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Ask question"), Summary: prop.Str("Theme"),
				Icon: icons.MessageCircle(), Status: prop.Str("Can answer later"), SoftAttention: prop.True,
			})
			blockH, blockPix := renderCard(toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Ask question"), Summary: prop.Str("Theme"),
				Icon: icons.MessageCircle(), Status: prop.Str("Can answer later"), Attention: prop.True,
			})

			if bytes.Equal(softPix, blockPix) {
				t.Fatal("SoftAttention rendered identically to blocking Attention")
			}
			if softH.Image().RGBAAt(210, 12) != neutralH.Image().RGBAAt(210, 12) {
				t.Fatalf("SoftAttention top border %v diverged from neutral open border %v",
					softH.Image().RGBAAt(210, 12), neutralH.Image().RGBAAt(210, 12))
			}
			if softH.Image().RGBAAt(210, 12) == blockH.Image().RGBAAt(210, 12) {
				t.Fatalf("SoftAttention top border matched blocking amber border %v", blockH.Image().RGBAAt(210, 12))
			}
			if bytes.Equal(neutralH.Image().Pix, softPix) {
				t.Fatal("SoftAttention did not render a distinct subdued indicator dot")
			}
		})
	}
}
