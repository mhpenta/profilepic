package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/mhpenta/profilepic"
)

func main() {
	var (
		input    = flag.String("input", "", "Input string to generate profile picture from (required)")
		output   = flag.String("output", "profile.png", "Output file path")
		size     = flag.Int("size", 460, "Image size in pixels")
		gridSize = flag.Int("grid", 5, "Grid size (e.g., 5 for 5x5 grid)")
	)

	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: -input flag is required")
		flag.Usage()
		os.Exit(1)
	}

	// Create generator
	gen := profilepic.NewGenerator().
		WithSize(*size).
		WithGridSize(*gridSize)

	// Create output file
	file, err := os.Create(*output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
	}

	// Generate and write
	if err := gen.GenerateAndWrite(*input, file); err != nil {
		file.Close()
		fmt.Fprintf(os.Stderr, "Error generating profile picture: %v\n", err)
		os.Exit(1)
	}

	if err := file.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "Error closing output file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Profile picture generated successfully: %s\n", *output)
}
