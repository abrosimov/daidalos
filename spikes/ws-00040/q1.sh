#!/bin/bash
# Q1: the extractor on this repository: twice, compared with itself and with
# the committed facts/real.
# TOOLS=<dir filled by bin/setup.sh> bash spikes/ws-00040/q1.sh > spikes/ws-00040/q1.txt 2>&1
. "$(dirname "$0")/bin/env.sh"
cd "$REPO"
git log -1 --format='checkout %h %cs'
run go run ./spikes/ws-00040/extractor -repo . -out "$WORK/x1"
go run ./spikes/ws-00040/extractor -repo . -out "$WORK/x2" 2>/dev/null
diff -r "$WORK/x1" "$WORK/x2" && echo "# two runs: byte-identical"
diff -r "$WORK/x1" "$SPIKE/facts/real" && echo "# identical to the committed facts/real"
echo "# observed facts: $(cat "$WORK"/x1/*.facts | wc -l) rows; synthetic: $(cat "$SPIKE"/facts/synthetic/*.facts | wc -l) rows"
echo "# anchors by relation"; cut -f2 "$WORK/x1/anchor.facts" | sort | uniq -c
echo "# anchors by kind of file"; cut -f2 "$WORK/x1/code_file.facts" | sort | uniq -c
echo "# invariants by status and severity"; cut -f2,3 "$WORK/x1/invariant.facts" | sort | uniq -c
echo "# frontmatter links by key"; cut -f2 "$WORK/x1/fm_link.facts" | sort | uniq -c
echo "# an identifier on two files"; cut -f1 "$WORK/x1/note_file.facts" | sort | uniq -d | while read -r i; do grep -P "^$i\t" "$WORK/x1/note_file.facts"; done
echo "# the checks of template/manifest.txtpb"; cat "$WORK/x1/check.facts"
echo "# relations with no row"; for f in "$WORK"/x1/*.facts; do [ -s "$f" ] || basename "$f" .facts; done
