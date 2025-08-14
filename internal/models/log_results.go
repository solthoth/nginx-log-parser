package models

type LogResults struct {
	Success      int
	ClientErrors int
	ServerErrors int
	BytesSent    int
	Requests     map[string]int
}

func (e *LogResults) BytesSentInGigabytes() float64 {
	return float64(e.BytesSent) / (1024 * 1024 * 1024)
}