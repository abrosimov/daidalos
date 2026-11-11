---
note_id: "20261031180200035"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00035"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes: []
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00035 — Report every construct that no holding check establishes

## Need

The manifest adopts apme's constructs, but no rule of
[[product-specification-model-rules]] says what happens when a construct
loses its last holding check. apme's gate fails then; without the rule, a
migrated apme gate would pass where it fails today
([[domain-analysis-model-walkthrough]], gap G4).

## Requirement

Validation reports every declared construct that no check expecting holds
names, and every construct a check names that the manifest does not declare;
a judged run that selects every check fails while such a construct exists.

## Acceptance

| Given | When | Then |
|---|---|---|
| a manifest whose construct `mutual-exclusion` is named only by a contrast | Mira validates | the construct is reported as established by no holding check |
| a check naming the construct `mutex`, which the manifest does not declare | Mira validates | the unknown construct is reported with the check's id |
| the first case | Mira runs `check '*'` | the run fails and the record names the construct |
| a manifest that declares no constructs | Mira validates | no construct finding |

## Anchors

- [[INV-00023-every-declared-construct-is-established-by-a-holding-check]]
- apme `master` `8f3a049`, `tla-models/README.md` ("`verify` fails when ...
  a construct has no check that holds").
