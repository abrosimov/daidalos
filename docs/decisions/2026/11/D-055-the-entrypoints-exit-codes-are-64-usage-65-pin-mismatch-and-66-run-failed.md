---
note_id: "20261117210000055"
created: 2026-11-17
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-055"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-055: The entrypoint's exit codes are 64 (usage), 65 (pin mismatch) and 66 (run failed), and every tool runs with its home under `.build/home`

## Decision

- The entrypoint's own exit codes, in the range 64 to 74 that
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] reserves:

| Code | Meaning |
|---|---|
| 64 | usage: no verifier named, or an unknown verifier or option; no tool started |
| 65 | pin mismatch: a file the verifier needs is missing or not as pinned |
| 66 | run failed: the run could not be prepared, or the tool could not be started or awaited |

  A pass-through run exits with the tool's own status, or 128 plus the
  signal number when a signal ended the tool. Codes 67 to 74 are free for
  the manifest-driven commands of [[stage-02-the-standard]] and
  [[stage-03-the-judge]] (invalid manifest, judged run failed). The table is
  one Go value that the help output and the test of
  [[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]]
  both read.
- A pins or registry file that cannot be read is a run failure (66); only
  the check of the artefacts against their pins gives 65.
- The entrypoint switches its own identity to the working directory's owner
  when it starts as uid 0, before it creates anything, so `.build/` and
  every file a tool writes belong to the owner. It needs no passwd entry.
- Every tool gets `HOME=<scratch>/home` and
  `ISABELLE_HOME_USER=<scratch>/home/.isabelle`, created in advance and
  overriding the caller's values; they persist between runs, while the
  per-run `java.io.tmpdir` under `<scratch>/tmp/` is removed after the run.
  They are not defaults of
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] and do not
  appear in the tools report's default table.
- A read-only mount is detected by `EROFS` when `.build/` is laid out; the
  scratch directory then moves to a temporary directory outside the mount
  and is removed after the run. Any other failure to create the scratch
  directory exits 66 naming the path.
- On a usage error the usage goes to stdout and the error line to stderr;
  `--help` exits 0; a tool's non-zero exit prints nothing of the
  entrypoint's own.

## Rationale

64 matches `EX_USAGE` of BSD's `sysexits`, which readers of exit codes
already know; the range 64 to 74 is free of every code the bundled tools,
the JVM launcher and the container runtime use. Switching the whole process
rather than giving the child a credential is the only way `.build/` itself
belongs to the owner. Rivals considered: `SysProcAttr.Credential` on the
child alone (leaves `.build/` root-owned); falling back to a temporary
scratch directory on every error (hides a permission defect under
`--user`). What would overturn it: the owner preferring other numbers or
a fallback on `EACCES` as well.

## Consequences

- [[SC-00007-an-unknown-verifier-name-is-refused-with-the-usage-code]],
  [[SC-00008-stopping-the-container-stops-the-tool-and-reports-the-signal]]
  and [[SC-00009-files-a-run-creates-belong-to-the-caller-on-linux]] pass
  against the image; INV-00007 and
  [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]] carry
  tests anchored on their statements and move to `checked`.
- SC-00009 ran inside Docker Desktop's Linux VM on a named volume owned by
  uid 1234 with no passwd entry, not on a Linux host as
  [[WS-00004-process-supervision-file-ownership-and-exit-codes]] asks; the
  run on Linux CI follows when Actions are enabled ([[stage-04-the-release]]).
- Under `docker run -it` the tool's process group is not the terminal's
  foreground group; none of the five tools reads the terminal, so nothing
  is done until one does.
- [[WS-00018-the-check-command-and-the-run-record]] stops a timed-out check
  by signalling the tool's process group, which this stream created.

## Sources

- The executing agent's runs of 2026-11-17: `go test -count=1 ./...` on
  macOS and, as root in the pinned `golang:1.27.4-trixie` image, on Linux,
  including the orphan-reaping and uid-switch tests; `task image:test` with
  eleven image tests passing; SC-00007 failing against the previous image
  with exit 80 and SC-00009 failing there with `.tlacache` owned by `0:0`;
  `docker top` showing `java` leading its own process group under the new
  entrypoint.
- `sysexits.h` (BSD), `EX_USAGE = 64`.
