package dal

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// ReadJSONFile reads JSON data from a file and unmarshals it into the provided data structure.
func ReadJSONFile(filename string, data interface{}) error {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File does not exist, so we'll treat it as empty
		}
		return fmt.Errorf("could not open file %s: %v", filename, err)
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return fmt.Errorf("could not read file %s: %v", filename, err)
	}

	if len(bytes) > 0 {
		if err := json.Unmarshal(bytes, data); err != nil {
			return fmt.Errorf("could not unmarshal JSON from %s: %v", filename, err)
		}
	}
	return nil
}

// WriteJSONFile marshals the provided data structure into JSON and writes it to a file.
func WriteJSONFile(filename string, data interface{}) error {
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("could not marshal data to JSON: %v", err)
	}

	if err := os.WriteFile(filename, bytes, 0644); err != nil {
		return fmt.Errorf("could not write to file %s: %v", filename, err)
	}
	return nil
}
