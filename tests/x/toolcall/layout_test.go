package toolcall_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func TestToolCallNarrowCompressionPriorityAndUnclippedStatus(t *testing.T) {
	measureStatus := func(text string) float32 {
		c := ui.Current()
		typ := theme.TokensOf().Peek().Typography
		return c.ShapeText(text, s.Of(
			s.Font(ui.Untrack(c.Theme).Font), s.FontSize(typ.Micro), s.FontWeight(s.Medium),
		), 0).Width
	}
	measureElapsed := func(text string) float32 {
		typ := theme.TokensOf().Peek().Typography
		return ui.Current().ShapeText(text, s.Of(
			s.Font(typ.MonoFont), s.FontSize(typ.Micro), s.FontWeight(s.Regular), s.FontFeatures("tnum"),
		), 0).Width
	}

	t.Run("390px nested approval keeps full status badge unclipped", func(t *testing.T) {
		for _, statusText := range []string{"Approval needed", "Allowed · Once"} {
			group := toolcall.NewGroupState()
			open := ui.NewSignal(false)
			var wantStatusW float32
			h := testkit.New(t, func() {
				wantStatusW = measureStatus(statusText)
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(16)).Children(func() {
					toolcall.Group(group, toolcall.GroupOptions{
						Style:  toolcall.GroupContained,
						Header: toolcall.Options{Name: prop.Str("Execution"), Summary: prop.Str("Calls · 1"), Status: prop.Str("Pending"), Attention: prop.True, HideStatusText: prop.True},
						Rows: func() {
							toolcall.ToolCall(open, toolcall.Options{
								Style:         toolcall.Outlined,
								Name:          prop.Str("Permission"),
								NameWidth:     96,
								Summary:       prop.Str("Run a 6-line command"),
								Icon:          icons.Shield(),
								Status:        prop.Str(statusText),
								CompactStatus: prop.Str("Approve"),
								Attention:     prop.Flag(statusText == "Approval needed"),
								Detail:        func() { ui.Text("Details") },
							})
						},
					})
				})
			}, testkit.WithSize(390, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			tt := h.Tester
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
		open := ui.NewSignal(false)
		var wantCompactW, wantElapsedW float32
		h := testkit.New(t, func() {
			wantCompactW = measureStatus("Approve")
			wantElapsedW = measureElapsed("0.7 s")
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				toolcall.ToolCall(open, toolcall.Options{
					Style:         toolcall.Outlined,
					Name:          prop.Str("Permission"),
					NameWidth:     96,
					Summary:       prop.Str("Run a 6-line command"),
					Icon:          icons.Shield(),
					Status:        prop.Str("Approval needed"),
					CompactStatus: prop.Str("Approve"),
					Elapsed:       prop.Str("0.7 s"),
					Attention:     prop.True,
					Detail:        func() { ui.Text("Details") },
				})
			})
		}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		tt := h.Tester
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
		open := ui.NewSignal(false)
		var wantStatusW, wantElapsedW float32
		h := testkit.New(t, func() {
			wantStatusW = measureStatus("Approval needed")
			wantElapsedW = measureElapsed("0.7 s")
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
				toolcall.ToolCall(open, toolcall.Options{
					Style:     toolcall.Outlined,
					Name:      prop.Str("Permission"),
					NameWidth: 96,
					Summary:   prop.Str("Run a 6-line command"),
					Icon:      icons.Shield(),
					Status:    prop.Str("Approval needed"),
					Elapsed:   prop.Str("0.7 s"),
					Attention: prop.True,
					Detail:    func() { ui.Text("Details") },
				})
			})
		}, testkit.WithSize(240, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		tt := h.Tester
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
			open := ui.NewSignal(false)
			var wantStatusW, wantElapsedW float32
			h := testkit.New(t, func() {
				wantStatusW = measureStatus("Approval needed")
				wantElapsedW = measureElapsed("0.7 s")
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background), s.Padding(8)).Children(func() {
					toolcall.ToolCall(open, toolcall.Options{
						Style:     toolcall.Outlined,
						Name:      prop.Str(""),
						NameWidth: explicitWidth,
						Summary:   prop.Str("Run a 6-line command"),
						Icon:      icons.Shield(),
						Status:    prop.Str("Approval needed"),
						Elapsed:   prop.Str("0.7 s"),
						Attention: prop.True,
						Detail:    func() { ui.Text("Details") },
					})
				})
			}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			tt := h.Tester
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
	for _, initOpen := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			open := ui.NewSignal(initOpen)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Direction(direction).Children(func() {
					toolcall.ToolCall(open, toolcall.Options{
						Name: prop.Str("Read"), Status: prop.Str("Ready"),
						TrailingAction: func() *toolcall.Action {
							return &toolcall.Action{Icon: icons.Copy(), Label: "Copy", OnClick: func() {}}
						},
						Detail: func() { ui.Text("Body") },
					})
				})
			}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			head, ok := tt.AccessNamed("Read  Ready")
			if !ok {
				t.Fatalf("missing disclosure: %v", tt.AccessAll())
			}
			r := head.Bounds
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			img := tt.Image()
			left, right, y := int(r.X), int(r.X+r.W-1), int(r.Y)
			face := img.RGBAAt(int(r.X+r.W/2), y)
			if img.RGBAAt(left, y) == face || img.RGBAAt(right, y) == face || img.RGBAAt(left, y) != img.RGBAAt(right, y) {
				t.Fatalf("expected symmetric rounded top corners direction=%v open=%v left=%v right=%v face=%v",
					direction, initOpen, img.RGBAAt(left, y), img.RGBAAt(right, y), face)
			}
		}
	}

	open := ui.NewSignal(false)
	clickedPlain, clickedExpandable := 0, 0
	darkApp := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tok := darkApp.Tokens()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(12), s.Gap(8)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Read"), NameWidth: 72, Summary: prop.Str("a.go"),
				Icon: icons.FileText(), Status: prop.Str("Done"), Elapsed: prop.Str("0.1 s"), Succeeded: prop.True,
			})
			toolcall.ToolCall(nil, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 72, Summary: prop.Str("b.go"),
				Icon: icons.FilePenLine(), Status: prop.Str("Done"), Elapsed: prop.Str("0.2 s"), Succeeded: prop.True,
				TrailingAction: func() *toolcall.Action {
					return &toolcall.Action{
						Icon: icons.FileDiff(), Label: "Open static diff",
						OnClick: func() { clickedPlain++ },
					}
				},
			})
			toolcall.ToolCall(open, toolcall.Options{
				Style: toolcall.Outlined, Name: prop.Str("Edit"), NameWidth: 72, Summary: prop.Str("c.go"),
				Icon: icons.FilePenLine(), Status: prop.Str("Done"), Elapsed: prop.Str("0.3 s"), Succeeded: prop.True,
				TrailingAction: func() *toolcall.Action {
					return &toolcall.Action{
						Icon: icons.FileDiff(), Label: "Open diff",
						OnClick: func() { clickedExpandable++ },
					}
				},
				Detail: func() { ui.Text("body") },
			})
		})
	}, testkit.WithSize(420, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt := h.Tester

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
	countNear := func(r ui.Rect, want s.Color, tol int) int {
		im := tt.Image()
		x0, y0 := max(0, int(r.X)), max(0, int(r.Y))
		x1, y1 := min(im.Rect.Dx(), int(r.X+r.W)), min(im.Rect.Dy(), int(r.Y+r.H))
		n := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := im.RGBAAt(x, y)
				dr := abs(int(px.R) - int(want.R))
				dg := abs(int(px.G) - int(want.G))
				db := abs(int(px.B) - int(want.B))
				if dr <= tol && dg <= tol && db <= tol {
					n++
				}
			}
		}
		return n
	}

	slotOffsetX := staticDiffBtn.Bounds.X + 3
	plainSlotRect := ui.Rect{X: slotOffsetX, Y: plainElapsed.Y + plainElapsed.H/2 - 8, W: 16, H: 16}
	staticSlotRect := ui.Rect{X: slotOffsetX, Y: staticDiffBtn.Bounds.Y + 3, W: 16, H: 16}

	tt.MoveTo(ui.Point{X: 4, Y: 4})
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

	tt.MoveTo(ui.Point{X: staticName.X + staticName.W/2, Y: staticName.Y + staticName.H/2})
	tt.Frame()
	bgAfter := tt.Image().RGBAAt(bgSamplePt[0], bgSamplePt[1])
	if bgBefore != bgAfter {
		t.Fatalf("non-expandable row background unexpectedly changed on hover: before=%v after=%v", bgBefore, bgAfter)
	}
	if got := countNear(staticSlotRect, tok.Text.Secondary, 24); got < 12 {
		t.Fatalf("hovering row did not render FileDiff icon ink inside status slot: got %d matching pixels, want >= 12", got)
	}

	tt.MoveTo(ui.Point{X: 4, Y: 4})
	tt.Frame()
	if !bytes.Equal(plainResting, crop(staticSlotRect)) {
		t.Fatal("leaving ToolCall row did not restore resting status dot pixels")
	}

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
	if clickedExpandable != 1 || open.Peek() {
		t.Fatalf("activating focused TrailingAction: clicked=%d open=%v", clickedExpandable, open.Peek())
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestToolCallClipsRigidSlotsAtCardEdge(t *testing.T) {
	count := ui.NewSignal(1)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(96)).Children(func() {
			toolcall.ToolCall(nil, toolcall.Options{
				Name: prop.Str("Edit"), Icon: icons.File(), Status: prop.Str("Running"),
				DiffStats: func() *toolcall.DiffStats {
					n := count.Get()
					return &toolcall.DiffStats{Added: n, Deleted: n}
				},
			})
		})
	}, testkit.WithSize(320, 96), testkit.WithReduceMotion(true))
	outside := func() []byte {
		h.Frame()
		h.Frame()
		img := h.Image()
		var pixels []byte
		for y := 0; y < img.Bounds().Dy(); y++ {
			pixels = append(pixels, img.Pix[y*img.Stride+100*4:(y+1)*img.Stride]...)
		}
		return pixels
	}
	before := outside()
	count.Set(123456789)
	if !bytes.Equal(before, outside()) {
		t.Fatal("changing inline counts painted outside the card")
	}
}
