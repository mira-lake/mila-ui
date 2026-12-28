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
					for _, target := range []struct {
						name string
						box  ui.Rect
					}{{copyLabel, copyBox}, {toggle, toggleBox}} {
						tt.MoveTo(target.box.Center())
						tt.Advance(time.Second)
						tip := translationActionBounds(t, tt, ui.RoleTooltip, target.name)
						if tip.Empty() || tip.Y < target.box.Y+target.box.H {
							t.Fatalf("%q tip %v should sit below %v", target.name, tip, target.box)
						}
					}
				}
				point := toggleBox.Center()
				copyPoint := copyBox.Center()
				click := func(p ui.Point) {
					tt.MoveTo(p)
					tt.Advance(time.Second)
					tt.ClickAt(p)
					tt.Advance(time.Second)
				}
				for _, orig := range []bool{true, false} {
					click(point)
					// Text can reflow vertically between versions. Keep the original icon
					// columns and approach copy from the new position of the toggle.
					point.Y = translationActionBounds(t, tt, ui.RoleButton, copyLabel).Center().Y
					copyPoint.Y = point.Y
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
	copyPoint := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionCopy")).Center()
	fork := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionFork")).Center()
	toggle := translationActionBounds(t, tt, ui.RoleToggleButton, "Show original").Center()
	h := translationActionBounds(t, tt, ui.RoleButton, roundMetricsCopy("en", "ActionFork")).H
	if fork.X-copyPoint.X > h*1.5 || toggle.X-fork.X > h*1.5 {
		t.Fatalf("resting actions leave caption-sized gaps: %v, %v, %v", copyPoint, fork, toggle)
	}
	tt.MoveTo(copyPoint)
	tt.Frame()
	tt.MoveTo(fork)
	tt.ClickAt(fork)
	if d.forkCount.Peek() != 1 || tt.Clipboard() != "" {
		t.Fatalf("copy to fork at %v: forks=%d, clipboard=%q", fork, d.forkCount.Peek(), tt.Clipboard())
	}
	tt.MoveTo(toggle)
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

func TestTranslationReplyExpansionPastWindowCenter(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		t.Run(fmt.Sprint(dir), func(t *testing.T) {
			const width = 820
			var d speechBubbleTranslationDemo
			tt := newGalleryTester(t, func() {
				ui.Column().Style(style.Width(style.Fill), style.PaddingStart(420)).Children(func() { d.preview(400) })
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
			tt.MoveTo(rest.Center())
			tt.Advance(time.Second)
			got := toggle()
			if got.W <= rest.W || !got.Intersect(fork).Empty() || dir == ui.LeftToRight && got.X != rest.X ||
				dir == ui.RightToLeft && got.X+got.W != rest.X+rest.W {
				t.Fatalf("reply label should open away from fork %v: %v -> %v", fork, rest, got)
			}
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
					if n.Bounds.W == n.Bounds.H {
						if tip, ok := tt.AccessByRole(ui.RoleTooltip, label); !ok || tip.Offscreen || tip.Bounds.Empty() {
							t.Errorf("missing full caption for compact %q", label)
						}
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
	// The wider action slot stays wide after the label collapses.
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
