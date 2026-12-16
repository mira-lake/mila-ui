package hovercard_test

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoverCardInertAnchorsPreserveParentRowOnClick(t *testing.T) {
	var scope hovercard.Scope
	textRowClicks := 0
	boxRowClicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(400), s.Padding(20), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Padding(12), s.Width(240)).OnClick(func() {
				textRowClicks++
			}).Children(func() {
				lbl := ui.Text("Inert Text Anchor")
				hovercard.HoverCard(lbl, hovercard.Options{
					ID:        "text-anchor",
					Scope:     &scope,
					OpenDelay: -1,
				}, func() { ui.Text("Text Preview") })
			})

			ui.Row().Style(s.Padding(12), s.Width(240)).OnClick(func() {
				boxRowClicks++
			}).Children(func() {
				box := ui.Box().Style(s.Width(140), s.Height(28)).Label("Inert Box Anchor").Children(func() {
					ui.Text("Box Label")
				})
				hovercard.HoverCard(box, hovercard.Options{
					ID:        "box-anchor",
					Scope:     &scope,
					OpenDelay: -1,
				}, func() { ui.Text("Box Preview") })
			})
		})
	}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

	// Click inert Text anchor: hover opens preview, click dismisses preview and fires parent row OnClick once.
	textRect := h.MustFind("Inert Text Anchor")
	textPt := ui.Point{X: textRect.X + textRect.W/2, Y: textRect.Y + textRect.H/2}
	h.MoveTo(textPt)
	if !scope.IsOpen() || !h.HasText("Text Preview") {
		t.Fatal("hovering inert Text anchor did not open HoverCard")
	}
	h.ClickAt(textPt)
	if textRowClicks != 1 {
		t.Fatalf("clicking inert Text anchor fired parent row OnClick %d times, want 1", textRowClicks)
	}
	if scope.IsOpen() {
		t.Fatal("clicking inert Text anchor did not dismiss HoverCard")
	}

	// Click inert Box anchor: hover opens preview, click dismisses preview and fires parent row OnClick once.
	boxRect := h.MustFind("Inert Box Anchor")
	boxPt := ui.Point{X: boxRect.X + boxRect.W/2, Y: boxRect.Y + boxRect.H/2}
	h.MoveTo(boxPt)
	if !scope.IsOpen() || !h.HasText("Box Preview") {
		t.Fatal("hovering inert Box anchor did not open HoverCard")
	}
	h.ClickAt(boxPt)
	if boxRowClicks != 1 {
		t.Fatalf("clicking inert Box anchor fired parent row OnClick %d times, want 1", boxRowClicks)
	}
	if scope.IsOpen() {
		t.Fatal("clicking inert Box anchor did not dismiss HoverCard")
	}
}

