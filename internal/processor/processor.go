package processor

import (
	"bufio"
	"context"
	"github.com/bear1278/log-handler/internal/parser"
	"os"
	"sort"
	"sync"
)

const (
	LEVEL_WARNING = "WARN"
	LEVEL_ERROR   = "ERROR"
)

func ReadLogFile(filepath string) ([]parser.LogEntry, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	entries := make([]parser.LogEntry, 0)
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		line := scan.Text()
		entry, err := parser.ParseLogLine(line)
		if err == nil {
			entries = append(entries, entry)
		}
	}
	if err = scan.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func ProcessMultipleFiles(filePaths []string) ([]parser.LogEntry, error) {
	result := make([]parser.LogEntry, 0)
	for _, filePath := range filePaths {
		entries, err := ReadLogFile(filePath)
		if err == nil {
			result = append(result, entries...)
		}
	}
	return result, nil
}

func CorrelateRequests(entries []parser.LogEntry) map[string][]parser.LogEntry {
	result := make(map[string][]parser.LogEntry)
	for _, entry := range entries {
		if entry.RequestID == "" {
			continue
		}
		if _, ok := result[entry.RequestID]; !ok {
			result[entry.RequestID] = make([]parser.LogEntry, 0)
		}
		result[entry.RequestID] = append(result[entry.RequestID], entry)
	}
	return result
}

func DetectFailedRequests(correlatedRequests map[string][]parser.LogEntry) []string {
	result := make([]string, 0)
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

func FindFirstFailure(requestEntries []parser.LogEntry) (parser.LogEntry, bool) {
	copiedEntries := SortTimelineByTimestamp(requestEntries)
	for _, entry := range copiedEntries {
		if entry.Level == LEVEL_WARNING || entry.Level == LEVEL_ERROR {
			return entry, true
		}
	}
	return parser.LogEntry{}, false
}

func SortTimelineByTimestamp(entries []parser.LogEntry) []parser.LogEntry {
	copiedEntries := make([]parser.LogEntry, len(entries))
	copy(copiedEntries, entries)
	sort.Slice(copiedEntries, func(i, j int) bool {
		return copiedEntries[i].Timestamp.Before(copiedEntries[j].Timestamp)
	})
	return copiedEntries
}

func ProcessFilesConcurrently(ctx context.Context, filePaths []string, numWorkers int) ([]parser.LogEntry, error) {
	jobs := make(chan string, 100)
	results := make(chan []parser.LogEntry, 100)
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fileWorker(ctx, jobs, results)
		}()
	}
	go func() {
		defer close(jobs)
		for _, filePath := range filePaths {
			select {
			case jobs <- filePath:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()
	entries := make([]parser.LogEntry, 0)
	for result := range results {
		entries = append(entries, result...)
	}
	if err := ctx.Err(); err != nil {
		return entries, err
	}
	return entries, nil
}

func fileWorker(ctx context.Context, jobs <-chan string, results chan<- []parser.LogEntry) {
	for path := range jobs {
		entries, err := ReadLogFile(path)
		if err != nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case results <- entries:
		}
	}
}
