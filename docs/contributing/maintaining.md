# Maintainer workflows

This guide covers repository maintenance workflows for maintainers working in a
shared local clone: linked task worktrees, local Git hooks, revision-bound
pre-push verification, and interactive/Web preview publishing. External
contributors should start with [CONTRIBUTING.md](../../CONTRIBUTING.md).

## Task worktrees

In a shared clone, keep the primary checkout on `main`. Start a new branch
and worktree from the current remote main, even when the primary checkout has
unfinished work:

```sh
python3 scripts/worktree.py start feature/project-panel ../mila-project-panel
```

For a local handoff, read `git show refs/heads/main:CONTRIBUTING.md` before
choosing checks. A fetch updates `origin/main` while existing worktrees keep
their checked-out files. Merge the finished branch into local `main` and run
the affected [quick checks](../../CONTRIBUTING.md#pre-merge--stage-review-verification) there.
From the primary checkout, confirm the task tip is reachable from `main` with
`git merge-base --is-ancestor <task-branch> main`. Once the worktree is idle
and all local files worth keeping have been saved, use `git worktree remove`
on its path and `git branch -d` on its branch. A batch can be pushed later.

A comparison can finish with the old commits outside the history of `main`.
In the entry made when the branch was created, record the comparison result
and the destination commits for any fixes carried over. If the comparison
found nothing to carry over, record that outcome. The owner removes the
comparison branch and any associated worktree once its purpose is met.

After a mainline push, run the following command **in the primary checkout**.
It fetches main and fast-forwards a clean checkout. A local commit, an edit
or an unfinished Git operation requires reconciliation before it can advance.

```sh
python3 scripts/worktree.py sync-main
```

For a shared clone, [the pre-commit hook](../../scripts/git-hooks/pre-commit) also
catches accidental commits directly on local main. To install it in a clone
with the default hook directory and no existing pre-commit hook:

```sh
hook=$(git rev-parse --git-path hooks/pre-commit)
test ! -e "$hook" && install -m 755 scripts/git-hooks/pre-commit "$hook"
```

If the clone already uses hooks, call this check from its existing pre-commit
hook. Git configuration and hooks are local to each clone.

## Before a GitHub push

Install the project verifier in each publishing clone so a regular `git push`
checks the committed branch or tagged commit being sent. In a clone using
the default hooks directory with a free pre-push slot, run:

```sh
hook=$(git rev-parse --git-path hooks/pre-push)
test ! -e "$hook" && install -m 755 scripts/verify.py "$hook"
```

The installed verifier also supports a fast check across linked worktrees:

```sh
git config --local alias.mila-check '!python3 "$(git rev-parse --path-format=absolute --git-path hooks/pre-push)" --quick'
git mila-check
```

Preserve existing hooks and invoke the verifier with Git's ref updates on stdin
when integrating it with another hook. Refresh the installed copy when the
verifier changes. The Go toolchain should be on `PATH`. A clone with a
dedicated toolchain can set `git config --local mila.goBinary /path/to/bin/go`.

The verifier runs in a fresh checkout of the outgoing commit. It stores logs
and passing receipts under `mila-checks/` in the shared Git directory.

- The default pre-push check (`scripts/check.sh pre-push`) runs the script
  tests (when applicable), locale and hygiene (`--strict`) checks, formatting
  and SDK verification, generated-file checks, Wasm probe size report
  (`size_gate.py --profile probe`; growth beyond a profile's review threshold
  prints a warning for reviewers, while forbidden dependency paths fail), Go
  vet, package tests, Gallery catalog
  tests (when applicable), `go tool mygo vet` for each module, and a native
  Gallery build.
- The full check (`scripts/check.sh full` or `MILA_FULL_VERIFY=1 git push`)
  also runs the documentation examples, visual regression tests, full sharded
  Gallery tests, Gallery Wasm build and Node Wasm tests. Use it for releases
  and SDK upgrades.

A matching full receipt also covers the fast check. A failed check blocks the
push and leaves its log available. To check the current working tree directly,
use `scripts/check.sh official` (or `scripts/check.sh official --no-visual` to
omit local visual baselines as CI does). Both checks load package-private tests
from `tests/<package>/testdata/private` and `tests/x/<package>/testdata/private`
through `scripts/private_tests.py`. Plain `go test ./...` skips those files.

Combine finished branches locally and exercise the affected behavior on the
combined result before pushing.

## Interactive and Web preview publishing

For an interactive UI change, prefer verifying locally with the native Gallery
(`go build -tags e2e ./cmd/gallery` with native UI automation, or
`go run ./cmd/gallery`), opening the exact `#components/<form-code>` route and
exercising the changed interaction. When a shareable online Web preview is
needed, run `python3 scripts/publish-web.py` for a named task preview or
`python3 scripts/publish-web.py --build-only` for a local Web build, and report
the version you checked.
