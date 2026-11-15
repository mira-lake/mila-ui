package surface

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelHeaderOptions supplies optional actions. Nil actions render no control.
// Expand must change the consumer's local presentation; Close only dismisses it.
type PanelHeaderOptions struct {
	Title, Status    string
	Narrow, Expanded bool
	Actions          func()
	Expand, Close    func()
}

var panelClose = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="m6 6 12 12M18 6 6 18"/></svg>`))
var panelExpand = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M14 4h6v6M20 4l-7 7M10 20H4v-6M4 20l7-7"/></svg>`))
var panelRestore = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M20 10h-6V4M14 10l7-7M4 14h6v6M10 14l-7 7"/></svg>`))

// PanelHeader builds the shared 44 DIP header. Titles truncate visually; activating the title
// opens the full text for pointer and keyboard users. Actions precede expand/close.
// Actions are built now; do not retain Elements or Parts in a callback.
func PanelHeader(c *ui.Context, o PanelHeaderOptions) ui.Element {
	return ui.Row(c).Height(44).Shrink(0).Padding(0, 12).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border).Children(func() {
		c.Key("panel-title")
		title := ui.ButtonBase(c).Grow(1).MinWidth(0).Height(32).Justify(ui.Start).Label("查看完整标题：" + o.Title)
		show := ui.Local(title, "full-title", func() bool { return false })
		title.Children(func() { ui.Text(c, o.Title).SingleLine().MinWidth(0).FontWeight(600) }).OnClick(func() { *show = !*show })
		Popover(c, title, show, func() { ui.Text(c, o.Title).Selectable() })
		if o.Status != "" {
			ui.Text(c, o.Status).FontSize(theme.FontCaption).TextColor(theme.Colors(c.Theme().Dark).Secondary).SingleLine().MaxWidth(90)
		}
		if o.Actions != nil {
			o.Actions()
		}
		iconAction := func(key, label string, icon *ui.SVG, fn func()) {
			c.Key(key)
			b := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).Label(label).Description(label)
			if o.Narrow {
				b.Size(32, 32)
			}
			b.Children(func() { ui.Icon(c, icon).Size(16, 16) }).OnClick(fn)
		}
		if o.Expand != nil {
			label, icon := "放大面板", panelExpand
			if o.Expanded {
				label, icon = "恢复面板", panelRestore
			}
			iconAction("panel-expand", label, icon, o.Expand)
		}
		if o.Close != nil {
			iconAction("panel-close", "关闭面板", panelClose, o.Close)
		}
	})
}

// StylePopover styles a native PopoverBase panel as a surface. Build a ui.Scroll child for long content; AttachTo keeps the native edge/available-height constraints.
func StylePopover(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, h := c.Size()
	panel = styleOverlaySurface(panel, c.Theme().Surface, appearance)
	return panel.Column().Width(min(340, w-24)).MaxHeight(max(80, h-24)).MinWidth(0).
		AttachEdgeMargin(12).Margin(6, 0, 0, 0).Padding(16).Gap(theme.SpaceControl).Radius(theme.RadiusPanel).
		Border(1, c.Theme().Border).Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, .2))
}

// SurfaceOptions selects local dialog/drawer geometry without changing identity.
// Narrow drawers and Expanded surfaces fill the viewport. Label names the dialog.
type SurfaceOptions struct {
	Label            string
	Drawer, Expanded bool
	Appearance       *theme.Appearance
}

// Surface uses native DialogBase for modal focus, top-layer dismissal and return
// focus. It only changes *open; submission, cancellation and persistence belong
// to the caller. Key before calling; body callbacks run only while open.
func Surface(c *ui.Context, open *bool, o SurfaceOptions, header, body, footer func(), scroll *ui.ScrollState) ui.Element {
	w, h := c.Size()
	return ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, .4))
		pw, ph := min(float32(560), w-24), min(float32(620), h-24)
		full := o.Expanded || (o.Drawer && w < 720)
		if o.Drawer {
			pw, ph = min(float32(460), w), h
			back.AlignItems(ui.End).Justify(ui.Start)
		}
		if full {
			pw, ph = w, h
		}
		styleOverlaySurface(panel, c.Theme().Background, []*theme.Appearance{o.Appearance}).Column().Size(pw, ph).MinWidth(0).Label(o.Label).Border(1, c.Theme().Border).Radius(theme.RadiusPanel)
		if o.Drawer || full {
			panel.Radius(0)
		}
		if header != nil {
			header()
		}
		c.Key("surface-body")
		ui.Scroll(c).TrackScroll(scroll).Grow(1).MinHeight(0).Padding(20).Gap(theme.SpaceControl).Children(body)
		if footer != nil {
			ui.Column(c).Shrink(0).Padding(12, 20).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(footer)
		}
	})
}

// InfoCard is a neutral local disclosure container. Supply a native Collapsible
// or Accordion inside it; open, loading/error and body data remain independent.
func InfoCard(c *ui.Context) ui.Element {
	return Card(c, CardInfo)
}

// CardKind selects the shared padding and border treatment of a Card.
// The zero value is CardInfo.
// These are the library's existing card roles, not arbitrary styling options.
// Keep their shared surface here and retain each role's established density.
type CardKind uint8

const (
	CardInfo CardKind = iota
	CardMedia
	CardRequest
	CardQuestion
)

// Card creates a themed column with padding for kind and a shared panel radius.
// Question cards omit the border; the caller adds content to this build's element.
func Card(c *ui.Context, kind CardKind) ui.Element {
	padding := theme.SpaceControl
	switch kind {
	case CardMedia:
		padding = 16
	case CardRequest, CardQuestion:
		padding = 20
	}
	e := ui.Column(c).Gap(theme.SpaceControl).Padding(padding).Radius(theme.RadiusPanel).Background(c.Theme().Surface)
	if kind != CardQuestion {
		e.Border(1, c.Theme().Border)
	}
	return e
}

// Popover builds interactive content in a native anchored popover with a
// scrolling body limited to the larger available side of the anchor.
// Key the anchor first and keep open/draft data on the window model.
func Popover(c *ui.Context, anchor ui.Element, open *bool, body func(), appearance ...*theme.Appearance) ui.Element {
	_, h := c.Size()
	r := anchor.Bounds()
	room := max(r.Y, h-r.Y-r.H) - 62
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		StylePopover(c, panel, appearance...)
		ui.Scroll(c).MaxHeight(max(24, room)).MinHeight(0).Gap(theme.SpaceControl).Children(body)
	})
}

// Frost translucent overlay backgrounds without blurring the child controls.
// This official material has both software and GPU renderer implementations.
func styleOverlaySurface(panel ui.Element, fallback ui.Color, appearance []*theme.Appearance) ui.Element {
	color := theme.OverlayColor(fallback, appearance)
	panel.Background(color)
	if color.A < 255 {
		panel.Material(glass.Blur{Radius: 12})
	}
	return panel
}

// StyleFloating applies shared floating material and shadow to this build's
// panel. Appearance overrides control translucency; placement and content remain
// with the caller.
func StyleFloating(c *ui.Context, panel ui.Element, appearance []*theme.Appearance) ui.Element {
	alpha := float32(.12)
	if c.Theme().Dark {
		alpha = .4
	}
	return styleOverlaySurface(panel, theme.OverlaySurfaceColor(c.Theme()), appearance).
		Shadow(0, 4, 14, 0, ui.RGBA(0, 0, 0, alpha))
}
