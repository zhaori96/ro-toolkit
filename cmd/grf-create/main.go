package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: grf-create <output.grf> <file1> [file2] ...")
		fmt.Println("   or: grf-create <output.grf> --dir <directory> [prefix]")
		os.Exit(1)
	}

	outputFile := os.Args[1]
	writer := grf.NewWriter(grf.Version0x200)

	// Check if --dir flag is used
	if len(os.Args) >= 4 && os.Args[2] == "--dir" {
		directory := os.Args[3]
		prefix := ""
		if len(os.Args) >= 5 {
			prefix = os.Args[4]
		}

		fmt.Printf("Adding directory: %s (prefix: %s)\n", directory, prefix)
		if err := writer.AddDirectory(directory, prefix); err != nil {
			log.Fatalf("Failed to add directory: %v", err)
		}
	} else {
		// Add individual files
		for i := 2; i < len(os.Args); i++ {
			filePath := os.Args[i]
			fmt.Printf("Adding file: %s\n", filePath)

			// Use filename as the GRF path
			if err := writer.AddFile(filePath, filePath); err != nil {
				log.Fatalf("Failed to add file %s: %v", filePath, err)
			}
		}
	}

	fmt.Printf("Saving GRF to: %s\n", outputFile)
	if err := writer.Save(outputFile); err != nil {
		log.Fatalf("Failed to save GRF: %v", err)
	}

	fmt.Println("GRF created successfully!")
}
