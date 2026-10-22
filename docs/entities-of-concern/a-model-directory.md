---
note_id: 20261022212002
created: 2026-10-22
language: en
type: note
subtype: entity-of-concern
retention: active
aliases:
  - "EOC-00002"
nature: episteme
reference_scheme: "the repository, the path of the directory and the commit"
status: active
concerned_in:
  - "[[the-layout-and-manifest-standard]]"
  - "[[tla-toolkit]]"
  - "[[migration-of-apme-and-nomos]]"
authorship: agent
assistant: claude
---
# A model directory

**Referent.** One directory holding TLA+ modules, their configurations, a
manifest and kept evidence: the unit daidalos is pointed at. Today apme's
`tla-models/` and each of nomos's `tla/<model>/` are instances.

**Reference scheme.** The repository, the directory's path in it and the
commit; a manifest names the directory it describes by being in it.

**Claim scope.** Claims about what files the directory holds, what the
manifest says about them and whether the two agree. Not claims about what
the modules mean.

## Claims about it live in

- [[the-layout-and-manifest-standard]], [[tla-toolkit]],
  [[migration-of-apme-and-nomos]].
