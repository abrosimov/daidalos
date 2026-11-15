---
note_id: "20261031180300027"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-027"
status: accepted
supersedes:
  - "[[D-014-the-image-entrypoint-is-a-small-go-binary]]"
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-027: The entrypoint is a small Go binary that stays the parent of the tool it starts

## Decision

- The image's `ENTRYPOINT` is one statically linked Go binary built from this
  repository, its command line in Kong
  ([[D-001-the-toolchain-is-go-with-kong-and-task]]). Its first argument
  selects a verifier or a manifest-driven command, as D-014 proposed.
- It stays the parent of every tool it starts and is PID 1 of the container.
  It starts the tool in a process group of its own, forwards SIGINT,
  SIGTERM, SIGHUP and SIGQUIT to that group, reaps every child that ends,
  orphans included, and exits with the tool's exit status, or with 128 plus
  the signal number when the tool was killed by a signal. A judged check's
  timeout stops the whole process group.
- Where upstream ships a launcher, the entrypoint runs it as shipped:
  `apalache-mc` for Apalache, and tlapm with Isabelle's own tools. The image
  therefore contains bash; no behaviour of this repository's code depends on
  a shell. tla2tools has no launcher and is started as `java` directly.
- When the container starts as uid 0 and the working directory belongs to
  another uid, the entrypoint switches to that uid and gid before starting
  any tool; when it starts as another uid, it keeps it. Every tool gets
  `HOME`, `ISABELLE_HOME_USER` and `java.io.tmpdir` under the model's scratch
  directory, or under a temporary directory when the mount is read-only.
- Its own exit codes lie outside the codes the bundled tools, the JVM
  launcher and the container runtime use
  ([[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]);
  the range 64 to 74 is free of all of them. The engineers fix the numbers.

## Rationale

D-014 had the binary replace itself with the tool. That keeps the exit
status, but the tool then becomes PID 1, which receives no default action
for a signal it does not handle and inherits orphaned processes; tlapm
starts Zenon, Isabelle, Z3 and LS4, and a judged run needs a parent in any
case to enforce timeouts and read the outcome. D-014 also stated that the
image needs no shell at run time, which is false: `apalache-mc` and
Isabelle's tools are bash scripts. Running upstream's launchers keeps their
JVM flags, heap default and environment across upgrades instead of copying
them into Go. Switching to the directory's owner removes root-owned files on
Linux without asking every caller for `--user`, and on Docker Desktop for
macOS, where ownership is mapped anyway, it changes nothing.

Rivals considered: exec-replace (D-014; loses reaping and signal defaults
for tlapm); relying on `docker run --init` (correctness depends on every
caller remembering a flag); bundling `tini` (one more pinned third-party
binary for what the Go binary does in a few lines); reimplementing
Apalache's launcher in Go (drift on every Apalache upgrade). What would
overturn it: a tool whose behaviour differs when it is not PID 1.

## Consequences

- [[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]] and
  [[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]]
  are this binary's behaviour; the manifest-driven commands of D-014 are
  unchanged.
- The image contains bash, and the specification's statement that "no
  behaviour depends on" a shell in [[product-specification-image]] no longer
  holds for Apalache and TLAPS.
- `JVM_ARGS` reaches Apalache through its launcher; the documented variable
  of [[REQ-00016-set-jvm-options-per-run]] maps onto it.
- D-014 is superseded; its frontmatter names this decision.

## Sources

- `apalache-mc/apalache` main, `src/universal/bin/apalache-mc`, fetched
  2026-10-31: `#!/usr/bin/env bash`, `-Xmx4096m` default, `exec java ...`.
- Isabelle System Manual, <https://isabelle.in.tum.de/doc/system.pdf>, via
  search 2026-10-31: settings and tools are bash scripts;
  `ISABELLE_HOME_USER` under `$USER_HOME`.
- Exit codes of the tools: [[domain-analysis-verifier-behaviour]].
- Docker file sharing on macOS and Linux: sources in
  [[domain-analysis-verifier-behaviour]].
