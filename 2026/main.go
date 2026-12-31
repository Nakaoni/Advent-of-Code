package main

import "fmt"

type RunnableDay interface {
	name() string
	run(puzzle any, part int) string
	inputs() any
}

func main() {
	days := []RunnableDay{
		day1,
		day2,
	}
	for _, d := range days {
		fmt.Printf("%s response: %v\n", d.name(), d.run(d.inputs(), 1))
		fmt.Printf("%s response: %v\n", d.name(), d.run(d.inputs(), 2))
	}
}
