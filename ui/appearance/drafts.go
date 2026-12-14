package appearance

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	uimount "github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (p *panel) initDrafts() {
	f := &p.font
	f.id, f.draft = ui.NewSignal("follow"), ui.NewSignal("")
	p.tint = ui.NewSignal(p.value.Peek().Theme.Tint)
	p.preview = ui.NewMemoFunc(func() *SettingsValue {
		v := p.value.Get()
		v.Theme.Tint = p.tint.Get()
		return &v
	}, func(a, b *SettingsValue) bool { return *a == *b })
	var (
		hasSnap   bool
		prevReset = p.state.reset.Peek()
		nextFont  string
		nextReset uint64
		snapRev   uint64
	)
	readers.WatchUint64(func() uint64 {
		font := p.value.Get().Theme.Typography.ReadingFont
		reset := p.state.reset.Get()
		if !hasSnap || font != nextFont || reset != nextReset {
			hasSnap = true
			nextFont = font
			nextReset = reset
			snapRev++
		}
		return snapRev
	}, func(_, _ uint64) {
		resetChanged := nextReset != prevReset
		prevReset = nextReset
		if resetChanged {
			f.draft.Set("")
		}
		if resetChanged || nextFont != f.shared {
			f.sync(nextFont)
		}
	})
}

func (p *panel) tintRow(sc *settings.Scope) {
	var edit settings.SliderEdit
	read := func() (theme.Tint, uint64) {
		return p.value.Get().Theme.Tint, p.state.reset.Get()
	}
	peek := func() (t theme.Tint, r uint64) {
		readers.Untrack(func() { t, r = read() })
		return t, r
	}
	baseTint, baseReset := peek()
	source := ui.NewSignal(baseTint)
	var (
		hasSnap   bool
		nextTint  theme.Tint
		nextReset uint64
		snapRev   uint64
	)
	readers.WatchUint64(func() uint64 {
		t, r := read()
		if !hasSnap || t != nextTint || r != nextReset {
			hasSnap = true
			nextTint = t
			nextReset = r
			snapRev++
		}
		return snapRev
	}, func(_, _ uint64) {
		if nextTint != baseTint || nextReset != baseReset {
			baseTint, baseReset = nextTint, nextReset
			source.Set(nextTint)
			edit.ResetDraft()
		}
		p.tint.Set(nextTint)
	})
	valid := func() bool {
		if !*p.alive {
			return false
		}
		t, r := peek()
		return t == baseTint && r == baseReset
	}
	preview := func(next theme.Tint) {
		p.tint.Set(next)
		if cb := p.opts.OnTintPreview; cb != nil {
			cb(next)
		}
	}
	commit := func() {
		if !valid() || !p.enabled() {
			return
		}
		next := source.Peek()
		if cb := p.opts.OnTintCommit; cb != nil {
			cb(next)
		}
		if *p.alive {
			acceptedTint, _ := peek()
			source.Set(acceptedTint)
			if acceptedTint != next {
				edit.ResetDraft()
			}
			p.tint.Set(acceptedTint)
		}
	}
	sc.TintRow(&edit, source, settings.TintRowOptions{
		Title:       p.label("appearanceTintTitle"),
		Description: p.label("appearanceTintDesc"),
		Global:      true,
		OnChange: func() {
			if valid() && p.enabled() {
				preview(edit.PreviewTint(baseTint))
			}
		},
		OnCommit: commit,
		OnReset:  commit,
		OnCancel: func() {
			if valid() {
				preview(baseTint)
			}
		},
	})
}

func readingSize(opts theme.AppearanceOptions) float64 {
	// Keep the cache entry independent of live tint and custom font edits.
	sizes := theme.TypographyOptions{BaseSize: opts.Typography.BaseSize, ReadingSize: opts.Typography.ReadingSize}
	return float64(theme.ResolveOptions(theme.AppearanceOptions{Typography: sizes}, false).Typography.ReadingSize)
}

