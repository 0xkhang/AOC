package main

import (
	"fmt"
	// "log"
	// "os"
    "strings"
)

func main() {
	// pattern = "roygbv"
	mp := make(map[rune]int)

	// setting
	mp['r'] = 1
	mp['o'] = 2
	mp['y'] = 3
	mp['g'] = 4
	mp['b'] = 5
	mp['v'] = 6

	total_distance := 0
	pattern_len := 6
	cur := 1
	// data, err := os.ReadFile("./input.txt")
	// if err != nil {
	// 	log.Fatalf("open input: %v", err)
	// }

    data := "vrvbvg"

	input := strings.TrimSpace(string(data))
	for _, next := range input {
		distance := 0
		if mp[next] < cur {
			distance = pattern_len - cur + mp[next]
		} else if mp[next] > cur {
			distance = mp[next] - cur
		} else {
			distance = pattern_len
		}
		cur = mp[next]
		fmt.Println(distance)
		total_distance += distance
	}

	fmt.Println(total_distance)
}
