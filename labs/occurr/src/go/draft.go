package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Pair struct {
	One int
	Two int
}

func (p Pair) String() string {
	return fmt.Sprintf("(%v, %v)", p.One, p.Two)
}

func Occurr(arr []int) []Pair {
	// @DROP
	counts := make(map[int]int)
	for _, v := range arr {
		counts[Abs(v)]++
	}
	var out []Pair
	for value, total := range counts {
		out = append(out, Pair{value, total})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].One < out[j].One
	})
	return out
	// @KEEP
	return nil
}

func main() {
	var sarr string
	fmt.Scan(&sarr)
	PrintSlice(Occurr(ParseArray(sarr)))
}

func ParseArray(s string) []int {
	var arr []int
	s = strings.Trim(s, "[]")
	if s == "" {
		return arr
	}
	for _, v := range strings.Split(s, ",") {
		i, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Error parsing int:", err)
			continue
		}
		arr = append(arr, i)
	}
	return arr
}

func PrintSlice[T any](arr []T) {
	fmt.Print("[")
	for i, v := range arr {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(v)
	}
	fmt.Println("]")
}

func Abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func Contains(arr []int, value int) bool {
	for _, v := range arr {
		if v == value {
			return true
		}
	}
	return false
}
