package main

import (
	"bufio"
	"log"
	"os"
)

const WILD_CHAR byte = '?'

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	password := 0

	for scanner.Scan() {
		password += solve(scanner.Bytes())
	}

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func solve(line []byte) int {
outer:
	for solutionLength := 1; solutionLength <= len(line); solutionLength++ {
		possibleSolution := make([]byte, solutionLength)

		for i, char := range line {
			if char == WILD_CHAR {
				continue
			}

			pos := i % solutionLength
			if possibleSolution[pos] != 0 && possibleSolution[pos] != char {
				continue outer
			}

			possibleSolution[pos] = char
		}

		return solutionLength
	}

	log.Fatalf("Unsolvable line \"%v\"\n", string(line))
	return -1
}