func TestHoverCardAnchorKindsPreserveOnHoverInBothOrdersAndTextAncestorDisable(t *testing.T) {
	bmp := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	cv := ui.NewCanvas(24, 24)

	for _, kind := range []string{"text", "image", "icon", "canvas-image"} {
		for _, order := range []string{"caller-before", "caller-after"} {
			t.Run(kind+"/"+order, func(t *testing.T) {
				var scope hovercard.Scope
				var callerEvents []bool

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(400), s.Height(240), s.Padding(24)).Children(func() {
						var anchor ui.Element
						switch kind {
						case "text":
							anchor = ui.Text("Leaf Anchor")
						case "image":
							anchor = ui.Image(bmp).Style(s.Width(32), s.Height(32)).Label("Image Anchor")
						case "icon":
							anchor = ui.Icon(icons.Info()).Style(s.Width(24), s.Height(24)).Label("Icon Anchor")
						case "canvas-image":
							anchor = ui.Image(cv.Bitmap()).Style(s.Width(32), s.Height(32)).Label("Canvas Anchor")
						}
						if order == "caller-before" {
							anchor.OnHover(func(in bool) { callerEvents = append(callerEvents, in) })
						}
						hovercard.HoverCard(anchor, hovercard.Options{
							ID:         kind,
							Scope:      &scope,
							OpenDelay:  -1,
							CloseDelay: -1,
						}, func() { ui.Text("Kind Preview") })
						if order == "caller-after" {
							anchor.OnHover(func(in bool) { callerEvents = append(callerEvents, in) })
						}
					})
				}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

				var name string
				switch kind {
				case "text":
					name = "Leaf Anchor"
				case "image":
					name = "Image Anchor"
				case "icon":
					name = "Icon Anchor"
				case "canvas-image":
					name = "Canvas Anchor"
				}
				r := h.MustFind(name)
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				away := ui.Point{X: 440, Y: 260}

				h.MoveTo(pt)
				if !scope.IsOpen() || !h.HasText("Kind Preview") {
					t.Fatalf("%s/%s: hover did not open preview", kind, order)
				}
				if !slices.Equal(callerEvents, []bool{true}) {
					t.Fatalf("%s/%s: caller OnHover enter events = %v, want [true]", kind, order, callerEvents)
				}

				h.MoveTo(away)
				h.Frame()
				if scope.IsOpen() {
					t.Fatalf("%s/%s: leaving anchor did not close preview", kind, order)
				}
				if !slices.Equal(callerEvents, []bool{true, false}) {
					t.Fatalf("%s/%s: caller OnHover leave events = %v, want [true false]", kind, order, callerEvents)
				}
			})
		}
	}

	t.Run("text anchor with external Hovered closes on ancestor disable and preserves caller OnHover", func(t *testing.T) {
		var scope hovercard.Scope
		parentDis := ui.NewSignal(false)
		extHover := ui.NewSignal(true)
		var callerHover []bool

		h := testkit.New(t, func() {
			ui.Row().Disabled(parentDis.Get).Style(s.Padding(24)).Children(func() {
				lbl := ui.Text("Status Text").OnHover(func(in bool) {
					callerHover = append(callerHover, in)
				})
				hovercard.HoverCard(lbl, hovercard.Options{
					ID:        "text-ext",
					Scope:     &scope,
					Hovered:   extHover.Get,
					OpenDelay: -1,
				}, func() { ui.Text("Text Ext Preview") })
			})
		}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))

		// External Hovered=true opens preview on first confirmed InView.
		h.Frame()
		h.Frame()
		if !scope.IsOpen() || !h.HasText("Text Ext Preview") {
			t.Fatal("text anchor with initial external Hovered=true did not open")
		}

		// Disabling ancestor closes preview even while external Hovered remains true.
		parentDis.Set(true)
		h.Frame()
		h.Frame()
		if scope.IsOpen() || h.HasText("Text Ext Preview") {
			t.Fatal("disabling ancestor did not close HoverCard on Text anchor with external Hovered=true")
		}

		// Re-enabling and hovering confirms caller OnHover was never clobbered.
		parentDis.Set(false)
		h.Frame()
		r := h.MustFind("Status Text")
		h.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if len(callerHover) == 0 || !callerHover[len(callerHover)-1] {
			t.Fatalf("caller OnHover on Text anchor was lost: %v", callerHover)
		}
	})
}

