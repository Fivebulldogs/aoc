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
		if len(v) > 0 && !strings.HasPrefix(v, "#") {
			return v, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", nil
}

func diff(cmd rune, nextCmd rune, pMap map[rune]int) int {
	d := pMap[nextCmd] - pMap[cmd]
	if d <= 0 {
		d = len(pMap) - pMap[cmd] + pMap[nextCmd]
	}
	return d
}

type vRune struct {
	rune  rune
	valid bool
}

func getNextCmd(cmd rune, prog []vRune, pMap map[rune]int) (rune, int) {
	maxDiff := 0
	idx := 0
	var nextCmd rune
	for i, r := range prog {
		if !r.valid {
			continue
		}
		d := diff(cmd, r.rune, pMap)
		if d > maxDiff {
			maxDiff = d
			idx = i
			nextCmd = r.rune
		}
	}

	prog[idx].valid = false

	return nextCmd, maxDiff
}

func main() {
	progStr, err := readInput("../input")
	if err != nil {
		log.Fatal(err)
	}

	var pattern = "roygbv"
	pMap := make(map[rune]int, len(pattern))
	for i, rune := range pattern {
		pMap[rune] = i
	}

	prog := make([]vRune, 0, len(pattern))
	for _, r := range progStr {
		prog = append(prog, vRune{rune: r, valid: true})
	}

	fmt.Println("prog", progStr)

	cmd := 'r'
	s := 0
	cnt := 0
	for cnt < len(progStr) {
		nextCmd, diff := getNextCmd(cmd, prog, pMap)
		s += diff
		cnt += 1
		cmd = nextCmd
	}

	fmt.Println("sum ", s)
}
