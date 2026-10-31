---
note_id: "20261031200300035"
created: 2026-10-31
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-035"
status: proposed
supersedes: []
superseded_by: []
authorship: agent
assistant: claude-fable-5-1
---
# D-035: The first product's domain is four bounded contexts, three of them packages of one binary

## Decision

- The domain of the first product is modelled as four bounded contexts:
  Model Definition (core), Judging (core), Tool Execution (supporting) and
  Toolchain Supply (supporting), with the aggregates and relations of
  [[domain-model]].
- Model Definition, Judging and Tool Execution are packages of the one
  entrypoint binary of
  [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]] and talk
  by in-process calls; Toolchain Supply is the build pipeline.
- The manifest schema belongs to Model Definition, the run-record schema to
  Judging, the pins and registry schemas to Toolchain Supply; each is a
  Published Language the later CLI reads unchanged.
- Domain events are facts written to standard error, the run record or the
  release notes; no event bus, queue or store.

## Rationale

The analysis' language splits in three places: "run" and "outcome" are an
exit status in a pass-through and a class with property names in a judged
run; the manifest is a declaration people edit, the record a result a
program writes; pins and releases have a build-time lifecycle no run
shares ([[domain-analysis-discovery-model]]). One context per language keeps
each word with one meaning; keeping three in one binary keeps the
deployable as small as [[D-013-the-first-product-is-the-image-the-template-and-the-rules]]
needs. Rivals considered: one context (mixes the two meanings of "outcome");
two contexts, standard and runtime (puts build-time pins into the run-time
model); five, with the outcome reader as its own context (the reader has no
language of its own; it is Judging's anti-corruption layer). The weighing is
in the verification section of [[domain-model]]. What would overturn it: a
second deployable that runs checks without the entrypoint, which would make
Tool Execution's interface a process boundary; the contexts would stand.

## Consequences

- [[domain-model]] and its facets are written to this structure; the
  system design bridge is [[domain-model-bridge]].
- The implementation planner may map each context to a Go package tree; the
  later CLI reuses Model Definition and Judging and replaces Tool
  Execution's container specifics.

## Sources

- [[domain-analysis-discovery-model]] (entities, events, commands, actors).
- [[domain-analysis-verifier-behaviour]] (exit-code schemes per tool).
