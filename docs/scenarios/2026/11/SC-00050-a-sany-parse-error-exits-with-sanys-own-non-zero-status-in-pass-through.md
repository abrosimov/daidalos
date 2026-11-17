---
note_id: "20261117180000050"
created: 2026-11-17
language: en
type: note
subtype: scenario
retention: active
aliases:
  - "SC-00050"
covers:
  - "[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]]"
  - "[[REQ-00002-parse-with-sany]]"
exercises:
  - "[[INV-00031-pass-through-adds-exactly-the-documented-defaults-the-caller-did-not-give]]"
status: proposed
supersedes:
  - "[[SC-00005-a-sany-parse-error-exits-non-zero-in-pass-through]]"
superseded_by: []
anchored_by:
  - "sany-parse-error-exits-non-zero"
authorship: agent
assistant: claude-fable-5-1
---
# SC-00050 — A SANY parse error exits with SANY's own non-zero status in pass-through

**Given** a module with a syntax error on line 12

**When** Petra runs the SANY verifier on it pass-through, with no flags

**Then** SANY's error naming line 12 is shown unaltered and the container
exits with the status SANY itself returned, which is non-zero; the
entrypoint neither remaps it nor exits 0

## Notes

Successor of SC-00005, which fixed the status at 2. The pinned SANY
(`tla2tools` build `2026.11.15.002146`, commit `bc1b506`) returns 255 on a
parse exception, with or without `-error-codes`; `-error-codes` changes
only the status of semantic errors. The scenario asserts pass-through, not a
number upstream may change: row 2 of
[[REQ-00032-pass-tool-outcomes-through-under-documented-defaults]] is read
the same way. Evidence: `SANY.java` at commit `bc1b506` of
`tlaplus/tlaplus`, read 2026-11-17, and the run of the pinned build in the
image on the same day.
