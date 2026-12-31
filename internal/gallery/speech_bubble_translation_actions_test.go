package gallery

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func translationActionBounds(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	n, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing %q", name)
	}
	return n.Bounds
}

func TestTranslationActionTargets(t *testing.T) {
	for _, tc := range []struct {
		name, locale string
		dir          ui.Direction
		reduced      bool
	}{
		{"Chinese", "zh-Hans", ui.LeftToRight, false},
		{"Reduced", "en", ui.LeftToRight, true},
		{"RTL", "en", ui.RightToLeft, false},
	} {
		for _, row := range []string{"user", "reply"} {
			t.Run(tc.name+"/"+row, func(t *testing.T) {
				const width = 760
				var d speechBubbleTranslationDemo
				tt := newGalleryTester(t, func() { d.preview(width) }, width, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.reduced}})
				tt.SetLocale(tc.locale)
				tt.SetDirection(tc.dir)
				tt.Advance(time.Second)
				tr := func(key string) string { return galleryText(tc.locale, key) }
				toggle, copyLabel := tr("translationDemoViewSentEN"), tr("bubbleCopy")
				if row == "reply" {
					toggle = i18n.TextFor(tc.locale, "translationShowOriginal", nil)
					copyLabel = roundMetricsCopy(tc.locale, "ActionCopy")
				}
				toggleBox := translationActionBounds(t, tt, ui.RoleToggleButton, toggle)
				copyBox := translationActionBounds(t, tt, ui.RoleButton, copyLabel)
				if row == "user" {
					gap := width - (toggleBox.X + toggleBox.W)
					if tc.dir == ui.RightToLeft {
						gap = toggleBox.X
					}
					if gap < -1 || gap > 1 || toggleBox.W != copyBox.W || toggleBox.Y != copyBox.Y || toggleBox.H != copyBox.H {
						t.Fatalf("expected matching icons at the trailing edge, got copy %v, translation %v, gap %v", copyBox, toggleBox, gap)
					}
				}
				point := toggleBox.Center()
				click := func(p ui.Point) {
					tt.MoveTo(p)
					tt.Advance(time.Second)
					tt.ClickAt(p)
					tt.Advance(time.Second)
				}
				for _, orig := range []bool{true, false} {
					// Repeat with the copy receipt still active.
					if row == "reply" {
						label := i18n.TextFor(tc.locale, "translationShowOriginal", nil)
						if !orig {
							label = i18n.TextFor(tc.locale, "translationShowTranslated", nil)
						}
						box := translationActionBounds(t, tt, ui.RoleToggleButton, label)
						point = box.Center()
						if tc.dir == ui.LeftToRight {
							point.X = box.X + toggleBox.W/2
						} else {
							point.X = box.X + box.W - toggleBox.W/2
						}
					}
					click(point)
					// Text can reflow vertically between versions. Approach the
					// visible copy icon from the anchored translation icon.
					point.Y = translationActionBounds(t, tt, ui.RoleButton, copyLabel).Center().Y
					tt.MoveTo(point)
					tt.Advance(time.Second)
					want := tr("translationDemoUserNative")
					if orig {
						want = tr("translationDemoUserSentEN")
					}
					if row == "reply" {
						key := "translationDemoReplyTrans"
						if orig {
							key = "translationDemoReplyOrig"
						}
						want = tr(key) + "\n\n```go\nbutton.Button(\"" + tr("translationDemoLiteral") + "\", button.Options{\n\tStyle: button.Style{Variant: button.Danger},\n})\n```"
					}
					tt.SetClipboard("")
					copyAt := translationActionBounds(t, tt, ui.RoleButton, copyLabel)
					copyPoint := copyAt.Center()
					if row == "user" {
						copyPoint.X = copyAt.X + copyBox.W/2
						if tc.dir == ui.LeftToRight {
							copyPoint.X = copyAt.X + copyAt.W - copyBox.W/2
						}
					}
					click(copyPoint)
					if got := tt.Clipboard(); got != want {
						t.Fatalf("copy at %v after toggle at %v: got %q, want %q (user original=%v, reply=%v)", copyPoint, point, got, want, d.userOriginal.Peek(), d.replyView.Peek())
					}
					if row == "reply" {
						if (d.replyView.Peek() == sessioncanvas.TranslationViewOriginal) != orig || d.userOriginal.Peek() {
							t.Fatal("wrong reply selection")
						}
					} else if d.userOriginal.Peek() != orig || d.replyView.Peek() != sessioncanvas.TranslationViewTranslated {
						t.Fatal("wrong user selection")
					}
				}
			})
		}
	}
}

