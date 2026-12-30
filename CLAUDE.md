# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Raioz is a **meta-orchestrator** CLI (Go) for local microservice development. It does NOT replace existing tools — it **complements** them. Raioz reads a minimal `raioz.yaml`, auto-detects how each service runs (Docker Compose, Dockerfile, npm, Go, Make, etc.), and orchestrates them all under a shared network with HTTPS proxy and automatic service discovery.

**Core principle**: the developer uses their preferred tools; Raioz just connects, starts, and stops everything.

### Config modes
- **Primary**: `raioz.yaml` — minimal YAML with services (local) + dependencies (images)
- **Legacy**: `.raioz.json` — deprecated with migration warning (`raioz migrate yaml`)

## Build & Development Commands

```bash
make build          # Build binary with version info (ldflags)
make test           # Run all tests: go test -v ./...
make lint           # golangci-lint (5min timeout)
make format         # gofmt + goimports
make check          # All checks: format + lint + check-i18n + tests
make check-i18n     # Verify i18n catalogs are in sync
make ci             # Full CI: check + build
make install        # Build and install to /usr/local/bin
make security       # gosec + govulncheck
```

Run a single test:
```bash
go test -v -run TestFunctionName ./internal/package/...
```

## Code Quality Constraints

All enforced in CI — each one fails the build:

- **Max 400 lines per file** (excluding tests + `internal/config/schema.go` JSON blob) — `make check-lines`
- **Max 120 characters per line** — `make check-length`
- **i18n catalogs in sync** — `make check-i18n`
- **Test coverage >= 75%** — gated in the test job via `make check-coverage-file`, which reuses the
  profile that job already wrote. `COVERAGE_THRESHOLD` in the Makefile is the single source of
  truth; mocks/testing are stripped before measuring, so the number runs ~1.8 points above the raw
  `go tool cover` total.

  75 is the floor, not a target to chase: it exists to catch a change that guts the suite. Actual
  coverage runs above it and should keep rising through tests worth writing — never by padding the
  number to move the gate.

### Lint baseline
`.golangci.yml` enables: `govet`, `staticcheck`, `unused`,
`ineffassign`, `gofmt`, `goimports`, `misspell`, `whitespace`,
`copyloopvar`, `bodyclose`, `errcheck`, `gosec`, `revive` (curated
ruleset), `wrapcheck` (scoped to errors from outside `raioz/internal/**`,
infra adapter layer + tests exempted). `_test.go` is excluded from
errcheck/gosec/revive/wrapcheck — tests get their signal from
assertions, not pedantic style rules. Gosec G204 (subprocess with
variable) and G306 (WriteFile permissions) are excluded globally
because raioz orchestrates docker by design and writes user-readable
configs. See `.golangci.yml` itself for the per-rule rationale.

## Architecture

Clean Architecture: `cmd/` → `internal/cli/` → `internal/app/` → `internal/domain/` → `internal/infra/`

