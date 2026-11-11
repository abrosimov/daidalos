---
note_id: "20261031150000201"
created: 2026-10-31
language: en
type: note
subtype: open-question
retention: buried
aliases:
  - "OQ-001"
status: superseded
superseded_by:
  - "[[OQ-006-the-repository-name-and-its-candidates]]"
blocks:
  - "[[D-015-one-text-protobuf-manifest-per-model-directory]]"
  - "[[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]"
authorship: agent
assistant: claude-fable-5-1
---
# OQ-001: What the repository is called

**Question.** What is the public name of the repository, which also names the
image (`ghcr.io/abrosimov/<name>`) and the schema package
(`<name>.model.v1`)?

**What will resolve it.** The owner's choice, recorded as a decision. Until
then the working name is `formal-verifier` and the specification writes
`<name>` where the answer changes it.

**Options.**

| Option | What a user would type | For | Against |
|---|---|---|---|
| `basanos` (βάσανος, the touchstone that tells true gold by rubbing) | `docker run ghcr.io/abrosimov/basanos:0.1.0 check '*'` | a model is tried against the outcome it declares, which is what a touchstone does; fits the owner's Greek names (kadmos, nomos, lynkeus, katoptron, ariadne) | a small unrelated GitHub project `Jebel-Quant/basanos` exists (19 stars, 2026-10-31) |
| `elenchos` (ἔλεγχος, refutation by cross-examination) | `ghcr.io/abrosimov/elenchos` | the counterexample is the method's core; contrasts and findings are refutations | harder to spell for outside users; a small project `jonathan-hellwig/Elenchos` exists |
| `formal-verifier` (the working name) | `ghcr.io/abrosimov/formal-verifier` | says what it is to Petra the outside adopter without explanation | generic; it verifies nothing by itself — the tools do — and says nothing of the standard |

**Recommendation.** `basanos`: it names what the tool adds over the bundled
tools — trying each check against its declared outcome — and keeps the
family of names; the existing project is in another field and small.

## Answered so far
