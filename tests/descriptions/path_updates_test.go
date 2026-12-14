package descriptions_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPathValueAlignsToReadingStart(t *testing.T) {
	const path = "/notes.md"
	tok := theme.Resolve(theme.AppearanceLight, false)
	textAttr := s.FontSize(tok.Typography.Body)
	if tok.Typography.UIFont != "" {
		textAttr = s.Of(s.Font(tok.Typography.UIFont), textAttr)
	}
	view := func(reference bool) func() {
		return func() {
			if !reference {
				descriptions.PathValue(path, descriptions.PathValueOptions{}).Style(s.Width(200))
				return
			}
			c := ui.Current()
			var rtl bool
			box := ui.Box().Style(s.Width(200), s.Height(tok.Typography.Body*1.5), s.Overflow(s.Clip))
			ui.Watch(c.Direction, func(dir, _ ui.Direction) {
				rtl = dir == ui.RightToLeft
				box.Repaint()
			})
			col := tok.Text.Primary
			box.Draw(func(p *ui.Painter, r ui.Rect) {
				layout := p.ShapeText(path, textAttr, 0)
				x := r.X
				if rtl {
					x += r.W - layout.Width
				}
				p.Text(layout, x, r.Y+(r.H-layout.Height)/2, col)
			})
		}
	}
	actual := testkit.New(t, view(false), testkit.WithSize(240, 40), testkit.WithMode(theme.AppearanceLight))
	expected := testkit.New(t, view(true), testkit.WithSize(240, 40), testkit.WithMode(theme.AppearanceLight))
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft, ui.LeftToRight} {
		actual.SetDirection(direction)
		expected.SetDirection(direction)
		if !bytes.Equal(actual.Image().Pix, expected.Image().Pix) {
			t.Errorf("path did not paint from the reading start in %s", direction)
		}
	}
}

func TestPathValueHonorsExplicitSubtreeDirection(t *testing.T) {
	const path = "/notes.md"
	ltrRef := testkit.New(t, func() {
		ui.Box().Direction(ui.LeftToRight).Children(func() {
			descriptions.PathValue(path, descriptions.PathValueOptions{}).Style(s.Width(200))
		})
	}, testkit.WithSize(240, 40), testkit.WithMode(theme.AppearanceLight))

	pinned := testkit.New(t, func() {
		ui.Box().Direction(ui.LeftToRight).Children(func() {
			descriptions.PathValue(path, descriptions.PathValueOptions{}).Style(s.Width(200))
		})
	}, testkit.WithSize(240, 40), testkit.WithMode(theme.AppearanceLight))

	// Flipping the window direction to RTL must not clobber the explicit LTR subtree.
	pinned.SetDirection(ui.RightToLeft)
	if !bytes.Equal(pinned.Image().Pix, ltrRef.Image().Pix) {
		t.Fatal("window SetDirection(RTL) clobbered explicit LTR subtree direction on PathValue")
	}
}

func TestPathValueEllipsisPreservesGraphemes(t *testing.T) {
	var width float32
	_ = testkit.New(t, func() {
		width = ui.Current().ShapeText("….md", s.Of(s.Font("monospace"), s.FontSize(14)), 0).Width
	}, testkit.WithSize(260, 40), testkit.WithMode(theme.AppearanceLight))
	assertPathPaint(t, "/notes/cafe\u0301.md", "….md", width, false, "monospace")
}

func TestPathValueRefitsAfterLocaleChange(t *testing.T) {
	const (
		path = "/collections/observations/半角、。A.md"
		tail = "…/半角、。A.md"
	)
	var width float32
	measure := testkit.New(t, func() {
		c := ui.Current()
		ui.Watch(c.Locale, func(_, _ string) {
			width = c.ShapeText(tail, s.Of(s.Font("monospace"), s.FontSize(14)), 0).Width
		})
	}, testkit.WithSize(240, 40), testkit.WithMode(theme.AppearanceLight))
	t.Cleanup(func() { measure.SetLocale("") })

	from, to := "zh-Hans", "ja"
	measure.SetLocale(from)
	fromWidth := width
	measure.SetLocale(to)
	if fromWidth == width {
		t.Skip("installed fonts give the same tail width in both locales")
	}
	if fromWidth > width {
		from, to = to, from
	} else {
		width = fromWidth
	}

	opts := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	opts.Typography.UIFont = "monospace"
	view := func() {
		descriptions.PathValue(path, descriptions.PathValueOptions{}).Style(s.Width(width))
	}
	actual := testkit.New(t, view, testkit.WithSize(240, 40), testkit.WithAppearanceOptions(opts))
	t.Cleanup(func() { actual.SetLocale("") })
	actual.SetLocale(from)
	actual.SetLocale(to)
	actualPix := bytes.Clone(actual.Image().Pix)

	fresh := testkit.New(t, view, testkit.WithSize(240, 40), testkit.WithAppearanceOptions(opts))
	t.Cleanup(func() { fresh.SetLocale("") })
	fresh.SetLocale(to)
	if !bytes.Equal(actualPix, fresh.Image().Pix) {
		t.Fatalf("mounted path differs from a fresh fit after switching %s to %s at %g DIPs", from, to, width)
	}
}

