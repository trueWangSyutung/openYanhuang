package ai

import (
	_ "embed"
	"encoding/json"
)

//go:embed golden_cases.json
var goldenCasesJSON []byte

type GoldenCase struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	SQL      string   `json:"sql"`
	Tables   []string `json:"tables"`
	Columns  []string `json:"columns"`
}

func GoldenCases() ([]GoldenCase, error) {
	var cases []GoldenCase
	if err := json.Unmarshal(goldenCasesJSON, &cases); err != nil {
		return nil, err
	}
	return cases, nil
}
