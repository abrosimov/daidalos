//go:build image

package imagetest

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"

	pinsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/pins/v0"
	toolsv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/tools/v0"
	"github.com/abrosimov/daidalos/internal/pins"
	"github.com/abrosimov/daidalos/internal/supply"
)

func TestTheImageLabelsCarryEveryPinsVersionTheCommitAndTheBaseImage(t *testing.T) {
	out, err := docker(context.Background(), "image", "inspect", "--format", "{{json .Config.Labels}}", image())
	require.NoError(t, err, out)
	var labels map[string]string
	require.NoError(t, json.Unmarshal([]byte(out), &labels), out)
	_, reportJSON, code := runInImage(t, "testdata", "tools", "--json")
	require.Equal(t, 0, code, reportJSON)
	var report toolsv0.ToolsReport
	require.NoError(t, protojson.Unmarshal([]byte(reportJSON), &report), reportJSON)
	set := committedPins(t)
	base, err := pins.BaseImageFor(set, pinsv0.Platform_PLATFORM_LINUX_AMD64)
	require.NoError(t, err)

	requireImageVersion(t, labels["org.opencontainers.image.version"])
	require.Equal(t, report.GetImageVersion(), labels["org.opencontainers.image.version"], "the label and the tools report name one version")
	require.Regexp(t, `^[0-9a-f]{40}$`, labels["org.opencontainers.image.revision"])
	require.Equal(t, supply.ImageSource, labels["org.opencontainers.image.source"])
	require.Equal(t, "Apache-2.0", labels["org.opencontainers.image.licenses"])
	require.Equal(t, base, labels["org.opencontainers.image.base.name"]+"@"+labels["org.opencontainers.image.base.digest"])
	require.NotContains(t, labels, "org.opencontainers.image.created", "no creation time, so that a rebuild carries the same labels")
	for _, pin := range set.GetPin() {
		require.Equal(t, pin.GetVersion(), labels[supply.ToolVersionLabel(pin.GetName())], pin.GetName())
	}
}
