package report

import (
	"encoding/json"
	"fmt"
)

type jsonRenderer struct{}

func (jsonRenderer) Render(data Data) ([]byte, error) {
	dataInBytes, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize report data to JSON: %w", err)
	}

	return append(dataInBytes, '\n'), nil
}
