# Builds and checks

Run `scripts/check.sh quick` to build the native Gallery. To exercise an affected package, pass its Go test arguments to the same entry point. The [component authoring guide](components.md) describes where to place a package, its external tests and Gallery examples.

```sh
scripts/check.sh quick
scripts/check.sh quick -count=1 ./tests/button
python3 scripts/check-doc-examples.py official
```

Build jobs isolate temporary outputs and reuse the [Go action cache](build-cache.md). The [pre-push verifier](maintaining.md#before-a-github-push) checks the outgoing revision against the [pinned SDK](../architecture/sdk-enhancements.md#build-a-consumer-app); see [maintainer workflows](maintaining.md) for task worktrees, Git hooks, and Web preview publishing.

## Platform and tool matrix

| Target | Entry point and behavior |
| --- | --- |
| Native SDK | [go.mod](../../go.mod) pins MyGo. Run the native Gallery with `CGO_ENABLED=0 go run ./cmd/gallery` in a graphical session. |
| WebAssembly | [Local Web Preview](../architecture/publish-web.md#local-web-preview) builds and serves the same Gallery for the browser. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support) for the SDK's exposure of native semantics. |
| Public API and examples | Follow the [public documentation rules](../../CONTRIBUTING.md#public-documentation). [Architecture tests](../../tests/architecture) check declarations, layout, published links and third-party inventory entries. [The example checker](../../scripts/check-doc-examples.py) builds complete Go programs from the usage guides. |
