package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/abrosimov/daidalos/internal/jsonform"
	evidencev0 "github.com/abrosimov/daidalos/internal/pb/daidalos/evidence/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
)

func exampleRecord(t *testing.T) *evidencev0.RunRecord {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "proto", "daidalos", "evidence", "v0", "testdata", "run-record.json"))
	require.NoError(t, err)
	var r evidencev0.RunRecord
	require.NoError(t, protojson.Unmarshal(data, &r))
	return &r
}

func recordOf(t *testing.T, platform toolsv0.Platform, change func(*evidencev0.RunRecord)) []byte {
	t.Helper()
	r := exampleRecord(t)
	r.Platform = platform
	if change != nil {
		change(r)
	}
	data, err := jsonform.Stable(r)
	require.NoError(t, err)
	return data
}

func TestRecordsThatDifferOnlyInThePlatformCompareIdentical(t *testing.T) {
	amd64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, nil)
	arm64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_ARM64, nil)

	c, err := comparePlatforms(amd64, arm64)

	require.NoError(t, err)
	require.True(t, c.IdenticalExceptPlatform)
	require.Empty(t, c.Differences)
	require.NotEqual(t, c.AMD64RecordSHA256, c.ARM64RecordSHA256)
}

func TestAnyDifferenceBesidesThePlatformIsNamedByLine(t *testing.T) {
	amd64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, nil)
	arm64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_ARM64, func(r *evidencev0.RunRecord) {
		r.GetTool()[0].Sha256 = strings.Repeat("b", 64)
	})

	c, err := comparePlatforms(amd64, arm64)

	require.NoError(t, err)
	require.False(t, c.IdenticalExceptPlatform)
	require.Len(t, c.Differences, 1)
	require.Regexp(t, `^line \d+: linux/amd64 .*`+strings.Repeat("a", 64)+`.*, linux/arm64 .*`+strings.Repeat("b", 64), c.Differences[0])
}

func TestARecordOfTheWrongPlatformIsRefused(t *testing.T) {
	amd64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, nil)

	_, err := comparePlatforms(amd64, amd64)

	require.ErrorContains(t, err, "the linux/arm64 record: it is the record of linux/amd64, not of linux/arm64")
}

func TestARecordNotInTheJudgesLayoutIsRefused(t *testing.T) {
	amd64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_AMD64, nil)
	arm64 := recordOf(t, toolsv0.Platform_PLATFORM_LINUX_ARM64, nil)
	compact, err := protojson.Marshal(exampleRecordOn(t, toolsv0.Platform_PLATFORM_LINUX_ARM64))
	require.NoError(t, err)

	_, err = comparePlatforms(amd64, compact)

	require.ErrorContains(t, err, "not in the stable layout")
	require.NotEqual(t, string(arm64), string(compact))
}

func exampleRecordOn(t *testing.T, platform toolsv0.Platform) *evidencev0.RunRecord {
	t.Helper()
	r := exampleRecord(t)
	r.Platform = platform
	return r
}
