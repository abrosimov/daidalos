# daidalos.model.v0 — the manifest schema

`manifest.proto` declares `daidalos.jsonc`, the manifest of a unit: what the
unit's files cannot tell — the model's status, its notes and constructs, the
modules of other units it depends on, and every check with the outcome it
must report. The model's name, its modules, their PlusCal flag and the
libraries they use are derived from the unit's files (D-070, D-072). The
field comments say what each field means and where it came from; the comment
at the top of the file holds the option tables per tool and mode, and the
comment of `Projection` the list of checks that may carry `project`.

`listing.proto` declares `CheckListing`, what the image's `list --json`
writes: the model's derived name, its status and the checks a set of id
patterns selects, in manifest order.

## Keys and reading

A manifest is JWCC (D-069). It is read by standardising it with
`github.com/tailscale/hujson` and reading the result with the protobuf JSON
reader into `Manifest`. Every key is the field's lowerCamelCase JSON name;
the reader of WS-00030 refuses the proto field name (`dump_dot`), an enum
value given as a number and `null`, which the protobuf JSON reader alone
would accept (WS-00028, D-074).

## Samples

| File | Reads into `Manifest` | Scenario |
|---|---|---|
| `testdata/conformance.jsonc` | yes: every field except `ApalacheOptions.temporal`, which validation refuses (D-078), every tool, admissible mode, outcome class and kind | — |
| `testdata/refused-misspelt-expect.jsonc` | no: unknown key `expected` | SC-00051 |
| `testdata/refused-counterexamples-field.jsonc` | no: unknown key `counterexamples` | SC-00052 |

"Reads" means standardised by hujson, then `protojson.Unmarshal` with
`DiscardUnknown` false; `internal/schemas` tests every sample so.

## Breaking-change baseline (REQ-00039)

The package was reset once, before the image's 0.1.0, to the lean manifest of
D-069 to D-073; its field numbers were reassigned then (D-072). From the
reset on, within `v0` a field or enum value is never removed, renumbered,
renamed or retyped; a change that needs one is a new package version, which
only the owner declares. The check is `buf breaking` under the `FILE` rules
that `buf.yaml` already selects, with the default branch as the baseline:

```
task proto:breaking
```

which runs

```
go tool buf breaking --against '.git#branch=master' --against-config buf.yaml --path proto/daidalos/model/v0
```

- The baseline is the package as it stands on `master`. While `master` holds
  no package, or the package from before the reset (whose `Manifest` has no
  `schema` field), the task says so and passes; from the commit that lands
  the reset on, every change to the directory is compared with it. CI's step
  "No breaking change to the manifest schema" does the same against the base
  of the change.
- A field is retired by leaving it in place with a comment that it is
  unused, never by `reserved`: a removed or reserved key must reach the
  reader, which judges it by the manifest's revision (D-072).
- Adding a field, an enum value or a message is not breaking, so an option
  the decisions add later (an Apalache seed after WS-00014, a wider
  `project` list) stays within `v0`.
