package main

import (
	"fmt"
	"testing"
)

func TestDayOne(t *testing.T) {
	var example1 = []int{
		57,
		57,
		55,
		57,
		76,
		78,
		57,
		45,
		43,
		78,
		43,
		76,
		43,
		78,
		57,
		45,
		57,
		76,
		43,
		43,
		76,
	}

	t.Run("Test day 1", func(t *testing.T) {
		want := "186276"
		got := dayOne(example1, 1)

		assertEquals(t, got, want)
	})
	t.Run("Test day 2", func(t *testing.T) {
		want := "193050"
		got := dayOne(example1, 2)

		assertEquals(t, got, want)
	})
}

func assertEquals[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		fmt.Errorf("Want %v, Got %v instead", want, got)
	}
}
