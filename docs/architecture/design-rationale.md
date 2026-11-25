# Package layout and ownership

The Go module has no root package. Import a specific control such as `ui/button` or a foundation such as `ui/theme`. Each public package declares its purpose in `doc.go`. Its black-box tests live in a matching directory under [tests](../../tests).

## Package dependencies

The [package contract](../../tests/architecture/contracts_test.go) assigns packages to four responsibility layers and lists the permitted imports within each layer.

| Layer | Responsibility | Examples |
| --- | --- | --- |
| Foundations | Color, motion, assets, shared native primitives and UI-independent algorithms | [Theme](../../ui/theme), [motion](../../ui/motion), [kernels](../../internal/uikernel) |
| Atomic controls | Input, action and status | [Button](../../ui/button), [input](../../ui/input), [checkbox](../../ui/checkbox) |
| Navigation and surfaces | Selection, overlays and control composition | [Menu](../../ui/menu), [picker](../../ui/picker), [surface](../../ui/surface) |
| Composite widgets | Readers, charts and application-facing layouts | [Chart](../../ui/chart), [composer](../../ui/composer), [file tree](../../ui/filetree) |

A numeric kernel receives and returns data. The public component converts that data into MyGo elements. The [terrain adapter](../../internal/uishared/terrainnative) illustrates how native rendering can consume the [geometry kernel](../../internal/uikernel/terraincore) without introducing a reverse dependency.

## Files and public declarations

Use the component name as the package qualifier and the file name for the implementation's responsibility. Public APIs use documented options, caller-retained state and explicit lifetime methods. The [API conventions](api-conventions.md) describe this contract.

## Gallery and tests

The [catalog](../../internal/gallery/catalog_entries.go) connects each discoverable form to a stable code and an implementation. [Component guides](../README.md) describe its public API and interaction. Tests for a public control call that package through its exported entry points. Tests for a pure algorithm live beside its owning kernel.
