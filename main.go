package main

import (
	"context"
	"fmt"
	"github.com/bear1278/log-handler/internal/cli"
	"github.com/bear1278/log-handler/internal/processor"
	"github.com/bear1278/log-handler/internal/reporter"
	"github.com/bear1278/log-handler/internal/scanner"
	"os"
	"os/signal"
	"time"
)

func main() {
	config, err := cli.ParseCommandLineArgs()
	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	go func() {
		<-sigChan
		fmt.Println("Получен сигнал прерывания...")
		cancel()
	}()
	start := time.Now()
	files, err := scanner.ScanLogDirectory(config.InputDir)
	if err != nil {
		fmt.Printf("Error of finding log files: %s", err)
		return
	}
	entries, err := processor.ProcessFilesConcurrently(ctx, files, 6)
	//entries, err := processor.ProcessMultipleFiles(files)
	if err != nil {
		fmt.Printf("Error of reding logs: %s", err)
		return
	}
	requestMap := processor.CorrelateRequests(entries)
	requests := processor.DetectFailedRequests(requestMap)
	requestReportList := make([]reporter.FailedRequestReport, 0)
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
			requestReport := reporter.FailedRequestReport{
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
	analysisResult := reporter.AnalysisResult{
		TotalEntriesProcessed: len(entries),
		FailedRequestsFound:   len(requests),
		ProcessingTimeSeconds: processTime,
		FailedRequests:        requestReportList,
	}
	err = reporter.WriteJSONReport(analysisResult, config.OutputFile)
	fmt.Println(err)
}