func TestTranslationReplyNeighbors(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	// The same points must target the same actions throughout a sweep.
	actions := func() [3]ui.Rect {
		return [3]ui.Rect{
			translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionCopy")),
			translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionFork")),
			translationActionBounds(t, tt, ui.RoleToggleButton, "Show original"),
		}
	}
	rest := actions()
	copyPoint, fork, toggle := rest[0].Center(), rest[1].Center(), rest[2].Center()
	h := rest[1].H
	if fork.X-copyPoint.X > h*1.5 || toggle.X-fork.X > h*1.5 {
		t.Fatalf("resting actions leave caption-sized gaps: %v, %v, %v", copyPoint, fork, toggle)
	}
	for i, label := range []string{roundMetricsCopy("en", "ActionCopy"), roundMetricsCopy("en", "ActionFork"), "Show original"} {
		tt.MoveTo(rest[i].Center())
		tt.Advance(time.Second)
		if got := actions(); got != rest {
			t.Fatalf("hover moved targets: %v -> %v", rest, got)
		}
		requireExpandedAction(t, tt, label)
	}
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(time.Second)
	if got := actions(); got != rest {
		t.Fatalf("leaving did not restore icons: %v, want %v", got, rest)
	}
	tt.ClickAt(copyPoint)
	tt.Advance(200 * time.Millisecond)
	if tt.Clipboard() == "" || !tt.HasExactText("Copied") || actions() != rest {
		t.Fatal("copy receipt missing or changed the layout")
	}
	tt.SetClipboard("")
	tt.MoveTo(fork)
	tt.ClickAt(fork)
	if d.forkCount.Peek() != 1 || tt.Clipboard() != "" {
		t.Fatalf("copy to fork at %v: forks=%d, clipboard=%q", fork, d.forkCount.Peek(), tt.Clipboard())
	}
	tt.MoveTo(toggle)
	tt.Advance(time.Second)
	tt.ClickAt(toggle)
	if d.forkCount.Peek() != 1 || d.replyView.Peek() != sessioncanvas.TranslationViewOriginal {
		t.Fatalf("fork to toggle at %v: forks=%d, view=%v", toggle, d.forkCount.Peek(), d.replyView.Peek())
	}
	tt.MoveTo(fork)
	tt.ClickAt(fork)
	if d.forkCount.Peek() != 2 || d.replyView.Peek() != sessioncanvas.TranslationViewOriginal {
		t.Fatal("toggle to fork changed reply view")
	}
}

func TestTranslationCopySourceChanges(t *testing.T) {
	var d speechBubbleTranslationDemo
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { ui.Show(mounted.Get, func() { d.preview(760) }) }, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	p := translationActionBounds(t, tt, ui.RoleButton, galleryText("en", "bubbleCopy")).Center()
	tt.MoveTo(p)
	d.setSessionView(sessioncanvas.TranslationViewOriginal)
	tt.Frame()
	tt.ClickAt(p)
	if tt.Clipboard() != galleryText("en", "translationDemoUserSentEN") {
		t.Fatal("hover retained stale source")
	}
	tt.SetClipboard("unchanged")
	tt.PressButton(p, 0, 1)
	d.setSessionView(sessioncanvas.TranslationViewTranslated)
	tt.Frame()
	tt.ReleaseButton(p, 0)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("held copy used a replacement source")
	}
	tt.PressButton(p, 0, 1)
	mounted.Set(false)
	tt.Frame()
	tt.ReleaseButton(p, 0)
	if tt.Clipboard() != "unchanged" {
		t.Fatal("unmounted button copied on release")
	}
}

