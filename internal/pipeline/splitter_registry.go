package pipeline

import (
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
	"io"
)

// SplitterConstructor is a function that creates a new splitter instance from io.Reader and configuration
type SplitterConstructor func(reader io.Reader, config map[string]interface{}) (types.Source, error)

// SplitterRegistry holds all registered splitters
type SplitterRegistry struct {
	constructors map[string]SplitterConstructor
}

// NewSplitterRegistry creates a new splitter registry
func NewSplitterRegistry() *SplitterRegistry {
	return &SplitterRegistry{
		constructors: make(map[string]SplitterConstructor),
	}
}

// Register registers a splitter constructor
func (r *SplitterRegistry) Register(name string, constructor SplitterConstructor) {
	r.constructors[name] = constructor
}

// Create creates a splitter instance by name
func (r *SplitterRegistry) Create(name string, reader io.Reader, config map[string]interface{}) (types.Source, error) {
	constructor, exists := r.constructors[name]
	if !exists {
		return nil, fmt.Errorf("unknown splitter: %s", name)
	}
	return constructor(reader, config)
}

// GetRegistered returns all registered splitter names
func (r *SplitterRegistry) GetRegistered() []string {
	names := make([]string, 0, len(r.constructors))
	for name := range r.constructors {
		names = append(names, name)
	}
	return names
}
