package gallery

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	moduleTopPad    float32 = 24
	moduleBottomPad float32 = 160
	moduleGap       float32 = 44
	moduleOverscan  float32 = 200
)

type moduleMetrics struct {
	width        float32
	locale, font string
	typography   theme.TypographyTokens
}

type moduleSlot struct {
	height          float32
	visible, active bool
}

func (s *State) browserModuleDocument(key string, width ui.Reader[float32], sections []moduleOverviewSection) {
	entries := browserModuleEntries(key)
	if len(entries) == 0 {
		return
	}
	d := s.moduleDocumentState(key)
	group, module := splitBrowserModuleKey(key)
	if len(d.moduleSections) != len(entries) {
		d.moduleSections = make([]moduleSectionState, len(entries))
	}
	for i := range d.moduleSections {
		slot := &d.moduleSections[i]
		if slot.height <= 0 {
			slot.height = estimatedModuleSectionHeight(entries[i])
		}
		slot.view = ui.NewSignal(&moduleSlot{height: slot.height})
		slot.active, slot.mounted, slot.retained = false, false, false
	}
	measured := ui.NewSignal(uint64(0))
	c, tokens := ui.Current(), theme.TokensOf()
	readers.WatchSnapshot(func() moduleMetrics {
		return moduleMetrics{width.Get(), c.Locale(), c.Theme().Font, tokens.Get().Typography}
	}, func(next, _ moduleMetrics) {
		if next == d.moduleMetrics {
			return
		}
		d.moduleMetrics = next
		// Mounted sections publish their size after layout. Offscreen ones
		// have no live body to replace a measurement from the previous layout.
		for i := range d.moduleSections {
			if slot := &d.moduleSections[i]; !slot.mounted {
				slot.height = estimatedModuleSectionHeight(entries[i])
			}
		}
		measured.Update(func(v uint64) uint64 { return v + 1 })
	})
	scroll := s.documentScroll(d, "module-scroll:"+key)
	scroll.Children(func() {
		ui.Column().Style(style.Gap(moduleGap), style.Dynamic(func() style.Attr {
			outer, _, pad := browserModuleLayout(width.Get())
			return style.Of(style.Width(outer), style.Padding(moduleTopPad, pad, moduleBottomPad, pad))
		})).Children(func() {
			header := ui.Column().Key("module-header").Style(style.Width(style.Fill), style.Gap(8))
			header.Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6)).Children(func() {
					documentBreadcrumbButton(func() string { return navigationText(s.currentLocale(), group) + " /" }, func() { s.browserNavigate(-1, group) })
				})
				ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Wrap(true)).Children(func() {
					ui.Text(func() string { return navigationText(s.currentLocale(), module) }).Style(style.FontSize(func() float32 {
						if width.Get() < 720 {
							return 24
						}
						return 30
					}), style.FontWeight(600))
					ui.Row().Style(style.Padding(3, 10), style.Radius(theme.RadiusPill), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Surface.Base })), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Border.Subtle }))).Children(func() {
						ui.Text(browserLabel("moduleFormCount", map[string]any{"count": len(entries)})).Style(theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(t.Typography.Caption), style.FontWeight(500), style.TextColor(t.Text.Tertiary))
						}))
					})
				})
			})
			for i, section := range sections {
				s.moduleSection(d, i, entries[i], section, width, measured)
			}
			s.trackModule(d, width, sections, scroll.Size(), header.Size(), measured)
		})
	})
}

// Keep one light container per section so jumps can address unmounted
// examples. A measured section replaces its estimate in the scroll plan.
func (s *State) moduleSection(d *documentState, i int, entry CatalogEntry, section moduleOverviewSection, width ui.Reader[float32], measured *ui.Signal[uint64]) {
	slot := &d.moduleSections[i]
	view := slot.view
	box := ui.Column().Key(section.ID).Ref(d.heading(section.ID)).Style(style.Width(style.Fill), style.Gap(14), style.NoShrink(true), style.Dynamic(func() style.Attr {
		if v := *view.Get(); !v.visible {
			return style.Height(v.height)
		}
		return style.Height(style.Auto)
	}))
	if i > 0 {
		box.Style(style.Padding(28, 0, 0, 0), style.BorderWidth(1, 0, 0, 0), style.BorderColor(theme.Color(func(t *theme.Tokens) style.Color { return t.Border.Hairline })))
	}
	readers.WatchSnapshot(box.Size().Get, func(size, _ ui.Size) {
		if size.Height > 0 && slot.mounted && size.Height != slot.height {
			slot.height = size.Height
			measured.Update(func(v uint64) uint64 { return v + 1 })
		}
	})
	hidden, active := ui.Current().WindowHidden(), ui.Current().WindowActive()
	ui.Watch(func() bool { return view.Get().active && !hidden.Get() && active.Get() }, func(v, prev bool) {
		if !s.closed && prev && !v {
			s.pauseModulePlayback(entry, ui.Current().Now())
		}
	})
	box.Children(func() {
		ui.Show(func() bool { return view.Get().visible || slot.retained }, func() {
			ui.Row().Key("module-heading").Hidden(func() bool { return !view.Get().visible }).Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(10), style.Wrap(true)).Children(func() { s.moduleHeading(entry) })
			body := ui.Column().Key("module-body").Hidden(func() bool { return !view.Get().visible }).Style(style.Width(style.Fill))
			if moduleRetainsNativeState(entry) {
				ui.Watch(body.FocusWithin, func(v, _ bool) {
					if v {
						slot.retained = true
					}
				})
			}
			body.Children(func() {
				_, content, _ := browserModuleLayout(width.Peek())
				s.moduleBody(entry, view, func() { section.Body(content) })
			})
		})
	})
}

