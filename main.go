package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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
	entries, err := ReadLogFile("./test.log")
	if err != nil {
		fmt.Printf("Error of reding log: %s", err)
		return
	}
	fmt.Println(entries)
}

func ReadLogFile(filepath string) ([]LogEntry, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	entries := make([]LogEntry, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		entry, err := ParseLogLine(line)
		if err == nil {
			entries = append(entries, entry)
		}
	}
	if err = scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func ParseLogLine(line string) (LogEntry, error) {
	logEntry := LogEntry{}
	re := regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}.\w{4})\s+\[([A-Z]+)\]\s+(.+): ([A-Za-z0-9\s]+)`)
	matches := re.FindStringSubmatch(line)
	if len(matches) > 3 {
		timestamp, err := time.Parse(time.RFC3339, matches[1])
		if err != nil {
			return logEntry, err
		}
		logEntry.Timestamp = timestamp
		logEntry.Level = matches[2]
		logEntry.Service = matches[3]
		logEntry.Message = matches[4]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	re = regexp.MustCompile(`user_id=([a-zA-Z0-9_]+)`)
	matches = re.FindStringSubmatch(line)
	if len(matches) > 1 {
		logEntry.UserID = matches[1]
	}
	re = regexp.MustCompile(`request_id=([a-zA-Z0-9_]+)`)
	matches = re.FindStringSubmatch(line)
	if len(matches) > 1 {
		logEntry.RequestID = matches[1]
	} else {
		return LogEntry{}, errors.New("invalid log line")
	}
	return logEntry, nil
}
