# Compatibility

What raioz promises not to break within a major version, what it may
change at any time, and where it runs. The promise starts with v1.0.0;
the 0.x series makes none.

"Breaking" means that something listed under
[Covered](#covered) stops working, or starts meaning something else,
for a user who only updated the binary. That needs a new major version.

## Covered

### `raioz.yaml`

- A file with `version: "1"` that loads in 1.0 loads in every 1.x and
  means the same. A file without `version:` is read as `"1"` for the
  whole series.
- Every field in [CONFIG_REFERENCE.md](CONFIG_REFERENCE.md) is covered,
  in project files and in `kind: meta` files.
- New fields are optional, and leaving one out keeps the old behavior.
- An older 1.x binary that meets a newer field ignores it and warns.
- Removing a field, or changing what it means, takes a new schema
  version and at least one minor release that warns first.

### Commands

- Command names, flag names, their short forms and what they do.
- Commands that stop or remove something keep asking first where they
  ask today, and `--yes` or `--force` keep answering for them.
- `raioz down` never stops another project unless the flag says so
  (`--all`, `--all-projects`, `--conflicting`).

### Exit codes

- `0` when the command did what was asked, non-zero when it did not.
- `raioz check`, `raioz ci` and `raioz health` exit non-zero when they
  find a problem. `health` judges what `up` was asked to run: a service
  left out by `--only` or `--profile` is listed and does not count.
- `raioz exec` returns the exit code of the command it ran.

Only zero against non-zero is promised for the rest: no other number
has a meaning of its own.

### JSON output

`status --json`, `list --json`, `compare --json`, `graph --format json`
and `ci`. Existing keys keep their name and type; new keys may appear,
so ignore the ones you do not know.

Only the report goes to stdout. The final error of a command that fails
is text on stderr, so check the exit code before parsing: a command that
fails early leaves stdout empty.

### What a service sees

- The injected `<NAME>_HOST`, `<NAME>_PORT`, `<NAME>_URL` and
  `<NAME>_HTTPS_URL` variables, and how `<NAME>` is derived.
- `https://<hostname>.<domain>` for every routed service.
- The name of an `image:` dependency or a Dockerfile service as a DNS
  name inside the network. For anything a compose file brings up, use
  the `<NAME>_HOST` variable.

### Environment and labels

- The variables under
  [Environment variables (read by raioz)](CONFIG_REFERENCE.md#environment-variables-read-by-raioz),
  except the ones marked internal.
- The `com.raioz.managed`, `com.raioz.workspace`, `com.raioz.project`,
  `com.raioz.service` and `com.raioz.kind` labels, for use in filters
  such as `docker ps --filter label=com.raioz.project=shop`.

### Updating

A newer 1.x reads the state an older one left behind. Updating the
binary does not restart what is running.

## Not covered

- **Text meant for people**: messages, tables, colors, translations,
  log lines and the dashboard layout. Use the JSON output in scripts.
- **Files raioz writes for itself**: everything in
  [STATE.md](STATE.md), the generated compose files and the Caddyfile.
- **Generated names** of containers, networks and volumes. Filter by
  label, or set `name:` when another tool needs a fixed one.
- **Detection**: a new version may recognize a runtime it used to miss.
  Declare `command:` or `compose:` when it has to stay fixed.
- **The default proxy image**, which moves with releases. Pin it with
  `proxy.image`.
- **Going back** to an older binary over the state of a newer one.
- **Go packages**: everything lives under `internal/`.

A fix for a security problem, or for behavior that contradicts the
documentation, can ship in any release even if someone relied on it.
The changelog says so.

## Platforms

| Platform | Level | What backs it |
| -------- | ----- | ------------- |
| Linux, amd64 | Supported | The full test suite and an end-to-end run on every change |
| Linux, arm64 | Builds | Built for every release; the suite does not run on it |
| macOS | Experimental | Compiled on every change, never run by CI |
| Windows | Experimental | Compiled on every change; tests for the OS-sensitive packages only |

| Container runtime | Level | What backs it |
| ----------------- | ----- | ------------- |
| Docker with Compose v2 | Supported | The end-to-end run |
| Podman | Experimental | Checked by hand; not with the proxy on ports 80 and 443 |
| nerdctl | Experimental | Selectable, not checked |

*Supported*: a failure is a bug that blocks a release. *Experimental*:
reports are welcome, but a release does not wait for them and behavior
can change in a minor version. *Builds*: expected to work like its
supported sibling, without a test that proves it.

`proxy.publish: false` and `resources:` on a host service only work on
Linux.

Fixes go into the latest release; older ones do not get their own.
