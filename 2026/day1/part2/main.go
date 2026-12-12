package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func readInput(filename string) ([]int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	lines := make([]int, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		v, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		lines = append(lines, v)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// for _, line := range lines {
	// 	fmt.Println(line)
	// }

	return lines, nil
}

func main() {
	ids, err := readInput("../input")
	if err != nil {
		log.Fatal(err)
	}

	m := make(map[int]int, len(ids))
	for _, id := range ids {
		m[id] += 1
	}

	type elem struct {
		key int
		val int
	}

	elems := make([]elem, 0)
	for k, v := range m {
		elems = append(elems, elem{k, v})
	}
	sort.Slice(elems, func(i int, j int) bool {
		return elems[i].val > elems[j].val
	})

	lastIdx := len(elems) - 1
	fmt.Println(elems[lastIdx].key * elems[lastIdx-1].key * elems[lastIdx-2].key)
}
