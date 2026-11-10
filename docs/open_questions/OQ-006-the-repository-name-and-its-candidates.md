---
note_id: "20261110120000106"
created: 2026-11-10
language: en
type: note
subtype: open-question
retention: active
aliases:
  - "OQ-006"
status: resolved
resolved_by: "[[D-050-the-repository-is-called-daidalos]]"
supersedes:
  - "[[OQ-001-the-repository-name]]"
blocks:
  - "[[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]"
  - "[[D-045-every-schema-package-carries-the-suffix-v0-and-the-image-starts-at-0-1-0]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-006: What the repository is called

**Question.** What is the public name of the repository, which also names
the image (`ghcr.io/abrosimov/<name>`) and the schema packages
(`<name>.model.v0` and the others of
[[D-047-one-protobuf-family-carries-traces-evidence-vectors-and-journals]])?

**Why this note replaces [[OQ-001-the-repository-name]].** The owner has
named a candidate of his own, `daidalos`, and the landed question could not
take it. The working name stays `formal-verifier` until the owner decides;
`<name>` marks every place the answer changes. The question is not closed
until the owner says so.

**What will resolve it.** The owner's choice, recorded as a decision before
the remote repository is created
([[D-041-the-default-branch-is-master-and-work-lands-on-it-until-a-remote-exists]]).

**Options.**

| Option | What a user would type | For | Against |
|---|---|---|---|
| `daidalos` (Δαίδαλος, the craftsman) — the owner's candidate | `docker run ghcr.io/abrosimov/daidalos:0.1.0 check '*'` | the owner's own pick; fits the family of Greek names (kadmos, nomos, lynkeus, katoptron, ariadne); on GitHub the name is taken only by small projects (the owner's check) | a well-known name with many small namesakes, so the image name alone does not find the project |
| `basanos` (βάσανος, the touchstone) — OQ-001's recommendation | `ghcr.io/abrosimov/basanos` | names what the tool adds over the bundled tools: trying each check against its declared outcome | a small unrelated project `Jebel-Quant/basanos` exists (2026-10-31) |
| `elenchos` (ἔλεγχος, refutation) | `ghcr.io/abrosimov/elenchos` | the counterexample is the method's core | harder to spell; a small project `jonathan-hellwig/Elenchos` exists |
| `formal-verifier` (the working name) | `ghcr.io/abrosimov/formal-verifier` | says what it is without explanation | generic; verifies nothing itself and says nothing of the standard |

**Recommendation.** The owner's candidate, `daidalos`, unless the owner
prefers one of the others; the choice is the owner's alone.
