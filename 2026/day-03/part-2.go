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
			for d := 1; d < min(height-y, width-x); d++ {
				for r := range d {
					if matrix[y][x+r] != TREE_CHAR {
						continue
					}

					if matrix[y+r][x+d] != TREE_CHAR {
						continue
					}

					if matrix[y+d-r][x] != TREE_CHAR {
						continue
					}

					if matrix[y+d][x+d-r] != TREE_CHAR {
						continue
					}

					password++
				}
			}
		}
	}

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}
