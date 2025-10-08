package main

import (
	"fmt"
	"image/color"
	"os"
	"strconv"

	"github.com/zhaori96/ro-toolkit/pkg/pal"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "info":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pal-tool info <palette.pal>")
			os.Exit(1)
		}
		infoCommand(os.Args[2])

	case "get":
		if len(os.Args) < 4 {
			fmt.Println("Usage: pal-tool get <palette.pal> <index>")
			os.Exit(1)
		}
		getCommand(os.Args[2], os.Args[3])

	case "set":
		if len(os.Args) < 7 {
			fmt.Println("Usage: pal-tool set <palette.pal> <index> <r> <g> <b> [a]")
			os.Exit(1)
		}
		setCommand(os.Args[2:])

	case "create":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pal-tool create <output.pal>")
			os.Exit(1)
		}
		createCommand(os.Args[2])

	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("PAL Tool - Manipulate Ragnarok Online palette files")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  pal-tool info <palette.pal>                   - Show palette information")
	fmt.Println("  pal-tool get <palette.pal> <index>            - Get color at index")
	fmt.Println("  pal-tool set <palette.pal> <index> <r> <g> <b> [a] - Set color at index")
	fmt.Println("  pal-tool create <output.pal>                  - Create new palette")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  pal-tool info palette.pal")
	fmt.Println("  pal-tool get palette.pal 127")
	fmt.Println("  pal-tool set palette.pal 127 255 0 0 255")
	fmt.Println("  pal-tool create new.pal")
}

func infoCommand(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	palette, err := pal.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding palette: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Palette: %s\n", filename)
	fmt.Printf("Colors: %d\n", pal.PaletteSize)
	fmt.Printf("Size: %d bytes\n", pal.PaletteDataSize)
	fmt.Println()
	fmt.Println("First 16 colors:")

	for i := 0; i < 16; i++ {
		c, _ := palette.GetColor(i)
		fmt.Printf("  [%3d] R:%3d G:%3d B:%3d A:%3d", i, c.R, c.G, c.B, c.A)
		if i == 0 {
			fmt.Print(" (transparent)")
		}
		fmt.Println()
	}

	fmt.Println()
	fmt.Println("Last 4 colors:")
	for i := 252; i < 256; i++ {
		c, _ := palette.GetColor(i)
		fmt.Printf("  [%3d] R:%3d G:%3d B:%3d A:%3d\n", i, c.R, c.G, c.B, c.A)
	}
}

func getCommand(filename, indexStr string) {
	index, err := strconv.Atoi(indexStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid index: %v\n", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	palette, err := pal.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding palette: %v\n", err)
		os.Exit(1)
	}

	c, err := palette.GetColor(index)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting color: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Color at index %d:\n", index)
	fmt.Printf("  R: %3d\n", c.R)
	fmt.Printf("  G: %3d\n", c.G)
	fmt.Printf("  B: %3d\n", c.B)
	fmt.Printf("  A: %3d\n", c.A)
	fmt.Printf("  Hex: #%02X%02X%02X%02X\n", c.R, c.G, c.B, c.A)
}

func setCommand(args []string) {
	filename := args[0]
	indexStr := args[1]
	rStr := args[2]
	gStr := args[3]
	bStr := args[4]
	aStr := "255"
	if len(args) > 5 {
		aStr = args[5]
	}

	index, err := strconv.Atoi(indexStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid index: %v\n", err)
		os.Exit(1)
	}

	r, err := strconv.Atoi(rStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid R value: %v\n", err)
		os.Exit(1)
	}

	g, err := strconv.Atoi(gStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid G value: %v\n", err)
		os.Exit(1)
	}

	b, err := strconv.Atoi(bStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid B value: %v\n", err)
		os.Exit(1)
	}

	a, err := strconv.Atoi(aStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid A value: %v\n", err)
		os.Exit(1)
	}

	// Validate values
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 || a < 0 || a > 255 {
		fmt.Fprintf(os.Stderr, "Color values must be between 0 and 255\n")
		os.Exit(1)
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	palette, err := pal.Decode(data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding palette: %v\n", err)
		os.Exit(1)
	}

	c := color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
	if err := palette.SetColor(index, c); err != nil {
		fmt.Fprintf(os.Stderr, "Error setting color: %v\n", err)
		os.Exit(1)
	}

	encoded := palette.Encode()
	if err := os.WriteFile(filename, encoded, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Set color at index %d to R:%d G:%d B:%d A:%d\n", index, r, g, b, a)
}

func createCommand(filename string) {
	palette := pal.NewPalette()
	encoded := palette.Encode()

	if err := os.WriteFile(filename, encoded, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created new palette: %s\n", filename)
	fmt.Printf("Colors: %d\n", pal.PaletteSize)
	fmt.Printf("Size: %d bytes\n", pal.PaletteDataSize)
}
