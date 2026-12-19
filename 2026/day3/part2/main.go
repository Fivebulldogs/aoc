package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type Pos struct {
	Col int
	Row int
}

type Edge struct {
	p1 Pos
	p2 Pos
}

type Map struct {
	Rows    []string
	Size    int
	Trees   []Pos
	TreeMap map[int][]int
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
	treeMap := make(map[int][]int)
	for i, row := range rows {
		for j, val := range row {
			if val == '#' {
				trees = append(trees, Pos{Row: i, Col: j})
				treeMap[i] = append(treeMap[i], j)
			}
		}
	}

	slices.SortFunc(trees, func(a, b Pos) int {
		d := a.Row - b.Row
		if d == 0 {
			return a.Col - b.Col
		}
		return d
	})

	m := Map{Rows: rows, Size: len(rows), Trees: trees, TreeMap: treeMap}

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

func printPos(p Pos) {
	fmt.Printf("(%d,%d)\n", p.Col, p.Row)
}

func (m *Map) printTrees() {
	fmt.Println()
	for _, tree := range m.Trees {
		printPos(tree)
	}
	fmt.Println()
}

func main() {
	filename := os.Args[1]
	m, err := NewMap(filename)
	if err != nil {
		log.Fatal(err)
	}

	// m.printMap()
	// m.printTrees()

	squareCount := 0
	for i, tree := range m.Trees {
		for j := i + 1; j < len(m.Trees); j++ {
			nextTree := m.Trees[j]
			d := Pos{Row: nextTree.Row - tree.Row, Col: nextTree.Col - tree.Col}
			if d.Col <= 0 {
				continue
			}
			// 90 degree rotation of 2D vector -> (x,y) -> (-y,x)
			reqTree1 := Pos{Col: tree.Col - d.Row, Row: tree.Row + d.Col}

			if treesInRow, ok := m.TreeMap[reqTree1.Row]; ok {
				if slices.Contains(treesInRow, reqTree1.Col) {
					d2 := Pos{Row: tree.Row - reqTree1.Row, Col: tree.Col - reqTree1.Col}
					reqTree2 := Pos{Col: reqTree1.Col - d2.Row, Row: reqTree1.Row + d2.Col}
					if treesInRow2, ok := m.TreeMap[reqTree2.Row]; ok {
						if slices.Contains(treesInRow2, reqTree2.Col) {
							// printPos(tree)
							// printPos(nextTree)
							// printPos(reqTree1)
							// printPos(reqTree2)
							// fmt.Println()
							squareCount += 1
						}
					}
				}
			}
		}

	}

	fmt.Printf("square count: %d\n", squareCount)
}
