package transformers

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// FieldRenamer renames fields for consistency
type FieldRenamer struct {
	oldName string
	newName string
}

// NewFieldRenamer creates a new field renamer
func NewFieldRenamer(config map[string]interface{}) (*FieldRenamer, error) {
	oldName, ok := config["old_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "old_name", Message: "old_name is required"}
	}

	newName, ok := config["new_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "new_name", Message: "new_name is required"}
	}

	return &FieldRenamer{
		oldName: oldName,
		newName: newName,
	}, nil
}

// Process implements Processor interface
func (fr *FieldRenamer) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Clone record
			newRecord := record.Clone()

			// Get old field
			oldField, exists := newRecord.GetField(fr.oldName)
			if !exists {
				// Field doesn't exist, pass through unchanged
				output <- newRecord
				continue
			}

			// Remove old field and add with new name
			// Since we can't directly remove, we'll rebuild the record
			renamedRecord := types.NewRecord()

			// Copy all fields except the one being renamed
			for _, field := range record.Fields() {
				if field.Name != fr.oldName {
					renamedRecord.AddField(field.Name, field.Type, field.Value)
				}
			}

			// Add field with new name
			renamedRecord.AddField(fr.newName, oldField.Type, oldField.Value)

			output <- renamedRecord
		}
	}()

	return output
}
