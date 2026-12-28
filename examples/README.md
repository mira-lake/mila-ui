# Mila UI Examples

Within this repository, architecture checks enforce an import-boundary gate across every Go file under `examples/`: files may import only the Go standard library, MyGo, and public `ui/*` or `x/*` packages (external `*_test.go` files may also import their own example package). For standalone external consumer module verification outside this checkout, run `python3 scripts/check-doc-examples.py official`, which compiles the root README program, full component guide programs, and the standalone `examples/apps/*` applications in a separate module.

## Layout

### Component example packages (`examples/<component>/`)

Component directories hold compilable Go packages with `//mila:example` annotations that serve as the single source of truth for Gallery usage snippets and MCP example exports:

- Run `python3 scripts/generate-gallery-examples.py` after editing annotated component examples to refresh `internal/gallery/examples_gen.go` and `cmd/mila-ui-mcp/gallery-examples.json`.
- Verify that every component example compiles cleanly against public APIs with `CGO_ENABLED=0 go build ./examples/...`.
- See [Writing documentation and examples](../CONTRIBUTING.md#writing-documentation-and-examples) for authoring rules.

### Standalone runnable applications (`examples/apps/`)

Standalone `package main` programs demonstrate complete window setup and interactive host state for specific controls:

- [`examples/apps/code-completions`](apps/code-completions/main.go) — synchronous custom code completion host for `CodeEditor-08` (see [CodeEditor guide](../docs/components/code-editor.md#run-the-completion-example)).
- [`examples/apps/searchable-select`](apps/searchable-select/main.go) — searchable `picker.Select` with clearable query state for `Select-02` (see [Picker guide](../docs/components/picker.md#run-the-searchable-selector)).

Run either application from the repository root in a graphical session:

```sh
CGO_ENABLED=0 go run ./examples/apps/code-completions
CGO_ENABLED=0 go run ./examples/apps/searchable-select
```

For a complete [AI workbench](apps/workbench/) with session drafts, simulated tool calls and stoppable Markdown replies, run `CGO_ENABLED=0 go run ./examples/apps/workbench`. All replies are scripted locally.

To run an example from an independent module outside this checkout, follow the [dependency setup and launch commands](../README.md#run-the-example).
