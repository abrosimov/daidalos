from datetime import UTC, datetime

import merge_chain as mc

SINCE = datetime(2026, 11, 18, 10, 0, tzinfo=UTC)


def check(name="required", started="2026-11-18T10:00:05Z", status="COMPLETED", conclusion="SUCCESS"):
    return {
        "__typename": "CheckRun",
        "name": name,
        "startedAt": started,
        "status": status,
        "conclusion": conclusion,
        "detailsUrl": f"https://example/{started}",
    }


def test_no_required_check_yet():
    assert mc.required_check_state([check(name="checks")], SINCE) is None


def test_a_check_from_before_the_reopen_is_ignored():
    assert mc.required_check_state([check(started="2026-11-18T09:59:59Z")], SINCE) is None


def test_a_pending_check_is_not_done():
    state = mc.required_check_state([check(status="IN_PROGRESS", conclusion="")], SINCE)
    assert state is not None and not state.done


def test_the_newest_check_wins():
    rollup = [check(started="2026-11-18T10:00:01Z", conclusion="FAILURE"), check(started="2026-11-18T10:05:00Z")]
    state = mc.required_check_state(rollup, SINCE)
    assert state is not None and state.done and state.success


def test_a_failed_check_is_done_without_success():
    state = mc.required_check_state([check(conclusion="FAILURE")], SINCE)
    assert state is not None and state.done and not state.success


def test_a_skipped_required_check_is_not_success():
    state = mc.required_check_state([check(conclusion="SKIPPED")], SINCE)
    assert state is not None and not state.success


def test_no_master_run_yet():
    assert mc.master_run_state([]) is None


def test_the_newest_master_run_wins():
    runs = [
        {"databaseId": 1, "status": "completed", "conclusion": "failure", "url": "a"},
        {"databaseId": 2, "status": "completed", "conclusion": "success", "url": "b"},
    ]
    state = mc.master_run_state(runs)
    assert state is not None and state.success and state.url == "b"


def test_a_running_master_run_is_not_done():
    state = mc.master_run_state([{"databaseId": 3, "status": "in_progress", "conclusion": "", "url": "c"}])
    assert state is not None and not state.done


def test_the_chain_ends_with_the_mutation_removal():
    assert mc.CHAIN[0] == 3 and mc.CHAIN[-2] == 29 and mc.CHAIN[-1] == 32 and len(mc.CHAIN) == 28
