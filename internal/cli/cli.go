package cli

import (
	"flag"
	"os"
)

const (
	DEFAULT_INPUT_DIR   = "./log"
	DEFAULT_OUTPUT_FILE = "report.json"
)

type Config struct {
	InputDir   string
	OutputFile string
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
