package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func readInput(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		v := scanner.Text()
		if err != nil {
			return "", err
		}
		if len(v) > 0 && !strings.HasPrefix(v, "#") {
			return v, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", nil
}

func main() {
	prog, err := readInput("../input")
	if err != nil {
		log.Fatal(err)
	}

	var pattern = "roygbv"
	pMap := make(map[rune]int, len(pattern))
	for i, rune := range pattern {
		pMap[rune] = i
	}

	// fmt.Println("prog", prog)
	cmd := 'r'
	s := 0
	for _, nextCmd := range prog {
		diff := pMap[nextCmd] - pMap[cmd]
		if diff <= 0 {
			diff = len(pattern) - pMap[cmd] + pMap[nextCmd]
		}

		s += diff

		// fmt.Printf("%c %c %d\n", cmd, nextCmd, diff)
		cmd = nextCmd
	}
	fmt.Println("sum ", s)
}
