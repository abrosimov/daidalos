package judging

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/canon"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	modelv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/model/v0"
)

func nativeOf(t *testing.T, id string) string {
	t.Helper()
	return NativePath(checkOf(t, templateManifest(t), id))
}

func writeNative(t *testing.T, dir, id string, document []byte) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.FromSlash(nativeOf(t, id))), document, 0o644))
}

func readNative(t *testing.T, dir, id string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(nativeOf(t, id))))
	require.NoError(t, err)
	return data
}

// ariadne-kadmou[the-native-document-is-kept-byte-for-byte|tests|kadmos://oikos/decisions/2026/12/D-087-the-native-document-of-a-kept-trace-is-kept-beside-it-and-the-trace-is-derived-from-it.md]
func TestTheToolsOwnDocumentIsKeptByteForByteAndGivesTheKeptTrace(t *testing.T) {
	dir := keptTemplateCopy(t)
	for id, want := range map[string]struct {
		document string
		format   evidencev0.NativeTraceFormat
	}{
		contrast: {document: "tlc-invariant-violated/captured/tool/stdout.txt",
			format: evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_TLC_TOOL_OUTPUT},
		apalacheContrast: {document: "apalache-invariant-violated/captured/plain/files/apalache-out/violation.itf.json",
			format: evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF},
		"counter.quint.mutex.no-lock": {document: "quint-invariant-violated/captured/plain/files/trace.itf.json",
			format: evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF},
	} {
		t.Run(id, func(t *testing.T) {
			captured, err := os.ReadFile(filepath.Join(repositoryRoot, "fixtures", filepath.FromSlash(want.document)))
			require.NoError(t, err)

			document := readNative(t, dir, id)
			cx := readKept(t, dir, id)

			require.Equal(t, string(captured), string(document))
			require.Equal(t, uint32(2), cx.GetRevision())
			require.Equal(t, want.format, cx.GetNative().GetFormat())
			require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(captured)), cx.GetNative().GetSha256())
			digest, err := nativeTraceSHA256(want.format, document)
			require.NoError(t, err)
			require.Equal(t, cx.GetTraceSha256(), digest)
		})
	}
}

