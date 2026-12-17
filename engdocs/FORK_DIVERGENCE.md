# Fork divergence: Voxist/beads vs upstream

This fork tracks upstream `gastownhall/beads` (the project's home since it left its original org) and
carries a set of local changes. This document records **what diverges, why, and
whether it is ever expected to converge**, so a resync does not have to
re-derive that judgement from `git log`.

Keep this file current when a resync lands or an upstream PR changes state.

## Remotes

| Remote | Repo | Role |
| --- | --- | --- |
| `origin` | `gastownhall/beads` | **upstream** |
| `bfork` | `Voxist/beads` | **this fork**; `main` tracks `bfork/main` |
| `mine` | `bourgois/beads-fork` | **personal fork**; upstream PRs are filed from here |
| `cstar`, `maphew` | peer forks | reference only |

The naming is inverted from the usual convention: `origin` is *upstream*, not
the fork. A bare `git push` on an untracked branch targets upstream. Check
`git status -sb` before pushing.

## Retired 2026-10-28 (gascity #266)

Gas City retired its `[beads] proxied` opt-in (gascity #266, merged and
deployed; the live city runs `dolt_mode=server`), so the fork's proxied stack
was dropped on `refactor/ga-s69mk.3-bd-drop-proxied-stack` (ga-s69mk.17). The
evidence and commit lists are in the Phase 0 census,
`gascity/worktrees/converge-20261014-artifacts/census-bd.md`, rows F1, F2 and F5.

- **db-proxy connection pooling** (F1, plus F2 `BEADS_PROXY_IDLE_TIMEOUT`):
  the session-pooling proxy (`pool.go`, `pooledconn.go`, `mysqlwire.go`),
  `BEADS_PROXY_POOL_SIZE` and the `db-proxy-child --pool-*` flags are gone;
  upstream never took #4303, and its `--proxied-server-idle-timeout` replaces
  the env knob.
- **proxied-server deploy path** (F5): the routed `DoltStorage`, the
  `requireStore` nil-store guard, `storeForRawDoltSync`, the
  `proxied_unsupported` guards, the vp-w7tc port-file fix and the
  `open_backend.go` routing are gone; bd is back on upstream's proxied mode,
  which routes through the UOW provider and refuses unsupported operations
  itself. `ErrStoreIdentityMismatch` (census F6) is a separate row and stays.

[CONNECTION_POOLING.md](CONNECTION_POOLING.md) and
[CONNECTION_POOLING_DEPLOYMENT.md](CONNECTION_POOLING_DEPLOYMENT.md) are kept
as history only.

## Permanent divergence — stays local

### db-proxy log hygiene (census F3)

Lumberjack rotation and gzip for `proxy.log`, the per-connection trace gate
(`Debug` / `BEADS_PROXY_DEBUG`, `db-proxy-child --debug`), the rate-limited
disconnect logger and the `.metadata_never_index` Spotlight marker survived the
2026-10-28 retirement. The disconnect logger (`logSessionError`) has had no
production caller since then: its only caller was the pooled session path. `TestDbProxyChildProxyOpts_CarriesForkDebug` pins the
`Debug` field inside upstream's `dbProxyChildProxyOpts`, so a resync that takes
upstream's one-line `NewProxyServer(dbProxyChildProxyOpts(srv))` keeps it.

### be-pen9 shared backend (unmerged, fork-only)

`archive/be-pen9-shared-backend` holds the shared-proxy consolidation
(`SharedProxyRootDir`, `BackendLocalSharedServer` dispatch, T-001..T-008) from
the closed PR Voxist#5. `BackendLocalSharedServer` partially landed on `main`;
`SharedProxyRootDir` did not. Kept as an archive, not as active work.

## Landed upstream — do not re-carry

These fork fixes are **in `origin/main`**, in reworked form. Our original
versions must be dropped at resync rather than merged alongside, or the tree
ends up with two fixes for one bug.

| Fork PR | Landed upstream as | Upstream commit |
| --- | --- | --- |
| Voxist#4449 bootstrap `sync.remote` guard | #5400 | `8501a27c3` |
| Voxist#4407 Dolt 1105 merge-conflict retry | #5335 | `a48e372c8` |
| Voxist#4355 MySQL 1213 / invalid-connection retry | #4462 | `55914fb08` |

All three needed a **replacement transport**: GitHub blocks base-repo
maintainers from pushing to an organization-owned fork branch, so maintainers
could not amend our PR in place and re-landed it themselves with authorship
preserved.

> **Contribution rule:** file upstream PRs from **`bourgois/beads-fork`**, never
> from `Voxist/beads`. "Allow edits by maintainers" does not work on an
> org-owned fork, so a maintainer who wants to amend a PR cannot push to it —
> every org-fork PR we filed (#4355, #4407, #4449) cost them a manual
> replacement transport instead. Confirmed working on the personal fork:
> `maintainer_can_modify` is `true` on #6096/#6097/#6098.
>
> ```
> git remote add mine git@github.com:bourgois/beads-fork.git
> git push mine <branch>
> gh pr create --repo gastownhall/beads --head bourgois:<branch>
> ```
>
> **The fork is `beads-fork`, not `beads`, deliberately.** `bourgois/beads` is a
> REDIRECT to `Voxist/beads` — the same repository, id `1261574242` — left by the
> transfer to the org, and it resolves at the GIT level, not just the web UI:
>
> ```
> gh api repos/bourgois/beads --jq .full_name        # -> Voxist/beads
> git ls-remote https://github.com/bourgois/beads.git  # -> Voxist/beads' main
> ```
>
> Creating a repo at that path would DISABLE the redirect, silently retargeting
> anything still configured with the old URL — reads would return the wrong
> repository and a push would land in it, neither failing loudly. Nothing on the
> dev machine referenced it when this was checked, but other clones, CI configs
> and teammates could not be inspected, so the name was left alone. Do not
> reclaim it casually; if you ever want it, audit those first.

### Superseded 2026-12-17 — ids-first counts hydration (vp-6y90n)

The fork's ids-first hydration of filtered counts searches (Voxist/beads#81,
vp-6y90n, shipped in 1.96.2: `d04f6ee37` and `578a3ece0`) was dropped at the
2026-12-17 resync in favour of upstream gastownhall/beads#8535 (`5bf9bd7da`),
which carries #7643 and #8233 and covers both seams (the store-backed reader
and the proxied single-plane routes). Every file the fork commits touched
takes upstream's version. The two differ on wide reads: the fork hydrated any
filtered match of up to 100 ids by id, and upstream goes ids-first only for a
page whose deepest row is within one 200-row batch (or, on the store-backed
seam, when a 201-id probe holds every match). Upstream's review measured
ids-first on wide reads at 3 to 9 times slower than the predicate form, so
wide reads keep the single statement. The probe exists only on the
store-backed seam, so on a proxied-server workspace an unbounded filtered
read of one plane (the default `bd list`) no longer goes ids-first, whatever
it matches; a read that merges issues and wisps still does. `TestSearchIssuesWithCountsFilteredLookupEmbedded`
and the fork's parity cases went with the fork code; upstream's
`searchcountsequiv` suite and its oracle tests replace them.

### Landed 2026-09-03 — the personal-fork route worked

`#6096`, `#6097` and `#6098` all merged upstream on **2026-09-03**, filed from
`bourgois/beads-fork` with `maintainer_can_modify`. No replacement transport was
needed for any of them; that is the whole difference the contribution rule above
buys, and it is now demonstrated rather than argued.

| Fork branch | Landed upstream as | Upstream commit |
| --- | --- | --- |
| `--include-ephemeral` on `bd list` | #6098 | `cbf84cb1c` |
| `TZ` propagation to the `bd` child | #6097 | `b39636615` |
| `sed_inplace` BSD-sed fix | #6096 | `a4afdef45` |

Their fork-side originals were **dropped at the 2026-09-03 resync**, not merged
alongside. `cmd/bd/list.go`, `cmd/bd/list_input.go` and
`scripts/update-nix-vendorhash.sh` are byte-identical with upstream again, so
three carry rows are gone. Upstream's `bd list` also now REFUSES `--wisp-type`
without a plane, which the fork's version did not: taking upstream's file whole
is what picks that up.

**The obvious next question, answered so nobody re-derives it.** Fork commit
`1da55672e` ("stray `default.nix''`, wisp-plane narrowing, coverage") holds the
fork's own version of the #6096 sed fix, so it reads like a second thing to
drop. It is not. Its wisp-plane half was ALREADY reverted by `96a40b308` before
this resync, and `internal/workapi/list.go` plus
`internal/workapi/testdata/list_filter_golden.json` were byte-identical with
upstream going in. What survives from that commit is only the one-line
`internal/workapi/count.go` guard and the fork-owned
`internal/workapi/count_skipwisps_test.go`, both of which stay — upstream has
no count-side flag. Check the DIFF, not the commit message.

**Flag shape is deliberately upstream's.** `--include-ephemeral` is now
registered on four commands: `bd list`, `bd ready` and `bd linear sync` are
upstream's, `bd count` is ours. One registration each; the name, the
`IncludeEphemeral` request field and the `include_ephemeral` wire parameter are
identical across all of them. `bd count`'s help text follows `bd list`'s
wording rather than its own, because the count side is the half still to be
upstreamed and should read like the half that already landed. Its one addition
is a trailing clause distinguishing it from `--include-infra`, which sits
beside it on that command and advertises cardinality matching.

