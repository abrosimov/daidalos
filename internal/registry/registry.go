package registry

import (
	"fmt"
	"os"
	"slices"

	"google.golang.org/protobuf/encoding/prototext"

	registryv0 "github.com/abrosimov/daidalos/internal/pb/daidalos/registry/v0"
)

func Load(path string) (*registryv0.LibraryRegistry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading the registry file: %w", err)
	}
	var reg registryv0.LibraryRegistry
	if err := prototext.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("registry file %s does not conform to daidalos.registry.v0.LibraryRegistry: %w", path, err)
	}
	return &reg, nil
}

// Served is a library with the modules of it that one tool resolves.
type Served struct {
	Library *registryv0.Library
	Modules []string
}

// ServedOutsideTheTool lists, per library that is not implicit, the modules
// the registry says the tool resolves. The implicit standard modules come
// with the tool itself.
func ServedOutsideTheTool(reg *registryv0.LibraryRegistry, tool registryv0.Tool) []Served {
	var served []Served
	for _, lib := range reg.GetLibrary() {
		if lib.GetImplicit() {
			continue
		}
		var modules []string
		for _, m := range lib.GetModule() {
			if slices.Contains(m.GetTool(), tool) {
				modules = append(modules, m.GetName())
			}
		}
		if len(modules) > 0 {
			served = append(served, Served{Library: lib, Modules: modules})
		}
	}
	return served
}
