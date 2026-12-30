package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func readInputFile(filename string) ([][]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines [][]string
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}
	return lines, nil
}

func main() {
	lines, err := readInputFile("2026/inputs/input3.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	squares := 0

	for i, rowVal := range lines {
		for j, val := range rowVal {
			if val == "#" {
				for k := i; k < len(lines); k++ {
					for l := j + 1; l < len(rowVal); l++ {
						if lines[k][l] == "#" {
							rowOffset := k - i
							colOffset := l - j
							if k+colOffset >= len(lines) || l-rowOffset >= len(rowVal) || i+colOffset >= len(lines) || j-rowOffset >= len(rowVal) {
								continue
							}
							if k+colOffset < 0 || l-rowOffset < 0 || i+colOffset < 0 || j-rowOffset < 0 {
								continue
							}
							if lines[k+colOffset][l-rowOffset] == "#" && lines[i+colOffset][j-rowOffset] == "#" {
								squares++
							}
						}
					}
				}
			}
		}
	}

	fmt.Print(squares)
}
