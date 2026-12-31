# ADR-038: `.raioz.json` deprecation timeline

- **Status:** Accepted — hard-error implemented 2026-05-18 (v0.9.1)
- **Date:** 2026-05-15 (v0.7 warning); updated 2026-05-18 (v0.9.1 hard-error)
- **Drives:** issue 068

## Context

Raioz still accepts `.raioz.json` as a first-class config format
alongside `raioz.yaml`. ADR-031 traced the escalation plan for the
`version:` field inside YAML (v0.6 warning → v0.7 past-version
hard-error → v1.0 any-mismatch hard-error), but the parallel plan
to retire the JSON format itself was never written. Without that
decision, the dual-flow `isYAMLMode(deps)` branching (present in 7+
inspection commands — see issue 069) is permanent debt: every new
feature pays the dual-flow tax, and the loader keeps two parsers
indefinitely.

The JSON loader still hooks in at:

- `internal/cli/up.go` — resolves `.raioz.json` by default when no
  yaml is present.
- `internal/app/down.go::resolveDownConfigPath` — lists
  `raioz.yaml`, `raioz.yml`, `.raioz.json` as candidates.
- `internal/config/dependency_assist.go` — scans subdirectories
  looking for `.raioz.json` to auto-discover dependencies.
- `internal/config/deprecated.go` — emits warnings about
  **fields** deprecated inside JSON, never about the JSON format
  itself.

A team that onboards in 2026-Q3 with `.raioz.json` has no signal
that the format is legacy: the loader is silent, the JSON-specific
warnings only talk about individual fields. Quality auditor (issue
068) called the consequence: there is no published date on which
JSON support breaks, so nobody migrates.

## Decision

`.raioz.json` is on a four-release ramp toward removal. Each
release ratchets the signal louder; the deadline is published in
the warning itself so users see when the warning becomes an error.

### Timeline

- **v0.6** (already shipped) — silent; field-level warnings only.
- **v0.7** (this ADR, shipping 2026-05-15) — loud one-shot
  `output.PrintWarning` the first time any JSON loader fires in a
  process. Message:
  > `.raioz.json` is deprecated — run `raioz migrate yaml` to
  > convert. Support is removed in v0.8 (see ADR-038).
  Field-level warnings inside `internal/config/deprecated.go`
  continue to fire independently.
- **v0.8 (slipped)** — `LoadDeps` still warned + loaded (no hard
  error). The v0.8 release cycle prioritised ADR-037 (router
  project) and the audit-triage v0.8.1-v0.8.3 patches; the JSON
  hard-error was not implemented. Issue 027 flagged the gap
  during the architecture review pass on v0.8.3.
- **v0.9 (slipped — second time)** — v0.9.0 shipped 2026-05-18
  without the hard-error; the architecture-review batch crowded
  it out again. Closed in v0.9.1.
- **v0.9.1 (implemented 2026-05-18)** — `LoadDeps` returns
  `*raiozerrors.RaiozError` with code `ErrCodeLegacyJSONFormat`
  on any `.raioz.json` input. Message + suggestion both name
  `raioz migrate yaml`. The parser logic moved to
  `LoadDepsForMigration`, an explicit migration-only surface
  consumed by `internal/cli/migrate_yaml.go`. Internal diagnostic
  surfaces that scan sub-project `.raioz.json` files
  (`config.dependency_assist`, `root.drift`) also switch to
  `LoadDepsForMigration` — those are read-only diagnostics, not
  service start-up paths, so the hard-error gate doesn't apply.
  The dual-flow baseline (`scripts/dual-flow-baseline.txt`) is
  NOT auto-drained by this change; readers still gate on
  `SchemaVersion == "1.0"` but the branch is unreachable in the
  up/down/status flows post-hard-error. The drain is a
  follow-up cleanup pass.
- **v1.0** — `LoadDepsForMigration` is privatised and folded
  into `raioz migrate yaml`'s own command package. No public
  surface reads `.raioz.json` after that. **Implemented
  2026-12-31**, ahead of the v1.0 release: the parser is
  `loadLegacyJSON` in `internal/cli/migrate_yaml.go`.

**Diagnostics removed 2026-12-31.** v0.9.1 kept `dependency_assist` and
`root.drift` reading the `.raioz.json` of cloned services as harmless
diagnostics. They were not: a service naming a dependency the project
did not declare made `raioz up` fail without a terminal. Both are gone,
with the service migration in `workspace.Resolve`, the JSON-schema
validation and the `SelectFlow` branches. A missing `dependsOn` target
in `raioz.yaml` is still refused, by `validateDependsOnRefs`.

