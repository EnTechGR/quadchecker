package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

func isQuad(a, b, c int) string {
	if a == b && b == c {
		return "A"
	} else if a == b || b == c || a == c {
		return "B"
	} else if a+b <= c || b+c <= a || a+c <= b {
		return "C"
	} else {
		return "D"
	}
}

func quadchecker(args []string) {
	quads := make(map[string][]string)

	for _, arg := range args {
		file, err := os.Open(arg)
		if err != nil {
			fmt.Println("Not a quad function")
			return
		}
		defer file.Close()

		var a, b, c int
		_, err = fmt.Fscanf(file, "%d %d %d", &a, &b, &c)
		if err != nil {
			fmt.Println("Not a quad function")
			return
		}

		quadType := isQuad(a, b, c)
		quads[quadType] = append(quads[quadType], fmt.Sprintf("[%s] %d %d %d", arg, a, b, c))
	}

	if len(quads) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	var keys []string
	for key := range quads {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var output []string
	for _, key := range keys {
		output = append(output, quads[key]...)
	}

	fmt.Println(strings.Join(output, " || "))
}

func main() {
	quadchecker(os.Args[1:])
}
