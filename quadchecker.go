package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	// Convert inputBytes to string
	inputStr := string(inputBytes)

	// Split the string into lines
	lines := strings.Split(inputStr, "\n")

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

	// Run quadA, quadB, etc. with x and y as arguments
	results := make(map[string]string)
	quads := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}

	for _, quad := range quads {
		output, err := runQuad(quad, cols, rows)
		if err != nil {
			fmt.Printf("Error running %s: %v\n", quad, err)
			continue
		}
		results[quad] = output
	}

	// Compare results
	matches := findSingleMatches(quadName, output, x, y)
	fmt.Println(strings.Join(matches, " || "))
	fmt.Println(runQuad("quadC", cols, rows))
}

func runQuad(quadName string, x, y int) (string, error) {
	cmd := exec.Command("./"+quadName, fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error running %s: %v", quadName, err)
	}

	return stdout.String(), nil
}

// func findSingleMatches(results map[string]string, x, y int) []string {
// 	var matches []string
// 	matchedQuads := make(map[string]bool)

//		for quad1, output1 := range results {
//			if matchedQuads[quad1] {
//				// Quad already matched with another
//				continue
//			}
//			for quad2, output2 := range results {
//				if quad1 != quad2 && output1 == output2 && !matchedQuads[quad2] {
//					// Format the match as desired, including x and y values
//					match := fmt.Sprintf("[%s] [%d] [%d]", quad1, x, y) + " || " + fmt.Sprintf("[%s] [%d] [%d]", quad2, x, y)
//					matches = append(matches, match)
//					matchedQuads[quad1] = true
//					matchedQuads[quad2] = true
//				}
//			}
//		}
//		return matches
//	}
func findSingleMatches(quadName, output string, x, y int) []string {
	// This function should be updated to compare the output with the outputs of other quads
	// For demonstration, let's return a dummy match
	return []string{fmt.Sprintf("[%s] [%d] [%d]", quadName, x, y)}
}
