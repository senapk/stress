package main

import (
	"bufio"
	"fmt"
	"math" // DEL!
	"os"
	"strconv"
	"strings"
)

// ADD!
func count(vet []int, x int) int {
	_ = vet
	_ = x
	// DEL!
	count := 0
	for _, elem := range vet {
		if elem == x {
			count++
		}
	}
	return count
	// ACT!
	// return 0
}

func sum(vet []int) int {
	_ = vet
	// DEL!
	total := 0
	for _, elem := range vet {
		total += int(math.Abs(float64(elem)))
	}
	return total
	// ACT!
	// return 0
}

func average(vet []int) float64 {
	// DEL!
	sum := 0.0
	for _, value := range vet {
		sum += math.Abs(float64(value))
	}
	return sum / float64(len(vet))
	// ACT!
	// return 0
}

func moreMen(vet []int) string {
	_ = vet
	// DEL!
	men := 0
	women := 0
	for _, elem := range vet {
		if elem > 0 {
			men++
		} else {
			women++
		}
	}
	if men == women {
		return "draw"
	}
	if men > women {
		return "men"
	}
	return "women"
	// ACT!
	// return ""
}

func halfCompare(vet []int) string {
	_ = vet
	// DEL!
	first := 0
	second := 0
	size := len(vet)
	half := size / 2
	for i := 0; i < size; i++ {
		value := int(math.Abs(float64(vet[i])))
		if size%2 == 1 && i == half {
			continue
		} else if i < half {
			first += value
		} else {
			second += value
		}
	}
	if first == second {
		return "draw"
	}
	if first > second {
		return "first"
	}
	return "second"
	// ACT!
	// return ""
}

func sexBattle(vet []int) string {
	_ = vet
	// DEL!
	menSum, womenSum := 0, 0
	men, women := 0, 0
	for _, elem := range vet {
		if elem > 0 {
			men++
			menSum += int(math.Abs(float64(elem)))
		} else {
			women++
			womenSum += int(math.Abs(float64(elem)))
		}
	}
	if men > 0 {
		menSum /= men
	}
	if women > 0 {
		womenSum /= women
	}
	if menSum == womenSum {
		return "draw"
	}
	if menSum > womenSum {
		return "men"
	}
	return "women"
	// ACT!
	// return ""
}

// Funções auxiliares

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("$%s\n", line)
		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}

		switch args[0] {
		case "end":
			return
		case "count":
			fmt.Println(count(str2vet(args[1]), toInt(args[2])))
		case "sum":
			fmt.Println(sum(str2vet(args[1])))
		case "average":
			fmt.Printf("%.2f\n", average(str2vet(args[1])))
		case "more_men":
			fmt.Println(moreMen(str2vet(args[1])))
		case "half_compare":
			fmt.Println(halfCompare(str2vet(args[1])))
		case "sex_battle":
			fmt.Println(sexBattle(str2vet(args[1])))
		default:
			fmt.Println("fail: unknown command")
		}
	}
}

func str2vet(s string) []int {
	sub := s[1 : len(s)-1]
	parts := strings.Split(sub, ",")
	var vet []int
	for _, part := range parts {
		if part == "" {
			continue
		}
		val, _ := strconv.Atoi(part)
		vet = append(vet, val)
	}
	return vet
}

func toInt(s string) int {
	val, _ := strconv.Atoi(s)
	return val
}
