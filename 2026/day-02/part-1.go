package main

import (
	"bufio"
	"log"
	"os"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	password := 0
	lastValue := 1

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanBytes)
	for scanner.Scan() {
		value := getValue(scanner.Bytes()[0])

		password += value - lastValue
		if value <= lastValue {
			password += 6
		}

		lastValue = value
	}

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func getValue(c byte) int {
	switch c {
	case 'r':
		return 1
	case 'o':
		return 2
	case 'y':
		return 3
	case 'g':
		return 4
	case 'b':
		return 5
	case 'v':
		return 6
	}

	log.Fatal("Invalid char")
	return -1
}
