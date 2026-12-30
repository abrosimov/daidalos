---
note_id: "20261230190000087"
created: 2026-12-30
language: en
type: meta
subtype: decision
retention: active
aliases:
  - "D-087"
status: accepted
supersedes: []
superseded_by: []
anchored_by:
  - "keep-the-native-document-of-a-kept-trace"
  - "the-native-document-is-kept-byte-for-byte"
  - "a-kept-trace-its-native-document-does-not-give-is-refused"
authorship: agent
assistant: claude-opus-5-6
---
# D-087: The native document of a kept trace is kept beside it, and the trace is derived from it

## Decision

- The document a tool wrote its trace in is kept in the repository, byte for
  byte, beside the kept counterexample converted from it, and is committed
  with it. This replaces the clause of
  [[D-071-evidence-is-kept-by-approval-state-in-approved-and-unreviewed]]
  that leaves the native bytes in the scratch directory; every other point
  of D-071 stands.
- The files, next to `<check id>.json` in the same directory:

| Tool | Native document | File |
|---|---|---|
| TLC | standard output under `-tool` | `<check id>.native.tlc.txt` |
| Apalache, Quint | the Informal Trace Format file | `<check id>.native.itf.json` |

- TLC's document is its `-tool` output, not `-dumpTrace json`: the kept trace
  is converted from the former
  ([[D-064-a-vector-unrolls-a-lasso-once-and-converters-are-pinned-by-vector-sets-read-through-a-conformance-package]]),
  and the dump does not tell a model value from a string. The enum value for
  the dump is withdrawn and its number reserved; no writer ever used it.
- A counterexample written from now on has `revision` 2 and names in `native`
  the format and the sha256 of the document. A trace with no state has no
  native document.
- Whenever a judged run reads a kept counterexample, it reads the native
  document too, checks its digest and converts it again. An absent document,
  another digest, or a conversion whose trace is not equal to the kept one
  refuses the kept file, and the check fails. This holds for Apalache too,
  whose trace is not compared with the run's.
- Two runs are compared as before, by regression key and canonical trace. The
  native documents of two runs are never compared: they carry the times,
  process ids and paths of their run.
- The tool writes both files in the same cases: on `--update-kept`, and for an
  unexpected violation. Validation reports the two files of an orphan once.
- Only revision 2 is read. A counterexample of another revision, or with
  none, is refused: it is deleted and written again from a new run, not
  migrated, since its native document no longer exists.

## Rationale

The kept trace is derived. With only a digest of its source in the repository,
a doubt about a converter cannot be settled once the scratch directory is
gone, and a corrected converter has nothing to convert. Running the check
again does not recover the source for Apalache, which gives another trace on
identical inputs
([[D-065-check-exits-69-when-a-judged-run-fails-and-an-apalache-kept-counterexample-is-compared-by-its-regression-key-only]]).

Rivals considered: the digest alone, as D-071 had it (names bytes nobody
holds); the native document embedded in the counterexample's JSON (escaped,
unreadable by the tool's own viewers); the native document alone, with the
trace converted on every read (no readable difference between two kept
traces, and a converter change would alter the evidence silently).

## Consequences

- A TLC document names paths, the operating system and the JVM of its run. In
  the image these are the container's.
- Every update rewrites the native document, even when the trace is equal.
- `.gitattributes` of the template keeps git from converting line ends in the
  native documents, which would change their digest.
- A check id that ends in `.native.itf` can name the same file as the native
  document of another check. Nothing refuses such an id.
- The directories `approved/` and `unreviewed/` of D-071 are not implemented
  yet; when they are, the native document moves with its counterexample.

## Evidence

- The owner's words of 2026-12-30 (Russian; rendered here in English): that
  the native files are not kept "is bad; we derive from them and keep them",
  and agreement to the four points proposed in answer: keep the original
  beside the counterexample, take TLC's `-tool` output, fill `native` and
  convert again on every check, compare runs structurally as before. Later
  the same day, on files without an original: "let us delete them and run
  again".
