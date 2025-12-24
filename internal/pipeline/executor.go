package pipeline

import (
	"fmt"
	"io"
)

// Executor executes a pipeline configuration
type Executor struct {
	splitterRegistry  *SplitterRegistry
	processorRegistry *Registry
}

// NewExecutor creates a new pipeline executor
func NewExecutor(splitterRegistry *SplitterRegistry, processorRegistry *Registry) *Executor {
	return &Executor{
		splitterRegistry:  splitterRegistry,
		processorRegistry: processorRegistry,
	}
}

// Execute executes a pipeline configuration
func (e *Executor) Execute(config *PipelineConfig, input io.Reader) error {
	// Create splitter from io.Reader
	splitter, err := e.splitterRegistry.Create(config.Splitter.Type, input, config.Splitter.Config)
	if err != nil {
		return fmt.Errorf("failed to create splitter %s: %w", config.Splitter.Type, err)
	}

	// Get stream from splitter
	stream := splitter.Stream()

	// Chain processors from steps
	for _, step := range config.Steps {
		processor, err := e.processorRegistry.Create(step.Type, step.Config)
		if err != nil {
			return fmt.Errorf("failed to create processor %s: %w", step.Type, err)
		}
		stream = processor.Process(stream)
	}

	// Consume the final stream
	for range stream {
		// Drain the stream
	}

	return nil
}