// Snapshot-based overlays and replays own their resources only while the
// section is on screen. Editors use the persistent body above.
func (s *State) moduleBody(entry CatalogEntry, view ui.Reader[*moduleSlot], body func()) {
	switch entry.ID {
	case "notification-center", "tool-call", "tool-call-effects", "tool-call-story", "tool-call-question-story", "tool-call-groups":
		ui.DynamicOn(func() bool { return view.Get().active }, func(active bool) {
			previous := s.Browser.ModuleStageHidden
			s.Browser.ModuleStageHidden = !active
			defer func() { s.Browser.ModuleStageHidden = previous }()
			body()
		})
	default:
		body()
	}
}

func (s *State) moduleHeading(entry CatalogEntry) {
	name := func() string { return displayName(s.currentLocale(), entry) }
	open := func() { s.browserNavigateReference(entry) }
	button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}}).Key("heading").Tooltip(name).Style(
		style.MinWidth(0), style.Justify(style.Start), style.Padding(0, 6), style.Margin(0, 0, 0, -6), style.Height(28), style.FontWeight(600),
		theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.FontSize(t.Typography.Section), style.TextColor(t.Text.Primary))
		})).OnClick(open)
	if entry.Code != "" {
		ui.Row().Style(style.Padding(2, 8), style.BorderWidth(theme.BorderWidthBase), theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Panel), style.Background(t.Surface.Inset), style.BorderColor(t.Border.Hairline))
		})).Children(func() {
			ui.Text(entry.Code).Style(style.FontSize(11), theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.Font(t.Typography.MonoFont), style.TextColor(t.Text.Tertiary))
			})).Selectable()
		})
	}
	ui.Spacer()
	button.Button(browserLabel("moduleOpenForm"), button.Options{EndIcon: icons.ArrowRight(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("open-single").Style(paintutil.SecondaryText(theme.TokensOf())).OnClick(open)
}

func (s *State) trackModule(d *documentState, width ui.Reader[float32], sections []moduleOverviewSection, viewport, header ui.Reader[ui.Size], measured ui.Reader[uint64]) {
	size := ui.Current().Size()
	type position struct {
		y, maxY, width, viewport, header float32
		measured, serial                 uint64
	}
	planned := false
	readers.WatchSnapshot(func() position {
		h := viewport.Get().Height
		if h <= 0 {
			h = max(1, size.Get().Height-browserToolbarHeight-44)
		}
		title := header.Get().Height
		if title <= 0 {
			title = 56
		}
		return position{d.Scroll.Y(), d.Scroll.MaxY(), width.Get(), h, title, measured.Get(), d.jumpSerial.Get()}
	}, func(p, prev position) {
		if s.closed {
			return
		}
		// Measurements arrive one section at a time. Only expand the preload
		// band for a new viewport or jump. Always mount visible sections.
		preload := !planned || p.y != prev.y || p.width != prev.width || p.viewport != prev.viewport || p.serial != prev.serial
		planned = true
		start := moduleTopPad + p.header + moduleGap
		if d.Pending == "" && (d.Width != p.width || d.JumpScrollY >= 0 && math.Abs(float64(p.y-d.JumpScrollY)) > 2) {
			d.JumpTarget = ""
		}
		y := start
		target := float32(-1)
		for i, sec := range sections {
			if d.JumpTarget == sec.ID {
				target = y
			}
			y += d.moduleSections[i].height + moduleGap
		}
		end := max(0, y-moduleGap+moduleBottomPad-p.viewport)
		scroll := min(p.y, end)
		if target >= 0 {
			scroll = min(target, end)
			if d.Pending != "" || p.measured != prev.measured || p.header != prev.header || p.viewport != prev.viewport {
				d.Scroll.ScrollTo(0, scroll)
				d.Pending = ""
				d.JumpScrollY = -1
			}
			if math.Abs(float64(scroll-p.y)) <= 2 {
				d.JumpScrollY = p.y
			}
		}
		y = start
		active := sections[0].ID
		for i, sec := range sections {
			slot := &d.moduleSections[i]
			if y <= scroll+40 {
				active = sec.ID
			}
			bottom := y + slot.height
			slot.active = y <= scroll+p.viewport && bottom >= scroll
			near := y <= scroll+p.viewport+moduleOverscan && bottom >= scroll-moduleOverscan
			slot.mounted = slot.active || near && (preload || slot.mounted)
			next := moduleSlot{height: slot.height, visible: slot.mounted, active: slot.active}
			if *slot.view.Peek() != next {
				slot.view.Set(new(next))
			}
			y = bottom + moduleGap
		}
		if p.maxY > 0 && p.y >= p.maxY-1 {
			active = sections[len(sections)-1].ID
		}
		if target >= 0 {
			active = d.JumpTarget
		}
		d.LastY, d.Width = p.y, p.width
		d.selectHeading(active)
	})
}
