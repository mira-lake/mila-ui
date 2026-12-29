package appearance

import (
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
	p.themeReset = ui.NewSignal(uint64(0)).OwnedWrite()
	p.layoutReset = ui.NewSignal(uint64(0)).OwnedWrite()

	type fontSnap struct {
		font        string
		stateReset  uint64
		layoutReset uint64
	}
	var next, prev fontSnap
	var committed bool
	prevStateReset := p.state.reset.Peek()
	prevLayoutReset := p.layoutReset.Peek()
	readers.Watch(func() bool {
		next = fontSnap{
			font:        p.value.Get().Theme.Typography.ReadingFont,
			stateReset:  p.state.reset.Get(),
			layoutReset: p.layoutReset.Get(),
		}
		return committed && next == prev
	}, func() {
		resetChanged := next.stateReset != prevStateReset || next.layoutReset != prevLayoutReset
		prevStateReset = next.stateReset
		prevLayoutReset = next.layoutReset
		if resetChanged {
			f.draft.Set("")
		}
		if resetChanged || next.font != f.shared {
			f.sync(next.font)
		}
		prev = next
		committed = true
	})
}

func (p *panel) resetThemeDrafts() {
	if p.themeReset != nil {
		p.themeReset.Set(p.themeReset.Peek() + 1)
	}
}

func (p *panel) resetLayoutDrafts() {
	if p.layoutReset != nil {
		p.layoutReset.Set(p.layoutReset.Peek() + 1)
	}
}

func (p *panel) tintRow(sc *settings.Scope) {
	var edit settings.SliderEdit
	type tintSnap struct {
		key        themeKey
		tint       theme.Tint
		stateReset uint64
		themeReset uint64
	}
	read := func() tintSnap {
		t := p.value.Get().Theme
		return tintSnap{
			key:        canonicalTheme(t),
			tint:       t.Tint,
			stateReset: p.state.reset.Get(),
			themeReset: p.themeReset.Get(),
		}
	}
	peek := func() (snap tintSnap) {
		readers.Untrack(func() { snap = read() })
		return snap
	}

	base := peek()
	source := ui.NewSignal(base.tint)
	previewing := false
	var (
		syncGen        uint64
		inCommit       bool
		commitOrigBase tintSnap
		commitExpected tintSnap
	)

	emitPreview := func(next theme.Tint) {
		p.tint.Set(next)
		if cb := p.opts.OnTintPreview; cb != nil {
			cb(next)
		}
	}
	valid := func() bool {
		if !*p.alive {
			return false
		}
		now := peek()
		return now.key == base.key && now.stateReset == base.stateReset && now.themeReset == base.themeReset
	}

	syncTint := func(snap tintSnap) {
		base = snap
		source.Set(snap.tint)
		p.tint.Set(snap.tint)
	}
	var next tintSnap
	var initialized bool
	readers.Watch(func() bool {
		next = read()
		return initialized && next == base
	}, func() {
		initialized = true
		if next == base {
			// A new row can mount after the host changes tint in the same event.
			p.tint.Set(next.tint)
			return
		}
		if inCommit && next == commitExpected {
			syncTint(next)
			return
		}
		themeChanged := next.key != base.key
		resetChanged := next.stateReset != base.stateReset || next.themeReset != base.themeReset
		wasPreviewing := previewing
		previewing = false
		if !inCommit || themeWithoutTint(next.key) != themeWithoutTint(commitOrigBase.key) ||
			next.stateReset != commitOrigBase.stateReset || next.themeReset != commitOrigBase.themeReset {
			syncGen++
		}
		syncTint(next)
		edit.ResetDraft()
		if wasPreviewing && !themeChanged && resetChanged {
			emitPreview(next.tint)
		}
	})

	commit := func() {
		if !valid() || !p.enabled() {
			return
		}
		wasPreviewing := previewing
		previewing = false
		origBase := base
		origGen := syncGen
		submitted := source.Peek()
		commitOrigBase = origBase
		commitExpected = origBase
		commitExpected.key.options.Tint = submitted
		commitExpected.tint = submitted
		inCommit = true
		if cb := p.opts.OnTintCommit; cb != nil {
			cb(submitted)
		}
		mounted := p.mountedSync()
		inCommit = false
		if !mounted {
			return
		}
		now := peek()
		if now == commitExpected && syncGen == origGen {
			syncTint(now)
			return
		}
		sameTheme := syncGen == origGen &&
			themeWithoutTint(now.key) == themeWithoutTint(origBase.key) &&
			now.stateReset == origBase.stateReset &&
			now.themeReset == origBase.themeReset
		if now != base || source.Peek() != now.tint {
			if !sameTheme {
				syncGen++
			}
			syncTint(now)
			edit.ResetDraft()
		}
		if wasPreviewing && sameTheme && now.tint != submitted {
			emitPreview(now.tint)
		}
	}

	sc.TintRow(&edit, source, settings.TintRowOptions{
		Title:       p.label("appearanceTintTitle"),
		Description: p.label("appearanceTintDesc"),
		Global:      true,
		OnChange: func() {
			if valid() && p.enabled() {
				next := edit.PreviewTint(base.tint)
				previewing = next != base.tint
				emitPreview(next)
			}
		},
		OnCommit: commit,
		OnReset:  commit,
		OnCancel: func() {
			if !valid() {
				return
			}
			wasPreviewing := previewing
			previewing = false
			p.tint.Set(base.tint)
			if wasPreviewing {
				emitPreview(base.tint)
			}
		},
	})
}

