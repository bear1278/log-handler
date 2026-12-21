package cli

import (
	"flag"
	"fmt"
	"os"
)

const (
	DefaultInputDir   = "./log"
	DefaultOutputFile = "report.json"
)

type Config struct {
	InputDir   string
	OutputFile string
}

func ParseCommandLineArgs() (Config, error) {
	inputDir := flag.String("input-dir", DefaultInputDir, "Directory containing .log files")
	outputFile := flag.String("output-file", DefaultOutputFile, "JSON output file path")
	flag.Parse()
	info, err := os.Stat(*inputDir)
	if err != nil {
		return Config{}, err
	}
	if !info.IsDir() {
		return Config{}, fmt.Errorf("%s is not a directory", *inputDir)
	}
	return Config{
		InputDir:   *inputDir,
		OutputFile: *outputFile,
	}, err
}
