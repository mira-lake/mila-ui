# Breadcrumbs

`Breadcrumb` presents the hierarchy of the current location. The host supplies
stable nonempty IDs, labels, icons and original URLs. It is a page path, not Back history.
The final item is always current-page text: it neither navigates nor opens a
menu, even if its data contains a URL or children. A single-item path is valid.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
func pagePath() []breadcrumb.Item {
	return []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "/"},
		{ID: "components", Label: "Components", URL: "/components"},
		{ID: "breadcrumb", Label: "Breadcrumb"},
	}
}

func basicPath() {
	breadcrumb.Breadcrumb(pagePath(), breadcrumb.Options{Label: prop.Str("Page path")})
}
```

Ancestors use native focusable rows with MyGo's link role; click and Enter
navigate, while Space retains native scrolling. Inline path links inside
`Router.View` use the enclosing router. To route paths from popup menus too, pass the window's router through
`Options.Router`. A popup lives outside the route view and
uses the host URL opener when no router is supplied. External URLs always
go to the host URL opener. An ancestor without a destination displays plain text.
`Disabled` on an item blocks its navigation or entire submenu; chaining
`.Disabled(...)` on the returned element disables the complete path. Inherited disabled parents apply too.
Opening, focusing, highlighting and rendering never navigate.

## Separators and icons

`Separator` defaults to a small directional chevron, mirrored in RTL. Pass text
such as `"/"` or `"·"` for a custom separator. Separators are decorative and
excluded from accessibility. Supply an optional `Icon` with an existing SVG,
keeping a meaningful text label. The current page has stronger text. Ancestor
links, destination triggers and the folded-ancestor button share one quiet face:
muted text at rest, primary text and icons over the theme's hover surface on
hover or keyboard focus. Links deepen their surface while pressed; native menu
triggers open on pointer down. An open menu keeps its trigger highlighted after
the pointer leaves. The keyboard focus ring remains distinct from hover.
Current-page text, ancestors without a destination and separators have no
interactive hover.

Single-line items share a 28 DIP height, the theme's corner radius (4 DIP in the
library theme) and 6 DIP horizontal insets; the ellipsis target is square.
Text and icons center together within the item, including with the gallery's
Geist/Noto interface fonts; vertical insets do not add to single-line height.
Hover and focus never change geometry or add an underline. Longer text links
grow and wrap; menu triggers keep their existing ellipsis behavior. Disabled
items use native dimming and receive no hover or pressed face.

The path wraps within its parent's width. Separators stay with the following
location and can give up space in a very narrow row. Long text locations wrap
with their original text and URL. A long menu trigger ellipsizes its label
within the host, retaining the full accessible name and tooltip. Its
decorations can clip when the host is narrower than their combined width.
The folded button stays 28 DIP tall and keeps its 28 DIP width when the host
can fit it.
There is no duplicate compact navigation or fixed viewport threshold.

## Destination menus

Set `Children` on an ancestor to replace its direct link with a native menu:

```go
func destinationPath(router *ui.Router) {
	items := pagePath()
	items[1].Children = []breadcrumb.Item{
		{ID: "docs", Label: "Documentation", URL: "/docs", Icon: icons.BookOpen()},
		{ID: "themes", Label: "Themes", URL: "/themes"},
	}
	breadcrumb.Breadcrumb(items, breadcrumb.Options{Router: router})
}
```

A menu trigger opens locations; it does not also activate its own URL. Child
menus may nest through the same native Menu parts. IDs must be unique across a
menu's entire destination tree. Empty destinations without children are disabled
menu rows. The shared Menu popup owns clipping, placement, scrolling, typeahead,
arrow keys, activation, outside dismissal and Escape/focus return. Only one
path menu is rendered at a time. Menu actions dispatch the original destination
through the current router or URL service. There is no application service, network request or invented success
receipt in the component.

## Fold middle ancestors

```go
func foldedPath(longPath []breadcrumb.Item, router *ui.Router) {
	breadcrumb.Breadcrumb(longPath, breadcrumb.Options{MaxItems: 3, Router: router})
}
```

When `MaxItems >= 3` and the path exceeds it, the first location, an ellipsis
menu and the final `MaxItems-2` locations remain visible. For example, five
locations with `MaxItems: 3` show Home / More ancestors / Current. All middle
locations remain in their original order inside the menu, with their icons,
URLs, disabled state and any child menus. Values below three show the full path.
This is an explicit density choice, independent of window width.

For changing paths, pass a slice signal created with
`ui.NewSignalFunc(pagePath(), nil)` and publish new paths with `Set`, or pass
a function that reads signals and returns `[]breadcrumb.Item`. Reordering an
enabled trigger with a stable ID keeps its menu attached and uses the latest
destinations. Removing it,
disabling it, or changing its role to text or a link closes its menu and
discards its focus. Source snippets in the gallery cache only their last configuration, separately for
each original example owner.

## Semantics and examples

The root is a named native Navigation landmark. The final location carries
`CurrentPage`, with no Tab stop. Enabled ancestor links and menu buttons retain
native focus and roles.

| Code | Form | Entry slug | Page index |
| --- | --- | --- | --- |
| Breadcrumb-01 | Basic | breadcrumb-basic | 163 |
| Breadcrumb-02 | Custom separator | breadcrumb-separator | 164 |
| Breadcrumb-03 | Icons | breadcrumb-icons | 165 |
| Breadcrumb-04 | Destination dropdown | breadcrumb-dropdown | 166 |
| Breadcrumb-05 | Folded ancestors | breadcrumb-collapsed | 167 |

The [public breadcrumb tests](../../tests/breadcrumb) exercise destination changes, disabled ancestors, keyboard navigation and folding in a narrow row.

[Implementation](../../ui/breadcrumb)
