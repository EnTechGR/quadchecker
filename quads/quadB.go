package main

import (
	"fmt"
	"os"
	"strconv"
)

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		fmt.Println("Both x and y must be greater than zero")
		return
	}
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 || i == y-1 || j == 0 || j == x-1 {
				if i == 0 && j == 0 {
					fmt.Print("/")
				} else if i == 0 && j == x-1 {
					fmt.Print("\\")
				} else if i == y-1 && j == 0 {
					fmt.Print("\\")
				} else if i == y-1 && j == x-1 {
					fmt.Print("/")
				} else if i == 0 || i == y-1 {
					fmt.Print("*")
				} else if j == 0 || j == x-1 {
					fmt.Print("*")
				}
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: ./quadB <x> <y>")
		return
	}

	x, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Println("Invalid value for x")
		return
	}

	y, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Invalid value for y")
		return
	}

	QuadB(x, y)
}
