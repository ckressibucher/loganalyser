package pipeline

import (
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// PrimitiveConstructor is a function that creates a new primitive instance from configuration
type PrimitiveConstructor func(config map[string]interface{}) (types.Processor, error)

// Registry holds all registered primitives
type Registry struct {
	constructors map[string]PrimitiveConstructor
}

// NewRegistry creates a new primitive registry
func NewRegistry() *Registry {
	return &Registry{
		constructors: make(map[string]PrimitiveConstructor),
	}
}

// Register registers a primitive constructor
func (r *Registry) Register(name string, constructor PrimitiveConstructor) {
	r.constructors[name] = constructor
}

// Create creates a primitive instance by name
func (r *Registry) Create(name string, config map[string]interface{}) (types.Processor, error) {
	constructor, exists := r.constructors[name]
	if !exists {
		return nil, fmt.Errorf("unknown primitive: %s", name)
	}
	return constructor(config)
}

// GetRegistered returns all registered primitive names
func (r *Registry) GetRegistered() []string {
	names := make([]string, 0, len(r.constructors))
	for name := range r.constructors {
		names = append(names, name)
	}
	return names
}
