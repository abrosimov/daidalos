package execution

// ariadne-kadmou[entrypoint-exit-codes|implements|kadmos://oikos/invariants/2026/10/INV-00007-entrypoint-exit-codes-are-disjoint-from-tool-and-docker-codes.md#Statement]

import "errors"

// EntrypointExitCode is an exit status the entrypoint uses for an outcome of
// its own; every one lies in 64 to 74, which no bundled tool, the JVM launcher
// or the container runtime uses (D-027).
type EntrypointExitCode int

const (
	ExitUsage           EntrypointExitCode = 64
	ExitPinMismatch     EntrypointExitCode = 65
	ExitRunFailed       EntrypointExitCode = 66
	ExitInvalidManifest EntrypointExitCode = 67
	ExitCopyRefused     EntrypointExitCode = 68
	ExitJudgedRunFailed EntrypointExitCode = 69
)

type ExitCodeMeaning struct {
	Code    EntrypointExitCode
	Name    string
	Meaning string
}

// EntrypointExitCodes is the documented set: the help output prints it and
// the INV-00007 test reads it.
var EntrypointExitCodes = []ExitCodeMeaning{
	{Code: ExitUsage, Name: "usage",
		Meaning: "no verifier, or an unknown verifier or option; no tool started"},
	{Code: ExitPinMismatch, Name: "pin mismatch",
		Meaning: "a file the verifier needs is missing or not as pinned"},
	{Code: ExitRunFailed, Name: "run failed",
		Meaning: "the run could not be prepared, or the tool not started or awaited"},
	{Code: ExitInvalidManifest, Name: "invalid manifest",
		Meaning: "manifest.txtpb does not read as daidalos.model.v0, or validation reported a finding; nothing ran"},
	{Code: ExitCopyRefused, Name: "copy refused",
		Meaning: "the target of template already holds a file the template would write; nothing was written"},
	{Code: ExitJudgedRunFailed, Name: "judged run failed",
		Meaning: "a check the patterns of check select was not judged pass, or a pattern selects no check"},
}

// RefusedError is a failure of the entrypoint that carries its exit code.
type RefusedError struct {
	Code EntrypointExitCode
	Err  error
}

func (e *RefusedError) Error() string { return e.Err.Error() }

func (e *RefusedError) Unwrap() error { return e.Err }

// ExitCodeOf is the exit code of an error the entrypoint ends with; an error
// that carries no code of its own is a failed run.
func ExitCodeOf(err error) EntrypointExitCode {
	var refused *RefusedError
	if errors.As(err, &refused) {
		return refused.Code
	}
	return ExitRunFailed
}
