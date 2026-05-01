package models

import "time"

type Entry struct {
	IP      string
	Time    time.Time
	Method  string
	URL     string
	Status  int
	Size    int
	Referer string
	UA      string
	Latency float64
}
