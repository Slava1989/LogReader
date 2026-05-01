package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"Slava1989/LogReader/models"
)

var logRe = regexp.MustCompile(
	`^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+) [^"]*" (\d+) (\d+) "([^"]*)" "([^"]*)" ([\d.]+)$`,
)

const tsLayout = "02/Jan/2006:15:04:05 -0700"

func ParseLine(line string) (models.Entry, error) {
	m := logRe.FindStringSubmatch(line)
	if m == nil {
		return models.Entry{}, fmt.Errorf("malformed line")
	}
	ts, err := time.Parse(tsLayout, m[2])
	if err != nil {
		return models.Entry{}, fmt.Errorf("bad timestamp %q: %w", m[2], err)
	}
	status, _ := strconv.Atoi(m[5])
	size, _ := strconv.Atoi(m[6])
	latency, _ := strconv.ParseFloat(m[9], 64)
	return models.Entry{
		IP:      m[1],
		Time:    ts,
		Method:  m[3],
		URL:     m[4],
		Status:  status,
		Size:    size,
		Referer: m[7],
		UA:      m[8],
		Latency: latency,
	}, nil
}
