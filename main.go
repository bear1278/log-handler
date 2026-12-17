package main

import (
	"errors"
	"fmt"
	"regexp"
	"time"
)

type LogEntry struct {
	Timestamp time.Time
	Level     string
	Service   string
	Message   string
	RequestID string
	UserID    string
}

func main() {
	fmt.Println(ParseLogLine("2023-12-25T14:30:15.123Z [INFO] user-service: User authenticated, request_id=req_abc123, user_id=12345"))
}

func ParseLogLine(line string) (LogEntry, error) {
	logEntry := LogEntry{}
	re := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}.\w{4})\s+\[([A-Z]+)\]\s+(.+): ([A-Za-z0-9\s]+)`)
	matches := re.FindStringSubmatch(line)
	fmt.Println(matches)
	if len(matches) > 3 {
		timestamp, err := time.Parse(time.RFC3339, matches[1])
		if err != nil {
			return logEntry, err
		}
		logEntry.Timestamp = timestamp
		logEntry.Level = matches[2]
		logEntry.Service = matches[3]
		logEntry.Message = matches[4]
		logEntry.RequestID = matches[5]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	re = regexp.MustCompile(`user_id=([a-zA-Z0-9_]+)`)
	matches = re.FindStringSubmatch(line)
	if len(matches) > 1 {
		logEntry.UserID = matches[1]
	}
	re = regexp.MustCompile(`request_id=([a-zA-Z0-9_]+)`)
	matches = re.FindStringSubmatch(matches[6])
	if len(matches) > 1 {
		logEntry.UserID = matches[1]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	return logEntry, nil
}
