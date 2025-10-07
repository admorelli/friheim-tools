// GRF Tool - Command-line tool for working with GRF archives
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "list":
		listCommand()
	case "extract":
		extractCommand()
	case "info":
		infoCommand()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("GRF Tool - Command-line tool for GRF archives")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  grf-tool list <grf-file>              List all files in archive")
	fmt.Println("  grf-tool extract <grf-file> <file>    Extract a specific file")
	fmt.Println("  grf-tool info <grf-file>              Show archive information")
}

func listCommand() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: grf-tool list <grf-file>")
		os.Exit(1)
	}

	filename := os.Args[2]

	archive, err := grf.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	files := archive.List()
	for _, file := range files {
		fmt.Printf("%s\n", file.Name)
	}
}

func extractCommand() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: grf-tool extract <grf-file> <file> [output-file]")
		os.Exit(1)
	}

	grfFile := os.Args[2]
	targetFile := os.Args[3]
	var outputFile string
	if len(os.Args) >= 5 {
		outputFile = os.Args[4]
	} else {
		outputFile = filepath.Base(targetFile)
	}

	archive, err := grf.Open(grfFile)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	data, err := archive.Extract(targetFile)
	if err != nil {
		log.Fatalf("Failed to extract file: %v", err)
	}

	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		log.Fatalf("Failed to write output file: %v", err)
	}

	fmt.Printf("Extracted %s (%d bytes) to %s\n", targetFile, len(data), outputFile)
}

func infoCommand() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: grf-tool info <grf-file>")
		os.Exit(1)
	}

	filename := os.Args[2]

	archive, err := grf.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	fmt.Printf("GRF Archive: %s\n", filename)
	fmt.Printf("Version: 0x%04X\n", archive.Version())
	fmt.Printf("Files: %d\n", archive.FileCount())

	// Calculate total sizes
	var totalCompressed, totalDecompressed int64
	files := archive.List()
	for _, file := range files {
		totalCompressed += int64(file.SizeCompressed)
		totalDecompressed += int64(file.SizeDecompressed)
	}

	if totalDecompressed > 0 {
		ratio := float64(totalCompressed) / float64(totalDecompressed) * 100
		fmt.Printf("Total Compressed: %d bytes\n", totalCompressed)
		fmt.Printf("Total Decompressed: %d bytes\n", totalDecompressed)
		fmt.Printf("Compression Ratio: %.1f%%\n", ratio)
	}
}
