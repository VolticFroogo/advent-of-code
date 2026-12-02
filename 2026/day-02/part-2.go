package main

import (
	"bufio"
	"log"
	"os"
)

// Trick for this is answer is len*6-6+minChar
// If it was                   'r'->'v'->'b'->'o' which is 6->5->5->3  = 19
//                from diffs =                               -1 -1 -3  or -5 from optimal
// It is basically the same as 'r'->'r'->'r'->'o' which is 6->6->6->1  = 19
//                from diffs =                               -0 -0 -5  or -5 from optimal
// It actually doesn't matter for the intermediary ones, since any amount the rightmost is saved comes from the left ones
// So 'r'->'r'->'v'->'g'->'o' is basically just simplified to x->x->x->x->'o' where the 'o' is worth -5
// This shows to find the answer we only need is the number of chars and the weakest one to subtract that one's *inefficiency* versus being an 'r'

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	minChar := 6

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := scanner.Bytes()
	len := len(line)

	for _, b := range line {
		minChar = min(minChar, getValue(b))
	}

	password := len*6 - 6 + minChar

	log.Printf("Password: %v\n", password)

	err = file.Close()
	if err != nil {
		log.Fatal(err)
	}
}

func getValue(c byte) int {
	switch c {
	case 'r':
		return 6
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}

	log.Fatal("Invalid char ", c)
	return -1
}

func min(a, b int) int {
	if a <= b {
		return a
	}
	return b
}