// ariadne-kadmou[a-kept-trace-its-native-document-does-not-give-is-refused|tests|kadmos://oikos/decisions/2026/12/D-087-the-native-document-of-a-kept-trace-is-kept-beside-it-and-the-trace-is-derived-from-it.md]
func TestAKeptTraceItsNativeDocumentDoesNotGiveFailsTheCheck(t *testing.T) {
	// edited changes the document, and the digest the kept file names with it.
	edited := func(id, old, replacement string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			document := string(readNative(t, dir, id))
			require.Contains(t, document, old)
			document = strings.Replace(document, old, replacement, 1)
			writeNative(t, dir, id, []byte(document))
			cx := readKept(t, dir, id)
			cx.Native.Sha256 = fmt.Sprintf("%x", sha256.Sum256([]byte(document)))
			writeKept(t, dir, id, cx)
		}
	}
	for _, tt := range []struct {
		name, id, reason string
		prepare          func(t *testing.T, dir string)
	}{
		{name: "absent", id: contrast, reason: "its native document counterexamples/counter.mutex.no-lock.native.tlc.txt is absent",
			prepare: func(t *testing.T, dir string) {
				require.NoError(t, os.Remove(filepath.Join(dir, filepath.FromSlash(nativeOf(t, contrast)))))
			}},
		{name: "other bytes", id: contrast, reason: "counterexamples/counter.mutex.no-lock.native.tlc.txt has the sha256 ",
			prepare: func(t *testing.T, dir string) {
				writeNative(t, dir, contrast, append(readNative(t, dir, contrast), '\n'))
			}},
		{name: "TLC's document gives another trace", id: contrast, reason: "converts into a trace with the digest ",
			prepare: edited(contrast, "counter = 0", "counter = 7")},
		{name: "Apalache's trace, which is not compared with the run's, was edited", id: apalacheContrast, reason: "converts into a trace with the digest ",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, apalacheContrast)
				cx.Trace.State[2].Variable[cx.Trace.Variable[0]] = canon.Int(99)
				digest, err := canon.TraceSHA256(cx.GetTrace())
				require.NoError(t, err)
				cx.TraceSha256 = digest
				writeKept(t, dir, apalacheContrast, cx)
			}},
		{name: "a document no converter reads", id: apalacheContrast, reason: "does not convert: ",
			prepare: edited(apalacheContrast, "{", "")},
		{name: "a document without a trace", id: contrast, reason: "does not convert: it reports no trace",
			prepare: func(t *testing.T, dir string) {
				edited(contrast, string(readNative(t, dir, contrast)), "")(t, dir)
			}},
		{name: "a file that names none", id: contrast, reason: "it names no native document for its trace",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, contrast)
				cx.Native = nil
				writeKept(t, dir, contrast, cx)
			}},
		{name: "another tool's format", id: contrast, reason: "its native document has the format NATIVE_TRACE_FORMAT_ITF, not NATIVE_TRACE_FORMAT_TLC_TOOL_OUTPUT",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, contrast)
				cx.Native.Format = evidencev0.NativeTraceFormat_NATIVE_TRACE_FORMAT_ITF
				writeKept(t, dir, contrast, cx)
			}},
		{name: "a file written before revisions, which names none", id: contrast, reason: "its revision is 0, and this tool reads only 2; delete the file and write it again with --update-kept",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, contrast)
				cx.Revision, cx.Native = 0, nil
				writeKept(t, dir, contrast, cx)
			}},
		{name: "a later revision", id: contrast, reason: "its revision is 3, and this tool reads only 2",
			prepare: func(t *testing.T, dir string) {
				cx := readKept(t, dir, contrast)
				cx.Revision = 3
				writeKept(t, dir, contrast, cx)
			}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := keptTemplateCopy(t)
			tt.prepare(t, dir)

			c := resultOf(t, judgeDir(t, dir, templateManifest(t), templateCaptures, false, tt.id), tt.id)

			require.Equal(t, evidencev0.Verdict_VERDICT_FAIL, c.GetVerdict())
			require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_DIFFERED, c.GetKept().GetOutcome())
			require.Contains(t, c.GetReason(), tt.reason)

			updated := resultOf(t, judgeDir(t, dir, templateManifest(t), templateCaptures, true, tt.id), tt.id)
			require.Equal(t, evidencev0.Verdict_VERDICT_PASS, updated.GetVerdict())
			again := resultOf(t, judgeDir(t, dir, templateManifest(t), templateCaptures, false, tt.id), tt.id)
			require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, again.GetKept().GetOutcome(), again.GetReason())
		})
	}
}

func TestTheRunsAreNotComparedByTheirNativeDocuments(t *testing.T) {
	dir := keptTemplateCopy(t)
	later := capturesWith(map[string]replay{contrast: {capture: templateCaptures[contrast].capture, replace: []string{"2026-11-17", "2026-12-30"}}})

	c := resultOf(t, judgeDir(t, dir, templateManifest(t), later, false, contrast), contrast)

	require.Equal(t, evidencev0.KeptOutcome_KEPT_OUTCOME_MATCHED, c.GetKept().GetOutcome(), c.GetReason())
}

func TestARewriteWithoutATraceLeavesNoNativeDocumentOfTheTraceBefore(t *testing.T) {
	dir := keptTemplateCopy(t)
	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	c := checkOf(t, templateManifest(t), "counter.quint.mutex.no-lock")
	require.FileExists(t, filepath.Join(dir, filepath.FromSlash(NativePath(c))))

	files := keptFiles{root: root, update: true}
	cx := readKept(t, dir, c.GetId())
	cx.Native, cx.Trace = nil, nil
	require.NoError(t, files.write(c, cx, nil))

	require.NoFileExists(t, filepath.Join(dir, filepath.FromSlash(NativePath(c))))
}

func TestEveryToolThatReportsATraceHasANativeFormatAndAName(t *testing.T) {
	for _, tool := range []modelv0.Tool{modelv0.Tool_TOOL_TLC, modelv0.Tool_TOOL_APALACHE, modelv0.Tool_TOOL_QUINT} {
		require.NotEqual(t, KeptDir+"/x", NativePath(&modelv0.Check{Id: "x", Tool: tool}))
		require.NotZero(t, nativeFormat(tool))
	}
}
