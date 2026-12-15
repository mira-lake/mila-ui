# Web Preview & Publication

Open **[https://ui.withmila.dev/](https://ui.withmila.dev/)** to run the live MyGo/WebAssembly component browser in the browser.

## Local Web Preview

Local builds need no publishing account, credentials or configuration file.
Use Linux with the Go version declared in `go.mod`, Python 3 and Git on `PATH`;
see the [platform and tool matrix](../contributing/README.md#platform-and-tool-matrix).
From the repository root:

```sh
preview_dir=$(mktemp -d)
python3 scripts/publish-web.py --build-only --output "$preview_dir"
python3 -m http.server 8000 --bind 127.0.0.1 --directory "$preview_dir/build-1/public"
```

Open **http://127.0.0.1:8000/** in a browser. The temporary output root starts
at `build-1`; when reusing an output root, use the actual `public` path printed
by the builder. Stop the local server with Ctrl+C. The chosen output directory
is yours to remove when finished; it is separate from the persistent Go cache.

Without `--output`, a fresh environment keeps builds under
`~/.cache/mila-ui/web-preview/build-N/public`. An optional `--config` can set
`output` and `go_binary` (the full path to Go); an existing default configuration
at `~/.config/mila-ui-preview.json` is also honored. Build-only never reads
publishing credentials or calls the deployment API. An explicitly requested
configuration must exist and contain valid JSON.

Each output contains a static `index.html`, hashed Wasm/runtime assets and
`version.json`. Serve the entire `public/` directory over HTTP so the page can
fetch the assets. The builder verifies the [pinned MyGo SDK](sdk-enhancements.md)
before building the Gallery.

The page starts downloading Wasm alongside font loading. When the compressed
module exceeds the 25 MiB limit for a single Pages asset, the builder splits
the gzip stream across hashed `.wasm.part` files. Keep these files together
and serve their stored bytes unchanged. The page requests them in order and
streams the output of one gzip decoder to the WebAssembly compiler.
`download_bytes` in `version.json` is the combined compressed size.
Go runs once the program and font decision are both ready. Program fetch,
decompression, compilation or startup errors show a reload prompt, including
while fonts are still loading.

## Interface Fonts

Every build packages the complete licensed Geist and Noto Sans SC resources.
The host uses all three faces by default and adopts them before running Go.
`?font=system` bypasses font downloads for diagnostics.
A failed load selects system fonts before the first layout. The 30-second font
deadline covers face loading and browser font-set readiness. A timeout clears
any registered candidate faces and selects system fonts before startup.
`?font=geist&font-fail=1` deliberately exercises the missing-font fallback.
Sources and licenses are in the [font asset record](../../licenses/interface-fonts/README.md).

For an isolated deployment, set `branch` and `public_url` to a preview branch
in a separate local configuration with its own receipt output. The default
publication branch remains `main`.

## Maintainer Publication

Publishing uses the same builder and additionally needs the maintainer's local
configuration. Keep it outside the repository; for example:

```json
{
  "output": "/path/to/preview-records",
  "project": "your-pages-project",
  "credentials": "/path/to/cloudflare.env",
  "branch": "development",
  "public_url": "https://preview.example.org/",
  "main_url": "https://gallery.example.org/"
}
```

The credentials file supplies `CLOUDFLARE_ACCOUNT_ID` and
`CLOUDFLARE_API_TOKEN`; it is not required for local previews. `go_binary` is
optional when Go is already on `PATH`. Publish with
`python3 scripts/publish-web.py --config /path/to/preview.json`.
The configured `output` retains version/deployment receipts; compiler scratch
and uploaded payloads are reclaimed by the build job. A missing publication
configuration is reported before compilation, with the local-build alternative.

## Fast UI Preview Loop

Use this flow when a UI change is ready for interactive review or delivery.
Intermediate edits and local merges use the affected local checks.

1. Format changed files and run regressions for the affected behavior and callers.
2. Build and publish the actual Wasm app through the existing publisher.
3. Verify the deployed build/commit and provide its real interactive URL.

Build and publish via:

```sh
python3 scripts/publish-web.py
```

The default publish command deploys to the configured preview branch. It records
the source revision, working tree status and Wasm hash and checks the immutable
deployment and the branch alias. Use a short branch name if supplying a
`public_url`; with that setting omitted the publisher uses the alias returned
by Pages.

### Updating the shared Gallery

After the integration gates pass and the verified commit has been pushed to
`origin/main`, publish the same revision to the shared Gallery:

```sh
python3 scripts/publish-web.py --publish-main
```

The publisher checks the live remote and requires a clean source checkout.
It builds a fresh checkout of the verified commit and rechecks the source,
remote revision and Pages production branch just before requesting deployment.
Shared publishes for the same project are serialized on each publishing host.
A named task preview may contain uncommitted work. The provider's production
branch requires explicit shared publication. `main_url` selects the shared
domain to verify. The deployment receipt also contains its immutable URL.
`latest.json` describes the latest deployment recorded in that output directory,
which may be a task preview. Check `version.json` on the intended public address.

<a id="full-verification-belongs-to-formal-closeout"></a>

### Verification before a GitHub push

Develop locally with targeted checks. Expand them when API, state, lifetime,
persistence, dependencies or SDK behavior changes. Publish an isolated preview
when the UI needs review. Run the complete [pre-push checks](../../CONTRIBUTING.md#before-a-github-push)
once on the outgoing batch, or on explicit request. The shared Gallery
publication procedure above still verifies the already-pushed source.

## Build Scratch Lifecycle

Except for retained build-only output, the check and publish scripts (`scripts/check.sh`, `scripts/publish-web.py`, `scripts/build_job.py`) allocate temporary compiler outputs inside bounded scratch directories and remove them automatically on exit so the repository tree never accumulates `.wasm` binaries or build artifacts. Every `--build-only` run retains the uncompressed `app.wasm` and deployable `public/` directory in a numbered build directory. The output root comes from `--output DIR`, then the configuration, and defaults to `~/.cache/mila-ui/web-preview`.
The [Go cache lifecycle](../contributing/build-cache.md) keeps reusable compiled
actions outside job scratch, shared across jobs and worktrees with idle-only
space management.

## Web Accessibility Support

Mila UI uses native MyGo controls and supplies accessibility names, roles,
values and states. Native `ui.Tester` checks exercise that semantic tree and
keyboard behavior. They do not verify a browser accessibility tree or desktop
screen-reader integration.

The pinned MyGo v1.0.0-beta.13 Web backend leaves `UpdateAccessibility` unimplemented
(`internal/web/surface.go`). Its canvas UI does not publish the native semantic
tree to browser assistive technology. Keyboard navigation can work without that
bridge. Verify screen-reader support independently.

Applications requiring Web screen-reader access need an accessible host
alternative or a working SDK bridge. Before claiming support, inspect the real
browser accessibility tree and test a screen reader for names, roles, states,
value changes and focus order. Desktop support likewise needs validation with
the target platform's assistive technology; the Web limitation alone says
nothing about desktop support.

### Isolated task previews

Set `branch` in the external publication configuration to a task branch and
`public_url` to that branch’s Pages alias. The publisher sends this branch
in the deployment request, leaving the production alias on its existing build.
Configure a named branch for routine publication. Use `--publish-main` to
update the shared Gallery. The returned deployment URL is immutable.