func TestScopeCloseCancelsOverwrittenPendingDwellTimers(t *testing.T) {
	var scope hovercard.Scope
	hovA := ui.NewSignal(false)
	hovB := ui.NewSignal(false)
	var opened []string

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24)).Children(func() {
			a := ui.Button("Anchor A")
			hovercard.HoverCard(a, hovercard.Options{
				ID:        "a",
				Scope:     &scope,
				Hovered:   hovA.Get,
				OpenDelay: 200 * time.Millisecond,
				OnOpenChange: func(open bool) {
					if open {
						opened = append(opened, "a")
					}
				},
			}, func() { ui.Text("Preview A") })

			b := ui.Button("Anchor B")
			hovercard.HoverCard(b, hovercard.Options{
				ID:        "b",
				Scope:     &scope,
				Hovered:   hovB.Get,
				OpenDelay: 200 * time.Millisecond,
				OnOpenChange: func(open bool) {
					if open {
						opened = append(opened, "b")
					}
				},
			}, func() { ui.Text("Preview B") })
		})
	}, testkit.WithSize(480, 240), testkit.WithReduceMotion(true))

	// Anchor A enters cold-start dwell.
	hovA.Set(true)
	h.Frame()
	h.Advance(50 * time.Millisecond)

	// Anchor B enters cold-start dwell while A's dwell is still running, replacing pendingCB.
	hovB.Set(true)
	h.Frame()
	h.Advance(50 * time.Millisecond)

	// Close scope before either deadline expires.
	scope.Dismiss()
	h.Frame()

	// Advance well past both dwell deadlines; neither A nor B may open.
	h.Advance(500 * time.Millisecond)
	if scope.IsOpen() || len(opened) != 0 || h.HasText("Preview A") || h.HasText("Preview B") {
		t.Fatalf("overwritten pending dwell opened after Scope.Close: open=%v opened=%v texts=%v", scope.IsOpen(), opened, h.Texts())
	}
}

func TestSummaryResolvesSymbolicIconColorAcrossThemesAndDynamicThemed(t *testing.T) {
	makeTheme := func(accent s.Color) *ui.Theme {
		base := *theme.Resolve(theme.AppearanceLight, false).Native
		base.Accent = accent
		return &base
	}
	blueTheme := makeTheme(s.Hex("#2563eb"))
	amberTheme := makeTheme(s.Hex("#d97706"))

	renderIconWell := func(native *ui.Theme, iconColor s.Color) []byte {
		h := testkit.New(t, func() {
			ui.Themed(native).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				hovercard.Summary(hovercard.SummaryOptions{
					Icon:      icons.Info(),
					IconColor: iconColor,
					Title:     prop.Str("Summary"),
				})
			})
		}, testkit.WithSize(200, 90), testkit.WithMode(theme.AppearanceLight))
		// Crop around the 36x36 icon well at (12, 12).
		img := h.Image()
		var out []byte
		for y := 12; y < 48; y++ {
			for x := 12; x < 48; x++ {
				px := img.RGBAAt(x, y)
				out = append(out, px.R, px.G, px.B, px.A)
			}
		}
		return out
	}

	blueSymbolic := renderIconWell(blueTheme, s.Palette.Accent)
	blueResolved := renderIconWell(blueTheme, blueTheme.Resolve(s.Palette.Accent))
	if !bytes.Equal(blueSymbolic, blueResolved) {
		t.Fatal("blue theme: symbolic s.Palette.Accent IconColor did not match resolved accent pixels")
	}

	amberSymbolic := renderIconWell(amberTheme, s.Palette.Accent)
	amberResolved := renderIconWell(amberTheme, amberTheme.Resolve(s.Palette.Accent))
	if !bytes.Equal(amberSymbolic, amberResolved) {
		t.Fatal("amber theme: symbolic s.Palette.Accent IconColor did not match resolved accent pixels")
	}
	if bytes.Equal(blueSymbolic, amberSymbolic) {
		t.Fatal("symbolic s.Palette.Accent produced identical pixels across blue and amber themes")
	}

	// Verify live dynamic ui.Themed(signal) switch updates Summary IconColor pixels.
	subTheme := ui.NewSignal(blueTheme)
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			hovercard.Summary(hovercard.SummaryOptions{
				Icon:      icons.Info(),
				IconColor: s.Palette.Accent,
				Title:     prop.Str("Live Summary"),
			})
		})
	}, testkit.WithSize(200, 90), testkit.WithMode(theme.AppearanceLight))

	sampleWell := func() []byte {
		img := h.Image()
		var out []byte
		for y := 12; y < 48; y++ {
			for x := 12; x < 48; x++ {
				px := img.RGBAAt(x, y)
				out = append(out, px.R, px.G, px.B, px.A)
			}
		}
		return out
	}
	h.Frame()
	before := sampleWell()
	subTheme.Set(amberTheme)
	h.Frame()
	h.Frame()
	after := sampleWell()
	if bytes.Equal(before, after) {
		t.Fatal("dynamic ui.Themed(signal) switch did not repaint Summary symbolic IconColor")
	}
	// Ensure pixels are not collapsed to black.
	hasChromatic := false
	for i := 0; i+3 < len(after); i += 4 {
		c := color.RGBA{R: after[i], G: after[i+1], B: after[i+2], A: after[i+3]}
		if int(c.R)-int(c.B) > 25 {
			hasChromatic = true
			break
		}
	}
	if !hasChromatic {
		t.Fatal("amber Summary icon well lost chromatic hue")
	}
}

