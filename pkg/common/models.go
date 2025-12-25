package common

import "time"

type LogEntry struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`
	Service string    `json:"service"`
	Content string    `json:"sontent"`
	TraceId string    `json:"trace_id"`
	Host    string    `json:"host"`
}
