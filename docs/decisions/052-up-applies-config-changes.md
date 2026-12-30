# ADR-052: `up` relaunches what runs with another configuration

- **Status:** Accepted
- **Date:** 2026-12-30

## Context

`raioz up` reused whatever was already running without looking at how it
had been started. Editing a port, an env file or an image tag and running
`up` again exited 0, said nothing and changed nothing. The state on disk
did move on, so a later `restart` of one service left the rest pointing at
its old address.

Compose services never had the problem: `docker compose up -d` compares by
itself. The gap was in what raioz starts on its own: host processes,
Dockerfile services and dependencies.

## Decision

`up` relaunches an entry when its configuration differs from the one it is
running with, and only that entry.

- **The running thing carries its configuration.** `internal/fingerprint`
  reduces it to a short string. A container has it in the
  `com.raioz.config` label; a host process, in `hostConfigs` of
  `.raioz.state.json`, written together with its PID
  (`LocalState.SetHostPID` / `DropHostPID`).
- **What counts** is decided in one place,
  `upcase/config_fingerprint.go`: runtime, command, path, ports, network,
  `dependsOn`, `env`, the content of env files and of a dependency's
  compose files, image, volumes. Source code does not count, nor does
  `stop:`, nor anything that only affects the proxy.
- **Discovery variables are compared one by one**, and only when both sides
  have them. Every service receives the address of every other, so a new
  dependency must not restart the whole stack, nor `up --only`.
- **No record means no change.** What an older raioz started is left alone,
  so upgrading restarts nothing. The fingerprint has a scheme number for
  the same reason: bump it when the inputs change.
- **A shared dependency somebody else is using is never replaced.** `up`
  warns and points at `restart --force-recreate`. The same applies when its
  data lives in a volume named after another project.
- **Order.** Whatever holds a port that now belongs to another entry stops
  before anything starts (`vacatePorts`), so two entries can trade ports. A
  Dockerfile service is built before its container is removed: a failed
  build leaves the old one serving.
- **A dependency keeps its volumes**, anonymous ones included, because
  compose recreates it in place.

A new runner that creates containers must stamp the label through
`withConfigLabel` and ask `mustReplace` before reusing one.

## Consequences

### Positive

- Editing `raioz.yaml` or an env file and running `up` is enough.
- Moving one address relaunches the services that were given it.
- A service that changes runtime no longer leaves its old process or
  container behind.

### Negative

- Whoever adds an input to a runner has to add it to the fingerprint, or
  changing it goes unnoticed again.
- raioz cannot know which addresses a service uses, so one moving
  relaunches every service that was given it, even those that ignore it.
- Two host processes trade ports only on Linux, where raioz can read who
  holds a port. Elsewhere the port is reported as taken, as before.

### Neutral

- A resource cap still reaches a running container in place; taking it away
  recreates the container.

## Not covered

- The same tag pointing at a newer image, and changes in code or in a
  Dockerfile: `raioz restart --force-recreate`, or `watch: true`.
- Variables a host process inherits from the shell.
- Entries deleted from `raioz.yaml`: they keep running until `down`.

## Alternatives considered

- **Only warn.** Leaves the user to find out what to restart, and in which
  order.
- **Always relaunch everything.** Simple, and loses the warm stack that
  makes a repeated `up` cheap.
- **Compare against `raioz.root.json`.** It describes the last `up`, not
  what each thing was started with: a failed or partial run makes the two
  differ.
