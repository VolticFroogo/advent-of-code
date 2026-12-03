package main

import (
	"bufio"
	"log"
	"os"
)

const TREE_CHAR byte = '#'

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	matrix := []string{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		matrix = append(matrix, scanner.Text())
	}

	height := len(matrix)
	width := len(matrix[0])
	password := 0

	for y := range height - 1 {
		for x := range width - 1 {
			if matrix[y][x] != TREE_CHAR {
				continue
			}

			for d := 1; d < min(height-y, width-x); d++ {
				if matrix[y][x+d] != TREE_CHAR {
					continue
				}

				if matrix[y+d][x] != TREE_CHAR {
					continue
				}

				if matrix[y+d][x+d] != TREE_CHAR {
					continue
				}

				password++
			}
		}
	}

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}
