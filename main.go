package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Define command-line flag
	runDefault := flag.Bool("default", false, "Run default behavior (pipe input to quadchecker)")
	flag.Parse()
	// run default for files initialization
	if *runDefault {
		runDefaultBehavior()
	}
	// executing main with no arguments
	pipedInput, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Printf("Error reading piped input: %v\n", err)
		return
	}

	// Call quadchecker with piped input
	cmd := exec.Command("./quadchecker")
	cmd.Stdin = strings.NewReader(string(pipedInput))

	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Error running quadchecker: %v\n", err)
		return
	}
	fmt.Println(string(output))
}

// default option for making executable files
func runDefaultBehavior() {
	sourceFolder := "./quads"
	destinationFolder := "./"

	// Get list of .go files in source folder
	goFiles, err := filepath.Glob(filepath.Join(sourceFolder, "*.go"))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Create destination folder if it doesn't exist
	if err := os.MkdirAll(destinationFolder, 0o755); err != nil {
		fmt.Println("Error creating destination folder:", err)
		return
	}

	// Build each .go file as an executable in the destination folder
	for _, goFile := range goFiles {
		// Extract file name without extension
		fileName := strings.TrimSuffix(filepath.Base(goFile), ".go")

		// Build command to compile the Go file
		cmd := exec.Command("go", "build", "-o", filepath.Join(destinationFolder, fileName), goFile)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		// Execute the command
		if err := cmd.Run(); err != nil {
			fmt.Printf("Error building %s: %v\n", fileName, err)
		} else {
			fmt.Printf("%s built successfully\n", fileName)
		}
	}
	os.Exit(0)
}