type readingSizeDraft struct {
	p          *panel
	baseTheme  theme.AppearanceOptions
	baseReset  uint64
	lastTheme  theme.AppearanceOptions
	lastReset  uint64
	editing    bool
	dragging   bool
	mountGen   uint64
	displayVal *ui.Signal[float64]
	remount    *ui.Signal[uint64]
	activeSig  *ui.Signal[float64]
}

func (d *readingSizeDraft) read() (theme.AppearanceOptions, uint64) {
	return d.p.value.Get().Theme, d.p.state.reset.Get()
}

func (d *readingSizeDraft) peek() (t theme.AppearanceOptions, r uint64) {
	readers.Untrack(func() { t, r = d.read() })
	return t, r
}

func (d *readingSizeDraft) sync(nextTheme theme.AppearanceOptions, nextReset uint64, forceRemount bool) {
	wasEditing := d.editing
	wasDragging := d.dragging
	d.editing = false
	d.dragging = false
	d.baseTheme, d.baseReset = nextTheme, nextReset
	val := readingSize(nextTheme)
	d.displayVal.Set(val)
	if wasEditing || wasDragging || forceRemount || d.activeSig == nil {
		d.mountGen++
		d.remount.Set(d.mountGen)
	} else {
		d.activeSig.Set(val)
	}
}

func (d *readingSizeDraft) valid() bool {
	if !*d.p.alive {
		return false
	}
	nowTheme, nowReset := d.peek()
	if d.editing {
		return nowTheme == d.lastTheme && nowReset == d.lastReset
	}
	return nowTheme == d.baseTheme && nowReset == d.baseReset
}

func (d *readingSizeDraft) reset() {
	if d.p.enabled() {
		t, r := d.peek()
		d.sync(t, r, true)
		d.p.updateTheme(func(o *theme.AppearanceOptions) { o.Typography.ReadingSize = 0 })
	}
}

func (d *readingSizeDraft) mountSlider(title func() string) {
	uimount.KeyedUint64(d.remount.Get, func(gen uint64) {
		sig := ui.NewSignal(d.displayVal.Peek())
		d.activeSig = sig
		ui.OnCleanup(func() {
			if d.activeSig == sig && gen == d.mountGen {
				d.activeSig = nil
				d.dragging = false
			}
		})
		isActive := func() bool {
			return d.activeSig == sig && gen == d.mountGen
		}
		el := slider.ElasticSlider(sig, float64(theme.ReadingSizeMin), float64(theme.ReadingSizeMax), slider.ElasticSliderOptions{
			Label: title,
			Step:  1,
			Slim:  true,
			OnChange: func() {
				if !isActive() || !d.valid() || !d.p.enabled() {
					return
				}
				val := sig.Peek()
				d.displayVal.Set(val)
				size := float32(math.Round(val))
				d.lastTheme, d.lastReset = d.baseTheme, d.baseReset
				d.lastTheme.Mode = normalizeMode(d.lastTheme.Mode)
				if float64(size) == readingSize(d.baseTheme) {
					size = d.baseTheme.Typography.ReadingSize
				}
				d.lastTheme.Typography.ReadingSize = size
				d.editing = true
				d.p.updateTheme(func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = size })
				if !*d.p.alive || !isActive() {
					return
				}
				nowTheme, nowReset := d.peek()
				if (nowTheme != d.lastTheme || nowReset != d.lastReset) && (nowTheme != d.baseTheme || nowReset != d.baseReset) {
					d.sync(nowTheme, nowReset, true)
					return
				}
				d.lastTheme, d.lastReset = nowTheme, nowReset
				if float64(sig.Peek()) == readingSize(d.baseTheme) {
					d.editing = false
					d.baseTheme, d.baseReset = nowTheme, nowReset
				}
			},
			OnCommit: func() {
				if !isActive() || !d.valid() {
					return
				}
				d.editing = false
				d.dragging = false
				d.baseTheme, d.baseReset = d.peek()
				val := readingSize(d.baseTheme)
				d.displayVal.Set(val)
				sig.Set(val)
			},
			OnCancel: func() {
				d.dragging = false
				if !isActive() || !d.editing || !d.valid() {
					return
				}
				d.editing = false
				d.displayVal.Set(readingSize(d.baseTheme))
				if cb := d.p.opts.OnThemeChange; cb != nil && (d.lastTheme != d.baseTheme || d.lastReset != d.baseReset) {
					restore := d.baseTheme
					restore.Mode = normalizeMode(restore.Mode)
					cb(restore)
				}
			},
		})
		el.OnPointer(func(ev ui.PointerEvent) {
			if !isActive() {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				d.dragging = ev.Button == 0 && d.p.enabled()
			case ui.PointerRelease, ui.PointerCancel:
				if ev.Kind == ui.PointerCancel || ev.Button == 0 {
					d.dragging = false
				}
			}
		})
	})
}

