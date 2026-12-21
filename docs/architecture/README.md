# Architecture and package boundaries

Applications import stable packages under [ui](../../ui) and experimental domain/shell packages under [x](../../x). Each component package defines its public options and state types and renders the native controls. The host retains state instances and calls their disposal methods when retiring them. The host supplies application data, persists changes and executes actions reported through callbacks.

| Code | Responsibility |
| --- | --- |
| [Public packages (`ui/*`)](../../ui) | Stable controls, theme tokens, motion and embedded icons. [Public API conventions](api-conventions.md) describe names, zero values and teardown. |
| [Experimental packages (`x/*`)](../../x) | Experimental AI workbench, shell and domain widgets built on `ui/*`. See [`x/README.md`](../../x/README.md). |
| [Numeric kernels](../../internal/uikernel) | Algorithms for color, geometry, comparison and other data transforms, independent of the UI. |
| [Shared native code](../../internal/uishared) | Window-scoped handles, overlays, painting and geometry shared by components. [Shared lifetimes](maintenance.md) describes ownership and cleanup. |
| [Gallery](../../internal/gallery) | Registers runnable forms, their navigation and localized examples. Each form has a [stable identity](catalog-identities.md). |
| [External tests](../../tests) | Exercise component packages through their public API. The [architecture tests](../../tests/architecture) also check package edges, GoDoc, file layout and Markdown links. |

The [theme contract](design-tokens.md) defines the appearance roles used by controls. [Custom styling and motion](custom-patterns.md) describes where their native implementations live. Gallery strings use the [locale catalog](i18n.md). For application composition, see the [composer](composer-design.md), [chart layout](chart-foundation.md) and [component guides](../README.md).

[Theming and display](theming-and-display.md) covers window preferences, appearance scopes and host wiring.
