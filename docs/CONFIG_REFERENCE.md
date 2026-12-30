# Config Reference — raioz.yaml

Complete reference for the `raioz.yaml` configuration file.

## Minimal example

```yaml
project: my-app

services:
  api:
    path: ./api
```

## Full example

```yaml
workspace: acme-corp
project: e-commerce
proxy:
  domain: acme.localhost

pre: ./scripts/fetch-secrets.sh
post: rm -f .env.*.tmp

services:
  api:
    path: ./api
    dependsOn: [postgres, redis]
    watch: true
    health: /api/health
    ports: ["8080"]
    env: .env.api
    hostname: api
    routing:
      ws: true
      stream: true
      grpc: true

  frontend:
    path: ./frontend
    watch: native
    profiles: [frontend]

  auth:
    git: git@github.com:org/auth-service.git
    branch: main
    path: ./auth

dependencies:
  postgres:
    image: postgres:16
    publish: 5432
    env: .env.postgres
    volumes: ["pgdata:/var/lib/postgresql/data"]

  redis:
    image: redis:7
```

---

## Top-level fields

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `version` | string | no | — | Schema version this file targets. Currently `"1"`. A warning is emitted when absent. See [Versioning](#versioning). |
| `project` | string | yes | — | Project name. Used for Docker resource naming. Lowercase, hyphens, max 63 chars. |
| `workspace` | string | no | — | Groups projects on same Docker network. When set, resources use `{workspace}-` prefix instead of `raioz-`. |
| `workspaceRoot` | string | no | the yaml's own dir | Widens the path-safety containment boundary (ADR-036 H2). By default every path in the yaml must resolve inside the yaml's directory; in a multi-repo workspace where the `raioz.yaml` lives in a sub-repo and services point at sibling repos via `../`, declare `workspaceRoot:` (relative to this yaml, e.g. `..`) to move the boundary there. Paths stay HARD-contained against the declared root; the root itself may not be a system dir. See [Multi-repo workspaces](#multi-repo-workspaces). |
| `resources` | object | no | no cap | Default memory/CPU cap for every container raioz creates itself: each `image:` dependency, each Dockerfile service and the proxy. A `resources:` block on any of them replaces it. Host services and compose stacks take a cap only from a block of their own. See [Resource limits](#resource-limits). |
| `network` | string or object | no | auto-derived | Pin Docker network name and/or subnet. See [Network config](#network-config). |
| `proxy` | bool or object | no | `false` | Enable Caddy reverse proxy with HTTPS. See [Proxy config](#proxy-config). |
| `pre` | string or list | no | — | Commands to run before anything else (env rendering, secrets fetch). Failure aborts `up`. |
| `preUp` | string or list | no | — | Commands to run after dependencies/sibling-spawn are up, but before this project's services start. Use when bootstrap (`make createdb`, schema seeding) needs a workspace dep already reachable. Failure aborts `up`. See [Pre-up vs pre](#pre-up-vs-pre). |
| `post` | string or list | no | — | Commands to run after `raioz up` (e.g., cleanup). |
| `services` | map | no | — | Local services to develop. Keys are service names. See [Service config](#service-config). |
| `dependencies` | map | no | — | Docker images to run. Keys are dependency names. See [Dependency config](#dependency-config). |

---

## Pre-up vs pre

`pre:` and `preUp:` look similar but fire at different phases of
`raioz up`:

```
pre:    →  (env rendering, secrets fetch, local file generation)
           ↓
        infra + sibling-spawn  ←  workspace dependencies come up here
           ↓
preUp:  →  (bootstrap that talks to those deps — createdb, migrate)
           ↓
        this project's services start
           ↓
post:   →  (cleanup)
```

Use `pre:` when the hook only touches the local filesystem (write a
file, decrypt a secret, render a template). Use `preUp:` when the
hook needs the workspace's dependencies — typically a sibling
raioz project's database — to already be reachable.

A common case is `preUp: make createdb` for a service that depends
on a workspace-shared postgres declared as a sibling project (see
[Sibling raioz projects as deps](#sibling-raioz-projects-as-deps)).
The hook runs on the host, so reach the dep via its published host
port (e.g. `PG_HOST=localhost PG_PORT=5432 make createdb`) rather
than the container DNS name (which the host can't resolve).

A `preUp:` failure aborts the run before any service starts; this
is intentional. If the bootstrap can't succeed, the services that
depend on it shouldn't come up.

## Versioning

`version:` declares which raioz.yaml schema your file targets. Today the
only valid value is `"1"`. Declaring it locks the expected shape so future
raioz binaries can either accept it or emit an actionable migration error
instead of silently misinterpreting your config.

```yaml
version: "1"
project: my-app
# ...
```

### Current behavior

| Field state | Behavior |
| ----------- | -------- |
| `version: "1"` | Loads silently. Recommended. |
| Field absent | Loads with a soft warning ("consider adding"). Still works. |
| `version: "2"` (newer) | Loads with a **loud warning**: this binary supports "1", fields introduced in newer schemas are ignored. Update raioz. |
| `version: "0"` (older) | Loads with a **loud warning**: semantics may have changed since this binary's expected version. Run `raioz migrate yaml`. |
| `version: "v1"`, `"1.0"`, `"abc"`, `"-1"` | Loads with a malformed-value warning. Treats the config as if `version: "1"` was declared. |

`raioz init` and `raioz migrate yaml` both write `version: "1"` into newly
generated files.

The warnings are advisory in v0.6 (issue 054 / ADR-031). Future
releases may upgrade specific cases to hard errors:

- **v0.7** is the target for hard-erroring on past-version configs
  (forces a `raioz migrate yaml` before load).
- **v1.0** is the target for hard-erroring on any mismatch.

The escalation lets configs in real-world repos see one minor
release of warning before they become breaking.

### Field evolution policy

Every public field in `raioz.yaml` carries a `// since: vX.Y.Z` marker
next to its declaration in `internal/config/yaml_types.go` (and
`internal/domain/models/config_proxy.go` for the proxy fields). The
marker is enforced by `make check-since` — adding a field without one
fails CI.

- **Adding** a field to the schema does not require bumping the version
  (optional fields are backward compatible). Add the `since:` marker
  AND add a fixture in `internal/config/testdata/configs/` exercising
  the new field (`make check-configs` ensures the schema diff comes
  with a corresponding fixture diff).
- **Removing or changing semantics** of a field requires a version bump
  AND one minor release of grace where the change emits a deprecation
  warning.
- A future major release may **require** `version:` and refuse to load
  configs that don't declare it. The current warning gives the field
  time to land in real-world configs.

#### Inspecting your config

`raioz yaml lint` reports, for every field your `raioz.yaml` populates,
the raioz version that introduced it. Useful when you inherit a config
from a teammate and want to know whether your binary supports it:

```text
$ raioz yaml lint
raioz yaml lint: raioz.yaml
  declared version: 1
  fields in use:    14

  [ok]   project (since v0.1.0)
  [ok]   proxy.publish (since v0.1.0)
  [ok]   dependencies.keycloak.project (since v0.4.0)
  ...
```

When `version:` is missing, every used field is flagged as `[warn]`
with a suggestion to declare it. Add `version: "1"` to silence the
warnings and lock the expected schema.

> Limitation: only fields declared in `internal/config/yaml_types.go`
> are scanned at runtime today; fields in nested types from
> `internal/domain/models/` (ProxyConfig, RoutingConfig) are validated
> at build time by `make check-since` but skipped silently by `raioz
> yaml lint`. Acceptable while those types are stable; revisit if a new
> proxy / routing field needs end-user-visible lint coverage.

---

## Legacy `.raioz.json` (deprecated)

`.raioz.json` was the original config format. `raioz.yaml` superseded
it; the JSON loader is on a removal ramp documented in ADR-038.

| Release | Behavior on `.raioz.json` |
| ------- | ------------------------- |
| v0.5.x and earlier | Loads silently. Field-level deprecation warnings only (`namespace`, service `type`, infra `type`). |
| **v0.7 (current)** | Loads with a loud one-shot banner: "`.raioz.json` is deprecated — run `raioz migrate yaml` to convert. Support is removed in v0.8 (see ADR-038)." Banner fires once per process. |
| v0.8 (planned) | Public loader returns a hard error. `raioz migrate yaml` keeps reading JSON through a private migration loader. |
| v1.0 (planned) | JSON loader deleted. `raioz migrate yaml` ships with its own mini-loader; no other code path can read `.raioz.json`. |

### Migrating today

```bash
raioz migrate yaml                  # reads .raioz.json, writes raioz.yaml
raioz migrate yaml --from old.json -o new.yaml  # explicit paths
```

The command preserves project name, services, and infra. Field-level
deprecations inside the JSON (e.g. `namespace`, `type`) are dropped
during migration — they had been ignored at runtime since v0.4.x.

---

## Service config

Services are local code you're developing. Raioz detects the runtime
and starts with the native tool (go run, npm dev, etc.).

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `path` | string | yes | — | Relative path to service directory. |
| `dependsOn` | string or list | no | — | Dependencies or services that must start first. |
| `env` | string or list | no | — | Env file paths (relative to project root). |
| `ports` | string or list | no | auto-detected | Port mappings (e.g., `"3000"`, `"3000:8080"`). On a Dockerfile service they are published as written and replace what `port:` would publish. |
| `port` | int | no | allocated at run time | The host port the service is on. A host service is told to listen there (`PORT`); a Dockerfile service's container is published on `127.0.0.1:<port>`, mapped to the port its image exposes (the same number when it exposes none). |
| `watch` | bool or string | no | `false` | File watching mode. See [Watch config](#watch-config). |
| `health` | string | no | — | Health endpoint path (e.g., `/api/health`). Probed after `up` and by `raioz health`: on `127.0.0.1:<port>`, and, when that does not answer and the service runs in a container, on the container's own address — the container `proxy.target:` names at `proxy.port:` when declared, else the service's own at `port:`. So a container that publishes no host port is still probed. A host service needs `port:`: without it raioz assigns the port at run time and there is no address to ask. |
| `hostname` | string | no | service name | Custom hostname for proxy routing. |
| `resources` | object | no | root `resources` for a Dockerfile service, else no cap | Memory/CPU cap for the service: its container (Dockerfile), each container of its stack (compose), or the process itself (host, Linux with systemd). See [Resource limits](#resource-limits). |
| `routing` | object | no | — | Proxy routing options. See [Routing config](#routing-config). |
| `proxy` | object | no | — | Override proxy target/port when detection can't see the service (e.g., `command:` launches its own compose stack). See [Service proxy override](#service-proxy-override). |
| `command` | string | no | — | User-supplied launch command. Overrides runtime auto-detection. Split into arguments the way a shell does (quotes and `\` keep spaces together) but **not** run by a shell: for `&&`, pipes or variables write `sh -c "..."`. Same for `stop`. |
| `stop` | string | no | — | User-supplied stop command, paired with `command`. Falls back to SIGTERM on the PID if absent. |
| `profiles` | string or list | no | — | Profile tags for selective startup (`raioz up --profile X`). |
| `git` | string | no | — | Git repository URL. Raioz clones it to `path`. |
| `branch` | string | no | — | Git branch to checkout. Used with `git`. |
| `auth` | string | no | — | Auth provider selector for private repos: `inherit` / `gh` / `ssh`. See [Auth providers](#auth-providers-for-private-git-repos) below. |

> **Path safety (ADR-036 H2):** `path`, `compose`, `env`, and
> `command`/`stop` (when path-shaped) must resolve inside the
> project directory and must not target `/etc`, `/root`,
> `/var/lib`, `/sys`, `/proc`, `/dev`, or `/boot`. Violations
> abort `raioz up` at preflight.

### Auth providers for private git repos

`services.<n>.auth` is a **selector** for how raioz authenticates
the clone of a private repo. It is NEVER a credential carrier —
ADR-036's "secrets never in yaml" policy guarantees that.

| Value | Behavior |
|-------|----------|
| omit (default) | Strict / public-only. Credential helper, askpass, and custom SSH command are all disabled; private repos fail fast. |
| `inherit` | Raioz drops the hardening for this clone and delegates to the dev's global git config (credential helper, ssh-agent, OS keychain, Kerberos, …). Whatever `git clone <repo>` would do in the dev's shell is what raioz does. |
| `gh` | Uses the GitHub CLI's session: raioz registers `gh auth git-credential` as the credential helper for that one clone, without touching your git config. Needs `gh` on PATH and `gh auth login` done. The token never appears on a command line. |
| `ssh` | Clones over SSH with your ssh-agent or `~/.ssh/config`. An `https://` URL for github.com, gitlab.com or bitbucket.org is rewritten to its `git@host:owner/repo.git` form; anything else is used as written. Never prompts: a key that needs a passphrase and is not in the agent fails fast. |

```yaml
services:
  api:
    git: github.com/acme/private-api
    branch: develop
    path: ./api
    auth: inherit       # uses your gh/ssh-agent/keychain setup
```

**Why a selector and not a token field?** The yaml ships with the
project repo — a teammate who clones it and runs `raioz up` uses
*their* credentials, never the original author's. Putting a token
in the yaml would either commit a secret (incident) or make the
yaml unusable across machines. Both are worse than asking the dev
to configure git globally once.

A token in a `.env` file is not a mechanism: raioz does not read
credentials from the project. Use `gh`, or `inherit` with a credential
helper.

When a clone is refused for lack of credentials, raioz says which of
the three to add; when the declared one is rejected, it says how to set
that one up.

**Validation:**
- Unknown values (`auth: github`, `auth: GH`, etc.) abort
  `raioz up` at preflight with an actionable error.
- `auth:` without `git:` is silently dropped in the bridge (the
  service has no git source to authenticate against), but raioz
  warns about the misconfiguration so the dev can clean it up.

---

## Dependency config

Dependencies are Docker images you need running (databases, caches, queues).

Exactly one of `image`, `compose`, or `project` is required.

| Field | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `image` | string | one of | — | Docker image with tag (e.g., `postgres:16`). Mutually exclusive with `compose` and `project`. |
| `compose` | string or list | one of | — | Path(s) to existing docker-compose fragment(s). Use when the dep already has a production-grade compose file (healthchecks, volumes, custom entrypoints). Raioz adds a network + labels overlay; the user's compose controls everything else. Mutually exclusive with `image` and `project`. |
| `project` | string | one of | — | Path to a sibling raioz project's directory. The sibling IS this dep — raioz brings it up via `raioz up` recursively when not already running, and never tears it down on `raioz down`. Mutually exclusive with `image`/`compose`. See [Sibling raioz projects](#sibling-raioz-projects-as-deps). |
| `siblingProject` | string | no | — | Fallback marker: pair with `image:`/`compose:` and raioz skips the local declaration when the sibling project is active. Mutually exclusive with `project`. Useful for CI or contributors without the sibling repo cloned. |
| `requiredHostname` | string | no | — | Assert the sibling's raioz.yaml declares this hostname before deferring to it. Only valid alongside `project:` or `siblingProject:`. |
| `resources` | object | no | root `resources` for an `image:` dependency, else no cap | Memory/CPU cap for this dependency's container. On a `compose:` dependency it replaces the limits its own file sets. See [Resource limits](#resource-limits). |
| `name` | string | no | auto-derived | Literal container name override. Use when external tooling (IDEs, backup scripts) expects a specific name. Without it, the name is `{workspace}-{dep}` (workspace mode) or `{prefix}-{project}-{dep}` (standalone). |
| `ports` | string or list | no | — | Port mappings (e.g., `"5432"`, `"5432:5432"`). |
| `env` | string or list | no | — | Env file paths for the container. |
| `volumes` | string or list | no | — | Volume mounts (e.g., `"pgdata:/var/lib/postgresql/data"`). |
| `hostname` | string | no | dependency name | Custom hostname in Docker network. |
| `routing` | object | no | — | Proxy routing options. Setting this (even to an empty object `{}`) opts the dep into getting an HTTPS route when its image would otherwise be skipped by the DB/broker heuristic (postgres, redis, mysql, etc.). See [Routing config](#routing-config). |
| `dev` | object | no | — | Local development override. See [Dev config](#dev-config). |

> **Image pinning warning (ADR-036 H3):** raioz emits a warning
> at load time when `image:` has no explicit tag (e.g.,
> `postgres`) or uses `:latest`. Pin to a specific tag
> (`postgres:16`) or digest (`postgres@sha256:...`) for
> reproducibility. Compose-backed deps without `image:` are
> unaffected.
>
> **Path safety (ADR-036 H2):** `env`, `compose`, and `dev.path`
> must resolve inside the project. Sibling paths (`project`,
> `siblingProject`) may legitimately point outside the project
> but cannot target system directories.

### Sibling raioz projects as deps

When a stack spans multiple raioz projects in the same workspace,
declare the relationship explicitly:

```yaml
# Mode A — the sibling IS this dep (no image fallback)
dependencies:
  keycloak:
    project: ../../keycloak     # path to the sibling's raioz.yaml dir
    requiredHostname: sso       # optional, asserted pre-spawn

# Mode B — image fallback when the sibling isn't up
dependencies:
  kafka:
    image: bitnami/kafka:3
    siblingProject: ../../kafka
    requiredHostname: broker    # only checked when deferring to sibling
```

Behavior:

- **`raioz up`** for mode A: reads the sibling's raioz.yaml, runs
  `raioz up` recursively in its dir if not already running, streams
  the output prefixed with `[sibling: <depName>]`. For mode B: when
  the sibling is active, skips the local image and stamps the dep in
  `.raioz.state.json` so `down` matches.
- **`raioz down`** never tears down the sibling. Mode A is identified via
  `project:`; mode B via the deferred-to-sibling stamp from up.
- **Workspace coherence is required** — both sides must declare the
  same `workspace:`. Cross-workspace siblings fail fast with a
  descriptive error before any spawn.
- **Cycles fail fast.** A → B → A is detected via the
  `RAIOZ_SIBLING_STACK` env var threaded through recursive spawns;
  the chain is printed in the error.
- **`requiredHostname:`** is checked against the sibling's declared
  hostnames (`hostname:` on services + `hostnameAliases:`), not the
  live Caddyfile. Skipped when mode B falls back to the image.

#### Sibling lifecycle expectations

After raioz decides to defer to a sibling (mode A active or mode B
with sibling up), the sibling is re-probed once just before consumer
services start. If the sibling was torn down in another terminal in
that window, raioz fails fast with `SIBLING_DOWN` and a suggestion to
bring it back up:

```text
[error] [SIBLING_DOWN] sibling project 'keycloak' for dep 'keycloak' appears to be down ...
  Suggestion: Bring the sibling back up: `cd /path/to/keycloak && raioz up`, then re-run this project's up.
```

raioz does **not** auto-recover by re-spawning the sibling. That would
violate the "down never touches the sibling" invariant (ADR-008) and
hide which project owns the lifecycle. The recovery is explicit.

If the sibling dies *after* the consumer is already running, raioz
won't notice until the next `raioz up` — connections from inside
consumer services will see DNS failures. Re-run `raioz up` on the
sibling and the consumer to recover.

When neither `ports`, `expose`, nor `proxy.port` resolve a target port,
raioz reads the image's manifest via `docker image inspect` and uses
the lowest TCP port from `Config.ExposedPorts`. Most official images
declare `EXPOSE` (postgres → 5432, pgadmin4 → 80, redisinsight → 5540),
so explicit `ports:`/`expose:` is only needed for non-standard
deployments. Lookup runs after deps start (image is local by then) and
caches per `image:tag` for the process lifetime.

A **service with a Dockerfile** resolves its container port in this order,
for the proxy route and for the `<NAME>_PORT` / `<NAME>_URL` other services
receive:

1. The `EXPOSE` of the Dockerfile's final stage (`ARG`/`ENV` defaults are
   resolved; with several, the lowest TCP port).
2. The container side of `ports:`.
3. What the built image exposes, when only its base image declares it.
4. `port:` — the host side, and the container's too when nothing is exposed.
5. A guess from `package.json`: a port written in the launch script, else
   its framework's default.

`proxy.port` overrides all of them for the route. A service that publishes
no host port gives host callers no `<NAME>_PORT` / `<NAME>_URL`; they reach
it through `<NAME>_HTTPS_URL`. A service whose port only its base image
declares must be in the caller's `dependsOn` to be known on the first `up`,
before that image exists.

---

## Multi-repo workspaces

By default, ADR-036 hygiene rule H2 requires every path in a
`raioz.yaml` (`services.*.path`, `*.compose`, `*.env`, `command:`/`stop:`
scripts, hooks) to resolve **inside the yaml's own directory**. This is
the right default: it stops a config from reaching `/etc`, `../../`, or
anywhere outside the repo it ships in.

It also rejects a legitimate topology: a multi-repo workspace where the
`raioz.yaml` lives in one repo and the services live in sibling repos
checked out next to it.

```text
~/work/
├── front/
│   └── raioz.yaml      # services.api.path: ../api
├── api/
└── core/
```

Declare `workspaceRoot:` (relative to the yaml) to move the containment
boundary up to the directory that holds all the repos:

```yaml
project: multi
workspaceRoot: ..        # boundary becomes ~/work/ instead of ~/work/front/
services:
  api:
    path: ../api         # now valid: resolves inside the workspace root
  core:
    path: ../core
dependencies:
  db:
    compose: ../api/docker-compose.yml
```

`workspaceRoot` is **opt-in** and changes nothing for single-repo
configs — when it's absent, containment stays anchored at the yaml's
directory exactly as before. When declared, paths remain **hard
contained** against the new root (a `../../escape` outside the root is
still rejected), and the system-directory blocklist still applies to
every path. The declared root itself may not be a system directory
(`workspaceRoot: /etc` is rejected). Relative paths always resolve
against the yaml's own directory regardless of the root.

Sibling raioz projects declared via `dependencies.*.project` /
`siblingProject` (ADR-008) and `router.project` (ADR-037) are exempt
from containment entirely — they only get the system blocklist — because
they point at independent raioz projects by design.

---

## Proxy config

The `proxy` field can be a simple boolean or a detailed object.

### Simple (boolean)

```yaml
proxy: true
```

Enables Caddy with defaults: subdomain mode, localhost domain, mkcert TLS.

### Detailed (object)

```yaml
proxy:
  domain: acme.localhost    # custom domain
  mode: subdomain           # "subdomain" (default) or "path"
  tls: mkcert               # "mkcert" (default) or "letsencrypt"
  ip: 172.28.1.1            # pin proxy container IP inside the Docker network
  publish: false            # skip binding host 80/443 (multi-workspace mode)
  image: caddy:2.11.9-alpine  # Caddy image; default: the version this raioz ships with
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `domain` | string | `localhost` | Base domain. Services get `https://{name}.{domain}`. |
| `mode` | string | `subdomain` | Routing mode: `subdomain` or `path`. |
| `tls` | string | `mkcert` | TLS provider: `mkcert` (local) or `letsencrypt`. |
| `ip` | string | `<subnet>.1.1` when `network.subnet` is set, else Docker-assigned | Pin the Caddy container's IP. Deterministic so scripts and `/etc/hosts` entries stay stable. Requires `network.subnet` — Docker won't honor `--ip` without a user-defined subnet. |
| `publish` | bool | `true` | Bind host ports 80/443 (default) on `127.0.0.1`; `raioz up --host 0.0.0.0` binds every interface to share the proxy on the local network. Set `false` to reach the proxy only via its container IP — lets multiple workspaces run in parallel without port contention. Requires a deterministic `ip` or `network.subnet`. **Linux-only**; on macOS/Windows, Docker routes through a VM whose bridge IPs aren't reachable from the host. |
| `image` | string | an exact Caddy version fixed by each raioz release | Image of the proxy container. It must be a Caddy image: raioz writes a Caddyfile and runs `caddy reload` in it. Changing it recreates the proxy on the next `up`. One proxy serves the whole workspace: a project that declares none uses the image a sibling declares, and `up` refuses to start when two running projects declare different ones. An unpinned tag is reported like any other image (ADR-036 H3). |
| `resources` | object | root `resources`, else no cap | Memory/CPU cap for the proxy container. See [Resource limits](#resource-limits). |

Result: each service gets `https://{service}.{domain}` (e.g., `https://api.acme.localhost`).

When `publish: false`, use `raioz hosts` to print the `/etc/hosts` line mapping every proxied hostname to the proxy container IP.

---

## Applying a change

Edit `raioz.yaml` or an env file and run `raioz up` again. It relaunches
what runs with a different configuration and leaves the rest as it is.

- **Counts as a change**: port, command, path, runtime, `dependsOn`,
  `env`, the content of env files, image, `publish`, volumes, the content
  of a dependency's `compose:` file, and the address of another service or
  dependency moving. Comments and blank lines in an env file do not.
- **Does not**: source code or a Dockerfile (use `watch: true` or `raioz
  restart --force-recreate <service>`), a newer image behind the same tag,
  and entries deleted from the file, which run until `raioz down`.
- A dependency keeps its volumes when it is recreated.
- A Dockerfile service is built first; if the build fails, the running
  container stays.
- A workspace-shared dependency that another project is using is left as it
  is, with a warning. `raioz restart --force-recreate <dependency>` applies
  your configuration for everyone.
- What was started by a raioz version without this feature is left alone
  until it is next restarted.

See [ADR-052](decisions/052-up-applies-config-changes.md).

---

## Resource limits

raioz creates three kinds of container on its own: the proxy, every
`image:` dependency, and every service it builds from a Dockerfile. By
default none of them has a memory or CPU cap. `resources:` declares one:

```yaml
resources:            # default for everything raioz creates a container for
  memory: 256m
  cpus: 1

proxy:
  domain: acme.dev
  resources:          # replaces the default for the proxy
    memory: 128m

services:
  api:
    path: ./api       # has a Dockerfile
    resources:        # replaces the default for this service
      memory: 512m

dependencies:
  postgres:
    image: postgres:16
    resources:        # replaces the default for this dependency
      memory: 1g
      cpus: 0.5
  redis:
    image: redis:7    # takes the root default
```

| Field | Type | Description |
|-------|------|-------------|
| `memory` | string | A Docker size: a number with an optional `b`/`k`/`m`/`g` unit (`256m`, `1g`). Applied as the memory limit **and** the memory+swap limit, so the container cannot spill into swap. |
| `cpus` | number | How many CPUs the container may use (`0.5`, `2`). |

- A block replaces the default whole: a dependency that declares only
  `cpus` does not inherit the root `memory`.
- A cap added while the container is running is applied in place on the
  next `raioz up` (`docker update`), without restarting it. Removing one
  recreates the container, and a host service is relaunched either way.
- A workspace-shared proxy or dependency has one container for several
  projects: the last project to run `up` sets its cap. Declare the same
  value in each to keep it stable.
- The root default stops at the containers raioz creates. A compose
  service, a `compose:` dependency and a host service are capped only by
  a `resources:` block of their own:

  ```yaml
  services:
    stack:
      path: ./stack     # has a docker-compose.yml
      resources:        # each container of the stack gets this cap
        memory: 512m
    web:
      path: ./web       # npm, go, make, `command:` … a host process
      resources:
        memory: 1g
        cpus: 2
  dependencies:
    kafka:
      compose: ./kafka.yml
      resources:
        memory: 1g
  ```

  - **Compose** (service or dependency): the cap goes into the overlay
    raioz layers on top of the compose file, as `mem_limit`,
    `memswap_limit` and `cpus`. It replaces a limit the file sets with
    those same keys, and the file itself is never edited. On a service
    it applies to *each* container of the stack, not to their sum.
  - **Host service**: raioz runs the command inside a transient systemd
    user scope (`systemd-run --user --scope`) with `MemoryMax`,
    `MemorySwapMax=0` and `CPUQuota`. The whole process tree shares the
    cap, and a process that goes over the memory figure is killed by the
    kernel, as a container would be. This needs Linux, systemd and the
    `memory`/`cpu` cgroup controllers delegated to your user session
    (the default on current distributions). Where that is missing —
    macOS, Windows, WSL without systemd, a session without a user
    manager — raioz warns and starts the service without a cap. Containers
    a host `command:` launches on its own (`make start` running
    `docker compose up`) live in Docker's cgroup, outside the scope.

## Network config

Pin the Docker network raioz manages. Omit to let raioz derive the
name (`{workspace}-net` or `{project}-net`) and let Docker pick any
subnet.

### String shorthand

```yaml
network: my-existing-net
```

### Full object

```yaml
network:
  name: acme-net              # override the derived network name
  subnet: 172.28.0.0/16       # pin subnet so containers get deterministic IPs
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `name` | string | `{workspace}-net` or `{project}-net` | Network name. Useful when joining an external network managed outside raioz. |
| `subnet` | string (CIDR) | Docker auto-assigned | Explicit subnet. Required when using `proxy.ip` or `proxy.publish: false` so container IPs stay deterministic across `up`/`down` cycles. |

---

## Service proxy override

Tell the proxy exactly where to forward traffic for a service, bypassing
auto-detection. Populated from `services.<n>.proxy:` in `raioz.yaml`. The
field is polymorphic (bool | object), like `network:` / `publish:`.

```yaml
services:
  keycloak:
    path: ./keycloak
    command: make start       # launches its own compose stack
    stop: make stop
    proxy:
      target: hypixo-keycloak  # container name on the shared network
      port: 8080
  prometheus:
    path: ./prometheus
    command: docker compose -f prometheus/docker-compose.yml up -d
    proxy: false               # host-net, no UI — skip the HTTPS route
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `target` | string | auto-detected | DNS name or IP the proxy should `reverse_proxy` to. Use a container name on the shared network, or `host.docker.internal` to reach a host-running service. |
| `port` | int | auto-detected | Port on `target` to dial. |

Needed when `command:` launches a compose stack whose containers raioz
can't introspect. Without the override, raioz classifies the service as
"host" and the proxy ends up pointing at `host.docker.internal` with no
port.

**Opt-out (`proxy: false`).** Services get an `https://<name>.<domain>`
route by default. For a host-net service with no UI (Prometheus,
node-exporter, exporters/sidecars) that route is dead and misleading —
the proxy can't reach a host-net target. Set `proxy: false` and raioz
creates no route for it, keeping `raioz status` honest. This is the
symmetric counterpart to a dependency's opt-**in** `routing:`. Absence
of `proxy:` keeps the default (routed).

### Launcher-pattern container wait

When `command:` is a launcher (a script that detaches a container or
daemon and exits 0 quickly — for example `make dev-docker` invoking
`docker compose up -d --build`), raioz used to report "ready" the
instant the launcher returned. For a first-time build that can leave
"ready" claimed while the container is still being built. ADR-025
fixes this:

- On `raioz up`, if `proxy.target:` points at a container name (not
  `host.docker.internal` or an IP/FQDN), raioz polls Docker for that
  container after the launcher exits. The user sees `Waiting for
  launcher container 'X' to appear (up to <T>)...` and a
  `Launcher container 'X' ready` confirmation. On timeout, raioz
  warns and continues; the run is not aborted.
- On `raioz down`, if the container hasn't appeared yet (build still
  running), raioz waits before invoking `stop:` so the build doesn't
  finish post-stop and leave an orphan.

Tunable via `RAIOZ_LAUNCHER_TIMEOUT` (up-time) and
`RAIOZ_LAUNCHER_DRAIN_TIMEOUT` (down-time) — see [Environment
variables (read by raioz)](#environment-variables-read-by-raioz)
for defaults and the malformed-value behavior.

Skipped automatically when `proxy.target:` is empty or
host-shaped (a dotted name, IP literal, `localhost`, or
`host.docker.internal`) — there's no container to wait for.

---

## Routing config

Per-service proxy routing behavior. Only relevant when `proxy` is enabled.

```yaml
routing:
  ws: true       # WebSocket support
  stream: true   # SSE / streaming responses
  grpc: true     # gRPC (h2c proxying)
  tunnel: true   # Expose via tunnel (cloudflared/bore)
```

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `ws` | bool | `false` | Enable WebSocket proxying. |
| `stream` | bool | `false` | Enable SSE / streaming response support. |
| `grpc` | bool | `false` | Enable gRPC (HTTP/2 cleartext) proxying. |
| `tunnel` | bool | `false` | Mark service for tunnel exposure. |

---

## Watch config

The `watch` field controls file watching and auto-restart.

| Value | Behavior |
|-------|----------|
| `false` (default) | No watching. Service runs once. |
| `true` | Raioz watches files and restarts the service on changes (debounced 500ms). |
| `"native"` | Service has its own hot-reload (e.g., Next.js, Vite). Raioz streams logs but doesn't restart. |

---

## Dev config

Allows promoting a dependency to local development code.

```yaml
dependencies:
  auth:
    image: org/auth:latest
    dev:
      path: ./local-auth    # local directory with source code
```

Activate with: `raioz dev auth ./local-auth`
Revert with: `raioz dev --reset auth`

---

## Pre/post hooks

Run shell commands before or after starting services.

```yaml
# Single command
pre: ./scripts/fetch-secrets.sh
post: rm -f .env.*.tmp

# Multiple commands
pre:
  - ./scripts/fetch-secrets.sh
  - ./scripts/generate-certs.sh
post:
  - rm -f .env.*.tmp
  - echo "Ready"
```

Each entry runs whole, in its own `sh -c` from the project directory, so
`cd sub && ./build.sh`, a variable or a `{ …; }` group work as they do in a
terminal. Nothing carries over from one entry to the next: a `cd` in the
first does not move the second. The first entry that fails stops the list.

> **Path safety (ADR-036 H2):** when a hook entry is path-shaped
> (first token starts with `./`/`../`/`/`), the path must resolve
> inside the project. Bare commands (`make build`,
> `rm -f .env.tmp`) pass through unchanged; shell constructions
> like `bash ./scripts/foo.sh` are not introspected by design.

---

## Zero-config mode

If no `raioz.yaml` exists, `raioz up` auto-detects:
- **Services** from subdirectories (by project files like go.mod, package.json, etc.)
- **Dependencies** from `.env` files (DATABASE_URL → postgres, REDIS_URL → redis)
- **dependsOn** wiring from which service needs which dependency

Generate a config from auto-detection: `raioz init`

---

## Meta-orchestrator (`kind: meta`)

A meta-orchestrator config has no services or dependencies of its own.
Its only job is to delegate `raioz up` / `down` / `status` to N
sibling raioz projects in order. Each sub-project keeps its own
`raioz.yaml`, `.raioz.state.json`, and lifecycle.

```yaml
version: "1"
kind: meta
workspace: acme

projects:
  - path: ./api          # always-on
  - path: ./web          # always-on
  - path: ./gateway
    profiles: [edge, validation]   # opt-in
  - path: ./grafana
    optional: true
    profiles: [ops]

startOrder:               # optional: pin the up order
  - ./api
  - ./web
```

| Field         | Type              | Default | Effect |
|---------------|-------------------|---------|--------|
| `path`        | string (required) | —       | Path to the sub-project, relative to this meta file. |
| `optional`    | bool              | `false` | When true, `raioz up` logs a warning and continues if this sub fails instead of aborting. |
| `profiles`    | string list       | `[]`    | Opt-in tags. Empty = always-on. Non-empty = skipped unless the user passes `--meta-profile` matching one of them. |
| `startOrder`  | string list (top-level) | empty (use declaration order) | Pin which sub-projects come up first. Down runs in reverse. |

### `--meta-profile` flag

Repeatable flag on `raioz up` / `raioz status`. `raioz down` ignores
profiles by design — you cannot strand a sub-project that was started
under a different profile set.

```bash
raioz up                              # only always-on projects
raioz up --meta-profile edge          # always-on + projects tagged `edge`
raioz up --meta-profile edge --meta-profile ops   # union of matches
raioz down                            # tears down everything declared
```

`--meta-profile` is distinct from the service-level `--profile` flag
(which filters services inside a single project); they don't compete.

---

## Router project (`router:`)

Since v0.8 (ADR-037). Replaces the bundled Caddy with a sibling raioz
project that owns workspace edge routing — useful for teams whose
production edge is nginx, HAProxy, Traefik, or Envoy rather than Caddy.

```yaml
version: "1"
workspace: hypixo
kind: meta

router:
  project: ./gateway   # path to another raioz project, relative to this file

projects:
  - path: ./api
  - path: ./web
  - path: ./gateway    # the router MAY also appear in projects:
```

| Field            | Type              | Default | Effect |
|------------------|-------------------|---------|--------|
| `router.project` | string (required) | —       | Path to the sibling raioz project that serves as the workspace edge router. Must contain a `raioz.yaml`. May overlap with an entry in `projects:`. |

When `router:` is declared, `raioz up` (meta only, in v0.8):

1. Brings the router project up **first**, before any consumer. A
   non-zero exit from the router aborts the whole up; there is no
   Caddy fallback.
2. Skips the bundled Caddy on every consumer sub-project. The decision
   surfaces as a single info line per consumer:
   `Using external router project (ADR-037); bundled Caddy skipped.`
3. Tears the router down **last** on `raioz down`, after every
   consumer has stopped.

The contract between raioz and the router project is intentionally
minimal in V1: the router owns its own templates / configuration
files. There is no auto-generated routing config and no service-
discovery contract — that surface is deferred to V2 once a second
concrete case justifies the design.

### `--router-off`

`raioz up --router-off` bypasses the router phase for a single run.
The bundled Caddy comes back up as before v0.8. Useful when debugging
a routing issue in isolation, or when running locally without the
router project checked out. No persistent workspace preference — the
flag applies only to the current invocation.

### Constraints and caveats

- The router path is resolved relative to the meta `raioz.yaml`. It
  may legitimately escape the meta directory (sibling-project rules
  from ADR-008 apply) but never reach a system directory like `/etc`
  or `/root` (path-safety H2).
- Target existence is checked at **up time**, not at parse time.
  Static analyzers and fixtures may reference a router path that
  isn't checked out yet without failing the loader.
- The router project gets the normal `raioz up` lifecycle for its
  own contents (services, dependencies, hooks). Don't put `proxy:
  <domain>` in the router project's own raioz.yaml — it IS the proxy,
  not a service behind one.
- A `proxy:` block in a consumer sub-yaml is informational under
  `router:`. The router project owns routing; consumer `proxy:` fields
  are ignored. V2 may consume them as inputs to label-based discovery.

---

## Docker resource naming

Service containers use a per-project name; dependencies in a workspace
are shared across sibling projects (so sibling projects reuse the same
postgres container instead of one per project).

| Resource | With workspace | Without workspace |
|----------|----------------|-------------------|
| Service container | `{workspace}-{project}-{service}` | `raioz-{project}-{service}` |
| Dependency container | `{workspace}-{dep}` (shared) | `raioz-{project}-{dep}` |
| Network | `{workspace}-net` | `raioz-{project}-net` |
| Proxy container | `{workspace}-proxy` (shared) | `raioz-proxy-{project}` |

Shared dependencies survive individual `raioz down` calls while any
sibling project still runs in the workspace. The last project to leave
the workspace tears them down.

Override the dependency container name with `dependencies.<n>.name`
when external tooling expects a specific literal name.

### Labels

Every raioz-managed container carries these labels so `raioz down` can
sweep by label instead of name prefix:

| Label | Value |
|-------|-------|
| `com.raioz.managed` | `true` |
| `com.raioz.kind` | `service` \| `dependency` \| `proxy` |
| `com.raioz.workspace` | workspace name (when set) |
| `com.raioz.project` | project name (**omitted** on shared deps — that's the signal they outlive any single project) |
| `com.raioz.service` | service / dep / "proxy" name |
| `com.raioz.config` | fingerprint of the configuration it was created with (services built from a Dockerfile and dependencies) |

---

## Environment variables (read by raioz)

These environment variables override raioz defaults. Most have
sensible defaults — set one only when the default doesn't fit
your setup. `raioz doctor` reports the resolved state of the
duration-typed vars and exits non-zero if any are malformed
(ADR-035 / issue 062).

### State and configuration paths

| Var | Default | Effect |
|-----|---------|--------|
| `RAIOZ_HOME` | (unset) | Override the runtime state root entirely. Takes precedence over XDG. |
| `XDG_STATE_HOME` | `~/.local/state` | Base for `<XDG>/raioz/` (state). Used when `RAIOZ_HOME` is unset (ADR-022). |
| `XDG_CONFIG_HOME` | `~/.config` | Base for `<XDG>/raioz/` (user prefs). |

### Runtime selection

| Var | Default | Effect |
|-----|---------|--------|
| `RAIOZ_RUNTIME` | `docker` | Container runtime: `docker`, `podman`, or `nerdctl`. |
| `RAIOZ_LANG` | system locale (`LC_ALL` → `LANG`) | UI language. Currently `en` / `es`. |

### Logging

| Var | Default | Effect |
|-----|---------|--------|
| `RAIOZ_LOG_LEVEL` | `off` (`error` in CI) | slog level: `debug`, `info`, `warn`, `error`, `off`. Failures always reach the terminal as a formatted error; the structured line on stderr is opt-in. |
| `RAIOZ_LOG_JSON` | `false` (auto-`true` in CI) | Emit structured JSON logs instead of text. CI detection looks at `CI`, `GITHUB_ACTIONS`, `GITLAB_CI`, `JENKINS_URL`, `TRAVIS`, `CIRCLECI`, `CONTINUOUS_INTEGRATION`. |

### Launcher pattern (ADR-025)

Go duration strings (e.g. `90s`, `2m`). `0s` opts out. Malformed
values warn once and fall back to the default — surfaced by
`raioz doctor` (ADR-035).

| Var | Default | Effect |
|-----|---------|--------|
| `RAIOZ_LAUNCHER_TIMEOUT` | `60s` | Up-time wait for the launcher's container to appear. |
| `RAIOZ_LAUNCHER_DRAIN_TIMEOUT` | `30s` | Down-time wait for an in-progress build to produce the container before invoking `stop:`. |
| `RAIOZ_SIBLING_TIMEOUT` | `10m` | Upper bound on each mode-A sibling spawn (ADR-008). Hung sibling deadlines out with a "set RAIOZ_SIBLING_TIMEOUT higher" hint instead of blocking forever. Issue 072. |
| `RAIOZ_LOCK_STALE_AGE` | `24h` | Age floor before the lock package evicts a held lock as stale. Useful in CI: runners that timeout in 30m and SIGKILL a raioz mid-`up` leave a lock alive until this floor. Reduce to e.g. `30m` in CI to recover faster. |
| `RAIOZ_META_SUB_TIMEOUT` | `5m` | Per-sub-project timeout for `MetaRunner.runSingle` (`kind: meta` orchestrator). A hung sub-up — registry unreachable, prompt for input, infinite-loop launcher — surfaces as a distinct "hung past deadline" error instead of pinning the whole meta workspace until Ctrl+C. Bump for projects with slow builds. Issue 042. |
| `RAIOZ_ROUTER_ASSIGNED_IP` | (computed) | Set BY the meta runner on the router project's sub-up (ADR-037 § Edge IP coordination). Value is `proxy.DefaultProxyIP(workspace_subnet)` — the IP the bundled Caddy would have bound. The router yaml is responsible for consuming this env var so swapping bundled Caddy ↔ router preserves the operator's /etc/hosts. Never set by users. Issue 020. |

Adding a new duration env var? Append it to
`host.KnownDurationEnvs()` so `raioz doctor` picks it up — same
contract as the table above (ADR-035).

### Internal (don't set manually)

These are managed by raioz itself; don't override them.

| Var | Use |
|-----|-----|
| `RAIOZ_SIBLING_STACK` | Recursion cycle detection in mode A sibling spawn (ADR-008). |
| `RAIOZ_CORRELATION_ID` | Request/correlation ID propagated across recursive `raioz up` so audit logs from sibling spawns share an ID. |
| `RAIOZ_ROUTER_ACTIVE` | Set to `1` by the meta runner on consumer sub-ups when `router.project:` is declared (ADR-037). Consumed by the consumer's upcase (`internal/app/upcase/router_env.go`) to suppress the bundled Caddy. Don't set manually unless emulating a meta run for testing. |

---

## Environment variables (injected by raioz)

Raioz injects service discovery env vars automatically:

| Scenario | Example |
|----------|---------|
| Host → container | `POSTGRES_HOST=localhost` |
| Container → container | `POSTGRES_HOST=postgres` |
| With proxy | `API_URL=https://api.acme.localhost` |

Every host service is also started with `RAIOZ_HOST_SERVICE=<project>/<service>`.
The whole process tree inherits it, and it is how `raioz down` and
`raioz restart` tell a process they launched — including a daemon that
detached into its own session — from anything else running in the
service's directory. Nothing the service's `env:` sets overrides it.
