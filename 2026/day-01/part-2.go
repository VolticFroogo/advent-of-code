package main

import (
	"bufio"
	"log"
	"math"
	"os"
	"strconv"
)

type Pair struct {
	id        int
	frequency int
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// Create frequency count map in O(n)
	frequencyCount := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		frequencyCount[id]++
	}

	top := []Pair{{0, math.MaxInt32}, {0, math.MaxInt32}, {0, math.MaxInt32}}
	for id, frequency := range frequencyCount {
		for i := range 3 {
			if frequency < top[i].frequency {
				for j := 2; j > i; j-- {
					top[j].id = top[j-1].id
					top[j].frequency = top[j-1].frequency
				}

				top[i].id = id
				top[i].frequency = frequency
				break
			}
		}
	}

	password := top[0].id * top[1].id * top[2].id
	log.Printf("Top: %v\n", top)
	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}
