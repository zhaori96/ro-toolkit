// Example: List contents of a GRF archive
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: list-grf <grf-file>")
		os.Exit(1)
	}

	filename := os.Args[1]

	// Open GRF archive
	archive, err := grf.Open(filename)
	if err != nil {
		log.Fatalf("Failed to open GRF: %v", err)
	}
	defer archive.Close()

	// Print archive info
	fmt.Printf("GRF Archive: %s\n", filename)
	fmt.Printf("Version: 0x%04X\n", archive.Version())
	fmt.Printf("Files: %d\n\n", archive.FileCount())

	// List all files
	files := archive.List()
	fmt.Println("Files:")
	for _, file := range files {
		fmt.Printf("  %s (%d bytes, %.1f%% compressed)\n",
			file.Name,
			file.SizeDecompressed,
			file.CompressionRatio())
	}
}
