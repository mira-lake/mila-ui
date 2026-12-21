# Build scratch and reusable Go cache

On POSIX hosts, the repository checks, Web build and documentation checks use
`scripts/build_job.py`. Commands run outside the wrapper retain the caller's
cache policy. POSIX process-group recovery applies to POSIX hosts only.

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
worktrees and target platforms. `MILA_GO_CACHE_ROOT` overrides its parent directory;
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
recovery or project-owned cache pruning. Default compiler parallelism (`-p` and
`GOMAXPROCS`) resolves to `min(4, cpu_count)` (falling back to `2` when CPU count
is unavailable), capped by `MILA_BUILD_PROCS` when set (which also clamps larger
explicit `-p` and `GOMAXPROCS` values). These are per-job limits,
not a host-wide scheduler. Jobs require at least 3 GiB free on both filesystems
at entry; that guard does not guarantee peak usage.

## Compatibility and behavior checks

The wrapper defaults to `-trimpath` and respects an explicit override. Stack
traces use import paths. Worktrees with identical inputs can share compiled
packages. Go accounts for toolchain identity, sources, dependencies, target,
build tags, coverage and compiler flags in its [build cache](https://pkg.go.dev/cmd/go#hdr-Build_and_test_caching).

The full check runs tests with `-count=1` and can reuse compiled objects. It
also runs vet, documentation examples, SDK checks and native and Wasm builds.
Native and Wasm outputs live in job scratch.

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