## Filed upstream, awaiting review

Filed from `bourgois/beads-fork` with `maintainer_can_modify`. None is fork
carry — each fixes an upstream bug the fork happened to hit.

**Filed upstream, status as of 2026-11-04** (checked with `gh` at the
2026-11-04 resync):

| PR | From fork | What |
| --- | --- | --- |
| [#6125](https://github.com/gastownhall/beads/pull/6125) | #35 | machine-local config keys routed to the `config.local.yaml` sidecar (#6124 was its closed first attempt). Open: main merged in again at 9c3c9b13a, and approved there on 2026-12-10; not merged yet. |
| [#6240](https://github.com/gastownhall/beads/pull/6240) | #32 | `--include-ephemeral` on `bd count` — the other half of the pair #6098 landed. Merged 2026-09-29. |
| [#6251](https://github.com/gastownhall/beads/pull/6251) | #39 | `MIGRATION-FREEZE` findable in `.beads/` outside Gas Town. Closed 2026-09-18 as superseded by #6043, which keys the gate on the marker itself. |
| [#7565](https://github.com/gastownhall/beads/pull/7565) | branch `fix/verify-project-identity-read-error-fc` on `mine` (no fork-side PR; filed 2026-10-15) | `verifyProjectIdentity` fails closed on a metadata READ error — the `err != nil || dbID == ""` conflation silently granted the connection in the restart window where the port frees and reads fail together. Empty `_project_id` still skips; the refusal fires on what survives `withReadTx`'s bounded retry. Approved 2026-11-01 after the 2026-10-15 change request, still open, and **superseded by #8088** (next row). Fork `main` still has the conflation. |
| [#8088](https://github.com/gastownhall/beads/pull/8088) | none: upstream's re-land of #7565, with credit (opened 2026-11-03) | Approved 2026-11-03, not merged. Differs from #7565 in two ways: it keeps a soft-skip for a database with no `metadata` table (no bd schema yet, such as one created ahead of `bd init`; `dberrors.IsMissingTable`), which #7565 refused, and its refusal points at `bd dolt status` instead of #7565's destructive remedies. The fork carries neither version, so the resync after #8088 merges brings upstream's version in; take it whole and do not re-apply #7565's branch. |
| [#8040](https://github.com/gastownhall/beads/pull/8040) | branch `test/queued-init-notice-race` on `mine` (no fork-side PR; filed 2026-11-01) | Test-only: `TestAcquireCommandWorkspaceGatesQueuesBehindWaitingInit` could build its wait notice between the gate's intent flock and its `.intent.info` sidecar write; the fix waits for the sidecar before checking the queued-init notice. Approved 2026-11-01, not merged. |
| issue [#8044](https://github.com/gastownhall/beads/issues/8044) | none (filed 2026-11-01) | `verifyGlobalProjectIdentity` has the same read-error conflation for `beads_global`, and its mismatch error misformats. #8088 leaves the global verifier to this follow-up. Open; no PR yet (only #7565 mentions it). |

**Queued, in order, each behind the one it needs** (GitHub cannot stack a PR on
a branch in a different fork — learned on #6240 — so these wait for a merge
rather than being filed as supersets):

| Waits for | Branch on `mine` | From fork | What |
| --- | --- | --- | --- |
| #6251, closed 2026-09-18; re-offer against #6043's design | `feat/migration-freeze-gates-store-open` | #43 | the store-open gate: a read under a freeze no longer migrates. Already cherry-picked onto #6251's branch, all 14 freeze tests green there. |
| #6240, merged 2026-09-29, so unblocked | (rebuild from `main`) | #37 + #38 | `bd count --type <infra type>` reads the plane its rows live in. Must be rebuilt from BOTH squashes — the branch that carried #37 alone was deleted from `mine` on 2026-09-03 because #38 fixed two defects in it. |
| #44 merging here | `fix/metrics-reap-test-waits-for-the-reap` | #44 | upstream's `TestStartDetachedReapsExitedChild` fails on the first zombie sighting instead of at its deadline. |

The three below MERGED on 2026-09-03 — see *Landed upstream* above. The table is
kept because the environmental-failure catalogue under it is what the next
reader needs, not the PR states.

All four were rebased onto upstream `40b323245` on **2026-09-02**. Every red
check on them before that rebase was environmental and none was reproducible:
a Dolt testcontainer dying mid-run (`unexpected EOF`, then `connection refused`
for the rest of the package — this is what `Test (storage domain + uow)` fails
as, and it hit three unrelated PRs identically), a GitHub release CDN 504 on
`install-dolt.sh`, a `proxy.golang.org` read error, and a
`Differential Regression` job that exhausted its 20m budget with every test
PASSING. Read a red check on these against that list before treating it as a
defect. `#6098` was the one exception — see below.

Two more classes joined the catalogue on 2026-09-03, both on the FORK's CI:

- **`PR Core (wrapper timing)` → `panic: test timed out after 10m0s` in
  `cmd/bd`.** `scripts/ci/pr-core.sh` runs `go test -race -short -skip
  '^TestEmbedded' ./...` with no `-timeout`, so `cmd/bd` gets Go's 10m default.
  Passing runs take 414–441s; the alarm fires at 601s; the test named under
  "running tests:" is simply whichever was in flight. It hit #40, #42 and #43
  on one day and every rerun passed. Zero `--- FAIL` lines is the tell.
  Measured 2026-09-03 by reproducing the wrapper's exact environment
  (`beads_test_env_enter`, so `BEADS_TEST_SKIP=dolt`, plus a prebuilt
  `BEADS_TEST_BD_BINARY` and `-tags=gms_pure_go`) against `./cmd/bd` with
  `-json`: **447s, 1876 top-level tests run and 495 skipped**. The spend is not
  a hot spot and not a hang — 1725 of those tests (92%) cost 8.2s in total,
  while 39 tests costing 5–20s each account for 378s (85%), and the slowest
  single test is only 20.2s (4.5%). Two of the top consumers,
  `TestWhereCommand_ReadsPrefixFromEmbeddedStore` (12.5s) and
  `TestAutoMigrateStillRunsWithoutFreeze` (6.6s), are exactly the names CI
  printed under "running tests:", confirming those were in flight, not stuck.
  Those 39 are CLI subprocess tests: each does `git init` + `bd init` (an
  embedded Dolt bootstrap) plus several more `bd` invocations, at roughly
  2–5s per invocation, and none of them call `t.Parallel()` — the summed test
  time (444.6s) equals the wall clock (447.4s), so `-parallel 4` buys nothing
  here. The in-test `go build` cost is already gone: every builder funnels
  through `findPrebuiltBDBinary()` behind a `sync.Once`, and the job exports
  the prebuilt artifact. So there is no small, safe win available: `-short`
  costs 7 minutes because the package is ~39 serial embedded-Dolt CLI
  round-trips, and `testing.Short()` cannot be used to trim them —
  `scripts/check-testing-short.sh` (a required `make ci-pr-policy` gate)
  restricts it to an allowlist of 9 runtime/stress/large-fixture tests and
  directs integration/e2e/API-boundary tests to build tags, environment
  checks, or named wrappers instead. Fork PR: `scripts/ci/pr-core.sh` now
  passes `-timeout` (`TEST_TIMEOUT`, default `25m`), the same per-package
  deadline `scripts/test.sh` and `main.yml`'s test matrix already use
  (upstream `fa53c7e2a`, wy-5b5fbl). That removes the false failure; making
  the package actually faster remains open and is a real refactor.
- **`internal/metrics` → `TestStartDetachedReapsExitedChild`: `child pid
  became a zombie (stat="Zl")`.** Not environmental — a bug in upstream's test
  (#5933): it `Fatalf`s on the first `Z` instead of waiting for its own 3s
  deadline, and a just-exited child is legitimately `Z` until the reaper
  goroutine's `wait4` returns. Fixed by fork #44, queued for upstream.

| PR | What |
| --- | --- |
| [#6096](https://github.com/gastownhall/beads/pull/6096) | `update-nix-vendorhash.sh` writes a stray `default.nix''` on BSD sed — `SED_INPLACE="sed -i ''"` cannot carry an empty argument, so the quotes survive word-splitting as a literal backup suffix. The stray carries the placeholder `sha256-AAAA…` hash, so `git add -A` can commit an unvalidatable `vendorHash`. |
| [#6097](https://github.com/gastownhall/beads/pull/6097) | `TestProtocol_FieldsRoundTrip` fails wherever `TZ` differs from the system zone. `workspace.env()` is a whitelist and omits `TZ`, so the `bd` child falls back to `/etc/localtime` while the test process uses its own. Upstream CI misses it because its runners have `TZ` unset AND a UTC system zone. |
| [#6098](https://github.com/gastownhall/beads/pull/6098) | **Rewritten 2026-09-02.** `bd list --wisp-type X` cannot match a row for any input, and `bd list` exposes no flag that changes that. Now registers `--include-ephemeral` on `bd list` and refuses `--wisp-type` when no plane is admitted, hint included. `internal/workapi/list.go` and the golden corpus are untouched. |

### Why #6098's first thesis was abandoned

Worth not re-deriving. The original PR made `WispType` admit the ephemeral
plane in `internal/workapi/list.go`. It was never green, on any run, and the
cause was not flake: upstream's
`RunReaderListWispTypeNarrowsTheAdmittedPlaneRatherThanAdmittingIt`
(`backend/conformance/reader_contract.go`, from #5476, present at the PR's own
base) pins the opposite, and names the PR's exact behaviour as the thing it
exists to prevent — "a second, undocumented way to reach the ephemeral plane".
The failure reproduced identically on `macos-latest` and Embedded Dolt.

The observation underneath was still true — the write path routes on storage
class, so a durable row structurally cannot carry a non-empty `wisp_type` — but
upstream had already reached it and answered it at the API layer. What upstream
had NOT done was expose the answer: `issueops.ListRequest`'s own doc names
`IncludeEphemeral` as the combination that returns rows, and `bd list`
registers no flag for it. The defect was a missing CLI flag, not a wrong plane
rule.

**Rule of thumb this cost:** when a conformance case in `backend/conformance/`
contradicts a fix, read its comment before assuming flake. Those cases carry
their rationale inline, and upstream writes them when it has already refused
the obvious reading.

The two candidates that used to be listed here are both DONE on the fork and
in flight upstream (2026-09-03):

- **`--include-ephemeral` on `bd list` and `bd count`** — the `list` half landed
  upstream as #6098; the `count` half is #6240. When #6240 lands, the whole
  `--include-ephemeral` carry in the wisps section above goes away.
- **`bd count --type <infra type>` answers 0** — fixed by #37, then #38 fixed
  two defects review found in #37 (the count callers loaded config only under
  `IncludeInfra`, so a zero `ListConfig` fell back to the default infra set;
  and `Ephemeral` was not narrowed like `list` does, so `--include-infra` made
  the count go DOWN). `TestCountAndListPlaneAgreement`'s case is now `infra
  type agrees`. Goes upstream after #6240, rebuilt from both squashes.

## Fork-local, no upstream path yet

Not refused — simply never proposed. These are the real upstreaming backlog.

| Area | Where |
| --- | --- |
| `GC_AGENT` actor resolution for `--claim` idempotency | `cmd/bd/` |

**vp-on8s (heartbeat/lease no-op auto-commit skip) was DROPPED on 2026-09-03**,
not upstreamed. Upstream solved the same incident at the schema level and
better: migration `0055_move_leases_to_table` (bd-lrgn1) moved claim leases into
a `dolt_ignore`d `leases` table and DROPPED `lease_expires_at` and
`heartbeat_at` from both `issues` and `wisps`. Two of the guard's four watched
columns no longer exist; `wisps` is in `doltIgnorePatterns` so that arm was
unreachable; and `DiscardNoopIssueUpdates` closes the value-identical-update
case before any SQL runs. The guard could not fire from any `bd` path, and its
own test asserted `noop == false` in all three subtests — it passed against a
stub returning false, so nothing distinguished the guard working from the guard
being deleted. Removing it took 340 lines off the resync surface, including
`internal/storage/issueops/commit_pending.go`, a "Known resync conflict zones"
entry.

**`BD_NO_AUTO_MIGRATE` was DROPPED on 2026-09-03. It never worked.** The guard
lived in `autoMigrateOnVersionBump`, which is the REDUNDANT migration path:
every store open migrates on its own (`schema.MigrateUp` in embedded,
`MigrateUpWithLock` in server and proxied) and none of them read the variable.
Measured with the guard set: `bd list` migrated the schema 60 -> 66 regardless.
Its test asserted only that a global the guard never touched was still true,
and passed on clean upstream with no guard present. The fleet's `city.toml`
set it for every agent and `safe-migrate` unset it for itself — a complete
designated-migrator design resting on a no-op. The replacement is upstream's
own mechanism: a `MIGRATION-FREEZE` sentinel in `.beads/` (fork #39) that the
store-open gate now honours (fork #43), with `bd migrate --force` as the
designated migrator. Remove the `BD_NO_AUTO_MIGRATE = "1"` line from
`voxist-city/city.toml` and the `environ.pop` from `safe-migrate` alongside.

SEC-003 (`/Users/Shared` as a safe `BEADS_DIR` boundary) was listed here until
2026-09-02 and is **gone**: upstream carries the carve-out itself in
`internal/beads/context.go`, and `git diff origin/main...main` on that file is
empty. It was fixed upstream independently, not by us. Re-check a row here
against the actual diff before working it.

Ops-only, never upstreamable: `DEPLOY_BD` install guard, nix `vendorHash`
recomputation, `prepared-dml-grandfather.txt`.

**All fork CI runs on GitHub-hosted runners, never Blacksmith (Windows and
macOS since 2026-10-27, Linux since 2026-10-28).** The Voxist org has no
Blacksmith runners at all. A job on any `blacksmith-*` label gets no runner,
sits queued until GitHub cancels it at 24 h, and turns its gate red.

- **Windows/macOS.** Upstream #7355 (84390b03a) moved every Windows and macOS
  job to `blacksmith-*-windows-2025` / `blacksmith-6vcpu-macos-26` for every
  event (Blacksmith serves fork PRs in the gastownhall org). On
  Voxist/beads#71 eight such jobs never ran. The fork swaps the labels for
  `windows-latest` and `macos-latest` (what these jobs used through
  Voxist/beads#69) in the eleven `runs-on` and matrix `runner` sites of
  `main.yml` and `pr.yml`.
- **Linux.** Upstream's "same-repo" expressions pick
  `blacksmith-*-ubuntu-2404` for push, schedule, dispatch, merge-group and
  same-repo PR events. A PR from the personal fork is not same-repo, so
  #71/#73 ran on `ubuntu-latest`. But every push to `main` and every nightly
  hung on Bazel's `execution mode` job (from 2026-10-06 until this patch). An
  earlier version of this note wrongly said Voxist had Blacksmith Linux
  runners. The fork swaps every `blacksmith-*-ubuntu-2404` for
  `ubuntu-latest` in `bazel.yml`, `pr.yml`, `pr-risk.yml` and
  `docs-mintlify.yml` (26 sites). The expressions keep their shape, so
  several read `X && 'ubuntu-latest' || 'ubuntu-latest'`; each line then
  differs from upstream only in the label, which keeps resync conflicts
  mechanical.
- **Tests.** The constants in `scripts/ci_blacksmith_runner_test.go`,
  `ci_workflow_test.go` and `ci_f7c_advisory_test.go` take the same swap.
  Four tests that required a Blacksmith runner are fork-adjusted:
  `TestBazelCacheModeReachesTheRC`, `TestBlacksmithBazelRunnerSizes` (16
  pytest workers follow mode, not label) and the two `ci_merge_queue_test.go`
  merge-group checks (the fork has no merge queue). The Blacksmith secret-read
  guards now find no Blacksmith jobs, which matches the fork having none.

A new upstream job on a Blacksmith label needs the same swap.
`scripts/fork_runner_policy_test.go` (`TestForkWorkflowsUseNoBlacksmithRunner`)
fails on any `runs-on` or matrix `runner` line that can name a `blacksmith-*`
label, so a resync that brings one in goes red in CI instead of hanging. The
manual equivalent is
`grep -nE "^[[:space:]]*(-[[:space:]]+)?(runs-on|runner):.*blacksmith-" .github/workflows/*.yml`,
which must print nothing. Use the POSIX class, not `\s`: on macOS the
`git grep -nE "^\s*..."` form this note used to give matches nothing at
all, and at the 2026-11-04 resync it missed main.yml's new
`windows-make-shell-toolchains` job. Comments and job names keep
upstream's Blacksmith wording; an unanchored grep for `blacksmith-` always
matches those.

Since upstream #8023 (2026-10-31) the rbe job's `runs-on` picks Blacksmith
only when `github.repository_owner_id` is gastownhall's (255961667), so
upstream's expression already resolves to `ubuntu-latest` here. The fork
still swaps the label inside it, because the policy test reads the line,
not its value. Upstream's `TestBazelRBERunnerOutsideGastownhall` is
fork-adjusted to expect `ubuntu-latest` for gastownhall's events too. It is
kept for line shape only: `TestForkWorkflowsUseNoBlacksmithRunner` is the
real guard against a Blacksmith label.

**The cgo Bazel tiers fall back to `ubuntu-24.04`, not `ubuntu-latest`
(fork, 2026-11-17, temporary).** On the `ubuntu-26.04` image `ubuntu-latest`
moved to, the hermetic LLVM's `ld.lld` cannot load `libxml2.so.2`, so every
cgo package (`gozstd`, `go-sqlite3`) fails to compile. `bazel-embedded`,
`bazel-proxied` and `bazel-server-storage` run their local-mode fallback on
the GitHub-hosted runner here, so their `runs-on` fallback is pinned to
`ubuntu-24.04`, like the lanes that already read the remote repo contents
cache. `bazelCgoLanesPinned2404` in `scripts/ci_blacksmith_runner_test.go`
lists them. Installing `libxml2` on 26.04 is the alternative. Remove the pin
and that set together once the image or the toolchain no longer needs it.

**Auto-start decisions are workspace-scoped (fork #56/#57).** Production code
calls `doltserver.IsAutoStartDisabledFor(beadsDir)`, never upstream's global
`IsAutoStartDisabled()`, which misses a workspace's own
`dolt.auto-start: false`. The 2026-10-27 resync brought four new global calls
in through a conflict-free merge: `doltserver/endpoint.go` (`endpointFor`),
`storage/dolt/store.go` (the port-0 refusal and its remedy text) and
`cmd/bd/dolt.go` (`externallyManagedFreshStartRefusal`). All four now pass the
workspace. `scripts/fork_autostart_scope_policy_test.go` (in
`//scripts:go_sources_test`) fails on any production call to the global
check, so the next resync cannot reintroduce one silently.

**The fork's own CI runs the Linux Dolt tiers locally (since 2026-10-27).**
Upstream #7821 (068cdd628) puts a fork repository's own CI in Bazel mode local,
never rbe-cache: rbe-cache's daily request budget closed it on 2026-10-19,
largely on fork CI runs. Upstream's mode local also sets `enabled=false`,
which skips the embedded, integration, proxied, server-storage and cmd-dolt
tiers, and CI Gate then fails every PR here with `BAZEL_REMOTE has unexpected
result: not-run-remotely`. Voxist/beads#71 failed that way too, as well as on
the cancelled Windows/macOS jobs. The fork patch keeps mode local, so nothing
touches rbe, rbe-cache or the mint, but sets `enabled=true` when
`FORK_REPO` is true (`bazel.yml`'s decide step). `bazel-gate.sh` accepts
`local/true` and excuses no Dolt tier in it, so every tier must run and pass;
each lane's `check_testcases.py` step fails a lane whose shards ran no tests.
dolt-int, dolt-race and the rbe prewarm stay remote-only and do not run.
The integration lane is a cold tagged race build without the cache, so fork
CI is slower. Pinning tests updated: `TestBazelRBEJobDecidesOnce`,
`TestBazelGateSimulation`, `TestBazelCacheModeReachesTheRC`, and new rows in
`TestBazelGateDoltTiersCrossCheck`. Do not "fix" this by routing fork CI back
to rbe-cache.

**The embedded tier is a four-leg matrix (since 2026-10-28).** On one
GitHub-hosted 4-vCPU runner it took 133 min against a 12.6 min critical path:
CPU-bound, 488 CPU-min of test actions across ten targets (from the
lane's CI analytics). That made it the whole PR run's critical path (about
2 h 14 min). `bazel-embedded` now has four legs, `fail-fast: false`, split by
target and balanced on those numbers:

- `cmd-a`: `//cmd/bd:bd_embedded_test`
- `cmd-b`: `//cmd/bd:bd_embedded_part2_test`
- `storage`: `//internal/storage/embeddeddolt/...`
- `rest`: `//...` minus the other three, so a new upstream target still runs

Each leg runs `bazel test --config=embedded ... -- $TARGETS` and checks its
own shard-coverage suites. `TestForkEmbeddedMatrixCoversEveryTarget` pins the
partition, and the coverage pin checks that the legs' suites together equal
upstream's list. The job's `result` output is the last leg's; CI Gate still
fails on any failed leg through `BAZEL`, the whole call's result.

A main-seeded Bazel disk cache (restore on PRs) was measured and set aside.
The embedded tier's build alone fills a 5.5 GB disk cache (5.4 GB CAS, 10 MB
action cache). The repo's Actions cache is 10 GB, with 4.5 GB already used.
An action-cache-only cache does not help: a hit whose outputs are missing
from the CAS is a miss. It becomes viable only if an org admin raises the
repository's Actions cache limit.

The legs check shard coverage per leg, and `cmd-a`/`cmd-b` each run half of
one 100-shard block (`50@0/100`, `50@50/100`). So the upstream-owned
`tools/bazel/check_shard_coverage.py` gains `--no-tiling` (default off), which
those two legs pass. It skips only the static tiling check; the exceeds-total
bound check and every per-shard check still run. That the legs together tile the block is pinned by
`TestBazelRetiredLanesCheckListedTestsRan`, which compares the legs' suites
(with `--no-tiling` removed) to upstream's list. Pins adapted for the split:
`bazelForkEmbeddedTestRun` (the leg's command, used by
`TestBazelEmbeddedJobRunsEmbeddedTier` and `TestBazelRetiredLanesArePinned`;
`bazelEmbeddedTestRun` stays upstream's for the proxied and server-storage
derivations), the anchors of two `TestNogoPolicyRejectsMutations` mutations,
the per-leg analytics upload name, and a name exemption in
`TestBazelArtifactNamesUniqueInCallerRuns` for `bazel-embedded-served-testxml`,
which only the `rest` leg uploads.

Running the tiers locally needed two more fork changes. First, the tier
timeouts are sized for a GitHub-hosted runner (job/step): embedded 120/110 min
per matrix leg (legs measured 36 to 44 min; the single-runner tier took 102 and
127.5 min), cmd-dolt 150/140,
proxied 135/110 (its capped steps sum to 129: namespaces 1, socat 13, test
110, analytics 3 + 2), server-storage 120/110. Upstream's
25-minute steps assume rbe's parallelism, and the first local run of
server-storage hit that wall without a single test failure.
`TestBazelDoltServerTiers` now allows up to 135. Second, the proxied lane
installs `socat`, which the rbe workers carry and the proxied target
requires (`BEADS_TEST_REQUIRE_SOCAT=1`). The install uses release.yml's
bounded, retried apt shape and is registered in `aptStepBudgets`.
The topology matrix's proxied `config show` row is back to upstream's
WRONG_ANSWER pin since the routed store was retired on 2026-10-28.

The proxied lane also needs two runner adjustments in mode local. First,
`sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0`: Ubuntu
24.04's AppArmor blocks the unprivileged `unshare --user --net` that
`tools/bazel/go_test_offline.sh` uses, which failed every
`bd_managed_local_test` shard in 0.2 s. The wrapper still proves the
namespace has no outbound network. Second, `--local_test_jobs=2`
(`BAZEL_LOCAL_TEST_JOBS`, empty in mode remote). Four race-instrumented
shards at `-test.parallel=4` on one 4-vCPU runner starved `bd serve`'s
claim retries into `503 busy`.
`TestProxiedServerServeClaimNext/concurrent_claimants_never_win_the_same_row`
lost 2 of 6 rows to 503s. No row was ever won twice. The test passes 3/3
locally in about 1.7 s.
`TestBazelRetiredLanesArePinned` and `TestBazelDoltServerTiers` carry the
fork's extra line and steps. The server-storage lane gets the same
`--local_test_jobs=2`: with four shards at once, a `dolt_server_full_test`
shard went from about 450 s to its 900 s `-test.timeout`. Known flake in
mode local: upstream's `TestStart_PortFilePortMovesOutsideSharedMode`
releases a `freeLoopbackPort` port and reuses it, so another concurrent test
can take it first (it passes 10/10 alone). Re-run that job rather than
patching it.

Because the fork sets `enabled=true` in mode local, the rbe job's worker-env
preflight (the sparse checkout and `tools/rbe/worker-env-sync main`) would
also run, and a gascity re-pin of `worker-env.txt` would turn every fork PR
red, for a pin that mode local never uses. Both steps also require
`mode != 'local'`.

The same override reaches upstream's runtime skip census
(`tools/bazel/skip_census.txt`, arrived with the 2026-12-02 resync). The
census is calibrated on rbe-west, and upstream makes it report-only wherever
a lane executes on the runner, testing `enabled != 'true'` as the sign of
that. In the fork's local/true that sign is wrong, so the census gated the
fork's runner lanes. The first fork run failed three lanes with no test
failure, for two different reasons:

- `TestCAFileHygieneRefusesGroupWritableFile` (upstream's test) skips on
  rbe-west and is listed, but runs and passes on a GitHub-hosted runner: a
  runner difference, the case upstream's report-only rule exists for.
- `TestRequireDeclaredTestServerChild` and
  `TestNoLiteralWriterWritesAMachineLocalKey` are fork-only tests that skip
  under every Bazel run, rbe-west included, so upstream's census cannot list
  them. The first is the child half of a re-exec test and only runs as a
  subprocess. The second needs the real source tree (its skip says so); under
  Bazel it never runs, and it runs in no fork CI lane: `main.yml`'s macOS
  `go test ./...` would run it, but that job only runs on
  `gastownhall/beads`. A pre-existing gap, tracked as vp-tzyhw.

The five lanes the fork runs (embedded, dolt-server, proxied, server-storage,
cmd-dolt) set `SKIP_CENSUS_REPORT_ONLY` to
`(enabled != 'true' || mode == 'local')`, so the census reports there and
gates only on rbe-west, as upstream intends. Since dolt-race and dolt-int run
only in mode remote, the census gates no lane the fork's own CI runs; each
lane's `check_testcases.py` still fails a shard that ran no tests.
`TestSkipCensusRunsInEveryDoltTierLane` knows the local/true state
(`bazelRBEModeStates`) and pins the switch in all five;
`TestBazelDoltRaceIsGated` compares dolt-race's census step (rbe-west only,
so it gates) with bazel-proxied's minus the switch. A census line for a
runner difference does not belong in `skip_census.txt`, which describes
rbe-west. A fork-only test that skips under every Bazel run may get a
fork line there (class `other`), kept sorted, if the census is ever made to
gate in mode local.

## The wisps plane rule — resolved into an additive flag

`va-k0e` / `vg-3kn` / `vg-8db`. Closed 2026-08-31. Kept here because the shape of
the answer is worth not re-deriving, and because the reasoning that made it look
unavoidable was wrong in an instructive way.

**The problem.** The write path routes on STORAGE CLASS, not type —
`internal/storage/dolt/issues.go`:

```go
useWispsTable := issue.Ephemeral || issue.NoHistory || issue.WispType != "" || s.IsInfraTypeCtx(ctx, issue.IssueType)
```

so a `no_history` task lives in the wisps TABLE while remaining ordinary durable
work. Upstream's read rule admits that table only for `IncludeEphemeral`,
`IncludeInfra`, or an infra type, so `bd count --type task` never saw it.

**What the fork used to do.** Change the default: any explicit type admits the
plane. That fought upstream's tested contract (`the default must stay
byte-identical`), so it meant editing `internal/workapi/{list,count}.go`, three
golden cases, and **both** `cmd/bd/count_*_test.go` twins on every resync — and
the twins silently drifted, because only the embedded one was updated when the
delta landed. It was also not upstreamable: carried against clean upstream it
fails upstream's own `TestEmbeddedCountIncludeInfra`.

**What it does now.** `bd count` gained an `--include-ephemeral` flag, mirroring
the one the fork already had on `bd list`. Upstream's default is untouched.

- `issueops.CountRequest.IncludeEphemeral` — the plane knob alone: exactly the
  first of `IncludeInfra`'s four bundled changes, with none of the other three.
- `internal/workapi/count.go` — one line: `} else if !in.IncludeEphemeral {`.
- `internal/workapi/list.go`, the golden corpus and BOTH count twins are
  byte-identical with upstream again.

`--include-infra` was not a usable substitute: upstream's own doc calls it "FOUR
changes at once and not one", and its template exclusion silently drops template
rows of the named type — one silent undercount traded for another.

**Why the old rationale did not survive contact.** Worth remembering, because
each of these read as solid at the time:

- The motivating consumer was gone. `va-k0e` existed so wisp-leak reconciliation
  could find in-flight wisps via `bd list --type=molecule`; that consumer now
  passes an explicit tier and unions two queries.
- No programmatic caller depended on it. The orchestrator's only `bd list` call
  site already passes `--include-infra`, and it never shells out to `bd count`.
- The "test behind it" was circular — this document argued the contract was
  settled because a test pinned it, where that test was the fork's own edit of
  upstream's test.
- The fleet's own default tier is `ephemeral = 0`. The real need was always the
  `no_history` rows, not the ephemeral ones.

**Behaviour change.** `bd list --type X` and `bd count --type X` are
durable-only again; add `--include-ephemeral` to reach the wisps tier.

`bd count --type <INFRA TYPE>` — `agent`, `role`, `message`, or whatever the
workspace configures — now answers **0**, because infra beads are always written
to the wisps table and count no longer reads it for a named type. `bd list
--type agent` still returns rows, so the two disagree. That asymmetry is
UPSTREAM'S (its count arm is a bare `else { SkipWisps = true }`); the fork's old
wide default merely masked it. `--include-ephemeral` or `--include-infra`
recovers the count. Pinned by `TestCountAndListPlaneAgreement`'s
`infra type diverges` case, and worth fixing UPSTREAM rather than here.

Among non-infra types the concrete loser is `bd list --type session` (city `session` beads are written
`no_history`, and `session` is a custom type, not an infra type);
`workflow`/`step`/`convergence` are in the same position. No doc, skill, runbook
or agent instruction in either repo promised otherwise — swept before the
change. `docs/CLI_REFERENCE.md` deliberately does NOT document the new flag yet:
the docs describe the pinned release (`docs/cli-docs.pin`), so it appears at the
next release bump.

**Remaining carry.** Not zero, and the earlier claim that it was is wrong. The
divergence CHANGED CHARACTER rather than disappearing, which is the real win:

| File | What |
| --- | --- |
| `internal/workapi/count.go` | the one-line `!in.IncludeEphemeral` guard |
| `issueops/counter.go` | the `CountRequest.IncludeEphemeral` field + doc |
| `cmd/bd/count.go` | flag registration, read, examples line |
| `internal/httpapi/reads.go` | reads `include_ephemeral` in `countFilters` |
| `internal/httpapi/spec/openapi.v0.yaml` | the parameter on `countIssues` |
| `internal/httpapi/apigen/types.gen.go` | GENERATED from that spec — `make api-gen` |
| `internal/httpapi/count_test.go` | parameter map, forwarding case, the filter counts |
| `cmd/bd/count_filter_test.go` | the flag tripwire's map and `want` |
| `internal/workapi/count_skipwisps_test.go` | fork-owned; no upstream conflict |
| `cmd/bd/count_include_ephemeral_embedded_test.go` | fork-owned; no upstream conflict |

`cmd/bd/list.go` and `cmd/bd/list_input.go` were in this table until
2026-09-03 and are gone: upstream registers the `bd list` flag itself now, via
#6098. Both files are byte-identical with upstream.

The last two rows are ours and cost nothing at resync. The rest are
upstream-owned — but every one is an ADDITIVE registration of a new flag, which
is the difference that matters. The old delta CONTRADICTED values upstream
asserts (`--type task` 3 -> 6 in two count twins); that can never be upstreamed
and must be re-applied, by hand, forever, and it silently drifted once. These
go away entirely the day the flag is upstreamed.

Two of them are still in-place edits of upstream TEST files
(`internal/httpapi/count_test.go`, `cmd/bd/count_filter_test.go`) — the same
pattern this change set out to remove, so it is worth being clear-eyed about:
both are tripwires that FAIL LOUDLY when the flag is present and unregistered,
rather than assertions that silently disagree. `count_test.go` also carries
hand-maintained prose ("the role publishes N filters") that a resync will not
update for you, and no test reads it — it went stale unnoticed once already.
It is **25** as of 2026-09-03, after upstream's `metadata_field` (#6024) landed
beside the fork's `include_ephemeral`. Re-derive it rather than trusting it:

```
sed -n '/^var countFieldForParameter = map\[string\]string{/,/^}/p' \
  internal/httpapi/count_test.go | grep -c '":'
```

**`openapi.v0.yaml` is the trap.** Miss that hunk on a resync and `make
api-check` fails with a regeneration diff that reads like the fork's generated
file is stale, not like a dropped delta. Re-apply the spec hunk, then
`make api-gen`.

## Known resync conflict zones

Recurring conflicts, roughly in descending pain:

1. `internal/workapi/count.go`, `issueops/counter.go`, `cmd/bd/count.go`,
   `internal/httpapi/reads.go`, `internal/httpapi/spec/openapi.v0.yaml` (then
   `make api-gen`), `internal/httpapi/count_test.go`,
   `cmd/bd/count_filter_test.go` — the `--include-ephemeral` carry above.
   Additive, so it conflicts far less than the delta it replaced, but it is NOT
   zero: see the table in that section for what each file holds. The two `bd
   list` files left this zone on 2026-09-03 when #6098 landed.

   The 2026-09-03 resync hit this zone against upstream's `#6024`
   (`--metadata-field` on `bd count`), which touches the same command,
   the same request struct, the same spec operation and the same two test
   files. Nothing was mutually exclusive — every conflict was two additive
   registrations landing on one line — but BOTH sides must survive each one.
   `cmd/bd/count_filter_test.go` is the sharp edge: its `want` struct is
   compared with `reflect.DeepEqual`, so dropping either field fails with a
   whole-struct dump rather than a named field.
2. `internal/storage/uow/*`, `internal/storage/dolt/store.go`,
   `internal/storage/issueops/commit_pending.go` — our originals vs the
   upstream re-lands. **Auto-merges cleanly and wrongly**; review by hand.
3. `go.mod` / `go.sum` / `default.nix` — the fork adds `lumberjack` and
   `x/time` as direct deps, so `vendorHash` must be recomputed after every
   resync. `scripts/update-nix-vendorhash.sh` left this zone on 2026-09-03:
   #6096 landed the fork's own BSD-sed fix upstream, so the file is
   byte-identical again and only the hash line in `default.nix` conflicts.
4. `cmd/bd/main.go`, `Makefile`.
5. **Migration gates** — `internal/storage/schema/schema.go` (`MigrateUp`),
   `internal/storage/embeddeddolt/store.go`, and the override block in
   `cmd/bd/main.go`. Since 2026-10-14 upstream has its own migration-consent
   gate in the same spot as the fork's MIGRATION-FREEZE gate. Keep the order
   freeze, then consent, then body: a frozen workspace must report the freeze,
   not a "run bd migrate" hint. Upstream's `migrateUpConsented` (the
   fresh-bootstrap heal path) skips consent but must still check the freeze.
   In `main.go` the fork's copy of the `--force`/consent block sits *before*
   the freeze lookup, so drop upstream's later copy and carry over any new
   `schema.Set*` line it adds.
6. **CI shard manifests** — `.github/scripts/{embedded-cmd,embedded-storage,
   proxied-cmd,server-storage}-test-shards.txt`. Upstream re-shards them wholesale, so never
   hand-merge them. Take upstream's file, then re-place the fork-only tests
   with `scripts/ci/gen_*_shard_manifest.py <N> --weights=duration --write`
   (N is in the file header). There were 7 fork-only tests at the 2026-10-14
   resync, and 5 at the 2026-11-04 resync.

   `server-storage-test-shards.txt` carries four fork-only pins (9edf62cbc):
   `TestCreateBatchFastPathsMatchPerRow_Dolt` to shard 14, `TestDeleterContract`
   to 8, `TestDoltNew_WispRowLockSelfHeal_RealDolt` to 16 and
   `TestDoltNew_SmartRemoteMigrateGate_BelowLatestDegrades_RealDolt` to 7.
   Shard 13 hit the 15m timeout after upstream #7931 lengthened the first one.
   On a resync keep these pins unless upstream re-shards; if it does, re-derive
   them with the shard script.
7. `engdocs/SERVE_RUNBOOK.md` — the fork re-reviewed this upstream doc
   (7778764e4) for doc freshness, so it conflicts when upstream re-reviews it.
   Take upstream's version, then re-apply any fork-specific correction that is
   still valid. At the 2026-12-02 resync, upstream's own re-review
   (gastownhall/beads#8326) was taken and the fork's corrections that still
   match the code were kept on top, about 40 lines: the keepalive probe count
   (Go's listener default since 1.23 sets idle 15s, interval 15s and count 9,
   so "leaves the probe count at the system's" is wrong), the stream's
   heartbeat and proxy idle-timeout note, journal auto-prune, large-apply
   serialization, `Cache-Control: no-store`, and the exact startup refusal
   strings. The result is a deliberate mix, not upstream's text.
8. `scripts/bazel_autofix_push_test.go` — `TestAutofixWorkflowDownloadStep` is
   relaxed fork-only (f227a4821). The GitHub `macos-latest` image 20261102
   (macOS 26.7.2) has an unzip that refuses to create the symlink entry;
   upstream runs macOS on Blacksmith (26.3), where the strict branch still
   runs. Linux (`ubuntu-latest`, where the workflow actually runs) still takes
   the strict branch. Keep the relaxation until the fork's macOS runner image
   unzips symlinks again.

The 2026-12-02 resync (upstream c9d5848a9, topped up to b9fabb298 on
2026-12-09; the top-up merged cleanly) reconciled the three cherry-picks
that had landed upstream: #8222 (3a068dbef, fork ee3fc4e5d), #8221
(bc07541c6, fork 318da2de0) and #8349 (9d4ebf42f, fork e153be1cf via
Voxist/beads#80, the `klauspost/compress` v1.20.2 bump). Every hunk they
touched takes upstream's later text, with one exception: the 7 fork rows in
`engdocs/design/otel/otel-data-model.md`'s metric naming table
(`bd.db.serialization_errors`, `bd.write_retries_total`,
`bd.db.conn_acquire_ms` and the four `bd.db.pool_*`). Upstream emits those
metrics but its table does not list them, so the rows stay. `default.nix`'s
`vendorHash` differs from upstream's because the fork's `go.mod` has more
direct dependencies; on a resync keep the hash computed for the merged
`go.mod`, not either side's. At this resync the merged module set equals fork
main's (upstream's only `go.mod` change was `toolchain go1.27.4`), so the hash
did not change.

Also carried, and NOT merged upstream yet: #8232 (61364d9e2 -> f56cb9456,
`cherry-pick -x`, test-only), which fixes the second-boundary race in
`TestEmbeddedCompactAbortsDivergentReplay`'s `setupStraddledCutoff` fixture in
`cmd/bd/compact_embedded_test.go`. When #8232 lands upstream, take upstream's
version of that file and drop ours.

Also carried, and NOT merged upstream yet: #8317 (5193ddb62 -> 94c10b6b8,
`cherry-pick -x`, test-only, carried for the 1.96.2 release PR
Voxist/beads#85), which lets
`TestEmbeddedBackupConcurrent` in `cmd/bd/backup_embedded_test.go` accept the
backup lock's `errBackupBusy` refusal ("another backup is running for this
workspace", issue #7271) beside the store's single-writer error. It failed 2
of 3 runs of the fork's embedded cmd-b lane on Voxist/beads#85. When #8317 lands
upstream, take upstream's version of that file and drop ours.

The 2026-12-17 resync (upstream 4c21ddec8, 44 commits since b9fabb298)
had 11 conflicted files. The five `.githooks/*` take upstream's new body
(chaining to `<hook>.old` when bd is missing or times out) with the fork's
`v1.96.2` marker; the fork changed nothing else in them. `go.mod` takes
upstream's `golang.org/x` bumps (`net` v0.64.0 with the Go 1.27.5 toolchain,
gastownhall/beads#8773) and keeps the fork's direct `golang.org/x/time` and
lumberjack requirements. `internal/storage/dbproxy/proxy/server.go` keeps both
sides: the fork's rate-limited disconnect logging (census F3) and upstream's
idle-activity clock. The nine Go files the vp-6y90n commits touched (three of
them conflicted) take upstream's version (see "Superseded 2026-12-17" above). `default.nix`'s `vendorHash` was recomputed
for the merged `go.mod` with the local NAR method in chore 2 below, after it
reproduced both sides' committed hashes. The storage shard manifest takes
upstream's file regenerated with `--write` so the fork-only
`TestEmbeddedMigrationFreezeGate` keeps a shard. Upstream's migrations 0075 and
ignored-plane 0032 (both repair `is_blocked` after 0059,
gastownhall/beads#8169) come in, so deploying this needs a schema window
(main 74 -> 75, ignored 31 -> 32), not a binary swap.

Verify a resync's embedded zones with `BEADS_TEST_EMBEDDED_DOLT=1` and `-v`.
Without that variable every `TestEmbedded*` test SKIPs, and `go test` still
prints `ok`.

## Parked, deliberately not carried

Work that exists, is not on `main`, and should stay that way until something
changes. Recorded so it is neither rediscovered nor re-attempted by accident.

### `bd monitor-commit-rate` (vp-5u7i deliverable 2)

Branch `feat/monitor-commit-rate`; Voxist PR #33 closed 2026-08-31.

A watchdog that samples committed history for no-op-commit storms. Parked
because **every storm source it watches for is already closed**, and nothing
calls it:

- migration `0055` (bd-lrgn1) moved leases to a `dolt_ignore`d table and dropped
  the heartbeat/lease columns from `issues` and `wisps`, so a heartbeat leaves
  no pending working set at all — the schema-level resolution of the vp-on8s
  case that motivated it, and stronger than the fork's since-removed skip;
- upstream's `DiscardNoopIssueUpdates` gates value-identical updates inside `bd`;
- the fleet's own direct-SQL writes (`gascity/internal/beads/bdstore.go`) are
  CAS-guarded, so they only match rows they actually change;
- zero references to the command anywhere in gascity — the CHANGELOG entry
  advertises a city-pack order that does not exist.

Landing it would mean carrying fork-local code, plus a `cmd/bd/main.go`
registration line to re-apply every resync, to detect a condition three separate
fixes already prevent.

The branch is worth keeping rather than deleting: its detection logic was
**fixed** before parking. It identifies a no-op by NULL-safe comparison of the
actual content columns, discovered from `information_schema`, instead of the
frozen `content_hash` — which is written only by the upsert path and never
recomputed on update, so the original signal classified every real edit as a
no-op. Anyone resuming starts from a correct signal.

Known defects still in that branch, from the PR review: the command is
registered in `main()` rather than `init()` (so in-process tests cannot see it);
the query scans `dolt_diff_issues` over all history rather than using
commit-scoped `dolt_diff(from, to, 'issues')`, which is O(history) at per-minute
cadence; `--dry-run` returns exit 0 without analysing; and the alert text still
names the content-hash signal that was removed.

**Deliverable 1 of vp-5u7i (the no-op-commit gate) is NOT parked — it is
upstream's now**, via `DiscardNoopIssueUpdates` plus the early `Changed: false`
return in `issueops/update.go`. Do not re-land the fork version; `main` carries
no `nochange.go` and should not gain one.

## Recurring resync chores

None is a tree change you can prepare in advance; all are done per cycle.

1. **Push the docs-pin tag to the fork.** `docs/cli-docs.pin` names the release
   tag the docs pipeline builds `bd` from, and CI resolves it against the fork.
   Git branch pushes do NOT carry tags, so the tag is absent from
   `Voxist/beads` and the pin fetch fails, taking down `Check doc flags
   freshness` and `PR Policy (wrapper timing)`. Fix: `git push bfork
   refs/tags/<pin>`. Hit on the 2026-08-07 resync (v1.1.0) and again on
   2026-08-31 (v1.2.2).

   **Check before pushing, do not push blind.** `git ls-remote --tags bfork
   <pin>` against `git ls-remote --tags origin <pin>` answers it in one line.
   The pin is only re-pushed when the RELEASE TAG BUMPS, so a cycle that does
   not bump it has nothing to do here — 2026-09-03 was such a cycle: v1.2.2
   was already on `bfork` at `8ed120b1b`, matching upstream.
2. **Recompute `vendorHash`.** The fork's `go.sum` carries lumberjack, which
   upstream lacks, so upstream's hash never validates for us. Run
   `./scripts/update-nix-vendorhash.sh` (it falls back to a `nixos/nix` Docker
   image when nix is not installed).

   Verified working 2026-09-03 with no nix installed: the Docker fallback ran
   the real build, and #6096 having landed means no stray `default.nix''` is
   produced any more.

   **Check `default.nix`'s `version` line too.** When an upstream release
   bump lands, the version line can merge WITHOUT a conflict and take
   upstream's version (the 2026-10-14 and 2026-10-27 resyncs both did:
   1.3.0, then 1.3.2, on a 1.94.1 fork). `scripts/check-versions.sh` does not
   cover `default.nix`, so it passes anyway. After the merge,
   `grep -n '^  version' default.nix` must print the fork's version. If
   Docker is unavailable for the vendorHash fallback, CI's `Test Nix Flake`
   prints the right hash on failure ("got: sha256-..."); the go-modules hash
   depends only on module content, not on the version line.

   With neither nix nor Docker, the hash can be computed locally. With
   `proxyVendor = true` the go-modules output is the module download cache
   minus `sumdb`. Run `go mod download` with an empty `GOMODCACHE` in a
   directory holding only `go.mod` and `go.sum` (`GOFLAGS=-mod=mod
   GOTOOLCHAIN=local`; `GOPROXY=file://$(go env GOMODCACHE)/cache/download`
   avoids the network). Delete `cache/download/sumdb`, then take the SRI
   sha256 of the directory's NAR serialization. At the 2026-11-04 resync this
   reproduced both the fork's and upstream's committed hashes exactly before
   it was used for the merged tree.

3. **`make install` cannot succeed in this fork — use `install-force`.** The
   `check-up-to-date` target compares HEAD against `origin/main`, and here
   `origin` is UPSTREAM, so it always reports the fork as stale:

   ```
   ERROR: Local branch is not up to date with origin/main
     Local:  96a40b308   (our main)
     Remote: d530cddfa   (gastownhall/beads)
   ```

   `install-force` skips that check and is the correct target for this repo,
   not an override being abused. The inverted-remote convention showing up in
   the build system.

## `go test ./...` is not green on the dev machine

Recorded 2026-09-03 because it cost a full isolate-and-control pass, and the
same six packages will fail on the next resync for the same reasons. **None of
these is a resync defect. Do not treat a red full run as a merge problem
without controlling for them first**, and do not treat "the machine is busy" as
the diagnosis either — three of the five causes below are not load.

Method that settles it: run the package ALONE, and run the same command against
a tree built from the pre-merge commit (`git archive <sha> | tar -x -C /tmp/ctl`
touches no shared git state) in the same environment. If both trees fail
identically, the merge is exonerated.

| Package | What actually happens |
| --- | --- |
| `internal/storage/uow` | **The default 10m package timeout, not a hang.** It needs 592s ALONE, which is eight seconds of headroom against `go test`'s 600s default. Run it with `-timeout 25m` and it passes. |
| `cmd/bd`, `internal/storage/dolt` | Same 10m wall. Both are large Dolt-backed packages. |
| `cmd/bd` `TestIssueIDCompletion` | Genuinely fails, and fails identically pre-merge. Unrelated to any resync. |
| `internal/fdhygiene` `TestMarkInheritedCloexec_ChildDoesNotInherit` | Same: identical failure pre-merge, in 0.03s. |
| `cmd/bd/doctor` | Every failing assertion expects an ABSENT environment — "no server", "not a git repository", "no database" — and finds a present one. The dev machine runs several `dolt sql-server` processes (fleet plus other sessions' test cities) and the tests run inside a git repo with `beads.role` set. The failing SET varies run to run; the package fails on both trees. |
| `cmd/bd/doctor/fix` | In-package interference. `TestImportJSONLIntoStore` fails in a full package run and PASSES alone, on both trees. |

`internal/storage/dolt`'s seven concurrency tests report `failed to initialize
schema: context deadline exceeded` at their own 45s budget. That one IS
contention, against those same live servers.

## Deploying a new bd to the fleet

**BINARY FIRST, ALWAYS. Migrating a database before deploying breaks every
stale binary against it, with no graceful degradation.**

bd refuses outright when the database is ahead of the binary:

```
schema version mismatch: database is at v66, binary knows up to v62 (4 migrations ahead)
```

`bd ready`, `bd list` and `bd doctor` all fail. This is NOT the same question as
which migrations get applied — `migrationSource.pendingVersions` selects
`version > current` from the binary's own set, so a stale binary finds nothing
pending — and reasoning from that alone gives the wrong answer. Learned on
2026-08-31 by migrating `vct` before deploying and taking wise-stack down for
fifteen minutes. It was the quietest rig only because the rehearsal was
deliberately run there.

The order that works:

1. **Back up first.** One shared Dolt server, one data dir, N databases, and
   migrations do not roll back. Use `CALL DOLT_BACKUP('sync-url',
   'file:///…/<db>')` per database THROUGH THE SERVER — the fleet holds live
   connections, so a filesystem copy can catch a torn write. Then actually
   restore one (`dolt backup restore file://…/<db> <name>`) and check its
   schema version and a row count against live. An unrestored backup is a guess.
2. **Build out of band**: `make install-force INSTALL_DIR=/tmp/bd-new`. The
   canonical path is guarded by `check-deploy-bd`; do not aim there yet.
3. **Rehearse on the smallest, idlest database.** Capture a baseline first
   (schema version, row counts, `bd ready`/`bd list` counts) by direct SQL, not
   through `bd` — store-open runs `autoMigrateOnVersionBump`, so even a read
   command can start migrating.
4. **Deploy canonically.** `bd-deploy` is referenced by the Makefile guard but
   does not exist on the dev machine; the working path is
   `make install-force DEPLOY_BD=1 INSTALL_DIR=$HOME/.gc/bin`, which builds,
   codesigns, stages to a temp name and `rename(2)`s over the live path. Snapshot
   the outgoing binary first, following the convention already in `~/.gc/bin`:
   `bd.prev`, `bd.prev-<stamp>`, and `bd-<version>-<sha>`.
5. **Let the rest migrate on first touch**, and watch them converge. A database
   caught mid-flight reports an intermediate version (`vp` sat at 65 for a few
   seconds); that is normal, but confirm it settles.
   **`$HOME`, never a literal `~`.** make does not tilde-expand a variable
   assignment. `INSTALL_DIR=~/.gc/bin` creates a real directory `./~/.gc/bin`
   INSIDE the repo, installs there, prints "Installed bd to ~/.gc/bin/bd",
   exits 0 — and the fleet binary is untouched. Worse, `check-deploy-bd`
   compares realpaths, so the unexpanded literal never matches the canonical
   dir and the `DEPLOY_BD=1` guard is skipped. Found on the 2026-09-03 deploy;
   the target now refuses a leading `~` outright.

Anything else still running an old `bd` against the shared server will break the
moment its database migrates. Check other machines before deploying.

### The release after the 2026-11-04 resync: schema 0072 -> 0074

The 2026-11-04 resync (Voxist/beads#78) brings two main-schema migrations,
`0073_add_arrival_seq` and `0074_create_id_tombstones` (upstream 5011528b3,
93531223b, 7ac98ae6d, 9311c2463), and moves the ignored plane from 0028 to
0031 (`0029_add_wisps_arrival_seq`, `0030_create_wisp_id_tombstones`,
`0031_restore_preflip_events`). That release is NOT a binary swap. It
shipped as 1.96.0 (Voxist/beads#79, tag `v1.96.0`).

1.96.1 (tag `v1.96.1`) is 1.96.0 plus Voxist/beads#80, its only
shipped-code change: the `klauspost/compress` v1.18.7 -> v1.20.2 bump for
GO-2026-6865 (upstream #8349). It also carries the CI-only
Voxist/beads#82 (the cgo lanes' `ubuntu-24.04` pin, under "Fork-local, no
upstream path yet"). It has no schema change, so a host already on 1.96.0
takes it as a binary swap, and copying 1.96.0 back is a valid rollback. A
host on 1.95.0
still goes through everything below: the 0072 -> 0074 migration, the deploy
order, and the 1.96.0 rollbacks. Ship the newest 1.96.x to a host that has
not migrated yet.

1.96.2 (tag `v1.96.2`) is 1.96.1 plus Voxist/beads#81 and the
2026-12-09 upstream resync Voxist/beads#84 (merge `f796427fd`, upstream main
at `b9fabb298`: 166 upstream commits, including the upstream 1.3.4 release
forward-port, #8128). #81 makes a filtered counts search select the matching
ids first and hydrate them by id, so the label, dependency and comment
aggregates stop scanning whole tables. Such lookups were about a quarter of
the live Dolt server's query time (vp-ikt9j); #81 cuts a one-row session
lookup from about 129 ms to about 70 ms of Dolt CPU, and a match of more
than 100 rows pays one extra id-only statement before the old one. The
resync adds no migration: main stays at 0074 and the ignored plane at 0031. Upstream behavior
changes an agent can notice are listed in the 1.96.2 `info.go` entry
(`bd update --claim` refuses an issue with an open local blocker, which
gc's claim path also meets; on macOS the user config dir is `~/.config`, no
longer `~/Library/Application Support`; `bd init`, also with `--server`,
refuses to adopt an origin's Dolt history without `--yes` or `--no-adopt`;
a worktree `.beads/` holding a database but no `metadata.json` now uses the
main checkout's workspace). A host on 1.96.1 (or 1.96.0) takes 1.96.2 as a
binary swap, and copying its previous binary back is a valid rollback for
the binary; rows a worktree wrote through the main workspace after #8478
stay there. A host still on 1.95.0 goes straight to 1.96.2, through
everything below: the 0072 -> 0074 migration, the deploy order, and the
1.96.0 rollbacks.

Deploy it in the same order as the 1.95.0 window (gascity ga-s69mk.18):

1. **Check the gascity native store first.** gascity links the beads library
   pinned at upstream `43f41374a`, the base of 1.95.0 (schema 0072); the
   linked library carries none of the fork's carries. That library's server-mode
   open runs `schema.CheckForwardDrift`, which refuses a database ahead of
   its own latest migration, and gc unsets `BD_IGNORE_SCHEMA_SKEW` for the
   open (`bdRemoteMigrateOpenEnvKeys`). From the code, expect it to refuse a
   0074 database. Confirm that against a migrated copy before the window.
2. **If it refuses, bump gascity's beads pin first**, and deploy gc. No
   upstream beads release carries 0074 (v1.3.3 and v1.3.4 = `7ef2fd05e` are
   at schema 0066, and `3c205e0a4` is not an ancestor of v1.3.4). gascity
   pins an upstream-main pseudo-version (today
   `v1.3.1-0.20261027095128-43f41374a34d`), so bump it to the pseudo-version
   for `3c205e0a41e42c01be5dd2c1df6bf870b6104482` or later. Hazard: upstream
   gascity (gastownhall/gascity main `79855f5f1`) now pins beads v1.3.4
   (schema 0066). A Voxist gascity resync that takes upstream's `go.mod`
   would drop the linked library to 0066, and the native store would then
   refuse every fleet DB at 0072/0074.
3. **Then swap `bd` and run `bd migrate` per database** in a window, with the
   backup and rehearsal steps above.

Two rehearsal facts:

- A filesystem copy of a city DB dir inherits its Dolt backup targets (OWC,
  AWS offsite, `.dolt-backup`, `dolt-backups`, `voxist-recovery`), so strip
  them from any staging or rehearsal copy before a private server touches it.
- Before migrating, the new bd refuses `bd sql` too (the #4259 remote gate),
  so prove the target port by connection, not with `bd sql`.

Once one database is migrated to 0074, every host still on 1.95.0 refuses
it (schema skew), so copying the old binary back is never a rollback. There
are two rollbacks for this release:

- **In place (main plane only, rehearsed on a copy of `vl` on 2026-11-09).**
  Per database, through a server connection (`dolt sql` against the server,
  not `dolt sql -f` on a Dolt older than 2.3, which silently skips the
  `ALTER`s):
  1. Apply `0074_create_id_tombstones.down.sql`, then
     `0073_add_arrival_seq.down.sql`.
  2. Reset both version cursors, which the down files do not touch:
     `DELETE FROM schema_migrations WHERE version IN (73,74)` and
     `DELETE FROM ignored_schema_migrations WHERE version >= 29` (ignored
     0029-0031 have no down files).
  3. `CALL DOLT_COMMIT('-Am','rollback 0073/0074')`.

  The database is then back at 72/28, and bd 1.95.0 reads and writes it.
  Events rows restored by ignored 0031 stay; they are harmless.
- **Full restore**: the fsck'd filesystem snapshot taken in the window,
  restored with the server stopped by the supervisor. (This entry used to say
  that DOLT_BACKUP artifacts omit the dolt-ignored plane. On Dolt 2.6.0 and
  2.8.0 they carry it; see the 0075 entry below.)

Two upstream 1.3.3 behavior changes arrive with this release:

- **`.beads/.env` is filtered (#7879).** `loadBeadsEnvFile`
  (`cmd/bd/main.go`) imports only keys that `creds.AllowedProjectEnvKey`
  (`internal/creds/command.go`) admits: `BEADS_*`, `BD_*`, `GT_ROOT` (#8117)
  and the Dolt remote credential pair `DOLT_REMOTE_USER` /
  `DOLT_REMOTE_PASSWORD`. Any other key is dropped with
  `beads: ignoring <KEY> from .beads/.env (<reason>)` on stderr. Command
  keys (`BEADS_DOLT_CREDENTIAL_COMMAND`, `BEADS_HTTP_TOKEN_COMMAND`,
  `BD_MAIL_DELEGATE`, `BD_PAGER`, `BEADS_DOLT_BIN`, ...) and credential
  redirect keys (`BEADS_DOLT_SERVER_HOST`, `BEADS_CREDENTIALS_FILE`,
  `BEADS_CENTRAL_CONFIG`, `BEADS_HTTP_CA_FILE`) are dropped even though they
  carry a `BEADS_`/`BD_` prefix. At the 2026-11-04 resync every rig
  `.beads/.env` held only `GT_ROOT`, which is admitted.
- **The Dolt endpoint is pinned on first use (#7887).** When
  `BEADS_DOLT_PASSWORD` is set, `resolveDoltServerConnection`
  (`cmd/bd/main.go`) calls `CheckServerEndpointTrust` before it sends the
  password. Loopback endpoints and hosts set from a private source (the
  process environment, not `.beads/.env`, or user config) are trusted and
  pinned per workspace in `~/.config/beads/trusted-endpoints.json`. A
  non-loopback host that only committed config names is refused until a
  private source confirms it, and a later change to a pinned shared endpoint
  is refused the same way. gc passes `BEADS_DOLT_SERVER_HOST` in the process
  environment, so the fleet's endpoints count as private.

### The release after the 2026-12-17 resync: schema 0074 -> 0075

1.96.3 (tag `v1.96.3` once cut) is 1.96.2 plus the 2026-12-17 resync
Voxist/beads#86 (merge `c66034a39`, upstream main at `4c21ddec8`). It moves
the main plane to 0075 and the ignored plane to 0032
(`repair_is_blocked_after_0059` on both, gastownhall/beads#8169), so it is
NOT a binary swap. Both files are markers (`SELECT 1`): the Go hooks in
`internal/storage/schema/is_blocked_repair.go` recompute `is_blocked` on every
issue and wisp, and commit the issue side (wisps are clone-local). No table
or column changes. The repair writes no mutation-journal rows, so a consumer
that follows only the journal must re-read readiness afterwards.

Before a window:

1. **gc first.** gc links a beads library, and its open runs
   `schema.CheckForwardDrift`. The live gc of 2026-12-14
   (`gc-main-20261214-4f5cec45c`) links Voxist/beads `b0548453ae8d`, whose
   latest main migration is 0074, so from the code it refuses a database at
   0075. Bump gascity's beads `replace` to a commit that carries 0075 and
   deploy that gc before any database migrates. Confirm on a copy. Until the
   databases migrate, the new gc finds them behind its library and falls back
   to running `bd` per call. Check first that `beads.allow_schema_behind_migrate`
   is off and `GC_BEADS_ALLOW_SCHEMA_BEHIND_MIGRATE` is unset (process
   environment and `workspace.env`): with either on, that gc migrates a
   database when it opens it.
2. **Do not migrate with `bd-upgrade` as it stood on 2026-12-17**
   (`voxist-platform/bin/bd-upgrade` at `8e9e8ca32`). It force-kills every
   process named `bd`, whichever session started it. Its rollback cannot work:
   it skips the database that failed partway, restores with the old bd (which
   refuses a 0075 database) and without the `--force` an existing database
   needs. Voxist/voxist-platform#1204 replaces that path.
3. **Rehearse on a filesystem copy** of the stores, with the restore timed.
   Serve it with the live server's Dolt version. Done on 2026-12-17 for the
   city's 11 databases (Dolt 2.6.0, bd 1.96.2 to 1.96.3, that PR's script at
   `64d7a2cf1`; upgrade and rollback once more at `e4e175c23`): about 0.6 s per
   database to migrate, about 40 s with the city suspended (mostly copying and
   `dolt fsck`; about 50 s if a migration fails and everything is put back),
   under 11 s to roll all 11 back. `gc` was a
   stand-in, so item 1 is still to be confirmed.

In the window, right before migrating and with writers stopped, commit pending
changes: the pass refuses a database with uncommitted changes in `issues`,
`dependencies` or `metadata` (`bd dolt commit`).

A database at 0075 is refused by bd 1.96.2 and earlier, so copying the old
binary back is not a rollback. (`BD_IGNORE_SCHEMA_SKEW=1` turns bd's refusal
into a warning, an untested stopgap; gc always unsets it.) While a
database is still at 0074, bd 1.96.3 reads it but refuses to write until
someone consents to the migration. The two ways back:

- **In place** (tried by hand on a copy of `vw`, Dolt 2.8.0, 0.07 s; 1.96.2
  then read and wrote it), only after the repair finished: the step changes flags, not
  tables, and the corrected flags are right for 1.96.2 too. Stop every bd and
  gc at 0075 first. Apply `0075_repair_is_blocked_after_0059.down.sql`, then
  `DELETE FROM schema_migrations WHERE version = 75` and
  `DELETE FROM ignored_schema_migrations WHERE version = 32`. Commit
  `schema_migrations` and `metadata` only; the ignored cursor is clone-local.
- **Full restore** of the fsck'd filesystem copy taken in the window
  (rehearsed on all 11 copies). No server restart is needed: `DROP DATABASE`,
  swap the copy into `.dolt_dropped_databases/<db>`, `CALL dolt_undrop('<db>')`.
  A DOLT_BACKUP restore also works: on Dolt 2.6.0 it brought all 11 back with
  the same `dolt_hashof_db('WORKING')`, dolt-ignored tables included, in 16 s.
  They were restored beside the originals under new names; replacing a migrated
  database this way was not tried.

Once a migrated database has been pushed, a full restore does not last: the
next pull brings 0075 back (not rehearsed; it follows from how a fast-forward
pull works). From then on use the in-place way and push it.

A host still on 1.95.0 goes 0072 -> 0075 with 1.96.3. Its in-place rollback is
the 1.96.0 one above with 0075 added: apply the 0075 down file first, and
delete versions 73, 74 and 75 from `schema_migrations`. With row 75 left
behind, 1.95.0 still refuses the database.

## Local conventions

Worktrees live in `worktrees/` inside the repo. Upstream `.gitignore` only
covers `.worktrees/` (dotted), so `worktrees/` is excluded via
`.git/info/exclude` — deliberately *not* added to `.gitignore`, to avoid one
more tracked-file divergence.
