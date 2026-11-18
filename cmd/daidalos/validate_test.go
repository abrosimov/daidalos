package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func devices(byPath map[string]uint64) func(string) (uint64, error) {
	return func(p string) (uint64, error) {
		if dev, ok := byPath[p]; ok {
			return dev, nil
		}
		return 0, errors.New("no device for " + p)
	}
}

func TestTheMountIsTheHighestDirectoryOnTheWorkingDirectorysFileSystem(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		devices map[string]uint64
		want    string
	}{
		{name: "the model directory mounted alone", dir: "/model",
			devices: map[string]uint64{"/model": 2, "/": 1}, want: "/model"},
		{name: "the repository mounted", dir: "/repo/tla/process_hosting",
			devices: map[string]uint64{"/repo/tla/process_hosting": 2, "/repo/tla": 2, "/repo": 2, "/": 1}, want: "/repo"},
		{name: "a directory of the image itself", dir: "/srv/model",
			devices: map[string]uint64{"/srv/model": 1, "/srv": 1, "/": 1}, want: "/srv/model"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mount, err := mountOf(tt.dir, devices(tt.devices))

			require.NoError(t, err)
			require.Equal(t, tt.want, mount)
		})
	}
}
