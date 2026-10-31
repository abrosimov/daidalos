---
note_id: "20261031200000005"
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
  - "the domain analysis of formal-verifier, domain-analysis-verifier-behaviour.md (2026-10-31)"
  - "the product specification of formal-verifier, product-specification-image.md and product-specification-libraries.md (2026-10-31)"
  - "abrosimov/apme master 8f3a049, proto/apme/tlamodels/v1/pins.proto"
fpf_patterns: []
---
# Domain model — Tool Execution and Toolchain Supply contexts

This facet of [[domain-model]] models the two supporting contexts. Tool
Execution starts and supervises one verifier process, for a caller who named
the verifier (pass-through) or for a judged check. Toolchain Supply pins,
verifies, mirrors and publishes what the image contains. Terms are those of
[[domain-model-glossary]].

## Tool Execution

### Aggregate: VerifierInvocation (root: Invocation)

**Identity.** One per started verifier process. **Consistency boundary.**
The arguments, the environment, the process group and the exit status: the
rules of [[D-027-the-entrypoint-stays-the-parent-of-the-tool-it-starts]]
and [[D-029-pass-through-adds-a-fixed-documented-set-of-defaults]] are all
decided inside one invocation.

```mermaid
classDiagram
  class Invocation {
    <<aggregate root>>
    VerifierName verifier
    Purpose purpose
    string[] callerArguments
    InjectedDefault[] injected
    string[] effectiveArguments
    RunEnvironment environment
    Deadline deadline
    ExitStatus exit
  }
  class InjectedDefault {
    <<value object>>
    string option
    string value
    string reason
  }
  class RunEnvironment {
    <<value object>>
    int uid
    int gid
    path home
    path isabelleHomeUser
    path javaTmpdir
    path scratch
  }
  class ExitStatus {
    <<value object>>
    int code
    int signal
  }
  Invocation "1" *-- "0..*" InjectedDefault
  Invocation "1" *-- "1" RunEnvironment
  Invocation "1" *-- "0..1" ExitStatus
```

`Purpose` is `PASS_THROUGH` or `JUDGED`. A judged invocation's arguments
come from the check, so it adds the defaults a judged run needs on top of
D-029's (`-workers`, a fixed fingerprint, the staged module); a
pass-through invocation adds only D-029's.

#### Invariants

| ID | Invariant | Severity |
|---|---|---|
| INV-00007 | [[INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes]] | high |
| INV-00012 | [[INV-00012-files-a-run-creates-belong-to-the-directorys-owner]] | high |
| INV-00020 | [[INV-00020-no-run-reads-outside-the-mount-and-the-image]] | medium |
| INV-00031 | [[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]] | high |

What a pass-through run may write is
[[REQ-00033-keep-implicit-tool-output-in-scratch-and-write-as-the-directory-owner]];
it is not an invariant of its own because its exceptions (outputs the caller
names, tlapm's `.tlacache`) are a documented list, not a predicate.

#### Commands

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| RunVerifier | Mira, Otto, Petra | the first argument names a bundled verifier; every artefact that verifier needs matches its pin | the tool ran as the working directory's owner (or the container's non-root uid), with the caller's arguments plus the yielding defaults, `HOME`, `ISABELLE_HOME_USER` and `java.io.tmpdir` under scratch; the container exited with the tool's status or 128 plus the signal | VerifierStarted, then VerifierExited or VerifierKilled |
| StartForCheck | JudgedRun | as RunVerifier; a deadline is set from the check's timeout | as RunVerifier; at the deadline the whole process group was stopped | VerifierStarted, then VerifierExited, VerifierKilled or DeadlineReached |
| ForwardSignal | Container runtime | an invocation is running | SIGINT, SIGTERM, SIGHUP or SIGQUIT reached the tool's process group | SignalForwarded |
| ReportTools | Otto | the image starts | every pin's tool, version, build identity, sha256 and banner, the injected defaults per verifier, the image version and the platform, as text or protobuf JSON ([[REQ-00013-report-the-tools-inside]]) | — (a query) |