func TestHoverCardLiveInteractiveToggleRebuildsRoleFocusAndDescribedBy(t *testing.T) {
	var scope hovercard.Scope
	interactive := ui.NewSignal(false)
	hovered := ui.NewSignal(false)
	actionClicks := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480), s.Height(300), s.Padding(24)).Children(func() {
			anchor := ui.Button("Target")
			ui.DynamicOn(interactive.Get, func(inter bool) {
				hovercard.HoverCard(anchor, hovercard.Options{
					ID:          "live-int",
					Scope:       &scope,
					Interactive: inter,
					Hovered:     hovered.Get,
					OpenDelay:   -1,
				}, func() {
					ui.Column().Style(s.Gap(6)).Children(func() {
						ui.Text("Preview detail")
						ui.Button("Open details").OnClick(func() { actionClicks++ })
					})
				})
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))

	hovered.Set(true)
	moveToHoverTrigger(t, h, "Target")
	if !scope.IsOpen() {
		t.Fatal("setup: HoverCard did not open")
	}
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("expected RoleTooltip while Interactive=false")
	}
	if desc := h.MustAccessByRole(ui.RoleButton, "Target").Description; desc == "" {
		t.Fatal("expected anchor DescribedBy while Interactive=false")
	}

	// Remount with Interactive=true: panel switches to RoleDialog without DescribedBy.
	interactive.Set(true)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleDialog, ""); !ok {
		t.Fatal("toggling Interactive=true did not switch panel to RoleDialog")
	}
	if desc := h.MustAccessByRole(ui.RoleButton, "Target").Description; desc != "" {
		t.Fatalf("toggling Interactive=true kept stale anchor Description %q", desc)
	}

	// Focus inside dialog keeps it open after pointer leaves, and Escape returns focus to anchor.
	hovered.Set(false)
	btn := h.MustFind("Open details")
	h.ClickAt(ui.Point{X: btn.X + btn.W/2, Y: btn.Y + btn.H/2})
	if actionClicks != 1 {
		t.Fatalf("expected Open details click inside interactive panel, got %d", actionClicks)
	}
	h.MoveTo(ui.Point{X: 480, Y: 290})
	h.Advance(hovercard.DefaultCloseDelay + 100*time.Millisecond)
	if !scope.IsOpen() {
		t.Fatal("interactive panel did not stay open while focused after remount")
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if scope.IsOpen() || !h.Focused("Target") {
		t.Fatalf("Escape after remount to Interactive=true failed: open=%v focused=%v", scope.IsOpen(), h.Focused("Target"))
	}

	// Reopen with Interactive=true, then remount back to Interactive=false.
	h.MoveTo(ui.Point{X: 480, Y: 290})
	h.Frame()
	hovered.Set(true)
	moveToHoverTrigger(t, h, "Target")
	if !scope.IsOpen() {
		t.Fatal("setup: failed to reopen with Interactive=true")
	}
	interactive.Set(false)
	h.Frame()
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("toggling Interactive=false did not restore RoleTooltip")
	}
	if desc := h.MustAccessByRole(ui.RoleButton, "Target").Description; desc == "" {
		t.Fatal("toggling Interactive=false did not restore anchor DescribedBy")
	}
}

