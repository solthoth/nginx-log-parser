package main

import (
	"flag"
	"fmt"

	"github.com/solthoth/nginx-log-parser/internal/analyzer"
	"github.com/solthoth/nginx-log-parser/internal/parser"
	"github.com/solthoth/nginx-log-parser/internal/reader"
)

func main() {
	inputFile := flag.String("input", "access.log", "Input log file")
	flag.Parse()

	fmt.Println("Log file:", *inputFile)

	// Parse the log file and extract relevant information
	reader := reader.NewFileReader(*inputFile)
	data, err := reader.Read()
	if err != nil {
		fmt.Println("Error reading log file:", err)
		return
	}

	// Process the extracted information based on requirements
	parser := parser.NewStringParser(data)
	entries, err := parser.Parse()
	if err != nil {
		fmt.Println("Error parsing log data:", err)
		return
	}

	logAnalyzer := analyzer.NewAnalyzer(entries)
	logResults := logAnalyzer.GetResults()
	bytesSent := logResults.BytesSentInGigabytes()
	fmt.Printf("Log analysis results:\nSuccess status codes: %d\nClient error status codes: %d\nServer error status codes: %d\nBytes sent: %.0f GB\n",
		logResults.Success, logResults.ClientErrors, logResults.ServerErrors, bytesSent)
	for key, value := range logResults.Requests {
		fmt.Printf("Request: %s, Count: %d\n", key, value)
	}
}