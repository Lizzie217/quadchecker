package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Quad struct {
	name string
	fn   func(x, y int) string
}

func quadA(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 || i == y-1 {
				if j == 0 || j == x-1 {
					result.WriteRune('o')
				} else {
					result.WriteRune('-')
				}
			} else {
				if j == 0 || j == x-1 {
					result.WriteRune('|')
				} else {
					result.WriteRune(' ')
				}
			}
		}
		if i < y-1 {
			result.WriteRune('\n')
		}
	}
	return result.String()
}

func quadB(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 {
				if j == 0 {
					result.WriteRune('/')
				} else if j == x-1 {
					result.WriteRune('\\')
				} else {
					result.WriteRune('*')
				}
			} else if i == y-1 {
				if j == 0 {
					result.WriteRune('\\')
				} else if j == x-1 {
					result.WriteRune('/')
				} else {
					result.WriteRune('*')
				}
			} else {
				if j == 0 || j == x-1 {
					result.WriteRune('*')
				} else {
					result.WriteRune(' ')
				}
			}
		}
		if i < y-1 {
			result.WriteRune('\n')
		}
	}
	return result.String()
}

func quadC(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 {
				if j == 0 {
					result.WriteRune('A')
				} else if j == x-1 {
					result.WriteRune('A')
				} else {
					result.WriteRune('B')
				}
			} else if i == y-1 {
				if j == 0 {
					result.WriteRune('C')
				} else if j == x-1 {
					result.WriteRune('C')
				} else {
					result.WriteRune('B')
				}
			} else {
				if j == 0 || j == x-1 {
					result.WriteRune('B')
				} else {
					result.WriteRune(' ')
				}
			}
		}
		if i < y-1 {
			result.WriteRune('\n')
		}
	}
	return result.String()
}

func quadD(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 {
				if j == 0 {
					result.WriteRune('A')
				} else if j == x-1 {
					result.WriteRune('C')
				} else {
					result.WriteRune('B')
				}
			} else if i == y-1 {
				if j == 0 {
					result.WriteRune('A')
				} else if j == x-1 {
					result.WriteRune('C')
				} else {
					result.WriteRune('B')
				}
			} else {
				if j == 0 || j == x-1 {
					result.WriteRune('B')
				} else {
					result.WriteRune(' ')
				}
			}
		}
		if i < y-1 {
			result.WriteRune('\n')
		}
	}
	return result.String()
}

func quadE(x, y int) string {
	if x <= 0 || y <= 0 {
		return ""
	}
	var result strings.Builder
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 {
				if j == 0 {
					result.WriteRune('A')
				} else if j == x-1 {
					result.WriteRune('C')
				} else {
					result.WriteRune('B')
				}
			} else if i == y-1 {
				if j == 0 {
					result.WriteRune('C')
				} else if j == x-1 {
					result.WriteRune('A')
				} else {
					result.WriteRune('B')
				}
			} else {
				if j == 0 || j == x-1 {
					result.WriteRune('B')
				} else {
					result.WriteRune(' ')
				}
			}
		}
		if i < y-1 {
			result.WriteRune('\n')
		}
	}
	return result.String()
}

func getDimensions(input string) (int, int) {
	lines := strings.Split(input, "\n")
	if len(lines) == 0 {
		return 0, 0
	}

	// Remove empty trailing lines
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	if len(lines) == 0 {
		return 0, 0
	}

	height := len(lines)
	width := len(lines[0])

	// Verify all lines have same width
	for _, line := range lines {
		if len(line) != width {
			return -1, -1
		}
	}

	return width, height
}

func main() {
	// Read input from stdin
	scanner := bufio.NewScanner(os.Stdin)
	var input strings.Builder

	for scanner.Scan() {
		input.WriteString(scanner.Text())
		input.WriteString("\n")
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	inputStr := strings.TrimSuffix(input.String(), "\n")

	// Get dimensions
	width, height := getDimensions(inputStr)
	if width <= 0 || height <= 0 {
		fmt.Println("Not a quad function")
		return
	}

	// Define all quad functions
	quads := []Quad{
		{"quadA", quadA},
		{"quadB", quadB},
		{"quadC", quadC},
		{"quadD", quadD},
		{"quadE", quadE},
	}

	// Check which quads match
	var matches []string
	for _, quad := range quads {
		if quad.fn(width, height) == inputStr {
			matches = append(matches, fmt.Sprintf("[%s] [%d] [%d]", quad.name, width, height))
		}
	}

	// Output results
	if len(matches) == 0 {
		fmt.Println("Not a quad function")
	} else {
		fmt.Println(strings.Join(matches, " || "))
	}
}
