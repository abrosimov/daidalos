---
note_id: "20261230200000088"
created: 2026-12-30
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-088"
status: accepted
supersedes: []
superseded_by: []
anchored_by:
  - "journal-completeness-over-records"
  - "journal-completeness-is-the-schemas-definition"
authorship: agent
assistant: claude-opus-5-6
---
# D-088: The journal schema fixes no encoding, framing, transport or persistence

## Decision

- Newline-delimited JSON is not the final format of an implementation's
  journal. The clause of
  [[D-085-an-implementation-journal-is-reinstated-as-daidalos-journal-v0-laid-out-from-the-pinax-binding-and-the-nomos-bridge-rules]]
  that makes a journal one `.ndjson` file of canonical JSON lines does not
  apply.
- Six concerns are kept apart, and a choice in one is not a choice in
  another:

| Concern | Question it answers | State |
|---|---|---|
| Protobuf schema | which messages, and which rules hold over them | `daidalos.journal.v0`, as D-085 proposes it |
| Wire encoding | how one message becomes bytes | open |
| Framing | where one message ends and the next begins | open |
| Transport | how messages get from the code under test to what keeps them | open |
| Persistence | where they are kept, in what unit, when one is durable | open |
| Offline processing | what reads them after the run, and what it derives | open |

- The rules of the schema — order by `seq`, completeness, which fields are
  compared — are stated over messages. The schema names no file, line or
  line break; its record message is `Record`, not `Line`.
- Two rules bind whichever choices are made later: a recorded step survives
  the death of the code under test, and a reader recovers every whole record
  before a cut and can tell that the last one is cut.
- What a model checker reads is a product of offline processing. It need not
  be the form the journal is kept in.

## Rationale

Newline-delimited JSON answers encoding and framing at once, and in D-085
persistence too, so that changing one would have changed the schema's rules.
No writer exists yet whose needs could settle any of them. A crash rules out
one enclosing document per run, which is why D-085 chose lines; it does not
rule out other framings, such as a length before each message.

## Consequences

- `Line` is renamed `Record` and its `oneof` `kind`. Field numbers and JSON
  names do not change, and the samples stay byte for byte as they were.
- The samples remain newline-delimited JSON, as a notation for people.
- A command that reads journals is not written until an encoding and a
  framing are chosen. The completeness check is written over a sequence of
  messages without them, and is the one thing daidalos does with a journal.
- Each open row is settled by a decision of its own, from a writer's or a
  reader's needs.
- D-085 stays proposed; this decision does not accept the rest of it.

## Evidence

- The owner's words of 2026-12-30 (Russian; rendered here in English): "I
  would not fix NDJSON as the final format at all now", and the differences
  to preserve: protobuf schema, wire encoding, framing of individual
  messages, transport, persistence, offline processing.