A RunVerifier whose first argument names nothing, or whose artefact does not
match its pin, starts no tool and ends with an EntrypointExitCode (usage or
pin mismatch); it emits InvocationRefused.

#### Domain events

| Event | Triggered by | Fields |
|---|---|---|
| InvocationRefused | RunVerifier, StartForCheck | reason (usage, pin mismatch with the file), entrypoint exit code |
| VerifierStarted | RunVerifier, StartForCheck | verifier, effective arguments, injected defaults, uid and gid |
| VerifierExited | the tool | exit code |
| VerifierKilled | a signal | signal number |
| DeadlineReached | the deadline | timeout |
| SignalForwarded | ForwardSignal | signal number |

#### State machine

```mermaid
stateDiagram-v2
  [*] --> Requested
  Requested --> Refused : no such verifier, or pin mismatch
  Requested --> Running : uid switched, environment set, tool started in its own process group
  Running --> Exited : tool exited
  Running --> Killed : signal ended the tool
  Running --> Stopped : deadline reached (judged only)
  Exited --> Reaped : children and orphans reaped
  Killed --> Reaped
  Stopped --> Reaped
  Refused --> [*]
  Reaped --> [*]
```

## Toolchain Supply

### Aggregate: PinSet (root: PinSet)

**Identity.** The pins file of this repository at one commit. **Consistency
boundary.** Every external artefact of the image, so that "one pin per
artefact per platform" is decided in one place
([[D-023-tools-are-pinned-in-one-file-and-mirrored]],
[[D-030-a-rolling-upstream-build-is-pinned-by-its-build-tag-and-commit]]).

| Element | Kind | Content |
|---|---|---|
| PinSet | root | schema version; the ToolPins |
| ToolPin | entity, identity = artefact name (`tla2tools`, `apalache`, `tlapm`, `community-modules`, `jdk`) | version; BuildIdentity; upstream location and the tag it was first fetched under; mirror location; PlatformDigest per platform; Banner; Components; licence files |
| BuildIdentity | value | upstream build identifier and source commit |
| PlatformDigest | value | platform, sha256, origin `UPSTREAM` or `BUILT_FROM_SOURCE` |
| Component | value | name and version of a bundled part (Z3 4.8.9, Isabelle2025, Zenon, LS4 for tlapm) |

apme's `Pin` has version, URL, sha256 and banner only
(`proto/apme/tlamodels/v1/pins.proto`); the model adds the build identity,
the mirror, the per-platform digest with its origin, and the components,
which [[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]]
compares.

### Aggregate: LibraryRegistry (root: Registry)

**Identity.** The registry file at one commit. Each Library (entity,
identity = registry name: standard modules, `community-modules`, `apalache`,
`tlaps`) names its source ToolPin and its modules; each module carries the
tools that resolve it (ModuleServing), enumerated from the pinned artefacts
at build ([[D-034-the-registry-states-which-tools-each-library-serves]]).
Model Definition reads it for
[[INV-00021-every-module-reference-resolves-to-exactly-one-source]]; Tool
Execution reads it for search paths.

### Aggregate: ImageRelease (root: ImageRelease)

**Identity.** The VersionTag. **Consistency boundary.** Both PlatformImages,
the multi-platform digest and the release notes: publication is decided only
when both platforms passed and agree.

| Element | Kind | Content |
|---|---|---|
| ImageRelease | root | VersionTag; PinSet commit; source commit; multi-platform digest; release notes with the pins table |
| PlatformImage | entity, identity = platform | digest; tools report; smoke-suite result; template record |

### Invariants

