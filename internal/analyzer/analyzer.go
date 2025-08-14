package analyzer

import (
	"github.com/solthoth/nginx-log-parser/internal/models"
)

type Analyzer struct {
	entries []models.LogEntry
}

func NewAnalyzer(entries []models.LogEntry) *Analyzer {
	return &Analyzer{
		entries: entries,
	}
}

func (a *Analyzer) GetResults() *models.LogResults {
	results := &models.LogResults{
		Success:      0,
		ClientErrors: 0,
		ServerErrors: 0,
		BytesSent:    0,
		Requests:     make(map[string]int),
	}

	for _, entry := range a.entries {
		results.BytesSent += entry.BytesSent
		results.Requests[entry.RequestURI]++

		switch {
		case entry.ResponseCode >= 200 && entry.ResponseCode < 400:
			results.Success++
		case entry.ResponseCode >= 400 && entry.ResponseCode < 500:
			results.ClientErrors++
		case entry.ResponseCode >= 500:
			results.ServerErrors++
		}
	}

	return results
}