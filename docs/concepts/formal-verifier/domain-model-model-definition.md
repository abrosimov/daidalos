---
note_id: "20261031200000003"
created: 2026-10-31
language: en
type: note
subtype: concept-detail
retention: active
concept: "[[formal-verifier]]"
status: wip
authorship: agent
assistant: claude-fable-5-1
source_refs:
  - "the product specification of formal-verifier, product-specification-model-directory.md and product-specification-model-rules.md (2026-10-31)"
  - "the domain analysis of formal-verifier, domain-analysis-model-walkthrough.md (2026-10-31)"
fpf_patterns: []
---
# Domain model — Model Definition context

This facet of [[domain-model]] models the core context that sets the
standard ([[D-003-the-tool-works-on-a-directory-and-sets-its-standard]]):
one aggregate, Model, whose root is the Manifest. The product reads it and
never writes it ([[INV-00011-a-judged-run-writes-only-under-the-scratch-directory]]);
people change it by editing `manifest.txtpb`. Validation, listing and copying
the template are the context's commands. Terms are those of
[[domain-model-glossary]].

## Aggregate: Model (root: Manifest)

**Identity.** The model directory's path within the mount; one manifest per
directory. **Consistency boundary.** The manifest, the files it names, and
the facts read from those files at validation (configuration facts, PlusCal
algorithms, module references, anchors). Every rule below can be decided
from inside this boundary plus the image's registry.

```mermaid
classDiagram
  class Manifest {
    <<aggregate root>>
    ModelName name
    ModelStatus status
    Qualification qualification
    Assumption[] assumptions
    NoteReference[] notes
    LibraryName[] libraries
    SourceDependency[] deps
    CounterexamplePolicy policy
    Construct[] constructs
    ModuleDeclaration[] modules
  }
  class Check {
    <<entity>>
    CheckId id
    Tool tool
    Mode mode
    path module
    ConfigurationRef config
    ExpectedOutcome expect
    Claim claim
    string[] constructs
    NoteReference[] notes
    DeadlockReason deadlockReason
    SimulateOptions simulate
    ApalacheOptions apalache
    bool dumpDot
    ResourceLimits limits
  }
  class ExpectedOutcome {
    <<value object>>
  }
  class HoldingOutcome {
    <<value object>>
    HoldingClass outcomeClass
  }
  class ViolationOutcome {
    <<value object>>
    ViolationClass outcomeClass
    string violates
    Kind kind
  }
  class ModuleDeclaration {
    <<value object>>
    path
    bool pluscal
  }
  class CounterexamplePolicy {
    <<enumeration>>
    KEPT_BYTE_FOR_BYTE
    KEPT_CANONICAL
    RECORD_AND_DIGEST
    DERIVED
  }
  class ConfigurationFacts {
    <<value object>>
    invariants
    properties
    checkDeadlock
    symmetry
  }
  class DirectoryListing {
    <<value object>>
    paths
  }
  class Anchor {
    <<value object>>
    slug
    relation
    reference
  }
  Manifest "1" *-- "1..*" Check
  Manifest "1" *-- "1..*" ModuleDeclaration
  Manifest "1" *-- "0..1" CounterexamplePolicy
  Manifest ..> DirectoryListing : validated against
  Manifest ..> Anchor : carries in comments
  Check "1" *-- "1" ExpectedOutcome
  ExpectedOutcome <|-- HoldingOutcome
  ExpectedOutcome <|-- ViolationOutcome
  Check ..> ConfigurationFacts : TLC only
```

Seven value-object kinds sit inside a check, but only the Check is an
entity: it has an identity (CheckId) that records, kept counterexamples and
anchors refer to ([[INV-00024-check-ids-are-unique-and-stable]]). Whether a
holding outcome or a violation is expected is one value with two variants
([[D-036-an-expected-outcome-is-a-holding-outcome-or-a-violation]]). A
module declaration carries no role
([[D-037-a-module-declaration-carries-a-path-and-the-pluscal-flag-only]]).
Which option fields a check may carry is fixed by its tool and mode
([[D-038-a-check-carries-exactly-the-options-of-its-tool-and-mode]]).

### Invariants

Predicates are in each note's `predicate`; this table only places them.

