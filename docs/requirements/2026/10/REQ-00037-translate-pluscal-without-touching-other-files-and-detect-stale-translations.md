---
note_id: "20261031180200037"
created: 2026-10-31
language: en
type: note
subtype: requirement
retention: active
aliases:
  - "REQ-00037"
kind: functional
serves:
  - "[[formal-verifier#Mira the model author]]"
status: proposed
supersedes:
  - "[[REQ-00007-translate-pluscal-and-detect-stale-translations]]"
superseded_by: []
anchored_by: []
authorship: agent
assistant: claude-fable-5-1
---
# REQ-00037 — Translate PlusCal without touching other files, and detect a stale translation

## Need

A PlusCal module whose committed translation lags its algorithm is checked
against the wrong specification. The translator, run plainly, also
overwrites `<Spec>.cfg` and renames the module to `<Spec>.old`
([[domain-analysis-verifier-behaviour]]); the predecessor's third row had
pass-through rewrite the tool's output with a normalisation, which no
longer passes the tool's result through.

## Requirement

The PlusCal verifier translates a module in place and writes no other file
in the model directory; a judged translation check translates a copy and
passes only when the result equals the committed module after one fixed
whitespace normalisation applied to both, showing the difference otherwise.

## Acceptance

| Given | When | Then |
|---|---|---|
| `Counter.tla` whose committed translation is current | Mira runs the judged translation check | it passes and no file changes |
| `Counter.tla` whose algorithm gained a label after the last translation | Mira runs the judged check | it fails, shows the difference, and leaves the committed file unchanged |
| the same stale module, and `Counter.cfg` beside it | Mira runs the PlusCal verifier pass-through | the module is retranslated, `Counter.cfg` is unchanged and no `Counter.old` appears |
| a translation that leaves trailing whitespace | Mira runs the judged check | it passes, because both sides are normalised |
| a module with no algorithm declared `pluscal` in the manifest | Mira validates | validation fails on rule R14 |

## Anchors

- [[REQ-00007-translate-pluscal-and-detect-stale-translations]] (predecessor)
- [[INV-00019-a-committed-pluscal-translation-regenerates-unchanged]]
- [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]]
- `tlaplus/tlaplus` master `090e85c`, `src/pcal/trans.java` (`-noold`,
  `-nocfg`), fetched 2026-10-31.
- nomos `51455e1`, `tla/scripts/check-translations.sh`; untracked
  `tla/idempotent_receiver/IdempotentReceiver.old` in the working copy.
