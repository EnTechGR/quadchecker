package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Capture piped input
	pipedInput, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	// Convert pipedInput to string
	pipedInputStr := string(pipedInput)
	lines := strings.Split(pipedInputStr, "\n")
	// Initialize variables to store dimensions
	rows := len(lines) - 1
	cols := 0

	// Find the maximum number of columns
	for _, line := range lines {
		if len(line) > cols {
			cols = len(line)
		}
	}

	// fmt.Printf("x=%d and y=%d\n", cols, rows)

	// Execute quads and capture their outputs
	quads := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}
	quadOutputs := make(map[string]string)

	for _, quad := range quads {
		output, err := exec.Command("./"+quad, strconv.Itoa(cols), strconv.Itoa(rows)).Output()
		if err != nil {
			fmt.Printf("Error running %s: %v\n", quad, err)
			continue
		}
		quadOutputs[quad] = string(output)
	}

	fmt.Println(findMatches(pipedInputStr, quadOutputs, cols, rows))
}

func findMatches(pipedInput string, quadOutputs map[string]string, x, y int) string {
	var matches []string
	found := false
	for quad, output := range quadOutputs {
		if pipedInput == output {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", quad, x, y))
			found = true
		}
	}
	if !found {
		return "Not a quad function"
	}
	sort.Strings(matches) // Sort the matches by quad name
	return strings.Join(matches, " || ")
}
