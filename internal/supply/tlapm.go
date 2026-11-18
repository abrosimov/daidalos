package supply

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// CheckTlapmStrict refuses a tlapm that does not accept --strict, without
// which a failed obligation exits 0 (D-030).
func CheckTlapmStrict(ctx context.Context, tlapm string, log io.Writer) error {
	// tlapm parses its options left to right: an unknown --strict exits 2
	// before --version prints and exits 0.
	out, err := exec.CommandContext(ctx, tlapm, "--strict", "--version").CombinedOutput()
	printed := strings.TrimSpace(string(out))
	if err != nil {
		return fmt.Errorf("refusing the pinned tlapm: `%s --strict --version` failed (%w), printing: %s", tlapm, err, printed)
	}
	if _, err := fmt.Fprintf(log, "TlapmAcceptsStrict `%s --strict --version` exited 0, printing: %s\n", tlapm, printed); err != nil {
		return fmt.Errorf("writing the build log: %w", err)
	}
	return nil
}
