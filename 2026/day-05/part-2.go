package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	positions := map[int]bool{0: true}
	toCheck := []int{0}

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Text()

	operationStrings := strings.Split(line, " ")
	operationFuncs := make([]func(int) int, len(operationStrings))
	for i, operation := range operationStrings {
		operationFuncs[i] = operationStringToFunc(operation)
	}

	for len(toCheck) != 0 {
		nextCheck := []int{}

		for _, x := range toCheck {
			for _, operation := range operationFuncs {
				newValue := operation(x)
				if newValue > 9999 {
					continue
				}

				if _, ok := positions[newValue]; !ok {
					positions[newValue] = true
					nextCheck = append(nextCheck, newValue)
				}
			}
		}

		toCheck = nextCheck
	}

	password := 0
	for x := range positions {
		password += x
	}

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func operationStringToFunc(operation string) func(int) int {
	// [A]
	if len(operation) == 3 {
		num := int(operation[1] - '0')
		return func(x int) int {
			return x*10 + num
		}
	}

	// [*A]
	if operation[1] == '*' {
		num := int(operation[2] - '0')
		return func(x int) int {
			return x * num
		}
	}

	// [/A]
	if operation[1] == '/' {
		num := int(operation[2] - '0')
		return func(x int) int {
			return x / num
		}
	}

	// [A->B]
	if operation[2] == '-' {
		numA := string(operation[1])
		numB := string(operation[4])
		return func(x int) int {
			// This could be done without strings but I'm lazy
			str := strconv.Itoa(x)
			str = strings.ReplaceAll(str, numA, numB)
			res, err := strconv.Atoi(str)
			if err != nil {
				log.Fatalf("Could not parse \"%v\"\n", str)
			}

			return res
		}
	}

	// [oct]
	if operation[1] == 'o' {
		return func(x int) int {
			// This could be done without strings but I'm lazy
			str := strconv.FormatInt(int64(x), 8)
			res, err := strconv.Atoi(str)
			if err != nil {
				log.Fatalf("Could not parse \"%v\"\n", str)
			}

			return res
		}
	}

	// [bksp]
	if operation[1] == 'b' {
		return func(x int) int {
			return x / 10
		}
	}

	log.Fatalf("Unknown operation \"%v\"\n", operation)
	return nil
}