**Cascade removed 2026-09-06.** `project.commands` was the JSON-only
way to hang up/down/health commands on the project itself; `pre:` /
`preUp:` / `post:` (ADR-024) is its YAML successor and `migrate yaml`
never translated it. With `LoadDeps` hard-erroring, `Project.Commands`
is nil on every path into `up`, so `hasProjectCommands` was constantly
false and everything behind it unreachable: `local_project.go`,
`local_project_helpers.go`, `duplicate_project.go`, the
`WaitForServicesHealthy` chain (port, adapter, mock and a latent
five-minute stall — it resolved containers through a compose path that
is empty in YAML mode), and ten i18n keys. `deadcode` could not see any
of it: the branch is dead by value, not by function. `stopRunningProject`
kept its deregistration and dropped the stop it could no longer perform.

### Why "loud one-shot" instead of "loud always"

The JSON loader is also called by `dependency_assist.go` when
scanning sub-project directories to auto-discover deps. A repo
with five JSON-shaped service dirs would emit the same banner five
times per `raioz up`. The banner fires through
`sync.Once`-equivalent dedup (`warnedJSONDeprecation sync.Once` in
`internal/config/deps.go`) so the signal lands once per process
without spam. Per-process scope; `ResetJSONDeprecationWarningForTest`
clears the dedup so tests can pin the firing order.

### Enforcement mechanism

- `internal/config/deps.go::LoadDeps` calls
  `output.PrintWarning(i18n.T("warning.json_format_deprecated"))`
  inside a `warnedJSONDeprecation.Do(...)`.
- The i18n key `warning.json_format_deprecated` is added to
  `internal/i18n/locales/{en,es}.json` so the message follows
  ADR-027 source discipline.
- The redundant slice-append in
  `internal/infra/config/loader_impl.go` is removed — the loader
  no longer threads a string through the warnings list, because
  the banner is emitted at the source.
- Tests:
  `internal/config/deps_deprecation_test.go::TestLoadDeps_DeprecationWarningFiresOnce`
  pins that the banner fires exactly once across multiple
  `LoadDeps` calls in the same process, and that the message
  contains the migration hint and `ADR-038`.
- `internal/config/deps_deprecation_test.go::TestLoadDeps_DeprecationWarningResets`
  pins that the test seam (`ResetJSONDeprecationWarningForTest`)
  works.

## Consequences

### Positive

- Users see a concrete deadline ("Support is removed in v0.8")
  the first time their `.raioz.json` loads. The migration command
  is named in the same line — no hunt through docs.
- Issue 069 (`isYAMLMode` dual-flow consolidation) has a real
  target: after v0.8 the dual-flow can collapse without a
  back-compat ramp.
- The escalation is published in this ADR so reviewers can hold
  the line — no silent extension of the deadline.

### Negative

- Teams with `.raioz.json` in CI see the warning until they
  migrate. Mitigation: `raioz migrate yaml` is one shot; the
  message names it.
- The migration window from v0.7 (warning) to v0.8 (hard error)
  is short — one minor release. Justified: the field-level
  deprecation warnings have already been live since v0.5; the
  format-level warning is the last reminder, not the first.

### Neutral

- The banner fires once per process. CI logs see it once per
  `raioz up`, not per dep-discovery pass. Field-level warnings
  inside `deprecated.go` still appear inline next to the deps that
  triggered them — different signal, different scope.

## Alternatives considered

- **Skip the v0.7 warning, jump straight to v0.8 hard error.**
  Rejected: matches ADR-027/ADR-029/ADR-031 ratchet style — one
  release of advisory warnings gives hand-edited configs grace
  before the binary refuses them.
- **Per-load banner (no dedup).** Rejected: `dependency_assist`
  scans every subdir, so a five-service JSON repo would print
  five identical banners per `raioz up`. Noise without signal.
- **Keep the JSON loader forever; only enforce via `raioz
  doctor`.** Rejected: doctor is opt-in. The dual-flow tax keeps
  growing with every new field added to YAML, because
  `cloneService`/`cloneInfraEntry` and `isYAMLMode` callers have
  to stay in lockstep (ADR-006). Removing the format is the only
  way out.
- **Move migration into `raioz init --from-json` instead of a
  dedicated `raioz migrate yaml`.** Rejected as out of scope: the
  existing `raioz migrate yaml` command works; reshuffling it
  into init is a separate decision.

## References

- Code:
  `internal/config/deps.go::LoadDeps`,
  `internal/config/deps.go::warnedJSONDeprecation`,
  `internal/infra/config/loader_impl.go::ConfigLoaderImpl.LoadDeps`.
- Tests: `internal/config/deps_deprecation_test.go`.
- i18n: `internal/i18n/locales/en.json`,
  `internal/i18n/locales/es.json` — key
  `warning.json_format_deprecated`.
- Issues: 068 (this ADR), 069 (`isYAMLMode` consolidation,
  unblocked by v0.8 removal).
- Related: ADR-027 (warning-level ratchet pattern), ADR-029
  (baseline ratchet pattern), ADR-031 (`version:` field
  escalation — sibling timeline for YAML schema bumps), ADR-035
  (`sync.Map` dedup pattern for once-per-process warnings).
