package parser

import (
	"encoding/json"

	"github.com/solthoth/nginx-log-parser/internal/models"
)

type StringParser struct {
	data []string
}

func NewStringParser(data []string) *StringParser {
	return &StringParser{data: data}
}

func (p *StringParser) Parse() ([]models.LogEntry, error) {
	var entries []models.LogEntry
	for _, line := range p.data {
		var entry models.LogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
