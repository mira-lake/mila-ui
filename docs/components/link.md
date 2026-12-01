# Links

`Link` presents a meaningful navigation target through native MyGo `ui.Link`.
Use it to visit a resource or another routed page. The host owns the destination,
its availability and URL policy. Use a button for actions without a destination.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/icons"
    "github.com/mira-lake/mila-ui/ui/link"
    "github.com/mira-lake/mila-ui/ui/theme"
)
```

```go
c.Key("project")
link.Link(c, "Project repository", "https://github.com/mira-lake/mila-ui",
    link.Options{Underline: true})
```

The link keeps its content width, within its parent width, and uses the current
window's emphasis color (the brighter focus accent in dark appearances), native
focus ring and disabled semantics. `Underline` keeps its underline visible. Otherwise pinned MyGo still underlines on hover;
this option does not suppress the native hover affordance. Pass a meaningful,
nonempty label. An empty URL is disabled, as is `Disabled: true`.

Click and Enter activate the original target once. Tab reaches enabled links;
Space retains native scrolling rather than activating. Native accessibility
sees a link, not a button. A relative path inside `ui.Router` follows that
router's native Push behavior; other targets use the host URL opener. Rendering,
focus and hovering never navigate. Changes to the host-provided URL take effect
on the next build. Returned elements are valid only for that build.

## Within a paragraph

```go
ui.RichText(c).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7).Children(func() {
    ui.Text(c, "Read ")
    c.Key("guide")
    link.Link(c, "the project guide", guideURL, link.Options{Underline: true})
    ui.Text(c, " before choosing a component.")
})
```

Undecorated links remain native inline text, inherit paragraph typography and
wrap with the surrounding sentence. Each wrapped fragment remains interactive,
with native focus geometry and an accessible name. Do not split a paragraph
into a row of separate controls just to simulate an inline link.

## Icons and external resources

```go
link.Link(c, "Project repository", projectURL, link.Options{
    Icon: icons.BookOpen(), External: true, Underline: true,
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