type readingSnap struct {
	key         themeKey
	stateReset  uint64
	layoutReset uint64
}

type readingSizeDraft struct {
	p          *panel
	baseRaw    theme.AppearanceOptions
	base       readingSnap
	last       readingSnap
	editing    bool
	dragging   bool
	mountGen   uint64
	displayVal *ui.Signal[float64]
	remount    *ui.Signal[uint64]
	activeSig  *ui.Signal[float64]
}

func (d *readingSizeDraft) read() (theme.AppearanceOptions, readingSnap) {
	t := d.p.value.Get().Theme
	return t, readingSnap{
		key:         canonicalTheme(t),
		stateReset:  d.p.state.reset.Get(),
		layoutReset: d.p.layoutReset.Get(),
	}
}

func (d *readingSizeDraft) peek() (raw theme.AppearanceOptions, snap readingSnap) {
	readers.Untrack(func() { raw, snap = d.read() })
	return raw, snap
}

func (d *readingSizeDraft) sync(raw theme.AppearanceOptions, snap readingSnap, forceRemount bool) {
	wasEditing := d.editing
	wasDragging := d.dragging
	d.editing = false
	d.dragging = false
	d.baseRaw = raw
	d.base = snap
	val := readingSize(raw)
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
	_, now := d.peek()
	if d.editing {
		return now == d.last
	}
	return now == d.base
}

func (d *readingSizeDraft) reset() {
	if d.p.enabled() {
		raw, snap := d.peek()
		d.sync(raw, snap, true)
		d.p.applyTheme(func(o *theme.AppearanceOptions) { o.Typography.ReadingSize = 0 })
	}
}

func (d *readingSizeDraft) applyPreview(sig *ui.Signal[float64], isActive func() bool) {
	if !isActive() || !d.valid() || !d.p.enabled() {
		return
	}
	val := sig.Peek()
	d.displayVal.Set(val)
	size := float32(math.Round(val))
	if float64(size) == readingSize(d.baseRaw) {
		size = d.baseRaw.Typography.ReadingSize
	}
	previous := d.base
	if d.editing {
		previous = d.last
	}
	expected := d.base
	raw := d.baseRaw
	raw.Typography.ReadingSize = size
	expected.key = canonicalTheme(raw)
	d.last = expected
	d.editing = true
	d.p.applyTheme(func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = size })
	if !*d.p.alive || !isActive() {
		return
	}
	nowRaw, now := d.peek()
	if now != d.last && now != d.base && now != previous {
		d.sync(nowRaw, now, true)
		return
	}
	d.last = now
	if now == d.base && sig.Peek() == readingSize(d.baseRaw) {
		d.editing = false
		d.baseRaw, d.base = nowRaw, now
	}
}

