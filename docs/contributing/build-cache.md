# Build scratch and reusable Go cache

On POSIX hosts, `scripts/check.sh`, publishing, documentation checks and direct
enhanced-SDK commands use `scripts/build_job.py`. Raw Go commands outside these
entrypoints retain the caller's cache policy. Windows enhanced-SDK behavior is
unchanged; POSIX process-group recovery does not provide Windows job management.

## Separate lifetimes

`~/.cache/mila-ui/build-work` holds job-owned scratch by default. Quick checks
use `~/.cache/mila-ui/quick-build/<worktree-id>`, keyed by the worktree's
Git metadata directory. `MILA_BUILD_ROOT` overrides either default. A lock
serializes jobs using the same root. Each job creates a fresh `TMPDIR`
and removes temporary compiler work and outputs after success, failure or handled
interruption. Nested commands join the recorded job. SIGTERM/interrupt stops the
command group before removal. After SIGKILL or restart, the next invocation
recovers only marked orphan jobs whose process group has exited or belongs to a
previous boot. Live groups, unrecognized directories and symlinks are retained.

`~/.cache/mila-ui/go-build/cache` is persistent `GOCACHE`, shared across jobs,
worktrees and SDK modes. `MILA_GO_CACHE_ROOT` overrides its parent directory;
changing `MILA_BUILD_ROOT` does not change the cache. The roots must not overlap.
The wrapper selects this cache even if the caller has another `GOCACHE` setting.
It never cleans the caller's module cache or another tool's Go cache.

Jobs already running an older wrapper keep their original job-local cache until
that wrapper exits. Nested commands recognize its validated owner/process-group
marker and join it, so updating a checkout during an existing job does not
reenter its scratch lock or redirect its cache. Newly started jobs use the
persistent cache; no active job migration or process restart is required.

Each job leases the persistent cache independently of its scratch lock. Concurrent
jobs with different scratch roots can share it. Both locks pass to the command
process, so killing the supervisor does not make live compiler work eligible for
recovery or project-owned cache pruning. Default compiler parallelism remains
`-p=2` and `GOMAXPROCS=2`, unless explicitly configured. These are per-job limits,
not a host-wide scheduler. Jobs require at least 3 GiB free on both filesystems
at entry; that guard does not guarantee peak usage.

## Compatibility and behavior checks

The wrapper defaults to `-trimpath`, preserving an explicit caller override. This
removes checkout paths from compilation inputs and debug paths, including the
enhanced SDK's randomly located projection. Stack traces use import paths rather
than absolute checkout paths. Identical source can then reuse compiled packages
across jobs and worktrees without persisting SDK projections or generated
modfiles.

Go's action IDs distinguish toolchain/compiler identity, source contents,
dependencies, target OS/architecture, build tags, coverage and compiler flags.
Official and enhanced SDK builds share compatible dependencies while different
SDK content and `mila_enhanced` sources get different actions. No custom SDK label
or directory name substitutes for those inputs. Native/Wasm outputs remain job
scratch. See [Go build and test cache documentation](https://pkg.go.dev/cmd/go#hdr-Build_and_test_caching).

Linking can still run on a warm build. The enhanced command's temporary local
replacement also appears in main-package build metadata, so that package can
recompile even when the SDK and library packages are reused. VCS metadata changes
can likewise rebuild a main package. These are valid input changes, not reasons
to persist temporary SDK trees or bypass checks.

The full gate uses `go test -count=1`: compiled artifacts can be reused, but
behavior and coverage tests execute every time. Vet, documentation examples,
SDK checks and native/Wasm compilation remain in both SDK gates.

## Space management

Go retains its native age trimming. Additionally, idle job entry and exit scan
recognized Go action/output entries. Project maintenance expires entries
unused for 14 days, or, if they exceed 8 GiB allocated, removes oldest entries
until at most 6 GiB remain. Cached executable directories count toward this
budget. The last cache user checks growth from its job before releasing the
lease, so an oversized cache does not wait for the next day or invocation.
This is a soft budget at idle boundaries, not a hard running-job quota:
active jobs can grow it and delay maintenance. Unknown files and symlinks are
left alone; fuzz inputs and the module cache are outside this policy.

Maintenance requires an exclusive cache lease; ordinary builds hold shared
leases. Automatic maintenance skips busy caches, and a job whose process group
could not be confirmed stopped skips exit maintenance. Explicit maintenance can be
run without starting a build:

```sh
python3 scripts/build_job.py --prune-cache
```

It reports allocated bytes before/after and entries removed, or exits nonzero if
the cache is in use. It never stops an active job. Do not remove lease locks or
run `go clean -cache` against a live shared cache. Normal job exit and orphan
recovery remove only job scratch, never the persistent cache. No timer or service
is installed. Deployment receipts, source and explicit build-only artifacts
retain their existing independent lifetimes.

For controlled measurements, use a new `MILA_GO_CACHE_ROOT` rather than emptying
a shared cache. Keep Go version, target, flags and parallelism fixed; record
wall/CPU time, peak RSS, cache allocation, actual compiler invocations (`-x`),
host load and scratch cleanup. Compare separate cold/warm jobs, an identical
checkout at another path, and a source edit whose result is checked. Test SDK,
target and flag changes independently of the timing comparison.