| ID | Invariant | Severity |
|---|---|---|
| INV-00003 | [[INV-00003-every-check-declares-exactly-one-expected-outcome]] | critical |
| INV-00004 | [[INV-00004-an-expected-violation-names-a-property-its-run-checks]] | critical |
| INV-00005 | [[INV-00005-an-expected-violation-is-identifiable-from-the-tools-report]] | critical |
| INV-00014 | [[INV-00014-a-model-with-an-expected-violation-declares-its-counterexample-policy]] | high |
| INV-00015 | [[INV-00015-a-held-model-carries-no-evidences-anchor-and-reports-as-held]] (anchor half) | high |
| INV-00017 | [[INV-00017-the-manifest-and-the-directory-name-the-same-files]] | high |
| INV-00021 | [[INV-00021-every-module-reference-resolves-to-exactly-one-source]] | high |
| INV-00023 | [[INV-00023-every-declared-construct-is-established-by-a-holding-check]] | medium |
| INV-00024 | [[INV-00024-check-ids-are-unique-and-stable]] | medium |
| INV-00025 | [[INV-00025-deadlock-checking-is-off-only-with-a-stated-reason]] | high |
| INV-00026 | [[INV-00026-a-check-is-well-formed-for-its-tool-and-mode]] | critical |
| INV-00027 | [[INV-00027-symmetry-is-not-combined-with-a-liveness-property]] | high |
| INV-00028 | [[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]] | high |
| INV-00029 | [[INV-00029-anchor-slugs-are-well-formed-and-unique-within-the-mount]] | medium |

Rules R1 to R31 of [[product-specification-model-rules]] that are
**checked** and need no model run are these invariants, plus three that are
schema facts rather than invariants: R1 (one manifest, valid against its
schema; [[REQ-00029-the-manifest-schema-is-versioned-and-strict]]), R4
(every module parses, a finding produced by running SANY in validation) and
R29 (status is one of two values, enforced by the enum).

### Commands

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| CopyTemplate | Petra | the target directory is inside the mount and writable; it holds none of the files the template would write (DM-13 of [[domain-model]]) | the template's files exist in the target, owned as [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]] requires; nothing else changed | TemplateCopied |
| ChangeManifest | Mira (outside the image, an edit and a commit) | — (a human edit; the product sees only its result) | the manifest differs; if `status` changed, the model's status is the new one | ModelStatusChanged when `status` changed |
| ValidateDirectory | Mira, Otto, Petra | the working directory is inside the mount; the image's registry is readable | a ValidationReport lists every finding with rule id and location, not only the first ([[REQ-00017-validate-a-model-directory]]); nothing in the mount changes outside `.build/` | DirectoryValidated |
| ListChecks | Otto, Mira | the manifest parses against its schema | the checks the patterns select, in manifest order, each with id, tool, mode, expected outcome, kind, claim and the model's status ([[REQ-00018-list-the-declared-checks]]) | — (a query) |

`ValidateDirectory` evaluates INV-00003, 00004, 00005, 00014, 00015 (anchor
half), 00017, 00021, 00023, 00024, 00025, 00026, 00027, 00028 and 00029, and
R4 by parsing every module. A manifest that does not parse yields one R1
finding and no others, since nothing else can be read.

### Domain events

| Event | Triggered by | Fields |
|---|---|---|
| TemplateCopied | CopyTemplate | target path, template version (the image's version), files written |
| ModelStatusChanged | ChangeManifest | model, previous status, new status |
| DirectoryValidated | ValidateDirectory | model, schema version, findings (rule id, path, field or line, message), image version |

### State machines

**Model status** ([[D-019-held-and-active-are-declared-per-model]]):
nothing a run does changes it.

```mermaid
stateDiagram-v2
  [*] --> Held : manifest created with HELD
  [*] --> Active : manifest created with ACTIVE
  Held --> Active : ChangeManifest (status ACTIVE)
  Active --> Held : ChangeManifest (status HELD)
  Held --> [*] : model directory removed
  Active --> [*] : model directory removed
```

**Validity of one manifest content.** Validity is a property of a content,
not a stored state; the diagram shows how a content is classified.

```mermaid
stateDiagram-v2
  [*] --> Unread
  Unread --> Unparsable : schema refuses (R1)
  Unread --> Parsed : reads into the generated type
  Parsed --> Invalid : one or more findings
  Parsed --> Valid : no finding
  Unparsable --> [*]
  Invalid --> [*]
  Valid --> [*]
```

A JudgedRun starts only on a `Valid` content
([[D-040-a-judged-run-starts-only-on-a-valid-model-and-runs-on-a-snapshot]]).

## The template

The template is a Model, not a context of its own: a model directory this
repository ships in the image, that validates with no finding and whose
every check passes in the image of the same release
([[REQ-00023-ship-a-template-model-directory]]). What it must contain
follows from the model: at least one check per tool and mode that has an
admissible outcome (TLC `COVERAGE` has none until
[[OQ-004-how-a-judged-coverage-check-treats-actions-disabled-by-design]] is
answered; an Apalache `SIMULATE` check waits on risk R8 of
[[domain-model]]), one contrast and one witness, a translation check for
its PlusCal module ([[INV-00028-the-pluscal-flag-matches-the-module-and-is-checked]]),
and a counterexample policy, since it expects violations.

## Evidence

- Rules and fields: [[product-specification-model-rules]] and
  [[product-specification-model-directory]], as corrected by the decisions
  each row links.
- Real models walked against the same fields:
  [[domain-analysis-model-walkthrough]].
