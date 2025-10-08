package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test-extraction-rate <grf-file>")
		os.Exit(1)
	}

	archive, err := grf.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer archive.Close()

	entries := archive.List()

	// Count by flags
	flagCounts := make(map[byte]int)
	successCounts := make(map[byte]int)
	failedCounts := make(map[byte]int)

	total := 0
	success := 0
	failed := 0

	for _, entry := range entries {
		flagCounts[entry.Flags]++
		total++

		// Try to extract
		_, err := archive.Extract(entry.Name)
		if err != nil {
			failedCounts[entry.Flags]++
			failed++
			if failed <= 10 {
				fmt.Printf("FAIL: %s (flag 0x%02X): %v\n", entry.Name, entry.Flags, err)
			}
		} else {
			successCounts[entry.Flags]++
			success++
		}

		// Progress indicator
		if total%10000 == 0 {
			fmt.Printf("Progress: %d/%d (%.1f%%)\n", total, len(entries), float64(total)/float64(len(entries))*100)
		}
	}

	fmt.Println("\n=== EXTRACTION RESULTS ===")
	fmt.Printf("Total files: %d\n", total)
	fmt.Printf("Successful: %d (%.2f%%)\n", success, float64(success)/float64(total)*100)
	fmt.Printf("Failed: %d (%.2f%%)\n\n", failed, float64(failed)/float64(total)*100)

	fmt.Println("Breakdown by flag:")
	for flag := byte(0); flag <= 0x0F; flag++ {
		if flagCounts[flag] > 0 {
			fmt.Printf("  Flag 0x%02X: %d files, %d success (%.1f%%), %d failed\n",
				flag, flagCounts[flag], successCounts[flag],
				float64(successCounts[flag])/float64(flagCounts[flag])*100,
				failedCounts[flag])
		}
	}
}