| ID | Invariant | Severity |
|---|---|---|
| INV-00008 | [[INV-00008-every-external-artefact-matches-its-pinned-sha256]] | critical |
| INV-00009 | [[INV-00009-a-version-tag-names-one-image-digest]] | high |
| INV-00010 | [[INV-00010-both-platforms-carry-the-same-tool-and-back-end-versions]] | high |
| INV-00018 | [[INV-00018-two-judged-runs-give-byte-identical-records]] (cross-platform half, measured by the smoke suite) | high |

### Commands

| Command | Actor | Preconditions | Postconditions | Emits |
|---|---|---|---|---|
| ChangePin | Maintainer | a reviewed change names the build identity, sha256 per platform and banner of the new artefact | the PinSet holds the new pin; the next release is a new version ([[D-026-the-image-is-published-to-ghcr-with-immutable-version-tags]]) | PinChanged |
| BuildImage | Release pipeline | the PinSet parses; for each platform an artefact source exists (the mirror for rolling builds) | each artefact matched its pin and was mirrored, or the build stopped; the registry was enumerated; one PlatformImage per platform exists | ArtefactVerified or ArtefactRejected, ArtefactMirrored, RegistryEnumerated, PlatformImageBuilt |
| RunSmokeSuite | Release pipeline | a PlatformImage was built | the template's judged run, the fixtures and one call of every verifier ran with `--network none` and two CPUs; the template's record and run time are attached | SmokeSuitePassed or SmokeSuiteFailed |
| PublishImage | Release pipeline | both PlatformImages passed the smoke suite; their tools reports list the same versions and their template records differ only in the platform; the VersionTag was never published | the tag names the multi-platform digest; the release notes carry the digest and the pins table | ImagePublished |

`UpstreamAssetReplaced` is an external event: it changes no pin and makes
the mirror the only source of the pinned bytes.

### Domain events

| Event | Triggered by | Fields |
|---|---|---|
| PinChanged | ChangePin | artefact, old and new version and build identity |
| ArtefactVerified / ArtefactRejected | BuildImage | artefact, platform, expected and actual sha256 |
| ArtefactMirrored | BuildImage | artefact, mirror location |
| RegistryEnumerated | BuildImage | libraries, modules and tools served |
| PlatformImageBuilt | BuildImage | platform, digest |
| SmokeSuitePassed / SmokeSuiteFailed | RunSmokeSuite | platform, failing items, template run time |
| ImagePublished | PublishImage | tag, multi-platform digest |
| UpstreamAssetReplaced | upstream release process (external) | upstream tag, asset name |

### State machines

**ToolPin**, across builds:

```mermaid
stateDiagram-v2
  [*] --> Proposed : ChangePin
  Proposed --> Rejected : sha256 mismatch on a platform
  Proposed --> Verified : sha256 matches on every platform
  Verified --> Mirrored : attached to this repository's release
  Mirrored --> Published : first image release carrying it
  Published --> Superseded : a later ChangePin replaces it
  Rejected --> [*]
  Superseded --> [*]
```

**ImageRelease**:

```mermaid
stateDiagram-v2
  [*] --> Building
  Building --> Failed : an artefact rejected or a platform build failed
  Building --> Built : both PlatformImages built
  Built --> Failed : smoke suite failed, or the platforms disagree
  Built --> Tested : smoke suite passed on both platforms
  Tested --> Published : PublishImage
  Failed --> [*]
  Published --> [*]
```

A published release never changes state again
([[INV-00009-a-version-tag-names-one-image-digest]]). If the owner takes
option (a) of [[OQ-003-what-the-arm64-image-ships-if-tlaps-cannot-be-built-for-it]],
INV-00010 gains a stated exception for TLAPS on arm64; nothing else in this
model changes.

## Evidence

- apme `master` `8f3a049`, `proto/apme/tlamodels/v1/pins.proto` (`Pin`:
  version, url, sha256, banner).
- Exit codes, launchers, implicit output and container semantics:
  [[domain-analysis-verifier-behaviour]].
