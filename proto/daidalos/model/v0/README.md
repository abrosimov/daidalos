# daidalos.model.v0 — the manifest schema

`manifest.proto` declares `manifest.txtpb`, the manifest at the top of every
model directory. The field comments say what each field means and where it
came from; the comment at the top of the file holds the option tables per
tool and mode, and the comment of `Projection` the list of checks that may
carry `project`.

`listing.proto` declares `CheckListing`, what the image's `list --json`
writes: the model's status and the checks a set of id patterns selects, in
manifest order.

## Samples

| File | Reads into `Manifest` | Scenario |
|---|---|---|
| `testdata/conformance.txtpb` | yes: every field, tool, admissible mode, outcome class and kind | — |
| `testdata/refused-misspelt-expect.txtpb` | no: unknown key `expected` | SC-00014 |
| `testdata/refused-counterexamples-field.txtpb` | no: unknown key `counterexamples` | SC-00015 |

"Reads" means the strict text reader (`prototext.Unmarshal` with
`DiscardUnknown` false); `buf convert` is not strict and does not show the
refusals.

## Breaking-change baseline (REQ-00029)

Within `v0` a field or enum value is never removed, renumbered, renamed or
retyped; a change that needs one is a new package version, which only the
owner declares (D-045). The check is `buf breaking` under the `FILE` rules
that `buf.yaml` already selects, with the default branch as the baseline:

```
task proto:breaking
```

which runs

```
go tool buf breaking --against '.git#branch=master' --against-config buf.yaml --path proto/daidalos/model/v0
```

- The baseline is the package as it stands on `master`. Until this package
  first lands there, buf has nothing to compare against and refuses to run,
  so the task says so and passes; from the landing commit on, every change to
  the directory is compared with it.
- A field is retired by leaving it in place with a comment that it is
  unused, never by `reserved`: Go's text reader skips a reserved name
  silently, which would turn a refusal into an acceptance.
- Adding a field, an enum value or a message is not breaking, so an option
  the decisions add later (an Apalache seed after WS-00014, a wider
  `project` list) stays within `v0`.