func TestTranslationExpansionInsideMessageColumn(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			const width = 1200
			var d speechBubbleTranslationDemo
			var column ui.Element
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.PaddingStart(600)).Children(func() {
					column = ui.Column().Style(style.Width(400), style.Overflow(style.Clip)).Children(func() { d.preview(400) })
				})
			}, width, 1440, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale("en")
			tt.SetDirection(dir)
			tt.Advance(time.Second)
			toggle := func() ui.Rect { return translationActionBounds(t, tt, ui.RoleToggleButton, "Show original") }
			fork := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionFork"))
			rest := toggle()
			if dir == ui.LeftToRight && rest.Center().X <= width/2 || dir == ui.RightToLeft && rest.Center().X >= width/2 {
				t.Fatalf("toggle must be past the window midpoint, got %v", rest)
			}
			// Tester's Find sees the painted overlay before the button's own name.
			inside := func(label string, icon ui.Rect, towardStart bool) {
				t.Helper()
				requireExpandedAction(t, tt, label)
				caption, ok := tt.Find(label)
				row := column.Bounds()
				left := towardStart != (dir == ui.RightToLeft)
				if !ok || caption.X < row.X || caption.X+caption.W > row.X+row.W ||
					(left && caption.X+caption.W > icon.X) || (!left && caption.X < icon.X+icon.W) {
					t.Errorf("%q caption %v must extend inward from %v within %v", label, caption, icon, row)
				}
			}
			user := galleryText("en", "translationDemoViewSentEN")
			userBox := translationActionBounds(t, tt, ui.RoleToggleButton, user)
			tt.MoveTo(userBox.Center())
			tt.Advance(time.Second)
			inside(user, userBox, true)
			copyLabel := roundMetricsCopy("en", "ActionCopy")
			copyBox := translationActionBounds(t, tt, ui.RoleButton, copyLabel)
			tt.MoveTo(copyBox.Center())
			tt.Advance(time.Second)
			inside(copyLabel, copyBox, false)
			tt.ClickAt(copyBox.Center())
			tt.Advance(200 * time.Millisecond)
			receipt, ok := tt.Find("Copied")
			if !ok || receipt.X < column.Bounds().X || receipt.X+receipt.W > column.Bounds().X+column.Bounds().W {
				t.Errorf("receipt %v outside %v", receipt, column.Bounds())
			}
			tt.MoveTo(fork.Center())
			tt.Advance(200 * time.Millisecond)
			inside(roundMetricsCopy("en", "ActionFork"), fork, false)
			tt.MoveTo(rest.Center())
			tt.Advance(time.Second)
			got := toggle()
			inside("Show original", rest, false)
			if got != rest || translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionFork")) != fork {
				t.Fatalf("translation or fork moved: %v -> %v", rest, got)
			}
			tt.MoveTo(ui.Point{X: 1, Y: 1})
			tt.Advance(time.Second)
			if err := tt.Focus("Show original"); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(fork.Center())
			tt.ClickAt(fork.Center())
			if d.forkCount.Peek() != 1 || d.replyView.Peek() != sessioncanvas.TranslationViewTranslated {
				t.Fatal("focused translation toggle intercepted fork")
			}
		})
	}
}

func TestTranslationActionsNarrow(t *testing.T) {
	for _, width := range []float32{180, 260, 320} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprint(width, "-", dir), func(t *testing.T) {
				var d speechBubbleTranslationDemo
				tt := newGalleryTester(t, func() { d.preview(width) }, width, 1900)
				tt.SetLocale("en")
				tt.SetDirection(dir)
				tt.Advance(time.Second)
				if width >= 260 && !tt.HasText(workCopy("en", "Completed")) {
					t.Error("missing outcome at rest")
				}
				for _, label := range []string{galleryText("en", "translationDemoViewSentEN"), "Show original"} {
					point := translationActionBounds(t, tt, ui.RoleToggleButton, label).Center()
					tt.MoveTo(point)
					tt.Advance(time.Second)
					n, ok := tt.AccessByRole(ui.RoleToggleButton, label)
					if !ok || n.Offscreen || n.Bounds != n.UnclippedBounds {
						t.Errorf("%q cut off: bounds %v, full %v", label, n.Bounds, n.UnclippedBounds)
					}
					if n.Bounds.Center() != point {
						t.Fatalf("%q moved from %v to %v", label, point, n.Bounds)
					}
					if tip, ok := tt.AccessByRole(ui.RoleTooltip, label); !ok || tip.Offscreen || tip.Bounds.Empty() {
						requireExpandedAction(t, tt, label)
					}
					tt.ClickAt(point)
					tt.MoveTo(ui.Point{X: 1, Y: 1})
					tt.Advance(time.Second)
				}
				if !d.userOriginal.Peek() || d.replyView.Peek() != sessioncanvas.TranslationViewOriginal {
					t.Error("wrong actions after activating the two toggles")
				}
			})
		}
	}
}

