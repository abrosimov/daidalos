# WS-00022 — the three changes for the fork of `tlaplus/tlapm`

Decision D-043 puts the `linux/arm64` build of tlapm into a fork of
`tlaplus/tlapm` under the owner's account, with three changes, proposed
upstream as a pull request once the fork's release workflow has built both
Linux archives. Creating the fork is an action outside this repository that
the session could not take, so the changes are prepared here as a patch
against upstream commit `bf665f4d162c1ae5010ca878578cd50a810ec205`, the
commit the tlapm pin names (`toolchain/pins.txtpb`).

## What the patch changes

| File | Change |
|---|---|
| `deps/isabelle/dune.mk` | an `aarch64` case under Linux that fetches `Isabelle2025_linux_arm.tar.gz` (sha256 `a7f1e9fb…d0f1`, from the Isabelle distribution listing) instead of `Isabelle2025_linux.tar.gz` |
| `deps/z3/Makefile` | an `aarch64` case under Linux that builds Z3 `4.8.9` from the tagged source with `python3 scripts/mk_make.py --staticbin`, the version the amd64 case downloads, so both platforms carry the same Z3 |
| `.github/workflows/rolling-prerelease.yml` | `ubuntu-24.04-arm` in the matrix; the Ubuntu step condition widened to every Ubuntu runner; the build cache keyed by architecture as well as OS. The asset name already carries `uname -m`, so the arm64 run uploads `tlapm-<version>-aarch64-linux-gnu.tar.gz` |

`fork-changes/` holds the three files in full as they read after the patch.

## Applying it (the owner)

1. Fork `tlaplus/tlapm` under `abrosimov` (`gh repo fork tlaplus/tlapm --clone`).
2. In the clone, branch from `bf665f4` and apply `linux-arm64.patch`
   (`git apply`), commit, push the branch and merge it into the fork's
   `main`, or push `main` directly: the workflow runs on pushes to `main`.
3. In the fork's **Actions** tab, enable workflows (GitHub disables them on
   a fresh fork), create the `release` environment, set the repository
   variables `ROLLING_PRERELEASE_VERSION` (`1.6.0-pre`) and
   `ROLLING_PRERELEASE_GITHUB_NAME`, and create a draft release with that
   name for the workflow to fill.
4. Push to `main`. The first run on `ubuntu-24.04-arm` is the spike
   WS-00022: its log, outcome and the fork commit are the recorded result
   (scenario SC-00041). If the Z3 source build fails on the arm64 runner,
   the fix goes into the fork and the patch here is updated.
5. With both Linux archives in the fork's release, WS-00023 pins the fork
   commit and both digests, and the pull request to `tlaplus/tlapm` is
   opened on the owner's go.

## Not verified here

The patch has not been built: it needs the arm64 runner of the fork. Z3
`4.8.9` is from 2020 and may need compiler flags on a current GCC; the
`--staticbin` build matches upstream's static release binary.
