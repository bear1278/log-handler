package parser

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

const (
	requestRegex = `request_id=([a-zA-Z0-9_]+)`
	userRegex    = `user_id=([a-zA-Z0-9_]+)`
	mainRegex    = `^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2}))\s+\[([A-Z]+)\]\s+(\S+?): (.*\S), request_id=`
)

var (
	mainRe    = regexp.MustCompile(mainRegex)
	userRe    = regexp.MustCompile(userRegex)
	requestRe = regexp.MustCompile(requestRegex)
)

type LogEntry struct {
	Timestamp time.Time
	Level     string
	Service   string
	Message   string
	RequestID string
	UserID    string
}

func ParseLogLine(line string) (LogEntry, error) {
	logEntry := LogEntry{}
	matches := mainRe.FindStringSubmatch(line)
	if len(matches) > 4 {
		timestamp, err := time.Parse(time.RFC3339, matches[1])
		if err != nil {
			return logEntry, err
		}
		logEntry.Timestamp = timestamp
		logEntry.Level = strings.ToUpper(matches[2])
		logEntry.Service = matches[3]
		logEntry.Message = matches[4]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	matches = userRe.FindStringSubmatch(line)
	if len(matches) > 1 {
		logEntry.UserID = matches[1]
	}
	matches = requestRe.FindStringSubmatch(line)
	if len(matches) > 1 {
		logEntry.RequestID = matches[1]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	return logEntry, nil
}
