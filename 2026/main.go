package main

import "fmt"

type Day func(puzzle any, part int) string

func main() {
	days := []Day{
		dayOne,
	}
	for _, d := range days {
		fmt.Printf("response: %v\n", d(ids, 1))
		fmt.Printf("response: %v\n", d(ids, 2))
	}
}
