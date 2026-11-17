# /// script
# requires-python = ">=3.12"
# ///
"""Merge the stacked pull requests of abrosimov/daidalos into master one by one.

For each pull request, in chain order: retarget it to master, close and reopen
it so that CI runs against master, wait for its `required` check, merge it with
a merge commit, then wait for the `ci` run on master for that merge commit.
The first failure stops the run and names the pull request and the stage.
Merged pull requests are skipped, so a second run resumes where the first
stopped.

Usage: uv run ai_written_scripts/merge_chain/merge_chain.py [--from N]
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
import time
from dataclasses import dataclass
from datetime import UTC, datetime, timedelta

REPO = "abrosimov/daidalos"
CHAIN = [*range(3, 30), 32]
REQUIRED_CHECK = "required"
POLL_SECONDS = 20
WAIT_LIMIT_SECONDS = 90 * 60


class ChainStopped(Exception):
    def __init__(self, number: int, stage: str, detail: str) -> None:
        super().__init__(f"stopped at #{number} ({stage}): {detail}")
        self.number = number
        self.stage = stage
        self.detail = detail


@dataclass(frozen=True)
class CheckState:
    done: bool
    success: bool
    url: str


def parse_time(value: str | None) -> datetime | None:
    if not value or value.startswith("0001-"):
        return None
    return datetime.fromisoformat(value.replace("Z", "+00:00"))


def required_check_state(rollup: list[dict], since: datetime) -> CheckState | None:
    """The newest `required` check run started at or after `since`, if any."""
    candidates = []
    for item in rollup:
        if item.get("__typename") != "CheckRun" or item.get("name") != REQUIRED_CHECK:
            continue
        started = parse_time(item.get("startedAt"))
        if started is None or started < since:
            continue
        candidates.append((started, item))
    if not candidates:
        return None
    _, item = max(candidates, key=lambda pair: pair[0])
    done = item.get("status") == "COMPLETED"
    return CheckState(done=done, success=done and item.get("conclusion") == "SUCCESS", url=item.get("detailsUrl", ""))


def master_run_state(runs: list[dict]) -> CheckState | None:
    """The newest push run of `ci` on master for one commit, if it exists."""
    if not runs:
        return None
    run = max(runs, key=lambda r: r.get("databaseId", 0))
    done = run.get("status") == "completed"
    return CheckState(done=done, success=done and run.get("conclusion") == "success", url=run.get("url", ""))


def gh(*args: str) -> str:
    result = subprocess.run(["gh", *args], capture_output=True, text=True, check=False)
    if result.returncode != 0:
        raise RuntimeError(f"gh {' '.join(args)}: {result.stderr.strip() or result.stdout.strip()}")
    return result.stdout


def pr_view(number: int, fields: str) -> dict:
    return json.loads(gh("pr", "view", str(number), "--repo", REPO, "--json", fields))


def wait_for(number: int, stage: str, read) -> CheckState:
    deadline = time.monotonic() + WAIT_LIMIT_SECONDS
    while time.monotonic() < deadline:
        state = read()
        if state is not None and state.done:
            if not state.success:
                raise ChainStopped(number, stage, f"failed: {state.url}")
            return state
        time.sleep(POLL_SECONDS)
    raise ChainStopped(number, stage, f"no result within {WAIT_LIMIT_SECONDS // 60} minutes")


def merge_one(number: int) -> None:
    pr = pr_view(number, "state,baseRefName")
    if pr["state"] == "MERGED":
        print(f"#{number}: already merged, skipped")
        return
    if pr["state"] != "OPEN":
        raise ChainStopped(number, "state", f"the pull request is {pr['state']}")

    if pr["baseRefName"] != "master":
        gh("pr", "edit", str(number), "--repo", REPO, "--base", "master")
        print(f"#{number}: base moved to master")

    # A base change does not start CI; reopening does, against current master.
    # The margin absorbs a local clock ahead of GitHub's.
    since = datetime.now(UTC) - timedelta(seconds=15)
    gh("pr", "close", str(number), "--repo", REPO)
    gh("pr", "reopen", str(number), "--repo", REPO)
    print(f"#{number}: reopened, waiting for the {REQUIRED_CHECK} check")
    check = wait_for(
        number,
        "pull request CI",
        lambda: required_check_state(pr_view(number, "statusCheckRollup")["statusCheckRollup"], since),
    )
    print(f"#{number}: {REQUIRED_CHECK} passed ({check.url})")

    try:
        gh("pr", "merge", str(number), "--repo", REPO, "--merge")
    except RuntimeError as err:
        raise ChainStopped(number, "merge", str(err)) from err
    sha = pr_view(number, "mergeCommit")["mergeCommit"]["oid"]
    print(f"#{number}: merged as {sha[:7]}, waiting for ci on master")

    run = wait_for(
        number,
        "master CI",
        lambda: master_run_state(
            json.loads(
                gh(
                    "run", "list", "--repo", REPO, "--workflow", "ci.yml", "--branch", "master",
                    "--event", "push", "--commit", sha, "--json", "databaseId,status,conclusion,url",
                )
            )
        ),
    )
    print(f"#{number}: master is green ({run.url})")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--from", dest="start", type=int, default=CHAIN[0], help="the first pull request to process")
    args = parser.parse_args()
    if args.start not in CHAIN:
        parser.error(f"#{args.start} is not in the chain {CHAIN}")

    for number in CHAIN[CHAIN.index(args.start):]:
        try:
            merge_one(number)
        except ChainStopped as stop:
            print(f"\nFAILED: {stop}", file=sys.stderr)
            print(f"Fix it, then resume with: --from {stop.number}", file=sys.stderr)
            return 1
        except RuntimeError as err:
            print(f"\nFAILED at #{number}: {err}", file=sys.stderr)
            print(f"Resume with: --from {number}", file=sys.stderr)
            return 1
    print("\nThe whole chain is merged and master is green.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
