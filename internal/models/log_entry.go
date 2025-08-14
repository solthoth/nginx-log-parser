package models

type LogEntry struct {
	Time         string `json:"time"`
	RemoteIP     string `json:"remote_ip"`
	RemoteUser   string `json:"remote_user"`
	RequestURI   string `json:"request"`
	ResponseCode int    `json:"response"`
	BytesSent    int    `json:"bytes"`
	Referer      string `json:"referer"`
	Agent        string `json:"agent"`
}
