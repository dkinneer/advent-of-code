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
				for k := j + 1; k < len(rowVal); k++ {
					if rowVal[k] == "#" {
						if i+(k-j) >= len(rowVal) {
							continue
						}
						if lines[i+(k-j)][j] == "#" && lines[i+(k-j)][k] == "#" {
							squares++
						}
					}
				}
			}
		}
	}

	fmt.Print(squares)
}
