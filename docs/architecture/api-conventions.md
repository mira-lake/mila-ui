# Public API conventions

## Names

The package qualifier supplies the component name. Use `pkg.Options`,
`pkg.State`, `pkg.Style`, `pkg.Tone`, `pkg.Size`, `pkg.Variant`, `pkg.Item`,
and `pkg.Entry` where the package already identifies the role. Keep a
form-specific qualifier when it distinguishes APIs in the same package, as in
`menu.ActionMenuOptions`. Name configuration structs `Options` or
`<Form>Options`. Reserve `Config` and `Props` suffixes outside the public UI API.

## Options

Make the zero value of an options struct safe and useful. Omitted fields use
documented defaults or leave optional behavior disabled. Pass required values
as explicit arguments where practical. Use keyed literals in consumers, Gallery
usage, and documentation so optional fields can be added with compatible
zero-value behavior.

## State and cleanup

The host retains mutable `State` across frames for each logical instance and
window. A state that owns timers, animation handles requiring teardown, bitmaps,
channels, or closeable sub-states declares its own idempotent `Close()`. Call it
when retiring or replacing the owner. Document when to close the state and
whether it can be reused. A promoted method on an embedded field cannot cover
the owning state's cleanup contract. Review ownership and cleanup behavior even
when the [architecture checks](../../tests/architecture/api_conventions_test.go)
pass.

## Compatibility

Before v1.0, make intentional API corrections directly and migrate callers,
examples, tests, and docs together. Record the old and new public names in the
[migration guide](migration.md#package-scoped-public-type-names) when removing superseded names.

From v1.0 onward, compare the candidate against the latest release in its
major version with [`apidiff`](https://pkg.go.dev/golang.org/x/exp/cmd/apidiff).
Review behavioral contracts separately. Publish compatible additions in a
minor release and compatible fixes in a patch release. Put incompatible
changes in a new major version with migration guidance. Follow the
[Go module versioning rules](https://go.dev/doc/modules/version-numbers).