func TestHoverCardMidAnimationReduceMotionSnapsImmediately(t *testing.T) {
	for _, source := range []string{"scope", "system", "window-inactive"} {
		t.Run(source, func(t *testing.T) {
			var scope hovercard.Scope
			reduceOpt := ui.NewSignal(false)

			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduceOpt, func() {
					ui.Column().Style(s.Width(420), s.Height(240), s.Padding(24)).Children(func() {
						anchor := ui.Button("Animated")
						hovercard.HoverCard(anchor, hovercard.Options{
							ID:         "anim",
							Scope:      &scope,
							OpenDelay:  -1,
							CloseDelay: -1,
						}, func() { ui.Text("Animated Preview") })
					})
				})
			}, testkit.WithSize(460, 260))

			setNoMotion := func(on bool) {
				switch source {
				case "scope":
					reduceOpt.Set(on)
				case "system":
					h.SetReduceMotion(on)
				case "window-inactive":
					h.SetWindowActive(!on)
				}
			}

			// Enter animation halfway through -> enable reduced/inactive -> snaps to settled immediately.
			moveToHoverTrigger(t, h, "Animated")
			h.Advance(40 * time.Millisecond)
			if !h.FrameRequested() {
				t.Fatal("setup: enter animation not running at 40ms")
			}
			setNoMotion(true)
			h.Frame()
			if h.FrameRequested() || !scope.IsOpen() || !h.HasText("Animated Preview") {
				t.Fatalf("mid-enter %s did not snap immediately: pending=%v open=%v hasText=%v",
					source, h.FrameRequested(), scope.IsOpen(), h.HasText("Animated Preview"))
			}

			// Restore motion so exit animates, then re-trigger mid-exit.
			setNoMotion(false)
			h.Frame()
			h.MoveTo(ui.Point{X: 430, Y: 230})
			h.Advance(30 * time.Millisecond)
			if !h.FrameRequested() || !h.HasText("Animated Preview") {
				t.Fatal("setup: exit animation not running at 30ms")
			}
			setNoMotion(true)
			h.Frame()
			if h.FrameRequested() || h.HasText("Animated Preview") {
				t.Fatalf("mid-exit %s did not snap and unmount immediately: pending=%v hasText=%v",
					source, h.FrameRequested(), h.HasText("Animated Preview"))
			}
		})
	}
}

func TestHoverCardInitialExternalHoveredStartsColdDwellOnFirstInView(t *testing.T) {
	var scope hovercard.Scope
	extHover := ui.NewSignal(true)
	opens := 0

	h := testkit.New(t, func() {
		ui.Row().Style(s.Padding(24), s.Gap(24)).Children(func() {
			ui.Text("Sibling Cell")
			anchor := ui.Button("Preview Trigger")
			hovercard.HoverCard(anchor, hovercard.Options{
				ID:        "init-ext",
				Scope:     &scope,
				Hovered:   extHover.Get,
				OpenDelay: 160 * time.Millisecond,
				OnOpenChange: func(open bool) {
					if open {
						opens++
					}
				},
			}, func() { ui.Text("Initial Hovered Preview") })
		})
	}, testkit.WithSize(480, 240), testkit.WithReduceMotion(true))

	// Place pointer over sibling (never over anchor), and never toggle extHover.
	sib := h.MustFind("Sibling Cell")
	h.MoveTo(ui.Point{X: sib.X + sib.W/2, Y: sib.Y + sib.H/2})
	h.Frame()

	// Should still be waiting during cold-start dwell.
	h.Advance(80 * time.Millisecond)
	if scope.IsOpen() || opens != 0 {
		t.Fatalf("opened before cold-start dwell completed: open=%v opens=%d", scope.IsOpen(), opens)
	}

	// Advancing past cold-start dwell opens preview once without needing a false->true edge.
	h.Advance(120 * time.Millisecond)
	if !scope.IsOpen() || opens != 1 || !h.HasText("Initial Hovered Preview") {
		t.Fatalf("initial external Hovered=true did not open after dwell: open=%v opens=%d hasText=%v",
			scope.IsOpen(), opens, h.HasText("Initial Hovered Preview"))
	}
}