func TestPathValueUpdatesWithLiveInputs(t *testing.T) {
	pathSig := ui.NewSignal("/observations/first/notes.md")
	widthSig := ui.NewSignal(float32(90))
	compactSig := ui.NewSignal(false)
	monoSig := ui.NewSignal(false)

	opts := theme.AppearanceOptions{Mode: theme.AppearanceLight}
	actual := testkit.New(t, func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{compactSig.Get(), monoSig.Get()} }, func(flags [2]bool) {
			descriptions.PathValue(pathSig, descriptions.PathValueOptions{
				Compact: flags[0],
				Mono:    flags[1],
			}).Style(s.Width(func() s.Length { return s.Px(widthSig.Get()) }))
		})
	}, testkit.WithSize(380, 60), testkit.WithAppearanceOptions(opts))

	for _, change := range []struct {
		name string
		set  func()
	}{
		{"resize", func() { widthSig.Set(80) }},
		{"density", func() { compactSig.Set(true) }},
		{"font", func() { monoSig.Set(true) }},
		{"appearance", func() {
			opts.Mode = theme.AppearanceDark
			actual.SetAppearanceOptions(opts)
		}},
		{"oled", func() {
			opts.Mode = theme.AppearanceBlack
			actual.SetAppearanceOptions(opts)
		}},
		{"high-contrast", func() {
			opts.HighContrast = true
			actual.SetAppearanceOptions(opts)
		}},
		{"new path", func() { pathSig.Set("/observations/second/更新.md") }},
	} {
		t.Run(change.name, func(t *testing.T) {
			actual.Frame()
			before := bytes.Clone(actual.Image().Pix)
			change.set()
			actual.Frame()

			curPath := pathSig.Peek()
			curWidth := widthSig.Peek()
			curCompact := compactSig.Peek()
			curMono := monoSig.Peek()
			fresh := testkit.New(t, func() {
				descriptions.PathValue(curPath, descriptions.PathValueOptions{
					Compact: curCompact,
					Mono:    curMono,
				}).Style(s.Width(curWidth))
			}, testkit.WithSize(380, 60), testkit.WithAppearanceOptions(opts))

			node := actual.MustAccessByRole(ui.RoleText, curPath)
			if node.Focusable {
				t.Fatal("path took keyboard focus")
			}
			if change.name != "high-contrast" && bytes.Equal(actual.Image().Pix, before) {
				t.Fatal("change did not affect the painted frame")
			}
			if !bytes.Equal(actual.Image().Pix, fresh.Image().Pix) {
				t.Fatal("mounted path differs from a fresh render")
			}
		})
	}
}

func TestPathValueNilAndTypedNilInputsDoNotPanic(t *testing.T) {
	t.Run("nil getter", func(t *testing.T) {
		var getter func() string
		h := testkit.New(t, func() {
			descriptions.PathValue(getter, descriptions.PathValueOptions{}).Style(s.Width(180))
		}, testkit.WithSize(200, 40), testkit.WithMode(theme.AppearanceLight))
		node := h.MustAccessByRole(ui.RoleText, "")
		if node.Name != "" {
			t.Fatalf("nil getter accessible name = %q, want empty", node.Name)
		}
	})

	t.Run("typed-nil signal", func(t *testing.T) {
		var sig *ui.Signal[string]
		h := testkit.New(t, func() {
			descriptions.PathValue(sig, descriptions.PathValueOptions{}).Style(s.Width(180))
		}, testkit.WithSize(200, 40), testkit.WithMode(theme.AppearanceLight))
		node := h.MustAccessByRole(ui.RoleText, "")
		if node.Name != "" {
			t.Fatalf("typed-nil signal accessible name = %q, want empty", node.Name)
		}
	})

	t.Run("typed-nil memo", func(t *testing.T) {
		var memo *ui.Memo[string]
		h := testkit.New(t, func() {
			descriptions.PathValue(memo, descriptions.PathValueOptions{}).Style(s.Width(180))
		}, testkit.WithSize(200, 40), testkit.WithMode(theme.AppearanceLight))
		node := h.MustAccessByRole(ui.RoleText, "")
		if node.Name != "" {
			t.Fatalf("typed-nil memo accessible name = %q, want empty", node.Name)
		}
	})

	t.Run("typed-nil async", func(t *testing.T) {
		var asyncVal *ui.Async[string]
		h := testkit.New(t, func() {
			descriptions.PathValue(asyncVal, descriptions.PathValueOptions{}).Style(s.Width(180))
		}, testkit.WithSize(200, 40), testkit.WithMode(theme.AppearanceLight))
		node := h.MustAccessByRole(ui.RoleText, "")
		if node.Name != "" {
			t.Fatalf("typed-nil async accessible name = %q, want empty", node.Name)
		}
	})

	t.Run("live memo and getter update paint and accessible name", func(t *testing.T) {
		src := ui.NewSignal("/a/first.txt")
		var h *testkit.Harness
		h = testkit.New(t, func() {
			derived := ui.NewMemo(func() string { return "/memo" + src.Get() })
			ui.Column().Style(s.Width(220), s.Gap(4)).Children(func() {
				descriptions.PathValue(derived, descriptions.PathValueOptions{}).Style(s.Width(200))
				descriptions.PathValue(func() string { return "/fn" + src.Get() }, descriptions.PathValueOptions{}).Style(s.Width(200))
			})
		}, testkit.WithSize(240, 80), testkit.WithMode(theme.AppearanceLight))

		h.MustAccessByRole(ui.RoleText, "/memo/a/first.txt")
		h.MustAccessByRole(ui.RoleText, "/fn/a/first.txt")
		before := bytes.Clone(h.Image().Pix)

		src.Set("/b/second.txt")
		h.Frame()

		h.MustAccessByRole(ui.RoleText, "/memo/b/second.txt")
		h.MustAccessByRole(ui.RoleText, "/fn/b/second.txt")
		if bytes.Equal(h.Image().Pix, before) {
			t.Fatal("live memo/getter PathValue update did not change painted pixels")
		}
	})
}
