package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Pos struct {
	Row int
	Col int
}

type Map struct {
	Rows  []string
	Size  int
	Trees []Pos
}

func NewMap(filename string) (*Map, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	rows := make([]string, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		row := scanner.Text()
		if len(row) == 0 || strings.HasPrefix(row, "!") {
			continue
		}
		rows = append(rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	trees := make([]Pos, 0)
	for i, row := range rows {
		for j, val := range row {
			if val == '#' {
				trees = append(trees, Pos{Row: i, Col: j})
			}
		}
	}

	m := Map{Rows: rows, Size: len(rows), Trees: trees}

	return &m, nil
}

func (m *Map) printMap() {
	for i := range m.Size {
		for j := range m.Size {
			fmt.Printf("%c", m.Rows[i][j])
		}
		fmt.Println()
	}
}

func (m *Map) printTrees() {
	fmt.Println()
	for _, tree := range m.Trees {
		fmt.Printf("%d / %d\n", tree.Row, tree.Col)
	}
	fmt.Println()
}

func main() {
	filename := os.Args[1]
	m, err := NewMap(filename)
	if err != nil {
		log.Fatal(err)
	}

	m.printMap()
	// m.printTrees()

	squareCount := 0
	for _, tree := range m.Trees {
		for i, j := tree.Row+1, tree.Col+1; i < m.Size && j < m.Size; i, j = i+1, j+1 {
			// for every diagonal step from this tree (#), check if there are three other trees making it a square
			if m.Rows[i][j] == '#' && m.Rows[i][tree.Col] == '#' && m.Rows[tree.Row][j] == '#' {
				squareCount += 1
			}
		}
	}

	fmt.Printf("square count: %d\n", squareCount)
}
