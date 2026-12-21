package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/bear1278/log-handler/internal/cli"
	"github.com/bear1278/log-handler/internal/processor"
	"github.com/bear1278/log-handler/internal/reporter"
	"github.com/bear1278/log-handler/internal/scanner"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	config, err := cli.ParseCommandLineArgs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		<-sigChan
		cancel()
	}()
	defer signal.Stop(sigChan)
	start := time.Now()
	files, err := scanner.ScanLogDirectory(config.InputDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error of finding log files: %s\n", err)
		os.Exit(1)
	}
	entries, err := processor.ProcessFilesConcurrently(ctx, files, runtime.NumCPU())
	canceled := errors.Is(err, context.Canceled)
	if err != nil && !canceled {
		var joined interface{ Unwrap() []error }
		if errors.As(err, &joined) {
			for _, fe := range joined.Unwrap() {
				fmt.Fprintf(os.Stderr, "Warning: skipping file: %v\n", fe)
			}
		} else {
			fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		}
	}
	if canceled {
		fmt.Fprintln(os.Stderr, "Interrupted: report is incomplete")
	}
	requestMap := processor.CorrelateRequests(entries)
	requests := processor.DetectFailedRequests(requestMap)
	analysisResult := reporter.BuildReport(requests, requestMap, start, len(entries))
	err = reporter.WriteJSONReport(analysisResult, config.OutputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}
