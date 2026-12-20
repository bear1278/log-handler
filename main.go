package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	LEVEL_WARNING       = "WARN"
	LEVEL_ERROR         = "ERROR"
	DEFAULT_INPUT_DIR   = "./log"
	DEFAULT_OUTPUT_FILE = "report.json"
)

type LogEntry struct {
	Timestamp time.Time
	Level     string
	Service   string
	Message   string
	RequestID string
	UserID    string
}

type AnalysisResult struct {
	TotalEntriesProcessed int                   `json:"total_entries_processed"`
	FailedRequestsFound   int                   `json:"failed_requests_found"`
	ProcessingTimeSeconds float64               `json:"processing_time_seconds"`
	FailedRequests        []FailedRequestReport `json:"failed_requests"`
}

type FailedRequestReport struct {
	RequestID      string   `json:"request_id"`
	FailingService string   `json:"failing_service"`
	ErrorMessage   string   `json:"error_message"`
	Timeline       []string `json:"timeline"`
}

type Config struct {
	InputDir   string
	OutputFile string
}

func main() {
	config, err := ParseCommandLineArgs()
	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}
	start := time.Now()
	files, err := ScanLogDirectory(config.InputDir)
	if err != nil {
		fmt.Printf("Error of finding log files: %s", err)
		return
	}
	entries, err := ProcessMultipleFiles(files)
	if err != nil {
		fmt.Printf("Error of reding logs: %s", err)
		return
	}
	requestMap := CorrelateRequests(entries)
	requests := DetectFailedRequests(requestMap)
	requestReportList := make([]FailedRequestReport, 0)
	for _, requestID := range requests {
		if entry, ok := FindFirstFailure(requestMap[requestID]); ok {
			timeline := SortTimelineByTimestamp(requestMap[requestID])
			timelineString := make([]string, len(timeline))
			for i, v := range timeline {
				timelineString[i] = fmt.Sprintf("%s [%s] %s: %s",
					v.Timestamp.Format(time.RFC3339),
					v.Level,
					v.Service,
					v.Message,
				)
			}
			requestReport := FailedRequestReport{
				RequestID:      requestID,
				FailingService: entry.Service,
				ErrorMessage:   entry.Message,
				Timeline:       timelineString,
			}
			requestReportList = append(requestReportList, requestReport)
		}
	}
	end := time.Now()
	processTime := float64(end.Sub(start)) / float64(time.Second)
	analysisResult := AnalysisResult{
		TotalEntriesProcessed: len(entries),
		FailedRequestsFound:   len(requests),
		ProcessingTimeSeconds: processTime,
		FailedRequests:        requestReportList,
	}
	err = WriteJSONReport(analysisResult, config.OutputFile)
	fmt.Println(err)
}

func ParseCommandLineArgs() (Config, error) {
	inputDir := flag.String("input-dir", DEFAULT_INPUT_DIR, "Directory containing .log files")
	outputFile := flag.String("output-file", DEFAULT_OUTPUT_FILE, "JSON output file path")
	flag.Parse()
	_, err := os.Stat(*inputDir)
	if err != nil {
		return Config{}, err
	}
	return Config{
		InputDir:   *inputDir,
		OutputFile: *outputFile,
	}, err
}

func WriteJSONReport(result AnalysisResult, filename string) error {
	data, _ := json.MarshalIndent(result, "", "  ")
	return os.WriteFile(filename, data, 0644)
}

func SortTimelineByTimestamp(entries []LogEntry) []LogEntry {
	copiedEntries := make([]LogEntry, len(entries))
	copy(copiedEntries, entries)
	sort.Slice(copiedEntries, func(i, j int) bool {
		return copiedEntries[i].Timestamp.Before(copiedEntries[j].Timestamp)
	})
	return copiedEntries
}

func DetectFailedRequests(correlatedRequests map[string][]LogEntry) []string {
	result := make([]string, len(correlatedRequests))
	for requestID := range correlatedRequests {
		for _, entry := range correlatedRequests[requestID] {
			if entry.Level == LEVEL_WARNING || entry.Level == LEVEL_ERROR {
				result = append(result, requestID)
				break
			}
		}
	}
	return result
}

func FindFirstFailure(requestEntries []LogEntry) (LogEntry, bool) {
	copiedEntries := SortTimelineByTimestamp(requestEntries)
	for _, entry := range copiedEntries {
		if entry.Level == LEVEL_WARNING || entry.Level == LEVEL_ERROR {
			return entry, true
		}
	}
	return LogEntry{}, false
}

func CorrelateRequests(entries []LogEntry) map[string][]LogEntry {
	result := make(map[string][]LogEntry)
	for _, entry := range entries {
		if entry.RequestID == "" {
			continue
		}
		if _, ok := result[entry.RequestID]; !ok {
			result[entry.RequestID] = make([]LogEntry, 0)
		}
		result[entry.RequestID] = append(result[entry.RequestID], entry)
	}
	return result
}

func ScanLogDirectory(dirPath string) ([]string, error) {
	var logFiles []string

	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".log") {
			logFiles = append(logFiles, path)
		}
		return nil
	})

	return logFiles, err
}

func ProcessMultipleFiles(filePaths []string) ([]LogEntry, error) {
	result := make([]LogEntry, 0)
	for _, filePath := range filePaths {
		entries, err := ReadLogFile(filePath)
		if err == nil {
			result = append(result, entries...)
		}
	}
	return result, nil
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
