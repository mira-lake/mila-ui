# Links

`Link` presents a meaningful navigation target through native MyGo `ui.Link`.
Use it to visit a resource or another routed page. The host owns the destination,
its availability and URL policy. Use a button for actions without a destination.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
link.Link("Project repository", "https://github.com/mira-lake/mila-ui",
	link.Options{Underline: true})
```

The link keeps its content width, within its parent width, and uses the current
theme’s `Action.InlineText` and `Action.InlineHover` colors, native focus ring
and disabled semantics. Use `link.Navigation(label, url, o, muted)` when a
navigation link should adopt muted secondary styling. `Underline` keeps the underline visible. By default,
MyGo underlines the link on hover. Pass a meaningful,
nonempty label. An empty URL is disabled, as is chaining `.Disabled(...)`.

Click and Enter activate the original target once. Tab reaches enabled links;
Space retains native scrolling rather than activating. Native accessibility
sees a link, not a button. A relative path inside `ui.Router` follows that
router's native Push behavior; other targets use the host URL opener. Rendering,
focus and hovering never navigate. The URL is fixed at mount. For a changing
destination, use a string signal as `target` and mount the link inside
`ui.DynamicOn(target.Get, func(url string) { ... })`. Pass `url` to `link.Link`.
The returned element remains valid until unmount. Pass a signal for a changing
label and chain `.Disabled(...)` for live availability without replacing the link.

## Within a paragraph

```go
ui.RichText(func() {
	ui.Text("Read ")
	link.Link("the project guide", guideURL, link.Options{Underline: true})
	ui.Text(" before choosing a component.")
}).Style(theme.Style(func(tok *theme.Tokens) s.Attr {
	return s.Of(s.FontSize(tok.Typography.Body), s.LineHeight(theme.LineHeightReading))
}))
```

Undecorated links remain native inline text, inherit paragraph typography and
wrap with the surrounding sentence. Each wrapped fragment remains interactive,
with native focus geometry and an accessible name. Do not split a paragraph
into a row of separate controls just to simulate an inline link.

## Icons and external resources

```go
link.Link("Project repository", projectURL, link.Options{
	Icon: icons.BookOpen, External: true, Underline: true,
})
```

`Icon` adds a leading decorative glyph. `External` adds an external-link glyph
at the end and a localized accessible description. Each glyph is 14 DIP, with
an additional 6-DIP gap reserved in its slot. Slots follow text direction and
share the link's native hit and focus target. Disabled text and icons use the
current theme's `Disabled.Text`.

Decorated links are standalone. Use undecorated links within `RichText`: native
inline text ignores element padding, so those standalone icon slots do not
apply inside a paragraph. `External` indicates a resource outside the current
app; it does not force a new tab, add confirmation, or start a second launch.
The actual opening mechanism and authorization belong to the host. Set this
flag deliberately rather than inferring every relative or custom URL scheme.

## Gallery and verification

`Link-01` (`link-basic`, numeric alias 160), `Link-02` (`link-inline`, 161) and
`Link-03` (`link-icons`, 162) are independent examples of the same public owner.
Each uses real navigation to the project's repository. The shared document
footer also consumes this public Link for its version-matched usage URL.
Each example keeps its settings and cached usage across navigation. A route
change gives the incoming example its own native focus identity.

Activating an enabled link dispatches its destination to the host. The host chooses how to open it. The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/link)
