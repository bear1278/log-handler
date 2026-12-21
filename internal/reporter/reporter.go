package reporter

import (
	"encoding/json"
	"fmt"
	"github.com/bear1278/log-handler/internal/parser"
	"github.com/bear1278/log-handler/internal/processor"
	"os"
	"time"
)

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

func BuildReport(requests []string,
	requestMap map[string][]parser.LogEntry,
	start time.Time,
	totalEntriesProcessed int,
) AnalysisResult {
	requestReportList := make([]FailedRequestReport, 0)
	for _, requestID := range requests {
		if entry, ok := processor.FindFirstFailure(requestMap[requestID]); ok {
			timeline := processor.SortTimelineByTimestamp(requestMap[requestID])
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
	return AnalysisResult{
		TotalEntriesProcessed: totalEntriesProcessed,
		FailedRequestsFound:   len(requests),
		ProcessingTimeSeconds: processTime,
		FailedRequests:        requestReportList,
	}
}

func WriteJSONReport(result AnalysisResult, filename string) error {
	data, _ := json.MarshalIndent(result, "", "  ")
	return os.WriteFile(filename, data, 0644)
}
