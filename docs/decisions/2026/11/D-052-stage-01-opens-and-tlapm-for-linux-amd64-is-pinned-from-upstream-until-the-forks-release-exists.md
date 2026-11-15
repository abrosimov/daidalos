---
note_id: "20261115170000052"
created: 2026-11-15
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-052"
status: accepted
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-052: Stage 01 opens, and tlapm for `linux/amd64` is pinned from upstream's build until the fork's release exists

## Decision

- [[stage-01-the-wrapper]] is open from 2026-11-15 by the owner's word. The
  proposed decisions the stage rests on —
  [[D-016-the-manifest-lists-paths-and-two-directories-are-reserved]],
  [[D-023-tools-are-pinned-in-one-file-and-mirrored]],
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]],
  [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]],
  [[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]],
  [[D-034-the-registry-states-which-tools-each-library-serves]] and
  [[D-035-the-first-products-domain-is-four-bounded-contexts]] — are
  accepted as written; their frontmatter records it. The stage needs no
  spike, so its entry work is complete with this decision.
- In Stages 01 to 03 the tlapm pin names the build `tlaplus/tlapm` serves
  for `x86_64-linux-gnu` under its moving tag `1.6.0-pre` at the time of
  pinning, by source commit and sha256 as D-030 requires. The fork of
  [[D-043-tlaps-for-linux-arm64-is-built-from-a-fork-of-tlapm-and-the-changes-go-upstream]]
  is not a prerequisite of Stage 01. Its release becomes the source of
  both Linux archives at [[stage-04-the-release]], through
  [[WS-00023-tlaps-for-linux-arm64-from-the-fork]]; D-043 is otherwise
  unchanged.
- A pin on a rolling build whose bytes have moved before the mirror of
  D-023 exists is refreshed to the build upstream serves at the time of
  pinning. The first-pin values D-030 names are those of 2026-10-30; from
  its landing, the pins file of
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]] is the
  authority for every pin.
- Two landed texts are read with this decision: the second entry-work item
  of [[stage-01-the-wrapper]] (the owner's fork exists with its release)
  and the third "Done when" item of
  [[WS-00001-pins-and-library-registry-schemas-with-the-first-pins]] (the
  tlapm entry names a commit of the fork). Both are deferred to
  [[stage-04-the-release]].
- `<name>` is `daidalos` ([[D-050-the-repository-is-called-daidalos]]) in
  every package, file and label Stage 01 creates.

## Rationale

The owner's word: Stage 01 starts now; the upstream pre-release serves the
build the image needs; a rolling build means the pin's hash is refreshed
each time. The fork exists for the `linux/arm64` build, which Stage 04
delivers and Stage 01 does not, so waiting for its first green release
would hold the stage for a platform the stage does not ship. The owner's
recollection that the pre-release carries the arm64 build holds for macOS
only: the release has no Linux arm64 asset (Sources), so D-043 stands for
Stage 04 as the owner's check of 2026-11-04 already found. Rivals
considered: create the fork first and take the amd64 archive from its
release too (D-043's reading; delays Stage 01 for no gain on amd64); pin
the bytes of 2026-10-30 that D-030 names (upstream no longer serves them
and the mirror arrives only at Stage 04). What would overturn it: the
fork's release landing before WS-00001 pins tlapm, in which case D-043's
reading applies at once.

## Consequences

- The seven decisions named above carry `status: accepted`; the stage note
  carries `status: in-progress`. The stage's body is landed and is not
  edited.
- WS-00001 may start. Its tlapm entry names upstream commit
  `ff40755301b84455d368f9f8b13fe9fdb0bc9407` and the sha256 of the archive
  that commit's run uploaded, unless the bytes have moved again by the time
  the entry is written, in which case the entry names what upstream then
  serves. The mirror field exists and stays empty until
  [[WS-00024-the-mirror-of-pinned-artefacts]].
- [[WS-00002-the-linux-amd64-image-and-the-taskfile]] reads the tlapm
  archive from upstream; the Isabelle-install observation and the
  `--strict` refusal it records are unchanged.
- The tla2tools pin follows the same rule, which answers the plan's gap on
  D-030 in [[plan]].
- [[WS-00022-spike-z3-4-8-9-on-aarch64]] and WS-00023 are unchanged; the
  fork is created for them, beside the stage.

## Sources

- The owner's words of 2026-11-15 in this session (Russian; rendered here
  in English): "Stage 01 should be started"; "about tlapm — I believe I said
  that the 1.6.0 pre-release, or whichever is latest, already has the
  builds we need for the different architectures"; "rolling means we
  refresh the pin's hash every time, nothing to be done about it".
- GitHub API `repos/tlaplus/tlapm/releases/tags/1.6.0-pre`, fetched
  2026-11-15: pre-release, target `main`, published 2026-11-10T23:36:27Z;
  assets `tlapm-1.6.0-pre-arm64-darwin.tar.gz` (sha256
  `76c2b7871fce30f26543e432d0e2cff506450fc90f70d18f7a032cf05a614a16`,
  updated 2026-11-10T23:36:26Z) and
  `tlapm-1.6.0-pre-x86_64-linux-gnu.tar.gz` (sha256
  `99db29f119cb6f43ffed653b212ba2d005e5bf8e242c53468876cb0d08da6bcc`,
  updated 2026-11-10T23:31:04Z); no Linux arm64 asset. The assets D-043
  recorded on 2026-11-10 are no longer served.
- GitHub API `repos/tlaplus/tlapm/git/ref/tags/1.6.0-pre`, fetched
  2026-11-15: commit `ff40755301b84455d368f9f8b13fe9fdb0bc9407`, the head
  of `main` as of 2026-11-10T23:22:30Z.
- `apme` `master`, `docs/roadmaps/*/stages/*.md`, read 2026-11-15: an open
  stage carries `status: in-progress`.
