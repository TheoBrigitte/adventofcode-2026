package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func errCheck(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "[ERROR]: %w\n", err)
		os.Exit(1)
	}
}

type idCount struct {
	id    int
	count int
}

var (
	least bool
	most  bool
)

func init() {
	flag.BoolVar(&least, "least", false, "multiply least occuring 3 number")
	flag.BoolVar(&most, "most", false, "multiply most occuring 3 number (takes precedence over --least)")
}

func main() {
	flag.Parse()

	leastMode := least && !most

	// Open input file
	f, err := os.Open("input")
	errCheck(err)

	// Collect and count number occurences
	counts := map[int]int{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		errCheck(err)

		if _, exists := counts[n]; !exists {
			counts[n] = 1
		} else {
			counts[n]++
		}
	}
	errCheck(scanner.Err())

	list := []idCount{}
	for id, count := range counts {
		list = append(list, idCount{
			id:    id,
			count: count,
		})
	}

	slices.SortFunc(list, func(a, b idCount) int {
		return a.count - b.count
	})

	if !leastMode {
		slices.Reverse(list)
	}

	if len(list) < 3 {
		errCheck(fmt.Errorf("list contains %d elements, expected at least 3", len(list)))
	}

	fmt.Println(list[0].id * list[1].id * list[2].id)
}
