package appearance

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	type snapshot struct {
		font  string
		reset uint64
	}
	readers.WatchSnapshot(func() snapshot {
		return snapshot{p.value.Get().Theme.Typography.ReadingFont, p.state.reset.Get()}
	}, func(next, prev snapshot) {
		if next.reset != prev.reset {
			f.draft.Set("")
		}
		if next.reset != prev.reset || next.font != f.shared {
			f.sync(next.font)
		}
	})
}

func (p *panel) tintRow(sc *settings.Scope) {
	var edit settings.SliderEdit
	type snapshot struct {
		tint  theme.Tint
		reset uint64
	}
	read := func() snapshot { return snapshot{p.value.Get().Theme.Tint, p.state.reset.Get()} }
	peek := func() (v snapshot) {
		readers.Untrack(func() { v = read() })
		return v
	}
	base := peek()
	source := ui.NewSignal(base.tint)
	readers.WatchSnapshot(read, func(next, _ snapshot) {
		if next != base {
			base = next
			source.Set(next.tint)
			edit.ResetDraft()
		}
		p.tint.Set(next.tint)
	})
	valid := func() bool { return p.current() && base == peek() }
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
		if p.current() {
			accepted := peek()
			source.Set(accepted.tint)
			if accepted.tint != next {
				edit.ResetDraft()
			}
			p.tint.Set(accepted.tint)
		}
	}
	theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
		sc.TintRow(&edit, source, settings.TintRowOptions{
			Title: p.label("appearanceTintTitle"), Description: p.label("appearanceTintDesc"),
			Global: true,
			OnChange: func() {
				if valid() && p.enabled() {
					preview(edit.PreviewTint(base.tint))
				}
			},
			OnCommit: commit, OnReset: commit,
			OnCancel: func() {
				if valid() {
					preview(base.tint)
				}
			},
		}).Disabled(p.disabled)
	}).Style(s.Width(s.Fill), s.MinWidth(0))
}

func readingSize(opts theme.AppearanceOptions) float64 {
	// Keep the cache entry independent of live tint and custom font edits.
	sizes := theme.TypographyOptions{BaseSize: opts.Typography.BaseSize, ReadingSize: opts.Typography.ReadingSize}
	return float64(theme.ResolveOptions(theme.AppearanceOptions{Typography: sizes}, false).Typography.ReadingSize)
}

func (p *panel) readingSizeRow(sc *settings.Scope) {
	// A live edit is echoed through the host's whole theme snapshot. Keep the
	// initial option (including zero for Follow UI) until commit or cancel.
	type snapshot struct {
		theme theme.AppearanceOptions
		reset uint64
	}
	read := func() snapshot { return snapshot{p.value.Get().Theme, p.state.reset.Get()} }
	peek := func() (v snapshot) {
		readers.Untrack(func() { v = read() })
		return v
	}
	base := peek()
	source := ui.NewSignal(ui.NewSignal(readingSize(base.theme)))
	var last snapshot
	editing := false
	sync := func(next snapshot) {
		editing = false
		base = next
		source.Set(ui.NewSignal(readingSize(next.theme)))
	}
	readers.WatchSnapshot(read, func(next, _ snapshot) {
		if editing && next == last {
			return
		}
		if editing || next != base {
			sync(next)
		}
	})
	valid := func() bool {
		if !p.current() {
			return false
		}
		now := peek()
		if editing {
			return now == last
		}
		return now == base
	}
	reset := func() {
		if p.enabled() {
			sync(peek())
			p.updateTheme(func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = 0 })
		}
	}
	explicit := func() bool { return p.value.Get().Theme.Typography.ReadingSize != 0 }
	follow := func() int { return effectiveBaseSizeDIP(p.value.Get().Theme) + 2 }
	followLabel := func(key string) string {
		return i18n.TextFor(string(p.locale()), key, map[string]any{"size": follow()})
	}
	title := p.label("appearanceReadingSizeTitle")
	sc.StackedRow(settings.StackedRowOptions{
		Title: title, Description: p.label("appearanceReadingSizeDesc"),
		Modified: explicit, OnReset: reset,
		Value: func() string {
			size := int(math.Round(source.Get().Get()))
			if !explicit() && size == follow() {
				return followLabel("appearanceReadingSizeFollowLabel")
			}
			return fmt.Sprintf("%d DIP", size)
		},
		HeaderTrailing: func() {
			ui.DynamicOn(func() button.Variant {
				if explicit() {
					return button.Quiet
				}
				return button.Neutral
			}, func(v button.Variant) {
				btn := button.Button(func() string { return followLabel("appearanceReadingSizeFollowChip") }, button.Options{
					Style: button.Style{
						Variant: v,
						Size:    button.Small,
					},
				}).Disabled(func() bool { return p.disabled() || !explicit() }).Style(s.Height(22), s.Padding(0, 8), microFont())
				btn.OnClick(p.action(btn, func() {
					if ui.Untrack(explicit) {
						reset()
					}
				}))
			})
		},
	}, func() {
		theme.WithReducedMotion(readers.Func[bool](p.reduced), func() {
			ui.DynamicOn(source.Get, func(sig *ui.Signal[float64]) {
				slider.ElasticSlider(sig, float64(theme.ReadingSizeMin), float64(theme.ReadingSizeMax), slider.ElasticSliderOptions{
					Label: title, Step: 1, Slim: true,
					OnChange: func() {
						if !valid() || !p.enabled() {
							return
						}
						size := float32(math.Round(source.Peek().Peek()))
						last = base
						last.theme.Mode = normalizeMode(last.theme.Mode)
						if float64(size) == readingSize(base.theme) {
							size = base.theme.Typography.ReadingSize
						}
						last.theme.Typography.ReadingSize = size
						editing = true
						p.updateTheme(func(t *theme.AppearanceOptions) { t.Typography.ReadingSize = size })
						if !p.current() {
							return
						}
						now := peek()
						if now != last && now != base {
							sync(now)
							return
						}
						last = now
						if float64(source.Peek().Peek()) == readingSize(base.theme) {
							editing = false
							base = now
						}
					},
					OnCommit: func() {
						if !valid() {
							return
						}
						editing = false
						base = peek()
						source.Peek().Set(readingSize(base.theme))
					},
					OnCancel: func() {
						if !editing || !valid() {
							return
						}
						editing = false
						if cb := p.opts.OnThemeChange; cb != nil && last != base {
							restore := base.theme
							restore.Mode = normalizeMode(restore.Mode)
							cb(restore)
						}
					},
				}).Disabled(p.disabled)
			})
		}).Style(s.Width(s.Fill), s.MinWidth(0))
		scale := theme.Style(func(t *theme.Tokens) s.Attr {
			return s.Of(s.FontSize(t.Typography.Micro), s.FontFeatures("tnum"), s.TextColor(t.Text.Muted))
		})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text("12 DIP").Style(scale)
			ui.Text(func() string { return fmt.Sprintf("%d DIP", follow()) }).Style(scale)
			ui.Text("24 DIP").Style(scale)
		})
	}).Disabled(p.disabled)
}