### Core layers
- **cmd/raioz/**: Entry point, delegates to `internal/cli/`
- **internal/cli/**: Cobra commands. Thin: create deps, call use case, return error.
- **internal/app/**: Use cases with `Options` + `Execute()`. DI via `*Dependencies` struct.
- **internal/app/upcase/**: The `raioz up` orchestration (detect → start deps → start services → proxy).
- **internal/domain/interfaces/**: Port interfaces (DockerRunner, Orchestrator, ProxyManager, DiscoveryManager, etc.)
- **internal/infra/**: Thin adapters implementing domain interfaces.

### Key packages
- **internal/detect/**: Scans a path, detects runtime (24 runtimes: compose, dockerfile, npm, go, python, rust, etc.).
- **internal/orchestrate/**: Dispatcher + runners per runtime. ComposeRunner uses overlay. DockerfileRunner builds+runs. HostRunner starts host processes. ImageRunner generates compose per dependency.
- **internal/proxy/**: Caddy management. Generates Caddyfile, mkcert integration for local HTTPS. Routes support ws/sse/grpc.
- **internal/discovery/**: Service discovery env vars based on cross-runtime network context.
- **internal/watch/**: fsnotify-based file watcher with debounce. Restarts services on file changes.
- **internal/config/**: Config loading (YAML + JSON), types, filtering, dependency resolution.
- **internal/docker/**: Docker operations, network/volume/port management, compose reading.
- **internal/state/**: State persistence. `LocalState` in `.raioz.state.json` (project dir).
- **internal/env/**: Environment variable resolution and templating.
- **internal/errors/**: Structured `RaiozError` with codes, context, suggestions.
- **internal/i18n/**: Internationalization with embedded JSON catalogs.
- **internal/naming/**: Centralized naming conventions for Docker resources.
- **internal/runtime/**: Docker/Podman/nerdctl runtime abstraction.
- **internal/tui/**: Interactive dashboard (bubbletea).
- **internal/resilience/**: Retry logic and circuit breakers.
- **internal/graph/**: Dependency graph visualization (ASCII, DOT/Graphviz, JSON).
- **internal/snapshot/**: Volume backup/restore via `docker run alpine tar`.
- **internal/tunnel/**: Expose services via cloudflared or bore.
- **internal/git/**, **internal/host/**, **internal/lock/**, **internal/mocks/**: Git ops, host processes, file locking, test mocks.
- **internal/logging/**, **internal/audit/**, **internal/notify/**, **internal/output/**: Four observability channels with non-overlapping jobs. Channel rules + event matrix in [docs/OBSERVABILITY.md](docs/OBSERVABILITY.md) — consult before adding a new event.

## Config format (raioz.yaml)

```yaml
workspace: acme-corp        # optional, groups projects on same Docker network
project: e-commerce         # required

# Caddy reverse proxy. Three shapes:
#   proxy: true                       # simple, binds host 80/443
#   proxy: { domain: acme.dev }       # custom domain
#   proxy:                            # full control
#     domain: acme.dev
#     ip: 172.28.1.1                  # optional; default <subnet>.1.1
#     publish: false                  # optional; don't bind host ports,
#                                     # reach via container IP + /etc/hosts
proxy:
  domain: acme.dev

network:                    # optional, string shorthand or object
  name: acme-net            # override the derived network name
  subnet: 172.28.0.0/16     # pin subnet so containers get deterministic IPs

pre: ./scripts/fetch-secrets.sh   # run before up (secrets, env setup)
post: rm -f .env.*.tmp            # run after up (cleanup)

services:                   # what I'm developing (always local)
  api:
    path: ./api
    dependsOn: [postgres, redis]
    health: /api/health
    watch: true
  keycloak:
    path: ./keycloak
    command: make start     # user-supplied launch
    stop: make stop
    proxy:                  # override when detection can't see the target
      target: hypixo-keycloak
      port: 8080

dependencies:               # what I need running (Docker images)
  postgres:
    image: postgres:16
    publish: 5432           # host port; the container side comes from the image
    env: .env.postgres
    # name: my-pg           # optional literal container name override
  redis:
    image: redis:7
  adminer:
    image: adminer
    routing: {}             # opt-in HTTP proxy for a DB-heuristic image
  # Sibling raioz project as a dep (issue #26)
  keycloak:
    project: ../../keycloak # mode A — sibling IS the dep
    requiredHostname: sso   # optional: assert sibling exposes 'sso'
  kafka:
    image: bitnami/kafka:3
    siblingProject: ../../kafka  # mode B — fallback to image if sibling down
```

### Optional fields recently added (all backward compatible)
- `network.name` / `network.subnet` — pin Docker network scope + IP range.
- `dependencies.<n>.name` — literal container name override (useful when external tooling expects a specific name).
- `dependencies.<n>.routing` — opt a dep whose image matches the DB/broker heuristic (postgres, redis, mysql, mongo, ...) into getting an HTTPS route from Caddy.
- `services.<n>.proxy.{target,port}` — bypass runtime detection for proxy routing. Needed when `command:` launches a compose stack raioz can't see.
- `proxy.ip` — pin the Caddy container's IP inside the Docker network. Default: `<subnet-base>.1.1` when `network.subnet` is declared, otherwise Docker auto-assigns.
- `proxy.image` — Caddy image of the proxy. Default `models.DefaultProxyImage`, an exact version bumped per release. One per workspace: siblings that declare different ones are refused at preflight (ADR-005).
- `proxy.publish` (default `true`) — when `false`, the proxy does NOT bind host ports 80/443. The proxy is reachable only through its container IP; users map hostnames via `/etc/hosts`. Enables running multiple workspaces in parallel without port contention. Requires a deterministic IP (subnet or explicit `proxy.ip`). Linux-only (macOS/Windows route Docker through a VM whose bridge IPs aren't reachable).
- `services.<n>.proxy.{target,port}` — bypass runtime detection for proxy routing. Needed when `command:` launches a compose stack raioz can't see.
- `dependencies.<n>.project` — depend on a sibling raioz project (mode A). Empty image/compose; raioz spawns `raioz up` recursively in the sibling cwd when needed. `down` of the consumer never tears down the sibling.
- `dependencies.<n>.siblingProject` — fallback variant: pair with `image:`/`compose:` and raioz skips the local declaration only when the sibling is currently active. Useful for CI / contributors without the sibling cloned.
- `dependencies.<n>.requiredHostname` — assert the sibling's raioz.yaml declares this hostname before deferring to it. Empty = no validation.
- `resources` (root, `proxy.resources`, `dependencies.<n>.resources`, `services.<n>.resources`) — memory/CPU cap. `memory` is applied as limit and memory+swap limit. The root block is the default for the containers raioz creates itself (proxy, `image:` deps, Dockerfile services) and a nested block replaces it; applied in place to a running container on `up`. A compose service, a `compose:` dep and a host service are capped only by a block of their own: compose through the raioz overlay (`mem_limit`/`memswap_limit`/`cpus`, per container, replacing what the file sets), a host process through a transient systemd user scope (`internal/orchestrate/host_runner_limits.go`; Linux only — elsewhere raioz warns and runs it uncapped).
- `services.<n>.auth` — opt-in selector for cloning private git repos. Empty (default) keeps the v0.1 strict hardening (public-only); `inherit` delegates to the dev's global git config (credential helper, ssh-agent, OS keychain); `gh` scopes `gh auth git-credential` to that one clone; `ssh` rewrites github/gitlab/bitbucket HTTPS URLs to SSH and uses the agent. A clone refused for lack of credentials names the three (`internal/git/clone_cmd.go::explainCloneFailure`). **The yaml never carries the credential** — only the selector (ADR-036 § secrets-never-in-yaml).

## Key Concepts

- **Services** = local code I'm developing. Raioz detects runtime and starts with native tool.
- **Dependencies** = Docker images I need running. Pulled and started as containers.
- **`raioz dev`** = promote a dependency from image to local (hot-swap). `raioz dev --reset` reverts.
- **Proxy** = Caddy reverse proxy. `https://<service>.localhost` for all services. DNS aliases in Docker network for container-to-container resolution.
- **Service discovery** = auto-injected env vars (`POSTGRES_HOST`, `REDIS_URL`, etc.) with correct hosts based on caller/target runtime.
- **State** = `.raioz.state.json` in project dir (gitignored). Only stores what Docker can't tell us (dev overrides, host PIDs, ignored services).
- **Networking** = one Docker network per workspace. `host.docker.internal` for container→host. Caddy eliminates port conflicts.

## Architectural invariants

These rules are load-bearing — breaking one tends to create a class of
bug. Each links to its ADR for the full rationale (problem, decision,
alternatives). See [docs/decisions/](docs/decisions/) for the format
and how to add new ADRs. For the interaction between locks and
mutexes (project lock vs workspace lock vs in-process map mutexes),
see [docs/LOCKS.md](docs/LOCKS.md). For where raioz writes state
on disk (LocalState, `raioz.root.json`, audit log, routes, certs),
see [docs/STATE.md](docs/STATE.md). For the threat model and what
raioz does NOT protect against, see [docs/SECURITY.md](docs/SECURITY.md).

- **[ADR-001](docs/decisions/001-container-identity-labels.md)** — Containers identified by `com.raioz.*` labels, never by name prefix. New runners MUST stamp the labels via `naming.Labels()`; `make check-labels` enforces both halves — no literals outside `internal/naming/`, and no `docker run` / compose spec that creates a container without stamping them (ephemeral `--rm` runs exempt, legacy generators baselined in `scripts/labels-stamp-baseline.txt`). Files: `internal/naming/labels.go`, `internal/orchestrate/image_runner.go`.
- **[ADR-002](docs/decisions/002-shared-deps-workspace-scoped.md)** — Workspace-shared deps omit `com.raioz.project`; lifecycle uses `otherProjectsActiveInWorkspace`, no refcount file. `ImageRunner.Start` is idempotent.
- **[ADR-003](docs/decisions/003-cert-namespacing.md)** — TLS certs live in `~/.raioz/certs/<domain>/`; `EnsureCerts` validates SANs include both `<domain>` and `*.<domain>` before reuse.
- **[ADR-004](docs/decisions/004-caddy-auto-https-off.md)** — Caddyfile uses `auto_https disable_certs` in mkcert mode (stops ACME — which would hang on custom domains without public DNS — while keeping the HTTP→HTTPS redirect). Do **not** use `off` (kills the redirect too) or `disable_redirects` alone (leaves ACME on).
- **[ADR-005](docs/decisions/005-workspace-shared-proxy.md)** — One `{workspace}-proxy` Caddy per workspace. Routes persist per project under `${WorkspaceProxyDir()}/<ws>/routes/<project>.json`; Caddyfile is the union. Only the last project to leave the workspace tears down the proxy.
- **[ADR-007](docs/decisions/007-image-classification-bare-name.md)** — `proxy.IsNonHTTPImage` matches by **bare image name** (last path segment minus tag/digest), NOT substring (substring tagged `redis/redisinsight` as Redis). New entries go in `nonHTTPImageNames`.
- **[ADR-008](docs/decisions/008-sibling-projects-as-deps.md)** — Sibling raioz projects as deps via `project:` (mode A) or `siblingProject:` + `image:` (mode B). `raioz down` never touches the sibling. Cycle detection via `RAIOZ_SIBLING_STACK`. Mode A spawn uses `os.Executable()`. Workspace coherence required.
- **[ADR-022](docs/decisions/022-unified-state-paths.md)** — `naming.RaiozStateDir()` is the single source of truth for runtime state location. Resolution: `RAIOZ_HOME` → `$XDG_STATE_HOME/raioz` → `~/.local/state/raioz`. `audit`, `ignore`, `workspace` all delegate to it; do NOT add a fourth private copy. `MigrateLegacyStateDirs` runs once from `rootCmd.PersistentPreRun` to lift `~/.raioz` and `/opt/raioz-proyecto` into the unified root on upgrade.
- **[ADR-023](docs/decisions/023-state-mirrors-reality.md)** — State files mirror reality. `raioz down` deletes `raioz.root.json` via `root.Delete(ws)` after a successful full teardown (skipped when leftover containers survive, and when only a subset of services was downed). New state files under `RaiozStateDir()` inherit this contract: `up` writes, `down` deletes.
- **[ADR-024](docs/decisions/024-pre-up-hook.md)** — Two-phase pre-hook. `pre:` runs before infra/sibling-spawn (env/secrets/local FS). `preUp:` runs AFTER infra+sibling-spawn but BEFORE services (`make createdb` against a sibling-spawn'd postgres). Both abort the run on failure. YAML-mode only. The hook runs on the host — reach deps via published `localhost:port`, not container DNS.
- **[ADR-025](docs/decisions/025-launcher-pattern-container-wait.md)** — HostRunner launcher-pattern wait. When a host `command:` exits cleanly in the settle window AND `proxy.target:` names a container, raioz polls Docker until the container appears (up to `RAIOZ_LAUNCHER_TIMEOUT`, default 60s) before reporting ready. `raioz down` waits for in-progress builds (`RAIOZ_LAUNCHER_DRAIN_TIMEOUT`, default 30s) before running `stop:` to avoid orphans. Skipped automatically when `proxy.target:` is host-shaped (dotted name/IP/`host.docker.internal`).
- **[ADR-026](docs/decisions/026-signal-handling-and-pdeathsig.md)** — `cli.Execute` wraps the cobra root in `signal.NotifyContext(SIGINT, SIGTERM)` so every `cmd.Context()` cancels on Ctrl+C. `spawnSibling` (ADR-008 mode A) also sets `Pdeathsig = SIGTERM` on Linux so a kernel-level reap kills the child tree when the parent exits — covers SIGKILL of the parent, which ctx cancellation alone can't. macOS/Windows fall back to the portable half (ctx cancel).
- **[ADR-027](docs/decisions/027-i18n-source-discipline.md)** — `output.Print*` calls must wrap user-visible strings in `i18n.T()`. `scripts/check-i18n-source.sh` + `scripts/i18n-source-baseline.txt` enforce a shrinking-baseline ratchet: new files fail outright; existing files can only shrink. Pattern matches static English literals; dynamic concatenation passes — accepted trade-off. Wired into `make check-i18n-source` and CI alongside `check-i18n`.
- **[ADR-028](docs/decisions/028-shared-map-mutexes.md)** — `Manager.routes` (proxy) and `HostRunner.{processes,launchers}` (orchestrate) gain mutexes + helper methods (`recordPID`/`markLauncher`/`takePID`/`snapshotRoutes` etc). Iteration sites snapshot before doing slow work (docker exec, file writes) so the lock isn't held for seconds. Purely defensive — no current race, prevents the next concurrency feature from corrupting the maps.
- **[ADR-029](docs/decisions/029-app-infra-imports-ratchet.md)** — Baseline ratchet for app-layer direct imports of `internal/{docker,proxy,orchestrate}`. `scripts/lint-app-infra-imports.sh` + `scripts/app-infra-imports-baseline.txt` keep ADR-012 Plan B honest: new files fail outright; existing 22 entries can leave the list when a feature migrates them through the segregated port. `make check-app-infra-imports` wired into `check` and CI.
- **[ADR-030](docs/decisions/030-windows-ci-on-push.md)** — Windows runtime CI gate, push-only. New `Unit tests (Windows)` job on `windows-latest` runs `go test` against OS-sensitive packages (`naming`, `host`, `audit`, `workspace`, `proxy`, `lock`, `ignore`). Catches the runtime forks the cross-compile gate (v0.5.1) cannot: `os.Rename` semantics, `LockFileEx` vs `Flock`, `taskkill` vs `Setpgid`, XDG path fallbacks. Gated on push to develop/main so PRs don't pay the slower runner. See [docs/CI.md](docs/CI.md) for the matrix.
- **[ADR-031](docs/decisions/031-version-field-warning-gate.md)** — `raioz.yaml`'s `version:` field becomes a warning-level gate in v0.6: missing / newer / older / malformed all emit distinct warnings instead of silent acceptance. Comparison is integer-only (`"1"`, `"2"` — not `"1.0"`/`"v1"`). Escalation plan published: v0.7 hard-errors past-version configs, v1.0 hard-errors any mismatch.
- **[ADR-032](docs/decisions/032-proxy-interface-cleanup.md)** — `ProxyManager` port keeps only `Configure(cfg ProxyConfig)`; the 8 per-field setters (`SetDomain`, `SetTLSMode`, …) introduced in ADR-013 are gone. `ProxyConfig.TLSMode` is the typed `interfaces.TLSMode` enum (`TLSModeLocal` / `TLSModeACME` / `TLSModeManual`), not a free-form string. Caddy vocabulary (`"mkcert"`/`"letsencrypt"`) lives only inside the proxy adapter via `caddyTLSValue`; user YAML still accepts the legacy aliases through `ParseTLSMode`.
- **[ADR-033](docs/decisions/033-goreleaser-pr-dry-run.md)** — `release-dry-run` job in `ci.yml` runs `goreleaser release --snapshot --clean --skip=publish,sign` on every PR/push. Catches packaging-time regressions (archive templates, changelog regex, `verify-stamp.sh` script) that the cross-compile gate can't see. On failure uploads `dist/` as a 7-day artifact for inspection. ~1-2 min added to CI per PR.
- **[ADR-034](docs/decisions/034-host-runner-log-fd-cleanup.md)** — `HostRunner.Start`'s wait goroutine owns the parent-side log fd. After `cmd.Wait()` returns, the goroutine closes `logFile` so every exit path (clean-in-window / error / survived-window) releases exactly once. Watch-mode sessions no longer accumulate fds until GC. Regression test `host_runner_fd_linux_test.go` polls `/proc/self/fd`.
- **[ADR-035](docs/decisions/035-env-parse-loud-fallback.md)** — Malformed duration env vars (`RAIOZ_LAUNCHER_TIMEOUT=60` without the `s`) used to fall back silently. `durationFromEnv` now warns once per (process, var) via `sync.Map` dedup; `host.KnownDurationEnvs()` enumerates every duration env var raioz reads, and `raioz doctor::checkEnvironment` surfaces overrides + typos. New duration env vars MUST be appended to `KnownDurationEnvs` or they inherit the silent-fallback bug.
- **[ADR-036](docs/decisions/036-trust-model-yaml.md)** — `raioz.yaml` hygiene policy with three preflight rules: H1 rejects yaml containing embedded credential patterns (regex scan in `internal/config/secret_scan.go`, runs before `yaml.Unmarshal`, no override); H2 rejects paths that escape the project dir or target system locations like `/etc`/`/root` (`internal/config/path_safety.go`); H3 warns on dependency images without an explicit tag or using `:latest` (`internal/config/image_pinning.go`). Sibling project paths (ADR-008) are exempt from H2 containment. The ADR's "won't do" section preserves the rationale for the broader trust-pass scope (URL classification, host allowlist, script heuristics, signing, sandboxing) that was evaluated and rejected — read it before re-proposing any of those features.
- **[ADR-037](docs/decisions/037-replaceable-edge-router.md)** — Workspace `router.project:` (meta config) replaces the bundled Caddy with a sibling raioz project that owns edge routing. The meta runner brings the router up first, sets `RAIOZ_ROUTER_ACTIVE=1` for every consumer sub-up (suppresses their Caddy via `internal/app/upcase/router_env.go`), and tears the router down last. `--router-off` on `raioz up` bypasses the branch for debugging. V1 ships no service-discovery contract — the router owns its own templates. **Trust asymmetry**: `router.project:` runs with strictly more trust than entries in `projects:` because it owns/sees all HTTP traffic for the workspace. Treat it as max-blast-radius — never declare as router a project whose source you don't fully control.
- **[ADR-041](docs/decisions/041-meta-orchestrator.md)** — `kind: meta` orchestrator (`internal/app/meta.go::MetaRunner`) is out-of-process, sequential, with a fixed per-sub-command failure matrix: `up` hard-fails on first non-optional failure; `down`/`status` are always best-effort. The meta runner takes no workspace/project lock — each child takes its own (`docs/LOCKS.md § "Meta runner sits outside both locks"`). Env propagation is the public contract for sub-spawns: `RAIOZ_ROUTER_ACTIVE`, `RAIOZ_SIBLING_STACK`, `RAIOZ_CORRELATION_ID` are added; everything else inherits from `os.Environ()` (see ADR-040 trust posture). Any change to parallelism, partial-failure tolerance, or env contract requires updating this ADR.
- **[ADR-042](docs/decisions/042-certs-stay-at-home-raioz.md)** — TLS certs stay at `~/.raioz/certs/<domain>/` (ADR-003 layout) — intentionally NOT migrated to `RaiozStateDir()`. Co-located with mkcert's CAROOT in `$HOME`. ADR-022's "single source of truth" applies to raioz-owned runtime state; certs are tool-managed (mkcert) artifacts, out of scope.
- **[ADR-043](docs/decisions/043-multi-machine-non-goal.md)** — Multi-machine workspaces are a non-goal for v1.0. raioz is single-host by construction (Docker network local, `host.docker.internal` discovery, per-machine state/locks/audit/certs). v2 candidate, no scheduled work.
- **[ADR-044](docs/decisions/044-tui-dashboard-observer-only.md)** — `raioz dashboard` (`internal/tui/`) reads Docker + local state and mutates through exactly three keys: `r` restart, `s` stop, `e` exec, each on one selected row. On a container they shell out to docker and take **no lock**, so they race a concurrent `up`/`down`/`--watch` — accepted, single-container, recoverable. On a host service `r`/`s` spawn `raioz restart|down <service>` (`app.HostServiceAction`), which takes the workspace lock and writes the PID; a held lock surfaces in the status bar. TUI code itself never writes state files and never does IPC. A *fourth* action requires a separate ADR covering lock acquisition + concurrent-process coordination.
- **[ADR-052](docs/decisions/052-up-applies-config-changes.md)** — `up` relaunches what runs with another configuration, and only that. The fingerprint (`internal/fingerprint`, inputs in `upcase/config_fingerprint.go`) lives in the `com.raioz.config` label or in `LocalState.HostConfigs`; no record means unchanged, so upgrading restarts nothing. New runner input → add it to the fingerprint. New container runner → `withConfigLabel` + `mustReplace`. A shared dep in use by another project is only warned about.
- **Every runner that owns a container injects `host.docker.internal:host-gateway` into `extra_hosts`.** `internal/discovery/discovery.go` hardcodes `host.docker.internal` as the container→host bridge. Runners that create a compose overlay (`internal/orchestrate/{compose,image,dockerfile}_runner.go`) and the proxy (`internal/proxy/proxy.go`) MUST inject the host-gateway mapping so the bridge resolves under Linux without Docker Desktop. See [ADR-047 § H-1](docs/decisions/047-hygiene-rules-catalog.md#h-1-host-gateway-alias-in-extra_hosts).
- **State file writes are atomic.** Every write under `RaiozStateDir()` or `<projectDir>/.raioz.state.json` must go through `fsutil.WriteFileAtomic` (`internal/fsutil/atomic.go`) — never direct `os.WriteFile`. A SIGKILL mid-write would otherwise leave a zero-byte or partial JSON that `LoadLocalState` cannot parse, blocking the project until manual `rm`. The `proxy/routes_persist.go` predates this rule and uses its own helper; future writers go through `fsutil`. See [ADR-047 § H-2](docs/decisions/047-hygiene-rules-catalog.md#h-2-atomic-state-writes).

Every env var raioz reads (RAIOZ_HOME, RAIOZ_RUNTIME, RAIOZ_LANG, RAIOZ_LOG_LEVEL/_JSON, the launcher pair, RAIOZ_SIBLING_STACK, RAIOZ_CORRELATION_ID, plus the XDG bases) is listed in [docs/CONFIG_REFERENCE.md § Environment variables (read by raioz)](docs/CONFIG_REFERENCE.md#environment-variables-read-by-raioz). New env-driven knobs must land in that table — issue 063 closed the discoverability gap.

### `raioz hosts`
Prints the `/etc/hosts` line for the current project's proxy, ready for
`sudo tee -a /etc/hosts`. Only useful in practice with `proxy.publish:
false`, but works in any mode.

## CLI Commands

Run `raioz --help` for the live list — hardcoded counts drift
silently every release that adds a command (issue 025).

### Core
`up`, `down`, `status`, `logs`, `restart`, `exec`, `check`, `clean`, `init`, `doctor`, `clone`

### Development
`dev` (hot-swap dep→local), `env` (show service env vars), `graph` (visualize deps), `snapshot` (backup volumes), `tunnel` (expose to internet), `proxy` (manage Caddy), `dashboard` (interactive TUI), `hosts` (print `/etc/hosts` line for `proxy.publish:false` setups), `switch` (stop colliding sibling projects + up cwd, with confirmation; `--yes` skips prompt, `--keep` excludes projects)

### Management
`list`, `version`, `lang`, `ignore`, `volumes`, `compare`, `ci`, `health` (per-service/dep verdict; the declared `health:` endpoint outranks inference, and a non-zero exit makes it scriptable), `migrate`, `ports`, `yaml` (migrate config)

## Dependencies

- **CLI**: spf13/cobra
- **TUI**: charmbracelet/bubbletea, charmbracelet/lipgloss
- **JSON Schema**: xeipuuv/gojsonschema
- **YAML**: gopkg.in/yaml.v3
- **File watching**: fsnotify/fsnotify
- **Go version**: 1.26

## Patterns

- Dependency injection via `Dependencies` struct (never create deps inline)
- All user messages through `i18n.T()` — never hardcode user-facing strings
- Structured errors: `errors.New(code, i18n.T("error.xxx")).WithSuggestion(...)`
- Tests co-located with source, table-driven with `t.Run`; mocks in `internal/mocks/`
- Compose overlay: never modify user's compose file, use `-f original.yml -f raioz-overlay.yml`
- Detection priority: compose > Dockerfile > package.json > go.mod > Makefile > pyproject.toml > Cargo.toml
- Commit messages: Conventional Commits, English, imperative, max 50 char subject
