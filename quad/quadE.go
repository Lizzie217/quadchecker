package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		return
	}

	x, _ := strconv.Atoi(os.Args[1])
	y, _ := strconv.Atoi(os.Args[2])

	if x <= 0 || y <= 0 {
		return
	}

	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 {
				if j == 0 {
					fmt.Print("A")
				} else if j == x-1 {
					fmt.Print("C")
				} else {
					fmt.Print("B")
				}
			} else if i == y-1 {
				if j == 0 {
					fmt.Print("C")
				} else if j == x-1 {
					fmt.Print("A")
				} else {
					fmt.Print("B")
				}
			} else {
				if j == 0 || j == x-1 {
					fmt.Print("B")
				} else {
					fmt.Print(" ")
				}
			}
		}
		fmt.Println()
	}
}
