package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: extract-multiple <grf-file>")
		fmt.Println("\nThis example demonstrates:")
		fmt.Println("  1. ExtractMultiple() - Extract specific files")
		fmt.Println("  2. ExtractMultiplePattern() - Extract files matching a pattern")
		fmt.Println("  3. Progress callbacks - Track extraction progress")
		os.Exit(1)
	}

	grfFile := os.Args[1]

	// Open the GRF archive
	archive, err := grf.Open(grfFile)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	// Display archive info
	info := archive.GetInfo()
	fmt.Printf("Archive Info:\n")
	fmt.Printf("  Version: 0x%04X\n", info.Version)
	fmt.Printf("  Total Files: %d\n", info.FileCount)
	fmt.Printf("  Compressed Size: %.2f MB\n", float64(info.TotalSizeCompressed)/1024/1024)
	fmt.Printf("  Uncompressed Size: %.2f MB\n", float64(info.TotalSizeUncompressed)/1024/1024)
	fmt.Printf("  Avg Compression: %.1f%%\n", info.AverageCompressionRatio)
	fmt.Printf("  Encrypted Files: %d\n\n", info.EncryptedFiles)

	// Example 1: Extract specific files
	fmt.Println("Example 1: Extracting specific files...")
	files := []string{
		"data\\texture\\À¯ÀúÀÎÅÍÆäÀÌ½º\\basic_interface\\btn_close.bmp",
		"data\\texture\\À¯ÀúÀÎÅÍÆäÀÌ½º\\basic_interface\\btn_minimized.bmp",
	}

	results, errors := archive.ExtractMultiple(files)
	fmt.Printf("  Extracted: %d files\n", len(results))
	fmt.Printf("  Errors: %d\n", len(errors))
	for name, data := range results {
		fmt.Printf("    - %s (%d bytes)\n", name, len(data))
	}
	if len(errors) > 0 {
		fmt.Println("  Errors:")
		for name, err := range errors {
			fmt.Printf("    - %s: %v\n", name, err)
		}
	}
	fmt.Println()

	// Example 2: Extract files matching a pattern with progress
	fmt.Println("Example 2: Extracting all .txt files with progress...")

	progressCallback := func(current, total int) bool {
		percent := float64(current) / float64(total) * 100
		fmt.Printf("\r  Progress: %d/%d (%.1f%%)", current, total, percent)
		return true // continue
	}

	results, errors = archive.ExtractMultiplePatternWithProgress("*.txt", progressCallback)
	fmt.Printf("\n  Extracted: %d files\n", len(results))
	if len(errors) > 0 {
		fmt.Printf("  Errors: %d\n", len(errors))
	}
	fmt.Println()

	// Example 3: Find and extract sprite files
	fmt.Println("Example 3: Finding sprite files...")
	entries := archive.Find("data\\sprite\\*.spr")
	fmt.Printf("  Found %d .spr files\n", len(entries))

	if len(entries) > 0 {
		// Show first 5
		fmt.Println("  First 5 files:")
		for i := 0; i < len(entries) && i < 5; i++ {
			entry := entries[i]
			fmt.Printf("    - %s (%.2f KB)\n", entry.Name, float64(entry.SizeDecompressed)/1024)
		}
	}
	fmt.Println()

	// Example 4: Extract with cancellation
	fmt.Println("Example 4: Extract with cancellation after 10 files...")
	cancelCallback := func(current, total int) bool {
		fmt.Printf("\r  Progress: %d/%d", current, total)
		return current < 10 // cancel after 10 files
	}

	results, _ = archive.ExtractMultiplePatternWithProgress("*.bmp", cancelCallback)
	fmt.Printf("\n  Extracted: %d files (cancelled)\n", len(results))
	fmt.Println()

	fmt.Println("Done!")
}