func (d *readingSizeDraft) commitEdit(sig *ui.Signal[float64], isActive func() bool) {
	if !isActive() || !d.valid() {
		return
	}
	d.editing = false
	d.dragging = false
	d.baseRaw, d.base = d.peek()
	val := readingSize(d.baseRaw)
	d.displayVal.Set(val)
	sig.Set(val)
}

func (d *readingSizeDraft) cancelEdit(isActive func() bool) {
	if !isActive() {
		return
	}
	d.dragging = false
	if !d.editing || !d.valid() {
		return
	}
	d.editing = false
	d.displayVal.Set(readingSize(d.baseRaw))
	if cb := d.p.opts.OnThemeChange; cb != nil && d.last != d.base {
		restore := d.baseRaw
		restore.Mode = normalizeMode(restore.Mode)
		cb(restore)
		if !*d.p.alive || !isActive() {
			return
		}
		if nowRaw, now := d.peek(); now != d.base {
			resetChanged := now.stateReset != d.base.stateReset || now.layoutReset != d.base.layoutReset
			d.sync(nowRaw, now, resetChanged)
		}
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
			Label:    title,
			Step:     1,
			Slim:     true,
			OnChange: func() { d.applyPreview(sig, isActive) },
			OnCommit: func() { d.commitEdit(sig, isActive) },
			OnCancel: func() { d.cancelEdit(isActive) },
		})
		c := ui.Current()
		el.OnPointer(func(ev ui.PointerEvent) {
			if !isActive() {
				return
			}
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				if d.p.enabled() {
					if d.editing {
						d.commitEdit(sig, isActive)
					}
					d.dragging = true
				}
			case ev.Kind == ui.PointerCancel, ev.Kind == ui.PointerRelease && ev.Button == 0,
				ev.Kind == ui.PointerPress && ev.Button != 0:
				if !d.dragging {
					return
				}
				d.dragging = false
				// At the origin the slider skips both callbacks. Let it finish
				// first, then retry the rollback if the host kept a preview.
				c.Post(func() {
					if !d.dragging && d.editing {
						d.cancelEdit(isActive)
					}
				})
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
	d.baseRaw, d.base = d.peek()
	d.displayVal = ui.NewSignal(readingSize(d.baseRaw))

	var nextRaw theme.AppearanceOptions
	var next readingSnap
	var initialized bool
	readers.Watch(func() bool {
		nextRaw, next = d.read()
		target := d.base
		if d.editing {
			target = d.last
		}
		return initialized && next == target
	}, func() {
		initialized = true
		if d.editing && next == d.last {
			return
		}
		if d.editing || next != d.base {
			resetChanged := next.stateReset != d.base.stateReset || next.layoutReset != d.base.layoutReset
			d.sync(nextRaw, next, resetChanged)
		}
	})

	explicit := func() bool { return hasExplicitReadingSize(p.value.Get().Theme) }
	follow := func() int { return int(math.Round(float64(followReadingSize(p.value.Get().Theme)))) }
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
			return formatIntegerDIP(size)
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
		minLabel := formatIntegerDIP(int(theme.ReadingSizeMin))
		maxLabel := formatIntegerDIP(int(theme.ReadingSizeMax))
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text(minLabel).Style(scale)
			ui.Text(formatIntegerDIP(int((theme.ReadingSizeMin + theme.ReadingSizeMax) / 2))).Style(scale)
			ui.Text(maxLabel).Style(scale)
		})
	})
}
