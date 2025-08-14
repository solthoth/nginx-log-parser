package main

import (
	"flag"
	"fmt"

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
	for _, line := range data {
		fmt.Println("Log entry:", line)
	}
}