func TestTranslationReplyLocaleDuringFocus(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960)
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	if err := tt.Focus(i18n.TextFor("zh-Hans", "translationShowOriginal", nil)); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if !tt.Focused("Show original") {
		t.Fatal("lost focus on locale change")
	}
	requireExpandedAction(t, tt, "Show original")
	checkTranslationReadingsAfterBlur(t, tt)
}

func TestTranslationReplyResizeDuringFocus(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 320, 1500)
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if err := tt.Focus("Show original"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Resize(760, 1500)
	tt.Advance(time.Second)
	if !tt.Focused("Show original") {
		t.Fatal("lost translation focus on resize")
	}
	requireExpandedAction(t, tt, "Show original")
	checkTranslationReadingsAfterBlur(t, tt)
}

func checkTranslationReadingsAfterBlur(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Focus(galleryText("en", "bubbleCopy")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	copyAt := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionCopy"))
	result, ok := tt.AccessNamed(workCopy("en", "Completed"))
	y := result.Bounds.Center().Y
	if !ok || result.Offscreen || result.Bounds.Empty() || y < copyAt.Y || y >= copyAt.Y+copyAt.H {
		t.Fatalf("readings did not return to the action row: %v, %v", result.Bounds, copyAt)
	}
}

func TestTranslationReplyCopyTabOrder(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960, ui.TesterOptions{})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	copyBox := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionCopy"))
	tt.ClickAt(copyBox.Center())
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	fork := roundMetricsCopy("en", "ActionFork")
	if !tt.Focused(fork) {
		t.Fatal("Tab after copying the reply skipped the adjacent fork button")
	}
	tt.Advance(time.Second)
	requireExpandedAction(t, tt, fork)
	if tt.HasExactText("Copied") {
		t.Fatal("the old copy receipt covers the focused fork button")
	}
}

func TestTranslationLiteralFocusOutline(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960, ui.TesterOptions{})
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	label := galleryText("zh-Hans", "translationDemoLiteral")
	r := translationActionBounds(t, tt, ui.RoleButton, label)
	if err := tt.Focus(galleryText("zh-Hans", "bubbleCopy")); err != nil {
		t.Fatal(err)
	}
	before := tt.Image()
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Advance(200 * time.Millisecond)
	if !tt.Focused(label) {
		t.Fatal("literal did not receive keyboard focus")
	}
	after := tt.Image()
	x := int(r.Center().X)
	for y := int(r.Y+r.H) + 2; y < int(r.Y+r.H)+6; y++ {
		if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
			return
		}
	}
	t.Fatalf("focus outline missing below literal at %v", r)
}

func requireExpandedAction(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, label); ok {
		t.Fatalf("%q appeared as a tooltip instead of expanding", label)
	}
	count := 0
	for _, text := range tt.Texts() {
		if text == label {
			count++
		}
	}
	if count < 2 {
		t.Fatalf("missing expanded text for %q", label)
	}
}

func TestTranslationReceiptCoversWholeNeighbor(t *testing.T) {
	var d speechBubbleTranslationDemo
	tt := newGalleryTester(t, func() { d.preview(760) }, 760, 960, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("zh-Hans")
	tt.Advance(time.Second)
	copyBox := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("zh-Hans", "ActionCopy"))
	toggle := translationActionBounds(t, tt, ui.RoleToggleButton, i18n.TextFor("zh-Hans", "translationShowOriginal", nil))
	before := tt.Image()
	tt.ClickAt(copyBox.Center())
	tt.Advance(200 * time.Millisecond)
	if !tt.HasExactText("已复制") {
		t.Fatal("missing copy receipt")
	}
	after := tt.Image()
	y := int(toggle.Center().Y)
	x := int(toggle.X+toggle.W) - 1
	if before.RGBAAt(x, y) == after.RGBAAt(x, y) {
		t.Fatal("receipt left the far edge of the translation button exposed")
	}
	tt.ClickAt(toggle.Center())
	if d.replyView.Peek() != sessioncanvas.TranslationViewOriginal {
		t.Fatal("receipt intercepted the translation button")
	}
}
