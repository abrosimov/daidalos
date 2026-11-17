package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/abrosimov/daidalos/internal/smokeresults"
)

func TestTheResultsAreLaidOutInFieldOrderWithTwoSpacesAndAFinalNewline(t *testing.T) {
	data, err := stableJSON(smokeresults.PlatformComparison{
		AMD64RecordSHA256:       "a",
		ARM64RecordSHA256:       "b",
		IdenticalExceptPlatform: false,
		Differences:             []string{`line 3: linux/amd64 "x <y>", linux/arm64 "z"`},
	})

	require.NoError(t, err)
	require.Equal(t, `{
  "amd64_record_sha256": "a",
  "arm64_record_sha256": "b",
  "identical_except_platform": false,
  "differences": [
    "line 3: linux/amd64 \"x <y>\", linux/arm64 \"z\""
  ]
}
`, string(data))
}

func TestSecondsAreRoundedToATenth(t *testing.T) {
	require.Equal(t, 77.0, seconds(76*time.Second+960*time.Millisecond))
	require.Equal(t, 3.7, seconds(3712*time.Millisecond))
}
