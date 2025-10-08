package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zhaori96/ro-toolkit/pkg/grf"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: check-entry <grf-file> <filename>")
		os.Exit(1)
	}

	archive, err := grf.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer archive.Close()

	entry := archive.Get(os.Args[2])
	if entry == nil {
		log.Fatal("File not found")
	}

	fmt.Printf("Name: %s\n", entry.Name)
	fmt.Printf("Flags: 0x%02X\n", entry.Flags)
	fmt.Printf("SizeCompressed: %d\n", entry.SizeCompressed)
	fmt.Printf("SizeDecompressed: %d\n", entry.SizeDecompressed)
	fmt.Printf("SizeCompressedAlignment: %d\n", entry.SizeCompressedAlignment)
	fmt.Printf("Offset: %d\n", entry.Offset)
	fmt.Printf("IsFile: %v\n", entry.IsFile())
	fmt.Printf("IsEncrypted: %v\n", entry.IsEncrypted())
}
