package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatalf("failed to read input")
	}

	defer file.Close()

	lst := make([]int, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatalf("Couldn't convert string to int")
		}
		lst = append(lst, num)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
	}

	freq := make(map[int]int)

	for _, v := range lst {
		freq[v]++
	}

	for v, count := range freq {
		fmt.Printf("%v: %v\n", v, count)
	}

	big_three := make([]int, 0)
	small_three := make([]int, 0)

	for range 3 {
		max := 0
		toDelete := 0
		for num, count := range freq {
			if count > max {
				max = count
				toDelete = num
			}
		}
		big_three = append(big_three, toDelete)
		delete(freq, toDelete)
	}


	for range 3 {
		small := 7
		toDelete := 0
		for num, count := range freq {
			if count < small {
				small = count
				toDelete = num
			}
		}
		small_three = append(small_three, toDelete)
		delete(freq, toDelete)
	}


    total := 1
    for _, v := range big_three {
        total *= v
    }

    total = 1
    for _, v := range small_three {
        total *= v
    }

    fmt.Println(total)
}
