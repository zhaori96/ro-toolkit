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
	case "extract-all":
		extractAllCommand()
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
	fmt.Println("  grf-tool list <grf-file> [pattern]         List files (optionally filter by pattern)")
	fmt.Println("  grf-tool extract <grf-file> <file> [out]   Extract a specific file")
	fmt.Println("  grf-tool extract-all <grf-file> [outdir]   Extract all files")
	fmt.Println("  grf-tool info <grf-file>                   Show archive information")
	fmt.Println()
	fmt.Println("Patterns support wildcards: * (any chars) and ? (single char)")
}

func listCommand() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: grf-tool list <grf-file> [pattern]")
		os.Exit(1)
	}

	filename := os.Args[2]
	var pattern string
	if len(os.Args) >= 4 {
		pattern = os.Args[3]
	}

	archive, err := grf.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	var files []*grf.Entry
	if pattern != "" {
		files = archive.Find(pattern)
		fmt.Printf("Files matching pattern '%s':\n", pattern)
	} else {
		files = archive.List()
	}

	for _, file := range files {
		fmt.Printf("%s\n", file.Name)
	}

	if pattern != "" {
		fmt.Printf("\nTotal: %d files\n", len(files))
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

func extractAllCommand() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: grf-tool extract-all <grf-file> [output-dir]")
		os.Exit(1)
	}

	grfFile := os.Args[2]
	outputDir := "extracted"
	if len(os.Args) >= 4 {
		outputDir = os.Args[3]
	}

	archive, err := grf.Open(grfFile)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	info := archive.GetInfo()
	fmt.Printf("Extracting %d files to %s/\n", info.FileCount, outputDir)

	// Progress callback
	var lastPercent int
	callback := func(current, total int) bool {
		percent := int(float64(current) / float64(total) * 100)
		if percent != lastPercent {
			fmt.Printf("\rProgress: %d%% (%d/%d)", percent, current, total)
			lastPercent = percent
		}
		return true
	}

	results, errors := archive.ExtractAllWithProgress(callback)
	fmt.Println() // New line after progress

	// Write files to disk
	successCount := 0
	for filename, data := range results {
		outPath := filepath.Join(outputDir, filename)

		// Create directories if needed
		if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create dir for %s: %v\n", filename, err)
			continue
		}

		// Write file
		if err := os.WriteFile(outPath, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write %s: %v\n", filename, err)
			continue
		}
		successCount++
	}

	fmt.Printf("\nExtracted: %d files\n", successCount)
	if len(errors) > 0 {
		fmt.Printf("Errors: %d files\n", len(errors))
	}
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

	info := archive.GetInfo()

	fmt.Printf("GRF Archive: %s\n", filename)
	fmt.Printf("Version: 0x%04X\n", info.Version)
	fmt.Printf("Files: %d\n", info.FileCount)
	fmt.Printf("Encrypted Files: %d\n", info.EncryptedFiles)
	fmt.Printf("Total Compressed: %.2f MB\n", float64(info.TotalSizeCompressed)/1024/1024)
	fmt.Printf("Total Uncompressed: %.2f MB\n", float64(info.TotalSizeUncompressed)/1024/1024)
	fmt.Printf("Avg Compression: %.1f%%\n", info.AverageCompressionRatio)
}