func (p *panel) readingSizeRow(sc *settings.Scope) {
	// A live edit is echoed through the host's whole theme snapshot. Keep the
	// initial option (including zero for Follow UI) until commit or cancel.
	d := &readingSizeDraft{
		p:       p,
		remount: ui.NewSignal(uint64(0)).OwnedWrite(),
	}
	d.baseTheme, d.baseReset = d.peek()
	d.displayVal = ui.NewSignal(readingSize(d.baseTheme))
	var (
		hasSnap   bool
		nextTheme theme.AppearanceOptions
		nextReset uint64
		snapRev   uint64
	)
	readers.WatchUint64(func() uint64 {
		t, r := d.read()
		if !hasSnap || t != nextTheme || r != nextReset {
			hasSnap = true
			nextTheme = t
			nextReset = r
			snapRev++
		}
		return snapRev
	}, func(_, _ uint64) {
		if d.editing && nextTheme == d.lastTheme && nextReset == d.lastReset {
			return
		}
		if d.editing || nextTheme != d.baseTheme || nextReset != d.baseReset {
			d.sync(nextTheme, nextReset, nextReset != d.baseReset)
		}
	})
	explicit := func() bool { return p.value.Get().Theme.Typography.ReadingSize != 0 }
	follow := func() int { return effectiveBaseSizeDIP(p.value.Get().Theme) + 2 }
	followLabel := func(key string) string {
		return i18n.TextFor(string(p.locale()), key, map[string]any{"size": follow()})
	}
	title := p.label("appearanceReadingSizeTitle")
	sc.StackedRow(settings.StackedRowOptions{
		Title:       title,
		Description: p.label("appearanceReadingSizeDesc"),
		Modified:    explicit,
		OnReset:     func() { d.reset() },
		Value: func() string {
			size := int(math.Round(d.displayVal.Get()))
			if !explicit() && size == follow() {
				return followLabel("appearanceReadingSizeFollowLabel")
			}
			return fmt.Sprintf("%d DIP", size)
		},
		HeaderTrailing: func() {
			uimount.KeyedInt(func() int {
				if explicit() {
					return int(button.Quiet)
				}
				return int(button.Neutral)
			}, func(v int) {
				btn := button.Button(func() string { return followLabel("appearanceReadingSizeFollowChip") }, button.Options{
					Style: button.Style{
						Variant: button.Variant(v),
						Size:    button.Small,
					},
				}).Disabled(func() bool { return !explicit() }).Style(s.Height(22), s.Padding(0, 8), microFont())
				btn.OnClick(p.action(btn, func() {
					if ui.Untrack(explicit) {
						d.reset()
					}
				}))
			})
		},
	}, func() {
		d.mountSlider(title)
		scale := theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(t.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(t.Text.Muted))
		})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text("12 DIP").Style(scale)
			ui.Text(func() string { return fmt.Sprintf("%d DIP", follow()) }).Style(scale)
			ui.Text("24 DIP").Style(scale)
		})
	})
}
